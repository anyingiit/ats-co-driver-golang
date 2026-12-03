// Vendored CityHash64 port (MIT). Clean-room Go implementation of CityHash 1.0.2; see LICENSE/NOTICE.
package cityhash

import "encoding/binary"

const (
	ck0 uint64 = 0xc3a5c85c97cb3127
	ck1 uint64 = 0xb492b66fbe98f273
	ck2 uint64 = 0x9ae16a3b2f90404f
	ck3 uint64 = 0xc949d7c7509e6557
)

func fetch64(b []byte, off int) uint64 { return binary.LittleEndian.Uint64(b[off:]) }
func fetch32(b []byte, off int) uint32 { return binary.LittleEndian.Uint32(b[off:]) }
func rotate64(v uint64, s int) uint64 {
	if s == 0 {
		return v
	}
	return (v >> uint(s)) | (v << uint(64-s))
}
func shiftMix(v uint64) uint64 { return v ^ (v >> 47) }
func hash128to64(low, high uint64) uint64 {
	const kMul uint64 = 0x9ddfea08eb382d69
	a := (low ^ high) * kMul
	a ^= a >> 47
	b := (high ^ a) * kMul
	b ^= b >> 47
	b *= kMul
	return b
}
func hashLen16(u, v uint64) uint64 { return hash128to64(u, v) }

func hashLen0to16(s []byte) uint64 {
	length := len(s)
	if length > 8 {
		a := fetch64(s, 0)
		b := fetch64(s, length-8)
		return hashLen16(a, rotate64(b+uint64(length), length)) ^ b
	}
	if length >= 4 {
		a := uint64(fetch32(s, 0))
		return hashLen16(uint64(length)+(a<<3), uint64(fetch32(s, length-4)))
	}
	if length > 0 {
		a := uint64(s[0])
		b := uint64(s[length>>1])
		c := uint64(s[length-1])
		y := a + (b << 8)
		z := uint64(length) + (c << 2)
		return shiftMix(y*ck2^z*ck3) * ck2
	}
	return ck2
}
func hashLen17to32(s []byte) uint64 {
	length := len(s)
	a := fetch64(s, 0) * ck1
	b := fetch64(s, 8)
	c := fetch64(s, length-8) * ck2
	d := fetch64(s, length-16) * ck0
	return hashLen16(rotate64(a-b, 43)+rotate64(c, 30)+d,
		a+rotate64(b^ck3, 20)-c+uint64(length))
}
func weakHashLen32WithSeeds(w, x, y, z, a, b uint64) (uint64, uint64) {
	a += w
	b = rotate64(b+a+z, 21)
	c := a
	a += x
	a += y
	b += rotate64(a, 44)
	return a + z, b + c
}
func weakHashLen32WithSeedsBytes(s []byte, off int, a, b uint64) (uint64, uint64) {
	return weakHashLen32WithSeeds(fetch64(s, off), fetch64(s, off+8), fetch64(s, off+16), fetch64(s, off+24), a, b)
}
func hashLen33to64(s []byte) uint64 {
	length := len(s)
	z := fetch64(s, 24)
	a := fetch64(s, 0) + (uint64(length)+fetch64(s, length-16))*ck0
	b := rotate64(a+z, 52)
	c := rotate64(a, 37)
	a += fetch64(s, 8)
	c += rotate64(a, 7)
	a += fetch64(s, 16)
	vf := a + z
	vs := b + rotate64(a, 31) + c
	a = fetch64(s, 16) + fetch64(s, length-32)
	z = fetch64(s, length-8)
	b = rotate64(a+z, 52)
	c = rotate64(a, 37)
	a += fetch64(s, length-24)
	c += rotate64(a, 7)
	a += fetch64(s, length-16)
	wf := a + z
	ws := b + rotate64(a, 31) + c
	r := shiftMix((vf+ws)*ck2 + (wf+vs)*ck0)
	return shiftMix(r*ck0+vs) * ck2
}
func CityHash64(s []byte) uint64 {
	length := len(s)
	if length <= 32 {
		if length <= 16 {
			return hashLen0to16(s)
		}
		return hashLen17to32(s)
	} else if length <= 64 {
		return hashLen33to64(s)
	}
	x := fetch64(s, length-40)
	y := fetch64(s, length-16) + fetch64(s, length-56)
	z := hashLen16(fetch64(s, length-48)+uint64(length), fetch64(s, length-24))
	v1, v2 := weakHashLen32WithSeedsBytes(s, length-64, uint64(length), z)
	w1, w2 := weakHashLen32WithSeedsBytes(s, length-32, y+ck1, x)
	x = x*ck1 + fetch64(s, 0)
	l := (length - 1) & ^63
	off := 0
	for {
		x = rotate64(x+y+v1+fetch64(s, off+8), 37) * ck1
		y = rotate64(y+v2+fetch64(s, off+48), 42) * ck1
		x ^= w2
		y += v1 + fetch64(s, off+40)
		z = rotate64(z+w1, 33) * ck1
		v1, v2 = weakHashLen32WithSeedsBytes(s, off, v2*ck1, x+w1)
		w1, w2 = weakHashLen32WithSeedsBytes(s, off+32, z+w2, y+fetch64(s, off+16))
		z, x = x, z
		off += 64
		l -= 64
		if l == 0 {
			break
		}
	}
	return hashLen16(hashLen16(v1, w1)+shiftMix(y)*ck1+z, hashLen16(v2, w2)+x)
}
