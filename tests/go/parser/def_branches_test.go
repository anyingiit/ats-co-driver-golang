package parser

import (
	"fmt"
	"strings"
	"testing"

	"ats-co-driver/internal/libs/jsonx"
	"ats-co-driver/internal/parser/def"
	"ats-co-driver/internal/parser/logger"
	"ats-co-driver/internal/parser/scs"
)

// failingEntries wraps def.Entries and fails selected directory calls.
type failingEntries struct {
	base     *defEntries
	fileFail map[string]int
	subFail  map[string]int
	fileCall map[string]int
	subCall  map[string]int
}

func newFailingEntries(f *defFixture) *failingEntries {
	return &failingEntries{
		base: f.entries(), fileFail: map[string]int{}, subFail: map[string]int{},
		fileCall: map[string]int{}, subCall: map[string]int{},
	}
}

func (e *failingEntries) Read(path string) ([]byte, error) { return e.base.Read(path) }

func (e *failingEntries) Files(dir string) ([]string, error) {
	e.fileCall[dir]++
	if n := e.fileFail[dir]; n > 0 && e.fileCall[dir] == n {
		return nil, fmt.Errorf("injected Files failure for %s", dir)
	}
	return e.base.Files(dir)
}

func (e *failingEntries) Subdirectories(dir string) ([]string, error) {
	e.subCall[dir]++
	if n := e.subFail[dir]; n > 0 && e.subCall[dir] == n {
		return nil, fmt.Errorf("injected Subdirectories failure for %s", dir)
	}
	return e.base.Subdirectories(dir)
}

func TestDefPipelineErrorBranches(t *testing.T) {
	cases := []struct {
		name  string
		entry *failingEntries
		want  string
	}{
		{"mainDefsFiles", func() *failingEntries {
			e := newFailingEntries(richDefFixture())
			e.fileFail["def"] = 2 // checkRequiredDirs lists it first
			return e
		}(), "injected Files failure for def"},
		{"companySubdirs", func() *failingEntries {
			e := newFailingEntries(richDefFixture())
			e.subFail["def/company"] = 1
			return e
		}(), "injected Subdirectories failure"},
		{"worldFiles", func() *failingEntries {
			e := newFailingEntries(richDefFixture())
			e.fileFail["def/world"] = 2
			return e
		}(), "injected Files failure for def/world"},
		{"photoAlbumFiles", func() *failingEntries {
			e := newFailingEntries(richDefFixture())
			e.fileFail["def/photo_album"] = 2
			return e
		}(), "injected Files failure for def/photo_album"},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			_, err := def.Parse(c.entry, def.Options{Application: def.ATS, Logger: logger.New(logger.Warn)})
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error = %v, want %q", err, c.want)
			}
		})
	}
}

func TestDefArchiveEntriesCorrupt(t *testing.T) {
	plainType := 128
	makeArchive := func(payload []byte, compression int) *scs.Archive {
		archive := &scs.Archive{Bytes: append([]byte(nil), payload...), ByHash: map[uint64]*scs.Entry{}}
		entry := &scs.Entry{IsDir: true, Metas: []scs.Meta{{Type: plainType, Plain: scs.PlainMeta{
			Compression: compression, CompressedSize: len(payload), Size: len(payload), Offset: 0,
		}}}}
		archive.ByHash[scs.CityHash64([]byte(""))] = entry
		return archive
	}
	// Invalid directory listing payload -> DirectoryListing error branch.
	badListing := def.NewArchiveEntries(makeArchive([]byte{1, 2}, 0))
	if _, err := badListing.Files(""); err == nil {
		t.Fatal("corrupt directory listing must fail")
	}
	// Unsupported compression -> ReadPlainData error branch.
	badRead := def.NewArchiveEntries(makeArchive([]byte{1, 2, 3, 4}, 2))
	if _, err := badRead.Files(""); err == nil {
		t.Fatal("unsupported directory compression must fail")
	}
	// Missing directory across all archives returns an error.
	missing := def.NewArchiveEntries()
	if _, err := missing.Files("nope"); err == nil {
		t.Fatal("empty archive set must fail")
	}
}

