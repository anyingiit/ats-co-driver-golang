package parser

// W3d SEC-full tests: synthetic builders for every sector variant structure
// (including unconsumed types that must be structurally skipped).

import (
	"bytes"
	"testing"

	"ats-co-driver/internal/parser/sector"
)

func secRun(t *testing.T, tag int, body []byte) (*sector.Result, error) {
	t.Helper()
	return sector.ParseSector(secSector([][]byte{secBody(tag, 0, body)}, nil, nil), nil)
}

func terrainBody() []byte {
	var b bytes.Buffer
	secU64(&b, 1)
	secU64(&b, 2)
	secF3(&b, [3]float32{})
	secF3(&b, [3]float32{})
	secF32(&b, 3)
	secF32(&b, 4)
	secU32(&b, 5)
	for i := 0; i < 3; i++ {
		secTokenW(&b, "")
		secU16(&b, 0)
	}
	for k := 0; k < 2; k++ {
		secU16(&b, 0)
		secTokenW(&b, "")
		secF32(&b, 0)
		secTokenW(&b, "")
		secF32(&b, 0)
		for v := 0; v < 3; v++ {
			secTokenW(&b, "")
			secU16(&b, 0)
			secU8(&b, 0)
			secU8(&b, 0)
			secU16(&b, 0)
			secU16(&b, 0)
		}
		secU16(&b, 0)
		secU16(&b, 0)
	}
	secU32(&b, 1) // veg spheres
	secF3(&b, [3]float32{})
	secF32(&b, 1)
	secU32(&b, 0)
	for i := 0; i < 2; i++ {
		secU16(&b, 1) // materials
		secTokenW(&b, "")
		secU16(&b, 0)
		secU16(&b, 1) // colors
		secU32(&b, 0)
		secU16(&b, 1)
		secU16(&b, 1)
		secU32(&b, 1) // storage
		secU32(&b, 0)
		secU32(&b, 1) // offsets
		secU16(&b, 0)
		secU16(&b, 0)
		secF3(&b, [3]float32{})
		secU32(&b, 1) // normals
		secU16(&b, 0)
		secU16(&b, 0)
		secF3(&b, [3]float32{})
	}
	for i := 0; i < 4; i++ {
		secTokenW(&b, "")
	}
	return b.Bytes()
}

func buildingBody(scheme string) []byte {
	var b bytes.Buffer
	secTokenW(&b, scheme)
	secTokenW(&b, "")
	secU64(&b, 1)
	secU64(&b, 2)
	secF32(&b, 3)
	secU32(&b, 4)
	secF32(&b, 5)
	secU32(&b, 1)
	secF32(&b, 6)
	return b.Bytes()
}
func mapAreaBody(color uint32) []byte {
	var b bytes.Buffer
	secU32(&b, 1)
	secU64(&b, 1)
	secU32(&b, color)
	return b.Bytes()
}
func triggerBody() []byte {
	var b bytes.Buffer
	secU32(&b, 1)
	secTokenW(&b, "tag")
	secU32(&b, 1)
	secU64(&b, 1)
	secU32(&b, 1)
	secTokenW(&b, "action")
	secU32(&b, 1) // hasOverride = len(overrideValues)
	secU32(&b, 7)
	secU32(&b, 1) // override params
	secU64String(&b, "p")
	secU32(&b, 1) // target tags
	secU64(&b, 5)
	secF32(&b, 1)
	secU32(&b, 2)
	secF32(&b, 9) // radius
	return b.Bytes()
}
func signBody(template bool) []byte {
	var b bytes.Buffer
	secTokenW(&b, "sig")
	secU64(&b, 1)
	secTokenW(&b, "look")
	secTokenW(&b, "var")
	secU8(&b, 1)
	secTokenW(&b, "b")
	secTokenW(&b, "c1")
	secTokenW(&b, "c2")
	if template {
		secU64String(&b, "tpl")
		secU32(&b, 1) // boards
		secTokenW(&b, "area")
		secU8(&b, 3)
		secU8(&b, 1)
		secU8(&b, 2)
		secTokenW(&b, "tok")
		secU32(&b, 1) // items
		secU32(&b, 1)
		secTokenW(&b, "area")
		secU32(&b, 6) // attributes
		for ver := 1; ver <= 6; ver++ {
			secU16(&b, uint16(ver))
			secU32(&b, 0)
			switch ver {
			case 1:
				secU8(&b, 0)
			case 2, 3:
				secU32(&b, 0)
			case 4:
				secF32(&b, 0)
			case 5:
				secU64String(&b, "text")
			case 6:
				secU64(&b, 0)
			}
		}
	} else {
		secU64String(&b, "")
	}
	return b.Bytes()
}
func cutsceneBody() []byte {
	var b bytes.Buffer
	secU32(&b, 1)
	secTokenW(&b, "tag")
	secU64(&b, 2)
	secU32(&b, 1)
	secU32(&b, 1)
	secU32(&b, 1)
	secU32(&b, 1)
	secU64String(&b, "s")
	secU32(&b, 1)
	secU64(&b, 3)
	secF32(&b, 1)
	secU32(&b, 0)
	return b.Bytes()
}
func curveBody(model1, model2 string, mask uint32) []byte {
	var b bytes.Buffer
	secU64(&b, 1)
	secU64(&b, 2)
	secU64(&b, 0)
	secU64(&b, 0)
	secF32(&b, 3)
	secU32(&b, mask)
	models := []string{model1}
	if mask == 3 {
		models = append(models, model2)
	}
	for _, model := range models {
		secTokenW(&b, model)
		secU32(&b, 0)
		secU32(&b, 0)
		secF32(&b, 0)
		secF32(&b, 0)
		secF32(&b, 0)
		secTokenW(&b, "")
		secU32(&b, 0)
		secF32(&b, 0)
		secTokenW(&b, "")
		secTokenW(&b, "")
		secTokenW(&b, "")
		secTokenW(&b, "look")
		secU32(&b, 1)
		secF32(&b, 0)
		secF32(&b, 0)
		secF32(&b, 0)
		secF32(&b, 0)
		secF32(&b, 0)
		secF32(&b, 0)
	}
	return b.Bytes()
}

