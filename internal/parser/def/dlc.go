package def

import (
	"regexp"
	"strings"

	"ats-co-driver/internal/parser/logger"
)

// DLC guard tables (REQ-PARSER-DEF-003; APPENDIX-DATA §2.2/§3.2).
// Keys are the .scs archive names; the guard value is the map element guard.
var atsScsSourceToDLCGuard = map[string]int{
	"base_map.scs": 0, "dlc_nevada.scs": 1, "dlc_arizona.scs": 2,
	"dlc_co.scs": 13, "dlc_id.scs": 9, "dlc_nm.scs": 3, "dlc_or.scs": 4,
	"dlc_tx.scs": 20, "dlc_ut.scs": 7, "dlc_wa.scs": 5, "dlc_ks.scs": 29,
	"dlc_mt.scs": 22, "dlc_ok.scs": 25, "dlc_wy.scs": 16, "dlc_ne.scs": 32,
	"dlc_ar.scs": 36, "dlc_mo.scs": 39, "dlc_ia.scs": 44, "dlc_la.scs": 47,
	"dlc_il.scs": 50,
}

var ets2ScsSourceToDLCGuard = map[string]int{
	"base_map.scs": 0, "dlc_east.scs": 1, "dlc_north.scs": 2, "dlc_fr.scs": 3,
	"dlc_it.scs": 4, "dlc_balt.scs": 6, "dlc_balkan_e.scs": 9, "dlc_iberia.scs": 11,
	"dlc_balkan_w.scs": 16, "dlc_greece.scs": 20, "dlc_polar.scs": 23,
	"dlc_feldbinder.scs": 19, "dlc_krone.scs": 15, "dlc_grece.scs": 20,
	"dlc_polar_circle.scs": 23,
}

var dlcNamePattern = regexp.MustCompile("dlc_[^.]+")

// extractDLCName returns the dlc_xxx part of a def file name ("" when absent).
func extractDLCName(filename string) string {
	return dlcNamePattern.FindString(filename)
}

// resolveDLCGuard applies the REQ-PARSER-DEF-003 guard lookup for the game
// application; unknown dlc archives fall back to guard 0 with a warning.
func resolveDLCGuard(log *logger.Logger, filename string, app Application) int {
	dlc := extractDLCName(filename)
	if dlc == "" {
		return 0
	}
	scsName := dlc + ".scs"
	table := atsScsSourceToDLCGuard
	if app == ETS2 {
		table = ets2ScsSourceToDLCGuard
	}
	guard, ok := table[scsName]
	if !ok {
		warnf(log, "unknown dlc guard for %s (%s); falling back to 0", dlc, filename)
		return 0
	}
	return guard
}

// resolveFerryConnectionGuard looks up a ferry connection guard in the ATS table
// first and the ETS2 table second, independent of the application
// (REQ-PARSER-DEF-012/032).
func resolveFerryConnectionGuard(log *logger.Logger, filename string) int {
	dlc := extractDLCName(filename)
	if dlc == "" {
		return 0
	}
	scsName := dlc + ".scs"
	if guard, ok := atsScsSourceToDLCGuard[scsName]; ok {
		return guard
	}
	if guard, ok := ets2ScsSourceToDLCGuard[scsName]; ok {
		return guard
	}
	warnf(log, "unknown dlc guard for %s (%s); falling back to 0", dlc, filename)
	return 0
}

// hasSeasonalSuffix reports the seasonal def files skipped by the main loop
// (REQ-PARSER-DEF-002).
func hasSeasonalSuffix(filename string) bool {
	return strings.Contains(filename, "xmas2023") || strings.Contains(filename, "mod_halloween_2025_event")
}
