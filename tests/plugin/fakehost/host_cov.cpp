/* P6 coverage / fault-injection host for the B2 shim (plugin-shim/shim.cpp).
 *
 * Unlike host_run.cpp (dlopen + official ABI only), this host includes shim.cpp in its own
 * translation unit, compiles with -DSHIM_TEST_FAULTS and calls the static helpers directly. That is
 * what makes the defensive paths reachable and deterministic: short/failed writes, EAGAIN/EINTR on
 * recv, half-read frames, malformed or oversized frames, closed peers, refused/unparseable connects,
 * descriptor exhaustion, double init/shutdown, missing or failing SDK registrations, every JSON
 * value type and every event kind.
 *
 * It is built by tests/plugin/fakehost/build.sh (normal build, no coverage flags) and by
 * plugin-shim/coverage.sh (instrumented with -fprofile-instr-generate -fcoverage-mapping); both run
 * exactly the same phases and assertions, so the driver is never coverage-only.
 * Exit code 0 = every check passed.
 */
#include <arpa/inet.h>
#include <dlfcn.h>
#include <fcntl.h>
#include <netinet/in.h>
#include <poll.h>
#include <signal.h>
#include <stdlib.h>
#include <string.h>
#include <sys/resource.h>
#include <sys/socket.h>
#include <sys/un.h>
#include <unistd.h>

#include <atomic>
#include <chrono>
#include <cstdio>
#include <functional>
#include <string>
#include <thread>
#include <vector>

#if !defined(SHIM_TEST_FAULTS)
#error "host_cov.cpp drives the shim fault seam: compile it with -DSHIM_TEST_FAULTS"
#endif

#include "shim.cpp"

static int g_checks = 0;
static int g_failures = 0;

static bool check_impl(const bool ok, const char *expr, const int line) {
  g_checks++;
  if (!ok) {
    g_failures++;
    fprintf(stderr, "FAIL line %d: %s\n", line, expr);
  }
  return ok;
}
#define CHECK(cond) check_impl((cond), #cond, __LINE__)
#define CHECK_HAS(hay, needle) check_impl((hay).find(needle) != std::string::npos, #hay " has " #needle, __LINE__)

static int64_t h_now_ms() {
  return std::chrono::duration_cast<std::chrono::milliseconds>(std::chrono::steady_clock::now().time_since_epoch()).count();
}
static bool h_wait_until(const std::function<bool()> &pred, const int timeout_ms) {
  const int64_t deadline = h_now_ms() + timeout_ms;
  while (h_now_ms() < deadline) {
    if (pred()) return true;
    std::this_thread::sleep_for(std::chrono::milliseconds(2));
  }
  return pred();
}
static bool h_pair(int sv[2]) { return socketpair(AF_UNIX, SOCK_STREAM, 0, sv) == 0; }
static void h_close(int &fd) { if (fd >= 0) { close(fd); fd = -1; } }
static bool h_read_exact(const int fd, void *buf, const size_t n, const int timeout_ms) {
  size_t got = 0;
  while (got < n) {
    struct pollfd p; p.fd = fd; p.events = POLLIN; p.revents = 0;
    if (poll(&p, 1, timeout_ms) <= 0) return false;
    const ssize_t k = recv(fd, (char *)buf + got, n - got, 0);
    if (k <= 0) return false;
    got += (size_t)k;
  }
  return true;
}
static int h_accept_timeout(const int lfd, const int timeout_ms) {
  struct pollfd p; p.fd = lfd; p.events = POLLIN; p.revents = 0;
  if (poll(&p, 1, timeout_ms) <= 0) return -1;
  return accept(lfd, nullptr, nullptr);
}
static int h_listen_unix(const char *path) {
  unlink(path);
  int fd = socket(AF_UNIX, SOCK_STREAM, 0);
  if (fd < 0) return -1;
  struct sockaddr_un a; memset(&a, 0, sizeof a); a.sun_family = AF_UNIX;
  strncpy(a.sun_path, path, sizeof(a.sun_path) - 1);
  if (bind(fd, (struct sockaddr *)&a, sizeof a) != 0 || listen(fd, 8) != 0) { close(fd); return -1; }
  return fd;
}
static int h_listen_tcp(int *port_out) {
  int fd = socket(AF_INET, SOCK_STREAM, 0);
  if (fd < 0) return -1;
  int one = 1;
  setsockopt(fd, SOL_SOCKET, SO_REUSEADDR, &one, sizeof one);
  struct sockaddr_in a; memset(&a, 0, sizeof a); a.sin_family = AF_INET; a.sin_port = 0;
  a.sin_addr.s_addr = htonl(INADDR_LOOPBACK);
  if (bind(fd, (struct sockaddr *)&a, sizeof a) != 0 || listen(fd, 8) != 0) { close(fd); return -1; }
  socklen_t len = sizeof a;
  if (getsockname(fd, (struct sockaddr *)&a, &len) != 0) { close(fd); return -1; }
  *port_out = ntohs(a.sin_port);
  return fd;
}

// Unique-per-process socket path: the driver may run concurrently with the Go plugin suite, the
// coverage script and a developer's own run, so fixed /tmp names would collide.
static const char *h_sock(const char *tag) {
  static char buf[6][128];
  static int slot = 0;
  char *out = buf[slot++ % 6];
  snprintf(out, sizeof buf[0], "/tmp/ats-shimcov-%d-%s.sock", (int)getpid(), tag);
  return out;
}

// IPC frames, same wire layout as internal/plugin/ipc.
static std::string h_frame(const uint8_t type, const std::string &payload,
                           const uint32_t magic = MAGIC, const uint8_t version = VERSION,
                           const int64_t len_override = -1) {
  const uint32_t len = len_override >= 0 ? (uint32_t)len_override : (uint32_t)payload.size();
  std::string f(26, '\0');
  f[0] = (char)(magic >> 24); f[1] = (char)(magic >> 16); f[2] = (char)(magic >> 8); f[3] = (char)magic;
  f[4] = (char)version; f[5] = (char)type;
  for (int i = 0; i < 8; i++) { f[6 + i] = (char)((7ull >> (i * 8)) & 0xff); f[14 + i] = (char)((424242ull >> (i * 8)) & 0xff); }
  f[22] = (char)(len >> 24); f[23] = (char)(len >> 16); f[24] = (char)(len >> 8); f[25] = (char)len;
  if (len_override < 0) f += payload;
  return f;
}
static bool h_read_frame(const int fd, uint8_t *type, std::string *payload, const int timeout_ms = 1000) {
  unsigned char hdr[26];
  if (!h_read_exact(fd, hdr, sizeof hdr, timeout_ms)) return false;
  const uint32_t len = ((uint32_t)hdr[22] << 24) | ((uint32_t)hdr[23] << 16) | ((uint32_t)hdr[24] << 8) | hdr[25];
  if (type) *type = hdr[5];
  payload->assign(len, '\0');
  return len == 0 || h_read_exact(fd, &(*payload)[0], len, timeout_ms);
}

