// SPDX-License-Identifier: MPL-2.0
package com.maskarauder.micdrop
import com.google.common.util.concurrent.*
import org.junit.Test
import org.junit.Assert.*
import java.util.concurrent.Executor
class CallbackTest {
    private val sessionState = SessionLifecycle()
    private data class PendingConnection(val id: String)
    private var pending: PendingConnection? = null
    private var destroyed = false
    private val promotion = PlaybackPromotion(sessionState, { if (destroyed) null else pending?.id }, { foregroundServiceType and ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK != 0 })
    private var receiver: String? = null
    private var foregroundServiceType = 2
    private object ServiceInfo { const val FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK = 2 }
    private val startTimeout = Runnable {}
    private val handler = object { fun removeCallbacks(t: Runnable) {} }
    private val mainExecutor = Executor { it.run() }
    private fun record(text: String) {}
    private fun finish(id: String, message: String, failed: Boolean) {
        if (sessionState.finish(id, message, failed)) { pending = null; receiver = null }
    }
    private fun stopSession(id: String, reason: StopReason) {
        if (sessionState.stopping(id)) finish(id, reason.message, reason == StopReason.FAILURE)
    }
    private fun startTransport(next: PendingConnection) { receiver = next.id }
    private fun connect(id: String) {
        check(sessionState.begin(id,"host"))
        pending = PendingConnection(id)
    }
    private fun stopAStartB() {
        stopSession("A", StopReason.USER)
        connect("B")
    }
    private fun denied() {
                if (destroyed || !promotion.shouldStopAfterDenial(receiver != null)) return
                record("foreground_start_denied")
                sessionState.token?.let { stopSession(it, StopReason.FAILURE) }
    }
    private fun notification(startInForegroundRequired: Boolean = true): SettableFuture<Void?> {
        val callback = promotion.callback(startInForegroundRequired, start = {
            val next = checkNotNull(pending)
            pending = null; handler.removeCallbacks(startTimeout)
            startTransport(next)
        }, fail = { id ->
            record("foreground_start_denied")
            finish(id, PLAYBACK_START_DENIED, true)
        })
        val updated = SettableFuture.create<Void?>()
        if (callback != null) Futures.addCallback(updated, callback, mainExecutor)
        return updated
    }
    @Test fun oldSuccess() {
        connect("A"); val a = notification(); stopAStartB(); a.set(null)
        assertNull("unexpected start",receiver)
        notification().set(null)
        assertEquals("B",receiver)
    }
    @Test fun oldFailure() {
        connect("A"); val a = notification(); stopAStartB(); a.setException(IllegalStateException())
        assertEquals("B",sessionState.token)
    }
    @Test fun delayedDenial() {
        connect("A"); notification().setException(IllegalStateException())
        connect("B"); denied()
        assertEquals("B",sessionState.token)
        notification().set(null); denied()
        assertEquals("B",receiver)
        foregroundServiceType = 0; denied()
        assertNull(receiver)
    }
    @Test fun nonForegroundUpdate() {
        connect("A"); notification(false).setException(IllegalStateException())
        assertEquals("A",sessionState.token)
    }
    @Test fun emptyUpdate() {
        connect("A"); val update = notification(); foregroundServiceType = 0; update.set(null)
        assertNull(receiver)
    }
    @Test fun matchingFailure() {
        connect("A"); notification().setException(IllegalStateException())
        assertEquals(SessionPhase.ENDED,sessionState.view.phase)
    }
}
