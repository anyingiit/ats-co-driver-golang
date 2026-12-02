# Fake SCS SDK host (P3-WP7 skeleton)

- scssdk_abi.h: hand-written x86_64 C ABI mirror (test asset; no C++ SDK headers in cgo/C).
- stub_shim.cpp/selfcheck.cpp: G1 selfcheck proof (4 exports + init/shutdown).
- fakehost.cpp: control skeleton; parity/unload/soak/fault are P4 work.
- harness_oracle.cpp: copied P1 src/plugin/test/harness.cpp (ADR-021 D1 oracle; 164 assertions);
  test asset only, not product. B2 extension (sidecar env/JSONL/unload) is P4 work.
