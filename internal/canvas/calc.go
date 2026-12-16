package canvas

import (
	"strings"

	"gioui.org/f32"

	"dot/internal/document"
	"dot/internal/plot"
)

// PreviewEval inspects the active text editor (selected snippet, or current
// line around the caret) and returns an evaluated answer when it contains a
// non-trivial math expression or unit conversion.
func (c *Canvas) PreviewEval() (result string, hasEq bool, ok bool) {
	if c.editing == nil {
		return "", false, false
	}
	res, _, _, _, hasSel, found := c.evalEditor()
	if !found {
		return "", false, false
	}
	_ = hasSel
	return res.Formatted, res.HasEquals, true
}

// ApplyEval inserts or appends the evaluated answer in the active text editor,
// or evaluates the currently selected text box when not editing.
func (c *Canvas) ApplyEval() bool {
	if c.editing == nil {
		return c.EvalSelection()
	}
	if c.ReadOnly {
		return false
	}
	res, r, from, to, _, found := c.evalEditor()
	if !found {
		return false
	}
	repl := []rune(plot.ApplyToLine(string(r[from:to]), res))
	out := make([]rune, 0, len(r)-(to-from)+len(repl))
	out = append(out, r[:from]...)
	out = append(out, repl...)
	out = append(out, r[to:]...)
	c.editor.SetText(string(out))
	caret := from + len(repl)
	c.editor.SetCaret(caret, caret)
	c.editing.focus = true
	return true
}

func (c *Canvas) evalEditor() (res plot.EvalResult, runes []rune, from, to int, hasSel, ok bool) {
	r := []rune(c.editor.Text())
	s, e := c.editor.Selection()
	if s > e {
		s, e = e, s
	}
	s, e = max(0, min(s, len(r))), max(0, min(e, len(r)))

	if s != e {
		lineStart := s
		for lineStart > 0 && r[lineStart-1] != '\n' {
			lineStart--
		}
		var prefixLines []string
		if lineStart > 0 {
			prefixLines = strings.Split(string(r[:lineStart-1]), "\n")
		}
		res, ok := plot.EvalSnippet(prefixLines, string(r[s:e]))
		return res, r, s, e, true, ok
	}

	lineStart := s
	for lineStart > 0 && r[lineStart-1] != '\n' {
		lineStart--
	}
	lineEnd := s
	for lineEnd < len(r) && r[lineEnd] != '\n' {
		lineEnd++
	}
	lines := strings.Split(string(r[:lineEnd]), "\n")
	res, ok = plot.EvalLineAt(lines, len(lines)-1)
	return res, r, lineStart, lineEnd, false, ok
}

// SelectionEval reports whether a single unlocked text box is selected and has
// an evaluable expression or unit conversion, returning a short action label.
func (c *Canvas) SelectionEval() (label string, ok bool) {
	el, _, _, _, ok := c.evalSelectedText()
	if !ok {
		return "", false
	}
	return el, true
}

// EvalSelection evaluates the selected text box in place in one undo step.
func (c *Canvas) EvalSelection() bool {
	_, updated, si, r, ok := c.evalSelectedText()
	if !ok || c.ReadOnly {
		return false
	}
	c.bake()
	n := r.Clone()
	n.SetText(updated)
	fontAttr := r.Attr("font")
	sz := r.Float("size")
	if r.Attr("inkBg") != "" {
		oldW, oldH := measureText(fontAttr, sz, r.Text())
		mid := f32.Pt(r.Float("x")+oldW/2, r.Float("y")+oldH/2)
		p := centredAt(mid, fontAttr, sz, updated)
		n.SetAttr("x", document.FormatNum(p.X))
		n.SetAttr("y", document.FormatNum(p.Y))
	} else if w := r.Float("inkWidth"); w > 0 {
		_, oldH := measureWrapped(fontAttr, sz, r.Text(), w)
		_, newH := measureWrapped(fontAttr, sz, updated, w)
		cy := r.Float("y") + oldH/2
		n.SetAttr("y", document.FormatNum(cy-newH/2))
	}
	page := c.sel.page
	c.History.Do(c.Doc, &document.Splice{Page: page, Layer: si.layer, Old: r, New: []document.Item{n}})
	c.sel = newSelection(page, []selItem{{si.layer, n}})
	return true
}

func (c *Canvas) evalSelectedText() (label, updated string, si selItem, r *document.RawElement, ok bool) {
	if c.ReadOnly || c.sel == nil || len(c.sel.items) != 1 {
		return "", "", selItem{}, nil, false
	}
	si = c.sel.items[0]
	el, ok := si.item.(*document.RawElement)
	if !ok || el.Name != "text" || document.IsLocked(el) {
		return "", "", selItem{}, nil, false
	}
	updated, label, ok = plot.EvalDocumentText(el.Text())
	if !ok {
		return "", "", selItem{}, nil, false
	}
	return label, updated, si, el, true
}
