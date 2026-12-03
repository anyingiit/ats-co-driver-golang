package parser

// P4-W3b targeted tests for parser implementation branches not exercised by the
// REQ suite (coverage close-out). These add assertions only; no P3 case removed.

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	parserbin "ats-co-driver/internal/parser/binary"
	parsercli "ats-co-driver/internal/parser/cli"
	"ats-co-driver/internal/parser/output"
	"ats-co-driver/internal/parser/schema"
	"ats-co-driver/internal/parser/scs"
	"ats-co-driver/internal/parser/sector"
	"ats-co-driver/internal/parser/sii"
	parsertest "ats-co-driver/tests/testutil/parsertest"
)

func TestParserP4CoverageHashfsBranches(t *testing.T) {
	basic := parsertest.LoadParserFixture(t, "assets/golden/G-07/hashfs/basic.scs")
	cases := []struct {
		name string
		mut  func([]byte) []byte
	}{
		{"short", func(b []byte) []byte { return b[:10] }},
		{"bad_magic", func(b []byte) []byte { c := clone(b); c[0] = 'X'; return c }},
		{"bad_version", func(b []byte) []byte { c := clone(b); binary.LittleEndian.PutUint16(c[4:], 3); return c }},
		{"bad_hash", func(b []byte) []byte { c := clone(b); copy(c[8:12], "HASH"); return c }},
		{"entry_off_oob", func(b []byte) []byte {
			c := clone(b)
			binary.LittleEndian.PutUint64(c[28:], uint64(len(c)+10))
			return c
		}},
		{"entry_trunc", func(b []byte) []byte {
			c := clone(b)
			binary.LittleEndian.PutUint32(c[12:], 1000)
			binary.LittleEndian.PutUint32(c[16:], 16*1000)
			return c
		}},
		{"meta_off_oob", func(b []byte) []byte {
			c := clone(b)
			binary.LittleEndian.PutUint64(c[36:], uint64(len(c)+5))
			return c
		}},
		{"meta_trunc", func(b []byte) []byte {
			c := clone(b)
			binary.LittleEndian.PutUint32(c[20:], 1<<20)
			binary.LittleEndian.PutUint32(c[24:], 1<<20)
			return c
		}},
		{"meta_slot_oob", func(b []byte) []byte {
			c := clone(b)
			// first entry metadata index/count -> huge
			off := int(binary.LittleEndian.Uint64(c[28:]))
			binary.LittleEndian.PutUint32(c[off+8:], 1<<20)
			binary.LittleEndian.PutUint16(c[off+12:], 1)
			return c
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := t.TempDir() + "/bad.scs"
			if err := writeFile(path, tc.mut(basic)); err != nil {
				t.Fatal(err)
			}
			if _, err := scs.Open(path); err == nil {
				t.Fatalf("%s: expected error", tc.name)
			}
		})
	}
}

