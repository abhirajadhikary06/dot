package ui

import (
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/app"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"dot/internal/canvas"
	"dot/internal/document"
	inp "dot/internal/input"
	"dot/internal/settings"
)

func TestImageStickerEndToEnd(t *testing.T) {
	dir := t.TempDir()
	// An SVG logo (devicon) and a PNG emoji (Noto).
	if _, _, err := fetchImageSticker(dir, "Devicon", "Go", []string{"go", "golang"}, "https://cdn.jsdelivr.net/gh/devicons/devicon@latest/icons/go/go-original.svg"); err != nil {
		t.Fatalf("svg: %v", err)
	}
	if _, _, err := fetchImageSticker(dir, "Noto", "sparkles", []string{"sparkle"}, "https://cdn.jsdelivr.net/gh/googlefonts/noto-emoji@v2.047/png/512/emoji_u2728.png"); err != nil {
		t.Fatalf("png: %v", err)
	}
	if _, _, err := fetchImageSticker(dir, "Devicon", "C (plain variant)", []string{"c++", "cpp"}, "https://cdn.jsdelivr.net/gh/devicons/devicon@latest/icons/c/c-original.svg"); err != nil {
		t.Fatalf("plain fallback: %v", err) // must retry as c-plain.svg
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.xopp"))
	if len(files) != 3 {
		t.Fatalf("expected 3 stickers, got %d", len(files))
	}
	for _, f := range files {
		d, err := document.OpenFile(f)
		if err != nil {
			t.Fatalf("re-open %s: %v", filepath.Base(f), err)
		}
		if len(d.Pages) == 0 {
			t.Fatalf("%s has no pages", f)
		}
		items := d.Pages[0].TopLayer().Items
		if len(items) != 1 {
			t.Fatalf("%s: expected 1 item, got %d", filepath.Base(f), len(items))
		}
		if img := items[0].(*document.RawElement); img.Image() == nil {
			t.Fatalf("%s: image payload doesn't decode", filepath.Base(f))
		} else if img.Attr("inkTags") == "" {
			t.Fatalf("%s: missing inkTags", filepath.Base(f))
		}
		if b, ok := d.Pages[0].ContentBounds(); !ok || b.Max.X <= 0 {
			t.Fatalf("%s: no content bounds", filepath.Base(f))
		}
		os.Remove(f)
	}
}

func TestLiveCatalogue(t *testing.T) {
	packs, err := getPackCatalogue()
	if err != nil {
		t.Skipf("no network: %v", err)
	}
	if len(packs) == 0 {
		t.Fatal("live packs.json parsed to zero packs")
	}
	for _, p := range packs {
		if len(p.Stickers) == 0 && p.URL == "" {
			t.Fatalf("pack %q has neither stickers nor a zip URL", p.ID)
		}
	}
}

func TestPackDialogThumbsDraw(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
		for i := range img.Pix {
			img.Pix[i] = 0xff
		}
		png.Encode(w, img)
	}))
	defer srv.Close()

	th := material.NewTheme()
	th.Shaper = canvas.Shaper()
	a := newApp(new(app.Window), th, nil, inp.NewProvider(), Options{})
	a.cfg = settings.Default()

	u := &a.packUI
	u.packs = []stickerPack{{ID: "t", Name: "Test pack", Count: 3, Version: 1,
		Stickers: []packSticker{
			{Name: "a", URL: srv.URL + "/a"},
			{Name: "b", URL: srv.URL + "/b"},
			{Name: "c", URL: srv.URL + "/c"},
		}}}
	a.loadPreviews()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		a.drainResults()
		if pv := u.previews["t"]; len(pv) == 3 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if pv := u.previews["t"]; len(pv) != 3 {
		t.Fatalf("expected 3 preview thumbnails, got %d", len(pv))
	}

	// Draw the dialog headless to make sure the thumbnails render.
	u.on = true
	win, err := headless.NewWindow(720, 600)
	if err != nil {
		t.Skip(err)
	}
	defer win.Release()
	var r input.Router
	var ops op.Ops
	now := time.Now()
	for range 6 { // a few frames so the pop eases in
		ops.Reset()
		a.drainResults()
		now = now.Add(30 * time.Millisecond)
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 2, PxPerSp: 2}, Now: now,
			Constraints: layout.Exact(image.Pt(1440, 1200)), Source: r.Source()}
		a.packDialog(gtx)
		r.Frame(&ops)
		time.Sleep(5 * time.Millisecond)
	}
}
