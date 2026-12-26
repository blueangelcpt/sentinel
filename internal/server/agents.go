package server

import (
	"net"
	"net/http"
	"strings"
	"time"

	"sentinel/internal/model"
)

func (s *Server) agentHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /agent/v1/enrol", s.enrol)
	mux.HandleFunc("POST /agent/v1/report", s.report)
	return mux
}

// enrol decides how an agent joins. One that carries the enrolment key is let
// in at once. Any other, and any that was revoked, waits for approval.
func (s *Server) enrol(w http.ResponseWriter, r *http.Request) {
	ip := remoteIP(r)
	if !s.enrolLimit.allow(ip) {
		fail(w, http.StatusTooManyRequests, "Too many attempts")
		return
	}
	var q model.EnrolRequest
	if !decode(w, r, &q) {
		return
	}
	if !idOK.MatchString(q.ID) || len(q.ID) < 16 || len(q.Token) < 32 || len(q.Token) > 100 || !osOK[q.OS] {
		fail(w, 400, "Malformed enrolment")
		return
	}
	hash := hashToken(q.Token)
	s.mu.Lock()
	defer s.mu.Unlock()
	if m := s.machines[q.ID]; m != nil {
		if !same(m.tokenHash, hash) {
			fail(w, http.StatusConflict, "This identity belongs to another agent")
			return
		}
		reply(w, model.EnrolReply{State: "enrolled"})
		return
	}
	var revoked int
	if err := s.db.QueryRow("SELECT count(*) FROM revoked WHERE id = ?", q.ID).Scan(&revoked); err != nil {
		fail(w, 500, "The database did not answer")
		return
	}
	if revoked == 0 && q.Key != "" && same(q.Key, s.key) {
		if err := s.admit(q.ID, hash); err != nil {
			fail(w, 500, err.Error())
			return
		}
		s.db.audit("agent", "enrolled automatically", clean(q.Name, 40)+" "+ip)
		reply(w, model.EnrolReply{State: "enrolled"})
		return
	}
	if time.Now().Before(s.rejected[q.ID]) {
		fail(w, http.StatusForbidden, "The administrator rejected this computer")
		return
	}
	p := s.pending[q.ID]
	if p == nil {
		if len(s.pending) >= 50 {
			fail(w, http.StatusServiceUnavailable, "Too many computers are waiting")
			return
		}
		p = &Pending{ID: q.ID, RequestedAt: time.Now().UnixMilli()}
		s.pending[q.ID] = p
	}
	fresh := p.tokenHash != hash
	p.Name, p.OS, p.OSVersion, p.IP = clean(q.Name, 40), q.OS, clean(q.OSVersion, 80), ip
	p.tokenHash, p.asked, p.Fingerprint = hash, time.Now(), model.Fingerprint(q.Token)
	if fresh {
		s.send("pending", s.pendingList())
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte(`{"state":"pending"}`))
}

// admit registers a machine. It shows up in the console with its first report.
func (s *Server) admit(id, tokenHash string) error {
	if len(s.machines) >= maxMachines {
		return errTooMany
	}
	if _, err := s.db.Exec("INSERT INTO machines (id, token_hash, created) VALUES (?, ?, ?)", id, tokenHash, time.Now().UnixMilli()); err != nil {
		return err
	}
	s.machines[id] = newMachine(id, tokenHash)
	return nil
}

// agentIP is the address to show for an agent. One on the server's own machine
// connects over loopback, which would tell the owner nothing.
func agentIP(r *http.Request) string {
	ip := remoteIP(r)
	if p := net.ParseIP(ip); p != nil && p.IsLoopback() {
		if own := lanIPs(); len(own) > 0 {
			return own[0].String()
		}
	}
	return ip
}

func (s *Server) report(w http.ResponseWriter, r *http.Request) {
	id := r.Header.Get("X-Sentinel-Agent")
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	hash := hashToken(token)
	s.mu.Lock()
	m := s.machines[id]
	ok := m != nil && same(m.tokenHash, hash)
	s.mu.Unlock()
	if !ok {
		fail(w, http.StatusUnauthorized, "Unknown agent")
		return
	}
	var q model.Report
	if !decode(w, r, &q) {
		return
	}
	if len(q.Boot) > 64 || len(q.Values) > maxSensors {
		fail(w, 400, "Malformed report")
		return
	}
	if q.Inventory != nil {
		if err := sanitise(q.Inventory); err != nil {
			fail(w, 400, err.Error())
			return
		}
	}
	ip := agentIP(r)
	s.mu.Lock()
	defer s.mu.Unlock()
	if m = s.machines[id]; m == nil { // revoked while the report was read
		fail(w, http.StatusUnauthorized, "Unknown agent")
		return
	}
	known := m.inv.OS != ""
	if known || q.Inventory != nil {
		if !known {
			s.order = append(s.order, id)
		}
		s.ingest(m, &q, ip, time.Now())
		if !known {
			s.event(id, "connectivity", "", m.view.Name+" joined")
		}
	}
	reply(w, model.ReportReply{SampleSeconds: s.settings.SampleSeconds, SmartMinutes: s.settings.SmartMinutes, NeedInventory: m.inv.OS == ""})
}
