package collect

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"sentinel/internal/model"
)

func read(p string) string { b, _ := os.ReadFile(p); return strings.TrimSpace(string(b)) }

func readNum(p string) (float64, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return 0, err
	}
	return strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
}

func platform(ctx context.Context, r *Registry) []task {
	l := &linux{r: r, busy: newBusy(), net: newRates(), disk: newRates(), power: newRates(), gpuPower: newRates(), gpuHave: map[string]map[string]bool{}, fansSeen: map[string]bool{}, smartFile: smartPath, gpuFile: gpuPath, health: newDiskHealth()}
	l.inventory()
	return []task{
		{"cpu", 0, l.cpu}, {"memory", 0, l.memory}, {"network", 0, l.network}, {"diskio", 0, l.diskio},
		{"power", 0, l.rapl}, {"sensors", 5 * time.Second, l.hwmon}, {"graphics", gpuEvery, l.intelGPUs}, {"storage", time.Minute, l.storageScan},
		{"nvidia", 30 * time.Second, l.nvidia},
	}
}

type linux struct {
	health       *diskHealth
	gpuPower     *rates
	gpuHave      map[string]map[string]bool
	smartFile    string
	gpuFile      string
	r            *Registry
	cores        []model.Core
	threadCore   map[int]int // logical CPU -> index in cores
	coreID       map[int]int // kernel core id on package 0 -> index in cores
	busy         *busy
	net, disk    *rates
	power        *rates
	fansSeen     map[string]bool
	store        storage
	tempUnlisted bool
}

func (l *linux) inventory() {
	rel := map[string]string{}
	for _, line := range strings.Split(read("/etc/os-release"), "\n") {
		if k, v, ok := strings.Cut(line, "="); ok {
			rel[k] = strings.Trim(v, `"`)
		}
	}
	name := rel["PRETTY_NAME"]
	if name == "" {
		name = "Linux"
	}
	modelName, throttle := "Unknown processor", "unknown"
	for _, line := range strings.Split(read("/proc/cpuinfo"), "\n") {
		if k, v, ok := strings.Cut(line, ":"); ok && strings.TrimSpace(k) == "model name" {
			modelName = strings.TrimSpace(v)
			break
		}
	}
	l.topology()
	sockets := map[string]bool{}
	for _, p := range glob("/sys/devices/system/cpu/cpu[0-9]*/topology/physical_package_id") {
		sockets[read(p)] = true
	}
	var boost *float64
	if v, err := readNum("/sys/devices/system/cpu/cpu0/cpufreq/cpuinfo_max_freq"); err == nil {
		v /= 1e6
		boost = &v
	}
	var base *float64
	if v, err := readNum("/sys/devices/system/cpu/cpu0/cpufreq/base_frequency"); err == nil {
		v /= 1e6
		base = &v
	}
	mem := meminfo()
	var boot *int64
	for _, line := range strings.Split(read("/proc/stat"), "\n") {
		if s, ok := strings.CutPrefix(line, "btime "); ok {
			if v, err := strconv.ParseInt(s, 10, 64); err == nil {
				v *= 1000
				boot = &v
			}
		}
	}
	dmi := smbios{}
	if b, err := firmwareTable("/sys/firmware/dmi/tables/DMI"); err == nil {
		dmi = parseSMBIOS(b)
		l.r.Capability(model.Capability{Name: "Memory modules", State: "ok", Detail: "Read from the firmware table"})
	} else if errors.Is(err, os.ErrPermission) {
		l.r.Capability(model.Capability{Name: "Memory modules", State: "no-permission", Detail: "Only root may read the firmware table. Installing the current agent package lets this service have a copy"})
	}
	board := strings.TrimSpace(read("/sys/class/dmi/id/board_vendor") + " " + read("/sys/class/dmi/id/board_name"))
	if board == "" {
		board = read("/proc/device-tree/model")
	}
	if board == "" {
		board = "Unknown"
	}
	if dmi.memType == "" {
		dmi.memType = "Type unknown"
	}
	l.r.Update(func(i *model.Inventory) {
		i.Name, i.OS, i.OSVersion, i.Board, i.BootedAt = hostname(), "linux", name, board, boot
		i.AgentVersion = model.Version
		i.CPU = model.CPU{Model: modelName, Short: shortCPU(modelName), Sockets: max(1, len(sockets)), Threads: runtime.NumCPU(), BaseGHz: base, BoostGHz: boost, Throttling: throttle, Cores: l.cores}
		i.Memory = model.Memory{TotalBytes: int64(mem["MemTotal"]), SwapBytes: int64(mem["SwapTotal"]), Type: dmi.memType, Modules: dmi.modules}
		i.MACs = macs()
		if bat := battery(); bat != "" {
			i.Battery = &model.Battery{State: bat}
		}
	})
	defineBasics(l.r, "os", "Swap used")
	for _, c := range l.cores {
		l.r.Define(model.Sensor{Key: fmt.Sprintf("core.%d.util", c.ID), Label: coreLabel(c) + " load", Component: "processor", Quantity: "percent", Source: "os"})
	}
	l.r.Define(model.Sensor{Key: "cpu.clock", Label: "CPU clock", Component: "processor", Quantity: "frequency", Source: "cpufreq"})
}

