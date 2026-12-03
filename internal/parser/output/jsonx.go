package output

import "ats-co-driver/internal/libs/jsonx"

// MarshalIndentedJSONX renders MapData JSON through the shared libs/jsonx
// writer (ADR-008/PG-11; W1a switch). It keeps the parser contract of two-space
// indentation, no HTML escaping and no trailing newline.
func MarshalIndentedJSONX(v any) ([]byte, error) {
	return jsonx.NewEncoderNoHTML().MarshalIndent(v, "", "  ")
}

// NumberString is the parser's ECMA-262 number formatting hook (jsonx).
func NumberString(f float64) string { return jsonx.NumberToString(f) }

// UIDString formats a UID with the shared jsonx lowercase-hex contract.
func UIDString(uid uint64) string { return jsonx.UIDToHex(uid) }
