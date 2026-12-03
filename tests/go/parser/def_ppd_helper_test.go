package parser

import ()

// setPPDNavNodeConnectionCount patches the nav node connection count byte,
// allowing tests to exercise the REQ-PARSER-BIN-015 truncation branch.
func setPPDNavNodeConnectionCount(ppd []byte, count byte) []byte {
	const headerSize = 4 + 11*4 + 12*4
	if len(ppd) < headerSize {
		return ppd
	}
	ptr := int(binaryLittleEndianUint32(ppd[4+11*4+11*4:]))
	if ptr <= 0 || ptr+3 >= len(ppd) {
		return ppd
	}
	ppd[ptr+3] = count
	return ppd
}

func binaryLittleEndianUint32(b []byte) uint32 {
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}
