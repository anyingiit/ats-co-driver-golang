/* P7-E2: B2 shim with official SCS SDK ABI (SDK 1.17 headers).
 * - callbacks receive const scs_value_t* / official event info structs
 * - registration tables generated from real P1 plugin (registration_tables.h)
 * - forwards state JSON over IPC v1 to the Go sidecar (no Go runtime in-process). */
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include <atomic>
#include <chrono>
#include <condition_variable>
#include <cerrno>
#include <cstdio>
#include <mutex>
#include <string>
#include <thread>
#include <utility>
#include <vector>

#if defined(_WIN32)
#include <winsock2.h>
#include <ws2tcpip.h>
#pragma comment(lib, "ws2_32.lib")
typedef SOCKET shim_socket_t;
#define SHIM_INVALID_SOCKET INVALID_SOCKET
#else
#include <arpa/inet.h>
#include <netinet/in.h>
#include <sys/time.h>
#include <sys/socket.h>
#include <sys/un.h>
#include <unistd.h>
typedef int shim_socket_t;
#define SHIM_INVALID_SOCKET (-1)
#endif

#include "scssdk.h"
#include "scssdk_value.h"
#include "scssdk_telemetry.h"
#include "scssdk_telemetry_event.h"
#include "scssdk_telemetry_channel.h"
#include "scssdk_input.h"
#include "scssdk_input_device.h"
#include "registration_tables.h"

#if defined(SO_NOSIGPIPE) && !defined(SHIM_SEND_FLAGS)
#define SHIM_SEND_FLAGS 0
#endif
#ifndef SHIM_SEND_FLAGS
#ifdef MSG_NOSIGNAL
#define SHIM_SEND_FLAGS MSG_NOSIGNAL
#else
#define SHIM_SEND_FLAGS 0
#endif
#endif

#if defined(_WIN32)
#define EXPORT extern "C" __declspec(dllexport)
#else
#define EXPORT extern "C" __attribute__((visibility("default")))
#endif
static const uint32_t MAGIC = 0x41434431u;
static const uint8_t VERSION = 1;
enum { T_TELEMETRY = 1, T_EVENT = 2, T_PRESS = 3, T_HELLO = 5 };

static scs_log_t g_log = nullptr;
static scs_value_t g_values[SHIM_CHANNEL_COUNT];
static unsigned char g_has[SHIM_CHANNEL_COUNT];
static std::mutex g_lock;
static std::mutex g_send_lock;
static std::mutex g_press_lock;
// REQ-SHIM-SHUTDOWN: wake-up channel for the worker threads. Workers wait here instead of
// sleeping, so scs_telemetry_shutdown() returns in microseconds rather than after the longest
// pending sleep (measured: 170 ms per init/shutdown round in host_rounds, and a visible stall when
// the game unloads the plugin).
static std::mutex g_wait_lock;
static std::condition_variable g_wait_cv;
static std::vector<std::pair<int,int>> g_press;
static uint32_t g_input_types[SHIM_INPUT_COUNT];
static std::atomic<int> g_run(0);
static std::atomic<uint64_t> g_seq(0), g_frames(0), g_reconnects(0), g_cb_n(0), g_cb_us(0), g_cb_max_us(0);
static std::atomic<int> g_connected(0), g_paused(1);
static shim_socket_t g_fd = SHIM_INVALID_SOCKET;
#if defined(_WIN32)
static char g_ipc[256] = "tcp:127.0.0.1:25556";
#else
static char g_ipc[256] = "/tmp/ats-codriver-plugin.sock";
#endif
static std::thread g_thread, g_reader_th;
static std::atomic<int> g_reader_on(0);

static bool wait_for_interrupt(int ms) {
  std::unique_lock<std::mutex> lk(g_wait_lock);
  g_wait_cv.wait_for(lk, std::chrono::milliseconds(ms), []() { return g_run.load() == 0; });
  return g_run.load() != 0;
}
static std::string g_game = "ats 1.8";
static std::string g_game_id = "ats";
static uint32_t g_game_version = 0x00010008u;
static bool send_frame(uint8_t type, const std::string &payload);
static std::string g_cfg = "{}";
static std::string g_events = "[]";
static int g_event_count = 0;

