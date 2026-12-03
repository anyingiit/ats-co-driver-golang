// Package parser contains P3 skeleton tests for the parser domain (REQ-PARSER 273).
//
// REQ: auxiliary (restructure-like binary parser primitives; no standalone REQ id)
// IFACE: docs/05-interfaces/parser.ts
// TBD: TBD-IF-BIN-PRIMITIVES
// GOLDEN: none
//
// P3 red baseline: every test calls parsertest.RunParserSkeleton, which validates the
// sealed golden registry then fails with P3-RED-UNIMPLEMENTED (P4 replaces bodies).
package parser

import (
	"testing"

	parsertest "ats-co-driver/tests/testutil/parsertest"
)

// REQ: auxiliary (binary parser adapter primitives)
// IFACE: TBD-IF-BIN-PRIMITIVES
// TBD: TBD-IF-BIN-PRIMITIVES
// GOLDEN: PG-09, PG-10
func TestParserBinaryPrimitives(t *testing.T) {
	parsertest.RunParserSkeleton(t, "REQ-PARSER-BIN-PRIMITIVES", "TBD-IF-BIN-PRIMITIVES", []string{"PG-09", "PG-10"}, []string{"token64_uint64_strings", "float3_float4_mapped_number"})
}
