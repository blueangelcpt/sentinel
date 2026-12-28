package server

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"sentinel/internal/model"
)

const (
	staleAfter   = 15 * time.Second
	offlineAfter = 60 * time.Second
	holdReports  = 3 // a limit must be crossed, or cleared, this many reports in a row
	maxSensors   = 4000
	maxMachines  = 500
)

// Machine is what the console sees: the agent's inventory, the owner's
// changes, and the live state. The outer Sensors field replaces the list.
type Machine struct {
	model.Inventory
	ID           string                   `json:"id"`
	Role         string                   `json:"role"`
	Icon         string                   `json:"icon,omitempty"`
	Group        string                   `json:"group"`
	Connectivity string                   `json:"connectivity"`
	Health       string                   `json:"health"`
	LastSeenAt   *int64                   `json:"lastSeenAt"`
	Bays         *bays                    `json:"bays"`
	BayLayout    []*string                `json:"bayLayout"`
	Sensors      map[string]*model.Sensor `json:"sensors"`
}

type bays struct {
	Count   int `json:"count"`
	Columns int `json:"columns"`
}

type diskOverride struct {
	Label *string `json:"label,omitempty"`
	Bay   *int    `json:"bay,omitempty"`
}

// overrides are the owner's edits. They are kept apart from the inventory, so
// a fresh inventory from the agent never undoes them.
type overrides struct {
	Name        string                  `json:"name,omitempty"`
	Role        string                  `json:"role,omitempty"`
	Icon        string                  `json:"icon,omitempty"`
	Group       string                  `json:"group,omitempty"`
	Bays        *bays                   `json:"bays,omitempty"`
	BayLayout   []*string               `json:"bayLayout,omitempty"`
	Disks       map[string]diskOverride `json:"disks,omitempty"`
	Maintenance bool                    `json:"maintenance,omitempty"`
}

type machine struct {
	view      Machine
	inv       model.Inventory
	own       overrides
	tokenHash string
	boot      string
	seq       uint64
	seen      time.Time
	reported  bool // since the last frame
	dirty     map[string]bool
	breach    map[string]int
	clear     map[string]int
}

type Alert struct {
	ID             string   `json:"id"`
	MachineID      string   `json:"machineId"`
	Severity       string   `json:"severity"`
	State          string   `json:"state"`
	Component      string   `json:"component"`
	Subject        string   `json:"subject"`
	Problem        string   `json:"problem"`
	SensorKey      string   `json:"sensorKey,omitempty"`
	DiskID         string   `json:"diskId,omitempty"`
	Reading        *float64 `json:"reading"`
	Quantity       string   `json:"quantity"`
	Threshold      *float64 `json:"threshold"`
	LimitClass     string   `json:"limitClass,omitempty"`
	Direction      string   `json:"direction"`
	FirstAt        int64    `json:"firstAt"`
	LastAt         int64    `json:"lastAt"`
	AcknowledgedAt *int64   `json:"acknowledgedAt,omitempty"`
	MutedUntil     *int64   `json:"mutedUntil,omitempty"`
	Note           string   `json:"note,omitempty"`
}

type Event struct {
	ID        string  `json:"id"`
	At        int64   `json:"at"`
	MachineID *string `json:"machineId"`
	Kind      string  `json:"kind"`
	Severity  string  `json:"severity,omitempty"`
	Text      string  `json:"text"`
}

type Pending struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	OS          string `json:"os"`
	OSVersion   string `json:"osVersion"`
	IP          string `json:"ip"`
	Fingerprint string `json:"fingerprint"`
	RequestedAt int64  `json:"requestedAt"`
	tokenHash   string
	asked       time.Time
}