static uint64_t now_ns() {
  return (uint64_t)std::chrono::duration_cast<std::chrono::nanoseconds>(
             std::chrono::system_clock::now().time_since_epoch())
      .count();
}
static void sleep_ms(int ms) { std::this_thread::sleep_for(std::chrono::milliseconds(ms)); }

// wait_for_interrupt sleeps up to ms milliseconds but returns at once when shutdown flips g_run.
// Returns false when the shim is shutting down.
static bool wait_for_interrupt(int ms);

#if defined(_WIN32)
static void shim_socket_init() {
  static std::once_flag once;
  std::call_once(once, []() { WSADATA d; WSAStartup(MAKEWORD(2, 2), &d); });
}
static void shim_close(shim_socket_t s) { closesocket(s); }
#else
static void shim_socket_init() {}
static void shim_close(shim_socket_t s) { close(s); }
#endif
static bool shim_write_all(shim_socket_t s, const char *p, size_t n) {
  size_t off = 0;
  while (off < n) {
#if defined(_WIN32)
    int k = send(s, p + off, (int)(n - off), 0);
#else
    ssize_t k = send(s, p + off, n - off, SHIM_SEND_FLAGS);
#endif
    if (k <= 0) return false;
    off += (size_t)k;
  }
  return true;
}
// shim_read_some returns >0 bytes read, 0 on a closed connection, and -1 on an idle timeout that
// must be retried.
static int shim_read_some(shim_socket_t s, char *p, size_t n) {
#if defined(_WIN32)
  int k = recv(s, p, (int)n, 0);
  if (k == SOCKET_ERROR) {
    int e = WSAGetLastError();
    if (e == WSAETIMEDOUT || e == WSAEWOULDBLOCK) return -1;
    return 0;
  }
  return k;
#else
  ssize_t k = recv(s, p, n, 0);
  if (k < 0) {
    if (errno == EAGAIN || errno == EWOULDBLOCK || errno == EINTR) return -1;
    return 0;
  }
  return (int)k;
#endif
}
static bool shim_read_timeout(int n) { return n < 0; }
static void log_line(const char *m) { if (g_log) g_log(SCS_LOG_TYPE_message, m); }

static std::string json_quote(const char *s) {
  std::string o; o += (char)34;
  for (const unsigned char *p = (const unsigned char *)s; p && *p; p++) {
    if (*p == 34 || *p == 92) { o += (char)92; o += (char)*p; }
    else if (*p < 0x20) { char b[8]; snprintf(b, sizeof b, "u%04x", *p); o += (char)92; o += 'u'; o += b; }
    else o += (char)*p;
  }
  o += (char)34; return o;
}

