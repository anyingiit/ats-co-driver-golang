/* P4-W7b driver: 43 channel callbacks, config/gameplay injection, input press echo,
 * log capture. Used by integration tests to exercise shim -> sidecar. */
#include "scssdk_abi.h"
#include <dlfcn.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <unistd.h>

typedef struct { const char *name; int kind; } Chan;
static const Chan CH[43] = {
 {"truck.speed",0},{"truck.engine.rpm",0},{"truck.displayed.gear",2},{"truck.engine.enabled",1},{"truck.electric.enabled",1},
 {"truck.light.beam.low",1},{"truck.light.beam.high",1},{"truck.light.beacon",1},{"truck.hazard.warning",1},{"truck.lblinker",1},
 {"truck.rblinker",1},{"truck.brake.parking",1},{"truck.cruise_control",1},{"truck.wipers",1},{"truck.fuel.warning",1},
 {"truck.fuel.amount",0},{"truck.fuel.range",0},{"truck.navigation.distance",0},{"truck.navigation.time",0},{"truck.navigation.speed.limit",0},
 {"truck.world.placement",6},{"truck.odometer",0},{"rest.stop",0},{"game.time",0},{"game.paused",1},
 {"job.cargo.damage",0},{"job.income",0},{"truck.wear.engine",0},{"truck.wear.transmission",0},{"truck.wear.cabin",0},
 {"truck.wear.chassis",0},{"truck.wear.wheels",0},{"truck.engine.gear",2},{"truck.brake.air.pressure",0},{"truck.adblue",0},
 {"trailer.connected",1},{"trailer.cargo.damage",0},{"job.delivery.time",0},{"job.remaining.time",0},{"route.distance",0},
 {"route.time",0},{"local.scale",0},{"truck.electric.aux",1}
};
static const char *MIX[53] = {
 "engine","engineelect","light","hblight","lblinker","rblinker","flasher4way","wipers","parkingbrake","cruiectrl",
 "cruiectrlinc","cruiectrldec","horn","beacon","cabinlight","parking_cams","cam1","cam2","camcycle","radiotoggle",
 "radioprev","radionext","radiodown","radioup","lwinopen","rwinopen","showmirrors","screenshot","mix28","mix29",
 "mix30","mix31","mix32","mix33","mix34","mix35","mix36","mix37","mix38","mix39","mix40","mix41","mix42","mix43",
 "mix44","mix45","mix46","mix47","mix48","mix49","mix50","mix51","mix52"
};
static scs_channel_callback_t g_cb[43]; static scs_context_t g_ctx[43];
static scs_input_event_callback_t g_in_ev = NULL; static void *g_in_ctx = NULL;
static uint32_t g_dev_count = 0; static char g_dev_name[128] = {0}; static char g_mix[64][64];
static void log_cb(int32_t level, const char *msg) { (void)level; printf("LOG %s", msg); putchar(10); fflush(stdout); }
static scs_result_t reg_ch(const char *n, uint32_t i, uint32_t t, uint32_t f, scs_channel_callback_t cb, scs_context_t ctx) {
  (void)n;(void)i;(void)t;(void)f; int idx = (int)(intptr_t)ctx; if (idx>=0 && idx<43) { g_cb[idx]=cb; g_ctx[idx]=ctx; } return 0;
}
static scs_result_t reg_ev(uint32_t e, scs_event_callback_t cb, scs_context_t ctx) { (void)e;(void)cb;(void)ctx; return 0; }
static scs_result_t reg_dev(const scs_input_device_t *d) {
  g_dev_count = d->input_count; g_in_ctx = d->callback_context;
  if (d->name) strncpy(g_dev_name, d->name, 127);
  for (uint32_t i = 0; i < d->input_count && i < 64; i++) strncpy(g_mix[i], d->inputs[i].name, 63);
  g_in_ev = (scs_input_event_callback_t)d->input_event_callback;
  return 0;
}
static void sleep_ms(int ms) { usleep((useconds_t)ms*1000u); }

