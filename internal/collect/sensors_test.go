package collect

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

// fakeChip behaves like a board with a sensor chip at 0x4e, behind the module.
type fakeChip struct {
	id, base    uint64
	regs        map[uint64]uint64
	page, index uint64
	slot        uint64
	busy        int // how many more times the chip says it is in use
	found       bool
	writes      []string
}

func (f *fakeChip) call(fn string, in []uint64, out int) ([]uint64, error) {
	here := f.slot == 1
	switch fn {
	case "ioctl_select_slot":
		f.slot, f.found = in[0], false
		return nil, nil
	case "ioctl_superio_inb":
		if !here {
			return []uint64{0xff}, nil
		}
		return []uint64{map[uint64]uint64{0x20: f.id >> 8, 0x21: f.id & 0xff}[in[0]]}, nil
	case "ioctl_find_bars":
		f.found = true
		return nil, nil
	case "ioctl_superio_outb":
		f.writes = append(f.writes, fmt.Sprintf("config %x=%x", in[0], in[1]))
		return nil, nil
	case "ioctl_superio_inw":
		return []uint64{f.base}, nil
	case "ioctl_pio_outb":
		switch in[0] {
		case 0x2e, 0x4e:
		case f.base + 4:
			f.page = in[1]
		case f.base + 5:
			f.index = in[1]
		default:
			f.writes = append(f.writes, fmt.Sprintf("port %x=%x", in[0], in[1]))
		}
		return nil, nil
	case "ioctl_pio_inb":
		if !f.found {
			return nil, errors.New("access denied")
		}
		switch in[0] {
		case f.base + 4:
			if f.busy > 0 {
				f.busy--
				return []uint64{1}, nil
			}
			return []uint64{f.page}, nil
		case f.base + 6:
			return []uint64{f.regs[f.page<<8|f.index]}, nil
		}
	}
	return nil, errors.New("unexpected " + fn)
}

func board() *fakeChip {
	return &fakeChip{id: nct6687d, base: 0xa20, page: pageFree, regs: map[uint64]uint64{
		0x102: 38, 0x103: 0x80, 0x140: 0x04, 0x141: 0xba, 0x144: 0xff, 0x145: 0xff}}
}

func TestBoardChip(t *testing.T) {
	f := board()
	c, err := findChip(f, "MSI PRO B760M-E DDR4", func() {})
	if err != nil || c.base != 0xa20 {
		t.Fatal(c, err)
	}
	f.busy = 3 // another program is just finishing
	var r sensorReport
	if err := c.read(&r); err != nil {
		t.Fatal(err)
	}
	if r.Board == nil || *r.Board != 38.5 || r.Fans[1] != 1210 || r.Fans[2] != 0 {
		t.Fatalf("%+v", r)
	}
	if _, ok := r.Fans[3]; ok {
		t.Error("an unused input was taken for a fan")
	}
	if len(f.writes) != 1 || f.writes[0] != "config 7=b" {
		t.Error("only the choice of the chip's monitoring part may be written, got", f.writes)
	}
	if f.page != pageFree {
		t.Error("the chip was not handed back to other programs")
	}
	f.busy = 1000
	if err := c.read(&r); err == nil || f.page != pageFree {
		t.Error("a chip in use by another program must be left alone")
	}
}

func TestBoardChipRefusesEveryOtherWrite(t *testing.T) {
	f := board()
	c, _ := findChip(f, "", func() {})
	f.writes = nil
	for port := uint64(0); port < 0x10000; port++ {
		for _, v := range []uint64{0, 1, 0x80, 0xfe} {
			err := c.out(port, v)
			if choose := port == c.base+4 || port == c.base+5; choose != (err == nil) {
				t.Fatalf("port %x value %x: %v", port, v, err)
			}
		}
	}
	if len(f.writes) > 0 {
		t.Fatal(f.writes)
	}
}

func TestUnknownBoardChips(t *testing.T) {
	f := board()
	f.id = 0xc732
	if _, err := findChip(f, "", func() {}); !never(err) || err.Error() != "This version cannot read the board's sensor chip yet (type c732). There is nothing to install" {
		t.Error(err)
	}
	if _, err := findChip(board(), "MAG X870 TOMAHAWK", func() {}); err == nil {
		t.Error("the newer variant has other fan registers")
	}
	f = board()
	f.id = 0xffff
	if _, err := findChip(f, "", func() {}); err == nil {
		t.Error("found a chip where there is none")
	}
}

// bankedBoard behaves like a board with a chip of the banked family at 0x2e.
type bankedBoard struct {
	id, lock, index, bank uint64
	regs                  map[uint64]uint64
	banks                 []uint64 // every bank number written
	other                 []string // every other write
	steal                 int      // after so many reads the BIOS changes the bank
	slot                  uint64
}

func (f *bankedBoard) call(fn string, in []uint64, out int) ([]uint64, error) {
	const base = 0x290
	switch fn {
	case "ioctl_select_slot":
		f.slot = in[0]
	case "ioctl_find_bars":
	case "ioctl_superio_inb":
		return []uint64{map[uint64]uint64{0x20: f.id >> 8, 0x21: f.id & 0xff, 0x28: f.lock}[in[0]]}, nil
	case "ioctl_superio_inw":
		return []uint64{base}, nil
	case "ioctl_superio_outb":
		if in[0] != 7 || in[1] != monitorPart {
			f.other = append(f.other, fmt.Sprint(fn, in))
		}
	case "ioctl_pio_outb":
		switch {
		case in[0] == 0x2e:
		case in[0] == base+5:
			f.index = in[1]
		case in[0] == base+6 && f.index == bankRegister:
			f.bank = in[1]
			f.banks = append(f.banks, in[1])
		default:
			f.other = append(f.other, fmt.Sprint(fn, in))
		}
	case "ioctl_pio_inb":
		if f.steal--; f.steal == 0 {
			f.bank = 1
		}
		if f.index == bankRegister {
			return []uint64{0x80 | f.bank}, nil // the upper bits mean something else
		}
		return []uint64{f.regs[f.bank<<8|f.index]}, nil
	default:
		return nil, errors.New("unexpected " + fn)
	}
	return nil, nil
}

