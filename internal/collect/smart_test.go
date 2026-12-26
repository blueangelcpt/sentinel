package collect

import (
	"strings"
	"testing"

	"sentinel/internal/model"
)

const ata = `{"smartctl":{"exit_status":0},"smart_support":{"available":true,"enabled":true},"smart_status":{"passed":%P},
"ata_smart_attributes":{"table":[
{"id":5,"name":"Reallocated_Sector_Ct","value":98,"worst":98,"thresh":36,"when_failed":"%F","raw":{"value":%R,"string":"%R"}},
{"id":188,"name":"Command_Timeout","value":100,"worst":99,"thresh":0,"when_failed":"","raw":{"value":528289038520,"string":"123 123 184"}},
{"id":197,"name":"Current_Pending_Sector","value":100,"worst":100,"thresh":0,"when_failed":"","raw":{"value":0,"string":"0"}}]},
"power_on_time":{"hours":18934},"temperature":{"current":48}}`

func ataWith(passed, failed, raw string) []byte {
	return []byte(strings.NewReplacer("%P", passed, "%F", failed, "%R", raw).Replace(ata))
}

func TestSmartATA(t *testing.T) {
	d := parseSmart(ataWith("true", "", "212"), 0)
	if d.State != "attention" || d.Detail != "212 reallocated sectors" || *d.Temp != 48 || *d.Hours != 18934 || len(d.Attributes) != 3 {
		t.Fatalf("%+v", d)
	}
	if a := d.Attributes[0]; a.Name != "Reallocated Sector Ct" || *a.Count != 212 || a.State != "ok" {
		t.Fatalf("%+v", a)
	}
	if d.Attributes[1].Count != nil {
		t.Fatal("a maker-specific raw value must not be judged")
	}
	if d = parseSmart(ataWith("true", "", "0"), 0); d.State != "passed" || d.Detail != "" {
		t.Fatalf("%+v", d)
	}
	if d = parseSmart(ataWith("false", "now", "9000"), 8); d.State != "failed" || d.Attributes[0].State != "failing" || !strings.HasPrefix(d.Detail, "The drive itself predicts failure") {
		t.Fatalf("%+v", d)
	}
}

func TestSmartNVMe(t *testing.T) {
	const j = `{"smart_status":{"passed":true},"nvme_smart_health_information_log":{"critical_warning":0,"available_spare":100,"available_spare_threshold":10,"percentage_used":11,"media_errors":%M,"power_on_hours":3192},"temperature":{"current":36}}`
	d := parseSmart([]byte(strings.Replace(j, "%M", "0", 1)), 0)
	if d.State != "passed" || *d.Hours != 3192 || d.Attributes[3].Raw != "11 %" {
		t.Fatalf("%+v", d)
	}
	if d = parseSmart([]byte(strings.Replace(j, "%M", "4", 1)), 0); d.State != "attention" || d.Detail != "4 media errors" {
		t.Fatalf("%+v", d)
	}
}

func TestSmartNeverInventsAPass(t *testing.T) {
	for in, want := range map[string]string{
		``:   "smartctl gave no usable answer",
		`{}`: "The drive did not report a SMART result",
		`{"smartctl":{"messages":[{"string":"/dev/sda: Unknown USB bridge","severity":"error"}]}}`: "/dev/sda: Unknown USB bridge",
		`{"smart_support":{"available":true,"enabled":false}}`:                                     "SMART is switched off on this drive",
		`{"smart_support":{"available":false}}`:                                                    "This drive has no SMART support",
	} {
		if d := parseSmart([]byte(in), 2); d.State != "unavailable" || d.Detail != want || d.Temp != nil || d.Asleep {
			t.Errorf("%s: %+v", in, d)
		}
	}
	for _, in := range []struct {
		j    string
		exit int
	}{{`{}`, sleepExit}, {`{"smartctl":{"messages":[{"string":"Device is in STANDBY mode, exit(2)","severity":"information"}]}}`, 2}} {
		if d := parseSmart([]byte(in.j), in.exit); !d.Asleep || d.Temp != nil {
			t.Errorf("%+v", d)
		}
	}
}

func TestQuietDisks(t *testing.T) {
	q := quietDisks{}
	if _, ok := q.idle("PhysicalDrive1", "a"); ok {
		t.Error("a disk never scanned was skipped")
	}
	q.scanned(model.Disk{ID: "x", Device: "PhysicalDrive1", Kind: "hdd"}, "a")
	if d, ok := q.idle("PhysicalDrive1", "a"); !ok || d.ID != "x" {
		t.Error("an unused hard disk was not left alone")
	}
	if _, ok := q.idle("PhysicalDrive1", "b"); ok {
		t.Error("a disk in use was skipped")
	}
	q.scanned(model.Disk{ID: "x", Device: "PhysicalDrive1", Kind: "hdd"}, "")
	if _, ok := q.idle("PhysicalDrive1", ""); ok {
		t.Error("a disk without counters was skipped")
	}
	q.scanned(model.Disk{ID: "y", Device: "PhysicalDrive2", Kind: "nvme"}, "a")
	if _, ok := q.idle("PhysicalDrive2", "a"); ok {
		t.Error("only hard disks sleep")
	}
	if set := map[string]bool{"x": true}; allIn(set, nil) || allIn(set, []string{"x", "y"}) || !allIn(set, []string{"x"}) {
		t.Error("a volume is idle only if all its disks are")
	}
}