var defaultLimits = map[string]model.Limits{
	"cpu": {Warn: 85, Crit: 95, Direction: "above"}, "gpu": {Warn: 83, Crit: 92, Direction: "above"},
	"gpu-hotspot": {Warn: 95, Crit: 105, Direction: "above"}, "gpu-memory": {Warn: 95, Crit: 105, Direction: "above"},
	"board": {Warn: 60, Crit: 75, Direction: "above"}, "vrm": {Warn: 90, Crit: 105, Direction: "above"},
	"hdd": {Warn: 45, Crit: 55, Direction: "above"}, "ssd": {Warn: 60, Crit: 70, Direction: "above"}, "nvme": {Warn: 70, Crit: 80, Direction: "above"},
	"volume": {Warn: 85, Crit: 95, Direction: "above"}, "pool": {Warn: 80, Crit: 92, Direction: "above"},
	"cpu-fan": {Warn: 400, Crit: 200, Direction: "below"},
}

func ptr[T any](v T) *T { return &v }

// clean limits text that came from hardware or another machine.
func clean(s string, n int) string {
	s = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == unicode.ReplacementChar {
			return -1
		}
		return r
	}, s))
	if r := []rune(s); len(r) > n {
		s = string(r[:n])
	}
	return s
}

var (
	keyOK      = regexp.MustCompile(`^[a-z][a-z0-9]*(\.[a-z0-9-]+){1,3}$`)
	idOK       = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)
	osOK       = map[string]bool{"windows": true, "linux": true, "macos": true}
	roles      = map[string]bool{"workstation": true, "server": true, "nas": true, "laptop": true, "htpc": true, "streaming": true, "ai": true}
	components = map[string]bool{"processor": true, "graphics": true, "memory": true, "storage": true, "network": true, "board": true, "cooling": true, "power": true}
	quantities = map[string]bool{"temperature": true, "percent": true, "memory": true, "capacity": true, "netrate": true, "diskrate": true, "rpm": true, "power": true, "frequency": true, "count": true}
	avail      = map[string]bool{"ok": true, "unsupported": true, "no-permission": true, "missing-dependency": true, "error": true}
)

func list[T any](xs []T, n int) []T {
	if xs == nil {
		return []T{}
	}
	return xs[:min(len(xs), n)]
}

// maker drops the kind of connection, which some disk drivers give in place of
// the maker. The console then goes by the model name.
func maker(vendor string) string {
	if strings.EqualFold(vendor, "NVMe") || strings.EqualFold(vendor, "ATA") {
		return ""
	}
	return vendor
}

