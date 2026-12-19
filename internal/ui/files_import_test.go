package ui

import (
	"image"
	"os"
	"path/filepath"
	"testing"
)

func writeTestFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestClassifyExternalFiles(t *testing.T) {
	src := t.TempDir()
	good := []string{
		filepath.Join(src, "a.dott"),
		filepath.Join(src, "b.ink"),
		filepath.Join(src, "c.xopp"),
		filepath.Join(src, "d.xoj"),
		filepath.Join(src, "e.PDF"),
	}
	for _, p := range good {
		writeTestFile(t, p, "x")
	}
	bad := []string{
		filepath.Join(src, "notes.txt"),
		filepath.Join(src, "image.png"),
		filepath.Join(src, "missing.pdf"),
	}
	writeTestFile(t, bad[0], "x")
	writeTestFile(t, bad[1], "x")
	dir := filepath.Join(src, "folder.pdf")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	paths := append(append([]string{}, good...), bad...)
	paths = append(paths, dir, "")
	set := classifyExternalFiles(paths)
	if len(set.all) != len(good) {
		t.Fatalf("all = %v, want %v", set.all, good)
	}
	if len(set.pdfs) != 1 || set.pdfs[0] != good[4] {
		t.Errorf("pdfs = %v, want only %s", set.pdfs, good[4])
	}
	if len(set.notebooks) != 4 {
		t.Errorf("notebooks = %v, want 4", set.notebooks)
	}
	if len(set.skipped) != len(bad)+1 {
		t.Errorf("skipped = %v, want %d entries", set.skipped, len(bad)+1)
	}
}

func TestCopyExternalFileCollisions(t *testing.T) {
	srcDir, dstDir := t.TempDir(), t.TempDir()
	src := filepath.Join(srcDir, "Physics.dott")
	writeTestFile(t, src, "new")
	writeTestFile(t, filepath.Join(dstDir, "Physics.dott"), "old")

	dst, err := copyExternalFile(src, dstDir)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := filepath.Base(dst), "Physics 2.dott"; got != want {
		t.Fatalf("first copy = %q, want %q", got, want)
	}
	b, err := os.ReadFile(dst)
	if err != nil || string(b) != "new" {
		t.Fatalf("copy content = %q, %v", b, err)
	}
	old, err := os.ReadFile(filepath.Join(dstDir, "Physics.dott"))
	if err != nil || string(old) != "old" {
		t.Fatalf("original was changed: %q, %v", old, err)
	}
	again, err := copyExternalFile(src, dstDir)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := filepath.Base(again), "Physics 3.dott"; got != want {
		t.Errorf("second copy = %q, want %q", got, want)
	}
}

func TestCopyExternalFileCompanion(t *testing.T) {
	srcDir, dstDir := t.TempDir(), t.TempDir()
	src := filepath.Join(srcDir, "Lecture.xopp")
	writeTestFile(t, src, "notebook")
	writeTestFile(t, src+".bg.pdf", "%PDF")
	writeTestFile(t, filepath.Join(dstDir, "Lecture.xopp"), "existing")

	dst, err := copyExternalFile(src, dstDir)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := filepath.Base(dst), "Lecture 2.xopp"; got != want {
		t.Fatalf("copy = %q, want %q", got, want)
	}
	if b, err := os.ReadFile(dst + ".bg.pdf"); err != nil || string(b) != "%PDF" {
		t.Errorf("companion = %q, %v", b, err)
	}
	if b, err := os.ReadFile(filepath.Join(dstDir, "Lecture.xopp")); err != nil || string(b) != "existing" {
		t.Errorf("existing notebook was changed: %q, %v", b, err)
	}
}

func TestImportFilesToDir(t *testing.T) {
	src, dst := t.TempDir(), filepath.Join(t.TempDir(), "new folder")
	good := filepath.Join(src, "Notes.ink")
	writeTestFile(t, good, "ink")
	bad := filepath.Join(src, "photo.jpg")
	writeTestFile(t, bad, "jpg")

	res := importFilesToDir([]string{good, bad}, dst)
	if len(res.added) != 1 || filepath.Base(res.added[0]) != "Notes.ink" {
		t.Errorf("added = %v", res.added)
	}
	if len(res.skipped) != 1 || len(res.failed) != 0 {
		t.Errorf("skipped = %v, failed = %v", res.skipped, res.failed)
	}
	if b, err := os.ReadFile(filepath.Join(dst, "Notes.ink")); err != nil || string(b) != "ink" {
		t.Errorf("imported file = %q, %v", b, err)
	}
}

func TestDropTargetRouting(t *testing.T) {
	left, right := &App{}, &App{}
	left.pane, left.winSize, left.splitFrac = right, image.Pt(1000, 800), 0.5
	if got := left.dropTarget(image.Pt(100, 100)); got != left {
		t.Errorf("drop on left went to the wrong side")
	}
	if got := left.dropTarget(image.Pt(800, 100)); got != right {
		t.Errorf("drop on right went to the wrong side")
	}
	solo := &App{winSize: image.Pt(1000, 800)}
	if got := solo.dropTarget(image.Pt(800, 100)); got != solo {
		t.Errorf("drop on a single window went to the wrong side")
	}
}
