package canvas

import (
	"testing"

	"gioui.org/f32"
	"gioui.org/widget/material"

	"dot/internal/document"
	"dot/internal/input"
)

func newTestCanvas(t *testing.T) *Canvas {
	t.Helper()
	doc := document.New()
	hist := &document.History{}
	in := input.NewProvider()
	th := material.NewTheme()
	th.Shaper = Shaper()
	return New(doc, hist, in, th)
}

func TestCanvasPreviewAndApplyEval(t *testing.T) {
	c := newTestCanvas(t)
	c.startText(c.Doc.Pages[0], f32.Pt(100, 100))

	// Typing "2*sin(pi/6) =" previews "1" with hasEq=true and applies cleanly.
	c.editor.SetText("2*sin(pi/6) =")
	c.editor.SetCaret(13, 13)
	res, hasEq, ok := c.PreviewEval()
	if !ok || !hasEq || res != "1" {
		t.Fatalf("PreviewEval = (%q, %v, %v), want (\"1\", true, true)", res, hasEq, ok)
	}
	if !c.ApplyEval() {
		t.Fatal("ApplyEval failed")
	}
	if got := c.editor.Text(); got != "2*sin(pi/6) = 1" {
		t.Fatalf("editor text = %q, want %q", got, "2*sin(pi/6) = 1")
	}
	// Already evaluated: preview disappears.
	if _, _, ok := c.PreviewEval(); ok {
		t.Fatal("expected PreviewEval=false after evaluation")
	}

	// Highlighted snippet inside a sentence.
	c.editor.SetText("Distance is 5 km to mi roughly.")
	// Highlight "5 km to mi" (indices 12..22).
	c.editor.SetCaret(12, 22)
	res, hasEq, ok = c.PreviewEval()
	if !ok || hasEq || res != "3.106855961 mi" {
		t.Fatalf("snippet PreviewEval = (%q, %v, %v)", res, hasEq, ok)
	}
	if !c.ApplyEval() {
		t.Fatal("snippet ApplyEval failed")
	}
	if got := c.editor.Text(); got != "Distance is 5 km to mi = 3.106855961 mi roughly." {
		t.Fatalf("snippet text = %q", got)
	}

	// Multi-line variables in editor.
	c.editor.SetText("r = 5\narea = pi * r^2 =")
	n := len([]rune(c.editor.Text()))
	c.editor.SetCaret(n, n)
	if !c.ApplyEval() {
		t.Fatal("multi-line ApplyEval failed")
	}
	if got := c.editor.Text(); got != "r = 5\narea = pi * r^2 = 78.53981634" {
		t.Fatalf("multi-line text = %q", got)
	}
}

func TestCanvasSelectionEvalAndUndo(t *testing.T) {
	c := newTestCanvas(t)
	page := c.Doc.Pages[0]
	layer := page.TopLayer()
	el := document.NewText(f32.Pt(80, 120), 14, document.Black, "10 m/s to km/h")
	c.History.Do(c.Doc, &document.AddItem{Page: page, Layer: layer, Item: el})

	c.sel = newSelection(page, []selItem{{layer, el}})
	lbl, ok := c.SelectionEval()
	if !ok || lbl != "= 36 km/h" {
		t.Fatalf("SelectionEval = (%q, %v), want (\"= 36 km/h\", true)", lbl, ok)
	}
	if !c.EvalSelection() {
		t.Fatal("EvalSelection failed")
	}
	gotEl := c.sel.items[0].item.(*document.RawElement)
	if gotEl.Text() != "10 m/s to km/h = 36 km/h" {
		t.Fatalf("evaluated text = %q", gotEl.Text())
	}
	if _, ok := c.SelectionEval(); ok {
		t.Fatal("expected SelectionEval=false after evaluation")
	}

	// Undo restores the original text.
	c.History.Undo(c.Doc)
	if el.Text() != "10 m/s to km/h" {
		t.Fatalf("after undo = %q", el.Text())
	}
}
