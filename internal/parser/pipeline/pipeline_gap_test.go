package pipeline

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"path"
	"testing"

	"os"
	"path/filepath"

	"ats-co-driver/internal/parser/mapfiles"
	"ats-co-driver/internal/parser/scs"
)

// synthArchive builds an in-memory hashfs archive with directory entries.
type synthArchive struct {
	buf     bytes.Buffer
	archive *scs.Archive
}

func newSynthArchive(t *testing.T, archivePath string) *synthArchive {
	t.Helper()
	a := &scs.Archive{Path: archivePath, ByHash: map[uint64]*scs.Entry{}}
	return &synthArchive{archive: a}
}

func (s *synthArchive) addDir(t *testing.T, dirPath string, subdirs, files []string) {
	t.Helper()
	var payload bytes.Buffer
	_ = binary.Write(&payload, binary.LittleEndian, uint32(len(subdirs)+len(files)))
	for _, name := range subdirs {
		_ = payload.WriteByte(byte(len(name) + 1))
	}
	for _, name := range files {
		_ = payload.WriteByte(byte(len(name)))
	}
	for _, name := range subdirs {
		_ = payload.WriteByte('/')
		payload.WriteString(name)
	}
	for _, name := range files {
		payload.WriteString(name)
	}
	off := s.buf.Len()
	s.buf.Write(payload.Bytes())
	e := &scs.Entry{IsDir: true, Metas: []scs.Meta{{Type: 128, Plain: scs.PlainMeta{Compression: 0, CompressedSize: payload.Len(), Size: payload.Len(), Offset: int64(off)}}}}
	s.archive.ByHash[scs.CityHash64([]byte(dirPath))] = e
}

func (s *synthArchive) addFile(t *testing.T, filePath string, data []byte) {
	t.Helper()
	off := s.buf.Len()
	s.buf.Write(data)
	e := &scs.Entry{Metas: []scs.Meta{{Type: 128, Plain: scs.PlainMeta{Compression: 0, CompressedSize: len(data), Size: len(data), Offset: int64(off)}}}}
	s.archive.ByHash[scs.CityHash64([]byte(filePath))] = e
}

func (s *synthArchive) finish() *scs.Archive {
	s.archive.Bytes = append([]byte(nil), s.buf.Bytes()...)
	return s.archive
}

func sectorBytes() []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, uint32(907))
	_ = binary.Write(&b, binary.LittleEndian, uint64(0))
	_ = binary.Write(&b, binary.LittleEndian, uint32(0))
	_ = binary.Write(&b, binary.LittleEndian, uint32(0)) // items
	_ = binary.Write(&b, binary.LittleEndian, uint32(0)) // nodes
	_ = binary.Write(&b, binary.LittleEndian, uint32(0)) // visible
	return b.Bytes()
}

// addTestIconMaterials gives synthetic archives the three material
// directories and a plain DDS payload so the real icon pipeline can run
// without a full game archive.
func addTestIconMaterials(t *testing.T, s *synthArchive) {
	t.Helper()
	dds, err := os.ReadFile(filepath.Join("..", "..", "..", "assets", "golden", "G-08", "dds", "dxt5.dds"))
	if err != nil {
		t.Fatalf("read icon fixture: %v", err)
	}
	base := func(name, source string) []byte {
		return []byte("material : \"mat\" {\n texture : \"texture\" {\n  source : \"" + source + "\"\n }\n}\n")
	}
	s.addDir(t, "material", []string{"ui"}, nil)
	s.addDir(t, "material/ui", []string{"map", "company"}, nil)
	s.addDir(t, "material/ui/map", []string{"road"}, []string{"viewpoint.mat", "viewpoint.tobj"})
	s.addDir(t, "material/ui/map/road", nil, []string{"road_ico.mat", "road_ico.tobj"})
	s.addDir(t, "material/ui/company", []string{"small"}, nil)
	s.addDir(t, "material/ui/company/small", nil, []string{"company_ico.mat", "company_ico.tobj"})
	s.addFile(t, "material/ui/map/viewpoint.mat", base("viewpoint", "viewpoint.tobj"))
	s.addFile(t, "material/ui/map/viewpoint.tobj", dds)
	s.addFile(t, "material/ui/map/road/road_ico.mat", base("road_ico", "road_ico.tobj"))
	s.addFile(t, "material/ui/map/road/road_ico.tobj", dds)
	s.addFile(t, "material/ui/company/small/company_ico.mat", base("company_ico", "company_ico.tobj"))
	s.addFile(t, "material/ui/company/small/company_ico.tobj", dds)
}

