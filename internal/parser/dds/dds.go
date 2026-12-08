// Package dds decodes the DDS images emitted by the SCS TOBJ reader
// (REQ-PARSER-BIN-018..021). Only the formats used by map icons are supported:
// DXT5/BC3 and uncompressed 32-bit BGRA.
package dds

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"math"
)

const headerSize = 128

// Decode converts a DDS image to NRGBA. sdf, when non-nil, is the 5x4 aux
// table from a .mat ui.sdf.rfx effect and enables the SDF smoothing path.
func Decode(data []byte, sdf []float64) (image.Image, error) {
	if len(data) < headerSize || string(data[:4]) != "DDS " {
		return nil, fmt.Errorf("dds: invalid header")
	}
	height := int(binary.LittleEndian.Uint32(data[12:]))
	width := int(binary.LittleEndian.Uint32(data[16:]))
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("dds: invalid dimensions %dx%d", width, height)
	}
	fourCC := string(data[84:88])
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	switch {
	case fourCC == "DXT5":
		if err := decodeDXT5(img, data[headerSize:]); err != nil {
			return nil, err
		}
	case fourCC == "\x00\x00\x00\x00":
		if err := decodeBGRA(img, data[headerSize:], sdf); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("dds: unsupported pixel format %q", fourCC)
	}
	return img, nil
}

func decodeBGRA(img *image.NRGBA, data []byte, sdf []float64) error {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if len(data) < w*h*4 {
		return fmt.Errorf("dds: bgra data too short: %d < %d", len(data), w*h*4)
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			r := data[i+2]
			g := data[i+1]
			b := data[i]
			a := data[i+3]
			if len(sdf) >= 20 {
				r, g, b, a = sdfPixel(r, g, b, a, sdf)
			}
			img.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: a})
		}
	}
	return nil
}

func decodeDXT5(img *image.NRGBA, data []byte) error {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	bw, bh := (w+3)/4, (h+3)/4
	if len(data) < bw*bh*16 {
		return fmt.Errorf("dds: dxt5 data too short: %d < %d", len(data), bw*bh*16)
	}
	for by := 0; by < bh; by++ {
		for bx := 0; bx < bw; bx++ {
			block := data[(by*bw+bx)*16:]
			decodeBC3Block(img, bx*4, by*4, block)
		}
	}
	return nil
}

func decodeBC3Block(img *image.NRGBA, x0, y0 int, block []byte) {
	alpha0, alpha1 := block[0], block[1]
	var alphaBits uint64
	for i := 0; i < 6; i++ {
		alphaBits |= uint64(block[2+i]) << (8 * i)
	}
	c0 := binary.LittleEndian.Uint16(block[8:])
	c1 := binary.LittleEndian.Uint16(block[10:])
	var colorBits uint32
	for i := 0; i < 4; i++ {
		colorBits |= uint32(block[12+i]) << (8 * i)
	}
	r0, g0, b0 := rgb565(c0)
	r1, g1, b1 := rgb565(c1)
	var r2, g2, b2, r3, g3, b3 uint8
	if c0 > c1 {
		r2, g2, b2 = mix(r0, g0, b0, r1, g1, b1, 1, 2)
		r3, g3, b3 = mix(r0, g0, b0, r1, g1, b1, 2, 1)
	} else {
		r2 = uint8((uint16(r0) + uint16(r1)) / 2)
		g2 = uint8((uint16(g0) + uint16(g1)) / 2)
		b2 = uint8((uint16(b0) + uint16(b1)) / 2)
	}
	colors := [4][3]uint8{{r0, g0, b0}, {r1, g1, b1}, {r2, g2, b2}, {r3, g3, b3}}
	for py := 0; py < 4; py++ {
		for px := 0; px < 4; px++ {
			i := py*4 + px
			alpha := alphaValue(alpha0, alpha1, uint8(alphaBits>>(3*i))&7)
			c := colors[(colorBits>>(2*i))&3]
			x, y := x0+px, y0+py
			if !(image.Point{x, y}.In(img.Bounds())) {
				continue
			}
			img.SetNRGBA(x, y, color.NRGBA{R: c[0], G: c[1], B: c[2], A: alpha})
		}
	}
}

func alphaValue(a0, a1, code uint8) uint8 {
	if a0 > a1 {
		switch code {
		case 0:
			return a0
		case 1:
			return a1
		case 2:
			return uint8((6*int(a0) + int(a1)) / 7)
		case 3:
			return uint8((5*int(a0) + 2*int(a1)) / 7)
		case 4:
			return uint8((4*int(a0) + 3*int(a1)) / 7)
		case 5:
			return uint8((3*int(a0) + 4*int(a1)) / 7)
		case 6:
			return uint8((2*int(a0) + 5*int(a1)) / 7)
		default:
			return uint8((int(a0) + 6*int(a1)) / 7)
		}
	}
	switch code {
	case 0:
		return a0
	case 1:
		return a1
	case 2:
		return uint8((4*int(a0) + int(a1)) / 5)
	case 3:
		return uint8((3*int(a0) + 2*int(a1)) / 5)
	case 4:
		return uint8((2*int(a0) + 3*int(a1)) / 5)
	case 5:
		return uint8((int(a0) + 4*int(a1)) / 5)
	case 6:
		return 0
	default:
		return 255
	}
}

func rgb565(v uint16) (uint8, uint8, uint8) {
	r := uint8((uint32(v>>11)&0x1f)*255/31)
	g := uint8((uint32(v>>5)&0x3f)*255/63)
	b := uint8((uint32(v)&0x1f)*255/31)
	return r, g, b
}

func mix(r0, g0, b0, r1, g1, b1 uint8, w0, w1 int) (uint8, uint8, uint8) {
	r := (w0*int(r0) + w1*int(r1)) / 3
	g := (w0*int(g0) + w1*int(g1)) / 3
	b := (w0*int(b0) + w1*int(b1)) / 3
	return uint8(r), uint8(g), uint8(b)
}

func sdfPixel(r, g, b, a uint8, sdf []float64) (uint8, uint8, uint8, uint8) {
	rows := [4][4]float64{}
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			rows[i][j] = sdf[(i+1)*4+j]
		}
	}
	acc := func(dist uint8, row [4]float64) [4]float64 {
		t := smoothstep(0.4, 0.6, float64(dist)/255)
		out := [4]float64{}
		for i, c := range row {
			out[i] = t * 255 * clamp(math.Pow(c, 1.0/2.2), 0, 1)
		}
		return out
	}
	sum := [4]float64{}
	for _, p := range []struct {
		d uint8
		r [4]float64
	}{{r, rows[0]}, {g, rows[1]}, {b, rows[2]}, {a, rows[3]}} {
		v := acc(p.d, p.r)
		for i := range sum {
			sum[i] += v[i]
		}
	}
	return uint8(clamp(sum[0], 0, 255)), uint8(clamp(sum[1], 0, 255)),
		uint8(clamp(sum[2], 0, 255)), uint8(clamp(sum[3], 0, 255))
}

func smoothstep(edge0, edge1, x float64) float64 {
	x = clamp((x-edge0)/(edge1-edge0), 0, 1)
	return x * x * (3 - 2*x)
}

func clamp(v, min, max float64) float64 {
	return math.Max(min, math.Min(max, v))
}
