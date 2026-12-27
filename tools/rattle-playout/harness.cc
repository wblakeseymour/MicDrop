// SPDX-License-Identifier: MPL-2.0
// Drive the actual AudioDevice and BridgeMixer. Stand-ins implement just
// the device endpoints and the WebRTC decoder, with a monotonic stereo ramp.
#include "audio_device.h"
#include "api/make_ref_counted.h"
#include <cstdio>
#include <cstdlib>
#include <chrono>
#include <thread>
#include <cmath>

static void check(bool condition) { if (!condition) std::abort(); }
struct Decoder final : webrtc::AudioTransport {
  int reads = 0;
  int32_t RecordedDataIsAvailable(const void*,size_t,size_t,size_t,uint32_t,uint32_t,
                                  int32_t,uint32_t,bool,uint32_t&) override {std::abort();}
  void PullRenderData(int,int,size_t,size_t,void*,int64_t*,int64_t*) override {std::abort();}
  int32_t NeedMorePlayData(size_t frames,size_t bytes,size_t channels,uint32_t rate,
                           void* output,size_t& count,int64_t*,int64_t*) override {
    check(frames==480 && channels==2 && bytes==4 && rate==48000);
    auto* pcm = static_cast<int16_t*>(output);
    for (int i=0;i<480;++i) {
      const auto x = static_cast<int16_t>(reads*480+i+1);
      pcm[2*i] = x; pcm[2*i+1] = -x;
    }
    ++reads; count=960; return 0;
  }
};

struct mdw_cancel { std::atomic<bool> stop{false}; };
extern "C" mdw_cancel* mdw_cancel_create(){return new mdw_cancel;}
extern "C" void mdw_cancel_request(mdw_cancel* c){if(c)c->stop.store(true);}
extern "C" void mdw_cancel_free(mdw_cancel* c){delete c;}
extern "C" int mdw_capture_live(const char*,mdw_cancel*,void*,mdw_format_sink,
                                 mdw_packet_sink,mdw_error*) {std::abort();}

struct Request {
  uint32_t frames;
  bool enabled;
  int first = 0, last = 0;
  long long sum = 0;
};
struct Plan {
  Request steps[2];
  std::atomic<int> complete{0};
  bool restart;
};
static Plan* current;
template<class P> void wait_for(P&& ready) {
  auto deadline=std::chrono::steady_clock::now()+std::chrono::seconds(2);
  while(!ready()) {
    check(std::chrono::steady_clock::now()<deadline);
    std::this_thread::yield();
  }
}
extern "C" int mdw_bridge_live(const char*,mdw_cancel* cancel,void* ctx,
              mdw_bridge_pull pull,mdw_bridge_gate gate,mdw_bridge_applied applied,
              mdw_bridge_status,mdw_error*) {
  auto& p=*current;
  for (int i=p.complete.load();i<2;++i) {
    auto& request=p.steps[i];
    wait_for([&] { return ((gate(ctx)&1)!=0)==request.enabled; });
    uint64_t revision=gate(ctx);
    float out[9600];
    check(pull(ctx,out,request.frames)==0);
    applied(ctx,revision);
    for(uint32_t k=0;k<request.frames;++k) {
      int x=static_cast<int>(std::lround(out[2*k]*32768));
      check(out[2*k+1]==-out[2*k]);
      if(k==0) request.first=x;
      request.last=x;
      request.sum+=x;
    }
    p.complete.store(i+1);
    if (p.restart) break;
  }
  wait_for([&] { return cancel->stop.load(); });
  return 2;
}

int main() {
  constexpr uint32_t sizes[] = {1,24,64,120,127,240,256,479,480,481,512,960,1024,4799,4800};
  for (uint32_t prefix:sizes) for (uint32_t suffix:sizes) for(int action=0;action<6;++action) {
    const bool initial=action<3;
    const bool final=action==0 || action==1 || action==3;
    Plan plan{{{prefix,initial},{suffix,final}},0,action==1||action==4};
    current=&plan;
    Decoder decoder;
    auto device=webrtc::make_ref_counted<micdrop::AudioDevice>(3,"synthetic");
    device->Init();
    device->RegisterAudioCallback(&decoder);
    device->Authorize();
    check(device->StartPlayout()==0);
    if (initial) check(device->SetMicrophoneMuted(false));
    wait_for([&]{return plan.complete.load()>=1;});
    if (plan.restart) {
      check(device->StopPlayout()==0);
      check(device->StartPlayout()==0);
    }
    if (initial!=final) check(device->SetMicrophoneMuted(!final));
    wait_for([&]{return plan.complete.load()==2;});
    check(device->StopPlayout()==0 && !device->Failed());
    const auto& b=plan.steps[1];
    std::printf("%u %u %d %d %d %d %lld\n",prefix,suffix,action,decoder.reads,b.first,b.last,b.sum);
  }
}