func mapArchive(t *testing.T, archivePath, mbd string, sectorData []byte) *scs.Archive {
	t.Helper()
	s := newSynthArchive(t, archivePath)
	s.addDir(t, "", []string{"map"}, nil)
	s.addDir(t, "map", []string{"usa"}, nil)
	s.addDir(t, "map/usa", nil, []string{mbd, "sec+0000+0000.base"})
	s.addFile(t, path.Join("map/usa", mbd), []byte{1})
	s.addFile(t, "map/usa/sec+0000+0000.base", sectorData)
	return s.finish()
}

func sectorWithNode() []byte { return sectorNodes([]uint64{7}) }

func sectorNodes(uids []uint64) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, uint32(907))
	_ = binary.Write(&b, binary.LittleEndian, uint64(0))
	_ = binary.Write(&b, binary.LittleEndian, uint32(0))
	_ = binary.Write(&b, binary.LittleEndian, uint32(0))         // items
	_ = binary.Write(&b, binary.LittleEndian, uint32(len(uids))) // nodes
	for _, uid := range uids {
		_ = binary.Write(&b, binary.LittleEndian, uid)
		_ = binary.Write(&b, binary.LittleEndian, int32(0))
		_ = binary.Write(&b, binary.LittleEndian, int32(0))
		_ = binary.Write(&b, binary.LittleEndian, int32(0))
		for i := 0; i < 4; i++ {
			_ = binary.Write(&b, binary.LittleEndian, float32(0))
		}
		_ = binary.Write(&b, binary.LittleEndian, uint64(0))
		_ = binary.Write(&b, binary.LittleEndian, uint64(0))
		_ = binary.Write(&b, binary.LittleEndian, uint32(0))
	}
	_ = binary.Write(&b, binary.LittleEndian, uint32(0)) // visible
	return b.Bytes()
}

