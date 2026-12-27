# MicDrop · 繁體中文

## 用手機聽電腦的聲音

1. 在 Windows 11 x64 電腦上安裝免費的 MicDrop 桌面版。手機連上家裡的 Wi-Fi，電腦也可以用網路線連到同一個區域網路。

2. 在電腦的 Audio → Desktop audio source 選擇目前播放聲音的裝置，在 Connection → LAN adapter 選擇連到家用網路的網路卡。依序按一下 Save settings、Start host，再開啟 Phones → Pair a phone。

3. 在手機上開啟 Play desktop audio，讓 Send microphone 保持關閉。點選 Scan pairing QR，掃描 QR 碼後點選 Connect。使用 iPhone 時，請允許取用區域網路。確認兩邊的請求 ID 相同，才在電腦上按 Approve。

4. 先調低手機音量，再用電腦播放音訊。最多可連接 4 支手機，每支都要產生新的 QR 碼。各支手機的聲音可能有時間差，建議戴耳機收聽。

沒聽到聲音？檢查手機的媒體音量和音訊輸出。在電腦上選取這支手機，如果看到 Undeafen，按一下就能恢復聲音。若 QR 碼已過期，請重新開啟 Phones → Pair a phone。

## 用手機當電腦麥克風

只聽電腦聲音不需要虛擬音源線。若要把語音傳給 Windows 應用程式，請另外安裝虛擬音源線。戴上耳機可以避免回授聲。

如果主機正在執行，請先按 Stop host，所有手機都會中斷連線。在 Audio → Phone microphone destination 選擇虛擬音源線的播放裝置（使用 VB-CABLE 時選 CABLE Input）。按 Save settings，再按 Start host。

在通話或錄音軟體中，將另一端（CABLE Output）設為麥克風。請關閉輸入監聽。

如果已配對的手機仍連著電腦，先點選 Stop。開啟 Send microphone，點選 Reconnect，並允許取用麥克風。說幾句話，看看電腦軟體的輸入音量表有沒有變化。若沒有，在電腦上選取這支手機，看看是否顯示 Unmute。

想讓別人聽見你的聲音時才按 Unmute。電腦會把所有正在傳送且未靜音的手機麥克風混成一路輸入。在手機上點選 Stop 即可停止傳送。
