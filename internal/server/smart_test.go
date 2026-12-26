package server

import (
	"testing"

	"sentinel/internal/model"
)

func TestSmartAlertsOnRiseAndFailureOnly(t *testing.T) {
	r := newRig(t)
	r.signIn()
	r.enrol(r.s.key)
	seq := uint64(0)
	feed := func(state string, count int64) fleet {
		seq++
		inv := inventory()
		d := model.Disk{ID: "d1", Kind: "hdd", Model: "Test disk", Label: "Test disk", Smart: state, PowerOnHours: ptr(int64(65535))}
		if state != "unavailable" {
			d.Attributes = []model.SmartAttribute{{ID: 5, Name: "Reallocated Sector Ct", Raw: "x", State: "deteriorating", Count: &count}}
		}
		inv.Disks = []model.Disk{d}
		if c := r.report(seq, inv, nil); c != 200 {
			t.Fatal(c)
		}
		return r.fleet()
	}
	if f := feed("attention", 212); len(f.Alerts) != 0 {
		t.Fatalf("an old, steady count alerted: %+v", f.Alerts)
	}
	if f := feed("attention", 220); len(f.Alerts) != 1 || f.Alerts[0].Severity != "warning" || f.Alerts[0].Problem != "Reallocated Sector Ct rising" {
		t.Fatalf("%+v", f.Alerts)
	}
	if f := feed("unavailable", 0); f.Alerts[0].State != "active" {
		t.Fatal("silence is not recovery")
	}
	if f := feed("failed", 220); len(f.Alerts) != 1 || f.Alerts[0].Severity != "critical" || f.Machines[0].Health != "critical" {
		t.Fatalf("%+v", f.Alerts)
	}
	r.s.mu.Lock()
	for _, m := range r.s.machines {
		if m.inv.Disks[0].PowerOnHours != nil {
			t.Error("a full counter was shown as hours")
		}
		if h := m.inv.Disks[0].Attributes[0].History; len(h) != 2 || h[0].Raw != 212 || h[1].Raw != 220 {
			t.Errorf("history %+v", h)
		}
	}
	r.s.mu.Unlock()
}
