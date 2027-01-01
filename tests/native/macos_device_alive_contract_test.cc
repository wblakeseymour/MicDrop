// SPDX-License-Identifier: MPL-2.0
#include "bridge.h"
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

static bool read_hal_ids(AudioDeviceID* ids, UInt32* count) {
  AudioObjectPropertyAddress list_addr{
      kAudioHardwarePropertyDevices,
      kAudioObjectPropertyScopeGlobal,
      kAudioObjectPropertyElementMain};
  UInt32 size = 0;
  if (AudioObjectGetPropertyDataSize(kAudioObjectSystemObject, &list_addr, 0, nullptr, &size) !=
          noErr ||
      size < sizeof(AudioDeviceID)) {
    return false;
  }
  if (size > *count * sizeof(AudioDeviceID)) size = *count * sizeof(AudioDeviceID);
  if (AudioObjectGetPropertyData(kAudioObjectSystemObject, &list_addr, 0, nullptr, &size, ids) !=
      noErr) {
    return false;
  }
  *count = size / sizeof(AudioDeviceID);
  return true;
}

static bool uid_for_device(AudioDeviceID device, char* uid_utf8, size_t capacity) {
  AudioObjectPropertyAddress uid_addr{
      kAudioDevicePropertyDeviceUID,
      kAudioObjectPropertyScopeGlobal,
      kAudioObjectPropertyElementMain};
  CFStringRef uid = nullptr;
  UInt32 uid_size = sizeof(uid);
  if (AudioObjectGetPropertyData(device, &uid_addr, 0, nullptr, &uid_size, &uid) != noErr ||
      uid == nullptr) {
    return false;
  }
  const bool converted =
      CFStringGetCString(uid, uid_utf8, static_cast<CFIndex>(capacity), kCFStringEncodingUTF8);
  CFRelease(uid);
  return converted;
}

static bool listed_uid_is_alive(const char* listed_uid, const AudioDeviceID* ids, UInt32 count) {
  for (UInt32 i = 0; i < count; ++i) {
    if (micdrop_macos_output_id_is_alive(ids[i]) == 0) continue;
    char uid_utf8[1024]{};
    if (!uid_for_device(ids[i], uid_utf8, sizeof(uid_utf8))) continue;
    if (std::strcmp(listed_uid, uid_utf8) == 0) return true;
  }
  return false;
}

static int check_listed_devices_are_alive(
    mdw_devices* devices, const AudioDeviceID* ids, UInt32 count, const char* kind) {
  const size_t listed = mdw_devices_count(devices);
  for (size_t j = 0; j < listed; ++j) {
    const mdw_device* device = mdw_devices_get(devices, j);
    if (!device || device->id[0] == '\0') {
      std::fprintf(stderr, "enumerated %s device %zu has no UID\n", kind, j);
      return 1;
    }
    if (!listed_uid_is_alive(device->id, ids, count)) {
      std::fprintf(stderr, "enumerated %s %s was not reported alive\n", kind, device->id);
      return 1;
    }
  }
  return 0;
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

  // A listed device must still count as alive even if a future driver omits
  // DeviceIsAlive. Vanished IDs above are absent from this list.
  AudioDeviceID ids[64];
  UInt32 count = 64;
  if (!read_hal_ids(ids, &count)) {
    return fail("CoreAudio device list unavailable");
  }
  for (UInt32 i = 0; i < count; ++i) {
    AudioObjectPropertyAddress alive_addr{
        kAudioDevicePropertyDeviceIsAlive,
        kAudioObjectPropertyScopeGlobal,
        kAudioObjectPropertyElementMain};
    if (!AudioObjectHasProperty(ids[i], &alive_addr) &&
        micdrop_macos_output_id_is_alive(ids[i]) == 0) {
      std::fprintf(
          stderr,
          "listed CoreAudio id %u without DeviceIsAlive reported dead\n",
          static_cast<unsigned>(ids[i]));
      return 1;
    }
  }

  mdw_error error{};
  mdw_devices* outputs = nullptr;
  if (mdw_devices_list(&outputs, &error) != 0) {
    std::fprintf(stderr, "output enumeration failed: %s\n", error.message);
    return 1;
  }
  if (check_listed_devices_are_alive(outputs, ids, count, "output") != 0) {
    mdw_devices_free(outputs);
    return 1;
  }
  mdw_devices_free(outputs);

  mdw_devices* inputs = nullptr;
  error = {};
  if (mdw_input_devices_list(&inputs, &error) != 0) {
    std::fprintf(stderr, "input enumeration failed: %s\n", error.message);
    return 1;
  }
  if (check_listed_devices_are_alive(inputs, ids, count, "input") != 0) {
    mdw_devices_free(inputs);
    return 1;
  }
  mdw_devices_free(inputs);
  return 0;
}
