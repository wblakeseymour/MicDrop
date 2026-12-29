# Hear the Adobe Media Encoder finish chime on your phone

[Windows download](https://github.com/maskarauder/MicDrop/releases/latest) · [Android](https://play.google.com/store/apps/details?id=com.maskarauder.micdrop) · [iPhone](https://apps.apple.com/us/app/micdrop-audio/id6834570593) · [Español rioplatense](media-encoder-es-AR.md)

You’ve queued a long export. Connect your earbuds to the phone and listen
for the chime with your phone locked. MicDrop streams the sound from a
Windows output over your home network. The PC needs to stay awake.

**Try this on the PC before you buy anything.** In Adobe Media Encoder, open
[Edit → Preferences → General](https://helpx.adobe.com/media-encoder/desktop/encoding-quick-start-and-basics/preferences.html) and turn on
**Play chime when finished encoding**. Put one short test clip in an empty
queue and run it. Listen for the sound when the queue finishes. Adobe plays
[a different sound for errors](https://helpx.adobe.com/media-encoder/desktop/encoding-and-exporting/encode-export-video-audio.html). Check the status of each job on the PC.

## Send the sound to your earbuds

You’ll need Windows 11 x64 and an iPhone with iOS 17+ or an Android 12+
arm64 phone. The Windows app and [developer builds](https://github.com/maskarauder/MicDrop#download--quick-start)
are free. The iPhone developer build needs signing. The phone apps are a
one-time purchase in each store at the local price. Leave the mic off. Listening
works without a virtual cable or microphone permission.

1. **Pick the output you just heard.** If you need to change a running host,
   warn other listeners first. **Stop host** disconnects everyone. In MicDrop
   on the PC, choose the output under **Audio → Desktop audio source**.
   In **Connection**, select your home **LAN adapter**. Click **Save settings**,
   then **Start host**. If Windows asks for network access, follow the
   [Windows setup guide](https://github.com/maskarauder/MicDrop/blob/v0.1.8/docs/WINDOWS_DESKTOP.md#start-without-a-console).
2. **Connect over home Wi-Fi.** The PC can use Ethernet. If the phone is
   already streaming, tap **Stop** first. Turn on **Audio output → Play desktop audio**
   and leave **Microphone → Send microphone** off. Allow local network access on iPhone.
   For a saved PC, tap **Reconnect**. For a new phone, choose **Phones → Pair a phone**
   on the PC. On the phone, tap **Connection setup → Scan pairing QR**. Scan the private
   code and tap **Connect**. Approve on the PC only if the IDs match. If paired but
   idle, tap **Reconnect**.
3. **Try a second short export.** Start with the phone volume low. Lock the
   phone and listen in the next room. If you hear the chime, try your long
   queue. Tap **Stop** on the phone when you’re done.

## If you miss the chime

| What you hear | What to check |
| --- | --- |
| Silence on the PC too | Check the chime setting and Windows volume mixer. A silent banner has no audio to send. |
| Other PC audio on the phone | Check which Windows output plays the chime. A browser and an editor can use different devices. |
| Sound only with the phone unlocked | Try a longer test with the screen locked. On Android, check [background playback settings](https://github.com/maskarauder/MicDrop/blob/v0.1.8/docs/BETA_TESTING.md#background-battery-and-permission-settings). |

Other sounds on the same output can reach everyone listening. The PC speakers
may still play. A call or a Wi-Fi drop can hide a short sound. MicDrop can’t
track the queue or replay a missed alert. Keep checking the PC for important jobs.
