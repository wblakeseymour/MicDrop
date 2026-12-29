<p lang="ja" dir="ltr"><a href="../README.md">言語</a> · 日本語</p>

<h1 lang="ja" dir="ltr"><span dir="ltr">MicDrop</span> · PCの音をスマホで聴く</h1>

<p lang="ja" dir="ltr">スマホに接続したイヤホンで、パソコンの音を聴けます。画面をロックしても再生は続きます。</p>

<p lang="ja" dir="ltr">PC版は無料です。スマホ版は各アプリストアで購入する買い切り型です。</p>

<ul dir="ltr"><li><a href="https://github.com/maskarauder/MicDrop/releases/download/v0.1.8/MicDrop-0.1.8-windows-x64-setup.exe">Windows 11 x64 · .exe · 0.1.8</a></li> <li><a href="https://play.google.com/store/apps/details?id=com.maskarauder.micdrop">Google Play · Android 12+ arm64</a></li> <li><a href="https://apps.apple.com/app/id6834570593">App Store · iPhone iOS 17+</a></li></ul>

<ol lang="ja" dir="ltr"><li>Windows 11 x64のPCに無料のMicDropデスクトップアプリをインストールします。スマホをPCと同じ家庭内ネットワークに接続します。PCは有線LANでも使えます。</li><li>PCの「Audio」→「Desktop audio source」で再生中の出力先を選び、「Connection」→「LAN adapter」で自宅のネットワークを選びます。「<strong dir="ltr" lang="en">Save settings</strong>」「<strong dir="ltr" lang="en">Start host</strong>」の順にクリックします。<p lang="ja" dir="ltr">Windowsで許可を求められたら、信頼できる自宅のプライベートネットワークでのみ <strong dir="ltr" lang="en">MicDrop.exe</strong> を許可します。確認するには、MicDrop で「<strong dir="ltr" lang="en">Connection → Windows Firewall…</strong>」を開きます。</p><p lang="ja" dir="ltr">次に「Phones」→「Pair a phone」を開きます。</p></li><li>スマホで「<strong dir="ltr" lang="en">Audio output → Play desktop audio</strong>」をオンにし、「<strong dir="ltr" lang="en">Microphone → Send microphone</strong>」はオフのままにします。「<strong dir="ltr" lang="en">Connection setup → Scan pairing QR</strong>」でコードを読み取り、「<strong dir="ltr" lang="en">Connect</strong>」をタップします。iPhoneではローカルネットワークへのアクセスを許可します。両方の画面のリクエストIDが一致した場合だけ、PCで「<strong dir="ltr" lang="en">Approve</strong>」をクリックします。<p lang="ja" dir="ltr">スキャンできない場合は、パソコンで「<strong dir="ltr" lang="en">Copy pairing link</strong>」をクリックします。リンクを自分のスマホだけに送り、「<strong dir="ltr" lang="en">Or paste a pairing link</strong>」欄に貼り付けて「<strong dir="ltr" lang="en">Connect</strong>」をタップします。手順 3 と同じように ID を照合してください。</p><p lang="ja" dir="ltr">ボタンは英語で表示されます。</p></li><li>音量を下げてからPCで音を再生します。ペアリング済みのスマホがPCに接続されていない場合は「<strong dir="ltr" lang="en">Reconnect</strong>」をタップします。スマホは最大4台まで接続できます。1台ずつ新しいQRコードを発行します。端末ごとに音がずれる場合はイヤホンを使ってください。<p lang="ja" dir="ltr">PCがスリープ状態にならないようにします。PCのスピーカーからも音が出ることがあります。同じ出力先のほかの音も、聴いている全員に聞こえます。</p></li></ol>

<p lang="ja" dir="ltr">音が出ない場合は、スマホのメディア音量と出力先を確認します。PCでそのスマホを選び、「<strong dir="ltr" lang="en">Undeafen</strong>」が表示されたらクリックして音を戻します。コードの有効期限が切れたら、もう一度「Phones」→「Pair a phone」を開きます。</p>

<h2 lang="ja" dir="ltr">スマホをPCのマイクにする</h2>

<p lang="ja" dir="ltr">聴くだけならケーブルは不要です。Windowsアプリで話すには、仮想オーディオケーブルを別途インストールします。ハウリングを防ぐためにイヤホンをお使いください。</p>

<p lang="ja" dir="ltr">PCで音声設定を変更するには、ホストが起動中なら「<strong dir="ltr" lang="en">Stop host</strong>」をクリックします。すべてのスマホの接続が切れます。次に「<strong dir="ltr" lang="en">Audio → Refresh devices</strong>」をクリックします。</p>

<p lang="ja" dir="ltr">「Audio」→「Phone microphone destination」でケーブルの再生デバイス（VB-CABLEの場合は「<strong dir="ltr" lang="en">CABLE Input</strong>」）を選び、「<strong dir="ltr" lang="en">Save settings</strong>」「<strong dir="ltr" lang="en">Start host</strong>」の順にクリックします。</p>

<p lang="ja" dir="ltr">通話や録音に使うアプリでは、反対側の「<strong dir="ltr" lang="en">CABLE Output</strong>」をマイクに選びます。入力のモニタリングはオフにします。</p>

<p lang="ja" dir="ltr">ペアリング済みのスマホが接続中なら「<strong dir="ltr" lang="en">Stop</strong>」をタップします。「<strong dir="ltr" lang="en">Microphone → Send microphone</strong>」をオンにし、「<strong dir="ltr" lang="en">Reconnect</strong>」をタップしてマイクへのアクセスを許可します。話しながらPCのアプリで入力レベルを確認します。メーターが動かない場合は、PCでそのスマホを選んで「<strong dir="ltr" lang="en">Unmute</strong>」が表示されるか確認します。</p>

<p lang="ja" dir="ltr">自分の声を相手に届けたいときだけ「<strong dir="ltr" lang="en">Unmute</strong>」をクリックします。PCでは、接続中のスマホで有効になっているマイクの音声が1つにまとめられます。</p>

<p lang="ja" dir="ltr">「<strong dir="ltr" lang="en">Send microphone</strong>」がオンのままだと、「<strong dir="ltr" lang="en">Reconnect</strong>」をタップした直後から声が送信されることがあります。聴くだけに切り替えるには、スマホで「<strong dir="ltr" lang="en">Stop</strong>」をタップし、「<strong dir="ltr" lang="en">Send microphone</strong>」をオフ、「<strong dir="ltr" lang="en">Play desktop audio</strong>」をオンにします。その後、「<strong dir="ltr" lang="en">Reconnect</strong>」をタップします。</p>

<p dir="ltr"><a href="https://github.com/maskarauder/MicDrop/releases/tag/v0.1.8">v0.1.8</a> · <a href="https://github.com/maskarauder/MicDrop/releases/latest">GitHub Releases</a> · <a href="https://github.com/maskarauder/MicDrop">MicDrop</a> · <a href="../LICENSE">MPL 2.0</a></p>
