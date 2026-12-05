package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Limit struct {
	Time        int     `json:"time"`                  // minutes, 0 = unlimited
	Score       int     `json:"score"`                 // 0 = unlimited
	RoundLength float64 `json:"roundLength,omitempty"` // S&D only, minutes
}

type Settings struct {
	Hostname     string            `json:"hostname"`
	Motd         string            `json:"motd"`
	JoinPassword string            `json:"joinPassword"`
	MaxClients   int               `json:"maxClients"`
	Gametype     string            `json:"gametype"`
	Limits       map[string]Limit  `json:"limits"`
	Rotation     []string          `json:"rotation"`
	FriendlyFire int               `json:"friendlyFire"` // 0 off, 1 on, 2 reflect, 3 shared
	Killcam      bool              `json:"killcam"`
	TeamBalance  bool              `json:"teamBalance"`
	ForceRespawn bool              `json:"forceRespawn"`
	AllowVote    bool              `json:"allowVote"`
	FxHits       bool              `json:"fxHits"`     // coloured hitmarkers + headshot sound
	FxAnnounce   bool              `json:"fxAnnounce"` // HEADSHOT / multi kill / streak callouts
	FxAwards     bool              `json:"fxAwards"`   // awards on the end-of-match scoreboard
	FxStats      bool              `json:"fxStats"`    // own match stats on the TAB scoreboard
	FunMode      string            `json:"funMode"`    // "", gungame, headshots, pistols, snipers
	LowGravity   bool              `json:"lowGravity"`
	FastMove     bool              `json:"fastMove"`
	QuietAmbient bool              `json:"quietAmbient"`    // stop map ambient loops (footsteps)
	HiFiSound    bool              `json:"hifiSound"`       // push snd_khz 44 to clients
	Sprint       bool              `json:"sprint"`          // hold-breath key sprints (zk_libcod setSpeed)
	SprintPct    int               `json:"sprintPct"`       // speed-up in percent (50 = 1.5x)
	SprintSecs   int               `json:"sprintSecs"`      // stamina in seconds
	Disabled     []string          `json:"disabledWeapons"` // scr_allow_<id> 0
	Allies       map[string]string `json:"allies"`          // map id -> allied nation, only maps that differ from stock
	Axis         map[string]string `json:"axis"`            // map id -> axis nation, only maps that are not German
	Bans         []string          `json:"bans"`
}

type MapInfo struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Allies string `json:"allies"` // the map's own allied nation
}

// Stock CoD2 1.3 multiplayer maps (all support every stock game type).
var StockMaps = []MapInfo{
	{"mp_toujane", "Toujane, Tunus", "british"},
	{"mp_matmata", "Matmata, Tunus", "british"},
	{"mp_carentan", "Carentan, Fransa", "american"},
	{"mp_dawnville", "St. Mere Eglise, Fransa", "american"},
	{"mp_burgundy", "Burgundy, Fransa", "american"},
	{"mp_farmhouse", "Beltot, Fransa", "american"},
	{"mp_brecourt", "Brecourt, Fransa", "american"},
	{"mp_breakout", "Villers-Bocage, Fransa", "british"},
	{"mp_trainstation", "Caen, Fransa", "american"},
	{"mp_rhine", "Wallendar, Almanya", "american"},
	{"mp_decoy", "El Alamein, Mısır", "british"},
	{"mp_downtown", "Moskova, Rusya", "russian"},
	{"mp_leningrad", "Leningrad, Rusya", "russian"},
	{"mp_railyard", "Stalingrad, Rusya", "russian"},
	{"mp_harbor", "Rostov, Rusya", "russian"},
}

type GametypeInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Short string `json:"short"`
	Teams bool   `json:"teams"`
}

var Gametypes = []GametypeInfo{
	{"ctf", "Bayrak Kapmaca", "CTF", true},
	{"tdm", "Takım Ölüm Maçı", "TDM", true},
	{"sd", "Arama ve Yok Etme", "S&D", true},
	{"hq", "Karargâh", "HQ", true},
	{"dm", "Ölüm Maçı (herkes tek)", "DM", false},
}

