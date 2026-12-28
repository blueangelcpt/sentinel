// Package server is the central Sentinel server: it takes reports from agents,
// keeps their state and history, and serves the web console.
package server

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"sentinel/internal/model"
)

// Config is sentinel-server.json. Both listeners default to this computer
// only; the owner opens them to the network explicitly.
type Config struct {
	DataDir   string `json:"dataDir"`
	Dashboard struct {
		Listen string `json:"listen"`
	} `json:"dashboard"`
	Agents struct {
		Listen string `json:"listen"`
		// Addresses agents should use, "host:port". Empty = work it out.
		Advertise []string `json:"advertise"`
		// Folder with agent binaries, for building install packages.
		Binaries string `json:"binaries"`
	} `json:"agents"`
}

func LoadConfig(path string) (Config, error) {
	var c Config
	b, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return c, err
	}
	if err == nil {
		d := json.NewDecoder(strings.NewReader(string(b)))
		d.DisallowUnknownFields()
		if err := d.Decode(&c); err != nil {
			return c, fmt.Errorf("%s: %w", path, err)
		}
	}
	c.DataDir = or(c.DataDir, "data")
	c.Dashboard.Listen = or(c.Dashboard.Listen, "127.0.0.1:8420")
	c.Agents.Listen = or(c.Agents.Listen, "127.0.0.1:8421")
	if c.Agents.Binaries == "" {
		exe, _ := os.Executable()
		c.Agents.Binaries = filepath.Join(filepath.Dir(exe), "agents")
	}
	return c, nil
}

type notification struct {
	Channel     string `json:"channel"`
	Enabled     bool   `json:"enabled"`
	Target      string `json:"target"`
	MinSeverity string `json:"minSeverity"`
}

type settings struct {
	Version       string         `json:"version"`
	SampleSeconds int            `json:"sampleSeconds"`
	SmartMinutes  int            `json:"smartMinutes"`
	Retention     retention      `json:"retention"`
	Notifications []notification `json:"notifications"`
}

func defaultSettings() settings {
	return settings{SampleSeconds: 2, SmartMinutes: 30, Retention: retention{1, 30, 365}, Notifications: []notification{
		{"ntfy", false, "", "critical"}, {"email", false, "", "critical"}, {"webhook", false, "", "warning"}}}
}

type Server struct {
	cfg         Config
	db          *store
	hist        *history
	cert        tls.Certificate
	fingerprint string
	dummyHash   string
	loginLimit  *limiter
	enrolLimit  *limiter
	setupMu     sync.Mutex
	setupCode   string

	mu             sync.Mutex
	key            string // enrolment key carried by install packages
	machines       map[string]*machine
	order          []string
	alerts         []*Alert
	events         []Event
	pending        map[string]*Pending
	rejected       map[string]time.Time
	limits         map[string]model.Limits
	limitOverrides map[string]model.Limits
	settings       settings
	stats          map[[2]string][3]float64
	subs           map[chan []byte]struct{}
}

