package scs

import (
	"encoding/binary"
	"fmt"
)

func closestPowerOf2(n int) int {
	lg := 0
	for (1 << lg) <= n {
		lg++
	}
	return 1 << (lg - 1)
}

func tobjToDDS(img ImageMeta, raw []byte) ([]byte, error) {
	width, height := img.Width, img.Height
	var ddsBytes []byte
	var fourCC [4]byte
	switch img.Format {
	case 78: // BC3_UNORM_SRGB / DXT5: raw is first mipmap (width*height bytes)
		n := width * height
		if len(raw) < n {
			return nil, fmt.Errorf("dxt5 data too short: %d < %d", len(raw), n)
		}
		ddsBytes = raw[:n]
		copy(fourCC[:], "DXT5")
	case 91, 88: // BGRA sRGB / BGRX
		width = closestPowerOf2(img.Width)
		height = closestPowerOf2(img.Height)
		ddsBytes = make([]byte, 4*width*height)
		factor := (len(raw) + len(ddsBytes) - 1) / len(ddsBytes)
		if factor < 1 {
			factor = 1
		}
		for y := 0; y < height; y++ {
			srcStart := y * 4 * width * factor
			if srcStart >= len(raw) {
				break
			}
			srcEnd := srcStart + 4*width*factor
			if srcEnd > len(raw) {
				srcEnd = len(raw)
			}
			dstStart := y * 4 * width
			n := srcEnd - srcStart
			if n > 4*width {
				n = 4 * width
			}
			copy(ddsBytes[dstStart:dstStart+n], raw[srcStart:srcStart+n])
		}
	default:
		return nil, fmt.Errorf("unknown image format %d", img.Format)
	}
	dds := make([]byte, 4+124+len(ddsBytes))
	copy(dds[0:4], "DDS ")
	h := dds[4:]
	binary.LittleEndian.PutUint32(h[0:], 124)
	binary.LittleEndian.PutUint32(h[4:], 0) // flags
	binary.LittleEndian.PutUint32(h[8:], uint32(height))
	binary.LittleEndian.PutUint32(h[12:], uint32(width))
	binary.LittleEndian.PutUint32(h[16:], uint32(len(ddsBytes)))
	binary.LittleEndian.PutUint32(h[20:], 0) // depth
	binary.LittleEndian.PutUint32(h[24:], uint32(img.MipmapCount))
	// 28..71 reserved1[11] already zero
	binary.LittleEndian.PutUint32(h[72:], 32) // pixel format size
	binary.LittleEndian.PutUint32(h[76:], 0)  // pixel format flags
	copy(h[80:84], fourCC[:])
	// 84..103 masks zero
	// 104..123 caps zero
	copy(dds[128:], ddsBytes)
	return dds, nil
}
