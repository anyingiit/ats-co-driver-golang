// Package apptest — P3-WP6a/6b (platform + launcher) helper file.
//
// Added as a NEW file to the shared apptest package (phase-3-app-tests.md §4);
// other WPs add their own files. To avoid duplicate declarations with the
// server/suggest file (AppGoldenRef/AppGoldenRefs/AppGoldenByID/RepoRoot),
// this file uses the PL prefix for its own registry.
//
// P3 RED-first protocol: every generated test validates its declared golden
// ids and then fails with the exact marker P3-RED-UNIMPLEMENTED so the P3 gate
// can distinguish implementation-pending from compile errors/accidental passes.
// P4 replaces each RequireAppImpl call with real assertions while keeping the
// REQ/TBD/function/case names stable.
package apptest

import (
	"strings"
	"testing"
)

// PLGoldenRef describes a platform/launcher golden dependency.
// Status:
//   - synthetic-builder: P3 builds it deterministically from REQ schema;
//   - req-appendix: exact values/tables are specified by the REQ appendix in Source;
//   - sealed-reuse: a sealed clean-room asset may be reused as-is.
type PLGoldenRef struct {
	ID      string
	Purpose string
	Status  string
	Source  string
}

// PLGoldenRefs is the APP-01..APP-10 registry for the platform/launcher WP
// (docs/refactor/phase-3-app-tests.md section 5).
var PLGoldenRefs = []PLGoldenRef{
	{"APP-01", "platform path/env matrix (home/documents/gameDocs x darwin/win32/linux)", "synthetic-builder", "REQ-PLAT §1/§15"},
	{"APP-02", "Steam discovery layouts (registry values, libraryfolders.vdf, appmanifest.acf)", "synthetic-builder", "REQ-PLAT §2"},
	{"APP-03", "plugin artifact paths, SHA-256 idempotency, finalize argv, plugin-paths newline", "synthetic-builder", "REQ-PLAT §3 / REQ-LAUNCH §6"},
	{"APP-04", "controls discovery + 53-mix patch vectors + controls.sii variants", "synthetic-builder", "REQ-PLAT §5"},
	{"APP-05", "PC voice protocols (Piper args/line protocol, say/afplay argv, PowerShell JSONL, WAV variants)", "synthetic-builder", "REQ-PLAT §8-§12"},
	{"APP-06", "launcher setup HTTP request/response matrix incl. ADR-003 400/413/500/64KiB", "req-appendix", "REQ-LAUNCH §3/§11.3, ADR-003"},
	{"APP-07", "launcher.json / stamp.json / progress.json / plugin-paths / log-line bytes", "req-appendix", "REQ-LAUNCH §11"},
	{"APP-08", "map fingerprint, 4 phases, failure classification, report URL format", "req-appendix", "REQ-LAUNCH §7/§8"},
	{"APP-09", "voice download fixtures (.onnx/.json, content-length, 404, .part, interrupted stream)", "synthetic-builder", "REQ-LAUNCH §9"},
	{"APP-10", "CLI matrix, exit codes, single-instance lock, SIGTERM/ready lifecycle", "req-appendix", "REQ-LAUNCH §13/§19, ADR-013"},
}

// PLGoldenByID looks up an APP-xx platform/launcher registry entry.
func PLGoldenByID(id string) (PLGoldenRef, bool) {
	for _, ref := range PLGoldenRefs {
		if ref.ID == id {
			return ref, true
		}
	}
	return PLGoldenRef{}, false
}

// RequireAppImpl marks a P3 platform/launcher test whose P4 implementation is pending.
func RequireAppImpl(t *testing.T, id string) {
	t.Helper()
	t.Fatalf("P3-RED-UNIMPLEMENTED: %s (app implementation pending; see docs/refactor/reports/p3-wp6ab-platform-launcher.md)", id)
}

// RunAppSkeleton executes one REQ skeleton: it validates the interface anchor,
// the APP golden ids and then runs every declared case as an independent RED failure.
func RunAppSkeleton(t *testing.T, reqID, tbdID, iface string, goldenIDs, cases []string) {
	t.Helper()
	if !strings.HasPrefix(reqID, "REQ-") {
		t.Fatalf("P3-RED-SKELETON: invalid REQ id %q", reqID)
	}
	if !strings.HasPrefix(tbdID, "TBD-") {
		t.Fatalf("P3-RED-SKELETON: invalid TBD id %q (REQ %s)", tbdID, reqID)
	}
	if iface == "" {
		t.Fatalf("P3-RED-SKELETON: missing IFACE anchor for %s", reqID)
	}
	for _, gid := range goldenIDs {
		if _, ok := PLGoldenByID(gid); !ok {
			t.Fatalf("P3-RED-GOLDEN-UNDECLARED: %s is not declared in apptest.PLGoldenRefs (REQ %s)", gid, reqID)
		}
	}
	if len(cases) == 0 {
		t.Fatalf("P3-RED-SKELETON: %s declares no cases", reqID)
	}
	for _, name := range cases {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Helper()
			RequireAppImpl(t, reqID+"#"+name+" ("+tbdID+"; "+iface+")")
		})
	}
}
