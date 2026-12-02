#ifndef PLUGIN_SHIM_SCSSDK_ABI_H
#define PLUGIN_SHIM_SCSSDK_ABI_H
#include <stdint.h>
#ifdef __cplusplus
extern "C" {
#endif
typedef int32_t scs_result_t; typedef void *scs_context_t;
typedef void (*scs_log_t)(int32_t, const char *);
typedef struct { const char *game_name; const char *game_id; uint32_t game_version; uint32_t _padding; scs_log_t log; } scs_sdk_init_params_v100_t;
typedef void (*scs_event_callback_t)(uint32_t, const void *, scs_context_t);
typedef void (*scs_channel_callback_t)(const char *, uint32_t, const void *, scs_context_t);
typedef scs_result_t (*scs_register_for_event_t)(uint32_t, scs_event_callback_t, scs_context_t);
typedef scs_result_t (*scs_register_for_channel_t)(const char *, uint32_t, uint32_t, uint32_t, scs_channel_callback_t, scs_context_t);
typedef struct { scs_sdk_init_params_v100_t common; scs_register_for_event_t register_for_event; void *unregister_from_event; scs_register_for_channel_t register_for_channel; void *unregister_from_channel; } scs_telemetry_init_params_v100_t;
typedef struct { const char *name; const char *display_name; uint32_t value_type; uint32_t _padding; } scs_input_device_input_t;
typedef struct { const char *name; const char *display_name; uint32_t type; uint32_t input_count; const scs_input_device_input_t *inputs; scs_context_t callback_context; void *input_active_callback; void *input_event_callback; } scs_input_device_t;
typedef scs_result_t (*scs_register_device_t)(const scs_input_device_t *);
typedef struct { scs_sdk_init_params_v100_t common; scs_register_device_t register_device; } scs_input_init_params_v100_t;

typedef struct { uint32_t value_type; uint32_t _padding; union { uint32_t value_bool; float value_float; double value_double; int32_t value_s32; uint32_t value_u32; uint64_t value_u64; float value_fvector[3]; char value_string[64]; }; const char *name; } scs_named_value_t;
typedef struct { const char *id; const scs_named_value_t *attributes; uint32_t attribute_count; } scs_telemetry_configuration_t;
typedef struct { uint32_t input_index; union { uint32_t value_bool; float value_float; float _sizing[6]; }; } scs_input_event_t;
typedef scs_result_t (*scs_input_event_callback_t)(scs_input_event_t *const, const uint32_t, const scs_context_t);
#ifdef __cplusplus
}
#endif
#endif
