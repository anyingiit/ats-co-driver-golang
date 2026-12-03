/* P4-W7 B2 shim: SCS SDK ABI boundary -> IPC v1 -> Go sidecar.
 * No Go runtime in-process; SDK callbacks only copy into fixed buffers.
 * IPC v1: magic ACD1, version 1, type u8, seq u64, ts u64, len u32, JSON. */
#include "scssdk_abi.h"
#include <arpa/inet.h>
#include <netinet/in.h>
#include <pthread.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <sys/un.h>
#include <time.h>
#include <unistd.h>
#include <atomic>
#include <string>
#include <vector>
#ifdef MSG_NOSIGNAL
#define SHIM_SEND_FLAGS MSG_NOSIGNAL
#else
#define SHIM_SEND_FLAGS 0
#endif

#define EXPORT extern "C" __attribute__((visibility("default")))
static const uint32_t MAGIC = 0x41434431u;
static const uint8_t VERSION = 1;
enum { T_TELEMETRY = 1, T_EVENT = 2, T_PRESS = 3, T_HELLO = 5 };
std::string encode_config(const scs_telemetry_configuration_t *cfgs);
std::string encode_gameplay(const char *name);
struct Chan { const char *name; int kind; }; /* 0 double, 1 bool, 2 s32, 3 u32, 4 u64, 5 fvector, 6 fplacement, 7 string */
static const Chan CH[43] = {
 {"truck.speed",0},{"truck.engine.rpm",0},{"truck.displayed.gear",2},{"truck.engine.enabled",1},{"truck.electric.enabled",1},
 {"truck.light.beam.low",1},{"truck.light.beam.high",1},{"truck.light.beacon",1},{"truck.hazard.warning",1},{"truck.lblinker",1},
 {"truck.rblinker",1},{"truck.brake.parking",1},{"truck.cruise_control",1},{"truck.wipers",1},{"truck.fuel.warning",1},
 {"truck.fuel.amount",0},{"truck.fuel.range",0},{"truck.navigation.distance",0},{"truck.navigation.time",0},{"truck.navigation.speed.limit",0},
 {"truck.world.placement",6},{"truck.odometer",0},{"rest.stop",0},{"game.time",0},{"game.paused",1},
 {"job.cargo.damage",0},{"job.income",0},{"truck.wear.engine",0},{"truck.wear.transmission",0},{"truck.wear.cabin",0},
 {"truck.wear.chassis",0},{"truck.wear.wheels",0},{"truck.engine.gear",2},{"truck.brake.air.pressure",0},{"truck.adblue",0},
 {"trailer.connected",1},{"trailer.cargo.damage",0},{"job.delivery.time",0},{"job.remaining.time",0},{"route.distance",0},
 {"route.time",0},{"local.scale",0},{"truck.electric.aux",1}
};
static const char *MIXES[53] = {
 "engine","engineelect","light","hblight","lblinker","rblinker","flasher4way","wipers","parkingbrake","cruiectrl",
 "cruiectrlinc","cruiectrldec","horn","beacon","cabinlight","parking_cams","cam1","cam2","camcycle","radiotoggle",
 "radioprev","radionext","radiodown","radioup","lwinopen","rwinopen","showmirrors","screenshot","mix28","mix29",
 "mix30","mix31","mix32","mix33","mix34","mix35","mix36","mix37","mix38","mix39","mix40","mix41","mix42","mix43",
 "mix44","mix45","mix46","mix47","mix48","mix49","mix50","mix51","mix52"
};
static scs_log_t g_log = nullptr;
static scs_channel_callback_t g_cb[43];
static scs_event_callback_t g_ev[8];
static pthread_mutex_t g_lock = PTHREAD_MUTEX_INITIALIZER;
static pthread_mutex_t g_press_lock = PTHREAD_MUTEX_INITIALIZER;
static std::vector<std::pair<int,int>> g_press;
static std::atomic<int> g_run(0);
static std::atomic<uint64_t> g_seq(0), g_frames(0), g_reconnects(0), g_cb_n(0), g_cb_us(0), g_cb_max_us(0);
static std::atomic<int> g_connected(0);
static int g_fd = -1;
static pthread_mutex_t g_send_lock = PTHREAD_MUTEX_INITIALIZER;
static char g_ipc[256] = "/tmp/ats-codriver-plugin.sock";
static pthread_t g_thread;
static pthread_t g_reader_th; static std::atomic<int> g_reader_on(0);
static std::string g_game = "ats 1.8";
static std::atomic<int> g_paused(1);
static unsigned char g_raw[43][40];
static int g_ev_count = 0;

