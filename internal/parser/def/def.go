// Package def implements the SII def data pipeline of the game-file parser
// (REQ-PARSER-DEF-001..032): def/world include roots, city/country/company/
// cargo/ferry records, prefab/model/sign/road look definitions, achievements,
// special transport routes, mileage targets, photo album viewpoints, DLC guards
// and the mode=defs JSON payloads.
//
// Public API freeze (P4-W3d, 2026-12-03) for the mapfiles/ASM integration:
//   - Entries (Read/Files/Subdirectories) and NewArchiveEntries
//   - Options{Application, Logger, ParsePPD, ParsePMG} and Parse
//   - Result and its ordered collections / typed record structs
//   - Result.DefData() plus the per-key *JSON() renderers and DefDataKeys
//
// New internals may be added, but the exported signatures above must not change
// without coordinating with the ASM/mapfiles owner.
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