func glob(p string) []string { m, _ := filepath.Glob(p); return m }

func cpuList(s string) map[int]bool {
	out := map[int]bool{}
	for _, part := range strings.Split(s, ",") {
		a, b, ranged := strings.Cut(strings.TrimSpace(part), "-")
		lo, err := strconv.Atoi(a)
		if err != nil {
			continue
		}
		hi := lo
		if ranged {
			if hi, err = strconv.Atoi(b); err != nil || hi-lo > 4096 {
				continue
			}
		}
		for i := lo; i <= hi; i++ {
			out[i] = true
		}
	}
	return out
}

func (l *linux) topology() {
	l.threadCore, l.coreID = map[int]int{}, map[int]int{}
	perf, eff := cpuList(read("/sys/devices/cpu_core/cpus")), cpuList(read("/sys/devices/cpu_atom/cpus"))
	type key struct{ pkg, core int }
	seen := map[key]int{}
	for n := 0; n < runtime.NumCPU()*2+64; n++ {
		dir := fmt.Sprintf("/sys/devices/system/cpu/cpu%d/topology/", n)
		core, err := readNum(dir + "core_id")
		if err != nil {
			continue
		}
		pkg, _ := readNum(dir + "physical_package_id")
		k := key{int(pkg), int(core)}
		i, ok := seen[k]
		if !ok {
			i = len(l.cores)
			seen[k] = i
			kind := "standard"
			if len(eff) > 0 {
				if eff[n] {
					kind = "efficiency"
				} else if perf[n] {
					kind = "performance"
				}
			}
			l.cores = append(l.cores, model.Core{ID: i, Kind: kind})
			if k.pkg == 0 {
				l.coreID[k.core] = i
			}
		}
		l.threadCore[n] = i
	}
}

