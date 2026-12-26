package collect

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"sentinel/internal/model"
)

//go:embed modules
var modules embed.FS

const (
	sensorPipe = `\\.\pipe\SentinelSensors`
	// SYSTEM owns the pipe. Besides it, administrators and LocalService, under
	// which the agent runs, may use it; the agent may only read.
	pipeAccess = "O:SYG:SYD:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GR;;;LS)"

	noDriver = "Needs the PawnIO driver from pawnio.eu, which is not installed"
	noHelper = "Needs the Sentinel sensor helper, which is not running. It is installed with the agent if the PawnIO driver (pawnio.eu) is there"
)

type pawnio struct{ h windows.Handle }

func openModule(name string) (*pawnio, error) {
	bin, err := modules.ReadFile("modules/" + name + ".bin")
	if err != nil {
		return nil, fmt.Errorf("This build lacks the %s module", name)
	}
	p, _ := windows.UTF16PtrFromString(`\\?\GLOBALROOT\Device\PawnIO`)
	h, err := windows.CreateFile(p, windows.GENERIC_READ|windows.GENERIC_WRITE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	switch {
	case errors.Is(err, windows.ERROR_ACCESS_DENIED):
		return nil, errors.New("The PawnIO driver lets only administrators read sensors")
	case err != nil:
		return nil, errors.New(noDriver)
	}
	const load = 41394<<16 | 0x821<<2
	var n uint32
	if err := windows.DeviceIoControl(h, load, &bin[0], uint32(len(bin)), nil, 0, &n, nil); err != nil {
		windows.CloseHandle(h)
		return nil, fmt.Errorf("The PawnIO driver refused the %s module: %w", name, err)
	}
	return &pawnio{h}, nil
}

func (p *pawnio) call(fn string, in []uint64, out int) ([]uint64, error) {
	const execute, nameLength = 41394<<16 | 0x841<<2, 32
	b := make([]byte, nameLength, nameLength+8*len(in))
	copy(b[:nameLength-1], fn)
	for _, v := range in {
		for i := 0; i < 64; i += 8 {
			b = append(b, byte(v>>i))
		}
	}
	res := make([]uint64, max(out, 1))
	var n uint32
	err := windows.DeviceIoControl(p.h, execute, &b[0], uint32(len(b)), (*byte)(unsafe.Pointer(&res[0])), uint32(8*out), &n, nil)
	return res[:min(int(n/8), out)], err
}

var pAffinity = kernel32.NewProc("SetThreadAffinityMask")

// onThread runs f on one logical processor of group 0. The caller's goroutine
// must be locked to its thread.
func onThread(n int, f func()) error {
	old, _, err := pAffinity.Call(uintptr(windows.CurrentThread()), 1<<n)
	if old == 0 {
		return err
	}
	defer pAffinity.Call(uintptr(windows.CurrentThread()), old)
	f()
	return nil
}

// isaLock is the lock that monitoring and fan programs share, so that only one
// of them talks to the board's sensor chip at a time.
func isaLock() (windows.Handle, error) {
	name, _ := windows.UTF16PtrFromString(`Global\Access_ISABUS.HTP.Method`)
	sd, err := windows.SecurityDescriptorFromString("D:(A;;0x1f0001;;;WD)") // what the other programs use
	if err != nil {
		return 0, err
	}
	sa := windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: sd}
	h, err := windows.CreateMutexEx(&sa, name, 0, windows.SYNCHRONIZE|windows.MUTANT_QUERY_STATE)
	if h != 0 {
		return h, nil // also when it exists already
	}
	return 0, err
}

type sensorHelper struct {
	cpu     *intelCPU
	chip    *boardChip
	lock    windows.Handle
	note    sensorReport // what cannot be read, and why
	last    sensorReport
	at      time.Time
	started bool
}

func (s *sensorHelper) locked(f func() error) error {
	ev, err := windows.WaitForSingleObject(s.lock, 500)
	if ev != windows.WAIT_OBJECT_0 && ev != windows.WAIT_ABANDONED {
		if err == nil {
			err = errors.New("The board's sensor chip is in use by another program")
		}
		return err
	}
	defer windows.ReleaseMutex(s.lock)
	return f()
}

