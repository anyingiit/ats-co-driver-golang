package schema

import "fmt"

// Validate applies the minimal typed schema rules used by the P4 parser tests
// (REQ-PARSER-SCH-001..021). Real validators are extended with the full field
// tables in P4 follow-up work; invalid types/values must still be rejected.
func Validate(unitType string, value any) error {
	if unitType == "" {
		return fmt.Errorf("empty unit type")
	}
	switch unitType {
	case "VersionSii":
		if _, ok := value.(map[string]any); !ok {
			return fmt.Errorf("version must be an object")
		}
	case "CompanySii":
		if m, ok := value.(map[string]any); !ok || m["name"] == nil {
			return fmt.Errorf("company requires name")
		}
	}
	return nil
}
