package spritesheet

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func pngIcon(t *testing.T, w, h int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestInternalSpritesheetExtraCoverage(t *testing.T) {
	// shelf wrapping: two distinct 2px icons with maxWidth 1.
	icons := []Icon{{Name: "a", PNG: pngIcon(t, 2, 2, color.RGBA{255, 0, 0, 255})}, {Name: "b", PNG: pngIcon(t, 2, 2, color.RGBA{0, 255, 0, 255})}}
	res, err := Pack(icons, 1)
	if err != nil {
		t.Fatal(err)
	}
	if res.Height < 4 {
		t.Fatalf("expected wrapped shelf: %+v", res)
	}
	// LoadDir broken symlink -> ReadFile error.
	dir := t.TempDir()
	if err := os.Symlink(filepath.Join(dir, "missing"), filepath.Join(dir, "broken.png")); err == nil {
		if _, err := LoadDir(dir); err == nil {
			t.Fatalf("broken png symlink must error")
		}
	}
	// Write MkdirAll error: dir path is an existing file.
	block := filepath.Join(t.TempDir(), "block")
	os.WriteFile(block, []byte("x"), 0o644)
	if err := Write(block, res); err == nil {
		t.Fatalf("mkdir error")
	}
	// WriteFile errors: precreate directory entries with the output names.
	dir2 := t.TempDir()
	os.MkdirAll(filepath.Join(dir2, "sprites.json"), 0o755)
	if err := Write(dir2, res); err == nil {
		t.Fatalf("sprites.json write error")
	}
	dir3 := t.TempDir()
	os.MkdirAll(filepath.Join(dir3, "sprites.png"), 0o755)
	if err := Write(dir3, res); err == nil {
		t.Fatalf("sprites.png write error")
	}
	dir5 := t.TempDir()
	os.MkdirAll(filepath.Join(dir5, "sprites@2x.json"), 0o755)
	if err := Write(dir5, res); err == nil {
		t.Fatalf("@2x.json write error")
	}
	dir4 := t.TempDir()
	os.MkdirAll(filepath.Join(dir4, "sprites@2x.png"), 0o755)
	if err := Write(dir4, res); err == nil {
		t.Fatalf("@2x write error")
	}
	// png.Encode errors: empty atlases.
	if err := Write(t.TempDir(), &Result{Atlas: image.NewRGBA(image.Rect(0, 0, 0, 0))}); err == nil {
		t.Fatalf("atlas encode error")
	}
	if err := Write(t.TempDir(), &Result{Atlas: image.NewRGBA(image.Rect(0, 0, 1, 1)), Atlas2x: image.NewRGBA(image.Rect(0, 0, 0, 0))}); err == nil {
		t.Fatalf("atlas2x encode error")
	}
}
