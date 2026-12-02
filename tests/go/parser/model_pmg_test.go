// Package parser contains P3 skeleton tests for the parser domain (REQ-PARSER 273).
//
// REQ: REQ-PARSER-BIN-001..REQ-PARSER-BIN-002
// IFACE: docs/05-interfaces/parser.ts, docs/05-interfaces/INTERFACE-MAP-PARSER.md
// TBD: TBD-IF-BIN-001..TBD-IF-BIN-002
// GOLDEN: PG-08
//
// P3 red baseline: every test calls parsertest.RunParserSkeleton, which validates the
// sealed golden registry then fails with P3-RED-UNIMPLEMENTED (P4 replaces bodies).
package parser

import (
	"testing"

	parsertest "ats-co-driver/tests/testutil/parsertest"
)

// REQ: REQ-PARSER-BIN-001
// IFACE: TBD-IF-BIN-001
// TBD: TBD-IF-BIN-001
// GOLDEN: PG-08
func TestParserBIN_001(t *testing.T) {
	parsertest.RunParserSkeleton(t, "REQ-PARSER-BIN-001", "TBD-IF-BIN-001", []string{"PG-08"}, []string{"valid_bytes", "truncated_or_invalid_bytes"})
}

// REQ: REQ-PARSER-BIN-002
// IFACE: TBD-IF-BIN-002
// TBD: TBD-IF-BIN-002
// GOLDEN: PG-08
func TestParserBIN_002(t *testing.T) {
	parsertest.RunParserSkeleton(t, "REQ-PARSER-BIN-002", "TBD-IF-BIN-002", []string{"PG-08"}, []string{"valid_bytes", "truncated_or_invalid_bytes"})
}
