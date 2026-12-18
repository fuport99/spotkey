package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	redirectURI = "http://127.0.0.1:8888/callback"
	scopes      = "user-modify-playback-state user-read-playback-state"
)

var (
	clientID     string
	clientSecret string
)

type appConfig struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

func loadConfig() error {
	exe, err := os.Executable()
	path := "config.json"
	if err == nil {
		path = filepath.Join(filepath.Dir(exe), "config.json")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("не найден config.json рядом с spotkey.exe: %w", err)
	}
	var cfg appConfig
	if err := json.Unmarshal(b, &cfg); err != nil {
		return err
	}
	if cfg.ClientID == "" || cfg.ClientSecret == "" {
		return fmt.Errorf("заполните client_id и client_secret в config.json")
	}
	clientID = cfg.ClientID
	clientSecret = cfg.ClientSecret
	return nil
}

type tokenData struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	ExpiresAt    int64  `json:"expires_at"`
}

func tokenPath() string {
	exe, err := os.Executable()
	if err != nil {
		return "token.json"
	}
	return filepath.Join(filepath.Dir(exe), "token.json")
}

func saveToken(tok tokenData) error {
	tok.ExpiresAt = time.Now().Unix() + int64(tok.ExpiresIn)
	b, err := json.MarshalIndent(tok, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(tokenPath(), b, 0600)
}

func loadToken() (tokenData, error) {
	var tok tokenData
	b, err := os.ReadFile(tokenPath())
	if err != nil {
		return tok, err
	}
	err = json.Unmarshal(b, &tok)
	return tok, err
}

func exchangeToken(form url.Values) (tokenData, error) {
	var tok tokenData
	req, err := http.NewRequest("POST", "https://accounts.spotify.com/api/token", strings.NewReader(form.Encode()))
	if err != nil {
		return tok, err
	}
	creds := base64.StdEncoding.EncodeToString([]byte(clientID + ":" + clientSecret))
	req.Header.Set("Authorization", "Basic "+creds)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return tok, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return tok, fmt.Errorf("token error %d: %s", resp.StatusCode, string(body))
	}
	err = json.Unmarshal(body, &tok)
	return tok, err
}

func openBrowser(u string) {
	switch runtime.GOOS {
	case "windows":
		_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start()
	case "darwin":
		_ = exec.Command("open", u).Start()
	default:
		_ = exec.Command("xdg-open", u).Start()
	}
}

func doAuth() error {
	rb := make([]byte, 16)
	_, _ = rand.Read(rb)
	state := hex.EncodeToString(rb)

	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("response_type", "code")
	params.Set("redirect_uri", redirectURI)
	params.Set("scope", scopes)
	params.Set("state", state)
	authURL := "https://accounts.spotify.com/authorize?" + params.Encode()

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != state {
			http.Error(w, "invalid state", http.StatusBadRequest)
			errCh <- fmt.Errorf("state mismatch")
			return
		}
		if e := r.URL.Query().Get("error"); e != "" {
			http.Error(w, "auth error: "+e, http.StatusBadRequest)
			errCh <- fmt.Errorf("auth error: %s", e)
			return
		}
		code := r.URL.Query().Get("code")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<h2>Готово! Авторизация прошла успешно. Вкладку можно закрыть.</h2>")
		codeCh <- code
	})

	srv := &http.Server{Addr: "127.0.0.1:8888", Handler: mux}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	fmt.Println("Откройте ссылку в браузере (если не открылась сама):")
	fmt.Println(authURL)
	openBrowser(authURL)

	var code string
	select {
	case code = <-codeCh:
	case err := <-errCh:
		_ = srv.Close()
		return err
	}
	_ = srv.Close()

	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)

	tok, err := exchangeToken(form)
	if err != nil {
		return err
	}
	if err := saveToken(tok); err != nil {
		return err
	}
	fmt.Println("Токен сохранён в:", tokenPath())
	return nil
}

func getValidToken(forceRefresh bool) (string, error) {
	tok, err := loadToken()
	if err != nil {
		return "", fmt.Errorf("сначала выполните авторизацию: запустите с флагом --auth (%w)", err)
	}
	if forceRefresh || time.Now().Unix() >= tok.ExpiresAt-60 {
		form := url.Values{}
		form.Set("grant_type", "refresh_token")
		form.Set("refresh_token", tok.RefreshToken)
		newTok, err := exchangeToken(form)
		if err != nil {
			return "", err
		}
		if newTok.RefreshToken == "" {
			newTok.RefreshToken = tok.RefreshToken
		}
		if err := saveToken(newTok); err != nil {
			return "", err
		}
		return newTok.AccessToken, nil
	}
	return tok.AccessToken, nil
}

func normalizeURI(input string) string {
	s := strings.TrimSpace(input)
	if strings.HasPrefix(s, "spotify:") {
		return s
	}
	u, err := url.Parse(s)
	if err != nil {
		return s
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	for i := 0; i < len(parts)-1; i++ {
		switch parts[i] {
		case "track", "playlist", "album", "artist", "show", "episode":
			return "spotify:" + parts[i] + ":" + parts[i+1]
		}
	}
	return s
}

func sendPlay(accessToken, uri string) (int, string, error) {
	var payload map[string]any
	if strings.HasPrefix(uri, "spotify:track:") || strings.HasPrefix(uri, "spotify:episode:") {
		payload = map[string]any{"uris": []string{uri}}
	} else {
		payload = map[string]any{"context_uri": uri}
	}

	b, err := json.Marshal(payload)
	if err != nil {
		return 0, "", err
	}

	req, err := http.NewRequest("PUT", "https://api.spotify.com/v1/me/player/play", bytes.NewReader(b))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body), nil
}

func play(input string) error {
	uri := normalizeURI(input)
	tok, err := getValidToken(false)
	if err != nil {
		return err
	}

	code, body, err := sendPlay(tok, uri)
	if err != nil {
		return err
	}
	if code == http.StatusUnauthorized {
		tok, err = getValidToken(true)
		if err != nil {
			return err
		}
		code, body, err = sendPlay(tok, uri)
		if err != nil {
			return err
		}
	}
	if code == http.StatusNoContent || code == http.StatusOK {
		return nil
	}
	if code == http.StatusNotFound {
		return fmt.Errorf("нет активного устройства Spotify (откройте Spotify и запустите что-нибудь разок): %s", body)
	}
	return fmt.Errorf("spotify api %d: %s", code, body)
}

func main() {
	if err := loadConfig(); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}
	
	if len(os.Args) < 2 {
		runHotkeys()
		return
	}

	if os.Args[1] == "--auth" {
		if err := doAuth(); err != nil {
			fmt.Fprintln(os.Stderr, "Ошибка:", err)
			os.Exit(1)
		}
		return
	}

	if err := play(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}
}