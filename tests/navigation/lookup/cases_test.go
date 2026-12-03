package lookup

import (
	"testing"

	"ats-co-driver/internal/nav"
	"ats-co-driver/tests/navigation/internal/navtest"
)

func load(t *testing.T) nav.NavigationData {
	t.Helper()
	nd, err := nav.LoadNavigationData(navtest.Golden("fixtures/mini-map"))
	if err != nil {
		t.Fatal(err)
	}
	return nd
}

func runCase(t *testing.T, id string) {
	nd := load(t)
	switch id {
	case "TBD-NAV-047a":
		if len(nd.Graph) == 0 || len(nd.NodeLUT) == 0 {
			t.Fatalf("graph load empty")
		}
	case "TBD-NAV-047b":
		if len(nd.Cities) != 2 || nd.Cities[0].Name != "Alpha" {
			t.Fatalf("cities %+v", nd.Cities)
		}
	case "TBD-NAV-047c":
		if len(nd.Signs) != 2 {
			t.Fatalf("signs %d", len(nd.Signs))
		}
	case "TBD-NAV-047d":
		if len(nd.Pois) == 0 {
			t.Fatalf("pois empty")
		}
	case "TBD-NAV-047e":
		if idx := nav.BuildSignIndex(nd.Signs); len(idx) == 0 {
			t.Fatalf("sign index empty")
		}
	case "TBD-NAV-047f":
		if idx := nav.BuildPoiIndex(nd.Pois); len(idx) == 0 {
			t.Fatalf("poi index empty")
		}
	case "TBD-NAV-048a":
		idx := nav.BuildSignIndex(nd.Signs)
		if len(idx["01"]) != 1 {
			t.Fatalf("sign idx %+v", idx)
		}
	case "TBD-NAV-048b":
		if len(nav.FilterPois(nd.Pois, map[string]bool{"gas_ico": true})) == 0 {
			t.Fatalf("gas filter empty")
		}
	case "TBD-NAV-048c":
		if len(nav.FilterPois(nd.Pois, map[string]bool{"parking_ico": true})) == 0 {
			t.Fatalf("parking filter empty")
		}
	case "TBD-NAV-048d":
		if len(nav.FilterPois(nd.Pois, nil)) != len(nd.Pois) {
			t.Fatalf("nil filter must keep all")
		}
	case "TBD-NAV-048e":
		if got := nav.FilterPois(nd.Pois, map[string]bool{"unknown": true}); len(got) != 0 {
			t.Fatalf("unknown filter got %d", len(got))
		}
	case "TBD-NAV-048f":
		if !nav.GuardOk(nil, 0) || !nav.GuardOk(map[int]bool{5: true}, 5) {
			t.Fatalf("guard ok mismatch")
		}
	case "TBD-NAV-048g":
		if nav.GuardOk(map[int]bool{5: true}, 6) {
			t.Fatalf("guard should be filtered")
		}
	case "TBD-NAV-048h":
		usable := nav.UsableNodes(nd.Graph, nil)
		if len(usable) != len(nd.Graph) {
			t.Fatalf("usable nodes %d/%d", len(usable), len(nd.Graph))
		}
	case "TBD-NAV-048i":
		if names := nav.OwnedStateNames([]string{"dlc_tx.scs", "dlc_or.scs"}); len(names) != 2 || names[0] != "OR" {
			t.Fatalf("owned states %v", names)
		}
	case "TBD-NAV-048j":
		if names := nav.OwnedStateNames(nil); len(names) != 0 {
			t.Fatalf("owned states empty")
		}
	case "TBD-NAV-048k":
		if names := nav.OwnedStateNames([]string{"base_map.scs"}); len(names) != 0 {
			t.Fatalf("base map must not be a state")
		}
	case "TBD-NAV-049a":
		gs, err := nav.ToGameState("usa", false, 720)
		if err != nil || !gs.Valid || gs.Minutes != 720 {
			t.Fatalf("game state %+v err=%v", gs, err)
		}
	case "TBD-NAV-049b":
		if _, err := nav.ToGameState("mars", false, 1); err == nil {
			t.Fatalf("unknown map must error")
		}
		if _, err := nav.ToGameState("usa", false, -1); err == nil {
			t.Fatalf("negative minutes must error")
		}
	case "TBD-NAV-050a":
		if gs, _ := nav.ToGameState("europe", true, 10); gs.Game != nav.MapEurope || !gs.Paused {
			t.Fatalf("europe state %+v", gs)
		}
	case "TBD-NAV-051a":
		if nav.ToThemeMode(12) != nav.ThemeLight {
			t.Fatalf("noon must be light")
		}
	case "TBD-NAV-051b":
		if nav.ToThemeMode(22) != nav.ThemeDark || nav.ToThemeMode(2) != nav.ThemeDark {
			t.Fatalf("night must be dark")
		}
	case "TBD-NAV-051c":
		if nav.ToThemeMode(6) != nav.ThemeLight || nav.ToThemeMode(18) != nav.ThemeDark {
			t.Fatalf("theme boundaries wrong")
		}
	case "TBD-NAV-051d":
		if nav.ToThemeMode(372) != nav.ThemeLight {
			t.Fatalf("theme normalize wrong")
		}
	case "TBD-NAV-051e":
		if nav.ToThemeMode(-1) != nav.ThemeDark {
			t.Fatalf("negative hour wrong")
		}
	default:
		t.Fatalf("unmapped case %s", id)
	}
}
