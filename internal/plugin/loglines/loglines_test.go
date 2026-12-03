package loglines

import "testing"

func TestTemplates(t *testing.T) {
	if len(LogTemplates) != 21 {
		t.Fatalf("templates=%d want 21", len(LogTemplates))
	}
	seen := map[string]bool{}
	for _, s := range LogTemplates {
		if s == "" || seen[s] {
			t.Fatalf("bad template %q", s)
		}
		seen[s] = true
	}
}
