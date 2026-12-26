package collect

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Readings that need a hardware driver on Windows. This part holds the logic
// and is free of Windows calls, so it can be tested on any system.

// sensorReport is how the helper, which may use the driver, hands its results
// to the agent, which may not.
type sensorReport struct {
	Problem  string          `json:"problem,omitempty"` // the driver as a whole cannot be used
	CPU      *float64        `json:"cpu,omitempty"`     // °C
	Cores    map[int]float64 `json:"cores,omitempty"`   // °C, by physical core
	Power    *float64        `json:"power,omitempty"`   // W
	CPUNote  string          `json:"cpuNote,omitempty"`
	Chip     string          `json:"chip,omitempty"`
	Board    *float64        `json:"board,omitempty"` // °C
	Fans     map[int]float64 `json:"fans,omitempty"`  // rpm, by header, from 1
	ChipNote string          `json:"chipNote,omitempty"`
}

// module is one signed PawnIO module loaded into the driver.
type module interface {
	call(fn string, in []uint64, out int) ([]uint64, error)
}

func one(m module, fn string, in ...uint64) (uint64, error) {
	v, err := m.call(fn, in, 1)
	if err == nil && len(v) != 1 {
		err = errors.New("the driver gave no answer")
	}
	if err != nil {
		return 0, err
	}
	return v[0], nil
}

// Intel model-specific registers. They are only ever read.
const (
	msrThermStatus    = 0x19c
	msrTempTarget     = 0x1a2
	msrPackageTherm   = 0x1b1
	msrEnergyUnit     = 0x606
	msrPackageEnergy  = 0x611
	thermReadingValid = 1 << 31
)

type intelCPU struct {
	m    module
	on   func(thread int, f func()) error // runs f on one logical processor
	core map[int]int                      // physical core to one of its logical processors

	energy uint32
	at     time.Time
}

func (c *intelCPU) msr(reg uint64) (uint64, error) { return one(c.m, "ioctl_read_msr", reg) }

// degrees turns a thermal status into °C. The processor reports how far it is
// below its own limit, which it also tells.
func degrees(target, status uint64) (float64, bool) {
	limit := float64(target >> 16 & 0xff)
	t := limit - float64(status>>16&0x7f)
	return t, limit >= 60 && limit <= 125 && plausible(t)
}

func (c *intelCPU) read(r *sensorReport, now time.Time) {
	r.Cores = map[int]float64{}
	for id, thread := range c.core {
		c.on(thread, func() {
			target, err1 := c.msr(msrTempTarget)
			status, err2 := c.msr(msrThermStatus)
			if err1 == nil && err2 == nil && status&thermReadingValid != 0 {
				if t, ok := degrees(target, status); ok {
					r.Cores[id] = t
				}
			}
		})
	}
	c.on(c.core[0], func() {
		target, err1 := c.msr(msrTempTarget)
		status, err2 := c.msr(msrPackageTherm)
		if err1 != nil || err2 != nil {
			r.CPUNote = "The processor did not answer"
		} else if t, ok := degrees(target, status); ok {
			r.CPU = &t
		}
		unit, err1 := c.msr(msrEnergyUnit)
		energy, err2 := c.msr(msrPackageEnergy)
		if err1 != nil || err2 != nil {
			return
		}
		if w, ok := watts(unit, c.energy, uint32(energy), now.Sub(c.at)); ok && !c.at.IsZero() {
			r.Power = &w
		}
		c.energy, c.at = uint32(energy), now
	})
}

// watts is the average power between two readings of the energy counter, which
// is 32 bits wide and starts over every few minutes to hours.
func watts(unit uint64, before, after uint32, dt time.Duration) (float64, bool) {
	if dt <= 0 || dt > time.Minute {
		return 0, false
	}
	joules := float64(after-before) / float64(uint64(1)<<(unit>>8&0x1f))
	w := joules / dt.Seconds()
	return w, w > 0 && w < 1000
}

// boardChip reads a Nuvoton NCT6687D, the sensor chip on many MSI boards.
//
// Reading it means telling it which register is wanted, so a few writes are
// needed. out allows exactly those and nothing else: no setting, fan speed or
// other register of the chip can be changed from here.
type boardChip struct {
	m    module
	port uint64 // configuration port
	base uint64 // where the sensor registers are reached
	nap  func()
}

const (
	configEnter = 0x87
	configExit  = 0xaa
	pageOffset  = 4 // which block of 256 registers; also shows whether the chip is in use
	indexOffset = 5
	dataOffset  = 6
	pageFree    = 0xff
	monitorPart = 0x0b
	nct6687d    = 0xd592
)

