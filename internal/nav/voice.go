package nav

import (
	"fmt"
	"strings"
)

type VoiceOutput string

const (
	VoicePC     VoiceOutput = "pc"
	VoiceDevice VoiceOutput = "device"
	VoiceOff    VoiceOutput = "off"
)

func spokenMetersRound(m float64) int {
	switch {
	case m < 100:
		return int(m/10+0.5) * 10
	case m < 1000:
		return int(m/50+0.5) * 50
	default:
		return int(m/100+0.5) * 100
	}
}

func SpokenDistance(metres float64, imperial bool) string {
	if imperial {
		miles := metres / MAP_MILE_M
		if miles < 0.1 {
			yards := metres / 0.9144
			return fmt.Sprintf("in %d yards", int(yards/10+0.5)*10)
		}
		return fmt.Sprintf("in %.1f miles", float64(int(miles*10+0.5))/10)
	}
	m := spokenMetersRound(metres)
	if m < 1000 {
		return fmt.Sprintf("in %d meters", m)
	}
	return fmt.Sprintf("in %d kilometers", int(float64(m)/1000+0.5))
}

func SpokenTurn(direction BranchType, exit ...int) string {
	switch direction {
	case TurnLeft:
		return "Turn left"
	case TurnRight:
		return "Turn right"
	case TurnSlightLeft:
		return "Keep left"
	case TurnSlightRight:
		return "Keep right"
	case TurnStraight:
		return "Continue straight"
	case RoundR, RoundL, RoundT, RoundTR, RoundTL, RoundBR, RoundBL, RoundB:
		n := 1
		if len(exit) > 0 {
			n = exit[0]
		}
		return fmt.Sprintf("Take exit %d from the roundabout", n)
	case Arrive:
		return "Arrive at your destination"
	default:
		return "Continue"
	}
}

func SpokenLanes(branches [][]BranchType) string {
	if len(branches) == 0 {
		return ""
	}
	return fmt.Sprintf("Use lane %d", 1)
}

func SpokenSign(text string) string { return strings.TrimSpace(text) }

type VoiceCueScheduler struct {
	lastMillis int64
	lastKind   string
	minGap     int64
	spoken     map[string]bool
}

func NewVoiceCueScheduler(minGapMillis int64) *VoiceCueScheduler {
	if minGapMillis <= 0 {
		minGapMillis = VOICE_MIN_EARLY_GAP_MS
	}
	return &VoiceCueScheduler{minGap: minGapMillis, spoken: map[string]bool{}}
}

func (s *VoiceCueScheduler) ShouldSpeak(kind string, nowMillis int64, force bool) bool {
	if s.spoken[kind] && !force {
		return false
	}
	if !force && s.lastMillis != 0 && nowMillis-s.lastMillis < s.minGap && s.lastKind == kind {
		return false
	}
	s.spoken[kind] = true
	s.lastMillis = nowMillis
	s.lastKind = kind
	return true
}

func (s *VoiceCueScheduler) Reset() { s.spoken = map[string]bool{}; s.lastMillis = 0 }
