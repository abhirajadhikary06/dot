package export

import (
	"bytes"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gioui.org/f32"

	"dot/internal/document"
	"dot/internal/pdf"
)

func sample() *document.Document {
	d := document.New()
	p := d.Pages[0]
	l := p.TopLayer()
	l.Items = append(l.Items,
		&document.Stroke{Tool: document.ToolPen, Color: document.Black, Width: 2,
			Points: []f32.Point{f32.Pt(80, 120), f32.Pt(200, 160), f32.Pt(320, 120)}, Widths: []float32{0.5, 3, 0.5}},
		&document.Stroke{Tool: document.ToolHighlighter, Color: document.White, Width: 10,
			Points: []f32.Point{f32.Pt(80, 200), f32.Pt(320, 200)}},
		document.NewText(f32.Pt(80, 240), 18, document.Black, "Hello (dot!) é"),
	)
	return d
}

// EXPORT_DIR=/tmp/x go test ./internal/export writes files to inspect.
func TestPDF(t *testing.T) {
	var buf bytes.Buffer
	d := sample()
	if path := os.Getenv("XOPP_FILE"); path != "" {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		if d, err = document.Load(f); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
	if err := PDF(&buf, d); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(buf.Bytes(), []byte("%PDF-1.4")) || !bytes.Contains(buf.Bytes(), []byte("%%EOF")) {
		t.Fatal("not a PDF")
	}
	if dir := os.Getenv("EXPORT_DIR"); dir != "" {
		os.WriteFile(filepath.Join(dir, "out.pdf"), buf.Bytes(), 0o644)
	}
}

func TestPNG(t *testing.T) {
	var buf bytes.Buffer
	if err := PNG(&buf, sample().Pages[0], 1); err != nil {
		t.Skip("no headless GPU:", err)
	}
	if dir := os.Getenv("EXPORT_DIR"); dir != "" {
		os.WriteFile(filepath.Join(dir, "out.png"), buf.Bytes(), 0o644)
	}
}

// A translucent stroke is filled as its outline, not stroked: viewers
// darken every place a translucent stroked path overlaps itself.
func TestHighlighterOutline(t *testing.T) {
	s := &document.Stroke{Tool: document.ToolHighlighter, Color: color.NRGBA{R: 255, A: 0x7f}, Width: 10,
		Points: []f32.Point{f32.Pt(0, 0), f32.Pt(30, 0), f32.Pt(30, 30), f32.Pt(0, -10)}, Widths: []float32{6, 10, 14, 8}}
	var b bytes.Buffer
	strokePath(&b, s, &resources{alpha: map[uint8]string{}})
	if out := b.String(); strings.Contains(out, " S\n") || !strings.Contains(out, "f\n") {
		t.Fatalf("highlighter not written as one fill:\n%s", out)
	}
	if len(outline(s)) < 2 {
		t.Fatal("outline has no chunks/joints")
	}
}

func TestFinalPDFRotatedPage(t *testing.T) {
	// Build a 1-page portrait source PDF.
	var srcBuf bytes.Buffer
	srcDoc := sample()
	if err := PDF(&srcBuf, srcDoc); err != nil {
		t.Fatal(err)
	}
	srcPath := filepath.Join(t.TempDir(), "src.pdf")
	if err := os.WriteFile(srcPath, srcBuf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	sizes, err := pdf.PageSizes(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	d := document.NewPDFDocument(srcPath, sizes)
	p := d.Pages[0]
	origW, origH := p.Width, p.Height
	// Simulate 90 deg CW page rotation.
	p.Width, p.Height = origH, origW
	p.Background.Rotate = 90
	p.TopLayer().Items = append(p.TopLayer().Items,
		&document.Stroke{Tool: document.ToolPen, Color: document.Black, Width: 2, Points: []f32.Point{f32.Pt(20, 20), f32.Pt(100, 40)}},
	)
	var out bytes.Buffer
	if err := FinalPDF(&out, d); err != nil {
		t.Fatalf("FinalPDF rotated: %v", err)
	}
	outPath := filepath.Join(t.TempDir(), "out.pdf")
	if err := os.WriteFile(outPath, out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	outSizes, err := pdf.PageSizes(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(outSizes) != 1 {
		t.Fatalf("got %d pages, want 1", len(outSizes))
	}
	if outSizes[0][0] < outSizes[0][1] {
		t.Fatalf("expected rotated landscape size, got %v", outSizes[0])
	}
}