// SDK-host recorders used by the init phases.
struct ChanReg_h { std::string name; scs_value_type_t type; scs_telemetry_channel_callback_t cb; scs_context_t ctx; };
struct EvReg_h { scs_event_t event; scs_telemetry_event_callback_t cb; scs_context_t ctx; };
static std::vector<ChanReg_h> g_h_ch;
static std::vector<EvReg_h> g_h_ev;
static scs_input_device_t g_h_dev;
static bool g_h_dev_valid = false;
static scs_result_t g_h_reg_dev_result = SCS_RESULT_ok;
static char g_h_last_log[256];
static int g_h_log_n = 0;

static scs_result_t h_reg_ch(const scs_string_t name, const scs_u32_t index, const scs_value_type_t type,
                             const scs_u32_t flags, const scs_telemetry_channel_callback_t cb, const scs_context_t ctx) {
  (void)index; (void)flags;
  ChanReg_h r; r.name = name ? name : ""; r.type = type; r.cb = cb; r.ctx = ctx;
  g_h_ch.push_back(r);
  return SCS_RESULT_ok;
}
static scs_result_t h_unreg_ch(const scs_string_t, const scs_u32_t, const scs_value_type_t) { return SCS_RESULT_ok; }
static scs_result_t h_reg_ev(const scs_event_t event, const scs_telemetry_event_callback_t cb, const scs_context_t ctx) {
  EvReg_h r; r.event = event; r.cb = cb; r.ctx = ctx;
  g_h_ev.push_back(r);
  return SCS_RESULT_ok;
}
static scs_result_t h_unreg_ev(const scs_event_t) { return SCS_RESULT_ok; }
static scs_result_t h_reg_dev(const scs_input_device_t *const dev) { g_h_dev = *dev; g_h_dev_valid = true; return g_h_reg_dev_result; }
static void h_log_cb(const scs_log_type_t, const scs_string_t msg) {
  snprintf(g_h_last_log, sizeof g_h_last_log, "%s", msg ? msg : "");
  g_h_log_n++;
}
static void h_reset_sdk() {
  g_h_ch.clear(); g_h_ev.clear(); memset(&g_h_dev, 0, sizeof g_h_dev); g_h_dev_valid = false;
  g_h_last_log[0] = '\0'; g_h_log_n = 0; g_h_reg_dev_result = SCS_RESULT_ok;
}
static scs_telemetry_init_params_v100_t h_tp() {
  scs_telemetry_init_params_v100_t tp;
  memset(&tp, 0, sizeof tp);
  tp.common.game_name = "American Truck Simulator";
  tp.common.game_id = "ats";
  tp.common.game_version = 0x00010008u;
  tp.common.log = h_log_cb;
  tp.register_for_event = h_reg_ev; tp.unregister_from_event = h_unreg_ev;
  tp.register_for_channel = h_reg_ch; tp.unregister_from_channel = h_unreg_ch;
  return tp;
}
static scs_input_init_params_v100_t h_ip() {
  scs_input_init_params_v100_t ip;
  memset(&ip, 0, sizeof ip);
  ip.common.game_name = "American Truck Simulator";
  ip.common.game_id = "ats";
  ip.common.log = h_log_cb;
  ip.register_device = h_reg_dev;
  return ip;
}

// Worker-thread plumbing for the sender/reader phases.
static std::thread h_start_worker(void *(*fn)(void *)) {
  g_run.store(1);
  return std::thread(fn, nullptr);
}
static void h_stop_worker(std::thread &t) {
  g_run.store(0);
  g_wait_cv.notify_all();
  if (t.joinable()) t.join();
}

