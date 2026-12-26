package server

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sentinel/internal/agent"
	"sentinel/internal/model"
)

type rig struct {
	t      *testing.T
	s      *Server
	dash   *httptest.Server
	agents *httptest.Server
	c      *http.Client
}

func newRig(t *testing.T) *rig {
	cfg := Config{DataDir: t.TempDir()}
	cfg.Agents.Listen = "127.0.0.1:8421"
	cfg.Agents.Binaries = t.TempDir()
	s, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	jar, _ := cookiejar.New(nil)
	r := &rig{t: t, s: s, dash: httptest.NewServer(s.consoleHandler()), agents: httptest.NewServer(s.agentHandler()), c: &http.Client{Jar: jar}}
	t.Cleanup(func() { r.dash.Close(); r.agents.Close(); s.db.Close() })
	return r
}

func (r *rig) do(method, path string, in, out any) int {
	r.t.Helper()
	b, _ := json.Marshal(in)
	q, _ := http.NewRequest(method, r.dash.URL+"/api/v1"+path, bytes.NewReader(b))
	w, err := r.c.Do(q)
	if err != nil {
		r.t.Fatal(err)
	}
	defer w.Body.Close()
	if out != nil {
		json.NewDecoder(w.Body).Decode(out)
	}
	return w.StatusCode
}

func (r *rig) signIn() {
	r.t.Helper()
	if c := r.do("POST", "/setup", map[string]string{"code": r.s.setupCode, "user": "ian", "password": "correct horse"}, nil); c != 200 {
		r.t.Fatal("setup", c)
	}
}

func (r *rig) agent(path, id, token string, in, out any) int {
	r.t.Helper()
	b, _ := json.Marshal(in)
	q, _ := http.NewRequest("POST", r.agents.URL+"/agent/v1/"+path, bytes.NewReader(b))
	q.Header.Set("X-Sentinel-Agent", id)
	q.Header.Set("Authorization", "Bearer "+token)
	w, err := http.DefaultClient.Do(q)
	if err != nil {
		r.t.Fatal(err)
	}
	defer w.Body.Close()
	if out != nil {
		json.NewDecoder(w.Body).Decode(out)
	}
	return w.StatusCode
}

const (
	mid = "0123456789abcdef0123"
	tok = "abcdefghijklmnopqrstuvwxyz0123456789"
)

func (r *rig) enrol(key string) int {
	return r.agent("enrol", mid, tok, model.EnrolRequest{ID: mid, Token: tok, Key: key, Name: "BLUE", OS: "windows"}, nil)
}

func inventory() *model.Inventory {
	return &model.Inventory{Name: "BLUE", OS: "windows", Sensors: []model.Sensor{
		{Key: "cpu.temp", Label: "CPU", Component: "processor", Quantity: "temperature", LimitClass: "cpu", Availability: "ok"},
		{Key: "cpu.util", Label: "Load", Component: "processor", Quantity: "percent", Availability: "ok"},
		{Key: "board.temp", Label: "Board", Component: "board", Quantity: "temperature", Availability: "missing-dependency"}}}
}

func (r *rig) report(seq uint64, inv *model.Inventory, vals map[string]*float64) int {
	return r.agent("report", mid, tok, model.Report{Boot: "b", Seq: seq, Inventory: inv, Values: vals}, nil)
}

type fleet struct {
	Machines []Machine
	Alerts   []Alert
	Events   []Event
	Pending  []Pending
}

func (r *rig) fleet() (f fleet) {
	r.t.Helper()
	if c := r.do("GET", "/fleet", nil, &f); c != 200 {
		r.t.Fatal("fleet", c)
	}
	return
}

func TestNothingWithoutSigningIn(t *testing.T) {
	r := newRig(t)
	for _, p := range []string{"GET /fleet", "GET /stream", "POST /history", "PATCH /settings", "GET /agent-package/sentinel-agent-windows.zip", "POST /enrolment-key", "DELETE /machines/x/credentials"} {
		m, path, _ := strings.Cut(p, " ")
		if c := r.do(m, path, map[string]any{}, nil); c != 401 {
			t.Errorf("%s: %d", p, c)
		}
	}
}