var errForbidden = errors.New("refused: the sensor helper only reads")

func (c *boardChip) out(port, v uint64) error {
	config := port == c.port && (v == configEnter || v == configExit)
	choose := c.base != 0 && (port == c.base+pageOffset || port == c.base+indexOffset) && v <= 0xff
	if !config && !choose {
		return errForbidden
	}
	_, err := c.m.call("ioctl_pio_outb", []uint64{port, v}, 0)
	return err
}

// findChip looks at the two places such a chip can be.
func findChip(m module, board string, nap func()) (*boardChip, error) {
	other := uint64(0)
	for slot, port := range []uint64{0x2e, 0x4e} {
		c := &boardChip{m: m, port: port, nap: nap}
		if _, err := m.call("ioctl_select_slot", []uint64{uint64(slot)}, 0); err != nil {
			return nil, err
		}
		if err := errors.Join(c.out(port, configEnter), c.out(port, configEnter)); err != nil {
			return nil, err
		}
		id, base, err := c.identify()
		if e := c.out(port, configExit); err == nil {
			err = e
		}
		if err != nil {
			return nil, err
		}
		if id != nct6687d {
			if id != 0 && id != 0xffff {
				other = id
			}
			continue
		}
		for _, x := range []string{"B840", "B850", "X870", "Z890"} {
			if strings.Contains(strings.ToUpper(board), x) {
				return nil, errors.New("This board uses a newer variant of its sensor chip, which this version cannot read yet")
			}
		}
		if base < 0x100 || base > 0xfff8 {
			return nil, errors.New("The board's sensor chip is switched off")
		}
		c.base = base
		return c, nil
	}
	if other != 0 {
		return nil, fmt.Errorf("This version cannot read the board's sensor chip yet (type %04x)", other)
	}
	return nil, errors.New("No known sensor chip was found on the board")
}

func (c *boardChip) identify() (id, base uint64, err error) {
	hi, e1 := one(c.m, "ioctl_superio_inb", 0x20)
	lo, e2 := one(c.m, "ioctl_superio_inb", 0x21)
	if err = errors.Join(e1, e2); err != nil {
		return
	}
	if id = hi<<8 | lo; id != nct6687d {
		return
	}
	// The module only allows ports it has found itself. This also looks at
	// every part of the chip, so our part is chosen after it.
	if _, err = c.m.call("ioctl_find_bars", nil, 0); err != nil {
		return
	}
	if _, err = c.m.call("ioctl_superio_outb", []uint64{0x07, monitorPart}, 0); err != nil {
		return
	}
	base, err = one(c.m, "ioctl_superio_inw", 0x60)
	return id, base &^ 7, err
}

// byteAt reads one register. If another program is in the middle of a reading,
// it waits a little and then gives up rather than disturb it.
func (c *boardChip) byteAt(reg uint64) (uint64, error) {
	for i := 0; ; i++ {
		v, err := one(c.m, "ioctl_pio_inb", c.base+pageOffset)
		if err != nil {
			return 0, err
		}
		if v&0xff == pageFree {
			break
		}
		if i == 50 {
			return 0, errors.New("The board's sensor chip is in use by another program")
		}
		c.nap()
	}
	err := errors.Join(c.out(c.base+pageOffset, reg>>8), c.out(c.base+indexOffset, reg&0xff))
	v, e := one(c.m, "ioctl_pio_inb", c.base+dataOffset)
	return v & 0xff, errors.Join(err, e, c.out(c.base+pageOffset, pageFree))
}

func (c *boardChip) read(r *sensorReport) error {
	r.Chip = "nct6687d"
	const system, fans = 0x102, 0x140
	hi, err := c.byteAt(system)
	if err != nil {
		return err
	}
	lo, err := c.byteAt(system + 1)
	if err != nil {
		return err
	}
	if t := float64(int8(hi)) + float64(lo>>7)/2; plausible(t) {
		r.Board = &t
	}
	r.Fans = map[int]float64{}
	for i := uint64(0); i < 16; i++ {
		hi, err := c.byteAt(fans + 2*i)
		if err != nil {
			return err
		}
		lo, err := c.byteAt(fans + 2*i + 1)
		if err != nil {
			return err
		}
		if rpm := float64(hi<<8 | lo); rpm < 20000 { // more is no fan, but an unused input
			r.Fans[int(i)+1] = rpm
		}
	}
	return nil
}

// fanLabel names the headers that are the same on every board with this chip.
func fanLabel(n int) string {
	switch n {
	case 1:
		return "CPU fan"
	case 2:
		return "Pump fan"
	}
	return fmt.Sprintf("Fan header %d", n)
}
