// SPDX-License-Identifier: MPL-2.0
import MicDropCore
for (modeId, mode) in [StreamMode.playback, .microphone, .duplex].enumerated() {
    for (phaseId, phase) in [SessionPhase.idle, .connecting, .playing, .recovering,
        .routeRecovering, .pausing, .paused, .interrupted, .switching, .stopping, .ended].enumerated() {
        for flags in 0..<64 {
            let v = MicrophoneView(session: SessionView(phase: phase), muted: flags & 1 != 0,
                                   changing: flags & 2 != 0, mode: mode)
            let host = v.offersPhoneControlMute(applicationActive: flags & 16 != 0,
                captureRetainedWhileMuted: flags & 32 != 0, permissionGranted: flags & 4 != 0,
                captureEnabledThisSession: flags & 8 != 0)
            print(modeId, phaseId, flags, v.canSetMuted(true) ? 1 : 0, v.canSetMuted(false) ? 1 : 0, host ? 1 : 0)
        }
    }
}