func DefaultSettings() Settings {
	rot := make([]string, 0, len(StockMaps))
	for _, m := range StockMaps {
		rot = append(rot, m.ID)
	}
	host := os.Getenv("SV_HOSTNAME")
	if host == "" {
		host = "^1Emirhan ^7CoD2"
	}
	return Settings{
		Hostname:     host,
		Motd:         "Iyi oyunlar!",
		JoinPassword: os.Getenv("SERVER_PASSWORD"),
		MaxClients:   16,
		Gametype:     "ctf",
		Limits: map[string]Limit{
			"ctf": {Time: 30, Score: 6},
			"tdm": {Time: 20, Score: 200},
			"dm":  {Time: 15, Score: 50},
			"sd":  {Time: 0, Score: 7, RoundLength: 3},
			"hq":  {Time: 20, Score: 450},
		},
		Rotation:     rot,
		FriendlyFire: 0,
		Killcam:      true,
		TeamBalance:  true,
		ForceRespawn: false,
		AllowVote:    true,
		FxHits:       true,
		FxAnnounce:   true,
		FxAwards:     true,
		FxStats:      true,
		SprintPct:    50,
		SprintSecs:   5,
		Disabled:     []string{},
		Allies:       map[string]string{},
		Axis:         map[string]string{},
		Bans:         []string{},
	}
}

var mapIDRe = regexp.MustCompile(`^mp_[a-z0-9_]{1,40}$`)

func validGametype(g string) bool {
	for _, x := range Gametypes {
		if x.ID == g {
			return true
		}
	}
	return false
}

// cfgText removes characters that would break out of a quoted cfg string.
func cfgText(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		if r == '"' || r == ';' || r == '\\' || r == '\n' || r == '\r' || r < 32 {
			return -1
		}
		return r
	}, s)
	if len([]rune(s)) > max {
		s = string([]rune(s)[:max])
	}
	return strings.TrimSpace(s)
}

