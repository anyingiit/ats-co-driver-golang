/* Test-side encoding of SCS configuration/gameplay events used by the B2 shim.
 * The fake SDK host passes test config structs; production SDK mapping is P5 work. */
#include "scssdk_abi.h"
#include <string>
#include <time.h>
static void jq(std::string &o, const char *s) {
  o += (char)34; for (const unsigned char *p=(const unsigned char*)s;*p;p++){ if(*p==34||*p==92){o+=(char)92;o+=(char)*p;} else if(*p<0x20){char b[8];snprintf(b,sizeof b,"u%04x",*p);o+=(char)92;o+='u';o+=b;} else o+=(char)*p; } o+=(char)34;
}
std::string encode_config(const scs_telemetry_configuration_t *cfgs) {
  std::string o = R"({"kind":"config","items":[)";
  bool first = true;
  for (const scs_telemetry_configuration_t *c = cfgs; c && c->id; c++) {
    if (!first) o += ','; first = false;
    o += R"({"id":)"; jq(o, c->id); o += R"(,"attrs":{)";
    bool af = true;
    for (uint32_t i = 0; i < c->attribute_count; i++) {
      const scs_named_value_t *a = &c->attributes[i];
      if (!af) o += ','; af = false; jq(o, a->name); o += ':';
      switch (a->value_type) {
        case 1: o += a->value_bool ? "true" : "false"; break;
        case 2: { char b[32]; snprintf(b,sizeof b,"%d",a->value_s32); o += b; break; }
        case 3: { char b[32]; snprintf(b,sizeof b,"%u",a->value_u32); o += b; break; }
        case 4: { char b[32]; snprintf(b,sizeof b,"%llu",(unsigned long long)a->value_u64); o += b; break; }
        case 5: { char b[32]; snprintf(b,sizeof b,"%.4g",(double)a->value_float); o += b; break; }
        case 6: { char b[32]; snprintf(b,sizeof b,"%.6f",a->value_double); o += b; break; }
        case 12: jq(o, a->value_string); break;
        default: o += "null";
      }
    }
    o += "}}";
  }
  o += "]}";
  return o;
}
std::string encode_gameplay(const char *name) {
  struct timespec t; clock_gettime(CLOCK_REALTIME, &t);
  unsigned long long ms = (unsigned long long)t.tv_sec*1000ull + (unsigned long long)t.tv_nsec/1000000ull;
  std::string o = R"({"kind":"event","name":)"; jq(o, name ? name : "gameplay"); char b[64]; snprintf(b,sizeof b,","time":%llu}",ms); o += b; return o;
}
