# Use your phone as a microphone in Google Meet on Windows

[Windows download](https://github.com/maskarauder/MicDrop/releases/latest) · [iPhone](https://apps.apple.com/us/app/micdrop-audio/id6834570593) · [Android](https://play.google.com/store/apps/details?id=com.maskarauder.micdrop) · [Español rioplatense](meet-es-AR.md)

Have a webcam and a good pair of headphones but no desk mic? Keep both on
the PC. Put one phone near you, open MicDrop on it and join Meet only on
the computer. You can check the sound before anyone else hears it.

**What you need.** Windows 11 x64 and a phone on the same local network.
Use an iPhone with iOS 17+ or an Android 12+ arm64 phone. The PC can use Ethernet. The
Windows app and [Android developer APK](https://github.com/maskarauder/MicDrop#download--quick-start)
are free. The phone store apps are separate one-time purchases at local
prices. This setup needs a separate virtual audio cable. If you only need
to dial in, first check [Google's phone option](https://support.google.com/meet/answer/9518557?hl=en).

## Where each end of the cable goes

| App | Setting | Choose |
| --- | --- | --- |
| MicDrop on the PC | Phone microphone destination | **CABLE Input** |
| Meet on the PC | Microphone | **CABLE Output** |
| Meet on the PC | Speaker | Your PC headphones |

1. **Set up Windows.** Close other apps using the mic. If the host is
   running, warn listeners and click **Stop host**. This disconnects everyone.
   Follow the [Windows cable setup](https://github.com/wblakeseymour/MicDrop/blob/2f29d03f6149179e104eaea2af32a1317dabe4bd/docs/VIRTUAL_AUDIO_CABLE.md#windows-11).
   With VB-CABLE, click **Refresh devices** and use the table above. Keep
   your headphones as the Windows output and MicDrop's **Desktop audio source**.
   Leave input monitoring off. Pick **Connection → LAN adapter**, select your
   home network, click **Save settings** and then **Start host**.
2. **Connect the phone.** Turn **Send microphone** on and **Play desktop audio**
   off. Tap **Reconnect** if already paired. Otherwise choose **Phones → Pair a phone**
   on the PC, tap **Scan pairing QR** in MicDrop, scan the private code and tap
   **Connect**. Approve on the PC only if both IDs match. If paired but idle,
   tap **Reconnect**. Allow microphone access when prompted. Keep MicDrop open.
   Your voice now goes to the PC.
3. **Check before joining.** In [Meet's preview](https://support.google.com/meet/answer/10409699?hl=en),
   open **More options → Settings → Audio** and choose the two Meet devices
   above. Allow mic access and enable the mic. In the preview choose
   **Speaker → Test speakers**. You should hear it only in your headphones.

**Which mic is live?** Count aloud. Turn **Send microphone** off on the phone.
When the switch is available again, turn it back on. The Meet bar should stop
following your voice, then start again. If it follows you throughout, check
for the laptop mic. If it's flat, check [Meet's microphone permission](https://support.google.com/meet/answer/10620276?hl=en)
and both cable settings. Fix any echo before joining. Wi-Fi can add delay.

**When you finish.** Muting in Meet can leave your voice going to the PC.
Tap **Stop** on the phone. For listening only next time, turn **Play desktop audio**
on and **Send microphone** off before reconnecting.