func TestDefSIIParserBranches(t *testing.T) {
	type payload struct {
		name  string
		text  string
		error bool
	}
	cases := []payload{
		{"quotedType", "SiiNunit {\nunit_a : \"type.a\" { }\n}\n", false},
		{"includeInBody", "SiiNunit {\nunit_a : .x {\n@include \"a.sui\"\n}\n}\n", false},
		{"nestedObject", "SiiNunit {\nunit_a : .x {\nn : .y { deep: 1 }\n}\n}\n", false},
		{"multilineString", "SiiNunit {\nunit_a : .x {\ns: \"a\nb\"\n}\n}\n", false},
		{"camelDigit", "SiiNunit {\nunit_a : .x {\na_1_b: 1\n}\n}\n", false},
		{"barePropertyValue", "SiiNunit {\nunit_a : .x {\na: 1e+\n}\n}\n", false},
		{"missingRootBrace", "SiiNunit", true},
		{"missingUnitBrace", "SiiNunit {\nunit_a : .x", true},
		{"missingUnitColon", "SiiNunit {\nunit_a .x { }\n}\n", true},
		{"missingBodyColon", "SiiNunit {\nunit_a : .x { key 1 }\n}\n", true},
		{"badIndexClose", "SiiNunit {\nunit_a : .x { key[0: 1 }\n}\n", true},
		{"badIndexToken", "SiiNunit {\nunit_a : .x { key[x]: 1 }\n}\n", true},
		{"auxTupleEOF", "SiiNunit {\nunit_a : .x { key: {1,", true},
		{"numberTupleEOF", "SiiNunit {\nunit_a : .x { key: (1,", true},
		{"badValueSymbol", "SiiNunit {\nunit_a : .x { key: ) }\n}\n", true},
		{"wrappedEOF", "SiiNunit {", true},
		{"includeEOF", "SiiNunit {", true},
		{"nestedEOF", "SiiNunit {\nunit_a : .x { n : .y {", true},
		{"badBinaryFloat", "SiiNunit {\nunit_a : .x { a: &zzzzzzzz }\n}\n", true},
		{"trailingToken", "SiiNunit { } x", true},
		{"badSecondType", "SiiNunit {\nunit_a : 12 { }\n}\n", true},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			f := richDefFixture()
			replaceFile(f, "def/world/sign.sii", c.text)
			result, err := def.Parse(f.entries(), def.Options{Application: def.ATS, Logger: logger.New(logger.Error)})
			if c.error {
				if err == nil {
					t.Fatalf("payload %q must fail", c.text)
				}
				return
			}
			if err != nil {
				t.Fatalf("payload %q must parse: %v", c.text, err)
			}
			if result == nil {
				t.Fatal("nil result")
			}
		})
	}
}

func TestDefPPDArrayErrorBranches(t *testing.T) {
	// (counts index, pointers index) for every parsed PPD array.
	arrays := [][2]int{{0, 0}, {1, 1}, {2, 2}, {3, 3}, {4, 4}, {8, 9}, {10, 11}, {7, 8}}
	for _, pair := range arrays {
		raw := buildPPD(ppdSpec{})
		setUint32LE(raw, 4+pair[0]*4, 1)
		setUint32LE(raw, 4+11*4+pair[1]*4, 0)
		f := richDefFixture()
		f.fileBytes("prefab/p1.ppd", raw)
		if _, err := def.Parse(f.entries(), def.Options{Application: def.ATS}); err == nil {
			t.Fatalf("null pointer for array %v must fail", pair)
		}
		raw = buildPPD(ppdSpec{})
		setUint32LE(raw, 4+pair[0]*4, 1)
		setUint32LE(raw, 4+11*4+pair[1]*4, 0xff)
		f = richDefFixture()
		f.fileBytes("prefab/p1.ppd", raw)
		if _, err := def.Parse(f.entries(), def.Options{Application: def.ATS}); err == nil {
			t.Fatalf("out-of-range pointer for array %v must fail", pair)
		}
	}
	// A road map point after the trimmed dummy base road violates the prefab contract.
	raw := buildPPD(ppdSpec{mapPoints: []ppdMapPointSpec{
		{pos: [3]float32{1, 0, 1}, sizeAndOffset: 1, control: 0x02},
		{pos: [3]float32{2, 0, 2}, sizeAndOffset: 1},
		{pos: [3]float32{3, 0, 3}, sizeAndOffset: 1},
	}})
	f := richDefFixture()
	f.fileBytes("prefab/p1.ppd", raw)
	if _, err := def.Parse(f.entries(), def.Options{Application: def.ATS}); err == nil {
		t.Fatal("road after dummy base road must fail")
	}
}

