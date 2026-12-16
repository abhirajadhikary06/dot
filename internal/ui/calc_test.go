package ui

import (
	"image"
	"math"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"dot/internal/canvas"
	"dot/internal/document"
	"dot/internal/plot"
)

func TestEvalActionWhileEditingAndSelected(t *testing.T) {
	doc := document.New()
	k := newKeyApp(t, doc)

	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now(),
		Constraints: layout.Exact(image.Pt(1200, 800)), Source: k.r.Source()}
	k.cv.Layout(gtx)

	page := doc.Pages[0]
	layer := page.TopLayer()
	el := document.NewText(f32.Pt(100, 100), 14, document.Black, "2*sin(pi/6) =")
	k.hist.Do(doc, &document.AddItem{Page: page, Layer: layer, Item: el})

	k.cv.SetTool(canvas.Select)
	k.cv.SelectAll()
	if lbl, ok := k.cv.SelectionEval(); !ok || lbl != "= 1" {
		t.Fatalf("SelectionEval = (%q, %v), want (\"= 1\", true)", lbl, ok)
	}
	ops.Reset()
	k.selectionBar(gtx)

	b := keyOf(actEval)
	k.press(b.Mods, b.Name)
	if _, ok := k.cv.SelectionEval(); ok {
		t.Fatal("expected SelectionEval=false after actEval")
	}
	got := layer.Items[0].(*document.RawElement).Text()
	if got != "2*sin(pi/6) = 1" {
		t.Fatalf("after actEval text = %q, want %q", got, "2*sin(pi/6) = 1")
	}

	ops.Reset()
	k.selectionBar(gtx)
}

