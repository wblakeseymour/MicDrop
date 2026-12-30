# MicDrop maintenance review

[Open changes](https://github.com/maskarauder/MicDrop/pulls) · [Shipping build](https://github.com/maskarauder/MicDrop/releases/tag/v0.1.8) · [Release process](../RELEASING.md) · [Roadmap](../ROADMAP.md) · [Device checks](https://github.com/wblakeseymour/MicDrop/blob/2324de3a771558fa95ced22bf6bff8d7d8fd7c05/docs/phone-store-follow-up/REVIEW_ORDER.md)

**December 30, 2026, 05:30 UTC.** The maintainer merged [36 proposals](https://github.com/maskarauder/MicDrop/compare/6568709b...90016956) into [main](https://github.com/maskarauder/MicDrop/commit/900169566b09a5e6c6082905e018e341e94e16c7). The [main build](https://github.com/maskarauder/MicDrop/actions/runs/52634156935) passed. The public GitHub release remains v0.1.8. The changes below are under review. Treat the linked PR checks as the live record.

## Review the Windows test cleanup first

The Windows checks for [#350](https://github.com/maskarauder/MicDrop/actions/runs/52677015926/job/163021689897), [#351](https://github.com/maskarauder/MicDrop/actions/runs/52674947099/job/163014893969), [#352](https://github.com/maskarauder/MicDrop/actions/runs/52675814215/job/163017721596) and [#353](https://github.com/maskarauder/MicDrop/actions/runs/52676610885/job/163020346677) all lost native control 132. All four use the unchanged `internal/desktop` tree from main. None includes [#346](https://github.com/maskarauder/MicDrop/pull/346). Review that test fix first and check the affected tests again on the selected integration revision.

In isolated Windows processes a manually cleaned-up test window left a quit message on its thread. Controlling when the next window handled messages reproduced a missing control on all five tests below. Each passed with #346 alone and with the combined desktop sources, both with and without the timing hooks. That gives 20 passes after five reproductions. The logs establish a possible cause. They cannot confirm the exact order on GitHub’s Windows runners.

| Windows test | Stage reached in the controlled reproduction |
| --- | --- |
| `TestWindowsDesktopControls` | Geometry checks passed, then the ready status was unavailable. |
| `TestWindowsExitDoesNotWaitForSetup` | The status check failed before the simulated install started. |
| `TestWindowsFailedInstallRecovery` | The window closed before the fake installer ran. |
| `TestWindowsSessionEndingsFitTheMessageLine` | The window closed before the text measurements. |
| `TestWindowsStartCanceledOnSessionEndRequest` | Initial status failed before the cancellation scenario. |

The Windows checks on [#349](https://github.com/maskarauder/MicDrop/actions/runs/52683270531/job/163042252614) and [#356](https://github.com/maskarauder/MicDrop/actions/runs/52683173701/job/163041965243) lost control 132. The latter also missed a pairing confirmation in a layout test. Neither contains #346. On a private Windows desktop, a silent substitute for the confirmation dialog reproduced an early exit in six of six trials after reusing a thread. The same six trials passed with #346 or the combined tree, as did both missing-control cases. The four controls without an earlier test window passed. No change to the real pairing prompt is proposed. The [Windows job on #357](https://github.com/maskarauder/MicDrop/actions/runs/52686601434/job/163053101986) subsequently lost the same status control in `TestWindowsFailedInstallRecovery`, one of the five cases above.

## Then review the two-phone test

The [Go race-detector run on #354](https://github.com/maskarauder/MicDrop/actions/runs/52677922634/job/163024690311) timed out in `TestDispatcherIsolatesSlowPhoneInStatus` waiting for the second status callback from phone B. Both host and session sources match main. Holding the prior delivery slot for 150 ms in a temporary test copy reproduced this timeout and two related failures. B completed its check, but the host correctly skipped an overlapping callback.

[#355](https://github.com/maskarauder/MicDrop/pull/355) · `074f8ca0` requires a fresh callback within the original two seconds while A remains blocked. All three controlled cases passed. Both tests passed 50 times each under the race detector. Intentionally blocking B’s second check still failed after two seconds. Production code is unchanged.

The [race-detector job on #355](https://github.com/maskarauder/MicDrop/actions/runs/52679632337/job/163030321761) passed. The original job on #354 tested a different revision and is still red.

## New findings

| Review | What went wrong | What to verify |
| --- | --- | --- |
| [#358](https://github.com/maskarauder/MicDrop/pull/358) · `f73a763e` | On iPhone, a failed connection save could leave the audio changes applied. Reversing them on retry could appear successful while retaining the old choice. The sheet also rejected localized digits. | Use temporary stores to simulate a failed connection write after the audio file saves. Reverse the audio edits and retry. Verify the reopened values, live microphone keep-alive and preservation of unrelated Windows edits. Enter `٧٫٥` using the Arabic decimal separator for 7.5 seconds of Bluetooth recovery. |
| [#357](https://github.com/maskarauder/MicDrop/pull/357) · `beb5e7ff` | Open Android setup instructions disappeared on rotation. A failed microphone inventory could point to a disabled button. | Rotate while reading either guide. Close and reopen the outer Microphone card. Check the text and TalkBack state. Retry guidance should appear only when the picker is enabled. |
| [#356](https://github.com/maskarauder/MicDrop/pull/356) · `6a0f6b9a` | Saving one Android timeout could undo newer Windows edits. Numeric fields could reject a local decimal mark or discard punctuation before validation. | With the phone set to Spanish (Argentina), try Bluetooth recovery of `7,5` seconds. Open the connection dialog, change recovery on Windows, then edit only setup on the phone. Confirm both edits survive. A malformed port must leave the saved computer and paused session unchanged. |
| [#354](https://github.com/maskarauder/MicDrop/pull/354) · `e14ce463` | An older file with all 39 language names can lack fields needed to open offline help. | Check the actual APK, AAB and IPA against the source used to build each. Keep historical listing exports separate. |
| [#353](https://github.com/maskarauder/MicDrop/pull/353) · `2f18659e` | A queued Play, voice request or return of audio focus could resume to a different output after unplugging a selected headset. | Select a USB headset, pause and unplug it. Check the media card, choose an output and require a fresh Play. Repeat during a temporary interruption. Check the Android output-loss broadcast separately. |
| [#352](https://github.com/maskarauder/MicDrop/pull/352) · `e528abd8` | Public bug reports asked for diagnostics and both devices even for a failed desktop install. | Preview a desktop-only report and a duplex report. Keep logs private. |
| [#351](https://github.com/maskarauder/MicDrop/pull/351) · `cb350d00` | Opening the Unix host binary without arguments printed usage. The extracted files offered no guidance. | Extract the Linux or Mac tarball into a fresh folder. Follow the included README.txt to launch the desktop and check that the matching library is next to it. |
| [#350](https://github.com/maskarauder/MicDrop/pull/350) · `41f8062f` | Delayed Siri actions could override a newer Pause, Mute or playback-off choice. | Press Pause while a Siri Resume returns to the foreground. In a separate duplex test turn off playback or mute via Windows while Undeafen waits. Verify the latest choice survives activation and the next connection. |
| [#349](https://github.com/maskarauder/MicDrop/pull/349) · `8d91303b` | The editor could revive an unsent draft if it missed the display of a reported opt-out. It also suggested granting edit permission to view settings after reconnect. | Start an edit, have the phone report editing off and then on without a settings change, and confirm that Apply stays disabled until Reload. Repeat during recovery. After a reconnect, Reload should show read-only values without sending a command. |
| [#348](https://github.com/maskarauder/MicDrop/pull/348) · `af1ed2cc` | A larger mobile build number could let an older desktop version pass the release check. | Check a beta-to-stable upgrade, an older version with a higher build, and a mobile-only rebuild. Only the downgrade should fail. |

The Siri tests on #350 reproduced unwanted playback in six scenarios. The follow-up caught 22 failing assertions for delayed Undeafen. All 76 focused tests passed with substitute platform services, including a simulated Windows edit sent through the app’s actual phone controllers. The [latest iOS simulator run on #350](https://github.com/maskarauder/MicDrop/actions/runs/52677015910/job/163021688947) passed all 393 tests with no skips. A physical headset, Siri and audible output still need testing.

The desktop tests reproduced the obsolete hint and two cases where an explicit Apply could queue a pre-existing draft after editing was re-enabled. All 50 focused tests passed three times and once under the race detector. Both failures also reproduced with a GTK checkbox on a virtual display. With the fix, it returned to the reported value and stayed locked until Reload. The host can only act on transitions the phone reports.

The release tests caught eight regressions in version ordering and one number outside the desktop updater’s range. All 40 draft tests, six iPhone version tests and 13 transitions in the repository history passed. All five Mac packaging tests passed on Linux.

## Existing reviews

The following five PRs passed all 43 applicable GitHub checks. The 12 skipped jobs cover signing and publication. Each run tested its own revision. The [earlier evidence](https://github.com/wblakeseymour/MicDrop/tree/2324de3a771558fa95ced22bf6bff8d7d8fd7c05/docs/phone-store-follow-up) explains the original failures.

- [#343](https://github.com/maskarauder/MicDrop/pull/343) · `4bad5a1d` gives usable desktop actions before starting, while approving or removing a phone and after interrupted audio.
- [#344](https://github.com/maskarauder/MicDrop/pull/344) · `127af7a2` covers buyers who have v0.1.8. The QR can remain visible beside a request. Check IDs before approving.
- [#345](https://github.com/maskarauder/MicDrop/pull/345) · `952d4e1f` passed [390 iOS simulator tests](https://github.com/maskarauder/MicDrop/actions/runs/52640140229/job/162899629269) and [screenshot capture](https://github.com/maskarauder/MicDrop/actions/runs/52640140179/job/162899630610). Check VoiceOver on return from Control Center with an expired QR. Expect one notice, Connect disabled and no automatic reconnect to a saved computer.
- [#346](https://github.com/maskarauder/MicDrop/pull/346) · `69f00a68` cleans up a Windows test window that could leave a quit message on a reused thread.
- [#347](https://github.com/maskarauder/MicDrop/pull/347) · `b7d51153` passed [388 simulator tests](https://github.com/maskarauder/MicDrop/actions/runs/52638850658/job/162895306384). A separate fixture covered an artifact storage failure after verification. The job still reports that failure.

## Integration checks

All 16 reviews produced identical files in forward and reverse order on `90016956` (tree `5eee174c`). All 120 pairs applied both ways, including eight that touched the same files. An earlier snapshot (`1246942d`) passed 142 tests covering packaging, store listings, workflow conditions, artifacts and release metadata. The public issue form passed 11 offline checks.

The unchanged Go sources in `573a7a01` passed `go vet ./...` and all 16 Go packages with the race detector on Linux. The headless run passed 489 top-level tests and skipped nine. All 153 desktop tests passed on a private virtual display with the extra opt-out checks, including all eight skipped UI tests. The last skip checks behavior on unsupported platforms. Linux x64 is supported.

The new iPhone tests reproduced two mismatches after a partial save and six rejected timeout values before the fixes. The combined tree passed 739 portable Swift tests and 11 targeted app and store tests on Linux with substitute media services. The new alert still needs a visual check.

For each phone, an offline comparison ran 23,200 timeout inputs through the Swift or Kotlin parser. Both agreed with expected integer milliseconds and rejected invalid values across 20 fields and eight combinations of digits and decimal marks. Bounds and defaults matched the desktop test fixture. These checks do not exercise a real keyboard.

The combined Android sources passed 696 debug and 693 release unit tests with zero skips. The [Android 15 emulator task on #357](https://github.com/maskarauder/MicDrop/actions/runs/52686601390/job/163053101002) passed with the new activity recreation test and the existing screenshot class selected. Ten offline Gradle and screenshot tool tests passed. The [Android 15 emulator job on #356](https://github.com/maskarauder/MicDrop/actions/runs/52683173701/job/163041964860) passed. Lint reported 19 warnings and no errors. The debug APK, unsigned release APK and release AAB matched the same 39-language file. The [Android job on #354](https://github.com/maskarauder/MicDrop/actions/runs/52677922634/job/163024689826) separately verified the debug APK and release AAB. The [iPhone job on #354](https://github.com/maskarauder/MicDrop/actions/runs/52677922613/job/163024689178) verified the unsigned IPA and passed all 388 simulator tests. Physical device and signed iPhone package checks remain.

## Before calling a build maintenance-ready

1. Verify the chosen revision with the [development checks](../DEVELOPMENT.md). Confirm that a skipped test did not hide an untested platform. Run the [installer and portable upgrade checks](../WINDOWS_PACKAGE.md) against the last public package. Check pairing and settings preservation, launch, removal of old files and normal uninstall.
2. Use the [testing guide](../BETA_TESTING.md) on a real iPhone and Android phone. Start listening with the microphone off. Pair, hear desktop sound, lock the screen, pause, reconnect and stop. Check headset loss, interruption, network changes, explicit microphone consent and remote access separately. A simulator result cannot establish what a listener heard.
3. Keep [Mac hardware](../MACOS_DESKTOP.md), Android voice integration and [physical timing](../LATENCY.md) within the verified scope. Preserve the roadmap’s independent review requirement before broadening claims.
4. For each outcome record revision, OS, audio route, steps, expected behavior, observed result and any untested condition. Exclude pairing details, private recordings and identifying data. A new release still needs a version, build number, matching notes, the actual package checks and a maintainer decision.
