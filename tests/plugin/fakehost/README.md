# Fake SCS SDK host (test assets)

- `scssdk_abi.h`: hand-written x86_64 C ABI mirror used by the selfcheck/store stubs (single copy;
  the product shim compiles against the official headers in `assets/plugin-sdk/include`).
- `stub_shim.cpp` / `selfcheck.cpp`: G1 selfcheck proof (4 exports + init/shutdown).
- `fakehost.cpp`: control skeleton.
- `host_rounds.cpp`: dlopen/init/shutdown cycle counter (load/unload stability and speed).
- `host_run.cpp`: SDK host driver used by the integration suite. `--run N` runs for N seconds;
  `--frames N` runs N SDK frames (fast path for tests that only need one telemetry frame).
- `build.sh`: builds the above with clang++ (macOS arch x86_64 / Linux PIC).

The P1 oracle harness (`src/plugin/test/harness.cpp` in the main repo) is intentionally **not**
copied here: the B2 shim speaks the official SDK ABI and the equivalent contract checks live in Go
(`tests/plugin/integration`, `tests/plugin/p7`) against the real registration tables.
