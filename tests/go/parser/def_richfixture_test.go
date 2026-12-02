package parser

// richDefFixture builds the synthetic "rich ATS def tree" used by the DEF
// pipeline tests (REQ-PARSER-DEF-001..032). It mirrors the real game layout
// (include roots, DLC variants, world/company subdirectories) with small files.
func richDefFixture() *defFixture {
	f := newDefFixture()
	// ---- def directory and the include-root loop (DEF-001..012) -------------
	f.dir("def",
		[]string{
			"city.sii", "city.dlc_arizona.sii", "country.sii", "company.sii",
			"company.dlc_arizona.sii", "cargo.sii", "cargo.dlc_unknown.sii",
			"ferry.sii", "achievements.sii", "achievements.dlc_arizona.sii",
			"oversize_offer_data.sii", "route.sii", "route.dlc_arizona.sii",
			"readme.txt", "citynosuffix.sii", "city.nosuffix", "city.xmas2023.sii",
			"company.mod_halloween_2025_event.sii",
		},
		[]string{"company", "world", "photo_album", "sign", "ferry", "city", "country", "cargo"},
	)
	f.file("def/city.sii", `SiiNunit
{
	// relative includes resolve under def/
	@include "city/austin.sui"
	@include "city/beta.sui"
	# an absolute include drops the leading slash (REQ-PARSER-DEF-004)
	@include "/city/escaped.sui"
}
`)
	f.file("def/city.dlc_arizona.sii", `SiiNunit
{
	@include "city/phoenix.sui"
}
`)
	f.dir("def/city", []string{"austin.sui", "beta.sui", "escaped.sui", "phoenix.sui"}, nil)
	f.file("def/city/austin.sui", `city_data : city.austin
{
	city_name: "Austin"
	city_name_localized: "@@austin@@"
	country: texas
	population: 1000
	unused_aux: {1, 2}
}
`)
	// beta omits population (default 0, REQ-PARSER-DEF-006).
	f.file("def/city/beta.sui", `city_data : city.beta
{
	city_name: "Beta\"Town"
	city_name_localized: "@@beta@@"
	country: texas
}
`)
	// escaped uses \xNN UTF-8 escapes (café).
	f.file("def/city/escaped.sui", `city_data : city.escaped
{
	city_name: "caf\xc3\xa9"
	city_name_localized: "@@escaped@@"
	country: texas
}
`)
	f.file("def/city/phoenix.sui", `city_data : city.phoenix
{
	city_name: "Phoenix"
	city_name_localized: "@@phoenix@@"
	country: arizona
	population: 500
}
`)

	// ---- country + speed limits (DEF-007/008) ------------------------------
	f.file("def/country.sii", `SiiNunit
{
	@include "country/california.sui"
	@include "country/nevada.sui"
}
`)
	f.dir("def/country", []string{"california.sui", "nevada.sui"}, []string{"california", "nevada"})
	f.dir("def/country/california", []string{"license_plates.sii", "speed_limits.sii"}, nil)
	f.dir("def/country/nevada", []string{"speed_limits.sii"}, nil)
	f.file("def/country/california.sui", `country_data : country.data.california
{
	country_id: 1
	name: "California"
	name_localized: "@@california@@"
	country_code: "CA"
	pos: (-100000, 0, 4000)
	fuel_price: 2.5
	time_zone: -420
	time_zone_name: "@@tz_pdt@@"
	secondary_time_zone_area[]: (-71000, -69400, 5969.92, 6700)
	secondary_time_zone[]: -360
}
`)
	f.file("def/country/nevada.sui", `country_data : country.data.nevada
{
	country_id: 2
	name: "Nevada"
	name_localized: "@@nevada@@"
	country_code: "NV"
	pos: (-90000, 0, -14000)
	fuel_price: 1.7
	time_zone: -420
	time_zone_name: "@@tz_pdt@@"
}
`)
	f.file("def/country/california/speed_limits.sii", `SiiNunit
{
country_speed_limit : .speed_limit.truck
{
	lane_speed_class[]: local_road
	limit[]: 55
	urban_limit[]: 30
	max_limit[]: 55
	lane_speed_class[]: divided_road
	limit[]: 55
	urban_limit[]: 30
	max_limit[]: 55
	lane_speed_class[]: freeway
	limit[]: 55
	urban_limit[]: 55
	max_limit[]: 55
}
}
`)
	// nevada's max_limit has only two values -> padding warning path.
	f.file("def/country/nevada/speed_limits.sii", `SiiNunit
{
country_speed_limit : .speed_limit.truck
{
	lane_speed_class[]: local_road
	limit[]: 70
	urban_limit[]: 30
	max_limit[]: 70
	lane_speed_class[]: divided_road
	limit[]: 70
	urban_limit[]: 30
	max_limit[]: 70
	lane_speed_class[]: freeway
	limit[]: 80
	urban_limit[]: 65
	max_limit[]: 80
}
}
`)

	// ---- companies (DEF-009/010) -------------------------------------------
	f.file("def/company.sii", `SiiNunit
{
	@include "company/foo.sui"
	@include "company/bar.sui"
}
`)
	f.file("def/company.dlc_arizona.sii", `SiiNunit
{
	@include "company/az_co.sui"
}
`)
	f.dir("def/company",
		[]string{"foo.sui", "bar.sui", "az_co.sui"},
		[]string{"foo", "bar", "az_co", "pt_trk_1", "kw_trk_2", "ws_trk_3", "unknown_co"},
	)
	f.file("def/company/foo.sui", `company_permanent: company.permanent.foo
{
	name: "Foo Inc"
	sort_name: "foo"
}
`)
	f.file("def/company/bar.sui", `company_permanent: company.permanent.bar
{
	name: "Bar Co"
}
`)
	f.file("def/company/az_co.sui", `company_permanent: company.permanent.az_co
{
	name: "Arizona Co"
}
`)
	f.dir("def/company/foo/editor", []string{"modesto.sii", "fresno.sii"}, nil)
	f.dir("def/company/foo/in", []string{"alu_ingot.sii"}, nil)
	f.dir("def/company/foo/out", []string{"alu_profile.sii"}, nil)
	f.file("def/company/foo/editor/modesto.sii", `SiiNunit
{
company_def : .modesto {
	city: modesto
	prefab: d_trl_svc
}
}
`)
	f.file("def/company/foo/editor/fresno.sii", `SiiNunit
{
company_def : .fresno {
	city: fresno
}
}
`)
	f.file("def/company/foo/in/alu_ingot.sii", `SiiNunit
{
cargo_def : .alu_ingot {
	cargo: "cargo.alu_ingot"
}
}
`)
	f.file("def/company/foo/out/alu_profile.sii", `SiiNunit
{
cargo_def : .alu_profile {
	cargo: "cargo.alu_profile"
}
}
`)

	// ---- cargoes (DEF-011) -------------------------------------------------
	f.file("def/cargo.sii", `SiiNunit
{
	@include "cargo/bottles.sui"
}
`)
	f.file("def/cargo.dlc_unknown.sii", `SiiNunit
{
	@include "cargo/sand.sui"
}
`)
	f.dir("def/cargo", []string{"bottles.sui", "sand.sui"}, nil)
	f.file("def/cargo/bottles.sui", `cargo_data: cargo.bottles
{
	name: "@@cn_bottles@@"
	fragility: 0.9
	overweight: true
	group[]: containers
	volume: 3.9
	mass: 715.3
	unit_reward_per_km: 0.635
	body_types[]: dryvan
	body_types[]: refrigerated
}
`)
	f.file("def/cargo/sand.sui", `cargo_data: cargo.sand
{
	name: "sand"
	volume: 1
	mass: 2
	unit_reward_per_km: 3
	unit_load_time: 7
	valuable: true
	body_types[]: dump
}
`)

	// ---- ferries and connections (DEF-012) ---------------------------------
	f.file("def/ferry.sii", `SiiNunit
{
	@include "ferry/portland.sui"
}
`)
	f.dir("def/ferry", []string{"portland.sui"}, []string{"connection"})
	f.dir("def/ferry/connection", []string{
		"conn.dlc_arizona.sii", "conn.dlc_grece.sii", "conn.dlc_unknown.sii",
		"conn.nodlc.sii", "conn.mismatch.sii",
	}, nil)
	f.file("def/ferry/portland.sui", `ferry_data : ferry.portland
{
	ferry_name: "Portland"
	ferry_name_localized: "@@portland@@"
}
`)
	f.file("def/ferry/connection/conn.dlc_arizona.sii", `SiiNunit
{
ferry_connection : conn.portland.seattle
{
	price: 120
	time: 90
	distance: 300
	connection_positions[]: (256, 0, 512)
	connection_positions[]: (512, 0, 768)
	connection_directions[]: (1, 0, 0)
	connection_directions[]: (0, 0, 1)
}
}
`)
	// ETS2 table alias must be found even for ATS (ATS table first, then ETS2).
	f.file("def/ferry/connection/conn.dlc_grece.sii", `SiiNunit
{
ferry_connection : conn.portland.tacoma
{
	price: 100
	time: 60
	distance: 200
}
}
`)
	// Start token mismatch -> skipped.
	f.file("def/ferry/connection/conn.dlc_unknown.sii", `SiiNunit
{
ferry_connection : conn.vancouver.victoria
{
	price: 1
	time: 1
	distance: 1
}
}
`)
	// Unknown guard file (no dlc) resolves to 0 without warning.
	f.file("def/ferry/connection/conn.nodlc.sii", `SiiNunit
{
ferry_connection : conn.portland.victoria
{
	price: 2
	time: 2
	distance: 2
	connection_positions[]: (1, 0, 1)
	connection_directions[]: (1, 0, 0)
}
}
`)
	// position/direction length mismatch -> warn and skip.
	f.file("def/ferry/connection/conn.mismatch.sii", `SiiNunit
{
ferry_connection : conn.portland.olympia
{
	price: 3
	time: 3
	distance: 3
	connection_positions[]: (1, 0, 1)
	connection_directions[]: (1, 0, 0)
	connection_directions[]: (0, 0, 1)
}
}
`)
