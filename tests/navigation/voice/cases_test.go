package voice

import (
	"strings"
	"testing"

	"ats-co-driver/internal/nav"
)

func runCase(t *testing.T, id string) {
	switch id {
	case "TBD-NAV-037a":
		if got := nav.SpokenDistance(500, false); !strings.Contains(got, "meters") {
			t.Fatalf("metric distance %q", got)
		}
	case "TBD-NAV-037b":
		if got := nav.SpokenDistance(2000, false); !strings.Contains(got, "kilometers") {
			t.Fatalf("metric km %q", got)
		}
	case "TBD-NAV-037c":
		if got := nav.SpokenDistance(500, true); !strings.Contains(got, "miles") && !strings.Contains(got, "yards") {
			t.Fatalf("imperial distance %q", got)
		}
	case "TBD-NAV-037d":
		if got := nav.SpokenTurn(nav.TurnLeft); !strings.Contains(got, "left") {
			t.Fatalf("spoken turn %q", got)
		}
	case "TBD-NAV-038a":
		if got := nav.SpokenTurn(nav.TurnRight); !strings.Contains(got, "right") {
			t.Fatalf("spoken right %q", got)
		}
	case "TBD-NAV-038b":
		if got := nav.SpokenTurn(nav.RoundR, 2); !strings.Contains(got, "2") {
			t.Fatalf("spoken roundabout %q", got)
		}
	case "TBD-NAV-038c":
		s := nav.NewVoiceCueScheduler(5000)
		if !s.ShouldSpeak("turn", 10000, false) || s.ShouldSpeak("turn", 12000, false) {
			t.Fatalf("cue scheduler dedupe failed")
		}
		if !s.ShouldSpeak("turn", 20000, true) {
			t.Fatalf("forced cue failed")
		}
	case "TBD-NAV-038d":
		s := nav.NewVoiceCueScheduler(5000)
		s.ShouldSpeak("a", 1000, false)
		if !s.ShouldSpeak("b", 2000, false) {
			t.Fatalf("different kind should speak")
		}
		s.Reset()
		if !s.ShouldSpeak("a", 3000, false) {
			t.Fatalf("reset failed")
		}
	case "TBD-NAV-038e":
		if nav.VoicePC != "pc" || nav.VoiceDevice != "device" || nav.VoiceOff != "off" {
			t.Fatalf("voice output constants")
		}
	case "TBD-NAV-039a":
		if got := nav.SpokenTurn(nav.Arrive); !strings.Contains(got, "Arrive") {
			t.Fatalf("arrive phrase %q", got)
		}
	case "TBD-NAV-039b":
		if got := nav.SpokenLanes([][]nav.BranchType{{nav.TurnLeft}}); !strings.Contains(got, "lane") {
			t.Fatalf("lane phrase %q", got)
		}
	case "TBD-NAV-039c":
		if got := nav.SpokenSign("  Exit 5  "); got != "Exit 5" {
			t.Fatalf("sign phrase %q", got)
		}
	default:
		t.Fatalf("unmapped case %s", id)
	}
}
