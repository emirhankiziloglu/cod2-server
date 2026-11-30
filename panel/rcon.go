package main

import (
	"errors"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Game server UDP client (rcon + connectionless queries).
type GameClient struct {
	addr    string
	pwFile  string
	pwEnv   string
	mu      sync.Mutex
	lastCmd time.Time
}

var oob = []byte{0xff, 0xff, 0xff, 0xff}

func (g *GameClient) password() string {
	if g.pwEnv != "" {
		return g.pwEnv
	}
	b, err := os.ReadFile(g.pwFile)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// exchange sends one packet and collects all reply packets until the line
// goes quiet. Calls are serialised and spaced to stay friendly with the
// server's packet rate limiter.
func (g *GameClient) exchange(payload string, first, quiet time.Duration) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if wait := 60*time.Millisecond - time.Since(g.lastCmd); wait > 0 {
		time.Sleep(wait)
	}
	defer func() { g.lastCmd = time.Now() }()

	conn, err := net.DialTimeout("udp", g.addr, 2*time.Second)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	if _, err := conn.Write(append(append([]byte{}, oob...), []byte(payload)...)); err != nil {
		return "", err
	}
	var out strings.Builder
	buf := make([]byte, 65535)
	deadline := first
	got := false
	for {
		_ = conn.SetReadDeadline(time.Now().Add(deadline))
		n, err := conn.Read(buf)
		if err != nil {
			if got {
				return out.String(), nil
			}
			return "", errors.New("sunucu yanıt vermedi")
		}
		got = true
		pkt := buf[:n]
		if len(pkt) >= 4 && pkt[0] == 0xff {
			pkt = pkt[4:]
		}
		s := string(pkt)
		if strings.HasPrefix(s, "print\n") {
			s = s[len("print\n"):]
		}
		out.WriteString(s)
		deadline = quiet
	}
}

var errBadRcon = errors.New("RCON şifresi reddedildi")

func (g *GameClient) Rcon(cmd string) (string, error) {
	return g.RconWait(cmd, 1500*time.Millisecond)
}

// RconWait is Rcon with a custom wait for the first reply. Map loads block
// the server for several seconds before it answers, so map commands need
// a longer wait than ordinary ones.
func (g *GameClient) RconWait(cmd string, first time.Duration) (string, error) {
	pw := g.password()
	if pw == "" {
		return "", errors.New("RCON şifresi bulunamadı")
	}
	out, err := g.exchange("rcon "+pw+" "+cmd, first, 250*time.Millisecond)
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(strings.TrimSpace(out), "Invalid password") || strings.HasPrefix(strings.TrimSpace(out), "Bad rcon") {
		return "", errBadRcon
	}
	return out, nil
}

type ServerStatus struct {
	Vars    map[string]string
	Players []StatusPlayer
}

type StatusPlayer struct {
	Score int
	Ping  int
	Name  string
}

func (g *GameClient) GetStatus() (*ServerStatus, error) {
	out, err := g.exchange("getstatus\n", 1500*time.Millisecond, 120*time.Millisecond)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(out, "\n")
	if len(lines) < 2 || !strings.HasPrefix(lines[0], "statusResponse") {
		return nil, errors.New("beklenmeyen yanıt")
	}
	st := &ServerStatus{Vars: parseInfo(lines[1])}
	for _, l := range lines[2:] {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		parts := strings.SplitN(l, " ", 3)
		if len(parts) < 3 {
			continue
		}
		sc, _ := strconv.Atoi(parts[0])
		pg, _ := strconv.Atoi(parts[1])
		st.Players = append(st.Players, StatusPlayer{Score: sc, Ping: pg, Name: strings.Trim(parts[2], `"`)})
	}
	return st, nil
}

func parseInfo(s string) map[string]string {
	m := map[string]string{}
	parts := strings.Split(strings.TrimPrefix(s, `\`), `\`)
	for i := 0; i+1 < len(parts); i += 2 {
		m[strings.ToLower(parts[i])] = parts[i+1]
	}
	return m
}

// RconPlayer is one row of `rcon status`.
type RconPlayer struct {
	Num     int    `json:"num"`
	Score   int    `json:"score"`
	Ping    string `json:"ping"`
	Name    string `json:"name"`
	Address string `json:"address"`
	IP      string `json:"ip"`
	Rate    int    `json:"rate"`
	LastMsg int    `json:"lastMsg"`
}

// parseRconStatus reads:
// num score ping guid   name            lastmsg address               qport rate
func parseRconStatus(out string) (string, []RconPlayer) {
	var mapName string
	var players []RconPlayer
	for _, l := range strings.Split(out, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "map:") {
			mapName = strings.TrimSpace(strings.TrimPrefix(t, "map:"))
			continue
		}
		f := strings.Fields(t)
		if len(f) < 9 {
			continue
		}
		num, err := strconv.Atoi(f[0])
		if err != nil {
			continue
		}
		score, _ := strconv.Atoi(f[1])
		rate, _ := strconv.Atoi(f[len(f)-1])
		last, _ := strconv.Atoi(f[len(f)-4])
		addr := f[len(f)-3]
		name := strings.Join(f[4:len(f)-4], " ")
		ip := addr
		if h, _, err := net.SplitHostPort(addr); err == nil {
			ip = h
		}
		players = append(players, RconPlayer{Num: num, Score: score, Ping: f[2], Name: name, Address: addr, IP: ip, Rate: rate, LastMsg: last})
	}
	return mapName, players
}
