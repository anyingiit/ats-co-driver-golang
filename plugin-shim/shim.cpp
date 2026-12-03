/* P7-E2: B2 shim with official SCS SDK ABI (SDK 1.17 headers).
 * - callbacks receive const scs_value_t* / official event info structs
 * - registration tables generated from real P1 plugin (registration_tables.h)
 * - forwards state JSON over IPC v1 to the Go sidecar (no Go runtime in-process). */
#include <arpa/inet.h>
#include <netinet/in.h>
#include <pthread.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <sys/un.h>
#include <time.h>
#include <unistd.h>
#include <atomic>
#include <string>
#include <vector>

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

#define EXPORT extern "C" __attribute__((visibility("default")))
static const uint32_t MAGIC = 0x41434431u;
static const uint8_t VERSION = 1;
enum { T_TELEMETRY = 1, T_EVENT = 2, T_PRESS = 3, T_HELLO = 5 };

static scs_log_t g_log = nullptr;
static scs_value_t g_values[SHIM_CHANNEL_COUNT];
static unsigned char g_has[SHIM_CHANNEL_COUNT];
static pthread_mutex_t g_lock = PTHREAD_MUTEX_INITIALIZER;
static pthread_mutex_t g_send_lock = PTHREAD_MUTEX_INITIALIZER;
static pthread_mutex_t g_press_lock = PTHREAD_MUTEX_INITIALIZER;
static std::vector<std::pair<int,int>> g_press;
static uint32_t g_input_types[SHIM_INPUT_COUNT];
static std::atomic<int> g_run(0);
static std::atomic<uint64_t> g_seq(0), g_frames(0), g_reconnects(0), g_cb_n(0), g_cb_us(0), g_cb_max_us(0);
static std::atomic<int> g_connected(0), g_paused(1);
static int g_fd = -1;
static char g_ipc[256] = "/tmp/ats-codriver-plugin.sock";
static pthread_t g_thread, g_reader_th;
static std::atomic<int> g_reader_on(0);
static std::string g_game = "ats 1.8";
static std::string g_game_id = "ats";
static uint32_t g_game_version = 0x00010008u;
static bool send_frame(uint8_t type, const std::string &payload);
static std::string g_cfg = "{}";
static std::string g_events = "[]";
static int g_event_count = 0;

static uint64_t now_ns() { struct timespec t; clock_gettime(CLOCK_REALTIME, &t); return (uint64_t)t.tv_sec * 1000000000ull + (uint64_t)t.tv_nsec; }
static void sleep_ms(int ms) { struct timespec t; t.tv_sec = ms / 1000; t.tv_nsec = (long)(ms % 1000) * 1000000L; nanosleep(&t, nullptr); }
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
    pthread_mutex_lock(&g_lock); g_values[i] = *value; g_has[i] = 1; pthread_mutex_unlock(&g_lock);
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

static int connect_ipc() {
  if (strncmp(g_ipc, "tcp:", 4) == 0) {
    int s = socket(AF_INET, SOCK_STREAM, 0); if (s < 0) return -1;
    struct sockaddr_in a; memset(&a, 0, sizeof a); a.sin_family = AF_INET;
    const char *hp = g_ipc + 4; const char *c = strchr(hp, ':'); if (!c) { close(s); return -1; }
    std::string host(hp, (size_t)(c - hp)); int port = atoi(c + 1); inet_pton(AF_INET, host.c_str(), &a.sin_addr); a.sin_port = htons((uint16_t)port);
    if (connect(s, (struct sockaddr *)&a, sizeof a) != 0) { close(s); return -1; }
    return s;
  }
  const char *path = strncmp(g_ipc, "unix:", 5) == 0 ? g_ipc + 5 : g_ipc;
  int s = socket(AF_UNIX, SOCK_STREAM, 0); if (s < 0) return -1;
  struct sockaddr_un a; memset(&a, 0, sizeof a); a.sun_family = AF_UNIX; strncpy(a.sun_path, path, sizeof(a.sun_path) - 1);
  if (connect(s, (struct sockaddr *)&a, sizeof a) != 0) { close(s); return -1; }
  return s;
}
static void put_u64(std::string &h, uint64_t v) { for (int i = 7; i >= 0; i--) h += (char)((v >> (i * 8)) & 0xff); }
static bool send_frame(uint8_t type, const std::string &payload) {
  if (g_fd < 0) return false;
  pthread_mutex_lock(&g_send_lock);
  std::string h; h.reserve(26); h += (char)(MAGIC >> 24); h += (char)(MAGIC >> 16); h += (char)(MAGIC >> 8); h += (char)MAGIC; h += (char)VERSION; h += (char)type;
  put_u64(h, g_seq.fetch_add(1)); put_u64(h, now_ns()); uint32_t len = (uint32_t)payload.size();
  h += (char)(len >> 24); h += (char)(len >> 16); h += (char)(len >> 8); h += (char)len;
  bool ok = true; size_t off = 0;
  while (off < h.size()) { ssize_t n = send(g_fd, h.data() + off, h.size() - off, SHIM_SEND_FLAGS); if (n <= 0) { ok = false; break; } off += (size_t)n; }
  if (ok) { off = 0; while (off < payload.size()) { ssize_t n = send(g_fd, payload.data() + off, payload.size() - off, SHIM_SEND_FLAGS); if (n <= 0) { ok = false; break; } off += (size_t)n; } }
  pthread_mutex_unlock(&g_send_lock);
  return ok;
}

