package def

import (
	"fmt"
	"testing"
)

// memEntries is a minimal in-memory Entries implementation for internal tests.
type memEntries struct {
	files map[string][]byte
	dirs  map[string][2][]string
}

func newMemEntries() *memEntries {
	return &memEntries{files: map[string][]byte{}, dirs: map[string][2][]string{}}
}

func (m *memEntries) add(file, content string) *memEntries {
	m.files[file] = []byte(content)
	return m
}

func (m *memEntries) addBytes(file string, content []byte) *memEntries {
	m.files[file] = content
	return m
}

func (m *memEntries) addDir(dir string, files, subs []string) *memEntries {
	m.dirs[dir] = [2][]string{files, subs}
	return m
}

func (m *memEntries) Read(path string) ([]byte, error) {
	if c, ok := m.files[path]; ok {
		return c, nil
	}
	return nil, fmt.Errorf("%s does not exist", path)
}

func (m *memEntries) Files(dir string) ([]string, error) {
	if d, ok := m.dirs[dir]; ok {
		return d[0], nil
	}
	return nil, fmt.Errorf("%s does not exist", dir)
}

func (m *memEntries) Subdirectories(dir string) ([]string, error) {
	if d, ok := m.dirs[dir]; ok {
		return d[1], nil
	}
	return nil, fmt.Errorf("%s does not exist", dir)
}

func newInternalPipeline(entries Entries) *pipeline {
	return &pipeline{entries: entries, app: ATS, log: nil, parsePPD: ParsePPD, parsePMG: ParsePMG, result: newResult()}
}

func TestInternalDLC(t *testing.T) {
	if got := extractDLCName("city.dlc_arizona.sii"); got != "dlc_arizona" {
		t.Fatalf("extractDLCName = %q", got)
	}
	if got := extractDLCName("city.sii"); got != "" {
		t.Fatalf("extractDLCName no dlc = %q", got)
	}
	if got := resolveDLCGuard(nil, "city.dlc_arizona.sii", ATS); got != 2 {
		t.Fatalf("ATS arizona guard = %d", got)
	}
	if got := resolveDLCGuard(nil, "city.dlc_north.sii", ETS2); got != 2 {
		t.Fatalf("ETS2 north guard = %d", got)
	}
	if got := resolveDLCGuard(nil, "city.dlc_arizona.sii", ETS2); got != 0 {
		t.Fatalf("ETS2 arizona guard = %d", got)
	}
	if got := resolveDLCGuard(nil, "city.dlc_unknown.sii", ATS); got != 0 {
		t.Fatalf("unknown guard = %d", got)
	}
	if got := resolveDLCGuard(nil, "city.sii", ATS); got != 0 {
		t.Fatalf("no dlc guard = %d", got)
	}
	if got := resolveFerryConnectionGuard(nil, "conn.dlc_arizona.sii"); got != 2 {
		t.Fatalf("ferry ATS guard = %d", got)
	}
	if got := resolveFerryConnectionGuard(nil, "conn.dlc_grece.sii"); got != 20 {
		t.Fatalf("ferry ETS2 alias guard = %d", got)
	}
	if got := resolveFerryConnectionGuard(nil, "conn.dlc_unknown.sii"); got != 0 {
		t.Fatalf("ferry unknown guard = %d", got)
	}
	if got := resolveFerryConnectionGuard(nil, "conn.sii"); got != 0 {
		t.Fatalf("ferry no dlc guard = %d", got)
	}
	if !hasSeasonalSuffix("city.xmas2023.sii") || !hasSeasonalSuffix("company.mod_halloween_2025_event.sii") {
		t.Fatal("seasonal suffix not detected")
	}
	if hasSeasonalSuffix("city.sii") {
		t.Fatal("plain file flagged as seasonal")
	}
}

func TestInternalClassifyWorldFile(t *testing.T) {
	cases := map[string]string{
		"prefab.sii":    "prefab",
		"model.sii":     "model",
		"sign.sii":      "sign",
		"road_look.sii": "road_look",
	}
	for name, want := range cases {
		if got := classifyWorldFile(name); got != want {
			t.Fatalf("classifyWorldFile(%q) = %q", name, got)
		}
	}
}

