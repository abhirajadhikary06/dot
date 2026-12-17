package ui

import (
	"os"
	"path/filepath"
	"testing"

	"dot/internal/document"
)

func TestImageStickerEndToEnd(t *testing.T) {
	dir := t.TempDir()
	// An SVG logo (devicon) and a PNG emoji (Noto).
	if err := fetchImageSticker(dir, "Go", "https://cdn.jsdelivr.net/gh/devicons/devicon@latest/icons/go/go-original.svg"); err != nil {
		t.Fatalf("svg: %v", err)
	}
	if err := fetchImageSticker(dir, "sparkles", "https://cdn.jsdelivr.net/gh/googlefonts/noto-emoji@v2.047/png/512/emoji_u2728.png"); err != nil {
		t.Fatalf("png: %v", err)
	}
	if err := fetchImageSticker(dir, "C (plain variant)", "https://cdn.jsdelivr.net/gh/devicons/devicon@latest/icons/c/c-original.svg"); err != nil {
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