func TestScientificCalculatorWindow(t *testing.T) {
	doc := document.New()
	k := newKeyApp(t, doc)

	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Now: time.Now(),
		Constraints: layout.Exact(image.Pt(1200, 800)), Source: k.r.Source()}
	k.cv.Layout(gtx)

	// Open with shortcut (⇧M).
	b := keyOf(actCalc)
	k.press(b.Mods, b.Name)
	if !k.calcUI.on {
		t.Fatal("expected calculator to open")
	}

	// Default DEG mode: sin(30) = 0.5, S⇔D shows 1/2.
	k.calcUI.pressToken("sin(")
	k.calcUI.pressToken("3")
	k.calcUI.pressToken("0")
	k.calcUI.pressToken(")")
	k.calcUI.pressToken("@eq")
	if k.calcUI.result != "0.5" || !k.calcUI.hasAns || math.Abs(k.calcUI.ans-0.5) > 1e-12 {
		t.Fatalf("sin(30) = %q (ans=%v, err=%q)", k.calcUI.result, k.calcUI.ans, k.calcUI.errMsg)
	}
	k.calcUI.fracMode = true
	if got := k.calcUI.formatOutput(k.calcUI.lastVal); got != "1/2" {
		t.Fatalf("S⇔D fraction = %q, want \"1/2\"", got)
	}
	k.calcUI.fracMode = false

	// Continuation with Ans: * 6 = 3.
	k.calcUI.pressToken("×")
	k.calcUI.pressToken("6")
	k.calcUI.pressToken("@eq")
	if k.calcUI.result != "3" {
		t.Fatalf("Ans * 6 = %q, want \"3\"", k.calcUI.result)
	}

	// Switch angle mode to RAD and evaluate sin(pi/6).
	k.calcUI.angle = plot.AngleRad
	k.calcUI.pressToken("@ac")
	k.calcUI.pressToken("sin(")
	k.calcUI.pressToken("π")
	k.calcUI.pressToken("÷")
	k.calcUI.pressToken("6")
	k.calcUI.pressToken(")")
	k.calcUI.pressToken("@eq")
	if k.calcUI.result != "0.5" {
		t.Fatalf("RAD sin(pi/6) = %q, want \"0.5\"", k.calcUI.result)
	}

	// Render full floating calculator card across all 6 tabs (and all Solve sub-modes) without overflowing 430dp.
	for _, tab := range []calcTab{calcTabSci, calcTabSolve, calcTabStats, calcTabUnits, calcTabBaseN, calcTabConst} {
		k.calcUI.tab = tab
		if tab == calcTabSolve {
			for m := 0; m < 3; m++ {
				k.calcUI.solveMode = m
				ops.Reset()
				k.calcDialog(gtx)
				// Verify calcBody fits within 430dp.
				var bops op.Ops
				bg := gtx
				bg.Ops = &bops
				w := min(bg.Constraints.Max.X-bg.Dp(16), bg.Dp(430))
				bg.Constraints.Min = image.Point{}
				bg.Constraints.Max.X = w
				d := card(bg, k.calcSolveTab)
				if d.Size.X > w {
					t.Fatalf("Solve sub-mode %d overflowed width: %d > %d", m, d.Size.X, w)
				}
			}
			continue
		}
		ops.Reset()
		k.calcDialog(gtx)
	}
	k.calcUI.tab = calcTabSci
	k.calcUI.minimized = true
	ops.Reset()
	k.calcDialog(gtx)
	k.calcUI.minimized = false

	// Calculus in Calc tab: deriv(x^3, 2) = 12, integ(x^2, 0, 3) = 9.
	k.calcUI.pressToken("@ac")
	k.calcUI.pressToken("deriv(")
	k.calcUI.pressToken("x")
	k.calcUI.pressToken("^")
	k.calcUI.pressToken("3")
	k.calcUI.pressToken(", ")
	k.calcUI.pressToken("2")
	k.calcUI.pressToken(")")
	k.calcUI.pressToken("@eq")
	if k.calcUI.result != "12" {
		t.Fatalf("deriv(x^3, 2) = %q, want \"12\"", k.calcUI.result)
	}

	// Solve tab: quadratic x^2 - 5x + 6 = 0.
	k.calcUI.tab = calcTabSolve
	k.calcUI.solveMode = 0
	k.calcUI.runSolve()
	if k.calcUI.solveOut != "x₁ = 3,  x₂ = 2" {
		t.Fatalf("SolveQuadratic = %q", k.calcUI.solveOut)
	}

	// Stats tab.
	k.calcUI.tab = calcTabStats
	k.calcUI.statsEd.SetText("10, 20, 30, 40")
	k.calcUI.recomputeStats()
	if !k.calcUI.statsHas || k.calcUI.statsRes.Mean != 25 {
		t.Fatalf("Stats = (%+v, %q)", k.calcUI.statsRes, k.calcUI.statsErr)
	}

	// Units tab conversion + copy text.
	k.calcUI.tab = calcTabUnits
	k.calcUI.unitEd.SetText("100")
	k.calcUI.unitCatIdx, k.calcUI.unitFrom, k.calcUI.unitTo = 2, 0, 1 // Temp: °C -> °F
	k.calcUI.recomputeUnit()
	cp, ins := k.calcUI.activeCopyText()
	if cp != "212 °F" || ins != "100 °C = 212 °F" {
		t.Fatalf("Units activeCopyText = (%q, %q)", cp, ins)
	}

	// Base-N tab evaluation.
	k.calcUI.tab = calcTabBaseN
	k.calcUI.baseMode = 16
	k.calcUI.baseEd.SetText("FF + 1")
	k.calcUI.evalBase()
	if !k.calcUI.baseHasVal || k.calcUI.baseVal != 256 {
		t.Fatalf("Base-N got (%v, %d, %q)", k.calcUI.baseHasVal, k.calcUI.baseVal, k.calcUI.baseErr)
	}
	k.calcUI.tab = calcTabSci

	// Insert onto notebook page.
	k.calcUI.insertBtn.Click()
	k.calcClicks(gtx)
	if len(doc.Pages[0].TopLayer().Items) != 1 {
		t.Fatalf("expected 1 inserted text item on page, got %d", len(doc.Pages[0].TopLayer().Items))
	}

	// Size steps: shrink 1 step (0.86x), grow 2 steps (1.15x, 1.30x) and animate.
	k.calcUI.sizeDownBtn.Click()
	k.calcClicks(gtx)
	if k.calcUI.sizeStep != 0 {
		t.Fatalf("after sizeDown step = %d, want 0", k.calcUI.sizeStep)
	}
	for range 3 {
		k.calcUI.sizeUpBtn.Click()
		k.calcClicks(gtx)
	}
	if k.calcUI.sizeStep != 3 {
		t.Fatalf("after 3x sizeUp step = %d, want 3 (clamped)", k.calcUI.sizeStep)
	}
	for f := 1; f <= 8; f++ {
		fg := gtx
		fg.Now = gtx.Now.Add(time.Duration(f*25) * time.Millisecond)
		ops.Reset()
		k.calcDialog(fg)
	}
	if k.calcUI.scaleCur <= 1.0 {
		t.Fatalf("expected scaleCur to animate upward, got %v", k.calcUI.scaleCur)
	}

	// Esc closes the calculator (and pop-out animation advances cleanly).
	k.press(0, key.NameEscape)
	if k.calcUI.on {
		t.Fatal("expected Esc to close calculator")
	}
	for f := 1; f <= 10; f++ {
		fg := gtx
		fg.Now = gtx.Now.Add(time.Duration(f*25) * time.Millisecond)
		ops.Reset()
		k.calcDialog(fg)
	}
}