// sanitise checks an inventory from an agent and fills in what the console
// relies on. An agent is authenticated, but its machine may not be healthy.
func sanitise(i *model.Inventory) error {
	if !osOK[i.OS] {
		return fmt.Errorf("unknown operating system %q", clean(i.OS, 20))
	}
	i.Name, i.OSVersion, i.Board, i.AgentVersion = clean(i.Name, 40), clean(i.OSVersion, 80), clean(i.Board, 80), clean(i.AgentVersion, 40)
	if i.Name == "" {
		i.Name = "Unnamed computer"
	}
	i.MACs = list(i.MACs, 32)
	for n := range i.MACs {
		i.MACs[n] = clean(i.MACs[n], 24)
	}
	i.CPU.Model, i.CPU.Short, i.CPU.Cores = clean(i.CPU.Model, 80), clean(i.CPU.Short, 40), list(i.CPU.Cores, 1024)
	i.Memory.Type, i.Memory.Modules = clean(i.Memory.Type, 30), list(i.Memory.Modules, 64)
	for n := range i.Memory.Modules {
		m := &i.Memory.Modules[n]
		m.Slot = clean(m.Slot, 40)
		if m.Part != nil {
			m.Part = ptr(clean(*m.Part, 40))
		}
	}
	i.GPUs = list(i.GPUs, 16)
	for n := range i.GPUs {
		g := &i.GPUs[n]
		if !keyOK.MatchString(g.ID) {
			return fmt.Errorf("bad graphics id")
		}
		g.Model, g.Short, g.Driver = clean(g.Model, 80), clean(g.Short, 40), clean(g.Driver, 40)
	}
	i.Disks = list(i.Disks, 128)
	for n := range i.Disks {
		d := &i.Disks[n]
		if !idOK.MatchString(d.ID) || (d.Kind != "hdd" && d.Kind != "ssd" && d.Kind != "nvme") {
			return fmt.Errorf("bad disk")
		}
		d.Label, d.Model, d.Vendor, d.Serial = clean(d.Label, 60), clean(d.Model, 60), clean(d.Vendor, 40), clean(d.Serial, 60)
		d.Vendor = maker(d.Vendor)
		d.Device, d.Firmware, d.Interface, d.SmartDetail = clean(d.Device, 40), clean(d.Firmware, 20), clean(d.Interface, 40), clean(d.SmartDetail, 200)
		if d.Smart != "passed" && d.Smart != "attention" && d.Smart != "failed" {
			d.Smart = "unavailable"
		}
		if d.PowerOnHours != nil && (*d.PowerOnHours < 0 || *d.PowerOnHours == 65535) {
			d.PowerOnHours = nil // a 16-bit counter that is full no longer says anything
		}
		d.Attributes = list(d.Attributes, 64)
		for k := range d.Attributes {
			a := &d.Attributes[k]
			a.Name, a.Raw, a.History = clean(a.Name, 60), clean(a.Raw, 60), nil
			if a.State != "failing" {
				a.State = "ok"
			}
		}
	}
	i.Volumes = list(i.Volumes, 256)
	for n := range i.Volumes {
		v := &i.Volumes[n]
		if !idOK.MatchString(v.ID) {
			return fmt.Errorf("bad volume id")
		}
		v.Label, v.Mount, v.FS, v.Note, v.DiskIDs = clean(v.Label, 60), clean(v.Mount, 200), clean(v.FS, 20), clean(v.Note, 200), list(v.DiskIDs, 128)
	}
	i.Capabilities = list(i.Capabilities, 32)
	for n := range i.Capabilities {
		c := &i.Capabilities[n]
		c.Name, c.Detail, c.Fix = clean(c.Name, 60), clean(c.Detail, 200), clean(c.Fix, 200)
		if !avail[c.State] {
			c.State = "error"
		}
	}
	if len(i.Sensors) > maxSensors {
		return fmt.Errorf("too many sensors")
	}
	for n := range i.Sensors {
		s := &i.Sensors[n]
		if len(s.Key) > 80 || !keyOK.MatchString(s.Key) || !components[s.Component] || !quantities[s.Quantity] || !avail[s.Availability] {
			return fmt.Errorf("bad sensor %q", clean(s.Key, 80))
		}
		if _, ok := defaultLimits[s.LimitClass]; !ok {
			s.LimitClass = ""
		}
		s.Label, s.Source, s.Detail = clean(s.Label, 80), clean(s.Source, 40), clean(s.Detail, 200)
		s.Value, s.At, s.Min, s.Max, s.Avg = nil, nil, nil, nil, nil
	}
	return nil
}

