// SPDX-License-Identifier: MPL-2.0
import XCTest
import MicDropCore
private final class PlaybackProbe {
    struct Receiver { func close(_ reason: StopReason) {} }
    final class Clock {
        var value: Int64 = 1000
        func nowMs() -> Int64 { value }
    }
    struct Store { func clear() {} }
    struct Dependencies {
        let clock = Clock()
        let pausedPlayback = Store()
    }
    let dependencies = Dependencies()
    var lifecycle = SessionLifecycle()
    var interruptionDeadlineMs: Int64?
    var events = [String]()
    var starts = [SessionResume.Reason]()
    var terminating = false
    var receiver: Receiver? = Receiver()
    var resumable = true
    var fast = true
    var link: String? = "mock"
    var pending: String?
    var saved = false
    init() {
        lifecycle.begin("i", destination: "mock")
        lifecycle.update("i", phase: .playing)
        interruptionBegan()
    }
    func publish() {}
    func cancelLookups() {}
    func saveTicket(_ id: String) { saved = true }
    func armInterruptionDeadline() { interruptionDeadlineMs = dependencies.clock.nowMs() + 300_000 }
    func cancelInterruptionDeadline() { interruptionDeadlineMs = nil }
    func releaseTransport() { cancelInterruptionDeadline() }
    func record(_ event: String) { events.append(event) }
    func cancelStartTimeout() {}
    func stopSession(_ id: String, reason: StopReason) { XCTFail("unexpected stop") }
    func beginConnection(_ text: String, fastRecovery: Bool, baseline: String?, keepFocus: Bool, reconnect: Bool, resume: SessionResume.Reason) {
        starts.append(resume)
        lifecycle.begin("next",destination:"mock")
    }
    func end(_ id: String = "i", failed: Bool = false) {
        finish(id, message:"Paused.\nWindows acknowledged Stop.", failed:failed)
    }
    func queuePlay() { if lifecycle.queuePlay("i") { cancelInterruptionDeadline() } }
    func interruptionBegan() {
        _ = expireInterruptionIfNeeded()
        guard !terminating, lifecycle.view.busy, let id = lifecycle.token else { return }
        record(ControlEventLog.Event.focusLossTransient)
        pauseSession(id, automatic: true, reason: .focusTransient)
    }
    func interruptionEnded(shouldResume: Bool) {
        _ = expireInterruptionIfNeeded()
        guard !terminating else { return }
        if shouldResume {
            record(ControlEventLog.Event.focusGain)
            if lifecycle.focusGained() {
                resumeInterrupted(userRequested: false)
            } else {
                publish()
            }
            return
        }
        let armedPhases: Set<SessionPhase> = [.pausing, .interrupted]
        guard lifecycle.resumeOnFocus, armedPhases.contains(lifecycle.view.phase),
            let id = lifecycle.token
        else { return }
        record(ControlEventLog.Event.focusLossPermanent)
        pauseSession(id, automatic: false, reason: .focusPermanent)
    }
    func expireInterruptionIfNeeded() -> Bool {
        guard takeExpiredInterruption() else { return false }
        if let id = lifecycle.token {
            pauseSession(id, automatic: false, reason: .focusTransient)
        }
        return true
    }
    private func takeExpiredInterruption() -> Bool {
        guard let deadline = interruptionDeadlineMs, dependencies.clock.nowMs() >= deadline else { return false }
        cancelInterruptionDeadline()
        record(ControlEventLog.Event.focusResumeTimeout)
        return true
    }
    private func pauseSession(_ id: String, automatic: Bool, reason: StopReason) {
        guard lifecycle.token == id else { return }
        if lifecycle.view.phase == .paused {
            cancelLookups()
            publish()
            return
        }
        guard resumable, link != nil else {
            stopSession(id, reason: reason)
            return
        }
        let wasWaiting = lifecycle.resumeOnFocus
        guard lifecycle.pause(id, automatic: automatic) else { return }
        record(automatic ? ControlEventLog.Event.automaticResumeArmed : ControlEventLog.Event.manualPause)
        receiver?.close(reason)
        if lifecycle.resumeOnFocus && !wasWaiting { armInterruptionDeadline() }
        if !lifecycle.resumeOnFocus { cancelInterruptionDeadline() }
        publish()
        if receiver == nil { completePause(id) }
    }
    private func resumeInterrupted(userRequested: Bool) {
        guard lifecycle.view.phase == .interrupted, let text = link else { return }
        record(userRequested ? ControlEventLog.Event.manualResume : ControlEventLog.Event.focusResume)
        cancelInterruptionDeadline()
        beginConnection(
            text, fastRecovery: fast, baseline: nil, keepFocus: !userRequested, reconnect: true,
            resume: SessionResume.resumed(userRequested: userRequested))
    }
    private func finish(_ id: String, message: String, failed: Bool, diagnostics: String? = nil) {
        guard lifecycle.token == id else { return }
        let pausing = lifecycle.view.phase == .pausing && !failed
        // A gain can arrive before the deadline and wait for cleanup past it. Disarm
        // before finish consumes that gain, keeping the worker's confirmation below.
        if pausing, takeExpiredInterruption() {
            lifecycle.pause(id, automatic: false)
        }
        let result = pausing ? lifecycle.view.message + SessionLifecycle.confirmationSuffix(message) : message
        guard lifecycle.finish(id, message: result, failed: failed, diagnostics: diagnostics) else { return }
        receiver = nil
        pending = nil
        cancelStartTimeout()
        record(failed ? ControlEventLog.Event.streamFailed : ControlEventLog.Event.streamClosed)
        if pausing {
            completePause(id)
            return
        }
        releaseTransport()
        link = nil
        resumable = false
        dependencies.pausedPlayback.clear()
        publish()
    }
    private func completePause(_ id: String) {
        if lifecycle.view.phase == .interrupted {
            publish()
            if lifecycle.focusReturned { resumeInterrupted(userRequested: false) }
            return
        }
        guard lifecycle.view.phase == .paused, let text = link else { return }
        let recovery = fast
        saveTicket(id)
        let queued = lifecycle.playAfterPause
        releaseTransport()
        link = nil
        resumable = false
        if queued {
            beginConnection(
                text, fastRecovery: recovery, baseline: nil, keepFocus: false, reconnect: true, resume: .manual)
        } else {
            publish()
        }
    }
}
final class LocalFocusTest: XCTestCase {
    func testGainBeforeDeadlineWithLateTeardown() {
        let p = PlaybackProbe()
        p.dependencies.clock.value += 299_999
        p.interruptionEnded(shouldResume:true)
        p.dependencies.clock.value += 1
        p.end()
        XCTAssertEqual(p.lifecycle.view.phase, .paused)
        XCTAssertTrue(p.starts.isEmpty)
        XCTAssertTrue(p.saved)
        XCTAssertEqual(p.lifecycle.view.message, SessionLifecycle.Messages.paused + "\nWindows acknowledged Stop.")
    }
    func testNoGainBeforeDeadlineAndLateTeardown() {
        let p = PlaybackProbe()
        p.dependencies.clock.value += 300_000
        p.end()
        XCTAssertEqual(p.lifecycle.view.phase, .paused)
        XCTAssertTrue(p.starts.isEmpty)
    }
    func testGainAndCleanupBeforeDeadline() {
        let p = PlaybackProbe()
        p.dependencies.clock.value += 299_999
        p.interruptionEnded(shouldResume:true)
        p.end()
        XCTAssertEqual(p.starts, [.focusRegain])
    }
    func testQueuedPlaySurvivesCleanup() {
        let p = PlaybackProbe()
        p.queuePlay()
        p.dependencies.clock.value += 300_000
        p.end()
        XCTAssertEqual(p.starts, [.manual])
    }
    func testStaleWorkerCannotConsumeTheDeadline() {
        let p = PlaybackProbe()
        p.dependencies.clock.value += 300_000
        p.end("other")
        XCTAssertTrue(p.lifecycle.resumeOnFocus)
        XCTAssertNotNil(p.interruptionDeadlineMs)
        p.end(failed:true)
        XCTAssertEqual(p.lifecycle.view.phase, .ended)
        XCTAssertTrue(p.starts.isEmpty)
    }
    func testGainAfterDeadline() {
        let p = PlaybackProbe()
        p.end()
        p.dependencies.clock.value += 300_000
        p.interruptionEnded(shouldResume:true)
        XCTAssertEqual(p.lifecycle.view.phase,.paused)
        XCTAssertTrue(p.starts.isEmpty)
    }
}
