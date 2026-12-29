# MicDrop review order for December 29, 2026

Start with the changes that keep a listener connected and the microphone off. Review the desktop pairing changes together. **After #321 and #308, apply the [pairing hint fix](README.md)** before moving on. All three full review orders tested below produced the same files before that fix.

These are proposed checks for reviewers. Physical device, screen reader and store checks still need a person. The [shared handoff](https://github.com/maskarauder/MicDrop/pull/250#issuecomment-8131851640) has individual test cases.

## 1. Start with the host and network

[#341](https://github.com/maskarauder/MicDrop/pull/341) `f2ac255b` · [#322](https://github.com/maskarauder/MicDrop/pull/322) `b3f9c61d` · [#323](https://github.com/maskarauder/MicDrop/pull/323) `618ea789` · [#334](https://github.com/maskarauder/MicDrop/pull/334) `08f5b15d` · [#335](https://github.com/maskarauder/MicDrop/pull/335) `f3768504` · [#336](https://github.com/maskarauder/MicDrop/pull/336) `c792d177` · [#338](https://github.com/maskarauder/MicDrop/pull/338) `2bd79af7`

Run the relay test first. Then change Wi-Fi on a listening phone during a retry and press Stop once. Check the desktop gets a single usable report and the app can reconnect. Check the saved host audio choice after a rejected update.

## 2. Protect the listening choice

[#265](https://github.com/maskarauder/MicDrop/pull/265) `29c8593f` · [#318](https://github.com/maskarauder/MicDrop/pull/318) `bcf1537b` · [#327](https://github.com/maskarauder/MicDrop/pull/327) `54ae8dc3` · [#328](https://github.com/maskarauder/MicDrop/pull/328) `0eaa049f` · [#330](https://github.com/maskarauder/MicDrop/pull/330) `5add2f43` · [#333](https://github.com/maskarauder/MicDrop/pull/333) `275a568c` · [#320](https://github.com/maskarauder/MicDrop/pull/320) `ae1e4056`

Choose listening only. While approval is pending, issue a voice command and decline any new permission. The mic must stay off. Check the distinction between Pause and Deafen, then interrupt and resume. On iPhone, interrupt Bluetooth recovery. The old wait should clear from the lock screen and help while paused. The speaker warning must still appear when appropriate. Confirm that Stop clears stale voice state.

## 3. Exercise Android headset routing

[#319](https://github.com/maskarauder/MicDrop/pull/319) `2f756565` · [#337](https://github.com/maskarauder/MicDrop/pull/337) `95c7d114` · [#331](https://github.com/maskarauder/MicDrop/pull/331) `eadbca1d`

On Android, choose a headset before the first Nearby devices prompt. Remove and reconnect it while paused. Verify the selected route, the speaker setting and the behavior when a call has the microphone. Repeat with a wired headset.

## 4. Check host controls before adding the store tab

[#326](https://github.com/maskarauder/MicDrop/pull/326) `a6d14447` · [#312](https://github.com/maskarauder/MicDrop/pull/312) `8dad42c3` · [#329](https://github.com/maskarauder/MicDrop/pull/329) `2713113f` · [#324](https://github.com/maskarauder/MicDrop/pull/324) `e42ed5fb` · [#325](https://github.com/maskarauder/MicDrop/pull/325) `c750eab4` · [#332](https://github.com/maskarauder/MicDrop/pull/332) `93d526d9` · [#340](https://github.com/maskarauder/MicDrop/pull/340) `502e99a6` · [#321](https://github.com/maskarauder/MicDrop/pull/321) `0a8138c7` · [#308](https://github.com/maskarauder/MicDrop/pull/308) `ee3f8270`

Test a failed Start and Refresh using the keyboard. With no default output, refresh Audio. The picker should say the default was unavailable at the last refresh. Restore the output and refresh again. Check that microphone-only still works. Reorder four phones and check which phone is selected when changing mute. After a timed-out settings edit, reopen that phone while its values are missing. A new read-only report should show its fields. Re-enabling edits must still require Reload. Then test the two pairing changes together. Before accepting this group, apply the [small fix and regression test](README.md) and verify that Get phone app stops offering a disabled action while a decision is pending.

## 5. Repeat first setup on both phones

[#314](https://github.com/maskarauder/MicDrop/pull/314) `39afce8f` · [#315](https://github.com/maskarauder/MicDrop/pull/315) `08d8025f` · [#317](https://github.com/maskarauder/MicDrop/pull/317) `b1efdf38` · [#311](https://github.com/maskarauder/MicDrop/pull/311) `d95eb5eb` · [#316](https://github.com/maskarauder/MicDrop/pull/316) `f17f8a4f` · [#339](https://github.com/maskarauder/MicDrop/pull/339) `307dff93`

Pair A, start pairing B and cancel. Verify that Reconnect names A. Let a ready pairing QR expire with VoiceOver or TalkBack enabled. Listen for one instruction to get a new code. An unrelated alert should keep its place. On Android, try it with Connection collapsed and again behind a system dialog. Clear or replace the code before returning and check that the old instruction stays gone. Try the smallest phone layout with large text, a screen reader, a new approval ID and a long translated guide name. On Android, try Arabic help on a Spanish phone. Listen for both parts of the first language option in TalkBack and check that the text wraps. Install both Android builds and verify the free one is labeled MicDrop Dev.

## 6. Verify the release materials last

[#342](https://github.com/maskarauder/MicDrop/pull/342) `eef7620f` · [#310](https://github.com/maskarauder/MicDrop/pull/310) `39ad553b` · [#309](https://github.com/maskarauder/MicDrop/pull/309) `205effad` · [#313](https://github.com/maskarauder/MicDrop/pull/313) `b61c09af`

Check the translated guides inside the actual package before exporting store copy. Try a package missing the English fallback and a package missing a single sharing label. Neither should export a description. Match the microphone explanation to the permission prompt. Follow both Windows download choices. Check the terminal commands from the parent of each extracted Mac and Linux host folder. On Linux, add the menu launcher, move the extracted folder and add it again. Check that the menu now opens the new copy. On Mac and Linux, quit the previous version before testing an upgrade. Read the English and Spanish store descriptions. Confirm listeners understand that the picture stays on the computer, its speakers may still play and other sounds on the same output can reach everyone. Confirm the Android Connect shortcut asks for a tap and the iPhone shortcut requires authentication. Check the public release before advertising any proposed feature.

## What the merge check covers

Based on [upstream 6568709b](https://github.com/maskarauder/MicDrop/commit/6568709b83fbf9c5431e0cf5e26ba077d3067a53). Each of the 36 revisions was combined with that base locally. All 630 pairs merged in both directions and returned the same tree for each pair. Of these, 106 pairs touched at least one common file. The largest overlap was 13 files between #308 and #324. Eight proposals touch the Windows interface and eight touch Android’s main activity.

The full queue produced the same tree in ascending, descending and suggested review order. The follow-up applied to the two relevant proposals alone, after group 4, and after all 36. Groups 5 and 6 gave the same final files whether the fix came before or after them. No preview merge was pushed. Repeat the checks if any revision or the base changes.

A clean merge can still combine two correct changes into a misleading instruction. For example, when an approval is pending, the pairing button is disabled but the store tab could still tell the user to tap it. The follow-up covers that interaction.
