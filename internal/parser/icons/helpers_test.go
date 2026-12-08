package icons

import "testing"

func TestParseAux(t *testing.T) {
	text := "aux[0] : {1, 2, 3, 4}\naux[4] : {5,6,7,8}\naux[9] : {1,2,3,4}\naux[1] : {bad}\n"
	got := parseAux(text)
	if len(got) != 20 || got[0] != 1 || got[19] != 8 {
		t.Fatalf("parseAux = %v", got)
	}
	if parseAux("no aux") != nil {
		t.Fatal("parseAux without aux not nil")
	}
	if parseAux("aux[0] : {1,2,x,4}") != nil {
		t.Fatal("parseAux malformed not nil")
	}
}

func TestParseMaterial(t *testing.T) {
	text := []byte("effect : \"shader/sdf\"\n{\n source : \"/material/foo.dds\"\n aux[0] : {1,2,3,4}\n}\n")
	src, ok, err := parseMaterial(text, "material/ui/map/foo.mat")
	if err != nil || !ok || src.Path != "material/ui/map/material/foo.dds" || len(src.SDF) != 20 {
		t.Fatalf("parseMaterial = %+v %v %v", src, ok, err)
	}
	if _, ok, err := parseMaterial([]byte("nothing here"), "x.mat"); err != nil || ok {
		t.Fatalf("empty material = %v %v", ok, err)
	}
	if _, ok, err := parseMaterial([]byte("effect : \"foo\""), "x.mat"); err == nil || ok {
		t.Fatalf("missing texture = %v %v", ok, err)
	}
}
