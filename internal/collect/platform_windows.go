package collect

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math/bits"
	"net"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"sentinel/internal/model"
)

var (
	kernel32         = windows.NewLazySystemDLL("kernel32.dll")
	iphlpapi         = windows.NewLazySystemDLL("iphlpapi.dll")
	psapi            = windows.NewLazySystemDLL("psapi.dll")
	pMemStatus       = kernel32.NewProc("GlobalMemoryStatusEx")
	pFirmware        = kernel32.NewProc("GetSystemFirmwareTable")
	pProcessorInfo   = kernel32.NewProc("GetLogicalProcessorInformationEx")
	pPowerStatus     = kernel32.NewProc("GetSystemPowerStatus")
	pDevicePower     = kernel32.NewProc("GetDevicePowerState")
	pFreeMibTable    = iphlpapi.NewProc("FreeMibTable")
	pPerformanceInfo = psapi.NewProc("GetPerformanceInfo")
	pdh              = windows.NewLazySystemDLL("pdh.dll")
	powrprof         = windows.NewLazySystemDLL("powrprof.dll")
	pPowerScheme     = powrprof.NewProc("PowerGetActiveScheme")
	pPowerAC         = powrprof.NewProc("PowerReadACValueIndex")
	pPowerDC         = powrprof.NewProc("PowerReadDCValueIndex")
	pPdhOpen         = pdh.NewProc("PdhOpenQueryW")
	pPdhAdd          = pdh.NewProc("PdhAddEnglishCounterW")
	pPdhCollect      = pdh.NewProc("PdhCollectQueryData")
	pPdhValue        = pdh.NewProc("PdhGetFormattedCounterValue")
	pPdhClose        = pdh.NewProc("PdhCloseQuery")
)

type win struct {
	r          *Registry
	cores      []model.Core
	threadCore []int
	busy       *busy
	net, disk  *rates
	store      storage
	health     *diskHealth
	awake      map[string]smartDisk // what each disk said while awake
	pageSize   uint64
	gpuPCI     map[string]string
	quiet      quietDisks
	volumes    map[string]scannedVolume // by letter
}

func platform(_ context.Context, r *Registry) []task {
	w := &win{r: r, busy: newBusy(), net: newRates(), disk: newRates(), health: newDiskHealth(), awake: map[string]smartDisk{}, pageSize: uint64(windows.Getpagesize()), quiet: quietDisks{}, volumes: map[string]scannedVolume{}}
	w.inventory()
	t := []task{
		{"cpu", 0, w.cpu}, {"cpuclock", 0, (&clock{r: r}).read}, {"sensors", 0, (&sensors{r: r, cores: w.cores, seen: map[int]bool{}}).read}, {"memory", 0, w.memory}, {"network", 0, w.network}, {"diskio", 0, w.diskio},
		{"battery", 10 * time.Second, w.battery}, {"storage", time.Minute, w.storageScan}, {"disktemp", 5 * time.Second, w.diskTemps},
	}
	if n := newNVML(); n != nil {
		t = append(t, task{"nvidia", 0, func(_ context.Context, ttl time.Duration) error { return n.read(r, ttl) }})
		for id, pci := range w.gpuPCI {
			if strings.HasPrefix(pci, "VEN_10DE") {
				delete(w.gpuPCI, id) // NVML knows more
			}
		}
	}
	if len(w.gpuPCI) > 0 {
		t = append(t, task{"graphics", 0, (&graphics{r: r, pci: w.gpuPCI}).read})
	}
	return t
}

func regStr(path, name string) string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	s, _, _ := k.GetStringValue(name)
	return strings.TrimSpace(s)
}

func osVersion() string {
	const p = `SOFTWARE\Microsoft\Windows NT\CurrentVersion`
	name := regStr(p, "ProductName")
	v := windows.RtlGetVersion()
	if v.BuildNumber >= 22000 { // the registry still says 10 on Windows 11
		name = strings.Replace(name, "Windows 10", "Windows 11", 1)
	}
	return strings.TrimSpace(fmt.Sprintf("%s %s", name, regStr(p, "DisplayVersion")))
}

