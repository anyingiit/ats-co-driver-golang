/* ScreenCaptureKit bridge implementation (Objective-C).
 *
 * Design notes:
 *  - Pull model: the SCStream callback copies the newest BGRA pixel buffer into
 *    a single owned slot under a mutex; Go calls sck_session_pull() to take it.
 *    A full slot when a new frame arrives means the consumer is behind, so the
 *    older frame is overwritten and counted as a drop (drop-oldest backpressure,
 *    mirrored by capture.Manager). No C code ever calls back into Go.
 *  - The process must be connected to the WindowServer before an SCStream is
 *    created; sck_init_platform() materialises NSApplication for that and must
 *    run on the process main thread.
 */
#import <Foundation/Foundation.h>
#import <AppKit/AppKit.h>
#import <CoreMedia/CoreMedia.h>
#import <CoreVideo/CoreVideo.h>
#import <ScreenCaptureKit/ScreenCaptureKit.h>

#include <pthread.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

#include "capture_bridge.h"

static void set_err(char *err, size_t errlen, NSString *msg) {
    if (err == NULL || errlen == 0) { return; }
    const char *utf8 = msg != nil ? [msg UTF8String] : "";
    if (utf8 == NULL) { utf8 = ""; }
    snprintf(err, errlen, "%s", utf8);
}

static int map_ns_error(NSError *e, char *err, size_t errlen) {
    if (e == nil) { return SCK_ERR_OBJC; }
    set_err(err, errlen, [NSString stringWithFormat:@"%@ (domain=%@ code=%ld)",
                          e.localizedDescription ?: @"", e.domain ?: @"", (long)e.code]);
    if ([e.domain isEqualToString:SCStreamErrorDomain] && e.code == SCStreamErrorUserDeclined) {
        return SCK_ERR_PERMISSION;
    }
    return SCK_ERR_OBJC;
}

static int64_t now_ns(void) {
    struct timespec ts;
    clock_gettime(CLOCK_REALTIME, &ts);
    return (int64_t)ts.tv_sec * 1000000000LL + (int64_t)ts.tv_nsec;
}

