package libsmap

import (
	"fmt"
	"regexp"
	"strings"
)

var dealerRegex = regexp.MustCompile("/truck_dealer/(?:truck_dealer_([^.]+).ppd$|([^/]+)/)")

// ToDealerLabel derives the truck dealer display name from a prefab path (REQ-MAP-006).
func ToDealerLabel(prefabPath string) (string, error) {
	if !strings.Contains(prefabPath, "/truck_dealer/") {
		return "", fmt.Errorf("prefab path is not a truck dealer: %q", prefabPath)
	}
	m := dealerRegex.FindStringSubmatch(prefabPath)
	if len(m) < 3 {
		return "", fmt.Errorf("malformed truck dealer path: %q", prefabPath)
	}
	dealer := m[1]
	if dealer == "" {
		dealer = m[2]
	}
	switch dealer {
	case "mb":
		return "Mercedes-Benz", nil
	case "westernstar":
		return "Western Star", nil
	case "daf", "man":
		return strings.ToUpper(dealer), nil
	case "freightliner", "international", "iveco", "kenworth", "mack", "peterbilt", "renault", "scania", "volvo":
		return strings.ToUpper(dealer[:1]) + dealer[1:], nil
	default:
		return "", fmt.Errorf("unknown dealer: %s", dealer)
	}
}

// GetBranchSuffix returns the company branch suffix for a company token, if any.
// The generated branchNoSuffix table is currently empty; tokens without a
// suffix (and unknown tokens) both resolve to "", false.
func GetBranchSuffix(companyToken string) (string, bool) {
	s, ok := branchSuffixes[companyToken]
	return s, ok
}
