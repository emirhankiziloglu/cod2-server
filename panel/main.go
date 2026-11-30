package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web
var webFS embed.FS

// The server only answers a map command after the map has loaded (2–5 s on
// the live host), so map commands wait this long for the reply.
const mapLoadWait = 12 * time.Second

type App struct {
	cfgDir     string // /config (shared with the game server)
	gameDir    string // /data/main (stock iwd files, read-only)
	scriptWarn string // last script overlay problem, "" when fine
	inviteKey  []byte // HMAC key for invite links
	game       *GameClient
	auth       *Auth
	mu         sync.Mutex // guards settings + file writes
	settings   Settings

	stMu       sync.RWMutex
	state      State
	lastViewed time.Time
}

type State struct {
	Online     bool         `json:"online"`
	Error      string       `json:"error,omitempty"`
	Hostname   string       `json:"hostname"`
	Map        string       `json:"map"`
	Gametype   string       `json:"gametype"`
	MaxClients int          `json:"maxClients"`
	Password   bool         `json:"password"`
	Players    []RconPlayer `json:"players"`
	AvgPing    int          `json:"avgPing"`
	MaxPing    int          `json:"maxPing"`
	Limit      Limit        `json:"limit"`
	UpdatedAt  time.Time    `json:"updatedAt"`
	OnlineFor  string       `json:"onlineSince,omitempty"`
	since      time.Time
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "-healthcheck" {
		c := http.Client{Timeout: 2 * time.Second}
		res, err := c.Get("http://127.0.0.1" + env("LISTEN", ":8080") + "/healthz")
		if err != nil || res.StatusCode != 200 {
			os.Exit(1)
		}
		os.Exit(0)
	}
	cfgDir := env("CONFIG_DIR", "/config")
	app := &App{
		cfgDir:  cfgDir,
		gameDir: env("GAME_DIR", "/data/main"),
		game: &GameClient{
			addr:   env("GAME_ADDR", "cod2:28960"),
			pwFile: cfgDir + "/rcon_password",
			pwEnv:  os.Getenv("RCON_PASSWORD"),
		},
	}
	var err error
	if app.auth, err = NewAuth(cfgDir + "/panel"); err != nil {
		log.Fatalf("auth: %v", err)
	}
	if app.inviteKey, err = loadInviteKey(cfgDir + "/panel"); err != nil {
		log.Fatalf("invite key: %v", err)
	}
	s, existed, err := loadSettings(cfgDir + "/panel/settings.json")
	if err != nil {
		log.Fatalf("settings: %v", err)
	}
	app.settings = s
	if err := app.persist(); err != nil {
		log.Fatalf("persist: %v", err)
	}
	if !existed {
		log.Printf("first start: default settings written (gametype %s)", s.Gametype)
		go app.applyWhenReady()
	}

	go app.poll()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("POST /api/login", app.login)
	mux.HandleFunc("POST /api/logout", app.logout)
	mux.HandleFunc("GET /api/meta", app.authed(app.meta))
	mux.HandleFunc("GET /api/state", app.authed(app.getState))
	mux.HandleFunc("GET /api/settings", app.authed(app.getSettings))
	mux.HandleFunc("PUT /api/settings", app.authed(app.putSettings))
	mux.HandleFunc("POST /api/map", app.authed(app.changeMap))
	mux.HandleFunc("POST /api/action", app.authed(app.action))
	mux.HandleFunc("POST /api/players/{num}/kick", app.authed(app.kick))
	mux.HandleFunc("POST /api/players/{num}/ban", app.authed(app.banPlayer))
	mux.HandleFunc("POST /api/bans", app.authed(app.addBan))
	mux.HandleFunc("DELETE /api/bans/{ip}", app.authed(app.removeBan))
	mux.HandleFunc("POST /api/rcon", app.authed(app.rcon))
	mux.HandleFunc("GET /api/log", app.authed(app.gameLog))
	mux.HandleFunc("POST /api/password", app.authed(app.changePassword))
	mux.HandleFunc("GET /api/invite", app.authed(app.getInvite))
	mux.HandleFunc("GET /api/invite/{token}", app.inviteInfo)
	mux.HandleFunc("GET /davet/{token}", app.invitePage)
	mux.HandleFunc("GET /davet/{token}/baglan.bat", app.inviteBat)

	sub, _ := fs.Sub(webFS, "web")
	static := http.FileServerFS(sub)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		static.ServeHTTP(w, r)
	})

	addr := env("LISTEN", ":8080")
	log.Printf("panel listening on %s, game server %s", addr, app.game.addr)
	srv := &http.Server{Addr: addr, Handler: securityHeaders(mux), ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout: 20 * time.Second, WriteTimeout: 30 * time.Second, MaxHeaderBytes: 32 << 10}
	log.Fatal(srv.ListenAndServe())
}