func (s *Settings) Normalize() error {
	s.Hostname = cfgText(s.Hostname, 60)
	if s.Hostname == "" {
		return errors.New("Sunucu adı boş olamaz")
	}
	s.Motd = cfgText(s.Motd, 120)
	s.JoinPassword = cfgText(s.JoinPassword, 32)
	if s.MaxClients < 2 || s.MaxClients > 32 {
		return errors.New("Oyuncu sınırı 2 ile 32 arasında olmalı")
	}
	if !validGametype(s.Gametype) {
		return errors.New("Geçersiz oyun modu")
	}
	if s.Limits == nil {
		s.Limits = map[string]Limit{}
	}
	def := DefaultSettings().Limits
	for _, g := range Gametypes {
		l, ok := s.Limits[g.ID]
		if !ok {
			l = def[g.ID]
		}
		if l.Time < 0 || l.Time > 240 {
			return fmt.Errorf("%s süre sınırı 0–240 dakika olmalı", g.Short)
		}
		if l.Score < 0 || l.Score > 10000 {
			return fmt.Errorf("%s skor sınırı 0–10000 olmalı", g.Short)
		}
		if g.ID == "sd" && (l.RoundLength < 1 || l.RoundLength > 10) {
			return errors.New("S&D raund süresi 1–10 dakika olmalı")
		}
		if g.ID != "sd" {
			l.RoundLength = 0
		}
		s.Limits[g.ID] = l
	}
	for k := range s.Limits {
		if !validGametype(k) {
			delete(s.Limits, k)
		}
	}
	seen := map[string]bool{}
	var rot []string
	for _, m := range s.Rotation {
		if mapIDRe.MatchString(m) && !seen[m] {
			seen[m] = true
			rot = append(rot, m)
		}
	}
	if len(rot) == 0 {
		return errors.New("Rotasyonda en az bir harita olmalı")
	}
	s.Rotation = rot
	if s.FriendlyFire < 0 || s.FriendlyFire > 3 {
		return errors.New("Geçersiz dost ateşi ayarı")
	}
	if s.SprintPct < 10 || s.SprintPct > 100 {
		return errors.New("Depar hız artışı %10–%100 arasında olmalı")
	}
	if s.SprintSecs < 2 || s.SprintSecs > 10 {
		return errors.New("Depar süresi 2–10 saniye olmalı")
	}
	if !validFunMode(s.FunMode) {
		return errors.New("Geçersiz eğlence modu")
	}
	s.Disabled = normalizeDisabled(s.Disabled)
	if len(s.Disabled) == len(Weapons) {
		return errors.New("En az bir silah açık kalmalı")
	}
	allies, axis, err := normalizeTeams(s.Allies, s.Axis)
	if err != nil {
		return err
	}
	s.Allies, s.Axis = allies, axis
	var bans []string
	seenIP := map[string]bool{}
	for _, b := range s.Bans {
		b = strings.TrimSpace(b)
		if ip := net.ParseIP(b); ip != nil && ip.To4() != nil && !seenIP[b] {
			seenIP[b] = true
			bans = append(bans, b)
		}
	}
	if len(bans) > 60 {
		return errors.New("En fazla 60 IP yasaklanabilir")
	}
	if bans == nil {
		bans = []string{}
	}
	s.Bans = bans
	return nil
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (s *Settings) Rotation2Cvar() string {
	var b strings.Builder
	b.WriteString("gametype " + s.Gametype)
	for _, m := range s.Rotation {
		b.WriteString(" map " + m)
	}
	return b.String()
}

// RenderCfg produces the complete server.cfg the game server executes.
func (s *Settings) RenderCfg() string {
	var b strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }
	w("// =====================================================================")
	w("//  MANAGED BY THE WEB PANEL - edits here are overwritten.")
	w("//  Change settings at https://cod2.emirhankiziloglu.com")
	w("// =====================================================================")
	w("")
	w("// ---- identity")
	w(`set sv_hostname "%s"`, s.Hostname)
	w(`set scr_motd "%s"`, s.Motd)
	w(`set g_password "%s"`, s.JoinPassword)
	w(`sets _Admin "Emirhan"`)
	w(`sets _Location "EU"`)
	w(`sets _Website "cod2.emirhankiziloglu.com"`)
	w("")
	w("// ---- network & stability (tuned for 8-16 players)")
	w("set sv_maxclients %d", s.MaxClients)
	w("set sv_privateClients 0")
	w("set sv_fps 20                  // CoD2 game logic is built for 20 Hz")
	w("set sv_maxRate 25000           // max per-client bandwidth")
	w("set g_forceRate 25000          // zk_libcod: no client stuck on low rate")
	w("set g_forceSnaps 20            // zk_libcod: one snapshot per server frame")
	w("set sv_minPing 0")
	w("set sv_maxPing 0")
	w("set sv_timeout 240             // only drop after 4 min of silence")
	w("set sv_zombietime 2")
	w("set sv_reconnectlimit 3")
	w("set sv_floodProtect 1")
	w("set sv_allowDownload 0         // stock maps only, nothing to download")
	w("set sv_wwwDownload 0")
	w("set sv_pure 1")
	w("set sv_kickBanTime 300")
	w("set g_antilag 1")
	w("set g_inactivity 0")
	w("set g_resetSlide 1             // zk_libcod movement fix")
	w("set sv_limitLocalRcon 0        // the panel talks over the internal network")
	w("set sv_logRcon 0               // panel actions are audited in the panel")
	w("set sv_logHeartbeats 0")
	w("set sv_genericServerErrorMessage 1")
	w("")
	w("// ---- logging")
	w("set logfile 1")
	w(`set g_log "games_mp.log"`)
	w("set g_logsync 1               // flush each line so the panel log is live")
	w("")
	w("// ---- gameplay")
	w("set scr_friendlyfire %d", s.FriendlyFire)
	w("set scr_killcam %d", b2i(s.Killcam))
	w("set scr_teambalance %d", b2i(s.TeamBalance))
	w("set scr_forcerespawn %d", b2i(s.ForceRespawn))
	w("set g_allowvote %d", b2i(s.AllowVote))
	w("set scr_allow_vote %d", b2i(s.AllowVote))
	w("set scr_drawfriend 1")
	w("set scr_spectatefree 0")
	w("set scr_spectateenemy 0")
	w("set g_deadChat 1")
	w("set sv_voice 1")
	w("set panel_fx_hits %d         // _panel_fx.gsc: hitmarkers + headshot sound", b2i(s.FxHits))
	w("set panel_fx_announce %d     // _panel_fx.gsc: kill callouts", b2i(s.FxAnnounce))
	w("set panel_fx_awards %d       // _panel_fx.gsc: awards at match end", b2i(s.FxAwards))
	w("set panel_fx_stats %d        // _panel_fx.gsc: own stats on TAB", b2i(s.FxStats))
	w(`set panel_fun "%s"            // _panel_fx.gsc fun mode, read at map load`, s.FunMode)
	w("set panel_quiet_ambient %d   // _panel_fx.gsc: no ambient loop, read at map load", b2i(s.QuietAmbient))
	w("set panel_snd44 %d           // _panel_fx.gsc: clients get snd_khz 44", b2i(s.HiFiSound))
	w("set panel_sprint %d          // _panel_fx.gsc: SHIFT (+holdbreath) sprint", b2i(s.Sprint))
	w("set panel_sprint_pct %d", s.SprintPct)
	w("set panel_sprint_time %d", s.SprintSecs)
	grav, speed := 800, 190
	if s.LowGravity {
		grav = 350
	}
	if s.FastMove {
		speed = 250
	}
	w("set g_gravity %d", grav)
	w("set g_speed %d", speed)
	w(`set scr_allies ""             // per-map teams are set in the map scripts`)
	w(`set scr_axis ""`)
	w("")
	w("// ---- weapons (stock _weapons.gsc re-reads these during the match)")
	off := map[string]bool{}
	for _, id := range s.Disabled {
		off[id] = true
	}
	for _, wp := range Weapons {
		w("set scr_allow_%s %d", wp.ID, b2i(!off[wp.ID]))
	}
	w("")
	w("// ---- game type limits")
	for _, g := range Gametypes {
		l := s.Limits[g.ID]
		w("set scr_%s_timelimit %d", g.ID, l.Time)
		w("set scr_%s_scorelimit %d", g.ID, l.Score)
		if g.ID == "sd" {
			w("set scr_sd_roundlength %g", l.RoundLength)
			w("set scr_sd_roundlimit 0")
			w("set scr_sd_bombtimer 45")
			w("set scr_sd_graceperiod 15")
		}
	}
	w("")
	w("// ---- bans (zk_libcod IP filter)")
	w(`set g_banIPs "%s"`, strings.Join(s.Bans, " "))
	w("")
	w("// ---- rotation")
	w(`set g_gametype "%s"`, s.Gametype)
	w(`set sv_mapRotation "%s"`, s.Rotation2Cvar())
	return b.String()
}

// writeAtomic writes data to path via a temp file + rename.
func writeAtomic(path string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func loadSettings(path string) (Settings, bool, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return DefaultSettings(), false, nil
	}
	if err != nil {
		return Settings{}, false, err
	}
	s := DefaultSettings()
	if err := json.Unmarshal(b, &s); err != nil {
		return Settings{}, false, err
	}
	if err := s.Normalize(); err != nil {
		return Settings{}, false, err
	}
	return s, true, nil
}

// FunModes are the _panel_fx.gsc fun modes ("" = normal play).
var FunModes = []GametypeInfo{
	{"", "Kapalı (normal oyun)", "", true},
	{"gungame", "Gun Game", "Her öldürmede silahın değişir; 25 silahın hepsini bitiren kazanır", true},
	{"headshots", "Sadece kafa", "Yalnızca kafaya isabet eden mermiler hasar verir", true},
	{"pistols", "Sadece tabanca", "Herkes yalnızca tabancayla doğar", true},
	{"snipers", "Sadece keskin nişancı", "Herkes kendi ulusunun dürbünlü tüfeği ve tabancasıyla doğar", true},
}

func validFunMode(m string) bool {
	for _, f := range FunModes {
		if f.ID == m {
			return true
		}
	}
	return false
}