func (l *linux) cpu(_ context.Context, ttl time.Duration) error {
	idle, total := make([]uint64, len(l.cores)), make([]uint64, len(l.cores))
	for _, line := range strings.Split(read("/proc/stat"), "\n") {
		f := strings.Fields(line)
		if len(f) < 9 || !strings.HasPrefix(f[0], "cpu") {
			continue
		}
		var i, t uint64
		for n, s := range f[1:9] { // guest time is already inside user time
			v, _ := strconv.ParseUint(s, 10, 64)
			t += v
			if n == 3 || n == 4 {
				i += v
			}
		}
		if f[0] == "cpu" {
			if v, ok := l.busy.next("all", i, t); ok {
				l.r.Set("cpu.util", v, ttl)
			}
		} else if n, err := strconv.Atoi(f[0][3:]); err == nil {
			if c, ok := l.threadCore[n]; ok {
				idle[c] += i
				total[c] += t
			}
		}
	}
	for c := range l.cores {
		k := fmt.Sprintf("core.%d.util", c)
		if v, ok := l.busy.next(k, idle[c], total[c]); ok {
			l.r.Set(k, v, ttl)
		}
	}
	sum, n := 0.0, 0
	for _, p := range glob("/sys/devices/system/cpu/cpu[0-9]*/cpufreq/scaling_cur_freq") {
		if v, err := readNum(p); err == nil && v > 0 {
			sum += v * 1000
			n++
		}
	}
	if n > 0 {
		l.r.Set("cpu.clock", sum/float64(n), ttl)
	}
	return nil
}

func meminfo() map[string]uint64 {
	out := map[string]uint64{}
	for _, line := range strings.Split(read("/proc/meminfo"), "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 {
			v, _ := strconv.ParseUint(f[1], 10, 64)
			out[strings.TrimSuffix(f[0], ":")] = v * 1024
		}
	}
	return out
}

func (l *linux) memory(_ context.Context, ttl time.Duration) error {
	m := meminfo()
	if m["MemTotal"] == 0 {
		return errors.New("/proc/meminfo has no MemTotal")
	}
	used := float64(m["MemTotal"] - min(m["MemTotal"], m["MemAvailable"]))
	l.r.Set("mem.used", used, ttl)
	l.r.Set("mem.pct", 100*used/float64(m["MemTotal"]), ttl)
	l.r.Set("mem.cached", float64(m["Cached"]+m["SReclaimable"]+m["Buffers"]), ttl)
	l.r.Set("mem.swap", float64(m["SwapTotal"]-min(m["SwapTotal"], m["SwapFree"])), ttl)
	return nil
}

// nics are interfaces backed by hardware. Bridges and container links carry
// the same bytes again and would be counted twice.
func nics() (out []string) {
	for _, p := range glob("/sys/class/net/*/device") {
		out = append(out, filepath.Base(filepath.Dir(p)))
	}
	return
}

func macs() (out []string) {
	for _, n := range nics() {
		if a := read("/sys/class/net/" + n + "/address"); a != "" {
			out = append(out, a)
		}
	}
	return
}

func (l *linux) network(_ context.Context, ttl time.Duration) error {
	now := time.Now()
	var down, up float64
	ok := false
	for _, n := range nics() {
		rx, e1 := readNum("/sys/class/net/" + n + "/statistics/rx_bytes")
		tx, e2 := readNum("/sys/class/net/" + n + "/statistics/tx_bytes")
		if e1 != nil || e2 != nil {
			continue
		}
		d, a := l.net.next(n+".rx", uint64(rx), now)
		u, b := l.net.next(n+".tx", uint64(tx), now)
		if a && b {
			down, up, ok = down+d, up+u, true
		}
	}
	if ok {
		l.r.Set("net.down", down, ttl)
		l.r.Set("net.up", up, ttl)
	}
	return nil
}

func battery() string {
	for _, p := range glob("/sys/class/power_supply/*") {
		if read(p+"/type") == "Battery" && read(p+"/scope") != "Device" {
			switch read(p + "/status") {
			case "Charging":
				return "charging"
			case "Discharging":
				return "discharging"
			case "Full":
				return "full"
			}
			return "external"
		}
	}
	return ""
}