func TestPipelineSectorBranches(t *testing.T) {
	// Non-map archive in the input list is ignored.
	sector := sectorWithNode()
	a := mapArchive(t, "base_map.scs", "usa.mbd", sector)
	nonMap := &scs.Archive{Path: "def.scs"}
	if _, files, _, _, err := parseSectors([]*scs.Archive{nonMap, a}, func(string, ...any) {}, func(string, int, int) {}); err != nil || files != 1 {
		t.Fatalf("non-map archive: files=%d err=%v", files, err)
	}
	// Duplicate nodes across two sector files are filtered by the shared ignore set.
	s := newSynthArchive(t, "base_map.scs")
	s.addDir(t, "", []string{"map"}, nil)
	s.addDir(t, "map", []string{"usa"}, nil)
	s.addDir(t, "map/usa", nil, []string{"sec+0000+0000.base", "sec+0000+0001.base"})
	s.addFile(t, "map/usa/sec+0000+0000.base", sector)
	s.addFile(t, "map/usa/sec+0000+0001.base", sector)
	dup := s.finish()
	_, files, nodes, _, err := parseSectors([]*scs.Archive{dup}, func(string, ...any) {}, func(string, int, int) {})
	if err != nil || files != 2 || nodes != 1 {
		t.Fatalf("duplicate nodes: files=%d nodes=%d err=%v", files, nodes, err)
	}
	// ReadEntry failure (bad file offset) is logged and skipped.
	badRead := newSynthArchive(t, "base_map.scs")
	badRead.addDir(t, "", []string{"map"}, nil)
	badRead.addDir(t, "map", []string{"usa"}, nil)
	badRead.addDir(t, "map/usa", nil, []string{"sec+0000+0000.base"})
	badRead.archive.ByHash[scs.CityHash64([]byte("map/usa/sec+0000+0000.base"))] = &scs.Entry{Metas: []scs.Meta{{Type: 128, Plain: scs.PlainMeta{Compression: 0, CompressedSize: 8, Size: 8, Offset: 9999}}}}
	var logs int
	if _, files, _, _, err := parseSectors([]*scs.Archive{badRead.finish()}, func(string, ...any) { logs++ }, func(string, int, int) {}); err != nil || files != 1 || logs == 0 {
		t.Fatalf("read failure: files=%d logs=%d err=%v", files, logs, err)
	}
	// walkArchive: unreadable root and missing subdir/read errors.
	badRoot := &scs.Archive{Path: "base_map.scs", ByHash: map[uint64]*scs.Entry{scs.CityHash64([]byte("")): {IsDir: true, Metas: []scs.Meta{{Type: 128, Plain: scs.PlainMeta{Compression: 0, CompressedSize: 2, Size: 2, Offset: 0}}}}}, Bytes: []byte{0, 0}}
	if _, err := walkArchive(badRoot); err == nil {
		t.Fatal("bad directory listing must fail")
	}
	missingSub := newSynthArchive(t, "base_map.scs")
	missingSub.addDir(t, "", []string{"missing"}, nil)
	if paths, err := walkArchive(missingSub.finish()); err != nil || len(paths) != 0 {
		t.Fatalf("missing subdir: paths=%v err=%v", paths, err)
	}
	// ReadPlainData failure on root.
	badPlain := &scs.Archive{Path: "base_map.scs", ByHash: map[uint64]*scs.Entry{scs.CityHash64([]byte("")): {IsDir: true, Metas: []scs.Meta{{Type: 128, Plain: scs.PlainMeta{Compression: 0, CompressedSize: 2, Size: 2, Offset: 99}}}}}, Bytes: []byte{0, 0}}
	if _, err := walkArchive(badPlain); err == nil {
		t.Fatal("bad plain root must fail")
	}
	// Nested subdirectory read failure propagates.
	badNested := newSynthArchive(t, "base_map.scs")
	badNested.addDir(t, "", []string{"map"}, nil)
	badNested.archive.ByHash[scs.CityHash64([]byte("map"))] = &scs.Entry{IsDir: true, Metas: []scs.Meta{{Type: 128, Plain: scs.PlainMeta{Compression: 0, CompressedSize: 2, Size: 2, Offset: 99}}}}
	if _, err := walkArchive(badNested.finish()); err == nil {
		t.Fatal("nested bad dir must fail")
	}
	// Duplicate nodes inside one sector hit the pipeline-level ignore continue.
	single := newSynthArchive(t, "base_map.scs")
	single.addDir(t, "", []string{"map"}, nil)
	single.addDir(t, "map", []string{"usa"}, nil)
	single.addDir(t, "map/usa", nil, []string{"sec+0000+0000.base"})
	single.addFile(t, "map/usa/sec+0000+0000.base", sectorNodes([]uint64{7, 7}))
	if _, _, nodes, _, err := parseSectors([]*scs.Archive{single.finish()}, func(string, ...any) {}, func(string, int, int) {}); err != nil || nodes != 1 {
		t.Fatalf("within-sector duplicate nodes: nodes=%d err=%v", nodes, err)
	}
}