static void fmt_value(std::string &o, const scs_value_t &v) {
  char b[256];
  switch (v.type) {
    case SCS_VALUE_TYPE_bool: o += v.value_bool.value ? "true" : "false"; break;
    case SCS_VALUE_TYPE_s32: snprintf(b, sizeof b, "%d", v.value_s32.value); o += b; break;
    case SCS_VALUE_TYPE_u32: snprintf(b, sizeof b, "%u", v.value_u32.value); o += b; break;
    case SCS_VALUE_TYPE_u64: snprintf(b, sizeof b, "%llu", (unsigned long long)v.value_u64.value); o += b; break;
    case SCS_VALUE_TYPE_s64: snprintf(b, sizeof b, "%lld", (long long)v.value_s64.value); o += b; break;
    case SCS_VALUE_TYPE_float: snprintf(b, sizeof b, "%.4g", (double)v.value_float.value); o += b; break;
    case SCS_VALUE_TYPE_double: snprintf(b, sizeof b, "%.6f", v.value_double.value); o += b; break;
    case SCS_VALUE_TYPE_fvector: snprintf(b, sizeof b, "[%.4g,%.4g,%.4g]", v.value_fvector.x, v.value_fvector.y, v.value_fvector.z); o += b; break;
    case SCS_VALUE_TYPE_dvector: snprintf(b, sizeof b, "[%.3f,%.3f,%.3f]", v.value_dvector.x, v.value_dvector.y, v.value_dvector.z); o += b; break;
    case SCS_VALUE_TYPE_euler: snprintf(b, sizeof b, "[%.5f,%.5f,%.5f]", v.value_euler.heading, v.value_euler.pitch, v.value_euler.roll); o += b; break;
    case SCS_VALUE_TYPE_fplacement: snprintf(b, sizeof b, R"({"pos":[%.3f,%.3f,%.3f],"rot":[%.5f,%.5f,%.5f]})", v.value_fplacement.position.x, v.value_fplacement.position.y, v.value_fplacement.position.z, v.value_fplacement.orientation.heading, v.value_fplacement.orientation.pitch, v.value_fplacement.orientation.roll); o += b; break;
    case SCS_VALUE_TYPE_dplacement: snprintf(b, sizeof b, R"({"pos":[%.3f,%.3f,%.3f],"rot":[%.5f,%.5f,%.5f]})", v.value_dplacement.position.x, v.value_dplacement.position.y, v.value_dplacement.position.z, v.value_dplacement.orientation.heading, v.value_dplacement.orientation.pitch, v.value_dplacement.orientation.roll); o += b; break;
    case SCS_VALUE_TYPE_string: o += json_quote(v.value_string.value ? v.value_string.value : ""); break;
    default: o += "null"; break;
  }
}

static void append_attrs(std::string &o, const scs_named_value_t *attrs) {
  o += '{';
  bool first = true;
  for (unsigned i = 0; attrs && attrs[i].name; i++) {
    if (!first) o += ','; first = false;
    o += json_quote(attrs[i].name); o += ':'; fmt_value(o, attrs[i].value);
  }
  o += '}';
}

static std::string build_event_config(const scs_telemetry_configuration_t *c) {
  std::string o = R"({"kind":"config","id":)"; o += json_quote(c->id ? c->id : ""); o += R"(,"attrs":)"; append_attrs(o, c->attributes); o += '}'; return o;
}
static std::string build_event_gameplay(const scs_telemetry_gameplay_event_t *g) {
  char t[64]; snprintf(t, sizeof t, "%llu", (unsigned long long)(now_ns() / 1000000ull));
  std::string o = R"({"kind":"event","name":)"; o += json_quote(g->id ? g->id : ""); o += R"(,"time":)"; o += t; o += R"(,"attr":)"; append_attrs(o, g->attributes); o += '}'; return o;
}

static void on_channel(const char *name, const scs_u32_t index, const scs_value_t *const value, const scs_context_t context) {
  (void)name; (void)index; uint64_t t0 = now_ns(); int i = (int)(intptr_t)context;
  if (value && i >= 0 && i < SHIM_CHANNEL_COUNT) {
    g_lock.lock(); g_values[i] = *value; g_has[i] = 1; g_lock.unlock();
  }
  uint64_t d = now_ns() - t0; g_cb_n.fetch_add(1); g_cb_us.fetch_add(d / 1000);
  uint64_t old = g_cb_max_us.load(); while ((d / 1000) > old && !g_cb_max_us.compare_exchange_weak(old, d / 1000)) {}
}
static void on_event(const scs_event_t event, const void *const event_info, const scs_context_t context) {
  (void)context; g_event_count++;
  if (event == SCS_TELEMETRY_EVENT_paused) { g_paused.store(1); return; }
  if (event == SCS_TELEMETRY_EVENT_started) { g_paused.store(0); return; }
  if (event == SCS_TELEMETRY_EVENT_configuration && event_info) {
    send_frame(T_EVENT, build_event_config((const scs_telemetry_configuration_t *)event_info)); return;
  }
  if (event == SCS_TELEMETRY_EVENT_gameplay && event_info) {
    send_frame(T_EVENT, build_event_gameplay((const scs_telemetry_gameplay_event_t *)event_info)); return;
  }
}