static uint64_t now_ns() { struct timespec t; clock_gettime(CLOCK_REALTIME, &t); return (uint64_t)t.tv_sec*1000000000ull+(uint64_t)t.tv_nsec; }
static void sleep_ms(int ms) { struct timespec t; t.tv_sec=ms/1000; t.tv_nsec=(long)(ms%1000)*1000000L; nanosleep(&t,nullptr); }
static void log_line(const char *m) { if (g_log) g_log(0,m); }

static int connect_ipc() {
  if (strncmp(g_ipc,"tcp:",4)==0) {
    int s=socket(AF_INET,SOCK_STREAM,0); if(s<0) return -1;
    struct sockaddr_in a; memset(&a,0,sizeof a); a.sin_family=AF_INET;
    const char *hp=g_ipc+4; const char *c=strchr(hp,':'); if(!c){close(s);return -1;}
    std::string host(hp,(size_t)(c-hp)); int port=atoi(c+1); inet_pton(AF_INET,host.c_str(),&a.sin_addr); a.sin_port=htons((uint16_t)port);
    if(connect(s,(struct sockaddr*)&a,sizeof a)!=0){close(s);return -1;}
#ifdef SO_NOSIGPIPE
    int one=1; setsockopt(s,SOL_SOCKET,SO_NOSIGPIPE,&one,sizeof one);
#endif
  return s;
  }
  const char *path = strncmp(g_ipc,"unix:",5)==0 ? g_ipc+5 : g_ipc;
  int s=socket(AF_UNIX,SOCK_STREAM,0); if(s<0) return -1;
  struct sockaddr_un a; memset(&a,0,sizeof a); a.sun_family=AF_UNIX; strncpy(a.sun_path,path,sizeof(a.sun_path)-1);
  if(connect(s,(struct sockaddr*)&a,sizeof a)!=0){close(s);return -1;}
#ifdef SO_NOSIGPIPE
    int one=1; setsockopt(s,SOL_SOCKET,SO_NOSIGPIPE,&one,sizeof one);
#endif
  return s;
}
static void put_u64(std::string &h, uint64_t v) { for(int i=7;i>=0;i--) h += (char)((v>>(i*8))&0xff); }
static bool send_frame(uint8_t type, const std::string &payload) {
  if(g_fd<0) return false;
  pthread_mutex_lock(&g_send_lock);
  std::string h; h.reserve(26); h += (char)(MAGIC>>24); h += (char)(MAGIC>>16); h += (char)(MAGIC>>8); h += (char)MAGIC; h += (char)VERSION; h += (char)type;
  put_u64(h,g_seq.fetch_add(1)); put_u64(h,now_ns()); uint32_t len=(uint32_t)payload.size(); h += (char)(len>>24); h += (char)(len>>16); h += (char)(len>>8); h += (char)len;
  bool ok=true;
  size_t off=0; while(off<h.size()){ssize_t n=send(g_fd,h.data()+off,h.size()-off,SHIM_SEND_FLAGS); if(n<=0){ok=false;break;} off+=(size_t)n;}
  if(ok){off=0; while(off<payload.size()){ssize_t n=send(g_fd,payload.data()+off,payload.size()-off,SHIM_SEND_FLAGS); if(n<=0){ok=false;break;} off+=(size_t)n;}}
  pthread_mutex_unlock(&g_send_lock);
  return ok;
}
static std::string json_quote(const char *s) {
  std::string o; o += (char)34;
  for (const unsigned char *p = (const unsigned char *)s; *p; p++) {
    if (*p == 34 || *p == 92) { o += (char)92; o += (char)*p; }
    else if (*p < 0x20) { char b[8]; snprintf(b, sizeof b, "u%04x", *p); o += (char)92; o += 'u'; o += b; }
    else o += (char)*p;
  }
  o += (char)34; return o;
}
static void add_chan_value(std::string &o, int kind, const unsigned char *v) {
  char b[192];
  switch(kind){
    case 0: snprintf(b,sizeof b,"%.4g",*(const double*)v); o+=b; break;
    case 1: { uint32_t u=*(const uint32_t*)v; o+= u?"true":"false"; break; }
    case 2: snprintf(b,sizeof b,"%d",*(const int32_t*)v); o+=b; break;
    case 3: snprintf(b,sizeof b,"%u",*(const uint32_t*)v); o+=b; break;
    case 4: snprintf(b,sizeof b,"%llu",(unsigned long long)*(const uint64_t*)v); o+=b; break;
    case 5: { const float *f=(const float*)v; snprintf(b,sizeof b,"[%.4g,%.4g,%.4g]",f[0],f[1],f[2]); o+=b; break; }
    case 6: { const float *f=(const float*)v; snprintf(b,sizeof b,R"({"pos":[%.3f,%.3f,%.3f],"rot":[%.5f,%.5f,%.5f]})",f[0],f[1],f[2],f[3],f[4],f[5]); o+=b; break; }
    default: o+=json_quote((const char*)v); break;
  }
}
static void build_telemetry(std::string &o) {
  o = R"({"game":)";
  o += json_quote(g_game.c_str());
  o += R"(,"paused":)";
  o += g_paused.load() ? "true" : "false";
  o += R"(,"ch":{)";
  bool first = true; pthread_mutex_lock(&g_lock);
  for (int i = 0; i < 43; i++) {
    if (!g_cb[i]) continue;
    if (!first) o += ','; first = false;
    o += (char)34; o += CH[i].name; o += (char)34; o += ':';
    add_chan_value(o, CH[i].kind, g_raw[i]);
  }
  pthread_mutex_unlock(&g_lock);
  o += "}}";
}
static void *sender(void*) {
  while(g_run.load()){
    if(g_fd<0){
      g_fd=connect_ipc();
      if(g_fd<0){ g_reconnects.fetch_add(1); sleep_ms(300); continue; }
      g_connected.store(1);
      send_frame(T_HELLO, R"({"shim":"b2"})");
      log_line("[ATS Co-Driver] telemetry ready (port 25555, this PC only)");
    }
    std::string body; build_telemetry(body);
    if(!send_frame(T_TELEMETRY,body)){ close(g_fd); g_fd=-1; g_connected.store(0); g_reconnects.fetch_add(1); sleep_ms(300); continue; }
    g_frames.fetch_add(1);
    uint64_t target=now_ns()+16666666ull; uint64_t cur=now_ns(); if(cur<target) sleep_ms((int)((target-cur)/1000000ull)+1);
  }
  if(g_fd>=0){close(g_fd);g_fd=-1;g_connected.store(0);}
  return nullptr;
}
static void *reader(void*) {
  /* sidecar -> shim press commands: read framed JSON {"mix":n,"hold":ms} and queue */
  while(g_run.load()) {
    if(g_fd<0){sleep_ms(50);continue;}
    unsigned char hdr[26]; size_t got=0; while(got<26){ssize_t n=recv(g_fd,hdr+got,26-got,0); if(n<=0){sleep_ms(50);got=0;break;} got+=(size_t)n;}
    if(got<26) continue;
    uint32_t len=((uint32_t)hdr[22]<<24)|((uint32_t)hdr[23]<<16)|((uint32_t)hdr[24]<<8)|hdr[25];
    if(len>65536) continue;
    std::string b(len,0); size_t off=0; while(off<len){ssize_t n=recv(g_fd,b.data()+off,len-off,0); if(n<=0) break; off+=(size_t)n;}
    if(off<len) continue;
    const char *mp = strstr(b.c_str(), "mix"); const char *hp = strstr(b.c_str(), "hold"); int mix=-1,hold=0;
    if (mp) mix = atoi(mp + 5); if (hp) hold = atoi(hp + 6);
    if(mix>=0){ pthread_mutex_lock(&g_press_lock); g_press.push_back({mix,hold}); pthread_mutex_unlock(&g_press_lock); }
  }
  return nullptr;
}
static void on_channel(const char *name, uint32_t index, const void *v, scs_context_t ctx) {
  (void)name;(void)index; if(!v) return; uint64_t t0=now_ns(); int i=(int)(intptr_t)ctx;
  if(i>=0&&i<43){ pthread_mutex_lock(&g_lock); memset(g_raw[i],0,40);
    switch(CH[i].kind){
      case 0:{double d=*(const double*)v;memcpy(g_raw[i],&d,8);break;}
      case 1: case 3:{uint32_t u=*(const uint32_t*)v;memcpy(g_raw[i],&u,4);break;}
      case 2:{int32_t s=*(const int32_t*)v;memcpy(g_raw[i],&s,4);break;}
      case 4:{uint64_t u=*(const uint64_t*)v;memcpy(g_raw[i],&u,8);break;}
      case 5:{memcpy(g_raw[i],v,12);break;}
      case 6:{memcpy(g_raw[i],v,24);break;}
      default:{const char *str=*(const char *const*)v; if(str) strncpy((char*)g_raw[i],str,39); break;}
    }
    pthread_mutex_unlock(&g_lock);
  }
  uint64_t d=now_ns()-t0; g_cb_n.fetch_add(1); g_cb_us.fetch_add(d/1000);
  uint64_t old=g_cb_max_us.load(); while((d/1000)>old && !g_cb_max_us.compare_exchange_weak(old,d/1000)){}
}
static void on_event(uint32_t e, const void *info, scs_context_t ctx) {
  (void)ctx; g_ev_count++;
  if (e == 0 || e == 11 || e == 12 || e == 13 || e == 14) {
    send_frame(T_EVENT, encode_config((const scs_telemetry_configuration_t *)info));
  } else {
    send_frame(T_EVENT, encode_gameplay((const char *)info));
  }
}
EXPORT scs_result_t scs_telemetry_init(uint32_t version, const scs_telemetry_init_params_v100_t *p) {
  if(!p) return -2; if(version!=0x00010000u && version!=0x00010001u) return -1;
  g_log=p->common.log; if(p->common.game_id) g_game=std::string(p->common.game_id)+" 1.8";
  const char *ipc=getenv("CODRIVER_PLUGIN_IPC"); if(ipc&&*ipc){strncpy(g_ipc,ipc,sizeof(g_ipc)-1);}
  for(int i=0;i<43;i++){ g_cb[i]=on_channel; if(p->register_for_channel) p->register_for_channel(CH[i].name,0xFFFFFFFFu,5u,2u,on_channel,(scs_context_t)(intptr_t)i); }
  if(p->register_for_event) for(uint32_t e=1;e<=6;e++) p->register_for_event(e,on_event,nullptr);
  if(!g_run.exchange(1)){ pthread_create(&g_thread,nullptr,sender,nullptr); }
  if(!g_reader_on.exchange(1)){ pthread_create(&g_reader_th,nullptr,reader,nullptr); }
  return 0;
}
EXPORT void scs_telemetry_shutdown(void) { if(g_run.exchange(0)) pthread_join(g_thread,nullptr); if(g_reader_on.exchange(0)) pthread_join(g_reader_th,nullptr); }
static scs_result_t input_event_cb(scs_input_event_t *const ev, const uint32_t count, const scs_context_t ctx) {
  (void)count; (void)ctx;
  pthread_mutex_lock(&g_press_lock);
  if (g_press.empty()) { pthread_mutex_unlock(&g_press_lock); return -5; }
  std::pair<int,int> p = g_press.front(); g_press.erase(g_press.begin());
  pthread_mutex_unlock(&g_press_lock);
  ev->input_index = (uint32_t)p.first; ev->value_float = (float)p.second;
  return 0;
}
EXPORT scs_result_t scs_input_init(uint32_t version, const scs_input_init_params_v100_t *p) {
  if(!p) return -2; if(version!=0x00010000u) return -1;
  static scs_input_device_input_t d[53];
  for(int i=0;i<53;i++){ d[i].name=MIXES[i]; d[i].display_name=MIXES[i]; d[i].value_type=1; d[i]._padding=0; }
  scs_input_device_t dev; memset(&dev,0,sizeof dev); dev.name="ats_codriver"; dev.display_name="ATS Co Driver"; dev.type=2; dev.input_count=53; dev.inputs=d; dev.input_event_callback=(void*)input_event_cb;
  return p->register_device?p->register_device(&dev):-7;
}
EXPORT void scs_input_shutdown(void) {}
EXPORT void b2_test_event(uint32_t e, const void *info) { on_event(e, info, nullptr); }
EXPORT const char *b2_shim_stats(void) {
  static char b[512]; snprintf(b,sizeof b,R"({"frames":%llu,"cb_n":%llu,"cb_avg_us":%.3f,"cb_max_us":%llu,"reconnects":%llu,"connected":%d})",
    (unsigned long long)g_frames.load(),(unsigned long long)g_cb_n.load(),g_cb_n.load()?(double)g_cb_us.load()/(double)g_cb_n.load():0.0,
    (unsigned long long)g_cb_max_us.load(),(unsigned long long)g_reconnects.load(),g_connected.load());
  return b;
}
