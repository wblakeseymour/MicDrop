// SPDX-License-Identifier: MPL-2.0
// Leave the first phone playing while restarting the second on the same mixer.
#include "synthetic.h"

struct Endpoint {
  void* context;
  mdw_bridge_pull pull;
  mdw_bridge_gate gate;
  mdw_bridge_applied applied;
  void confirm() { applied(context, gate(context)); }
  int render(uint32_t count) {
    float out[960]{};
    check(count <= 480 && pull(context, out, count) == 0);
    confirm();
    return static_cast<int>(std::lround(out[0] * 32768));
  }
};
static std::atomic<Endpoint*> endpoint{nullptr};
extern "C" int mdw_bridge_live(const char*, mdw_cancel* cancel, void* ctx,
              mdw_bridge_pull pull, mdw_bridge_gate gate, mdw_bridge_applied applied,
              mdw_bridge_status, mdw_error*) {
  Endpoint render{ctx, pull, gate, applied};
  check(!endpoint.exchange(&render));
  wait_for([&] { return cancel->stop.load(); });
  endpoint.store(nullptr);
  return 2;
}

int main() {
  for (bool muted : {false, true}) {
    for (int trial = 0; trial < 8; ++trial) {
      Decoder d1, d2;
      auto make = [](Decoder& d) {
        auto dev = webrtc::make_ref_counted<micdrop::AudioDevice>(3, "shared");
        dev->Init();
        dev->RegisterAudioCallback(&d);
        dev->Authorize();
        check(dev->StartPlayout() == 0);
        return dev;
      };
      auto first = make(d1);
      auto second = make(d2);
      std::thread open1([&] { check(first->SetMicrophoneMuted(false)); });
      std::thread open2([&] { check(second->SetMicrophoneMuted(muted)); });
      wait_for([&] { return endpoint.load() && !first->MicrophoneMuted() &&
                           second->MicrophoneMuted() == muted; });
      auto* shared = endpoint.load();
      check(shared->render(120) == (muted ? 1 : 2));
      open1.join();
      open2.join();

      check(second->StopPlayout() == 0);
      check(shared->render(64) == 121);
      check(second->StartPlayout() == 0 && second->MicrophoneMuted() == muted);
      check(endpoint.load() == shared && d1.reads == 1 && d2.reads == 1);
      std::atomic<bool> started{false}, done{false};
      std::thread control([&] {
        started.store(true);
        check(second->SetMicrophoneMuted(muted));
        done.store(true);
      });
      wait_for([&] { return started.load(); });
      // Report the shared endpoint's existing revision, but withhold the new
      // client's first pull. Observe whether this satisfied its mute request.
      shared->confirm();
      std::this_thread::sleep_for(std::chrono::milliseconds(50));
      const bool early = done.load();
      const int sample = shared->render(120);
      control.join();
      check(done.load() && !first->Failed() && !second->Failed());
      check(d1.reads == 1 && second->StopPlayout() == 0);
      check(shared->render(1) == 305);
      check(first->StopPlayout() == 0 && !endpoint.load());
      // First phone continues at 185. Second must contribute 481 or silence.
      std::printf("%d %d %d %d %d\n", muted, trial, early, sample, d2.reads);
    }
  }
}
