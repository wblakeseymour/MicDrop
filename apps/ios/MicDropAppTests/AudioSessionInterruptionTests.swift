import AVFoundation
import MicDropCore
import XCTest

@testable import MicDrop

final class AudioSessionInterruptionTests: XCTestCase {
    func testRouteDisconnectionUsesSDKReasonAndDoesNotBecomeFocusLoss() {
        let reason = AudioSessionEventMonitor.InterruptionReason(
            rawValue: AVAudioSession.InterruptionReason.routeDisconnected.rawValue)
        XCTAssertEqual(reason, .routeDisconnected)
        XCTAssertEqual(reason.avReason, .routeDisconnected)
        XCTAssertFalse(reason.isFocusLoss)
        XCTAssertTrue(AudioSessionEventMonitor.InterruptionReason(rawValue: nil).isFocusLoss)
        XCTAssertTrue(AudioSessionEventMonitor.InterruptionReason(rawValue: UInt.max).isFocusLoss)
    }

    @MainActor
    func testBluetoothMediaGenerationSeesReturnAndLossBeforeMainDelivery() {
        let monitor = AudioSessionEventMonitor(center: NotificationCenter())
        let speaker = RouteOutput(portType: RouteOutput.PortType.builtInSpeaker, uid: "speaker")
        let headphones = RouteOutput(portType: RouteOutput.PortType.bluetoothA2DP, uid: "headphones")
        let hfp = RouteOutput(portType: RouteOutput.PortType.bluetoothHFP, uid: "call")
        func deliver(_ reason: AVAudioSession.RouteChangeReason, from: RouteOutput, to: RouteOutput) {
            monitor.deliver(
                .routeChanged(
                    .init(
                        reasonRawValue: reason.rawValue, previousOutputs: [from], currentOutputs: [to],
                        previousInputs: [], currentInputs: [])))
        }
        deliver(.oldDeviceUnavailable, from: headphones, to: speaker)
        deliver(.newDeviceAvailable, from: speaker, to: hfp)
        XCTAssertEqual(monitor.bluetoothMediaGeneration, 0)
        deliver(.newDeviceAvailable, from: hfp, to: headphones)
        deliver(.oldDeviceUnavailable, from: headphones, to: speaker)
        XCTAssertEqual(monitor.bluetoothMediaGeneration, 1)
        let le = RouteOutput(portType: RouteOutput.PortType.bluetoothLE, uid: "le")
        deliver(.routeConfigurationChange, from: speaker, to: le)
        XCTAssertEqual(monitor.bluetoothMediaGeneration, 2)
        XCTAssertFalse(monitor.isInterrupted)
    }

    /// iOS may never send `.ended`. A new engine inherits `isInterrupted`, which would disable its playout watchdog
    /// and playout-stop handling for the whole session.
    @MainActor
    func testGrantedActivationRetiresAnInterruptionThatNeverEnded() throws {
        let monitor = AudioSessionEventMonitor(center: NotificationCenter())
        let busy = AudioSessionArbiter.ActivationError(kind: .busy, code: nil)
        let outcome = Locked<AudioSessionArbiter.ActivationError?>(busy)
        let interruptDuringActivation = Locked(false)
        let arbiter = AudioSessionArbiter(owner: AudioSessionOwner(), monitor: monitor) { _ in
            if interruptDuringActivation.value { monitor.deliver(.interruptionBegan(.default)) }
            return outcome.value
        }

        monitor.deliver(.interruptionBegan(.default))
        XCTAssertThrowsError(try arbiter.prepareNow(.localTool).get())
        XCTAssertTrue(monitor.isInterrupted, "a refused activation leaves the interruption in place")

        outcome.value = nil
        _ = try arbiter.prepareNow(.localTool).get()
        XCTAssertFalse(monitor.isInterrupted, "the next engine must not inherit the earlier interruption")

        interruptDuringActivation.value = true
        _ = try arbiter.prepareNow(.localTool).get()
        XCTAssertTrue(monitor.isInterrupted, "an interruption that began during activation still applies")
    }

    func testRouteDisconnectionDoesNotLatchMonitorInterruptedFlag() {
        let monitor = AudioSessionEventMonitor(center: NotificationCenter())
        XCTAssertFalse(monitor.isInterrupted)
        monitor.deliver(.interruptionBegan(.routeDisconnected))
        XCTAssertFalse(monitor.isInterrupted, "routeDisconnected has no matching .ended and must not latch")
        monitor.deliver(.interruptionBegan(.default))
        XCTAssertTrue(monitor.isInterrupted)
        monitor.deliver(.interruptionEnded(shouldResume: true))
        XCTAssertFalse(monitor.isInterrupted)
    }
}
