<p lang="ko" dir="ltr"><a href="../README.md">언어</a> · 한국어</p>

<h1 lang="ko" dir="ltr"><span dir="ltr">MicDrop</span> · 휴대폰으로 PC 소리 듣기</h1>

<p lang="ko" dir="ltr">PC에서 강의를 듣다가 잠깐 자리를 비워야 하나요? 이어폰을 휴대폰에 연결하면 집 안에서 Wi-Fi로 계속 들을 수 있어요. 화면을 잠가도 소리가 재생됩니다.</p>

<p lang="ko" dir="ltr">PC 앱은 무료입니다. 휴대폰 앱은 각 앱 스토어에서 한 번만 결제하면 됩니다.</p>

<ul dir="ltr"><li><a href="https://github.com/maskarauder/MicDrop/releases/download/v0.1.8/MicDrop-0.1.8-windows-x64-setup.exe">Windows 11 x64 · .exe · 0.1.8</a></li> <li><a href="https://play.google.com/store/apps/details?id=com.maskarauder.micdrop">Google Play · Android 12+ arm64</a></li> <li><a href="https://apps.apple.com/app/id6834570593">App Store · iPhone iOS 17+</a></li></ul>

<ol lang="ko" dir="ltr"><li>Windows 11 x64 PC에 무료 MicDrop 데스크톱 앱을 설치하세요. 휴대폰은 집의 Wi-Fi에 연결하세요. PC는 같은 공유기에 유선으로 연결해도 됩니다.</li><li>PC의 <strong dir="ltr" lang="en">Audio → Desktop audio source</strong>에서 지금 소리가 나는 장치를 선택하세요. <strong dir="ltr" lang="en">Connection → LAN adapter</strong>에서는 집 네트워크에 연결된 어댑터를 선택하세요. <strong dir="ltr" lang="en">Save settings</strong>와 <strong dir="ltr" lang="en">Start host</strong>를 차례로 누르세요.<p lang="ko" dir="ltr">Windows에서 요청하면 신뢰하는 집의 개인 네트워크에서만 <strong dir="ltr" lang="en">MicDrop.exe</strong>를 허용하세요. 확인하려면 MicDrop에서 <strong dir="ltr" lang="en">Connection → Windows Firewall…</strong>을 여세요.</p><p lang="ko" dir="ltr">그런 다음 <strong dir="ltr" lang="en">Phones → Pair a phone</strong>을 여세요.</p></li><li>휴대폰에서 <strong dir="ltr" lang="en">Audio output → Play desktop audio</strong>를 켜고 <strong dir="ltr" lang="en">Microphone → Send microphone</strong>은 꺼 두세요. <strong dir="ltr" lang="en">Connection setup → Scan pairing QR</strong>을 눌러 코드를 스캔한 뒤 <strong dir="ltr" lang="en">Connect</strong>를 누르세요. iPhone에서는 로컬 네트워크 접근을 허용하세요. 양쪽 화면의 요청 ID가 일치할 때만 PC에서 <strong dir="ltr" lang="en">Approve</strong>를 누르세요.<p lang="ko" dir="ltr">스캔할 수 없나요? PC에서 ‘<strong dir="ltr" lang="en">Copy pairing link</strong>’를 클릭하고 링크를 본인 휴대폰에만 비공개로 보내세요. ‘<strong dir="ltr" lang="en">Or paste a pairing link</strong>’ 입력란에 붙여넣고 ‘<strong dir="ltr" lang="en">Connect</strong>’를 누르세요. 3단계처럼 두 ID를 비교하세요.</p><p lang="ko" dir="ltr">버튼 이름은 영어로 표시됩니다.</p></li><li>휴대폰 음량을 낮춘 뒤 PC에서 소리를 재생해 보세요. 휴대폰이 이미 페어링되어 있지만 현재 PC에 연결되어 있지 않다면 <strong dir="ltr" lang="en">Reconnect</strong> 버튼을 누르세요. 최대 4대까지 연결할 수 있으며 휴대폰마다 새 QR 코드가 필요합니다. 기기마다 소리가 들리는 시점이 다를 수 있으니 이어폰을 사용하세요.<p lang="ko" dir="ltr">PC가 절전 모드로 전환되지 않도록 하세요. PC 스피커에서도 계속 소리가 날 수 있습니다. 같은 출력 장치에서 나는 다른 소리도 듣고 있는 모든 사람에게 들립니다.</p></li></ol>

