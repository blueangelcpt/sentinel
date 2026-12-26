package collect

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func words(v ...any) (b []byte) {
	for _, x := range v {
		b, _ = binary.Append(b, binary.LittleEndian, x)
	}
	return b
}

func TestXeEngines(t *testing.T) {
	b := words(uint32(3), uint32(0),
		uint16(4), uint16(0), uint16(0), uint16(0), [3]uint64{},
		uint16(2), uint16(1), uint16(1), uint16(0), [3]uint64{},
		uint16(5), uint16(0), uint16(0), uint16(0), [3]uint64{}) // VM_BIND is not an engine
	e := parseXeEngines(b)
	if len(e) != 2 || e[0].class != "ccs" || e[0].active != 0x400002 || e[0].total != 0x400003 {
		t.Fatalf("%+v", e)
	}
	if e[1].class != "vcs" || e[1].gt != 1 || e[1].active != 1<<60|0x201002 {
		t.Fatalf("%+v", e[1])
	}
	if parseXeEngines(b[:20]) != nil || parseXeEngines(nil) != nil {
		t.Fatal("a short answer must give nothing")
	}
}

func TestXeMemory(t *testing.T) {
	region := func(class uint16, total, used uint64) []byte {
		return words(class, uint16(0), uint32(4096), total, used, total, used, [6]uint64{})
	}
	b := append(words(uint32(2), uint32(0)), append(region(0, 99, 98), region(1, 24<<30, 5<<30)...)...)
	if total, used := parseXeMemory(b); total != 24<<30 || used != 5<<30 {
		t.Fatal(total, used)
	}
	if total, _ := parseXeMemory(b[:100]); total != 0 {
		t.Fatal("a cut-off region was counted")
	}
}

func TestI915Events(t *testing.T) {
	if e, ok := parseI915Event("vcs0-busy", "config=0x2000\n"); !ok || e.class != "vcs" || e.active != 0x2000 {
		t.Fatal(e, ok)
	}
	for n, c := range map[string]string{"rcs0-wait": "config=0x1", "rcs0-busy": "ns", "gt-busy": "config=0x9"} {
		if _, ok := parseI915Event(n, c); ok {
			t.Fatal(n)
		}
	}
}

func TestLoads(t *testing.T) {
	l := map[string]float64{}
	addLoad(l, "rcs", 10)
	addLoad(l, "ccs", 101)
	addLoad(l, "vcs", 5)
	addLoad(l, "vcs", 0)
	if l["util"] != 100 || l["compute"] != 100 || l["dec"] != 5 {
		t.Fatal(l)
	}
	if a := awakeShare(1000, 4000, 3*time.Second); a != 0 {
		t.Fatal(a)
	}
	if a := awakeShare(1000, 3400, 3*time.Second); a < 0.19 || a > 0.21 {
		t.Fatal(a)
	}
	if awakeShare(5000, 10, 3*time.Second) != 1 {
		t.Fatal("a counter that started again must not count as sleep")
	}
	if !letSleep(0.02, 1) || letSleep(1, 1) || !letSleep(1, 2) || letSleep(0.02, 0) {
		t.Fatal("letSleep")
	}
}

func TestGPUFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "gpu.json")
	now := time.UnixMilli(1_700_000_000_000)
	if _, ok := readGPUFile(p, now); ok {
		t.Fatal("no file")
	}
	os.WriteFile(p, []byte(`{"at":1700000000000,"cards":[{"slot":"0000:03:00.0","loads":{"util":0},"vramTotal":10,"vramUsed":3}]}`), 0o644)
	c, ok := readGPUFile(p, now.Add(4*time.Second))
	if v, have := c["0000:03:00.0"].Loads["util"]; !ok || !have || v != 0 {
		t.Fatal(c, ok)
	}
	if _, ok := readGPUFile(p, now.Add(time.Minute)); ok {
		t.Fatal("an old file must not be used")
	}
}
