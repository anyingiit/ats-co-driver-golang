#include "scssdk_abi.h"
#define EXPORT extern "C" __attribute__((visibility("default")))
EXPORT scs_result_t scs_telemetry_init(uint32_t v, const scs_telemetry_init_params_v100_t *p) { (void)p; return (v == 0x00010000u || v == 0x00010001u) ? 0 : -1; }
EXPORT void scs_telemetry_shutdown(void) {}
EXPORT scs_result_t scs_input_init(uint32_t v, const scs_input_init_params_v100_t *p) { (void)p; return v == 0x00010000u ? 0 : -1; }
EXPORT void scs_input_shutdown(void) {}
