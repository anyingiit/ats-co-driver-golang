package def

import "math"

// V8-compatible atan/atan2 (P5-GAP4b). The legacy Node parser (V8 13.x, Node 24
// runtime shipped in the dist baseline) computes PPD rotations with V8's
// Math.atan2, which is a port of fdlibm's e_atan2.c/e_atan.c in
// src/base/ieee754.cc. Go's math.Atan2 uses a different quadrant reduction and
// can differ by a few ulp; the value is written verbatim into
// <map>-prefabDescriptions.json, so byte parity requires the same kernel.
//
// This is a clean-room Go reimplementation of that published algorithm (Sun
// Microsystems fdlibm via V8 base/ieee754.cc), used only for the float32-derived
// quaternion rotations of PPD records. Known residual: one quaternion input pair
// still differs by 1 ulp from V8 (see P5-GAP4b report accepted-diff).
const (
	v8AtanPiO4 = 7.8539816339744827900e-01
	v8AtanPiO2 = 1.5707963267948965580e+00
	v8AtanPi   = 3.1415926535897931160e+00
	v8AtanPiLo = 1.2246467991473531772e-16
	v8AtanTiny = 1.0e-300
	v8AtanOne  = 1.0
	v8AtanHuge = 1.0e300
)

var v8AtanHi = [4]float64{
	4.63647609000806093515e-01,
	7.85398163397448278999e-01,
	9.82793723247329054082e-01,
	1.57079632679489655800e+00,
}

var v8AtanLo = [4]float64{
	2.26987774529616870924e-17,
	3.06161699786838301793e-17,
	1.39033110312309984516e-17,
	6.12323399573676603587e-17,
}

var v8ATan = [11]float64{
	3.33333333333329318027e-01,
	-1.99999999998764832476e-01,
	1.42857142725034663711e-01,
	-1.11111104054623557880e-01,
	9.09088713343650656196e-02,
	-7.69187620504482999495e-02,
	6.66107313738753120669e-02,
	-5.83357013379057348645e-02,
	4.97687799461593236017e-02,
	-3.65315727442169155270e-02,
	1.62858201153657823623e-02,
}

func v8HighWord(x float64) int32 { return int32(math.Float64bits(x) >> 32) }
func v8LowWord(x float64) uint32 { return uint32(math.Float64bits(x)) }

// v8Atan is fdlibm atan (V8 base::ieee754::atan).
func v8Atan(x float64) float64 {
	hx := v8HighWord(x)
	ix := hx & 0x7fffffff
	if ix >= 0x44100000 { // |x| >= 2^66
		// NaN is filtered by fdlibmAtan2 before calling the kernel; keep the
		// fdlibm ±pi/2 saturation for huge finite values.
		if hx > 0 {
			return v8AtanHi[3] + v8AtanLo[3]
		}
		return -v8AtanHi[3] - v8AtanLo[3]
	}
	id := 0
	if ix < 0x3fdc0000 { // |x| < 0.4375
		if ix < 0x3e400000 { // |x| < 2^-27
			if v8AtanHuge+x > v8AtanOne {
				return x
			}
		}
		id = -1
	} else {
		x = math.Abs(x)
		switch {
		case ix < 0x3ff30000: // |x| < 1.1875
			if ix < 0x3fe60000 { // 7/16 <= |x| < 11/16
				id = 0
				x = (2.0*x - v8AtanOne) / (2.0 + x)
			} else {
				id = 1
				x = (x - v8AtanOne) / (x + v8AtanOne)
			}
		case ix < 0x40038000: // |x| < 2.4375
			id = 2
			x = (x - 1.5) / (v8AtanOne + 1.5*x)
		default:
			id = 3
			x = -v8AtanOne / x
		}
	}
	z := x * x
	w := z * z
	s1 := z * (v8ATan[0] + w*(v8ATan[2]+w*(v8ATan[4]+w*(v8ATan[6]+w*(v8ATan[8]+w*v8ATan[10])))))
	s2 := w * (v8ATan[1] + w*(v8ATan[3]+w*(v8ATan[5]+w*(v8ATan[7]+w*v8ATan[9]))))
	if id < 0 {
		return x - x*(s1+s2)
	}
	z = v8AtanHi[id] - ((x*(s1+s2) - v8AtanLo[id]) - x)
	if hx < 0 {
		return -z
	}
	return z
}

// fdlibmAtan2 is fdlibm atan2 (V8 base::ieee754::atan2).
func fdlibmAtan2(y, x float64) float64 {
	hx := v8HighWord(x)
	lx := v8LowWord(x)
	ix := hx & 0x7fffffff
	hy := v8HighWord(y)
	ly := v8LowWord(y)
	iy := hy & 0x7fffffff
	if math.IsNaN(x) || math.IsNaN(y) {
		return x + y
	}
	if (hx-0x3ff00000)|int32(lx) == 0 { // x == 1.0
		return v8Atan(y)
	}
	m := ((hy >> 31) & 1) | ((hx >> 30) & 2)
	if (iy | int32(ly)) == 0 { // y == 0
		switch m {
		case 0, 1:
			return y
		case 2:
			return v8AtanPi + v8AtanTiny
		default:
			return -v8AtanPi - v8AtanTiny
		}
	}
	if (ix | int32(lx)) == 0 { // x == 0
		if hy < 0 {
			return -v8AtanPiO2 - v8AtanTiny
		}
		return v8AtanPiO2 + v8AtanTiny
	}
	if ix == 0x7ff00000 { // x is ±Inf
		if iy == 0x7ff00000 { // y is ±Inf
			switch m {
			case 0:
				return v8AtanPiO4 + v8AtanTiny
			case 1:
				return -v8AtanPiO4 - v8AtanTiny
			case 2:
				return 3.0*v8AtanPiO4 + v8AtanTiny
			default:
				return -3.0*v8AtanPiO4 - v8AtanTiny
			}
		}
		switch m {
		case 0:
			return 0
		case 1:
			return math.Copysign(0, -1)
		case 2:
			return v8AtanPi + v8AtanTiny
		default:
			return -v8AtanPi - v8AtanTiny
		}
	}
	if iy == 0x7ff00000 { // y is ±Inf
		if hy < 0 {
			return -v8AtanPiO2 - v8AtanTiny
		}
		return v8AtanPiO2 + v8AtanTiny
	}
	k := (iy - ix) >> 20
	var z float64
	switch {
	case k > 60:
		z = v8AtanPiO2 + 0.5*v8AtanPiLo
		m &= 1
	case hx < 0 && k < -60:
		z = 0
	default:
		z = v8Atan(math.Abs(y / x))
	}
	switch m {
	case 0:
		return z
	case 1:
		return -z
	case 2:
		return v8AtanPi - (z - v8AtanPiLo)
	default:
		return (z - v8AtanPiLo) - v8AtanPi
	}
}
