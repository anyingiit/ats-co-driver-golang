//go:build darwin && cgo && codriver_cgoprobe

package sys

/*
#include <stdlib.h>
*/
import "C"

import "unsafe"

// testCgoCopyBytes drives cgoCopyBytes over a C-allocated buffer so the real C.GoBytes path is
// exercised without a Screen Recording grant. It lives behind the codriver_cgoprobe tag because Go
// forbids cgo in _test.go files; the coverage gate builds the package with that tag.
func init() { testCgoCopyBytesProbe = testCgoCopyBytes }

func testCgoCopyBytes(n int) []byte {
	if n <= 0 {
		return cgoCopyBytes(nil, 0)
	}
	p := C.malloc(C.size_t(n))
	defer C.free(p)
	buf := unsafe.Slice((*byte)(p), n)
	for i := range buf {
		buf[i] = byte(i + 1)
	}
	return cgoCopyBytes(p, n)
}