<p lang="ko" dir="ltr">소리가 안 들리나요? 휴대폰의 미디어 음량과 오디오 출력 장치를 확인하세요. PC에서 해당 휴대폰을 선택한 뒤 <strong dir="ltr" lang="en">Undeafen</strong>이 보이면 눌러서 소리를 다시 켜세요. 코드가 만료되면 <strong dir="ltr" lang="en">Phones → Pair a phone</strong>을 다시 여세요.</p>

<h2 lang="ko" dir="ltr">휴대폰을 PC 마이크로 쓰기</h2>

<p lang="ko" dir="ltr">듣기만 할 때는 가상 오디오 케이블이 필요 없습니다. 내 목소리를 Windows 앱으로 보내려면 가상 오디오 케이블을 따로 설치하세요. 하울링을 막으려면 이어폰을 사용하세요.</p>

<p lang="ko" dir="ltr">PC에서 호스트가 실행 중이라면 먼저 <strong dir="ltr" lang="en">Stop host</strong>를 누르세요. 모든 휴대폰의 연결이 끊깁니다. 그런 다음 <strong dir="ltr" lang="en">Audio → Refresh devices</strong>를 누르세요.</p>

<p lang="ko" dir="ltr"><strong dir="ltr" lang="en">Audio → Phone microphone destination</strong>에서 케이블의 재생 장치(VB-CABLE은 <strong dir="ltr" lang="en">CABLE Input</strong>)를 선택하세요. <strong dir="ltr" lang="en">Save settings</strong>와 <strong dir="ltr" lang="en">Start host</strong>를 차례로 누르세요.</p>

<p lang="ko" dir="ltr">통화나 녹음에 쓸 앱에서는 케이블의 반대쪽인 <strong dir="ltr" lang="en">CABLE Output</strong>을 마이크로 선택하세요. 입력 모니터링은 꺼 두세요.</p>

<p lang="ko" dir="ltr">이미 페어링한 휴대폰이 연결돼 있다면 <strong dir="ltr" lang="en">Stop</strong>을 누르세요. <strong dir="ltr" lang="en">Microphone → Send microphone</strong>을 켜고 <strong dir="ltr" lang="en">Reconnect</strong>를 누른 뒤 마이크 접근을 허용하세요. 말할 때 PC 앱의 입력 레벨이 움직이는지 확인하세요. 그대로라면 PC에서 해당 휴대폰을 선택하고 <strong dir="ltr" lang="en">Unmute</strong>가 표시되는지 확인하세요.</p>

<p lang="ko" dir="ltr">내 목소리를 들려주고 싶을 때만 <strong dir="ltr" lang="en">Unmute</strong>를 누르세요. PC는 음소거되지 않은 활성 휴대폰 마이크의 소리를 하나의 입력으로 합칩니다.</p>

<p lang="ko" dir="ltr"><strong dir="ltr" lang="en">Send microphone</strong>이 켜져 있으면 <strong dir="ltr" lang="en">Reconnect</strong>를 누르자마자 목소리가 다시 전송될 수 있습니다. 듣기만 하려면 휴대폰에서 <strong dir="ltr" lang="en">Stop</strong>을 누른 뒤 <strong dir="ltr" lang="en">Send microphone</strong>을 끄고 <strong dir="ltr" lang="en">Play desktop audio</strong>를 켜세요. 그런 다음 <strong dir="ltr" lang="en">Reconnect</strong>를 누르세요.</p>

<p dir="ltr"><a href="https://github.com/maskarauder/MicDrop/releases/tag/v0.1.8">v0.1.8</a> · <a href="https://github.com/maskarauder/MicDrop/releases/latest">GitHub Releases</a> · <a href="https://github.com/maskarauder/MicDrop">MicDrop</a> · <a href="../LICENSE">MPL 2.0</a></p>
