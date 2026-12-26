package collect

import (
	"bytes"
	"encoding/binary"
	"testing"
	"time"

	"sentinel/internal/model"
)

func TestRatesIgnoreCounterReset(t *testing.T) {
	r, t0 := newRates(), time.Unix(100, 0)
	if _, ok := r.next("a", 1000, t0); ok {
		t.Fatal("a first sample has no rate")
	}
	if v, ok := r.next("a", 3000, t0.Add(2*time.Second)); !ok || v != 1000 {
		t.Fatal(v, ok)
	}
	if _, ok := r.next("a", 10, t0.Add(4*time.Second)); ok {
		t.Fatal("a counter that went back has no rate")
	}
	if v, ok := r.next("a", 210, t0.Add(6*time.Second)); !ok || v != 100 {
		t.Fatal(v, ok)
	}
}

func TestBusy(t *testing.T) {
	b := newBusy()
	b.next("x", 100, 200)
	if v, ok := b.next("x", 175, 300); !ok || v != 25 {
		t.Fatal(v, ok)
	}
	if v, ok := b.next("x", 275, 400); !ok || v != 0 {
		t.Fatal("idle is a real zero", v, ok)
	}
}

func TestExpiredReadingBecomesMissingNotZero(t *testing.T) {
	r := NewRegistry()
	r.Define(model.Sensor{Key: "cpu.temp"})
	r.Set("cpu.temp", 0, time.Hour)
	if v := r.Values()["cpu.temp"]; v == nil || *v != 0 {
		t.Fatal("a measured zero must survive")
	}
	r.Set("cpu.temp", 50, -time.Second)
	if v := r.Values()["cpu.temp"]; v != nil {
		t.Fatal("an old reading must not be repeated", *v)
	}
}

func TestPlausible(t *testing.T) {
	for c, want := range map[float64]bool{0: false, 127.5: false, -60: false, 38: true, 101: true} {
		if plausible(c) != want {
			t.Error(c)
		}
	}
}

func TestSharedDisksHaveNoUsageOfTheirOwn(t *testing.T) {
	top := topology{disks: []model.Disk{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "spare"}},
		volumes: []model.Volume{{ID: "1", DiskIDs: []string{"a"}}, {ID: "2", DiskIDs: []string{"a"}}, {ID: "md", DiskIDs: []string{"b", "c"}}, {ID: "p", Kind: "pool", DiskIDs: []string{"a", "b"}}},
		usage:   map[string]usage{"1": {used: 10}, "2": {used: 5}, "md": {used: 100}, "p": {used: 115}}}
	u := top.attribute()
	if len(u) != 1 || u["a"] != 15 {
		t.Fatal(u)
	}
	if !top.disks[0].UsageAttributable || top.disks[1].UsageAttributable || top.disks[3].UsageAttributable {
		t.Fatal(top.disks)
	}
}

func TestUsageMatchesDf(t *testing.T) {
	if p := (usage{total: 100, used: 90, avail: 5}).pct(); p < 94.7 || p > 94.8 {
		t.Fatal(p)
	}
	if (usage{}).pct() != 0 {
		t.Fatal("empty")
	}
}

func TestPublishDropsRemovedDisk(t *testing.T) {
	r, s := NewRegistry(), storage{}
	temp := func(model.Disk) (string, string, string) { return "x", "ok", "" }
	s.publish(r, &topology{disks: []model.Disk{{ID: "a", Kind: "ssd"}, {ID: "ab", Kind: "ssd"}}, usage: map[string]usage{}}, "os", temp, time.Minute)
	s.publish(r, &topology{disks: []model.Disk{{ID: "ab", Kind: "ssd"}}, usage: map[string]usage{}}, "os", temp, time.Minute)
	inv, _ := r.Inventory()
	if len(inv.Disks) != 1 || len(inv.Sensors) != 3 {
		t.Fatal(inv.Sensors)
	}
}

func TestSMBIOS(t *testing.T) {
	mem := make([]byte, 0x22)
	mem[0], mem[1], mem[0x10], mem[0x12], mem[0x1a] = 17, 0x22, 1, 0x1a, 2
	binary.LittleEndian.PutUint16(mem[0x0c:], 16384)
	binary.LittleEndian.PutUint16(mem[0x15:], 3600)
	binary.LittleEndian.PutUint16(mem[0x20:], 3200)
	b := append(mem, "DIMM_A2\x00CMK32\x00\x00"...)
	empty := make([]byte, 0x15)
	empty[0], empty[1], empty[0x10] = 17, 0x15, 1
	b = append(b, append(empty, "DIMM_A1\x00\x00"...)...)
	b = append(b, 2, 8, 0, 0, 1, 2, 0, 0)
	b = append(b, "MSI\x00B550\x00\x00"...)
	s := parseSMBIOS(b)
	if s.board != "MSI B550" || s.memType != "DDR4" || len(s.modules) != 2 {
		t.Fatalf("%+v", s)
	}
	m := s.modules[0]
	if *m.Bytes != 16<<30 || *m.Speed != 3200 || *m.Part != "CMK32" || m.Slot != "DIMM_A2" || s.modules[1].Bytes != nil {
		t.Fatalf("%+v", m)
	}
	for i := range b { // damaged tables must not crash the agent
		parseSMBIOS(b[:i])
	}
}

