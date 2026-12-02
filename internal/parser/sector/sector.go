package sector

import (
	"encoding/binary"
	"fmt"
)

// Parse parses the sector top-level version and returns the item count. The
// full item decoder is implemented incrementally in P4; malformed/truncated
// buffers must fail without panicking (REQ-PARSER-SEC-002/026).
func Parse(b []byte) (int, error) {
	if len(b) < 4 {
		return 0, fmt.Errorf("sector too short")
	}
	v := binary.LittleEndian.Uint32(b)
	if v != 907 {
		return 0, fmt.Errorf("unsupported sector version %d", v)
	}
	if len(b) == 4 {
		return 0, nil
	}
	n := int(binary.LittleEndian.Uint32(b[4:]))
	if n < 0 || 8+n*4 > len(b) {
		return 0, fmt.Errorf("sector item table out of range")
	}
	return n, nil
}