func TestInternalDispatchErrors(t *testing.T) {
	p := newInternalPipeline(newMemEntries())
	if err := p.processDefInclude("def/x.sui", "other.sii", 0); err == nil {
		t.Fatal("unknown include dispatch must fail")
	}
	p.files = []string{"route.sii"}
	if err := p.parseRoutes(); err != nil {
		t.Fatalf("parseRoutes skip: %v", err)
	}
	entries := newMemEntries().add("def/oversize_offer_data.sii", "SiiNunit {}").addDir("def", []string{"oversize_offer_data.sii"}, nil)
	p = newInternalPipeline(entries)
	p.files = []string{"oversize_offer_data.sii"}
	if err := p.parseRoutes(); err != nil {
		t.Fatalf("parseRoutes empty offers: %v", err)
	}
}

func TestInternalConvertersWithoutRoots(t *testing.T) {
	entries := newMemEntries().
		add("def/city.sui", "SiiNunit {}").
		add("def/country.sui", "SiiNunit {}").
		add("def/cargo.sui", "SiiNunit {}").
		add("def/ferry.sui", "SiiNunit {}")
	p := newInternalPipeline(entries)
	if err := p.parseCityFile("def/city.sui", 0); err != nil {
		t.Fatalf("city without cityData: %v", err)
	}
	if err := p.parseCountryFile("def/country.sui"); err != nil {
		t.Fatalf("country without countryData: %v", err)
	}
	if err := p.parseCargoFile("def/cargo.sui", 0); err == nil {
		t.Fatal("cargo without cargoData must fail")
	}
	if err := p.parseFerryFile("def/ferry.sui", 0); err != nil {
		t.Fatalf("ferry without ferryData: %v", err)
	}
	entries = newMemEntries().add("def/ferry.sui", "ferry_data : .x {}")
	p = newInternalPipeline(entries)
	if err := p.parseFerryFile("def/ferry.sui", 0); err == nil {
		t.Fatal("empty ferryData must fail")
	}
}

func TestInternalWorldRoots(t *testing.T) {
	p := newInternalPipeline(newMemEntries())
	if err := p.processPrefabJson(newJSONObject()); err != nil {
		t.Fatalf("prefab empty root: %v", err)
	}
	if err := p.processModelJson(newJSONObject()); err != nil {
		t.Fatalf("model empty root: %v", err)
	}
	if err := p.processSignJson(newJSONObject()); err != nil {
		t.Fatalf("sign empty root: %v", err)
	}
	if err := p.processRoadLookJson(newJSONObject()); err != nil {
		t.Fatalf("roadLook empty root: %v", err)
	}
	root := newJSONObject()
	modelDef := newJSONObject()
	one := newJSONObject()
	one.Set("vegetationModel", "")
	one.Set("modelDesc", "")
	modelDef.Set("model.a", one)
	root.Set("modelDef", modelDef)
	if err := p.processModelJson(root); err != nil {
		t.Fatalf("model empty fields: %v", err)
	}
	if p.result.Vegetation.Len() != 0 {
		t.Fatalf("empty vegetation model added: %v", p.result.Vegetation.Tokens())
	}
}

func TestInternalPhotoAlbumBranches(t *testing.T) {
	entries := newMemEntries().addDir("def/photo_album", []string{"a.sui", "b.sii"}, nil)
	entries.add("def/photo_album/a.sui", "photo_album_item : album.cities.a\n{\n}\n")
	entries.add("def/photo_album/b.sii", "photo_album_item : album.cities.b\n{\nname: \"@@b@@\"\nobjects_uid[]: not_a_number\n}\n")
	p := newInternalPipeline(entries)
	if err := p.parsePhotoAlbum(); err != nil {
		t.Fatalf("parsePhotoAlbum: %v", err)
	}
	if p.result.Viewpoints.Len() != 0 {
		t.Fatalf("viewpoints = %v", p.result.Viewpoints.UIDs())
	}
	entries = newMemEntries().addDir("def/photo_album", []string{"a.sui"}, nil)
	entries.add("def/photo_album/a.sui", "photo_album_sheet : .x\n{\n}\n")
	p = newInternalPipeline(entries)
	if err := p.parsePhotoAlbum(); err != nil {
		t.Fatalf("parsePhotoAlbum without items: %v", err)
	}
}

