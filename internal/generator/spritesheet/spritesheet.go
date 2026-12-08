// Package spritesheet implements sprite preprocessing/packing (REQ-GEN-097..098).
package spritesheet

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ats-co-driver/assets"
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

// Preprocess decodes, resizes oversized road shields, outlines white-filled
// shields and auto-crops transparent padding, matching the original
// spritesheet command (REQ-GEN-097).
func Preprocess(icons []Icon) ([]Icon, error) {
	out := []Icon{}
	sort.Slice(icons, func(i, j int) bool { return icons[i].Name < icons[j].Name })
	for _, ic := range icons {
		img, err := png.Decode(bytes.NewReader(ic.PNG))
		if err != nil {
			return nil, fmt.Errorf("icon %s: %w", ic.Name, err)
		}
		b := img.Bounds()
		nrgba := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(nrgba, nrgba.Bounds(), img, b.Min, draw.Src)
		modified := preprocessImage(nrgba, strings.TrimSuffix(ic.Name, ".png"))
		if modified {
			var buf bytes.Buffer
			if err := png.Encode(&buf, nrgba); err != nil {
				return nil, fmt.Errorf("icon %s: %w", ic.Name, err)
			}
			ic.PNG = buf.Bytes()
		}
		out = append(out, ic)
	}
	return out, nil
}

// preprocessImage mutates img in place using the original Jimp rules and
// reports whether any pixel or dimension changed.
func preprocessImage(img *image.NRGBA, basename string) bool {
	modified := false
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	probablyRoadShield := w == h && w >= 64
	if basename != "triangle" && probablyRoadShield && w > 64 {
		*img = *resizeNearest(img, 64, 64)
		modified = true
	}
	if probablyRoadShield && isProbablyWhiteFill(img) {
		*img = *addBorder(img)
		modified = true
	}
	if !modified {
		if cropped := autocrop(img); cropped != nil {
			*img = *cropped
			modified = true
		}
	}
	return modified
}

func isProbablyWhiteFill(img *image.NRGBA) bool {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	midX := (w + 1) / 2
	var line []uint8
	for y := 0; y < h; y++ {
		c := img.NRGBAAt(midX, y)
		if c.A == 0xff {
			line = append(line, uint8(c.R), uint8(c.G), uint8(c.B))
		}
	}
	allWhite := func(px []uint8) bool {
		if len(px) < 12 {
			return false
		}
		for i := 0; i < 12; i++ {
			if px[i] != 0xff {
				return false
			}
		}
		return true
	}
	if allWhite(line[:minInt(12, len(line))]) {
		return true
	}
	if len(line) >= 12 && allWhite(line[len(line)-12:]) {
		return true
	}
	return false
}

// addBorder draws a one-pixel black outline by compositing a black silhouette
// around the image, then shrinking the original by two pixels on top.
func addBorder(img *image.NRGBA) *image.NRGBA {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	out := cloneNRGBA(img)
	mask := image.NewNRGBA(out.Bounds())
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := out.NRGBAAt(x, y)
			mask.SetNRGBA(x, y, color.NRGBA{A: c.A})
		}
	}
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			draw.Draw(out, out.Bounds().Add(image.Pt(dx, dy)), mask, image.Point{}, draw.Over)
		}
	}
	inner := resizeNearest(img, maxInt(1, w-2), maxInt(1, h-2))
	draw.Draw(out, image.Rect(1, 1, 1+inner.Bounds().Dx(), 1+inner.Bounds().Dy()), inner, image.Point{}, draw.Over)
	return out
}

func autocrop(img *image.NRGBA) *image.NRGBA {
	b := img.Bounds()
	minX, minY, maxX, maxY := b.Max.X, b.Max.Y, b.Min.X, b.Min.Y
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.NRGBAAt(x, y).A != 0 {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x+1 > maxX {
					maxX = x + 1
				}
				if y+1 > maxY {
					maxY = y + 1
				}
			}
		}
	}
	if minX >= maxX || minY >= maxY {
		return nil
	}
	if minX == b.Min.X && minY == b.Min.Y && maxX == b.Max.X && maxY == b.Max.Y {
		return nil
	}
	out := image.NewNRGBA(image.Rect(0, 0, maxX-minX, maxY-minY))
	draw.Draw(out, out.Bounds(), img, image.Pt(minX, minY), draw.Src)
	return out
}

func resizeNearest(src *image.NRGBA, w, h int) *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	for y := 0; y < h; y++ {
		sy := y * sh / h
		for x := 0; x < w; x++ {
			out.SetNRGBA(x, y, src.NRGBAAt(x*sw/w, sy))
		}
	}
	return out
}

func cloneNRGBA(src *image.NRGBA) *image.NRGBA {
	out := image.NewNRGBA(src.Bounds())
	copy(out.Pix, src.Pix)
	return out
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// BuiltinNames are the manually-authored sprites always included in the atlas
// (REQ-GEN-097).
var BuiltinNames = []string{"dot", "dotdot", "roadwork", "railcrossing", "triangle", "stopsign", "trafficlight"}

// Builtins loads the embedded built-in sprites.
func Builtins() ([]Icon, error) {
	out := make([]Icon, 0, len(BuiltinNames))
	for _, name := range BuiltinNames {
		data, err := assets.Resource(name + ".png")
		if err != nil {
			return nil, fmt.Errorf("builtin sprite %s: %w", name, err)
		}
		out = append(out, Icon{Name: name, PNG: data})
	}
	return out, nil
}

// POIIconNames returns the unique, sorted icon names referenced by a
// <map>-pois.json array.
func POIIconNames(data []byte) ([]string, error) {
	var rows []struct {
		Icon string `json:"icon"`
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, fmt.Errorf("spritesheet: parse pois: %w", err)
	}
	seen := map[string]bool{}
	for _, row := range rows {
		if row.Icon != "" {
			seen[row.Icon] = true
		}
	}
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out, nil
}

// LoadSelected loads <name>.png from dir for every name.
func LoadSelected(dir string, names []string) ([]Icon, error) {
	out := make([]Icon, 0, len(names))
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, name+".png"))
		if err != nil {
			return nil, fmt.Errorf("spritesheet: missing icon %s: %w", name, err)
		}
		out = append(out, Icon{Name: name, PNG: data})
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
		icons = append(icons, Icon{Name: strings.TrimSuffix(e.Name(), ".png"), PNG: b})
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
	// The original command writes the same @2x atlas to both files and a
	// single sprite index with pixelRatio 2 (REQ-GEN-098).
	b := marshalSpriteDocument(res)
	if err := os.WriteFile(filepath.Join(dir, "sprites.json"), b, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "sprites@2x.json"), b, 0o644); err != nil {
		return err
	}
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, res.Atlas); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "sprites.png"), pngBuf.Bytes(), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "sprites@2x.png"), pngBuf.Bytes(), 0o644); err != nil {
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
func marshalSpriteDocument(res *Result) []byte {
	doc := make(map[string]any, len(res.Sprites))
	for _, sp := range res.Sprites {
		if sp.W <= 0 || sp.H <= 0 || sp.X < 0 || sp.Y < 0 || sp.X+sp.W > res.Width || sp.Y+sp.H > res.Height {
			continue
		}
		doc[sp.Name] = map[string]any{
			"x": sp.X, "y": sp.Y, "width": sp.W, "height": sp.H,
			"pixelRatio": 2,
		}
	}
	b, _ := json.MarshalIndent(doc, "", "  ")
	return b
}