func (w *win) inventory() {
	const cpuKey = `HARDWARE\DESCRIPTION\System\CentralProcessor\0`
	name := regStr(cpuKey, "ProcessorNameString")
	if name == "" {
		name = "Unknown processor"
	}
	var base *float64
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, cpuKey, registry.QUERY_VALUE); err == nil {
		if v, _, err := k.GetIntegerValue("~MHz"); err == nil && v > 0 {
			g := float64(v) / 1000
			base = &g
		}
		k.Close()
	}
	sockets := w.topology()
	var dmi smbios
	if b := firmware(); len(b) > 8 {
		dmi = parseSMBIOS(b[8:])
	}
	if dmi.board == "" {
		dmi.board = strings.TrimSpace(regStr(`HARDWARE\DESCRIPTION\System\BIOS`, "BaseBoardManufacturer") + " " + regStr(`HARDWARE\DESCRIPTION\System\BIOS`, "BaseBoardProduct"))
	}
	if dmi.board == "" {
		dmi.board = "Unknown"
	}
	if dmi.memType == "" {
		dmi.memType = "Type unknown"
	}
	boot := time.Now().Add(-windows.DurationSinceBoot()).UnixMilli()
	mem, _ := memStatus()
	_, pageTotal, _ := w.pageFile()
	w.r.Update(func(i *model.Inventory) {
		i.Name, i.OS, i.OSVersion, i.Board, i.BootedAt, i.AgentVersion = hostname(), "windows", osVersion(), dmi.board, &boot, model.Version
		i.CPU = model.CPU{Model: name, Short: shortCPU(name), Sockets: max(1, sockets), Threads: runtime.NumCPU(), BaseGHz: base, Throttling: "unknown", Cores: w.cores}
		i.Memory = model.Memory{TotalBytes: int64(mem.totalPhys), SwapBytes: int64(pageTotal), Type: dmi.memType, Modules: dmi.modules}
		i.MACs = physicalMACs()
		i.GPUs, w.gpuPCI = adapters()
	})
	defineBasics(w.r, "os", "Page file used")
	for _, c := range w.cores {
		w.r.Define(model.Sensor{Key: fmt.Sprintf("core.%d.util", c.ID), Label: coreLabel(c) + " load", Component: "processor", Quantity: "percent", Source: "os"})
	}
	w.r.Define(model.Sensor{Key: "cpu.clock", Label: "CPU clock", Component: "processor", Quantity: "frequency", Source: "Windows performance counter"})
	inv, _ := w.r.Inventory()
	for _, g := range inv.GPUs {
		defineGPU(w.r, g, "none", nil, "Windows has given no readings for this adapter", nil)
	}
}

func firmware() []byte {
	const rsmb = 0x52534d42
	n, _, _ := pFirmware.Call(rsmb, 0, 0, 0)
	if n == 0 || n > 1<<20 {
		return nil
	}
	b := make([]byte, n)
	got, _, _ := pFirmware.Call(rsmb, 0, uintptr(unsafe.Pointer(&b[0])), n)
	if got == 0 || got > n {
		return nil
	}
	return b[:got]
}

// topology lists physical cores. Windows numbers the threads of processor
// group 0 in the same order as the per-processor counters read in cpu().
func (w *win) topology() (sockets int) {
	const relationAll = 0xffff
	var n uint32
	pProcessorInfo.Call(relationAll, 0, uintptr(unsafe.Pointer(&n)))
	w.threadCore = make([]int, 64)
	for i := range w.threadCore {
		w.threadCore[i] = -1
	}
	if n == 0 {
		return 1
	}
	b := make([]byte, n)
	if ok, _, _ := pProcessorInfo.Call(relationAll, uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&n))); ok == 0 {
		return 1
	}
	cores, sockets := parseProcessors(b[:n])
	classes := map[byte]bool{}
	for _, c := range cores {
		classes[c.class] = true
	}
	top := byte(0)
	for c := range classes {
		top = max(top, c)
	}
	for i, c := range cores {
		kind := "standard"
		if len(classes) > 1 {
			kind = "efficiency"
			if c.class == top {
				kind = "performance"
			}
		}
		w.cores = append(w.cores, model.Core{ID: i, Kind: kind})
		if c.group == 0 {
			for m := c.mask; m != 0; m &= m - 1 {
				w.threadCore[bits.TrailingZeros64(m)] = i
			}
		}
	}
	return sockets
}

type perCPU struct {
	Idle, Kernel, User, DPC, Interrupt int64
	Count                              uint32
	_                                  uint32
}

