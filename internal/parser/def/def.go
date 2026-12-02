// Package def implements the SII def data pipeline of the game-file parser
// (REQ-PARSER-DEF-001..032): def/world include roots, city/country/company/
// cargo/ferry records, prefab/model/sign/road look definitions, achievements,
// special transport routes, mileage targets, photo album viewpoints, DLC guards
// and the mode=defs JSON payloads.
package def

import (
	"fmt"

	"ats-co-driver/internal/parser/sii"
)

// ParseSII parses one synthetic def SII document (used by the P3 schema tests;
// the full def pipeline is Parse).
func ParseSII(b []byte) (map[string]any, error) {
	return sii.ParseText(b)
}

// RequiredDirs reports the def directories that must exist
// (REQ-PARSER-DEF-001).
var RequiredDirs = []string{"def", "def/company", "def/world", "def/photo_album"}

// ValidateDirs checks the required def directories using a path existence func.
func ValidateDirs(has func(string) bool) error {
	for _, d := range RequiredDirs {
		if !has(d) {
			return fmt.Errorf("missing required def directory %s", d)
		}
	}
	return nil
}
