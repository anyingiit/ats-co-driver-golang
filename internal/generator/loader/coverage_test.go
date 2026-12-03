package loader

import (
	"path/filepath"
	"runtime"
	"testing"

	"ats-co-driver/internal/mapdata"
)

var fixturePath = func() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "assets", "golden", "fixtures", "mini-map", "parser")
}()

func TestInternalLoaderCoverage(t *testing.T) {
	if got := hexUID("0xAb"); got != 0xab {
		t.Fatalf("uid=%x", got)
	}
	if got := hexUID(""); got != 0 {
		t.Fatalf("empty uid")
	}
	if got := hexUID("zz"); got != 0 {
		t.Fatalf("invalid uid=%x", got)
	}
	if len(uids([]any{"1", "f", nil})) != 3 {
		t.Fatalf("uids")
	}
	if str(1) != "" || num("x") != 0 || len(asList(nil)) != 0 || len(asMap(nil)) != 0 {
		t.Fatalf("helpers")
	}
	if v := vec(map[string]any{"x": 1.5, "y": 2.5}); v.X != 1.5 || v.Y != 2.5 {
		t.Fatalf("vec")
	}
	if _, err := Load("/no/such/dir", "usa", Options{IncludeHidden: true}); err == nil {
		t.Fatalf("missing dir must error")
	}
	if _, err := Load(fixturePath, "usa", Options{Keys: []string{"marketplace"}}); err == nil {
		t.Fatalf("missing key file must error")
	}
	bad := &mapdata.FocusOptions{Type: "bogus"}
	if _, err := Load(fixturePath, "usa", Options{IncludeHidden: true, Focus: bad}); err == nil {
		t.Fatalf("bad focus must error")
	}
	if _, err := Load(fixturePath, "usa", Options{IncludeHidden: true, Focus: &mapdata.FocusOptions{Type: "city", City: "nope"}}); err == nil {
		t.Fatalf("unknown city must error")
	}
}