func (w *win) cpu(_ context.Context, ttl time.Duration) error {
	const processorPerformance = 8
	buf := make([]perCPU, 64)
	var got uint32
	if err := windows.NtQuerySystemInformation(processorPerformance, unsafe.Pointer(&buf[0]), uint32(len(buf))*uint32(unsafe.Sizeof(buf[0])), &got); err != nil {
		return err
	}
	n := int(got) / int(unsafe.Sizeof(buf[0]))
	idle, total := make([]uint64, len(w.cores)), make([]uint64, len(w.cores))
	var ai, at uint64
	for i, p := range buf[:n] {
		t := uint64(p.Kernel + p.User) // kernel time includes idle time
		ai += uint64(p.Idle)
		at += t
		if c := w.threadCore[i]; c >= 0 {
			idle[c] += uint64(p.Idle)
			total[c] += t
		}
	}
	if v, ok := w.busy.next("all", ai, at); ok {
		w.r.Set("cpu.util", v, ttl)
	}
	for c := range w.cores {
		k := fmt.Sprintf("core.%d.util", c)
		if v, ok := w.busy.next(k, idle[c], total[c]); ok {
			w.r.Set(k, v, ttl)
		}
	}
	return nil
}

// clock reads the speed the cores really ran at since the last call. Windows
// measures it with the processor's own cycle counters, averaged over all
// threads; it is the speed Task Manager shows. It needs no driver.
type clock struct {
	r              *Registry
	query, counter uintptr
}

func (c *clock) read(_ context.Context, ttl time.Duration) error {
	if c.query == 0 {
		var q, h uintptr
		if e, _, _ := pPdhOpen.Call(0, 0, uintptr(unsafe.Pointer(&q))); e != 0 {
			return fmt.Errorf("performance counters: %#x", e)
		}
		path, _ := windows.UTF16PtrFromString(`\Processor Information(_Total)\Actual Frequency`)
		if e, _, _ := pPdhAdd.Call(q, uintptr(unsafe.Pointer(path)), 0, uintptr(unsafe.Pointer(&h))); e != 0 {
			pPdhClose.Call(q)
			return fmt.Errorf("the CPU clock counter: %#x", e)
		}
		c.query, c.counter = q, h
		pPdhCollect.Call(q) // the speed is known from the second sample on
		return nil
	}
	if e, _, _ := pPdhCollect.Call(c.query); e != 0 {
		return fmt.Errorf("the CPU clock counter: %#x", e)
	}
	const formatDouble = 0x200
	var v struct {
		status uint32
		_      uint32
		mhz    float64
	}
	e, _, _ := pPdhValue.Call(c.counter, formatDouble, 0, uintptr(unsafe.Pointer(&v)))
	if e >= 0x800007d6 && e <= 0x800007d8 {
		return nil // these two samples do not make a speed; the next ones do
	}
	if e != 0 || v.status > 1 {
		return fmt.Errorf("the CPU clock counter: %#x, status %#x", e, v.status)
	}
	if v.mhz > 0 {
		c.r.Set("cpu.clock", v.mhz*1e6, ttl)
	}
	return nil
}

type memoryStatus struct {
	length, load                                                                          uint32
	totalPhys, availPhys, totalPage, availPage, totalVirtual, availVirtual, availExtended uint64
}

func memStatus() (memoryStatus, error) {
	m := memoryStatus{}
	m.length = uint32(unsafe.Sizeof(m))
	if ok, _, err := pMemStatus.Call(uintptr(unsafe.Pointer(&m))); ok == 0 {
		return m, err
	}
	return m, nil
}

type performanceInfo struct {
	cb                                                                                   uint32
	commitTotal, commitLimit, commitPeak, physTotal, physAvail, systemCache, kernelTotal uintptr
	kernelPaged, kernelNonpaged, pageSize                                                uintptr
	handles, processes, threads                                                          uint32
}

// pageFile returns bytes in use and allocated, over all page files.
func (w *win) pageFile() (used, total uint64, err error) {
	const pageFileInformation = 18
	b := make([]uint64, 2048)
	var got uint32
	if err := windows.NtQuerySystemInformation(pageFileInformation, unsafe.Pointer(&b[0]), uint32(len(b)*8), &got); err != nil {
		return 0, 0, err
	}
	raw := unsafe.Slice((*byte)(unsafe.Pointer(&b[0])), int(min(got, uint32(len(b)*8))))
	for len(raw) >= 16 {
		next := binary.LittleEndian.Uint32(raw)
		total += uint64(binary.LittleEndian.Uint32(raw[4:])) * w.pageSize
		used += uint64(binary.LittleEndian.Uint32(raw[8:])) * w.pageSize
		if next == 0 || int(next) >= len(raw) {
			break
		}
		raw = raw[next:]
	}
	return used, total, nil
}