func (l *linux) rapl(_ context.Context, ttl time.Duration) error {
	s := model.Sensor{Key: "cpu.power", Label: "CPU package power", Component: "processor", Quantity: "power", Source: "RAPL"}
	total, ok, denied, found := 0.0, false, false, false
	for _, p := range glob("/sys/class/powercap/intel-rapl:?") {
		if !strings.HasPrefix(read(p+"/name"), "package") {
			continue
		}
		found = true
		v, err := readNum(p + "/energy_uj")
		if errors.Is(err, os.ErrPermission) {
			denied = true
			continue
		}
		if err != nil {
			continue
		}
		if w, good := l.power.next(p, uint64(v), time.Now()); good {
			total, ok = total+w/1e6, true
		}
	}
	switch {
	case denied:
		s.Availability, s.Detail = "no-permission", "Linux lets only root read the energy counter"
	case !found:
		s.Availability, s.Detail = "unsupported", "This processor has no energy counter Linux can read"
	}
	l.r.Define(s)
	if ok {
		l.r.Set("cpu.power", total, ttl)
	}
	return nil
}

func (l *linux) hwmon(_ context.Context, ttl time.Duration) error {
	diskTemps := map[string]float64{}
	haveCPU, haveBoard := false, false
	for _, h := range glob("/sys/class/hwmon/hwmon*") {
		name := read(h + "/name")
		switch name {
		case "coretemp", "k10temp", "zenpower", "cpu_thermal":
			l.cpuTemps(h, name, ttl, &haveCPU)
		case "nvme", "drivetemp":
			if v, err := readNum(h + "/temp1_input"); err == nil && plausible(v/1000) {
				if dev := blockOf(h); dev != "" {
					diskTemps[dev] = v / 1000
				}
			}
		default:
			chip := strings.HasPrefix(name, "nct") || strings.HasPrefix(name, "it8") || strings.HasPrefix(name, "w83") || strings.HasPrefix(name, "f718") || strings.HasPrefix(name, "asus")
			if !chip {
				continue
			}
			for _, f := range glob(h + "/temp*_input") {
				label := read(strings.TrimSuffix(f, "_input") + "_label")
				if haveBoard || (label != "SYSTIN" && label != "Motherboard") {
					continue // other inputs are often not wired to anything
				}
				if v, err := readNum(f); err == nil && plausible(v/1000) {
					haveBoard = true
					l.r.Define(model.Sensor{Key: "board.temp", Label: "Motherboard", Component: "board", Quantity: "temperature", Source: name, LimitClass: "board"})
					l.r.Set("board.temp", v/1000, ttl)
				}
			}
			l.fans(h, name, ttl)
		}
	}
	if haveCPU {
		l.r.Capability(model.Capability{Name: "CPU temperature", State: "ok", Detail: "Kernel hwmon"})
	} else {
		l.r.Define(missing("cpu.temp", "CPU package", "processor", "temperature", "missing-dependency", "No kernel temperature driver is loaded for this processor"))
	}
	l.diskTemps(diskTemps, ttl)
	return nil
}

func (l *linux) cpuTemps(h, src string, ttl time.Duration, have *bool) {
	for _, f := range glob(h + "/temp*_input") {
		v, err := readNum(f)
		if err != nil || !plausible(v/1000) {
			continue
		}
		label := read(strings.TrimSuffix(f, "_input") + "_label")
		switch {
		case strings.HasPrefix(label, "Package id") && label != "Package id 0":
			// one package speaks for cpu.temp; extra sockets are not modelled yet
		case strings.HasPrefix(label, "Package id"), label == "Tdie", label == "Tctl", src == "cpu_thermal":
			if label == "Tctl" && *have {
				continue
			}
			*have = true
			l.r.Define(model.Sensor{Key: "cpu.temp", Label: "CPU package", Component: "processor", Quantity: "temperature", Source: src, LimitClass: "cpu"})
			l.r.Set("cpu.temp", v/1000, ttl)
		case strings.HasPrefix(label, "Core ") && read(h+"/temp1_label") == "Package id 0":
			id, err := strconv.Atoi(label[5:])
			if err != nil {
				continue
			}
			if i, ok := l.coreID[id]; ok {
				k := fmt.Sprintf("core.%d.temp", i)
				l.r.Define(model.Sensor{Key: k, Label: coreLabel(l.cores[i]) + " temperature", Component: "processor", Quantity: "temperature", Source: src, LimitClass: "cpu"})
				l.r.Set(k, v/1000, ttl)
			}
		}
	}
}

