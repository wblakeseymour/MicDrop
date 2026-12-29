# Check a podcast edit on the headphones your listeners use

[Free Windows host](https://github.com/maskarauder/MicDrop/releases/latest) · [iPhone](https://apps.apple.com/us/app/micdrop-audio/id6834570593) · [Android](https://play.google.com/store/apps/details?id=com.maskarauder.micdrop) · [Español rioplatense](mezcla-es-AR.md)

Can you hear the first word after the intro music fades? Loop that transition on your PC.
Listen on your earbuds while a cohost listens on theirs. Adjust the music in your editor
and play the same section again. Neither of you needs a new file for every edit.

**What you need.** Use Windows 11 x64 and the same local network for the PC and phones.
The PC can use Ethernet. Each phone needs MicDrop for iOS 17+ or Android 12+ arm64.
The phone stores charge once at the local price. The desktop app and
[developer builds](https://github.com/maskarauder/MicDrop#download--quick-start) are free.
Listening needs no mic permission or extra audio driver.

## Hear the first edit

1. Play the edit through your normal Windows output. In MicDrop on the PC, select that
   output under **Audio**. Use headphones on the PC if the speakers would disturb others.
   Everyone can hear other sounds on that output too, so silence private notifications first.
2. In **Connection**, choose the adapter for your local network. Click **Save settings**
   and **Start host**. Under **Phones**, choose **Pair a phone**.
3. Put on headphones and start with low phone volume. Leave **Play desktop audio** on
   and **Send microphone** off. In the phone app, tap **Scan pairing QR**, scan the
   private code on the PC and tap **Connect**. Approve on the PC only if both request
   IDs match. If paired but idle, tap **Reconnect**.
4. For a cohost, leave the first phone connected and create a fresh pairing code for
   the second. Up to four phones can listen. Each person sets their own volume.

**Try three passes.** Listen for a word masked by music, a cut that clips a breath,
then a jump in level between speakers. Compare notes by phrase. Phones buffer independently
and Bluetooth adds delay. Use the PC for timing decisions and synchronized monitoring.

**The editor is silent but other PC audio works.** Check whether the editor uses an
exclusive output or ASIO. Try shared Windows playback on the selected output, or play
a short export in a regular media player. MicDrop uses
[shared Windows audio](https://github.com/maskarauder/MicDrop/blob/6568709b/docs/PLATFORM_AUDIO.md#windows-host).

## Check which microphone Audacity hears

Does the meter move even after you stop MicDrop? Audacity might be using
your laptop mic. Try this with one phone and your call and streaming apps
closed. Your voice goes to the PC during the check. You can leave Record off.

1. Finish listening first. **Stop host** disconnects all phones. Follow the
   [Windows cable setup](https://github.com/wblakeseymour/MicDrop/blob/2f29d03f6149179e104eaea2af32a1317dabe4bd/docs/VIRTUAL_AUDIO_CABLE.md#windows-11).
   With VB-CABLE, MicDrop sends to **CABLE Input**. Under **Audio setup** in
   Audacity, choose **CABLE Output** for recording and headphones for playback.
2. In Audacity 4, click the toolbar microphone. Enable **Show mic metering when
   not recording** and leave input monitoring off. In 3.7, right-click the
   recording meter and choose **Enable Silent Monitoring**. Keep audible
   monitoring off. [See both menus and troubleshooting steps](https://github.com/wblakeseymour/MicDrop/blob/2f29d03f6149179e104eaea2af32a1317dabe4bd/docs/VIRTUAL_AUDIO_CABLE.md#check-your-phone-mic-in-audacity-without-recording).
3. On your phone, enable **Send microphone**, turn **Play desktop audio** off
   and tap **Reconnect**. Allow access if prompted. Count aloud with MicDrop
   open. Turn **Send microphone** off. Once the switch is available again,
   turn it on. Tap **Stop**. The bars should fall, return and fall again.
   Restore your previous settings, including the mic choice on your phone.

## Optional voice notes in OBS

Finish the listening session first. **Stop host** disconnects everyone. Follow the
[Windows virtual cable guide](https://github.com/maskarauder/MicDrop/blob/6568709b/docs/VIRTUAL_AUDIO_CABLE.md#windows-11)
to install a separate cable and refresh the device list. With VB-CABLE, choose **CABLE Input**
as MicDrop’s **Phone microphone destination** and **CABLE Output** as the mic in OBS.
Keep normal PC playback on a different device and turn off input monitoring to avoid feedback.

Start the host again. On the phone, enable **Send microphone**, reconnect, and allow
access if prompted. Check the OBS meter privately before recording. Tap **Stop** on the
phone when finished. OBS handles recording. All unmuted phones feed one mix, so this
setup cannot give you a separate track per speaker.

[Pairing and listening help](https://github.com/maskarauder/MicDrop/blob/6568709b/docs/SHARE_PC_AUDIO.md) · [Video and setup cards](README.md)
