package def

import (
	"fmt"

	"ats-co-driver/internal/parser/sii"
)

// ParseSII parses one synthetic def SII document (used by the P3 schema tests;
// the complete def pipeline is implemented in P4 follow-up).
func ParseSII(b []byte) (map[string]any, error) {
	return sii.ParseText(b)
}

// RequiredDirs reports the def directories that must exist (REQ-PARSER-DEF-001).
var RequiredDirs = []string{"def", "def/company", "def/world"}

// ValidateDirs checks the required def directories using a path existence func.
func ValidateDirs(has func(string) bool) error {
	for _, d := range RequiredDirs {
		if !has(d) {
			return fmt.Errorf("missing required def directory %s", d)
		}
	}
	return nil
}