// ---------------------------------------------------------------------------------------------------
// Phase: JSON formatting helpers (every scs_value_t type, both escape branches, null inputs).
static void phase_json() {
  h_reset_sdk();
  // json_quote: quote, backslash, control char, and a NUL cut-off (the loop stops at NUL).
  CHECK(json_quote("plain") == "\"plain\"");
  CHECK(json_quote("a\"b\\c") == "\"a\\\"b\\\\c\"");
  CHECK(json_quote(std::string(1, (char)0x01).c_str()) == "\"\\uu0001\"");
  CHECK(json_quote(nullptr) == "\"\"");  // defensive: the SDK promises non-NULL strings

  // fmt_value: every branch of the switch, including the default fallback.
  std::string o;
  { scs_value_t v{}; fmt_value(o, v); CHECK(o == "null"); o.clear(); }  // SCS_VALUE_TYPE_INVALID -> default
  { scs_value_t v{}; v.type = SCS_VALUE_TYPE_bool; v.value_bool.value = 1; fmt_value(o, v); CHECK(o == "true"); o.clear(); }
  { scs_value_t v{}; v.type = SCS_VALUE_TYPE_bool; v.value_bool.value = 0; fmt_value(o, v); CHECK(o == "false"); o.clear(); }
  { scs_value_t v{}; v.type = SCS_VALUE_TYPE_s32; v.value_s32.value = -42; fmt_value(o, v); CHECK(o == "-42"); o.clear(); }
  { scs_value_t v{}; v.type = SCS_VALUE_TYPE_u32; v.value_u32.value = 4000000000u; fmt_value(o, v); CHECK(o == "4000000000"); o.clear(); }
  { scs_value_t v{}; v.type = SCS_VALUE_TYPE_u64; v.value_u64.value = 1234567890123ull; fmt_value(o, v); CHECK(o == "1234567890123"); o.clear(); }
  { scs_value_t v{}; v.type = SCS_VALUE_TYPE_s64; v.value_s64.value = -1234567890123ll; fmt_value(o, v); CHECK(o == "-1234567890123"); o.clear(); }
  { scs_value_t v{}; v.type = SCS_VALUE_TYPE_float; v.value_float.value = 22.5f; fmt_value(o, v); CHECK(o == "22.5"); o.clear(); }
  { scs_value_t v{}; v.type = SCS_VALUE_TYPE_double; v.value_double.value = 3.25; fmt_value(o, v); CHECK(o == "3.250000"); o.clear(); }
  { scs_value_t v{}; v.type = SCS_VALUE_TYPE_fvector; v.value_fvector.x = 1.5f; v.value_fvector.y = 2.5f; v.value_fvector.z = 3.5f; fmt_value(o, v); CHECK(o == "[1.5,2.5,3.5]"); o.clear(); }
  { scs_value_t v{}; v.type = SCS_VALUE_TYPE_dvector; v.value_dvector.x = 1.0; v.value_dvector.y = 2.0; v.value_dvector.z = 3.0; fmt_value(o, v); CHECK(o == "[1.000,2.000,3.000]"); o.clear(); }
  { scs_value_t v{}; v.type = SCS_VALUE_TYPE_euler; v.value_euler.heading = 0.25f; v.value_euler.pitch = 0.0f; v.value_euler.roll = -0.5f; fmt_value(o, v); CHECK(o == "[0.25000,0.00000,-0.50000]"); o.clear(); }
  {
    scs_value_t v{}; v.type = SCS_VALUE_TYPE_fplacement;
    v.value_fplacement.position.x = 1.0f; v.value_fplacement.position.y = 2.0f; v.value_fplacement.position.z = 3.0f;
    v.value_fplacement.orientation.heading = 0.5f; v.value_fplacement.orientation.pitch = 0.0f; v.value_fplacement.orientation.roll = -0.25f;
    fmt_value(o, v);
    CHECK_HAS(o, "\"pos\":[1.000,2.000,3.000]"); CHECK_HAS(o, "\"rot\":[0.50000,0.00000,-0.25000]"); o.clear();
  }
  {
    scs_value_t v{}; v.type = SCS_VALUE_TYPE_dplacement;
    v.value_dplacement.position.x = -1.0; v.value_dplacement.position.y = 2.0; v.value_dplacement.position.z = -3.5;
    v.value_dplacement.orientation.heading = 0.125; v.value_dplacement.orientation.pitch = 0.0; v.value_dplacement.orientation.roll = 0.5;
    fmt_value(o, v);
    CHECK_HAS(o, "\"pos\":[-1.000,2.000,-3.500]"); CHECK_HAS(o, "\"rot\":[0.12500,0.00000,0.50000]"); o.clear();
  }
  { scs_value_t v{}; v.type = SCS_VALUE_TYPE_string; v.value_string.value = "hey\t"; fmt_value(o, v); CHECK(o == "\"hey\\uu0009\""); o.clear(); }
  { scs_value_t v{}; v.type = SCS_VALUE_TYPE_string; v.value_string.value = nullptr; fmt_value(o, v); CHECK(o == "\"\""); o.clear(); }

  // append_attrs: null array, empty array (terminator only), and multiple attributes.
  o.clear(); append_attrs(o, nullptr); CHECK(o == "{}"); o.clear();
  { scs_named_value_t a[1]; memset(a, 0, sizeof a); o.clear(); append_attrs(o, a); CHECK(o == "{}"); o.clear(); }
  {
    scs_named_value_t a[3]; memset(a, 0, sizeof a);
    a[0].name = "brand";
    a[0].value.type = SCS_VALUE_TYPE_string; a[0].value.value_string.value = "Kenworth";
    a[1].name = "gears";
    a[1].value.type = SCS_VALUE_TYPE_u32; a[1].value.value_u32.value = 18;
    o.clear(); append_attrs(o, a);
    CHECK(o == "{\"brand\":\"Kenworth\",\"gears\":18}"); o.clear();
  }

  // Event payload builders: normal id, null id, null attributes.
  { scs_telemetry_configuration_t c; c.id = "truck"; c.attributes = nullptr;
    const std::string s = build_event_config(&c);
    CHECK_HAS(s, "\"kind\":\"config\""); CHECK_HAS(s, "\"id\":\"truck\""); CHECK_HAS(s, "\"attrs\":{}"); }
  { scs_telemetry_configuration_t c; c.id = nullptr; c.attributes = nullptr;
    const std::string s = build_event_config(&c); CHECK_HAS(s, "\"id\":\"\""); }
  { scs_telemetry_gameplay_event_t g; g.id = "job.delivered"; g.attributes = nullptr;
    const std::string s = build_event_gameplay(&g);
    CHECK_HAS(s, "\"kind\":\"event\""); CHECK_HAS(s, "\"name\":\"job.delivered\""); CHECK_HAS(s, "\"time\":"); CHECK_HAS(s, "\"attr\":{}"); }
  { scs_telemetry_gameplay_event_t g; g.id = nullptr; g.attributes = nullptr;
    const std::string s = build_event_gameplay(&g); CHECK_HAS(s, "\"name\":\"\""); }

  // game_version_string formats "<game_id> <major>.<minor>".
  char vb[64];
  g_game_id = "ats"; g_game_version = 0x00010008u; game_version_string(vb, sizeof vb); CHECK(std::string(vb) == "ats 1.8");
  g_game_version = 0x0002000bu; game_version_string(vb, sizeof vb); CHECK(std::string(vb) == "ats 2.11");
  g_game_id = "ats"; g_game_version = 0x00010008u;

  // log_line forwards only when a logger was registered.
  g_log = nullptr; log_line("dropped");
  g_log = h_log_cb; log_line("kept"); CHECK(g_h_log_n == 1); CHECK(std::string(g_h_last_log) == "kept");
  g_log = nullptr;
}

// ---------------------------------------------------------------------------------------------------
// Phase: SDK callbacks (channel/event) behave for valid, out-of-range and null inputs.
static void phase_callbacks() {
  h_reset_sdk();
  // on_channel: in-range stores the value; out-of-range and null values are ignored but counted.
  {
    scs_value_t v{}; v.type = SCS_VALUE_TYPE_float; v.value_float.value = 22.5f;
    const uint64_t before = g_cb_n.load();
    on_channel("truck.speed", 0, &v, (scs_context_t)(intptr_t)4);
    CHECK(g_has[4] == 1); CHECK(g_values[4].value_float.value == 22.5f);
    CHECK(g_cb_n.load() == before + 1);
    on_channel("truck.speed", 0, &v, (scs_context_t)(intptr_t)-1);
    on_channel("truck.speed", 0, &v, (scs_context_t)(intptr_t)SHIM_CHANNEL_COUNT);
    on_channel("truck.speed", 0, nullptr, (scs_context_t)(intptr_t)0);
    CHECK(g_cb_n.load() == before + 4);
    // Repeated samples update the max through the stats lock. Real samples are sub-millisecond,
    // so drive the helper directly to exercise both sides of the max comparison.
    for (int i = 0; i < 5; i++) on_channel("truck.speed", 0, &v, (scs_context_t)(intptr_t)4);
    CHECK(read_cb_max_us() >= 0);
    note_cb_sample(5000); CHECK(read_cb_max_us() == 5);
    note_cb_sample(1000); CHECK(read_cb_max_us() == 5);  // below the running max: not replaced
    note_cb_sample(9000); CHECK(read_cb_max_us() == 9);  // above the running max: replaced
  }
  // on_event: paused/started flip the flag; configuration/gameplay need a frame sink; nulls are safe.
  {
    g_paused.store(0);
    on_event(SCS_TELEMETRY_EVENT_paused, nullptr, nullptr); CHECK(g_paused.load() == 1);
    on_event(SCS_TELEMETRY_EVENT_started, nullptr, nullptr); CHECK(g_paused.load() == 0);
    on_event(SCS_TELEMETRY_EVENT_frame_start, nullptr, nullptr);   // unrelated event: ignored
    on_event(SCS_TELEMETRY_EVENT_configuration, nullptr, nullptr); // configuration without info: ignored
    on_event(SCS_TELEMETRY_EVENT_gameplay, nullptr, nullptr);      // gameplay without info: ignored
  }
  // With a socket attached, the configuration/gameplay callbacks emit T_EVENT frames.
  {
    int sv[2]; CHECK(h_pair(sv));
    g_fd = sv[0];
    scs_named_value_t a[2]; memset(a, 0, sizeof a);
    a[0].name = "brand"; a[0].value.type = SCS_VALUE_TYPE_string; a[0].value.value_string.value = "Kenworth";
    scs_telemetry_configuration_t cfg; cfg.id = "truck"; cfg.attributes = a;
    on_event(SCS_TELEMETRY_EVENT_configuration, &cfg, nullptr);
    uint8_t type = 0; std::string payload;
    CHECK(h_read_frame(sv[1], &type, &payload));
    CHECK(type == T_EVENT); CHECK_HAS(payload, "\"kind\":\"config\""); CHECK_HAS(payload, "\"brand\":\"Kenworth\"");
    scs_telemetry_gameplay_event_t g; g.id = "player.fined"; g.attributes = nullptr;
    on_event(SCS_TELEMETRY_EVENT_gameplay, &g, nullptr);
    CHECK(h_read_frame(sv[1], &type, &payload));
    CHECK(type == T_EVENT); CHECK_HAS(payload, "\"kind\":\"event\""); CHECK_HAS(payload, "\"name\":\"player.fined\"");
    h_close(g_fd); h_close(sv[1]);
  }
  g_log = nullptr;
}

