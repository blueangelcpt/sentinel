package collect

import (
	"context"
	"maps"
	"testing"
	"time"
	"unsafe"

	"sentinel/internal/model"
)

// NVML refuses a structure whose version does not carry its exact size.
func TestNVMLVersions(t *testing.T) {
	if v := nvmlVersion(unsafe.Sizeof(nvmlMemory2{}), 2); v != 0x2000028 {
		t.Errorf("memory %#x", v)
	}
	if v := nvmlVersion(unsafe.Sizeof(nvmlFanSpeed{}), 1); v != 0x100000c {
		t.Errorf("fan %#x", v)
	}
}

// deeper runs f with about 64 more bytes of stack in use for each step.
//
//go:noinline
func deeper(steps int, f func()) byte {
	var pad [64]byte
	if steps == 0 {
		f()
		return pad[0]
	}
	pad[steps%64] = 1
	return deeper(steps-1, f) + pad[(steps+1)%64]
}

// Runs only where an NVIDIA driver is installed. A goroutine's stack moves when
// it grows, and answers used to land in the place it had moved away from. Each
// depth starts on a small stack, so that at some of them it grows inside a call.
func TestNVMLAnswersSurviveStackGrowth(t *testing.T) {
	n := newNVML()
	if n == nil {
		t.Skip("no NVIDIA driver")
	}
	lost := 0
	for steps := 0; steps < 400; steps++ {
		done := make(chan bool)
		go func() {
			ok := false
			deeper(steps, func() {
				var c uint32
				ok = n.call("nvmlDeviceGetCount_v2", uintptr(unsafe.Pointer(&c))) && c > 0
			})
			done <- ok
		}()
		if !<-done {
			lost++
		}
		go func() {
			ok := false
			deeper(steps, func() { ok = n.text("nvmlSystemGetDriverVersion", 0) != "" })
			done <- ok
		}()
		if !<-done {
			lost++
		}
	}
	if lost > 0 {
		t.Fatalf("%d of 800 answers were lost", lost)
	}
}

// The first sample only starts the measurement; it must not show as a reading.
func TestClockNeedsTwoSamples(t *testing.T) {
	r := NewRegistry()
	r.Define(model.Sensor{Key: "cpu.clock"})
	c := &clock{r: r}
	if err := c.read(context.Background(), time.Minute); err != nil {
		t.Skip("no performance counters here: ", err)
	}
	if v := r.Values()["cpu.clock"]; v != nil {
		t.Fatal("a reading without a measurement", *v)
	}
	time.Sleep(200 * time.Millisecond)
	if err := c.read(context.Background(), time.Minute); err != nil {
		t.Fatal(err)
	}
	if v := r.Values()["cpu.clock"]; v == nil || *v < 1e8 || *v > 1e10 {
		t.Fatal("not a clock speed in Hz", v)
	}
}

// Runs on whatever adapter this computer has, against no made-up numbers.
func TestGraphicsStatistics(t *testing.T) {
	r := NewRegistry()
	gpus, pci := adapters()
	if len(gpus) == 0 {
		t.Skip("no graphics adapter")
	}
	r.Update(func(i *model.Inventory) { i.GPUs = gpus })
	g := &graphics{r: r, pci: pci}
	if err := g.read(context.Background(), time.Minute); err != nil {
		t.Skip(err)
	}
	c := g.cards[0]
	kinds := map[uint32]bool{}
	for _, e := range c.engines {
		kinds[e.kind] = true
	}
	if !kinds[1] {
		t.Errorf("no 3D engine: %+v", c.engines)
	}
	time.Sleep(time.Second)
	v, err := c.values()
	if u, ok := v["util"]; err != nil || !ok || u < 0 || u > 100 {
		t.Error(v, err)
	}
	t.Log(c.gpu.Model, c.engines, v)
}

func TestPCIID(t *testing.T) {
	if s := pciID(`PCI\VEN_8086&DEV_9A49&SUBSYS_87FE103C&REV_01`); s != "VEN_8086&DEV_9A49" {
		t.Error(s)
	}
}

// Two scans of this computer's own disks: the second must say the same, also
// for hard disks it left alone.
func TestSecondScanKeepsIdleDisks(t *testing.T) {
	r := NewRegistry()
	w := &win{r: r, health: newDiskHealth(), awake: map[string]smartDisk{}, quiet: quietDisks{}, volumes: map[string]scannedVolume{}}
	scan := func() (map[string]string, map[string]string) {
		if err := w.storageScan(context.Background(), time.Minute); err != nil {
			t.Fatal(err)
		}
		inv, _ := r.Inventory()
		disks, volumes := map[string]string{}, map[string]string{}
		for _, d := range inv.Disks {
			disks[d.ID] = d.Device + d.Kind + d.Smart
		}
		for _, v := range inv.Volumes {
			volumes[v.ID] = v.Label
		}
		return disks, volumes
	}
	d1, v1 := scan()
	d2, v2 := scan()
	if len(d1) == 0 || !maps.Equal(d1, d2) || !maps.Equal(v1, v2) {
		t.Error(len(d1), len(d2), len(v1), len(v2))
	}
	_, idle := w.physicalDisks()
	t.Log("disks", len(d2), "left alone", len(idle), "may sleep", disksMaySleep())
}
