# MicDrop maintenance review

[Open changes](https://github.com/maskarauder/MicDrop/pulls) · [Shipping build](https://github.com/maskarauder/MicDrop/releases/tag/v0.1.8) · [Release process](../RELEASING.md) · [Roadmap](../ROADMAP.md) · [Device checks](https://github.com/wblakeseymour/MicDrop/blob/2324de3a771558fa95ced22bf6bff8d7d8fd7c05/docs/phone-store-follow-up/REVIEW_ORDER.md)

**December 30, 2026, 03:56 UTC.** The maintainer merged [36 proposals](https://github.com/maskarauder/MicDrop/compare/6568709b...90016956) into [main](https://github.com/maskarauder/MicDrop/commit/900169566b09a5e6c6082905e018e341e94e16c7). The [main build](https://github.com/maskarauder/MicDrop/actions/runs/52634156935) passed. The public GitHub release remains v0.1.8. The changes below are under review. Treat the linked PR checks as the live record.

## New findings

| Review | What went wrong | What to verify |
| --- | --- | --- |
| [#351](https://github.com/maskarauder/MicDrop/pull/351) · `cb350d00` | Opening the Unix host binary without arguments printed usage. The extracted files offered no guidance. | Extract the Linux or Mac tarball into a fresh folder. Follow the included README.txt to launch the desktop and check that the matching library is next to it. |
| [#350](https://github.com/maskarauder/MicDrop/pull/350) · `9dfd978c` | A delayed Siri Resume or Connect could restart audio after a listener pressed Pause. | On iPhone, interrupt listen-only playback. Request Resume and press Pause while MicDrop returns to the foreground. It should stay quiet. Ask again and expect one reconnect. |
| [#349](https://github.com/maskarauder/MicDrop/pull/349) · `d82b82bd` | After a phone reconnected, the settings editor hid the previous session's fields and suggested granting edit permission. | Leave phone editing off. Open Device settings, pause and resume. Wait for a fresh report. Choose Reload to see the read-only values. The phone should receive no command. |
| [#348](https://github.com/maskarauder/MicDrop/pull/348) · `af1ed2cc` | A larger mobile build number could let an older desktop version pass the release check. | Check a beta-to-stable upgrade, an older version with a higher build, and a mobile-only rebuild. Only the downgrade should fail. |

The iPhone regression reproduced unwanted playback dispatch in six scenarios. All 35 playback and 33 voice controller tests passed using substitutes for Apple frameworks. A physical headset, Siri and audible output still need testing.

The desktop regression reproduced the obsolete hint. All 48 focused tests passed three times and once under the Go race detector with simulated phone events. The release tests caught eight regressions in version ordering and one number outside the desktop updater’s range. All 40 draft tests, six iPhone version tests and 13 transitions in the repository history passed. Four Mac packaging tests passed on Windows, where one symlink test was skipped.

## Existing reviews

The following five PRs passed all 43 applicable GitHub checks. The 12 skipped jobs cover signing and publication. Each run tested its own revision. The [earlier evidence](https://github.com/wblakeseymour/MicDrop/tree/2324de3a771558fa95ced22bf6bff8d7d8fd7c05/docs/phone-store-follow-up) explains the original failures.

- [#343](https://github.com/maskarauder/MicDrop/pull/343) · `4bad5a1d` gives usable desktop actions before starting, while approving or removing a phone and after interrupted audio.
- [#344](https://github.com/maskarauder/MicDrop/pull/344) · `127af7a2` covers buyers who have v0.1.8. The QR can remain visible beside a request. Check IDs before approving.
- [#345](https://github.com/maskarauder/MicDrop/pull/345) · `952d4e1f` passed [390 iOS simulator tests](https://github.com/maskarauder/MicDrop/actions/runs/52640140229/job/162899629269) and [screenshot capture](https://github.com/maskarauder/MicDrop/actions/runs/52640140179/job/162899630610). Check VoiceOver on return from Control Center with an expired QR. Expect one notice, Connect disabled and no automatic reconnect to a saved computer.
- [#346](https://github.com/maskarauder/MicDrop/pull/346) · `69f00a68` cleans up a Windows test window that could leave a quit message on a reused thread.
- [#347](https://github.com/maskarauder/MicDrop/pull/347) · `b7d51153` passed [388 simulator tests](https://github.com/maskarauder/MicDrop/actions/runs/52638850658/job/162895306384). A separate fixture covered an artifact storage failure after verification. The job still reports that failure.

## Integration checks

All nine reviews produced identical files in forward and reverse order on `90016956` (tree `b51bffcf`). All 36 pairs applied both ways, including the two overlapping guide edits. A Linux run on this combined snapshot passed 140 tests covering packaging, store listings, workflow conditions, artifacts and release metadata. Synthetic Mac and Linux archives both repacked byte for byte. Run the native apps with actual devices before drawing conclusions about audio.

## Before calling a build maintenance-ready

1. Verify the chosen revision with the [development checks](../DEVELOPMENT.md). Confirm that a skipped test did not hide an untested platform. Run the [installer and portable upgrade checks](../WINDOWS_PACKAGE.md) against the last public package. Check pairing and settings preservation, launch, removal of old files and normal uninstall.
2. Use the [testing guide](../BETA_TESTING.md) on a real iPhone and Android phone. Start listening with the microphone off. Pair, hear desktop sound, lock the screen, pause, reconnect and stop. Check headset loss, interruption, network changes, explicit microphone consent and remote access separately. A simulator result cannot establish what a listener heard.
3. Keep [Mac hardware](../MACOS_DESKTOP.md), Android voice integration and [physical timing](../LATENCY.md) within the verified scope. Preserve the roadmap’s independent review requirement before broadening claims.
4. For each outcome record revision, OS, audio route, steps, expected behavior, observed result and any untested condition. Exclude pairing details, private recordings and identifying data. A new release still needs a version, build number, matching notes, the actual package checks and a maintainer decision.