// ---------------------------------------------------------------------------------------------------
// Phase: low-level socket helpers under injected faults (short reads, EAGAIN, EINTR, closed peers).
static void phase_sockets() {
  // shim_write_all + send_frame succeed on a live socketpair.
  {
    int sv[2]; CHECK(h_pair(sv));
    g_fd = sv[0];
    CHECK(send_frame(T_TELEMETRY, "{}"));
    uint8_t type = 0; std::string payload;
    CHECK(h_read_frame(sv[1], &type, &payload));
    CHECK(type == T_TELEMETRY); CHECK(payload == "{}");
    h_close(g_fd); h_close(sv[1]);
  }
  // send_frame with no connection is a no-op that reports failure.
  {
    g_fd = SHIM_INVALID_SOCKET;
    CHECK(!send_frame(T_TELEMETRY, "{}"));
  }
  // send_frame reports a failed write when the peer is gone and leaves the socket open.
  {
    int sv[2]; CHECK(h_pair(sv));
    close(sv[1]);
    g_fd = sv[0];
    CHECK(!send_frame(T_TELEMETRY, "{}"));
    g_fd = SHIM_INVALID_SOCKET;
    close(sv[0]);
  }
  // shim_write_all fails when the peer is gone (SIGPIPE ignored by main).
  {
    int sv[2]; CHECK(h_pair(sv));
    close(sv[1]);
    write(sv[0], "x", 1);  // first write still fits the socket buffer
    CHECK(!shim_write_all(sv[0], "abc", 3));
    close(sv[0]);
  }
  // shim_read_some: EINTR is reported as a retryable timeout; EBADF/closed as a hard close.
  {
    int sv[2]; CHECK(h_pair(sv));
    g_test_eintr.store(1);
    CHECK(shim_read_some(sv[0], (char *)"", 1) == -1);  // injected EINTR
    write(sv[1], "x", 1);
    char c = 0;
    CHECK(shim_read_some(sv[0], &c, 1) == 1); CHECK(c == 'x');
    close(sv[1]);
    CHECK(shim_read_some(sv[0], &c, 1) == 0);  // peer closed
    close(sv[0]);
  }
  {
    // Closed (invalid) descriptor: recv fails with a non-retryable errno -> hard close.
    int sv[2]; CHECK(h_pair(sv)); close(sv[0]); close(sv[1]);
    CHECK(shim_read_some(sv[0], (char *)"", 1) == 0);
  }
  {
    // SO_RCVTIMEO turns an idle read into EAGAIN, reported as a retryable timeout.
    int sv[2]; CHECK(h_pair(sv));
    struct timeval tv; tv.tv_sec = 0; tv.tv_usec = 20000;
    setsockopt(sv[0], SOL_SOCKET, SO_RCVTIMEO, &tv, sizeof tv);
    CHECK(shim_read_some(sv[0], (char *)"", 1) == -1);
    close(sv[0]); close(sv[1]);
  }
  // read_full: exact read, retry after EAGAIN/EINTR, and failure on a closed peer.
  {
    int sv[2]; CHECK(h_pair(sv));
    write(sv[1], "xy", 2);
    char buf[2] = {0, 0};
    CHECK(read_full(sv[0], buf, 2) == 1); CHECK(buf[0] == 'x' && buf[1] == 'y');
    close(sv[1]);
    CHECK(read_full(sv[0], buf, 1) == 0);
    close(sv[0]);
  }
  {
    // EAGAIN then success: read_full keeps retrying while the peer stays idle.
    int sv[2]; CHECK(h_pair(sv));
    struct timeval tv; tv.tv_sec = 0; tv.tv_usec = 20000;
    setsockopt(sv[0], SOL_SOCKET, SO_RCVTIMEO, &tv, sizeof tv);
    std::atomic<int> rc{0};
    char out[2] = {0, 0};
    std::thread t([&]() { rc.store(read_full(sv[0], out, 2)); });
    std::this_thread::sleep_for(std::chrono::milliseconds(60));
    write(sv[1], "ok", 2);
    t.join();
    CHECK(rc.load() == 1); CHECK(out[0] == 'o' && out[1] == 'k');
    close(sv[0]); close(sv[1]);
  }
  {
    // EINTR then success covered through read_full with the injection seam.
    int sv[2]; CHECK(h_pair(sv));
    g_test_eintr.store(1);
    write(sv[1], "z", 1);
    char c = 0;
    CHECK(read_full(sv[0], &c, 1) == 1); CHECK(c == 'z');
    g_test_eintr.store(0);
    close(sv[0]); close(sv[1]);
  }
}

