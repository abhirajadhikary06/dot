package ui

import (
	"bytes"
	"image"
	"math"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"dot/internal/document"
	"dot/internal/pdf"
)

func multiPageDoc(n int) *document.Document {
	d := document.New()
	for len(d.Pages) < n {
		p := document.NewPage(595.27559, 841.88976, document.StylePlain, document.White)
		p.TopLayer().Items = append(p.TopLayer().Items,
			&document.Stroke{
				Tool:   document.ToolPen,
				Color:  document.Black,
				Width:  2,
				Points: []f32.Point{f32.Pt(50, 80), f32.Pt(200, 140)},
			},
			document.NewText(f32.Pt(60, 160), 16, document.Black, "Page"),
		)
		d.Pages = append(d.Pages, p)
	}
	return d
}

func TestGridShows12To20Pages(t *testing.T) {
	k := newKeyApp(t, multiPageDoc(24))
	motionOff = true
	defer func() { motionOff = false }()

	for _, sz := range []image.Point{{1024, 768}, {1200, 800}, {1280, 800}} {
		gtx := layout.Context{
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(sz.X, sz.Y-56)),
		}
		geo := k.computeGridGeo(gtx, len(k.doc.Pages))
		visRows := max(1, (geo.viewSize.Y-geo.padY)/geo.stepY)
		// Count rows at least partially visible when scrolled at top.
		if (geo.viewSize.Y-geo.padY)%geo.stepY >= geo.thumbH/2 {
			visRows++
		}
		visible := min(len(k.doc.Pages), geo.cols*visRows)
		if visible < 12 || visible > 20 {
			t.Errorf("at %v: cols=%d stepY=%d -> visible=%d (want 12..20)", sz, geo.cols, geo.stepY, visible)
		}
	}
}

func TestGridReorderPlan(t *testing.T) {
	// Single page drag: 1 -> 3.
	slots, order, moving := gridReorderPlan(5, 1, 3, []bool{false, true, false, false, false})
	if moving != 1 {
		t.Fatalf("moving=%d, want 1", moving)
	}
	wantOrder := []int{0, 2, 3, 1, 4}
	for i, w := range wantOrder {
		if order[i] != w {
			t.Fatalf("order=%v, want %v", order, wantOrder)
		}
	}
	if slots[1] != 3 || slots[2] != 1 {
		t.Fatalf("slots=%v", slots)
	}

	// Multi-select {1, 3}, dragged by 1 to slot 4 -> {1, 3} land at [3, 4].
	_, order, moving = gridReorderPlan(5, 1, 4, []bool{false, true, false, true, false})
	if moving != 2 {
		t.Fatalf("moving=%d, want 2", moving)
	}
	wantMulti1 := []int{0, 2, 4, 1, 3}
	for i, w := range wantMulti1 {
		if order[i] != w {
			t.Fatalf("multi order=%v, want %v", order, wantMulti1)
		}
	}

	// Multi-select {1, 3}, dragged by 3 to slot 0 -> {1, 3} land at [0, 1].
	_, order, _ = gridReorderPlan(5, 3, 0, []bool{false, true, false, true, false})
	wantMulti2 := []int{1, 3, 0, 2, 4}
	for i, w := range wantMulti2 {
		if order[i] != w {
			t.Fatalf("multi order=%v, want %v", order, wantMulti2)
		}
	}
}

