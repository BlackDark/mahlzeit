package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/blackdark/mahlzeit/internal/db"
	"github.com/blackdark/mahlzeit/internal/export"
	"github.com/blackdark/mahlzeit/internal/money"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

type fakeReader struct{ ex Extraction }

func (f fakeReader) Extract(context.Context, string, []byte, bool) (Extraction, error) {
	return f.ex, nil
}

// newTestApp opens a fresh app with real SQLite and Typst at a fixed time.
func newTestApp(t *testing.T, ex Extractor) (*App, *User) {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	conn, err := db.Open(ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	fonts := filepath.Join(dir, "fonts")
	if err := export.ExtractFonts(fonts); err != nil {
		t.Fatal(err)
	}
	typst := os.Getenv("MAHLZEIT_TYPST")
	if typst == "" {
		typst = "typst"
	}
	a, err := New(conn, Config{DataDir: dir, Typst: typst, FontDir: fonts, MaxUploadBytes: 10 << 20, MaxPixels: 40_000_000, MaxPDFPages: 10, TimeZone: time.UTC}, slog.New(slog.NewTextHandler(io.Discard, nil)), ex)
	if err != nil {
		t.Fatal(err)
	}
	a.now = func() time.Time { return time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC) }
	u := must(a.Setup(ctx, "tok", "tok", "Owner", "Max Muster", "a-long-password"))
	return a, u
}

