package io

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"

	"ats-co-driver/internal/libs/ioutil"
	"ats-co-driver/internal/libs/jsonx"
)

// covRecover runs fn and returns the recovered panic value (nil when fn returned
// normally).
func covRecover(t *testing.T, label string, fn func()) (recovered any) {
	t.Helper()
	returned := false
	func() {
		defer func() { recovered = recover() }()
		fn()
		returned = true
	}()
	if returned {
		t.Fatalf("%s: expected a panic", label)
	}
	return recovered
}

// TestGoTestLibs_IO_Coverage_JSONXNumberFormatting covers the ECMA number
// formatting branches (NaN/Inf, negative values, exponent forms, toFixed ties).
func TestGoTestLibs_IO_Coverage_JSONXNumberFormatting(t *testing.T) {
	fixed := []struct {
		x      float64
		digits int
		want   string
	}{
		{math.NaN(), 2, "NaN"},
		{math.Inf(1), 2, "Infinity"},
		{math.Inf(-1), 2, "-Infinity"},
		{0.5, 0, "1"},
		{-0.5, 0, "-1"},
		{2.5, 0, "3"},
		{-2.5, 0, "-3"},
		{1.125, 2, "1.13"},
		{-1.125, 2, "-1.13"},
		{0, 0, "0"},
		{12.34, 1, "12.3"},
	}
	for _, tc := range fixed {
		if got := jsonx.ToFixed(tc.x, tc.digits); got != tc.want {
			t.Fatalf("ToFixed(%v,%d) = %q want %q", tc.x, tc.digits, got, tc.want)
		}
	}
	if r := covRecover(t, "toFixed(-1)", func() { jsonx.ToFixed(1, -1) }); r == nil {
		t.Fatal("toFixed(-1) must panic")
	}
	if r := covRecover(t, "toFixed(101)", func() { jsonx.ToFixed(1, 101) }); r == nil {
		t.Fatal("toFixed(101) must panic")
	}

	strs := []struct {
		x    float64
		want string
	}{
		{math.NaN(), "NaN"},
		{math.Inf(1), "Infinity"},
		{math.Inf(-1), "-Infinity"},
		{0, "0"},
		{-42.5, "-42.5"},
		{100, "100"},
		{1.5, "1.5"},
		{0.001, "0.001"},
		{1e21, "1e+21"},
		{1.5e21, "1.5e+21"},
		{1e-7, "1e-7"},
		{1.5e-7, "1.5e-7"},
		{-1e-7, "-1e-7"},
	}
	for _, tc := range strs {
		if got := jsonx.NumberToString(tc.x); got != tc.want {
			t.Fatalf("NumberToString(%v) = %q want %q", tc.x, got, tc.want)
		}
	}
}

// TestGoTestLibs_IO_Coverage_JSONXUIDHexErrors covers the strict uid parser
// error paths and the HexError message.
func TestGoTestLibs_IO_Coverage_JSONXUIDHexErrors(t *testing.T) {
	if v, err := jsonx.UIDFromHex("0x10"); err != nil || v != 16 {
		t.Fatalf("UIDFromHex(0x10) = %d,%v", v, err)
	}
	if v, err := jsonx.UIDFromHex("0X1f"); err != nil || v != 31 {
		t.Fatalf("UIDFromHex(0X1f) = %d,%v", v, err)
	}
	if _, err := jsonx.UIDFromHex("XYZ"); err == nil {
		t.Fatal("uppercase uid must fail")
	} else if msg := err.Error(); msg == "" {
		t.Fatalf("HexError.Error empty: %v", err)
	}
	overflow := ""
	for i := 0; i < 17; i++ {
		overflow += "f"
	}
	if _, err := jsonx.UIDFromHex(overflow); err == nil {
		t.Fatalf("64-bit overflow uid %q must fail", overflow)
	}
	if _, err := jsonx.UIDFromHex("0x"); err == nil {
		t.Fatal("bare 0x must fail")
	}
}

