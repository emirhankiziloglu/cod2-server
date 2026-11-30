package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"strings"
)

// Invite link: a public page friends open to join without typing console
// commands. The token is an HMAC of the current join password under a key
// kept in /config/panel, so changing the join password retires every old
// link. The page reveals the join password, which is the point: whoever
// has the link may join.

func loadInviteKey(dir string) ([]byte, error) {
	p := dir + "/invite.key"
	if b, err := os.ReadFile(p); err == nil && len(b) == 32 {
		return b, nil
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		return nil, err
	}
	return k, writeAtomic(p, k, 0o600)
}

func (a *App) inviteToken() string {
	a.mu.Lock()
	pw := a.settings.JoinPassword
	a.mu.Unlock()
	m := hmac.New(sha256.New, a.inviteKey)
	m.Write([]byte("invite:" + pw))
	return hex.EncodeToString(m.Sum(nil))[:32]
}

func (a *App) validInvite(tok string) bool {
	want := a.inviteToken()
	return len(tok) == len(want) && subtle.ConstantTimeCompare([]byte(tok), []byte(want)) == 1
}

// GET /api/invite (admin): the path of the current invite link.
func (a *App) getInvite(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"path": "/davet/" + a.inviteToken()})
}

// GET /davet/{token}: the invite page (static, fills itself from the API).
func (a *App) invitePage(w http.ResponseWriter, r *http.Request) {
	if !a.validInvite(r.PathValue("token")) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>Davet geçersiz</title><link rel="stylesheet" href="/davet.css"><main class="inv"><h1>Bu davet linki artık geçerli değil</h1><p>Sunucu şifresi değişmiş olabilir. Yeni linki sunucu sahibinden iste.</p></main>`))
		return
	}
	b, err := webFS.ReadFile("web/davet.html")
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex")
	w.Write(b)
}

type invitePlayer struct {
	Name  string `json:"name"`
	Score int    `json:"score"`
}

// GET /api/invite/{token}: what the invite page shows.
func (a *App) inviteInfo(w http.ResponseWriter, r *http.Request) {
	if !a.validInvite(r.PathValue("token")) {
		fail(w, http.StatusNotFound, "Davet geçersiz")
		return
	}
	a.lastViewedNow()
	a.mu.Lock()
	s := a.settings
	a.mu.Unlock()
	a.stMu.RLock()
	st := a.state
	a.stMu.RUnlock()
	players := []invitePlayer{}
	for _, p := range st.Players {
		players = append(players, invitePlayer{clean(p.Name), p.Score})
	}
	mapName := st.Map
	if m, ok := stockMap(st.Map); ok {
		mapName = m.Name
	}
	gt := st.Gametype
	for _, g := range Gametypes {
		if g.ID == st.Gametype {
			gt = g.Name
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"hostname":   clean(s.Hostname),
		"address":    env("PUBLIC_ADDRESS", "cod2.emirhankiziloglu.com:28960"),
		"password":   s.JoinPassword,
		"online":     st.Online,
		"map":        mapName,
		"gametype":   gt,
		"players":    players,
		"maxClients": st.MaxClients,
	})
}

// GET /davet/{token}/baglan.bat: a Windows shortcut that starts CoD2 and
// joins with the password. Works from the game folder, or from anywhere
// when the game is registered in the usual registry key.
func (a *App) inviteBat(w http.ResponseWriter, r *http.Request) {
	if !a.validInvite(r.PathValue("token")) {
		http.NotFound(w, r)
		return
	}
	a.mu.Lock()
	pw := a.settings.JoinPassword
	a.mu.Unlock()
	addr := env("PUBLIC_ADDRESS", "cod2.emirhankiziloglu.com:28960")
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="CoD2-baglan.bat"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Write([]byte(renderBat(addr, pw)))
}

func batQuote(s string) string {
	// cfgText already removed " ; \ and control characters; % is the
	// only character left that cmd expands inside a quoted set.
	return strings.ReplaceAll(s, "%", "%%")
}

func renderBat(addr, pw string) string {
	connect := `start "" "CoD2MP_s.exe" +connect ` + addr
	if pw != "" {
		connect = `start "" "CoD2MP_s.exe" +set password "%PW%" +connect ` + addr
	}
	lines := []string{
		"@echo off",
		"rem Starts Call of Duty 2 and joins " + addr,
		"rem Put this file next to CoD2MP_s.exe, or run it from anywhere if CoD2 is installed normally.",
		"setlocal",
		`set "PW=` + batQuote(pw) + `"`,
		`set "GAME="`,
		`if exist "%~dp0CoD2MP_s.exe" set "GAME=%~dp0"`,
		`if not defined GAME call :fromreg "HKLM\SOFTWARE\WOW6432Node\Activision\Call of Duty 2"`,
		`if not defined GAME call :fromreg "HKLM\SOFTWARE\Activision\Call of Duty 2"`,
		`if not defined GAME call :fromdir "%ProgramFiles(x86)%\Steam\steamapps\common\Call of Duty 2"`,
		`if not defined GAME call :fromdir "%ProgramFiles(x86)%\Activision\Call of Duty 2"`,
		`if not defined GAME call :fromdir "%ProgramFiles%\Activision\Call of Duty 2"`,
		`if not defined GAME call :fromdir "C:\Games\Call of Duty 2"`,
		`if not defined GAME goto notfound`,
		`cd /d "%GAME%"`,
		connect,
		"exit /b 0",
		"",
		":notfound",
		"echo.",
		"echo   Call of Duty 2 bulunamadi.",
		"echo   Bu dosyayi oyunun klasorune, CoD2MP_s.exe dosyasinin yanina kopyala",
		"echo   ve oradan tekrar cift tikla.",
		"echo.",
		"pause",
		"exit /b 1",
		"",
		":fromreg",
		// reg query prints the key, then "InstallPath  REG_SZ  <path>";
		// for /f skips blank lines, so skip=1 lands on the value line.
		`for /f "skip=1 tokens=2,*" %%a in ('reg query %1 /v InstallPath 2^>nul') do if /i "%%a"=="REG_SZ" if exist "%%b\CoD2MP_s.exe" set "GAME=%%b"`,
		"exit /b 0",
		"",
		":fromdir",
		`if exist "%~1\CoD2MP_s.exe" set "GAME=%~1"`,
		"exit /b 0",
		"",
	}
	return strings.Join(lines, "\r\n")
}
