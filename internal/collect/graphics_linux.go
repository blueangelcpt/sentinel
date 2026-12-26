package collect

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"sentinel/internal/model"
)

// intelGPUs lists Intel graphics and reads what the kernel publishes to every
// user. Cards driven by xe have sensors of their own. Graphics inside a
// processor have none: they share the processor's die and its temperature.
func (l *linux) intelGPUs(_ context.Context, ttl time.Duration) error {
	n := 0
	for _, card := range glob("/sys/class/drm/card[0-9]*") {
		dev := card + "/device"
		drv, err := filepath.EvalSymlinks(dev + "/driver")
		if strings.Contains(filepath.Base(card), "-") || err != nil {
			continue // a connector, not a card
		}
		driver := filepath.Base(drv)
		slot := ""
		if real, err := filepath.EvalSymlinks(dev); err == nil {
			slot = filepath.Base(real)
		}
		if (driver != "xe" && driver != "i915") || slot == "" {
			continue
		}
		vals, own := map[string]float64{}, false
		for _, h := range glob(dev + "/hwmon/hwmon*") {
			for _, f := range glob(h + "/temp*_input") {
				key := map[string]string{"pkg": "temp", "vram": "memtemp"}[read(strings.TrimSuffix(f, "_input")+"_label")]
				if v, err := readNum(f); key != "" && err == nil && plausible(v/1000) {
					vals[key], own = v/1000, true
				}
			}
			if v, err := readNum(h + "/fan1_input"); err == nil {
				vals["fan"] = v
			}
			for _, f := range glob(h + "/energy*_input") {
				if read(strings.TrimSuffix(f, "_input")+"_label") != "card" {
					continue
				}
				if v, err := readNum(f); err == nil && v > 0 {
					if w, ok := l.gpuPower.next(slot, uint64(v), time.Now()); ok {
						vals["power"] = w / 1e6 // microjoules per second
					}
				}
			}
		}
		for _, f := range []string{dev + "/tile0/gt0/freq0/act_freq", card + "/gt_act_freq_mhz"} {
			if v, err := readNum(f); err == nil {
				vals["clock"] = v * 1e6
				break
			}
		}
		kind, why := "discrete", "The "+driver+" driver does not give this to ordinary programs"
		if !own && strings.HasPrefix(slot, "0000:00:") {
			kind, why = "integrated", "These graphics are part of the processor and have no sensor of their own. See the CPU temperature"
		}
		name := intelName(read("/run/udev/data/+pci:"+slot), kind)
		g := model.GPU{ID: stableID("gpu.pci-", strings.TrimPrefix(slot, "0000:")), Index: n, Model: name, Short: shortGPU(name), Kind: kind, Driver: driver}
		n++
		have := map[string]bool{}
		l.gpuHave[g.ID] = merged(l.gpuHave[g.ID], vals)
		for k := range l.gpuHave[g.ID] {
			have[k] = true
		}
		defineGPU(l.r, g, driver, have, why)
		for k, v := range vals {
			l.r.Set(g.ID+"."+k, v, ttl)
		}
		inv, _ := l.r.Inventory()
		known := false
		for _, x := range inv.GPUs {
			known = known || x.ID == g.ID
		}
		if !known {
			l.r.Update(func(i *model.Inventory) { i.GPUs = append(append([]model.GPU{}, i.GPUs...), g) })
		}
	}
	return nil
}

// merged remembers every reading a card has given, so one missing round does
// not turn it into "unsupported".
func merged(seen map[string]bool, vals map[string]float64) map[string]bool {
	if seen == nil {
		seen = map[string]bool{}
	}
	for k := range vals {
		seen[k] = true
	}
	return seen
}

// intelName takes the marketing name from udev's record of a PCI device, which
// looks like "Battlemage G21 [Arc Pro B60]".
func intelName(udevData, kind string) string {
	for _, line := range strings.Split(udevData, "\n") {
		if s, ok := strings.CutPrefix(line, "E:ID_MODEL_FROM_DATABASE="); ok {
			if _, s, ok = strings.Cut(s, "["); ok {
				return "Intel " + strings.TrimSuffix(strings.TrimSpace(s), "]")
			}
		}
	}
	if kind == "integrated" {
		return "Intel integrated graphics"
	}
	return "Intel graphics"
}