func TestBankedChip(t *testing.T) {
	f := &bankedBoard{id: 0xd42b, bank: 2, regs: map[uint64]uint64{0x490: 34, 0x4c0: 0x03, 0x4c1: 0x84, 0x4c2: 0x04, 0x4c3: 0xba, 0x4c4: 0xff, 0x4c5: 0xff}}
	c, err := findChip(f, "TUF B360M-PLUS GAMING", func() {})
	if err != nil || c.name != "nct6798" {
		t.Fatal(c, err)
	}
	var r sensorReport
	if err := c.read(&r); err != nil {
		t.Fatal(err)
	}
	if r.Chip != "nct6798" || r.Board == nil || *r.Board != 34 || r.Fans[1] != 900 || r.Fans[2] != 1210 || r.Fans[7] != 0 {
		t.Fatalf("%+v", r)
	}
	if _, ok := r.Fans[3]; ok {
		t.Error("an unused input was taken for a fan")
	}
	if fmt.Sprint(f.banks) != "[4 2]" || len(f.other) > 0 {
		t.Error("the bank must be chosen once and put back, and nothing else written:", f.banks, f.other)
	}
	f.steal, r = 6, sensorReport{}
	if err := c.read(&r); err == nil || r.Board != nil || r.Fans != nil {
		t.Errorf("readings were believed although the bank changed: %+v", r)
	}
	f.banks = nil
	for port := uint64(0); port < 0x1000; port++ {
		if port == 0x295 {
			continue
		}
		for reg := uint64(0); reg <= 0xff; reg += 0x1a {
			c.index = reg
			if c.out(port, 3) == nil && !(port == 0x296 && reg == bankRegister) {
				t.Fatalf("port %x accepted a write with register %x chosen", port, reg)
			}
		}
	}
	c.index = bankRegister
	if c.out(0x296, 0x80) == nil {
		t.Error("only bank numbers may be written")
	}
}

func TestBankedChipLockedByBIOS(t *testing.T) {
	f := &bankedBoard{id: 0xd42b, lock: lockedBit}
	if _, err := findChip(f, "", func() {}); err == nil || err.Error() != "The board's BIOS has locked its sensor chip" || len(f.other) > 0 {
		t.Error(err, f.other)
	}
}

type fakeMSR struct {
	regs  map[uint64]uint64
	other []string
}

func (f *fakeMSR) call(fn string, in []uint64, out int) ([]uint64, error) {
	if fn != "ioctl_read_msr" {
		f.other = append(f.other, fn)
	}
	v, ok := f.regs[in[0]]
	if !ok {
		return nil, errors.New("access denied")
	}
	return []uint64{v}, nil
}

func TestIntelCPU(t *testing.T) {
	m := &fakeMSR{regs: map[uint64]uint64{msrTempTarget: 100 << 16, msrThermStatus: 1<<31 | 55<<16, msrPackageTherm: 52 << 16, msrEnergyUnit: 0xa0e03, msrPackageEnergy: 0xfffffff0}}
	c := &intelCPU{m: m, core: map[int]int{0: 0, 1: 2}, on: func(_ int, f func()) error { f(); return nil }}
	var r sensorReport
	now := time.Unix(1000, 0)
	c.read(&r, now)
	if *r.CPU != 48 || r.Cores[0] != 45 || r.Cores[1] != 45 || r.Power != nil {
		t.Fatalf("%+v", r)
	}
	m.regs[msrPackageEnergy] = 0xffff0 // 64 J later at 16384 counts per joule; the counter started over
	m.regs[msrThermStatus] = 55 << 16  // not valid
	r = sensorReport{}
	c.read(&r, now.Add(2*time.Second))
	if r.Power == nil || *r.Power < 31.9 || *r.Power > 32.1 || len(r.Cores) != 0 {
		t.Fatalf("%+v", r)
	}
	if len(m.other) > 0 {
		t.Error("the processor's registers may only be read:", m.other)
	}
	if _, ok := watts(0xa0e03, 5, 5, time.Second); ok {
		t.Error("a counter that stands still is no reading")
	}
	if _, ok := degrees(0, 55<<16); ok {
		t.Error("no limit, so no temperature")
	}
}

func TestProcessorAndBoardAreReportedApart(t *testing.T) {
	for _, x := range []struct {
		name       string
		r          sensorReport
		cpu, board string
	}{
		{"all read", sensorReport{}, "ok", "ok"},
		{"unknown chip, as in many laptops", sensorReport{ChipNote: "x", ChipNever: true}, "ok", "unsupported"},
		{"chip in use for a moment", sensorReport{ChipNote: "x"}, "ok", "error"},
		{"not an Intel processor", sensorReport{CPUNote: "x", CPUNever: true}, "unsupported", "ok"},
		{"no driver", sensorReport{Problem: "x"}, "missing-dependency", "missing-dependency"},
	} {
		c := x.r.capabilities()
		if len(c) != 2 || c[0].State != x.cpu || c[1].State != x.board {
			t.Errorf("%s: %+v", x.name, c)
		}
		for _, c := range c {
			if c.Detail == "" {
				t.Errorf("%s: no detail for %s", x.name, c.Name)
			}
		}
	}
}
