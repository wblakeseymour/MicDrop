#!/usr/bin/env bash
# SPDX-License-Identifier: MPL-2.0
# Linux with real WebRTC and CMake's rtc_audio_hub_test target built.
# Arguments: MicDrop checkout, CMake build directory, WEBRTC_DEPS_DIR.
set -euo pipefail
src=$(cd "$1" && pwd)
build=$(cd "$2" && pwd)
deps=$(cd "$3" && pwd)
native="$src/native/platform/windows"
cat >hub.cc <<'CPP'
#include "audio_hub.h"
#include <cstdlib>
#include <vector>
#include <cstdio>
#if __has_include("capture_timing.h")
#include "capture_timing.h"
#endif
using OSStatus=int;
using AudioObjectID=uint32_t;
constexpr int noErr=0,kAudioTimeStampSampleTimeValid=1;
struct AudioTimeStamp { double mSampleTime; uint32_t mFlags; };
struct AudioBuffer {uint32_t mNumberChannels,mDataByteSize; void* mData;};
struct AudioBufferList{ uint32_t mNumberBuffers; AudioBuffer mBuffers[2]; };
uint64_t monotonic_100ns(){ static uint64_t clock=0; return ++clock; }
CPP
sed -n '/^struct CaptureCallbackState {/,/^struct TapAggregateGuard {/ { /^struct TapAggregateGuard {/!p; }' "$native/capture_darwin.cc" >>hub.cc
cat >>hub.cc <<'CPP'
struct Reader : micdrop::CaptureClient {
    std::vector<int16_t> output;
    bool OnCaptureFormat(const char*, uint32_t rate, uint32_t channels) override {
        return rate==48000 && channels==2;
    }
    void OnCaptureSamples(const int16_t* samples) override {
        output.insert(output.end(),samples,samples+960);
    }
    void OnCaptureFailed() override { std::abort(); }
};
void trial(int mode) {
    Reader r;
    mdw_report report{};
    auto feed = [&](const char*,mdw_cancel*,const std::atomic<bool>&,void* ctx,
                    mdw_format_sink format,mdw_packet_sink packet,mdw_error*) {
        report.channels=2; report.sample_rate=48000; report.channel_mask=3;
        if(format(ctx,&report)) std::abort();
        CaptureCallbackState state{};
        state.report=&report; state.sink_context=ctx; state.packet_sink=packet;
        float pcm[240]={};
        AudioBufferList buffers{1,{{2,sizeof(pcm),pcm},{}}};
        for(int j=0;j<4;j++){
            for(int k=0;k<120;k++) {
                pcm[2*k]=(j+1)*0.125f;
                pcm[2*k+1]=-pcm[2*k];
            }
            const bool missing = (mode==1 && j==1);
            const int extra = (mode==2 && j>=2 ? 120 : 0);
            AudioTimeStamp time{120.0*(j+1)+extra, missing?0u:1u};
            capture_io_proc(0,nullptr,&buffers,&time,nullptr,nullptr,&state);
        }
        if(state.callback_failed || report.frames!=480) std::abort();
        return 2;
    };
    micdrop::CaptureHub hub("synthetic",feed,[]{});
    if(hub.Attach(&r)!=micdrop::HubAttachResult::kAttached || !hub.Start()) std::abort();
    hub.StopAndJoin();
    for(size_t k=0;k<r.output.size();++k) {
        int expected=(1+static_cast<int>(k/240))*4096*(k%2==0?1:-1);
        if (r.output[k]!=expected) std::abort();
    }
    const char* label=mode==0?"contiguous":(mode==1?"missing timestamp":"real 120-frame gap");
    std::printf("%s | %u input frames | %u timestamp errors | %u discontinuities | %zu output frames\n",
        label,static_cast<unsigned>(report.frames),static_cast<unsigned>(report.timestamp_errors),
        static_cast<unsigned>(report.discontinuities),r.output.size()/2);
}
int main(){trial(0);trial(1);trial(2);}
CPP
mapfile -t flags < <(sed -n -E 's/^CXX_(DEFINES|INCLUDES|FLAGS) = (.*)$/\2/p' "$build/native/rtc/CMakeFiles/rtc_audio_hub_test.dir/flags.make")
# CMake flags here assume project paths without spaces.
"$deps/clang/bin/clang++" -I"$native" -I"$src/native/rtc" ${flags[*]} hub.cc \
    "$build/native/platform/windows/libmicdrop_windows_audio.a" "$deps/webrtc/lib/libwebrtc.a" \
    -pthread -ldl -lrt -lm -o hub
./hub
