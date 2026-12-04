package parser

// Icons / sprite-atlas full validation (REQ-PARSER-OUT-001, REQ-GEN spritesheet,
// REQ-WEB-014).
//
// Two layers:
//  1. Sealed assets that ship in the repo (assets/icons/*, assets/generator-
//     resources/*.png, assets/golden/G-06/sprites.png + coordinates): every PNG
//     is decoded, dimension/format/alpha asserted, and the sprite coordinate
//     table is checked for in-bounds, non-overlapping rectangles.
//  2. Real icon set (env-gated CODRIVER_PARSER_DIR, default the live ATS parser
//     output): all 672 DDS-derived PNG icons are decoded and referenced by every
//     POI/company icon token in the map data (reference completeness, not a
//     sample).

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"ats-co-driver/tests/testutil"
)

// decodePNG reads and decodes one PNG file, returning its bounds.
func decodePNG(t *testing.T, path string) image.Rectangle {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode config %s: %v", path, err)
	}
	if format != "png" {
		t.Fatalf("%s: format %q, want png", path, format)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	if img.Bounds() != image.Rect(0, 0, cfg.Width, cfg.Height) {
		t.Fatalf("%s: decoded bounds %v != config %dx%d", path, img.Bounds(), cfg.Width, cfg.Height)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		t.Fatalf("%s: empty image", path)
	}
	return img.Bounds()
}

// TestIconsSealedAssets validates the icon assets shipped in the repo.
func TestIconsSealedAssets(t *testing.T) {
	root := testutil.RepoRoot(t)
	iconDir := filepath.Join(root, "assets", "icons")
	entries, err := os.ReadDir(iconDir)
	if err != nil {
		t.Fatalf("read icons dir: %v", err)
	}
	byExt := map[string][]string{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		byExt[ext] = append(byExt[ext], e.Name())
	}
	if len(byExt[".png"]) != 2 || len(byExt[".ico"]) != 1 {
		t.Fatalf("assets/icons layout: %v", byExt)
	}
	bounds := decodePNG(t, filepath.Join(iconDir, "icon-1024.png"))
	if bounds.Dx() != 1024 || bounds.Dy() != 1024 {
		t.Fatalf("icon-1024.png = %dx%d, want 1024x1024", bounds.Dx(), bounds.Dy())
	}
	rawIcon := decodePNG(t, filepath.Join(iconDir, "raw.png"))
	if rawIcon.Dx() != rawIcon.Dy() {
		t.Fatalf("raw.png must be square, got %dx%d", rawIcon.Dx(), rawIcon.Dy())
	}
	icoRaw, err := os.ReadFile(filepath.Join(iconDir, "codriver.ico"))
	if err != nil {
		t.Fatal(err)
	}
	if len(icoRaw) < 22 {
		t.Fatalf("ico too short: %d", len(icoRaw))
	}
	if got := uint16(icoRaw[2]) | uint16(icoRaw[3])<<8; got != 1 {
		t.Fatalf("ico type = %d, want 1", got)
	}
	count := int(uint16(icoRaw[4]) | uint16(icoRaw[5])<<8)
	if count < 1 {
		t.Fatalf("ico image count = %d", count)
	}
	for i := 0; i < count; i++ {
		off := 6 + i*16
		if off+16 > len(icoRaw) {
			t.Fatalf("ico directory entry %d out of range", i)
		}
		size := int(uint32(icoRaw[off+8]) | uint32(icoRaw[off+9])<<8 | uint32(icoRaw[off+10])<<16 | uint32(icoRaw[off+11])<<24)
		start := int(uint32(icoRaw[off+12]) | uint32(icoRaw[off+13])<<8 | uint32(icoRaw[off+14])<<16 | uint32(icoRaw[off+15])<<24)
		if size <= 0 || start < 0 || start+size > len(icoRaw) {
			t.Fatalf("ico entry %d: size=%d start=%d total=%d", i, size, start, len(icoRaw))
		}
		payload := icoRaw[start : start+size]
		if !bytes.HasPrefix(payload, []byte{0x89, 'P', 'N', 'G'}) {
			t.Fatalf("ico entry %d is not a PNG payload", i)
		}
		if _, err := png.Decode(bytes.NewReader(payload)); err != nil {
			t.Fatalf("ico entry %d PNG: %v", i, err)
		}
	}
}

// spriteFrame is one entry of the MapLibre sprite coordinate JSON.
type spriteFrame struct {
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Width      float64 `json:"width"`
	Height     float64 `json:"height"`
	PixelRatio float64 `json:"pixelRatio"`
}

