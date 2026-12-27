// SPDX-License-Identifier: MPL-2.0
#include "synthetic.h"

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
