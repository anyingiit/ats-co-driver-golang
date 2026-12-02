package def

import (
	"math"
	"reflect"
	"testing"
)

func TestParseSIITextShapes(t *testing.T) {
	root, includes, err := parseSIIText([]byte("SiiNunit\n{\n" +
		"@include \"a.sui\"\n" +
		"@include \"/def/b.sui\"\n" +
		"// comment\n" +
		"unit_a : .type_a\n{\n" +
		"  plain: 12\n" +
		"  neg: -1.5e2\n" +
		"  text: \"hello\\x20world\"\n" +
		"  raw: bare_token\n" +
		"  nothing: nil\n" +
		"  hex_small: 0x10\n" +
		"  hex_big: 0xffffffffffffffff\n" +
		"  big_dec: 9007199254740993\n" +
		"  bin_float: &40200000\n" +
		"  bin_float_nil: &7f7fffff\n" +
		"  tuple: (1, &40200000, 3)\n" +
		"  aux: {1, 2, 3}\n" +
		"  arr[]: one\n" +
		"  arr[]: two\n" +
		"  idx[3]: three\n" +
		"  nested : \"ui.rfx\" {\n    inner: 1\n  }\n" +
		"}\n" +
		"unit_a : .type_b\n{\n  extra: 1\n}\n" +
		"}\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !reflect.DeepEqual(includes, []string{"a.sui", "/def/b.sui"}) {
		t.Fatalf("includes = %v", includes)
	}
	unitA := asObject(rootGet(root, "unitA"))
	if unitA == nil {
		t.Fatalf("root keys = %v", root.Keys())
	}
	props := asObject(rootGet(unitA, ".type_a"))
	if props == nil {
		t.Fatalf("unit keys = %v", unitA.Keys())
	}
	if v, _ := asFloat(rootGet(props, "plain")); v != 12 {
		t.Fatalf("plain = %v", rootGet(props, "plain"))
	}
	if v, _ := asFloat(rootGet(props, "neg")); v != -150 {
		t.Fatalf("neg = %v", rootGet(props, "neg"))
	}
	if got := asString(rootGet(props, "text")); got != "hello world" {
		t.Fatalf("text = %q", got)
	}
	if got := asString(rootGet(props, "raw")); got != "bare_token" {
		t.Fatalf("raw = %q", got)
	}
	if v, ok := props.Get("nothing"); !ok || v != nil {
		t.Fatalf("nothing = %v ok=%v", v, ok)
	}
	if v, _ := asFloat(rootGet(props, "hexSmall")); v != 16 {
		t.Fatalf("hex small = %v", rootGet(props, "hexSmall"))
	}
	if v, ok := asOptionalUint64(rootGet(props, "hexBig")); !ok || v != math.MaxUint64 {
		t.Fatalf("hex big = %v", rootGet(props, "hexBig"))
	}
	if v, ok := asOptionalUint64(rootGet(props, "bigDec")); !ok || v != 9007199254740993 {
		t.Fatalf("big dec = %v", rootGet(props, "bigDec"))
	}
	if v, _ := asFloat(rootGet(props, "binFloat")); v != 2.5 {
		t.Fatalf("bin float = %v", rootGet(props, "binFloat"))
	}
	if v, ok := props.Get("binFloatNil"); !ok || v != nil {
		t.Fatalf("bin float nil = %v", v)
	}
	tuple := asArray(rootGet(props, "tuple"))
	if len(tuple) != 3 || tuple[0] != 1.0 || tuple[1] != 2.5 || tuple[2] != 3.0 {
		t.Fatalf("tuple = %v", tuple)
	}
	aux := asArray(rootGet(props, "aux"))
	if len(aux) != 3 {
		t.Fatalf("aux = %v", aux)
	}
	arr := asArray(rootGet(props, "arr"))
	if len(arr) != 2 || asString(arr[0]) != "one" || asString(arr[1]) != "two" {
		t.Fatalf("arr = %v", arr)
	}
	idx := asArray(rootGet(props, "idx"))
	if len(idx) != 1 || asString(idx[0]) != "three" {
		t.Fatalf("idx = %v", idx)
	}
	nested := asObject(rootGet(props, "nested"))
	if nested == nil {
		t.Fatalf("nested = %v", rootGet(props, "nested"))
	}
	inner := asObject(rootGet(nested, "ui.rfx"))
	if inner == nil || asFloatValue(inner, "inner") != 1 {
		t.Fatalf("nested inner = %v", nested.Keys())
	}
	// repeated unit headers merge into the same target object.
	if merged := asObject(rootGet(unitA, ".type_b")); merged == nil || asFloatValue(merged, "extra") != 1 {
		t.Fatalf("merged unit missing: %v", unitA.Keys())
	}
}

func asFloatValue(obj *jsonObject, key string) float64 {
	v, _ := asFloat(rootGet(obj, key))
	return v
}

func TestParseSIITextUnwrappedAndEmpty(t *testing.T) {
	root, includes, err := parseSIIText([]byte("photo_album_item : album.cities.a\n{\n name: \"@@a@@\"\n}\n"))
	if err != nil || root.Len() != 1 || len(includes) != 0 {
		t.Fatalf("unwrapped parse: root=%v includes=%v err=%v", root.Keys(), includes, err)
	}
	root, _, err = parseSIIText(nil)
	if err != nil || root.Len() != 0 {
		t.Fatalf("empty parse: %v %v", root, err)
	}
	root, _, err = parseSIIText([]byte("SiiNunit { }"))
	if err != nil || root.Len() != 0 {
		t.Fatalf("empty wrapped parse: %v %v", root, err)
	}
}

func TestParseSIITextErrors(t *testing.T) {
	cases := map[string]string{
		"unterminatedString":  "SiiNunit { name: \"x }",
		"invalidBinaryFloat":  "SiiNunit { x: &12 }",
		"unexpectedAt":        "SiiNunit { @nope }",
		"badStructure":        "SiiNunit { x y }",
		"unitBadName":         "SiiNunit { @include \"a\" 12 : .x { } }",
		"unitBadType":         "SiiNunit { unit : 12 { } }",
		"bodyBadKey":          "SiiNunit { unit : .x { : 1 } }",
		"bodyBadValue":        "SiiNunit { unit : .x { key: } }",
		"bodyEOF":             "SiiNunit { unit : .x { key: 1",
		"wrappedEOF":          "SiiNunit { unit : .x { }",
		"trailingToken":       "SiiNunit { } extra",
		"unexpectedSymbol":    "SiiNunit { unit : .x { key: ) } }",
		"badBigInt":           "",
		"tupleEOF":            "SiiNunit { unit : .x { key: (1, 2 } }",
		"auxEOF":              "SiiNunit { unit : .x { key: {1, 2 } }",
		"unexpectedTokenKind": "SiiNunit { unit : .x { key: &zzzzzzzz } }",
	}
	for name, input := range cases {
		if input == "" {
			continue
		}
		if _, _, err := parseSIIText([]byte(input)); err == nil {
			t.Fatalf("%s: expected error for %q", name, input)
		}
	}
}

func TestSIIHelpers(t *testing.T) {
	if v := parseSIINumber("9007199254740992"); v.(uint64) != 9007199254740992 {
		t.Fatalf("big number = %v", v)
	}
	if v := parseSIINumber("99999999999999999999999"); v.(float64) == 0 {
		t.Fatalf("overflowing integer must fall back to float64: %v", v)
	}
	if v := parseSIIHex("0x10"); v.(float64) != 16 {
		t.Fatalf("small hex = %v", v)
	}
	if v := parseSIIHex("0xffffffffffffffff"); v.(uint64) != 18446744073709551615 {
		t.Fatalf("big hex = %v", v)
	}
	if v := parseSIIBinaryFloat("&40200000"); v.(float64) != 2.5 {
		t.Fatalf("binary float = %v", v)
	}
	if v := parseSIIBinaryFloat("&7f7fffff"); v != nil {
		t.Fatalf("binary float sentinel = %v", v)
	}
	if up := unquoteSII("\"a\\\\b\""); up != "a\\\\b" {
		t.Fatalf("unquote keeps unknown escapes: %q", up)
	}
	if got := unquoteSII("\"a\\x41b\""); got != "aAb" {
		t.Fatalf("unquote hex = %q", got)
	}
	if got := camelCase("a_b_c1"); got != "aBC1" {
		t.Fatalf("camelCase = %q", got)
	}
	if got := camelCase("no_underscores"); got != "noUnderscores" {
		t.Fatalf("camelCase = %q", got)
	}
	if got := camelCase("trailing_"); got != "trailing_" {
		t.Fatalf("camelCase trailing = %q", got)
	}
	for _, bad := range []string{"", "01", "1.", "1e", "+", "-x"} {
		if isNumberLiteral(bad) {
			t.Fatalf("isNumberLiteral(%q) = true", bad)
		}
	}
	for _, good := range []string{"0", "-0", "12", "1.5", "-1e2", "1E+3"} {
		if !isNumberLiteral(good) {
			t.Fatalf("isNumberLiteral(%q) = false", good)
		}
	}
	if isHexLiteral("0x") || isHexLiteral("0xg") || isHexLiteral("0") {
		t.Fatal("isHexLiteral accepted invalid input")
	}
	if !isUnsignedIntegerText("123") || isUnsignedIntegerText("12a") {
		t.Fatal("isUnsignedIntegerText mismatch")
	}
	// lexer error branches
	if _, err := lexSII("a @"); err == nil {
		t.Fatal("stray @ must fail")
	}
	if _, err := lexSII("\"unterminated"); err == nil {
		t.Fatal("unterminated string must fail")
	}
	if _, err := lexSII("&123"); err == nil {
		t.Fatal("short binary float must fail")
	}
}