static shim_socket_t connect_ipc() {
  shim_socket_init();
  if (strncmp(g_ipc, "tcp:", 4) == 0) {
    shim_socket_t s = socket(AF_INET, SOCK_STREAM, 0);
    if (s == SHIM_INVALID_SOCKET) return SHIM_INVALID_SOCKET;
    struct sockaddr_in a; memset(&a, 0, sizeof a); a.sin_family = AF_INET;
    const char *hp = g_ipc + 4; const char *c = strchr(hp, ':'); if (!c) { shim_close(s); return SHIM_INVALID_SOCKET; }
    std::string host(hp, (size_t)(c - hp)); int port = atoi(c + 1);
    if (inet_pton(AF_INET, host.c_str(), &a.sin_addr) != 1) { shim_close(s); return SHIM_INVALID_SOCKET; }
    a.sin_port = htons((uint16_t)port);
    if (connect(s, (struct sockaddr *)&a, sizeof a) != 0) { shim_close(s); return SHIM_INVALID_SOCKET; }
    {
      struct timeval tv; tv.tv_sec = 0; tv.tv_usec = 100000;
      setsockopt(s, SOL_SOCKET, SO_RCVTIMEO, (const char *)&tv, sizeof tv);
    }
    return s;
  }
#if defined(_WIN32)
  return SHIM_INVALID_SOCKET;
#else
  const char *path = strncmp(g_ipc, "unix:", 5) == 0 ? g_ipc + 5 : g_ipc;
  shim_socket_t s = socket(AF_UNIX, SOCK_STREAM, 0);
  if (s == SHIM_INVALID_SOCKET) return SHIM_INVALID_SOCKET;
  struct sockaddr_un a; memset(&a, 0, sizeof a); a.sun_family = AF_UNIX; strncpy(a.sun_path, path, sizeof(a.sun_path) - 1);
  if (connect(s, (struct sockaddr *)&a, sizeof a) != 0) { shim_close(s); return SHIM_INVALID_SOCKET; }
  // The reader thread blocks in recv; a short timeout keeps shutdown responsive and lets it notice a
  // closed sidecar even when no frame arrives.
  struct timeval tv; tv.tv_sec = 0; tv.tv_usec = 100000;
  setsockopt(s, SOL_SOCKET, SO_RCVTIMEO, &tv, sizeof tv);
  return s;
#endif
}
static void put_u64(std::string &h, uint64_t v) { for (int i = 7; i >= 0; i--) h += (char)((v >> (i * 8)) & 0xff); }
static bool send_frame(uint8_t type, const std::string &payload) {
  if (g_fd == SHIM_INVALID_SOCKET) return false;
  g_send_lock.lock();
  std::string h; h.reserve(26); h += (char)(MAGIC >> 24); h += (char)(MAGIC >> 16); h += (char)(MAGIC >> 8); h += (char)MAGIC; h += (char)VERSION; h += (char)type;
  put_u64(h, g_seq.fetch_add(1)); put_u64(h, now_ns()); uint32_t len = (uint32_t)payload.size();
  h += (char)(len >> 24); h += (char)(len >> 16); h += (char)(len >> 8); h += (char)len;
  bool ok = shim_write_all(g_fd, h.data(), h.size()) && shim_write_all(g_fd, payload.data(), payload.size());
  g_send_lock.unlock();
  return ok;
}

static void build_telemetry(std::string &o) {
  o = R"({"game":)"; o += json_quote(g_game.c_str()); o += R"(,"paused":)"; o += g_paused.load() ? "true" : "false"; o += R"(,"ch":{)";
  bool first = true; g_lock.lock();
  for (int i = 0; i < SHIM_CHANNEL_COUNT; i++) {
    if (!g_has[i]) continue;
    if (!first) o += ','; first = false;
    o += json_quote(SHIM_CHANNELS[i].name); o += ':'; fmt_value(o, g_values[i]);
  }
  g_lock.unlock();
  o += "}}";
}

