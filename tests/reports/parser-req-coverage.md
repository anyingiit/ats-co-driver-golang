# parser REQ coverage matrix (P3-WP4 recovery)

- REQ: 273/273 REQ-PARSER mapped to `TestParser<SECTION>_<NNN>` (plus 1 auxiliary `TestParserBinaryPrimitives`).
- Files: 18 test files under `tests/go/parser/`.
- Red baseline: `tests/reports/red-baseline-parser.txt` (274 top-level FAIL, 0 PASS/SKIP; 530 subtest FAIL).
- Golden refs: PG-01..PG-16 point at sealed `assets/golden` (see `tests/testutil/parser.go`).

| # | REQ | Test file | Go test | TBD/IF | Golden |
|---|---|---|---|---|---|
| 1 | REQ-PARSER-CLI-001 | cli_contract_test.go | TestParserCLI_001 | TBD-IF-CLI-001 | PG-15 |
| 2 | REQ-PARSER-CLI-002 | cli_contract_test.go | TestParserCLI_002 | TBD-IF-CLI-002 | PG-15 |
| 3 | REQ-PARSER-CLI-003 | cli_contract_test.go | TestParserCLI_003 | TBD-IF-CLI-003 | PG-15 |
| 4 | REQ-PARSER-CLI-004 | cli_contract_test.go | TestParserCLI_004 | TBD-IF-CLI-004 | PG-15 |
| 5 | REQ-PARSER-CLI-005 | cli_contract_test.go | TestParserCLI_005 | TBD-IF-CLI-005 | PG-15 |
| 6 | REQ-PARSER-CLI-006 | cli_contract_test.go | TestParserCLI_006 | TBD-IF-CLI-006 | PG-15 |
| 7 | REQ-PARSER-CLI-007 | cli_contract_test.go | TestParserCLI_007 | TBD-IF-CLI-007 | PG-15 |
| 8 | REQ-PARSER-CLI-008 | cli_contract_test.go | TestParserCLI_008 | TBD-IF-CLI-008 | PG-15 |
| 9 | REQ-PARSER-CLI-009 | cli_contract_test.go | TestParserCLI_009 | TBD-IF-CLI-009 | PG-15 |
| 10 | REQ-PARSER-CLI-010 | cli_contract_test.go | TestParserCLI_010 | TBD-IF-CLI-010 | PG-15 |
| 11 | REQ-PARSER-CLI-011 | cli_contract_test.go | TestParserCLI_011 | TBD-IF-CLI-011 | PG-15 |
| 12 | REQ-PARSER-CLI-012 | cli_contract_test.go | TestParserCLI_012 | TBD-IF-CLI-012 | PG-15 |
| 13 | REQ-PARSER-CLI-013 | cli_contract_test.go | TestParserCLI_013 | TBD-IF-CLI-013 | PG-15 |
| 14 | REQ-PARSER-CLI-014 | cli_contract_test.go | TestParserCLI_014 | TBD-IF-CLI-014 | PG-15 |
| 15 | REQ-PARSER-CLI-015 | cli_contract_test.go | TestParserCLI_015 | TBD-IF-CLI-015 | PG-15 |
| 16 | REQ-PARSER-SCS-001 | scs_archive_test.go | TestParserSCS_001 | TBD-IF-SCS-001 | PG-01, PG-02, PG-03 |
| 17 | REQ-PARSER-SCS-002 | scs_archive_test.go | TestParserSCS_002 | TBD-IF-SCS-002 | PG-01, PG-02, PG-03 |
| 18 | REQ-PARSER-SCS-003 | scs_archive_test.go | TestParserSCS_003 | TBD-IF-SCS-003 | PG-01, PG-02, PG-03 |
| 19 | REQ-PARSER-SCS-004 | scs_archive_test.go | TestParserSCS_004 | TBD-IF-SCS-004 | PG-01, PG-02, PG-03 |
| 20 | REQ-PARSER-SCS-005 | scs_archive_test.go | TestParserSCS_005 | TBD-IF-SCS-005 | PG-01, PG-02, PG-03 |
| 21 | REQ-PARSER-SCS-006 | scs_archive_test.go | TestParserSCS_006 | TBD-IF-SCS-006 | PG-01, PG-02, PG-03 |
| 22 | REQ-PARSER-SCS-007 | scs_archive_test.go | TestParserSCS_007 | TBD-IF-SCS-007 | PG-01, PG-02, PG-03 |
| 23 | REQ-PARSER-SCS-008 | scs_archive_test.go | TestParserSCS_008 | TBD-IF-SCS-008 | PG-01, PG-02, PG-03 |
| 24 | REQ-PARSER-SCS-009 | scs_archive_test.go | TestParserSCS_009 | TBD-IF-SCS-009 | PG-01, PG-02, PG-03 |
| 25 | REQ-PARSER-SCS-010 | scs_archive_test.go | TestParserSCS_010 | TBD-IF-SCS-010 | PG-01, PG-02, PG-03 |
| 26 | REQ-PARSER-SCS-011 | scs_archive_test.go | TestParserSCS_011 | TBD-IF-SCS-011 | PG-01, PG-02, PG-03 |
| 27 | REQ-PARSER-SCS-012 | scs_archive_test.go | TestParserSCS_012 | TBD-IF-SCS-012 | PG-01, PG-02, PG-03 |
| 28 | REQ-PARSER-SCS-013 | scs_archive_test.go | TestParserSCS_013 | TBD-IF-SCS-013 | PG-01, PG-02, PG-03 |
| 29 | REQ-PARSER-SCS-014 | scs_archive_test.go | TestParserSCS_014 | TBD-IF-SCS-014 | PG-01, PG-02, PG-03 |
| 30 | REQ-PARSER-SCS-015 | scs_archive_test.go | TestParserSCS_015 | TBD-IF-SCS-015 | PG-01, PG-02, PG-03 |
| 31 | REQ-PARSER-SCS-016 | scs_archive_test.go | TestParserSCS_016 | TBD-IF-SCS-016 | PG-01, PG-02, PG-03 |
| 32 | REQ-PARSER-SCS-017 | scs_archive_test.go | TestParserSCS_017 | TBD-IF-SCS-017 | PG-01, PG-02, PG-03 |
| 33 | REQ-PARSER-SCS-018 | scs_archive_test.go | TestParserSCS_018 | TBD-IF-SCS-018 | PG-01, PG-02, PG-03 |
| 34 | REQ-PARSER-SCS-019 | scs_archive_test.go | TestParserSCS_019 | TBD-IF-SCS-019 | PG-01, PG-02, PG-03 |
| 35 | REQ-PARSER-SCS-020 | scs_archive_test.go | TestParserSCS_020 | TBD-IF-SCS-020 | PG-01, PG-02, PG-03 |
| 36 | REQ-PARSER-SCS-021 | scs_archive_test.go | TestParserSCS_021 | TBD-IF-SCS-021 | PG-01, PG-02, PG-03 |
| 37 | REQ-PARSER-SCS-022 | scs_archive_test.go | TestParserSCS_022 | TBD-IF-SCS-022 | PG-01, PG-02, PG-03 |
| 38 | REQ-PARSER-SCS-023 | scs_archive_test.go | TestParserSCS_023 | TBD-IF-SCS-023 | PG-01, PG-02, PG-03 |
| 39 | REQ-PARSER-SCS-024 | scs_archive_test.go | TestParserSCS_024 | TBD-IF-SCS-024 | PG-01, PG-02, PG-03 |
| 40 | REQ-PARSER-SCS-025 | scs_archive_test.go | TestParserSCS_025 | TBD-IF-SCS-025 | PG-01, PG-02, PG-03 |
| 41 | REQ-PARSER-SCS-026 | scs_archive_test.go | TestParserSCS_026 | TBD-IF-SCS-026 | PG-01, PG-02, PG-03 |
| 42 | REQ-PARSER-SII-001 | sii_parser_test.go | TestParserSII_001 | TBD-IF-SII-001 | PG-04, PG-05 |
| 43 | REQ-PARSER-SII-002 | sii_parser_test.go | TestParserSII_002 | TBD-IF-SII-002 | PG-04, PG-05 |
| 44 | REQ-PARSER-SII-003 | sii_parser_test.go | TestParserSII_003 | TBD-IF-SII-003 | PG-04, PG-05 |
| 45 | REQ-PARSER-SII-004 | sii_parser_test.go | TestParserSII_004 | TBD-IF-SII-004 | PG-04, PG-05 |
| 46 | REQ-PARSER-SII-005 | sii_parser_test.go | TestParserSII_005 | TBD-IF-SII-005 | PG-04, PG-05 |
| 47 | REQ-PARSER-SII-006 | sii_parser_test.go | TestParserSII_006 | TBD-IF-SII-006 | PG-04, PG-05 |
| 48 | REQ-PARSER-SII-007 | sii_parser_test.go | TestParserSII_007 | TBD-IF-SII-007 | PG-04, PG-05 |
| 49 | REQ-PARSER-SII-008 | sii_parser_test.go | TestParserSII_008 | TBD-IF-SII-008 | PG-04, PG-05 |
| 50 | REQ-PARSER-SII-009 | sii_parser_test.go | TestParserSII_009 | TBD-IF-SII-009 | PG-04, PG-05 |
| 51 | REQ-PARSER-SII-010 | sii_parser_test.go | TestParserSII_010 | TBD-IF-SII-010 | PG-04, PG-05 |
| 52 | REQ-PARSER-SII-011 | sii_parser_test.go | TestParserSII_011 | TBD-IF-SII-011 | PG-04, PG-05 |
| 53 | REQ-PARSER-SII-012 | sii_parser_test.go | TestParserSII_012 | TBD-IF-SII-012 | PG-04, PG-05 |
| 54 | REQ-PARSER-SII-013 | sii_parser_test.go | TestParserSII_013 | TBD-IF-SII-013 | PG-04, PG-05 |
| 55 | REQ-PARSER-SII-014 | sii_parser_test.go | TestParserSII_014 | TBD-IF-SII-014 | PG-04, PG-05 |
| 56 | REQ-PARSER-JSON-001 | sii_json_test.go | TestParserJSON_001 | TBD-IF-JSON-001 | PG-04, PG-06 |
| 57 | REQ-PARSER-JSON-002 | sii_json_test.go | TestParserJSON_002 | TBD-IF-JSON-002 | PG-04, PG-06 |
| 58 | REQ-PARSER-JSON-003 | sii_json_test.go | TestParserJSON_003 | TBD-IF-JSON-003 | PG-04, PG-06 |
| 59 | REQ-PARSER-JSON-004 | sii_json_test.go | TestParserJSON_004 | TBD-IF-JSON-004 | PG-04, PG-06 |
| 60 | REQ-PARSER-JSON-005 | sii_json_test.go | TestParserJSON_005 | TBD-IF-JSON-005 | PG-04, PG-06 |
| 61 | REQ-PARSER-JSON-006 | sii_json_test.go | TestParserJSON_006 | TBD-IF-JSON-006 | PG-04, PG-06 |
| 62 | REQ-PARSER-JSON-007 | sii_json_test.go | TestParserJSON_007 | TBD-IF-JSON-007 | PG-04, PG-06 |
| 63 | REQ-PARSER-JSON-008 | sii_json_test.go | TestParserJSON_008 | TBD-IF-JSON-008 | PG-04, PG-06 |
| 64 | REQ-PARSER-JSON-009 | sii_json_test.go | TestParserJSON_009 | TBD-IF-JSON-009 | PG-04, PG-06 |
| 65 | REQ-PARSER-JSON-010 | sii_json_test.go | TestParserJSON_010 | TBD-IF-JSON-010 | PG-04, PG-06 |
| 66 | REQ-PARSER-JSON-011 | sii_json_test.go | TestParserJSON_011 | TBD-IF-JSON-011 | PG-04, PG-06 |
| 67 | REQ-PARSER-JSON-012 | sii_json_test.go | TestParserJSON_012 | TBD-IF-JSON-012 | PG-04, PG-06 |
| 68 | REQ-PARSER-SCH-001 | sii_schema_test.go | TestParserSCH_001 | TBD-IF-SCH-001 | PG-06, PG-07 |
| 69 | REQ-PARSER-SCH-002 | sii_schema_test.go | TestParserSCH_002 | TBD-IF-SCH-002 | PG-06, PG-07 |
| 70 | REQ-PARSER-SCH-003 | sii_schema_test.go | TestParserSCH_003 | TBD-IF-SCH-003 | PG-06, PG-07 |
| 71 | REQ-PARSER-SCH-004 | sii_schema_test.go | TestParserSCH_004 | TBD-IF-SCH-004 | PG-06, PG-07 |
| 72 | REQ-PARSER-SCH-005 | sii_schema_test.go | TestParserSCH_005 | TBD-IF-SCH-005 | PG-06, PG-07 |
| 73 | REQ-PARSER-SCH-006 | sii_schema_test.go | TestParserSCH_006 | TBD-IF-SCH-006 | PG-06, PG-07 |
| 74 | REQ-PARSER-SCH-007 | sii_schema_test.go | TestParserSCH_007 | TBD-IF-SCH-007 | PG-06, PG-07 |
| 75 | REQ-PARSER-SCH-008 | sii_schema_test.go | TestParserSCH_008 | TBD-IF-SCH-008 | PG-06, PG-07 |
| 76 | REQ-PARSER-SCH-009 | sii_schema_test.go | TestParserSCH_009 | TBD-IF-SCH-009 | PG-06, PG-07 |
| 77 | REQ-PARSER-SCH-010 | sii_schema_test.go | TestParserSCH_010 | TBD-IF-SCH-010 | PG-06, PG-07 |
| 78 | REQ-PARSER-SCH-011 | sii_schema_test.go | TestParserSCH_011 | TBD-IF-SCH-011 | PG-06, PG-07 |
| 79 | REQ-PARSER-SCH-012 | sii_schema_test.go | TestParserSCH_012 | TBD-IF-SCH-012 | PG-06, PG-07 |
| 80 | REQ-PARSER-SCH-013 | sii_schema_test.go | TestParserSCH_013 | TBD-IF-SCH-013 | PG-06, PG-07 |
| 81 | REQ-PARSER-SCH-014 | sii_schema_test.go | TestParserSCH_014 | TBD-IF-SCH-014 | PG-06, PG-07 |
| 82 | REQ-PARSER-SCH-015 | sii_schema_test.go | TestParserSCH_015 | TBD-IF-SCH-015 | PG-06, PG-07 |
| 83 | REQ-PARSER-SCH-016 | sii_schema_test.go | TestParserSCH_016 | TBD-IF-SCH-016 | PG-06, PG-07 |
| 84 | REQ-PARSER-SCH-017 | sii_schema_test.go | TestParserSCH_017 | TBD-IF-SCH-017 | PG-06, PG-07 |
| 85 | REQ-PARSER-SCH-018 | sii_schema_test.go | TestParserSCH_018 | TBD-IF-SCH-018 | PG-06, PG-07 |
| 86 | REQ-PARSER-SCH-019 | sii_schema_test.go | TestParserSCH_019 | TBD-IF-SCH-019 | PG-06, PG-07 |
| 87 | REQ-PARSER-SCH-020 | sii_schema_test.go | TestParserSCH_020 | TBD-IF-SCH-020 | PG-06, PG-07 |
| 88 | REQ-PARSER-SCH-021 | sii_schema_test.go | TestParserSCH_021 | TBD-IF-SCH-021 | PG-06, PG-07 |
| 89 | REQ-PARSER-BIN-001 | model_pmg_test.go | TestParserBIN_001 | TBD-IF-BIN-001 | PG-08 |
| 90 | REQ-PARSER-BIN-002 | model_pmg_test.go | TestParserBIN_002 | TBD-IF-BIN-002 | PG-08 |
| 91 | REQ-PARSER-BIN-003 | prefab_ppd_test.go | TestParserBIN_003 | TBD-IF-BIN-003 | PG-09 |
| 92 | REQ-PARSER-BIN-004 | prefab_ppd_test.go | TestParserBIN_004 | TBD-IF-BIN-004 | PG-09 |
| 93 | REQ-PARSER-BIN-005 | prefab_ppd_test.go | TestParserBIN_005 | TBD-IF-BIN-005 | PG-09 |
| 94 | REQ-PARSER-BIN-006 | prefab_ppd_test.go | TestParserBIN_006 | TBD-IF-BIN-006 | PG-09 |
| 95 | REQ-PARSER-BIN-007 | prefab_ppd_test.go | TestParserBIN_007 | TBD-IF-BIN-007 | PG-09 |
| 96 | REQ-PARSER-BIN-008 | prefab_ppd_test.go | TestParserBIN_008 | TBD-IF-BIN-008 | PG-09 |
| 97 | REQ-PARSER-BIN-009 | prefab_ppd_test.go | TestParserBIN_009 | TBD-IF-BIN-009 | PG-09 |
| 98 | REQ-PARSER-BIN-010 | prefab_ppd_test.go | TestParserBIN_010 | TBD-IF-BIN-010 | PG-09 |
| 99 | REQ-PARSER-BIN-011 | prefab_ppd_test.go | TestParserBIN_011 | TBD-IF-BIN-011 | PG-09 |
| 100 | REQ-PARSER-BIN-012 | prefab_ppd_test.go | TestParserBIN_012 | TBD-IF-BIN-012 | PG-09 |
| 101 | REQ-PARSER-BIN-013 | prefab_ppd_test.go | TestParserBIN_013 | TBD-IF-BIN-013 | PG-09 |
| 102 | REQ-PARSER-BIN-014 | prefab_ppd_test.go | TestParserBIN_014 | TBD-IF-BIN-014 | PG-09 |
| 103 | REQ-PARSER-BIN-015 | prefab_ppd_test.go | TestParserBIN_015 | TBD-IF-BIN-015 | PG-09 |
| 104 | REQ-PARSER-BIN-016 | prefab_ppd_test.go | TestParserBIN_016 | TBD-IF-BIN-016 | PG-09 |
| 105 | REQ-PARSER-BIN-017 | dds_test.go | TestParserBIN_017 | TBD-IF-BIN-017 | PG-10 |
| 106 | REQ-PARSER-BIN-018 | dds_test.go | TestParserBIN_018 | TBD-IF-BIN-018 | PG-10 |
| 107 | REQ-PARSER-BIN-019 | dds_test.go | TestParserBIN_019 | TBD-IF-BIN-019 | PG-10 |
| 108 | REQ-PARSER-BIN-020 | dds_test.go | TestParserBIN_020 | TBD-IF-BIN-020 | PG-10 |
| 109 | REQ-PARSER-BIN-021 | dds_test.go | TestParserBIN_021 | TBD-IF-BIN-021 | PG-10 |
| 110 | REQ-PARSER-BIN-022 | icons_test.go | TestParserBIN_022 | TBD-IF-BIN-022 | PG-11 |
| 111 | REQ-PARSER-BIN-023 | icons_test.go | TestParserBIN_023 | TBD-IF-BIN-023 | PG-11 |
| 112 | REQ-PARSER-BIN-024 | icons_test.go | TestParserBIN_024 | TBD-IF-BIN-024 | PG-11 |
| 113 | REQ-PARSER-BIN-025 | icons_test.go | TestParserBIN_025 | TBD-IF-BIN-025 | PG-11 |
| 114 | REQ-PARSER-DEF-001 | def_parser_test.go | TestParserDEF_001 | TBD-IF-DEF-001 | PG-12 |
| 115 | REQ-PARSER-DEF-002 | def_parser_test.go | TestParserDEF_002 | TBD-IF-DEF-002 | PG-12 |
| 116 | REQ-PARSER-DEF-003 | def_parser_test.go | TestParserDEF_003 | TBD-IF-DEF-003 | PG-12 |
| 117 | REQ-PARSER-DEF-004 | def_parser_test.go | TestParserDEF_004 | TBD-IF-DEF-004 | PG-12 |
| 118 | REQ-PARSER-DEF-005 | def_parser_test.go | TestParserDEF_005 | TBD-IF-DEF-005 | PG-12 |
| 119 | REQ-PARSER-DEF-006 | def_parser_test.go | TestParserDEF_006 | TBD-IF-DEF-006 | PG-12 |
| 120 | REQ-PARSER-DEF-007 | def_parser_test.go | TestParserDEF_007 | TBD-IF-DEF-007 | PG-12 |
| 121 | REQ-PARSER-DEF-008 | def_parser_test.go | TestParserDEF_008 | TBD-IF-DEF-008 | PG-12 |
| 122 | REQ-PARSER-DEF-009 | def_parser_test.go | TestParserDEF_009 | TBD-IF-DEF-009 | PG-12 |
| 123 | REQ-PARSER-DEF-010 | def_parser_test.go | TestParserDEF_010 | TBD-IF-DEF-010 | PG-12 |
| 124 | REQ-PARSER-DEF-011 | def_parser_test.go | TestParserDEF_011 | TBD-IF-DEF-011 | PG-12 |
| 125 | REQ-PARSER-DEF-012 | def_parser_test.go | TestParserDEF_012 | TBD-IF-DEF-012 | PG-12 |
| 126 | REQ-PARSER-DEF-013 | def_parser_test.go | TestParserDEF_013 | TBD-IF-DEF-013 | PG-12 |
| 127 | REQ-PARSER-DEF-014 | def_parser_test.go | TestParserDEF_014 | TBD-IF-DEF-014 | PG-12 |
| 128 | REQ-PARSER-DEF-015 | def_parser_test.go | TestParserDEF_015 | TBD-IF-DEF-015 | PG-12 |
| 129 | REQ-PARSER-DEF-016 | def_parser_test.go | TestParserDEF_016 | TBD-IF-DEF-016 | PG-12 |
| 130 | REQ-PARSER-DEF-017 | def_parser_test.go | TestParserDEF_017 | TBD-IF-DEF-017 | PG-12 |
| 131 | REQ-PARSER-DEF-018 | def_parser_test.go | TestParserDEF_018 | TBD-IF-DEF-018 | PG-12 |
| 132 | REQ-PARSER-DEF-019 | def_parser_test.go | TestParserDEF_019 | TBD-IF-DEF-019 | PG-12 |
| 133 | REQ-PARSER-DEF-020 | def_parser_test.go | TestParserDEF_020 | TBD-IF-DEF-020 | PG-12 |
| 134 | REQ-PARSER-DEF-021 | def_parser_test.go | TestParserDEF_021 | TBD-IF-DEF-021 | PG-12 |
| 135 | REQ-PARSER-DEF-022 | def_parser_test.go | TestParserDEF_022 | TBD-IF-DEF-022 | PG-12 |
| 136 | REQ-PARSER-DEF-023 | def_parser_test.go | TestParserDEF_023 | TBD-IF-DEF-023 | PG-12 |
| 137 | REQ-PARSER-DEF-024 | def_parser_test.go | TestParserDEF_024 | TBD-IF-DEF-024 | PG-12 |
| 138 | REQ-PARSER-DEF-025 | def_parser_test.go | TestParserDEF_025 | TBD-IF-DEF-025 | PG-12 |
| 139 | REQ-PARSER-DEF-026 | def_parser_test.go | TestParserDEF_026 | TBD-IF-DEF-026 | PG-12 |
| 140 | REQ-PARSER-DEF-027 | def_parser_test.go | TestParserDEF_027 | TBD-IF-DEF-027 | PG-12 |
| 141 | REQ-PARSER-DEF-028 | def_parser_test.go | TestParserDEF_028 | TBD-IF-DEF-028 | PG-12 |
| 142 | REQ-PARSER-DEF-029 | def_parser_test.go | TestParserDEF_029 | TBD-IF-DEF-029 | PG-12 |
| 143 | REQ-PARSER-DEF-030 | def_parser_test.go | TestParserDEF_030 | TBD-IF-DEF-030 | PG-12 |
| 144 | REQ-PARSER-DEF-031 | def_parser_test.go | TestParserDEF_031 | TBD-IF-DEF-031 | PG-12 |
| 145 | REQ-PARSER-DEF-032 | def_parser_test.go | TestParserDEF_032 | TBD-IF-DEF-032 | PG-12 |
| 146 | REQ-PARSER-SEC-001 | sector_parser_test.go | TestParserSEC_001 | TBD-IF-SEC-001 | PG-13 |
| 147 | REQ-PARSER-SEC-002 | sector_parser_test.go | TestParserSEC_002 | TBD-IF-SEC-002 | PG-13 |
| 148 | REQ-PARSER-SEC-003 | sector_parser_test.go | TestParserSEC_003 | TBD-IF-SEC-003 | PG-13 |
| 149 | REQ-PARSER-SEC-004 | sector_parser_test.go | TestParserSEC_004 | TBD-IF-SEC-004 | PG-13 |
| 150 | REQ-PARSER-SEC-005 | sector_parser_test.go | TestParserSEC_005 | TBD-IF-SEC-005 | PG-13 |
| 151 | REQ-PARSER-SEC-006 | sector_parser_test.go | TestParserSEC_006 | TBD-IF-SEC-006 | PG-13 |
| 152 | REQ-PARSER-SEC-007 | sector_parser_test.go | TestParserSEC_007 | TBD-IF-SEC-007 | PG-13 |
| 153 | REQ-PARSER-SEC-008 | sector_parser_test.go | TestParserSEC_008 | TBD-IF-SEC-008 | PG-13 |
| 154 | REQ-PARSER-SEC-009 | sector_parser_test.go | TestParserSEC_009 | TBD-IF-SEC-009 | PG-13 |
| 155 | REQ-PARSER-SEC-010 | sector_parser_test.go | TestParserSEC_010 | TBD-IF-SEC-010 | PG-13 |
| 156 | REQ-PARSER-SEC-011 | sector_parser_test.go | TestParserSEC_011 | TBD-IF-SEC-011 | PG-13 |
| 157 | REQ-PARSER-SEC-012 | sector_parser_test.go | TestParserSEC_012 | TBD-IF-SEC-012 | PG-13 |
| 158 | REQ-PARSER-SEC-013 | sector_parser_test.go | TestParserSEC_013 | TBD-IF-SEC-013 | PG-13 |
| 159 | REQ-PARSER-SEC-014 | sector_parser_test.go | TestParserSEC_014 | TBD-IF-SEC-014 | PG-13 |
| 160 | REQ-PARSER-SEC-015 | sector_parser_test.go | TestParserSEC_015 | TBD-IF-SEC-015 | PG-13 |
| 161 | REQ-PARSER-SEC-016 | sector_parser_test.go | TestParserSEC_016 | TBD-IF-SEC-016 | PG-13 |
| 162 | REQ-PARSER-SEC-017 | sector_parser_test.go | TestParserSEC_017 | TBD-IF-SEC-017 | PG-13 |
| 163 | REQ-PARSER-SEC-018 | sector_parser_test.go | TestParserSEC_018 | TBD-IF-SEC-018 | PG-13 |
| 164 | REQ-PARSER-SEC-019 | sector_parser_test.go | TestParserSEC_019 | TBD-IF-SEC-019 | PG-13 |
| 165 | REQ-PARSER-SEC-020 | sector_parser_test.go | TestParserSEC_020 | TBD-IF-SEC-020 | PG-13 |
| 166 | REQ-PARSER-SEC-021 | sector_parser_test.go | TestParserSEC_021 | TBD-IF-SEC-021 | PG-13 |
| 167 | REQ-PARSER-SEC-022 | sector_parser_test.go | TestParserSEC_022 | TBD-IF-SEC-022 | PG-13 |
| 168 | REQ-PARSER-SEC-023 | sector_parser_test.go | TestParserSEC_023 | TBD-IF-SEC-023 | PG-13 |
| 169 | REQ-PARSER-SEC-024 | sector_parser_test.go | TestParserSEC_024 | TBD-IF-SEC-024 | PG-13 |
| 170 | REQ-PARSER-SEC-025 | sector_parser_test.go | TestParserSEC_025 | TBD-IF-SEC-025 | PG-13 |
| 171 | REQ-PARSER-SEC-026 | sector_parser_test.go | TestParserSEC_026 | TBD-IF-SEC-026 | PG-13 |
| 172 | REQ-PARSER-SEC-027 | sector_parser_test.go | TestParserSEC_027 | TBD-IF-SEC-027 | PG-13 |
| 173 | REQ-PARSER-ASM-001 | map_files_parser_test.go | TestParserASM_001 | TBD-IF-ASM-001 | PG-14, PG-15 |
| 174 | REQ-PARSER-ASM-002 | map_files_parser_test.go | TestParserASM_002 | TBD-IF-ASM-002 | PG-14, PG-15 |
| 175 | REQ-PARSER-ASM-003 | map_files_parser_test.go | TestParserASM_003 | TBD-IF-ASM-003 | PG-14, PG-15 |
| 176 | REQ-PARSER-ASM-004 | map_files_parser_test.go | TestParserASM_004 | TBD-IF-ASM-004 | PG-14, PG-15 |
| 177 | REQ-PARSER-ASM-005 | map_files_parser_test.go | TestParserASM_005 | TBD-IF-ASM-005 | PG-14, PG-15 |
| 178 | REQ-PARSER-ASM-006 | map_files_parser_test.go | TestParserASM_006 | TBD-IF-ASM-006 | PG-14, PG-15 |
| 179 | REQ-PARSER-ASM-007 | map_files_parser_test.go | TestParserASM_007 | TBD-IF-ASM-007 | PG-14, PG-15 |
| 180 | REQ-PARSER-ASM-008 | map_files_parser_test.go | TestParserASM_008 | TBD-IF-ASM-008 | PG-14, PG-15 |
| 181 | REQ-PARSER-ASM-009 | map_files_parser_test.go | TestParserASM_009 | TBD-IF-ASM-009 | PG-14, PG-15 |
| 182 | REQ-PARSER-ASM-010 | map_files_parser_test.go | TestParserASM_010 | TBD-IF-ASM-010 | PG-14, PG-15 |
| 183 | REQ-PARSER-ASM-011 | map_files_parser_test.go | TestParserASM_011 | TBD-IF-ASM-011 | PG-14, PG-15 |
| 184 | REQ-PARSER-ASM-012 | map_files_parser_test.go | TestParserASM_012 | TBD-IF-ASM-012 | PG-14, PG-15 |
| 185 | REQ-PARSER-ASM-013 | map_files_parser_test.go | TestParserASM_013 | TBD-IF-ASM-013 | PG-14, PG-15 |
| 186 | REQ-PARSER-ASM-014 | map_files_parser_test.go | TestParserASM_014 | TBD-IF-ASM-014 | PG-14, PG-15 |
| 187 | REQ-PARSER-ASM-015 | map_files_parser_test.go | TestParserASM_015 | TBD-IF-ASM-015 | PG-14, PG-15 |
| 188 | REQ-PARSER-ASM-016 | map_files_parser_test.go | TestParserASM_016 | TBD-IF-ASM-016 | PG-14, PG-15 |
| 189 | REQ-PARSER-ASM-017 | map_files_parser_test.go | TestParserASM_017 | TBD-IF-ASM-017 | PG-14, PG-15 |
| 190 | REQ-PARSER-ASM-018 | map_files_parser_test.go | TestParserASM_018 | TBD-IF-ASM-018 | PG-14, PG-15 |
| 191 | REQ-PARSER-ASM-019 | map_files_parser_test.go | TestParserASM_019 | TBD-IF-ASM-019 | PG-14, PG-15 |
| 192 | REQ-PARSER-ASM-020 | map_files_parser_test.go | TestParserASM_020 | TBD-IF-ASM-020 | PG-14, PG-15 |
| 193 | REQ-PARSER-ASM-021 | map_files_parser_test.go | TestParserASM_021 | TBD-IF-ASM-021 | PG-14, PG-15 |
| 194 | REQ-PARSER-ASM-022 | map_files_parser_test.go | TestParserASM_022 | TBD-IF-ASM-022 | PG-14, PG-15 |
| 195 | REQ-PARSER-ASM-023 | map_files_parser_test.go | TestParserASM_023 | TBD-IF-ASM-023 | PG-14, PG-15 |
| 196 | REQ-PARSER-ASM-024 | map_files_parser_test.go | TestParserASM_024 | TBD-IF-ASM-024 | PG-14, PG-15 |
| 197 | REQ-PARSER-ASM-025 | map_files_parser_test.go | TestParserASM_025 | TBD-IF-ASM-025 | PG-14, PG-15 |
| 198 | REQ-PARSER-OUT-001 | output_contract_test.go | TestParserOUT_001 | TBD-IF-OUT-001 | PG-15 |
| 199 | REQ-PARSER-OUT-002 | output_contract_test.go | TestParserOUT_002 | TBD-IF-OUT-002 | PG-15 |
| 200 | REQ-PARSER-OUT-003 | output_contract_test.go | TestParserOUT_003 | TBD-IF-OUT-003 | PG-15 |
| 201 | REQ-PARSER-OUT-004 | output_contract_test.go | TestParserOUT_004 | TBD-IF-OUT-004 | PG-15 |
| 202 | REQ-PARSER-OUT-005 | output_contract_test.go | TestParserOUT_005 | TBD-IF-OUT-005 | PG-15 |
| 203 | REQ-PARSER-OUT-006 | output_contract_test.go | TestParserOUT_006 | TBD-IF-OUT-006 | PG-15 |
| 204 | REQ-PARSER-OUT-007 | output_contract_test.go | TestParserOUT_007 | TBD-IF-OUT-007 | PG-15 |
| 205 | REQ-PARSER-OUT-008 | output_contract_test.go | TestParserOUT_008 | TBD-IF-OUT-008 | PG-15 |
| 206 | REQ-PARSER-OUT-009 | output_contract_test.go | TestParserOUT_009 | TBD-IF-OUT-009 | PG-15 |
| 207 | REQ-PARSER-OUT-010 | output_contract_test.go | TestParserOUT_010 | TBD-IF-OUT-010 | PG-15 |
| 208 | REQ-PARSER-OUT-011 | output_contract_test.go | TestParserOUT_011 | TBD-IF-OUT-011 | PG-15 |
| 209 | REQ-PARSER-OUT-012 | output_contract_test.go | TestParserOUT_012 | TBD-IF-OUT-012 | PG-15 |
| 210 | REQ-PARSER-OUT-013 | output_contract_test.go | TestParserOUT_013 | TBD-IF-OUT-013 | PG-15 |
| 211 | REQ-PARSER-OUT-014 | output_contract_test.go | TestParserOUT_014 | TBD-IF-OUT-014 | PG-15 |
| 212 | REQ-PARSER-OUT-015 | output_contract_test.go | TestParserOUT_015 | TBD-IF-OUT-015 | PG-15 |
| 213 | REQ-PARSER-OUT-016 | output_contract_test.go | TestParserOUT_016 | TBD-IF-OUT-016 | PG-15 |
| 214 | REQ-PARSER-OUT-017 | output_contract_test.go | TestParserOUT_017 | TBD-IF-OUT-017 | PG-15 |
| 215 | REQ-PARSER-OUT-018 | output_contract_test.go | TestParserOUT_018 | TBD-IF-OUT-018 | PG-15 |
| 216 | REQ-PARSER-OUT-019 | output_contract_test.go | TestParserOUT_019 | TBD-IF-OUT-019 | PG-15 |
| 217 | REQ-PARSER-OUT-020 | output_contract_test.go | TestParserOUT_020 | TBD-IF-OUT-020 | PG-15 |
| 218 | REQ-PARSER-OUT-021 | output_contract_test.go | TestParserOUT_021 | TBD-IF-OUT-021 | PG-15 |
| 219 | REQ-PARSER-OUT-022 | output_contract_test.go | TestParserOUT_022 | TBD-IF-OUT-022 | PG-15 |
| 220 | REQ-PARSER-OUT-023 | output_contract_test.go | TestParserOUT_023 | TBD-IF-OUT-023 | PG-15 |
| 221 | REQ-PARSER-OUT-024 | output_contract_test.go | TestParserOUT_024 | TBD-IF-OUT-024 | PG-15 |
| 222 | REQ-PARSER-OUT-025 | output_contract_test.go | TestParserOUT_025 | TBD-IF-OUT-025 | PG-15 |
| 223 | REQ-PARSER-OUT-026 | output_contract_test.go | TestParserOUT_026 | TBD-IF-OUT-026 | PG-15 |
| 224 | REQ-PARSER-OUT-027 | output_contract_test.go | TestParserOUT_027 | TBD-IF-OUT-027 | PG-15 |
| 225 | REQ-PARSER-ADDON-001 | addon_ports_test.go | TestParserADDON_001 | TBD-IF-ADDON-001 | PG-02, PG-03 |
| 226 | REQ-PARSER-ADDON-002 | addon_ports_test.go | TestParserADDON_002 | TBD-IF-ADDON-002 | PG-02, PG-03 |
| 227 | REQ-PARSER-ADDON-003 | addon_ports_test.go | TestParserADDON_003 | TBD-IF-ADDON-003 | PG-02, PG-03 |
| 228 | REQ-PARSER-ADDON-004 | addon_ports_test.go | TestParserADDON_004 | TBD-IF-ADDON-004 | PG-02, PG-03 |
| 229 | REQ-PARSER-ADDON-005 | addon_ports_test.go | TestParserADDON_005 | TBD-IF-ADDON-005 | PG-02, PG-03 |
| 230 | REQ-PARSER-ADDON-006 | addon_ports_test.go | TestParserADDON_006 | TBD-IF-ADDON-006 | PG-02, PG-03 |
| 231 | REQ-PARSER-ERR-001 | errors_test.go | TestParserERR_001 | TBD-IF-ERR-001 | PG-16 |
| 232 | REQ-PARSER-ERR-002 | errors_test.go | TestParserERR_002 | TBD-IF-ERR-002 | PG-16 |
| 233 | REQ-PARSER-ERR-003 | errors_test.go | TestParserERR_003 | TBD-IF-ERR-003 | PG-16 |
| 234 | REQ-PARSER-ERR-004 | errors_test.go | TestParserERR_004 | TBD-IF-ERR-004 | PG-16 |
| 235 | REQ-PARSER-ERR-005 | errors_test.go | TestParserERR_005 | TBD-IF-ERR-005 | PG-16 |
| 236 | REQ-PARSER-ERR-006 | errors_test.go | TestParserERR_006 | TBD-IF-ERR-006 | PG-16 |
| 237 | REQ-PARSER-ERR-007 | errors_test.go | TestParserERR_007 | TBD-IF-ERR-007 | PG-16 |
| 238 | REQ-PARSER-ERR-008 | errors_test.go | TestParserERR_008 | TBD-IF-ERR-008 | PG-16 |
| 239 | REQ-PARSER-ERR-009 | errors_test.go | TestParserERR_009 | TBD-IF-ERR-009 | PG-16 |
| 240 | REQ-PARSER-ERR-010 | errors_test.go | TestParserERR_010 | TBD-IF-ERR-010 | PG-16 |
| 241 | REQ-PARSER-ERR-011 | errors_test.go | TestParserERR_011 | TBD-IF-ERR-011 | PG-16 |
| 242 | REQ-PARSER-ERR-012 | errors_test.go | TestParserERR_012 | TBD-IF-ERR-012 | PG-16 |
| 243 | REQ-PARSER-ERR-013 | errors_test.go | TestParserERR_013 | TBD-IF-ERR-013 | PG-16 |
| 244 | REQ-PARSER-ERR-014 | errors_test.go | TestParserERR_014 | TBD-IF-ERR-014 | PG-16 |
| 245 | REQ-PARSER-ERR-015 | errors_test.go | TestParserERR_015 | TBD-IF-ERR-015 | PG-16 |
| 246 | REQ-PARSER-ERR-016 | errors_test.go | TestParserERR_016 | TBD-IF-ERR-016 | PG-16 |
| 247 | REQ-PARSER-ERR-017 | errors_test.go | TestParserERR_017 | TBD-IF-ERR-017 | PG-16 |
| 248 | REQ-PARSER-ERR-018 | errors_test.go | TestParserERR_018 | TBD-IF-ERR-018 | PG-16 |
| 249 | REQ-PARSER-LOG-001 | logger_progress_test.go | TestParserLOG_001 | TBD-IF-LOG-001 | - |
| 250 | REQ-PARSER-LOG-002 | logger_progress_test.go | TestParserLOG_002 | TBD-IF-LOG-002 | - |
| 251 | REQ-PARSER-LOG-003 | logger_progress_test.go | TestParserLOG_003 | TBD-IF-LOG-003 | - |
| 252 | REQ-PARSER-LOG-004 | logger_progress_test.go | TestParserLOG_004 | TBD-IF-LOG-004 | - |
| 253 | REQ-PARSER-LOG-005 | logger_progress_test.go | TestParserLOG_005 | TBD-IF-LOG-005 | - |
| 254 | REQ-PARSER-LOG-006 | logger_progress_test.go | TestParserLOG_006 | TBD-IF-LOG-006 | - |
| 255 | REQ-PARSER-LOG-007 | logger_progress_test.go | TestParserLOG_007 | TBD-IF-LOG-007 | - |
| 256 | REQ-PARSER-CLEANUP-001 | cleanup_not_carried_test.go | TestParserCLEANUP_001 | TBD-IF-CLEANUP-001 | - |
| 257 | REQ-PARSER-CLEANUP-002 | cleanup_not_carried_test.go | TestParserCLEANUP_002 | TBD-IF-CLEANUP-002 | - |
| 258 | REQ-PARSER-CLEANUP-003 | cleanup_not_carried_test.go | TestParserCLEANUP_003 | TBD-IF-CLEANUP-003 | - |
| 259 | REQ-PARSER-CLEANUP-004 | cleanup_not_carried_test.go | TestParserCLEANUP_004 | TBD-IF-CLEANUP-004 | - |
| 260 | REQ-PARSER-CLEANUP-005 | cleanup_not_carried_test.go | TestParserCLEANUP_005 | TBD-IF-CLEANUP-005 | - |
| 261 | REQ-PARSER-CLEANUP-006 | cleanup_not_carried_test.go | TestParserCLEANUP_006 | TBD-IF-CLEANUP-006 | - |
| 262 | REQ-PARSER-CLEANUP-007 | cleanup_not_carried_test.go | TestParserCLEANUP_007 | TBD-IF-CLEANUP-007 | - |
| 263 | REQ-PARSER-CLEANUP-008 | cleanup_not_carried_test.go | TestParserCLEANUP_008 | TBD-IF-CLEANUP-008 | - |
| 264 | REQ-PARSER-CLEANUP-009 | cleanup_not_carried_test.go | TestParserCLEANUP_009 | TBD-IF-CLEANUP-009 | - |
| 265 | REQ-PARSER-CLEANUP-010 | cleanup_not_carried_test.go | TestParserCLEANUP_010 | TBD-IF-CLEANUP-010 | - |
| 266 | REQ-PARSER-CLEANUP-011 | cleanup_not_carried_test.go | TestParserCLEANUP_011 | TBD-IF-CLEANUP-011 | - |
| 267 | REQ-PARSER-CLEANUP-012 | cleanup_not_carried_test.go | TestParserCLEANUP_012 | TBD-IF-CLEANUP-012 | - |
| 268 | REQ-PARSER-CLEANUP-013 | cleanup_not_carried_test.go | TestParserCLEANUP_013 | TBD-IF-CLEANUP-013 | - |
| 269 | REQ-PARSER-CLEANUP-014 | cleanup_not_carried_test.go | TestParserCLEANUP_014 | TBD-IF-CLEANUP-014 | - |
| 270 | REQ-PARSER-CLEANUP-015 | cleanup_not_carried_test.go | TestParserCLEANUP_015 | TBD-IF-CLEANUP-015 | - |
| 271 | REQ-PARSER-CLEANUP-016 | cleanup_not_carried_test.go | TestParserCLEANUP_016 | TBD-IF-CLEANUP-016 | - |
| 272 | REQ-PARSER-CLEANUP-017 | cleanup_not_carried_test.go | TestParserCLEANUP_017 | TBD-IF-CLEANUP-017 | - |
| 273 | REQ-PARSER-CLEANUP-018 | cleanup_not_carried_test.go | TestParserCLEANUP_018 | TBD-IF-CLEANUP-018 | - |
| 274 | auxiliary (BIN primitives) | binary_parser_test.go | TestParserBinaryPrimitives | TBD-IF-BIN-PRIMITIVES | PG-09, PG-10 |