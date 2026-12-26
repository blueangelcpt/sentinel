package collect

import (
	"encoding/binary"
	"fmt"
	"strings"

	"sentinel/internal/model"
)

type smbios struct {
	board   string
	memType string
	modules []model.Module
}

var memTypes = map[byte]string{0x18: "DDR3", 0x1a: "DDR4", 0x1b: "LPDDR", 0x1c: "LPDDR2", 0x1d: "LPDDR3", 0x1e: "LPDDR4", 0x22: "DDR5", 0x23: "LPDDR5", 0x13: "DDR2"}

// parseSMBIOS reads the structure table (without the entry-point header).
// Truncated or malformed tables yield whatever was read before the damage.
func parseSMBIOS(b []byte) smbios {
	var out smbios
	for len(b) >= 4 {
		typ, n := b[0], int(b[1])
		if n < 4 || n > len(b) {
			break
		}
		s, rest := b[:n], b[n:]
		end := strings.Index(string(rest), "\x00\x00")
		if end < 0 {
			break
		}
		strs := strings.Split(string(rest[:end]), "\x00")
		b = rest[end+2:]
		str := func(off int) string {
			if off >= n || s[off] == 0 || int(s[off]) > len(strs) {
				return ""
			}
			return strings.TrimSpace(strs[s[off]-1])
		}
		u16 := func(off int) int {
			if off+2 > n {
				return 0
			}
			return int(binary.LittleEndian.Uint16(s[off:]))
		}
		switch typ {
		case 2:
			if out.board == "" {
				out.board = strings.TrimSpace(str(4) + " " + str(5))
			}
		case 17:
			m := model.Module{Slot: str(0x10)}
			if m.Slot == "" {
				m.Slot = fmt.Sprintf("Slot %d", len(out.modules)+1)
			}
			size := int64(u16(0x0c))
			switch {
			case size == 0x7fff && n >= 0x20:
				size = int64(binary.LittleEndian.Uint32(s[0x1c:])&0x7fffffff) << 20
			case size == 0xffff:
				size = 0
			case size&0x8000 != 0:
				size = (size & 0x7fff) << 10
			default:
				size <<= 20
			}
			if size > 0 {
				m.Bytes = &size
				if out.memType == "" && n > 0x12 {
					out.memType = memTypes[s[0x12]]
				}
				speed := u16(0x20) // configured speed
				if speed == 0 {
					speed = u16(0x15)
				}
				if speed > 0 && speed != 0xffff {
					m.Speed = &speed
				}
				if p := str(0x1a); p != "" {
					m.Part = &p
				}
			}
			out.modules = append(out.modules, m)
		case 127:
			return out
		}
	}
	return out
}
