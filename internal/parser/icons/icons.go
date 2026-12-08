// Package icons ports the parser's .mat -> TOBJ -> DDS -> PNG icon pipeline
// (REQ-PARSER-BIN-022..024, REQ-PARSER-OUT-024).
package icons

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"ats-co-driver/internal/parser/dds"
	"ats-co-driver/internal/parser/def"
	"ats-co-driver/internal/parser/sii"
)

// Source is one icon material: the TOBJ path and optional SDF aux table.
type Source struct {
	Path string
	SDF  []float64
}

var (
	effectRe   = regexp.MustCompile(`(?m)^\s*effect\s*:\s*"([^"]+)"`)
	materialRe = regexp.MustCompile(`(?m)^\s*material\s*:\s*"([^"]+)"`)
	sourceRe   = regexp.MustCompile(`(?m)^\s*source\s*:\s*"([^"]+)"`)
	auxRe      = regexp.MustCompile(`(?m)^\s*aux\[(\d+)\]\s*:\s*\{([^}]*)\}`)
)

// mapIconNames is the hard-coded material/ui/map set from REQ-PARSER-BIN-022.
var mapIconNames = map[string]bool{
	"viewpoint": true, "photo_sight_captured": true, "parking_ico": true,
	"gas_ico": true, "service_ico": true, "weigh_station_ico": true,
	"dealer_ico": true, "garage_large_ico": true, "recruitment_ico": true,
	"city_names_ico": true, "companies_ico": true, "road_numbers_ico": true,
	"map0": true, "map1": true, "map2": true, "map3": true,
}

var iconDirs = []struct {
	dir     string
	prefix  string
	filter  func(string) bool
	mapKeys bool
}{
	{"material/ui/map/road", "road_", func(f string) bool {
		return strings.HasPrefix(f, "road_") && strings.HasSuffix(f, ".mat")
	}, false},
	{"material/ui/company/small", "", func(f string) bool {
		return strings.HasSuffix(f, ".mat")
	}, false},
	{"material/ui/map", "", func(f string) bool {
		return strings.HasSuffix(f, ".mat")
	}, true},
}