// fans lists a header once it has been seen turning. After that a zero is a
// real, reported zero: the fan has stopped.
func (l *linux) fans(h, src string, ttl time.Duration) {
	for _, f := range glob(h + "/fan*_input") {
		v, err := readNum(f)
		if err != nil {
			continue
		}
		n := strings.TrimSuffix(filepath.Base(f), "_input")
		if v > 0 {
			l.fansSeen[n] = true
		}
		if !l.fansSeen[n] {
			continue
		}
		label := read(h + "/" + n + "_label")
		if label == "" {
			label = "Fan header " + strings.TrimPrefix(n, "fan")
		}
		key := "fan." + n
		l.r.Define(model.Sensor{Key: key, Label: label, Component: "cooling", Quantity: "rpm", Source: src})
		l.r.Set(key, v, ttl)
	}
}

// blockOf finds the disk an nvme or drivetemp hwmon entry belongs to.
func blockOf(h string) string {
	for _, p := range []string{h + "/device/block/*", h + "/device/nvme*n*", h + "/device/../nvme*n*"} {
		for _, m := range glob(p) {
			return filepath.Base(m)
		}
	}
	return ""
}

func (l *linux) diskTemps(byDev map[string]float64, ttl time.Duration) {
	inv, _ := l.r.Inventory()
	for _, d := range inv.Disks {
		if v, ok := byDev[d.Device]; ok {
			src, state, detail := l.tempInfo(d)
			defineDisk(l.r, d, "os", src, state, detail)
			l.r.Set("disk."+d.ID+".temp", v, ttl)
		}
	}
}

func (l *linux) tempInfo(d model.Disk) (string, string, string) {
	for _, h := range glob("/sys/class/hwmon/hwmon*") {
		if n := read(h + "/name"); (n == "nvme" || n == "drivetemp") && blockOf(h) == d.Device {
			return n, "ok", ""
		}
	}
	return l.health.tempInfo(d, "smartctl")
}

// udev returns the properties udev recorded for a block device.
func udev(dev string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(read("/run/udev/data/b"+read("/sys/class/block/"+dev+"/dev")), "\n") {
		if s, ok := strings.CutPrefix(line, "E:"); ok {
			k, v, _ := strings.Cut(s, "=")
			out[k] = v
		}
	}
	return out
}

func physicalDisks() (out []model.Disk) {
	for _, p := range glob("/sys/block/*") {
		dev := filepath.Base(p)
		if strings.HasPrefix(dev, "sr") || strings.HasPrefix(dev, "zram") || strings.HasPrefix(dev, "loop") {
			continue
		}
		if _, err := os.Stat(p + "/device"); err != nil {
			continue
		}
		sectors, _ := readNum(p + "/size")
		if sectors == 0 {
			continue
		}
		u := udev(dev)
		first := func(xs ...string) string {
			for _, x := range xs {
				if x = strings.TrimSpace(x); x != "" {
					return x
				}
			}
			return ""
		}
		d := model.Disk{Device: dev, CapacityBytes: int64(sectors) * 512, Smart: "unavailable", Attributes: []model.SmartAttribute{}}
		d.Model = first(strings.ReplaceAll(u["ID_MODEL"], "_", " "), read(p+"/device/model"), "Unknown disk")
		d.Serial = first(u["ID_SERIAL_SHORT"], read(p+"/device/serial"))
		d.Firmware = first(u["ID_REVISION"], read(p+"/device/firmware_rev"), read(p+"/device/rev"))
		if v := read(p + "/device/vendor"); v != "ATA" && !strings.HasPrefix(v, "0x") {
			d.Vendor = v
		}
		switch {
		case strings.HasPrefix(dev, "nvme"):
			d.Kind, d.Interface = "nvme", "NVMe"
		case read(p+"/queue/rotational") == "1":
			d.Kind, d.Interface = "hdd", "SATA"
		default:
			d.Kind, d.Interface = "ssd", "SATA"
		}
		if u["ID_BUS"] == "usb" {
			d.Interface = "USB"
		}
		id := d.Serial
		if id == "" {
			id = dev
		}
		d.ID, d.Label = stableID("", id), d.Model
		out = append(out, d)
	}
	return
}

