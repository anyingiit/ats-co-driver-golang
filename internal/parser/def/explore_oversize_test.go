package def

import (
	"fmt"
	"os"
	"testing"

	"ats-co-driver/internal/parser/scs"
)

func TestExploreOversize(t *testing.T) {
	dir := "/Users/user_laptop/Library/Application Support/Steam/steamapps/common/American Truck Simulator"
	_ = os.ReadDir
	a, err := scs.Open(dir + "/dlc_oversize.scs")
	if err != nil { t.Fatal(err) }
	for _, p := range []string{"def/oversize_offer_data.sii", "def/route.sii"} {
		b, err := a.Read(p)
		if err != nil { continue }
		fmt.Println("====", p)
		s := string(b)
		if len(s) > 1800 { s = s[:1800] }
		fmt.Println(s)
	}
	// ferry connection sample from ETS2? ATS may not have. check def.scs def/ferry dirs
	b, _ := a.Read("def/route.sii")
	_ = b
}