// ---------------------------------------------------------------------------------------------------
// Phase: connect_ipc over unix and tcp endpoints, including every failure mode.
static void phase_connect() {
  // Unix: an explicit "unix:" prefix and a bare path both connect; accept and close.
  {
    const char *sock = h_sock("connect");
    int lfd = h_listen_unix(sock); CHECK(lfd >= 0);
    snprintf(g_ipc, sizeof g_ipc, "unix:%s", sock);
    shim_socket_t s = connect_ipc();
    CHECK(s != SHIM_INVALID_SOCKET);
    int peer = h_accept_timeout(lfd, 1000); CHECK(peer >= 0);
    if (peer >= 0) close(peer);
    shim_close(s); close(lfd);
    // Bare path form (no "unix:" prefix).
    lfd = h_listen_unix(sock); CHECK(lfd >= 0);
    snprintf(g_ipc, sizeof g_ipc, "%s", sock);
    s = connect_ipc();
    CHECK(s != SHIM_INVALID_SOCKET);
    peer = h_accept_timeout(lfd, 1000); CHECK(peer >= 0);
    if (peer >= 0) close(peer);
    shim_close(s); close(lfd);
    unlink(sock);
  }
  // Unix: no listener -> connect fails and the socket is closed.
  {
    const char *sock = h_sock("noserver");
    unlink(sock);
    snprintf(g_ipc, sizeof g_ipc, "unix:%s", sock);
    CHECK(connect_ipc() == SHIM_INVALID_SOCKET);
  }
  // TCP: valid endpoint.
  {
    int port = 0;
    int lfd = h_listen_tcp(&port); CHECK(lfd >= 0);
    snprintf(g_ipc, sizeof g_ipc, "tcp:127.0.0.1:%d", port);
    shim_socket_t s = connect_ipc();
    CHECK(s != SHIM_INVALID_SOCKET);
    int peer = h_accept_timeout(lfd, 1000); CHECK(peer >= 0);
    if (peer >= 0) close(peer);
    shim_close(s); close(lfd);
  }
  // TCP: missing ':port' separator.
  {
    snprintf(g_ipc, sizeof g_ipc, "tcp:127.0.0.1");
    CHECK(connect_ipc() == SHIM_INVALID_SOCKET);
  }
  // TCP: host that is not an IPv4 literal.
  {
    snprintf(g_ipc, sizeof g_ipc, "tcp:not-an-ip:25556");
    CHECK(connect_ipc() == SHIM_INVALID_SOCKET);
  }
  // TCP: nothing listening on the port -> connect refused.
  {
    int port = 0;
    int lfd = h_listen_tcp(&port); CHECK(lfd >= 0);
    close(lfd);  // free the port so connect is refused
    snprintf(g_ipc, sizeof g_ipc, "tcp:127.0.0.1:%d", port);
    CHECK(connect_ipc() == SHIM_INVALID_SOCKET);
  }
  // socket() failure: shrink the descriptor table so both AF_INET and AF_UNIX sockets fail to open.
  {
    struct rlimit rl; CHECK(getrlimit(RLIMIT_NOFILE, &rl) == 0);
    const rlim_t old_soft = rl.rlim_cur;
    const rlim_t probe = 32;
    rl.rlim_cur = probe;
    if (setrlimit(RLIMIT_NOFILE, &rl) == 0) {
      std::vector<int> fds;
      while (fds.size() < (size_t)probe + 8) {
        const int fd = open("/dev/null", O_RDONLY);
        if (fd < 0) break;
        fds.push_back(fd);
      }
      snprintf(g_ipc, sizeof g_ipc, "tcp:127.0.0.1:25556");
      CHECK(connect_ipc() == SHIM_INVALID_SOCKET);
      snprintf(g_ipc, sizeof g_ipc, "unix:%s", h_sock("emfile"));
      CHECK(connect_ipc() == SHIM_INVALID_SOCKET);
      for (size_t i = 0; i < fds.size(); i++) close(fds[i]);
    }
    rl.rlim_cur = old_soft;
    setrlimit(RLIMIT_NOFILE, &rl);
  }
  snprintf(g_ipc, sizeof g_ipc, "/tmp/ats-codriver-plugin.sock");
}

// ---------------------------------------------------------------------------------------------------
// Phase: telemetry JSON body builder with sparse channel state.
static void phase_telemetry() {
  memset(g_has, 0, sizeof g_has);
  g_paused.store(1);
  g_game = "ats 1.8";
  std::string body;
  build_telemetry(body);  // no channels at all: the "," separator branch is never taken
  CHECK_HAS(body, "\"game\":\"ats 1.8\"");
  CHECK_HAS(body, "\"paused\":true");
  CHECK_HAS(body, "\"ch\":{}");
  {
    scs_value_t v{}; v.type = SCS_VALUE_TYPE_bool; v.value_bool.value = 0;
    g_values[12] = v; g_has[12] = 1;
  }
  g_paused.store(0);
  body.clear(); build_telemetry(body);  // one channel: first==true, no comma
  CHECK_HAS(body, "\"paused\":false");
  CHECK_HAS(body, "\"truck.brake.parking\":false");
  {
    scs_value_t v{}; v.type = SCS_VALUE_TYPE_dplacement;
    v.value_dplacement.position.x = 1.0; v.value_dplacement.position.y = 2.0; v.value_dplacement.position.z = 3.0;
    g_values[3] = v; g_has[3] = 1;
  }
  body.clear(); build_telemetry(body);  // two channels: the separator branch runs
  CHECK_HAS(body, "\"truck.world.placement\":{");
  memset(g_has, 0, sizeof g_has);
}

