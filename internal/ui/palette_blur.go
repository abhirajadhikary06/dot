package ui

import (
	"image"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// paletteBlurState caches both the crisp background ops and a half-resolution
// Gaussian-blurred image when Cmd/Ctrl+P opens so blur builds gradually with
// the 260ms opening slide without re-running scene layout or stalling mid-motion.
type paletteBlurState struct {
	tried     bool
	ok        bool
	justReady bool
	size      image.Point
	imgSz     image.Point
	imgOp     paint.ImageOp
	bgOps     op.Ops
	bgCall    op.CallOp
	win       *headless.Window
	winSz     image.Point
}

func (b *paletteBlurState) reset() {
	b.tried, b.ok, b.justReady = false, false, false
	b.size, b.imgSz, b.imgOp = image.Point{}, image.Point{}, paint.ImageOp{}
	b.bgOps.Reset()
	b.bgCall = op.CallOp{}
}

// drawBehindPalette renders the scene normally when closed, or caches the scene
// + blurred backdrop and blends them smoothly in lockstep with the opening slide.
func (a *App) drawBehindPalette(gtx C, scene func(C)) {
	p := &a.paletteUI
	if !p.on && !p.closing {
		scene(gtx)
		return
	}
	full := gtx.Constraints.Max
	if full.X <= 0 || full.Y <= 0 {
		scene(gtx)
		return
	}
	drawBlur := func() {
		defer clip.Rect{Max: full}.Push(gtx.Ops).Pop()
		sx := float32(full.X) / float32(p.blur.imgSz.X)
		sy := float32(full.Y) / float32(p.blur.imgSz.Y)
		t := op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(sx, sy))).Push(gtx.Ops)
		p.blur.imgOp.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		t.Pop()
	}
	if !p.on {
		scene(gtx)
		if !p.blur.ok || p.blur.imgSz.X <= 0 || p.blur.imgSz.Y <= 0 || motionOff {
			return
		}
		k := clamp01(float32(gtx.Now.Sub(p.closeAt)) / float32(paletteClose))
		if alpha := 1 - easeOut(k); alpha > 0.01 {
			o := paint.PushOpacity(gtx.Ops, alpha)
			drawBlur()
			o.Pop()
		}
		return
	}
	if !p.blur.tried || p.blur.size != full {
		p.blur.capture(gtx, full, scene)
	}
	if !p.blur.ok || p.blur.imgSz.X <= 0 || p.blur.imgSz.Y <= 0 {
		scene(gtx)
		return
	}

	e := float32(1)
	if !motionOff {
		if p.opened.IsZero() {
			e = 0
		} else {
			e = easeOut(clamp01(float32(gtx.Now.Sub(p.opened)) / float32(paletteIn)))
		}
	}
	if e <= 0 {
		p.blur.bgCall.Add(gtx.Ops)
		return
	}
	if e < 1 {
		p.blur.bgCall.Add(gtx.Ops)
		o := paint.PushOpacity(gtx.Ops, e)
		drawBlur()
		o.Pop()
		return
	}
	drawBlur()
}

func (b *paletteBlurState) capture(gtx C, full image.Point, scene func(C)) {
	b.tried, b.ok, b.justReady, b.size = true, false, false, full

	// Record crisp scene ops once so the gradual blur blend doesn't re-lay-out
	// Home or the canvas on every animation frame.
	b.bgOps.Reset()
	bg := gtx
	bg.Ops = &b.bgOps
	bg.Source = input.Source{}
	bg.Constraints = layout.Exact(full)
	m := op.Record(bg.Ops)
	scene(bg)
	b.bgCall = m.Stop()

	// Half-resolution (up to 720px) + 3-pass radius-3 box blur approximates
	// a smooth Gaussian blur with no upscaling blockiness.
	bw, bh := max(1, full.X/2), max(1, full.Y/2)
	if mx := max(bw, bh); mx > 720 {
		bw = max(1, bw*720/mx)
		bh = max(1, bh*720/mx)
	}
	target := image.Pt(bw, bh)
	if b.win == nil || b.winSz != target {
		if b.win != nil {
			b.win.Release()
			b.win = nil
		}
		w, err := headless.NewWindow(bw, bh)
		if err != nil {
			return
		}
		b.win, b.winSz = w, target
	}

	var ops op.Ops
	sx := float32(bw) / float32(full.X)
	sy := float32(bh) / float32(full.Y)
	t := op.Affine(f32.AffineId().Scale(f32.Point{}, f32.Pt(sx, sy))).Push(&ops)
	b.bgCall.Add(&ops)
	t.Pop()
	if b.win.Frame(&ops) != nil {
		return
	}
	img := image.NewRGBA(image.Rect(0, 0, bw, bh))
	if b.win.Screenshot(img) != nil {
		return
	}
	boxBlurRGBA(img, 3)
	boxBlurRGBA(img, 3)
	boxBlurRGBA(img, 3)
	b.imgOp, b.imgSz, b.justReady, b.ok = paint.NewImageOp(img), img.Bounds().Size(), true, true
}

// boxBlurRGBA performs an in-place separable box blur (clamping borders and
// preserving full alpha) using a temporary scratch buffer.
func boxBlurRGBA(img *image.RGBA, r int) {
	if r <= 0 {
		return
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return
	}
	tmp := make([]uint8, len(img.Pix))
	div := 2*r + 1

	// Horizontal pass -> tmp.
	for y := 0; y < h; y++ {
		row := y * img.Stride
		var sr, sg, sb int
		for i := -r; i <= r; i++ {
			x := clampInt(i, 0, w-1)
			o := row + x*4
			sr += int(img.Pix[o])
			sg += int(img.Pix[o+1])
			sb += int(img.Pix[o+2])
		}
		for x := 0; x < w; x++ {
			o := row + x*4
			tmp[o] = uint8(sr / div)
			tmp[o+1] = uint8(sg / div)
			tmp[o+2] = uint8(sb / div)
			tmp[o+3] = 0xff

			xOut := clampInt(x-r, 0, w-1)
			xIn := clampInt(x+r+1, 0, w-1)
			outO, inO := row+xOut*4, row+xIn*4
			sr += int(img.Pix[inO]) - int(img.Pix[outO])
			sg += int(img.Pix[inO+1]) - int(img.Pix[outO+1])
			sb += int(img.Pix[inO+2]) - int(img.Pix[outO+2])
		}
	}

	// Vertical pass -> img.Pix.
	for x := 0; x < w; x++ {
		col := x * 4
		var sr, sg, sb int
		for i := -r; i <= r; i++ {
			y := clampInt(i, 0, h-1)
			o := y*img.Stride + col
			sr += int(tmp[o])
			sg += int(tmp[o+1])
			sb += int(tmp[o+2])
		}
		for y := 0; y < h; y++ {
			o := y*img.Stride + col
			img.Pix[o] = uint8(sr / div)
			img.Pix[o+1] = uint8(sg / div)
			img.Pix[o+2] = uint8(sb / div)
			img.Pix[o+3] = 0xff

			yOut := clampInt(y-r, 0, h-1)
			yIn := clampInt(y+r+1, 0, h-1)
			outO, inO := yOut*img.Stride+col, yIn*img.Stride+col
			sr += int(tmp[inO]) - int(tmp[outO])
			sg += int(tmp[inO+1]) - int(tmp[outO+1])
			sb += int(tmp[inO+2]) - int(tmp[outO+2])
		}
	}
}