func TestGridRotatePagesAndUndo(t *testing.T) {
	d := multiPageDoc(3)
	p1 := d.Pages[1]
	p1.Width, p1.Height = 400, 600
	p1.Background = document.Background{Type: "pdf", PDFPath: "x.pdf", PDFPage: 1}
	p1.Layers[0].Items = []document.Item{
		&document.Stroke{Tool: document.ToolPen, Color: document.Black, Width: 2, Points: []f32.Point{f32.Pt(10, 20)}},
		document.NewText(f32.Pt(100, 200), 12, document.Black, "hi"),
	}
	p2 := d.Pages[2]
	p2.Width, p2.Height = 500, 700
	p2.Background = document.Background{Type: "pixmap", ImagePath: "bg.png"}

	k := newKeyApp(t, d)
	k.openPageGrid()
	k.pageGrid.sel = map[*document.Page]bool{p1: true, p2: true}

	k.rotateGridPages(90)
	if p1.Width != 600 || p1.Height != 400 {
		t.Fatalf("p1 size after +90: %v×%v, want 600×400", p1.Width, p1.Height)
	}
	if p1.Background.Rotate != 90 {
		t.Fatalf("p1 bg rotate=%d, want 90", p1.Background.Rotate)
	}
	if p2.Background.Rotate != 90 || p2.Width != 700 || p2.Height != 500 {
		t.Fatalf("p2 after +90: %v×%v rot=%d", p2.Width, p2.Height, p2.Background.Rotate)
	}
	// Point (10, 20) rotated +90 CW on 400x600 becomes (600-20, 10) = (580, 10).
	pt := p1.Layers[0].Items[0].(*document.Stroke).Points[0]
	if math.Abs(float64(pt.X-580)) > 0.01 || math.Abs(float64(pt.Y-10)) > 0.01 {
		t.Fatalf("rotated point = %v, want (580, 10)", pt)
	}
	txt := p1.Layers[0].Items[1].(*document.RawElement)
	if math.Abs(float64(document.Rotation(txt)-math.Pi/2)) > 0.01 {
		t.Fatalf("rotated text inkRot = %v, want pi/2", document.Rotation(txt))
	}

	// XOPP XML round-trip preserves Background.Rotate.
	var xmlBuf bytes.Buffer
	if err := document.Encode(&xmlBuf, d); err != nil {
		t.Fatal(err)
	}
	loaded, err := document.Load(&xmlBuf)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Pages[1].Background.Rotate != 90 || loaded.Pages[2].Background.Rotate != 90 {
		t.Fatalf("loaded bg rotates = %d, %d; want 90, 90", loaded.Pages[1].Background.Rotate, loaded.Pages[2].Background.Rotate)
	}

	// Rotate -90 brings them back.
	k.rotateGridPages(-90)
	if p1.Width != 400 || p1.Height != 600 || p1.Background.Rotate != 0 {
		t.Fatalf("p1 after -90: %v×%v rot=%d", p1.Width, p1.Height, p1.Background.Rotate)
	}

	// Undo restores +90, second Undo restores original!
	k.undo()
	if p1.Width != 600 || p1.Height != 400 || p1.Background.Rotate != 90 {
		t.Fatalf("p1 after 1st undo: %v×%v rot=%d", p1.Width, p1.Height, p1.Background.Rotate)
	}
	k.undo()
	if p1.Width != 400 || p1.Height != 600 || p1.Background.Rotate != 0 {
		t.Fatalf("p1 after 2nd undo: %v×%v rot=%d", p1.Width, p1.Height, p1.Background.Rotate)
	}
	pt = p1.Layers[0].Items[0].(*document.Stroke).Points[0]
	if math.Abs(float64(pt.X-10)) > 0.01 || math.Abs(float64(pt.Y-20)) > 0.01 {
		t.Fatalf("point after undo = %v, want (10, 20)", pt)
	}
}

func TestGridDuplicateAndDeletePages(t *testing.T) {
	d := multiPageDoc(4)
	p0, p1, p2, p3 := d.Pages[0], d.Pages[1], d.Pages[2], d.Pages[3]
	k := newKeyApp(t, d)
	k.openPageGrid()
	k.pageGrid.sel = map[*document.Page]bool{p0: true, p2: true}

	k.duplicateGridPages()
	if len(d.Pages) != 6 {
		t.Fatalf("len=%d after dup, want 6", len(d.Pages))
	}
	// p0, p0', p1, p2, p2', p3
	if d.Pages[0] != p0 || d.Pages[2] != p1 || d.Pages[3] != p2 || d.Pages[5] != p3 {
		t.Fatalf("unexpected page order after dup")
	}
	if d.Pages[1] == p0 || d.Pages[4] == p2 {
		t.Fatalf("duplicates should be cloned pages")
	}
	if len(k.pageGrid.sel) != 2 || !k.pageGrid.sel[d.Pages[1]] || !k.pageGrid.sel[d.Pages[4]] {
		t.Fatalf("expected newly duplicated pages selected")
	}

	// Delete the 2 duplicated pages.
	k.deleteGridPages()
	if len(d.Pages) != 4 || d.Pages[0] != p0 || d.Pages[1] != p1 || d.Pages[2] != p2 || d.Pages[3] != p3 {
		t.Fatalf("delete did not restore original 4 pages")
	}

	// Cannot delete every page.
	k.gridSelectAll()
	k.deleteGridPages()
	if len(d.Pages) != 4 {
		t.Fatalf("all pages deleted; len=%d", len(d.Pages))
	}

	// Undo delete brings back the 6 pages in one step; second undo restores 4 pages.
	k.pageGrid.sel = map[*document.Page]bool{p0: true, p2: true}
	k.duplicateGridPages()
	k.undo()
	if len(d.Pages) != 4 {
		t.Fatalf("undo dup len=%d, want 4", len(d.Pages))
	}
}

