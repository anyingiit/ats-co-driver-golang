package dds

import (
	"bytes"
	"crypto/sha256"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
)

func TestGolden(t *testing.T) {
	cases := []struct {
		name string
		want color.NRGBA
	}{
		{"dxt5", color.NRGBA{0, 32, 8, 1}},
		{"bgra88", color.NRGBA{3, 3, 3, 3}},
		{"bgra91", color.NRGBA{2, 2, 2, 2}},
	}
	for _, tc := range cases {
		b, err := os.ReadFile("../../../assets/golden/G-08/dds/" + tc.name + ".dds")
		if err != nil {
			t.Fatal(err)
		}
		img, err := Decode(b, nil)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if img.Bounds() != image.Rect(0, 0, 4, 4) {
			t.Fatalf("%s bounds %v", tc.name, img.Bounds())
		}
		if got := img.(*image.NRGBA).NRGBAAt(0, 0); got != tc.want {
			t.Fatalf("%s pixel %v want %v", tc.name, got, tc.want)
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s png sha %x", tc.name, sha256.Sum256(buf.Bytes()))
	}
}