var octal = regexp.MustCompile(`\\[0-7]{3}`)

type mount struct{ path, fs, source string }

func parseMountinfo(s string) (out []mount) {
	un := func(s string) string {
		return octal.ReplaceAllStringFunc(s, func(m string) string { n, _ := strconv.ParseUint(m[1:], 8, 8); return string([]byte{byte(n)}) })
	}
	for _, line := range strings.Split(s, "\n") {
		left, right, ok := strings.Cut(line, " - ")
		a, b := strings.Fields(left), strings.Fields(right)
		if ok && len(a) >= 5 && len(b) >= 2 {
			out = append(out, mount{un(a[4]), b[0], un(b[1])})
		}
	}
	return
}

// parents resolves a block device to the physical disks under it, through
// partitions, LVM, LUKS and software RAID.
func parents(dev string, depth int) (out []string) {
	if depth > 8 {
		return nil
	}
	p := "/sys/class/block/" + dev
	if s := glob(p + "/slaves/*"); len(s) > 0 {
		for _, x := range s {
			out = append(out, parents(filepath.Base(x), depth+1)...)
		}
		return
	}
	real, err := filepath.EvalSymlinks(p)
	if err != nil {
		return nil
	}
	if _, err := os.Stat(p + "/partition"); err == nil {
		return []string{filepath.Base(filepath.Dir(real))}
	}
	return []string{dev}
}

var realFS = map[string]bool{"ext2": true, "ext3": true, "ext4": true, "xfs": true, "btrfs": true, "vfat": true, "exfat": true, "ntfs": true, "ntfs3": true, "fuseblk": true, "f2fs": true, "jfs": true, "reiserfs": true, "zfs": true}

func statfs(path string) (usage, bool) {
	var s unix.Statfs_t
	if unix.Statfs(path, &s) != nil || s.Blocks == 0 {
		return usage{}, false
	}
	b := uint64(s.Frsize)
	return usage{total: s.Blocks * b, used: (s.Blocks - s.Bfree) * b, avail: s.Bavail * b}, true
}

// mergerBranches parses mergerfs' own list, "/mnt/a=RW:/mnt/b=NC,50G".
func mergerBranches(s string) (out []string) {
	for _, b := range strings.Split(s, ":") {
		p, _, _ := strings.Cut(b, "=")
		if p != "" {
			out = append(out, p)
		}
	}
	return
}

