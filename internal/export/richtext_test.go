package export

import (
	"bytes"
	"compress/zlib"
	"io"
	"strings"
	"testing"

	"gioui.org/f32"

	"dot/internal/canvas"
	"dot/internal/document"
)

// Formatted text exports formatted: bold words in a bold face, bullets
// and checkboxes drawn, in PDF and SVG.
func TestRichTextExports(t *testing.T) {
	e := document.NewText(f32.Pt(50, 60), 14, document.Black, "**Bold** and *italic*\n- bullet\n[ ] task\n[x] done")
	e.SetAttr(document.RichAttr, "1")
	d := document.New()
	d.Pages[0].TopLayer().Items = []document.Item{e}
	var buf bytes.Buffer
	if err := PDF(&buf, d); err != nil {
		t.Fatal(err)
	}
	content := inflated(buf.Bytes())
	// Bold in Helvetica-Bold (F1), italic in Helvetica-Oblique (F2).
	word := func(w string) string { return "(" + pdfString(w) + ") Tj" } // as the PDF writes it
	if !strings.Contains(content, "/F1 14 Tf 1 0 0 -1 50 ") || !strings.Contains(content, word("Bold")) ||
		!strings.Contains(content, "/F2 14 Tf") || !strings.Contains(content, word("italic")) {
		var tx []string
		for _, l := range strings.Split(content, "\n") {
			if strings.Contains(l, "Tf") || strings.Contains(l, " re ") {
				tx = append(tx, l)
			}
		}
		t.Fatalf("the PDF lacks the bold or italic words:\n%s", strings.Join(tx, "\n"))
	}
	if strings.Contains(content, pdfString("**")) || strings.Contains(content, pdfString("[ ]")) {
		t.Fatal("the PDF shows the markers instead of the formatting")
	}
	svg, err := ItemsSVG([]document.Item{e})
	if err != nil {
		t.Fatal(err)
	}
	s := string(svg)
	for _, want := range []string{`font-weight="bold"`, `font-style="italic"`, "<circle", "<rect", "<polyline", "line-through", ">Bold<"} {
		if !strings.Contains(s, want) {
			t.Errorf("the SVG lacks %s", want)
		}
	}
	if strings.Contains(s, "**") || strings.Contains(s, "[ ]") {
		t.Error("the SVG shows the markers instead of the formatting")
	}
}

// The Markdown extras export as their styles: code in Courier/Mono, links
// in accent with an underline, and strikethrough drawn (and no markers).
func TestRichExtrasExports(t *testing.T) {
	url := "https://example.com"
	e := document.NewText(f32.Pt(50, 60), 14, document.Black, "~~gone~~ `code` [site]("+url+") __under__")
	e.SetAttr(document.RichAttr, "1")
	d := document.New()
	d.Pages[0].TopLayer().Items = []document.Item{e}
	var buf bytes.Buffer
	if err := PDF(&buf, d); err != nil {
		t.Fatal(err)
	}
	content := inflated(buf.Bytes())
	word := func(w string) string { return "(" + pdfString(w) + ") Tj" }
	for _, w := range []string{"gone", "code", "site", "under"} {
		if !strings.Contains(content, word(w)) {
			t.Fatalf("the PDF lacks the word %q", w)
		}
	}
	if !strings.Contains(content, "/F8 14 Tf") { // Courier, for inline code
		t.Error("the PDF does not set inline code in the Mono/Courier face")
	}
	if strings.Contains(content, pdfString("~~")) || strings.Contains(content, pdfString("`")) || strings.Contains(content, pdfString("](")) || strings.Contains(content, pdfString("__")) {
		t.Error("the PDF shows markdown markers")
	}
	svg, err := ItemsSVG([]document.Item{e})
	if err != nil {
		t.Fatal(err)
	}
	s := string(svg)
	for _, want := range []string{`font-family="Mono"`, `text-decoration="line-through"`, `text-decoration="underline"`, ">code<", ">site<", ">gone<", ">under<"} {
		if !strings.Contains(s, want) {
			t.Errorf("the SVG lacks %s", want)
		}
	}
	if strings.Contains(s, "~~") || strings.Contains(s, "](http") || strings.Contains(s, "`code`") || strings.Contains(s, "__") {
		t.Error("the SVG shows markdown markers")
	}
}

// inflated is every compressed stream in a PDF, unpacked.
func inflated(pdf []byte) string {
	var out strings.Builder
	for rest := pdf; ; {
		i := bytes.Index(rest, []byte("stream\n"))
		if i < 0 {
			break
		}
		rest = rest[i+len("stream\n"):]
		j := bytes.Index(rest, []byte("\nendstream"))
		if j < 0 {
			break
		}
		if r, err := zlib.NewReader(bytes.NewReader(rest[:j])); err == nil {
			b, _ := io.ReadAll(r)
			out.Write(b)
		}
		rest = rest[j+len("\nendstream"):] // past it: "endstream" ends in "stream" too
	}
	return out.String()
}

// A table exports as its lines and its cells' text.
func TestTableExports(t *testing.T) {
	d := document.New()
	tb := document.NewTable(2, 2, 12)
	tb.Cells[0][0], tb.Cells[1][1] = "Head", "cell"
	d.Pages[0].TopLayer().Items = canvas.BuildTable(tb, f32.Pt(50, 50), document.White, "g1")
	var buf bytes.Buffer
	if err := PDF(&buf, d); err != nil {
		t.Fatal(err)
	}
	content := inflated(buf.Bytes())
	if !strings.Contains(content, "("+pdfString("Head")+") Tj") || !strings.Contains(content, "("+pdfString("cell")+") Tj") {
		t.Fatal("the PDF lacks the table's text")
	}
}