func TestPipelineInternalHelpers(t *testing.T) {
	for _, tc := range []struct {
		path string
		want bool
	}{
		{"base_map.scs", true}, {"dlc_texas.scs", true}, {"dlc.scs", true},
		{"base.scs", false}, {"def.scs", false}, {"/tmp/x/BASE_MAP.SCS", true},
	} {
		if got := isMapArchive(tc.path); got != tc.want {
			t.Fatalf("isMapArchive(%q)=%v want %v", tc.path, got, tc.want)
		}
	}
	sum := sha256.Sum256(nil)
	if got := ContentHash(nil); got != hex.EncodeToString(sum[:]) {
		t.Fatalf("ContentHash nil = %s", got)
	}
	if got := ContentHash([]byte("abc")); got != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("ContentHash abc = %s", got)
	}

	arch := mapArchive(t, "base_map.scs", "usa.mbd", sectorBytes())
	if name := detectMapName([]*scs.Archive{arch}); name != "usa" {
		t.Fatalf("detectMapName = %q", name)
	}
	if name := detectMapName([]*scs.Archive{{Path: "def.scs"}, arch}); name != "usa" {
		t.Fatalf("mixed detectMapName = %q", name)
	}
	if name := detectMapName(nil); name != "" {
		t.Fatalf("empty detectMapName = %q", name)
	}
	if name := detectMapName([]*scs.Archive{{Path: "base_map.scs"}}); name != "" {
		t.Fatalf("broken archive detectMapName = %q", name)
	}
	// Non-map archive is ignored; europe mbd picks europe; unknown top-level picks base name.
	eu := mapArchive(t, "dlc_eu.scs", "europe.mbd", sectorBytes())
	if name := detectMapName([]*scs.Archive{eu}); name != "europe" {
		t.Fatalf("europe detectMapName = %q", name)
	}
	foo := mapArchive(t, "base_map.scs", "foo.mbd", sectorBytes())
	if name := detectMapName([]*scs.Archive{foo}); name != "foo" {
		t.Fatalf("foo detectMapName = %q", name)
	}

	paths, err := walkArchive(arch)
	if err != nil {
		t.Fatalf("walkArchive: %v", err)
	}
	for _, want := range []string{"map/usa/usa.mbd", "map/usa/sec+0000+0000.base"} {
		if paths[want] == nil {
			t.Fatalf("walkArchive missing %s (%v)", want, paths)
		}
	}
	if _, err := walkArchive(&scs.Archive{Path: "base_map.scs"}); err == nil {
		t.Fatal("walkArchive without root must fail")
	}

	var logs []string
	progress := 0
	inputs, files, nodes, items, err := parseSectors([]*scs.Archive{arch}, func(f string, a ...any) { logs = append(logs, f) }, func(string, int, int) { progress++ })
	if err != nil || files != 1 || len(inputs) != 1 || nodes != 0 || items != 0 || progress != 1 {
		t.Fatalf("parseSectors: inputs=%d files=%d nodes=%d items=%d progress=%d err=%v logs=%v", len(inputs), files, nodes, items, progress, err, logs)
	}
	// Bad sector bytes are logged and skipped.
	bad := mapArchive(t, "base_map.scs", "usa.mbd", []byte{1, 2, 3})
	logs = nil
	inputs, files, _, _, err = parseSectors([]*scs.Archive{bad}, func(f string, a ...any) { logs = append(logs, f) }, func(string, int, int) {})
	if err != nil || files != 1 || len(inputs) != 0 || len(logs) == 0 {
		t.Fatalf("bad sector: inputs=%d files=%d logs=%v err=%v", len(inputs), files, logs, err)
	}
	// Corrupt directory listing in a map archive -> walk error -> parseSectors error.
	corrupt := newSynthArchive(t, "base_map.scs")
	corrupt.addDir(t, "", nil, nil)
	corrupt.archive.ByHash[scs.CityHash64([]byte(""))] = &scs.Entry{IsDir: true, Metas: []scs.Meta{{Type: 128, Plain: scs.PlainMeta{Compression: 0, CompressedSize: 2, Size: 2, Offset: 0}}}}
	corrupt.archive.Bytes = []byte{0, 0}
	if _, _, _, _, err := parseSectors([]*scs.Archive{corrupt.archive}, func(string, ...any) {}, func(string, int, int) {}); err == nil {
		t.Fatal("corrupt directory parseSectors must fail")
	}
}