func securityHeaders(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hd := w.Header()
		hd.Set("X-Content-Type-Options", "nosniff")
		hd.Set("X-Frame-Options", "DENY")
		hd.Set("Referrer-Policy", "no-referrer")
		hd.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		if isHTTPS(r) {
			hd.Set("Strict-Transport-Security", "max-age=31536000")
		}
		h.ServeHTTP(w, r)
	})
}

// ---------------------------------------------------------------- helpers

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func readJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 64<<10))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func (a *App) authed(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.auth.valid(r) {
			fail(w, http.StatusUnauthorized, "Oturum gerekli")
			return
		}
		// CSRF: state-changing calls must come from our own JS.
		if r.Method != http.MethodGet && r.Header.Get("X-Panel") != "1" {
			fail(w, http.StatusForbidden, "Geçersiz istek")
			return
		}
		a.lastViewedNow()
		h(w, r)
	}
}

func (a *App) audit(r *http.Request, format string, args ...any) {
	line := fmt.Sprintf("%s %s %s\n", time.Now().UTC().Format(time.RFC3339), clientIP(r), fmt.Sprintf(format, args...))
	log.Print("audit: " + strings.TrimSpace(line))
	f, err := os.OpenFile(a.cfgDir+"/panel/audit.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err == nil {
		f.WriteString(line)
		f.Close()
	}
}

// persist writes settings.json and the rendered server.cfg.
func (a *App) persist() error {
	b, _ := json.MarshalIndent(a.settings, "", "  ")
	if err := writeAtomic(a.cfgDir+"/panel/settings.json", b, 0o600); err != nil {
		return err
	}
	main := a.cfgDir + "/main"
	if _, err := os.Stat(main + "/.panel-managed"); errors.Is(err, os.ErrNotExist) {
		if _, err := os.Stat(main + "/server.cfg"); err == nil {
			_ = os.Rename(main+"/server.cfg", main+"/server.cfg.pre-panel")
		}
	}
	if err := writeAtomic(main+"/server.cfg", []byte(a.settings.RenderCfg()), 0o644); err != nil {
		return err
	}
	if err := writeAtomic(main+"/.panel-managed", []byte("server.cfg is generated by the web panel\n"), 0o644); err != nil {
		return err
	}
	// Script overlays are extras: a failure leaves the stock scripts in
	// place and is reported, but never blocks saving the core settings.
	a.scriptWarn = ""
	if err := syncScripts(a.gameDir, main, &a.settings); err != nil {
		a.scriptWarn = err.Error()
		log.Printf("script overlay: %v", err)
	}
	return nil
}

// apply pushes the saved server.cfg into the running server. Limits,
// hostname, password etc. take effect at once; game type / max players
// take effect on the next map unless reload is true.
func (a *App) apply(reload bool) error {
	if _, err := a.game.Rcon("exec server.cfg"); err != nil {
		return err
	}
	_, _ = a.game.Rcon(`set sv_mapRotationCurrent ""`)
	if !reload {
		return nil
	}
	a.mu.Lock()
	s := a.settings
	a.mu.Unlock()
	a.stMu.RLock()
	cur := a.state.Map
	a.stMu.RUnlock()
	target := s.Rotation[0]
	if slices.Contains(s.Rotation, cur) {
		target = cur
	}
	_, err := a.game.RconWait("map "+target, mapLoadWait)
	return err
}

