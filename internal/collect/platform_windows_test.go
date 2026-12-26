package collect

import (
	"context"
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