// receiptImage returns a distinct small PNG.
func receiptImage(shade uint8) []byte {
	img := image.NewRGBA(image.Rect(0, 0, 120, 200))
	for x := range 120 {
		for y := range 200 {
			img.Set(x, y, color.RGBA{shade, 200, 200, 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		panic(err)
	}
	return b.Bytes()
}

func TestSetupIsSingleUse(t *testing.T) {
	a, _ := newTestApp(t, nil)
	_, err := a.Setup(context.Background(), "tok", "tok", "second", "Second", "a-long-password")
	var ae *Error
	if !errors.As(err, &ae) || ae.Code != "setup.done" {
		t.Fatalf("second setup: %v", err)
	}
}

func TestMonthFlow(t *testing.T) {
	ctx := context.Background()
	a, u := newTestApp(t, nil)
	must(a.SaveSettings(ctx, u, Settings{CompanyName: "Muster GmbH", State: "BW", EmployeeName: "Max Muster", TaxModel: "A", LegalBasis: "Gesellschafterbeschluss vom 02.01.2026"}))

	var ids []int64
	for i, day := range []string{"2026-10-05", "2026-10-06", "2026-10-06", "2026-10-07"} {
		r := must(a.Import(ctx, u, "upload", "bon.png", receiptImage(uint8(i*40)), ImportOptions{}))
		if r.Status != "pending" || r.Extraction != "off" {
			t.Fatalf("import: %+v", r)
		}
		ids = append(ids, r.ID)
		total := int64(850)
		if i == 2 {
			total = 320
		}
		if i < 3 {
			must(a.CheckReceipt(ctx, u, r.ID, ReceiptInput{Date: day, Total: money.Cents(total), Merchant: "REWE"}))
		} else {
			must(a.UpdateReceipt(ctx, u, r.ID, ReceiptInput{Date: day, Total: 900}))
		}
	}

	m := must(a.GetMonth(ctx, u, "2026-10"))
	if m.Pending != 1 || !slices.Contains(m.Blockers, "pending_receipts") {
		t.Fatalf("pending receipt must block closing: %+v", m)
	}
	if _, err := a.CloseMonth(ctx, u, "2026-10"); err == nil {
		t.Fatal("closed with a pending receipt")
	}
	must(a.CheckReceipt(ctx, u, ids[3], ReceiptInput{Date: "2026-10-07", Total: 900, Merchant: "Bäcker"}))

	// Two receipts on the 6th: the higher counts until the day is combined.
	m = must(a.GetMonth(ctx, u, "2026-10"))
	if m.Result.Totals.Days != 3 || m.Result.Totals.Allowance != 3*767 {
		t.Fatalf("totals = %+v", m.Result.Totals)
	}
	m = must(a.SetCombined(ctx, u, "2026-10-06", true))
	if d := m.Result.Days[1]; !d.Combined || d.Total != 1170 {
		t.Fatalf("combined day = %+v", d)
	}

	m = must(a.CloseMonth(ctx, u, "2026-10"))
	if m.Status != "closed" || len(m.Reports) != 1 || m.Reports[0].Payout != 3*767 {
		t.Fatalf("closed = %+v", m)
	}
	pdf, name := must2(a.ReportFile(ctx, u, m.Reports[0].ID))
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) || name != "Essenszuschuss-2026-10-v1.pdf" {
		t.Fatalf("report %q", name)
	}
	// The metadata names the report's key facts under the labels
	// document-reading tools such as DATEV search for.
	for _, want := range []string{"Belegnummer: EZ-2026-10", "Leistungszeitraum: 01.10.2026 – 31.10.2026", "Zahlungsempfänger: Max Muster", "Gesamtbetrag: 23,01 €", "Vom Arbeitgeber abzuführen: 3,60 €"} {
		if !bytes.Contains(pdf, []byte(want)) {
			t.Errorf("report metadata lacks %q", want)
		}
	}

	// Closed months are frozen.
	if _, err := a.UncheckReceipt(ctx, u, ids[0]); !errors.Is(err, ErrMonthClosed) {
		t.Fatalf("uncheck in closed month: %v", err)
	}
	late := must(a.Import(ctx, u, "mail", "late.png", receiptImage(250), ImportOptions{Mail: &MailMeta{MessageID: "<m1@x>", From: "me@example.com"}}))
	late = must(a.UpdateReceipt(ctx, u, late.ID, ReceiptInput{Date: "2026-10-08", Total: 700}))
	if !slices.Contains(late.Warnings, "month_closed") {
		t.Fatalf("late receipt warnings = %v", late.Warnings)
	}
	if _, err := a.CheckReceipt(ctx, u, late.ID, ReceiptInput{Date: "2026-10-08", Total: 700}); !errors.Is(err, ErrMonthClosed) {
		t.Fatalf("check into closed month: %v", err)
	}

	// Reopen, add the late receipt, close again: v1 stays byte-identical.
	must(a.ReopenMonth(ctx, u, "2026-10", "Beleg vom 8. nachgereicht"))
	must(a.CheckReceipt(ctx, u, late.ID, ReceiptInput{Date: "2026-10-08", Total: 700}))
	m = must(a.CloseMonth(ctx, u, "2026-10"))
	if len(m.Reports) != 2 || m.Reports[0].Version != 2 || m.Reports[0].ReopenReason != "Beleg vom 8. nachgereicht" || m.Reports[0].Payout != 3*767+700 {
		t.Fatalf("v2 = %+v", m.Reports)
	}
	v1, _ := must2(a.ReportFile(ctx, u, m.Reports[1].ID))
	if !bytes.Equal(v1, pdf) {
		t.Fatal("v1 changed")
	}

	m = must(a.SetPaid(ctx, u, "2026-10", "2026-11-01"))
	if m.Status != "paid" || m.PaidOn != "2026-11-01" {
		t.Fatalf("paid = %+v", m)
	}
	if _, err := a.ReopenMonth(ctx, u, "2026-10", "x"); err == nil {
		t.Fatal("reopened a paid month")
	}
	if r := must(a.Verify(ctx)); len(r.Problems) != 0 || r.Reports != 2 || r.Receipts != 5 {
		t.Fatalf("verify = %+v", r)
	}
}

// TestReportKeyFactsWithoutFlatTax: only model A has a tax the employer pays,
// so the key facts of other models leave that row out.
func TestReportKeyFactsWithoutFlatTax(t *testing.T) {
	ctx := context.Background()
	a, u := newTestApp(t, nil)
	must(a.SaveSettings(ctx, u, Settings{CompanyName: "Muster GmbH", State: "BW", EmployeeName: "Max Muster", TaxModel: "C"}))
	r := must(a.Import(ctx, u, "upload", "bon.png", receiptImage(10), ImportOptions{}))
	must(a.CheckReceipt(ctx, u, r.ID, ReceiptInput{Date: "2026-10-05", Total: 850, Merchant: "REWE"}))
	m := must(a.CloseMonth(ctx, u, "2026-10"))
	pdf, _ := must2(a.ReportFile(ctx, u, m.Reports[0].ID))
	if !bytes.Contains(pdf, []byte("Belegnummer: EZ-2026-10")) || !bytes.Contains(pdf, []byte("Gesamtbetrag: ")) {
		t.Error("report metadata lacks the key facts")
	}
	if bytes.Contains(pdf, []byte("Vom Arbeitgeber abzuführen")) {
		t.Error("model C report names a tax the employer pays")
	}
}

func TestReceiptRules(t *testing.T) {
	ctx := context.Background()
	a, u := newTestApp(t, nil)
	img := receiptImage(10)
	r1 := must(a.Import(ctx, u, "upload", "a.png", img, ImportOptions{}))
	r2 := must(a.Import(ctx, u, "upload", "b.png", img, ImportOptions{}))
	if !slices.Contains(r2.Warnings, "duplicate") || !slices.Contains(r2.Warnings, "date_missing") {
		t.Fatalf("warnings = %v", r2.Warnings)
	}
	if _, err := a.CheckReceipt(ctx, u, r1.ID, ReceiptInput{Total: 500}); err == nil {
		t.Fatal("checked without date")
	}
	must(a.CheckReceipt(ctx, u, r1.ID, ReceiptInput{Date: "2026-10-05", Total: 500}))
	if err := a.DeleteReceipt(ctx, u, r2.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Import(ctx, u, "upload", "x.txt", []byte("hello"), ImportOptions{}); err == nil {
		t.Fatal("accepted a text file")
	}
	got := must(a.ListReceipts(ctx, u, ReceiptFilter{Month: "2026-10", Status: "checked"}))
	if len(got) != 1 || got[0].Number != "B-2026-0001" {
		t.Fatalf("list = %+v", got)
	}
}

func TestExtractionFillsEmptyFields(t *testing.T) {
	ctx := context.Background()
	a, u := newTestApp(t, fakeReader{Extraction{Date: "2026-10-09", Total: 789, Merchant: "Lidl", Uncertain: []string{"total"}}})
	r := must(a.Import(ctx, u, "upload", "a.png", receiptImage(1), ImportOptions{}))
	if r.Extraction != "queued" {
		t.Fatalf("extraction = %s", r.Extraction)
	}
	must(a.UpdateReceipt(ctx, u, r.ID, ReceiptInput{Merchant: "Lidl Filiale 12"}))
	runReader(t, a)
	waitExtraction(t, a, u, r.ID, "done")
	r = must(a.GetReceipt(ctx, u, r.ID))
	if r.Extraction != "done" || r.Date != "2026-10-09" || r.Total != 789 || r.Merchant != "Lidl Filiale 12" || !slices.Contains(r.Extracted.Uncertain, "total") {
		t.Fatalf("receipt = %+v", r)
	}
}

func must2[A, B any](a A, b B, err error) (A, B) {
	if err != nil {
		panic(err)
	}
	return a, b
}

// An undated receipt is listed first and counted as undated in every month; it
// does not block closing one.
func TestUndatedReceiptDoesNotBlockMonth(t *testing.T) {
	ctx := context.Background()
	a, u := newTestApp(t, nil)
	undated := must(a.Import(ctx, u, "upload", "undated.png", receiptImage(150), ImportOptions{}))
	dated := must(a.Import(ctx, u, "upload", "dated.png", receiptImage(151), ImportOptions{}))
	must(a.UpdateReceipt(ctx, u, dated.ID, ReceiptInput{Date: "2026-10-05", Total: 900}))

	before := must(a.GetMonth(ctx, u, "2026-10"))
	other := must(a.GetMonth(ctx, u, "2026-09"))

	list := must(a.ListReceipts(ctx, u, ReceiptFilter{}))
	if len(list) != 2 || list[0].ID != undated.ID || list[1].ID != dated.ID {
		t.Fatalf("undated receipts must come first: %+v", list)
	}

	if other.Pending != 0 || other.Undated != 1 || slices.Contains(other.Blockers, "pending_receipts") {
		t.Fatalf("other month: %+v", other)
	}
	if before.Pending != 1 || before.Undated != 1 || !slices.Contains(before.Blockers, "pending_receipts") {
		t.Fatalf("dated pending must block: %+v", before)
	}
}

func TestMailFileImportedMatchesMailAndContent(t *testing.T) {
	ctx := context.Background()
	a, u := newTestApp(t, nil)
	file, other := receiptImage(160), receiptImage(161)
	must(a.Import(ctx, u, "mail", "a.png", file, ImportOptions{Mail: &MailMeta{MessageID: "m1", From: "me@example.com"}}))
	for _, c := range []struct {
		name, messageID string
		data            []byte
		want            bool
	}{
		{"same attachment", "m1", file, true},
		{"other attachment of the mail", "m1", other, false},
		{"same file in another mail", "m2", file, false},
		{"mail without an ID", "", file, false},
	} {
		if got := must(a.MailFileImported(ctx, u, c.messageID, c.data)); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestLongFilenameKeepsWholeCharacters(t *testing.T) {
	a, u := newTestApp(t, nil)
	r := must(a.Import(context.Background(), u, "upload", "a"+strings.Repeat("ä", 150)+".png", receiptImage(162), ImportOptions{}))
	if r.Filename != "a"+strings.Repeat("ä", 119) {
		t.Fatalf("filename = %q", r.Filename)
	}
}

func receiptPDF(headerVersion, catalogVersion string) []byte {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "%%PDF-%s\n", headerVersion)
	var offsets []int
	writeObj := func(id int, body string) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", id, body)
	}
	ver := ""
	if catalogVersion != "" {
		ver = " /Version /" + catalogVersion
	}
	writeObj(1, fmt.Sprintf("<< /Type /Catalog%s /Pages 2 0 R >>", ver))
	writeObj(2, "<< /Type /Pages /Kids [3 0 R] /Count 1 >>")
	writeObj(3, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Resources << >> >>")
	xref := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 4\n0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size 4 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", xref)
	return buf.Bytes()
}

func TestCloseMonthWithPDFReceipts(t *testing.T) {
	cases := []struct {
		name           string
		pdfs           [][]byte
		wantReportPref string
	}{
		{"pdf 1.7", [][]byte{receiptPDF("1.7", "")}, "%PDF-1.7"},
		{"pdf 2.0 header", [][]byte{receiptPDF("2.0", "")}, "%PDF-2.0"},
		{"pdf 1.7 with 2.0 catalog", [][]byte{receiptPDF("1.7", "2.0")}, "%PDF-2.0"},
		{"mixed 1.7 and 2.0", [][]byte{receiptPDF("1.7", ""), receiptPDF("2.0", "")}, "%PDF-2.0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			a, u := newTestApp(t, nil)
			must(a.SaveSettings(ctx, u, Settings{CompanyName: "Muster GmbH", State: "BW", EmployeeName: "Max Muster", TaxModel: "A"}))
			for i, data := range tc.pdfs {
				r := must(a.Import(ctx, u, "upload", fmt.Sprintf("bon-%d.pdf", i+1), data, ImportOptions{}))
				if r.Mime != "application/pdf" || r.Pages != 1 {
					t.Fatalf("import[%d] = %+v", i, r)
				}
				must(a.CheckReceipt(ctx, u, r.ID, ReceiptInput{Date: fmt.Sprintf("2026-10-%02d", 5+i), Total: 850, Merchant: "REWE"}))
			}
			m := must(a.CloseMonth(ctx, u, "2026-10"))
			pdf, _ := must2(a.ReportFile(ctx, u, m.Reports[0].ID))
			if !bytes.HasPrefix(pdf, []byte(tc.wantReportPref)) {
				t.Fatalf("report prefix = %q, want %q", pdf[:min(len(pdf), 16)], tc.wantReportPref)
			}
		})
	}
}
