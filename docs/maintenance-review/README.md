# MicDrop stability review

[Public release v0.1.10](https://github.com/maskarauder/MicDrop/releases/tag/v0.1.10) · [Current reviews](https://github.com/maskarauder/MicDrop/pulls) · [Device tests](../BETA_TESTING.md) · [Release process](../RELEASING.md)

**January 1, 2027, 06:06 UTC. Keep v0.1.10 as the public download.** The latest host and app translations landed after build 18. The 23 changes below were combined locally on [main at 7f17b6124](https://github.com/maskarauder/MicDrop/commit/7f17b6124bb494d5abd9fe7ffad32ac4dfd6bce0). The first two branches started one commit earlier. The old list of Windows failures applies to an [earlier review](https://github.com/wblakeseymour/MicDrop/blob/47a5d1c84fc5e8761823faa804eef7e6a6793f8a/docs/maintenance-review/README.md).

## Review first

| Change | What to try | Evidence so far |
| --- | --- | --- |
| [#419 iPhone wired and USB unplug](https://github.com/maskarauder/MicDrop/pull/419) | Remove a pinned output during playback and Listen & Talk. Repeat during an interruption, while enabling output and while the network recovers. Keep the original device attached as a control. | The worker could request unmuted audio on a different output. The first fix caught four unplug cases. Sixteen more assertions failed when the route changed during an interruption. All 25 checks passed with both fixes and #409 in the combined run. Actual sound remains unverified. |
| [#421 Android idle audio selection](https://github.com/maskarauder/MicDrop/pull/421) | Pick USB or a headset with a masked address. Background the idle app and detach the device. Reopen with a replacement and check for a fresh choice. Repeat with the original left attached. | Three simulated unplug events were lost when the last screen and service detached. All six replays passed after the fix and through #421. The branch passed 775 debug and 772 release tests. Android must deliver the event. |
| [#420 Desktop Stop](https://github.com/maskarauder/MicDrop/pull/420) | Stop one phone after media becomes ready while another stays connected. Check that the closing phone gets no new connection notice and can reconnect later. | The stopped session still received a connected callback when Stop preceded the desktop snapshot. Three watchdog cases passed 20 times each under the race detector. An already delivered message cannot be recalled. |
| [#422 Desktop settings](https://github.com/maskarauder/MicDrop/pull/422) | Start a draft or submit an edit. With a reply in flight, turn computer edits off and back on. Check that a new edit needs Reload and that the original reply survives. | Two cases failed initially, one during editing and one at dispatch. Three more reply orders bypassed Reload after the first fix. All 18 focused tests then passed ten times each with the race detector. The host must receive the off report. |
| [#423 iPhone build identity](https://github.com/maskarauder/MicDrop/pull/423) | Compare the marketing version, build number and full diagnostic version with the checkout in each packaged IPA. Include a release candidate with a suffix. | All 24 stale synthetic combinations passed the previous checks despite an incorrect version. The new checks rejected all 24 and accepted all six matching cases across three stages. Signed Xcode export and App Store Connect availability remain unverified. |
| [#417 Android Mute and Deafen](https://github.com/maskarauder/MicDrop/pull/417) | Try Mute while Unmute is finishing. Try Deafen in Listen & Talk via a shortcut and by voice. Verify that a later deliberate Undeafen still works. | The first replay saw a late Unmute during a simulated settings update. After the change both requested directions were silenced before saving. Nine cases passed on the combined code. |
| [#418 iPhone Mute and Deafen](https://github.com/maskarauder/MicDrop/pull/418) | Try the same cases, including Siri Deafen during an interruption. Resume and confirm both directions stay off. | Six controller checks and six worker checks failed on Mute. After fixing Mute, Siri Deafen still failed 14 assertions. The final branch passed 56 checks and the combined run passed 59 using simulated audio and platform services. |
| [#408 Android speaker](https://github.com/maskarauder/MicDrop/pull/408) | Choose the temporary speaker. Let Bluetooth return briefly during reconnect, steady playback and a track restart. Repeat in Listen & Talk. | Fixed ten simulated startups and 24 active cases where the old choice still verified. Six races with a blocked route check also passed. The OS must report the headset. |
| [#409 iPhone speaker](https://github.com/maskarauder/MicDrop/pull/409) | Repeat during an interruption, input change, Play, active listening and while the output choice saves. Compare with a later explicit choice and a permanent speaker. | The old order missed the headset during a settings write in both modes. All 51 controller checks, 18 route and monitor checks, and two startup checks passed using simulated platform events. A fresh choice still works. |
| [#401 Windows shortcuts](https://github.com/maskarauder/MicDrop/pull/401) | With a Spanish test profile, Alt+S should save and leave the host running. Check Alt+P and Alt+C in German too. | The old catalogs assigned Alt+S to Exit. Six key mismatches went to zero. Native keyboard and high-DPI checks remain. |
| [#405 Windows restart](https://github.com/maskarauder/MicDrop/pull/405) | Change a device or clear the port while an update downloads. Setup should leave the old host off. Undo the edit and check Stay off separately. | Reproduced with real controls on an isolated Windows desktop. Five tests passed after the fix. The installer, host and prompts were simulated. |
| [#407 Android Pause](https://github.com/maskarauder/MicDrop/pull/407) | With a selected wired or USB output, unplug during Pause or an interruption. Keep the card and require manual Play with an available output. Confirm live loss and Stop still end playback. | Eight simulated event sequences lost the card before the fix. All eight kept it afterward, with zero automatic starts. |
| [#406 Siri and Shortcuts](https://github.com/maskarauder/MicDrop/pull/406) | Check that the German, Spanish and Japanese Undeafen controls mention the mic. Try listen-only and Listen & Talk separately. | Five ambiguous strings found. All 37 resource and package tests passed. Check real Siri recognition and title fit. |

## Play after a saved address changes

A failed save can leave Reconnect pointing to an older address. Rejecting Play was correct. Recommending Reconnect immediately afterward could send the listener to the wrong computer. [#414 on iPhone](https://github.com/maskarauder/MicDrop/pull/414) and [#415 on Android](https://github.com/maskarauder/MicDrop/pull/415) explain a confirmed mismatch separately from a missing connection. They preserve explicit Reconnect and show Find when a known move is still current and the action is available. Both paused cards now ask the listener to select a computer after tapping Find. This works with Listen off and avoids promising playback. See [LAN discovery](../LAN_DISCOVERY.md).

- iPhone had 40 failing status assertions across four languages. All six focused tests passed after the change, including four failure conditions in every language. The additional Listen-off test failed in all four languages before the wording change and passed afterward.
- Android suggested Reconnect in three of five service simulations. Those five then passed. Two paused-card assertions also reproduced the misleading Find instruction. With the new wording all 775 debug and 772 release tests passed on #415 without skips.

## Other fixes

| Change | Why | Evidence so far |
| --- | --- | --- |
| [#411 Linux microphone cable](https://github.com/maskarauder/MicDrop/pull/411) | Check stalled queues and output loss during a cable check, startup, Mute and Unmute. If PulseAudio reports both completion and loss together, the control should not say the change succeeded. | Twelve same-dispatch losses produced stale acknowledgments even after the initial drain and timeout changes. All 24 startup, Mute and Unmute cases and all seven timing tests then passed with simulated events. |
| [#412 macOS microphone cable](https://github.com/maskarauder/MicDrop/pull/412) | Reject a cable check if the endpoint disappears, reports no output channels or fails its final check. Keep a healthy output without a liveness property usable. | Six false successes on main, including three where the device disappeared before the listener fired or became input-only. All 15 simulated checks then passed, including cancellation during the final query. |
| [#410 Two phones](https://github.com/maskarauder/MicDrop/pull/410) | Keep an audio failure visible while another phone waits for approval. The pending decision must remain available. | Both failed Unmute and failed Undeafen were overwritten on five runs. The new test passed five times with race detection, including expiry and a later session diagnosis. |
| [#402 iPhone connection help](https://github.com/maskarauder/MicDrop/pull/402) | Keep the advice to check the desktop or copy the report even if the Reconnect button is gone. | Reproduced in four languages. All 764 portable tests passed, and [iPhone CI passed](https://github.com/maskarauder/MicDrop/actions/runs/53081587364/job/164372345640). |
| [#403 Desktop warning](https://github.com/maskarauder/MicDrop/pull/403) | Explain when the desktop stops accepting connections and when to choose Start host. | Tested both a new and a restored session. The final host error remains available. |
| [#404 Android instructions and voice](https://github.com/maskarauder/MicDrop/pull/404) | Direct Japanese users to 「電話」 and recognize Spanish “silenciar micrófono” with a separate accent character. | Failed on the old label and parser. Passed 28 cross-platform checks, 774 debug and 771 release tests on the proposed revision. |
| [#413 Japanese desktop](https://github.com/maskarauder/MicDrop/pull/413) | A phone joining and a phone already connected both said 接続中. A connected row now says 接続済み. | Reproduced twice using the same phone row. All four locales then passed twice with a second phone connected. |

## Stop during desktop startup

[#416](https://github.com/maskarauder/MicDrop/pull/416) stops the desktop from starting a second device scan after cancellation during a network adapter check. The host must finish any native call already in progress. Try Stop and Quit during Start. Then clear a pending start-at-sign-in selection. Check that the controls become available again and the draft, saved profile and sign-in option are unchanged.

Four backend cancellation cases failed before the change. Even after that first fix, the window still ran an unnecessary audio query after Stop and sign-in cancellation. Both cases failed on a real GTK window with fake device lists. All 180 desktop tests then passed under the race detector on a private Linux display. Go vet and race tests passed across all 17 packages, with 529 top-level passes and 10 skips on the headless run.

## Combined verification

Apply the following heads in numerical order to `7f17b6124` in an isolated checkout. Compare `git write-tree` to `8bd876fa3b56cbd44cfb397f215b426fad35b925` before comparing test results. These revisions retain build 18 metadata for testing only.

| PR | Head | PR | Head |
| --- | --- | --- | --- |
| #401 | `786009696` | #402 | `3faa38f76` |
| #403 | `6f2882c57` | #404 | `714239ec3` |
| #405 | `fca9d33f5` | #406 | `e3a5576e0` |
| #407 | `68288d927` | #408 | `2942fc964` |
| #409 | `c911d1246` | #410 | `35cb39403` |
| #411 | `cd4b3f4ad` | #412 | `411c217d2` |
| #413 | `b7ea477d2` | #414 | `198fc9281` |
| #415 | `11a46b20c` | #416 | `5c843c341` |
| #417 | `cad81c608` | #418 | `4224e0385` |
| #419 | `5399f6943` | #420 | `4d0cfaee4` |
| #421 | `1abe84854` | #422 | `4c006e5b4` |
| #423 | `09b08f828` |  | |

- All 23 heads combined cleanly in a second reconstruction from the published branches. Go vet and Linux race tests passed across all 17 packages, with 536 top-level passes and ten skips including platform and display checks. All eight native Linux tests passed three times each in both regular and sanitizer builds. The 24 mixer and control scenarios and seven full-queue timing scenarios passed with synthetic PulseAudio events.
- Immediately before the final Linux-only change to #411, the combined tree was `912dcabb8dc25d13a33d85880f23cea6f1204220`. Its 184 GTK tests passed on a private display under the race detector with no skips. Windows amd64 CGO vet passed and all 18 test binaries compiled. The cross-build did not run them. All 15 synthetic macOS checks passed.
- The same tree passed strict Swift lint, source parsing, 765 portable tests, six simulated Play checks and 186 offline packaging and release checks. Before the last Find wording change, 25 iPhone route tests, 23 observer and route tests, two startup checks, 52 preference and worker checks and 59 Mute, Deafen and voice checks passed. These suites overlap.
- GitHub showed the unsigned bundle check passing in the [iPhone version job](https://github.com/maskarauder/MicDrop/actions/runs/53096539138/job/164419699147). Jobs for #411, #414, #415, #419 and #423 were still in progress at 06:06 UTC. The other 18 branches had passed their applicable checks. All 23 remain open for review.
- No local replay establishes real device latency, confirms audible silence or exercises live Siri. The OS controls still need physical checks, including Escape while changing a Windows dropdown during an update. Skipped signing and publishing jobs provide no release evidence.

### Earlier combined checks

[The prior 22-branch integration](https://github.com/wblakeseymour/MicDrop/blob/ac3c8233cf5f0164c94413cc0bae89c9c879839f/docs/maintenance-review/README.md) produced tree `d549832390a01718454308aecbed476df50ada8e`. Its Android package run completed 188 tasks, with 788 debug and 785 release tests passing without skips. Lint found zero errors and the same 19 warnings as the [18-branch run](https://github.com/wblakeseymour/MicDrop/blob/9aae2d8a1ad5324e2f226e69172675c801bd0dac/docs/maintenance-review/README.md) after normalizing paths and line numbers. The debug APK, unsigned release APK and release bundle passed checks for all 39 guides, archive integrity and 16 KiB alignment of arm64 libraries. The development activity was present only in debug. Nothing was installed.

[The first ten revisions](https://github.com/wblakeseymour/MicDrop/blob/e28dd2a37b81427a1d6c3e253a22c0a6ec92f007/docs/maintenance-review/README.md) used earlier Android and iPhone startup changes. The first seven revisions alone produced tree `25906d87f59e6b7002399d461f2c2a35d92b73b0`. That earlier pass covered Go vet and race tests across 17 packages, 179 GTK tests, 28 guide and listing tests, 764 portable Swift tests and 776 debug and 773 release Android tests.

## Before a new build

1. Use a test host and a non-private sound source to check Mute, an earlier Unmute still finishing, Deafen, interruption, and Stop. Check that an older response cannot re-enable the microphone. Verify that a Windows Unmute applies only to the current session.
2. Check brief Bluetooth return and loss during temporary speaker use on both platforms. Try reconnect, steady listening, switching inputs and Pause followed by lock-screen Play. Verify that a temporary speaker stays silent after the return and that an explicit new choice still works. Keep a permanent pin as a control.
3. On a test pairing, try a restored pause with a matching, missing and changed saved address. Check that only a match starts playback on Play. Check the separate Reconnect control and any Find advice.
4. Retest on physical phones and a clean Windows installation. Try the upgrade, portable launch, saved pairing, Pause, lock-screen Play, explicit Stop and microphone off by default. Verify actual silence at the speaker after loss. Record the OS, route, build and observed result without personal data.
5. On dedicated Linux and Mac test machines, check healthy cable output, loss during the final drain and a new healthy session afterward. Check a stalled Linux sink separately. Also try removing that output while Mute or Unmute is finishing. No audio server timing or device behavior was established by the local replays.
6. Use a new version and build number for a new candidate. Check the exact Windows candidate against the [Windows acceptance requirements](../WINDOWS_SECURITY.md). Check package identity, signatures, notices and matching source against the [release checklist](../RELEASING.md). No store submission or signed distribution has been made from this review.
