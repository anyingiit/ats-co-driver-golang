//go:build fixture

package web

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const quote = string(rune(34))

// REQ: REQ-WEB-002,REQ-WEB-100,REQ-WEB-101
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPage_DomIdsFixture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "tests", "fixtures", "web", "dom-ids.json"))
	if err != nil {
		t.Fatalf("read dom-ids fixture: %v", err)
	}
	var want map[string][]string
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatalf("parse dom-ids: %v", err)
	}
	files := map[string]string{"index": "assets/web/index.html", "connect": "assets/web/connect.html", "setup": "assets/web/setup.html"}
	for page, ids := range want {
		body := readText(t, files[page])
		found := findIds(body)
		for _, id := range ids {
			if !found[id] {
				t.Fatalf("%s missing id %q", page, id)
			}
		}
	}
}

func findIds(body string) map[string]bool {
	found := map[string]bool{}
	parts := strings.Split(body, "id="+quote)
	for _, p := range parts[1:] {
		if i := strings.Index(p, quote); i > 0 {
			found[p[:i]] = true
		}
	}
	return found
}

// REQ: REQ-WEB-002,REQ-WEB-003,REQ-WEB-008
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPage_ScriptsFixture(t *testing.T) {
	body := readText(t, "assets/web/index.html")
	order := []string{"maplibre-gl.js", "widgets.js", "app.js"}
	pos := -1
	for _, s := range order {
		i := strings.Index(body, s)
		if i < 0 {
			t.Fatalf("script %s missing", s)
		}
		if i <= pos {
			t.Fatalf("script order wrong at %s", s)
		}
		pos = i
	}
}

// REQ: REQ-WEB-005
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPage_PwaFixture(t *testing.T) {
	var m map[string]any
	if err := json.Unmarshal([]byte(readText(t, "assets/web/manifest.webmanifest")), &m); err != nil {
		t.Fatalf("manifest parse: %v", err)
	}
	for _, k := range []string{"name", "short_name", "start_url", "display", "orientation", "background_color", "theme_color", "icons"} {
		if _, ok := m[k]; !ok {
			t.Fatalf("manifest missing %s", k)
		}
	}
	icons, _ := m["icons"].([]any)
	if len(icons) == 0 {
		t.Fatal("manifest icons empty")
	}
}

// REQ: REQ-WEB-007
// IFACE: docs/05-interfaces/web.ts
func TestGoTestWEBPage_StringsFixture(t *testing.T) {
	body := readText(t, "assets/web/index.html")
	hasAll(t, body, []string{"ATS Co-Driver", "lang=" + quote + "en" + quote, "translate=" + quote + "no" + quote})
}
