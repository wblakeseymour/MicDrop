# MicDrop · 简体中文

## 用手机听电脑声音

1. 在 Windows 11 x64 电脑上安装免费的 MicDrop 桌面应用。手机连上家里的 Wi-Fi。电脑也可以用网线接入同一局域网。

2. 在电脑的 Audio → Desktop audio source 中选择正在播放声音的设备，在 Connection → LAN adapter 中选择家庭网络对应的网卡。依次点击 Save settings、Start host，再打开 Phones → Pair a phone。

3. 在手机上开启 Play desktop audio，保持 Send microphone 关闭。点按 Scan pairing QR，扫码后点按 Connect。用 iPhone 时，请允许访问本地网络。只有两边显示的请求 ID 一致时，才在电脑上点击 Approve。

4. 先调低手机音量，再在电脑上播放音频。最多可连接 4 部手机，每加一部都要生成新的二维码。各部手机可能有时差，建议戴耳机收听。

没声音？检查手机的媒体音量和音频输出。在电脑上选中这部手机，如果看到 Undeafen，点击它恢复声音。二维码过期后，重新打开 Phones → Pair a phone。

## 把手机当作电脑麦克风

只听电脑声音无需安装虚拟音频线。要把声音传给 Windows 上的应用，请另行安装虚拟音频线。戴上耳机可避免啸叫。

如果电脑端正在运行主机服务，先点击 Stop host。这会断开所有手机的连接。在 Audio → Phone microphone destination 中选择虚拟音频线的播放设备（使用 VB-CABLE 时选 CABLE Input）。点击 Save settings，再点击 Start host。

在聊天或录音应用中，把另一端（CABLE Output）选为麦克风。保持输入监听关闭。

在已配对的手机上，如果还连着电脑，先点按 Stop。开启 Send microphone，点按 Reconnect 并允许使用麦克风。说几句话，观察电脑应用里的输入电平。如果没有变化，在电脑上选中这部手机，看看是否显示 Unmute。

只有希望别人听到你的声音时才点击 Unmute。电脑会把所有正在传声且未静音的手机麦克风混合为一路输入。点按手机上的 Stop 即可结束传输。
