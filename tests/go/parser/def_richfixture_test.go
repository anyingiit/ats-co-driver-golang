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
	@include "/def/city/escaped.sui"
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
		"conn.nodlc.sii", "conn.mismatch.sii", "conn.empty.sii",
	}, nil)
	f.file("def/ferry/connection/conn.empty.sii", "SiiNunit\n{\n}\n")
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

	// ---- def/world: prefabs, models, signs, road looks (DEF-013..017) ------
	f.dir("def/world",
		[]string{"prefab.sii", "model.sii", "sign.sii", "road_look.sii", "readme.txt", "model.dlc_arizona.sii", "prefab.nosuffix"},
		nil,
	)
	prefabSII := "SiiNunit\n{\n" +
		"prefab_model : prefab.p1\n{\n\tname: \"p1\"\n\tmodel_desc: \"/prefab/p1.pmd\"\n\tprefab_desc: \"/prefab/p1.ppd\"\n}\n" +
		"prefab_model : prefab.p2\n{\n\tname: \"p2\"\n\tmodel_desc: \"/prefab/p2.pmd\"\n\tprefab_desc: \"/prefab/p2.ppd\"\n}\n" +
		"prefab_model : prefab.p3\n{\n\tname: \"p3\"\n\tmodel_desc: \"/prefab/p3.pmd\"\n\tprefab_desc: \"/prefab/p3.ppd\"\n}\n" +
		"prefab_model : prefab.p4\n{\n\tname: \"p4\"\n\tmodel_desc: \"/prefab/p4.pmd\"\n\tprefab_desc: \"/prefab/p4_trigger.ppd\"\n}\n" +
		"prefab_model : prefab.p6\n{\n\tname: \"p6\"\n\tmodel_desc: \"/prefab/p6.pmd\"\n\tprefab_desc: \"/prefab/p6.ppd\"\n}\n" +
		"}\n"
	f.file("def/world/prefab.sii", prefabSII)
	modelSII := "SiiNunit\n{\n" +
		"model_def : model.v1\n{\n\tmodel_desc: \"/model/building/v1.pmd\"\n}\n" +
		"model_def : model.v2\n{\n\tmodel_desc: \"/model/building/v2.pmd\"\n}\n" +
		"model_def : model.v3\n{\n\tmodel_desc: \"/model/panorama/city/building_v3.pmd\"\n}\n" +
		"model_def : model.v4\n{\n\tvegetation_model: \"/vegetation/v4.pmd\"\n}\n" +
		"model_def : model.v5\n{\n\tmodel_desc: nil\n\tvegetation_model: \"/vegetation/v5.pmd\"\n}\n" +
		"model_def : model.v6\n{\n\tmodel_desc: \"/model/props/prop.pmd\"\n}\n" +
		"model_def : model.v7\n{\n\tmodel_desc: \"/model/building/notapmd.txt\"\n}\n" +
		"}\n"
	f.file("def/world/model.sii", modelSII)
	f.file("def/world/model.dlc_arizona.sii", "SiiNunit\n{\nmodel_def : model.v8\n{\n\tmodel_desc: \"/model/building/v8.pmd\"\n}\n}\n")
	f.file("def/world/sign.sii", "SiiNunit\n{\n"+
		"sign_model : sign.110\n{\n\tmodel_desc: \"/model/sign/traffic/us_adopt_highway-ca.pmd\"\n\tcategory: \"editable area\"\n\teditable: true\n}\n"+
		"sign_model : sign.stopper\n{\n\tmodel_desc: \"/model/sign/us_stop_04.pmd\"\n}\n"+
		"}\n")
	f.file("def/world/road_look.sii", "SiiNunit\n{\n"+
		"road_look : road.r1\n{\n\tname: \"r1\"\n\tlanes_left[]: lane.a\n\tlanes_left[]: lane.b\n\tlanes_right[]: lane.c\n\tlanes_right[]: lane.d\n\tlane_offsets_left[]: (1.5, 0.5)\n\tlane_offsets_right[]: (0.75, 0.25)\n\troad_offset: 0.0\n\tshoulder_space_left: 1\n\tshoulder_space_right: 2\n}\n"+
		"road_look : road.r2\n{\n\tname: \"r2\"\n\tlanes_left[]: lane.a\n\tlanes_right[]: lane.b\n\troad_offset: 2.5\n}\n"+
		"road_look : road.r3\n{\n\tname: \"r3\"\n}\n"+
		"road_look : road.r4\n{\n\tname: \"r4\"\n\tlanes_left[]: lane.a\n\tlanes_left[]: lane.b\n\tlanes_right[]: lane.c\n\troad_offset: 0.0\n}\n"+
		"}\n")
	// Binary prefab/model payloads (PPD v25 / PMG v21, REQ-PARSER-BIN-001..016).
	f.fileBytes("prefab/p1.ppd", buildPPD(ppdSpec{
		nodes: []ppdNodeSpec{
			{pos: [3]float32{0, 1, 2}, rot: [3]float32{1, 0, 2}, input: [8]int32{1, 2, -1, 0, -1, -1, -1, -1}, output: [8]int32{-1, -1, -1, -1, -1, -1, -1, -1}},
			{pos: [3]float32{3, 4, 5}, rot: [3]float32{0, 0, 1}},
		},
		curves: []ppdCurveSpec{{
			startPos: [3]float32{1, 2, 3}, endPos: [3]float32{4, 5, 6},
			startRot: [4]float32{1, 0, 0, 0}, endRot: [4]float32{0, 1, 0, 0},
			nextLines: [4]int32{1, 2, -1, -1}, prevLines: [4]int32{3, -1, -1, -1},
			countNext: 2, countPrev: 1, semaphoreID: 5, trafficRule: "speed", navNodeIndex: 7,
		}},
		signs: []ppdSignSpec{{name: "sign1", model: "model_a", part: "part_a", pos: [3]float32{1, 2, 3}, rot: [4]float32{1, 0, 0, 0}}},
		semaphores: []ppdSemaphoreSpec{{
			pos: [3]float32{1, 2, 3}, rot: [4]float32{1, 0, 0, 0}, typ: 2,
			intervals: [4]float32{1, 2, 3, 4}, cycle: 30, profile: "profile_a",
		}},
		spawns: []ppdSpawnSpec{{pos: [3]float32{1, 2, 3}, typ: 1}},
		mapPoints: []ppdMapPointSpec{
			{pos: [3]float32{1, 2, 3}, neighbors: [6]int32{1, -1, -1, -1, -1, -1}, neighborCount: 1, sizeAndOffset: 13, paint: 0x02 | 0x01},
			{pos: [3]float32{4, 5, 6}, sizeAndOffset: 0x0e, paint: 0x01},
			{pos: [3]float32{7, 8, 9}, sizeAndOffset: 3 | (2 << 4), control: 0x01},
			{pos: [3]float32{9, 8, 7}, sizeAndOffset: 9},
			{pos: [3]float32{5, 0, 5}, sizeAndOffset: 13, paint: 0x08},
		},
		triggers: []ppdTriggerSpec{{action: "trigger_a", pos: [3]float32{1, 2, 3}}},
		navNodes: []ppdNavNodeSpec{
			{typ: 0, index: 4, connections: []ppdNavNodeConnSpec{{target: 2, curves: []uint16{1, 2}}}},
			{typ: 1, index: 5},
		},
	}))
	f.fileBytes("prefab/p2.ppd", buildPPD(ppdSpec{
		nodes: []ppdNodeSpec{{pos: [3]float32{0, 0, 0}}},
		mapPoints: []ppdMapPointSpec{
			{pos: [3]float32{1, 0, 1}, sizeAndOffset: 1},
			{pos: [3]float32{2, 0, 2}, sizeAndOffset: 0x0e},
		},
	}))
	// p4: polygon map area, a real road, then the trailing dummy base road
	// (skipped by the REQ-PARSER-BIN-013 trimming rule).
	f.fileBytes("prefab/p4_trigger.ppd", buildPPD(ppdSpec{
		nodes: []ppdNodeSpec{{pos: [3]float32{0, 0, 0}}},
		mapPoints: []ppdMapPointSpec{
			{pos: [3]float32{1, 0, 1}, sizeAndOffset: 13, paint: 0x04},
			{pos: [3]float32{2, 0, 2}, sizeAndOffset: 1},
			{pos: [3]float32{3, 0, 3}, sizeAndOffset: 0x0e, control: 0x02},
		},
	}))
	// p6 exercises truncation/fallback branches: over-long nav line counts and
	// nav node connections, unknown nav node type and unknown road offset nibble.
	p6 := buildPPD(ppdSpec{
		curves: []ppdCurveSpec{{
			nextLines: [4]int32{1, 2, 3, 4}, countNext: 9,
			prevLines: [4]int32{5, 6, 7, 8}, countPrev: 9,
		}},
		mapPoints: []ppdMapPointSpec{{pos: [3]float32{1, 0, 1}, sizeAndOffset: 0x83}},
		navNodes: []ppdNavNodeSpec{{typ: 2, index: 3, connections: []ppdNavNodeConnSpec{
			{target: 1, curves: []uint16{1, 2, 3, 4, 5, 6, 7, 8}},
			{target: 2}, {target: 3}, {target: 4}, {target: 5}, {target: 6}, {target: 7}, {target: 8}, {target: 9},
		}}},
	})
	p6 = setPPDNavNodeConnectionCount(p6, 9)
	f.fileBytes("prefab/p6.ppd", p6)
	f.fileBytes("prefab/p1.pmg", buildPMG(21, "gmP", [3]float32{1, 2, 3}, [3]float32{-1, 0, -2}, [3]float32{1, 4, 2}))
	f.fileBytes("model/building/v1.pmg", buildPMG(21, "gmP", [3]float32{0.5, 1, -1.5}, [3]float32{-4, 0, -12}, [3]float32{4, 7, 6}))
	f.fileBytes("model/panorama/city/building_v3.pmg", buildPMG(21, "gmP", [3]float32{0, 0, 0}, [3]float32{-1, 0, -1}, [3]float32{1, 2, 1}))
	f.fileBytes("model/building/v8.pmg", buildPMG(21, "gmP", [3]float32{0, 0, 0}, [3]float32{-2, 0, -2}, [3]float32{2, 4, 2}))

	// ---- achievements (DEF-018..027) ---------------------------------------
	f.file("def/achievements.sii", "SiiNunit\n{\n"+
		"achievement_visit_city_data : .achievement.visit_a\n{\n\tcities[]: austin\n\tcities[]: beta\n\ttarget: 2\n\tachievement_name: visit_a\n}\n"+
		"achievement_visit_city_data : .achievement.visit_b\n{\n\tcountry_name: texas\n\tachievement_name: visit_b\n}\n"+
		"achievement_delivery_log_data : .achievement.log_a\n{\n\tsource_cities[]: austin\n\ttarget_cities[]: beta\n\tsource_companies[]: foo.modesto\n\tcargos[]: bottles\n\tachievement_name: log_a\n}\n"+
		"achievement_delivery_log_data : .achievement.log_b\n{\n\tachievement_name: log_b\n}\n"+
		"achievement_delivery : .achievement.del1\n{\n\tevent_name: job_done\n\tcondition: .del1.condition\n\ttarget: 2\n\tachievement_name: del1\n}\n"+
		"achievement_delivery_sequence : .del1.condition\n{\n\tlist[]: .del1.c1.modesto\n}\n"+
		"achievement_delivery_company : .del1.c1.modesto\n{\n\trole: target\n\tcompany_name: foo\n\tcity_name: modesto\n}\n"+
		"achievement_delivery_company : .del1.c1dup.modesto\n{\n\trole: target\n\tcompany_name: foo\n\tcity_name: modesto\n}\n"+
		"achievement_delivery_company : .del1.c2.texas\n{\n\trole: target\n\tcompany_name: bar\n\tcountry_name: texas\n}\n"+
		"achievement_delivery : .achievement.del2\n{\n\tcondition: .del2.condition\n\tachievement_name: del2\n}\n"+
		"achievement_delivery_company : .other.c1.modesto\n{\n\trole: target\n\tcompany_name: foo\n\tcity_name: modesto\n}\n"+
		"achievement_delivery : .achievement.del3\n{\n\tcondition: .del3.condition\n\tachievement_name: del3\n}\n"+
		"achievement_delivery_company : .del3.c1\n{\n\trole: target\n\tcompany_name: foo\n}\n"+
		"achievement_each_company_data : .achievement.each1\n{\n\ttargets[]: foo.modesto\n\tachievement_name: each1\n}\n"+
		"achievement_each_company_data : .achievement.each2\n{\n\tsources[]: bar.fresno\n\tachievement_name: each2\n}\n"+
		"achievement_trigger_data : .achievement.trig1\n{\n\ttrigger_param: param1\n\ttarget: 5\n\tachievement_name: trig1\n}\n"+
		"achievement_trigger_data : .achievement.trig2\n{\n\ttrigger_param: param2\n\tachievement_name: trig2\n}\n"+
		"achievement_deliver_cargo_data : .achievement.dc1\n{\n\ttargets[]: foo.modesto\n\tachievement_name: dc1\n}\n"+
		"achievement_each_delivery_point : .achievement.dp1\n{\n\tsources[]: s1\n\ttargets[]: t1\n\tachievement_name: dp1\n}\n"+
		"achievement_ferry_data : .achievement.ferry_all\n{\n\tendpoint_a: ep_a\n\tendpoint_b: ep_b\n\tachievement_name: ferry_all\n}\n"+
		"achievement_ferry_data : .achievement.ferry_train\n{\n\tferry_type: train\n\tachievement_name: ferry_train\n}\n"+
		"achievement_delivery_point_city : .achievement.city_del\n{\n\tcondition: .city_del.condition\n\tachievement_name: city_del\n}\n"+
		"achievement_delivery_point_city : .city_del.k1\n{\n\trole: source\n\tcity_name: city_a\n}\n"+
		"achievement_delivery : .achievement.city_del\n{\n\tcondition: .city_del.condition\n\tachievement_name: city_del\n}\n"+
		"achievement_delivery_point_city : .achievement.visit_a\n{\n\tcondition: .visit_a.condition\n\tachievement_name: visit_a\n}\n"+
		"achievement_delivery_point_city : .visit_a.k1\n{\n\trole: source\n\tcity_name: city_b\n}\n"+
		"achievement_delivery : .achievement.visit_a\n{\n\tcondition: .visit_a.condition\n\tachievement_name: visit_a\n}\n"+
		"achievement_delivery_point_city : .achievement.no_city\n{\n\tcondition: .no_city.condition\n\tachievement_name: no_city\n}\n"+
		"achievement_delivery : .achievement.no_city\n{\n\tcondition: .no_city.condition\n\tachievement_name: no_city\n}\n"+
		"achievement_limit_data : .achievement.limit1\n{\n\tachievement_name: limit1\n}\n"+
		"achievement_data : .achievement.ignored\n{\n\tachievement_name: ignored\n}\n"+
		"}\n")
	f.file("def/achievements.dlc_arizona.sii", "SiiNunit\n{\n"+
		"achievement_limit_data : .achievement.limit1\n{\n\tachievement_name: limit1\n}\n"+
		"achievement_limit_data : .achievement.limit2\n{\n\tachievement_name: limit2\n}\n"+
		"achievement_delivery : .achievement.st_all_route\n{\n\tcondition: .st_all_route.condition\n\tachievement_name: st_all_routes\n}\n"+
		"}\n")

	// ---- special transport routes (DEF-028) --------------------------------
	f.file("def/oversize_offer_data.sii", "SiiNunit\n{\n"+
		"oversize_offer_data : spec_offer.one\n{\n\troute: route_data.r1\n\tcargo: cargo.tank\n}\n"+
		"oversize_offer_data : spec_offer.two\n{\n\troute: route_data.r1\n\tcargo: cargo.house\n}\n"+
		"oversize_offer_data : spec_offer.three\n{\n\troute: route_data.r2\n\tcargo: cargo.other\n}\n"+
		"}\n")
	f.file("def/route.sii", "SiiNunit\n{\n"+
		"route_data : route_data.r1\n{\n\tfrom_city: austin\n\tto_city: beta\n\tescort_front_tags[]: escort\n}\n"+
		"route_data : route_data.r2\n{\n\tfrom_city: beta\n\tto_city: austin\n}\n"+
		"}\n")
	f.file("def/route.dlc_arizona.sii", "SiiNunit\n{\n@include \"route.sii\"\n}\n")

	// ---- mileage targets (DEF-029) -----------------------------------------
	f.dir("def/sign", []string{"mileage_targets.sii", "boards.sii"}, nil)
	f.file("def/sign/mileage_targets.sii", "SiiNunit\n{\n"+
		"mileage_target : mileage.m1\n{\n\teditor_name: \"M One\"\n\tdefault_name: \"One\"\n\tnames: 0\n\tdistance_offset: 0\n\tposition: (&c7a5de1b, &42d4ee00, &45d23d50)\n\tsearch_radius: -1\n}\n"+
		"mileage_target : mileage.m2\n{\n\teditor_name: \"M Two\"\n\tdefault_name: \"Two\"\n\tnames[]: \"Two North\"\n\tdistance_offset: 2\n\tnode_uid: 0x24a4ef1c35480000\n\tposition: (&7f7fffff, &7f7fffff, &7f7fffff)\n\tsearch_radius: 100\n}\n"+
		"mileage_target : mileage.m3\n{\n\teditor_name: \"M Three\"\n\tdefault_name: \"Three\"\n\tdistance_offset: 0\n}\n"+
		"mileage_target : mileage.m4\n{\n\teditor_name: \"M Four\"\n\tdefault_name: \"Four\"\n\tdistance_offset: 0\n\tnode_uid: 1234\n}\n"+
		"}\n")

	// ---- photo album viewpoints (DEF-030 viewpoints) -----------------------
	f.dir("def/photo_album", []string{"cities.sui", "photo_album.sii", "landmarks.sui", "readme.txt"}, nil)
	f.file("def/photo_album/readme.txt", "not a photo album unit")
	f.file("def/photo_album/cities.sui", "photo_album_item : album.cities.austin\n{\n\tname: \"@@austin@@\"\n\tobjects_uid[]: 0x57AFB0841BAC0000\n}\n"+
		"photo_album_item : album.cities.beta\n{\n\tname: \"@@beta@@\"\n\tobjects_uid[]: 0x57AFB0841BAC0001\n}\n")
	f.file("def/photo_album/landmarks.sui", "photo_album_item : album.landmarks.land\n{\n\tname: \"@@landmark_land@@\"\n\tobjects_uid[]: 0x57AFB0841BAC0002\n}\n")
	f.file("def/photo_album/photo_album.sii", "SiiNunit\n{\n@include \"cities.sui\"\n@include \"landmarks.sui\"\nphoto_album_sheet : .sheet.screenshots\n{\n\tname: \"@@sheet@@\"\n}\n}\n")
	return f
}