static void emit_values(void) {
  double d = 0; uint32_t u = 0; int32_t s = 0; uint64_t q = 0; float fv[3] = {1.5f,2.5f,3.25f}; float pl[6] = {1000.500f,20.250f,-300.750f,0.25000f,0.01000f,-0.02000f};
  for (int i = 0; i < 43; i++) {
    if (!g_cb[i]) continue;
    switch (CH[i].kind) {
      case 0: d = (i == 0) ? 22.5 : (i == 1) ? 1450.5 : (i == 19) ? 29.06 : (i == 25) ? 0.05 : (i == 21) ? 1234.5 : 1.5 + (double)i; g_cb[i](CH[i].name, 0, &d, g_ctx[i]); break;
      case 1: u = (i % 2 == 0) ? 1u : 0u; g_cb[i](CH[i].name, 0, &u, g_ctx[i]); break;
      case 2: s = (i % 2 == 0) ? 7 : -2; g_cb[i](CH[i].name, 0, &s, g_ctx[i]); break;
      case 3: u = 987654u; g_cb[i](CH[i].name, 0, &u, g_ctx[i]); break;
      case 4: q = 1234567890123ull; g_cb[i](CH[i].name, 0, &q, g_ctx[i]); break;
      case 5: g_cb[i](CH[i].name, 0, fv, g_ctx[i]); break;
      case 6: g_cb[i](CH[i].name, 0, pl, g_ctx[i]); break;
      default: break;
    }
  }
}
int main(int argc, char **argv) {
  if (argc < 2) { fprintf(stderr, "usage: host_run <shim> [--run S]"); putchar(10); return 2; }
  const char *lib = argv[1]; int secs = 5;
  for (int i = 2; i < argc; i++) if (!strcmp(argv[i], "--run") && i + 1 < argc) secs = atoi(argv[++i]);
  void *h = dlopen(lib, RTLD_NOW | RTLD_LOCAL); if (!h) { fprintf(stderr, "dlopen failed"); putchar(10); return 1; }
  typedef scs_result_t (*ti_t)(uint32_t, const scs_telemetry_init_params_v100_t*);
  typedef scs_result_t (*ii_t)(uint32_t, const scs_input_init_params_v100_t*);
  typedef void (*tv_t)(void);
  typedef void (*ev_t)(uint32_t, const void*);
  ti_t ti = (ti_t)dlsym(h, "scs_telemetry_init"); tv_t ts = (tv_t)dlsym(h, "scs_telemetry_shutdown");
  ii_t ii = (ii_t)dlsym(h, "scs_input_init"); tv_t is = (tv_t)dlsym(h, "scs_input_shutdown");
  ev_t ev = (ev_t)dlsym(h, "b2_test_event");
  scs_sdk_init_params_v100_t sdk = {"American Truck Simulator", "ats", 0x00010008u, 0, log_cb};
  scs_telemetry_init_params_v100_t tel; memset(&tel, 0, sizeof tel);
  tel.common = sdk; tel.register_for_channel = reg_ch; tel.register_for_event = reg_ev;
  int r1 = ti(0x00010001u, &tel);
  scs_input_init_params_v100_t inp; memset(&inp, 0, sizeof inp); inp.common = sdk; inp.register_device = reg_dev;
  int r2 = ii(0x00010000u, &inp);
  printf("INIT telemetry=%d input=%d", r1, r2); putchar(10); fflush(stdout);
  if (g_dev_count > 0) {
    printf("DEVICE count=%u name=%s", g_dev_count, g_dev_name); putchar(10);
    for (uint32_t i = 0; i < g_dev_count && i < 64; i++) printf("MIX %u %s", i, g_mix[i]);
    putchar(10); fflush(stdout);
  }
  if (ev) {
    scs_named_value_t attrs[4]; memset(attrs, 0, sizeof attrs);
    attrs[0].name = "brand"; attrs[0].value_type = 12; strncpy(attrs[0].value_string, "Kenworth", 63);
    attrs[1].name = "name"; attrs[1].value_type = 12; strncpy(attrs[1].value_string, "W900", 63);
    attrs[2].name = "fuel.capacity"; attrs[2].value_type = 5; attrs[2].value_float = 800.0f;
    attrs[3].name = "gears.forward"; attrs[3].value_type = 3; attrs[3].value_u32 = 18;
    scs_telemetry_configuration_t cfgs[2]; memset(cfgs, 0, sizeof cfgs);
    cfgs[0].id = "truck"; cfgs[0].attributes = attrs; cfgs[0].attribute_count = 4;
    cfgs[1].id = NULL;
    ev(0, cfgs);
    ev(20, "job.delivered");
    ev(21, "player.fined");
  }
  int frames = 0; int press_seen_prev = 0;
  for (int t = 0; t < secs * 60; t++) {
    if (t == 5 && ev) { /* REINJECT after IPC connect */ 
      scs_named_value_t a2[1]; memset(a2, 0, sizeof a2); a2[0].name = "brand"; a2[0].value_type = 12; strncpy(a2[0].value_string, "Kenworth", 63);
      scs_telemetry_configuration_t c2[2]; memset(c2, 0, sizeof c2); c2[0].id = "truck"; c2[0].attributes = a2; c2[0].attribute_count = 1; c2[1].id = NULL;
      ev(0, c2); ev(20, "job.delivered"); ev(21, "player.fined");
    }
    emit_values();
    if (g_in_ev) {
      scs_input_event_t e; memset(&e, 0, sizeof e);
      if (g_in_ev(&e, 1, g_in_ctx) == 0) { printf("PRESS %d %.0f", (int)e.input_index, (double)e.value_float); putchar(10); fflush(stdout); press_seen_prev++; }
    }
    frames++;
    sleep_ms(16);
  }
  printf("FRAMES %d", frames); putchar(10);
  typedef const char *(*stats_t)(void); stats_t st = (stats_t)dlsym(h, "b2_shim_stats");
  if (st) { printf("SHIMSTATS %s", st()); putchar(10); }
  if (r1 == 0 && ts) ts(); if (r2 == 0 && is) is();
  dlclose(h);
  fflush(stdout);
  return 0;
}
