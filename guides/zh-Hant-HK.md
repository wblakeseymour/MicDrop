<p lang="zh-Hant-HK" dir="ltr"><a href="../README.md">語言</a> · 繁體中文（香港）</p>

<h1 lang="zh-Hant-HK" dir="ltr"><span dir="ltr">MicDrop</span> · 用手機聽電腦聲</h1>

<p lang="zh-Hant-HK" dir="ltr">想離開書枱整杯茶，又唔想錯過電腦上堂嘅內容？耳機連住手機，喺屋企 Wi-Fi 範圍內就可以繼續聽，鎖咗屏幕都得。</p>

<p lang="zh-Hant-HK" dir="ltr">電腦版係免費嘅。手機版喺應用程式商店買，畀一次錢就得。</p>

<ul dir="ltr"><li><a href="https://github.com/maskarauder/MicDrop/releases/download/v0.1.8/MicDrop-0.1.8-windows-x64-setup.exe">Windows 11 x64 · .exe · 0.1.8</a></li> <li><a href="https://play.google.com/store/apps/details?id=com.maskarauder.micdrop">Google Play · Android 12+ arm64</a></li> <li><a href="https://apps.apple.com/app/id6834570593">App Store · iPhone iOS 17+</a></li></ul>

<ol lang="zh-Hant-HK" dir="ltr"><li>喺 Windows 11 x64 電腦安裝免費嘅 MicDrop 桌面版。手機連上屋企嘅 Wi-Fi，電腦亦可以用網絡線接駁同一個網絡。</li><li>喺電腦嘅 <strong dir="ltr" lang="en">Audio → Desktop audio source</strong> 揀而家出聲嘅裝置，喺 <strong dir="ltr" lang="en">Connection → LAN adapter</strong> 揀連住屋企網絡嘅網絡卡。依次撳 <strong dir="ltr" lang="en">Save settings</strong>、<strong dir="ltr" lang="en">Start host</strong>。<p lang="zh-Hant-HK" dir="ltr">如果 Windows 問你係咪允許存取，只限喺你信任嘅屋企私人網絡允許 <strong dir="ltr" lang="en">MicDrop.exe</strong> 通訊。要檢查設定，喺 MicDrop 開 <strong dir="ltr" lang="en">Connection → Windows Firewall…</strong>。</p><p lang="zh-Hant-HK" dir="ltr">再開 <strong dir="ltr" lang="en">Phones → Pair a phone</strong>。</p></li><li>喺手機開啟 <strong dir="ltr" lang="en">Audio output → Play desktop audio</strong>，保持 <strong dir="ltr" lang="en">Microphone → Send microphone</strong> 關閉。撳 <strong dir="ltr" lang="en">Connection setup → Scan pairing QR</strong>，掃描二維碼後撳 <strong dir="ltr" lang="en">Connect</strong>。用 iPhone 嘅話，請允許取用本機網絡。對清楚兩邊嘅請求 ID 一樣，先喺電腦撳 <strong dir="ltr" lang="en">Approve</strong>。<p lang="zh-Hant-HK" dir="ltr">掃唔到碼？喺電腦撳「<strong dir="ltr" lang="en">Copy pairing link</strong>」，將連結私下傳去自己部手機。喺「<strong dir="ltr" lang="en">Or paste a pairing link</strong>」欄貼上連結，再撳「<strong dir="ltr" lang="en">Connect</strong>」。照第 3 步核對請求 ID。</p><p lang="zh-Hant-HK" dir="ltr">啲掣上面嘅字係英文。</p></li><li>先較細手機音量，再喺電腦播嘢聽。如果手機已經配對，但而家冇連住電腦，就撳 <strong dir="ltr" lang="en">Reconnect</strong>。最多可以連 4 部手機，每加一部都要產生新嘅二維碼。每部手機嘅聲可能有時差，建議戴耳機聽。<p lang="zh-Hant-HK" dir="ltr">唔好畀電腦進入睡眠模式。電腦喇叭可能仲會出聲。聽緊嘅人都聽到同一個輸出裝置播嘅其他聲。</p></li></ol>

<p lang="zh-Hant-HK" dir="ltr">冇聲？睇吓手機嘅媒體音量同音訊輸出。喺電腦揀返呢部手機，見到 <strong dir="ltr" lang="en">Undeafen</strong> 就撳一下恢復聲音。二維碼過咗期就再開 <strong dir="ltr" lang="en">Phones → Pair a phone</strong>。</p>

<h2 lang="zh-Hant-HK" dir="ltr">用手機做電腦咪高峰</h2>

<p lang="zh-Hant-HK" dir="ltr">淨係聽電腦聲唔需要虛擬音訊線。想用 Windows 程式收音，就要另外安裝虛擬音訊線。戴耳機可以避免嘯叫聲。</p>

<p lang="zh-Hant-HK" dir="ltr">如果主機運作緊，先撳 <strong dir="ltr" lang="en">Stop host</strong>，咁會斷開所有手機嘅連線。跟住撳 <strong dir="ltr" lang="en">Audio → Refresh devices</strong>。</p>

<p lang="zh-Hant-HK" dir="ltr">喺 <strong dir="ltr" lang="en">Audio → Phone microphone destination</strong> 揀虛擬音訊線嘅播放裝置（用 VB-CABLE 就揀 <strong dir="ltr" lang="en">CABLE Input</strong>）。撳 <strong dir="ltr" lang="en">Save settings</strong>，再撳 <strong dir="ltr" lang="en">Start host</strong>。</p>

<p lang="zh-Hant-HK" dir="ltr">喺通話或錄音程式將另一端（<strong dir="ltr" lang="en">CABLE Output</strong>）設為咪高峰，關閉輸入監聽。</p>

<p lang="zh-Hant-HK" dir="ltr">如果已配對嘅手機仲連住電腦，先撳 <strong dir="ltr" lang="en">Stop</strong>。開啟 <strong dir="ltr" lang="en">Microphone → Send microphone</strong>，撳 <strong dir="ltr" lang="en">Reconnect</strong>，再允許使用咪高峰。講幾句，睇吓電腦程式嘅收音錶有冇郁。如果冇，喺電腦揀返呢部手機，睇吓有冇 <strong dir="ltr" lang="en">Unmute</strong>。</p>

<p lang="zh-Hant-HK" dir="ltr">想畀人聽到你把聲先撳 <strong dir="ltr" lang="en">Unmute</strong>。電腦會將所有傳緊聲而又冇靜音嘅手機咪高峰混成一個輸入。</p>

<p lang="zh-Hant-HK" dir="ltr">如果仲開住 <strong dir="ltr" lang="en">Send microphone</strong>，撳 <strong dir="ltr" lang="en">Reconnect</strong> 可能會即刻再傳你把聲。淨係想聽電腦聲嘅話，喺手機撳 <strong dir="ltr" lang="en">Stop</strong>，閂咗 <strong dir="ltr" lang="en">Send microphone</strong>，再開 <strong dir="ltr" lang="en">Play desktop audio</strong>。然後撳 <strong dir="ltr" lang="en">Reconnect</strong>。</p>

<p dir="ltr"><a href="https://github.com/maskarauder/MicDrop/releases/tag/v0.1.8">v0.1.8</a> · <a href="https://github.com/maskarauder/MicDrop/releases/latest">GitHub Releases</a> · <a href="https://github.com/maskarauder/MicDrop">MicDrop</a> · <a href="../LICENSE">MPL 2.0</a></p>