// applyWhenReady pushes freshly created settings once the game server is up.
// The server may still be loading a map (UDP replies stall for a few
// seconds), so keep retrying for up to ~5 minutes.
func (a *App) applyWhenReady() {
	for i := 0; i < 60; i++ {
		time.Sleep(5 * time.Second)
		if _, err := a.game.Rcon("serverinfo"); err != nil {
			continue
		}
		time.Sleep(3 * time.Second) // let a map load that just started finish
		if err := a.apply(true); err != nil {
			log.Printf("initial apply attempt %d failed: %v (retrying)", i+1, err)
			continue
		}
		log.Printf("initial settings applied to the running server")
		return
	}
	log.Printf("initial apply gave up; settings take effect on the next server restart")
}

// ---------------------------------------------------------------- polling

// lastViewedNow keeps the status poll fast while someone looks at it.
func (a *App) lastViewedNow() {
	a.stMu.Lock()
	a.lastViewed = time.Now()
	a.stMu.Unlock()
}

func (a *App) poll() {
	for {
		a.refresh()
		a.stMu.RLock()
		idle := time.Since(a.lastViewed) > 2*time.Minute
		a.stMu.RUnlock()
		if idle {
			time.Sleep(20 * time.Second)
		} else {
			time.Sleep(3 * time.Second)
		}
	}
}

func (a *App) refresh() {
	st := State{UpdatedAt: time.Now()}
	gs, err := a.game.GetStatus()
	if err != nil {
		st.Error = "Oyun sunucusuna ulaşılamıyor (yeniden başlıyor olabilir)"
	} else {
		st.Online = true
		st.Hostname = gs.Vars["sv_hostname"]
		st.Map = gs.Vars["mapname"]
		st.Gametype = gs.Vars["g_gametype"]
		st.MaxClients, _ = strconv.Atoi(gs.Vars["sv_maxclients"])
		if out, err := a.game.Rcon("status"); err == nil {
			m, players := parseRconStatus(out)
			if m != "" {
				st.Map = m
			}
			st.Players = players
		} else {
			st.Error = "RCON: " + err.Error()
			for i, p := range gs.Players {
				st.Players = append(st.Players, RconPlayer{Num: -1 - i, Name: p.Name, Score: p.Score, Ping: strconv.Itoa(p.Ping)})
			}
		}
		a.mu.Lock()
		st.Password = a.settings.JoinPassword != ""
		st.Limit = a.settings.Limits[st.Gametype]
		a.mu.Unlock()
	}
	if st.Players == nil {
		st.Players = []RconPlayer{}
	}
	sum, n := 0, 0
	for _, p := range st.Players {
		if v, err := strconv.Atoi(p.Ping); err == nil && v > 0 && v < 999 {
			sum += v
			n++
			st.MaxPing = max(st.MaxPing, v)
		}
	}
	if n > 0 {
		st.AvgPing = sum / n
	}
	a.stMu.Lock()
	if st.Online {
		if a.state.Online && !a.state.since.IsZero() {
			st.since = a.state.since
		} else {
			st.since = time.Now()
		}
		st.OnlineFor = st.since.UTC().Format(time.RFC3339)
	}
	a.state = st
	a.stMu.Unlock()
}

// ---------------------------------------------------------------- handlers

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-Panel") != "1" {
		fail(w, http.StatusForbidden, "Geçersiz istek")
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "Geçersiz istek")
		return
	}
	switch err := a.auth.checkLogin(clientIP(r), req.Password); {
	case errors.Is(err, errLocked):
		fail(w, http.StatusTooManyRequests, "Çok fazla hatalı deneme. 15 dakika sonra tekrar dene.")
	case err != nil:
		time.Sleep(400 * time.Millisecond)
		fail(w, http.StatusUnauthorized, "Şifre hatalı")
	default:
		a.auth.issue(w, r)
		a.audit(r, "login")
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	a.auth.clear(w, r)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) meta(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"maps": StockMaps, "gametypes": Gametypes, "nations": AlliedNations, "axisNations": AxisNations, "weapons": Weapons, "funModes": FunModes,
		"address": env("PUBLIC_ADDRESS", "cod2.emirhankiziloglu.com:28960"),
	})
}

func (a *App) getState(w http.ResponseWriter, r *http.Request) {
	a.stMu.RLock()
	st := a.state
	stale := time.Since(st.UpdatedAt) > 4*time.Second
	a.stMu.RUnlock()
	if stale {
		a.refresh()
		a.stMu.RLock()
		st = a.state
		a.stMu.RUnlock()
	}
	writeJSON(w, http.StatusOK, st)
}

