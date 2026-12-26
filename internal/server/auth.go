package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/argon2"
)

const (
	cookieName  = "sentinel_session"
	sessionLife = 30 * 24 * time.Hour
)

func randomToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
func randomID() string { b := make([]byte, 8); rand.Read(b); return hex.EncodeToString(b) }
func hashToken(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}
func same(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

// Two password hashes at a time: each uses 64 MB.
var hashSlots = make(chan struct{}, 2)

func derive(pw string, salt []byte) []byte {
	hashSlots <- struct{}{}
	defer func() { <-hashSlots }()
	return argon2.IDKey([]byte(pw), salt, 3, 64<<10, 2, 32)
}

func hashPassword(pw string) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	return "argon2id-3-64-2$" + hex.EncodeToString(salt) + "$" + hex.EncodeToString(derive(pw, salt))
}

func checkPassword(stored, pw string) bool {
	p := strings.Split(stored, "$")
	if len(p) != 3 || p[0] != "argon2id-3-64-2" {
		return false
	}
	salt, err := hex.DecodeString(p[1])
	return err == nil && same(p[2], hex.EncodeToString(derive(pw, salt)))
}

// limiter allows n attempts per address in each window.
type limiter struct {
	mu   sync.Mutex
	n    int
	per  time.Duration
	seen map[string][]time.Time
}

func newLimiter(n int, per time.Duration) *limiter {
	return &limiter{n: n, per: per, seen: map[string][]time.Time{}}
}

func (l *limiter) allow(who string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if len(l.seen) > 5000 {
		for k, t := range l.seen {
			if now.Sub(t[len(t)-1]) > l.per {
				delete(l.seen, k)
			}
		}
	}
	keep := l.seen[who][:0]
	for _, t := range l.seen[who] {
		if now.Sub(t) < l.per {
			keep = append(keep, t)
		}
	}
	ok := len(keep) < l.n
	if ok {
		keep = append(keep, now)
	}
	l.seen[who] = keep
	return ok
}

func remoteIP(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

type userKey struct{}

func (s *Server) userOf(r *http.Request) string {
	c, err := r.Cookie(cookieName)
	if err != nil || len(c.Value) > 100 {
		return ""
	}
	var user string
	if s.db.QueryRow("SELECT user FROM sessions WHERE hash = ? AND expires > ?", hashToken(c.Value), time.Now().UnixMilli()).Scan(&user) != nil {
		return ""
	}
	return user
}

func (s *Server) signedIn(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := s.userOf(r)
		if u == "" {
			fail(w, http.StatusUnauthorized, "Sign in first")
			return
		}
		h(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
	}
}

func who(r *http.Request) string { u, _ := r.Context().Value(userKey{}).(string); return u }

func (s *Server) needsSetup() (bool, error) {
	var n int
	err := s.db.QueryRow("SELECT count(*) FROM users").Scan(&n)
	return n == 0, err
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, user string) error {
	t := randomToken()
	now := time.Now()
	if _, err := s.db.Exec("DELETE FROM sessions WHERE expires < ?", now.UnixMilli()); err != nil {
		return err
	}
	if _, err := s.db.Exec("INSERT INTO sessions VALUES (?, ?, ?)", hashToken(t), user, now.Add(sessionLife).UnixMilli()); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: t, Path: "/", MaxAge: int(sessionLife / time.Second), HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode})
	return nil
}

func (s *Server) getSession(w http.ResponseWriter, r *http.Request) {
	setup, err := s.needsSetup()
	if err != nil {
		fail(w, 500, "The database did not answer")
		return
	}
	reply(w, map[string]any{"setup": setup, "user": s.userOf(r)})
}

func (s *Server) postSetup(w http.ResponseWriter, r *http.Request) {
	var b struct{ Code, User, Password string }
	if !decode(w, r, &b) {
		return
	}
	if !s.loginLimit.allow(remoteIP(r)) {
		fail(w, http.StatusTooManyRequests, "Too many attempts. Wait a minute and try again")
		return
	}
	s.setupMu.Lock()
	defer s.setupMu.Unlock()
	if setup, err := s.needsSetup(); err != nil || !setup {
		fail(w, http.StatusConflict, "An administrator already exists")
		return
	}
	if !same(strings.ToUpper(strings.TrimSpace(b.Code)), s.setupCode) {
		fail(w, http.StatusForbidden, "That setup code is not right. It is printed when the server starts")
		return
	}
	b.User = clean(b.User, 40)
	if b.User == "" {
		fail(w, 400, "Choose a user name")
		return
	}
	if len(b.Password) < 10 || len(b.Password) > 200 {
		fail(w, 400, "Use a password of at least 10 characters")
		return
	}
	if _, err := s.db.Exec("INSERT INTO users VALUES (?, ?, ?)", b.User, hashPassword(b.Password), time.Now().UnixMilli()); err != nil {
		fail(w, 500, "The account could not be saved")
		return
	}
	s.clearSetupCode()
	s.db.audit(b.User, "setup", "administrator created")
	if err := s.startSession(w, r, b.User); err != nil {
		fail(w, 500, "The session could not be saved")
		return
	}
	reply(w, map[string]any{"setup": false, "user": b.User})
}

func (s *Server) postLogin(w http.ResponseWriter, r *http.Request) {
	var b struct{ User, Password string }
	if !decode(w, r, &b) {
		return
	}
	if !s.loginLimit.allow(remoteIP(r)) {
		fail(w, http.StatusTooManyRequests, "Too many attempts. Wait a minute and try again")
		return
	}
	var name, hash string
	err := s.db.QueryRow("SELECT name, hash FROM users WHERE name = ?", strings.TrimSpace(b.User)).Scan(&name, &hash)
	if err != nil {
		hash = s.dummyHash // spend the same time, so names cannot be guessed
	}
	if len(b.Password) > 200 || !checkPassword(hash, b.Password) || err != nil {
		s.db.audit(clean(b.User, 40), "sign-in failed", remoteIP(r))
		fail(w, http.StatusForbidden, "That user name and password do not match")
		return
	}
	if err := s.startSession(w, r, name); err != nil {
		fail(w, 500, "The session could not be saved")
		return
	}
	s.db.audit(name, "signed in", remoteIP(r))
	reply(w, map[string]any{"setup": false, "user": name})
}

func (s *Server) postLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		s.db.Exec("DELETE FROM sessions WHERE hash = ?", hashToken(c.Value))
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Path: "/", MaxAge: -1, HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode})
	w.WriteHeader(http.StatusNoContent)
}

// ResetAdmin removes the administrator so the setup screen appears again.
func ResetAdmin(dir string) error {
	db, err := openStore(dir)
	if err != nil {
		return err
	}
	defer db.Close()
	_, e1 := db.Exec("DELETE FROM sessions")
	_, e2 := db.Exec("DELETE FROM users")
	db.audit("console", "administrator reset", "")
	return errors.Join(e1, e2)
}

func setupCode() string {
	const abc = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	b := make([]byte, 12)
	rand.Read(b)
	for i := range b {
		b[i] = abc[int(b[i])%len(abc)]
	}
	return fmt.Sprintf("%s-%s-%s", b[:4], b[4:8], b[8:])
}
