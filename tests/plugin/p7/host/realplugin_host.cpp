// P7-E: x86_64 SDK host. Dlopen a real SCS plugin (or the B2 shim), call the
// four SCS exports with an SDK 1.01/1.00 parameter block, probe HTTP /state,
// then shutdown. This mimics the game loader found in amtrucks (P7-E report).
#include "scssdk.h"
#include "scssdk_telemetry.h"
#include "scssdk_input.h"
#include "scssdk_input_device.h"
#include <dlfcn.h>
#include <arpa/inet.h>
#include <netinet/in.h>
#include <sys/socket.h>
#include <sys/time.h>
#include <unistd.h>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <string>
#include <vector>

static int g_channels = 0, g_events = 0, g_devices = 0;
struct ChanReg { std::string name; scs_value_type_t type; scs_u32_t flags; scs_telemetry_channel_callback_t cb; scs_context_t ctx; };
static std::vector<ChanReg> g_regs;
static unsigned g_device_inputs = 0;
static std::string g_device_name;
static scs_u32_t g_max_inputs = 0;

static void log_cb(const scs_log_type_t type, const scs_string_t message) {
  (void)type; printf("LOG %s", message ? message : ""); putchar(10); fflush(stdout);
}
static scs_result_t register_event(const scs_event_t event, const scs_telemetry_event_callback_t cb, const scs_context_t ctx) {
  (void)cb; (void)ctx; g_events++; printf("EVENT id=%u", (unsigned)event); putchar(10); return SCS_RESULT_ok;
}
static scs_result_t unregister_event(const scs_event_t event) {
  (void)event; return SCS_RESULT_ok;
}
static scs_result_t register_channel(const scs_string_t name, const scs_u32_t index, const scs_value_type_t type, const scs_u32_t flags, const scs_telemetry_channel_callback_t cb, const scs_context_t ctx) {
  (void)index; g_channels++; g_regs.push_back(ChanReg{name ? name : "", type, flags, cb, ctx});
  printf("CH name=%s type=%d flags=%u", name ? name : "", (int)type, (unsigned)flags); putchar(10);
  return SCS_RESULT_ok;
}
static scs_result_t unregister_channel(const scs_string_t name, const scs_u32_t index, const scs_value_type_t type) {
  (void)name; (void)index; (void)type; return SCS_RESULT_ok;
}
static scs_result_t register_device(const scs_input_device_t *const dev) {
  g_devices++; g_device_inputs = dev ? dev->input_count : 0; g_device_name = dev && dev->name ? dev->name : "";
  printf("DEVICE name=%s inputs=%u type=%d", g_device_name.c_str(), (unsigned)g_device_inputs, dev ? (int)dev->type : -1); putchar(10);
  if (dev) for (scs_u32_t i = 0; i < dev->input_count; i++) { printf("INPUT idx=%u name=%s type=%d", (unsigned)i, dev->inputs[i].name ? dev->inputs[i].name : "", (int)dev->inputs[i].value_type); putchar(10); }
  return SCS_RESULT_ok;
}
static void sleep_ms(int ms) { usleep((useconds_t)ms * 1000u); }

static int http_get(const char *host, int port, const char *path, int *status_out, std::string *body_out) {
  int fd = socket(AF_INET, SOCK_STREAM, 0); if (fd < 0) return -1;
  struct timeval tv; tv.tv_sec = 2; tv.tv_usec = 0; setsockopt(fd, SOL_SOCKET, SO_RCVTIMEO, &tv, sizeof tv); setsockopt(fd, SOL_SOCKET, SO_SNDTIMEO, &tv, sizeof tv);
  struct sockaddr_in a; memset(&a, 0, sizeof a); a.sin_family = AF_INET; a.sin_port = htons((uint16_t)port); inet_pton(AF_INET, host, &a.sin_addr);
  if (connect(fd, (struct sockaddr *)&a, sizeof a) != 0) { close(fd); return -1; }
  char req[512]; int n = snprintf(req, sizeof req, "GET %s HTTP/1.1\r\nHost: %s:%d\r\nConnection: close\r\n\r\n", path, host, port);
  if (send(fd, req, (size_t)n, 0) != n) { close(fd); return -1; }
  std::string resp; char buf[4096];
  for (;;) { ssize_t r = recv(fd, buf, sizeof buf, 0); if (r <= 0) break; resp.append(buf, (size_t)r); if (resp.size() > (1u << 20)) break; }
  close(fd);
  size_t hdr = resp.find("\r\n\r\n");
  int status = 0;
  if (resp.size() >= 12) status = atoi(resp.c_str() + 9);
  *status_out = status;
  *body_out = hdr == std::string::npos ? resp : resp.substr(hdr + 4);
  return 0;
}

