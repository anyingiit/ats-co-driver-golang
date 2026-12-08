package icons

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type fakeEntries struct {
	files map[string][]string
	data  map[string][]byte
}

func (f fakeEntries) Read(p string) ([]byte, error) {
	b, ok := f.data[p]
	if !ok {
		return nil, os.ErrNotExist
	}
	return b, nil
}
func (f fakeEntries) Files(dir string) ([]string, error) {
	v, ok := f.files[dir]
	if !ok {
		return nil, os.ErrNotExist
	}
	return v, nil
}
func (f fakeEntries) Subdirectories(string) ([]string, error) { return nil, nil }

func goldenDDS(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("../../../assets/golden/G-08/dds/dxt5.dds")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestScanAndBuild(t *testing.T) {
	mat := []byte("effect : \"shader/sdf\"\n{\n source : \"/material/foo.dds\"\n aux[0] : {1,2,3,4}\n}\n")
	entries := fakeEntries{
		files: map[string][]string{
			"material/ui/map/road":      {"road_us1.mat"},
			"material/ui/company/small": {"acme.mat"},
			"material/ui/map":           {"gas_ico.mat", "ignored.mat", "map0.mat"},
		},
		data: map[string][]byte{
			"material/ui/map/road/road_us1.mat":  mat,
			"material/ui/company/small/acme.mat": mat,
			"material/ui/map/gas_ico.mat":        mat,
			"material/ui/map/map0.mat":           mat,
		},
	}
	src, err := Scan(entries, "usa")
	if err != nil {
		t.Fatal(err)
	}
	if len(src) != 4 || src["us1"].Path == "" || src["acme"].Path == "" || src["usa-map0"].Path == "" {
		t.Fatalf("Scan = %+v", src)
	}
	dd := goldenDDS(t)
	entries.data["material/ui/map/road/material/foo.dds"] = dd
	entries.data["material/ui/company/small/material/foo.dds"] = dd
	entries.data["material/ui/map/material/foo.dds"] = dd
	delete(src, "usa-map0")
	out, warn, err := Build(entries, src)
	if err != nil {
		t.Fatal(err)
	}
	if len(warn) != 0 || len(out) != 3 || len(out["acme"]) == 0 {
		t.Fatalf("Build out=%d warn=%v", len(out), warn)
	}
}

func TestBuildMap4kAndWarnings(t *testing.T) {
	dd := goldenDDS(t)
	entries := fakeEntries{data: map[string][]byte{
		"a.dds": dd, "b.dds": dd, "c.dds": dd, "d.dds": dd,
	}}
	sources := map[string]Source{
		"usa-map0": {Path: "a.dds"}, "usa-map1": {Path: "b.dds"},
		"usa-map2": {Path: "c.dds"}, "usa-map3": {Path: "d.dds"},
	}
	out, warn, err := Build(entries, sources)
	if err != nil || len(warn) != 0 || len(out["usa-map4k"]) == 0 {
		t.Fatalf("stitch out=%d warn=%v err=%v", len(out), warn, err)
	}
	delete(sources, "usa-map3")
	delete(entries.data, "d.dds")
	out, warn, err = Build(entries, sources)
	if err != nil || len(out["usa-map4k"]) != 0 || len(warn) == 0 {
		t.Fatalf("missing tile out=%d warn=%v err=%v", len(out), warn, err)
	}
	if _, _, err := Build(entries, map[string]Source{"missing": {Path: "nope"}}); err == nil {
		t.Fatal("missing source error = nil")
	}
	entries.data["bad.dds"] = []byte("not dds")
	if _, _, err := Build(entries, map[string]Source{"bad": {Path: "bad.dds"}}); err == nil {
		t.Fatal("bad dds error = nil")
	}
}

func TestWrite(t *testing.T) {
	dir := t.TempDir()
	if err := Write(dir, map[string][]byte{"x": []byte("png")}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "x.png")); err != nil {
		t.Fatal(err)
	}
	oldMk, oldW := osMkdirAll, osWriteFile
	defer func() { osMkdirAll, osWriteFile = oldMk, oldW }()
	osMkdirAll = func(string) error { return errors.New("mkdir") }
	if err := Write(dir, nil); err == nil {
		t.Fatal("mkdir error = nil")
	}
	osMkdirAll = oldMk
	osWriteFile = func(string, []byte) error { return errors.New("write") }
	if err := Write(dir, map[string][]byte{"x": nil}); err == nil {
		t.Fatal("write error = nil")
	}
}