func TestSetupAndLogin(t *testing.T) {
	r := newRig(t)
	if c := r.do("POST", "/setup", map[string]string{"code": "WRONG", "user": "x", "password": "correct horse"}, nil); c != 403 {
		t.Fatal(c)
	}
	if c := r.do("POST", "/setup", map[string]string{"code": r.s.setupCode, "user": "x", "password": "short"}, nil); c != 400 {
		t.Fatal(c)
	}
	code := r.s.setupCode
	r.signIn()
	if c := r.do("POST", "/setup", map[string]string{"code": code, "user": "thief", "password": "correct horse"}, nil); c != 409 {
		t.Fatal("setup ran twice", c)
	}
	r.fleet()
	r.do("POST", "/logout", nil, nil)
	if c := r.do("GET", "/fleet", nil, nil); c != 401 {
		t.Fatal("session survived signing out", c)
	}
	if c := r.do("POST", "/login", map[string]string{"user": "ian", "password": "wrong"}, nil); c != 403 {
		t.Fatal(c)
	}
	if c := r.do("POST", "/login", map[string]string{"user": "ian", "password": "correct horse"}, nil); c != 200 {
		t.Fatal(c)
	}
	last := 0
	for range 12 {
		last = r.do("POST", "/login", map[string]string{"user": "nobody", "password": "guess"}, nil)
	}
	if last != 429 {
		t.Fatal("guessing is not slowed down", last)
	}
}

func TestOtherSitesAreRefused(t *testing.T) {
	r := newRig(t)
	r.signIn()
	q, _ := http.NewRequest("PATCH", r.dash.URL+"/api/v1/settings", strings.NewReader(`{"sampleSeconds":5}`))
	q.Header.Set("Origin", "https://evil.example")
	w, _ := r.c.Do(q)
	if w.StatusCode != 403 {
		t.Fatal(w.StatusCode)
	}
}

func TestKeyJoinsWithoutApproval(t *testing.T) {
	r := newRig(t)
	r.signIn()
	if c := r.enrol(r.s.key); c != 200 {
		t.Fatal(c)
	}
	if n := len(r.fleet().Machines); n != 0 {
		t.Fatal("a machine without an inventory must not show", n)
	}
	r.report(1, inventory(), map[string]*float64{"cpu.temp": ptr(40.0), "cpu.util": ptr(0.0), "board.temp": ptr(1.0), "made.up": ptr(1.0)})
	m := r.fleet().Machines[0]
	if m.Name != "BLUE" || m.Connectivity != "online" || m.Health != "healthy" || *m.Sensors["cpu.temp"].Value != 40 {
		t.Fatalf("%+v", m)
	}
	if v := m.Sensors["cpu.util"].Value; v == nil || *v != 0 {
		t.Fatal("a measured zero was lost")
	}
	if m.Sensors["board.temp"].Value != nil || m.Sensors["made.up"] != nil {
		t.Fatal("a reading appeared for a sensor that has none")
	}
	if c := r.agent("report", mid, "someone-else", model.Report{}, nil); c != 401 {
		t.Fatal(c)
	}
	if c := r.agent("enrol", mid, tok+"x", model.EnrolRequest{ID: mid, Token: tok + "x", Key: r.s.key, OS: "windows"}, nil); c != 409 {
		t.Fatal("identity taken over", c)
	}
}

