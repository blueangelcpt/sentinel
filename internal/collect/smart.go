package collect

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"sentinel/internal/model"
)

// smartDisk is what the root helper learned about one disk.
type smartDisk struct {
	ID         string                 `json:"id"`
	Device     string                 `json:"device"`
	At         int64                  `json:"at"` // when the disk last answered, in ms; 0 = never
	Asleep     bool                   `json:"asleep,omitempty"`
	Temp       *float64               `json:"temp,omitempty"`
	State      string                 `json:"state"` // as model.Disk.Smart
	Detail     string                 `json:"detail,omitempty"`
	Hours      *int64                 `json:"hours,omitempty"`
	Attributes []model.SmartAttribute `json:"attributes"`
}

// smartFile is how the helper, which runs as root, hands its results to the
// agent, which does not.
type smartFile struct {
	At      int64       `json:"at"`
	Problem string      `json:"problem,omitempty"` // set when no disk could be read
	Disks   []smartDisk `json:"disks"`
}

// smartFresh is how long a temperature from the helper counts as current.
const smartFresh = 150 * time.Second

// watched are the counts that mean lost or unreadable data. Any other raw
// value differs too much between makers to judge.
var watched = map[int][2]string{
	5: {"reallocated sector", "reallocated sectors"}, 187: {"uncorrectable error reported", "uncorrectable errors reported"},
	197: {"pending sector", "pending sectors"}, 198: {"sector unreadable offline", "sectors unreadable offline"},
}

func count(n int64, words [2]string) string {
	if n == 1 {
		return "1 " + words[0]
	}
	return fmt.Sprintf("%d %s", n, words[1])
}

const sleepExit = 3 // smartctl is told to exit with this when a disk is asleep

type ataRow struct {
	ID         int      `json:"id"`
	Name       string   `json:"name"`
	Value      *int     `json:"value"`
	Worst      *int     `json:"worst"`
	Thresh     *int     `json:"thresh"`
	WhenFailed string   `json:"when_failed"`
	Raw        rawValue `json:"raw"`
}

type rawValue struct {
	Value  int64  `json:"value"`
	String string `json:"string"`
}

type nvmeHealth struct {
	CriticalWarning int64  `json:"critical_warning"`
	Spare           *int64 `json:"available_spare"`
	SpareThreshold  *int64 `json:"available_spare_threshold"`
	PercentUsed     *int64 `json:"percentage_used"`
	UnitsRead       *int64 `json:"data_units_read"`
	UnitsWritten    *int64 `json:"data_units_written"`
	PowerCycles     *int64 `json:"power_cycles"`
	PowerOnHours    *int64 `json:"power_on_hours"`
	UnsafeShutdowns *int64 `json:"unsafe_shutdowns"`
	MediaErrors     *int64 `json:"media_errors"`
	ErrorEntries    *int64 `json:"num_err_log_entries"`
}

type smartStatus struct {
	Passed *bool `json:"passed"`
}

type smartHours struct {
	Hours *int64 `json:"hours"`
}

type smartTemp struct {
	Current *float64 `json:"current"`
}

// smartctl is the part of smartctl's JSON used here. The Windows collector
// fills the same structure from what Windows returns.
type smartctl struct {
	Smartctl struct {
		Messages []struct {
			String   string `json:"string"`
			Severity string `json:"severity"`
		} `json:"messages"`
	} `json:"smartctl"`
	Support *struct {
		Available bool `json:"available"`
		Enabled   bool `json:"enabled"`
	} `json:"smart_support"`
	Status *smartStatus `json:"smart_status"`
	ATA    struct {
		Table []ataRow `json:"table"`
	} `json:"ata_smart_attributes"`
	NVMe        *nvmeHealth `json:"nvme_smart_health_information_log"`
	PowerOn     *smartHours `json:"power_on_time"`
	Temperature *smartTemp  `json:"temperature"`
}

