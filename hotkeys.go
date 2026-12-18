package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const (
	modAlt      = 0x0001
	modCtrl     = 0x0002
	modShift    = 0x0004
	modWin      = 0x0008
	modNoRepeat = 0x4000

	wmHotkey = 0x0312

	vkPgUp = 0x21
	vkPgDn = 0x22

	vkF8  = 0x77
	vkF9  = 0x78
	vkF10 = 0x79
	vkF11 = 0x7A
	vkF12 = 0x7B

	vkNum1 = 0x61
	vkNum2 = 0x62
	vkNum3 = 0x63
)

type hotkey struct {
	name   string
	mods   uint32
	vk     uint32
	target string
	local  bool
}

var hotkeys = []hotkey{
	{
		name:   "F9",
		mods:   0,
		vk:     vkF9,
		target: "https://open.spotify.com/track/СЮДА_ТРЕК",
	},
	{
		name:   "F10",
		mods:   0,
		vk:     vkF10,
		target: "https://open.spotify.com/playlist/СЮДА_ПЛЕЙЛИСТ",
	},
	{
		name:   "F11",
		mods:   0,
		vk:     vkF11,
		target: "spotify:playlist:37i9dQZF1EYkqdzj48dyYq",
		local:  true,
	},
	{
		name:   "PgDn",
		mods:   0,
		vk:     vkPgDn,
		target: "next",
	},
	{
		name:   "PgUp",
		mods:   0,
		vk:     vkPgUp,
		target: "prev",
	},
}

type winMSG struct {
	HWND    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	PtX     int32
	PtY     int32
}

func sendSkip(accessToken, direction string) (int, string, error) {
	req, err := http.NewRequest("POST", "https://api.spotify.com/v1/me/player/"+direction, nil)
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body), nil
}

func skipTrack(direction string) error {
	tok, err := getValidToken(false)
	if err != nil {
		return err
	}
	code, body, err := sendSkip(tok, direction)
	if err != nil {
		return err
	}
	if code == http.StatusUnauthorized {
		tok, err = getValidToken(true)
		if err != nil {
			return err
		}
		code, body, err = sendSkip(tok, direction)
		if err != nil {
			return err
		}
	}
	if code == http.StatusNoContent || code == http.StatusOK {
		return nil
	}
	if code == http.StatusNotFound {
		return fmt.Errorf("нет активного устройства Spotify: %s", body)
	}
	return fmt.Errorf("spotify api %d: %s", code, body)
}

func runHotkeys() {
	runtime.LockOSThread()

	user32 := syscall.NewLazyDLL("user32.dll")
	procRegisterHotKey := user32.NewProc("RegisterHotKey")
	procUnregisterHotKey := user32.NewProc("UnregisterHotKey")
	procGetMessageW := user32.NewProc("GetMessageW")

	registered := 0
	for i, hk := range hotkeys {
		id := i + 1
		r, _, err := procRegisterHotKey.Call(0, uintptr(id), uintptr(hk.mods|modNoRepeat), uintptr(hk.vk))
		if r == 0 {
			fmt.Fprintf(os.Stderr, "Не удалось забиндить %s (возможно, занята другой программой): %v\n", hk.name, err)
			continue
		}
		defer procUnregisterHotKey.Call(0, uintptr(id))
		fmt.Printf("Готово: %s -> %s\n", hk.name, hk.target)
		registered++
	}

	if registered == 0 {
		fmt.Fprintln(os.Stderr, "Ни одна клавиша не зарегистрирована, выход.")
		os.Exit(1)
	}

	fmt.Println("Слушаю клавиши... (Ctrl+C чтобы остановить)")

	var msg winMSG
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		if msg.Message == wmHotkey {
			id := int(msg.WParam) - 1
			if id >= 0 && id < len(hotkeys) {
				hk := hotkeys[id]
				go func(h hotkey) {
					fmt.Printf("Нажата %s...\n", h.name)
					var err error
					switch {
					case h.target == "next":
						err = skipTrack("next")
					case h.target == "prev":
						err = skipTrack("previous")
					case h.local:
						openBrowser(h.target)
						return
					default:
						err = play(h.target)
					}
					if err != nil {
						fmt.Fprintf(os.Stderr, "Ошибка (%s): %v\n", h.name, err)
					}
				}(hk)
			}
		}
	}
}