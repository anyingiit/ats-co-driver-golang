package spritesheet

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestInternalSpritesheetCoverage(t *testing.T) {
	if _, err := LoadDir(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatalf("missing dir")
	}
	empty := t.TempDir()
	if icons, err := LoadDir(empty); err != nil || len(icons) != 0 {
		t.Fatalf("empty dir")
	}
	badDir := t.TempDir()
	os.WriteFile(filepath.Join(badDir, "x.png"), []byte("bad"), 0o644)
	if _, err := LoadDir(badDir); err != nil {
		t.Fatalf("loaddir bad png: %v", err)
	}
	if _, err := Preprocess([]Icon{{Name: "x", PNG: []byte("bad")}}); err == nil {
		t.Fatalf("bad png preprocess")
	}
	if _, err := Pack([]Icon{{Name: "x", PNG: []byte("bad")}}, 0); err == nil {
		t.Fatalf("bad png pack")
	}
	// tiny valid png
	pngBytes := mustPNG(t)
	icons := []Icon{{Name: "b", PNG: pngBytes}, {Name: "a", PNG: pngBytes}, {Name: "a2", PNG: pngBytes}}
	pre, err := Preprocess(icons)
	if err != nil || len(pre) != 2 {
		t.Fatalf("dedupe=%d err=%v", len(pre), err)
	}
	res, err := Pack(icons, 1)
	if err != nil || res.Width <= 0 {
		t.Fatalf("pack=%v", err)
	}
	if err := Write(t.TempDir(), res); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := Write(filepath.Join(t.TempDir(), "as-file"), &Result{Atlas: res.Atlas, Atlas2x: res.Atlas2x}); err != nil {
		t.Fatalf("write empty result: %v", err)
	}
}

func mustPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
