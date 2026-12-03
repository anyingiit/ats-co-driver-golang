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
	// Icons placeholder error: icons path is a file.
	badIcons := t.TempDir()
	if err := os.MkdirAll(filepath.Join(badIcons, "icons", "usa-icons.png"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := writeOutputs(badIcons, "usa", ModeIcons, nil, "", func(string, int, int) {}); err == nil {
		t.Fatal("icons error expected")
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
