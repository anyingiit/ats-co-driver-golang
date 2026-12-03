package loglines

// LogTemplates are the 21 documented plugin.log line templates (REQ-PLUG 2.9.2).
var LogTemplates = []string{
	"plugin-sidecar starting",
	"ipc listening endpoint=%s",
	"ipc client connected sessions=%d",
	"plugin telemetry ready game=%s",
	"telemetry first frame seq=%d",
	"telemetry frames received=%d",
	"configuration applied id=%s attrs=%d",
	"gameplay event name=%s time=%d",
	"input press mix=%d hold=%d",
	"input device registered name=%s inputs=%d",
	"dashboard websocket connected",
	"dashboard websocket disconnected",
	"dashboard websocket hello sent",
	"http state served bytes=%d",
	"http static served path=%s status=%d",
	"http request method=%s path=%s status=%d",
	"sidecar panic recovered error=%v",
	"malformed frame dropped bytes=%d",
	"oversized frame dropped bytes=%d",
	"ipc reconnect attempt count=%d",
	"plugin-sidecar stopping",
}
