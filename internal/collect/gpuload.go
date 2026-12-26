package collect

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"time"
)

// gpuFile is how the graphics helper hands its readings to the agent.
type gpuFile struct {
	At    int64     `json:"at"`
	Cards []gpuCard `json:"cards"`
}

type gpuCard struct {
	Slot string `json:"slot"`
	// Loads has "util" (the busiest engine), and "compute" and "dec" on cards
	// with such engines, in percent. A load that was not measured is absent.
	Loads     map[string]float64 `json:"loads"`
	VRAMTotal int64              `json:"vramTotal,omitempty"`
	VRAMUsed  int64              `json:"vramUsed,omitempty"`
	Problem   string             `json:"problem,omitempty"`
}

const gpuHelperMissing = "The graphics helper (sentinel-gpu) is not running on this computer"

func readGPUFile(path string, now time.Time) (map[string]gpuCard, bool) {
	var f gpuFile
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &f) != nil || now.Sub(time.UnixMilli(f.At)).Abs() > 15*time.Second {
		return nil, false
	}
	out := map[string]gpuCard{}
	for _, c := range f.Cards {
		out[c.Slot] = c
	}
	return out, true
}

// engine is one unit of a card that runs work, with the counters to open.
type engine struct {
	class         string // rcs, ccs, bcs, vcs or vecs, as the kernel names them
	gt            int
	active, total uint64 // counter configurations; total is unused on i915
}

var xeClasses = []string{"rcs", "bcs", "vcs", "vecs", "ccs"} // DRM_XE_ENGINE_CLASS_*

// parseXeEngines decodes struct drm_xe_query_engines. The counter layout is in
// /sys/bus/event_source/devices/xe_*/format.
func parseXeEngines(b []byte) (out []engine) {
	if len(b) < 8 {
		return nil
	}
	n := int(binary.LittleEndian.Uint32(b))
	for b = b[8:]; n > 0 && len(b) >= 32; n, b = n-1, b[32:] {
		class, inst, gt := binary.LittleEndian.Uint16(b), binary.LittleEndian.Uint16(b[2:]), binary.LittleEndian.Uint16(b[4:])
		if int(class) >= len(xeClasses) {
			continue
		}
		c := uint64(gt)<<60 | uint64(class)<<20 | uint64(inst)<<12
		out = append(out, engine{class: xeClasses[class], gt: int(gt), active: c | 2, total: c | 3})
	}
	return out
}

// parseXeMemory decodes struct drm_xe_query_mem_regions and adds up the card's
// own memory.
func parseXeMemory(b []byte) (total, used int64) {
	if len(b) < 8 {
		return 0, 0
	}
	n := int(binary.LittleEndian.Uint32(b))
	for b = b[8:]; n > 0 && len(b) >= 88; n, b = n-1, b[88:] {
		if binary.LittleEndian.Uint16(b) == 1 { // DRM_XE_MEM_REGION_CLASS_VRAM
			total += int64(binary.LittleEndian.Uint64(b[8:]))
			used += int64(binary.LittleEndian.Uint64(b[16:]))
		}
	}
	return total, used
}

// parseI915Event reads one file of i915's events folder, such as "rcs0-busy"
// holding "config=0x0".
func parseI915Event(name, content string) (engine, bool) {
	unit, ok := strings.CutSuffix(name, "-busy")
	class := strings.TrimRight(unit, "0123456789")
	v, found := strings.CutPrefix(strings.TrimSpace(content), "config=")
	c, err := strconv.ParseUint(v, 0, 64)
	known := false
	for _, x := range xeClasses {
		known = known || x == class
	}
	return engine{class: class, active: c}, ok && found && err == nil && known
}

// awakeShare is the part of an interval, 0 to 1, in which a card was awake,
// from its counter of milliseconds slept. While it sleeps its engines are off
// and their load is zero.
func awakeShare(before, after float64, elapsed time.Duration) float64 {
	if elapsed <= 0 || after < before {
		return 1 // unknown: the counter started again
	}
	return max(0, 1-(after-before)/float64(elapsed.Milliseconds()))
}

// letSleep decides whether to close the load counters after a measurement. An
// open xe counter keeps that part of the card awake, which costs several watts.
// awake is the share before the counters were opened, or 1 if they already
// were; idle is the number of measurements in a row without load. A desktop
// wakes a card for some milliseconds every few seconds: one short measurement
// is enough for that.
func letSleep(awake float64, idle int) bool {
	return idle >= 2 || idle == 1 && awake < 0.2
}

// addLoad keeps the busiest engine of each kind.
func addLoad(loads map[string]float64, class string, pct float64) {
	pct = min(max(pct, 0), 100)
	keys := []string{"util"}
	switch class {
	case "ccs":
		keys = append(keys, "compute")
	case "vcs":
		keys = append(keys, "dec")
	}
	for _, k := range keys {
		if v, ok := loads[k]; !ok || pct > v {
			loads[k] = pct
		}
	}
}
