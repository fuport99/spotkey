# spotkey

> **Обязательно нужна подписка Spotify Premium** — без неё Spotify не даёт управлять музыкой через API.

Прога для Windows, чтобы по кнопкам на клаве включать нужные треки/плейлисты в Spotify и переключать треки, не сворачивая игру. Также понадобится установленный **Go**.

## Как настроить

1. Зайди на [developer.spotify.com/dashboard](https://developer.spotify.com/dashboard) и создай приложение (**Create app**).
   В поле **Redirect URIs** добавь именно этот адрес (нажми **Add**, потом **Save**):
   ```
   http://127.0.0.1:8888/callback
   ```
   В настройках приложения (**Settings**) скопируй **Client ID** и **Client Secret**.

2. Скопируй `config.example.json`, переименуй копию в `config.json` и вставь туда свои ключи:
   ```json
   {
     "client_id": "сюда_client_id",
     "client_secret": "сюда_client_secret"
   }
   ```

3. Открой `hotkeys.go` и пропиши свои кнопки и ссылки на треки/плейлисты (обычные ссылки из «Поделиться → Копировать ссылку» подойдут).
   - `target: "next"` — следующий трек
   - `target: "prev"` — предыдущий трек
   - `local: true` — открыть напрямую в приложении Spotify (нужно для **AI DJ**, т. к. через API он не запускается)

4. Открой PowerShell в папке с проектом, собери и авторизуйся (делается один раз):
   ```powershell
   go build -o spotkey.exe .
   .\spotkey.exe --auth
   ```
   Откроется браузер — нажми **Agree**. Рядом с `spotkey.exe` появится `token.json`.

5. Проверь, что всё работает (Spotify должен быть открыт):
   ```powershell
   .\spotkey.exe
   ```
   Потыкай настроенные кнопки. Если всё ок — закрой окно через `Ctrl + C`.

6. Пересобери без чёрного окна и кинь в автозагрузку:
   ```powershell
   go build -ldflags="-H windowsgui" -o spotkey.exe .
   ```
   Создай **ярлык** на `spotkey.exe` и перетащи его в папку автозагрузки (`Win + R` → `shell:startup`). После этого можно просто запустить `spotkey.exe` двойным кликом — он тихо повисит в фоне.

## Как поменять кнопки или треки потом

```powershell
taskkill /im spotkey.exe /f
```
Поправь `hotkeys.go`, пересобери:
```powershell
go build -ldflags="-H windowsgui" -o spotkey.exe .
Start-Process .\spotkey.exe
```

## Пара мелочей
- `config.json` и `token.json` всегда должны лежать рядом с `spotkey.exe` (и их не надо заливать на GitHub — они уже в `.gitignore`).
- Если вылетает `404` — просто открой Spotify и нажми разок Play/Pause на любом треке.
- Кнопка «назад» (`prev`) работает как в самом Spotify: если трек играет дольше пары секунд, первое нажатие вернёт в начало, двойное — включит предыдущий.
- Если `PgUp`/`PgDn` мешают листать страницы в браузере, добавь модификатор в `hotkeys.go`, например `mods: modCtrl | modAlt`.