func (w *win) memory(_ context.Context, ttl time.Duration) error {
	m, err := memStatus()
	if err != nil {
		return err
	}
	used := float64(m.totalPhys - m.availPhys)
	w.r.Set("mem.used", used, ttl)
	w.r.Set("mem.pct", 100*used/float64(m.totalPhys), ttl)
	p := performanceInfo{}
	p.cb = uint32(unsafe.Sizeof(p))
	if ok, _, _ := pPerformanceInfo.Call(uintptr(unsafe.Pointer(&p)), uintptr(p.cb)); ok != 0 {
		w.r.Set("mem.cached", float64(uint64(p.systemCache)*uint64(p.pageSize)), ttl)
	}
	if u, _, err := w.pageFile(); err == nil {
		w.r.Set("mem.swap", float64(u), ttl)
	}
	return nil
}

func interfaces(f func(*windows.MibIfRow2)) error {
	var t *windows.MibIfTable2
	if err := windows.GetIfTable2Ex(windows.MibIfEntryNormal, &t); err != nil {
		return err
	}
	defer pFreeMibTable.Call(uintptr(unsafe.Pointer(t)))
	for i := range unsafe.Slice(&t.Table[0], t.NumEntries) {
		f(&unsafe.Slice(&t.Table[0], t.NumEntries)[i])
	}
	return nil
}

// hardware interfaces only: filters and virtual switches repeat their traffic.
func hardware(r *windows.MibIfRow2) bool {
	const hardwareInterface, filterInterface = 1, 2
	return r.InterfaceAndOperStatusFlags&hardwareInterface != 0 && r.InterfaceAndOperStatusFlags&filterInterface == 0
}

func physicalMACs() (out []string) {
	interfaces(func(r *windows.MibIfRow2) {
		if hardware(r) && r.PhysicalAddressLength == 6 {
			out = append(out, net.HardwareAddr(r.PhysicalAddress[:6]).String())
		}
	})
	return
}

func (w *win) network(_ context.Context, ttl time.Duration) error {
	now := time.Now()
	var down, up float64
	ok := false
	err := interfaces(func(r *windows.MibIfRow2) {
		if !hardware(r) {
			return
		}
		k := fmt.Sprint(r.InterfaceLuid)
		d, a := w.net.next(k+".rx", r.InOctets, now)
		u, b := w.net.next(k+".tx", r.OutOctets, now)
		if a && b {
			down, up, ok = down+d, up+u, true
		}
	})
	if ok {
		w.r.Set("net.down", down, ttl)
		w.r.Set("net.up", up, ttl)
	}
	return err
}

func (w *win) battery(_ context.Context, ttl time.Duration) error {
	var s struct {
		ac, flag, percent, saver byte
		life, full               uint32
	}
	if ok, _, err := pPowerStatus.Call(uintptr(unsafe.Pointer(&s))); ok == 0 {
		return err
	}
	if s.flag&128 != 0 || s.flag == 255 { // no battery, or unknown
		return nil
	}
	state := "discharging"
	switch {
	case s.flag&8 != 0:
		state = "charging"
	case s.ac == 1 && s.percent == 100:
		state = "full"
	case s.ac == 1:
		state = "external"
	}
	inv, _ := w.r.Inventory()
	if inv.Battery == nil || inv.Battery.State != state {
		w.r.Update(func(i *model.Inventory) { i.Battery = &model.Battery{State: state} })
	}
	w.r.Define(model.Sensor{Key: "bat.pct", Label: "Battery charge", Component: "power", Quantity: "percent", Source: "os"})
	if s.percent <= 100 {
		w.r.Set("bat.pct", float64(s.percent), ttl)
	}
	return nil
}

const (
	ioctlQueryProperty = 0x2d1400
	ioctlGeometryEx    = 0x700a0
	ioctlPerformance   = 0x70020
	ioctlVolumeExtents = 0x560000
	propDevice         = 0
	propSeekPenalty    = 7
	propTemperature    = 52
)