func (a *App) getSettings(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	s := a.settings
	a.mu.Unlock()
	writeJSON(w, http.StatusOK, s)
}

func (a *App) putSettings(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Settings  Settings `json:"settings"`
		ReloadNow bool     `json:"reloadNow"`
	}
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "Geçersiz veri: "+err.Error())
		return
	}
	s := req.Settings
	if err := s.Normalize(); err != nil {
		fail(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	a.mu.Lock()
	old := a.settings
	s.Bans = old.Bans // bans are managed on their own page
	a.settings = s
	err := a.persist()
	if err != nil {
		a.settings = old
	}
	a.mu.Unlock()
	if err != nil {
		fail(w, http.StatusInternalServerError, "Kaydedilemedi: "+err.Error())
		return
	}
	a.audit(r, "settings saved (gametype=%s reload=%v)", s.Gametype, req.ReloadNow)
	a.mu.Lock()
	scriptWarn := a.scriptWarn
	a.mu.Unlock()
	if err := a.apply(req.ReloadNow); err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "warning": "Ayarlar kaydedildi ama sunucuya şimdi uygulanamadı (" + err.Error() + "). Sunucu yeniden başladığında geçerli olur."})
		return
	}
	go func() { time.Sleep(1500 * time.Millisecond); a.refresh() }()
	if scriptWarn != "" {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "warning": "Ayarlar kaydedildi, ama sunucu betikleri güncellenemedi: " + scriptWarn})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) changeMap(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Map      string `json:"map"`
		Gametype string `json:"gametype"`
	}
	if err := readJSON(r, &req); err != nil || !mapIDRe.MatchString(req.Map) {
		fail(w, http.StatusBadRequest, "Geçersiz harita")
		return
	}
	if req.Gametype != "" {
		if !validGametype(req.Gametype) {
			fail(w, http.StatusBadRequest, "Geçersiz oyun modu")
			return
		}
		if _, err := a.game.Rcon("g_gametype " + req.Gametype); err != nil {
			fail(w, http.StatusBadGateway, err.Error())
			return
		}
	}
	if _, err := a.game.RconWait("map "+req.Map, mapLoadWait); err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	a.audit(r, "map %s %s", req.Map, req.Gametype)
	go func() { time.Sleep(3 * time.Second); a.refresh() }()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func sayText(s string) string {
	return cfgText(s, 150)
}

func (a *App) action(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "Geçersiz istek")
		return
	}
	var cmd string
	switch req.Type {
	case "restart_map":
		cmd = "map_restart"
	case "next_map":
		cmd = "map_rotate"
	case "restart_server":
		cmd = "quit"
	case "say":
		t := sayText(req.Text)
		if t == "" {
			fail(w, http.StatusBadRequest, "Mesaj boş")
			return
		}
		cmd = `say "` + t + `"`
	default:
		fail(w, http.StatusBadRequest, "Bilinmeyen işlem")
		return
	}
	wait := mapLoadWait // map_restart / map_rotate block until the map is loaded
	if req.Type == "say" || req.Type == "restart_server" {
		wait = 1500 * time.Millisecond // quit never answers
	}
	_, err := a.game.RconWait(cmd, wait)
	if err != nil && req.Type != "restart_server" {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	a.audit(r, "action %s %s", req.Type, sayText(req.Text))
	go func() { time.Sleep(3 * time.Second); a.refresh() }()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) findPlayer(num int) (RconPlayer, bool) {
	a.stMu.RLock()
	defer a.stMu.RUnlock()
	for _, p := range a.state.Players {
		if p.Num == num {
			return p, true
		}
	}
	return RconPlayer{}, false
}