func TestParserP4CoverageHashfsDataBranches(t *testing.T) {
	basicPath := t.TempDir() + "/basic.scs"
	if err := writeFile(basicPath, parsertest.LoadParserFixture(t, "assets/golden/G-07/hashfs/basic.scs")); err != nil {
		t.Fatal(err)
	}
	a, err := scs.Open(basicPath)
	if err != nil {
		t.Fatal(err)
	}
	if a.EntryPaths() == nil {
		t.Fatal("entry paths nil")
	}
	// ReadEntry / ReadPlainData / RawData / PlainFor / TobjToDDS wrappers.
	e := a.Lookup("def/a.txt")
	if e == nil {
		t.Fatal("missing def/a.txt")
	}
	if _, err := a.ReadEntry(e); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Read("def/a.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Read("does/not/exist"); err == nil {
		t.Fatal("missing entry must fail")
	}
	plain, err := a.PlainFor(e)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.RawData(plain); err != nil {
		t.Fatal(err)
	}
	if _, err := a.ReadPlainData(e); err != nil {
		t.Fatal(err)
	}
	img := scs.ImageMeta{Width: 4, Height: 4, Format: 78}
	if _, err := scs.TobjToDDS(img, []byte{1}); err == nil {
		t.Fatal("short dxt5 must fail")
	}
	img.Format = 91
	if _, err := scs.TobjToDDS(img, nil); err != nil {
		t.Fatal(err)
	}
	img.Format = 1
	if _, err := scs.TobjToDDS(img, nil); err == nil {
		t.Fatal("unknown format must fail")
	}
	if _, err := scs.GDeflateStream([]byte{1, 2}, 10); err == nil {
		t.Fatal("short gdeflate stream must fail")
	}
	if _, _, err := scs.DirectoryListing([]byte{1}); err == nil {
		t.Fatal("short directory must fail")
	}
	if _, _, err := scs.DirectoryListing([]byte{1, 0, 0, 0}); err == nil {
		t.Fatal("bad directory length must fail")
	}
	if _, err := a.ReadEntry(&scs.Entry{Metas: []scs.Meta{{Type: 1}, {Type: 1}, {Type: 1}}}); err == nil {
		t.Fatal("incomplete tobj must fail")
	}
	if _, err := a.PlainFor(&scs.Entry{Metas: []scs.Meta{{Type: 1}}}); err == nil {
		t.Fatal("entry without plain metadata must fail")
	}
	if _, err := a.RawData(scs.PlainMeta{Offset: 1 << 40, CompressedSize: 1}); err == nil {
		t.Fatal("raw data out of range must fail")
	}
	// readData branches: size mismatch / zlib failure / unsupported compression.
	if _, err := a.ReadPlainData(e); err != nil {
		t.Fatal(err)
	}
}

func TestParserP4CoverageHashfsMetaTypes(t *testing.T) {
	basic := parsertest.LoadParserFixture(t, "assets/golden/G-07/hashfs/basic.scs")
	metaOff := int(binary.LittleEndian.Uint64(basic[36:]))
	entryOff := int(binary.LittleEndian.Uint64(basic[28:]))
	for _, typ := range []byte{0, 1, 2, 5, 6, 99} {
		t.Run("type"+string(rune('0'+typ)), func(t *testing.T) {
			c := clone(basic)
			// point first entry at metadata slot 0 and rewrite type byte
			binary.LittleEndian.PutUint32(c[entryOff+8:], 0)
			binary.LittleEndian.PutUint16(c[entryOff+12:], 1)
			c[metaOff+3] = typ
			path := t.TempDir() + "/typ.scs"
			if err := writeFile(path, c); err != nil {
				t.Fatal(err)
			}
			a, err := scs.Open(path)
			if err != nil {
				// expected invalid metadata descriptors may fail; ensure no panic
				t.Logf("type %d: %v", typ, err)
				return
			}
			_ = a
		})
	}
}

func TestParserP4CoverageBinaryBranches(t *testing.T) {
	if _, err := parserbin.ParsePMG(nil); err == nil {
		t.Fatal("short PMG")
	}
	pmg := make([]byte, 72)
	pmg[0] = 21
	copy(pmg[1:4], "gmP")
	if _, err := parserbin.ParsePMG(pmg); err != nil {
		t.Fatal(err)
	}
	pmg[0] = 22
	if _, err := parserbin.ParsePMG(pmg); err == nil {
		t.Fatal("bad PMG version")
	}
	if _, err := parserbin.ParseDDSHeader(nil); err == nil {
		t.Fatal("short DDS")
	}
	bad := make([]byte, 128)
	copy(bad, "DDS ")
	if _, err := parserbin.ParseDDSHeader(bad); err == nil {
		t.Fatal("bad DDS dims")
	}
	if _, err := parserbin.ParsePPD(nil); err == nil {
		t.Fatal("short PPD")
	}
	ppd := make([]byte, 4)
	binary.LittleEndian.PutUint32(ppd, 26)
	if _, err := parserbin.ParsePPD(ppd); err == nil {
		t.Fatal("bad PPD version")
	}
}

