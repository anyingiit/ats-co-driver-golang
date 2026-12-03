package dashboard

import "testing"

func TestDashboardSmallHelpers(t *testing.T) {
	s := newCoverageServer(t)
	if hello := s.hello(); hello["type"] != "hello" {
		t.Fatalf("hello = %v", hello)
	}
	if gfMul(0, 7) != 0 || gfMul(7, 0) != 0 {
		t.Fatal("gfMul zero operand")
	}
	if gfMul(2, 3) == 0 {
		t.Fatal("gfMul nonzero")
	}
	if itoa(0) != "0" || itoa(123) != "123" {
		t.Fatalf("itoa = %q/%q", itoa(0), itoa(123))
	}
	if m, err := QRMatrix([]byte("hi")); err != nil || len(m) == 0 {
		t.Fatalf("QRMatrix = %v/%v", m, err)
	}
	if _, err := QRMatrix(make([]byte, 64)); err == nil {
		t.Fatal("oversized QR payload accepted")
	}
	if svg := QRSVG([][]bool{{true, false}, {false, true}}); svg == "" {
		t.Fatal("QRSVG empty")
	}
}
