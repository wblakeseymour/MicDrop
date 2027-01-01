# MicDrop stability review

[Public release v0.1.10](https://github.com/maskarauder/MicDrop/releases/tag/v0.1.10) · [Current reviews](https://github.com/maskarauder/MicDrop/pulls) · [Device tests](../BETA_TESTING.md) · [Release process](../RELEASING.md)

**January 1, 2027, 03:48 UTC. Keep v0.1.10 as the public download.** The latest host and app translations landed after build 18. The seven changes below are proposals against [main at 7f17b6124](https://github.com/maskarauder/MicDrop/commit/7f17b6124bb494d5abd9fe7ffad32ac4dfd6bce0). The old list of Windows failures applies to an [earlier review](https://github.com/wblakeseymour/MicDrop/blob/47a5d1c84fc5e8761823faa804eef7e6a6793f8a/docs/maintenance-review/README.md).

## Review first

| Change | What to try | Evidence so far |
| --- | --- | --- |
| [#401 Windows shortcuts](https://github.com/maskarauder/MicDrop/pull/401) | With a Spanish test profile, Alt+S should save and leave the host running. Check Alt+P and Alt+C in German too. | The old catalogs assigned Alt+S to Exit. Six key mismatches went to zero. Native keyboard and high-DPI checks remain. |
| [#405 Windows restart](https://github.com/maskarauder/MicDrop/pull/405) | Change a device or clear the port while an update downloads. Setup should leave the old host off. Undo the edit and check Stay off separately. | Reproduced with real controls on an isolated Windows desktop. Five tests passed after the fix. The installer, host and prompts were simulated. |
| [#407 Android Pause](https://github.com/maskarauder/MicDrop/pull/407) | With a selected wired or USB output, unplug during Pause or an interruption. Keep the card and require manual Play with an available output. Confirm live loss and Stop still end playback. | Eight simulated event sequences lost the card before the fix. All eight kept it afterward, with zero automatic starts. |
| [#406 Siri and Shortcuts](https://github.com/maskarauder/MicDrop/pull/406) | Check that the German, Spanish and Japanese Undeafen controls mention the mic. Try listen-only and Listen & Talk separately. | Five ambiguous strings found. All 37 resource and package tests passed. Check real Siri recognition and title fit. |

## Other fixes

| Change | Why | Evidence so far |
| --- | --- | --- |
| [#402 iPhone connection help](https://github.com/maskarauder/MicDrop/pull/402) | Keep the advice to check the desktop or copy the report even if the Reconnect button is gone. | Reproduced in four languages. All 764 portable tests passed, and [iPhone CI passed](https://github.com/maskarauder/MicDrop/actions/runs/53081587364/job/164372345640). |
| [#403 Desktop warning](https://github.com/maskarauder/MicDrop/pull/403) | Explain when the desktop stops accepting connections and when to choose Start host. | Tested both a new and a restored session. The final host error remains available. |
| [#404 Android instructions and voice](https://github.com/maskarauder/MicDrop/pull/404) | Direct Japanese users to 「電話」 and recognize Spanish “silenciar micrófono” with a separate accent character. | Failed on the old label and parser. Passed 28 cross-platform checks, 774 debug and 771 release tests on the proposed revision. |

## Combined verification

The review applied the seven PR heads in numerical order on the main revision above. The Git tree is `25906d87f59e6b7002399d461f2c2a35d92b73b0`. Use an isolated checkout and compare `git write-tree` before comparing results. This tree is for validation only and retains build 18 metadata.

| PR | Head | PR | Head |
| --- | --- | --- | --- |
| #401 | `786009696` | #402 | `3faa38f76` |
| #403 | `6f2882c57` | #404 | `714239ec3` |
| #405 | `fca9d33f5` | #406 | `e3a5576e0` |
| #407 | `68288d927` | | |

- Linux passed 179 GTK desktop tests with the race detector on a private display. Windows amd64 CGO vet passed and all 18 test binaries compiled.
- Android passed 776 debug tests and 773 release tests without skips.
- The guide and listing suite passed 28 tests. Swift formatting, app and test parsing and 764 portable Swift tests passed with the lockfile verified.
- GitHub finished all applicable checks on #401–404. Check the linked reviews for later results. Signing and publishing jobs that skip on proposals provide no release evidence.

## Before a new build

1. Check brief Bluetooth return and loss during temporary speaker use on both platforms. Include the interval between the old audio session closing and the new session observing the route. Keep a permanent speaker choice as a separate control. This is still under investigation.
2. Retest on physical phones and a clean Windows installation. Try the upgrade, portable launch, saved pairing, Pause, lock-screen Play, explicit Stop and microphone off by default. Verify actual silence at the speaker after loss. Record the OS, route, build and observed result without personal data.
3. Use a new version and build number for a new candidate. Check package identity, signatures, notices and matching source against the [release checklist](../RELEASING.md). No store submission or signed distribution has been made from this review.
