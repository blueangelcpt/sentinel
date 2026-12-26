package collect

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"

	"sentinel/internal/model"
)

const (
	gpuPath   = "/run/sentinel-gpu/gpu.json"
	gpuEvery  = 3 * time.Second
	gpuSample = 300 * time.Millisecond
)

type gpuCounter struct {
	engine
	fd, totalFD     int
	last, lastTotal uint64
}

// gpuTile is a part of a card that sleeps on its own ("GT" in Intel's terms).
type gpuTile struct {
	engines []engine
	open    []gpuCounter
	sleep   string // file with the milliseconds slept; empty if there is none
	slept   float64
	at      time.Time
	idle    int
	retry   time.Time
	problem string
}

type gpuWatch struct {
	slot, driver, node string
	pmu                uint32
	tiles              []*gpuTile
	problem            string
}

// ServeGPU is the graphics helper. The kernel gives the load and memory use of
// Intel cards only to programs with CAP_PERFMON, so this small program has it
// instead of the agent. It has no network access and changes nothing.
func ServeGPU(ctx context.Context) error {
	var cards []*gpuWatch
	for _, c := range intelCards() {
		cards = append(cards, newGPUWatch(c))
	}
	if len(cards) == 0 {
		slog.Info("no Intel graphics here, nothing to do")
		return nil
	}
	said := map[string]string{}
	t := time.NewTicker(gpuEvery)
	defer t.Stop()
	for {
		f := gpuFile{Cards: []gpuCard{}}
		for _, w := range cards {
			c := w.read()
			if p, ok := said[c.Slot]; !ok || p != c.Problem {
				slog.Info("graphics helper", "card", c.Slot, "problem", c.Problem)
				said[c.Slot] = c.Problem
			}
			f.Cards = append(f.Cards, c)
		}
		f.At = time.Now().UnixMilli()
		b, err := json.Marshal(f)
		if err != nil {
			return err
		}
		if err := os.WriteFile(gpuPath+".new", b, 0o644); err != nil {
			return err
		}
		if err := os.Rename(gpuPath+".new", gpuPath); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

type intelCard struct{ card, dev, slot, driver string }

func intelCards() (out []intelCard) {
	for _, card := range glob("/sys/class/drm/card[0-9]*") {
		if strings.Contains(filepath.Base(card), "-") {
			continue // a connector, not a card
		}
		drv, err := filepath.EvalSymlinks(card + "/device/driver")
		real, err2 := filepath.EvalSymlinks(card + "/device")
		if d := filepath.Base(drv); err == nil && err2 == nil && (d == "xe" || d == "i915") {
			out = append(out, intelCard{card, card + "/device", filepath.Base(real), d})
		}
	}
	return out
}

func newGPUWatch(c intelCard) *gpuWatch {
	w := &gpuWatch{slot: c.slot, driver: c.driver}
	var engines []engine
	var pmu string
	if c.driver == "xe" {
		pmu = "/sys/bus/event_source/devices/xe_" + strings.ReplaceAll(c.slot, ":", "_")
		if n := glob(c.dev + "/drm/renderD*"); len(n) > 0 {
			w.node = "/dev/dri/" + filepath.Base(n[0])
		}
		b, err := xeQuery(w.node, 0)
		if err != nil {
			w.problem = "The graphics helper cannot open the card: " + err.Error()
		}
		engines = parseXeEngines(b)
	} else {
		pmu = "/sys/bus/event_source/devices/i915"
		if _, err := os.Stat(pmu + "_" + strings.ReplaceAll(c.slot, ":", "_")); err == nil {
			pmu += "_" + strings.ReplaceAll(c.slot, ":", "_")
		}
		for _, f := range glob(pmu + "/events/*-busy") {
			if e, ok := parseI915Event(filepath.Base(f), read(f)); ok {
				engines = append(engines, e)
			}
		}
	}
	typ, err := readNum(pmu + "/type")
	if err != nil || (c.driver == "xe" && len(glob(pmu+"/events/engine-active-ticks")) == 0) {
		if w.problem == "" {
			w.problem = "The " + c.driver + " driver of this kernel has no load counters"
		}
		return w
	}
	w.pmu = uint32(typ)
	byGT := map[int]*gpuTile{}
	for _, e := range engines {
		t := byGT[e.gt]
		if t == nil {
			t = &gpuTile{}
			if c.driver == "xe" {
				if s := glob(c.dev + "/tile*/gt" + strconv.Itoa(e.gt) + "/gtidle/idle_residency_ms"); len(s) > 0 {
					t.sleep = s[0]
				}
			}
			byGT[e.gt], w.tiles = t, append(w.tiles, t)
		}
		t.engines = append(t.engines, e)
	}
	return w
}

func (w *gpuWatch) read() gpuCard {
	c := gpuCard{Slot: w.slot, Loads: map[string]float64{}, Problem: w.problem}
	complete := true
	for _, t := range w.tiles {
		loads, ok := t.round(w.pmu)
		complete = complete && ok
		for k, v := range loads {
			if old, have := c.Loads[k]; !have || v > old {
				c.Loads[k] = v
			}
		}
		if t.problem != "" {
			c.Problem = t.problem
		}
	}
	if !complete {
		// The part that was not measured may be the busy one.
		delete(c.Loads, "util")
	}
	if w.driver == "xe" && w.node != "" {
		if b, err := xeQuery(w.node, 1); err == nil {
			// Older kernels answer 0 for "used" when they refuse to tell.
			c.VRAMTotal, c.VRAMUsed = parseXeMemory(b)
		}
	}
	return c
}

// round measures the load since the last round. It reports false if it could not.
func (t *gpuTile) round(pmu uint32) (map[string]float64, bool) {
	now, awake := time.Now(), 1.0
	if len(t.open) == 0 {
		if t.sleep != "" {
			slept, err := readNum(t.sleep)
			before, at := t.slept, t.at
			t.slept, t.at = slept, now
			if err == nil && !at.IsZero() {
				awake = awakeShare(before, slept, now.Sub(at))
			}
			if t.problem == "" && awake < 0.005 {
				loads := map[string]float64{}
				for _, e := range t.engines {
					addLoad(loads, e.class, 0)
				}
				return loads, true
			}
		}
		if now.Before(t.retry) {
			return nil, false
		}
		if err := t.start(pmu); err != nil {
			t.stop()
			t.retry = now.Add(time.Minute)
			t.problem = "The kernel refused the load counters: " + err.Error()
			if errors.Is(err, unix.EACCES) || errors.Is(err, unix.EPERM) {
				t.problem = "The graphics helper may not read the load counters"
			}
			return nil, false
		}
		t.problem, t.idle = "", 0
		time.Sleep(gpuSample) // a first reading at once
	}
	loads, ok := t.measure()
	if !ok {
		t.stop()
		return nil, false
	}
	if loads["util"] < 0.1 {
		t.idle++
	} else {
		t.idle = 0
	}
	if t.sleep != "" && letSleep(awake, t.idle) {
		t.stop()
		t.slept, _ = readNum(t.sleep)
		t.at = time.Now()
	}
	return loads, true
}

func (t *gpuTile) start(pmu uint32) error {
	for _, e := range t.engines {
		c := gpuCounter{engine: e, fd: -1, totalFD: -1}
		var err error
		if c.fd, err = openCounter(pmu, e.active); err == nil && e.total != 0 {
			c.totalFD, err = openCounter(pmu, e.total)
		}
		t.open = append(t.open, c)
		if err != nil {
			return err
		}
	}
	_, ok := t.measure() // the starting point
	if !ok {
		return errors.New("no answer")
	}
	return nil
}

func (t *gpuTile) stop() {
	for _, c := range t.open {
		for _, fd := range []int{c.fd, c.totalFD} {
			if fd >= 0 {
				unix.Close(fd)
			}
		}
	}
	t.open = nil
}

func (t *gpuTile) measure() (map[string]float64, bool) {
	loads := map[string]float64{}
	for i := range t.open {
		c := &t.open[i]
		n, total, ok := readCounter(c.fd)
		if ok && c.totalFD >= 0 {
			total, _, ok = readCounter(c.totalFD)
		}
		if !ok {
			return nil, false
		}
		dn, dt := n-c.last, total-c.lastTotal
		c.last, c.lastTotal = n, total
		if dt > 0 {
			addLoad(loads, c.class, 100*float64(dn)/float64(dt))
		}
	}
	return loads, true
}

func openCounter(pmu uint32, config uint64) (int, error) {
	a := unix.PerfEventAttr{Type: pmu, Config: config, Read_format: unix.PERF_FORMAT_TOTAL_TIME_ENABLED}
	a.Size = uint32(unsafe.Sizeof(a))
	return unix.PerfEventOpen(&a, -1, 0, -1, unix.PERF_FLAG_FD_CLOEXEC)
}

func readCounter(fd int) (value, enabled uint64, ok bool) {
	var b [16]byte
	n, err := unix.Read(fd, b[:])
	return binary.NativeEndian.Uint64(b[:]), binary.NativeEndian.Uint64(b[8:]), err == nil && n == len(b)
}

// xeQuery asks the xe driver one DRM_XE_DEVICE_QUERY question: 0 for the
// engines, 1 for the memory regions.
func xeQuery(node string, what uint32) ([]byte, error) {
	fd, err := unix.Open(node, unix.O_RDONLY|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	defer unix.Close(fd)
	q := struct {
		extensions  uint64
		query, size uint32
		data        uint64
		reserved    [2]uint64
	}{query: what}
	ask := func() error {
		const request = 0xC0286440 // DRM_IOCTL_XE_DEVICE_QUERY
		if _, _, e := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), request, uintptr(unsafe.Pointer(&q))); e != 0 {
			return e
		}
		return nil
	}
	if err := ask(); err != nil { // the first call returns the size
		return nil, err
	}
	if q.size == 0 || q.size > 1<<16 {
		return nil, errors.New("unexpected answer size")
	}
	b := make([]byte, q.size)
	var pin runtime.Pinner
	pin.Pin(&b[0])
	defer pin.Unpin()
	q.data = uint64(uintptr(unsafe.Pointer(&b[0])))
	return b, ask()
}

// addHelper adds the helper's readings for one card and explains the gaps.
func addHelper(g *model.GPU, c gpuCard, running bool, vals map[string]float64) (why map[string]string) {
	for k, v := range c.Loads {
		vals[k] = v
	}
	if c.VRAMTotal > 0 {
		t := c.VRAMTotal
		g.VRAMBytes = &t
		if c.VRAMUsed > 0 {
			vals["vram"] = float64(c.VRAMUsed)
		}
	}
	why = map[string]string{"enc": "Intel's video engines encode and decode. Their load is shown as video decode"}
	if g.Kind == "integrated" {
		why["vram"] = "These graphics use the computer's main memory"
	}
	reason := c.Problem
	if !running {
		reason = gpuHelperMissing
	}
	if reason != "" {
		for _, k := range []string{"util", "compute", "dec", "enc", "vram"} {
			if k != "vram" || g.Kind != "integrated" {
				why[k] = reason
			}
		}
	}
	return why
}
