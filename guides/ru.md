<p lang="ru" dir="ltr"><a href="../README.md">Языки</a> · Русский</p>

<h1 lang="ru" dir="ltr"><span dir="ltr">MicDrop</span> · Как слушать звук с компьютера на телефоне</h1>

<p lang="ru" dir="ltr">Нужно отойти от рабочего стола во время лекции? Подключите наушники к телефону и продолжайте слушать звук с компьютера по Wi-Fi даже при заблокированном экране.</p>

<p lang="ru" dir="ltr">Приложение для компьютера бесплатное. Мобильное приложение оплачивается один раз в магазине приложений.</p>

<ul dir="ltr"><li><a href="https://github.com/maskarauder/MicDrop/releases/download/v0.1.8/MicDrop-0.1.8-windows-x64-setup.exe">Windows 11 x64 · .exe · 0.1.8</a></li> <li><a href="https://play.google.com/store/apps/details?id=com.maskarauder.micdrop">Google Play · Android 12+ arm64</a></li> <li><a href="https://apps.apple.com/app/id6834570593">App Store · iPhone iOS 17+</a></li></ul>

<ol lang="ru" dir="ltr"><li>Установите бесплатное приложение MicDrop на компьютер с Windows 11 x64. Подключите телефон к той же домашней сети, что и компьютер. Компьютер можно подключить кабелем Ethernet.</li><li>На компьютере в разделе <strong dir="ltr" lang="en">Audio → Desktop audio source</strong> выберите выход, через который вы слышите звук. В разделе <strong dir="ltr" lang="en">Connection → LAN adapter</strong> выберите домашнюю сеть. Нажмите <strong dir="ltr" lang="en">Save settings</strong>, затем <strong dir="ltr" lang="en">Start host</strong>.<p lang="ru" dir="ltr">Если Windows запросит разрешение, разрешите доступ <strong dir="ltr" lang="en">MicDrop.exe</strong> только в доверенной частной домашней сети. Для проверки откройте <strong dir="ltr" lang="en">Connection → Windows Firewall…</strong> в MicDrop.</p><p lang="ru" dir="ltr">Откройте <strong dir="ltr" lang="en">Phones → Pair a phone</strong>.</p></li><li>На телефоне включите <strong dir="ltr" lang="en">Audio output → Play desktop audio</strong> и оставьте <strong dir="ltr" lang="en">Microphone → Send microphone</strong> выключенным. Нажмите <strong dir="ltr" lang="en">Connection setup → Scan pairing QR</strong>, отсканируйте код и нажмите <strong dir="ltr" lang="en">Connect</strong>. На iPhone разрешите доступ к локальной сети. На компьютере нажмите <strong dir="ltr" lang="en">Approve</strong>, только если идентификаторы запроса на обоих экранах совпадают.<p lang="ru" dir="ltr">Не удаётся отсканировать код? На компьютере нажмите «<strong dir="ltr" lang="en">Copy pairing link</strong>». Отправьте ссылку только себе на телефон. Вставьте её в поле «<strong dir="ltr" lang="en">Or paste a pairing link</strong>» и нажмите «<strong dir="ltr" lang="en">Connect</strong>». Сверьте идентификаторы, как в шаге 3.</p><p lang="ru" dir="ltr">Названия кнопок указаны на английском.</p></li><li>Убавьте громкость на телефоне и включите воспроизведение на компьютере. Если телефон уже сопряжён с компьютером, но сейчас не подключён, нажмите <strong dir="ltr" lang="en">Reconnect</strong>. Можно подключить до четырёх телефонов. Создайте новый QR-код для каждого. Если звук на телефонах идёт с разной задержкой, используйте наушники.<p lang="ru" dir="ltr">Следите, чтобы компьютер не переходил в спящий режим. Из его динамиков по-прежнему может идти звук. Все слушатели могут слышать и другие звуки с того же выхода.</p></li></ol>

<p lang="ru" dir="ltr">Нет звука? Проверьте громкость мультимедиа и аудиовыход телефона. Выберите этот телефон на компьютере. Если видите кнопку <strong dir="ltr" lang="en">Undeafen</strong>, нажмите её, чтобы вернуть звук. Если срок действия кода истёк, снова откройте <strong dir="ltr" lang="en">Phones → Pair a phone</strong>.</p>

<h2 lang="ru" dir="ltr">Телефон как микрофон для компьютера</h2>

<p lang="ru" dir="ltr">Для прослушивания кабель не нужен. Чтобы передавать голос в приложение Windows, отдельно установите виртуальный аудиокабель. Используйте наушники, чтобы избежать акустической обратной связи.</p>

<p lang="ru" dir="ltr">Если на компьютере запущен хост, перед изменением настроек звука нажмите <strong dir="ltr" lang="en">Stop host</strong>. Все телефоны отключатся. Затем нажмите <strong dir="ltr" lang="en">Audio → Refresh devices</strong>.</p>

<p lang="ru" dir="ltr">В разделе <strong dir="ltr" lang="en">Audio → Phone microphone destination</strong> выберите устройство воспроизведения виртуального кабеля (<strong dir="ltr" lang="en">CABLE Input</strong> для VB-CABLE). Нажмите <strong dir="ltr" lang="en">Save settings</strong>, затем <strong dir="ltr" lang="en">Start host</strong>.</p>

<p lang="ru" dir="ltr">В приложении для общения или записи выберите другой конец кабеля (<strong dir="ltr" lang="en">CABLE Output</strong>) в качестве микрофона. Оставьте прослушивание входного сигнала выключенным.</p>

<p lang="ru" dir="ltr">Если ранее сопряжённый телефон подключён, нажмите на нём <strong dir="ltr" lang="en">Stop</strong>. Включите <strong dir="ltr" lang="en">Microphone → Send microphone</strong>, нажмите <strong dir="ltr" lang="en">Reconnect</strong> и разрешите доступ к микрофону. Произнесите несколько слов и посмотрите на индикатор уровня в приложении на компьютере. Если он не двигается, выберите телефон на компьютере и проверьте, есть ли кнопка <strong dir="ltr" lang="en">Unmute</strong>.</p>

<p lang="ru" dir="ltr">Нажимайте <strong dir="ltr" lang="en">Unmute</strong>, только если хотите, чтобы вас слышали. Компьютер смешивает звук со всех активных микрофонов телефонов.</p>

<p lang="ru" dir="ltr">Если функция <strong dir="ltr" lang="en">Send microphone</strong> включена, голос может снова передаваться сразу после нажатия <strong dir="ltr" lang="en">Reconnect</strong>. Чтобы только слушать, нажмите <strong dir="ltr" lang="en">Stop</strong> на телефоне, выключите <strong dir="ltr" lang="en">Send microphone</strong> и включите <strong dir="ltr" lang="en">Play desktop audio</strong>. Затем нажмите <strong dir="ltr" lang="en">Reconnect</strong>.</p>

<p dir="ltr"><a href="https://github.com/maskarauder/MicDrop/releases/tag/v0.1.8">v0.1.8</a> · <a href="https://github.com/maskarauder/MicDrop/releases/latest">GitHub Releases</a> · <a href="https://github.com/maskarauder/MicDrop">MicDrop</a> · <a href="../LICENSE">MPL 2.0</a></p>
