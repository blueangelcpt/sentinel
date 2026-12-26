package collect

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"time"
	"unsafe"

	"sentinel/internal/model"

	"golang.org/x/sys/windows"
)

// Windows keeps these statistics for every adapter, whoever made it, and gives
// them to every user. Task Manager shows the same. Numbers and layouts are those
// of d3dkmthk.h in the Windows SDK, 64-bit.
var (
	gdi32          = windows.NewLazySystemDLL("gdi32.dll")
	pKMTEnum       = gdi32.NewProc("D3DKMTEnumAdapters2")
	pKMTInfo       = gdi32.NewProc("D3DKMTQueryAdapterInfo")
	pKMTStatistics = gdi32.NewProc("D3DKMTQueryStatistics")
	pKMTClose      = gdi32.NewProc("D3DKMTCloseAdapter")
)

const (
	kmtStatAdapter  = 0
	kmtStatNode     = 5
	kmtStatPhysical = 10
	kmtNodeMetadata = 25
	kmtDeviceIDs    = 31
)

type kmtAdapter struct {
	handle          uint32
	luid            [2]uint32
	sources, precis uint32
}

// statistics returns the result part of one D3DKMTQueryStatistics call.
func (a kmtAdapter) statistics(kind, item uint32) ([]byte, error) {
	buf := new([101]uint64) // 0x328 bytes, aligned as the call needs it
	b := unsafe.Slice((*byte)(unsafe.Pointer(buf)), 808)
	binary.LittleEndian.PutUint32(b, kind)
	binary.LittleEndian.PutUint32(b[4:], a.luid[0])
	binary.LittleEndian.PutUint32(b[8:], a.luid[1])
	binary.LittleEndian.PutUint32(b[800:], item)
	if r, _, _ := pKMTStatistics.Call(uintptr(unsafe.Pointer(buf))); uint32(r) != 0 {
		return nil, fmt.Errorf("graphics statistics: %#x", uint32(r))
	}
	return b[24:800], nil
}

func (a kmtAdapter) info(kind uint32, b []byte) bool {
	q := &struct {
		handle, kind uint32
		data         *byte
		size         uint32
	}{a.handle, kind, &b[0], uint32(len(b))}
	r, _, _ := pKMTInfo.Call(uintptr(unsafe.Pointer(q)))
	return uint32(r) == 0
}

func kmtAdapters() ([]kmtAdapter, error) {
	if pKMTEnum.Find() != nil || pKMTStatistics.Find() != nil {
		return nil, errors.New("this Windows has no graphics statistics")
	}
	list := new([16]kmtAdapter)
	q := &struct {
		count uint32
		list  *kmtAdapter
	}{16, &list[0]}
	if r, _, _ := pKMTEnum.Call(uintptr(unsafe.Pointer(q))); uint32(r) != 0 {
		return nil, fmt.Errorf("graphics adapters: %#x", uint32(r))
	}
	return list[:min(q.count, 16)], nil
}

// graphics reads the adapters that have no reader of their own.
type graphics struct {
	r     *Registry
	pci   map[string]string // inventory id to "VEN_8086&DEV_9A49"
	cards []*graphicsCard
}

type graphicsCard struct {
	gpu     model.GPU
	kmt     kmtAdapter
	engines []gpuEngine
	times   []uint64
	at      time.Time
	have    map[string]bool
}