func setUint32LE(b []byte, off int, v uint32) {
	b[off] = byte(v)
	b[off+1] = byte(v >> 8)
	b[off+2] = byte(v >> 16)
	b[off+3] = byte(v >> 24)
}

func TestDefAchievementFailureBranches(t *testing.T) {
	cases := []struct {
		name string
		text string
	}{
		{"visitName", "SiiNunit { achievement_visit_city_data : .achievement.a { } }"},
		{"deliveryLogName", "SiiNunit { achievement_delivery_log_data : .achievement.a { } }"},
		{"companyCondition", "SiiNunit { achievement_delivery : .achievement.a { } achievement_delivery_company : .a.b { company_name: c city_name: x } }"},
		{"triggerParam", "SiiNunit { achievement_trigger_data : .achievement.a { achievement_name: a } }"},
		{"deliverCargoName", "SiiNunit { achievement_deliver_cargo_data : .achievement.a { } }"},
		{"eachPointName", "SiiNunit { achievement_each_delivery_point : .achievement.a { } }"},
		{"specialName", "SiiNunit { achievement_delivery : .achievement.st_all_route { } }"},
		{"ferryEndpointB", "SiiNunit { achievement_ferry_data : .achievement.a { endpoint_a: x achievement_name: a } }"},
		{"cityPointCondition", "SiiNunit { achievement_delivery : .achievement.a { } achievement_delivery_point_city : .achievement.a { city_name: x } }"},
		{"cityPointBadCondition", "SiiNunit { achievement_delivery : .achievement.a { condition: nodot } achievement_delivery_point_city : .achievement.a { city_name: x } }"},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			f := richDefFixture()
			replaceFile(f, "def/achievements.sii", c.text)
			if _, err := def.Parse(f.entries(), def.Options{Application: def.ATS}); err == nil {
				t.Fatalf("%s must fail", c.name)
			}
		})
	}
}

func TestDefConverterFailureBranches(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*defFixture)
	}{
		{"countryMissingFile", func(f *defFixture) { removeFile(f, "def/country/california.sui") }},
		{"countryIdMissing", func(f *defFixture) {
			replaceFile(f, "def/country/california.sui", "country_data : country.data.x { name: n name_localized: l country_code: C pos: (0, 0, 0) fuel_price: 1 time_zone: 1 time_zone_name: t }")
		}},
		{"countryFuelPriceMissing", func(f *defFixture) {
			replaceFile(f, "def/country/california.sui", "country_data : country.data.x { name: n name_localized: l country_code: C country_id: 1 pos: (0, 0, 0) time_zone: 1 time_zone_name: t }")
		}},
		{"countryTimeZoneMissing", func(f *defFixture) {
			replaceFile(f, "def/country/california.sui", "country_data : country.data.x { name: n name_localized: l country_code: C country_id: 1 pos: (0, 0, 0) fuel_price: 1 time_zone_name: t }")
		}},
		{"cityBadToken", func(f *defFixture) {
			replaceFile(f, "def/city/austin.sui", "city_data : city { city_name: n city_name_localized: l country: c }")
		}},
		{"companyEditorRead", func(f *defFixture) {
			f.dir("def/company/foo/editor", []string{"missing.sii"}, nil)
		}},
		{"companyInRead", func(f *defFixture) {
			f.dir("def/company/foo/in", []string{"missing.sii"}, nil)
		}},
		{"companyCargoMissing", func(f *defFixture) {
			replaceFile(f, "def/company/foo/in/alu_ingot.sii", "SiiNunit { cargo_def : .x { } }")
		}},
		{"cargoMissingFile", func(f *defFixture) { removeFile(f, "def/cargo/bottles.sui") }},
		{"cargoBadToken", func(f *defFixture) {
			replaceFile(f, "def/cargo/bottles.sui", "cargo_data: cargo { name: n volume: 1 mass: 1 unit_reward_per_km: 1 body_types[]: x }")
		}},
		{"ferryMissingFile", func(f *defFixture) { removeFile(f, "def/ferry/portland.sui") }},
		{"ferryBadToken", func(f *defFixture) {
			replaceFile(f, "def/ferry/portland.sui", "ferry_data : ferry { ferry_name: n }")
		}},
		{"mileageMissingFile", func(f *defFixture) { removeFile(f, "def/sign/mileage_targets.sii") }},
		{"prefabBadToken", func(f *defFixture) {
			replaceFile(f, "def/world/prefab.sii", "SiiNunit { prefab_model : prefab { prefab_desc: /prefab/p1.ppd } }")
		}},
		{"ferryConnectionMissingFile", func(f *defFixture) { removeFile(f, "def/ferry/connection/conn.nodlc.sii") }},
		{"photoAlbumMissingFile", func(f *defFixture) { removeFile(f, "def/photo_album/cities.sui") }},
		{"worldBadSII", func(f *defFixture) { replaceFile(f, "def/world/sign.sii", "bad") }},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			f := richDefFixture()
			c.mutate(f)
			if _, err := def.Parse(f.entries(), def.Options{Application: def.ATS, Logger: logger.New(logger.Warn)}); err == nil {
				t.Fatalf("%s must fail", c.name)
			}
		})
	}
}

