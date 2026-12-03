package cli

import (
	"bytes"
	"testing"
)

func TestInternalCLICoverage(t *testing.T) {
	var out, errOut bytes.Buffer
	r := New(&out, &errOut)
	if code := r.Run(nil); code != 1 {
		t.Fatalf("noargs=%d", code)
	}
	if code := r.Run([]string{"help"}); code != 0 {
		t.Fatalf("help=%d", code)
	}
	if code := r.Run([]string{"-h"}); code != 0 {
		t.Fatalf("h=%d", code)
	}
	if code := r.Run([]string{"unknown"}); code != 1 {
		t.Fatalf("unknown=%d", code)
	}
	if code := r.Run([]string{"map", "--help"}); code != 0 {
		t.Fatalf("cmd help=%d", code)
	}
	if code := r.Run([]string{"map"}); code != 1 {
		t.Fatalf("map error=%d", code)
	}
	if code := r.Run([]string{"map", "--input", "/no/such/dir", "--output", t.TempDir()}); code != 1 {
		t.Fatalf("map bad input=%d", code)
	}
	if names := Names(); len(names) != 12 {
		t.Fatalf("names=%d", len(names))
	}
}
