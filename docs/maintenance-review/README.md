# MicDrop stability review

[Public release v0.1.10](https://github.com/maskarauder/MicDrop/releases/tag/v0.1.10) · [Current reviews](https://github.com/maskarauder/MicDrop/pulls) · [Device tests](../BETA_TESTING.md) · [Release process](../RELEASING.md)

**January 1, 2027, 04:41 UTC. Keep v0.1.10 as the public download.** The latest host and app translations landed after build 18. The fifteen changes below are proposals against [main at 7f17b6124](https://github.com/maskarauder/MicDrop/commit/7f17b6124bb494d5abd9fe7ffad32ac4dfd6bce0). The old list of Windows failures applies to an [earlier review](https://github.com/wblakeseymour/MicDrop/blob/47a5d1c84fc5e8761823faa804eef7e6a6793f8a/docs/maintenance-review/README.md).

## Review first

| Change | What to try | Evidence so far |
| --- | --- | --- |
| [#408 Android speaker](https://github.com/maskarauder/MicDrop/pull/408) | Choose the temporary speaker. Let Bluetooth return briefly during reconnect, steady playback and a track restart. Repeat in Listen & Talk. | Fixed ten simulated startups and 24 active cases where the old choice still verified. Six races with a blocked route check also passed. The OS must report the headset. |
| [#409 iPhone speaker](https://github.com/maskarauder/MicDrop/pull/409) | Repeat during an interruption, input change, Play, active listening and while the output choice saves. Compare with a later explicit choice and a permanent speaker. | The old order missed the headset during a settings write in both modes. All 51 controller checks, 18 route and monitor checks, and two startup checks passed using simulated platform events. A fresh choice still works. |
| [#401 Windows shortcuts](https://github.com/maskarauder/MicDrop/pull/401) | With a Spanish test profile, Alt+S should save and leave the host running. Check Alt+P and Alt+C in German too. | The old catalogs assigned Alt+S to Exit. Six key mismatches went to zero. Native keyboard and high-DPI checks remain. |
| [#405 Windows restart](https://github.com/maskarauder/MicDrop/pull/405) | Change a device or clear the port while an update downloads. Setup should leave the old host off. Undo the edit and check Stay off separately. | Reproduced with real controls on an isolated Windows desktop. Five tests passed after the fix. The installer, host and prompts were simulated. |
| [#407 Android Pause](https://github.com/maskarauder/MicDrop/pull/407) | With a selected wired or USB output, unplug during Pause or an interruption. Keep the card and require manual Play with an available output. Confirm live loss and Stop still end playback. | Eight simulated event sequences lost the card before the fix. All eight kept it afterward, with zero automatic starts. |
| [#406 Siri and Shortcuts](https://github.com/maskarauder/MicDrop/pull/406) | Check that the German, Spanish and Japanese Undeafen controls mention the mic. Try listen-only and Listen & Talk separately. | Five ambiguous strings found. All 37 resource and package tests passed. Check real Siri recognition and title fit. |

## Play after a saved address changes

A failed save can leave Reconnect pointing to an older address. Rejecting Play was correct. Recommending Reconnect immediately afterward could send the listener to the wrong computer. [#414 on iPhone](https://github.com/maskarauder/MicDrop/pull/414) and [#415 on Android](https://github.com/maskarauder/MicDrop/pull/415) explain a confirmed mismatch separately from a missing connection. They preserve explicit Reconnect and show Find when a known move is still current and the action is available. See [LAN discovery](../LAN_DISCOVERY.md).

- iPhone had 40 failing status assertions across four languages. All six focused tests passed after the change, including four failure conditions in every language.
- Android suggested Reconnect in three of five service simulations. All five then passed, as did the two new unit tests and all 775 debug and 772 release tests on #415 alone.

## Other fixes

| Change | Why | Evidence so far |
| --- | --- | --- |
| [#411 Linux microphone cable](https://github.com/maskarauder/MicDrop/pull/411) | A full queue with no server events could stall the live microphone. A separate cable check could succeed as the output disappeared. | Both simulated stalls reached the progress timeout after the fix. Five controls passed. Eight native tests passed three times with and without sanitizers. |
| [#412 macOS microphone cable](https://github.com/maskarauder/MicDrop/pull/412) | Reject a cable check if the selected endpoint goes away during the final drain. | A simulated Mac audio system reproduced three false successes. The patch rejected all three and kept the five controls passing, including cancellation and idle. |
| [#410 Two phones](https://github.com/maskarauder/MicDrop/pull/410) | Keep an audio failure visible while another phone waits for approval. The pending decision must remain available. | Both failed Unmute and failed Undeafen were overwritten on five runs. The new test passed five times with race detection, including expiry and a later session diagnosis. |
| [#402 iPhone connection help](https://github.com/maskarauder/MicDrop/pull/402) | Keep the advice to check the desktop or copy the report even if the Reconnect button is gone. | Reproduced in four languages. All 764 portable tests passed, and [iPhone CI passed](https://github.com/maskarauder/MicDrop/actions/runs/53081587364/job/164372345640). |
| [#403 Desktop warning](https://github.com/maskarauder/MicDrop/pull/403) | Explain when the desktop stops accepting connections and when to choose Start host. | Tested both a new and a restored session. The final host error remains available. |
| [#404 Android instructions and voice](https://github.com/maskarauder/MicDrop/pull/404) | Direct Japanese users to 「電話」 and recognize Spanish “silenciar micrófono” with a separate accent character. | Failed on the old label and parser. Passed 28 cross-platform checks, 774 debug and 771 release tests on the proposed revision. |
| [#413 Japanese desktop](https://github.com/maskarauder/MicDrop/pull/413) | A phone joining and a phone already connected both said 接続中. A connected row now says 接続済み. | Reproduced twice using the same phone row. All four locales then passed twice with a second phone connected. |

## Combined verification

Apply the following heads in numerical order to `7f17b6124` in an isolated checkout. Compare `git write-tree` to `fb5175410d356e944ff0e85192f2b07bf7ae2a68` before comparing test results. These revisions retain build 18 metadata for testing only.

| PR | Head | PR | Head |
| --- | --- | --- | --- |
| #401 | `786009696` | #402 | `3faa38f76` |
| #403 | `6f2882c57` | #404 | `714239ec3` |
| #405 | `fca9d33f5` | #406 | `e3a5576e0` |
| #407 | `68288d927` | #408 | `2942fc964` |
| #409 | `c911d1246` | #410 | `35cb39403` |
| #411 | `6ad28739e` | #412 | `46d87864a` |
| #413 | `b7ea477d2` | #414 | `9e942f324` |
| #415 | `c4e6574b4` | | |

- A clean merge of all 15 published heads reproduced the tree above. The combined code passed 764 portable Swift tests, strict lint, parsing, the 51 controller checks, 18 route checks, two startup checks and six Play checks. All 173 offline package, listing and release fixture tests passed with no skips.
- The earlier package run through #412 predates #415. All 781 debug and 778 release tests passed without skips. Lint reported 19 warnings and no errors. The debug APK, unsigned release APK and release bundle passed checks for 39 setup guides, archive integrity, arm64 library alignment and exclusion of the development activity from release. No installation or store upload.
- Through #413, all 181 Linux desktop tests passed under GTK with race detection and no skips. The last two PRs only change phone code. Through #411, all eight native Linux tests passed three times.
- GitHub reported all applicable checks green on #401–408 and #410–413. The iPhone app and screenshot jobs on the updated #409 and checks on #414 and #415 were still running. Signing and publishing jobs that skip on proposals provide no release evidence.

[Earlier integrated run](https://github.com/wblakeseymour/MicDrop/blob/e28dd2a37b81427a1d6c3e253a22c0a6ec92f007/docs/maintenance-review/README.md) used #401–410 with the earlier Android and iPhone startup revisions. Its 180 GTK tests passed with the race detector. Windows amd64 CGO vet passed and all 18 test binaries compiled. The first seven revisions alone produced tree `25906d87f59e6b7002399d461f2c2a35d92b73b0`. That earlier pass covered Go vet and race tests across 17 packages, 179 GTK tests, 28 guide and listing tests, 764 portable Swift tests and 776 debug and 773 release Android tests.

## Before a new build

1. Check brief Bluetooth return and loss during temporary speaker use on both platforms. Try reconnect, steady listening, switching inputs and Pause followed by lock-screen Play. Verify that a temporary speaker stays silent after the return and that an explicit new choice still works. Keep a permanent pin as a control.
2. On a test pairing, try a restored pause with a matching, missing and changed saved address. Check that only a match starts playback on Play. Check the separate Reconnect control and any Find advice.
3. Retest on physical phones and a clean Windows installation. Try the upgrade, portable launch, saved pairing, Pause, lock-screen Play, explicit Stop and microphone off by default. Verify actual silence at the speaker after loss. Record the OS, route, build and observed result without personal data.
4. On dedicated Linux and Mac test machines, check healthy cable output, loss during the final drain and a new healthy session afterward. Check a stalled Linux sink separately. No audio server timing or device behavior was established by the local replays.
5. Use a new version and build number for a new candidate. Check package identity, signatures, notices and matching source against the [release checklist](../RELEASING.md). No store submission or signed distribution has been made from this review.