// find connects Windows' adapters with those of the inventory. It is repeated
// after an error, since a driver update gives an adapter a new number.
func (g *graphics) find() error {
	list, err := kmtAdapters()
	if err != nil {
		return err
	}
	inv, _ := g.r.Inventory()
	taken := map[string]bool{}
	for _, a := range list {
		ids := make([]byte, 28)
		s, err := a.statistics(kmtStatAdapter, 0)
		if a.info(kmtDeviceIDs, ids) && err == nil {
			id := fmt.Sprintf("VEN_%04X&DEV_%04X", binary.LittleEndian.Uint32(ids[4:]), binary.LittleEndian.Uint32(ids[8:]))
			for _, x := range inv.GPUs {
				if g.pci[x.ID] != id || taken[x.ID] {
					continue
				}
				taken[x.ID] = true
				c := &graphicsCard{gpu: x, kmt: a, have: map[string]bool{}}
				for n := uint32(0); n < min(binary.LittleEndian.Uint32(s[4:]), 64); n++ {
					m := make([]byte, 78)
					binary.LittleEndian.PutUint32(m, n)
					e := gpuEngine{}
					if a.info(kmtNodeMetadata, m) {
						name := make([]uint16, 32)
						for i := range name {
							name[i] = binary.LittleEndian.Uint16(m[8+2*i:])
						}
						e = gpuEngine{binary.LittleEndian.Uint32(m[4:]), windows.UTF16ToString(name)}
					}
					c.engines = append(c.engines, e)
				}
				g.cards = append(g.cards, c)
				break
			}
		}
		// Only the statistics are used from here on, and those need no handle.
		h := new(uint32)
		*h = a.handle
		pKMTClose.Call(uintptr(unsafe.Pointer(h)))
	}
	if g.cards == nil {
		return errors.New("Windows has no statistics for the graphics adapter")
	}
	return nil
}

// values reads one adapter. Drivers leave what they do not know at zero, so a
// zero is only believed for the engines' running times.
func (c *graphicsCard) values() (map[string]float64, error) {
	times, now := make([]uint64, len(c.engines)), time.Now()
	clock := uint64(0)
	for i := range c.engines {
		s, err := c.kmt.statistics(kmtStatNode, uint32(i))
		if err != nil {
			return nil, err
		}
		times[i] = binary.LittleEndian.Uint64(s)
		if c.engines[i].kind == 1 { // 3D: the clock of the main part
			clock = max(clock, binary.LittleEndian.Uint64(s[552:]))
		}
	}
	out := engineLoads(c.engines, c.times, times, now.Sub(c.at))
	c.times, c.at = times, now
	if out == nil {
		out = map[string]float64{}
	}
	if clock > 0 {
		out["clock"] = float64(clock)
	}
	if s, err := c.kmt.statistics(kmtStatPhysical, 0); err == nil {
		if v := binary.LittleEndian.Uint64(s[8:]); v > 0 {
			out["memclock"] = float64(v)
		}
		if v := binary.LittleEndian.Uint32(s[48:]); v > 0 && v < 20000 {
			out["fan"] = float64(v)
		}
		if v := float64(binary.LittleEndian.Uint32(s[56:])) / 10; v > 0 && plausible(v) {
			out["temp"] = v
		}
	}
	return out, nil
}

func (g *graphics) read(_ context.Context, ttl time.Duration) error {
	if g.cards == nil {
		if err := g.find(); err != nil {
			return err
		}
	}
	for _, c := range g.cards {
		first := len(c.have) == 0
		vals, err := c.values()
		if err != nil {
			g.cards = nil
			return err
		}
		known := len(c.have)
		if first {
			c.have["util"] = true // known from the second round on
			for _, e := range c.engines {
				if k := e.key(); k != "" {
					c.have[k] = true
				}
			}
		}
		for k := range vals {
			c.have[k] = true
		}
		if len(c.have) != known {
			why := "The graphics driver does not give this to Windows"
			if c.gpu.Kind == "integrated" {
				why += ". These graphics are part of the processor: see the CPU temperature and memory"
			}
			defineGPU(g.r, c.gpu, "Windows graphics statistics", c.have, why, nil)
		}
		for k, v := range vals {
			g.r.Set(c.gpu.ID+"."+k, v, ttl)
		}
	}
	return nil
}

// pciID takes "VEN_8086&DEV_9A49" from a Windows hardware id.
func pciID(hardware string) string {
	_, s, _ := strings.Cut(strings.ToUpper(hardware), `\`)
	if p := strings.Split(s, "&"); len(p) >= 2 {
		return p[0] + "&" + p[1]
	}
	return ""
}