static void build_telemetry(std::string &o) {
  o = R"({"game":)"; o += json_quote(g_game.c_str()); o += R"(,"paused":)"; o += g_paused.load() ? "true" : "false"; o += R"(,"ch":{)";
  bool first = true; pthread_mutex_lock(&g_lock);
  for (int i = 0; i < SHIM_CHANNEL_COUNT; i++) {
    if (!g_has[i]) continue;
    if (!first) o += ','; first = false;
    o += json_quote(SHIM_CHANNELS[i].name); o += ':';; fmt_value(o, g_values[i]);
  }
  pthread_mutex_unlock(&g_lock);
  o += "}}";
}

static void *sender(void *) {
  while (g_run.load()) {
    if (g_fd < 0) {
      g_fd = connect_ipc();
      if (g_fd < 0) { g_reconnects.fetch_add(1); sleep_ms(300); continue; }
      g_connected.store(1); send_frame(T_HELLO, R"({"shim":"b2-sdk-abi"})");
      log_line("[ATS Co-Driver] telemetry ready (port 25555, this PC only)");
    }
    std::string body; build_telemetry(body);
    if (!send_frame(T_TELEMETRY, body)) { close(g_fd); g_fd = -1; g_connected.store(0); g_reconnects.fetch_add(1); sleep_ms(300); continue; }
    g_frames.fetch_add(1);
    uint64_t target = now_ns() + 16666666ull; uint64_t cur = now_ns(); if (cur < target) sleep_ms((int)((target - cur) / 1000000ull) + 1);
  }
  if (g_fd >= 0) { close(g_fd); g_fd = -1; g_connected.store(0); }
  return nullptr;
}

static void *reader(void *) {
  while (g_run.load()) {
    if (g_fd < 0) { sleep_ms(50); continue; }
    unsigned char hdr[26]; size_t got = 0;
    while (got < 26) { ssize_t n = recv(g_fd, hdr + got, 26 - got, 0); if (n <= 0) { sleep_ms(50); got = 0; break; } got += (size_t)n; }
    if (got < 26) continue;
    uint32_t len = ((uint32_t)hdr[22] << 24) | ((uint32_t)hdr[23] << 16) | ((uint32_t)hdr[24] << 8) | hdr[25];
    if (len > 65536) continue;
    std::string b(len, 0); size_t off = 0; while (off < len) { ssize_t n = recv(g_fd, b.data() + off, len - off, 0); if (n <= 0) break; off += (size_t)n; }
    if (off < len) continue;
    const char *mp = strstr(b.c_str(), "mix"); const char *hp = strstr(b.c_str(), "hold"); int mix = -1, hold = 0;
    if (mp) mix = atoi(mp + 5); if (hp) hold = atoi(hp + 6);
    if (mix >= 0) { pthread_mutex_lock(&g_press_lock); g_press.push_back({mix, hold}); pthread_mutex_unlock(&g_press_lock); }
  }
  return nullptr;
}

static scs_result_t input_event_cb(scs_input_event_t *const event_info, const scs_u32_t flags, const scs_context_t context) {
  (void)flags; (void)context;
  pthread_mutex_lock(&g_press_lock);
  if (g_press.empty()) { pthread_mutex_unlock(&g_press_lock); return SCS_RESULT_not_found; }
  std::pair<int,int> p = g_press.front(); g_press.erase(g_press.begin());
  pthread_mutex_unlock(&g_press_lock);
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
  if (!g_run.exchange(1)) { pthread_create(&g_thread, nullptr, sender, nullptr); }
  if (!g_reader_on.exchange(1)) { pthread_create(&g_reader_th, nullptr, reader, nullptr); }
  return SCS_RESULT_ok;
}
EXPORT void scs_telemetry_shutdown(void) {
  if (g_run.exchange(0)) pthread_join(g_thread, nullptr);
  if (g_reader_on.exchange(0)) pthread_join(g_reader_th, nullptr);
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
