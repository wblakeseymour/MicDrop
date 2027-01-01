// SPDX-License-Identifier: MPL-2.0
#include "capture.h"

#include <CoreAudio/CoreAudio.h>
#include <CoreFoundation/CoreFoundation.h>

#include <cstdint>
#include <cstdio>
#include <cstring>

extern "C" int micdrop_macos_output_id_is_alive(uint32_t device);

static int fail(const char* message) {
  std::fprintf(stderr, "%s\n", message);
  return 1;
}

int main() {
  // Property queries only. Do not open a CoreAudio IOProc or process tap.
  const uint32_t dead_ids[] = {
      static_cast<uint32_t>(kAudioObjectUnknown),
      0u,
      1u,
      999999u,
      0xDEADBEEFu,
  };
  for (uint32_t id : dead_ids) {
    if (micdrop_macos_output_id_is_alive(id) != 0) {
      std::fprintf(stderr, "vanished CoreAudio id %u reported alive\n", id);
      return 1;
    }
  }

  mdw_devices* outputs = nullptr;
  mdw_error error{};
  if (mdw_devices_list(&outputs, &error) != 0) {
    std::fprintf(stderr, "output enumeration failed: %s\n", error.message);
    return 1;
  }

  AudioObjectPropertyAddress list_addr{
      kAudioHardwarePropertyDevices,
      kAudioObjectPropertyScopeGlobal,
      kAudioObjectPropertyElementMain};
  UInt32 size = 0;
  if (AudioObjectGetPropertyDataSize(kAudioObjectSystemObject, &list_addr, 0, nullptr, &size) !=
          noErr ||
      size < sizeof(AudioDeviceID)) {
    mdw_devices_free(outputs);
    return fail("CoreAudio device list unavailable");
  }
  AudioDeviceID ids[64];
  if (size > sizeof(ids)) size = sizeof(ids);
  if (AudioObjectGetPropertyData(kAudioObjectSystemObject, &list_addr, 0, nullptr, &size, ids) !=
      noErr) {
    mdw_devices_free(outputs);
    return fail("CoreAudio device list read failed");
  }

  const size_t listed = mdw_devices_count(outputs);
  int matched_live = 0;
  for (UInt32 i = 0; i < size / sizeof(AudioDeviceID); ++i) {
    if (micdrop_macos_output_id_is_alive(ids[i]) == 0) continue;
    AudioObjectPropertyAddress uid_addr{
        kAudioDevicePropertyDeviceUID,
        kAudioObjectPropertyScopeGlobal,
        kAudioObjectPropertyElementMain};
    CFStringRef uid = nullptr;
    UInt32 uid_size = sizeof(uid);
    if (AudioObjectGetPropertyData(ids[i], &uid_addr, 0, nullptr, &uid_size, &uid) != noErr ||
        uid == nullptr) {
      continue;
    }
    char uid_utf8[1024]{};
    const bool converted =
        CFStringGetCString(uid, uid_utf8, sizeof(uid_utf8), kCFStringEncodingUTF8);
    CFRelease(uid);
    if (!converted) continue;
    for (size_t j = 0; j < listed; ++j) {
      const mdw_device* device = mdw_devices_get(outputs, j);
      if (device && std::strcmp(device->id, uid_utf8) == 0) {
        ++matched_live;
        break;
      }
    }
  }
  mdw_devices_free(outputs);
  if (listed > 0 && matched_live == 0) {
    return fail("enumerated outputs were not reported alive");
  }
  return 0;
}
