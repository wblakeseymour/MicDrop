# MicDrop handoff for December 29

The maintainer merged [36 changes](https://github.com/maskarauder/MicDrop/compare/6568709b...90016956). [Main at 90016956](https://github.com/maskarauder/MicDrop/commit/900169566b09a5e6c6082905e018e341e94e16c7) exactly matches the source tree tested in three orders. The [main build](https://github.com/maskarauder/MicDrop/actions/runs/52634156935) passed nine jobs, with Play publication skipped. The [public download](https://github.com/maskarauder/MicDrop/releases/tag/v0.1.8) is still v0.1.8 as of this check.

[Full device checklist](REVIEW_ORDER.md) · [Live reviews](https://github.com/maskarauder/MicDrop/pulls) · [Shared test and marketing notes](https://github.com/maskarauder/MicDrop/pull/250#issuecomment-8131851640)

## Review these together

Start with the Windows test fix and the simulator workflow. They address two separate failures observed on the iPhone change. Then test the installation path, from finding the phone app through the first sound.

| Change | Why it matters | How to check |
| --- | --- | --- |
| [#346 · Windows test cleanup](https://github.com/maskarauder/MicDrop/pull/346) at `69f00a68` | A foreground test fixture could leave a quit request for the next test on the same thread. | Run the focused test repeatedly, then the Windows group. Details below. |
| [#347 · Keep simulator coverage](https://github.com/maskarauder/MicDrop/pull/347) at `b7d51153` | A failure saving a verified IPA used to skip simulator checks. | A storage failure should still fail the job. Tests should run after successful verification, except on cancellation or a manual compile-only run. |
| [#344 · Public setup](https://github.com/maskarauder/MicDrop/pull/344) at `127af7a2` | The download lacks the new store tab. The QR can stay visible beside a request. Both v0.1.8 Android icons can read MicDrop. | Use the [updated instructions](https://github.com/wblakeseymour/MicDrop/blob/127af7a206bbcab2d8f9fa9c1444ce1ca0eaf4de/README.md#setup-in-4-steps) alongside a released desktop app. Verify store links and the ID check. |
| [#343 · Desktop hints](https://github.com/maskarauder/MicDrop/pull/343) at `4bad5a1d` | First start needs a network adapter. The next action also depends on pairing, phone removal and interruptions. | Open Get phone app in a fresh profile. Check the adapter hint, wait for a pending decision or removal to finish and try resuming a paused phone. |
| [#345 · iPhone expiry](https://github.com/maskarauder/MicDrop/pull/345) at `952d4e1f` | An expiry notice could finish before the user closed Control Center. | With VoiceOver on, cover the app through QR expiry. Expect one notice on return and no enabled Connect. Returning a second time should be quiet. A delayed tap must leave the saved computer untouched. |

**The old pairing patch is superseded.** #343 includes the waiting instructions needed after #308 and #321 came together. Leave `store-guidance.patch` in this folder as historical evidence. Do not apply it again.

## What happened on the first iPhone revision

- The [Windows job](https://github.com/maskarauder/MicDrop/actions/runs/52635922209/job/162885523692) lost two windows before reading their status controls. The PR only changed Swift files. A controlled Windows replay reproduced both errors by keeping the thread and delaying the quit with another message. With #346, both tests passed twice under those conditions. The smaller regression failed five of five times before the fix and passed 20 of 20 afterward. All 17 Windows tests passed both on #346 and on the combined desktop source, using isolated windows with simulated startup and tray integration. The [#346 Windows job](https://github.com/maskarauder/MicDrop/actions/runs/52637596054/job/162891085734) also passed. The original runner did not log its message queue.
- The [iPhone job](https://github.com/maskarauder/MicDrop/actions/runs/52635922219/job/162885523297) built and verified the unsigned app, then the runner could not resolve a GitHub Actions host while saving the IPA. The Apple simulator suite was **skipped**. A successful run on the workflow branch alone cannot validate #345. Verify the iPhone change with the workflow fix present and a working runner. The [subsequent commit](https://github.com/maskarauder/MicDrop/pull/345/commits/952d4e1ff2f1ac4a683292ae3d40142d110002d8) adds a test of delayed Connect with a previously paired microphone setup. Check the [latest iPhone job](https://github.com/maskarauder/MicDrop/actions/runs/52640140229/job/162899629269) for its own simulator results.

## Local integration results

The five branches touch 15 distinct files. The ten pairs combined in either order without conflict. Both full orders on `90016956` produced tree `64ca6775`. The trial merges stayed local.

- Go vet and shuffled race tests passed in 16 packages. The Linux desktop passed 150 tests on an isolated display.
- The portable iPhone library passed 738 tests. Swift formatting and parsing passed. The combined view model passed 67 tests with stand-ins for Apple frameworks. Two assertions had reproduced the inactive-scene notice before the fix.
- The combined workflow and packaging checks passed 10 workflow, 36 bundle, 14 artifact and 37 draft release tests. A separate local check exercised 192 workflow combinations. The installation review checked 125 local references.
- The earlier combined Android build passed 689 debug and 686 release tests. It included 39 setup guides. No new Android code appears in these five reviews. The public release has seven built-in guides. Retest actual release packages before changing the store descriptions.

## Check first sound and sales separately

Use a short spoken file on Windows. Keep the phone microphone off, compare the request IDs, pause the PC player in mid-sentence and resume. Then pause on the phone while the PC player keeps advancing. A locally generated click checks phone output. A host probe tone skips Windows capture. Neither alone confirms that the intended Windows app is audible. Physical phone, headset and screen reader checks remain open.

[Indie Apps](https://indie-apps.com/apps/micdrop-audio-570593) directs readers to the iPhone store. [Open Source Play Store](https://opensourceplaystore.com/app/micdrop/) features the free Android developer build, which needs manual updates. [OSSDrop](https://github.com/OSSDrop/OSSDrop/pull/292#issuecomment-8197107044) scheduled December 31 at 7 AM Mountain. Avoid duplicate submissions. Keep community entries free and separate from paid store purchase counts. Compare first-time purchases and store visitors in the [offline release worksheet](https://github.com/wblakeseymour/MicDrop/tree/f44de04bddb2642f8c7a49b7a0ac858c733cd820/docs/release-check) when the store reports are available. Downloads of the free host or developer app do not establish sales.

## Pairing test sequence

1. With a pairing request pending, choose Approve or Reject and open Get phone app before the host replies.
   The tab should show that the decision is pending.
2. Remove a saved phone. The tab should show that removal is pending. Closing a code can happen
   before the phone list changes. During that interval, Pair a phone is still disabled.
3. Let the host confirm its updated list. Check that the pairing instructions return,
   the tab keeps focus and the hint contains no phone name, key, request ID or link.