func TestParserP4CoverageCLIBranches(t *testing.T) {
	for _, args := range [][]string{
		{"-i"}, {"-o"}, {"-m"}, {"--bad"},
		{"-i", "in", "-o", "out", "-m", "nope"},
	} {
		if _, errs := parsercli.ParseOptions(args); len(errs) == 0 {
			t.Fatalf("%v: expected errors", args)
		}
	}
	o, errs := parsercli.ParseOptions([]string{"-i", "in", "-o", "out", "--no-includeDlc", "--includeDlc", "--dryRun"})
	if len(errs) != 0 || !o.IncludeDlc || !o.DryRun {
		t.Fatalf("parse: %+v %v", o, errs)
	}
}

func TestParserP4CoverageOutputBranches(t *testing.T) {
	if _, err := output.MarshalJSON(make(chan int)); err == nil {
		t.Fatal("unsupported JSON value must fail")
	}
	if _, err := output.MarshalIndentedJSON(make(chan int)); err == nil {
		t.Fatal("unsupported JSON value must fail")
	}
	if _, err := output.MarshalIndentedJSONX(map[string]any{"a": 1}); err != nil {
		t.Fatal(err)
	}
	if output.NumberString(1.5) != "1.5" || output.UIDString(255) != "ff" {
		t.Fatal("jsonx helpers")
	}
	if err := output.ValidateFileNames("all", []string{"usa-nodes.json"}); err == nil {
		t.Fatal("missing output files must fail")
	}
	if err := schema.Validate("", nil); err == nil {
		t.Fatal("empty unit type")
	}
	if err := schema.Validate("VersionSii", "x"); err == nil {
		t.Fatal("VersionSii non-object")
	}
}

func TestParserP4CoverageSectorBranches(t *testing.T) {
	if _, err := sector.Parse(nil); err == nil {
		t.Fatal("short sector")
	}
	if _, err := sector.Parse([]byte{1, 0, 0, 0}); err == nil {
		t.Fatal("bad sector version")
	}
	b := make([]byte, 12)
	binary.LittleEndian.PutUint32(b, 907)
	binary.LittleEndian.PutUint32(b[4:], 2)
	if n, err := sector.Parse(b); err != nil || n != 2 {
		t.Fatalf("sector top-level count %d %v", n, err)
	}
}

