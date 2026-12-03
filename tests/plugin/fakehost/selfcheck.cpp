#include "scssdk_abi.h"
#include <dlfcn.h>
#include <stdio.h>
static int fails = 0;
static void ok(const char *n, int c) { printf(R"({"assert":"%s","ok":%s})", n, c ? "true" : "false"); putchar(10); if (!c) fails++; }
int main(int argc, char **argv) {
  if (argc < 2) return 2;
  void *h = dlopen(argv[1], RTLD_NOW | RTLD_LOCAL); ok("dlopen", h != NULL); if (!h) return 1;
  typedef scs_result_t (*init_t)(uint32_t, const scs_telemetry_init_params_v100_t *);
  typedef scs_result_t (*iinit_t)(uint32_t, const scs_input_init_params_v100_t *);
  typedef void (*void_t)(void);
  init_t ti = (init_t)dlsym(h, "scs_telemetry_init"); void_t ts = (void_t)dlsym(h, "scs_telemetry_shutdown");
  iinit_t ii = (iinit_t)dlsym(h, "scs_input_init"); void_t is = (void_t)dlsym(h, "scs_input_shutdown");
  ok("export_telemetry_init", ti != NULL); ok("export_telemetry_shutdown", ts != NULL);
  ok("export_input_init", ii != NULL); ok("export_input_shutdown", is != NULL);
  scs_sdk_init_params_v100_t sdk = {"ATS", "ats", 0x00010008u, 0, NULL};
  scs_telemetry_init_params_v100_t tel = {sdk, NULL, NULL, NULL, NULL};
  ok("telemetry_init_1_01", ti && ti(0x00010001u, &tel) == 0);
  scs_input_init_params_v100_t inp = {sdk, NULL};
  ok("input_init_1_00", ii && ii(0x00010000u, &inp) == 0);
  int r = 0; if (ts) { ts(); r++; } if (is) { is(); r++; }
  ok("shutdown_calls", r == 2); ok("dlclose", dlclose(h) == 0);
  printf(R"(SELFCHECK_RESULT: %s (failures=%d))", fails == 0 ? "PASS" : "FAIL", fails); putchar(10);
  return fails == 0 ? 0 : 1;
}
