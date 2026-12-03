/* P7-E2: fake SDK host driving the B2 shim via the official SCS SDK ABI.
 * Channel callbacks receive scs_value_t; events use official event_info structs. */
#include <dlfcn.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <unistd.h>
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

struct ChanReg { std::string name; scs_value_type_t type; scs_telemetry_channel_callback_t cb; scs_context_t ctx; };
struct EvReg { scs_telemetry_event_callback_t cb; scs_context_t ctx; bool set; };
static std::vector<ChanReg> g_ch;
static EvReg g_ev[8];
static unsigned g_dev_inputs = 0;
static scs_input_event_callback_t g_input_cb = nullptr;
static scs_context_t g_input_ctx = nullptr;
static uint32_t g_input_types[SHIM_INPUT_COUNT];

static void log_cb(const scs_log_type_t type, const scs_string_t msg) { (void)type; printf("LOG %s", msg ? msg : ""); putchar(10); fflush(stdout); }
static scs_result_t reg_ch(const scs_string_t name, const scs_u32_t index, const scs_value_type_t type, const scs_u32_t flags, const scs_telemetry_channel_callback_t cb, const scs_context_t ctx) {
  (void)index; (void)flags; g_ch.push_back(ChanReg{name ? name : "", type, cb, ctx}); return SCS_RESULT_ok;
}
static scs_result_t unreg_ch(const scs_string_t name, const scs_u32_t index, const scs_value_type_t type) { (void)name; (void)index; (void)type; return SCS_RESULT_ok; }
static scs_result_t reg_ev(const scs_event_t event, const scs_telemetry_event_callback_t cb, const scs_context_t ctx) {
  if (event < 8) { g_ev[event].cb = cb; g_ev[event].ctx = ctx; g_ev[event].set = true; } return SCS_RESULT_ok;
}
static scs_result_t unreg_ev(const scs_event_t event) { (void)event; return SCS_RESULT_ok; }
static scs_result_t reg_dev(const scs_input_device_t *const dev) {
  g_dev_inputs = dev->input_count; g_input_cb = dev->input_event_callback; g_input_ctx = dev->callback_context;
  for (scs_u32_t i = 0; i < dev->input_count && i < SHIM_INPUT_COUNT; i++) g_input_types[i] = dev->inputs[i].value_type;
  printf("DEVICE count=%u name=%s", (unsigned)dev->input_count, dev->name ? dev->name : ""); putchar(10);
  for (scs_u32_t i = 0; i < dev->input_count; i++) { printf("MIX %u %s", (unsigned)i, dev->inputs[i].name ? dev->inputs[i].name : ""); putchar(10); }
  fflush(stdout); return SCS_RESULT_ok;
}
static void sleep_ms(int ms) { usleep((useconds_t)ms * 1000u); }

static void set_float(scs_value_t &v, float f) { v.type = SCS_VALUE_TYPE_float; v.value_float.value = f; }
static void set_s32(scs_value_t &v, int x) { v.type = SCS_VALUE_TYPE_s32; v.value_s32.value = x; }
static void set_u32(scs_value_t &v, unsigned x) { v.type = SCS_VALUE_TYPE_u32; v.value_u32.value = x; }
static void set_bool(scs_value_t &v, bool b) { v.type = SCS_VALUE_TYPE_bool; v.value_bool.value = b ? 1 : 0; }
static void set_dplace(scs_value_t &v, double x, double y, double z, float h, float p, float r) {
  v.type = SCS_VALUE_TYPE_dplacement;
  v.value_dplacement.position.x = x; v.value_dplacement.position.y = y; v.value_dplacement.position.z = z;
  v.value_dplacement.orientation.heading = h; v.value_dplacement.orientation.pitch = p; v.value_dplacement.orientation.roll = r;
}