func scanStorage() *topology {
	t := &topology{disks: physicalDisks(), usage: map[string]usage{}}
	byDev := map[string]string{}
	for _, d := range t.disks {
		byDev[d.Device] = d.ID
	}
	mounts := parseMountinfo(read("/proc/self/mountinfo"))
	sort.SliceStable(mounts, func(i, j int) bool { return len(mounts[i].path) < len(mounts[j].path) })
	seen := map[string]bool{}
	mountVol := map[string]int{}
	for _, m := range mounts {
		if !realFS[m.fs] || strings.HasPrefix(m.path, "/snap/") {
			continue
		}
		// The same filesystem mounted twice is still one filesystem.
		key := m.source
		var st syscall.Stat_t
		if strings.HasPrefix(m.source, "/dev/") && syscall.Stat(m.source, &st) == nil {
			key = fmt.Sprint(st.Rdev)
		}
		if seen[key] {
			continue
		}
		u, ok := statfs(m.path)
		if !ok {
			continue
		}
		seen[key] = true
		v := model.Volume{ID: stableID("", strings.TrimPrefix(m.source, "/dev/")), Label: volLabel(m.path), Mount: m.path, FS: m.fs, Kind: "filesystem", TotalBytes: int64(u.total), DiskIDs: []string{}}
		if real, err := filepath.EvalSymlinks(m.source); err == nil {
			uuid := udev(filepath.Base(real))["ID_FS_UUID"]
			if uuid != "" {
				v.ID = stableID("", uuid) // survives sda becoming sdb
			}
			dup := map[string]bool{}
			for _, d := range parents(filepath.Base(real), 0) {
				if id := byDev[d]; id != "" && !dup[id] {
					dup[id] = true
					v.DiskIDs = append(v.DiskIDs, id)
				}
			}
		}
		if len(v.DiskIDs) > 1 {
			v.Technology = "raid"
		}
		mountVol[m.path] = len(t.volumes)
		t.volumes = append(t.volumes, v)
		t.usage[v.ID] = u
	}
	for _, m := range mounts {
		if m.fs != "fuse.mergerfs" {
			continue
		}
		u, ok := statfs(m.path)
		if !ok {
			continue
		}
		buf := make([]byte, 64<<10)
		n, err := unix.Getxattr(m.path+"/.mergerfs", "user.mergerfs.branches", buf)
		if err != nil {
			continue // without its member list the pool would be counted twice
		}
		v := model.Volume{ID: stableID("pool-", m.path), Label: volLabel(m.path), Mount: m.path, FS: "mergerfs", Kind: "pool", Technology: "mergerfs", TotalBytes: int64(u.total), DiskIDs: []string{}}
		for _, b := range mergerBranches(string(buf[:n])) {
			for p := b; ; p = filepath.Dir(p) { // a branch may be a folder inside a mount
				if i, ok := mountVol[p]; ok {
					if t.volumes[i].PoolID == "" && p != "/" {
						t.volumes[i].PoolID = v.ID
						v.DiskIDs = append(v.DiskIDs, t.volumes[i].DiskIDs...)
					}
					break
				}
				if p == "/" || p == "." {
					break
				}
			}
		}
		t.volumes = append(t.volumes, v)
		t.usage[v.ID] = u
	}
	return t
}

func volLabel(path string) string {
	if path == "/" {
		return "System"
	}
	return filepath.Base(path)
}

func (l *linux) storageScan(_ context.Context, ttl time.Duration) error {
	t := scanStorage()
	temps := l.smart(t, time.Now())
	l.store.publish(l.r, t, "os", l.tempInfo, ttl)
	publishTemps(l.r, t, temps, "smartctl", l.tempInfo)
	return nil
}

func (l *linux) diskio(_ context.Context, ttl time.Duration) error {
	inv, _ := l.r.Inventory()
	now := time.Now()
	for _, d := range inv.Disks {
		f := strings.Fields(read("/sys/block/" + d.Device + "/stat"))
		if len(f) < 7 {
			continue
		}
		for _, x := range []struct {
			i int
			k string
		}{{2, "read"}, {6, "write"}} {
			n, _ := strconv.ParseUint(f[x.i], 10, 64)
			if v, ok := l.disk.next(d.ID+x.k, n*512, now); ok {
				l.r.Set("disk."+d.ID+"."+x.k, v, ttl)
			}
		}
	}
	return nil
}

var nvidiaFields = []string{"index", "name", "driver_version", "memory.total", "utilization.gpu", "temperature.gpu", "memory.used", "clocks.gr", "clocks.mem", "power.draw"}

// Older drivers refuse the whole query if it names a field they do not know.
var nvidiaExtra = []string{"utilization.encoder", "utilization.decoder"}

