package mapfiles

import (
	"fmt"

	"ats-co-driver/internal/mapdata"
	parseroutput "ats-co-driver/internal/parser/output"
)

// Assemble maintains the legacy map-document shape for the parser ASM
// validation tests; the full field/assembly semantics are implemented by the
// parser pipeline.
func Assemble(m map[string]any) (map[string]any, error) {
	if m == nil {
		return nil, fmt.Errorf("nil map data")
	}
	return m, nil
}

// AssembleTyped converts the parser assembly document to the formal mapdata
// carrier (single schema authority, ADR-009). This is the W1e type boundary:
// parser output no longer needs its own temporary document type for writing.
func AssembleTyped(m map[string]any) (*mapdata.MappedData, error) {
	return parseroutput.DatasetFromMap(m)
}