static void emit_values(void) {
  for (size_t i = 0; i < g_ch.size(); i++) {
    ChanReg &r = g_ch[i]; scs_value_t v = {};
    if (r.name == "truck.world.placement") set_dplace(v, 1000.500, 20.250, -300.750, 0.25f, 0.01f, -0.02f);
    else if (r.type == SCS_VALUE_TYPE_bool) set_bool(v, r.name == "truck.brake.parking" || r.name == "truck.fuel.warning" || r.name == "truck.engine.enabled");
    else if (r.type == SCS_VALUE_TYPE_s32) set_s32(v, r.name == "rest.stop" ? 1200 : 7);
    else if (r.type == SCS_VALUE_TYPE_u32) set_u32(v, r.name == "game.time" ? 987654 : (unsigned)(100 + i));
    else if (r.type == SCS_VALUE_TYPE_u64) { v.type = SCS_VALUE_TYPE_u64; v.value_u64.value = 1234567890123ull; }
    else if (r.type == SCS_VALUE_TYPE_float) {
      float f = 1.5f + (float)i;
      if (r.name == "truck.speed") f = 22.5f; else if (r.name == "truck.engine.rpm") f = 1450.5f;
      else if (r.name == "truck.navigation.speed.limit") f = 29.06f; else if (r.name == "job.cargo.damage") f = 0.05f;
      else if (r.name == "truck.odometer") f = 1234.5f; set_float(v, f);
    } else if (r.type == SCS_VALUE_TYPE_double) { v.type = SCS_VALUE_TYPE_double; v.value_double.value = 3.25; }
    else { set_float(v, 0); }
    if (r.cb) r.cb(r.name.c_str(), 0, &v, r.ctx);
  }
}

static void append_attr(scs_named_value_t *a, const char *name, scs_value_t v) { a->name = name; a->index = SCS_U32_NIL; a->value = v; }
static scs_value_t str_value(const char *s) { scs_value_t v = {}; v.type = SCS_VALUE_TYPE_string; v.value_string.value = s; return v; }
static scs_value_t f_value(float f) { scs_value_t v = {}; set_float(v, f); return v; }
static scs_value_t u32_value(unsigned x) { scs_value_t v = {}; set_u32(v, x); return v; }

static void fire_events(void) {
  if (g_ev[SCS_TELEMETRY_EVENT_configuration].set) {
    scs_named_value_t attrs[5]; memset(attrs, 0, sizeof attrs);
    append_attr(&attrs[0], "brand", str_value("Kenworth"));
    append_attr(&attrs[1], "name", str_value("W900"));
    append_attr(&attrs[2], "fuel.capacity", f_value(800));
    append_attr(&attrs[3], "gears.forward", u32_value(18));
    scs_telemetry_configuration_t cfg; cfg.id = "truck"; cfg.attributes = attrs;
    g_ev[SCS_TELEMETRY_EVENT_configuration].cb(SCS_TELEMETRY_EVENT_configuration, &cfg, g_ev[SCS_TELEMETRY_EVENT_configuration].ctx);
    scs_named_value_t jattrs[2]; memset(jattrs, 0, sizeof jattrs);
    append_attr(&jattrs[0], "cargo.accessory.id", str_value("cargo_harness"));
    scs_telemetry_configuration_t jcfg; jcfg.id = "job"; jcfg.attributes = jattrs;
    g_ev[SCS_TELEMETRY_EVENT_configuration].cb(SCS_TELEMETRY_EVENT_configuration, &jcfg, g_ev[SCS_TELEMETRY_EVENT_configuration].ctx);
  }
  if (g_ev[SCS_TELEMETRY_EVENT_gameplay].set) {
    scs_telemetry_gameplay_event_t g; g.id = "job.delivered"; g.attributes = nullptr;
    g_ev[SCS_TELEMETRY_EVENT_gameplay].cb(SCS_TELEMETRY_EVENT_gameplay, &g, g_ev[SCS_TELEMETRY_EVENT_gameplay].ctx);
    scs_telemetry_gameplay_event_t g2; g2.id = "player.fined"; g2.attributes = nullptr;
    g_ev[SCS_TELEMETRY_EVENT_gameplay].cb(SCS_TELEMETRY_EVENT_gameplay, &g2, g_ev[SCS_TELEMETRY_EVENT_gameplay].ctx);
  }
}

