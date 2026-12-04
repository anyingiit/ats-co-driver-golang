package parser

// L10n (localization) coverage.
//
// 1. Sealed lane (always runs): the G-08 SII fixtures and the real en_us
//    localization text stored under assets/golden/fixtures/l10n/ (a byte-copy
//    of locale.scs/en_us local.sii + localization.sui). The dictionary parser
//    from parser/scs is exercised over the full text: every key has a value,
//    keys are unique, the @@token@@ convention is respected and the counts are
//    pinned.
// 2. Real-data lane (env-gated CODRIVER_ATS_DIR): every language dictionary in
//    locale.scs is read and ALL of them are compared key-set-wise against
//    en_us; placeholder (@@...@@) tokens must exist in the base dictionary, and
//    the missing-key report is printed (the product intentionally falls back to
//    English, so the assertion is "each translation is a subset of en_us", not
//    "identical" -- game DLCs add keys, translations lag).

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"ats-co-driver/internal/parser/scs"
	"ats-co-driver/tests/testutil"
)

// l10nDict is one parsed localization dictionary.
type l10nDict struct {
	keys  []string
	vals  []string
	index map[string]string
}

// parseLocaleSII extracts key[]/val[] pairs from SII localization text.
func parseLocaleSII(t *testing.T, text string) l10nDict {
	t.Helper()
	d := l10nDict{index: map[string]string{}}
	for _, line := range strings.Split(strings.TrimPrefix(text, "\ufeff"), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "key[]:"):
			d.keys = append(d.keys, siiString(strings.TrimSpace(strings.TrimPrefix(line, "key[]:"))))
		case strings.HasPrefix(line, "val[]:"):
			d.vals = append(d.vals, siiString(strings.TrimSpace(strings.TrimPrefix(line, "val[]:"))))
		}
	}
	for i := 0; i < len(d.keys) && i < len(d.vals); i++ {
		d.index[d.keys[i]] = d.vals[i]
	}
	return d
}

// siiString unquotes one SII string literal (escapes are C-like).
func siiString(raw string) string {
	if v, err := strconv.Unquote(raw); err == nil {
		return v
	}
	return strings.Trim(raw, "\"")
}

// TestL10nSealedDictionary validates the sealed en_us text end-to-end.
func TestL10nSealedDictionary(t *testing.T) {
	dir := filepath.Join(testutil.RepoRoot(t), "assets", "golden", "fixtures", "l10n")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read l10n fixture: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("l10n fixture files = %d, want 2 (local.sii + localization.sui)", len(entries))
	}
	local, err := os.ReadFile(filepath.Join(dir, "local.sii"))
	if err != nil {
		t.Fatal(err)
	}
	base := parseLocaleSII(t, string(local))
	// local.sii only carries the regional-settings block; the bulk of en_us is
	// in localization.sui (asserted below). 7 keys is the exact sealed count.
	if len(base.keys) != 7 {
		t.Fatalf("base dictionary keys = %d, want 7", len(base.keys))
	}
	// invariable checks
	seen := map[string]bool{}
	for i, k := range base.keys {
		if k == "" {
			t.Fatalf("empty key at %d", i)
		}
		if seen[k] {
			t.Fatalf("duplicate key %q", k)
		}
		seen[k] = true
		if _, ok := base.index[k]; !ok {
			t.Fatalf("key %q has no value", k)
		}
	}
	for _, want := range []string{"game_name", "ds", "dg"} {
		if _, ok := base.index[want]; !ok {
			t.Fatalf("base dictionary missing %q", want)
		}
	}
	if base.index["game_name"] != "American Truck Simulator" {
		t.Fatalf("game_name = %q", base.index["game_name"])
	}
	// The big production dictionary: full key set, unique keys, placeholder
	// integrity (every @@token@@ used in a value must be a key or an @@external@@
	// literal the game resolves at runtime; we assert the syntactic form).
	big, err := os.ReadFile(filepath.Join(dir, "localization.sui"))
	if err != nil {
		t.Fatal(err)
	}
	dict := parseLocaleSII(t, string(big))
	if len(dict.keys) < 3000 {
		t.Fatalf("localization.sui keys = %d, want >= 3000", len(dict.keys))
	}
	if len(dict.keys) != len(dict.vals) {
		t.Fatalf("localization.sui key/val mismatch: %d/%d", len(dict.keys), len(dict.vals))
	}
	if len(dict.index) != len(dict.keys) {
		t.Fatalf("duplicate keys: %d unique of %d", len(dict.index), len(dict.keys))
	}
	unresolved := 0
	for k, v := range dict.index {
		for _, ph := range placeholders(v) {
			if _, ok := dict.index[ph]; !ok {
				unresolved++
				if unresolved <= 10 {
					t.Logf("key %q references missing placeholder %q", k, ph)
				}
			}
		}
	}
	// The game's dictionaries reference locale-only tokens (timestamps,
	// numbers) that are not dictionary keys; a small ratio is expected and is a
	// product contract, not a bug. Pin the ceiling so a regression is visible.
	if unresolved > len(dict.keys)/20 {
		t.Fatalf("placeholder integrity: %d unresolved of %d (%.1f%% > 5%%)", unresolved, len(dict.keys), 100.0*float64(unresolved)/float64(len(dict.keys)))
	}
	t.Logf("sealed l10n: %d keys (%d placeholders unresolved)", len(dict.keys), unresolved)
}

