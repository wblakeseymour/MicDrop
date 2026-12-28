<p lang="zh-Hans" dir="ltr"><a href="../README.md">语言</a> · 简体中文</p>

<h1 lang="zh-Hans" dir="ltr"><span dir="ltr">MicDrop</span> · 用手机听电脑声音</h1>

<p lang="zh-Hans" dir="ltr">电脑上的课程还在继续，你却得离开书桌？把耳机连到手机，在家里的 Wi-Fi 下继续听。手机锁屏后也能播放。</p>

<p lang="zh-Hans" dir="ltr">电脑版免费。手机版在应用商店购买，只需付费一次。</p>

<ul dir="ltr"><li><a href="https://github.com/maskarauder/MicDrop/releases/download/v0.1.8/MicDrop-0.1.8-windows-x64-setup.exe">Windows 11 x64 · .exe · 0.1.8</a></li> <li><a href="https://play.google.com/store/apps/details?id=com.maskarauder.micdrop">Google Play · Android 12+ arm64</a></li> <li><a href="https://apps.apple.com/app/id6834570593">App Store · iPhone iOS 17+</a></li></ul>

<ol lang="zh-Hans" dir="ltr"><li>在 Windows 11 x64 电脑上安装免费的 MicDrop 桌面应用。手机连上家里的 Wi-Fi。电脑也可以用网线接入同一局域网。</li><li>在电脑的 <strong dir="ltr" lang="en">Audio → Desktop audio source</strong> 中选择正在播放声音的设备，在 <strong dir="ltr" lang="en">Connection → LAN adapter</strong> 中选择家庭网络对应的网卡。依次点击 <strong dir="ltr" lang="en">Save settings</strong>、<strong dir="ltr" lang="en">Start host</strong>，再打开 <strong dir="ltr" lang="en">Phones → Pair a phone</strong>。</li><li>在手机上开启 <strong dir="ltr" lang="en">Audio output → Play desktop audio</strong>，保持 <strong dir="ltr" lang="en">Microphone → Send microphone</strong> 关闭。点按 <strong dir="ltr" lang="en">Connection setup → Scan pairing QR</strong>，扫码后点按 <strong dir="ltr" lang="en">Connect</strong>。用 iPhone 时，请允许访问本地网络。只有两边显示的请求 ID 一致时，才在电脑上点击 <strong dir="ltr" lang="en">Approve</strong>。<p lang="zh-Hans" dir="ltr">点按 <strong dir="ltr" lang="en">Reconnect</strong> 后，手机可能会立即开始发送麦克风的声音。如果只想听电脑声音，已连接时请先点按 <strong dir="ltr" lang="en">Stop</strong>，然后在重新连接前关闭 <strong dir="ltr" lang="en">Send microphone</strong>。</p><p lang="zh-Hans" dir="ltr">按钮上的文字是英文。如果手机已配对但当前未连接电脑，请点按 <strong dir="ltr" lang="en">Reconnect</strong>。</p></li><li>别让电脑进入睡眠模式。电脑扬声器可能仍会发声。所有收听的人都能听到同一输出设备播放的其他声音。<p lang="zh-Hans" dir="ltr">先调低手机音量，再在电脑上播放音频。最多可连接 4 部手机，每加一部都要生成新的二维码。各部手机可能有时差，建议戴耳机收听。</p></li></ol>

<p lang="zh-Hans" dir="ltr">没声音？检查手机的媒体音量和音频输出。在电脑上选中这部手机，如果看到 <strong dir="ltr" lang="en">Undeafen</strong>，点击它恢复声音。二维码过期后，重新打开 <strong dir="ltr" lang="en">Phones → Pair a phone</strong>。</p>

<h2 lang="zh-Hans" dir="ltr">把手机当作电脑麦克风</h2>

<p lang="zh-Hans" dir="ltr">只听电脑声音无需安装虚拟音频线。要把声音传给 Windows 上的应用，请另行安装虚拟音频线。戴上耳机可避免啸叫。</p>

<p lang="zh-Hans" dir="ltr">如果电脑端正在运行主机服务，先点击 <strong dir="ltr" lang="en">Stop host</strong>。这会断开所有手机的连接。在 <strong dir="ltr" lang="en">Audio → Phone microphone destination</strong> 中选择虚拟音频线的播放设备（使用 VB-CABLE 时选 <strong dir="ltr" lang="en">CABLE Input</strong>）。点击 <strong dir="ltr" lang="en">Save settings</strong>，再点击 <strong dir="ltr" lang="en">Start host</strong>。</p>

<p lang="zh-Hans" dir="ltr">找不到 <strong dir="ltr" lang="en">CABLE Input</strong>？如果主机服务正在运行，先点击 <strong dir="ltr" lang="en">Stop host</strong>。然后点击 <strong dir="ltr" lang="en">Audio → Refresh devices</strong>。</p>

<p lang="zh-Hans" dir="ltr">在聊天或录音应用中，把另一端（<strong dir="ltr" lang="en">CABLE Output</strong>）选为麦克风。保持输入监听关闭。</p>

<p lang="zh-Hans" dir="ltr">点按 <strong dir="ltr" lang="en">Reconnect</strong> 后，手机可能会立即开始发送麦克风的声音。如果只想听电脑声音，已连接时请先点按 <strong dir="ltr" lang="en">Stop</strong>，然后在重新连接前关闭 <strong dir="ltr" lang="en">Send microphone</strong>。</p>

<p lang="zh-Hans" dir="ltr">在已配对的手机上，如果还连着电脑，先点按 <strong dir="ltr" lang="en">Stop</strong>。开启 <strong dir="ltr" lang="en">Microphone → Send microphone</strong>，点按 <strong dir="ltr" lang="en">Reconnect</strong> 并允许使用麦克风。说几句话，观察电脑应用里的输入电平。如果没有变化，在电脑上选中这部手机，看看是否显示 <strong dir="ltr" lang="en">Unmute</strong>。</p>

<p lang="zh-Hans" dir="ltr">只有希望别人听到你的声音时才点击 <strong dir="ltr" lang="en">Unmute</strong>。电脑会把所有正在传声且未静音的手机麦克风混合为一路输入。点按手机上的 <strong dir="ltr" lang="en">Stop</strong> 即可结束传输。</p>

<p dir="ltr"><a href="https://github.com/maskarauder/MicDrop/releases/tag/v0.1.8">v0.1.8</a> · <a href="https://github.com/maskarauder/MicDrop/releases/latest">GitHub Releases</a> · <a href="https://github.com/maskarauder/MicDrop">MicDrop</a> · <a href="../LICENSE">MPL 2.0</a></p>