// nvidia keeps one nvidia-smi running and reads its stream, instead of
// starting a process every few seconds. It returns when the stream ends and
// the scheduler starts it again.
func (l *linux) nvidia(ctx context.Context, _ time.Duration) error {
	if len(glob("/proc/driver/nvidia/gpus/*")) == 0 {
		return nil
	}
	bin, err := exec.LookPath("nvidia-smi")
	if err != nil {
		l.r.Capability(model.Capability{Name: "NVIDIA graphics", State: "missing-dependency", Detail: "nvidia-smi is not installed"})
		return nil
	}
	fields := append(append([]string{}, nvidiaFields...), nvidiaExtra...)
	probe, cancel := context.WithTimeout(ctx, 10*time.Second)
	err = exec.CommandContext(probe, bin, "--query-gpu="+strings.Join(fields, ","), "--format=csv,noheader").Run()
	cancel()
	if err != nil {
		fields = nvidiaFields
	}
	cmd := exec.CommandContext(ctx, bin, "--query-gpu="+strings.Join(fields, ","), "--format=csv,noheader,nounits", "-l", "3")
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	defer cmd.Wait()
	sc := bufio.NewScanner(out)
	known := map[string]bool{}
	for sc.Scan() {
		g, vals, ok := parseNvidia(sc.Text())
		if !ok {
			continue
		}
		if !known[g.ID] {
			known[g.ID] = true
			have := map[string]bool{}
			for k := range vals {
				have[k] = true
			}
			defineGPU(l.r, g, "nvidia-smi", have, "The NVIDIA driver does not report this for the "+g.Short, nil)
			l.r.Update(func(i *model.Inventory) {
				for n := range i.GPUs {
					if i.GPUs[n].ID == g.ID {
						i.GPUs[n] = g
						return
					}
				}
				i.GPUs = append(append([]model.GPU{}, i.GPUs...), g)
			})
			l.r.Capability(model.Capability{Name: "NVIDIA graphics", State: "ok", Detail: "nvidia-smi, driver " + g.Driver})
		}
		for k, v := range vals {
			l.r.Set(g.ID+"."+k, v, 12*time.Second)
		}
	}
	if ctx.Err() != nil {
		return nil
	}
	return errors.New("nvidia-smi stopped")
}

func parseNvidia(line string) (model.GPU, map[string]float64, bool) {
	f := strings.Split(line, ",")
	if len(f) != len(nvidiaFields) && len(f) != len(nvidiaFields)+len(nvidiaExtra) {
		return model.GPU{}, nil, false
	}
	for i := range f {
		f[i] = strings.TrimSpace(f[i])
	}
	idx, err := strconv.Atoi(f[0])
	if err != nil {
		return model.GPU{}, nil, false
	}
	g := model.GPU{ID: fmt.Sprintf("gpu.%d", idx), Index: idx, Model: f[1], Short: shortGPU(f[1]), Kind: "discrete", Driver: f[2]}
	if v, err := strconv.ParseFloat(f[3], 64); err == nil {
		b := int64(v) << 20
		g.VRAMBytes = &b
	}
	vals := map[string]float64{}
	for i, m := range []struct {
		key string
		mul float64
	}{{"util", 1}, {"temp", 1}, {"vram", 1 << 20}, {"clock", 1e6}, {"memclock", 1e6}, {"power", 1}, {"enc", 1}, {"dec", 1}} {
		if 4+i >= len(f) {
			break
		}
		if v, err := strconv.ParseFloat(f[4+i], 64); err == nil {
			vals[m.key] = v * m.mul
		}
	}
	return g, vals, true
}

// firmwareTable reads the table that lists the memory modules. Only root may
// open it, so systemd hands the service a private copy when it starts (see
// LoadCredential in install.sh). Started another way, it tries the table itself.
func firmwareTable(path string) ([]byte, error) {
	if dir := os.Getenv("CREDENTIALS_DIRECTORY"); dir != "" {
		if b, err := os.ReadFile(filepath.Join(dir, "dmi")); err == nil {
			return b, nil
		}
	}
	return os.ReadFile(path)
}