func TestWithoutKeyWaitsForApproval(t *testing.T) {
	r := newRig(t)
	r.signIn()
	if c := r.enrol("wrong"); c != 202 {
		t.Fatal(c)
	}
	if c := r.report(1, inventory(), nil); c != 401 {
		t.Fatal("a waiting agent could report", c)
	}
	p := r.fleet().Pending
	if len(p) != 1 || p[0].Fingerprint != model.Fingerprint(tok) {
		t.Fatal(p)
	}
	r.do("PUT", "/pairing/"+mid, map[string]bool{"approve": true}, nil)
	if c := r.enrol(""); c != 200 {
		t.Fatal(c)
	}
}

func TestRevokedNeedsApprovalDespiteKey(t *testing.T) {
	r := newRig(t)
	r.signIn()
	r.enrol(r.s.key)
	r.report(1, inventory(), map[string]*float64{"cpu.temp": ptr(40.0)})
	r.s.hist.flush()
	if c := r.do("DELETE", "/machines/"+mid+"/credentials", nil, nil); c != 204 {
		t.Fatal(c)
	}
	if c := r.report(2, nil, nil); c != 401 {
		t.Fatal(c)
	}
	if c := r.enrol(r.s.key); c != 202 {
		t.Fatal("a removed computer came back by itself", c)
	}
	var n int
	r.s.db.QueryRow("SELECT count(*) FROM history").Scan(&n)
	if n != 0 {
		t.Fatal("history left behind", n)
	}
	r.do("PUT", "/pairing/"+mid, map[string]bool{"approve": false}, nil)
	if c := r.enrol(r.s.key); c != 403 {
		t.Fatal(c)
	}
}

func TestRepeatsAndLateReportsAreIgnored(t *testing.T) {
	r := newRig(t)
	r.signIn()
	r.enrol(r.s.key)
	r.report(5, inventory(), map[string]*float64{"cpu.temp": ptr(50.0)})
	r.report(5, nil, map[string]*float64{"cpu.temp": ptr(99.0)})
	r.report(4, nil, map[string]*float64{"cpu.temp": ptr(99.0)})
	if v := *r.fleet().Machines[0].Sensors["cpu.temp"].Value; v != 50 {
		t.Fatal(v)
	}
	if c := r.agent("report", mid, tok, model.Report{Boot: "restarted", Seq: 1, Values: map[string]*float64{"cpu.temp": ptr(51.0)}}, nil); c != 200 {
		t.Fatal(c)
	}
	if v := *r.fleet().Machines[0].Sensors["cpu.temp"].Value; v != 51 {
		t.Fatal("a restarted agent was ignored", v)
	}
}

func TestAlertHoldsAndClearsWithHysteresis(t *testing.T) {
	r := newRig(t)
	r.signIn()
	r.enrol(r.s.key)
	seq := uint64(0)
	feed := func(vals ...float64) fleet {
		for _, v := range vals {
			seq++
			var inv *model.Inventory
			if seq == 1 {
				inv = inventory()
			}
			r.report(seq, inv, map[string]*float64{"cpu.temp": ptr(v)})
		}
		return r.fleet()
	}
	if f := feed(50, 90, 90, 50); len(f.Alerts) != 0 {
		t.Fatal("a short spike raised an alert")
	}
	f := feed(90, 90, 90)
	if len(f.Alerts) != 1 || f.Alerts[0].Severity != "warning" || f.Machines[0].Health != "warning" {
		t.Fatalf("%+v", f.Alerts)
	}
	id := url.PathEscape(f.Alerts[0].ID)
	if c := r.do("PUT", "/alerts/"+id+"/acknowledged", map[string]bool{"on": true}, nil); c != 204 {
		t.Fatal(c)
	}
	if f = feed(84.5, 84.5, 84.5); f.Alerts[0].State != "acknowledged" {
		t.Fatal("cleared inside the hysteresis band")
	}
	if f = feed(96); f.Alerts[0].Severity != "critical" || f.Alerts[0].State != "active" {
		t.Fatalf("getting worse must alert again: %+v", f.Alerts[0])
	}
	if f = feed(50, 50, 50); f.Alerts[0].State != "resolved" || f.Machines[0].Health != "healthy" {
		t.Fatalf("%+v", f.Alerts[0])
	}
}

