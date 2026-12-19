// SPDX-License-Identifier: MPL-2.0
package com.maskarauder.micdrop

import android.Manifest
import android.content.Intent
import android.os.ParcelFileDescriptor
import android.os.SystemClock
import android.util.Log
import android.view.accessibility.AccessibilityNodeInfo
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import org.junit.After
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class PlayStoreScreenshotsTest {
    private var activity: MainActivity? = null

    private fun shell(command: String): String {
        val automation = InstrumentationRegistry.getInstrumentation().uiAutomation
        return ParcelFileDescriptor.AutoCloseInputStream(automation.executeShellCommand(command)).use { stream ->
            stream.readBytes().toString(Charsets.UTF_8)
        }
    }

    private fun focusedWindow(): String =
        shell("dumpsys window").lineSequence().map { it.trim() }
            .filter { it.startsWith("mCurrentFocus=") || it.startsWith("mFocusedApp=") }
            .distinct().joinToString(" ")

    // "Wait" keeps the app that an "isn't responding" prompt is about. The broadcast below
    // would force-close that app instead, and when it is the launcher the navigation bar
    // is missing from the next capture.
    private fun pressWaitOnNotRespondingPrompt(): Boolean {
        val root = InstrumentationRegistry.getInstrumentation().uiAutomation.rootInActiveWindow ?: return false
        val wait = root.findAccessibilityNodeInfosByViewId("android:id/aerr_wait").firstOrNull() ?: return false
        return wait.performAction(AccessibilityNodeInfo.ACTION_CLICK)
    }

    // A system dialog over the app takes the activity's window focus and dims the screen
    // behind it; the emulator's "Pixel Launcher isn't responding" prompt has spoiled CI
    // captures that way. Close such dialogs and wait for the focus to return.
    private fun awaitWindowFocus(activity: MainActivity, fileName: String) {
        val instrumentation = InstrumentationRegistry.getInstrumentation()
        val deadline = SystemClock.elapsedRealtime() + 10_000L
        var focused = false
        var closedDialogs = false
        while (true) {
            instrumentation.runOnMainSync { focused = activity.hasWindowFocus() }
            if (focused || SystemClock.elapsedRealtime() >= deadline) break
            val covering = if (closedDialogs) "" else focusedWindow()
            val pressedWait = pressWaitOnNotRespondingPrompt()
            if (!pressedWait) shell("am broadcast -a android.intent.action.CLOSE_SYSTEM_DIALOGS")
            if (!closedDialogs) {
                val how = if (pressedWait) "Pressed Wait on" else "Broadcast CLOSE_SYSTEM_DIALOGS for"
                Log.w("PlayStoreScreenshots", "$how the window covering MicDrop before $fileName: $covering")
                closedDialogs = true
            }
            Thread.sleep(500)
        }
        if (!focused) fail("Another window still covers MicDrop before $fileName: ${focusedWindow()}")
        if (closedDialogs) {
            instrumentation.waitForIdleSync()
            Thread.sleep(350)
        }
    }

    @After
    fun tearDown() {
        val instrumentation = InstrumentationRegistry.getInstrumentation()
        activity?.let { current ->
            runCatching { instrumentation.runOnMainSync { current.finish() } }
        }
        activity = null
        runCatching { shell("am broadcast -a com.android.systemui.demo -e command exit") }
    }

    @Test
    fun capturePlayStoreScreenshots() {
        val args = InstrumentationRegistry.getArguments()
        if (args.getString("micdropScreenshots") != "true") return

        val instrumentation = InstrumentationRegistry.getInstrumentation()
        val targetContext = instrumentation.targetContext
        val outputDir = "/data/local/tmp/micdrop-screenshots"

        listOf(
            Manifest.permission.RECORD_AUDIO,
            Manifest.permission.POST_NOTIFICATIONS,
            Manifest.permission.BLUETOOTH_CONNECT
        ).forEach { permission ->
            runCatching { instrumentation.uiAutomation.grantRuntimePermission(targetContext.packageName, permission) }
        }

        shell("mkdir -p $outputDir")
        shell("input keyevent KEYCODE_WAKEUP")
        shell("wm dismiss-keyguard")
        shell("settings put global window_animation_scale 0")
        shell("settings put global transition_animation_scale 0")
        shell("settings put global animator_duration_scale 0")
        shell("settings put global sysui_demo_allowed 1")
        // SystemUI drops demo commands until it has noticed the setting. Sent straight away,
        // the first ones were sometimes lost and captures showed the real clock.
        Thread.sleep(1_000)
        listOf(
            "enter",
            "clock -e hhmm 0930",
            "network -e mobile hide",
            "network -e wifi hide",
            "status -e bluetooth hide -e alarm hide -e zen hide -e volume hide",
            "battery -e level 100 -e plugged false",
            "notifications -e visible false"
        ).forEach { shell("am broadcast -a com.android.systemui.demo -e command $it") }
        // The Wi-Fi icon is drawn reliably only when it appears on its own, after the rest of
        // the status bar has settled. Shown together with the other commands, it was missing
        // from most captures on a freshly booted emulator.
        Thread.sleep(1_000)
        shell("am broadcast -a com.android.systemui.demo -e command network -e wifi show -e level 4 -e fully true")
        Thread.sleep(1_000)

        val launchIntent = Intent(targetContext, MainActivity::class.java).apply {
            addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TASK)
        }
        val launched = instrumentation.startActivitySync(launchIntent) as MainActivity
        activity = launched

        val deadline = SystemClock.elapsedRealtime() + 15_000L
        var ready = false
        while (SystemClock.elapsedRealtime() < deadline) {
            instrumentation.runOnMainSync { ready = launched.debugScreenshotReady() }
            if (ready) break
            Thread.sleep(100)
        }
        assertTrue("MainActivity did not become ready for screenshot capture within 15s", ready)

        instrumentation.runOnMainSync {
            launched.applyDebugScreenshotScene("denied")
            launched.finalizeDebugScreenshotScene("denied")
        }
        val scenes = listOf(
            "paused" to "01-connection-setup.png",
            "interrupted" to "02-connected-audio-output.png",
            "duplex" to "03-microphone-controls.png",
            "muted_pause" to "04-diagnostics-local-test.png"
        )

        for ((scene, fileName) in scenes) {
            instrumentation.runOnMainSync { launched.applyDebugScreenshotScene(scene) }
            instrumentation.waitForIdleSync()
            Thread.sleep(300)
            instrumentation.runOnMainSync { launched.finalizeDebugScreenshotScene(scene) }
            instrumentation.waitForIdleSync()
            Thread.sleep(350)
            awaitWindowFocus(launched, fileName)

            val remotePath = "$outputDir/$fileName"
            shell("screencap -p $remotePath")
            val bytes = shell("stat -c %s $remotePath").trim().toLongOrNull() ?: 0L
            assertTrue("Expected non-empty PNG for $fileName, got $bytes bytes", bytes > 15_000L)
        }

        // Extra diagnostic only in this emulator branch. No socket, no audio data.
        val power = targetContext.getSystemService(android.os.PowerManager::class.java)
        val record = org.json.JSONObject()
            .put("host", "192.168.1.42").put("port", 8443)
            .put("token", "x".repeat(43)).put("fingerprint", "0".repeat(64))
            .put("expires_at", System.currentTimeMillis() / 1000 + 3600)
        val fixture = "micdrop://v2/" + java.util.Base64.getUrlEncoder().withoutPadding()
            .encodeToString(record.toString().toByteArray(Charsets.UTF_8))
        lateinit var service: PlaybackService
        lateinit var controls: android.media.session.MediaController.TransportControls
        lateinit var expectedId: String
        val media = android.content.pm.ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK
        fun waitFor(label: String, condition: () -> Boolean) {
            val until = SystemClock.elapsedRealtime() + 17_000
            var ok = false
            var detail = ""
            do {
                instrumentation.runOnMainSync {
                    ok = condition()
                    detail = "phase=${PlaybackService.lastView.phase} type=${service.foregroundServiceType} interactive=${power.isInteractive} starts=${service.debugStarts.map { it.second ?: "initial" }}"
                }
                if (ok) break
                Thread.sleep(125)
            } while (SystemClock.elapsedRealtime() < until)
            Log.i("MicDropCheck", "check=$label pass=$ok $detail")
            assertTrue("Timeout $label $detail", ok)
        }
        instrumentation.runOnMainSync {
            PlaybackService.debugEmulator = true
            service = launched.debugPlaybackService()
            controls = service.debugController().transportControls
            service.connectFromActivity(fixture, true, null, false)
            val first = checkNotNull(service.outputActionToken())
            service.stopFromActivity()
            service.connectFromActivity(fixture, true, null, true)
            expectedId = checkNotNull(service.outputActionToken())
            check(first != expectedId)
        }
        try {
            waitFor("retry") {
                service.debugStarts.size == 1 && service.debugStarts.single().first == expectedId &&
                    service.foregroundServiceType and media != 0 &&
                    SavedConnections.get(targetContext).connection() == fixture
            }
            instrumentation.runOnMainSync {
                service.debugLoss()
                check(PlaybackService.lastView.phase == SessionPhase.INTERRUPTED)
                service.debugTime += 299_999
                service.debugGain()
            }
            waitFor("timely_gain") {
                service.debugStarts.map { it.second } == listOf(null, "focus_regain") &&
                    PlaybackService.lastView.phase == SessionPhase.PLAYING
            }
            instrumentation.runOnMainSync {
                expectedId = checkNotNull(service.outputActionToken())
                service.debugLoss()
                service.debugTime += 200_000
                service.debugLoss()
            }
            shell("input keyevent KEYCODE_SLEEP")
            waitFor("asleep") { !power.isInteractive && PlaybackService.lastView.phase == SessionPhase.INTERRUPTED }
            instrumentation.runOnMainSync {
                service.debugTime += 100_000
                service.debugGain()
            }
            waitFor("released") { !power.isInteractive && service.foregroundServiceType == 0 &&
                PlaybackService.lastView.phase == SessionPhase.PAUSED && service.debugStarts.size == 2 &&
                PausedPlayback.ticket(targetContext)?.id == expectedId }
            controls.play()
            waitFor("media_play") {
                !power.isInteractive && service.foregroundServiceType and media != 0 &&
                    service.debugStarts.size == 3 && service.debugStarts.last().first != expectedId &&
                    service.debugStarts.last().second == "manual" && PlaybackService.lastView.phase == SessionPhase.PLAYING
            }
            instrumentation.runOnMainSync {
                service.debugHoldWorker = true
                service.debugLoss()
                service.debugTime += 299_999
                service.debugGain()
                check(PlaybackService.lastView.phase == SessionPhase.PAUSING)
                service.debugTime += 1
                service.debugFinish()
            }
            waitFor("cleanup_at_deadline") { !power.isInteractive && service.debugStarts.size == 3 &&
                PlaybackService.lastView.phase == SessionPhase.PAUSED &&
                PlaybackService.lastView.message == PAUSED_MESSAGE + "\nWindows acknowledged Stop." }
            // A saved link is already available. Run both commands on the Media3
            // player before yielding to the main-executor lookup callback.
            instrumentation.runOnMainSync {
                check(SavedConnections.get(targetContext).connection() == fixture)
                service.debugPlayThenPause()
            }
            instrumentation.waitForIdleSync()
            Thread.sleep(1000)
            var stayedPaused = false
            instrumentation.runOnMainSync {
                stayedPaused = service.debugStarts.size == 3 && PlaybackService.lastView.phase == SessionPhase.PAUSED
                Log.i("MicDropCheck", "check=rapid_play_pause stayedPaused=$stayedPaused phase=${PlaybackService.lastView.phase} starts=${service.debugStarts.size}")
            }
            if (!stayedPaused) {
                controls.stop()
                waitFor("baseline_stop") { PlaybackService.lastView.phase == SessionPhase.ENDED }
                return
            }
            controls.play()
            waitFor("manual_play_after_cleanup") {
                service.debugStarts.map { it.second } == listOf(null, "focus_regain", "manual", "manual") &&
                PlaybackService.lastView.phase == SessionPhase.PLAYING
            }
            controls.stop()
            waitFor("stop") { PlaybackService.lastView.phase == SessionPhase.ENDED &&
                PausedPlayback.ticket(targetContext) == null && service.debugStarts.size == 4 }
        } finally {
            shell("input keyevent KEYCODE_WAKEUP")
            shell("wm dismiss-keyguard")
        }
    }
}