// ---------------------------------------------------------------------------------------------------
// Phase: sender thread -- connect, hello, pacing, write failure and reconnect accounting.
static void phase_sender() {
  // No listener: the sender retries, counts reconnects, then shuts down cleanly.
  {
    const char *sock = h_sock("sender-none");
    unlink(sock);
    snprintf(g_ipc, sizeof g_ipc, "unix:%s", sock);
    g_fd = SHIM_INVALID_SOCKET;
    const uint64_t r0 = g_reconnects.load();
    std::thread t = h_start_worker(sender);
    CHECK(h_wait_until([r0]() { return g_reconnects.load() > r0; }, 3000));
    h_stop_worker(t);
    CHECK(g_reconnects.load() > r0);
    CHECK(g_fd == SHIM_INVALID_SOCKET);
  }
  // Live sidecar: hello frame first, then telemetry frames at ~60 Hz.
  {
    const char *sock = h_sock("sender-live");
    int lfd = h_listen_unix(sock); CHECK(lfd >= 0);
    snprintf(g_ipc, sizeof g_ipc, "unix:%s", sock);
    memset(g_has, 0, sizeof g_has);
    {
      scs_value_t v{}; v.type = SCS_VALUE_TYPE_float; v.value_float.value = 22.5f;
      g_values[4] = v; g_has[4] = 1;
    }
    g_fd = SHIM_INVALID_SOCKET;
    std::thread t = h_start_worker(sender);
    const int peer = h_accept_timeout(lfd, 2000); CHECK(peer >= 0);
    uint8_t type = 0; std::string payload;
    CHECK(h_read_frame(peer, &type, &payload));
    CHECK(type == T_HELLO); CHECK_HAS(payload, "\"shim\":\"b2-sdk-abi\"");
    CHECK(g_connected.load() == 1);
    CHECK(h_read_frame(peer, &type, &payload));
    CHECK(type == T_TELEMETRY); CHECK_HAS(payload, "\"truck.speed\":22.5");
    // Drop the peer: the next send fails, the sender closes g_fd, counts a reconnect and retries.
    close(peer);
    CHECK(h_wait_until([]() { return g_fd == SHIM_INVALID_SOCKET || g_reconnects.load() > 0; }, 3000));
    h_stop_worker(t);
    CHECK(g_reconnects.load() > 0);
    h_close(g_fd);
    close(lfd);
    unlink(sock);
  }
  // Sender with a dead socket already attached: the telemetry write fails, the connection is
  // dropped, a reconnect is counted, and the next connect attempt fails too.
  {
    const char *sock = h_sock("sender-dead");
    unlink(sock);
    snprintf(g_ipc, sizeof g_ipc, "unix:%s", sock);
    int sv[2]; CHECK(h_pair(sv));
    close(sv[1]);              // peer gone: both writes fail
    g_fd = sv[0];
    const uint64_t r0 = g_reconnects.load();
    std::thread t = h_start_worker(sender);
    CHECK(h_wait_until([r0]() { return g_reconnects.load() > r0; }, 3000));
    h_stop_worker(t);
    CHECK(g_fd == SHIM_INVALID_SOCKET);
    h_close(g_fd);
  }
  // Shutdown while the sender is paced mid-frame: wait_for_interrupt returns false and the loop
  // exits through the break, not through the while-condition.
  {
    const char *sock = h_sock("sender-pace");
    int lfd = h_listen_unix(sock); CHECK(lfd >= 0);
    snprintf(g_ipc, sizeof g_ipc, "unix:%s", sock);
    g_fd = SHIM_INVALID_SOCKET;
    std::thread t = h_start_worker(sender);
    const int peer = h_accept_timeout(lfd, 2000); CHECK(peer >= 0);
    CHECK(h_wait_until([]() { return g_frames.load() > 0; }, 3000));
    g_run.store(0);
    g_wait_cv.notify_all();
    if (t.joinable()) t.join();
    if (peer >= 0) close(peer);
    h_close(g_fd);
    close(lfd);
    unlink(sock);
  }
  // Sender started with no fault and no endpoint, then shut down while it waits to retry: the
  // reconnect back-off returns false and the loop leaves through the break.
  {
    const char *sock = h_sock("sender-retry");
    unlink(sock);
    snprintf(g_ipc, sizeof g_ipc, "unix:%s", sock);
    g_fd = SHIM_INVALID_SOCKET;
    const uint64_t r0 = g_reconnects.load();
    std::thread t = h_start_worker(sender);
    CHECK(h_wait_until([r0]() { return g_reconnects.load() > r0; }, 3000));
    g_run.store(0);
    g_wait_cv.notify_all();
    if (t.joinable()) t.join();
    CHECK(g_fd == SHIM_INVALID_SOCKET);
  }
  // Reader with a peer that closes before sending a full header: read_full returns 0, the
  // connection is dropped and the next loop iteration waits for a reconnect.
  {
    const char *sock = h_sock("reader-close");
    int lfd = h_listen_unix(sock); CHECK(lfd >= 0);
    snprintf(g_ipc, sizeof g_ipc, "unix:%s", sock);
    g_fd = SHIM_INVALID_SOCKET;
    std::thread rt = h_start_worker(reader);
    {
      g_fd = connect_ipc();
      CHECK(g_fd != SHIM_INVALID_SOCKET);
      const int peer = h_accept_timeout(lfd, 2000); CHECK(peer >= 0);
      CHECK(write(peer, "short", 5) == 5);
      close(peer);  // closes mid-header
    }
    CHECK(h_wait_until([]() { return g_fd == SHIM_INVALID_SOCKET; }, 3000));
    h_stop_worker(rt);
    close(lfd);
    unlink(sock);
  }
  // Shutdown while the sender still waits mid-frame-end does not hang.
  {
    const char *sock = h_sock("sender-quit");
    unlink(sock);
    snprintf(g_ipc, sizeof g_ipc, "unix:%s", sock);
    g_fd = SHIM_INVALID_SOCKET;
    std::thread t = h_start_worker(sender);
    std::this_thread::sleep_for(std::chrono::milliseconds(30));
    const int64_t t0 = h_now_ms();
    h_stop_worker(t);
    CHECK(h_now_ms() - t0 < 1500);
  }
  snprintf(g_ipc, sizeof g_ipc, "/tmp/ats-codriver-plugin.sock");
}

// ---------------------------------------------------------------------------------------------------
// Phase: reader thread -- valid press frames, bad magic/version, oversized and truncated frames.
static void phase_reader() {
  const char *sock = h_sock("reader");
  int lfd = h_listen_unix(sock); CHECK(lfd >= 0);
  snprintf(g_ipc, sizeof g_ipc, "unix:%s", sock);
  g_fd = SHIM_INVALID_SOCKET;
  g_press_lock.lock(); g_press.clear(); g_press_lock.unlock();
  std::thread rt = h_start_worker(reader);
  int peer = -1;
  {
    g_fd = connect_ipc();
    CHECK(g_fd != SHIM_INVALID_SOCKET);
    peer = h_accept_timeout(lfd, 2000); CHECK(peer >= 0);
  }
  // A well-formed press frame containing both "mix" and "hold": queued for input_event_cb.
  const std::string press = h_frame(T_PRESS, R"({"mix":5,"hold":200})");
  CHECK(write(peer, press.data(), press.size()) == (ssize_t)press.size());
  CHECK(h_wait_until([]() { g_press_lock.lock(); const bool any = !g_press.empty(); g_press_lock.unlock(); return any; }, 2000));
  {
    g_press_lock.lock();
    const bool ok = g_press.size() == 1 && g_press[0].first == 5 && g_press[0].second == 200;
    g_press.clear(); g_press_lock.unlock();
    CHECK(ok);
  }
  // A press frame with "mix" but no "hold": hold defaults to 0.
  const std::string press_nohold = h_frame(T_PRESS, R"({"mix":1})");
  CHECK(write(peer, press_nohold.data(), press_nohold.size()) == (ssize_t)press_nohold.size());
  CHECK(h_wait_until([]() { g_press_lock.lock(); const bool any = !g_press.empty(); g_press_lock.unlock(); return any; }, 2000));
  {
    g_press_lock.lock();
    const bool ok = g_press.size() == 1 && g_press[0].first == 1 && g_press[0].second == 0;
    g_press.clear(); g_press_lock.unlock();
    CHECK(ok);
  }
  // A frame without "mix" is parsed but not queued.
  const std::string nopress = h_frame(T_TELEMETRY, R"({"hold":7})");
  CHECK(write(peer, nopress.data(), nopress.size()) == (ssize_t)nopress.size());
  std::this_thread::sleep_for(std::chrono::milliseconds(30));
  { g_press_lock.lock(); CHECK(g_press.empty()); g_press_lock.unlock(); }
  // Bad magic disconnects the reader.
  const uint64_t bad0 = g_bad_frames.load();
  const std::string badmagic = h_frame(T_PRESS, "{}", 0xdeadbeefu);
  CHECK(write(peer, badmagic.data(), badmagic.size()) == (ssize_t)badmagic.size());
  CHECK(h_wait_until([]() { return g_fd == SHIM_INVALID_SOCKET; }, 3000));
  CHECK(g_bad_frames.load() > bad0);
  h_close(peer);
  // Reconnect for the bad-version case.
  {
    g_fd = connect_ipc();
    CHECK(g_fd != SHIM_INVALID_SOCKET);
    peer = h_accept_timeout(lfd, 2000); CHECK(peer >= 0);
  }
  const uint64_t bad1 = g_bad_frames.load();
  const std::string badver = h_frame(T_PRESS, "{}", MAGIC, (uint8_t)99);
  CHECK(write(peer, badver.data(), badver.size()) == (ssize_t)badver.size());
  CHECK(h_wait_until([]() { return g_fd == SHIM_INVALID_SOCKET; }, 3000));
  CHECK(g_bad_frames.load() > bad1);
  h_close(peer);
  // Reconnect for the oversized-length case.
  {
    g_fd = connect_ipc();
    CHECK(g_fd != SHIM_INVALID_SOCKET);
    peer = h_accept_timeout(lfd, 2000); CHECK(peer >= 0);
  }
  const uint64_t bad2 = g_bad_frames.load();
  const std::string big = h_frame(T_PRESS, "", MAGIC, VERSION, (int64_t)SHIM_MAX_PAYLOAD + 1);
  CHECK(write(peer, big.data(), big.size()) == (ssize_t)big.size());
  CHECK(h_wait_until([]() { return g_fd == SHIM_INVALID_SOCKET; }, 3000));
  CHECK(g_bad_frames.load() > bad2);
  h_close(peer);
  // Reconnect for a truncated payload (header promises 10 bytes, peer closes after 3).
  {
    g_fd = connect_ipc();
    CHECK(g_fd != SHIM_INVALID_SOCKET);
    peer = h_accept_timeout(lfd, 2000); CHECK(peer >= 0);
  }
  const uint64_t bad3 = g_bad_frames.load();
  const std::string trunc = h_frame(T_PRESS, "", MAGIC, VERSION, (int64_t)10);
  CHECK(write(peer, trunc.data(), trunc.size()) == (ssize_t)trunc.size());
  CHECK(write(peer, "abc", 3) == 3);
  close(peer);  // peer closes mid-payload
  CHECK(h_wait_until([bad3]() { return g_bad_frames.load() > bad3; }, 3000));
  // Reader idle loop: no connection, shut it down.
  h_stop_worker(rt);
  h_close(g_fd);
  close(lfd);
  unlink(sock);
  snprintf(g_ipc, sizeof g_ipc, "/tmp/ats-codriver-plugin.sock");
}

