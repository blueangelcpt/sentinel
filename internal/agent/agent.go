// Package agent enrols this computer and sends its readings. It only ever
// makes outbound connections, and accepts no commands.
package agent

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"sentinel/internal/collect"
	"sentinel/internal/model"
)

// Config comes with the install package.
type Config struct {
	Servers     []string `json:"servers"`     // host:port, tried in turn
	Fingerprint string   `json:"fingerprint"` // SHA-256 of the server's certificate
	Key         string   `json:"key"`         // lets this computer join without approval
}

// identity is made on first start and never leaves the data folder, except
// for the token, which only the pinned server ever sees.
type identity struct {
	ID    string `json:"id"`
	Token string `json:"token"`
}

type Agent struct {
	cfg    Config
	who    identity
	client *http.Client
	reg    *collect.Registry
	server int
	sample atomic.Int64 // seconds
	boot   string
	seq    uint64
}

func readJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	// PowerShell and Notepad may add a byte-order mark.
	return json.Unmarshal(bytes.TrimPrefix(b, []byte("\xef\xbb\xbf")), v)
}

func token(n int) []byte { b := make([]byte, n); rand.Read(b); return b }

func New(configPath, dir string) (*Agent, error) {
	a := &Agent{reg: collect.NewRegistry(), boot: hex.EncodeToString(token(8))}
	a.sample.Store(2)
	if err := readJSON(configPath, &a.cfg); err != nil {
		return nil, fmt.Errorf("configuration: %w", err)
	}
	a.cfg.Fingerprint = strings.ToLower(strings.ReplaceAll(a.cfg.Fingerprint, ":", ""))
	if len(a.cfg.Servers) == 0 || len(a.cfg.Fingerprint) != 64 {
		return nil, errors.New("the configuration needs a server address and the server's certificate fingerprint")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	p := filepath.Join(dir, "identity.json")
	err := readJSON(p, &a.who)
	if errors.Is(err, os.ErrNotExist) {
		a.who = identity{hex.EncodeToString(token(16)), base64.RawURLEncoding.EncodeToString(token(32))}
		b, _ := json.Marshal(a.who)
		tmp := p + ".new"
		if err = os.WriteFile(tmp, b, 0o600); err == nil {
			err = os.Rename(tmp, p)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("identity: %w", err)
	}
	if a.who.ID == "" || a.who.Token == "" {
		return nil, fmt.Errorf("identity: %s is damaged; delete it to enrol as a new computer", p)
	}
	a.client = &http.Client{Timeout: 15 * time.Second, Transport: &http.Transport{
		Proxy:               nil,
		DialContext:         (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		TLSHandshakeTimeout: 5 * time.Second,
		IdleConnTimeout:     90 * time.Second,
		ForceAttemptHTTP2:   true,
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS13,
			// The certificate is self-signed. Trust rests on its exact
			// fingerprint, checked below on every handshake.
			InsecureSkipVerify: true,
			VerifyConnection:   a.verify,
		},
	}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return a, nil
}

var errWrongServer = errors.New("the server's certificate does not match the expected fingerprint")

func (a *Agent) verify(c tls.ConnectionState) error {
	if len(c.PeerCertificates) == 0 {
		return errWrongServer
	}
	h := sha256.Sum256(c.PeerCertificates[0].Raw)
	if hex.EncodeToString(h[:]) != a.cfg.Fingerprint {
		return errWrongServer
	}
	return nil
}

func (a *Agent) post(ctx context.Context, path string, in, out any) (int, error) {
	b, err := json.Marshal(in)
	if err != nil {
		return 0, err
	}
	r, err := http.NewRequestWithContext(ctx, "POST", "https://"+a.cfg.Servers[a.server]+path, bytes.NewReader(b))
	if err != nil {
		return 0, err
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Sentinel-Agent", a.who.ID)
	r.Header.Set("Authorization", "Bearer "+a.who.Token)
	w, err := a.client.Do(r)
	if err != nil {
		return 0, err
	}
	defer w.Body.Close()
	body, err := io.ReadAll(io.LimitReader(w.Body, 64<<10))
	if err != nil {
		return 0, err
	}
	if w.StatusCode >= 400 {
		var e struct{ Error string }
		json.Unmarshal(body, &e)
		return w.StatusCode, fmt.Errorf("server answered %d: %s", w.StatusCode, e.Error)
	}
	return w.StatusCode, json.Unmarshal(body, out)
}

// Run collects and reports until ctx ends.
func (a *Agent) Run(ctx context.Context) error {
	slog.Info("Sentinel agent started", "version", model.Version, "id", a.who.ID, "fingerprint", model.Fingerprint(a.who.Token), "servers", a.cfg.Servers)
	done := make(chan struct{})
	go func() {
		defer close(done)
		collect.Run(ctx, a.reg, func() time.Duration { return time.Duration(a.sample.Load()) * time.Second })
	}()
	// Let the first scan finish, so the first inventory is already useful.
	sleep(ctx, 1500*time.Millisecond)
	a.report(ctx)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
	}
	return nil
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

func (a *Agent) enrol(ctx context.Context) (string, error) {
	inv, _ := a.reg.Inventory()
	var out model.EnrolReply
	code, err := a.post(ctx, "/agent/v1/enrol", model.EnrolRequest{ID: a.who.ID, Token: a.who.Token, Key: a.cfg.Key, Name: inv.Name, OS: inv.OS, OSVersion: inv.OSVersion, AgentVersion: model.Version}, &out)
	if code == http.StatusForbidden {
		return "rejected", nil
	}
	return out.State, err
}

func (a *Agent) report(ctx context.Context) {
	var sent uint64 // inventory generation the server has
	enrolled, last, fails := false, "", 0
	say := func(s string) {
		if s != last {
			slog.Info(s)
			last = s
		}
	}
	failed := func(err error) {
		if ctx.Err() != nil {
			return
		}
		say("cannot reach the server at " + a.cfg.Servers[a.server] + ": " + err.Error())
		a.server = (a.server + 1) % len(a.cfg.Servers)
		fails++
		// 1 s, 2 s, 4 s … up to 30 s, but only after every address was tried.
		sleep(ctx, min(30*time.Second, time.Second<<min(fails/len(a.cfg.Servers), 5)))
	}
	for ctx.Err() == nil {
		if !enrolled {
			state, err := a.enrol(ctx)
			switch {
			case err != nil:
				failed(err)
			case state == "enrolled":
				enrolled, sent, fails = true, 0, 0
				say("enrolled with " + a.cfg.Servers[a.server])
			case state == "rejected":
				say("the administrator rejected this computer; asking again every 5 minutes")
				sleep(ctx, 5*time.Minute)
			default:
				say("waiting for approval on the dashboard, fingerprint " + model.Fingerprint(a.who.Token))
				sleep(ctx, 5*time.Second)
			}
			continue
		}
		start := time.Now()
		a.seq++
		q := model.Report{Boot: a.boot, Seq: a.seq, Values: a.reg.Values()}
		gen := a.reg.Gen()
		if gen != sent {
			var inv model.Inventory
			inv, gen = a.reg.Inventory()
			q.Inventory = &inv
		}
		var out model.ReportReply
		code, err := a.post(ctx, "/agent/v1/report", q, &out)
		if code == http.StatusUnauthorized {
			enrolled = false
			say("the server no longer knows this computer; enrolling again")
			sleep(ctx, 2*time.Second)
			continue
		}
		if err != nil {
			failed(err)
			continue
		}
		if fails > 0 {
			say("connected again to " + a.cfg.Servers[a.server])
			fails = 0
		}
		sent = gen
		if out.NeedInventory {
			sent = 0
		}
		if out.SampleSeconds >= 1 && out.SampleSeconds <= 60 {
			a.sample.Store(int64(out.SampleSeconds))
		}
		a.reg.SmartMinutes.Store(int64(out.SmartMinutes))
		sleep(ctx, time.Duration(a.sample.Load())*time.Second-time.Since(start))
	}
}

// Check prints what this computer can read, without contacting any server.
func Check(ctx context.Context, w io.Writer) {
	reg := collect.NewRegistry()
	ctx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	collect.Run(ctx, reg, func() time.Duration { return 2 * time.Second })
	inv, _ := reg.Inventory()
	vals := reg.Values()
	fmt.Fprintf(w, "%s, %s, %s\n%s, %d cores, %d threads\n\nCapabilities\n", inv.Name, inv.OSVersion, inv.Board, inv.CPU.Model, len(inv.CPU.Cores), inv.CPU.Threads)
	for _, c := range inv.Capabilities {
		fmt.Fprintf(w, "  %-28s %-20s %s\n", c.Name, c.State, c.Detail)
	}
	fmt.Fprintln(w, "\nDisks")
	for _, d := range inv.Disks {
		fmt.Fprintf(w, "  %-9s %-5s %-28s %5d GB  SMART %s  %s\n", d.Device, d.Kind, d.Model, d.CapacityBytes/1e9, d.Smart, d.SmartDetail)
	}
	fmt.Fprintln(w, "\nReadings")
	for _, s := range inv.Sensors {
		v := "no reading, " + s.Availability + " " + s.Detail
		if x := vals[s.Key]; x != nil {
			v = fmt.Sprintf("%.2f %s (%s)", *x, s.Quantity, s.Source)
		}
		fmt.Fprintf(w, "  %-44s %s\n", s.Key, v)
	}
}
