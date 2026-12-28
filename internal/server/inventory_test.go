package server

import (
	"encoding/json"
	"testing"

	"sentinel/internal/model"
)

func TestConnectionTypeIsNotADiskMaker(t *testing.T) {
	i := model.Inventory{OS: "windows", Name: "pc"}
	for _, v := range []string{"NVMe", "ATA", "WD", ""} {
		i.Disks = append(i.Disks, model.Disk{ID: "disk", Kind: "nvme", Vendor: v, Model: "INTEL SSD"})
	}
	if err := sanitise(&i); err != nil {
		t.Fatal(err)
	}
	for n, want := range []string{"", "", "WD", ""} {
		if got := i.Disks[n].Vendor; got != want {
			t.Errorf("disk %d: maker %q, want %q", n, got, want)
		}
	}
}

func TestSavedConnectionTypeIsNotADiskMaker(t *testing.T) {
	r := newRig(t)
	r.enrol(r.s.key)
	r.report(1, inventory(), nil)
	inv := inventory()
	inv.Disks = []model.Disk{{ID: "disk", Kind: "nvme", Vendor: "NVMe", Model: "INTEL SSD"}}
	b, err := json.Marshal(inv)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.s.db.Exec("UPDATE machines SET inventory = ? WHERE id = ?", string(b), mid); err != nil {
		t.Fatal(err)
	}
	again, err := New(r.s.cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer again.db.Close()
	if d := again.machines[mid].view.Disks; len(d) != 1 || d[0].Vendor != "" {
		t.Fatalf("%+v", d)
	}
}