// ---------------------------------------------------------------------------------------------------
// Phase: input_event_cb -- empty queue, valid indices, value types, out-of-range indices.
static void phase_input() {
  memset(g_input_types, 0, sizeof g_input_types);
  for (int i = 0; i < SHIM_INPUT_COUNT; i++) g_input_types[i] = SCS_VALUE_TYPE_bool;
  scs_input_event_t e; memset(&e, 0, sizeof e);
  // Empty queue -> not_found.
  CHECK(input_event_cb(&e, 0, nullptr) == SCS_RESULT_not_found);
  // Bool input with a positive hold -> true.
  g_press_lock.lock(); g_press.push_back({5, 200}); g_press_lock.unlock();
  memset(&e, 0, sizeof e);
  CHECK(input_event_cb(&e, 0, nullptr) == SCS_RESULT_ok);
  CHECK(e.input_index == 5); CHECK(e.value_bool.value == 1);
  // Bool input with a negative hold -> false.
  g_press_lock.lock(); g_press.push_back({5, -1}); g_press_lock.unlock();
  memset(&e, 0, sizeof e);
  CHECK(input_event_cb(&e, 0, nullptr) == SCS_RESULT_ok);
  CHECK(e.input_index == 5); CHECK(e.value_bool.value == 0);
  // Float-typed input -> value_float.
  g_input_types[6] = SCS_VALUE_TYPE_float;
  g_press_lock.lock(); g_press.push_back({6, 12}); g_press_lock.unlock();
  memset(&e, 0, sizeof e);
  CHECK(input_event_cb(&e, 0, nullptr) == SCS_RESULT_ok);
  CHECK(e.input_index == 6); CHECK(e.value_float.value == 12.0f);
  // Out-of-range indices are rejected (and dropped), never forwarded to the SDK host.
  g_press_lock.lock(); g_press.push_back({-3, 1}); g_press_lock.unlock();
  CHECK(input_event_cb(&e, 0, nullptr) == SCS_RESULT_not_found);
  g_press_lock.lock(); g_press.push_back({SHIM_INPUT_COUNT, 1}); g_press_lock.unlock();
  CHECK(input_event_cb(&e, 0, nullptr) == SCS_RESULT_not_found);
  g_press_lock.lock(); CHECK(g_press.empty()); g_press_lock.unlock();
}