func TestWriteOutputsBranches(t *testing.T) {
	assembly := &mapfiles.Assembly{MapData: map[string]any{"nodes": []any{}}}
	out := t.TempDir()
	if _, err := writeOutputs(out, "usa", ModeDefs, assembly, "1.0", func(string, int, int) {}); err != nil {
		t.Fatal(err)
	}
	if _, err := writeOutputs(out, "usa", ModeAll, assembly, "1.0", func(string, int, int) {}); err != nil {
		t.Fatal(err)
	}
	if _, err := writeOutputs(out, "usa", ModeIcons, nil, "", func(string, int, int) {}); err != nil {
		t.Fatal(err)
	}
	if _, err := writeOutputs(out, "usa", ModeIcons, assembly, "", func(string, int, int) {}); err != nil {
		t.Fatal(err)
	}
	// MkdirAll error.
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := writeOutputs(filepath.Join(blocker, "sub"), "usa", ModeIcons, nil, "", func(string, int, int) {}); err == nil {
		t.Fatal("mkdir error expected")
	}
	// DatasetFromMap error.
	if _, err := writeOutputs(t.TempDir(), "usa", ModeAll, &mapfiles.Assembly{MapData: map[string]any{"nodes": 1}}, "", func(string, int, int) {}); err == nil {
		t.Fatal("dataset error expected")
	}
	// Typed write error: target JSON path is a directory.
	bad := t.TempDir()
	if err := os.Mkdir(filepath.Join(bad, "usa-nodes.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := writeOutputs(bad, "usa", ModeAll, assembly, "", func(string, int, int) {}); err == nil {
		t.Fatal("typed write error expected")
	}
	badDefs := t.TempDir()
	if err := os.Mkdir(filepath.Join(badDefs, "usa-countries.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	defsAssembly := &mapfiles.Assembly{MapData: map[string]any{"countries": []any{}}}
	if _, err := writeOutputs(badDefs, "usa", ModeDefs, defsAssembly, "", func(string, int, int) {}); err == nil {
		t.Fatal("defs typed write error expected")
	}
	// Version write error: version path is a directory.
	badVer := t.TempDir()
	if err := os.Mkdir(filepath.Join(badVer, "usa-version.txt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := writeOutputs(badVer, "usa", ModeIcons, nil, "1.0", func(string, int, int) {}); err == nil {
		t.Fatal("version write error expected")
	}
	// countFiles error on missing dir.
	if countFiles(filepath.Join(t.TempDir(), "missing")) != 0 {
		t.Fatal("countFiles missing must return 0")
	}
}

func testDefArchives(t *testing.T, withSector bool) ([]string, map[string]*scs.Archive) {
	t.Helper()
	base := newSynthArchive(t, "base.scs")
	base.addDir(t, "", []string{"def"}, []string{"version.sii"})
	base.addFile(t, "version.sii", []byte("SiiNunit {\npack : _nameless.1 {\n application: ats\n version: \"1.62.2.2\"\n}\n}\n"))
	base.addDir(t, "def", []string{"company", "world", "photo_album", "sign"}, nil)
	base.addDir(t, "def/company", nil, []string{".keep"})
	base.addFile(t, "def/company/.keep", nil)
	base.addDir(t, "def/world", nil, []string{".keep"})
	base.addFile(t, "def/world/.keep", nil)
	base.addDir(t, "def/photo_album", nil, []string{".keep"})
	base.addFile(t, "def/photo_album/.keep", nil)
	base.addDir(t, "def/sign", nil, []string{"mileage_targets.sii"})
	base.addFile(t, "def/sign/mileage_targets.sii", []byte("SiiNunit {\n}\n"))
	addTestIconMaterials(t, base)
	m := mapArchive(t, "base_map.scs", "usa.mbd", sectorWithNode())
	if !withSector {
		m = mapArchive(t, "base_map.scs", "usa.mbd", sectorWithNode())
		// remove sector from archive entries: rebuild without .base file
		s := newSynthArchive(t, "base_map.scs")
		s.addDir(t, "", []string{"map"}, nil)
		s.addDir(t, "map", []string{"usa"}, nil)
		s.addDir(t, "map/usa", nil, []string{"usa.mbd"})
		s.addFile(t, "map/usa/usa.mbd", []byte{1})
		m = s.finish()
	}
	return []string{"/virtual/base.scs", "/virtual/base_map.scs"}, map[string]*scs.Archive{"/virtual/base.scs": base.finish(), "/virtual/base_map.scs": m}
}

func withInjectedArchives(t *testing.T, withSector bool) {
	t.Helper()
	paths, byPath := testDefArchives(t, withSector)
	oldDiscover, oldOpen := discoverArchives, openArchive
	discoverArchives = func(string, bool) ([]string, error) { return paths, nil }
	openArchive = func(p string) (*scs.Archive, error) {
		if a, ok := byPath[p]; ok {
			return a, nil
		}
		return nil, os.ErrNotExist
	}
	t.Cleanup(func() { discoverArchives, openArchive = oldDiscover, oldOpen })
}

func TestRunSyntheticDefsAndAll(t *testing.T) {
	withInjectedArchives(t, true)
	out := t.TempDir()
	res, err := Run(Options{InputDir: "virtual", OutputDir: out, Mode: ModeDefs})
	if err != nil {
		t.Fatalf("defs: %v", err)
	}
	if res.Version != "1.62.2.2" || res.Map != "usa" || res.Application != "ats" || res.Written == 0 {
		t.Fatalf("defs result: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(out, "usa-countries.json")); err != nil {
		t.Fatalf("defs output: %v", err)
	}
	outAll := t.TempDir()
	res, err = Run(Options{InputDir: "virtual", OutputDir: outAll, Mode: ModeAll})
	if err != nil {
		t.Fatalf("all: %v", err)
	}
	if res.Map != "usa" || res.Sectors != 1 || res.Written == 0 {
		t.Fatalf("all result: %+v", res)
	}
	// Empty Mode defaults to all.
	outDefault := t.TempDir()
	if res, err = Run(Options{InputDir: "virtual", OutputDir: outDefault}); err != nil || res.Map != "usa" {
		t.Fatalf("default mode: %+v %v", res, err)
	}
	// DryRun defs/all paths.
	if _, err := Run(Options{InputDir: "virtual", Mode: ModeDefs, DryRun: true}); err != nil {
		t.Fatalf("dry defs: %v", err)
	}
	if _, err := Run(Options{InputDir: "virtual", Mode: ModeAll, DryRun: true}); err != nil {
		t.Fatalf("dry all: %v", err)
	}
}

func TestRunSyntheticErrors(t *testing.T) {
	// all mode without sectors.
	withInjectedArchives(t, false)
	if _, err := Run(Options{InputDir: "virtual", OutputDir: t.TempDir(), Mode: ModeAll}); err == nil {
		t.Fatal("all without sectors must fail")
	}
	// output write failure for defs/all and icons.
	withInjectedArchives(t, true)
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{ModeDefs, ModeAll, ModeIcons} {
		if _, err := Run(Options{InputDir: "virtual", OutputDir: filepath.Join(blocker, "sub"), Mode: mode}); err == nil {
			t.Fatalf("write failure mode=%s must fail", mode)
		}
	}
}

func TestRunCorruptMapAndVersionBranches(t *testing.T) {
	// Corrupt map archive makes parseSectors fail inside Run mode=all.
	base := newSynthArchive(t, "base.scs")
	base.addDir(t, "", []string{"def"}, []string{"version.sii"})
	base.addFile(t, "version.sii", []byte("SiiNunit {\npack : _nameless.1 {\n application: ats\n version: \"1.0\"\n}\n}\n"))
	base.addDir(t, "def", []string{"company", "world", "photo_album", "sign"}, nil)
	for _, d := range []string{"def/company", "def/world", "def/photo_album"} {
		base.addDir(t, d, nil, []string{".keep"})
		base.addFile(t, d+"/.keep", nil)
	}
	base.addDir(t, "def/sign", nil, []string{"mileage_targets.sii"})
	base.addFile(t, "def/sign/mileage_targets.sii", []byte("SiiNunit {\n}\n"))
	corrupt := newSynthArchive(t, "base_map.scs")
	corrupt.addDir(t, "", nil, nil)
	corrupt.archive.ByHash[scs.CityHash64([]byte(""))] = &scs.Entry{IsDir: true, Metas: []scs.Meta{{Type: 128, Plain: scs.PlainMeta{Compression: 0, CompressedSize: 2, Size: 2, Offset: 99}}}}
	corrupt.archive.Bytes = []byte{0, 0}
	oldDiscover, oldOpen := discoverArchives, openArchive
	discoverArchives = func(string, bool) ([]string, error) { return []string{"base.scs", "base_map.scs"}, nil }
	openArchive = func(p string) (*scs.Archive, error) {
		if p == "base.scs" {
			return base.finish(), nil
		}
		return corrupt.finish(), nil
	}
	t.Cleanup(func() { discoverArchives, openArchive = oldDiscover, oldOpen })
	if _, err := Run(Options{InputDir: "virtual", OutputDir: t.TempDir(), Mode: ModeAll}); err == nil {
		t.Fatal("corrupt map archive must fail")
	}
}

func TestRunVersionEmptyAndApplication(t *testing.T) {
	base := newSynthArchive(t, "base.scs")
	base.addDir(t, "", []string{"def"}, []string{"version.sii"})
	base.addFile(t, "version.sii", []byte("SiiNunit {\npack : _nameless.1 {\n application: eut2\n}\n}\n"))
	base.addDir(t, "def", []string{"company", "world", "photo_album", "sign"}, nil)
	for _, d := range []string{"def/company", "def/world", "def/photo_album"} {
		base.addDir(t, d, nil, []string{".keep"})
		base.addFile(t, d+"/.keep", nil)
	}
	base.addDir(t, "def/sign", nil, []string{"mileage_targets.sii"})
	base.addFile(t, "def/sign/mileage_targets.sii", []byte("SiiNunit {\n}\n"))
	oldDiscover, oldOpen := discoverArchives, openArchive
	discoverArchives = func(string, bool) ([]string, error) { return []string{"base.scs"}, nil }
	openArchive = func(string) (*scs.Archive, error) { return base.finish(), nil }
	t.Cleanup(func() { discoverArchives, openArchive = oldDiscover, oldOpen })
	var logs []string
	res, err := Run(Options{InputDir: "virtual", OutputDir: t.TempDir(), Mode: ModeDefs, Log: func(f string, a ...any) { logs = append(logs, f) }})
	if err != nil {
		t.Fatal(err)
	}
	if res.Application != "eut2" || res.Map != "europe" || res.Version != "" || len(logs) == 0 {
		t.Fatalf("result: %+v logs=%v", res, logs)
	}
}

func TestP1ValueUIDBranches(t *testing.T) {
	in := map[string]any{
		"a": []map[string]any{{"uid": 7}},
		"u": map[string]any{"uid": 7, "x": -1, "y": int64(8), "z": float64(9), "bad": float64(1.5), "list": []any{uint64(1), 2}, "neg": int64(-1)},
	}
	out := p1Schema(in)
	if out["a"].([]any)[0].(map[string]any)["uid"] != "7" {
		t.Fatalf("[]map uid: %v", out["a"])
	}
	u := out["u"].(map[string]any)
	if u["uid"] != "7" || u["y"] != int64(8) || u["z"] != float64(9) || u["bad"] != float64(1.5) || u["neg"] != int64(-1) {
		t.Fatalf("uid branches: %#v", u)
	}
	if u["list"].([]any)[0] != uint64(1) || u["list"].([]any)[1] != 2 {
		t.Fatalf("uid list: %v", u["list"])
	}
}

func TestUIDStringBranches(t *testing.T) {
	if uidString(int(-1)) != -1 || uidString(int(7)) != "7" {
		t.Fatal("int")
	}
	if uidString(int64(-1)) != int64(-1) || uidString(int64(8)) != "8" {
		t.Fatal("int64")
	}
	if uidString(float64(-1)) != float64(-1) || uidString(float64(1.5)) != float64(1.5) || uidString(float64(9)) != "9" {
		t.Fatal("float")
	}
	list := uidString([]uint64{1, 2}).([]any)
	if list[0] != "1" || list[1] != "2" {
		t.Fatalf("uids %v", list)
	}
	anyList := uidString([]any{uint64(1), 2, "x"}).([]any)
	if anyList[0] != "1" || anyList[1] != "2" || anyList[2] != "x" {
		t.Fatalf("any %v", anyList)
	}
	if uidString("plain") != "plain" || uidString(map[string]any{}) == nil {
		t.Fatal("default")
	}
}

func TestRunAssembleError(t *testing.T) {
	withInjectedArchives(t, true)
	old := assemble
	assemble = func(mapfiles.Input) (*mapfiles.Assembly, error) {
		return nil, os.ErrInvalid
	}
	t.Cleanup(func() { assemble = old })
	if _, err := Run(Options{InputDir: "virtual", OutputDir: t.TempDir(), Mode: ModeDefs}); err == nil {
		t.Fatal("assemble error must fail defs")
	}
	if _, err := Run(Options{InputDir: "virtual", OutputDir: t.TempDir(), Mode: ModeAll}); err == nil {
		t.Fatal("assemble error must fail all")
	}
}
