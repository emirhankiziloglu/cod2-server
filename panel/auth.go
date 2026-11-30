package main

import (
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	cookieName   = "cod2panel"
	sessionTTL   = 7 * 24 * time.Hour
	pbkdf2Rounds = 210_000
	maxFails     = 5
	lockFor      = 15 * time.Minute
)

type passwordHash struct {
	Salt string `json:"salt"`
	Hash string `json:"hash"`
	Iter int    `json:"iter"`
}

type Auth struct {
	dir     string
	mu      sync.Mutex
	hash    passwordHash
	key     []byte
	fails   map[string]*failRec
}

type failRec struct {
	n     int
	until time.Time
}

func randomString(n int) string {
	const alphabet = "abcdefghjkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, n)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(b)
}

func hashPassword(pw string) (passwordHash, error) {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	h, err := pbkdf2.Key(sha256.New, pw, salt, pbkdf2Rounds, 32)
	if err != nil {
		return passwordHash{}, err
	}
	return passwordHash{Salt: hex.EncodeToString(salt), Hash: hex.EncodeToString(h), Iter: pbkdf2Rounds}, nil
}

func (p passwordHash) verify(pw string) bool {
	salt, err1 := hex.DecodeString(p.Salt)
	want, err2 := hex.DecodeString(p.Hash)
	if err1 != nil || err2 != nil || p.Iter < 1 {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, pw, salt, p.Iter, len(want))
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}

// NewAuth loads (or creates) the admin password hash and the session key.
// On first start the password comes from PANEL_PASSWORD or is generated and
// written to <dir>/admin_password so the owner can read it once via SSH.
func NewAuth(dir string) (*Auth, error) {
	a := &Auth{dir: dir, fails: map[string]*failRec{}}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	keyPath := dir + "/session.key"
	key, err := os.ReadFile(keyPath)
	if err != nil || len(key) < 32 {
		key = make([]byte, 32)
		_, _ = rand.Read(key)
		if err := writeAtomic(keyPath, key, 0o600); err != nil {
			return nil, err
		}
	}
	a.key = key

	authPath := dir + "/auth.json"
	if b, err := os.ReadFile(authPath); err == nil && json.Unmarshal(b, &a.hash) == nil && a.hash.Hash != "" {
		return a, nil
	}
	pw := os.Getenv("PANEL_PASSWORD")
	generated := pw == ""
	if generated {
		pw = randomString(16)
	}
	if err := a.setPassword(pw); err != nil {
		return nil, err
	}
	if generated {
		// setPassword removes any old copy; write the fresh one afterwards.
		if err := writeAtomic(dir+"/admin_password", []byte(pw+"\n"), 0o600); err != nil {
			return nil, err
		}
	}
	return a, nil
}

func (a *Auth) setPassword(pw string) error {
	h, err := hashPassword(pw)
	if err != nil {
		return err
	}
	b, _ := json.Marshal(h)
	if err := writeAtomic(a.dir+"/auth.json", b, 0o600); err != nil {
		return err
	}
	a.mu.Lock()
	a.hash = h
	// rotating the key signs everyone out after a password change
	a.key = make([]byte, 32)
	_, _ = rand.Read(a.key)
	key := a.key
	a.mu.Unlock()
	_ = writeAtomic(a.dir+"/session.key", key, 0o600)
	_ = os.Remove(a.dir + "/admin_password")
	return nil
}

func clientIP(r *http.Request) string {
	// The panel is only reachable through Traefik, which sets X-Real-Ip.
	if ip := strings.TrimSpace(r.Header.Get("X-Real-Ip")); ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

var errLocked = errors.New("locked")

func (a *Auth) checkLogin(ip, pw string) error {
	a.mu.Lock()
	f := a.fails[ip]
	if f != nil && time.Now().Before(f.until) {
		a.mu.Unlock()
		return errLocked
	}
	h := a.hash
	a.mu.Unlock()

	ok := h.verify(pw)

	a.mu.Lock()
	defer a.mu.Unlock()
	if ok {
		delete(a.fails, ip)
		return nil
	}
	if f == nil || time.Now().After(f.until.Add(lockFor)) {
		f = &failRec{}
		a.fails[ip] = f
	}
	f.n++
	if f.n >= maxFails {
		f.until = time.Now().Add(lockFor)
		f.n = 0
	}
	return errors.New("bad")
}

func (a *Auth) sign(payload string) string {
	a.mu.Lock()
	m := hmac.New(sha256.New, a.key)
	a.mu.Unlock()
	m.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (a *Auth) issue(w http.ResponseWriter, r *http.Request) {
	exp := strconv.FormatInt(time.Now().Add(sessionTTL).Unix(), 10)
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: exp + "." + a.sign(exp), Path: "/",
		HttpOnly: true, Secure: isHTTPS(r), SameSite: http.SameSiteStrictMode,
		MaxAge: int(sessionTTL.Seconds()),
	})
}

func (a *Auth) clear(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: isHTTPS(r), SameSite: http.SameSiteStrictMode})
}

func (a *Auth) valid(r *http.Request) bool {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return false
	}
	exp, sig, ok := strings.Cut(c.Value, ".")
	if !ok {
		return false
	}
	if subtle.ConstantTimeCompare([]byte(sig), []byte(a.sign(exp))) != 1 {
		return false
	}
	n, err := strconv.ParseInt(exp, 10, 64)
	return err == nil && time.Now().Unix() < n
}

func isHTTPS(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}
