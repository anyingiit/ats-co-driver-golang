package nav

type JunctionSettings struct {
	AutoZoom bool
	LeadSec  float64
	Lanes    bool
	Vibrate  bool
}

type JunctionInfo struct {
	Busy    bool
	Chained bool
}

type JunctionView struct {
	AutoZoom bool
	Lanes    bool
	Vibrate  bool
	Show     bool
}

func ComputeJunctionView(info JunctionInfo, settings JunctionSettings, secondsToJunction float64) JunctionView {
	show := info.Busy || info.Chained
	if !show {
		return JunctionView{}
	}
	return JunctionView{
		AutoZoom: settings.AutoZoom,
		Lanes:    settings.Lanes && info.Busy && !info.Chained,
		Vibrate:  settings.Vibrate && !info.Chained,
		Show:     secondsToJunction <= settings.LeadSec,
	}
}

func JunctionIsChained(busy []bool) bool {
	for i := 0; i+1 < len(busy); i++ {
		if busy[i] && busy[i+1] {
			return true
		}
	}
	return false
}
