package platform

import (
	"testing"

	"ats-co-driver/internal/sys"
)

func TestNewWithSystem(t *testing.T) {
	s := sys.NewForTest(sys.KindDarwin, map[string]string{"CODRIVER_HOME": "/tmp/sys-home"}, nil)
	r := NewWithSystem(s, Config{Kind: "", Home: ""})
	if r.Kind() != KindDarwin || r.HomeDir() == "" || r.Exec() == nil {
		t.Fatalf("runtime: kind=%v home=%q", r.Kind(), r.HomeDir())
	}
	if out, code, err := r.Exec().Run("sh", "-c", "printf hi"); err != nil || code != 0 || out != "hi" {
		t.Fatalf("sys exec: %q %d %v", out, code, err)
	}
	if NewWithSystem(nil, Config{Kind: KindLinux, Home: "/h"}) == nil {
		t.Fatal("nil system")
	}
	var nilExec SysExec
	if _, code, err := nilExec.Run("x"); err == nil || code != -1 {
		t.Fatalf("nil exec: %d %v", code, err)
	}
}