func (a *App) kick(w http.ResponseWriter, r *http.Request) {
	num, err := strconv.Atoi(r.PathValue("num"))
	p, ok := a.findPlayer(num)
	if err != nil || num < 0 || !ok {
		fail(w, http.StatusNotFound, "Oyuncu bulunamadı, liste yenilensin")
		return
	}
	if _, err := a.game.Rcon("clientkick " + strconv.Itoa(num)); err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	a.audit(r, "kick %d %s %s", num, p.Name, p.IP)
	go a.refresh()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) addBanIP(ip string) error {
	a.mu.Lock()
	if !slices.Contains(a.settings.Bans, ip) {
		if len(a.settings.Bans) >= 60 {
			a.mu.Unlock()
			return errors.New("En fazla 60 IP yasaklanabilir")
		}
		a.settings.Bans = append(a.settings.Bans, ip)
	}
	err := a.persist()
	a.mu.Unlock()
	if err != nil {
		return err
	}
	_, _ = a.game.Rcon("addip " + ip)
	return nil
}

func (a *App) banPlayer(w http.ResponseWriter, r *http.Request) {
	num, err := strconv.Atoi(r.PathValue("num"))
	p, ok := a.findPlayer(num)
	if err != nil || num < 0 || !ok || net.ParseIP(p.IP) == nil {
		fail(w, http.StatusNotFound, "Oyuncu bulunamadı, liste yenilensin")
		return
	}
	if err := a.addBanIP(p.IP); err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = a.game.Rcon("clientkick " + strconv.Itoa(num))
	a.audit(r, "ban %s (%s)", p.IP, p.Name)
	go a.refresh()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) addBan(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IP string `json:"ip"`
	}
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "Geçersiz istek")
		return
	}
	ip := net.ParseIP(strings.TrimSpace(req.IP))
	if ip == nil || ip.To4() == nil {
		fail(w, http.StatusUnprocessableEntity, "Geçerli bir IPv4 adresi gir (ör. 85.100.12.34)")
		return
	}
	if err := a.addBanIP(ip.String()); err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.audit(r, "ban %s", ip)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) removeBan(w http.ResponseWriter, r *http.Request) {
	ip := r.PathValue("ip")
	a.mu.Lock()
	i := slices.Index(a.settings.Bans, ip)
	if i < 0 {
		a.mu.Unlock()
		fail(w, http.StatusNotFound, "Bu IP listede yok")
		return
	}
	a.settings.Bans = slices.Delete(a.settings.Bans, i, i+1)
	err := a.persist()
	a.mu.Unlock()
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	_, _ = a.game.Rcon("removeip " + ip)
	a.audit(r, "unban %s", ip)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

var colorCode = regexp.MustCompile(`\^.`)

func (a *App) rcon(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Cmd string `json:"cmd"`
	}
	if err := readJSON(r, &req); err != nil || strings.TrimSpace(req.Cmd) == "" || len(req.Cmd) > 300 || strings.ContainsAny(req.Cmd, "\n\r") {
		fail(w, http.StatusBadRequest, "Geçersiz komut")
		return
	}
	lc := strings.ToLower(strings.TrimSpace(req.Cmd))
	if strings.HasPrefix(lc, "rcon_password") || strings.HasPrefix(lc, "set rcon_password") || strings.HasPrefix(lc, "seta rcon_password") {
		fail(w, http.StatusForbidden, "RCON şifresi panelden değiştirilemez")
		return
	}
	out, err := a.game.Rcon(strings.TrimSpace(req.Cmd))
	if err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	a.audit(r, "rcon %s", req.Cmd)
	writeJSON(w, http.StatusOK, map[string]string{"output": colorCode.ReplaceAllString(out, "")})
}

type LogEvent struct {
	T    string `json:"t"`
	Kind string `json:"kind"` // kill, chat, join, quit, game, other
	Text string `json:"text"`
}

func clean(s string) string { return colorCode.ReplaceAllString(s, "") }