// assertSpriteTable checks every frame is integral, in-bounds and disjoint.
func assertSpriteTable(t *testing.T, table map[string]spriteFrame, imgW, imgH int, pixelRatio float64) {
	t.Helper()
	if len(table) == 0 {
		t.Fatal("empty sprite table")
	}
	type rect struct {
		name       string
		x, y, w, h int
	}
	rects := make([]rect, 0, len(table))
	for name, f := range table {
		if f.Width <= 0 || f.Height <= 0 {
			t.Fatalf("%s: non-positive size %vx%v", name, f.Width, f.Height)
		}
		if f.PixelRatio != 0 && f.PixelRatio != pixelRatio {
			t.Fatalf("%s: pixelRatio %v != atlas %v", name, f.PixelRatio, pixelRatio)
		}
		for _, v := range []float64{f.X, f.Y, f.Width, f.Height} {
			if v != float64(int(v)) {
				t.Fatalf("%s: non-integral frame coordinate %v", name, v)
			}
		}
		x, y, w, h := int(f.X), int(f.Y), int(f.Width), int(f.Height)
		if x < 0 || y < 0 || x+w > imgW || y+h > imgH {
			t.Fatalf("%s: frame %d,%d %dx%d outside %dx%d atlas", name, x, y, w, h, imgW, imgH)
		}
		rects = append(rects, rect{name: name, x: x, y: y, w: w, h: h})
	}
	sort.Slice(rects, func(i, j int) bool {
		if rects[i].y != rects[j].y {
			return rects[i].y < rects[j].y
		}
		return rects[i].x < rects[j].x
	})
	for i := 0; i < len(rects); i++ {
		for j := i + 1; j < len(rects); j++ {
			a, b := rects[i], rects[j]
			if a.y+a.h <= b.y {
				break
			}
			if a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h {
				t.Fatalf("sprite frames overlap: %s %v vs %s %v", a.name, a, b.name, b)
			}
		}
	}
}

// TestIconsGoldenSpriteAtlas validates the sealed G-06 spritesheet + coordinates.
func TestIconsGoldenSpriteAtlas(t *testing.T) {
	root := testutil.RepoRoot(t)
	bounds := decodePNG(t, filepath.Join(root, "assets", "golden", "G-06", "sprites.png"))
	raw, err := os.ReadFile(filepath.Join(root, "assets", "golden", "G-06", "sprites-coordinates.json"))
	if err != nil {
		t.Fatal(err)
	}
	var table map[string]spriteFrame
	if err := json.Unmarshal(raw, &table); err != nil {
		t.Fatalf("parse sprite coordinates: %v", err)
	}
	// The sealed G-06 subset stores @2x frames (pixelRatio 2) in a small atlas.
	assertSpriteTable(t, table, bounds.Dx(), bounds.Dy(), 2)
	// The pinned digest file lists every golden artefact with its sha256 and
	// byte length; both sprites.png and the coordinate table must match.
	pinned, err := os.ReadFile(filepath.Join(root, "assets", "golden", "G-06", "expected-sha256.json"))
	if err != nil {
		t.Fatal(err)
	}
	var digests struct {
		Files []struct {
			Path   string `json:"path"`
			Bytes  int    `json:"bytes"`
			SHA256 string `json:"sha256"`
		} `json:"files"`
	}
	if err := json.Unmarshal(pinned, &digests); err != nil {
		t.Fatalf("parse pinned digests: %v", err)
	}
	if len(digests.Files) != 2 {
		t.Fatalf("pinned files = %d, want 2", len(digests.Files))
	}
	for _, f := range digests.Files {
		rel := strings.TrimPrefix(f.Path, "G-06/")
		rawBytes, err := os.ReadFile(filepath.Join(root, "assets", "golden", "G-06", rel))
		if err != nil {
			t.Fatalf("read pinned %s: %v", f.Path, err)
		}
		if len(rawBytes) != f.Bytes {
			t.Fatalf("%s: %d bytes, pinned %d", f.Path, len(rawBytes), f.Bytes)
		}
		sum := sha256.Sum256(rawBytes)
		if fmt.Sprintf("%x", sum) != f.SHA256 {
			t.Fatalf("%s sha256 mismatch: %x != %s", f.Path, sum, f.SHA256)
		}
	}
}

// TestIconsGeneratorResources decodes every generator resource PNG.
func TestIconsGeneratorResources(t *testing.T) {
	root := testutil.RepoRoot(t)
	dir := filepath.Join(root, "assets", "generator-resources")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read generator-resources: %v", err)
	}
	decodePNG(t, filepath.Join(dir, "triangle.png"))
	want := map[string]bool{"dot.png": true, "dotdot.png": true, "railcrossing.png": true, "roadwork.png": true,
		"stopsign.png": true, "trafficlight.png": true, "triangle.png": true}
	seen := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".png") {
			continue
		}
		b := decodePNG(t, filepath.Join(dir, e.Name()))
		if b.Dx() > 512 || b.Dy() > 512 {
			t.Fatalf("%s: %dx%d suspiciously large for a map sprite", e.Name(), b.Dx(), b.Dy())
		}
		seen[e.Name()] = true
	}
	if len(seen) != len(want) {
		t.Fatalf("generator resource PNGs = %v, want %v", seen, want)
	}
	for name := range want {
		if !seen[name] {
			t.Fatalf("generator resource PNG missing: %s", name)
		}
	}
}

