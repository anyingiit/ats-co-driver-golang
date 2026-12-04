//go:build darwin && cgo

package sys

/*
#include "capture_bridge.h"
#include <stdlib.h>
*/
import "C"

import "unsafe"

// The cgo entry points are function values so the darwin tests can substitute
// them and drive the adapter's decision branches headless. Each wrapper only
// marshals values; every branch lives in capture_bridge_convert.go.
var (
	cgoInitPlatform = func() int { return int(C.sck_init_platform()) }

	cgoListWindows = func() ([]nativeWindow, int, string) {
		var out *C.sck_window_info
		var count C.int
		buf := make([]byte, 512)
		code := C.sck_list_windows(&out, &count, (*C.char)(unsafe.Pointer(&buf[0])), C.size_t(len(buf)))
		msg := C.GoString((*C.char)(unsafe.Pointer(&buf[0])))
		return cWindows(out, int(count)), int(code), msg
	}

	cgoListDisplays = func() ([]nativeDisplay, int, string) {
		var out *C.sck_display_info
		var count C.int
		buf := make([]byte, 512)
		code := C.sck_list_displays(&out, &count, (*C.char)(unsafe.Pointer(&buf[0])), C.size_t(len(buf)))
		msg := C.GoString((*C.char)(unsafe.Pointer(&buf[0])))
		return cDisplays(out, int(count)), int(code), msg
	}

	cgoStartSession = func(cfg CaptureStreamConfig) (nativeSession, int, string) {
		var session *C.sck_session
		buf := make([]byte, 512)
		code := C.sck_session_start(C.uint64_t(cfg.WindowID), C.uint32_t(cfg.DisplayID), C.int(cfg.FPS), C.int(cfg.TargetWidth), &session,
			(*C.char)(unsafe.Pointer(&buf[0])), C.size_t(len(buf)))
		msg := C.GoString((*C.char)(unsafe.Pointer(&buf[0])))
		if int(code) != 0 {
			return nil, int(code), msg
		}
		return sessionOf(session), 0, msg
	}

	cgoPullSession = func(sess nativeSession, timeoutMS int) (nativeFrame, int, string) {
		var raw C.sck_pixel_frame
		ptr := (*C.sck_session)(sessionPtrOf(sess))
		code := C.sck_session_pull(ptr, &raw, C.int(timeoutMS))
		msg := ""
		if int(code) != 0 && int(code) != 1 {
			buf := make([]byte, 512)
			C.sck_session_error(ptr, (*C.char)(unsafe.Pointer(&buf[0])), C.size_t(len(buf)))
			msg = C.GoString((*C.char)(unsafe.Pointer(&buf[0])))
		}
		nf := nativeFrame{width: int(raw.width), height: int(raw.height), stride: int(raw.stride), status: int(code)}
		if raw.len > 0 {
			nf.data = C.GoBytes(unsafe.Pointer(raw.data), C.int(raw.len))
		}
		return nf, int(code), msg
	}

	cgoStopSession = func(sess nativeSession) int {
		ptr := (*C.sck_session)(sessionPtrOf(sess))
		clearSessionPtr(sess)
		return int(C.sck_session_stop(ptr))
	}
)

// sessionOf wraps a native session pointer as a Go session token.
func sessionOf(ptr *C.sck_session) nativeSession {
	return &cSession{ptr: unsafe.Pointer(ptr)}
}

// cWindows copies the native window array into Go values and frees it.
func cWindows(out *C.sck_window_info, count int) []nativeWindow {
	if out == nil || count <= 0 {
		return nil
	}
	defer C.sck_free_windows(out, C.int(count))
	items := unsafe.Slice(out, count)
	raw := make([]nativeWindow, 0, len(items))
	for _, it := range items {
		var app, title string
		if it.app_name != nil {
			app = C.GoString(it.app_name)
		}
		if it.title != nil {
			title = C.GoString(it.title)
		}
		raw = append(raw, nativeWindow{
			id: uint32(it.window_id), pid: int32(it.pid),
			width: int32(it.width), height: int32(it.height),
			onScreen: it.on_screen != 0, app: app, title: title,
		})
	}
	return raw
}

// cDisplays copies the native display array into Go values and frees it.
func cDisplays(out *C.sck_display_info, count int) []nativeDisplay {
	if out == nil || count <= 0 {
		return nil
	}
	defer C.sck_free_displays(out)
	items := unsafe.Slice(out, count)
	raw := make([]nativeDisplay, 0, len(items))
	for _, it := range items {
		raw = append(raw, nativeDisplay{id: uint32(it.display_id), width: int32(it.width), height: int32(it.height)})
	}
	return raw
}