static ChanReg *find_reg(const std::string &name) {
  for (auto &r : g_regs) if (r.name == name) return &r;
  return nullptr;
}
static void replay_tsv(const char *path) {
  FILE *f = fopen(path, "r");
  if (!f) { printf("REPLAY error=open"); putchar(10); return; }
  char line[4096]; int frames = 0, called = 0, skipped = 0;
  while (fgets(line, sizeof line, f)) {
    if (strncmp(line, "FRAME", 5) == 0) { if (frames > 0) usleep(16000); frames++; continue; }
    char name[256]; double a[8] = {0};
    int n = sscanf(line, "%255s %lf %lf %lf %lf %lf %lf %lf %lf", name, &a[0], &a[1], &a[2], &a[3], &a[4], &a[5], &a[6], &a[7]);
    if (n < 2) continue;
    ChanReg *r = find_reg(name);
    if (!r || !r->cb) { skipped++; continue; }
    scs_value_t v = {}; v.type = r->type;
    switch (r->type) {
      case SCS_VALUE_TYPE_bool: v.value_bool.value = (scs_u8_t)(a[0] != 0); break;
      case SCS_VALUE_TYPE_s32: v.value_s32.value = (scs_s32_t)a[0]; break;
      case SCS_VALUE_TYPE_u32: v.value_u32.value = (scs_u32_t)a[0]; break;
      case SCS_VALUE_TYPE_u64: v.value_u64.value = (scs_u64_t)a[0]; break;
      case SCS_VALUE_TYPE_s64: v.value_s64.value = (scs_s64_t)a[0]; break;
      case SCS_VALUE_TYPE_float: v.value_float.value = (scs_float_t)a[0]; break;
      case SCS_VALUE_TYPE_double: v.value_double.value = a[0]; break;
      case SCS_VALUE_TYPE_fvector: v.value_fvector.x=(scs_float_t)a[0]; v.value_fvector.y=(scs_float_t)a[1]; v.value_fvector.z=(scs_float_t)a[2]; break;
      case SCS_VALUE_TYPE_dvector: v.value_dvector.x=a[0]; v.value_dvector.y=a[1]; v.value_dvector.z=a[2]; break;
      case SCS_VALUE_TYPE_euler: v.value_euler.heading=(scs_float_t)a[0]; v.value_euler.pitch=(scs_float_t)a[1]; v.value_euler.roll=(scs_float_t)a[2]; break;
      case SCS_VALUE_TYPE_fplacement:
        v.value_fplacement.position.x=(scs_float_t)a[0]; v.value_fplacement.position.y=(scs_float_t)a[1]; v.value_fplacement.position.z=(scs_float_t)a[2];
        v.value_fplacement.orientation.heading=(scs_float_t)a[3]; v.value_fplacement.orientation.pitch=(scs_float_t)a[4]; v.value_fplacement.orientation.roll=(scs_float_t)a[5]; break;
      case SCS_VALUE_TYPE_dplacement:
        v.value_dplacement.position.x=a[0]; v.value_dplacement.position.y=a[1]; v.value_dplacement.position.z=a[2];
        v.value_dplacement.orientation.heading=(scs_float_t)a[3]; v.value_dplacement.orientation.pitch=(scs_float_t)a[4]; v.value_dplacement.orientation.roll=(scs_float_t)a[5]; break;
      default: skipped++; continue;
    }
    r->cb(r->name.c_str(), 0, &v, r->ctx); called++;
  }
  fclose(f);
  printf("REPLAY frames=%d called=%d skipped=%d", frames, called, skipped); putchar(10);
}

