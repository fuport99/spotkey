\# spotkey



Лёгкая утилита на Go (без сторонних библиотек) для управления Spotify глобальными горячими клавишами на Windows. Работает тихо в фоне через Spotify Web API — не сворачивает игры и не перехватывает фокус.



\## Возможности

\- Запуск конкретного трека, плейлиста или альбома по нажатию клавиши (в фоне)

\- Переключение треков вперёд/назад (`next` / `prev`, например `PgDn` / `PgUp`)

\- Локальное открытие URI в приложении Spotify (режим `local: true`, нужно например для \*\*AI DJ\*\*)

\- Поддержка как `spotify:...` URI, так и обычных ссылок `https://open.spotify.com/...`

\- Автоматическое обновление OAuth-токена (`token.json`)

\- Ноль внешних зависимостей — только стандартная библиотека Go



\## Требования

\- Windows (глобальные хоткеи реализованы через `user32.dll` / `RegisterHotKey`)

\- \[Go](https://go.dev/dl/)

\- Подписка \*\*Spotify Premium\*\* (обязательна для управления воспроизведением через Web API)



\## Настройка



\### 1. Создайте приложение в Spotify Developer Dashboard

1\. Перейдите на \[developer.spotify.com/dashboard](https://developer.spotify.com/dashboard) и нажмите \*\*Create app\*\*.

2\. В поле \*\*Redirect URIs\*\* добавьте точно такой адрес (именно `127.0.0.1`, не `localhost`):

&#x20;  ```

&#x20;  http://127.0.0.1:8888/callback

&#x20;  ```

&#x20;  Нажмите \*\*Add\*\*, затем \*\*Save\*\*.

3\. В \*\*Settings\*\* скопируйте \*\*Client ID\*\* и \*\*Client Secret\*\*.



\### 2. Заполните `config.json`

Скопируйте `config.example.json` в `config.json` и вставьте свои ключи:

```json

{

&#x20; "client\_id": "YOUR\_CLIENT\_ID",

&#x20; "client\_secret": "YOUR\_CLIENT\_SECRET"

}

```

> Файлы `config.json` и `token.json` добавлены в `.gitignore` — не коммитьте их в репозиторий.



\### 3. Настройте клавиши в `hotkeys.go`

Отредактируйте срез `hotkeys`:

\- Для трека / плейлиста / альбома укажите ссылку или URI в `target`

\- Для переключения треков укажите `target: "next"` или `target: "prev"`

\- Для \*\*AI DJ\*\* (`spotify:playlist:37i9dQZF1EYkqdzj48dyYq`) добавьте `local: true` (Web API не умеет запускать AI DJ, поэтому он открывается напрямую в приложении Spotify)

\- Если клавиша мешает в обычной работе (например, `PgUp`/`PgDn` для прокрутки), задайте модификатор: `mods: modCtrl | modAlt`



\### 4. Сборка и авторизация

```powershell

go build -o spotkey.exe .

.\\spotkey.exe --auth

```

Откроется браузер → подтвердите доступ → рядом с `spotkey.exe` появится `token.json`.



\### 5. Проверка

Убедитесь, что приложение Spotify открыто (как активное устройство):

```powershell

\# Проверка одного трека/плейлиста

.\\spotkey.exe "https://open.spotify.com/track/..."



\# Проверка режима горячих клавиш (с выводом в консоль)

.\\spotkey.exe

```



\### 6. Фоновый режим без окна и автозагрузка

Пересоберите без консольного окна:

```powershell

go build -ldflags="-H windowsgui" -o spotkey.exe .

```

1\. Создайте \*\*ярлык\*\* на `spotkey.exe` (рядом с самим `.exe` должны оставаться `config.json` и `token.json`).

2\. Нажмите `Win + R` → введите `shell:startup` → перенесите ярлык в открывшуюся папку.

3\. Запустите `spotkey.exe` двойным кликом (или через `Start-Process .\\spotkey.exe`).



\## Полезные заметки

\- \*\*Остановить / пересобрать фоновый процесс:\*\*

&#x20; ```powershell

&#x20; taskkill /im spotkey.exe /f

&#x20; go build -ldflags="-H windowsgui" -o spotkey.exe .

&#x20; Start-Process .\\spotkey.exe

&#x20; ```

\- \*\*Ошибка `404 No active device`:\*\* откройте Spotify на ПК и один раз нажмите Play/Pause.

\- \*\*Кнопка «назад» (`prev`):\*\* работает как в самом Spotify — если трек играет больше пары секунд, первое нажатие возвращает в начало трека, двойное переключает на предыдущий.

