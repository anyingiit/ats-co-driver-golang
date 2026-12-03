// Package parser contains P3 skeleton tests for the parser domain (REQ-PARSER 273).
//
// REQ: REQ-PARSER-BIN-022..REQ-PARSER-BIN-025
// IFACE: docs/05-interfaces/parser.ts, docs/05-interfaces/INTERFACE-MAP-PARSER.md
// TBD: TBD-IF-BIN-022..TBD-IF-BIN-025
// GOLDEN: PG-11
//
// P3 red baseline: every test calls parsertest.RunParserSkeleton, which validates the
// sealed golden registry then fails with P3-RED-UNIMPLEMENTED (P4 replaces bodies).
package parser

import (
	"testing"

	parsertest "ats-co-driver/tests/testutil/parsertest"
)

// REQ: REQ-PARSER-BIN-022
// IFACE: TBD-IF-BIN-022
// TBD: TBD-IF-BIN-022
// GOLDEN: PG-11
func TestParserBIN_022(t *testing.T) {
	parsertest.RunParserSkeleton(t, "REQ-PARSER-BIN-022", "TBD-IF-BIN-022", []string{"PG-11"}, []string{"valid_bytes", "truncated_or_invalid_bytes"})
}

// REQ: REQ-PARSER-BIN-023
// IFACE: TBD-IF-BIN-023
// TBD: TBD-IF-BIN-023
// GOLDEN: PG-11
func TestParserBIN_023(t *testing.T) {
	parsertest.RunParserSkeleton(t, "REQ-PARSER-BIN-023", "TBD-IF-BIN-023", []string{"PG-11"}, []string{"valid_bytes", "truncated_or_invalid_bytes"})
}

// REQ: REQ-PARSER-BIN-024
// IFACE: TBD-IF-BIN-024
// TBD: TBD-IF-BIN-024
// GOLDEN: PG-11
func TestParserBIN_024(t *testing.T) {
	parsertest.RunParserSkeleton(t, "REQ-PARSER-BIN-024", "TBD-IF-BIN-024", []string{"PG-11"}, []string{"valid_bytes", "truncated_or_invalid_bytes"})
}

// REQ: REQ-PARSER-BIN-025
// IFACE: TBD-IF-BIN-025
// TBD: TBD-IF-BIN-025
// GOLDEN: PG-11
func TestParserBIN_025(t *testing.T) {
	parsertest.RunParserSkeleton(t, "REQ-PARSER-BIN-025", "TBD-IF-BIN-025", []string{"PG-11"}, []string{"valid_bytes", "truncated_or_invalid_bytes"})
}
