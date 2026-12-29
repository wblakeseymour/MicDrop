# Use your phone as a mic for Steam voice chat on Windows

[Windows download](https://github.com/maskarauder/MicDrop/releases/latest) · [Android](https://play.google.com/store/apps/details?id=com.maskarauder.micdrop) · [iPhone](https://apps.apple.com/us/app/micdrop-audio/id6834570593) · [Español rioplatense](steam-es-AR.md)

Your headphones work, but the headset mic broke. Keep the headphones plugged
into the PC so the game sound takes its usual path. Put the phone near you
and use MicDrop for your voice. Your voice travels over Wi-Fi and can have some
delay. Try Steam’s mic test before joining a chat.

**Check before buying.** You need Windows 11 x64, an Android 12+ arm64 phone
or an iPhone with iOS 17+, and a separate virtual audio cable on the PC.
Use the same home network. The PC can be on Ethernet. The Windows app and
[developer builds](https://github.com/maskarauder/MicDrop#download--quick-start)
are free. The iPhone developer build needs signing. Each phone store charges
once at its local price.

## Route your voice to Steam

With [VB-CABLE](https://vb-audio.com/Cable/), your voice goes **into** the cable
from MicDrop and comes **out** in Steam. Leave Windows monitoring off.

| Where | Setting | Choose |
| --- | --- | --- |
| MicDrop on the PC | Phone microphone destination | **CABLE Input** |
| Steam voice chat | Input | **CABLE Output** |
| Steam voice chat | Output | Your PC headphones |

1. **Set up the PC.** Close apps that might use your mic. If you need to stop
   the host to change devices, warn other listeners first. **Stop host**
   disconnects everyone. Follow the [Windows cable steps](https://github.com/maskarauder/MicDrop/blob/v0.1.8/docs/VIRTUAL_AUDIO_CABLE.md#windows-11).
   In **Audio**, click **Refresh devices**. Select your headphones for
   **Desktop audio source** and the cable destination above. Choose your
   home **LAN adapter** in **Connection**. Click **Save settings**, then **Start host**.
2. **Connect the phone.** If it’s already connected, tap **Stop** first.
   Turn on **Microphone → Send microphone**, then turn off
   **Audio output → Play desktop audio**. Allow mic access when prompted
   and, on iPhone, allow local network access. For a paired PC, tap **Reconnect**.
   For first use, open **Phones → Pair a phone** on the PC. On the phone,
   tap **Connection setup → Scan pairing QR**, scan that private code and tap **Connect**. Keep the
   app open. Approve on the PC only if the IDs match. If paired but idle,
   tap **Reconnect**. Your voice can now reach the PC.
3. **Check Steam.** Test with only your phone sending audio. The PC mixes
   all active phone mics. Open **Friends & Chat → gear → Voice**. Pick the
   [input and output devices](https://help.steampowered.com/en/faqs/view/1E45-57ED-9153-7EF4)
   in the table. Turn your headphone volume down, click
   [Start Microphone Test](https://help.steampowered.com/en/faqs/view/7DD6-C783-D141-A720)
   and count aloud. If it’s silent, check whether your phone is muted in
   MicDrop on the PC. Click **Unmute** for that phone when you’re ready.

## Is Steam using the laptop mic?

Turn **Send microphone** off. After a short delay you should stop hearing
your voice in the test. If you still hear it, check that Steam lists
**CABLE Output** as its input. Switch the phone mic back on when the control
is available and try again. End the test before joining.

**Steam works, but my teammates can’t hear me in the game.** Check the game’s own voice input
and push-to-talk key. The game may select a different device when it opens.
This setup covers Steam voice chat. Individual games vary.

**When you finish**, tap **Stop** on the phone. Releasing a push-to-talk
key or leaving Steam chat can still leave the phone sending audio to the PC.
