# MicDrop stability review

[Public release v0.1.10](https://github.com/maskarauder/MicDrop/releases/tag/v0.1.10) · [Current reviews](https://github.com/maskarauder/MicDrop/pulls) · [Device tests](../BETA_TESTING.md) · [Release process](../RELEASING.md)

**January 1, 2027, 04:04 UTC. Keep v0.1.10 as the public download.** The latest host and app translations landed after build 18. The ten changes below are proposals against [main at 7f17b6124](https://github.com/maskarauder/MicDrop/commit/7f17b6124bb494d5abd9fe7ffad32ac4dfd6bce0). The old list of Windows failures applies to an [earlier review](https://github.com/wblakeseymour/MicDrop/blob/47a5d1c84fc5e8761823faa804eef7e6a6793f8a/docs/maintenance-review/README.md).

## Review first

| Change | What to try | Evidence so far |
| --- | --- | --- |
| [#408 Android speaker](https://github.com/maskarauder/MicDrop/pull/408) | Set a temporary speaker. Let Bluetooth return and disappear between reconnect and the first route read. Repeat in Listen & Talk. | The earlier speaker choice could still pass verification in 10 of 10 simulated startups. All ten invalidated it after the fix. |
| [#409 iPhone speaker](https://github.com/maskarauder/MicDrop/pull/409) | Repeat during a duplex interruption, an input change and Play. Try a newer explicit choice and a permanent speaker separately. | The replay found missed returns and a pause deadline crossing. After the fix, 49 controller, 15 route and two observer and playback checks passed with substitute platform services. |
| [#401 Windows shortcuts](https://github.com/maskarauder/MicDrop/pull/401) | With a Spanish test profile, Alt+S should save and leave the host running. Check Alt+P and Alt+C in German too. | The old catalogs assigned Alt+S to Exit. Six key mismatches went to zero. Native keyboard and high-DPI checks remain. |
| [#405 Windows restart](https://github.com/maskarauder/MicDrop/pull/405) | Change a device or clear the port while an update downloads. Setup should leave the old host off. Undo the edit and check Stay off separately. | Reproduced with real controls on an isolated Windows desktop. Five tests passed after the fix. The installer, host and prompts were simulated. |
| [#407 Android Pause](https://github.com/maskarauder/MicDrop/pull/407) | With a selected wired or USB output, unplug during Pause or an interruption. Keep the card and require manual Play with an available output. Confirm live loss and Stop still end playback. | Eight simulated event sequences lost the card before the fix. All eight kept it afterward, with zero automatic starts. |
| [#406 Siri and Shortcuts](https://github.com/maskarauder/MicDrop/pull/406) | Check that the German, Spanish and Japanese Undeafen controls mention the mic. Try listen-only and Listen & Talk separately. | Five ambiguous strings found. All 37 resource and package tests passed. Check real Siri recognition and title fit. |

## Other fixes

| Change | Why | Evidence so far |
| --- | --- | --- |
| [#410 Two phones](https://github.com/maskarauder/MicDrop/pull/410) | Keep an audio failure visible while another phone waits for approval. The pending decision must remain available. | Both failed Unmute and failed Undeafen were overwritten on five runs. The new test passed five times with race detection, including expiry and a later session diagnosis. |
| [#402 iPhone connection help](https://github.com/maskarauder/MicDrop/pull/402) | Keep the advice to check the desktop or copy the report even if the Reconnect button is gone. | Reproduced in four languages. All 764 portable tests passed, and [iPhone CI passed](https://github.com/maskarauder/MicDrop/actions/runs/53081587364/job/164372345640). |
| [#403 Desktop warning](https://github.com/maskarauder/MicDrop/pull/403) | Explain when the desktop stops accepting connections and when to choose Start host. | Tested both a new and a restored session. The final host error remains available. |
| [#404 Android instructions and voice](https://github.com/maskarauder/MicDrop/pull/404) | Direct Japanese users to 「電話」 and recognize Spanish “silenciar micrófono” with a separate accent character. | Failed on the old label and parser. Passed 28 cross-platform checks, 774 debug and 771 release tests on the proposed revision. |

## Combined verification

Apply the following heads in numerical order to `7f17b6124` in an isolated checkout. Compare `git write-tree` to `3714d86ae23650d93fcc46166a482f50823708e8` before comparing test results. These revisions retain build 18 metadata for testing only.

| PR | Head | PR | Head |
| --- | --- | --- | --- |
| #401 | `786009696` | #402 | `3faa38f76` |
| #403 | `6f2882c57` | #404 | `714239ec3` |
| #405 | `fca9d33f5` | #406 | `e3a5576e0` |
| #407 | `68288d927` | #408 | `e5601034b` |
| #409 | `00a2346c8` | #410 | `35cb39403` |

- Linux passed 180 GTK desktop tests with the race detector on a private display. Windows amd64 CGO vet passed and all 18 test binaries compiled.
- Android passed 778 debug tests and 775 release tests without skips.
- Swift formatting, app and test parsing and 764 portable Swift tests passed with the lockfile verified.
- GitHub finished all applicable checks on #401–405, #407 and #408. Jobs were still running for #406, #409 and #410 at the last check. See the linked reviews for updates. Signing and publishing jobs that skip on proposals provide no release evidence.

The first seven revisions alone produced tree `25906d87f59e6b7002399d461f2c2a35d92b73b0`. That earlier pass covered Go vet and race tests across 17 packages, 179 GTK tests, 28 guide and listing tests, 764 portable Swift tests and 776 debug and 773 release Android tests.

## Before a new build

1. Check brief Bluetooth return and loss during temporary speaker use on both platforms. Separate startup from ongoing playback. #408 and #409 address startup and handoffs. An active worker may see a speaker again after another observer has already seen a brief Bluetooth return. Check that case independently with playback running, then repeat with the microphone enabled. Include a permanent speaker choice as a control.
2. Retest on physical phones and a clean Windows installation. Try the upgrade, portable launch, saved pairing, Pause, lock-screen Play, explicit Stop and microphone off by default. Verify actual silence at the speaker after loss. Record the OS, route, build and observed result without personal data.
3. Use a new version and build number for a new candidate. Check package identity, signatures, notices and matching source against the [release checklist](../RELEASING.md). No store submission or signed distribution has been made from this review.
