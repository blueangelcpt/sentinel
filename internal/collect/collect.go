// Package collect reads hardware. Every collector is read-only.
//
// Collectors run on their own timers and write into a Registry, so a slow one
// cannot hold up a fast one. A reading that is not refreshed in time becomes
// "no measurement"; it is never repeated as if it were current.
package collect

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math"
	"os"
	"regexp"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"sentinel/internal/model"
)

type reading struct {
	v       float64
	expires time.Time
}

// Registry holds the inventory, the sensor definitions and the latest readings.
type Registry struct {
	mu    sync.Mutex
	inv   model.Inventory
	defs  map[string]model.Sensor
	order []string
	vals  map[string]reading
	caps  map[string]model.Capability
	capsO []string
	gen   uint64

	SmartMinutes atomic.Int64 // how often to take over disk health; set by the server
}

func NewRegistry() *Registry {
	return &Registry{defs: map[string]model.Sensor{}, vals: map[string]reading{}, caps: map[string]model.Capability{}, gen: 1}
}

// Define adds or changes a sensor. Redefining it identically is free.
func (r *Registry) Define(s model.Sensor) {
	if s.Availability == "" {
		s.Availability = "ok"
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	old, ok := r.defs[s.Key]
	if ok && old == s {
		return
	}
	if !ok {
		r.order = append(r.order, s.Key)
	}
	r.defs[s.Key] = s
	r.gen++
}

func (r *Registry) Set(key string, v float64, ttl time.Duration) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return
	}
	r.mu.Lock()
	r.vals[key] = reading{v, time.Now().Add(ttl)}
	r.mu.Unlock()
}

// Remove drops sensors with the given prefix, e.g. when a disk is unplugged.
func (r *Registry) Remove(prefix string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	keep := r.order[:0]
	for _, k := range r.order {
		if strings.HasPrefix(k, prefix) {
			delete(r.defs, k)
			delete(r.vals, k)
			r.gen++
		} else {
			keep = append(keep, k)
		}
	}
	r.order = keep
}

// Update edits the inventory and marks it as changed.
func (r *Registry) Update(f func(*model.Inventory)) {
	r.mu.Lock()
	f(&r.inv)
	r.gen++
	r.mu.Unlock()
}

func (r *Registry) Capability(c model.Capability) {
	r.mu.Lock()
	defer r.mu.Unlock()
	old, ok := r.caps[c.Name]
	if ok && old == c {
		return
	}
	if !ok {
		r.capsO = append(r.capsO, c.Name)
	}
	r.caps[c.Name] = c
	r.gen++
}

func (r *Registry) Gen() uint64 { r.mu.Lock(); defer r.mu.Unlock(); return r.gen }

func (r *Registry) Inventory() (model.Inventory, uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	inv := r.inv
	inv.Disks = append([]model.Disk{}, inv.Disks...)
	inv.Volumes = append([]model.Volume{}, inv.Volumes...)
	inv.GPUs = append([]model.GPU{}, inv.GPUs...)
	inv.Capabilities = nil
	for _, n := range r.capsO {
		inv.Capabilities = append(inv.Capabilities, r.caps[n])
	}
	inv.Sensors = nil
	for _, k := range r.order {
		inv.Sensors = append(inv.Sensors, r.defs[k])
	}
	// Collectors start together, so put their sensors in a fixed order.
	sort.SliceStable(inv.Sensors, func(i, j int) bool {
		a, b := inv.Sensors[i], inv.Sensors[j]
		if a.Component != b.Component {
			return a.Component < b.Component
		}
		return a.Key < b.Key
	})
	return inv, r.gen
}

// Values returns every defined sensor; expired readings are nil.
func (r *Registry) Values() map[string]*float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	now, out := time.Now(), make(map[string]*float64, len(r.defs))
	for k := range r.defs {
		if v, ok := r.vals[k]; ok && now.Before(v.expires) {
			x := v.v
			out[k] = &x
		} else {
			out[k] = nil
		}
	}
	return out
}