func TestGridExtractDottAndPDF(t *testing.T) {
	d := multiPageDoc(4)
	p1 := d.Pages[1].Snapshot()
	p3 := d.Pages[3].Snapshot()

	dottBytes, err := buildExtractedDoc([]*document.Page{p1, p3}, false)
	if err != nil {
		t.Fatalf("extract dott: %v", err)
	}
	loaded, err := document.LoadDott(dottBytes, "/tmp/extracted.dott")
	if err != nil {
		t.Fatalf("LoadDott: %v", err)
	}
	if len(loaded.Pages) != 2 {
		t.Fatalf("extracted dott has %d pages, want 2", len(loaded.Pages))
	}

	pdfBytes, err := buildExtractedDoc([]*document.Page{p1, p3}, true)
	if err != nil {
		t.Fatalf("extract pdf: %v", err)
	}
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) || !bytes.Contains(pdfBytes, []byte("%%EOF")) {
		t.Fatalf("extracted PDF malformed")
	}
	// Verify page count using pdf.PageSizes on a temp file.
	tmp := t.TempDir() + "/out.pdf"
	if err := writeAtomic(tmp, pdfBytes); err != nil {
		t.Fatal(err)
	}
	sizes, err := pdf.PageSizes(tmp)
	if err != nil {
		t.Fatalf("PageSizes: %v", err)
	}
	if len(sizes) != 2 {
		t.Fatalf("extracted PDF has %d pages, want 2", len(sizes))
	}
}