int main(int argc, char **argv) {
  const char *lib = nullptr; const char *trace = nullptr; int port = 25555; int run_ms = 0; int wait_ms = 1500; bool probe_http = true;
  for (int i = 1; i < argc; i++) {
    if (!strcmp(argv[i], "--lib") && i + 1 < argc) lib = argv[++i];
    else if (!strcmp(argv[i], "--http-port") && i + 1 < argc) port = atoi(argv[++i]);
    else if (!strcmp(argv[i], "--run-ms") && i + 1 < argc) run_ms = atoi(argv[++i]);
    else if (!strcmp(argv[i], "--wait-ms") && i + 1 < argc) wait_ms = atoi(argv[++i]);
    else if (!strcmp(argv[i], "--no-http")) probe_http = false;
    else if (!strcmp(argv[i], "--trace-tsv") && i + 1 < argc) trace = argv[++i];
  }
  if (!lib) { fprintf(stderr, "usage: realplugin_host --lib <dylib> [--http-port N] [--run-ms N] [--no-http]"); putchar(10); return 2; }
  void *h = dlopen(lib, RTLD_NOW | RTLD_LOCAL);
  if (!h) { fprintf(stderr, "dlopen failed: %s", dlerror()); putchar(10); return 1; }
  typedef scs_result_t (*init_t)(const scs_u32_t, const scs_telemetry_init_params_t *const);
  typedef scs_result_t (*input_init_t)(const scs_u32_t, const scs_input_init_params_t *const);
  typedef void (*shutdown_t)();
  init_t t_init = (init_t)dlsym(h, "scs_telemetry_init");
  shutdown_t t_shutdown = (shutdown_t)dlsym(h, "scs_telemetry_shutdown");
  input_init_t i_init = (input_init_t)dlsym(h, "scs_input_init");
  shutdown_t i_shutdown = (shutdown_t)dlsym(h, "scs_input_shutdown");
  printf("SYMBOLS telemetry_init=%d telemetry_shutdown=%d input_init=%d input_shutdown=%d", t_init != nullptr, t_shutdown != nullptr, i_init != nullptr, i_shutdown != nullptr); putchar(10);
  if (!t_init) { dlclose(h); return 1; }
  scs_sdk_init_params_v100_t common = {};
  common.game_name = "American Truck Simulator";
  common.game_id = "ats";
  common.game_version = SCS_MAKE_VERSION(1, 60);
  common.log = log_cb;
  scs_telemetry_init_params_v100_t tp = {};
  tp.common = common; tp.register_for_event = register_event; tp.unregister_from_event = unregister_event;
  tp.register_for_channel = register_channel; tp.unregister_from_channel = unregister_channel;
  scs_result_t r = t_init(SCS_TELEMETRY_VERSION_1_01, (const scs_telemetry_init_params_t *)&tp);
  if (r == SCS_RESULT_unsupported) { r = t_init(SCS_TELEMETRY_VERSION_1_00, (const scs_telemetry_init_params_t *)&tp); }
  printf("INIT telemetry=%d channels=%d events=%d", r, g_channels, g_events); putchar(10); fflush(stdout);
  scs_result_t ri = SCS_RESULT_unsupported;
  if (i_init) {
    scs_input_init_params_v100_t ip = {}; ip.common = common; ip.register_device = register_device;
    ri = i_init(SCS_INPUT_VERSION_1_00, (const scs_input_init_params_t *)&ip);
    if (ri == SCS_RESULT_unsupported) { ri = i_init(SCS_INPUT_VERSION_1_00, (const scs_input_init_params_t *)&ip); }
    printf("INPUT result=%d devices=%d inputs=%u name=%s", ri, g_devices, g_device_inputs, g_device_name.c_str()); putchar(10); fflush(stdout);
  }
  if (trace) replay_tsv(trace);
  if (probe_http) {
    int status = 0; std::string body; int ok = -1;
    for (int i = 0; i < wait_ms / 100; i++) { ok = http_get("127.0.0.1", port, "/state", &status, &body); if (ok == 0 && status == 200) break; sleep_ms(100); }
    printf("HTTP result=%d status=%d bytes=%zu", ok, status, body.size()); putchar(10);
    if (!body.empty()) { printf("STATE %s", body.c_str()); putchar(10); }
    fflush(stdout);
  }
  if (run_ms > 0) { sleep_ms(run_ms); }
  if (t_shutdown) t_shutdown();
  if (ri == SCS_RESULT_ok && i_shutdown) i_shutdown();
  printf("SHUTDOWN done"); putchar(10);
  dlclose(h);
  return 0;
}