func (s *sensorHelper) start() {
	s.started = true
	msr, err := openModule("IntelMSR")
	if err != nil {
		if err.Error() == noDriver {
			s.note.Problem, s.started = noDriver, false // it may be installed later
			return
		}
		s.note.CPUNote = err.Error()
		if vendor := regStr(`HARDWARE\DESCRIPTION\System\CentralProcessor\0`, "VendorIdentifier"); vendor != "GenuineIntel" {
			s.note.CPUNote = "This version reads the temperature of Intel processors only"
		}
	} else {
		s.cpu = &intelCPU{m: msr, on: onThread, core: map[int]int{}}
		w := &win{}
		w.topology()
		for t := len(w.threadCore) - 1; t >= 0; t-- {
			if c := w.threadCore[t]; c >= 0 {
				s.cpu.core[c] = t
			}
		}
	}
	lpc, err := openModule("LpcIO")
	if err == nil {
		s.lock, err = isaLock()
	}
	if err == nil {
		board := ""
		if b := firmware(); len(b) > 8 {
			board = parseSMBIOS(b[8:]).board
		}
		err = s.locked(func() (err error) {
			s.chip, err = findChip(lpc, board, func() { time.Sleep(time.Millisecond) })
			return
		})
	}
	if err != nil {
		s.note.ChipNote = err.Error()
	}
}

func (s *sensorHelper) read() sensorReport {
	if now := time.Now(); now.Sub(s.at) >= 900*time.Millisecond {
		if !s.started {
			s.note = sensorReport{}
			s.start()
		}
		s.at, s.last = now, s.note
		if s.cpu != nil {
			s.cpu.read(&s.last, now)
		}
		if s.chip != nil {
			if err := s.locked(func() error { return s.chip.read(&s.last) }); err != nil {
				s.last.Board, s.last.Fans, s.last.ChipNote = nil, nil, err.Error()
			}
		}
	}
	return s.last
}

// ServeSensors is the helper. It needs SYSTEM rights for the driver, has no
// network code of its own, and accepts no input: whoever may open its pipe gets
// one set of readings. It touches the hardware only when asked.
func ServeSensors(ctx context.Context) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	sd, err := windows.SecurityDescriptorFromString(pipeAccess)
	if err != nil {
		return err
	}
	sa := windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: sd}
	name, _ := windows.UTF16PtrFromString(sensorPipe)
	pipe, err := windows.CreateNamedPipe(name, windows.PIPE_ACCESS_OUTBOUND|windows.FILE_FLAG_FIRST_PIPE_INSTANCE, windows.PIPE_TYPE_BYTE|windows.PIPE_REJECT_REMOTE_CLIENTS, 1, 16<<10, 0, 0, &sa)
	if err != nil {
		return fmt.Errorf("sensor pipe: %w", err)
	}
	defer windows.CloseHandle(pipe)
	s := &sensorHelper{}
	for ctx.Err() == nil {
		if err := windows.ConnectNamedPipe(pipe, nil); err != nil && !errors.Is(err, windows.ERROR_PIPE_CONNECTED) && !errors.Is(err, windows.ERROR_NO_DATA) {
			return fmt.Errorf("sensor pipe: %w", err)
		}
		if b, err := json.Marshal(s.read()); err == nil {
			var n uint32
			if windows.WriteFile(pipe, b, &n, nil) == nil {
				windows.FlushFileBuffers(pipe) // until the agent has read it
			}
		}
		windows.DisconnectNamedPipe(pipe)
	}
	return nil
}

// SensorsOnce prints what the helper can read here, without a service.
func SensorsOnce(w io.Writer) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	s := &sensorHelper{}
	s.read()
	time.Sleep(2 * time.Second) // power needs two samples
	e := json.NewEncoder(w)
	e.SetIndent("", "  ")
	return e.Encode(s.read())
}

var errNoHelper = errors.New(noHelper)

