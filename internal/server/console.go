package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"math"
	"net/http"
	"path"
	"strings"
	"time"

	"sentinel/internal/model"
	"sentinel/internal/webui"
)

var errTooMany = errors.New("this server has reached its limit of computers")

func reply(w http.ResponseWriter, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		fail(w, 500, "The reply could not be written")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(b)
}

func fail(w http.ResponseWriter, code int, text string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": text})
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
	if err != nil {
		fail(w, http.StatusRequestEntityTooLarge, "The request is too large")
		return false
	}
	if json.Unmarshal(b, v) != nil {
		fail(w, 400, "The request is not valid JSON")
		return false
	}
	return true
}

func (s *Server) consoleHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/session", s.getSession)
	mux.HandleFunc("POST /api/v1/setup", s.postSetup)
	mux.HandleFunc("POST /api/v1/login", s.postLogin)
	mux.HandleFunc("POST /api/v1/logout", s.postLogout)
	for p, h := range map[string]http.HandlerFunc{
		"GET /api/v1/fleet":                        s.getFleet,
		"GET /api/v1/stream":                       s.getStream,
		"POST /api/v1/history":                     s.postHistory,
		"PUT /api/v1/alerts/{id}/acknowledged":     s.putAcknowledged,
		"PUT /api/v1/alerts/{id}/muted":            s.putMuted,
		"PUT /api/v1/limits/{class}":               s.putLimits,
		"PUT /api/v1/limit-overrides/{id}":         s.putOverride,
		"PATCH /api/v1/machines/{id}":              s.patchMachine,
		"PATCH /api/v1/machines/{id}/disks/{disk}": s.patchDisk,
		"DELETE /api/v1/machines/{id}/credentials": s.revoke,
		"PATCH /api/v1/settings":                   s.patchSettings,
		"POST /api/v1/pairing":                     s.postPairing,
		"PUT /api/v1/pairing/{id}":                 s.putPairing,
		"POST /api/v1/enrolment-key":               s.rotateKey,
		"GET /api/v1/agent-package/{file}":         s.getPackage,
	} {
		mux.HandleFunc(p, s.signedIn(h))
	}
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) { fail(w, 404, "No such address") })
	mux.Handle("/", staticFiles(webui.FS()))
	csrf := http.NewCrossOriginProtection()
	csrf.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fail(w, http.StatusForbidden, "Requests from other sites are not accepted")
	}))
	return headers(csrf.Handler(mux))
}

func headers(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		x := w.Header()
		x.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'; object-src 'none'")
		x.Set("X-Content-Type-Options", "nosniff")
		x.Set("Referrer-Policy", "no-referrer")
		h.ServeHTTP(w, r)
	})
}

// staticFiles serves the console. Unknown paths are its own routes, so they
// get index.html.
func staticFiles(f fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		b, err := fs.ReadFile(f, p)
		if err != nil || strings.HasPrefix(path.Base(p), ".") {
			if strings.HasPrefix(p, "assets/") {
				http.NotFound(w, r)
				return
			}
			p = "index.html"
			if b, err = fs.ReadFile(f, p); err != nil {
				http.Error(w, "This server was built without the web console. Run ./build.sh.", http.StatusNotImplemented)
				return
			}
		}
		if strings.HasPrefix(p, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		http.ServeContent(w, r, p, time.Time{}, bytes.NewReader(b))
	})
}

func (s *Server) getFleet(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	reply(w, s.snapshot())
}

// getStream opens with a full snapshot, so a console that reconnects cannot
// keep showing something it missed the end of.
func (s *Server) getStream(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	rc.SetReadDeadline(time.Time{})
	c := make(chan []byte, 64)
	s.mu.Lock()
	if len(s.subs) >= 100 {
		s.mu.Unlock()
		fail(w, http.StatusServiceUnavailable, "Too many open consoles")
		return
	}
	first, err := json.Marshal(map[string]any{"type": "snapshot", "data": s.snapshot()})
	if err != nil {
		s.mu.Unlock()
		fail(w, 500, "The snapshot could not be written")
		return
	}
	s.subs[c] = struct{}{}
	s.mu.Unlock()
	defer func() { s.mu.Lock(); delete(s.subs, c); s.mu.Unlock() }()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	write := func(b []byte) bool {
		rc.SetWriteDeadline(time.Now().Add(15 * time.Second))
		_, e1 := w.Write([]byte("data: "))
		_, e2 := w.Write(b)
		_, e3 := w.Write([]byte("\n\n"))
		return errors.Join(e1, e2, e3, rc.Flush()) == nil
	}
	if !write(first) {
		return
	}
	check := time.NewTicker(time.Minute)
	defer check.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-check.C: // signing out elsewhere ends the stream too
			if s.userOf(r) == "" {
				return
			}
		case b, ok := <-c:
			if !ok || !write(b) {
				return
			}
		}
	}
}

