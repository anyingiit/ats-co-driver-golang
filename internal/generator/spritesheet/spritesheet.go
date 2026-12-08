// Package spritesheet implements sprite preprocessing/packing (REQ-GEN-097..098).
package spritesheet

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"sort"
)

// Sprite is one packed icon.
type Sprite struct {
	Name   string `json:"name"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	W      int    `json:"w"`
	H      int    `json:"h"`
	SHA256 string `json:"sha256,omitempty"`
}

// Result is the packed atlas.
type Result struct {
	Sprites  []Sprite
	Atlas    *image.RGBA
	Atlas2x  *image.RGBA
	Width    int
	Height   int
	Width2x  int
	Height2x int
}

// Icon is one preprocess input.
type Icon struct {
	Name string
	PNG  []byte
}

// Preprocess decodes and de-duplicates icons deterministically (REQ-GEN-097).
func Preprocess(icons []Icon) ([]Icon, error) {
	seen := map[[32]byte]bool{}
	out := []Icon{}
	sort.Slice(icons, func(i, j int) bool { return icons[i].Name < icons[j].Name })
	for _, ic := range icons {
		if _, err := png.Decode(bytes.NewReader(ic.PNG)); err != nil {
			return nil, fmt.Errorf("icon %s: %w", ic.Name, err)
		}
		h := sha256.Sum256(ic.PNG)
		if seen[h] {
			continue
		}
		seen[h] = true
		out = append(out, ic)
	}
	return out, nil
}

// Pack packs icons in a shelf layout (REQ-GEN-098).
func Pack(icons []Icon, maxWidth int) (*Result, error) {
	if maxWidth <= 0 {
		maxWidth = 512
	}
	pre, err := Preprocess(icons)
	if err != nil {
		return nil, err
	}
	x, y, rowH := 0, 0, 0
	width := 0
	sprites := []Sprite{}
	images := []*image.RGBA{}
	for _, ic := range pre {
		img, _ := png.Decode(bytes.NewReader(ic.PNG)) // Preprocess already validated PNG decoding.
		b := img.Bounds()
		w, h := b.Dx(), b.Dy()
		if x+w > maxWidth && x > 0 {
			x = 0
			y += rowH
			rowH = 0
		}
		if x+w > width {
			width = x + w
		}
		sprites = append(sprites, Sprite{Name: ic.Name, X: x, Y: y, W: w, H: h})
		rgba := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
		images = append(images, rgba)
		x += w
		if h > rowH {
			rowH = h
		}
	}
	height := y + rowH
	atlas := image.NewRGBA(image.Rect(0, 0, width, height))
	for i, sp := range sprites {
		draw.Draw(atlas, image.Rect(sp.X, sp.Y, sp.X+sp.W, sp.Y+sp.H), images[i], image.Point{}, draw.Src)
	}
	atlas2x := image.NewRGBA(image.Rect(0, 0, width*2, height*2))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			c := atlas.RGBAAt(x, y)
			atlas2x.SetRGBA(2*x, 2*y, c)
			atlas2x.SetRGBA(2*x+1, 2*y, c)
			atlas2x.SetRGBA(2*x, 2*y+1, c)
			atlas2x.SetRGBA(2*x+1, 2*y+1, c)
		}
	}
	return &Result{Sprites: sprites, Atlas: atlas, Atlas2x: atlas2x, Width: width, Height: height, Width2x: width * 2, Height2x: height * 2}, nil
}

// LoadDir loads all PNG files from dir as icons.
func LoadDir(dir string) ([]Icon, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	icons := []Icon{}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".png" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		icons = append(icons, Icon{Name: e.Name(), PNG: b})
	}
	return icons, nil
}

// Write writes sprites.json, sprites@2x.json, sprites.png and sprites@2x.png into dir (P1 names).
func Write(dir string, res *Result) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	// MapLibre sprite format: a flat map keyed by sprite name, each entry carrying
	// its pixel rect plus content/stretch/sdf metadata. The previous
	// {textureWidth, textureHeight, sprites: [...]} shape is not a valid sprite
	// document, so MapLibre rejected the atlas and every symbol layer resolved
	// icon-image to null.
	b := marshalSpriteDocument(res, 1)
	if err := os.WriteFile(filepath.Join(dir, "sprites.json"), b, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "sprites@2x.json"), marshalSpriteDocument(res, 2), 0o644); err != nil {
		return err
	}
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, res.Atlas); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "sprites.png"), pngBuf.Bytes(), 0o644); err != nil {
		return err
	}
	var png2 bytes.Buffer
	if err := png.Encode(&png2, res.Atlas2x); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "sprites@2x.png"), png2.Bytes(), 0o644); err != nil {
		return err
	}
	return nil
}

// marshalSpriteDocument renders the MapLibre sprite index.
//
// Format (per MapLibre/Mapbox sprite spec): an object whose keys are sprite
// names, each with x/y/width/height in atlas pixels, pixelRatio, and the
// content/stretch/sdf metadata. Emitting the internal packing struct instead
// makes the whole document invalid, which silently disables every icon.
func marshalSpriteDocument(res *Result, pixelRatio int) []byte {
	atlasW, atlasH := res.Width, res.Height
	if pixelRatio == 2 {
		atlasW, atlasH = res.Width2x, res.Height2x
		if atlasW == 0 {
			atlasW, atlasH = res.Width*2, res.Height*2
		}
	}
	doc := make(map[string]any, len(res.Sprites))
	for _, sp := range res.Sprites {
		x, y, w, h := sp.X, sp.Y, sp.W, sp.H
		if pixelRatio == 2 {
			x, y, w, h = x*2, y*2, w*2, h*2
		}
		// Guard against a degenerate atlas: a sprite outside the texture cannot be
		// sampled and would render as a blank box.
		if w <= 0 || h <= 0 || x < 0 || y < 0 || x+w > atlasW || y+h > atlasH {
			continue
		}
		doc[sp.Name] = map[string]any{
			"x": x, "y": y, "width": w, "height": h,
			"pixelRatio": pixelRatio,
			"content":    []int{x, y, w, h},
			"stretch":    []int{0, 0, 0, 0},
			"sdf":        false,
		}
	}
	b, _ := json.MarshalIndent(doc, "", "  ")
	return b
}
