# Fake SCS SDK host (test assets)

- `scssdk_abi.h`: hand-written x86_64 C ABI mirror used by the selfcheck/store stubs (single copy;
  the product shim compiles against the official headers in `assets/plugin-sdk/include`).
- `stub_shim.cpp` / `selfcheck.cpp`: G1 selfcheck proof (4 exports + init/shutdown).
- `fakehost.cpp`: control skeleton.
- `host_rounds.cpp`: dlopen/init/shutdown cycle counter (load/unload stability and speed).
- `host_run.cpp`: SDK host driver used by the integration suite. `--run N` runs for N seconds;
  `--frames N` runs N SDK frames (fast path for tests that only need one telemetry frame).
- `host_cov.cpp`: fault-injection / coverage host. Unlike `host_run`, it `#include`s
  `plugin-shim/shim.cpp` into its own translation unit (built with `-DSHIM_TEST_FAULTS`) and calls
  the shim's static helpers directly, which is what makes the defensive branches deterministic:
  short/failed writes, `EAGAIN`/`EINTR` and closed or half-read peers, malformed/oversized IPC
  frames, refused and unparseable endpoints, descriptor exhaustion, double init/shutdown, missing or
  failing SDK registrations, both `#if` arms of the JSON escaping, and every `scs_value_t` type it
  formatters. It runs 230 assertions across 10 phases and exits non-zero on any failure:
  `tests/plugin/fakehost/out/host_cov` (add `--fast` to skip the sender/reader thread phases).
  `plugin-shim/coverage.sh` runs this binary instrumented, so the coverage gate measures the same
  assertions that a normal build runs.
- `build.sh`: builds the above with clang++ (macOS arch x86_64 / Linux PIC).

The P1 oracle harness (`src/plugin/test/harness.cpp` in the main repo) is intentionally **not**
copied here: the B2 shim speaks the official SDK ABI and the equivalent contract checks live in Go
(`tests/plugin/integration`, `tests/plugin/p7`) against the real registration tables.
