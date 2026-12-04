/* ScreenCaptureKit bridge for the ADR-026 screen capture port.
 *
 * The header is C (not Objective-C) so cgo can include it from capture_darwin.go;
 * the implementation in capture_bridge.m is Objective-C. Every function returns
 * an SCK_* status code and writes a human readable message into err/errlen.
 *
 * The bridge uses a pull model: the SCStream callback copies the newest BGRA
 * pixel buffer into a single owned slot and Go calls sck_session_pull() to take
 * it. No C code ever calls back into Go, which keeps the Go side free of cgo
 * callbacks and fully unit-testable through injectable native call seams.
 */
#ifndef CODRIVER_CAPTURE_BRIDGE_H
#define CODRIVER_CAPTURE_BRIDGE_H

#include <stddef.h>
#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

#define SCK_OK                0
#define SCK_ERR_UNAVAILABLE  -1
#define SCK_ERR_PERMISSION   -2
#define SCK_ERR_OBJC         -3
#define SCK_ERR_TIMEOUT      -4
#define SCK_ERR_BAD_ARG      -5
#define SCK_ERR_STREAM       -6
#define SCK_ERR_PLATFORM     -7

typedef struct sck_window_info {
    uint32_t window_id;
    int32_t  pid;
    int32_t  width;
    int32_t  height;
    int32_t  on_screen;
    char    *app_name; /* owned by the bridge, freed by sck_free_windows */
    char    *title;    /* owned by the bridge, freed by sck_free_windows */
} sck_window_info;

typedef struct sck_display_info {
    uint32_t display_id;
    int32_t  width;
    int32_t  height;
} sck_display_info;

typedef struct sck_session sck_session;

typedef struct sck_pixel_frame {
    const uint8_t *data;
    size_t         len;
    uint32_t       width;
    uint32_t       height;
    uint32_t       stride;
    int64_t        timestamp_ns;
} sck_pixel_frame;

/* sck_init_platform brings up NSApplication on the calling thread. It must run
 * on the process main thread before any capture session is created; returns
 * SCK_ERR_PLATFORM otherwise. */
int sck_init_platform(void);
int sck_platform_ready(void);

const char *sck_platform_error_string(int code);

int  sck_list_windows(sck_window_info **out, int *out_count, char *err, size_t errlen);
void sck_free_windows(sck_window_info *windows, int count);
int  sck_list_displays(sck_display_info **out, int *out_count, char *err, size_t errlen);
void sck_free_displays(sck_display_info *displays);

/* sck_session_start starts streaming scaled BGRA frames for a window
 * (window_id != 0) or a display (display_id). */
int  sck_session_start(uint64_t window_id, uint32_t display_id, int fps, int target_width,
                       sck_session **out, char *err, size_t errlen);
/* sck_session_pull waits up to timeout_ms for a new frame.
 * Returns 1 (frame filled), 0 (timeout) or a negative SCK_ERR_* code. */
int  sck_session_pull(sck_session *s, sck_pixel_frame *out, int timeout_ms);
/* sck_session_error copies the last fatal stream error message. */
void sck_session_error(sck_session *s, char *err, size_t errlen);
int  sck_session_stop(sck_session *s);
void sck_session_stats(sck_session *s, int64_t *frames, int64_t *dropped);

#ifdef __cplusplus
}
#endif

#endif /* CODRIVER_CAPTURE_BRIDGE_H */
