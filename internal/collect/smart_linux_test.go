package collect

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"sentinel/internal/model"
)

func TestSmartReachesTheDisks(t *testing.T) {
	p, now := filepath.Join(t.TempDir(), "smart.json"), time.Now()
	l := &linux{r: NewRegistry(), smartFile: p, health: newDiskHealth()}
	scan := func() *topology {
		return &topology{disks: []model.Disk{{ID: "a", Device: "sda", Kind: "hdd", Smart: "unavailable"}, {ID: "b", Device: "sdb", Kind: "hdd", Smart: "unavailable"}}}
	}
	put := func(at time.Time, ds ...smartDisk) {
		b, _ := json.Marshal(smartFile{At: at.UnixMilli(), Disks: ds})
		if err := os.WriteFile(p, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s := scan()
	if l.smart(s, now); s.disks[0].Smart != "unavailable" || s.disks[0].SmartDetail == "" {
		t.Fatalf("without a helper: %+v", s.disks[0])
	}
	good := smartDisk{ID: "a", At: now.UnixMilli(), Temp: new(float64), State: "passed", Hours: new(int64)}
	*good.Temp = 41
	put(now, good, smartDisk{ID: "b", State: "unavailable", Detail: "Asleep", Asleep: true})
	s = scan()
	if temps := l.smart(s, now); temps["a"] != 41 || len(temps) != 1 || s.disks[0].Smart != "passed" || s.disks[1].Smart != "unavailable" {
		t.Fatalf("%v %+v", temps, s.disks)
	}
	// Hours wait for the interval; a change in health does not.
	*good.Hours = 7
	put(now, good)
	s = scan()
	if l.smart(s, now.Add(time.Minute)); *s.disks[0].PowerOnHours != 0 {
		t.Fatal("taken over too early")
	}
	good.State = "failed"
	put(now, good)
	s = scan()
	if l.smart(s, now.Add(2*time.Minute)); s.disks[0].Smart != "failed" {
		t.Fatal("a failure must show at once")
	}
	s = scan()
	if temps := l.smart(s, now.Add(5*time.Minute)); len(temps) != 0 {
		t.Fatal("an old temperature passed as current")
	}
	s = scan()
	if l.smart(s, now.Add(time.Hour)); s.disks[0].Smart != "unavailable" {
		t.Fatal("a stopped helper must not look healthy")
	}
}
