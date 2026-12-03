// Package parser contains P3 skeleton tests for the parser domain (REQ-PARSER 273).
//
// REQ: REQ-PARSER-BIN-017..REQ-PARSER-BIN-021
// IFACE: docs/05-interfaces/parser.ts, docs/05-interfaces/INTERFACE-MAP-PARSER.md
// TBD: TBD-IF-BIN-017..TBD-IF-BIN-021
// GOLDEN: PG-10
//
// P3 red baseline: every test calls parsertest.RunParserSkeleton, which validates the
// sealed golden registry then fails with P3-RED-UNIMPLEMENTED (P4 replaces bodies).
package parser

import (
	"testing"

	parsertest "ats-co-driver/tests/testutil/parsertest"
)

// REQ: REQ-PARSER-BIN-017
// IFACE: TBD-IF-BIN-017
// TBD: TBD-IF-BIN-017
// GOLDEN: PG-10
func TestParserBIN_017(t *testing.T) {
	parsertest.RunParserSkeleton(t, "REQ-PARSER-BIN-017", "TBD-IF-BIN-017", []string{"PG-10"}, []string{"valid_bytes", "truncated_or_invalid_bytes"})
}

// REQ: REQ-PARSER-BIN-018
// IFACE: TBD-IF-BIN-018
// TBD: TBD-IF-BIN-018
// GOLDEN: PG-10
func TestParserBIN_018(t *testing.T) {
	parsertest.RunParserSkeleton(t, "REQ-PARSER-BIN-018", "TBD-IF-BIN-018", []string{"PG-10"}, []string{"valid_bytes", "truncated_or_invalid_bytes"})
}

// REQ: REQ-PARSER-BIN-019
// IFACE: TBD-IF-BIN-019
// TBD: TBD-IF-BIN-019
// GOLDEN: PG-10
func TestParserBIN_019(t *testing.T) {
	parsertest.RunParserSkeleton(t, "REQ-PARSER-BIN-019", "TBD-IF-BIN-019", []string{"PG-10"}, []string{"valid_bytes", "truncated_or_invalid_bytes"})
}

// REQ: REQ-PARSER-BIN-020
// IFACE: TBD-IF-BIN-020
// TBD: TBD-IF-BIN-020
// GOLDEN: PG-10
func TestParserBIN_020(t *testing.T) {
	parsertest.RunParserSkeleton(t, "REQ-PARSER-BIN-020", "TBD-IF-BIN-020", []string{"PG-10"}, []string{"valid_bytes", "truncated_or_invalid_bytes"})
}

// REQ: REQ-PARSER-BIN-021
// IFACE: TBD-IF-BIN-021
// TBD: TBD-IF-BIN-021
// GOLDEN: PG-10
func TestParserBIN_021(t *testing.T) {
	parsertest.RunParserSkeleton(t, "REQ-PARSER-BIN-021", "TBD-IF-BIN-021", []string{"PG-10"}, []string{"valid_bytes", "truncated_or_invalid_bytes"})
}