func (s *Server) postHistory(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Keys     []string `json:"keys"`
		From, To float64
		Buckets  int
	}
	if !decode(w, r, &q) {
		return
	}
	if len(q.Keys) > 200 || q.Buckets < 1 || q.Buckets > 2000 || q.From < 0 || q.To-q.From < 1000 || q.To > 1e14 {
		fail(w, 400, "The history request is out of range")
		return
	}
	ids := make([][2]string, len(q.Keys))
	for i, k := range q.Keys {
		ids[i][0], ids[i][1], _ = strings.Cut(k, "/")
	}
	s.mu.Lock()
	keep, sample := s.settings.Retention, int64(s.settings.SampleSeconds)*1000
	s.mu.Unlock()
	times, res, err := s.hist.query(ids, int64(q.From), int64(q.To), q.Buckets, keep, sample)
	if err != nil {
		fail(w, 500, "The history could not be read")
		return
	}
	series := map[string]seriesResult{}
	for i, k := range q.Keys {
		series[k] = res[i]
	}
	reply(w, map[string]any{"times": times, "series": series})
}

func (s *Server) alert(id string) *Alert {
	for _, a := range s.alerts {
		if a.ID == id {
			return a
		}
	}
	return nil
}

func (s *Server) changeAlert(w http.ResponseWriter, r *http.Request, what string, f func(*Alert)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.alert(r.PathValue("id"))
	if a == nil || a.State == "resolved" {
		fail(w, 404, "That alert is no longer open")
		return
	}
	f(a)
	s.saveAlert(a)
	s.db.audit(who(r), what, a.Problem+": "+a.Subject)
	s.send("alerts", s.alertList())
	if m := s.machines[a.MachineID]; m != nil {
		s.refresh(m, time.Now())
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) putAcknowledged(w http.ResponseWriter, r *http.Request) {
	var b struct{ On bool }
	if !decode(w, r, &b) {
		return
	}
	s.changeAlert(w, r, "alert acknowledged", func(a *Alert) {
		a.State, a.AcknowledgedAt, a.MutedUntil = "active", nil, nil
		if b.On {
			a.State, a.AcknowledgedAt = "acknowledged", ptr(time.Now().UnixMilli())
		}
	})
}

func (s *Server) putMuted(w http.ResponseWriter, r *http.Request) {
	var b struct{ Until *float64 }
	if !decode(w, r, &b) {
		return
	}
	s.changeAlert(w, r, "alert muted", func(a *Alert) {
		a.State, a.MutedUntil = "active", nil
		if b.Until != nil && *b.Until > 0 && *b.Until < 1e14 {
			a.State, a.MutedUntil = "suppressed", ptr(int64(*b.Until))
		}
	})
}

func limitsOK(l model.Limits) bool {
	if math.Abs(l.Warn) > 1e6 || math.Abs(l.Crit) > 1e6 {
		return false
	}
	return (l.Direction == "above" && l.Warn <= l.Crit) || (l.Direction == "below" && l.Warn >= l.Crit)
}

func (s *Server) putLimits(w http.ResponseWriter, r *http.Request) {
	var l model.Limits
	if !decode(w, r, &l) {
		return
	}
	class := r.PathValue("class")
	if _, ok := defaultLimits[class]; !ok || !limitsOK(l) {
		fail(w, 400, "Those limits are not valid")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.limits[class]
	s.limits[class] = l
	if err := s.db.saveSetting("limits", s.limits); err != nil {
		s.limits[class] = old
		fail(w, 500, "The limits could not be saved")
		return
	}
	s.db.audit(who(r), "limits changed", class)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) putOverride(w http.ResponseWriter, r *http.Request) {
	var l *model.Limits
	if !decode(w, r, &l) {
		return
	}
	id := r.PathValue("id")
	mid, key, _ := strings.Cut(id, "/")
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.machines[mid]
	if m == nil || (l != nil && (m.view.Sensors[key] == nil || !limitsOK(*l))) {
		fail(w, 400, "Those limits are not valid")
		return
	}
	old, had := s.limitOverrides[id]
	if l == nil {
		delete(s.limitOverrides, id)
	} else {
		s.limitOverrides[id] = *l
	}
	if err := s.db.saveSetting("limitOverrides", s.limitOverrides); err != nil {
		if had {
			s.limitOverrides[id] = old
		} else {
			delete(s.limitOverrides, id)
		}
		fail(w, 500, "The limits could not be saved")
		return
	}
	s.db.audit(who(r), "sensor limits changed", id)
	w.WriteHeader(http.StatusNoContent)
}

// change edits a machine's overrides and saves them; f returns a complaint.
func (s *Server) change(w http.ResponseWriter, r *http.Request, f func(*machine) string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.machines[r.PathValue("id")]
	if m == nil {
		fail(w, 404, "That computer is not enrolled")
		return
	}
	before, _ := json.Marshal(m.own)
	undo := func() {
		m.own = overrides{}
		json.Unmarshal(before, &m.own)
	}
	if msg := f(m); msg != "" {
		undo()
		fail(w, 400, msg)
		return
	}
	b, _ := json.Marshal(m.own)
	if _, err := s.db.Exec("UPDATE machines SET overrides = ? WHERE id = ?", string(b), m.view.ID); err != nil {
		undo()
		fail(w, 500, "The change could not be saved")
		return
	}
	m.rebuild()
	s.db.audit(who(r), "computer changed", m.view.Name)
	s.send("machine", &m.view)
	s.refresh(m, time.Now())
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) patchMachine(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Name, Role, Icon, Group, Connectivity *string
		Bays                                  *bays
		BayLayout                             []*string
	}
	if !decode(w, r, &b) {
		return
	}
	s.change(w, r, func(m *machine) string {
		if b.Name != nil {
			if m.own.Name = clean(*b.Name, 40); m.own.Name == "" {
				return "A computer needs a name"
			}
		}
		if b.Group != nil {
			m.own.Group = clean(*b.Group, 40)
		}
		for _, x := range []struct {
			in  *string
			out *string
		}{{b.Role, &m.own.Role}, {b.Icon, &m.own.Icon}} {
			if x.in != nil {
				if !roles[*x.in] {
					return "Unknown role"
				}
				*x.out = *x.in
			}
		}
		if b.Bays != nil {
			if b.Bays.Count < 1 || b.Bays.Count > 128 || b.Bays.Columns < 1 || b.Bays.Columns > 24 {
				return "That bay layout is not valid"
			}
			m.own.Bays = b.Bays
		}
		if b.BayLayout != nil {
			if len(b.BayLayout) > 128 {
				return "That bay layout is not valid"
			}
			for _, id := range b.BayLayout {
				if id != nil && !idOK.MatchString(*id) {
					return "That bay layout is not valid"
				}
			}
			m.own.BayLayout = b.BayLayout
		}
		if b.Connectivity != nil {
			if *b.Connectivity != "maintenance" && *b.Connectivity != "online" {
				return "Only maintenance can be set by hand"
			}
			m.own.Maintenance = *b.Connectivity == "maintenance"
		}
		return ""
	})
}

func (s *Server) patchDisk(w http.ResponseWriter, r *http.Request) {
	var b map[string]json.RawMessage
	if !decode(w, r, &b) {
		return
	}
	disk := r.PathValue("disk")
	s.change(w, r, func(m *machine) string {
		found := false
		for _, d := range m.inv.Disks {
			found = found || d.ID == disk
		}
		if !found {
			return "That disk is not in this computer"
		}
		o := m.own.Disks[disk]
		if v, ok := b["label"]; ok {
			var l string
			if json.Unmarshal(v, &l) != nil {
				return "That label is not valid"
			}
			o.Label = ptr(clean(l, 60))
		}
		if v, ok := b["bay"]; ok {
			var n *int
			if json.Unmarshal(v, &n) != nil || (n != nil && (*n < 1 || *n > 128)) {
				return "That bay number is not valid"
			}
			o.Bay = n
		}
		if m.own.Disks == nil {
			m.own.Disks = map[string]diskOverride{}
		}
		m.own.Disks[disk] = o
		return ""
	})
}

// revoke removes a computer with its history. Its agent still holds the
// enrolment key, so its identity is remembered: coming back needs approval.
func (s *Server) revoke(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mu.Lock()
	m := s.machines[id]
	if m == nil {
		s.mu.Unlock()
		fail(w, 404, "That computer is not enrolled")
		return
	}
	err := func() error {
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		for _, q := range []string{"DELETE FROM machines WHERE id = ?", "DELETE FROM alerts WHERE machine = ?"} {
			if _, err := tx.Exec(q, id); err != nil {
				return err
			}
		}
		if _, err := tx.Exec("INSERT INTO revoked VALUES (?, ?) ON CONFLICT DO NOTHING", id, time.Now().UnixMilli()); err != nil {
			return err
		}
		return tx.Commit()
	}()
	if err != nil {
		s.mu.Unlock()
		fail(w, 500, "The computer could not be removed")
		return
	}
	delete(s.machines, id)
	for i, x := range s.order {
		if x == id {
			s.order = append(s.order[:i], s.order[i+1:]...)
			break
		}
	}
	keep := []*Alert{}
	for _, a := range s.alerts {
		if a.MachineID != id {
			keep = append(keep, a)
		}
	}
	s.alerts = keep
	for k := range s.limitOverrides {
		if strings.HasPrefix(k, id+"/") {
			delete(s.limitOverrides, k)
		}
	}
	s.db.saveSetting("limitOverrides", s.limitOverrides)
	s.db.audit(who(r), "computer removed", m.view.Name)
	s.send("machineRemoved", id)
	s.send("alerts", s.alertList())
	s.mu.Unlock()
	if err := s.hist.forget(id); err != nil {
		fail(w, 500, "The computer was removed, but its history was not")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) patchSettings(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.settings
	next.Notifications = nil
	if !decode(w, r, &next) {
		return
	}
	if next.Notifications == nil {
		next.Notifications = s.settings.Notifications
	}
	k := next.Retention
	if next.SampleSeconds < 1 || next.SampleSeconds > 30 || next.SmartMinutes < 10 || next.SmartMinutes > 1440 ||
		k.RawDays < 1 || k.RawDays > 30 || k.MinuteDays < 1 || k.MinuteDays > 365 || k.HourDays < 1 || k.HourDays > 3650 || len(next.Notifications) > 10 {
		fail(w, 400, "Those settings are out of range")
		return
	}
	for i := range next.Notifications {
		n := &next.Notifications[i]
		if n.Enabled {
			fail(w, http.StatusNotImplemented, "This version cannot send notifications yet")
			return
		}
		n.Target = clean(n.Target, 300)
	}
	next.Version = model.Version
	if err := s.db.saveSetting("server", next); err != nil {
		fail(w, 500, "The settings could not be saved")
		return
	}
	s.settings = next
	s.db.audit(who(r), "settings changed", "")
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) putPairing(w http.ResponseWriter, r *http.Request) {
	var b struct{ Approve bool }
	if !decode(w, r, &b) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.pending[r.PathValue("id")]
	if p == nil {
		fail(w, 404, "That computer is no longer asking to join")
		return
	}
	if b.Approve {
		if err := s.admit(p.ID, p.tokenHash); err != nil {
			fail(w, 500, "The computer could not be added")
			return
		}
		s.db.Exec("DELETE FROM revoked WHERE id = ?", p.ID)
		s.db.audit(who(r), "computer approved", p.Name)
	} else {
		s.rejected[p.ID] = time.Now().Add(time.Hour)
		s.db.audit(who(r), "computer rejected", p.Name)
	}
	delete(s.pending, p.ID)
	s.send("pending", s.pendingList())
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) rotateKey(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := randomToken()
	if err := s.db.saveSetting("enrolmentKey", k); err != nil {
		fail(w, 500, "The new key could not be saved")
		return
	}
	s.key = k
	s.db.audit(who(r), "enrolment key replaced", "")
	w.WriteHeader(http.StatusNoContent)
}
