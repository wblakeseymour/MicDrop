// SPDX-License-Identifier: MPL-2.0
package com.maskarauder.micdrop
import org.junit.Assert.*
import org.junit.Test
import com.google.common.util.concurrent.*
import java.util.concurrent.Executor
class PlayLookupHarness {
    private val sessionState = SessionLifecycle().apply { restorePause("s") }
    private var destroyed = false
    private val lookups = mutableSetOf<SettableFuture<String>>()
    private val mainQueue = mutableListOf<Runnable>()
    private val mainExecutor = Executor { mainQueue.add(it) }
    private object SessionResume {enum class Reason { MANUAL }}
    private object MicrophoneService { val lastView=this; var ownsSession = false }
    private data class Ticket(val fast: Boolean = true)
    private object PausedPlayback { fun ticket(service: Any): Ticket? = Ticket() }
    private val requests = mutableListOf<SettableFuture<String>>()
    private fun loadSaved(ticket: Ticket) = SettableFuture.create<String>().also { requests.add(it);lookups.add(it) }
    private fun record(event: String) {}
    private fun publish() {}
    private fun expireInterruptionIfNeeded() {}
    private fun cancelInterruption() {}
    private val handler = object { fun removeCallbacks(r: Runnable) {} }
    private val interruptionTimeout = Runnable {}
    private fun resumeInterrupted(userRequested: Boolean) {fail("Unexpected direct resume")}
    private fun beginConnection(text:String,fast:Boolean,base:Any?,keep:Boolean,reconnect:Boolean,resume: SessionResume.Reason) { started += text;check(sessionState.begin("new", "mock")) }
    private fun stopSession(id:String, reason:StopReason) { if (sessionState.stopping(id)) sessionState.finish(id,"failed") }
    private val started = mutableListOf<String>()
    private fun pause() { check(sessionState.view.phase == SessionPhase.PAUSED); cancelLookups() }
    private fun drain() { while(mainQueue.isNotEmpty()) mainQueue.removeAt(0).run() }
    private var playLookup: ListenableFuture<String>? = null
    internal fun playFromMediaControls() {
        if (MicrophoneService.lastView.ownsSession) return
        val id = sessionState.token ?: return
        record("media_play")
        if (sessionState.queuePlay(id)) {
            handler.removeCallbacks(interruptionTimeout)
            publish(); return
        }
        if (sessionState.view.phase == SessionPhase.INTERRUPTED) { resumeInterrupted(true); return }
        if (sessionState.view.phase != SessionPhase.PAUSED) return
        val ticket = PausedPlayback.ticket(this) ?: run {
            stopSession(id, StopReason.FAILURE); return
        }
        if (playLookup != null) return
        val loading = loadSaved(ticket)
        playLookup = loading
        Futures.addCallback(loading, object : FutureCallback<String> {
            override fun onSuccess(text: String?) {
                if (playLookup === loading) playLookup = null
                if (!destroyed && sessionState.token == id && sessionState.view.phase == SessionPhase.PAUSED && text != null)
                    beginConnection(text, ticket.fast, null, false, true, resume = SessionResume.Reason.MANUAL)
            }
            override fun onFailure(error: Throwable) {
                if (playLookup === loading) playLookup = null
                if (error !is java.util.concurrent.CancellationException && !destroyed && sessionState.token == id && sessionState.view.phase == SessionPhase.PAUSED)
                    stopSession(id, StopReason.FAILURE)
            }
        }, mainExecutor)
    }
    private fun cancelLookups() { playLookup = null; lookups.toList().forEach { it.cancel(false) } }
    @Test fun pauseBeatsDeliveredSuccess() {
        playFromMediaControls(); requests.single().set("stale"); pause(); drain()
        assertTrue(started.isEmpty()); assertEquals(SessionPhase.PAUSED,sessionState.view.phase)
    }
    @Test fun pauseBeatsDeliveredFailure() {
        playFromMediaControls(); requests.single().setException(IllegalStateException()); pause(); drain()
        assertEquals(SessionPhase.PAUSED,sessionState.view.phase)
    }
    @Test fun secondPlayOwnsSuccess() {
        playFromMediaControls(); requests[0].set("old"); pause(); playFromMediaControls();requests[1].set("new");drain()
        assertEquals(listOf("new"),started)
    }
    @Test fun secondPlayOwnsFailure() {
        playFromMediaControls(); requests[0].setException(IllegalStateException()); pause(); playFromMediaControls(); requests[1].set("new"); drain()
        assertEquals(listOf("new"),started)
    }
    @Test fun currentFailureEnds() {
        playFromMediaControls();requests.single().setException(IllegalStateException());drain()
        assertEquals(SessionPhase.ENDED,sessionState.view.phase)
    }
    @Test fun validPlayIsCoalesced() {
        playFromMediaControls();playFromMediaControls();requests.single().set("one"); drain()
        assertEquals(listOf("one"),started)
    }
    @Test fun inFlightPause() {
        playFromMediaControls();pause();drain()
        assertTrue(requests.single().isCancelled);assertEquals(SessionPhase.PAUSED,sessionState.view.phase)
    }
}