static void *sender(void *) {
  while (g_run.load()) {
    if (g_fd == SHIM_INVALID_SOCKET) {
      g_fd = connect_ipc();
      if (g_fd == SHIM_INVALID_SOCKET) { g_reconnects.fetch_add(1); if (!wait_for_interrupt(300)) break; continue; }
      g_connected.store(1); send_frame(T_HELLO, R"({"shim":"b2-sdk-abi"})");
      log_line("[ATS Co-Driver] telemetry ready (port 25555, this PC only)");
    }
    std::string body; build_telemetry(body);
    if (!send_frame(T_TELEMETRY, body)) { shim_close(g_fd); g_fd = SHIM_INVALID_SOCKET; g_connected.store(0); g_reconnects.fetch_add(1); if (!wait_for_interrupt(300)) break; continue; }
    g_frames.fetch_add(1);
    uint64_t target = now_ns() + 16666666ull; uint64_t cur = now_ns();
    if (cur < target && !wait_for_interrupt((int)((target - cur) / 1000000ull) + 1)) break;
  }
  if (g_fd != SHIM_INVALID_SOCKET) { shim_close(g_fd); g_fd = SHIM_INVALID_SOCKET; g_connected.store(0); }
  return nullptr;
}

static void *reader(void *) {
  while (g_run.load()) {
    if (g_fd == SHIM_INVALID_SOCKET) { if (!wait_for_interrupt(50)) break; continue; }
    unsigned char hdr[26]; size_t got = 0;
    bool closed = false;
    while (got < 26) {
      int n = shim_read_some(g_fd, (char *)hdr + got, 26 - got);
      if (shim_read_timeout(n)) { if (g_run.load() == 0) { closed = true; break; } continue; }
      if (n <= 0) { closed = true; break; }
      got += (size_t)n;
    }
    if (closed) { shim_close(g_fd); g_fd = SHIM_INVALID_SOCKET; continue; }
    if (got < 26) continue;
    uint32_t len = ((uint32_t)hdr[22] << 24) | ((uint32_t)hdr[23] << 16) | ((uint32_t)hdr[24] << 8) | hdr[25];
    if (len > 65536) continue;
    std::string b(len, 0); size_t off = 0;
    while (off < len) {
      int n = shim_read_some(g_fd, b.data() + off, len - off);
      if (shim_read_timeout(n)) { if (g_run.load() == 0) break; continue; }
      if (n <= 0) break;
      off += (size_t)n;
    }
    if (off < len) continue;
    const char *mp = strstr(b.c_str(), "mix"); const char *hp = strstr(b.c_str(), "hold"); int mix = -1, hold = 0;
    if (mp) mix = atoi(mp + 5); if (hp) hold = atoi(hp + 6);
    if (mix >= 0) { g_press_lock.lock(); g_press.push_back({mix, hold}); g_press_lock.unlock(); }
  }
  return nullptr;
}

static scs_result_t input_event_cb(scs_input_event_t *const event_info, const scs_u32_t flags, const scs_context_t context) {
  (void)flags; (void)context;
  g_press_lock.lock();
  if (g_press.empty()) { g_press_lock.unlock(); return SCS_RESULT_not_found; }
  std::pair<int,int> p = g_press.front(); g_press.erase(g_press.begin());
  g_press_lock.unlock();
  event_info->input_index = (scs_u32_t)p.first;
  uint32_t vt = (p.first >= 0 && p.first < SHIM_INPUT_COUNT) ? g_input_types[p.first] : SCS_VALUE_TYPE_bool;
  if (vt == SCS_VALUE_TYPE_float) event_info->value_float.value = (scs_float_t)p.second;
  else event_info->value_bool.value = p.second >= 0 ? 1 : 0;
  return SCS_RESULT_ok;
}