// askHelper gets one set of readings. A pipe that does not belong to SYSTEM or
// the administrators was made by someone else, and is not believed.
func askHelper() (r sensorReport, err error) {
	name, _ := windows.UTF16PtrFromString(sensorPipe)
	h, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, windows.SECURITY_SQOS_PRESENT|windows.SECURITY_IDENTIFICATION, 0)
	if errors.Is(err, windows.ERROR_FILE_NOT_FOUND) {
		return r, errNoHelper
	}
	if err != nil {
		return r, err
	}
	f := os.NewFile(uintptr(h), sensorPipe)
	defer f.Close()
	sd, err := windows.GetSecurityInfo(h, windows.SE_KERNEL_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return r, err
	}
	owner, _, err := sd.Owner()
	if err != nil {
		return r, err
	}
	if !owner.IsWellKnown(windows.WinLocalSystemSid) && !owner.IsWellKnown(windows.WinBuiltinAdministratorsSid) {
		return r, errors.New("the sensor pipe belongs to another program")
	}
	b, err := io.ReadAll(io.LimitReader(f, 64<<10))
	if err != nil && !errors.Is(err, windows.ERROR_PIPE_NOT_CONNECTED) {
		return r, err
	}
	return r, json.Unmarshal(b, &r)
}

// sensors takes over what the helper reads.
type sensors struct {
	r     *Registry
	cores []model.Core
	seen  map[int]bool // fans that have turned
}

func (s *sensors) none(key, label, component, quantity, why string) {
	s.r.Define(missing(key, label, component, quantity, "missing-dependency", why))
}

func (s *sensors) read(_ context.Context, ttl time.Duration) error {
	a, err := askHelper()
	if err != nil {
		if errors.Is(err, errNoHelper) {
			s.publish(sensorReport{Problem: noHelper}, ttl)
			return nil
		}
		return err // readings run out by themselves
	}
	s.publish(a, ttl)
	return nil
}

func (s *sensors) publish(a sensorReport, ttl time.Duration) {
	why := func(note string) string {
		switch {
		case a.Problem != "":
			return a.Problem
		case note != "":
			return note
		}
		return "The hardware did not report this"
	}
	set := func(key, label, component, quantity, source, class, note string, v *float64) {
		if v == nil {
			// Between two good readings one may fail; that is a gap, not a missing sensor.
			if a.Problem != "" || note != "" {
				s.none(key, label, component, quantity, why(note))
			}
			return
		}
		s.r.Define(model.Sensor{Key: key, Label: label, Component: component, Quantity: quantity, Source: source, LimitClass: class})
		s.r.Set(key, *v, ttl)
	}
	const cpu = "Intel registers (PawnIO)"
	set("cpu.temp", "CPU package", "processor", "temperature", cpu, "cpu", a.CPUNote, a.CPU)
	set("cpu.power", "CPU package power", "processor", "power", cpu, "", a.CPUNote, a.Power)
	for _, c := range s.cores {
		if v, ok := a.Cores[c.ID]; ok {
			set(fmt.Sprintf("core.%d.temp", c.ID), coreLabel(c)+" temperature", "processor", "temperature", cpu, "cpu", "", &v)
		}
	}
	chip := a.Chip + " (PawnIO)"
	set("board.temp", "Motherboard", "board", "temperature", chip, "board", a.ChipNote, a.Board)
	for n := 1; n <= 16; n++ {
		v, ok := a.Fans[n]
		if v > 0 {
			s.seen[n] = true
		}
		if ok && s.seen[n] { // once seen turning, 0 means it stopped
			set(fmt.Sprintf("fan.fan%d", n), fanLabel(a.Chip, n), "cooling", "rpm", chip, "", "", &v)
		}
	}
	c := model.Capability{Name: "CPU temperature and power, board and fan sensors", State: "ok", Detail: "PawnIO"}
	var notes []string
	for _, n := range []string{a.Problem, a.CPUNote, a.ChipNote} {
		if n != "" {
			notes = append(notes, n)
		}
	}
	if len(notes) > 0 {
		c.State, c.Detail = "missing-dependency", strings.Join(notes, ". ")
	}
	s.r.Capability(c)
}
