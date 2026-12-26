package collect

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"sentinel/internal/model"
)

const (
	smartPath    = "/run/sentinel-smart/smart.json"
	smartctlPath = "/usr/sbin/smartctl"
	smartEvery   = time.Minute
)

func runSmartctl(ctx context.Context, args ...string) smartDisk {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, smartctlPath, args...)
	c.WaitDelay = 2 * time.Second
	out, err := c.Output()
	exit := 0
	var e *exec.ExitError
	if errors.As(err, &e) {
		exit = e.ExitCode()
	}
	if ctx.Err() != nil {
		return smartDisk{State: "unavailable", Detail: "The drive did not answer in time", Attributes: []model.SmartAttribute{}}
	}
	return parseSmart(out, exit)
}

// ServeSmart is the helper. It needs root, has no network access, and writes
// what smartctl reports to a file for the agent. Sleeping disks are not woken.
func ServeSmart(ctx context.Context) error {
	last, said := map[string]smartDisk{}, ""
	for {
		f := smartFile{Disks: []smartDisk{}}
		if _, err := os.Stat(smartctlPath); err != nil {
			f.Problem = "smartctl is not installed. Install the smartmontools package"
		} else {
			for _, m := range physicalDisks() {
				dev := "/dev/" + m.Device
				args := []string{"--json=c", "-n", "standby,3", "-i", "-H", "-A"}
				d := runSmartctl(ctx, append(args, dev)...)
				if m.Interface == "USB" && d.State == "unavailable" && !d.Asleep {
					// smartctl does not recognise every USB bridge; most speak SAT.
					if x := runSmartctl(ctx, append(args, "-d", "sat", dev)...); x.State != "unavailable" || x.Asleep {
						d = x
					}
				}
				if ctx.Err() != nil {
					return nil
				}
				d = keepAwake(last, m.ID, d, time.Now())
				d.ID, d.Device = m.ID, m.Device
				f.Disks = append(f.Disks, d)
			}
		}
		if f.Problem != said {
			slog.Info("SMART helper", "problem", f.Problem)
			said = f.Problem
		}
		f.At = time.Now().UnixMilli()
		b, err := json.Marshal(f)
		if err != nil {
			return err
		}
		tmp := smartPath + ".new"
		if err := os.WriteFile(tmp, b, 0o644); err != nil {
			return err
		}
		if err := os.Rename(tmp, smartPath); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(smartEvery):
		}
	}
}

func readSmart(path string, now time.Time) (f smartFile, problem string) {
	b, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return f, "The disk health helper (sentinel-smart) is not running on this computer"
	}
	if json.NewDecoder(bytes.NewReader(b)).Decode(&f) != nil {
		return smartFile{}, "The disk health helper wrote an unreadable file"
	}
	// A slow round with many disks may take minutes; much longer means it stopped.
	if now.Sub(time.UnixMilli(f.At)) > 15*time.Minute {
		return smartFile{}, "The disk health helper (sentinel-smart) has stopped"
	}
	return f, f.Problem
}

// smart puts the helper's results on the disks of a scan.
func (l *linux) smart(t *topology, now time.Time) map[string]float64 {
	f, problem := readSmart(l.smartFile, now)
	cur := map[string]smartDisk{}
	for _, d := range f.Disks {
		cur[d.ID] = d
	}
	return l.health.merge(l.r, t, cur, "smartctl", problem, now)
}