// parseSmart reads smartctl's JSON. It says "passed" only when the drive did.
func parseSmart(out []byte, exit int) (d smartDisk) {
	d = smartDisk{State: "unavailable", Attributes: []model.SmartAttribute{}}
	var s smartctl
	if err := json.Unmarshal(out, &s); err != nil {
		d.Detail = "smartctl gave no usable answer"
		return
	}
	said := ""
	for _, m := range s.Smartctl.Messages {
		if strings.Contains(m.String, "STANDBY mode") || strings.Contains(m.String, "SLEEP mode") {
			d.Asleep = true
		}
		if m.Severity == "error" && said == "" {
			said = m.String
		}
	}
	if exit == sleepExit || d.Asleep {
		d.Asleep, d.Detail = true, "Asleep, so it was not disturbed"
		return
	}
	return judge(&s, said)
}

// judge turns a drive's own report into what the dashboard shows.
func judge(s *smartctl, said string) (d smartDisk) {
	d = smartDisk{State: "unavailable", Attributes: []model.SmartAttribute{}}
	if s.Temperature != nil && s.Temperature.Current != nil && plausible(*s.Temperature.Current) {
		d.Temp = s.Temperature.Current
	}
	if s.PowerOn != nil {
		d.Hours = s.PowerOn.Hours
	}
	var notes []string
	for _, a := range s.ATA.Table {
		x := model.SmartAttribute{ID: a.ID, Name: strings.ReplaceAll(a.Name, "_", " "), Value: a.Value, Worst: a.Worst, Threshold: a.Thresh, Raw: a.Raw.String, State: "ok"}
		if a.WhenFailed == "now" {
			x.State = "failing"
			notes = append(notes, x.Name+" is below the maker's limit")
		}
		if what, ok := watched[a.ID]; ok {
			n := a.Raw.Value
			x.Count = &n
			if n > 0 {
				notes = append(notes, count(n, what))
			}
		}
		d.Attributes = append(d.Attributes, x)
	}
	if n := s.NVMe; n != nil {
		add := func(name string, v *int64, unit string) {
			if v != nil {
				d.Attributes = append(d.Attributes, model.SmartAttribute{ID: len(d.Attributes) + 1, Name: name, Raw: fmt.Sprintf("%d%s", *v, unit), State: "ok"})
			}
		}
		add("Critical warning", &n.CriticalWarning, "")
		add("Available spare", n.Spare, " %")
		add("Spare threshold", n.SpareThreshold, " %")
		add("Rated endurance used", n.PercentUsed, " %")
		add("Data units read", n.UnitsRead, "")
		add("Data units written", n.UnitsWritten, "")
		add("Power cycles", n.PowerCycles, "")
		add("Unsafe shutdowns", n.UnsafeShutdowns, "")
		add("Error log entries", n.ErrorEntries, "")
		add("Media errors", n.MediaErrors, "")
		if n.MediaErrors != nil {
			v := *n.MediaErrors
			d.Attributes[len(d.Attributes)-1].Count = &v
			if v > 0 {
				notes = append(notes, count(v, [2]string{"media error", "media errors"}))
			}
		}
		if n.CriticalWarning != 0 {
			d.Attributes[0].State = "failing"
			notes = append(notes, fmt.Sprintf("The drive reports critical warning %d", n.CriticalWarning))
		}
		if n.PercentUsed != nil && *n.PercentUsed >= 100 {
			notes = append(notes, "Rated endurance is used up")
		}
		if d.Hours == nil {
			d.Hours = n.PowerOnHours
		}
	}
	switch {
	case s.Status == nil || s.Status.Passed == nil:
		switch {
		case s.Support != nil && !s.Support.Available:
			d.Detail = "This drive has no SMART support"
		case s.Support != nil && !s.Support.Enabled:
			d.Detail = "SMART is switched off on this drive"
		case said != "":
			d.Detail = said
		default:
			d.Detail = "The drive did not report a SMART result"
		}
		return
	case !*s.Status.Passed:
		d.State = "failed"
		notes = append([]string{"The drive itself predicts failure"}, notes...)
	case len(notes) > 0:
		d.State = "attention"
	default:
		d.State = "passed"
	}
	d.Detail = strings.Join(notes, "; ")
	return
}

// keepAwake returns what a sleeping disk said while it was awake, without its
// temperature, and remembers the answer of one that is awake.
func keepAwake(last map[string]smartDisk, id string, d smartDisk, now time.Time) smartDisk {
	d.At = now.UnixMilli()
	if d.Asleep {
		d.At = 0
		if old, ok := last[id]; ok {
			d = old
			d.Asleep, d.Temp = true, nil
		}
	}
	last[id] = d
	return d
}

