package sys

// testCgoCopyBytesProbe is wired by cgoprobe_darwin.go when the codriver_cgoprobe tag is set. It
// exists so the copy path can be exercised without importing "C" from a _test.go file.
var testCgoCopyBytesProbe func(int) []byte
