// SPDX-License-Identifier: MPL-2.0
package com.maskarauder.micdrop

fun main() {
    for ((modeId,mode) in listOf(StreamMode.PLAYBACK,StreamMode.MICROPHONE,StreamMode.DUPLEX).withIndex()) {
        for ((phaseId,phase) in SessionPhase.entries.withIndex()) {
            for (flags in 0 until 64) {
                val v = MicrophoneView(session = SessionView(phase), muted = flags and 1 != 0,
                    changing = flags and 2 != 0, mode = mode)
                val host = v.offersPhoneControlMute(flags and 4 != 0, flags and 8 != 0)
                val mute = if (v.canSetMuted(true)) 1 else 0
                val unmute = if (v.canSetMuted(false)) 1 else 0
                println("$modeId $phaseId $flags $mute $unmute ${if (host) 1 else 0}")
            }
        }
    }
}