// quietDisks remembers each disk as last scanned, with the counters it had then.
// Windows turns a hard disk off after a time without requests, and questions
// about its health count as requests. So a hard disk that was not used since the
// last scan is not asked anything.
type quietDisks map[string]struct {
	disk     model.Disk
	counters string
}

func (q quietDisks) scanned(d model.Disk, counters string) {
	q[d.Device] = struct {
		disk     model.Disk
		counters string
	}{d, counters}
}

func (q quietDisks) idle(device, counters string) (model.Disk, bool) {
	old, ok := q[device]
	return old.disk, ok && old.disk.Kind == "hdd" && counters != "" && counters == old.counters
}

// allIn tells whether there are ids and every one is in the set.
func allIn(set map[string]bool, ids []string) bool {
	for _, id := range ids {
		if !set[id] {
			return false
		}
	}
	return len(ids) > 0
}

// diskHealth holds the last published health of each disk.
type diskHealth struct {
	mu      sync.Mutex
	now     map[string]smartDisk // by disk id
	at      time.Time
	temps   map[string]bool // disks whose temperature came with their health
	problem string
}

func newDiskHealth() *diskHealth {
	return &diskHealth{now: map[string]smartDisk{}, temps: map[string]bool{}}
}

// merge puts health on the disks of a scan and returns fresh temperatures.
// Health is taken over at the interval set on the dashboard, or at once when
// it changes.
func (h *diskHealth) merge(r *Registry, t *topology, cur map[string]smartDisk, source, problem string, now time.Time) map[string]float64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.problem = problem
	every := time.Duration(max(10, r.SmartMinutes.Load())) * time.Minute
	due := now.Sub(h.at) >= every-30*time.Second
	temps, ok := map[string]float64{}, 0
	for i := range t.disks {
		d := &t.disks[i]
		s, found := cur[d.ID]
		if !found {
			delete(h.now, d.ID)
			d.SmartDetail = "Waiting for the first reading"
			if problem != "" {
				d.SmartDetail = problem
			}
			continue
		}
		if s.Temp != nil && now.Sub(time.UnixMilli(s.At)) < smartFresh {
			temps[d.ID] = *s.Temp
			h.temps[d.ID] = true
		}
		if old, had := h.now[d.ID]; !had || due || old.State != s.State || old.Detail != s.Detail {
			h.now[d.ID] = s
		}
		s = h.now[d.ID]
		d.Smart, d.SmartDetail, d.PowerOnHours, d.Attributes = s.State, s.Detail, s.Hours, s.Attributes
		if s.State != "unavailable" {
			ok++
		}
	}
	if due && len(cur) > 0 {
		h.at = now
	}
	c := model.Capability{Name: "Disk SMART", State: "ok", Detail: source}
	switch {
	case problem != "":
		c.State, c.Detail = "missing-dependency", problem
	case ok == 0 && len(cur) > 0:
		c.State, c.Detail = "unsupported", "No drive here reports SMART data"
	}
	r.Capability(c)
	return temps
}

// tempInfo describes the temperature sensor of a disk that has no other source.
func (h *diskHealth) tempInfo(d model.Disk, source string) (string, string, string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	switch {
	case h.temps[d.ID]:
		return source, "ok", ""
	case h.problem != "":
		return source, "missing-dependency", h.problem
	case h.now[d.ID].Asleep:
		return source, "ok", "Asleep, so it was not disturbed"
	}
	return source, "unsupported", "The drive does not report a temperature"
}

// publishTemps sets the temperatures that came with the health data, for disks
// without a faster source.
func publishTemps(r *Registry, t *topology, temps map[string]float64, source string, info func(model.Disk) (string, string, string)) {
	for _, d := range t.disks {
		src, state, detail := info(d)
		if src != source {
			continue
		}
		defineDisk(r, d, "os", src, state, detail)
		if v, ok := temps[d.ID]; ok {
			r.Set("disk."+d.ID+".temp", v, smartFresh)
		}
	}
}