func TestSectorFullVariants(t *testing.T) {
	cases := []struct {
		tag  int
		body []byte
		item bool
	}{
		{1, terrainBody(), false},
		{2, buildingBody("scheme20"), true},
		{2, buildingBody("scheme30"), false},
		{7, func() []byte {
			var b bytes.Buffer
			secU64(&b, 1)
			secU64(&b, 2)
			secU32(&b, 1)
			secU64(&b, 3)
			return b.Bytes()
		}(), false},
		{8, func() []byte { var b bytes.Buffer; secU32(&b, 1); secU64(&b, 3); return b.Bytes() }(), false},
		{9, func() []byte {
			var b bytes.Buffer
			secU32(&b, 1)
			secTokenW(&b, "t")
			secTokenW(&b, "m")
			secTokenW(&b, "l")
			secTokenW(&b, "v")
			secF32(&b, 1)
			secF32(&b, 2)
			secF32(&b, 3)
			secU32(&b, 1)
			secU32(&b, 1)
			secF32(&b, 0)
			secU32(&b, 1)
			secU64(&b, 1)
			return b.Bytes()
		}(), false},
		{11, func() []byte { var b bytes.Buffer; b.Write(make([]byte, 4+4+4+16)); secU64(&b, 1); return b.Bytes() }(), false},
		{13, func() []byte {
			var b bytes.Buffer
			secTokenW(&b, "t")
			secTokenW(&b, "l")
			secU64(&b, 1)
			secF32(&b, 0)
			secF32(&b, 0)
			return b.Bytes()
		}(), false},
		{21, nil, false},
		{22, func() []byte {
			var b bytes.Buffer
			secTokenW(&b, "c")
			secU32(&b, 1)
			secU64(&b, 2)
			secU64(&b, 3)
			secU32(&b, 1)
			secU64(&b, 4)
			return b.Bytes()
		}(), false},
		{23, func() []byte { var b bytes.Buffer; secU32(&b, 1); secTokenW(&b, "t"); secU64(&b, 1); return b.Bytes() }(), false},
		{34, triggerBody(), true},
		{35, func() []byte {
			var b bytes.Buffer
			secU64(&b, 1)
			secU64(&b, 2)
			secU32(&b, 1)
			secU64(&b, 3)
			return b.Bytes()
		}(), false},
		{36, signBody(true), true},
		{36, signBody(false), false},
		{37, func() []byte { var b bytes.Buffer; secTokenW(&b, "c"); secU64(&b, 1); secU64(&b, 2); return b.Bytes() }(), false},
		{38, func() []byte {
			var b bytes.Buffer
			secU32(&b, 1)
			secTokenW(&b, "t")
			secU32(&b, 1)
			secU64(&b, 1)
			secTokenW(&b, "r")
			secF32(&b, 1)
			return b.Bytes()
		}(), false},
		{39, func() []byte {
			var b bytes.Buffer
			for i := 0; i < 16; i++ {
				secF3(&b, [3]float32{})
			}
			secU16(&b, 1)
			secU16(&b, 1)
			secU64(&b, 1)
			secU32(&b, 1)
			for i := 0; i < 3; i++ {
				secTokenW(&b, "")
				secU16(&b, 0)
				secU8(&b, 0)
			}
			secU32(&b, 1)
			secF3(&b, [3]float32{})
			secF32(&b, 0)
			secU32(&b, 0)
			secU16(&b, 1)
			secTokenW(&b, "")
			secU16(&b, 0)
			secU16(&b, 1)
			secU32(&b, 0)
			secU16(&b, 1)
			secU16(&b, 1)
			secU32(&b, 1)
			secU32(&b, 0)
			secU32(&b, 1)
			secU16(&b, 0)
			secU16(&b, 0)
			secF3(&b, [3]float32{})
			secU32(&b, 1)
			secU16(&b, 0)
			secU16(&b, 0)
			secF3(&b, [3]float32{})
			return b.Bytes()
		}(), false},
		{42, mapAreaBody(3), true},
		{43, func() []byte {
			var b bytes.Buffer
			secF32(&b, 1)
			secF32(&b, 2)
			secU32(&b, 1)
			secTokenW(&b, "m")
			secF3(&b, [3]float32{})
			secU32(&b, 1)
			secU64(&b, 1)
			secU32(&b, 1)
			secU64(&b, 2)
			return b.Bytes()
		}(), false},
		{44, curveBody("0i03a", "m", 3), true},
		{44, curveBody("m", "m", 1), false},
		{45, func() []byte {
			var b bytes.Buffer
			secU32(&b, 1)
			secTokenW(&b, "t")
			secU32(&b, 1)
			secU64(&b, 1)
			secU32(&b, 1)
			secU64(&b, 1)
			secU32(&b, 1)
			secU64(&b, 1)
			secU32(&b, 1)
			secU32(&b, 0)
			secU32(&b, 0)
			secF32(&b, 0)
			secF32(&b, 0)
			secF3(&b, [3]float32{})
			secF3(&b, [3]float32{})
			secF32(&b, 0)
			return b.Bytes()
		}(), false},
		{46, cutsceneBody(), true},
		{47, func() []byte { var b bytes.Buffer; secU64String(&b, "h"); secU64(&b, 1); return b.Bytes() }(), false},
		{48, func() []byte {
			var b bytes.Buffer
			secU64(&b, 1)
			secF32(&b, 1)
			secF32(&b, 2)
			secU32(&b, 1)
			secU64(&b, 3)
			return b.Bytes()
		}(), false},
		{49, func() []byte {
			var b bytes.Buffer
			secTokenW(&b, "g")
			secU32(&b, 1)
			secU64(&b, 1)
			for i := 0; i < 2; i++ {
				secU64String(&b, "u")
				secU32(&b, 0)
			}
			return b.Bytes()
		}(), false},
	}
	for _, tc := range cases {
		res, err := secRun(t, tc.tag, tc.body)
		if err != nil {
			t.Fatalf("tag %d: %v", tc.tag, err)
		}
		if tc.item && len(res.Items) == 0 {
			t.Fatalf("tag %d: expected output item", tc.tag)
		}
	}
	// optional branches / errors
	if _, err := secRun(t, 42, mapAreaBody(9)); err == nil {
		t.Fatal("unknown MapAreaColor must fail")
	}
	var emptyCurve bytes.Buffer
	secU64(&emptyCurve, 1)
	secU64(&emptyCurve, 2)
	secU64(&emptyCurve, 0)
	secU64(&emptyCurve, 0)
	secF32(&emptyCurve, 0)
	secU32(&emptyCurve, 0)
	if _, err := secRun(t, 44, emptyCurve.Bytes()); err == nil {
		t.Fatal("empty subcurves must fail")
	}
	var badSign bytes.Buffer
	secTokenW(&badSign, "s")
	secU64(&badSign, 1)
	secTokenW(&badSign, "l")
	secTokenW(&badSign, "v")
	secU8(&badSign, 0)
	secU64String(&badSign, "tpl")
	secU32(&badSign, 0)
	secU32(&badSign, 1)
	secU32(&badSign, 0)
	secTokenW(&badSign, "a")
	secU32(&badSign, 1)
	secU16(&badSign, 9)
	secU32(&badSign, 0)
	if _, err := secRun(t, 36, badSign.Bytes()); err == nil {
		t.Fatal("unknown sign attr version must fail")
	}
	// Non-readError runtime panic (huge override allocation) is recovered as error.
	var hugeTrigger bytes.Buffer
	secU32(&hugeTrigger, 0) // tags
	secU32(&hugeTrigger, 0) // nodeUids
	secU32(&hugeTrigger, 1) // actions
	secTokenW(&hugeTrigger, "a")
	secU32(&hugeTrigger, 0x7fffffff)
	if _, err := secRun(t, 34, hugeTrigger.Bytes()); err == nil {
		t.Fatal("huge trigger allocation must be recovered as error")
	}
	// uint64String length out of range (Hookup name).
	var badHook bytes.Buffer
	secU64(&badHook, 1<<40)
	if _, err := secRun(t, 47, badHook.Bytes()); err == nil {
		t.Fatal("uint64String out-of-range must fail")
	}
}

func TestSectorCompoundChildren(t *testing.T) {
	var b bytes.Buffer
	secU64(&b, 0)
	secU32(&b, 2)
	b.Write(secBody(2, 0, buildingBody("scheme20")))
	b.Write(secBody(44, 0, curveBody("0i03a", "m", 1)))
	secU32(&b, 1)
	b.Write(secNode(9, 0))
	res, err := sector.ParseSector(secSector([][]byte{secBody(40, 0, b.Bytes())}, nil, nil), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 2 || len(res.Nodes) != 1 {
		t.Fatalf("compound children items=%d nodes=%d", len(res.Items), len(res.Nodes))
	}
}

func secU64String(b *bytes.Buffer, s string) {
	secU64(b, uint64(len(s)))
	b.WriteString(s)
}