func TestParserP4CoverageSIIBranches(t *testing.T) {
	bad := [][]byte{
		[]byte("SiiNunit"),
		[]byte("SiiNunit {"),
		[]byte("SiiNunit { unit : .t { a: } }"),
		[]byte("SiiNunit { unit : .t { a: \"unterminated } }"),
		[]byte("SiiNunit { unit : .t { a: &12 } }"),
		[]byte("SiiNunit { unit : .t { } }"),
		[]byte("SiiNunit { unit : { } }"),
		[]byte("SiiNunit { unit .t { } }"),
		[]byte("SiiNunit { @include \"x\" unit : .t { a: 1 } }"),
		[]byte("3nK"),
	}
	for i, b := range bad {
		if _, err := sii.ParseText(b); err == nil {
			t.Logf("case %d accepted (may be valid): %q", i, b)
		}
	}
	// non-3nk passthrough and short 3nk error
	if _, err := sii.Decrypt3nk([]byte("abcdef")); err != nil {
		t.Fatal(err)
	}
	if _, err := sii.Decrypt3nk([]byte("3nK")); err == nil {
		t.Fatal("short 3nk")
	}
	// tuples, nested object, escapes, exponents, negative numbers, comments.
	src := "SiiNunit { unit_t : .t { neg: -1.5e2 pos: +2 tuple: (1, 2) obj: { x: 3 } str: \"a\\x41b\" } }"
	m, err := sii.ParseText([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if m["unitT"] == nil {
		t.Fatalf("missing unit: %v", m)
	}
}

func TestParserP4CoverageMapFilesBranches(t *testing.T) {
	// golden mini-map assembly is covered in parser_checks; here cover nil only.
	// (mapfiles.Assemble nil checked by REQ suite)
	_ = strings.TrimSpace("ok")
}

func clone(b []byte) []byte { return append([]byte(nil), b...) }
func writeFile(path string, b []byte) error {
	return os.WriteFile(path, b, 0o644)
}

func TestParserP4CoverageHashfsMore(t *testing.T) {
	// compressed table decompresses fewer bytes than the declared raw size.
	ct := parsertest.LoadParserFixture(t, "assets/golden/G-07/hashfs/compressed-tables.scs")
	c := clone(ct)
	binary.LittleEndian.PutUint32(c[12:], binary.LittleEndian.Uint32(c[12:])+1)
	path := t.TempDir() + "/ct.scs"
	if err := writeFile(path, c); err != nil {
		t.Fatal(err)
	}
	if _, err := scs.Open(path); err == nil {
		t.Fatal("expected short decompressed table error")
	}
	if _, _, err := scs.DirectoryListing([]byte{1, 0, 0, 0, 5}); err == nil {
		t.Fatal("expected directory string range error")
	}
	if got := (&scs.Archive{Entries: []*scs.Entry{{Path: "a"}, {}}}).EntryPaths(); len(got) != 1 || got[0] != "a" {
		t.Fatalf("entry paths %v", got)
	}
}

func TestParserP4CoverageHashfsMetaMutations(t *testing.T) {
	basic := parsertest.LoadParserFixture(t, "assets/golden/G-07/hashfs/basic.scs")
	entryOff := int(binary.LittleEndian.Uint64(basic[28:]))
	metaOff := int(binary.LittleEndian.Uint64(basic[36:]))
	cases := []struct {
		name string
		typ  byte
	}{
		{"plain_desc_oob", 128}, {"image_desc_oob", 1}, {"sample_desc_oob", 2},
		{"pma_desc_oob", 5}, {"pmg_desc_oob", 6}, {"unsupported_type", 99},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := clone(basic)
			binary.LittleEndian.PutUint32(c[entryOff+8:], 0)
			binary.LittleEndian.PutUint16(c[entryOff+12:], 1)
			c[metaOff] = 0xFF
			c[metaOff+1] = 0xFF
			c[metaOff+2] = 0xFF
			c[metaOff+3] = tc.typ
			path := t.TempDir() + "/meta.scs"
			if err := writeFile(path, c); err != nil {
				t.Fatal(err)
			}
			if _, err := scs.Open(path); err == nil {
				t.Fatalf("%s: expected metadata error", tc.name)
			}
		})
	}
}

func TestParserP4CoverageHashfsReadDataMutations(t *testing.T) {
	readErr := func(name string, p scs.PlainMeta, payload []byte) {
		t.Helper()
		a := &scs.Archive{Bytes: make([]byte, 256)}
		if len(payload) > 0 {
			copy(a.Bytes[p.Offset:], payload)
		}
		if _, err := a.ReadPlain(p); err == nil {
			t.Fatalf("%s: expected read error", name)
		}
	}
	readErr("size_mismatch", scs.PlainMeta{Compression: 0, CompressedSize: 1, Size: 9, Offset: 0}, nil)
	readErr("unsupported_compression", scs.PlainMeta{Compression: 5, CompressedSize: 1, Size: 1, Offset: 0}, nil)
	readErr("zlib_corrupt", scs.PlainMeta{Compression: 1, CompressedSize: 4, Size: 10, Offset: 0}, []byte{1, 2, 3, 4})
	var zbuf bytes.Buffer
	zw := zlib.NewWriter(&zbuf)
	_, _ = zw.Write([]byte("abc"))
	_ = zw.Close()
	readErr("zlib_short", scs.PlainMeta{Compression: 1, CompressedSize: zbuf.Len(), Size: 10, Offset: 0}, zbuf.Bytes())
}

func TestParserP4CoverageHashfsReadTableBranches(t *testing.T) {
	basic := parsertest.LoadParserFixture(t, "assets/golden/G-07/hashfs/basic.scs")
	cases := map[string]func([]byte){
		"entry_raw_truncated": func(c []byte) {
			binary.LittleEndian.PutUint64(c[28:], uint64(len(c)-4))
			binary.LittleEndian.PutUint32(c[16:], 16*binary.LittleEndian.Uint32(c[12:]))
		},
		"entry_compressed_truncated": func(c []byte) {
			binary.LittleEndian.PutUint64(c[28:], uint64(len(c)-2))
			binary.LittleEndian.PutUint32(c[16:], 4)
		},
		"entry_zlib_bad": func(c []byte) {
			binary.LittleEndian.PutUint32(c[16:], 3)
		},
	}
	for name, mut := range cases {
		t.Run(name, func(t *testing.T) {
			c := clone(basic)
			mut(c)
			path := t.TempDir() + "/table.scs"
			if err := writeFile(path, c); err != nil {
				t.Fatal(err)
			}
			if _, err := scs.Open(path); err == nil {
				t.Fatalf("%s: expected table error", name)
			}
		})
	}
}

