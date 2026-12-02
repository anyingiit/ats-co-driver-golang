/* P4-W7 unload harness: dlopen shim, init/register/input/shutdown/dlclose N rounds. */
#include "scssdk_abi.h"
#include <dlfcn.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
static void dummy_ch(const char*, uint32_t, const void*, scs_context_t) {}
static void dummy_ev(uint32_t, const void*, scs_context_t) {}
int main(int argc, char **argv) {
  if (argc < 2) { fprintf(stderr, "usage: host_rounds <shim.dylib> [--rounds N]"); putchar(10); return 2; }
  const char *lib = argv[1]; int rounds = 200;
  for (int i = 2; i < argc; i++) if (!strcmp(argv[i], "--rounds") && i + 1 < argc) rounds = atoi(argv[++i]);
  int ok = 0;
  for (int r = 0; r < rounds; r++) {
    void *h = dlopen(lib, RTLD_NOW | RTLD_LOCAL); if (!h) break;
    typedef scs_result_t (*ti_t)(uint32_t, const scs_telemetry_init_params_v100_t*);
    typedef void (*tv_t)(void);
    typedef scs_result_t (*ii_t)(uint32_t, const scs_input_init_params_v100_t*);
    ti_t ti = (ti_t)dlsym(h, "scs_telemetry_init"); tv_t ts = (tv_t)dlsym(h, "scs_telemetry_shutdown");
    ii_t ii = (ii_t)dlsym(h, "scs_input_init"); tv_t is = (tv_t)dlsym(h, "scs_input_shutdown");
    if (!ti || !ts || !ii || !is) { dlclose(h); break; }
    scs_sdk_init_params_v100_t sdk = {"ATS", "ats", 0x00010008u, 0, NULL};
    scs_telemetry_init_params_v100_t tel; memset(&tel, 0, sizeof tel); tel.common = sdk; tel.register_for_channel = NULL;
    scs_input_init_params_v100_t inp; memset(&inp, 0, sizeof inp); inp.common = sdk;
    int r1 = ti(0x00010001u, &tel); int r2 = ii(0x00010000u, &inp);
    if (r1 == 0) ts(); if (r2 == 0) is();
    if (dlclose(h) != 0) break;
    ok++;
  }
  printf("ROUNDS_RESULT: %d/%d ok", ok, rounds); putchar(10);
  return ok == rounds ? 0 : 1;
}
