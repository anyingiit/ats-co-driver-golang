package spritesheet

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func encodePNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func solid(w, h int, c color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

func TestPreprocessImageRules(t *testing.T) {
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	img := solid(100, 100, white)
	if !preprocessImage(img, "shield") {
		t.Fatal("large shield not modified")
	}
	if img.Bounds().Dx() != 64 || img.Bounds().Dy() != 64 {
		t.Fatalf("resize = %v", img.Bounds())
	}
	triangle := solid(80, 80, white)
	if !preprocessImage(triangle, "triangle") {
		t.Fatal("white triangle not bordered")
	}
	cropped := image.NewNRGBA(image.Rect(0, 0, 20, 20))
	cropped.SetNRGBA(5, 5, white)
	before := cropped.Bounds()
	if !preprocessImage(cropped, "small") || cropped.Bounds().Dx() != 1 || cropped.Bounds().Dy() != 1 {
		t.Fatalf("crop = %v (was %v)", cropped.Bounds(), before)
	}
	full := solid(10, 10, white)
	if preprocessImage(full, "small") {
		t.Fatal("unmodified icon reported modified")
	}
	if !isProbablyWhiteFill(solid(20, 40, white)) {
		t.Fatal("white fill not detected")
	}
	transparent := image.NewNRGBA(image.Rect(0, 0, 20, 40))
	if isProbablyWhiteFill(transparent) {
		t.Fatal("transparent image detected as white")
	}
}

func TestPreprocessAndHelpers(t *testing.T) {
	white := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	icons := []Icon{
		{Name: "b", PNG: encodePNG(t, solid(90, 90, white))},
		{Name: "a", PNG: encodePNG(t, solid(8, 8, white))},
	}
	out, err := Preprocess(icons)
	if err != nil || len(out) != 2 || out[0].Name != "a" {
		t.Fatalf("Preprocess = %v %v", out, err)
	}
	if _, err := Preprocess([]Icon{{Name: "bad", PNG: []byte("not png")}}); err == nil {
		t.Fatal("invalid png accepted")
	}
	src := solid(2, 2, white)
	if got := resizeNearest(src, 1, 1); got.Bounds().Dx() != 1 {
		t.Fatal("resize")
	}
	clone := cloneNRGBA(src)
	clone.SetNRGBA(0, 0, color.NRGBA{R: 1, A: 255})
	if src.NRGBAAt(0, 0).R != 255 {
		t.Fatal("clone shares pixels")
	}
	if minInt(2, 3) != 2 || maxInt(2, 3) != 3 || minInt(3, 2) != 2 || maxInt(3, 2) != 3 {
		t.Fatal("int helpers")
	}
	bordered := addBorder(solid(2, 2, white))
	if bordered.Bounds().Dx() != 2 {
		t.Fatal("border bounds")
	}
	if addBorder(solid(1, 1, white)).Bounds().Dx() != 1 {
		t.Fatal("tiny border")
	}
}

func TestWriteSprites(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sprites")
	atlas := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			atlas.SetRGBA(x, y, color.RGBA{A: 255})
		}
	}
	res := &Result{Sprites: []Sprite{
		{Name: "ok", X: 0, Y: 0, W: 2, H: 2},
		{Name: "outside", X: 9, Y: 0, W: 2, H: 2},
		{Name: "empty", W: 0, H: 0},
	}, Atlas: atlas, Width: 8, Height: 8}
	if err := Write(dir, res); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"sprites.json", "sprites@2x.json", "sprites.png", "sprites@2x.png"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("missing %s: %v", name, err)
		}
	}
	b, err := os.ReadFile(filepath.Join(dir, "sprites.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if _, ok := doc["ok"]; !ok || len(doc) != 1 {
		t.Fatalf("sprite doc = %v", doc)
	}
	if doc["ok"]["width"].(float64) != 2 || doc["ok"]["pixelRatio"].(float64) != 2 {
		t.Fatalf("sprite metadata = %v", doc["ok"])
	}
	if err := Write(filepath.Join(dir, "missing-parent", "x"), res); err != nil {
		t.Fatal(err)
	}
	if err := Write(filepath.Join(t.TempDir(), "bad"), &Result{Atlas: atlas, Width: 8, Height: 8}); err != nil {
		t.Fatal(err)
	}
}
