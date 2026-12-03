#include <dlfcn.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include "scssdk.h"
#include "scssdk_telemetry.h"
#include "scssdk_input.h"
static void log_cb(const scs_log_type_t t, const scs_string_t m) { (void)t; (void)m; }
int main(int argc, char **argv) {
  if (argc < 2) { fprintf(stderr, "usage: host_rounds <shim> [--rounds N]"); putchar(10); return 2; }
  const char *lib = argv[1]; int rounds = 200;
  for (int i = 2; i < argc; i++) if (!strcmp(argv[i], "--rounds") && i + 1 < argc) rounds = atoi(argv[++i]);
  int ok = 0;
  for (int r = 0; r < rounds; r++) {
    void *h = dlopen(lib, RTLD_NOW | RTLD_LOCAL); if (!h) break;
    typedef scs_result_t (*ti_t)(const scs_u32_t, const scs_telemetry_init_params_t *const);
    typedef scs_result_t (*ii_t)(const scs_u32_t, const scs_input_init_params_t *const);
    typedef void (*tv_t)();
    ti_t ti = (ti_t)dlsym(h, "scs_telemetry_init"); tv_t ts = (tv_t)dlsym(h, "scs_telemetry_shutdown");
    ii_t ii = (ii_t)dlsym(h, "scs_input_init"); tv_t is = (tv_t)dlsym(h, "scs_input_shutdown");
    if (!ti || !ts || !ii || !is) { dlclose(h); break; }
    scs_sdk_init_params_v100_t common; memset(&common, 0, sizeof common);
    common.game_name = "ATS"; common.game_id = "ats"; common.game_version = 0x00010008u; common.log = log_cb;
    scs_telemetry_init_params_v100_t tp; memset(&tp, 0, sizeof tp); tp.common = common;
    scs_input_init_params_v100_t ip; memset(&ip, 0, sizeof ip); ip.common = common;
    int a = ti(SCS_TELEMETRY_VERSION_1_01, &tp); int b = ii(SCS_INPUT_VERSION_1_00, &ip);
    if (a == 0) ts(); if (b == 0) is();
    if (dlclose(h) != 0) break;
    ok++;
  }
  printf("ROUNDS_RESULT: %d/%d ok", ok, rounds); putchar(10);
  return ok == rounds ? 0 : 1;
}
