package protocol

import "encoding/json"

const defaultSettingsJSON = `{"units":"imperial","theme":"night","routeMode":"fastest","autoRouteJob":true,"suggestions":"ask","fuel":{"enabled":true,"thresholdPct":25,"prefer":"nearest"},"rest":{"enabled":true,"thresholdMin":60,"prefer":"any","planOnRoute":true,"useSpareTime":true,"durationMin":600},"speeding":{"enabled":true,"toleranceMph":5},"damage":{"enabled":true,"thresholdPct":10},"actionPrompt":{"enabled":true},"keepAwake":true,"delivery":{"windowHours":5},"voice":{"output":"pc","guidance":true,"stops":true,"suggestions":true,"rate":1,"volume":90,"pcVoice":"","earlyM":2000},"mapDlc":"owned","eta":{"fuelStopMin":15,"serviceStopMin":25,"pointStopMin":0,"lightWaitSec":15,"stopSignWaitSec":4},"junction":{"autoZoom":true,"leadSec":15,"lanes":true,"vibrate":true},"camera":{"enabled":true,"autoOnReverse":true},"layouts":{},"telltales":null,"telltalesHideOff":false,"buttons":["engine","light","hblight","flasher4way","lblinker","rblinker","wipers","parkingbrake","cruiectrl","horn","parking_cams","beacon"]}`

// DefaultSettings returns the legacy dashboard default settings tree (P5 evidence parity).
func DefaultSettings() map[string]any {
	var m map[string]any
	_ = json.Unmarshal([]byte(defaultSettingsJSON), &m)
	return m
}
