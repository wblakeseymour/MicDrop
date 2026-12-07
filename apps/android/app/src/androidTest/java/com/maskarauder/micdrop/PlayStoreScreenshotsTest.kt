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
        // SCRATCH ONLY: three ways of sending the status-bar commands.
        //   old    = as on main: every command once, straight after the setting
        //   settle = wait for the setting, send everything but Wi-Fi, wait, then show Wi-Fi alone
        //   toggle = as on main, then hide Wi-Fi and show it again with a second between the steps
        val scratchVariant = args.getString("micdropScratchDemo") ?: "settle"
        val clock = "clock -e hhmm 0930"
        val wifi = "network -e wifi show -e level 4 -e fully true"
        val wifiHide = "network -e wifi hide"
        val mobile = "network -e mobile hide"
        val rest = listOf(
            "status -e bluetooth hide -e alarm hide -e zen hide -e volume hide",
            "battery -e level 100 -e plugged false",
            "notifications -e visible false"
        )
        val demoStart = SystemClock.elapsedRealtime()
        val demoTimes = StringBuilder()
        fun send(commands: List<String>) = commands.forEach {
            val before = SystemClock.elapsedRealtime()
            shell("am broadcast -a com.android.systemui.demo -e command $it")
            demoTimes.append(' ').append(it.substringBefore(' ')).append('@').append(before - demoStart)
                .append('+').append(SystemClock.elapsedRealtime() - before)
        }
        when (scratchVariant) {
            "old" -> send(listOf("enter", clock, wifi, mobile) + rest)
            "toggle" -> {
                send(listOf("enter", clock, wifi, mobile) + rest)
                Thread.sleep(1000)
                send(listOf(wifiHide))
                Thread.sleep(1000)
                send(listOf(wifi))
                Thread.sleep(1000)
            }
            else -> {
                Thread.sleep(1000)
                send(listOf("enter", clock, mobile) + rest + wifiHide)
                Thread.sleep(1000)
                send(listOf(wifi))
                Thread.sleep(1000)
            }
        }
        Log.i("PlayStoreScreenshots", "[scratch] variant=$scratchVariant uptime=${SystemClock.elapsedRealtime() / 1000}s demo commands (start@ms+duration):$demoTimes")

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

        val scenes = listOf(
            "connection" to "01-connection-setup.png",
            "connected_output" to "02-connected-audio-output.png",
            "microphone" to "03-microphone-controls.png",
            "diagnostics" to "04-diagnostics-local-test.png"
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
        // SCRATCH ONLY: what SystemUI recorded about the Wi-Fi icon, read while still in demo mode.
        listOf("WifiTableLog", "WifiInputLog").forEach { name ->
            val lines = runCatching { shell("dumpsys activity service com.android.systemui/.SystemUIService $name") }
                .getOrDefault("dump failed").lines().filter { it.isNotBlank() }
            Log.i("PlayStoreScreenshots", "[scratch] $name: ${lines.size} lines")
            lines.takeLast(22).forEach { Log.i("PlayStoreScreenshots", "[scratch] $name| ${it.take(300)}") }
        }
    }
}