func parseLogLine(l string) (LogEvent, bool) {
	l = strings.TrimRight(l, "\r")
	ts, rest, ok := strings.Cut(strings.TrimLeft(l, " "), " ")
	if !ok {
		return LogEvent{}, false
	}
	f := strings.Split(rest, ";")
	ev := LogEvent{T: ts}
	switch f[0] {
	case "K":
		if len(f) >= 13 {
			victim, attacker, weapon := clean(f[4]), clean(f[8]), f[9]
			if attacker == "" || f[6] == "-1" {
				ev.Kind, ev.Text = "kill", victim+" öldü ("+f[11]+")"
			} else if attacker == victim {
				ev.Kind, ev.Text = "kill", victim+" intihar etti"
			} else {
				hs := ""
				if f[12] == "head" {
					hs = " · kafadan"
				}
				ev.Kind, ev.Text = "kill", attacker+" → "+victim+" ("+weapon+hs+")"
			}
		}
	case "say", "sayteam":
		if len(f) >= 5 {
			msg := strings.TrimPrefix(clean(strings.Join(f[4:], ";")), "\x15")
			prefix := ""
			if f[0] == "sayteam" {
				prefix = "[takım] "
			}
			ev.Kind, ev.Text = "chat", prefix+clean(f[3])+": "+msg
		}
	case "J":
		if len(f) >= 4 {
			ev.Kind, ev.Text = "join", clean(f[3])+" katıldı"
		}
	case "Q":
		if len(f) >= 4 {
			ev.Kind, ev.Text = "quit", clean(f[3])+" ayrıldı"
		}
	case "A":
		// A;guid;num;team;name;action  (objective events: flags, bombs, HQ)
		if len(f) >= 6 {
			act := map[string]string{
				"ctf_pickup": "bayrağı aldı", "ctf_take": "bayrağı aldı", "ctf_captured": "bayrağı kaçırdı (sayı)",
				"ctf_returned": "bayrağı geri getirdi", "ctf_flag_return": "bayrağı geri getirdi",
				"bomb_plant": "bombayı kurdu", "bomb_defuse": "bombayı imha etti", "hq_capture": "karargâhı ele geçirdi", "hq_destroy": "karargâhı yok etti",
			}[f[5]]
			if act == "" {
				act = f[5]
			}
			ev.Kind, ev.Text = "game", clean(f[4])+" "+act
		}
	case "W":
		if len(f) >= 2 {
			ev.Kind, ev.Text = "game", "Kazanan: "+strings.Join(f[1:], " ")
		}
	case "D", "Weapon", "L":
		return LogEvent{}, false
	default:
		switch {
		case strings.HasPrefix(rest, "InitGame"):
			info := parseInfo(strings.TrimPrefix(rest, "InitGame: "))
			ev.Kind, ev.Text = "game", "Yeni harita: "+info["mapname"]+" ("+strings.ToUpper(info["g_gametype"])+")"
		case strings.HasPrefix(rest, "ExitLevel"):
			ev.Kind, ev.Text = "game", "Harita bitti"
		case strings.HasPrefix(rest, "ShutdownGame"), strings.HasPrefix(rest, "---"):
			return LogEvent{}, false
		default:
			if strings.TrimSpace(rest) == "" {
				return LogEvent{}, false
			}
			ev.Kind, ev.Text = "other", clean(rest)
		}
	}
	if ev.Kind == "" {
		return LogEvent{}, false
	}
	return ev, true
}

func (a *App) gameLog(w http.ResponseWriter, r *http.Request) {
	p := path.Join(a.cfgDir, "main", "games_mp.log")
	f, err := os.Open(p)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"events": []LogEvent{}})
		return
	}
	defer f.Close()
	const tail = 192 << 10
	st, _ := f.Stat()
	off := max(st.Size()-tail, 0)
	_, _ = f.Seek(off, io.SeekStart)
	b, _ := io.ReadAll(io.LimitReader(f, tail))
	lines := strings.Split(string(b), "\n")
	if off > 0 && len(lines) > 0 {
		lines = lines[1:]
	}
	events := make([]LogEvent, 0, 300)
	for i := len(lines) - 1; i >= 0 && len(events) < 300; i-- {
		if ev, ok := parseLogLine(lines[i]); ok {
			events = append(events, ev)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": events})
}

func (a *App) changePassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "Geçersiz istek")
		return
	}
	if err := a.auth.checkLogin(clientIP(r), req.Current); err != nil {
		fail(w, http.StatusUnauthorized, "Mevcut şifre hatalı")
		return
	}
	if len(req.New) < 10 || len(req.New) > 128 {
		fail(w, http.StatusUnprocessableEntity, "Yeni şifre en az 10 karakter olmalı")
		return
	}
	if err := a.auth.setPassword(req.New); err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	a.audit(r, "panel password changed")
	a.auth.issue(w, r)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