func New(cfg Config) (*Server, error) {
	db, err := openStore(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	s := &Server{cfg: cfg, db: db, hist: newHistory(db), loginLimit: newLimiter(10, time.Minute), enrolLimit: newLimiter(60, time.Minute),
		dummyHash: hashPassword(randomToken()), machines: map[string]*machine{}, pending: map[string]*Pending{}, rejected: map[string]time.Time{},
		limits: map[string]model.Limits{}, limitOverrides: map[string]model.Limits{}, settings: defaultSettings(), subs: map[chan []byte]struct{}{}}
	if err := s.load(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Server) load() error {
	saved := map[string]model.Limits{}
	if _, err := s.db.setting("limits", &saved); err != nil {
		return err
	}
	for k, v := range defaultLimits {
		s.limits[k] = v
		if o, ok := saved[k]; ok {
			s.limits[k] = o
		}
	}
	if _, err := s.db.setting("limitOverrides", &s.limitOverrides); err != nil {
		return err
	}
	if _, err := s.db.setting("server", &s.settings); err != nil {
		return err
	}
	s.settings.Version = model.Version
	if ok, err := s.db.setting("enrolmentKey", &s.key); err != nil {
		return err
	} else if !ok {
		s.key = randomToken()
		if err := s.db.saveSetting("enrolmentKey", s.key); err != nil {
			return err
		}
	}
	var err error
	if s.cert, s.fingerprint, err = loadCert(s.cfg.DataDir); err != nil {
		return err
	}
	if s.stats, err = s.hist.dayStats(time.Now().UnixMilli()); err != nil {
		return err
	}
	if err := s.loadMachines(); err != nil {
		return err
	}
	if err := s.loadList("SELECT body FROM (SELECT body, last_at FROM alerts ORDER BY json_extract(body, '$.state') = 'resolved', last_at DESC LIMIT 500) ORDER BY last_at", func(b []byte) error {
		a := &Alert{}
		s.alerts = append(s.alerts, a)
		return json.Unmarshal(b, a)
	}); err != nil {
		return err
	}
	if err := s.loadList("SELECT body FROM events ORDER BY at DESC, id DESC LIMIT 500", func(b []byte) error {
		var e Event
		err := json.Unmarshal(b, &e)
		s.events = append(s.events, e)
		return err
	}); err != nil {
		return err
	}
	setup, err := s.needsSetup()
	if err != nil {
		return err
	}
	if setup {
		s.setupCode = setupCode()
		return os.WriteFile(s.codeFile(), []byte(s.setupCode+"\n"), 0o600)
	}
	return nil
}

func (s *Server) codeFile() string { return filepath.Join(s.cfg.DataDir, "setup-code.txt") }
func (s *Server) clearSetupCode()  { s.setupCode = randomToken(); os.Remove(s.codeFile()) }

func (s *Server) loadList(q string, f func([]byte) error) error {
	rows, err := s.db.Query(q)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var b []byte
		if err := rows.Scan(&b); err != nil {
			return err
		}
		if err := f(b); err != nil {
			return err
		}
	}
	return rows.Err()
}

func newMachine(id, tokenHash string) *machine {
	m := &machine{tokenHash: tokenHash, dirty: map[string]bool{}, breach: map[string]int{}, clear: map[string]int{}}
	m.view.ID, m.view.Connectivity, m.view.Health = id, "offline", "unknown"
	return m
}

func (s *Server) loadMachines() error {
	rows, err := s.db.Query("SELECT id, token_hash, last_seen, inventory, overrides, last_values FROM machines ORDER BY created, id")
	if err != nil {
		return err
	}
	defer rows.Close()
	now := time.Now()
	for rows.Next() {
		var id, hash, inv, own, vals string
		var seen *int64
		if err := rows.Scan(&id, &hash, &seen, &inv, &own, &vals); err != nil {
			return err
		}
		m := newMachine(id, hash)
		last := map[string]*float64{}
		if err := errors.Join(json.Unmarshal([]byte(inv), &m.inv), json.Unmarshal([]byte(own), &m.own), json.Unmarshal([]byte(vals), &last)); err != nil {
			return fmt.Errorf("machine %s: %w", id, err)
		}
		for n := range m.inv.Disks { // saved before the rule existed
			m.inv.Disks[n].Vendor = maker(m.inv.Disks[n].Vendor)
		}
		m.view.IP = m.inv.IP
		m.rebuild()
		s.applyStats(m)
		if seen != nil {
			m.seen, m.view.LastSeenAt = time.UnixMilli(*seen), seen
			for k, v := range last {
				if sn := m.view.Sensors[k]; sn != nil {
					sn.Value, sn.At = v, seen
				}
			}
		}
		m.view.Connectivity = s.connectivity(m, now)
		s.machines[id] = m
		if m.inv.OS != "" {
			s.order = append(s.order, id)
		}
	}
	return rows.Err()
}

func loadCert(dir string) (tls.Certificate, string, error) {
	cp, kp := filepath.Join(dir, "server.crt"), filepath.Join(dir, "server.key")
	if _, err := os.Stat(kp); errors.Is(err, os.ErrNotExist) {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return tls.Certificate{}, "", err
		}
		serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
		host, _ := os.Hostname()
		names := []string{"localhost"}
		if host != "" {
			names = append(names, host, host+".local")
		}
		t := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "Sentinel server"}, NotBefore: time.Now().Add(-24 * time.Hour), NotAfter: time.Now().AddDate(10, 0, 0),
			KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, DNSNames: names, BasicConstraintsValid: true, IPAddresses: append(lanIPs(), net.IPv4(127, 0, 0, 1))}
		der, err := x509.CreateCertificate(rand.Reader, t, t, &key.PublicKey, key)
		if err != nil {
			return tls.Certificate{}, "", err
		}
		kb, err := x509.MarshalPKCS8PrivateKey(key)
		if err != nil {
			return tls.Certificate{}, "", err
		}
		if err := errors.Join(os.WriteFile(cp, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644),
			os.WriteFile(kp, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: kb}), 0o600)); err != nil {
			return tls.Certificate{}, "", err
		}
	}
	c, err := tls.LoadX509KeyPair(cp, kp)
	if err != nil {
		return c, "", err
	}
	h := sha256.Sum256(c.Certificate[0])
	return c, hex.EncodeToString(h[:]), nil
}