int sck_init_platform(void) {
    if (![NSThread isMainThread]) { return SCK_ERR_PLATFORM; }
    @autoreleasepool {
        [NSApplication sharedApplication];
        [NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
    }
    return SCK_OK;
}

int sck_platform_ready(void) { return NSApp != nil ? 1 : 0; }

const char *sck_platform_error_string(int code) {
    switch (code) {
        case SCK_OK: return "ok";
        case SCK_ERR_UNAVAILABLE: return "screen capture unavailable";
        case SCK_ERR_PERMISSION: return "screen recording permission denied";
        case SCK_ERR_OBJC: return "screen capture failed";
        case SCK_ERR_TIMEOUT: return "screen capture timed out";
        case SCK_ERR_BAD_ARG: return "invalid screen capture argument";
        case SCK_ERR_STREAM: return "screen capture stream failed";
        case SCK_ERR_PLATFORM: return "screen capture platform not initialized (main-thread init required)";
        default: return "unknown screen capture error";
    }
}

/* ---- Session ----------------------------------------------------------- */

@interface SCKSession : NSObject <SCStreamOutput, SCStreamDelegate> {
@public
    pthread_mutex_t lock;
    pthread_cond_t cond;
    uint8_t *buffer;
    size_t bufcap;
    uint32_t width;
    uint32_t height;
    uint32_t stride;
    int64_t timestamp_ns;
    int64_t frames;
    int64_t dropped;
    BOOL has_frame;
    BOOL stopping;
    int last_error_code;
    char last_error[512];
}
@property (nonatomic, strong) SCStream *stream;
@property (nonatomic, strong) dispatch_queue_t queue;
@end

@implementation SCKSession

- (instancetype)init {
    self = [super init];
    if (self) {
        pthread_mutex_init(&lock, NULL);
        pthread_cond_init(&cond, NULL);
        _queue = dispatch_queue_create("ats.co-driver.capture.frames", DISPATCH_QUEUE_SERIAL);
    }
    return self;
}

- (void)dealloc {
    pthread_mutex_destroy(&lock);
    pthread_cond_destroy(&cond);
    if (buffer != NULL) { free(buffer); }
}

- (void)storeSampleBuffer:(CMSampleBufferRef)sampleBuffer {
    CVImageBufferRef pixel = CMSampleBufferGetImageBuffer(sampleBuffer);
    if (pixel == NULL) {
        pthread_mutex_lock(&lock); dropped += 1; pthread_mutex_unlock(&lock);
        return;
    }
    CVPixelBufferLockBaseAddress(pixel, kCVPixelBufferLock_ReadOnly);
    size_t pw = CVPixelBufferGetWidth(pixel);
    size_t ph = CVPixelBufferGetHeight(pixel);
    size_t row = CVPixelBufferGetBytesPerRow(pixel);
    void *base = CVPixelBufferGetBaseAddress(pixel);
    size_t need = row * ph;
    if (base == NULL || pw == 0 || ph == 0 || need == 0) {
        CVPixelBufferUnlockBaseAddress(pixel, kCVPixelBufferLock_ReadOnly);
        pthread_mutex_lock(&lock); dropped += 1; pthread_mutex_unlock(&lock);
        return;
    }
    pthread_mutex_lock(&lock);
    if (bufcap < need) {
        uint8_t *grown = (uint8_t *)realloc(buffer, need);
        if (grown == NULL) {
            pthread_mutex_unlock(&lock);
            CVPixelBufferUnlockBaseAddress(pixel, kCVPixelBufferLock_ReadOnly);
            dropped += 1;
            return;
        }
        buffer = grown;
        bufcap = need;
    }
    memcpy(buffer, base, need);
    width = (uint32_t)pw;
    height = (uint32_t)ph;
    stride = (uint32_t)row;
    CMTime pts = CMSampleBufferGetPresentationTimeStamp(sampleBuffer);
    timestamp_ns = CMTIME_IS_VALID(pts) ? (int64_t)(CMTimeGetSeconds(pts) * 1e9) : now_ns();
    frames += 1;
    /* Single-slot pull model: the previous unconsumed frame is overwritten. */
    if (has_frame) { dropped += 1; }
    has_frame = YES;
    pthread_cond_signal(&cond);
    pthread_mutex_unlock(&lock);
    CVPixelBufferUnlockBaseAddress(pixel, kCVPixelBufferLock_ReadOnly);
}

- (void)stream:(SCStream *)stream didOutputSampleBuffer:(CMSampleBufferRef)sampleBuffer ofType:(SCStreamOutputType)type {
    if (type != SCStreamOutputTypeScreen || sampleBuffer == NULL || !CMSampleBufferIsValid(sampleBuffer)) { return; }
    if (self->stopping) { return; }
    @autoreleasepool {
        [self storeSampleBuffer:sampleBuffer];
    }
}

- (void)stream:(SCStream *)stream didStopWithError:(NSError *)error {
    char message[512];
    message[0] = 0;
    int code = map_ns_error(error, message, sizeof(message));
    pthread_mutex_lock(&lock);
    stopping = YES;
    last_error_code = code;
    snprintf(last_error, sizeof(last_error), "%s", message);
    pthread_cond_broadcast(&cond);
    pthread_mutex_unlock(&lock);
}

@end

/* ---- Shareable content -------------------------------------------------- */

static SCShareableContent *fetch_content(char *err, size_t errlen, int *out_code) {
    __block SCShareableContent *content = nil;
    __block NSError *failure = nil;
    dispatch_semaphore_t sem = dispatch_semaphore_create(0);
    [SCShareableContent getShareableContentWithCompletionHandler:^(SCShareableContent *c, NSError *e) {
        content = c;
        failure = e;
        dispatch_semaphore_signal(sem);
    }];
    if (dispatch_semaphore_wait(sem, dispatch_time(DISPATCH_TIME_NOW, (int64_t)(10 * NSEC_PER_SEC))) != 0) {
        set_err(err, errlen, @"timeout waiting for SCShareableContent");
        *out_code = SCK_ERR_TIMEOUT;
        return nil;
    }
    if (failure != nil) {
        *out_code = map_ns_error(failure, err, errlen);
        return nil;
    }
    *out_code = SCK_OK;
    return content;
}

static char *dup_cstr(NSString *s) {
    if (s == nil) { return NULL; }
    const char *utf8 = [s UTF8String];
    if (utf8 == NULL) { return NULL; }
    size_t n = strlen(utf8);
    char *out = (char *)malloc(n + 1);
    if (out == NULL) { return NULL; }
    memcpy(out, utf8, n + 1);
    return out;
}

int sck_list_windows(sck_window_info **out, int *out_count, char *err, size_t errlen) {
    if (out == NULL || out_count == NULL) { return SCK_ERR_BAD_ARG; }
    *out = NULL;
    *out_count = 0;
    int code = SCK_OK;
    SCShareableContent *content = fetch_content(err, errlen, &code);
    if (content == nil) { return code; }
    NSArray<SCWindow *> *windows = content.windows;
    int n = (int)windows.count;
    sck_window_info *list = (sck_window_info *)calloc((size_t)(n > 0 ? n : 1), sizeof(sck_window_info));
    if (list == NULL) { return SCK_ERR_OBJC; }
    for (int i = 0; i < n; i++) {
        SCWindow *w = windows[(NSUInteger)i];
        list[i].window_id = (uint32_t)w.windowID;
        list[i].pid = (int32_t)w.owningApplication.processID;
        list[i].width = (int32_t)w.frame.size.width;
        list[i].height = (int32_t)w.frame.size.height;
        list[i].on_screen = w.isOnScreen ? 1 : 0;
        list[i].app_name = dup_cstr(w.owningApplication.applicationName);
        list[i].title = dup_cstr(w.title);
    }
    *out = list;
    *out_count = n;
    return SCK_OK;
}

void sck_free_windows(sck_window_info *windows, int count) {
    if (windows == NULL) { return; }
    for (int i = 0; i < count; i++) {
        free(windows[i].app_name);
        free(windows[i].title);
    }
    free(windows);
}

int sck_list_displays(sck_display_info **out, int *out_count, char *err, size_t errlen) {
    if (out == NULL || out_count == NULL) { return SCK_ERR_BAD_ARG; }
    *out = NULL;
    *out_count = 0;
    int code = SCK_OK;
    SCShareableContent *content = fetch_content(err, errlen, &code);
    if (content == nil) { return code; }
    NSArray<SCDisplay *> *displays = content.displays;
    int n = (int)displays.count;
    sck_display_info *list = (sck_display_info *)calloc((size_t)(n > 0 ? n : 1), sizeof(sck_display_info));
    if (list == NULL) { return SCK_ERR_OBJC; }
    for (int i = 0; i < n; i++) {
        SCDisplay *d = displays[(NSUInteger)i];
        list[i].display_id = d.displayID;
        list[i].width = (int32_t)d.width;
        list[i].height = (int32_t)d.height;
    }
    *out = list;
    *out_count = n;
    return SCK_OK;
}

void sck_free_displays(sck_display_info *displays) { free(displays); }

/* ---- Start / stop ------------------------------------------------------- */

int sck_session_start(uint64_t window_id, uint32_t display_id, int fps, int target_width,
                      sck_session **out, char *err, size_t errlen) {
    if (out == NULL || (window_id == 0 && display_id == 0)) { return SCK_ERR_BAD_ARG; }
    *out = NULL;
    if (NSApp == nil) {
        set_err(err, errlen, @"screen capture platform not initialized: run sck_init_platform on the main thread first");
        return SCK_ERR_PLATFORM;
    }
    int code = SCK_OK;
    SCShareableContent *content = fetch_content(err, errlen, &code);
    if (content == nil) { return code; }

    SCContentFilter *filter = nil;
    if (window_id != 0) {
        SCWindow *target = nil;
        for (SCWindow *w in content.windows) {
            if (w.windowID == (CGWindowID)window_id) { target = w; break; }
        }
        if (target == nil) {
            set_err(err, errlen, [NSString stringWithFormat:@"window %llu not found", (unsigned long long)window_id]);
            return SCK_ERR_BAD_ARG;
        }
        filter = [[SCContentFilter alloc] initWithDesktopIndependentWindow:target];
    } else {
        SCDisplay *target = nil;
        for (SCDisplay *d in content.displays) {
            if (d.displayID == display_id) { target = d; break; }
        }
        if (target == nil) {
            set_err(err, errlen, [NSString stringWithFormat:@"display %u not found", display_id]);
            return SCK_ERR_BAD_ARG;
        }
        filter = [[SCContentFilter alloc] initWithDisplay:target excludingWindows:@[]];
    }

    SCStreamConfiguration *cfg = [[SCStreamConfiguration alloc] init];
    cfg.minimumFrameInterval = CMTimeMake(1, (int32_t)(fps > 0 ? fps : 30));
    cfg.queueDepth = 3;
    cfg.showsCursor = NO;
    int32_t out_w = (int32_t)filter.contentRect.size.width;
    int32_t out_h = (int32_t)filter.contentRect.size.height;
    if (target_width > 0 && out_w > target_width) {
        double scale = (double)target_width / (double)out_w;
        out_h = (int32_t)((double)out_h * scale);
        out_w = target_width;
    }
    if (out_w <= 0 || out_h <= 0) {
        set_err(err, errlen, @"capture source has no area");
        return SCK_ERR_BAD_ARG;
    }
    cfg.width = (size_t)out_w;
    cfg.height = (size_t)out_h;
    cfg.pixelFormat = kCVPixelFormatType_32BGRA;
    cfg.scalesToFit = YES;
    cfg.captureResolution = SCCaptureResolutionBest;

    SCKSession *session = [[SCKSession alloc] init];
    NSError *stream_err = nil;
    SCStream *stream = [[SCStream alloc] initWithFilter:filter configuration:cfg delegate:session];
    if (stream == nil) {
        set_err(err, errlen, @"SCStream init failed");
        return SCK_ERR_STREAM;
    }
    if (![stream addStreamOutput:session type:SCStreamOutputTypeScreen sampleHandlerQueue:session.queue error:&stream_err]) {
        return map_ns_error(stream_err, err, errlen);
    }
    session.stream = stream;
    __block NSError *start_err = nil;
    __block BOOL started = NO;
    dispatch_semaphore_t sem = dispatch_semaphore_create(0);
    [stream startCaptureWithCompletionHandler:^(NSError *e) {
        start_err = e;
        started = (e == nil);
        dispatch_semaphore_signal(sem);
    }];
    if (dispatch_semaphore_wait(sem, dispatch_time(DISPATCH_TIME_NOW, (int64_t)(10 * NSEC_PER_SEC))) != 0) {
        set_err(err, errlen, @"timeout starting SCStream");
        return SCK_ERR_TIMEOUT;
    }
    if (!started) {
        return map_ns_error(start_err, err, errlen);
    }
    *out = (sck_session *)CFBridgingRetain(session);
    return SCK_OK;
}

int sck_session_pull(sck_session *opaque, sck_pixel_frame *out, int timeout_ms) {
    if (opaque == NULL || out == NULL) { return SCK_ERR_BAD_ARG; }
    SCKSession *session = (__bridge SCKSession *)opaque;
    struct timespec deadline;
    clock_gettime(CLOCK_REALTIME, &deadline);
    deadline.tv_sec += timeout_ms / 1000;
    deadline.tv_nsec += (long)(timeout_ms % 1000) * 1000000L;
    if (deadline.tv_nsec >= 1000000000L) {
        deadline.tv_sec += 1;
        deadline.tv_nsec -= 1000000000L;
    }
    pthread_mutex_lock(&session->lock);
    while (!session->has_frame && !session->stopping) {
        if (pthread_cond_timedwait(&session->cond, &session->lock, &deadline) != 0) { break; }
    }
    if (!session->has_frame) {
        BOOL stopped = session->stopping;
        int err_code = session->last_error_code;
        pthread_mutex_unlock(&session->lock);
        if (!stopped) { return 0; }
        return err_code != 0 ? err_code : SCK_ERR_STREAM;
    }
    out->data = session->buffer;
    out->len = (size_t)session->stride * (size_t)session->height;
    out->width = session->width;
    out->height = session->height;
    out->stride = session->stride;
    out->timestamp_ns = session->timestamp_ns;
    session->has_frame = NO;
    pthread_mutex_unlock(&session->lock);
    return 1;
}

void sck_session_error(sck_session *opaque, char *err, size_t errlen) {
    if (opaque == NULL || err == NULL || errlen == 0) { return; }
    SCKSession *session = (__bridge SCKSession *)opaque;
    pthread_mutex_lock(&session->lock);
    if (session->last_error[0] != 0) {
        snprintf(err, errlen, "%s", session->last_error);
    } else {
        err[0] = 0;
    }
    pthread_mutex_unlock(&session->lock);
}

int sck_session_stop(sck_session *opaque) {
    if (opaque == NULL) { return SCK_OK; }
    SCKSession *session = (__bridge_transfer SCKSession *)opaque;
    pthread_mutex_lock(&session->lock);
    session->stopping = YES;
    pthread_cond_broadcast(&session->cond);
    pthread_mutex_unlock(&session->lock);
    __block NSError *stop_err = nil;
    dispatch_semaphore_t sem = dispatch_semaphore_create(0);
    [session.stream stopCaptureWithCompletionHandler:^(NSError *e) {
        stop_err = e;
        dispatch_semaphore_signal(sem);
    }];
    dispatch_semaphore_wait(sem, dispatch_time(DISPATCH_TIME_NOW, (int64_t)(5 * NSEC_PER_SEC)));
    session.stream = nil;
    return stop_err == nil ? SCK_OK : SCK_ERR_STREAM;
}

void sck_session_stats(sck_session *opaque, int64_t *frames, int64_t *dropped) {
    if (frames) { *frames = 0; }
    if (dropped) { *dropped = 0; }
    if (opaque == NULL) { return; }
    SCKSession *session = (__bridge SCKSession *)opaque;
    pthread_mutex_lock(&session->lock);
    if (frames) { *frames = session->frames; }
    if (dropped) { *dropped = session->dropped; }
    pthread_mutex_unlock(&session->lock);
}
