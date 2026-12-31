package export

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blackdark/mahlzeit/internal/calc"
	"github.com/blackdark/mahlzeit/internal/rates"
)

// newLoggedTypst wraps the real Typst binary so tests verify both real PDF
// output and how many compiles ran.
func newLoggedTypst(t *testing.T) (*Typst, func() []string) {
	t.Helper()
	dir := t.TempDir()
	fonts := filepath.Join(dir, "fonts")
	if err := ExtractFonts(fonts); err != nil {
		t.Fatal(err)
	}
	bin := os.Getenv("MAHLZEIT_TYPST")
	if bin == "" {
		bin = "typst"
	}
	realBin, err := exec.LookPath(bin)
	if err != nil {
		t.Fatalf("typst binary %q: %v", bin, err)
	}
	logPath := filepath.Join(dir, "calls.log")
	wrapper := filepath.Join(dir, "typst-wrap.sh")
	script := fmt.Sprintf("#!/bin/sh\nprintf '%%s\\n' \"$*\" >> %q\nexec %q \"$@\"\n", logPath, realBin)
	if err := os.WriteFile(wrapper, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	takeCalls := func() []string {
		b, err := os.ReadFile(logPath)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Truncate(logPath, 0); err != nil {
			t.Fatal(err)
		}
		text := strings.TrimSpace(string(b))
		if text == "" {
			return nil
		}
		return strings.Split(text, "\n")
	}
	return &Typst{Bin: wrapper, FontDir: fonts}, takeCalls
}

// makePDF builds a minimal valid PDF with the given header version (e.g. "1.7"
// or "2.0"), optional catalog /Version entry, and page count.
func makePDF(headerVersion, catalogVersion string, pages int) []byte {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "%%PDF-%s\n", headerVersion)

	offsets := make([]int, 0, 2+pages)
	writeObj := func(id int, body string) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", id, body)
	}

	versionEntry := ""
	if catalogVersion != "" {
		versionEntry = " /Version /" + catalogVersion
	}
	writeObj(1, fmt.Sprintf("<< /Type /Catalog%s /Pages 2 0 R >>", versionEntry))

	kids := make([]string, pages)
	for i := range pages {
		kids[i] = fmt.Sprintf("%d 0 R", 3+i)
	}
	writeObj(2, fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), pages))

	for i := range pages {
		writeObj(3+i, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Resources << >> >>")
	}

	xrefOffset := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n", len(offsets)+1)
	buf.WriteString("0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xrefOffset)
	return buf.Bytes()
}

func testSnapshot(receiptPages ...int) Snapshot {
	ids := make([]int64, len(receiptPages))
	receipts := make([]SnapReceipt, len(receiptPages))
	for i, pages := range receiptPages {
		id := int64(i + 1)
		ids[i] = id
		receipts[i] = SnapReceipt{
			ID:       id,
			Number:   fmt.Sprintf("B-2026-%04d", id),
			Date:     "2026-10-05",
			Merchant: "REWE",
			Total:    850,
			Filename: fmt.Sprintf("receipt-%d.pdf", id),
			Mime:     "application/pdf",
			Pages:    pages,
			SHA256:   strings.Repeat("a", 64),
			Appended: true,
		}
	}
	return Snapshot{
		Version:      1,
		Month:        "2026-10",
		GeneratedAt:  "02.11.2026 09:00",
		Company:      SnapshotCompany{Name: "Muster GmbH", Address: "Musterstr. 1", State: "BW"},
		EmployeeName: "Max Muster",
		Result: calc.Result{
			Month:    "2026-10",
			Model:    "A",
			DayLimit: 15,
			Values:   &rates.Values{Year: 2026, Breakfast: 237, Lunch: 457, Dinner: 457, TopUp: 310, Source: "test"},
			Days: []calc.Day{{
				Date:       "2026-10-05",
				ReceiptIDs: ids,
				Total:      850,
				Allowance:  767,
				TaxFree:    310,
				Taxable:    457,
				Counted:    true,
				Warnings:   []string{},
			}},
			Totals: calc.Totals{
				Days:      1,
				Receipts:  850,
				Allowance: 767,
				TaxFree:   310,
				Taxable:   457,
			},
			Blockers: []string{},
		},
		Receipts: receipts,
	}
}

func TestPDFVersions(t *testing.T) {
	ctx := context.Background()
	typst, takeCalls := newLoggedTypst(t)

	type pdfInput struct {
		data  []byte
		pages int
	}
	cases := []struct {
		name           string
		pdfs           []pdfInput
		wantReportPref string
		wantRenderRuns int
	}{
		{"pdf 1.4", []pdfInput{{makePDF("1.4", "", 1), 1}}, "%PDF-1.7", 1},
		{"pdf 1.7", []pdfInput{{makePDF("1.7", "", 2), 2}}, "%PDF-1.7", 1},
		{"pdf 2.0 header", []pdfInput{{makePDF("2.0", "", 2), 2}}, "%PDF-2.0", 2},
		{"pdf 1.7 header with 2.0 catalog", []pdfInput{{makePDF("1.7", "2.0", 2), 2}}, "%PDF-2.0", 2},
		{"mixed 1.7 and 2.0", []pdfInput{{makePDF("1.7", "", 1), 1}, {makePDF("2.0", "", 2), 2}}, "%PDF-2.0", 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := map[int64][]byte{}
			var pageCounts []int
			totalReceiptPages := 0
			for i, in := range tc.pdfs {
				n, err := typst.PDFInfo(ctx, in.data)
				if err != nil {
					t.Fatalf("PDFInfo[%d]: %v", i, err)
				}
				if n != in.pages {
					t.Fatalf("PDFInfo[%d] pages = %d, want %d", i, n, in.pages)
				}
				probeCalls := takeCalls()
				if len(probeCalls) != 1 {
					t.Fatalf("PDFInfo[%d] calls = %q, want 1", i, probeCalls)
				}

				png, err := typst.Preview(ctx, in.data, ".pdf", 600)
				if err != nil {
					t.Fatalf("Preview[%d]: %v", i, err)
				}
				if !bytes.HasPrefix(png, []byte("\x89PNG\r\n\x1a\n")) {
					t.Fatalf("Preview[%d] did not return PNG", i)
				}
				takeCalls()

				files[int64(i+1)] = in.data
				pageCounts = append(pageCounts, in.pages)
				totalReceiptPages += in.pages
			}

			report, err := RenderMonth(ctx, typst, testSnapshot(pageCounts...), files)
			if err != nil {
				t.Fatalf("RenderMonth: %v", err)
			}
			renderCalls := takeCalls()
			if len(renderCalls) != tc.wantRenderRuns {
				t.Fatalf("RenderMonth calls = %d (%q), want %d", len(renderCalls), renderCalls, tc.wantRenderRuns)
			}
			if !bytes.HasPrefix(report, []byte(tc.wantReportPref)) {
				t.Fatalf("report prefix = %q, want %q", report[:min(len(report), 16)], tc.wantReportPref)
			}
			if gotPages, err := typst.PDFInfo(ctx, report); err != nil || gotPages != 1+totalReceiptPages {
				t.Fatalf("report pages = %d, err = %v, want %d", gotPages, err, 1+totalReceiptPages)
			}
			takeCalls()
		})
	}
}