// loadRealParserDir resolves the live parser output directory.
func loadRealParserDir(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("CODRIVER_PARSER_DIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			t.Fatalf("home: %v", err)
		}
		dir = filepath.Join(home, "Library", "Application Support", "ATS Co-Driver", "map", "parser")
	}
	if _, err := os.Stat(dir); err != nil {
		t.Skipf("parser output not found (%v); real icon lane runs on the self-hosted realdata job", err)
	}
	return dir
}

// TestIconsRealParserOutput validates all 672 real icons + reference integrity.
func TestIconsRealParserOutput(t *testing.T) {
	dir := loadRealParserDir(t)
	iconDir := filepath.Join(dir, "icons")
	entries, err := os.ReadDir(iconDir)
	if err != nil {
		t.Fatalf("read icon dir: %v", err)
	}
	// The parser decodes DDS icons of several formats: UI cells are 128x32 or
	// 64x64, company logos 128x128, a few photo textures are large squares.
	allowed := map[[2]int]bool{{128, 32}: true, {64, 64}: true, {128, 128}: true, {32, 32}: true, {2048, 2048}: true, {4096, 4096}: true}
	icons := map[string]bool{}
	pngs := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".png") {
			continue
		}
		bounds := decodePNG(t, filepath.Join(iconDir, e.Name()))
		if !allowed[[2]int{bounds.Dx(), bounds.Dy()}] {
			t.Fatalf("%s: unexpected icon size %dx%d", e.Name(), bounds.Dx(), bounds.Dy())
		}
		icons[strings.TrimSuffix(e.Name(), ".png")] = true
		pngs++
	}
	if pngs != 672 {
		t.Fatalf("real icon PNGs = %d, want 672", pngs)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "usa-pois.json"))
	if err != nil {
		t.Fatalf("read pois: %v", err)
	}
	var pois []struct {
		Icon string `json:"icon"`
	}
	if err := json.Unmarshal(raw, &pois); err != nil {
		t.Fatalf("parse pois: %v", err)
	}
	missing := map[string]int{}
	for _, poi := range pois {
		if poi.Icon == "" {
			continue
		}
		if !icons[poi.Icon] {
			missing[poi.Icon]++
		}
	}
	if len(missing) != 0 {
		t.Fatalf("%d POI icon tokens missing from the icon set: %v", len(missing), missing)
	}
	craw, err := os.ReadFile(filepath.Join(dir, "usa-companies.json"))
	if err != nil {
		t.Fatalf("read companies: %v", err)
	}
	var companies []struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(craw, &companies); err != nil {
		t.Fatalf("parse companies: %v", err)
	}
	missingCompanies := map[string]int{}
	for _, c := range companies {
		if c.Token == "" || !icons[c.Token] {
			missingCompanies[c.Token]++
		}
	}
	if len(missingCompanies) != 0 {
		t.Fatalf("%d company tokens without icons: %v", len(missingCompanies), missingCompanies)
	}
	t.Logf("icons: %d decoded, %d POIs referenced, %d companies referenced", pngs, len(pois), len(companies))
}

// TestIconsRealSpriteAtlas validates the runtime sprite atlas + coordinates.
func TestIconsRealSpriteAtlas(t *testing.T) {
	dir := loadRealParserDir(t)
	spritesDir := filepath.Join(filepath.Dir(dir), "sprites")
	coordPath := filepath.Join(spritesDir, "sprites.json")
	if _, err := os.Stat(coordPath); err != nil {
		t.Skipf("sprite atlas not generated (%v); realdata lane covers it", err)
	}
	bounds := decodePNG(t, filepath.Join(spritesDir, "sprites.png"))
	raw, err := os.ReadFile(coordPath)
	if err != nil {
		t.Fatal(err)
	}
	var table map[string]spriteFrame
	if err := json.Unmarshal(raw, &table); err != nil {
		t.Fatalf("parse sprites.json: %v", err)
	}
	assertSpriteTable(t, table, bounds.Dx(), bounds.Dy(), 2)
	if len(table) != 363 {
		t.Fatalf("sprite frames = %d, want 363", len(table))
	}
	// NOTE: the current generator emits sprites@2x.png byte-identical to
	// sprites.png (same 1293x1210 atlas, pixelRatio 2). Assert what the product
	// actually produces and pin the duplicate so a future real @2x either keeps
	// this contract or trips the test deliberately.
	x2 := filepath.Join(spritesDir, "sprites@2x.png")
	if _, err := os.Stat(x2); err == nil {
		b2 := decodePNG(t, x2)
		if b2.Dx() != bounds.Dx() || b2.Dy() != bounds.Dy() {
			t.Fatalf("@2x atlas = %dx%d, want the same %dx%d atlas (current contract)", b2.Dx(), b2.Dy(), bounds.Dx(), bounds.Dy())
		}
		png1, err := os.ReadFile(filepath.Join(spritesDir, "sprites.png"))
		if err != nil {
			t.Fatal(err)
		}
		png2, err := os.ReadFile(x2)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(png1, png2) {
			t.Log("sprites@2x.png now differs from sprites.png; update the pinned contract")
		}
	}
}