// openDevice asks for no access rights, which is enough for these queries and
// works without administrator rights. It never opens a disk for writing.
func openDevice(path string) (windows.Handle, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	return windows.CreateFile(p, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
}

func ioctl(h windows.Handle, code uint32, in []byte, size int) ([]byte, error) {
	out := make([]byte, size)
	var n uint32
	var p *byte
	if len(in) > 0 {
		p = &in[0]
	}
	if err := windows.DeviceIoControl(h, code, p, uint32(len(in)), &out[0], uint32(size), &n, nil); err != nil {
		return nil, err
	}
	return out[:n], nil
}

func property(h windows.Handle, id uint32, size int) ([]byte, error) {
	q := make([]byte, 12)
	binary.LittleEndian.PutUint32(q, id)
	return ioctl(h, ioctlQueryProperty, q, size)
}

// disksMaySleep tells whether Windows is set to turn hard disks off at all.
func disksMaySleep() bool {
	group := windows.GUID{Data1: 0x0012ee47, Data2: 0x9041, Data3: 0x4b5d, Data4: [8]byte{0x9b, 0x77, 0x53, 0x5f, 0xba, 0x8b, 0x14, 0x42}}
	setting := windows.GUID{Data1: 0x6738e2c4, Data2: 0xe8a5, Data3: 0x4a42, Data4: [8]byte{0xb1, 0x6a, 0xe0, 0x40, 0xe7, 0x69, 0x75, 0x6e}}
	var scheme *windows.GUID
	if e, _, _ := pPowerScheme.Call(0, uintptr(unsafe.Pointer(&scheme))); e != 0 {
		return true
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(scheme)))
	for _, p := range []*windows.LazyProc{pPowerAC, pPowerDC} {
		var seconds uint32
		if e, _, _ := p.Call(0, uintptr(unsafe.Pointer(scheme)), uintptr(unsafe.Pointer(&group)), uintptr(unsafe.Pointer(&setting)), uintptr(unsafe.Pointer(&seconds))); e != 0 || seconds > 0 {
			return true
		}
	}
	return false
}

// diskCounters are the bytes and requests a disk has handled. Windows counts
// them itself, so asking does not reach the disk.
func diskCounters(h windows.Handle) string {
	b, err := ioctl(h, ioctlPerformance, nil, 88)
	if err != nil || len(b) < 48 {
		return ""
	}
	return string(b[:16]) + string(b[40:48])
}