// lanIPs lists this computer's private IPv4 addresses, without container and
// virtual bridges.
func lanIPs() (out []net.IP) {
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 || strings.HasPrefix(i.Name, "docker") || strings.HasPrefix(i.Name, "br-") || strings.HasPrefix(i.Name, "veth") || strings.HasPrefix(i.Name, "virbr") {
			continue
		}
		as, _ := i.Addrs()
		for _, a := range as {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
				out = append(out, n.IP)
			}
		}
	}
	return
}

func loopback(addr string) bool {
	h, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(h)
	return h == "localhost" || (ip != nil && ip.IsLoopback())
}

// Run serves until ctx ends, then saves what is still in memory.
func (s *Server) Run(ctx context.Context) error {
	defer s.db.Close()
	dl, err := net.Listen("tcp", s.cfg.Dashboard.Listen)
	if err != nil {
		return fmt.Errorf("dashboard: %w", err)
	}
	al, err := net.Listen("tcp", s.cfg.Agents.Listen)
	if err != nil {
		dl.Close()
		return fmt.Errorf("agents: %w", err)
	}
	scheme := "http"
	// Passwords never cross the network in clear text.
	if !loopback(s.cfg.Dashboard.Listen) {
		scheme = "https"
		dl = tls.NewListener(dl, &tls.Config{Certificates: []tls.Certificate{s.cert}, MinVersion: tls.VersionTLS12, NextProtos: []string{"http/1.1"}})
	}
	al = tls.NewListener(al, &tls.Config{Certificates: []tls.Certificate{s.cert}, MinVersion: tls.VersionTLS13})
	base := func(h http.Handler) *http.Server {
		return &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 32 << 10,
			ErrorLog: slog.NewLogLogger(slog.Default().Handler(), slog.LevelDebug), BaseContext: func(net.Listener) context.Context { return ctx }}
	}
	dash, agents := base(s.consoleHandler()), base(s.agentHandler())
	errs := make(chan error, 2)
	go func() { errs <- dash.Serve(dl) }()
	go func() { errs <- agents.Serve(al) }()
	slog.Info("Sentinel server started", "version", model.Version, "dashboard", scheme+"://"+dl.Addr().String(), "agents", "https://"+al.Addr().String(), "certificate", s.fingerprint)
	if setup, _ := s.needsSetup(); setup {
		slog.Info("first run: create the administrator in the dashboard", "setupCode", s.setupCode)
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); s.background(ctx) }()
	select {
	case <-ctx.Done():
	case err = <-errs:
	}
	sc, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s.mu.Lock()
	for c := range s.subs {
		delete(s.subs, c)
		close(c)
	}
	s.mu.Unlock()
	dash.Shutdown(sc)
	agents.Shutdown(sc)
	if ctx.Err() != nil {
		wg.Wait()
	}
	return errors.Join(err, s.hist.flush(), s.persist())
}

func (s *Server) background(ctx context.Context) {
	second := time.NewTicker(time.Second)
	defer second.Stop()
	var frame, save, stats, prune time.Time
	save, stats = time.Now(), time.Now()
	for {
		var now time.Time
		select {
		case <-ctx.Done():
			return
		case now = <-second.C:
		}
		s.mu.Lock()
		s.sweep(now)
		// Half a second of slack keeps a 2 s frame from slipping to 3 s.
		if now.Sub(frame) >= time.Duration(min(s.settings.SampleSeconds, 5))*time.Second-500*time.Millisecond {
			frame = now
			s.tick(now)
		}
		keep := s.settings.Retention
		s.mu.Unlock()
		if now.Sub(save) >= 30*time.Second {
			save = now
			if err := errors.Join(s.hist.flush(), s.persist()); err != nil {
				slog.Error("save readings", "error", err)
			}
		}
		if now.Sub(stats) >= 5*time.Minute {
			stats = now
			if st, err := s.hist.dayStats(now.UnixMilli()); err == nil {
				s.mu.Lock()
				s.stats = st
				for _, m := range s.machines {
					s.applyStats(m)
				}
				s.mu.Unlock()
			}
		}
		if now.Sub(prune) >= time.Hour {
			prune = now
			go s.hist.prune(keep, now.UnixMilli())
		}
	}
}