static void game_version_string(char *buf, size_t n) {
  unsigned major = (g_game_version >> 16) & 0xffffu;
  unsigned minor = g_game_version & 0xffffu;
  snprintf(buf, n, "%s %u.%u", g_game_id.c_str(), major, minor);
}
EXPORT scs_result_t scs_telemetry_init(const scs_u32_t version, const scs_telemetry_init_params_t *const params) {
  if (!params) return SCS_RESULT_invalid_parameter;
  if (version != SCS_TELEMETRY_VERSION_1_00 && version != SCS_TELEMETRY_VERSION_1_01) return SCS_RESULT_unsupported;
  const scs_telemetry_init_params_v100_t *p = (const scs_telemetry_init_params_v100_t *)params;
  g_log = p->common.log;
  if (p->common.game_id) g_game_id = p->common.game_id;
  g_game_version = p->common.game_version;
  char gb[256]; game_version_string(gb, sizeof gb); g_game = gb;
  const char *ipc = getenv("CODRIVER_PLUGIN_IPC"); if (ipc && *ipc) strncpy(g_ipc, ipc, sizeof(g_ipc) - 1);
  for (int i = 0; i < SHIM_CHANNEL_COUNT; i++) {
    g_input_types[i] = SCS_VALUE_TYPE_bool;
    if (p->register_for_channel) p->register_for_channel(SHIM_CHANNELS[i].name, SCS_U32_NIL, (scs_value_type_t)SHIM_CHANNELS[i].type, SHIM_CHANNELS[i].flags, on_channel, (scs_context_t)(intptr_t)i);
  }
  if (p->register_for_event) for (unsigned i = 0; i < SHIM_EVENT_COUNT; i++) p->register_for_event((scs_event_t)SHIM_EVENTS[i], on_event, nullptr);
  if (!g_run.exchange(1)) { g_thread = std::thread(sender, nullptr); }
  if (!g_reader_on.exchange(1)) { g_reader_th = std::thread(reader, nullptr); }
  return SCS_RESULT_ok;
}
EXPORT void scs_telemetry_shutdown(void) {
  // Wake both workers first: they block in wait_for_interrupt/recv, and joining before waking them
  // cost up to the longest pending sleep (see the note on g_wait_cv).
  if (g_run.exchange(0)) {
    if (g_fd != SHIM_INVALID_SOCKET) { shim_close(g_fd); g_fd = SHIM_INVALID_SOCKET; }
    g_wait_cv.notify_all();
    if (g_thread.joinable()) g_thread.join();
  }
  if (g_reader_on.exchange(0)) {
    g_wait_cv.notify_all();
    if (g_reader_th.joinable()) g_reader_th.join();
  }
}
EXPORT scs_result_t scs_input_init(const scs_u32_t version, const scs_input_init_params_t *const params) {
  if (!params) return SCS_RESULT_invalid_parameter;
  if (version != SCS_INPUT_VERSION_1_00) return SCS_RESULT_unsupported;
  const scs_input_init_params_v100_t *p = (const scs_input_init_params_v100_t *)params;
  static scs_input_device_input_t inputs[SHIM_INPUT_COUNT];
  for (int i = 0; i < SHIM_INPUT_COUNT; i++) {
    inputs[i].name = SHIM_INPUTS[i].name; inputs[i].display_name = SHIM_INPUTS[i].name;
    inputs[i].value_type = (scs_value_type_t)SHIM_INPUTS[i].value_type; g_input_types[i] = SHIM_INPUTS[i].value_type;
  }
  scs_input_device_t dev; memset(&dev, 0, sizeof dev);
  dev.name = "ats_codriver"; dev.display_name = "ATS Co Driver"; dev.type = SCS_INPUT_DEVICE_TYPE_generic;
  dev.input_count = SHIM_INPUT_COUNT; dev.inputs = inputs; dev.input_event_callback = input_event_cb;
  if (!p->register_device) return SCS_RESULT_generic_error;
  return p->register_device(&dev);
}
EXPORT void scs_input_shutdown(void) {}
EXPORT const char *b2_shim_stats(void) {
  static char b[512]; snprintf(b, sizeof b, R"({"frames":%llu,"cb_n":%llu,"cb_avg_us":%.3f,"cb_max_us":%llu,"reconnects":%llu,"connected":%d})",
    (unsigned long long)g_frames.load(), (unsigned long long)g_cb_n.load(), g_cb_n.load() ? (double)g_cb_us.load() / (double)g_cb_n.load() : 0.0,
    (unsigned long long)g_cb_max_us.load(), (unsigned long long)g_reconnects.load(), g_connected.load());
  return b;
}