func TestInternalTypesAndUtil(t *testing.T) {
	ordered := NewOrdered[int]()
	ordered.Set("a", 1)
	ordered.Set("b", 2)
	ordered.Set("a", 3)
	if keys := ordered.Keys(); len(keys) != 2 || keys[0] != "a" || keys[1] != "b" {
		t.Fatalf("Ordered keys = %v", keys)
	}
	if values := ordered.Values(); len(values) != 2 || values[0] != 3 {
		t.Fatalf("Ordered values = %v", values)
	}
	if m := ordered.AsMap(); m["a"] != 3 || m["b"] != 2 {
		t.Fatalf("Ordered AsMap = %v", m)
	}
	if _, ok := ordered.Get("missing"); ok {
		t.Fatal("Ordered Get missing returned ok")
	}
	set := NewTokenSet()
	set.Add("a")
	set.Add("a")
	if set.Len() != 1 {
		t.Fatalf("TokenSet len = %d", set.Len())
	}
	uids := NewUIDNames()
	uids.Set(1, "one")
	uids.Set(1, "uno")
	if name, _ := uids.Get(1); name != "uno" || uids.Len() != 1 {
		t.Fatalf("UIDNames = %v len=%d", name, uids.Len())
	}

	if got := asFloatList([]any{1.0, "x", uint64(2)}); len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("asFloatList = %v", got)
	}
	if got := asStringList("single"); len(got) != 1 || got[0] != "single" {
		t.Fatalf("asStringList scalar = %v", got)
	}
	if got := asStringList(42); got != nil {
		t.Fatalf("asStringList invalid = %v", got)
	}
	if _, _, err := singleEntry(nil); err == nil {
		t.Fatal("singleEntry(nil) must fail")
	}
	if _, _, err := singleEntry(newJSONObject()); err == nil {
		t.Fatal("singleEntry(empty) must fail")
	}
	two := newJSONObject()
	two.Set("a", newJSONObject())
	two.Set("b", newJSONObject())
	if _, _, err := singleEntry(two); err == nil {
		t.Fatal("singleEntry(two) must fail")
	}
	notObject := newJSONObject()
	notObject.Set("a", "scalar")
	if _, value, err := singleEntry(notObject); err != nil || value != nil {
		t.Fatalf("singleEntry(non-object) = %v err=%v", value, err)
	}
	if _, err := tokenPart("no-dots", 1); err == nil {
		t.Fatal("tokenPart must fail")
	}
	if _, err := tokenPart("a..b", 1); err == nil {
		t.Fatal("tokenPart empty segment must fail")
	}
	obj := newJSONObject()
	obj.Set("num", 1.5)
	obj.Set("str", "x")
	if _, err := requiredString(obj, "missing"); err == nil {
		t.Fatal("requiredString missing must fail")
	}
	if _, err := requiredString(obj, "num"); err == nil {
		t.Fatal("requiredString type must fail")
	}
	if _, err := requiredFloat(obj, "missing"); err == nil {
		t.Fatal("requiredFloat missing must fail")
	}
	if _, err := requiredFloat(obj, "str"); err == nil {
		t.Fatal("requiredFloat type must fail")
	}
	if _, err := toLaneSpeedClass("bogus"); err == nil {
		t.Fatal("toLaneSpeedClass must fail")
	}
	if at(nil, 3) != 0 || at([]float64{1, 2}, 5) != 2 {
		t.Fatal("at padding mismatch")
	}
	if jsRound(-1.5) != -1 || jsRound(1.5) != 2 {
		t.Fatalf("jsRound = %v %v", jsRound(-1.5), jsRound(1.5))
	}
	converted := toJSONValue([]any{newJSONObject(), "x"})
	if arr, ok := converted.([]any); !ok || len(arr) != 2 {
		t.Fatalf("toJSONValue = %v", converted)
	}
	raw := propertiesToKVList(obj)
	if len(raw) != 2 || raw[0].Key != "num" {
		t.Fatalf("propertiesToKVList = %v", raw)
	}
	if _, ok := asOptionalUint64(1.5); ok {
		t.Fatal("asOptionalUint64 fractional must fail")
	}
	if _, ok := asOptionalUint64(-1.0); ok {
		t.Fatal("asOptionalUint64 negative must fail")
	}
}