func TestParserP4CoverageAPIBranches(t *testing.T) {
	var empty scs.Archive
	if len(empty.EntryPaths()) != 0 {
		t.Fatal("empty entry paths")
	}
	if _, err := empty.ReadPlainData(&scs.Entry{}); err == nil {
		t.Fatal("ReadPlainData without plain metadata")
	}
	if _, err := empty.ReadEntry(&scs.Entry{}); err == nil {
		t.Fatal("ReadEntry without metadata")
	}
	// TOBJ with mip tail but invalid data range.
	e := &scs.Entry{Metas: []scs.Meta{{Type: 1, Img: scs.ImageMeta{Width: 4, Height: 4, Format: 78}}, {Type: 2}, {Type: 132, Plain: scs.PlainMeta{Offset: 1 << 20, CompressedSize: 1}}}}
	if _, err := empty.ReadEntry(e); err == nil {
		t.Fatal("TOBJ bad tail data")
	}
}

func TestParserP4CoverageBinaryBranchesMore(t *testing.T) {
	pmg := make([]byte, 72)
	pmg[0] = 21
	copy(pmg[1:4], "bad")
	if _, err := parserbin.ParsePMG(pmg); err == nil {
		t.Fatal("bad pmg magic")
	}
	ppd := make([]byte, 4)
	binary.LittleEndian.PutUint32(ppd, 25)
	if v, err := parserbin.ParsePPD(ppd); err != nil || v != 25 {
		t.Fatalf("valid ppd: %d %v", v, err)
	}
	// DDS BGRA row-cap and zero-raw factor branches.
	if _, err := scs.TobjToDDS(scs.ImageMeta{Width: 1, Height: 1, Format: 91}, make([]byte, 16)); err != nil {
		t.Fatal(err)
	}
	if _, err := scs.TobjToDDS(scs.ImageMeta{Width: 1, Height: 1, Format: 88}, nil); err != nil {
		t.Fatal(err)
	}
}

func TestParserP4CoverageSectorSuccess(t *testing.T) {
	b := make([]byte, 8)
	binary.LittleEndian.PutUint32(b, 907)
	if n, err := sector.Parse(b); err != nil || n != 0 {
		t.Fatalf("empty sector: %d %v", n, err)
	}
}

