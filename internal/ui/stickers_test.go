package ui

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"dot/internal/document"
)

func TestStickerTagsPersist(t *testing.T) {
	dir := t.TempDir()
	path, key, err := writeImageSticker(dir, "Languages", "Go", []string{"Golang", "Programming Language", "go"}, []byte("png"))
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	d, err := document.OpenFile(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	el := d.Pages[0].TopLayer().Items[0].(*document.RawElement)
	if got := el.Attr("inkName"); got != "Go" {
		t.Fatalf("inkName = %q", got)
	}
	if got := el.Attr("inkPack"); got != "Languages" {
		t.Fatalf("inkPack = %q", got)
	}
	tags := el.Attr("inkTags")
	for _, want := range []string{"golang", "programming language", "go"} {
		if !strings.Contains(tags, want) {
			t.Fatalf("inkTags %q missing %q", tags, want)
		}
	}
	found := scanStickerFiles(dir)
	if len(found) != 1 {
		t.Fatalf("scan found %d files", len(found))
	}
	if found[0].name != "Go" || found[0].pack != "Languages" || found[0].image != key {
		t.Fatalf("scan metadata = %+v, key %q", found[0], key)
	}
}

func TestPackStickerTagsSearchable(t *testing.T) {
	p := stickerPack{
		Name:        "Languages",
		Description: "Programming languages and frameworks",
		Tags:        []string{"developer", "coding"},
	}
	s := packSticker{Name: "Go", Tags: []string{"golang"}}
	tags := packStickerTags(p, s)
	list := []*sticker{{name: s.Name, search: strings.Join(tags, " ")}}
	if got := filterStickers(list, "golang"); len(got) != 1 {
		t.Fatalf("golang search found %d", len(got))
	}
	if got := filterStickers(list, "developer programming"); len(got) != 1 {
		t.Fatalf("pack tags search found %d", len(got))
	}
	if got := filterStickers(list, "database"); len(got) != 0 {
		t.Fatalf("database search found %d", len(got))
	}
}

func TestStickerPackManifestTags(t *testing.T) {
	data, err := os.ReadFile("../../sticker-packs/packs.json")
	if err != nil {
		t.Skipf("manifest not found: %v", err)
	}
	var m struct {
		Packs []stickerPack `json:"packs"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("manifest: %v", err)
	}
	if len(m.Packs) == 0 {
		t.Fatal("empty manifest")
	}
	for _, p := range m.Packs {
		if p.Version < 2 {
			t.Errorf("pack %q version %d, want >= 2 so installed copies update", p.ID, p.Version)
		}
		if len(p.Tags) == 0 {
			t.Errorf("pack %q has no tags", p.ID)
		}
		for _, s := range p.Stickers {
			if len(s.Tags) == 0 {
				t.Errorf("pack %q sticker %q has no tags", p.ID, s.Name)
			}
		}
		if p.ID == "dev-tools" {
			foundGoogle := false
			for _, s := range p.Stickers {
				if s.Name == "google" {
					foundGoogle = true
					if !strings.Contains(strings.Join(s.Tags, " "), "goog") || !strings.Contains(strings.Join(s.Tags, " "), "search engine") {
						t.Errorf("google tags = %v", s.Tags)
					}
				}
			}
			if !foundGoogle {
				t.Error("dev-tools has no google sticker")
			}
		}
		if p.ID == "emoji-food" {
			for _, s := range p.Stickers {
				if s.Name == "Pizza" {
					joined := strings.Join(append([]string{s.Name}, s.Tags...), " ")
					if !strings.Contains(joined, "pizza") || !strings.Contains(joined, "food") {
						t.Errorf("pizza tags = %v", s.Tags)
					}
				}
			}
		}
	}
}
