package def

import (
	"fmt"
	"strings"
	"testing"
)

func TestInspectMileage(t *testing.T) {
	entries := openRealArchives(t)
	b, err := entries.Read("def/sign/mileage_targets.sii")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, tok := range []string{"ca_susanvill", "ca_janesvill", "ca_nv_sl395n", "nv_lasvegas"} {
		idx := strings.Index(s, "mileage."+tok+" ")
		if idx < 0 {
			idx = strings.Index(s, "mileage."+tok+"\n")
		}
		if idx < 0 {
			fmt.Println("NOT FOUND", tok)
			continue
		}
		end := strings.Index(s[idx:], "}")
		fmt.Printf("=== %s ===\n%s\n", tok, s[idx:idx+end+1])
	}
}