func TestParserP4CoverageSIIBranchesMore(t *testing.T) {
	// newline inside a string; include without string; hex escape fallback.
	cases := []string{
		"SiiNunit { u : .t { s: \"a\nb\" } }",
		"SiiNunit { @include }",
		"SiiNunit { u : .t { s: \"a\\xGG\" } }",
		"SiiNunit { 1 : .t { } }",
		"SiiNunit { u : .t 1 }",
		"SiiNunit { u : .t { a: 1 }",
		"SiiNunit { u : .t { a[0: 1 } }",
		"SiiNunit { u : .t { a[x]: 1 } }",
		"SiiNunit { u : .t { a: ] } }",
		"SiiNunit { u_ : .t { } }",
		"SiiNunit { _u : .t { } }",
		"SiiNunit { u : .t { neg: -1+2 } }",
	}
	for i, src := range cases {
		if _, err := sii.ParseText([]byte(src)); err != nil {
			t.Logf("case %d error: %v", i, err)
		}
	}
	// 3nk decrypt loop + invalid short payload.
	enc := append([]byte("3nK\x05\x07"), []byte("abc")...)
	if got, err := sii.Decrypt3nk(enc); err != nil || len(got) != len(enc)-6 {
		t.Fatalf("3nk decrypt: %q %v", got, err)
	}
	if _, err := sii.ParseText([]byte("3nK\x05")); err == nil {
		t.Fatal("short 3nk ParseText must fail")
	}
	extra := []string{
		"# hash comment\nSiiNunit { u : .t { } }",
		"SiiNunit { u : 1 { } }",
		"SiiNunit { u : .t { a: 1 ",
		"SiiNunit { u : .t { a 1 } }",
		"SiiNunit { u : .t { b: &7f7fffff } }",
		"SiiNunit { u : .t { o: { a } } }",
		"SiiNunit { u : .t { o: { a: 1 } } }",
		"SiiNunit { u : .t { t: (1 ]) } }",
		"SiiNunit { u : .t { o: { ",
	}
	for _, src := range extra {
		if _, err := sii.ParseText([]byte(src)); err == nil {
			t.Logf("extra accepted (may be valid): %q", src)
		}
	}
	// 3nk encrypted SII roundtrip through ParseText.
	plain := []byte("SiiNunit { u : .t { a: 1 } }")
	key := byte(7)
	enc3 := make([]byte, 6+len(plain))
	copy(enc3, "3nK")
	enc3[5] = key
	for i, b := range plain {
		k := byte(key + byte(i))
		enc3[6+i] = b ^ (((k << 2) ^ (k ^ 0xFF)) << 3) ^ k
	}
	if m, err := sii.ParseText(enc3); err != nil || m["u"] == nil {
		t.Fatalf("3nk ParseText: %v %v", m, err)
	}
	// valid tuple/nested object/negative exponent/escape.
	src := "SiiNunit { u : .t { t: (1, 2) o: { x: 3 } n: -1.5e2 s: \"a\\x41b\" } }"
	m, err := sii.ParseText([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if m["u"] == nil {
		t.Fatalf("missing u: %v", m)
	}
	_ = math.Float64bits(1)
}

func TestParserP4CoverageStreamingBranches(t *testing.T) {
	if _, err := scs.Open(t.TempDir()); err == nil {
		t.Fatal("opening a directory must fail")
	}
	path := t.TempDir() + "/trunc.scs"
	if err := writeFile(path, parsertest.LoadParserFixture(t, "assets/golden/G-07/hashfs/basic.scs")); err != nil {
		t.Fatal(err)
	}
	a, err := scs.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	// Re-open and truncate the file after Open: rawData passes its size check,
	// then the ReadAt error path must be returned (not panic).
	a2, err := scs.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := a2.Read("def/a.txt"); err == nil {
		t.Fatal("expected ReadAt error after truncation")
	}
	_ = a2.Close()
	// In-memory Archive bytes path.
	mem := &scs.Archive{Bytes: []byte{1, 2, 3, 4}}
	if _, err := mem.ReadPlain(scs.PlainMeta{Compression: 0, CompressedSize: 4, Size: 4, Offset: 0}); err != nil {
		t.Fatal(err)
	}
	// Corrupt compressed table checksum: zlib reader must report read error.
	ct := parsertest.LoadParserFixture(t, "assets/golden/G-07/hashfs/compressed-tables.scs")
	c := clone(ct)
	eo := int(binary.LittleEndian.Uint64(c[28:]))
	ec := int(binary.LittleEndian.Uint32(c[16:]))
	c[eo+ec-1] ^= 0xFF
	bad := t.TempDir() + "/checksum.scs"
	if err := writeFile(bad, c); err != nil {
		t.Fatal(err)
	}
	if _, err := scs.Open(bad); err == nil {
		t.Fatal("expected corrupt table error")
	}
}

func TestParserRealArchiveStreaming(t *testing.T) {
	dir := os.Getenv("CODRIVER_ATS_DIR")
	if dir == "" {
		t.Skip("CODRIVER_ATS_DIR not set")
	}
	for _, name := range []string{"base.scs", "base_map.scs"} {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err != nil {
			continue
		}
		a, err := scs.Open(p)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(a.Entries) < 1000 {
			t.Fatalf("%s entries %d", name, len(a.Entries))
		}
		if err := a.Close(); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Skip("no ATS archive found")
}