int main(int argc, char **argv) {
  if (argc < 2) { fprintf(stderr, "usage: host_run <shim> [--run S]"); putchar(10); return 2; }
  const char *lib = argv[1]; int secs = 5; int framesArg = 0;
  for (int i = 2; i < argc; i++) {
    if (!strcmp(argv[i], "--run") && i + 1 < argc) secs = atoi(argv[++i]);
    else if (!strcmp(argv[i], "--frames") && i + 1 < argc) framesArg = atoi(argv[++i]);
  }
  void *h = dlopen(lib, RTLD_NOW | RTLD_LOCAL); if (!h) { fprintf(stderr, "dlopen failed"); putchar(10); return 1; }
  typedef scs_result_t (*ti_t)(const scs_u32_t, const scs_telemetry_init_params_t *const);
  typedef scs_result_t (*ii_t)(const scs_u32_t, const scs_input_init_params_t *const);
  typedef void (*tv_t)();
  ti_t ti = (ti_t)dlsym(h, "scs_telemetry_init"); tv_t ts = (tv_t)dlsym(h, "scs_telemetry_shutdown");
  ii_t ii = (ii_t)dlsym(h, "scs_input_init"); tv_t is = (tv_t)dlsym(h, "scs_input_shutdown");
  scs_sdk_init_params_v100_t common; memset(&common, 0, sizeof common);
  common.game_name = "American Truck Simulator"; common.game_id = "ats"; common.game_version = 0x00010008u; common.log = log_cb;
  scs_telemetry_init_params_v100_t tp; memset(&tp, 0, sizeof tp);
  tp.common = common; tp.register_for_event = reg_ev; tp.unregister_from_event = unreg_ev;
  tp.register_for_channel = reg_ch; tp.unregister_from_channel = unreg_ch;
  int r1 = ti ? ti(SCS_TELEMETRY_VERSION_1_01, &tp) : -1;
  scs_input_init_params_v100_t ip; memset(&ip, 0, sizeof ip); ip.common = common; ip.register_device = reg_dev;
  int r2 = ii ? ii(SCS_INPUT_VERSION_1_00, &ip) : -1;
  printf("INIT telemetry=%d input=%d", r1, r2); putchar(10); fflush(stdout);
  printf("INPUTDEV count=%u", g_dev_inputs); putchar(10);
  // --frames runs a fixed number of SDK frames instead of wall-clock seconds: the integration tests
  // only need the shim to publish one full telemetry frame, and sleeping 2 s per case dominated the
  // suite runtime (8 cases x 2 s).
  const int totalFrames = framesArg > 0 ? framesArg : secs * 60;
  int frames = 0;
  for (int t = 0; t < totalFrames; t++) {
    if (t == 5 || t == 10) fire_events();
    emit_values();
    if (g_input_cb) {
      scs_input_event_t e; memset(&e, 0, sizeof e);
      if (g_input_cb(&e, 0, g_input_ctx) == SCS_RESULT_ok) {
        if (e.input_index < SHIM_INPUT_COUNT && g_input_types[e.input_index] == SCS_VALUE_TYPE_float) printf("PRESS %u %.0f", (unsigned)e.input_index, (double)e.value_float.value);
        else printf("PRESS %u %u", (unsigned)e.input_index, (unsigned)e.value_bool.value);
        putchar(10); fflush(stdout);
      }
    }
    frames++; sleep_ms(16);
  }
  printf("FRAMES %d", frames); putchar(10);
  if (r1 == 0 && ts) ts(); if (r2 == 0 && is) is();
  dlclose(h); fflush(stdout); return 0;
}
