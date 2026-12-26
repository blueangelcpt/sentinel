package collect

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
)

// Decoders for the byte layouts Windows returns. They are kept free of Windows
// calls so they can be tested on any system.

type procCore struct {
	class byte
	group uint16
	mask  uint64
}

// parseProcessors reads SYSTEM_LOGICAL_PROCESSOR_INFORMATION_EX records.
func parseProcessors(b []byte) (cores []procCore, sockets int) {
	for len(b) >= 8 {
		rel, size := binary.LittleEndian.Uint32(b), int(binary.LittleEndian.Uint32(b[4:]))
		if size < 8 || size > len(b) {
			break
		}
		switch {
		case rel == 0 && size >= 8+24+16: // PROCESSOR_RELATIONSHIP with one group mask
			p := b[8:size]
			cores = append(cores, procCore{class: p[1], mask: binary.LittleEndian.Uint64(p[24:]), group: binary.LittleEndian.Uint16(p[32:])})
		case rel == 3:
			sockets++
		}
		b = b[size:]
	}
	return
}

// parseDeviceDescriptor reads a STORAGE_DEVICE_DESCRIPTOR.
func parseDeviceDescriptor(b []byte) (vendor, product, firmware, serial string, bus uint32) {
	if len(b) < 36 {
		return
	}
	str := func(off int) string {
		o := int(binary.LittleEndian.Uint32(b[off:]))
		if o == 0 || o >= len(b) {
			return ""
		}
		s, _, _ := bytes.Cut(b[o:], []byte{0})
		return strings.TrimSpace(string(s))
	}
	return str(12), str(16), str(20), strings.TrimSuffix(str(24), "."), binary.LittleEndian.Uint32(b[28:])
}

// parseExtents returns the disk numbers in a VOLUME_DISK_EXTENTS, once each.
func parseExtents(b []byte) (out []uint32) {
	if len(b) < 8 {
		return
	}
	seen := map[uint32]bool{}
	for i := 0; i < int(binary.LittleEndian.Uint32(b)) && 8+24*(i+1) <= len(b); i++ {
		if n := binary.LittleEndian.Uint32(b[8+24*i:]); !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return
}

// parseTemperature reads the first sensor of a STORAGE_TEMPERATURE_DATA_DESCRIPTOR.
func parseTemperature(b []byte) (float64, bool) {
	if len(b) < 40 || binary.LittleEndian.Uint16(b[12:]) == 0 {
		return 0, false
	}
	t := float64(int16(binary.LittleEndian.Uint16(b[26:])))
	return t, t > 0 && t < 125
}

// nvmeHealthQuery is a STORAGE_PROPERTY_QUERY for NVMe log page 2 (health).
func nvmeHealthQuery() []byte {
	q := make([]byte, 8+40+512)
	for off, v := range map[int]uint32{
		0: 50,              // StorageDeviceProtocolSpecificProperty
		8: 3, 12: 2, 16: 2, // NVMe, log page, health information
		24: 40, 28: 512, // where the data goes, counted from byte 8, and its length
	} {
		binary.LittleEndian.PutUint32(q[off:], v)
	}
	return q
}

// parseNVMeHealth reads the log page out of a STORAGE_PROTOCOL_DATA_DESCRIPTOR.
func parseNVMeHealth(b []byte) (*smartctl, bool) {
	if len(b) < 48 {
		return nil, false
	}
	off, n := uint64(binary.LittleEndian.Uint32(b[24:]))+8, binary.LittleEndian.Uint32(b[28:])
	if off < 48 || n < 192 || off+192 > uint64(len(b)) {
		return nil, false
	}
	p := b[off:]
	kelvin := int(binary.LittleEndian.Uint16(p[1:]))
	if kelvin == 0 { // an empty page, not a drive at absolute zero
		return nil, false
	}
	small := func(i int) *int64 { v := int64(p[i]); return &v }
	// Counters are 128 bits wide; none gets near 63 in practice.
	big := func(i int) *int64 {
		v := binary.LittleEndian.Uint64(p[i:])
		if binary.LittleEndian.Uint64(p[i+8:]) != 0 || v > 1<<62 {
			return nil
		}
		x := int64(v)
		return &x
	}
	s, passed, temp := &smartctl{}, p[0] == 0, float64(kelvin-273)
	s.Status = &smartStatus{Passed: &passed}
	s.Temperature = &smartTemp{Current: &temp}
	s.NVMe = &nvmeHealth{CriticalWarning: int64(p[0]), Spare: small(3), SpareThreshold: small(4), PercentUsed: small(5),
		UnitsRead: big(32), UnitsWritten: big(48), PowerCycles: big(112), PowerOnHours: big(128), UnsafeShutdowns: big(144), MediaErrors: big(160), ErrorEntries: big(176)}
	return s, true
}

var ataNames = map[int]string{
	1: "Raw Read Error Rate", 2: "Throughput Performance", 3: "Spin Up Time", 4: "Start Stop Count", 5: "Reallocated Sector Ct", 7: "Seek Error Rate",
	8: "Seek Time Performance", 9: "Power On Hours", 10: "Spin Retry Count", 11: "Calibration Retry Count", 12: "Power Cycle Count", 183: "Runtime Bad Block",
	184: "End-to-End Error", 187: "Reported Uncorrect", 188: "Command Timeout", 189: "High Fly Writes", 190: "Airflow Temperature Cel", 191: "G-Sense Error Rate",
	192: "Power-Off Retract Count", 193: "Load Cycle Count", 194: "Temperature Celsius", 195: "Hardware ECC Recovered", 196: "Reallocated Event Count",
	197: "Current Pending Sector", 198: "Offline Uncorrectable", 199: "UDMA CRC Error Count", 200: "Multi Zone Error Rate", 240: "Head Flying Hours",
	241: "Total LBAs Written", 242: "Total LBAs Read",
}

// parsePredictFailure reads a STORAGE_PREDICT_FAILURE: the drive's verdict,
// then the 512 bytes of ATA SMART data. Windows leaves out the thresholds.
func parsePredictFailure(b []byte) (*smartctl, bool) {
	if len(b) < 4+2+30*12 {
		return nil, false
	}
	s, passed := &smartctl{}, binary.LittleEndian.Uint32(b) == 0
	temps := map[int]float64{}
	for i := 0; i < 30; i++ {
		e := b[4+2+12*i:][:12]
		id := int(e[0])
		if id == 0 {
			continue
		}
		value, worst := int(e[3]), int(e[4])
		raw := int64(binary.LittleEndian.Uint32(e[5:])) | int64(binary.LittleEndian.Uint16(e[9:]))<<32
		row := ataRow{ID: id, Name: ataNames[id], Value: &value, Worst: &worst, Raw: rawValue{raw, fmt.Sprint(raw)}}
		if row.Name == "" {
			row.Name = "Unknown Attribute"
		}
		switch id {
		case 9: // some makers keep other data in the upper bytes
			if h := raw & 0xffffff; h > 0 {
				s.PowerOn = &smartHours{Hours: &h}
				row.Raw.String = fmt.Sprint(h)
			}
		case 190, 194: // the lowest byte is the temperature, the rest its range
			temps[id] = float64(e[5])
			row.Raw.String = fmt.Sprint(e[5])
		}
		s.ATA.Table = append(s.ATA.Table, row)
	}
	if len(s.ATA.Table) == 0 {
		return nil, false // no data, so no verdict to trust either
	}
	for _, id := range []int{194, 190} {
		if t := temps[id]; plausible(t) {
			s.Temperature = &smartTemp{Current: &t}
			break
		}
	}
	s.Status = &smartStatus{Passed: &passed}
	return s, true
}