// task is one collector. fn receives the time a reading should stay valid.
type task struct {
	name  string
	every time.Duration // 0 = the configured live interval
	fn    func(ctx context.Context, ttl time.Duration) error
}

// Run starts every collector for this platform and blocks until ctx ends.
func Run(ctx context.Context, reg *Registry, live func() time.Duration) {
	var wg sync.WaitGroup
	for _, t := range platform(ctx, reg) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			last := ""
			for {
				every := t.every
				if every == 0 {
					every = live()
				}
				err := guard(ctx, t, every*3+2*time.Second)
				msg := ""
				if err != nil {
					msg = err.Error()
				}
				if msg != last && ctx.Err() == nil {
					if msg != "" {
						slog.Warn("collector failed", "collector", t.name, "error", msg)
					} else {
						slog.Info("collector recovered", "collector", t.name)
					}
					last = msg
				}
				select {
				case <-ctx.Done():
					return
				case <-time.After(every):
				}
			}
		}()
	}
	wg.Wait()
}

func guard(ctx context.Context, t task, ttl time.Duration) (err error) {
	defer func() {
		if p := recover(); p != nil {
			slog.Debug("collector panic", "collector", t.name, "stack", string(debug.Stack()))
			err = fmt.Errorf("panic: %v", p)
		}
	}()
	return t.fn(ctx, ttl)
}

// rates turns ever-growing counters into per-second values. A counter that
// went backwards was reset, so that interval has no rate.
type rates struct {
	prev map[string]uint64
	at   map[string]time.Time
}

func newRates() *rates { return &rates{map[string]uint64{}, map[string]time.Time{}} }

func (r *rates) next(key string, v uint64, now time.Time) (float64, bool) {
	p, seen := r.prev[key]
	t := r.at[key]
	r.prev[key], r.at[key] = v, now
	dt := now.Sub(t).Seconds()
	if !seen || v < p || dt <= 0 {
		return 0, false
	}
	return float64(v-p) / dt, true
}

// busy returns the share of non-idle time since the last call, 0 to 100.
type busy struct{ idle, total map[string]uint64 }

func newBusy() *busy { return &busy{map[string]uint64{}, map[string]uint64{}} }

func (b *busy) next(key string, idle, total uint64) (float64, bool) {
	pi, seen := b.idle[key]
	pt := b.total[key]
	b.idle[key], b.total[key] = idle, total
	if !seen || total <= pt || idle < pi {
		return 0, false
	}
	return math.Min(100, math.Max(0, 100*(1-float64(idle-pi)/float64(total-pt)))), true
}

var unsafeID = regexp.MustCompile(`[^a-z0-9]+`)

