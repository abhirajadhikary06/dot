package canvas

import (
	"testing"

	"dot/internal/document"
)

// Pasting text uses the default text style, not just its size and colour.
func TestInsertTextUsesDefaultStyle(t *testing.T) {
	c := newTestCanvas(t)
	c.tops = []float32{0}
	c.TextFont, c.TextBold, c.TextItalic, c.TextSize = "Caveat", true, true, 24
	c.InsertText("hello")
	var got *document.RawElement
	for _, l := range c.Doc.Pages[0].Layers {
		for _, it := range l.Items {
			if r, ok := it.(*document.RawElement); ok && r.Name == "text" {
				got = r
			}
		}
	}
	if got == nil {
		t.Fatal("pasted text wasn't added")
	}
	if got.Attr("font") != "Caveat Bold Italic" || got.Float("size") != 24 || got.Text() != "hello" {
		t.Fatalf("got font %q size %v text %q", got.Attr("font"), got.Float("size"), got.Text())
	}
}
