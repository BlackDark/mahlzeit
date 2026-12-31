// Package export renders the monthly report and receipt previews with Typst.
package export

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Typst runs the Typst CLI with a deadline, fixed templates and no network.
type Typst struct {
	Bin     string
	FontDir string
}

const compileTimeout = 60 * time.Second

// render compiles main.typ among files and returns the output: the whole
// document as "pdf", or its first page as "png" at ppi. Typst defaults to PDF
// 1.7 and rejects embedded PDF 2.0 inputs (header or catalog /Version), so PDF
// builds retry once at 2.0 on that error.
func (t *Typst) render(ctx context.Context, files map[string][]byte, format string, ppi int) ([]byte, error) {
	dir, err := os.MkdirTemp("", "typst-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
			return nil, err
		}
	}
	out := filepath.Join(dir, "out."+format)
	err = t.compile(ctx, dir, out, format, ppi, "")
	if format == "pdf" && isPDFVersionTooHigh(err) {
		err = t.compile(ctx, dir, out, format, ppi, "2.0")
	}
	if err != nil {
		return nil, err
	}
	return os.ReadFile(out)
}

func isPDFVersionTooHigh(err error) bool {
	ce, ok := errors.AsType[*CompileError](err)
	return ok && strings.Contains(ce.Output, "the version of the PDF is too high")
}

func (t *Typst) compile(ctx context.Context, dir, out, format string, ppi int, pdfStandard string) error {
	ctx, cancel := context.WithTimeout(ctx, compileTimeout)
	defer cancel()
	args := []string{"compile", "--root", dir, "--format", format}
	if t.FontDir != "" {
		args = append(args, "--font-path", t.FontDir, "--ignore-system-fonts")
	}
	if format == "png" {
		args = append(args, "--ppi", strconv.Itoa(ppi), "--pages", "1")
	}
	if pdfStandard != "" {
		args = append(args, "--pdf-standard", pdfStandard)
	}
	args = append(args, filepath.Join(dir, "main.typ"), out)
	cmd := exec.CommandContext(ctx, t.Bin, args...)
	cmd.Env = []string{"TYPST_PACKAGE_PATH=" + filepath.Join(dir, ".no-packages"), "HOME=" + dir}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("typst: timeout")
		}
		return &CompileError{Output: stderr.String()}
	}
	return nil
}

// CompileError carries Typst's diagnostics.
type CompileError struct{ Output string }

func (e *CompileError) Error() string { return "typst: " + e.Output }

var pageHint = regexp.MustCompile(`only has (\d+) page`)

// PDFInfo probes a PDF with Typst: it returns the page count or an error
// for encrypted, malformed or unsupported files.
func (t *Typst) PDFInfo(ctx context.Context, pdf []byte) (int, error) {
	const beyondLastPage = 100000
	src := fmt.Sprintf("#set page(width: auto, height: auto, margin: 0pt)\n#image(\"in.pdf\", page: %d)\n", beyondLastPage)
	_, err := t.render(ctx, map[string][]byte{"in.pdf": pdf, "main.typ": []byte(src)}, "pdf", 0)
	if ce, ok := errors.AsType[*CompileError](err); ok {
		if m := pageHint.FindStringSubmatch(ce.Output); m != nil {
			return strconv.Atoi(m[1])
		}
		return 0, fmt.Errorf("unreadable PDF")
	}
	if err != nil {
		return 0, err
	}
	return beyondLastPage, nil
}

// Preview renders the first page of an image or PDF as a PNG of the given
// width in points. Rendering strips metadata such as EXIF/GPS.
func (t *Typst) Preview(ctx context.Context, file []byte, ext string, widthPt int) ([]byte, error) {
	return t.renderFile(ctx, file, ext, widthPt, 96)
}

func (t *Typst) renderFile(ctx context.Context, file []byte, ext string, widthPt, ppi int) ([]byte, error) {
	name := "in" + ext
	page := ""
	if ext == ".pdf" {
		page = ", page: 1"
	}
	src := fmt.Sprintf("#set page(width: auto, height: auto, margin: 0pt)\n#image(%q, width: %dpt%s)\n", name, widthPt, page)
	return t.render(ctx, map[string][]byte{name: file, "main.typ": []byte(src)}, "png", ppi)
}

// DataReceiptPreview renders the data receipt page of a canonical record as
// a PNG of the given width in points.
func (t *Typst) DataReceiptPreview(ctx context.Context, record []byte, widthPt int) ([]byte, error) {
	tpl, err := templates.ReadFile("templates/datareceipt.typ")
	if err != nil {
		return nil, err
	}
	src := fmt.Sprintf("#import \"datareceipt.typ\": data-receipt\n#set page(width: %dpt, height: auto, margin: 10pt)\n#set text(font: \"Inter\", lang: \"de\")\n#data-receipt(json(\"in.json\"))\n", widthPt)
	return t.render(ctx, map[string][]byte{"datareceipt.typ": tpl, "in.json": record, "main.typ": []byte(src)}, "png", 96)
}