// TestGoTestLibs_IO_Coverage_JSONXMarshal covers the pretty JSON renderer
// branches: primitives, ordered objects, arrays and the unsupported-type panic.
func TestGoTestLibs_IO_Coverage_JSONXMarshal(t *testing.T) {
	cases := []struct {
		name string
		in   any
		want string
	}{
		{"nil", nil, "null"},
		{"true", true, "true"},
		{"false", false, "false"},
		{"nan", math.NaN(), "null"},
		{"inf", math.Inf(1), "null"},
		{"int", 7, "7"},
		{"int64", int64(-8), "-8"},
		{"uint64", uint64(9), "9"},
		{"string", "a\"b", "\"a\\\"b\""},
		{"empty-array", []any{}, "[]"},
		{"empty-object", jsonx.KVList{}, "{}"},
		{"array", []any{float64(1), "x"}, "[\n  1,\n  \"x\"\n]"},
		{"object", jsonx.KVList{{Key: "a", Value: float64(1)}}, "{\n  \"a\": 1\n}"},
	}
	for _, tc := range cases {
		if got := jsonx.MarshalJSONString(tc.in); got != tc.want {
			t.Fatalf("%s: MarshalJSONString = %q want %q", tc.name, got, tc.want)
		}
	}
	if r := covRecover(t, "marshal-unsupported", func() { jsonx.MarshalJSONString(make(chan int)) }); r == nil {
		t.Fatal("unsupported value must panic")
	}
}

// TestGoTestLibs_IO_Coverage_JSONXQuoteAndCompact covers the JSON escaping rules
// and the compact renderer for every supported type.
func TestGoTestLibs_IO_Coverage_JSONXQuoteAndCompact(t *testing.T) {
	quotes := []struct {
		in   string
		want string
	}{
		{"\"", "\"\\\"\""},
		{"\\", "\"\\\\\""},
		{"\b", "\"\\b\""},
		{"\f", "\"\\f\""},
		{"\n", "\"\\n\""},
		{"\r", "\"\\r\""},
		{"\t", "\"\\t\""},
		{"\x01", "\"\\u0001\""},
		{"é", "\"é\""},
	}
	for _, tc := range quotes {
		if got := jsonx.QuoteJSON(tc.in); got != tc.want {
			t.Fatalf("QuoteJSON(%q) = %q want %q", tc.in, got, tc.want)
		}
	}

	compact := []struct {
		name string
		in   any
		want string
	}{
		{"nil", nil, "null"},
		{"true", true, "true"},
		{"false", false, "false"},
		{"nan", math.NaN(), "null"},
		{"inf", math.Inf(1), "null"},
		{"float", 1.5, "1.5"},
		{"int", 1, "1"},
		{"int64", int64(2), "2"},
		{"uint64", uint64(3), "3"},
		{"string", "a\nb", "\"a\\nb\""},
		{"empty-array", []any{}, "[]"},
		{"empty-object", jsonx.KVList{}, "{}"},
		{"array", []any{float64(1), "x", nil}, "[1,\"x\",null]"},
		{"object", jsonx.KVList{{Key: "a", Value: float64(1)}, {Key: "b", Value: []any{}}}, "{\"a\":1,\"b\":[]}"},
		{"fallback", map[string]int{"a": 1}, "{\"a\":1}"},
	}
	for _, tc := range compact {
		if got := jsonx.MarshalCompact(tc.in); got != tc.want {
			t.Fatalf("%s: MarshalCompact = %q want %q", tc.name, got, tc.want)
		}
	}
	if r := covRecover(t, "compact-unsupported", func() { jsonx.MarshalCompact(make(chan int)) }); r == nil {
		t.Fatal("unsupported compact value must panic")
	}

	w := jsonx.JSONWriter{}
	if b, err := w.MarshalIndent(1.5, "", "  "); err != nil || string(b) != "1.5" {
		t.Fatalf("MarshalIndent = %q,%v", b, err)
	}
	if b, err := w.MarshalCompact(jsonx.KVList{{Key: "a", Value: true}}); err != nil || string(b) != "{\"a\":true}" {
		t.Fatalf("MarshalCompact method = %q,%v", b, err)
	}
	if jsonx.NewEncoderNoHTML() == nil {
		t.Fatal("NewEncoderNoHTML returned nil")
	}
	if v, err := jsonx.DecodeAny("{\"a\":1}"); err != nil || v == nil {
		t.Fatalf("DecodeAny = %v,%v", v, err)
	}
	if _, err := jsonx.DecodeAny("{"); err == nil {
		t.Fatal("DecodeAny invalid document must fail")
	}
}

// covZipEntry is one entry of a synthetic archive.
type covZipEntry struct {
	name string
	body string
}

