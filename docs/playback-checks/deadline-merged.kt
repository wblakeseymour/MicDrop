// SPDX-License-Identifier: MPL-2.0
package com.maskarauder.micdrop
import org.junit.Assert.*
import org.junit.Test
class PlaybackDeadlineHarness {
    private val sessionState = SessionLifecycle()
    private var now = 1_000L
    private inner class Clock { fun elapsedRealtime() = now }
    private val SystemClock = Clock()
    private val handler = object {
        fun postDelayed(callback: Runnable, delay: Long) { check(delay == 300_000L) }
        fun removeCallbacks(callback: Runnable) {}
    }
    private object AudioManager {
        const val AUDIOFOCUS_GAIN = 1
        const val AUDIOFOCUS_LOSS = -1
        const val AUDIOFOCUS_LOSS_TRANSIENT = -2
        const val AUDIOFOCUS_LOSS_TRANSIENT_CAN_DUCK = -3
    }
    private object SessionResume {
        enum class Reason { MANUAL, FOCUS_REGAIN }
        fun resumed(userRequested: Boolean) = if (userRequested) Reason.MANUAL else Reason.FOCUS_REGAIN
    }
    private class Worker {fun close(reason: StopReason) {} }
    private var receiver: Worker? = Worker()
    private var renewed = false
    private var foreground = true
    private var saved = false
    private var resumable = true
    private var link: String? = "mock"
    private var pending: String? = null
    private val startTimeout = Runnable {}
    private val renewWakeLock = Runnable {}
    private val fast = true
    private var wakeLock: Lock? = null
    private class Lock { val isHeld = true; fun release() {} }
    private object PausedPlayback { fun clear(instance: Any) {} }
    private val events = mutableListOf<String>()
    private var resumeReason: SessionResume.Reason? = null
    private fun record(text: String) { events.add(text) }
    private fun abandonFocus() { foreground = false }
    private fun cancelLookups() {}
    private fun stopSession(id: String, reason: StopReason) { if(sessionState.stopping(id)) finish(id,reason.message) }
    private fun stopSelf() {}
    private fun publish() {}
    private fun saveTicket(id: String) { saved = true }
    private fun triggerNotificationUpdate() {}
    private fun beginConnection(text: String, recovery: Boolean, base: Any?, focus: Boolean, reconnect: Boolean, resume: SessionResume.Reason?) {
        check(sessionState.begin("next", "mock"))
        resumeReason = resume
    }
    private fun releaseTransport() {
        abandonFocus()
    }
    private val interruptionWindow = PauseWindow()
    private fun focusChanged(change: Int) {
        if (expireInterruptionIfNeeded()) return
        val id = sessionState.token ?: return
        when (change) {
            AudioManager.AUDIOFOCUS_GAIN -> {
                record("focus_gain")
                if (sessionState.focusGained()) resumeInterrupted(false) else publish()
            }
            AudioManager.AUDIOFOCUS_LOSS_TRANSIENT, AudioManager.AUDIOFOCUS_LOSS_TRANSIENT_CAN_DUCK -> {
                record(if (change == AudioManager.AUDIOFOCUS_LOSS_TRANSIENT) "focus_loss_transient" else "focus_loss_transient_can_duck")
                pauseSession(id, true, StopReason.FOCUS_TRANSIENT)
            }
            AudioManager.AUDIOFOCUS_LOSS -> { record("focus_loss_permanent"); pauseSession(id, false, StopReason.FOCUS_PERMANENT) }
        }
    }

    private fun pauseSession(id: String, automatic: Boolean, reason: StopReason) {
        if (sessionState.token != id) return
        if (sessionState.view.phase == SessionPhase.PAUSED) { cancelLookups(); return }
        if (!resumable || link == null) { stopSession(id, reason); return }
        val wasWaiting = sessionState.resumeOnFocus
        if (!sessionState.pause(id, automatic)) return
        record(if (automatic) "automatic_resume_armed" else "manual_pause")
        receiver?.close(reason) // mute locally before publishing Play
        if (sessionState.resumeOnFocus && !wasWaiting) {
            interruptionWindow.retain(SystemClock.elapsedRealtime())
            handler.postDelayed(interruptionTimeout, interruptionWindow.limitMs)
        }
        if (!sessionState.resumeOnFocus) {
            cancelInterruption()
            abandonFocus()
        }
        publish()
        if (receiver == null) completePause(id)
    }

    private fun resumeInterrupted(userRequested: Boolean) {
        if (sessionState.view.phase != SessionPhase.INTERRUPTED) return
        val text = link ?: return
        record(if (userRequested) "manual_resume" else "focus_resume")
        cancelInterruption()
        beginConnection(text, fast, null, !userRequested, true, resume = SessionResume.resumed(userRequested))
    }

