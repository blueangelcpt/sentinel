package server

import (
	"fmt"
	"strings"
	"time"

	"sentinel/internal/model"
)

const (
	risingFor   = 30 * 24 * time.Hour // how long a rise keeps an attribute marked
	countsKept  = 50
	smartPrefix = "smart."
)

// trackSmart carries the history of bad-sector and error counts from the old
// inventory to the new one, and marks those that rose recently.
func trackSmart(old, now *model.Inventory, at int64) {
	was := map[string]model.SmartAttribute{}
	for _, d := range old.Disks {
		for _, a := range d.Attributes {
			if a.Count != nil {
				was[d.ID+"/"+a.Name] = a
			}
		}
	}
	for i := range now.Disks {
		d := &now.Disks[i]
		for k := range d.Attributes {
			a := &d.Attributes[k]
			if a.Count == nil {
				continue
			}
			h := was[d.ID+"/"+a.Name].History
			if len(h) == 0 || h[len(h)-1].Raw != *a.Count {
				h = append(h[:len(h):len(h)], model.SmartCount{At: at, Raw: *a.Count})
			}
			a.History = h[max(0, len(h)-countsKept):]
			for n := 1; n < len(a.History); n++ {
				if a.State == "ok" && a.History[n].Raw > a.History[n-1].Raw && at-a.History[n].At < risingFor.Milliseconds() {
					a.State = "deteriorating"
				}
			}
		}
	}
	// A disk that cannot be read just now keeps the history it had.
	for i := range now.Disks {
		d := &now.Disks[i]
		if len(d.Attributes) > 0 {
			continue
		}
		for _, o := range old.Disks {
			if o.ID == d.ID {
				d.Attributes = append([]model.SmartAttribute{}, o.Attributes...)
			}
		}
	}
}

// evaluateSmart raises an alert when a drive predicts its own failure or its
// bad-sector or error counts rise. Old, steady counts are shown but do not alert.
func (s *Server) evaluateSmart(m *machine, at int64) {
	changed := false
	for _, d := range m.view.Disks {
		var a *Alert
		for _, x := range s.alerts {
			if x.MachineID == m.view.ID && x.DiskID == d.ID && x.State != "resolved" && strings.HasPrefix(x.ID, smartPrefix) {
				a = x
			}
		}
		sev, problem := "", ""
		for _, x := range d.Attributes {
			if x.State == "deteriorating" {
				sev, problem = "warning", x.Name+" rising"
			}
		}
		if d.Smart == "failed" {
			sev, problem = "critical", "Drive predicts failure"
		}
		if d.Smart == "unavailable" {
			continue // says nothing about the drive, so an open alert stays
		}
		switch {
		case sev == "" && a == nil:
			continue
		case sev == "":
			a.State, a.LastAt, a.MutedUntil = "resolved", at, nil
			s.event(m.view.ID, "alert", "resolved", a.Problem+" cleared: "+a.Subject)
		case a == nil:
			a = &Alert{ID: fmt.Sprintf("%s%s.%s.%d", smartPrefix, m.view.ID, d.ID, at), MachineID: m.view.ID, Severity: sev, State: "active", Component: "storage",
				DiskID: d.ID, Problem: problem, Quantity: "count", Direction: "above", FirstAt: at, LastAt: at, Note: d.SmartDetail}
			a.Subject, _, _ = describe(&m.view, &model.Sensor{Key: "disk." + d.ID + ".temp"})
			s.alerts = append(s.alerts, a)
			s.event(m.view.ID, "alert", sev, a.Problem+": "+a.Subject)
		case a.Severity != sev || a.Problem != problem || a.Note != d.SmartDetail:
			if sev == "critical" && a.Severity == "warning" && a.State == "acknowledged" {
				a.State, a.AcknowledgedAt = "active", nil
			}
			a.Severity, a.Problem, a.Note, a.LastAt = sev, problem, d.SmartDetail, at
		default:
			continue
		}
		s.saveAlert(a)
		changed = true
	}
	if changed {
		s.trimAlerts()
		s.send("alerts", s.alertList())
	}
}