func TestOfflineKeepsLastReadingsAcrossRestart(t *testing.T) {
	r := newRig(t)
	r.signIn()
	r.enrol(r.s.key)
	r.report(1, inventory(), map[string]*float64{"cpu.temp": ptr(44.0)})
	r.do("PATCH", "/machines/"+mid, map[string]string{"name": "My PC", "group": "Desk"}, nil)
	r.s.mu.Lock()
	r.s.sweep(time.Now().Add(30 * time.Second))
	if c := r.s.machines[mid].view.Connectivity; c != "stale" {
		t.Error(c)
	}
	r.s.sweep(time.Now().Add(61 * time.Second))
	r.s.machines[mid].seen = time.Now().Add(-time.Hour)
	r.s.mu.Unlock()
	if m := r.fleet().Machines[0]; m.Connectivity != "offline" || m.Health != "unknown" || *m.Sensors["cpu.temp"].Value != 44 {
		t.Fatalf("%+v", m)
	}
	if err := r.s.persist(); err != nil {
		t.Fatal(err)
	}
	again, err := New(r.s.cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer again.db.Close()
	m := again.machines[mid].view
	if m.Name != "My PC" || m.Group != "Desk" || m.Connectivity != "offline" || *m.Sensors["cpu.temp"].Value != 44 || again.fingerprint != r.s.fingerprint {
		t.Fatalf("%+v", m)
	}
}

func TestHistoryKeepsSpikesAndGaps(t *testing.T) {
	r := newRig(t)
	now := time.Now().UnixMilli()
	from := now - now%60_000 - 600_000
	id := [2]string{"m", "cpu.temp"}
	put := func(at int64, v float64) { r.s.hist.record("m", at, map[string]*float64{"cpu.temp": &v}) }
	put(from+1000, 40)
	put(from+3000, 95)
	if err := r.s.hist.flush(); err != nil {
		t.Fatal(err)
	}
	put(from+5000, 45) // the same bucket, once in the database and once in memory
	check := func() {
		t.Helper()
		times, res, err := r.s.hist.query([][2]string{id}, from, from+600_000, 60, retention{1, 30, 365}, 2000)
		if err != nil || len(times) != 60 {
			t.Fatal(err, len(times))
		}
		if *res[0].Min[0] != 40 || *res[0].Max[0] != 95 || *res[0].Avg[0] != 60 || res[0].Avg[1] != nil {
			t.Fatal(*res[0].Min[0], *res[0].Max[0], *res[0].Avg[0])
		}
	}
	check()
	r.s.hist.flush()
	check()
	// Asking for finer detail than is stored must not invent gaps.
	times, _, _ := r.s.hist.query([][2]string{id}, from, from+60_000, 360, retention{1, 30, 365}, 2000)
	if len(times) != 6 {
		t.Fatal(len(times))
	}
	r.s.hist.prune(retention{1, 1, 1}, now+3*86_400_000)
	var n int
	r.s.db.QueryRow("SELECT count(*) FROM history").Scan(&n)
	if n != 0 {
		t.Fatal(n)
	}
}

func TestStreamStartsWithSnapshotThenFrames(t *testing.T) {
	r := newRig(t)
	r.signIn()
	r.enrol(r.s.key)
	r.report(1, inventory(), map[string]*float64{"cpu.temp": ptr(40.0)})
	w, err := r.c.Get(r.dash.URL + "/api/v1/stream")
	if err != nil {
		t.Fatal(err)
	}
	defer w.Body.Close()
	sc := bufio.NewScanner(w.Body)
	sc.Buffer(nil, 1<<20)
	next := func() string {
		for sc.Scan() {
			if s, ok := strings.CutPrefix(sc.Text(), "data: "); ok {
				return s
			}
		}
		t.Fatal("stream ended")
		return ""
	}
	if s := next(); !strings.Contains(s, `"type":"snapshot"`) || !strings.Contains(s, "BLUE") {
		t.Fatal(s)
	}
	r.report(2, nil, map[string]*float64{"cpu.temp": ptr(41.0)})
	r.s.mu.Lock()
	r.s.tick(time.Now())
	r.s.mu.Unlock()
	if s := next(); !strings.Contains(s, `"type":"frame"`) || !strings.Contains(s, `"cpu.temp":41`) {
		t.Fatal(s)
	}
}

func TestBadInventoryIsRefused(t *testing.T) {
	r := newRig(t)
	r.signIn()
	r.enrol(r.s.key)
	for _, f := range []func(*model.Inventory){
		func(i *model.Inventory) { i.Sensors[0].Key = "../../x" },
		func(i *model.Inventory) { i.OS = "<script>" },
		func(i *model.Inventory) { i.Disks = []model.Disk{{ID: "a/b", Kind: "ssd"}} },
	} {
		inv := inventory()
		f(inv)
		if c := r.report(1, inv, nil); c != 400 {
			t.Error(c)
		}
	}
}

func TestNotificationsCannotPretendToWork(t *testing.T) {
	r := newRig(t)
	r.signIn()
	if c := r.do("PATCH", "/settings", map[string]any{"notifications": []notification{{"ntfy", true, "http://x", "critical"}}}, nil); c != 501 {
		t.Fatal(c)
	}
	if c := r.do("PATCH", "/settings", map[string]any{"sampleSeconds": 5}, nil); c != 204 || r.s.settings.SampleSeconds != 5 || len(r.s.settings.Notifications) != 3 {
		t.Fatal(c, r.s.settings)
	}
}

// The real agent, with the configuration from a real package, over pinned TLS.
func TestRealAgentEnrolsFromPackage(t *testing.T) {
	r := newRig(t)
	r.signIn()
	dir := filepath.Join(r.s.cfg.Agents.Binaries, "windows-amd64")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "sentinel-agent.exe"), []byte("MZ"), 0o644)
	w, err := r.c.Get(r.dash.URL + "/api/v1/agent-package/sentinel-agent-windows.zip")
	if err != nil || w.StatusCode != 200 {
		t.Fatal(err, w.StatusCode)
	}
	b, _ := io.ReadAll(w.Body)
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	f, err := z.Open("sentinel-agent/sentinel-agent.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg agent.Config
	json.NewDecoder(f).Decode(&cfg)
	ts := httptest.NewUnstartedServer(r.s.agentHandler())
	ts.TLS = tlsConfig(r.s)
	ts.StartTLS()
	defer ts.Close()
	cfg.Servers = []string{strings.TrimPrefix(ts.URL, "https://")}

	run := func(c agent.Config, d time.Duration, until func() bool) bool {
		dir := t.TempDir()
		b, _ := json.Marshal(c)
		p := filepath.Join(dir, "c.json")
		os.WriteFile(p, append([]byte("\xef\xbb\xbf"), b...), 0o600)
		a, err := agent.New(p, dir)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), d)
		defer cancel()
		done := make(chan struct{})
		go func() { a.Run(ctx); close(done) }()
		ok := false
		for ctx.Err() == nil && !ok {
			ok = until()
			time.Sleep(100 * time.Millisecond)
		}
		cancel()
		<-done
		return ok
	}
	bad := cfg
	bad.Fingerprint = fmt.Sprintf("%064d", 0)
	if run(bad, 4*time.Second, func() bool { return len(r.fleet().Machines)+len(r.fleet().Pending) > 0 }) {
		t.Fatal("the agent spoke to a server with the wrong certificate")
	}
	if !run(cfg, 15*time.Second, func() bool {
		f := r.fleet()
		return len(f.Machines) == 1 && f.Machines[0].Sensors["mem.used"] != nil && f.Machines[0].Sensors["mem.used"].Value != nil
	}) {
		t.Fatal("the agent did not appear by itself")
	}
}
