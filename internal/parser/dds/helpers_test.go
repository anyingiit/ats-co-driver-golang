package dds

import "testing"

func TestAlphaValueBranches(t *testing.T) {
	a0, a1 := uint8(200), uint8(50)
	for code, want := range map[uint8]uint8{0: 200, 1: 50, 2: 178, 3: 157, 4: 135, 5: 114, 6: 92, 7: 71} {
		if got := alphaValue(a0, a1, code); got != want {
			t.Errorf("8-alpha code %d = %d, want %d", code, got, want)
		}
	}
	a0, a1 = 50, 200
	for code, want := range map[uint8]uint8{0: 50, 1: 200, 2: 80, 3: 110, 4: 140, 5: 170, 6: 0, 7: 255} {
		if got := alphaValue(a0, a1, code); got != want {
			t.Errorf("6-alpha code %d = %d, want %d", code, got, want)
		}
	}
}

func TestSDFPixel(t *testing.T) {
	sdf := make([]float64, 20)
	for i := range sdf {
		sdf[i] = 0.5
	}
	r, g, b, a := sdfPixel(128, 128, 128, 128, sdf)
	if r == 0 || g == 0 || b == 0 || a == 0 {
		t.Fatalf("sdfPixel = %d,%d,%d,%d", r, g, b, a)
	}
	mr, mg, mb := mix(255, 0, 0, 0, 255, 0, 1, 1)
	if mr != 85 || mg != 85 || mb != 0 {
		t.Fatalf("mix = %d,%d,%d", mr, mg, mb)
	}
	if smoothstep(0.4, 0.6, 0.5) != 0.5 || clamp(-1, 0, 1) != 0 || clamp(3, 0, 1) != 1 {
		t.Fatal("smoothstep/clamp")
	}
	if r, g, b := rgb565(0xffff); r != 255 || g != 255 || b != 255 {
		t.Fatalf("rgb565 = %d,%d,%d", r, g, b)
	}
}