// Scan reads the three icon material directories and returns key -> source.
// mapName (usa/europe) prefixes the map0..3 keys and the stitched map4k key.
func Scan(entries def.Entries, mapName string) (map[string]Source, error) {
	out := map[string]Source{}
	for _, group := range iconDirs {
		files, err := entries.Files(group.dir)
		if err != nil {
			return nil, fmt.Errorf("icons: list %s: %w", group.dir, err)
		}
		if len(files) == 0 {
			return nil, fmt.Errorf("icons: required directory %s is missing or empty", group.dir)
		}
		for _, file := range files {
			if !group.filter(file) {
				continue
			}
			key := strings.TrimSuffix(strings.TrimPrefix(file, group.prefix), ".mat")
			if group.mapKeys && !mapIconNames[strings.ToLower(key)] {
				continue
			}
			if strings.HasPrefix(key, "map") && len(key) == 4 && key[3] >= '0' && key[3] <= '3' {
				key = mapName + "-" + key
			}
			data, err := entries.Read(path.Join(group.dir, file))
			if err != nil {
				return nil, fmt.Errorf("icons: read %s/%s: %w", group.dir, file, err)
			}
			src, ok, err := parseMaterial(data, path.Join(group.dir, file))
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
			out[key] = src
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("icons: no icon materials found")
	}
	return out, nil
}

// parseMaterial extracts the texture source and SDF aux table from a .mat
// property list. Real .mat files are bare property lists (no SiiNunit wrapper).
func parseMaterial(data []byte, name string) (Source, bool, error) {
	if bytes.HasPrefix(data, []byte("3nK")) {
		dec, err := sii.Decrypt3nk(data)
		if err != nil {
			return Source{}, false, fmt.Errorf("icons: decrypt %s: %w", name, err)
		}
		data = dec
	}
	text := string(data)
	effect := ""
	if m := effectRe.FindStringSubmatch(text); m != nil {
		effect = m[1]
	}
	material := ""
	if m := materialRe.FindStringSubmatch(text); m != nil {
		material = m[1]
	}
	if effect == "" && material == "" {
		return Source{}, false, nil
	}
	m := sourceRe.FindStringSubmatch(text)
	if m == nil {
		return Source{}, false, fmt.Errorf("icons: %s has no texture source", name)
	}
	src := strings.TrimPrefix(m[1], "/")
	var sdf []float64
	if strings.Contains(effect, "sdf") {
		sdf = parseAux(text)
	}
	return Source{Path: path.Join(path.Dir(name), src), SDF: sdf}, true, nil
}

func parseAux(text string) []float64 {
	rows := [5][4]float64{}
	found := false
	for _, m := range auxRe.FindAllStringSubmatch(text, -1) {
		idx, err := strconv.Atoi(m[1])
		if err != nil || idx < 0 || idx >= len(rows) {
			continue
		}
		parts := strings.Split(m[2], ",")
		if len(parts) < 4 {
			continue
		}
		for i := 0; i < 4; i++ {
			v, err := strconv.ParseFloat(strings.TrimSpace(parts[i]), 64)
			if err != nil {
				return nil
			}
			rows[idx][i] = v
		}
		found = true
	}
	if !found {
		return nil
	}
	out := make([]float64, 0, 20)
	for _, row := range rows {
		out = append(out, row[:]...)
	}
	return out
}

// Build decodes every source to PNG. Missing/skipped materials are returned in
// warnings; a source that decodes but cannot be written is an error.
func Build(entries def.Entries, sources map[string]Source) (map[string][]byte, []string, error) {
	keys := make([]string, 0, len(sources))
	for k := range sources {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make(map[string][]byte, len(keys)+1)
	images := map[string]image.Image{}
	var warnings []string
	for _, key := range keys {
		data, err := entries.Read(sources[key].Path)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("could not find %s", sources[key].Path))
			continue
		}
		img, err := dds.Decode(data, sources[key].SDF)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", key, err))
			continue
		}
		images[key] = img
	}
	if len(images) == 0 {
		return nil, warnings, fmt.Errorf("icons: no decodable icon materials")
	}
	mapName := ""
	for key := range images {
		if strings.HasSuffix(key, "-map0") {
			mapName = strings.TrimSuffix(key, "-map0")
			break
		}
	}
	if mapName != "" {
		var parts []image.Image
		for i := 0; i < 4; i++ {
			img := images[fmt.Sprintf("%s-map%d", mapName, i)]
			if img == nil {
				// The 4K map background is optional: some GDEFLATE map
				// textures cannot be decoded, and the dashboard does not use
				// this atlas. Keep the individual icons instead of failing.
				warnings = append(warnings, fmt.Sprintf("missing %s-map%d; skipping %s-map4k", mapName, i, mapName))
				parts = nil
				break
			}
			b := img.Bounds()
			if b.Dx() != b.Dy() {
				warnings = append(warnings, fmt.Sprintf("%s-map%d is not square (%dx%d); skipping %s-map4k", mapName, i, b.Dx(), b.Dy(), mapName))
				parts = nil
				break
			}
			if len(parts) > 0 && b.Dx() != parts[0].Bounds().Dx() {
				warnings = append(warnings, "map tiles have different sizes; skipping "+mapName+"-map4k")
				parts = nil
				break
			}
			parts = append(parts, img)
		}
		if len(parts) != 4 {
			parts = nil
		}
		if len(parts) == 0 {
			goto encoded
		}
		size := parts[0].Bounds().Dx()
		stitched := image.NewNRGBA(image.Rect(0, 0, size*2, size*2))
		draw.Draw(stitched, image.Rect(0, 0, size, size), parts[0], image.Point{}, draw.Src)
		draw.Draw(stitched, image.Rect(0, size, size, size*2), parts[1], image.Point{}, draw.Src)
		draw.Draw(stitched, image.Rect(size, 0, size*2, size), parts[2], image.Point{}, draw.Src)
		draw.Draw(stitched, image.Rect(size, size, size*2, size*2), parts[3], image.Point{}, draw.Src)
		map4k := mapName + "-map4k"
		if _, exists := images[map4k]; exists {
			return nil, warnings, fmt.Errorf("icons: an icon with name %s already exists", map4k)
		}
		images[map4k] = stitched
	}
encoded:
	keys = keys[:0]
	for k := range images {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		var buf bytes.Buffer
		if err := png.Encode(&buf, images[key]); err != nil {
			return nil, warnings, fmt.Errorf("icons: encode %s: %w", key, err)
		}
		out[key] = buf.Bytes()
	}
	return out, warnings, nil
}

// Write writes one <key>.png per icon into dir.
func Write(dir string, icons map[string][]byte) error {
	if err := osMkdirAll(dir); err != nil {
		return err
	}
	keys := make([]string, 0, len(icons))
	for k := range icons {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if err := osWriteFile(path.Join(dir, key+".png"), icons[key]); err != nil {
			return fmt.Errorf("icons: write %s: %w", key, err)
		}
	}
	return nil
}

// Test seams keep the writer's filesystem failures injectable.
var (
	osMkdirAll = func(dir string) error {
		return os.MkdirAll(dir, 0o755)
	}
	osWriteFile = func(name string, data []byte) error {
		return os.WriteFile(name, data, 0o644)
	}
)
