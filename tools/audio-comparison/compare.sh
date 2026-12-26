#!/usr/bin/env bash
# SPDX-License-Identifier: MPL-2.0
# Run in a separate scratch directory. Argument 1 is an extracted source tree.
set -euo pipefail
src=$(cd "$1" && pwd)
native="$src/native/platform/windows"
cat >compare.cc <<'CPP'
#include "pcm.h"
#include "capture.h"
#include <array>
#include <atomic>
#include <vector>
#include <cstdio>
#include <cstdint>
#include <cstdlib>
#include <cmath>
using OSStatus=int;
using AudioObjectID=uint32_t;
constexpr int noErr=0,kAudioTimeStampSampleTimeValid=1;
struct AudioTimeStamp { double mSampleTime; uint32_t mFlags; };
struct AudioBuffer {uint32_t mNumberChannels,mDataByteSize; void* mData;};
struct AudioBufferList{uint32_t mNumberBuffers;AudioBuffer mBuffers[2];};
uint64_t monotonic_100ns(){static uint64_t clock=0; return ++clock;}
CPP
if [[ -f "$native/capture_timing.h" ]]; then echo '#include "capture_timing.h"' >>compare.cc; fi
# Use the whole CoreAudio callback with only its platform API types replaced.
sed -n '/^struct CaptureCallbackState {/,/^struct TapAggregateGuard {/ { /^struct TapAggregateGuard {/!p; }' "$native/capture_darwin.cc" >>compare.cc
cat >>compare.cc <<'CPP'
struct Trace{uint32_t flags=0, delivered=0;};
int sink(void* ctx,const float*,uint32_t,uint32_t flags) {
  auto& trace=*static_cast<Trace*>(ctx);
  trace.flags|=flags<<(3*trace.delivered++);
  return 0;
}
void timing(int seq) {
    float buf[960]={};
    Trace trace;mdw_report report{};
    CaptureCallbackState cb{};cb.report=&report;cb.packet_sink=sink;cb.sink_context=&trace;
    AudioBufferList input{1,{{2, sizeof(buf),buf},{}}};
    for(int i=0;i<4;i++){
        int code=(seq>>(2*i))&3;
        double pos=480.0*(1+i)+(code==1?-120:code==2?120:0);
        AudioTimeStamp t{pos, code==3?0u:1u};
        capture_io_proc(0,nullptr,&input,&t,nullptr,nullptr,&cb);
    }
    auto& p=cb.positions;
    if(trace.delivered!=4 || report.frames!=1920) std::abort();
    std::printf("timing %d %llu %llu %llu %llu %llu %u\n",seq,(unsigned long long)p.valid,
        (unsigned long long)report.timestamp_errors,(unsigned long long)p.gaps,(unsigned long long)p.regressions,
        (unsigned long long)report.discontinuities,trace.flags);
}
void holes(int seq) {
    mdw_report report{};
    bool pending_discontinuity=false;
    for(int i=0; i<6;i++) {
        const bool raw=(seq&(1<<i))==0;
CPP
# Copy the Linux hole handling and packet flags at the exact production sites.
sed -n '/^        if (!raw) {/,/^        }$/ { /stream_drop/d; p; }' "$native/capture_linux.cc" >>compare.cc
sed -n '/^        \(const \)\?uint32_t pkt_flags =/,/^        const uint64_t qpc = monotonic_100ns();/ { /const uint64_t qpc = /!p; }' "$native/capture_linux.cc" >>compare.cc
cat >>compare.cc <<'CPP'
        const bool follows_hole = i > 0 && (seq & (1 << (i-1)));
        if (pkt_flags != (follows_hole ? 1u : 0u)) std::abort();
        ++report.packets;
    }
    std::printf("holes %d %d %d %d\n",seq,(int)report.packets,report.first_packet_discontinuity,(int)report.discontinuities);
}
int main() {
    using namespace micdrop::pcm;
    uint8_t bytes[4];
    auto encoded=[&](int n, uint32_t width,uint32_t valid){
        uint32_t x=(uint32_t)n<<(width-valid);
        for(uint32_t k=0;k<width/8;k++)bytes[k]=x>>(8*k);
        float f=0;
        if(!decode({48000,1,width,valid,width/8,false},bytes,width/8,1,false,&f,1))std::abort();
        return to_pcm16(f);
    };
    for(int n=-32768;n<=32767;n++)std::printf("sample %d\n",encoded(n,16,16));
    for(int i=-65538;i<=65538;i++)std::printf("half %d\n",to_pcm16((float)i/65536.f));
    for(int b=2;b<=24;b++){
        int64_t den=1LL<<(b-1);
        for(int64_t k=0;k<=512;k++){
            int n=k*(den*2-1)/512-den;
            int result=encoded(n,32,b);
            if(encoded(n,24,b)!=result || (b<=16&&encoded(n,16,b)!=result))std::abort();
            std::printf("packed %d %d %d\n",b,n,result);
        }
    }
    for(int seq=0;seq<=255;seq++)timing(seq);
    for(int seq=0;seq<=63;seq++)holes(seq);
}
CPP
"$CXX" -std=c++20 -Wall -Wextra -Wpedantic -Werror -I"$native" -O2 compare.cc -o compare
./compare >actual.txt
paste expected.txt actual.txt |awk -F'\t' '{split($1,kind," ");k=kind[1];count[k]++; if($1!=$2){bad[k]++;if(bad[k]<=2)print "example expected " $1 " vs actual " $2}}END{err=0;for(k in count){print k ": " count[k] " checked, " int(bad[k]) " differed";err+=bad[k]}if(err)exit 1}'
cmp expected.txt actual.txt