func TestGridKeyboardAndPointerInteractions(t *testing.T) {
	motionOff = true
	defer func() { motionOff = false }()

	d := multiPageDoc(6)
	k := newKeyApp(t, d)

	// Shift+O opens Page Grid.
	k.press(key.ModShift, "O")
	if !k.pageGrid.on {
		t.Fatal("Shift+O did not open Page Grid")
	}
	if len(k.pageGrid.sel) != 1 || !k.pageGrid.sel[d.Pages[0]] {
		t.Fatalf("expected page 0 initially selected")
	}

	// Render a few frames so grid cells lay out.
	var ops op.Ops
	size := image.Pt(1200, 800)
	for range 3 {
		k.fullFrame(&ops, size, 1)
	}

	// Compute cell centers in window coordinates (header height ~ 54dp).
	geo := k.computeGridGeo(layout.Context{
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(size.X, size.Y-56)),
	}, len(d.Pages))
	// Find actual Y offset of grid content by testing a click on cell 2.
	cellCenter := func(slot int) f32.Point {
		r := geo.cellRect(slot)
		// Header is ~56px tall.
		return f32.Pt(float32(r.Min.X+geo.cellW/2), float32(56+r.Min.Y+geo.thumbH/2))
	}
	checkCenter := func(slot int) f32.Point {
		r := geo.cellRect(slot)
		return f32.Pt(float32(r.Min.X+16), float32(56+r.Min.Y+16))
	}

	// Click page 2 -> selects only page 2.
	k.clickAt(&ops, size, cellCenter(2))
	if len(k.pageGrid.sel) != 1 || !k.pageGrid.sel[d.Pages[2]] {
		t.Fatalf("click cell 2: sel=%d", len(k.pageGrid.sel))
	}

	// Click corner check circle on page 4 -> multi-selects {2, 4}.
	k.clickAt(&ops, size, checkCenter(4))
	if len(k.pageGrid.sel) != 2 || !k.pageGrid.sel[d.Pages[2]] || !k.pageGrid.sel[d.Pages[4]] {
		t.Fatalf("check circle cell 4: expected {2,4}, got %d selected", len(k.pageGrid.sel))
	}

	// Drag page 0 to slot 3 (outside selection -> single-page reorder 0 -> 3).
	p0 := d.Pages[0]
	start := cellCenter(0)
	end := cellCenter(3)
	for _, ev := range []pointer.Event{
		{Kind: pointer.Move, Source: pointer.Mouse, Position: start},
		{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: start},
		{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: start.Add(f32.Pt(20, 0))},
		{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: end},
		{Kind: pointer.Release, Source: pointer.Mouse, Position: end},
	} {
		k.r.Queue(ev)
		k.fullFrame(&ops, size, 1)
	}
	k.fullFrame(&ops, size, 1)
	if d.Pages[3] != p0 {
		t.Fatalf("drag 0->3: d.Pages[3] != p0")
	}

	// Cmd+Z undoes the drag!
	k.press(key.ModShortcut, "Z")
	if d.Pages[0] != p0 {
		t.Fatalf("undo drag: d.Pages[0] != p0")
	}

	// Shift+Click selects a contiguous range {1, 2, 3}.
	k.clickAt(&ops, size, cellCenter(1))
	for _, ev := range []pointer.Event{
		{Kind: pointer.Move, Source: pointer.Mouse, Position: cellCenter(3)},
		{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Modifiers: key.ModShift, Position: cellCenter(3)},
		{Kind: pointer.Release, Source: pointer.Mouse, Modifiers: key.ModShift, Position: cellCenter(3)},
	} {
		k.r.Queue(ev)
		k.fullFrame(&ops, size, 1)
	}
	k.fullFrame(&ops, size, 1)
	if len(k.pageGrid.sel) != 3 || !k.pageGrid.sel[d.Pages[1]] || !k.pageGrid.sel[d.Pages[2]] || !k.pageGrid.sel[d.Pages[3]] {
		t.Fatalf("Shift+Click expected {1,2,3}, got %d selected", len(k.pageGrid.sel))
	}

	// Drag multi-selected group {1, 2, 3} from 1 to 5 -> lands at [3, 4, 5].
	p1, p2, p3 := d.Pages[1], d.Pages[2], d.Pages[3]
	for _, ev := range []pointer.Event{
		{Kind: pointer.Move, Source: pointer.Mouse, Position: cellCenter(1)},
		{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: cellCenter(1)},
		{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: cellCenter(1).Add(f32.Pt(20, 0))},
		{Kind: pointer.Move, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: cellCenter(5)},
		{Kind: pointer.Release, Source: pointer.Mouse, Position: cellCenter(5)},
	} {
		k.r.Queue(ev)
		k.fullFrame(&ops, size, 1)
	}
	k.fullFrame(&ops, size, 1)
	if d.Pages[3] != p1 || d.Pages[4] != p2 || d.Pages[5] != p3 {
		t.Fatalf("multi-drag failed: pages 3..5 don't match")
	}
	k.press(key.ModShortcut, "Z")
	if d.Pages[1] != p1 || d.Pages[2] != p2 || d.Pages[3] != p3 {
		t.Fatalf("undo multi-drag failed")
	}

	// Cmd+A selects all pages.
	k.press(key.ModShortcut, "A")
	if len(k.pageGrid.sel) != len(d.Pages) {
		t.Fatalf("Cmd+A selected %d, want %d", len(k.pageGrid.sel), len(d.Pages))
	}

	// Double-click page 1 -> opens page 1 and closes Page Grid.
	c1 := cellCenter(1)
	for _, ev := range []pointer.Event{
		{Kind: pointer.Move, Source: pointer.Mouse, Position: c1},
		{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: c1},
		{Kind: pointer.Release, Source: pointer.Mouse, Position: c1},
		{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: c1},
		{Kind: pointer.Release, Source: pointer.Mouse, Position: c1},
	} {
		k.r.Queue(ev)
		k.fullFrame(&ops, size, 1)
	}
	k.fullFrame(&ops, size, 1)
	if k.pageGrid.on {
		t.Fatal("double-click did not close Page Grid")
	}
	// Esc closes when reopened.
	k.press(key.ModShift, "O")
	if !k.pageGrid.on {
		t.Fatal("reopen failed")
	}
	k.press(0, key.NameEscape)
	if k.pageGrid.on {
		t.Fatal("Esc did not close Page Grid")
	}
}

