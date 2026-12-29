<p lang="zh-Hant" dir="ltr"><a href="../README.md">語言</a> · 繁體中文</p>

<h1 lang="zh-Hant" dir="ltr"><span dir="ltr">MicDrop</span> · 用手機聽電腦的聲音</h1>

<p lang="zh-Hant" dir="ltr">電腦上的課程還沒結束，想起身走走？把耳機接上手機，在家裡的 Wi-Fi 範圍內就能繼續聽。鎖定螢幕後也能播放。</p>

<p lang="zh-Hant" dir="ltr">電腦版免費。手機版可在應用程式商店一次買斷。</p>

<ul dir="ltr"><li><a href="https://github.com/maskarauder/MicDrop/releases/download/v0.1.8/MicDrop-0.1.8-windows-x64-setup.exe">Windows 11 x64 · .exe · 0.1.8</a></li> <li><a href="https://play.google.com/store/apps/details?id=com.maskarauder.micdrop">Google Play · Android 12+ arm64</a></li> <li><a href="https://apps.apple.com/app/id6834570593">App Store · iPhone iOS 17+</a></li></ul>

<ol lang="zh-Hant" dir="ltr"><li>在 Windows 11 x64 電腦上安裝免費的 MicDrop 桌面版。手機連上家裡的 Wi-Fi，電腦也可以用網路線連到同一個區域網路。</li><li>在電腦的 <strong dir="ltr" lang="en">Audio → Desktop audio source</strong> 選擇目前播放聲音的裝置，在 <strong dir="ltr" lang="en">Connection → LAN adapter</strong> 選擇連到家用網路的網路卡。依序按一下 <strong dir="ltr" lang="en">Save settings</strong>、<strong dir="ltr" lang="en">Start host</strong>。<p lang="zh-Hant" dir="ltr">若 Windows 詢問是否允許存取，請只允許 <strong dir="ltr" lang="en">MicDrop.exe</strong> 在信任的家用私人網路上通訊。若要檢查設定，請在 MicDrop 開啟 <strong dir="ltr" lang="en">Connection → Windows Firewall…</strong>。</p><p lang="zh-Hant" dir="ltr">再開啟 <strong dir="ltr" lang="en">Phones → Pair a phone</strong>。</p></li><li>在手機上開啟 <strong dir="ltr" lang="en">Audio output → Play desktop audio</strong>，讓 <strong dir="ltr" lang="en">Microphone → Send microphone</strong> 保持關閉。點選 <strong dir="ltr" lang="en">Connection setup → Scan pairing QR</strong>，掃描 QR 碼後點選 <strong dir="ltr" lang="en">Connect</strong>。使用 iPhone 時，請允許取用區域網路。確認兩邊的請求 ID 相同，才在電腦上按 <strong dir="ltr" lang="en">Approve</strong>。<p lang="zh-Hant" dir="ltr">無法掃描？在電腦上按一下「<strong dir="ltr" lang="en">Copy pairing link</strong>」，將連結私下傳到自己的手機。把連結貼到「<strong dir="ltr" lang="en">Or paste a pairing link</strong>」欄位，點一下「<strong dir="ltr" lang="en">Connect</strong>」。依照步驟 3 核對請求 ID。</p><p lang="zh-Hant" dir="ltr">按鈕以英文顯示。</p></li><li>先調低手機音量，再用電腦播放音訊。如果手機已配對，但目前未連上電腦，請點選 <strong dir="ltr" lang="en">Reconnect</strong>。最多可連接 4 支手機，每支都要產生新的 QR 碼。各支手機的聲音可能有時間差，建議戴耳機收聽。<p lang="zh-Hant" dir="ltr">別讓電腦進入睡眠模式。電腦喇叭可能還會出聲。所有收聽的人都能聽到同一輸出裝置播放的其他聲音。</p></li></ol>

<p lang="zh-Hant" dir="ltr">沒聽到聲音？檢查手機的媒體音量和音訊輸出。在電腦上選取這支手機，如果看到 <strong dir="ltr" lang="en">Undeafen</strong>，按一下就能恢復聲音。若 QR 碼已過期，請重新開啟 <strong dir="ltr" lang="en">Phones → Pair a phone</strong>。</p>

<h2 lang="zh-Hant" dir="ltr">用手機當電腦麥克風</h2>

<p lang="zh-Hant" dir="ltr">只聽電腦聲音不需要虛擬音源線。若要把語音傳給 Windows 應用程式，請另外安裝虛擬音源線。戴上耳機可以避免回授聲。</p>

<p lang="zh-Hant" dir="ltr">如果主機正在執行，請先按 <strong dir="ltr" lang="en">Stop host</strong>，所有手機都會中斷連線。接著按一下 <strong dir="ltr" lang="en">Audio → Refresh devices</strong>。</p>

<p lang="zh-Hant" dir="ltr">在 <strong dir="ltr" lang="en">Audio → Phone microphone destination</strong> 選擇虛擬音源線的播放裝置（使用 VB-CABLE 時選 <strong dir="ltr" lang="en">CABLE Input</strong>）。按 <strong dir="ltr" lang="en">Save settings</strong>，再按 <strong dir="ltr" lang="en">Start host</strong>。</p>

<p lang="zh-Hant" dir="ltr">在通話或錄音軟體中，將另一端（<strong dir="ltr" lang="en">CABLE Output</strong>）設為麥克風。請關閉輸入監聽。</p>

<p lang="zh-Hant" dir="ltr">如果已配對的手機仍連著電腦，先點選 <strong dir="ltr" lang="en">Stop</strong>。開啟 <strong dir="ltr" lang="en">Microphone → Send microphone</strong>，點選 <strong dir="ltr" lang="en">Reconnect</strong>，並允許取用麥克風。說幾句話，看看電腦軟體的輸入音量表有沒有變化。若沒有，在電腦上選取這支手機，看看是否顯示 <strong dir="ltr" lang="en">Unmute</strong>。</p>

<p lang="zh-Hant" dir="ltr">想讓別人聽見你的聲音時才按 <strong dir="ltr" lang="en">Unmute</strong>。電腦會把所有正在傳送且未靜音的手機麥克風混成一路輸入。</p>

<p lang="zh-Hant" dir="ltr">如果 <strong dir="ltr" lang="en">Send microphone</strong> 仍開啟，點選 <strong dir="ltr" lang="en">Reconnect</strong> 後可能會立即傳送你的聲音。若只想聽電腦的聲音，請在手機上點選 <strong dir="ltr" lang="en">Stop</strong>，關閉 <strong dir="ltr" lang="en">Send microphone</strong>，再開啟 <strong dir="ltr" lang="en">Play desktop audio</strong>。然後點選 <strong dir="ltr" lang="en">Reconnect</strong>。</p>

<p dir="ltr"><a href="https://github.com/maskarauder/MicDrop/releases/tag/v0.1.8">v0.1.8</a> · <a href="https://github.com/maskarauder/MicDrop/releases/latest">GitHub Releases</a> · <a href="https://github.com/maskarauder/MicDrop">MicDrop</a> · <a href="../LICENSE">MPL 2.0</a></p>
