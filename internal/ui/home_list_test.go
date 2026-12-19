package ui

import (
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"dot/internal/document"
)

// Home list view puts one notebook on each row, and the arrow keys move
// between rows just like the card grid.
func TestHomeListView(t *testing.T) {
	k := newKeyApp(t, document.New())
	a := k.App
	dir := t.TempDir()
	a.cfg.SaveDir, a.results = dir, make(chan func(), 64)
	a.cfg.HomeList = true
	for i, name := range []string{"A", "B", "C"} {
		a.saveNow(filepath.Join(dir, name+".dott"))
		at := time.Now().Add(-time.Duration(i) * time.Minute)
		os.Chtimes(filepath.Join(dir, name+".dott"), at, at)
	}
	a.path = ""
	a.home = true
	h := &a.homeUI
	frame := func() {
		var ops op.Ops
		a.drainResults()
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now(),
			Constraints: layout.Exact(image.Pt(620, 500)), Source: k.r.Source()}
		a.handleKeys(gtx)
		a.homeClicks(gtx)
		a.homeView(gtx)
		k.r.Frame(&ops)
	}
	a.scanNotes()
	for i := 0; i < 100 && len(h.all) < 3; i++ {
		frame()
		time.Sleep(10 * time.Millisecond)
	}
	frame()
	if len(h.sel.grid) != 3 {
		t.Fatalf("got %d rows for 3 notebooks: %v", len(h.sel.grid), h.sel.grid)
	}
	seen := map[string]bool{}
	for _, row := range h.sel.grid {
		if len(row) != 1 {
			t.Fatalf("list row has %d notebooks: %v", len(row), row)
		}
		seen[row[0]] = true
	}
	for _, n := range h.all {
		if !seen[n.path] {
			t.Errorf("%s missing from list rows", n.path)
		}
	}
	k.r.Queue(key.Event{Name: key.NameDownArrow, State: key.Press})
	frame()
	first := h.sel.path
	if first == "" {
		t.Fatal("down arrow picked nothing")
	}
	k.r.Queue(key.Event{Name: key.NameDownArrow, State: key.Press})
	frame()
	if h.sel.path == "" || h.sel.path == first {
		t.Fatalf("down arrow stayed on %q", h.sel.path)
	}
}