func TestWindowsLayouts(t *testing.T) {
	d := make([]byte, 100)
	for off, v := range map[int]uint32{12: 40, 16: 50, 20: 70, 24: 80, 28: 17} {
		binary.LittleEndian.PutUint32(d[off:], v)
	}
	copy(d[40:], "Samsung \x00")
	copy(d[50:], "SSD 970 EVO\x00")
	copy(d[70:], "2B2Q\x00")
	copy(d[80:], "  0025_38.\x00")
	if v, m, f, s, bus := parseDeviceDescriptor(d); v != "Samsung" || m != "SSD 970 EVO" || f != "2B2Q" || s != "0025_38" || bus != 17 {
		t.Fatal(v, m, f, s, bus)
	}
	parseDeviceDescriptor(d[:20])

	e := make([]byte, 8+24*2)
	e[0], e[8], e[32] = 2, 3, 3
	if x := parseExtents(e); len(x) != 1 || x[0] != 3 {
		t.Fatal(x)
	}

	c := make([]byte, 40)
	binary.LittleEndian.PutUint16(c[12:], 1)
	binary.LittleEndian.PutUint16(c[26:], 41)
	if v, ok := parseTemperature(c); !ok || v != 41 {
		t.Fatal(v, ok)
	}
	binary.LittleEndian.PutUint16(c[26:], 0x8000)
	if _, ok := parseTemperature(c); ok {
		t.Fatal("not-reported marker taken as a temperature")
	}

	core := func(class byte, mask uint64) []byte {
		b := make([]byte, 48)
		binary.LittleEndian.PutUint32(b[4:], 48)
		b[9] = class
		binary.LittleEndian.PutUint64(b[32:], mask)
		return b
	}
	pkg := make([]byte, 48)
	pkg[0], pkg[4] = 3, 48
	cores, sockets := parseProcessors(bytes.Join([][]byte{core(1, 3), core(0, 4), pkg}, nil))
	if sockets != 1 || len(cores) != 2 || cores[0].mask != 3 || cores[0].class != 1 || cores[1].mask != 4 {
		t.Fatal(cores, sockets)
	}
}

func TestShortNames(t *testing.T) {
	for in, want := range map[string]string{
		"Intel(R) Core(TM) i5-4590 CPU @ 3.30GHz": "Core i5-4590", "AMD Ryzen 7 5800X 8-Core Processor": "Ryzen 7 5800X",
		"13th Gen Intel(R) Core(TM) i7-13700K": "Core i7-13700K"} {
		if got := shortCPU(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
	if id := stableID("", "S4EW_NX0 R41"); id != "s4ew-nx0-r41" {
		t.Error(id)
	}
}

func TestWindowsATASmart(t *testing.T) {
	b := make([]byte, 4+512)
	for i, a := range [][2]uint64{{5, 212}, {9, 18934}, {187, 1}, {190, 1864923480112}, {194, 51539607600}} { // raw values of a real drive
		e := b[6+12*i:]
		e[0], e[3], e[4] = byte(a[0]), 98, 97
		var raw [8]byte
		binary.LittleEndian.PutUint64(raw[:], a[1])
		copy(e[5:11], raw[:6])
	}
	s, ok := parsePredictFailure(b)
	if !ok {
		t.Fatal("refused")
	}
	d := judge(s, "")
	if d.State != "attention" || d.Detail != "212 reallocated sectors; 1 uncorrectable error reported" || *d.Temp != 48 || *d.Hours != 18934 || len(d.Attributes) != 5 || d.Attributes[0].Threshold != nil {
		t.Fatalf("%+v", d)
	}
	b[0] = 1
	if s, _ = parsePredictFailure(b); judge(s, "").State != "failed" {
		t.Fatal("the drive's own warning was lost")
	}
	if _, ok := parsePredictFailure(make([]byte, 516)); ok {
		t.Fatal("empty data must not count as healthy")
	}
	if _, ok := parsePredictFailure(b[:100]); ok {
		t.Fatal("short data accepted")
	}
}

func TestWindowsNVMeSmart(t *testing.T) {
	b := nvmeHealthQuery()
	if len(b) != 560 || b[0] != 50 || b[8] != 3 || b[24] != 40 {
		t.Fatal("bad query")
	}
	if _, ok := parseNVMeHealth(b); ok {
		t.Fatal("an empty page must not count as healthy")
	}
	p := b[48:]
	binary.LittleEndian.PutUint16(p[1:], 36+273)
	p[3], p[4], p[5] = 100, 10, 11
	binary.LittleEndian.PutUint64(p[128:], 3192)
	s, ok := parseNVMeHealth(b)
	if !ok {
		t.Fatal("refused")
	}
	if d := judge(s, ""); d.State != "passed" || *d.Temp != 36 || *d.Hours != 3192 || d.Attributes[3].Raw != "11 %" {
		t.Fatalf("%+v", d)
	}
	p[0] = 4
	if s, _ = parseNVMeHealth(b); judge(s, "").State != "failed" {
		t.Fatal("critical warning ignored")
	}
}
