// SPDX-License-Identifier: MPL-2.0
#pragma once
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

template<class P> void wait_for(P&& ready) {
  auto deadline=std::chrono::steady_clock::now()+std::chrono::seconds(2);
  while(!ready()) {
    check(std::chrono::steady_clock::now()<deadline);
    std::this_thread::yield();
  }
}
