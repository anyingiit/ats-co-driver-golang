#include "scssdk_abi.h"
#include <dlfcn.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
static void jsonl(const char *id, const char *res, int ok) { printf(R"({"id":"%s","ok":%s,"result":"%s"})", id, ok ? "true" : "false", res); putchar(10); fflush(stdout); }
int main(int argc, char **argv) {
  const char *lib = NULL, *mode = "selfcheck";
  for (int i = 1; i < argc; i++) if (!strcmp(argv[i], "--lib") && i + 1 < argc) lib = argv[++i]; else if (!strcmp(argv[i], "--mode") && i + 1 < argc) mode = argv[++i];
  if (!lib) { fprintf(stderr, "usage: fakehost --lib <shim> --mode selfcheck|parity|unload|soak|fault"); putchar(10); return 2; }
  if (!strcmp(mode, "selfcheck")) {
    void *h = dlopen(lib, RTLD_NOW | RTLD_LOCAL); jsonl("dlopen", h ? "ok" : "failed", h != NULL); if (!h) return 1;
    const char *syms[4] = {"scs_telemetry_init", "scs_telemetry_shutdown", "scs_input_init", "scs_input_shutdown"};
    int ok = 1; for (int i = 0; i < 4; i++) { int p = dlsym(h, syms[i]) != NULL; jsonl(syms[i], p ? "present" : "missing", p); ok = ok && p; }
    dlclose(h); printf(R"(SELFCHECK_RESULT: %s)", ok ? "PASS" : "FAIL"); putchar(10); return ok ? 0 : 1;
  }
  if (!strcmp(mode, "parity")) { jsonl("parity", "P4 oracle extension pending", 0); printf("PARITY_RESULT: UNIMPLEMENTED"); putchar(10); return 3; }
  jsonl("mode", mode, 0); printf("MODE_RESULT: UNIMPLEMENTED"); putchar(10); return 3;
}