func covBuildZip(t *testing.T, entries []covZipEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		w, err := zw.Create(e.name)
		if err != nil {
			t.Fatalf("zip create %s: %v", e.name, err)
		}
		if _, err := w.Write([]byte(e.body)); err != nil {
			t.Fatalf("zip write %s: %v", e.name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

// covPatchCentralMethods rewrites the compression method of every central
// directory entry, leaving the local headers untouched.
func covPatchCentralMethods(t *testing.T, b []byte, method uint16) []byte {
	t.Helper()
	eocd := bytes.LastIndex(b, []byte{'P', 'K', 5, 6})
	if eocd < 0 {
		t.Fatal("zip: end of central directory not found")
	}
	out := append([]byte(nil), b...)
	off := int(binary.LittleEndian.Uint32(out[eocd+16:]))
	count := int(binary.LittleEndian.Uint16(out[eocd+10:]))
	for i := 0; i < count && off+46 <= len(out); i++ {
		if binary.LittleEndian.Uint32(out[off:]) != 0x02014b50 {
			break
		}
		binary.LittleEndian.PutUint16(out[off+10:], method)
		nameLen := int(binary.LittleEndian.Uint16(out[off+28:]))
		extraLen := int(binary.LittleEndian.Uint16(out[off+30:]))
		commentLen := int(binary.LittleEndian.Uint16(out[off+32:]))
		off += 46 + nameLen + extraLen + commentLen
	}
	return out
}

func covWriteBytes(t *testing.T, name string, b []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, b, 0o644); err != nil {
		t.Fatalf("write %s: %v", p, err)
	}
	return p
}

// TestGoTestLibs_IO_Coverage_FileSources covers WriterSource, zip directory
// skipping, missing-entry errors and the zip open/read failure paths.
func TestGoTestLibs_IO_Coverage_FileSources(t *testing.T) {
	ws := ioutil.WriterSource{"a.txt": "hello"}
	if !ws.Has("a.txt") || ws.Has("missing.txt") {
		t.Fatalf("writer source has a=%v missing=%v", ws.Has("a.txt"), ws.Has("missing.txt"))
	}
	if body, err := ws.ReadUTF8("a.txt"); err != nil || body != "hello" {
		t.Fatalf("writer source read = %q,%v", body, err)
	}
	if _, err := ws.ReadUTF8("missing.txt"); err == nil {
		t.Fatal("writer source missing entry must error")
	}
	if ws.Describe() != "writer-source" {
		t.Fatalf("writer source describe = %q", ws.Describe())
	}

	if _, err := ioutil.FromZip(filepath.Join(t.TempDir(), "nope.zip")); err == nil {
		t.Fatal("FromZip missing file must error")
	}

	dirZip := covBuildZip(t, []covZipEntry{{name: "nested/", body: ""}, {name: "nested/a.txt", body: "hello"}})
	src, err := ioutil.FromZip(covWriteBytes(t, "dir.zip", dirZip))
	if err != nil {
		t.Fatalf("FromZip directory archive: %v", err)
	}
	if !src.Has("a.txt") {
		t.Fatalf("archive entries must be indexed by basename; describe=%q", src.Describe())
	}
	if _, err := src.ReadUTF8("missing.txt"); err == nil {
		t.Fatal("zip missing entry must error")
	}

	// Unsupported compression method: Reading the central directory works, but
	// opening the entry fails with ErrAlgorithm.
	methodZip := covPatchCentralMethods(t, covBuildZip(t, []covZipEntry{{name: "a.txt", body: "hello"}}), 99)
	badMethod, err := ioutil.FromZip(covWriteBytes(t, "method.zip", methodZip))
	if err != nil {
		t.Fatalf("FromZip unsupported-method archive: %v", err)
	}
	if _, err := badMethod.ReadUTF8("a.txt"); err == nil {
		t.Fatal("unsupported compression method must fail on read")
	}

	// Stored payload corrupted in place: the decompressor succeeds but the CRC
	// check fails inside io.ReadAll.
	payload := "COVPAYLOAD-0123456789"
	stored := covBuildZip(t, []covZipEntry{{name: "b.txt", body: payload}})
	idx := bytes.Index(stored, []byte(payload))
	if idx < 0 {
		t.Fatal("stored payload not found in archive bytes")
	}
	stored[idx] ^= 0x01
	corrupt, err := ioutil.FromZip(covWriteBytes(t, "crc.zip", stored))
	if err != nil {
		t.Fatalf("FromZip crc archive: %v", err)
	}
	if _, err := corrupt.ReadUTF8("b.txt"); err == nil {
		t.Fatal("crc mismatch must fail on read")
	}
}