// physicalDisks lists the disks, and those among them that were left alone.
func (w *win) physicalDisks() (out []model.Disk, idle map[string]bool) {
	idle = map[string]bool{}
	maySleep := disksMaySleep()
	for n := 0; n < 64; n++ {
		dev := fmt.Sprintf("PhysicalDrive%d", n)
		h, err := openDevice(`\\.\` + dev)
		if err != nil {
			delete(w.quiet, dev)
			continue
		}
		if d, ok := w.quiet.idle(dev, diskCounters(h)); ok && maySleep {
			out, idle[d.ID] = append(out, d), true
		} else if d, ok := diskInfo(h, n); ok {
			out = append(out, d)
		}
		windows.CloseHandle(h)
	}
	return
}

type scannedVolume struct {
	v     model.Volume
	usage usage
}

func diskInfo(h windows.Handle, n int) (model.Disk, bool) {
	d := model.Disk{Device: fmt.Sprintf("PhysicalDrive%d", n), Smart: "unavailable", Attributes: []model.SmartAttribute{}}
	b, err := property(h, propDevice, 4096)
	if err != nil {
		return d, false
	}
	var bus uint32
	d.Vendor, d.Model, d.Firmware, d.Serial, bus = parseDeviceDescriptor(b)
	if d.Model == "" {
		d.Model = "Unknown disk"
	}
	if g, err := ioctl(h, ioctlGeometryEx, nil, 256); err == nil && len(g) >= 32 {
		d.CapacityBytes = int64(binary.LittleEndian.Uint64(g[24:]))
	}
	if d.CapacityBytes <= 0 { // an empty card reader
		return d, false
	}
	names := map[uint32]string{3: "ATA", 7: "USB", 8: "RAID", 10: "SAS", 11: "SATA", 14: "Virtual", 15: "Virtual", 16: "Storage Spaces", 17: "NVMe"}
	d.Interface = names[bus]
	if d.Interface == "" {
		d.Interface = "Other"
	}
	d.Kind = "ssd"
	if bus == 17 {
		d.Kind = "nvme"
	} else if s, err := property(h, propSeekPenalty, 12); err == nil && len(s) >= 9 && s[8] != 0 {
		d.Kind = "hdd"
	}
	id := d.Serial
	if id == "" {
		id = d.Device
	}
	d.ID, d.Label = stableID("", id), d.Model
	return d, true
}

func (w *win) storageScan(_ context.Context, ttl time.Duration) error {
	disks, idle := w.physicalDisks()
	t := &topology{disks: disks, usage: map[string]usage{}}
	byNum := map[string]string{}
	for _, d := range t.disks {
		byNum[d.Device] = d.ID
	}
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return err
	}
	for i := 0; i < 26; i++ {
		letter := string(rune('A' + i))
		root, _ := windows.UTF16PtrFromString(letter + `:\`)
		if old, ok := w.volumes[letter]; ok && mask&(1<<i) != 0 && allIn(idle, old.v.DiskIDs) {
			t.volumes, t.usage[old.v.ID] = append(t.volumes, old.v), old.usage
			continue
		}
		delete(w.volumes, letter)
		if mask&(1<<i) == 0 || windows.GetDriveType(root) != windows.DRIVE_FIXED {
			continue
		}
		var avail, total, free uint64
		if windows.GetDiskFreeSpaceEx(root, &avail, &total, &free) != nil || total == 0 {
			continue // for example a locked BitLocker drive
		}
		name, fs := make([]uint16, 261), make([]uint16, 261)
		windows.GetVolumeInformation(root, &name[0], 261, nil, nil, nil, &fs[0], 261)
		label := windows.UTF16ToString(name)
		if label == "" {
			label = "Local disk"
		}
		v := model.Volume{ID: strings.ToLower(letter), Label: fmt.Sprintf("%s (%s:)", label, letter), Mount: letter + `:\`, FS: windows.UTF16ToString(fs), Kind: "filesystem", TotalBytes: int64(total), DiskIDs: []string{}}
		if h, err := openDevice(`\\.\` + letter + ":"); err == nil {
			if b, err := ioctl(h, ioctlVolumeExtents, nil, 8+24*32); err == nil {
				for _, n := range parseExtents(b) {
					if id := byNum[fmt.Sprintf("PhysicalDrive%d", n)]; id != "" {
						v.DiskIDs = append(v.DiskIDs, id)
					}
				}
			}
			windows.CloseHandle(h)
		}
		t.volumes = append(t.volumes, v)
		t.usage[v.ID] = usage{total: total, used: total - free, avail: avail}
		w.volumes[letter] = scannedVolume{v, t.usage[v.ID]}
	}
	cur, now := map[string]smartDisk{}, time.Now()
	for _, d := range t.disks {
		s := smartDisk{Asleep: true}
		if !idle[d.ID] {
			s = diskSmart(d)
			if h, err := openDevice(`\\.\` + d.Device); err == nil {
				w.quiet.scanned(d, diskCounters(h)) // last, so that this scan does not count as use
				windows.CloseHandle(h)
			}
		}
		cur[d.ID] = keepAwake(w.awake, d.ID, s, now)
	}
	temps := w.health.merge(w.r, t, cur, "Windows storage driver", "", now)
	info := func(d model.Disk) (string, string, string) {
		if d.Kind != "hdd" {
			if _, ok := diskTemp(d.Device); ok {
				return "Windows storage", "ok", ""
			}
		}
		if idle[d.ID] {
			return "SMART", "ok", "The disk is idle, so it is left alone and can go to sleep"
		}
		return w.health.tempInfo(d, "SMART")
	}
	w.store.publish(w.r, t, "os", info, ttl)
	publishTemps(w.r, t, temps, "SMART", info)
	return nil
}

func diskTemp(device string) (float64, bool) {
	h, err := openDevice(`\\.\` + device)
	if err != nil {
		return 0, false
	}
	defer windows.CloseHandle(h)
	b, err := property(h, propTemperature, 24+16*8)
	if err != nil {
		return 0, false
	}
	return parseTemperature(b)
}

func (w *win) diskTemps(_ context.Context, ttl time.Duration) error {
	inv, _ := w.r.Inventory()
	for _, d := range inv.Disks {
		if d.Kind != "hdd" {
			if v, ok := diskTemp(d.Device); ok {
				w.r.Set("disk."+d.ID+".temp", v, ttl)
			}
		}
	}
	return nil
}

func (w *win) diskio(_ context.Context, ttl time.Duration) error {
	inv, _ := w.r.Inventory()
	var errs error
	for _, d := range inv.Disks {
		h, err := openDevice(`\\.\` + d.Device)
		if err != nil {
			errs = errors.Join(errs, err)
			continue
		}
		b, err := ioctl(h, ioctlPerformance, nil, 88)
		windows.CloseHandle(h)
		if err != nil || len(b) < 16 {
			errs = errors.Join(errs, err)
			continue
		}
		now := time.Now()
		for i, k := range []string{"read", "write"} {
			if v, ok := w.disk.next(d.ID+k, binary.LittleEndian.Uint64(b[8*i:]), now); ok {
				w.r.Set("disk."+d.ID+"."+k, v, ttl)
			}
		}
	}
	return errs
}

// adapters lists the graphics adapters Windows has present right now. The
// registry alone would also list cards that were removed long ago.
func adapters() (out []model.GPU, pci map[string]string) {
	pci = map[string]string{}
	class := windows.GUID{Data1: 0x4d36e968, Data2: 0xe325, Data3: 0x11ce, Data4: [8]byte{0xbf, 0xc1, 0x08, 0x00, 0x2b, 0xe1, 0x03, 0x18}}
	set, err := windows.SetupDiGetClassDevsEx(&class, "PCI", 0, windows.DIGCF_PRESENT, 0, "")
	if err != nil {
		return nil, pci
	}
	defer set.Close()
	for i := 0; i < 16; i++ {
		dev, err := set.EnumDeviceInfo(i)
		if err != nil {
			break
		}
		str := func(p windows.SPDRP) string {
			v, _ := set.DeviceRegistryProperty(dev, p)
			switch x := v.(type) {
			case string:
				return x
			case []string:
				if len(x) > 0 {
					return x[0]
				}
			}
			return ""
		}
		g := model.GPU{ID: fmt.Sprintf("gpu.%d", len(out)), Index: len(out), Model: str(windows.SPDRP_DEVICEDESC), Kind: "discrete"}
		if g.Model == "" {
			continue
		}
		g.Short = shortGPU(g.Model)
		id := strings.ToUpper(str(windows.SPDRP_HARDWAREID))
		if strings.Contains(id, "VEN_8086") && !strings.Contains(strings.ToUpper(g.Model), "ARC") {
			g.Kind = "integrated"
		}
		key := `SYSTEM\CurrentControlSet\Control\Class\` + str(windows.SPDRP_DRIVER)
		g.Driver = regStr(key, "DriverVersion")
		if k, err := registry.OpenKey(registry.LOCAL_MACHINE, key, registry.QUERY_VALUE); err == nil {
			if v, _, err := k.GetIntegerValue("HardwareInformation.qwMemorySize"); err == nil && v > 0 && g.Kind == "discrete" {
				n := int64(v)
				g.VRAMBytes = &n
			}
			k.Close()
		}
		out = append(out, g)
		if p := pciID(id); p != "" {
			pci[g.ID] = p
		}
	}
	return
}

// nvml reads NVIDIA adapters through the library their driver installs.
type nvml struct {
	dll  *windows.LazyDLL
	devs []uintptr
	ids  []string
}

// call runs one NVML function. Pointers must be converted to uintptr in the call
// itself: the directive then keeps what they point at in place. Converted any
// earlier, Go may move the variable while the driver writes to its old address.
//
//go:uintptrescapes
func (n *nvml) call(name string, args ...uintptr) bool {
	p := n.dll.NewProc(name)
	if p.Find() != nil {
		return false
	}
	r, _, _ := p.Call(args...)
	return uint32(r) == 0
}

type nvmlMemory2 struct {
	version                     uint32
	total, reserved, free, used uint64
}

type nvmlFanSpeed struct{ version, fan, speed uint32 }

// nvmlVersion is how NVML tells the layouts of a structure apart.
func nvmlVersion(size uintptr, v uint32) uint32 { return uint32(size) | v<<24 }

func newNVML() *nvml {
	n := &nvml{dll: windows.NewLazySystemDLL("nvml.dll")}
	if n.dll.Load() != nil || !n.call("nvmlInit_v2") {
		return nil
	}
	return n
}

func (n *nvml) text(name string, h uintptr) string {
	b := make([]byte, 96)
	ok := false
	if h == 0 {
		ok = n.call(name, uintptr(unsafe.Pointer(&b[0])), 96)
	} else {
		ok = n.call(name, h, uintptr(unsafe.Pointer(&b[0])), 96)
	}
	if !ok {
		return ""
	}
	return windows.ByteSliceToString(b)
}

func (n *nvml) values(h uintptr) map[string]float64 {
	out := map[string]float64{}
	var a, b uint32
	if n.call("nvmlDeviceGetTemperature", h, 0, uintptr(unsafe.Pointer(&a))) {
		out["temp"] = float64(a)
	}
	var util struct{ gpu, mem uint32 }
	if n.call("nvmlDeviceGetUtilizationRates", h, uintptr(unsafe.Pointer(&util))) {
		out["util"] = float64(util.gpu)
	}
	// The first version of this call counts memory the driver reserves for itself
	// as used; nvidia-smi and the second version do not.
	mem2 := nvmlMemory2{version: nvmlVersion(unsafe.Sizeof(nvmlMemory2{}), 2)}
	var mem struct{ total, free, used uint64 }
	if n.call("nvmlDeviceGetMemoryInfo_v2", h, uintptr(unsafe.Pointer(&mem2))) {
		out["vram"] = float64(mem2.used)
	} else if n.call("nvmlDeviceGetMemoryInfo", h, uintptr(unsafe.Pointer(&mem))) {
		out["vram"] = float64(mem.used)
	}
	// Only newer drivers know the speed; older ones give a percentage, which is
	// not a speed and is left out. The first fan stands for the card.
	fan := nvmlFanSpeed{version: nvmlVersion(unsafe.Sizeof(nvmlFanSpeed{}), 1)}
	if n.call("nvmlDeviceGetFanSpeedRPM", h, uintptr(unsafe.Pointer(&fan))) {
		out["fan"] = float64(fan.speed)
	}
	if n.call("nvmlDeviceGetPowerUsage", h, uintptr(unsafe.Pointer(&a))) {
		out["power"] = float64(a) / 1000
	}
	if n.call("nvmlDeviceGetClockInfo", h, 0, uintptr(unsafe.Pointer(&a))) {
		out["clock"] = float64(a) * 1e6
	}
	if n.call("nvmlDeviceGetClockInfo", h, 2, uintptr(unsafe.Pointer(&a))) {
		out["memclock"] = float64(a) * 1e6
	}
	if n.call("nvmlDeviceGetEncoderUtilization", h, uintptr(unsafe.Pointer(&a)), uintptr(unsafe.Pointer(&b))) {
		out["enc"] = float64(a)
	}
	if n.call("nvmlDeviceGetDecoderUtilization", h, uintptr(unsafe.Pointer(&a)), uintptr(unsafe.Pointer(&b))) {
		out["dec"] = float64(a)
	}
	return out
}

func (n *nvml) read(r *Registry, ttl time.Duration) error {
	if n.devs == nil {
		var count uint32
		if !n.call("nvmlDeviceGetCount_v2", uintptr(unsafe.Pointer(&count))) {
			return errors.New("NVML did not list any adapters")
		}
		driver := n.text("nvmlSystemGetDriverVersion", 0)
		inv, _ := r.Inventory()
		taken := map[string]bool{}
		for i := uint32(0); i < min(count, 16); i++ {
			var h uintptr
			if !n.call("nvmlDeviceGetHandleByIndex_v2", uintptr(i), uintptr(unsafe.Pointer(&h))) {
				continue
			}
			name := n.text("nvmlDeviceGetName", h)
			for _, g := range inv.GPUs {
				if taken[g.ID] || !strings.Contains(strings.ToUpper(g.Model), "NVIDIA") || (shortGPU(g.Model) != shortGPU(name) && count > 1) {
					continue
				}
				taken[g.ID] = true
				have := map[string]bool{}
				for k := range n.values(h) {
					have[k] = true
				}
				defineGPU(r, g, "NVML", have, "The NVIDIA driver does not report this for the "+g.Short, nil)
				n.devs, n.ids = append(n.devs, h), append(n.ids, g.ID)
				break
			}
		}
		if n.devs == nil {
			return errors.New("no NVIDIA adapter matched")
		}
		r.Capability(model.Capability{Name: "NVIDIA graphics", State: "ok", Detail: "NVML, driver " + driver})
	}
	for i, h := range n.devs {
		for k, v := range n.values(h) {
			r.Set(n.ids[i]+"."+k, v, ttl)
		}
	}
	return nil
}

const (
	ioctlPredictFailure  = 0x2d1100
	propProtocolSpecific = 50
)

// diskSmart asks the storage driver for a drive's own health report. Like the
// other queries it needs no access rights to the disk, so the agent can keep
// running as LocalService. A disk that has spun down is left alone.
func diskSmart(d model.Disk) smartDisk {
	none := smartDisk{State: "unavailable", Attributes: []model.SmartAttribute{}}
	h, err := openDevice(`\\.\` + d.Device)
	if err != nil {
		none.Detail = "The disk could not be opened"
		return none
	}
	defer windows.CloseHandle(h)
	if d.Kind == "hdd" {
		on := int32(1)
		if ok, _, _ := pDevicePower.Call(uintptr(h), uintptr(unsafe.Pointer(&on))); ok != 0 && on == 0 {
			none.Asleep, none.Detail = true, "Asleep, so it was not disturbed"
			return none
		}
	}
	if d.Kind == "nvme" {
		if b, err := ioctl(h, ioctlQueryProperty, nvmeHealthQuery(), 8+40+512); err == nil {
			if s, ok := parseNVMeHealth(b); ok {
				return judge(s, "")
			}
		}
	} else if b, err := ioctl(h, ioctlPredictFailure, nil, 4+512); err == nil {
		if s, ok := parsePredictFailure(b); ok {
			return judge(s, "")
		}
	}
	none.Detail = "Windows does not pass on SMART data for this disk"
	if d.Interface == "USB" {
		none.Detail = "Windows does not pass on SMART data for this USB disk"
	}
	return none
}