// stableID turns a serial or path into something safe in a sensor key and URL.
func stableID(prefix, s string) string {
	id := strings.Trim(unsafeID.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if id == "" || len(id) > 40 {
		h := sha256.Sum256([]byte(s))
		id = hex.EncodeToString(h[:6])
	}
	return prefix + id
}

var cpuNoise = regexp.MustCompile(`(?i)\((r|tm)\)|\bcpu\b|@.*$|\b\d+-core processor\b|\bprocessor\b|with radeon.*$|\bintel\b|\bamd\b|\bapple\b|\b\d+th gen\b`)

func shortCPU(m string) string {
	return strings.Join(strings.Fields(cpuNoise.ReplaceAllString(m, " ")), " ")
}

func shortGPU(m string) string {
	for _, w := range []string{"NVIDIA ", "GeForce ", "AMD ", "Intel(R) ", "Intel ", "(R)", "(TM)", "Radeon(TM) "} {
		m = strings.ReplaceAll(m, w, "")
	}
	return strings.TrimSpace(m)
}

func hostname() string {
	h, _ := os.Hostname()
	if h == "" {
		return "Unnamed computer"
	}
	return h
}

func defineBasics(r *Registry, osSource, swapLabel string) {
	for _, s := range []model.Sensor{
		{Key: "cpu.util", Label: "CPU load", Component: "processor", Quantity: "percent", Source: osSource},
		{Key: "mem.used", Label: "Memory used", Component: "memory", Quantity: "memory", Source: osSource},
		{Key: "mem.pct", Label: "Memory load", Component: "memory", Quantity: "percent", Source: osSource},
		{Key: "mem.cached", Label: "Memory cached", Component: "memory", Quantity: "memory", Source: osSource},
		{Key: "mem.swap", Label: swapLabel, Component: "memory", Quantity: "memory", Source: osSource},
		{Key: "net.down", Label: "Download", Component: "network", Quantity: "netrate", Source: osSource},
		{Key: "net.up", Label: "Upload", Component: "network", Quantity: "netrate", Source: osSource},
	} {
		r.Define(s)
	}
}

func missing(key, label, component, quantity, state, detail string) model.Sensor {
	return model.Sensor{Key: key, Label: label, Component: component, Quantity: quantity, Source: "none", Availability: state, Detail: detail}
}

func coreLabel(c model.Core) string {
	switch c.Kind {
	case "performance":
		return fmt.Sprintf("P-core %d", c.ID)
	case "efficiency":
		return fmt.Sprintf("E-core %d", c.ID)
	}
	return fmt.Sprintf("Core %d", c.ID)
}

type gpuMetric struct{ key, label, quantity, class string }

var gpuMetrics = []gpuMetric{
	{"util", "load", "percent", ""}, {"temp", "core temperature", "temperature", "gpu"},
	{"hotspot", "hotspot", "temperature", "gpu-hotspot"}, {"memtemp", "memory temperature", "temperature", "gpu-memory"},
	{"vram", "VRAM used", "memory", ""}, {"clock", "core clock", "frequency", ""}, {"memclock", "memory clock", "frequency", ""},
	{"power", "power", "power", ""}, {"fan", "fan", "rpm", ""},
	{"compute", "compute", "percent", ""}, {"enc", "video encode", "percent", ""}, {"dec", "video decode", "percent", ""},
}

// defineGPU declares every graphics sensor the console shows; those not in ok
// are marked unsupported with a reason instead of being left out. A note is a
// better reason for one of them.
func defineGPU(r *Registry, g model.GPU, source string, ok map[string]bool, why string, notes map[string]string) {
	for _, m := range gpuMetrics {
		s := model.Sensor{Key: g.ID + "." + m.key, Label: g.Short + " " + m.label, Component: "graphics", Quantity: m.quantity, Source: source, LimitClass: m.class}
		if !ok[m.key] {
			s.Availability, s.Detail = "unsupported", why
			if n := notes[m.key]; n != "" {
				s.Detail = n
			}
		}
		r.Define(s)
	}
}

func defineDisk(r *Registry, d model.Disk, osSource, tempSource, tempState, tempDetail string) {
	k := "disk." + d.ID
	t := model.Sensor{Key: k + ".temp", Label: d.Label + " temperature", Component: "storage", Quantity: "temperature", Source: tempSource, LimitClass: d.Kind, Availability: tempState, Detail: tempDetail}
	r.Define(t)
	r.Define(model.Sensor{Key: k + ".read", Label: d.Label + " read", Component: "storage", Quantity: "diskrate", Source: osSource})
	r.Define(model.Sensor{Key: k + ".write", Label: d.Label + " write", Component: "storage", Quantity: "diskrate", Source: osSource})
	if d.UsageAttributable {
		r.Define(model.Sensor{Key: k + ".used", Label: d.Label + " used", Component: "storage", Quantity: "capacity", Source: osSource})
	}
}

func defineVolume(r *Registry, v model.Volume, osSource string) {
	class := "volume"
	if v.Kind == "pool" {
		class = "pool"
	}
	r.Define(model.Sensor{Key: "vol." + v.ID + ".used", Label: v.Label + " used", Component: "storage", Quantity: "capacity", Source: osSource})
	r.Define(model.Sensor{Key: "vol." + v.ID + ".pct", Label: v.Label + " fill", Component: "storage", Quantity: "percent", Source: osSource, LimitClass: class})
}

type usage struct{ total, used, avail uint64 }

// pct matches what df reports: space reserved for root counts as unavailable.
func (u usage) pct() float64 {
	if u.used+u.avail == 0 {
		return 0
	}
	return 100 * float64(u.used) / float64(u.used+u.avail)
}

// topology is one scan of disks and volumes, platform-neutral.
type topology struct {
	disks   []model.Disk
	volumes []model.Volume
	usage   map[string]usage // by volume id
}

// attribute decides which disks have a usage figure of their own: only those
// where every volume they hold lives on that one disk.
func (t *topology) attribute() map[string]uint64 {
	used, shared, has := map[string]uint64{}, map[string]bool{}, map[string]bool{}
	for _, v := range t.volumes {
		if v.Kind == "pool" {
			continue
		}
		for _, d := range v.DiskIDs {
			has[d] = true
			if len(v.DiskIDs) > 1 {
				shared[d] = true
			}
			used[d] += t.usage[v.ID].used
		}
	}
	for i := range t.disks {
		d := &t.disks[i]
		d.UsageAttributable = has[d.ID] && !shared[d.ID]
		if !d.UsageAttributable {
			delete(used, d.ID)
		}
	}
	return used
}

func (t *topology) signature() string {
	var b strings.Builder
	for _, d := range t.disks {
		fmt.Fprint(&b, d.ID, d.Device, d.CapacityBytes, d.UsageAttributable, d.Smart, d.SmartDetail, ";")
		if d.PowerOnHours != nil {
			fmt.Fprint(&b, *d.PowerOnHours)
		}
		for _, a := range d.Attributes {
			fmt.Fprint(&b, a.ID, a.Raw, a.State, ",")
		}
	}
	for _, v := range t.volumes {
		fmt.Fprint(&b, v.ID, v.Mount, v.TotalBytes, v.DiskIDs, v.PoolID, ";")
	}
	return b.String()
}

// storage publishes a topology scan and drops what has gone.
type storage struct {
	sig  string
	keys map[string]bool
}

func (s *storage) publish(r *Registry, t *topology, src string, temp func(model.Disk) (source, state, detail string), ttl time.Duration) {
	perDisk := t.attribute()
	if sig := t.signature(); sig != s.sig {
		s.sig = sig
		now := map[string]bool{}
		for _, d := range t.disks {
			a, b, c := temp(d)
			defineDisk(r, d, src, a, b, c)
			now["disk."+d.ID+"."] = true
		}
		for _, v := range t.volumes {
			defineVolume(r, v, src)
			now["vol."+v.ID+"."] = true
		}
		gone := []string{}
		for k := range s.keys {
			if !now[k] {
				gone = append(gone, k)
			}
		}
		sort.Strings(gone)
		for _, k := range gone {
			r.Remove(k)
		}
		s.keys = now
		r.Update(func(i *model.Inventory) { i.Disks, i.Volumes = t.disks, t.volumes })
	}
	for _, v := range t.volumes {
		u := t.usage[v.ID]
		r.Set("vol."+v.ID+".used", float64(u.used), ttl)
		r.Set("vol."+v.ID+".pct", u.pct(), ttl)
	}
	for id, u := range perDisk {
		r.Set("disk."+id+".used", float64(u), ttl)
	}
}

// plausible rejects the values unconnected board inputs float at. Super-I/O
// chips report 0, 127.5 or 255 for pins the board maker left open.
func plausible(c float64) bool { return c > 0 && c < 125 }