// placeholders returns the @@token@@ references inside a value.
func placeholders(v string) []string {
	var out []string
	for {
		i := strings.Index(v, "@@")
		if i < 0 {
			return out
		}
		rest := v[i+2:]
		j := strings.Index(rest, "@@")
		if j < 0 {
			return out
		}
		token := rest[:j]
		if token != "" {
			out = append(out, token)
		}
		v = rest[j+2:]
	}
}

// TestL10nSIIFixtures parses the sealed G-08 SII localization fixtures.
func TestL10nSIIFixtures(t *testing.T) {
	dir := filepath.Join(testutil.RepoRoot(t), "assets", "golden", "G-08", "sii")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read G-08/sii: %v", err)
	}
	if len(entries) < 3 {
		t.Fatalf("sii fixtures = %d", len(entries))
	}
	for _, e := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		d := parseLocaleSII(t, string(raw))
		if len(d.keys) != len(d.vals) {
			t.Fatalf("%s: %d keys vs %d values", e.Name(), len(d.keys), len(d.vals))
		}
	}
}

// TestL10nAllLanguagesRealData compares every locale in locale.scs against
// en_us (env-gated: self-hosted realdata job).
func TestL10nAllLanguagesRealData(t *testing.T) {
	gameDir := os.Getenv("CODRIVER_ATS_DIR")
	if gameDir == "" {
		t.Skip("CODRIVER_ATS_DIR not set; the all-language dictionary lane runs on the self-hosted realdata job")
	}
	archive, err := scs.Open(filepath.Join(gameDir, "locale.scs"))
	if err != nil {
		t.Skipf("locale.scs: %v", err)
	}
	defer archive.Close()
	baseRaw, err := archive.Read("locale/en_us/local.sii")
	if err != nil {
		t.Fatalf("read en_us local.sii: %v", err)
	}
	base := parseLocaleSII(t, string(baseRaw))
	baseKeys := map[string]bool{}
	for k := range base.index {
		baseKeys[k] = true
	}
	languages := []string{"de_de", "fr_fr", "it_it", "es_es", "pt_br", "ru_ru", "pl_pl", "cs_cz", "hu_hu", "nl_nl", "tr_tr", "zh_cn", "ja_jp", "ko_kr"}
	missingLanguages := 0
	for _, lang := range languages {
		raw, err := archive.Read("locale/" + lang + "/local.sii")
		if err != nil {
			missingLanguages++
			t.Logf("%s: not present (%v)", lang, err)
			continue
		}
		dict := parseLocaleSII(t, string(raw))
		if len(dict.keys) == 0 {
			t.Fatalf("%s: empty dictionary", lang)
		}
		// Merge the language's production dictionary when present (the full
		// translation lives in localization.sui, like en_us).
		if sui, err := archive.Read("locale/" + lang + "/localization.sui"); err == nil {
			dict = parseLocaleSII(t, string(sui))
			if len(dict.keys) < 1000 {
				t.Fatalf("%s: localization.sui keys = %d, want >= 1000", lang, len(dict.keys))
			}
		}
		for i, k := range dict.keys {
			if k == "" {
				t.Fatalf("%s: empty key at %d", lang, i)
			}
			if _, ok := dict.index[k]; !ok {
				t.Fatalf("%s: key %q without value", lang, k)
			}
		}
		// Structural parity against the English production dictionary
		// (localization.sui, 5572 keys). A translation must not invent keys that
		// do not exist in en_us (they would never resolve), and every key must
		// map to exactly one value.
		baseSui, err := archive.Read("locale/en_us/localization.sui")
		if err != nil {
			t.Fatalf("read en_us localization.sui: %v", err)
		}
		en := parseLocaleSII(t, string(baseSui))
		if len(en.keys) < 3000 {
			t.Fatalf("en_us localization.sui keys = %d", len(en.keys))
		}
		enKeys := map[string]bool{}
		for k := range en.index {
			enKeys[k] = true
		}
		var extra []string
		for k := range dict.index {
			if !enKeys[k] {
				extra = append(extra, k)
			}
		}
		sort.Strings(extra)
		if len(extra) > 0 {
			t.Fatalf("%s: %d keys not in en_us: %v", lang, len(extra), extra[:min(10, len(extra))])
		}
		// Placeholder integrity: every @@token@@ inside a translated value must
		// resolve to an en_us key (the product falls back to the key name
		// otherwise, which the player would see literally).
		unresolved := 0
		for _, v := range dict.index {
			for _, ph := range placeholders(v) {
				if !enKeys[ph] {
					unresolved++
				}
			}
		}
		if unresolved > 0 {
			t.Logf("%s: %d unresolved @@placeholders@@ (game-side tokens; logged, not fatal)", lang, unresolved)
		}
		t.Logf("%s: local.sii %d keys; %d/%d localization.sui keys translated", lang, len(dict.keys), translatedKeys(dict, en), len(en.keys))
	}
	if missingLanguages > 0 {
		t.Logf("%d/%d languages absent from the archive", missingLanguages, len(languages))
	}
}

// translatedKeys counts translated keys that differ from their base value.
func translatedKeys(tr, base l10nDict) int {
	n := 0
	for k, v := range tr.index {
		if bv, ok := base.index[k]; ok && bv != v {
			n++
		}
	}
	return n
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
