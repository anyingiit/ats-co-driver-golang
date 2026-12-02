package def

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"ats-co-driver/internal/libs/jsonx"
	"ats-co-driver/internal/parser/logger"
	"ats-co-driver/internal/parser/scs"
)

func openRealArchives(t *testing.T) *ArchiveEntries {
	dir := os.Getenv("CODRIVER_ATS_DIR")
	if dir == "" {
		dir = "/Users/user_laptop/Library/Application Support/Steam/steamapps/common/American Truck Simulator"
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Skipf("no ATS dir: %v", err)
	}
	var names []string
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".scs") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	var archives []*scs.Archive
	for _, n := range names {
		a, err := scs.Open(filepath.Join(dir, n))
		if err != nil {
			continue
		}
		archives = append(archives, a)
	}
	t.Cleanup(func() {
		for _, a := range archives {
			a.Close()
		}
	})
	return NewArchiveEntries(archives...)
}

func TestRealParseDef(t *testing.T) {
	entries := openRealArchives(t)
	log := logger.New(logger.Warn)
	res, err := Parse(entries, Options{Application: ATS, Logger: log})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	fmt.Printf("cities=%d countries=%d companies=%d cargoes=%d ferries=%d prefabs=%d models=%d roadLooks=%d signs=%d vegetation=%d mileage=%d viewpoints=%d achievements=%d routes=%d warnings=%d\n",
		res.Cities.Len(), res.Countries.Len(), res.Companies.Len(), res.Cargoes.Len(),
		res.Ferries.Len(), res.Prefabs.Len(), res.Models.Len(), res.RoadLooks.Len(),
		res.Signs.Len(), res.Vegetation.Len(), res.MileageTargets.Len(), res.Viewpoints.Len(),
		res.Achievements.Len(), res.Routes.Len(), len(log.Lines))
	for i, l := range log.Lines {
		if i > 25 {
			break
		}
		fmt.Println("WARN:", l)
	}
	// Write def data for external diff against P1 output.
	outDir := "/tmp/godef"
	os.MkdirAll(outDir, 0o755)
	for k, v := range res.DefData() {
		jsonBytes := []byte(renderForCheck(v))
		os.WriteFile(filepath.Join(outDir, "usa-"+k+".json"), jsonBytes, 0o644)
	}
}

func renderForCheck(v any) string {
	return renderJSON(v, 0)
}

func renderJSON(v any, indent int) string {
	// minimal renderer reusing jsonx
	return jsonRender(v)
}

func jsonRender(v any) string {
	b, err := jsonxMarshalIndent(v)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func jsonxMarshalIndent(v any) ([]byte, error) {
	return jsonx.NewEncoderNoHTML().MarshalIndent(v, "", "  ")
}
