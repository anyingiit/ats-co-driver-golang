package parser

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"ats-co-driver/internal/parser/def"
	"ats-co-driver/internal/parser/logger"
	"ats-co-driver/internal/parser/scs"
)

// TestDefRealATSTree is the optional P5 real-data integration check for the def
// pipeline. It is skipped unless CODRIVER_ATS_DIR points at a real ATS install
// (the sealed golden mini-map remains the deterministic CI oracle).
func TestDefRealATSTree(t *testing.T) {
	dir := os.Getenv("CODRIVER_ATS_DIR")
	if dir == "" {
		t.Skip("CODRIVER_ATS_DIR not set; real ATS def data is a P5/local check")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Skipf("CODRIVER_ATS_DIR unreadable: %v", err)
	}
	var names []string
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".scs") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	var archives []*scs.Archive
	for _, name := range names {
		archive, err := scs.Open(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		archives = append(archives, archive)
	}
	if len(archives) == 0 {
		t.Skip("no readable .scs archives in CODRIVER_ATS_DIR")
	}
	t.Cleanup(func() {
		for _, archive := range archives {
			_ = archive.Close()
		}
	})
	entriesView := def.NewArchiveEntries(archives...)
	if _, err := entriesView.Files("def"); err != nil {
		t.Skipf("merged archives do not contain a def directory: %v", err)
	}
	log := logger.New(logger.Warn)
	result, err := def.Parse(entriesView, def.Options{Application: def.ATS, Logger: log})
	if err != nil {
		t.Fatalf("real ATS def parse: %v", err)
	}
	// P1 full ATS baselines: 21 countries, 217 companies, 302 cargoes,
	// 212 road looks, 1755 building models, 110 achievements, 91 routes,
	// 1402 mileage targets (P1 parser output 2026-12-03).
	if result.Countries.Len() < 20 || result.Companies.Len() < 200 || result.Cargoes.Len() < 250 {
		t.Fatalf("real def counts too small: countries=%d companies=%d cargoes=%d",
			result.Countries.Len(), result.Companies.Len(), result.Cargoes.Len())
	}
	if result.RoadLooks.Len() < 150 || result.Models.Len() < 1000 || result.MileageTargets.Len() < 1000 {
		t.Fatalf("real def counts too small: roadLooks=%d models=%d mileage=%d",
			result.RoadLooks.Len(), result.Models.Len(), result.MileageTargets.Len())
	}
	if result.Prefabs.Len() < 1000 || result.Signs.Len() < 1000 || result.Achievements.Len() < 80 {
		t.Fatalf("real def counts too small: prefabs=%d signs=%d achievements=%d",
			result.Prefabs.Len(), result.Signs.Len(), result.Achievements.Len())
	}
	if got := len(result.DefData()); got != 10 {
		t.Fatalf("DefData keys = %d, want 10", got)
	}
	for _, token := range []string{"california", "nevada"} {
		country, ok := result.Countries.Get(token)
		if !ok || country.Name == "" || country.Code == "" {
			t.Fatalf("real country %s = %+v ok=%v", token, country, ok)
		}
		if country.TruckSpeedLimits.Len() == 0 {
			t.Fatalf("real country %s has no truck speed limits", token)
		}
	}
	austin, ok := result.Cities.Get("los_angeles")
	if !ok || austin.Name != "Los Angeles" {
		t.Fatalf("real city los_angeles = %+v ok=%v", austin, ok)
	}
	if result.Vegetation.Len() == 0 || result.Viewpoints.Len() == 0 {
		t.Fatalf("real vegetation/viewpoints empty: %d/%d", result.Vegetation.Len(), result.Viewpoints.Len())
	}
}