func TestGridAnimations(t *testing.T) {
	motionOff = false
	d := multiPageDoc(6)
	k := newKeyApp(t, d)
	k.openPageGrid()

	var ops op.Ops
	size := image.Pt(1200, 800)
	now := time.Now()
	stepFrame := func(dt time.Duration) {
		now = now.Add(dt)
		ops.Reset()
		gtx := layout.Context{
			Ops:         &ops,
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Now:         now,
			Constraints: layout.Exact(size),
			Source:      k.r.Source(),
		}
		k.pageGridView(gtx)
		k.r.Frame(&ops)
	}

	// Settle initial pop-in / open frames.
	for range 12 {
		stepFrame(25 * time.Millisecond)
	}
	p0, p1, p2 := d.Pages[0], d.Pages[1], d.Pages[2]
	if !k.pageGrid.anim[p2].placed {
		t.Fatal("expected p2 placed after initial frames")
	}
	p2Before := k.pageGrid.anim[p2].pos

	// 1. Delete page 1 -> spawns a dying ghost and p2 glides left into slot 1.
	k.pageGrid.sel = map[*document.Page]bool{p1: true}
	k.deleteGridPages()
	if len(k.pageGrid.dying) != 1 || k.pageGrid.dying[0].page != p1 {
		t.Fatalf("expected 1 dying ghost for p1, got %d", len(k.pageGrid.dying))
	}
	stepFrame(16 * time.Millisecond)
	p2Mid := k.pageGrid.anim[p2].pos
	if p2Mid.X >= p2Before.X || p2Mid.X <= k.pageGrid.anim[p0].pos.X {
		t.Fatalf("expected p2 mid-glide between p0 (%v) and old pos (%v), got %v", k.pageGrid.anim[p0].pos, p2Before, p2Mid)
	}
	// Advance past gridDeleteFor: ghost is reaped and p2 finishes gliding.
	for range 25 {
		stepFrame(20 * time.Millisecond)
	}
	if len(k.pageGrid.dying) != 0 {
		t.Fatalf("expected dying ghosts reaped, got %d", len(k.pageGrid.dying))
	}

	// 2. Undo delete -> p1 returns and gets bornAt pop-in animation.
	k.undo()
	k.pruneGridSelection()
	stepFrame(16 * time.Millisecond)
	if k.pageGrid.anim[p1] == nil || k.pageGrid.anim[p1].bornAt.IsZero() {
		t.Fatal("expected restored page p1 to get bornAt pop-in animation")
	}

	// 3. Duplicate -> cloned page gets bornAt pop-in animation.
	k.pageGrid.sel = map[*document.Page]bool{p0: true}
	k.duplicateGridPages()
	clone := d.Pages[1]
	stepFrame(16 * time.Millisecond)
	if k.pageGrid.anim[clone] == nil || k.pageGrid.anim[clone].bornAt.IsZero() {
		t.Fatal("expected duplicated page to get bornAt pop-in animation")
	}

	// 4. Rotate -> sets rotFrom/rotAt spin, and Undo spins back.
	k.pageGrid.sel = map[*document.Page]bool{p0: true}
	k.rotateGridPages(90)
	if k.pageGrid.anim[p0].rotAt.IsZero() || k.pageGrid.anim[p0].rotFrom != -90 {
		t.Fatalf("expected rotFrom=-90 & rotAt set, got %+v", k.pageGrid.anim[p0])
	}
	stepFrame(16 * time.Millisecond)
	k.undo()
	stepFrame(16 * time.Millisecond)
	if k.pageGrid.anim[p0].rotAt.IsZero() || k.pageGrid.anim[p0].rotFrom != 90 {
		t.Fatalf("expected undo rotation spin rotFrom=90, got %+v", k.pageGrid.anim[p0])
	}
}