// ---------------------------------------------------------------------------------------------------
// Phase: scs_telemetry_init / scs_telemetry_shutdown and scs_input_init through the exported ABI.
static void phase_exports() {
  // telemetry: null params, unsupported version, supported 1.00 and 1.01.
  CHECK(scs_telemetry_init(SCS_TELEMETRY_VERSION_1_01, nullptr) == SCS_RESULT_invalid_parameter);
  scs_telemetry_init_params_v100_t tp = h_tp();
  CHECK(scs_telemetry_init(0x00000007u, &tp) == SCS_RESULT_unsupported);
  // The default endpoint (set by earlier phases via g_ipc) survives an unset/empty env var.
  CHECK(std::string(g_ipc) == "/tmp/ats-codriver-plugin.sock");
  unsetenv("CODRIVER_PLUGIN_IPC");
  CHECK(scs_telemetry_init(SCS_TELEMETRY_VERSION_1_01, &tp) == SCS_RESULT_ok);
  CHECK(std::string(g_ipc) == "/tmp/ats-codriver-plugin.sock");
  scs_telemetry_shutdown();
  setenv("CODRIVER_PLUGIN_IPC", "", 1);
  CHECK(scs_telemetry_init(SCS_TELEMETRY_VERSION_1_01, &tp) == SCS_RESULT_ok);
  CHECK(std::string(g_ipc) == "/tmp/ats-codriver-plugin.sock");
  scs_telemetry_shutdown();
  unsetenv("CODRIVER_PLUGIN_IPC");
  // First real init in this process: no IPC endpoint, so the sender just retries.
  h_reset_sdk();
  const char *dead = h_sock("init-none");
  unlink(dead);
  setenv("CODRIVER_PLUGIN_IPC", (std::string("unix:") + dead).c_str(), 1);
  CHECK(scs_telemetry_init(SCS_TELEMETRY_VERSION_1_01, &tp) == SCS_RESULT_ok);
  CHECK(g_h_ch.size() == SHIM_CHANNEL_COUNT);
  CHECK(g_h_ev.size() == SHIM_EVENT_COUNT);
  // Double init while running: threads are not restarted and shutdown still joins them.
  CHECK(scs_telemetry_init(SCS_TELEMETRY_VERSION_1_00, &tp) == SCS_RESULT_ok);
  scs_telemetry_shutdown();
  // An empty env var leaves the previously configured endpoint untouched.
  const std::string prev_ipc(g_ipc);
  setenv("CODRIVER_PLUGIN_IPC", "", 1);
  CHECK(scs_telemetry_init(SCS_TELEMETRY_VERSION_1_00, &tp) == SCS_RESULT_ok);
  CHECK(std::string(g_ipc) == prev_ipc);
  // IPC path longer than the buffer is truncated, not overflowed.
  {
    std::string longpath = "unix:/tmp/";
    for (int i = 0; i < 400; i++) longpath += "x";
    setenv("CODRIVER_PLUGIN_IPC", longpath.c_str(), 1);
    CHECK(scs_telemetry_init(SCS_TELEMETRY_VERSION_1_00, &tp) == SCS_RESULT_ok);
    CHECK(strlen(g_ipc) == sizeof(g_ipc) - 1);
  }
  scs_telemetry_shutdown();
  // Shutdown without a prior init is a no-op (guards the g_run/g_reader_on exchange branches).
  scs_telemetry_shutdown();
  unsetenv("CODRIVER_PLUGIN_IPC");

  // Init with a live endpoint: hello/ready path runs and the log line is produced.
  {
    const char *sock = h_sock("init-live");
    int lfd = h_listen_unix(sock); CHECK(lfd >= 0);
    setenv("CODRIVER_PLUGIN_IPC", (std::string("unix:") + sock).c_str(), 1);
    g_h_log_n = 0; g_h_last_log[0] = '\0';
    h_reset_sdk();
    CHECK(scs_telemetry_init(SCS_TELEMETRY_VERSION_1_01, &tp) == SCS_RESULT_ok);
    const int peer = h_accept_timeout(lfd, 2000); CHECK(peer >= 0);
    uint8_t type = 0; std::string payload;
    CHECK(peer >= 0);
    CHECK(h_read_frame(peer, &type, &payload)); CHECK(type == T_HELLO);
    CHECK(h_wait_until([]() { return g_h_log_n > 0; }, 2000));
    CHECK_HAS(std::string(g_h_last_log), "telemetry ready");
    scs_telemetry_shutdown();
    if (peer >= 0) close(peer);
    close(lfd);
    unlink(sock);
    unsetenv("CODRIVER_PLUGIN_IPC");
  }
  // Init with a registrar-less host: missing register_for_channel/register_for_event callbacks.
  {
    scs_telemetry_init_params_v100_t bare = h_tp();
    bare.register_for_channel = nullptr;
    bare.register_for_event = nullptr;
    setenv("CODRIVER_PLUGIN_IPC", (std::string("unix:") + dead).c_str(), 1);
    h_reset_sdk();
    CHECK(scs_telemetry_init(SCS_TELEMETRY_VERSION_1_01, &bare) == SCS_RESULT_ok);
    CHECK(g_h_ch.empty() && g_h_ev.empty());
    scs_telemetry_shutdown();
    unsetenv("CODRIVER_PLUGIN_IPC");
  }
  // Init with game_id == nullptr keeps the built-in "ats".
  {
    scs_telemetry_init_params_v100_t noid = h_tp();
    noid.common.game_id = nullptr;
    setenv("CODRIVER_PLUGIN_IPC", (std::string("unix:") + dead).c_str(), 1);
    CHECK(scs_telemetry_init(SCS_TELEMETRY_VERSION_1_01, &noid) == SCS_RESULT_ok);
    scs_telemetry_shutdown();
    unsetenv("CODRIVER_PLUGIN_IPC");
  }

  // input: null params, unsupported version, missing register_device, registrar error, ok.
  CHECK(scs_input_init(SCS_INPUT_VERSION_1_00, nullptr) == SCS_RESULT_invalid_parameter);
  scs_input_init_params_v100_t ip = h_ip();
  CHECK(scs_input_init(0x00000009u, &ip) == SCS_RESULT_unsupported);
  ip.register_device = nullptr;
  CHECK(scs_input_init(SCS_INPUT_VERSION_1_00, &ip) == SCS_RESULT_generic_error);
  ip = h_ip();
  g_h_dev_valid = false;
  g_h_reg_dev_result = SCS_RESULT_already_registered;
  CHECK(scs_input_init(SCS_INPUT_VERSION_1_00, &ip) == SCS_RESULT_already_registered);
  g_h_reg_dev_result = SCS_RESULT_ok;
  CHECK(scs_input_init(SCS_INPUT_VERSION_1_00, &ip) == SCS_RESULT_ok);
  CHECK(g_h_dev_valid);
  CHECK(g_h_dev.input_count == SHIM_INPUT_COUNT);
  CHECK(std::string(g_h_dev.name) == "ats_codriver");
  CHECK(std::string(g_h_dev.display_name) == "ATS Co Driver");
  CHECK(g_h_dev.type == SCS_INPUT_DEVICE_TYPE_generic);
  CHECK(g_h_dev.input_event_callback == input_event_cb);
  CHECK(std::string(g_h_dev.inputs[0].name) == SHIM_INPUTS[0].name);
  CHECK(g_h_dev.inputs[0].value_type == (scs_value_type_t)SHIM_INPUTS[0].value_type);
  scs_input_shutdown();

  // b2_shim_stats: with and without callback samples (the 0-guard branch).
  {
    g_cb_n.store(0); g_cb_us.store(0); g_frames.store(0);
    const std::string s0 = b2_shim_stats();
    CHECK_HAS(s0, "\"cb_n\":0"); CHECK_HAS(s0, "\"cb_avg_us\":0.000");
    g_cb_n.store(2); g_cb_us.store(500); g_frames.store(3);
    const std::string s1 = b2_shim_stats();
    CHECK_HAS(s1, "\"cb_n\":2"); CHECK_HAS(s1, "\"cb_avg_us\":250.000"); CHECK_HAS(s1, "\"frames\":3");
    CHECK_HAS(s1, "\"bad_frames\":");
    CHECK_HAS(s1, "\"last_frame_ns\":");
    g_cb_n.store(0); g_cb_us.store(0); g_frames.store(0);
  }
}

// ---------------------------------------------------------------------------------------------------
// Phase: the export table stays complete (the integration suite dlopens these by name).
static void phase_symbols() {
  void *self = dlopen(nullptr, RTLD_NOW);
  if (!self) {
    printf("SYMBOLS skipped (no self handle)\n");
    return;
  }
  CHECK(dlsym(self, "scs_telemetry_init") != nullptr);
  CHECK(dlsym(self, "scs_telemetry_shutdown") != nullptr);
  CHECK(dlsym(self, "scs_input_init") != nullptr);
  CHECK(dlsym(self, "scs_input_shutdown") != nullptr);
  CHECK(dlsym(self, "b2_shim_stats") != nullptr);
  dlclose(self);
}

int main(int argc, char **argv) {
  const bool skip_slow = argc > 1 && strcmp(argv[1], "--fast") == 0;
  signal(SIGPIPE, SIG_IGN);
  setvbuf(stdout, nullptr, _IOLBF, 0);
  printf("host_cov: json\n"); fflush(stdout); phase_json();
  printf("host_cov: callbacks\n"); fflush(stdout); phase_callbacks();
  printf("host_cov: sockets\n"); fflush(stdout); phase_sockets();
  printf("host_cov: connect\n"); fflush(stdout); phase_connect();
  printf("host_cov: telemetry\n"); fflush(stdout); phase_telemetry();
  printf("host_cov: input\n"); fflush(stdout); phase_input();
  printf("host_cov: exports\n"); fflush(stdout); phase_exports();
  printf("host_cov: symbols\n"); fflush(stdout); phase_symbols();
  if (!skip_slow) {
    printf("host_cov: sender\n"); fflush(stdout); phase_sender();
    printf("host_cov: reader\n"); fflush(stdout); phase_reader();
  }
  printf("HOST_COV checks=%d failures=%d\n", g_checks, g_failures);
  return g_failures == 0 ? 0 : 1;
}