func or(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// rebuild recomputes the view after the inventory or the owner's edits change.
// Readings of sensors that still exist are carried over.
func (m *machine) rebuild() {
	old := m.view
	v := Machine{Inventory: m.inv, ID: old.ID, Connectivity: old.Connectivity, Health: old.Health, LastSeenAt: old.LastSeenAt, Sensors: map[string]*model.Sensor{}}
	v.Inventory.Sensors, v.Inventory.IP = nil, old.IP
	v.Name = or(m.own.Name, or(m.inv.Name, "New computer"))
	v.OS = or(m.inv.OS, "linux")
	role := "workstation"
	if m.inv.Battery != nil {
		role = "laptop"
	} else if m.inv.OS == "linux" {
		role = "server"
	}
	v.Role, v.Icon, v.Group = or(m.own.Role, role), m.own.Icon, or(m.own.Group, "Computers")
	v.GPUs, v.Volumes, v.Capabilities = list(v.GPUs, 16), list(v.Volumes, 256), list(v.Capabilities, 32)
	v.CPU.Cores, v.Memory.Modules = list(v.CPU.Cores, 1024), list(v.Memory.Modules, 64)
	v.CPU.Throttling = or(v.CPU.Throttling, "unknown")
	v.Disks = append([]model.Disk{}, m.inv.Disks...)
	for i := range v.Disks {
		d := &v.Disks[i]
		o := m.own.Disks[d.ID]
		if o.Label != nil && *o.Label != "" {
			d.Label = *o.Label
		}
		if o.Bay != nil && *o.Bay > 0 {
			d.Bay = o.Bay
		}
	}
	v.Bays, v.BayLayout = m.own.Bays, m.own.BayLayout
	if v.BayLayout == nil {
		v.BayLayout = []*string{}
	}
	for _, s := range m.inv.Sensors {
		if p := old.Sensors[s.Key]; p != nil {
			s.Min, s.Max, s.Avg = p.Min, p.Max, p.Avg
			if s.Availability == "ok" {
				s.Value, s.At = p.Value, p.At
			}
		}
		v.Sensors[s.Key] = &s
	}
	m.view = v
}

// send must be called with s.mu held, so messages leave in the order the
// state changed. A console that cannot keep up is dropped and reconnects.
func (s *Server) send(kind string, data any) {
	if len(s.subs) == 0 {
		return
	}
	b, err := json.Marshal(map[string]any{"type": kind, "data": data})
	if err != nil {
		slog.Error("encode stream message", "type", kind, "error", err)
		return
	}
	for c := range s.subs {
		select {
		case c <- b:
		default:
			delete(s.subs, c)
			close(c)
		}
	}
}

func (s *Server) event(machineID, kind, severity, text string) {
	e := Event{ID: randomID(), At: time.Now().UnixMilli(), Kind: kind, Severity: severity, Text: text}
	if machineID != "" {
		e.MachineID = &machineID
	}
	b, _ := json.Marshal(e)
	if _, err := s.db.Exec("INSERT INTO events (at, machine, body) VALUES (?, ?, ?)", e.At, machineID, string(b)); err != nil {
		slog.Error("save event", "error", err)
	}
	s.events = append([]Event{e}, s.events[:min(len(s.events), 499)]...)
	s.send("event", e)
}

func (s *Server) pendingList() []Pending {
	out := []Pending{}
	for _, p := range s.pending {
		out = append(out, *p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RequestedAt < out[j].RequestedAt })
	return out
}

func (s *Server) alertList() []*Alert {
	if s.alerts == nil {
		return []*Alert{}
	}
	return s.alerts
}

func (s *Server) snapshot() map[string]any {
	ms := make([]*Machine, 0, len(s.order))
	for _, id := range s.order {
		ms = append(ms, &s.machines[id].view)
	}
	ev := s.events
	if ev == nil {
		ev = []Event{}
	}
	return map[string]any{"at": time.Now().UnixMilli(), "machines": ms, "alerts": s.alertList(), "events": ev,
		"pending": s.pendingList(), "limits": s.limits, "limitOverrides": s.limitOverrides, "server": s.settings}
}

func (s *Server) connectivity(m *machine, now time.Time) string {
	d := now.Sub(m.seen)
	switch {
	case d > offlineAfter:
		return "offline"
	case d > staleAfter+time.Duration(s.settings.SampleSeconds)*time.Second:
		return "stale"
	case m.own.Maintenance:
		return "maintenance"
	}
	return "online"
}

// refresh updates connectivity and health, and tells the consoles if either
// changed.
func (s *Server) refresh(m *machine, now time.Time) {
	c := s.connectivity(m, now)
	h := "healthy"
	for _, a := range s.alerts {
		if a.MachineID != m.view.ID || (a.State != "active" && a.State != "acknowledged") {
			continue
		}
		if a.Severity == "critical" {
			h = "critical"
			break
		}
		h = "warning"
	}
	if c == "offline" || c == "stale" {
		h = "unknown"
	}
	if c == m.view.Connectivity && h == m.view.Health {
		return
	}
	was := m.view.Connectivity
	m.view.Connectivity, m.view.Health = c, h
	s.send("machine", map[string]any{"id": m.view.ID, "connectivity": c, "health": h, "lastSeenAt": m.view.LastSeenAt})
	if c == "offline" && was != "" {
		s.event(m.view.ID, "connectivity", "", "Went offline")
	} else if was == "offline" {
		s.event(m.view.ID, "connectivity", "", "Came online")
	}
}

// ingest applies one report. It returns false for repeats and late arrivals.
func (s *Server) ingest(m *machine, r *model.Report, ip string, now time.Time) bool {
	if r.Boot == m.boot && r.Seq <= m.seq {
		return false
	}
	m.boot, m.seq, m.seen, m.reported = r.Boot, r.Seq, now, true
	at := now.UnixMilli()
	m.view.LastSeenAt = &at
	ipChanged := m.view.IP != ip
	m.view.IP = ip
	if r.Inventory != nil {
		first := m.inv.OS == ""
		if !first {
			s.compare(m, r.Inventory)
		}
		trackSmart(&m.inv, r.Inventory, at)
		m.inv = *r.Inventory
		m.inv.IP = ip
		m.rebuild()
		b, _ := json.Marshal(m.inv)
		if _, err := s.db.Exec("UPDATE machines SET inventory = ? WHERE id = ?", string(b), m.view.ID); err != nil {
			slog.Error("save inventory", "error", err)
		}
		if first {
			s.applyStats(m)
			m.view.Connectivity, m.view.Health = s.connectivity(m, now), "healthy"
			s.send("machineAdded", &m.view)
		} else {
			s.send("machine", &m.view)
		}
		if !m.own.Maintenance {
			s.evaluateSmart(m, at)
		}
	} else if ipChanged {
		s.send("machine", map[string]any{"id": m.view.ID, "ip": ip})
	}
	kept := map[string]*float64{}
	for k, v := range r.Values {
		sn := m.view.Sensors[k]
		if sn == nil || sn.Availability != "ok" {
			continue
		}
		kept[k] = v
		if (v == nil) != (sn.Value == nil) || (v != nil && *v != *sn.Value) {
			m.dirty[k] = true
		}
		sn.Value = v
		if v != nil {
			sn.At = &at
			if sn.Min == nil || *v < *sn.Min {
				sn.Min = v
			}
			if sn.Max == nil || *v > *sn.Max {
				sn.Max = v
			}
		}
	}
	s.hist.record(m.view.ID, at, kept)
	if !m.own.Maintenance {
		s.evaluate(m, at)
	}
	s.refresh(m, now)
	return true
}

// compare records hardware that appeared or went away.
func (s *Server) compare(m *machine, n *model.Inventory) {
	names := func(i *model.Inventory) map[string]string {
		out := map[string]string{}
		for _, d := range i.Disks {
			out["d"+d.ID] = "disk " + d.Model
		}
		for _, g := range i.GPUs {
			out["g"+g.ID+g.Model] = "graphics adapter " + g.Model
		}
		return out
	}
	// An agent that has just started may not have finished its first scan.
	a, b := names(&m.inv), names(n)
	if len(a) > 0 && len(b) > 0 {
		for k, v := range b {
			if a[k] == "" {
				s.event(m.view.ID, "hardware", "", "Found "+v)
			}
		}
		for k, v := range a {
			if b[k] == "" {
				s.event(m.view.ID, "hardware", "warning", "No longer sees "+v)
			}
		}
	}
	if m.inv.Memory.TotalBytes > 0 && n.Memory.TotalBytes>>28 != m.inv.Memory.TotalBytes>>28 {
		s.event(m.view.ID, "hardware", "", fmt.Sprintf("Memory changed from %.1f to %.1f GiB", float64(m.inv.Memory.TotalBytes)/(1<<30), float64(n.Memory.TotalBytes)/(1<<30)))
	}
	if x, y := m.inv.BootedAt, n.BootedAt; x != nil && y != nil && *y-*x > 60_000 {
		s.event(m.view.ID, "connectivity", "", "Restarted")
	}
}

func breached(v, limit float64, dir string) bool {
	if dir == "below" {
		return v <= limit
	}
	return v >= limit
}

func (s *Server) evaluate(m *machine, at int64) {
	changed := false
	pooled := map[string]bool{}
	for _, v := range m.view.Volumes {
		if v.PoolID != "" {
			pooled["vol."+v.ID+".pct"] = true
		}
	}
	open := map[string]*Alert{}
	for _, a := range s.alerts {
		if a.MachineID == m.view.ID && a.State != "resolved" {
			open[a.SensorKey] = a
		}
	}
	for k, sn := range m.view.Sensors {
		// One alert per problem: the package speaks for its cores, the pool for its members.
		if sn.Value == nil || strings.HasPrefix(k, "core.") || pooled[k] {
			continue
		}
		l, ok := s.limitOverrides[m.view.ID+"/"+k]
		if !ok {
			if l, ok = s.limits[sn.LimitClass]; !ok {
				continue
			}
		}
		a, v := open[k], *sn.Value
		slack := 0.0
		if a != nil { // hysteresis: an open alert needs to drop clearly below
			slack = 1.0
			if l.Direction == "below" {
				slack = -25
			}
		}
		sev, limit := "", l.Warn
		if breached(v, l.Crit, l.Direction) || (a != nil && a.Severity == "critical" && breached(v, l.Crit-slack, l.Direction)) {
			sev, limit = "critical", l.Crit
		} else if breached(v, l.Warn-slack, l.Direction) {
			sev = "warning"
		}
		if sev == "" {
			delete(m.breach, k)
			if a == nil {
				continue
			}
			if m.clear[k]++; m.clear[k] < holdReports {
				continue
			}
			delete(m.clear, k)
			a.State, a.LastAt, a.MutedUntil = "resolved", at, nil
			s.saveAlert(a)
			s.event(m.view.ID, "alert", "resolved", a.Problem+" back within limits: "+a.Subject)
			changed = true
			continue
		}
		delete(m.clear, k)
		if a == nil {
			if m.breach[k]++; m.breach[k] < holdReports {
				continue
			}
			delete(m.breach, k)
			a = &Alert{ID: fmt.Sprintf("%s.%s.%d", m.view.ID, k, at), MachineID: m.view.ID, Severity: sev, State: "active", Component: sn.Component,
				SensorKey: k, Quantity: sn.Quantity, LimitClass: sn.LimitClass, Direction: l.Direction, FirstAt: at, LastAt: at, Reading: ptr(v), Threshold: ptr(limit)}
			a.Subject, a.Problem, a.DiskID = describe(&m.view, sn)
			s.alerts = append(s.alerts, a)
			s.saveAlert(a)
			s.event(m.view.ID, "alert", sev, a.Problem+": "+a.Subject)
			changed = true
			continue
		}
		a.LastAt = at
		if a.Severity != sev || *a.Threshold != limit {
			if sev == "critical" && a.Severity == "warning" && a.State == "acknowledged" {
				a.State, a.AcknowledgedAt = "active", nil // worse than what was acknowledged
			}
			a.Severity, a.Threshold = sev, ptr(limit)
			s.saveAlert(a)
			changed = true
		}
	}
	if changed {
		s.trimAlerts()
		s.send("alerts", s.alertList())
	}
}

// trimAlerts keeps every open alert and the newest 300 resolved ones in memory.
func (s *Server) trimAlerts() {
	n := 0
	for i := len(s.alerts) - 1; i >= 0; i-- {
		if s.alerts[i].State == "resolved" {
			if n++; n > 300 {
				s.alerts = append(s.alerts[:i], s.alerts[i+1:]...)
			}
		}
	}
}

func (s *Server) saveAlert(a *Alert) {
	b, _ := json.Marshal(a)
	if _, err := s.db.Exec("INSERT INTO alerts VALUES (?, ?, ?, ?) ON CONFLICT (id) DO UPDATE SET last_at = excluded.last_at, body = excluded.body", a.ID, a.MachineID, a.LastAt, string(b)); err != nil {
		slog.Error("save alert", "error", err)
	}
}

func describe(m *Machine, sn *model.Sensor) (subject, problem, disk string) {
	p := strings.Split(sn.Key, ".")
	switch p[0] {
	case "disk":
		for _, d := range m.Disks {
			if d.ID == p[1] {
				subject = d.Label
				if d.Bay != nil {
					subject = fmt.Sprintf("Bay %02d", *d.Bay)
				}
				if subject != d.Model {
					subject += ", " + d.Model
				}
				return subject, "Disk temperature", d.ID
			}
		}
	case "vol":
		for _, v := range m.Volumes {
			if v.ID == p[1] {
				if v.Kind == "pool" {
					return "Pool " + v.Label, "Pool filling up", ""
				}
				return v.Label + ", " + v.Mount, "Volume nearly full", ""
			}
		}
	case "cpu":
		return m.CPU.Short, "CPU package temperature", ""
	case "fan":
		return sn.Label, "Fan too slow", ""
	}
	return sn.Label, "Temperature", ""
}

func (s *Server) applyStats(m *machine) {
	for k, sn := range m.view.Sensors {
		if v, ok := s.stats[[2]string{m.view.ID, k}]; ok {
			sn.Min, sn.Avg, sn.Max = ptr(v[0]), ptr(v[1]), ptr(v[2])
		}
	}
}

// tick sends the readings that changed since the last frame.
func (s *Server) tick(now time.Time) {
	type part struct {
		ID     string              `json:"id"`
		Values map[string]*float64 `json:"values"`
	}
	parts := []part{}
	for _, id := range s.order {
		m := s.machines[id]
		if !m.reported {
			continue
		}
		vals := make(map[string]*float64, len(m.dirty))
		for k := range m.dirty {
			if sn := m.view.Sensors[k]; sn != nil {
				vals[k] = sn.Value
			}
		}
		m.reported, m.dirty = false, map[string]bool{}
		parts = append(parts, part{id, vals})
	}
	s.send("frame", map[string]any{"at": now.UnixMilli(), "machines": parts})
}

// sweep runs every second: connectivity, expired mutes, forgotten requests.
func (s *Server) sweep(now time.Time) {
	for _, id := range s.order {
		s.refresh(s.machines[id], now)
	}
	unmuted := false
	for _, a := range s.alerts {
		if a.State == "suppressed" && a.MutedUntil != nil && *a.MutedUntil <= now.UnixMilli() {
			a.State, a.MutedUntil = "active", nil
			s.saveAlert(a)
			unmuted = true
		}
	}
	if unmuted {
		s.send("alerts", s.alertList())
	}
	n := len(s.pending)
	maps.DeleteFunc(s.pending, func(_ string, p *Pending) bool { return now.Sub(p.asked) > 2*time.Minute })
	if len(s.pending) != n {
		s.send("pending", s.pendingList())
	}
	maps.DeleteFunc(s.rejected, func(_ string, t time.Time) bool { return now.After(t) })
}

// persist saves what is needed to show an unreachable machine after a restart.
func (s *Server) persist() error {
	type row struct {
		id, vals string
		seen     int64
	}
	var rows []row
	s.mu.Lock()
	for id, m := range s.machines {
		vals := map[string]*float64{}
		for k, sn := range m.view.Sensors {
			if sn.Value != nil {
				vals[k] = sn.Value
			}
		}
		b, _ := json.Marshal(vals)
		if !m.seen.IsZero() {
			rows = append(rows, row{id, string(b), m.seen.UnixMilli()})
		}
	}
	s.mu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, r := range rows {
		if _, err := tx.Exec("UPDATE machines SET last_seen = ?, last_values = ? WHERE id = ?", r.seen, r.vals, r.id); err != nil {
			return err
		}
	}
	return tx.Commit()
}