    private fun finish(id: String, message: String, failed: Boolean = false, diagnostics: String? = null) {
        val pausing = sessionState.view.phase == SessionPhase.PAUSING && !failed
        // Focus may have returned in time but cleanup can outlast the window.
        // Disarm before finish chooses the next phase and appends the Stop confirmation.
        if (pausing) takeExpiredInterruption(id)
        val result = if (pausing) sessionState.view.message + message.substringAfter('\n', "").let { if (it.isEmpty()) "" else "\n$it" } else message
        if (!sessionState.finish(id, result, failed, diagnostics)) return
        receiver = null; pending = null; handler.removeCallbacks(startTimeout)
        handler.removeCallbacks(renewWakeLock)
        wakeLock?.let { if (it.isHeld) it.release() }; wakeLock = null
        record(if (failed) "stream_failed" else "stream_closed")
        if (pausing) { completePause(id); return }
        releaseTransport(); link = null; resumable = false
        PausedPlayback.clear(this)
        publish(); triggerNotificationUpdate(); stopSelf()
    }

    private fun completePause(id: String) {
        if (sessionState.view.phase == SessionPhase.INTERRUPTED) {
            publish()
            if (sessionState.focusReturned) resumeInterrupted(false)
            return
        }
        if (sessionState.view.phase != SessionPhase.PAUSED) return
        val text = link ?: return
        val recovery = fast
        saveTicket(id)
        val queued = sessionState.playAfterPause
        releaseTransport(); link = null; resumable = false
        if (queued) beginConnection(text, recovery, null, false, true, resume = SessionResume.Reason.MANUAL)
        else publish() // Retain the same MediaSession, playlist and MediaStyle card.
    }

    private val interruptionTimeout = Runnable { expireInterruptionIfNeeded() }
    private fun cancelInterruption() {
        handler.removeCallbacks(interruptionTimeout)
        interruptionWindow.clear()
    }
    private fun takeExpiredInterruption(id: String): Boolean {
        if (!interruptionWindow.expirePlayback(sessionState, id, SystemClock.elapsedRealtime())) return false
        handler.removeCallbacks(interruptionTimeout)
        abandonFocus()
        record("focus_resume_timeout")
        return true
    }
    private fun expireInterruptionIfNeeded(): Boolean {
        val id = sessionState.token ?: return false
        if (!takeExpiredInterruption(id)) return false
        if (receiver == null) completePause(id) else publish()
        return true
    }
    private fun loss() = focusChanged(AudioManager.AUDIOFOCUS_LOSS_TRANSIENT)
    private fun gain() = focusChanged(AudioManager.AUDIOFOCUS_GAIN)
    private fun ended() = finish("initial", "Paused.\nWindows acknowledged Stop.")
    init {
        check(sessionState.begin("initial","mock"))
        check(sessionState.update("initial",SessionPhase.PLAYING))
        loss()
    }
    private fun manualOnly() {
        assertNull(resumeReason)
        assertEquals(SessionPhase.PAUSED, sessionState.view.phase)
        assertTrue(saved)
        assertFalse(foreground)
        assertEquals(1,events.count { it == "focus_resume_timeout" })
        assertFalse(sessionState.resumeOnFocus)
        assertFalse(sessionState.focusReturned)
    }
    @Test fun lateGain() { ended(); now += 300_000; gain(); manualOnly() }
    @Test fun onTimeGain() { ended(); now += 299_999; gain(); assertEquals(SessionResume.Reason.FOCUS_REGAIN,resumeReason) }
    @Test fun queuedEarlyGainAtCutoff() { now += 299_999; gain(); now += 1; ended(); manualOnly(); assertTrue(sessionState.view.message.endsWith("Windows acknowledged Stop.")) }
    @Test fun repeatedLoss() { ended(); now += 280_000; loss(); now += 20_000; gain(); manualOnly() }
    @Test fun staleWorkerCallback() { gain(); now += 300_000; finish("other","stale"); assertTrue(sessionState.resumeOnFocus); ended(); manualOnly() }
    @Test fun workerFailureWins() { gain(); now += 300_000; finish("initial","failed",true); assertEquals(SessionPhase.ENDED,sessionState.view.phase); assertNull(resumeReason);assertFalse(saved) }
    @Test fun expiryAfterTeardown() { ended(); now += 400_000; interruptionTimeout.run(); gain(); manualOnly() }
    @Test fun lateGainBeforeCleanup() { now += 300_001; gain(); ended(); manualOnly() }
    @Test fun focusBeforeCutoffAndCleanupBeforeCutoff() { now += 299_995; gain(); now += 4; ended(); assertEquals(SessionResume.Reason.FOCUS_REGAIN,resumeReason) }
}