func TestDefCargoJSONBranches(t *testing.T) {
	result := mustRichParse(t, richDefFixture(), def.ATS, nil)
	result.Cargoes.Set("extra", &def.Cargo{Token: "extra", Name: "extra", Overweight: true, Valuable: true})
	rendered := jsonx.MarshalJSONString(result.CargoesJSON())
	if !strings.Contains(rendered, "\"overweight\": true") || !strings.Contains(rendered, "\"valuable\": true") {
		t.Fatalf("cargo flags missing: %s", rendered)
	}
}

func TestDefAchievementConditionBranches(t *testing.T) {
	cases := map[string]string{
		"deliveryConditionMissing":   "SiiNunit { achievement_delivery : .achievement.a { achievement_name: a } achievement_delivery_company : .a.b { company_name: c city_name: x } }",
		"deliveryCompanyNameMissing": "SiiNunit { achievement_delivery : .achievement.a { condition: .a.c achievement_name: a } achievement_delivery_company : .a.b { city_name: x } }",
		"cityConditionMissing":       "SiiNunit { achievement_delivery : .achievement.a { achievement_name: a } achievement_delivery_point_city : .achievement.a { city_name: x } }",
		"cityConditionInvalid":       "SiiNunit { achievement_delivery : .achievement.a { condition: nodot achievement_name: a } achievement_delivery_point_city : .achievement.a { city_name: x } }",
	}
	for name, text := range cases {
		name, text := name, text
		t.Run(name, func(t *testing.T) {
			f := richDefFixture()
			replaceFile(f, "def/achievements.sii", text)
			if _, err := def.Parse(f.entries(), def.Options{Application: def.ATS}); err == nil {
				t.Fatalf("%s must fail", name)
			}
		})
	}
}

func TestDefRouteMissingCity(t *testing.T) {
	f := richDefFixture()
	replaceFile(f, "def/route.sii", "SiiNunit { route_data : route_data.r1 { from_city: a } }")
	if _, err := def.Parse(f.entries(), def.Options{Application: def.ATS}); err == nil {
		t.Fatal("route without toCity must fail")
	}
}

func TestDefSIITupleValueErrors(t *testing.T) {
	for _, payload := range []string{
		"SiiNunit { unit_a : .x { key: {1, ) } } }",
		"SiiNunit { unit_a : .x { key: (1, ) } } }",
	} {
		f := richDefFixture()
		replaceFile(f, "def/world/sign.sii", payload)
		if _, err := def.Parse(f.entries(), def.Options{Application: def.ATS}); err == nil {
			t.Fatalf("payload %q must fail", payload)
		}
	}
}
