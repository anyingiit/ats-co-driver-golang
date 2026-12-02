package io

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ats-co-driver/internal/libs/ioutil"
)

// REQ: REQ-LIB-041
// IFACE: docs/05-interfaces/libs.ts#FileSource
// TBD: TBD-LIB-015
func TestGoTestLibs_IO_FileSource_InterfaceContract(t *testing.T) {
	var src ioutil.FileSource = ioutil.FromDir(fixtureDir(t))
	if !src.Has("usa-cities.json") {
		t.Fatalf("fixture dir should contain usa-cities.json")
	}
	if src.Has("no-such-file.json") {
		t.Fatalf("has() must be false for a missing name")
	}
	body, err := src.ReadUTF8("usa-cities.json")
	if err != nil {
		t.Fatalf("readUtf8: %v", err)
	}
	want, err := os.ReadFile(filepath.Join(fixtureDir(t), "usa-cities.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	if body != string(want) {
		t.Fatalf("readUtf8 content mismatch")
	}
	if src.Describe() != fixtureDir(t) {
		t.Fatalf("describe = %q, want %q", src.Describe(), fixtureDir(t))
	}
}

// REQ: REQ-LIB-042
// IFACE: docs/05-interfaces/libs.ts#fromDir
// TBD: TBD-LIB-015
func TestGoTestLibs_IO_FileSource_FromDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.json"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := ioutil.FromDir(dir)
	if !src.Has("a.json") {
		t.Fatalf("fromDir should resolve bare filenames")
	}
	got, err := src.ReadUTF8("a.json")
	if err != nil || got != "hello" {
		t.Fatalf("readUtf8 = %q, %v", got, err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "b.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !src.Has("sub/b.json") {
		t.Fatalf("fromDir joins names with filepath.Join, so relative subpaths resolve on disk")
	}
}

// REQ: REQ-LIB-043
// IFACE: docs/05-interfaces/libs.ts#fromZip
// TBD: TBD-LIB-015
func TestGoTestLibs_IO_FileSource_FromZip(t *testing.T) {
	zipPath := zipDir(t, fixtureDir(t))
	src, err := ioutil.FromZip(zipPath)
	if err != nil {
		t.Fatalf("fromZip: %v", err)
	}
	if src.Describe() != zipPath {
		t.Fatalf("describe = %q, want %q", src.Describe(), zipPath)
	}
	if !src.Has("usa-cities.json") {
		t.Fatalf("zip entries are indexed by basename (nested/usa-cities.json -> usa-cities.json)")
	}
	got, err := src.ReadUTF8("usa-cities.json")
	if err != nil {
		t.Fatalf("readUtf8: %v", err)
	}
	want, _ := os.ReadFile(filepath.Join(fixtureDir(t), "usa-cities.json"))
	if got != string(want) {
		t.Fatalf("zip content mismatch")
	}
	if src.Has("nested/usa-cities.json") {
		t.Fatalf("zip names are bare basenames, not archive paths")
	}
}

// REQ: REQ-LIB-044
// IFACE: docs/05-interfaces/libs.ts#FileSource
// TBD: TBD-LIB-015
func TestGoTestLibs_IO_FileSource_MissingEntryErrors(t *testing.T) {
	dirSrc := ioutil.FromDir(t.TempDir())
	if _, err := dirSrc.ReadUTF8("missing.json"); err == nil {
		t.Fatalf("fromDir missing file should error")
	}
	zipSrc, err := ioutil.FromZip(zipDir(t, fixtureDir(t)))
	if err != nil {
		t.Fatalf("fromZip: %v", err)
	}
	_, err = zipSrc.ReadUTF8("missing.json")
	if err == nil {
		t.Fatalf("zip missing entry should error")
	}
	if !strings.Contains(err.Error(), "has no entry named missing.json") {
		t.Fatalf("zip missing-entry error = %q, want 'zip ... has no entry named missing.json'", err)
	}
}

// REQ: REQ-LIB-045
// IFACE: docs/05-interfaces/libs.ts#FileSource
// TBD: TBD-LIB-015
func TestGoTestLibs_IO_FileSource_PathSemantics(t *testing.T) {
	dir := fixtureDir(t)
	src := ioutil.FromDir(dir)
	if got := src.Describe(); got != dir {
		t.Fatalf("describe must be the directory string verbatim, got %q", got)
	}
	if !src.Has("sub/../usa-cities.json") {
		t.Fatalf("filepath.Join cleans relative paths; the joined path resolves under the directory")
	}
	if !src.Has("usa-cities.json") {
		t.Fatalf("bare basename must resolve")
	}
}
