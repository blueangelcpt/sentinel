package server

import (
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"

	"sentinel/internal/model"
)

// Thirty machines with 150 sensors each, ten minutes of 2 s reports, fed as
// fast as possible. Run with SENTINEL_LOAD=1.
func TestLoad(t *testing.T) {
	if os.Getenv("SENTINEL_LOAD") == "" {
		t.Skip("set SENTINEL_LOAD=1")
	}
	r := newRig(t)
	inv := &model.Inventory{Name: "sim", OS: "linux"}
	for i := range 150 {
		inv.Sensors = append(inv.Sensors, model.Sensor{Key: fmt.Sprintf("core.%d.temp", i), Component: "processor", Quantity: "temperature", LimitClass: "cpu", Availability: "ok"})
	}
	const machines, rounds = 30, 300
	r.s.mu.Lock()
	for m := range machines {
		r.s.admit(fmt.Sprintf("sim-%016d", m), "x")
	}
	r.s.mu.Unlock()
	begin := time.Now()
	var worst, flushed time.Duration
	for n := range rounds {
		at := begin.Add(time.Duration(n-rounds) * 2 * time.Second)
		for m := range machines {
			vals := map[string]*float64{}
			for i := range 150 {
				vals[fmt.Sprintf("core.%d.temp", i)] = ptr(40 + float64((n*7+i*3+m)%30))
			}
			q := &model.Report{Boot: "b", Seq: uint64(n + 1), Values: vals}
			if n == 0 {
				c := *inv
				q.Inventory = &c
			}
			t0 := time.Now()
			r.s.mu.Lock()
			r.s.ingest(r.s.machines[fmt.Sprintf("sim-%016d", m)], q, "10.0.0.1", at)
			r.s.mu.Unlock()
			worst = max(worst, time.Since(t0))
		}
		if n%15 == 14 {
			t0 := time.Now()
			if err := r.s.hist.flush(); err != nil {
				t.Fatal(err)
			}
			flushed = max(flushed, time.Since(t0))
		}
	}
	took := time.Since(begin)
	var rows, pages, size, sum int64
	r.s.db.QueryRow("SELECT count(*) FROM history").Scan(&rows)
	r.s.db.QueryRow("SELECT sum(n) FROM history WHERE tier = 0").Scan(&sum)
	r.s.db.QueryRow("PRAGMA page_count").Scan(&pages)
	r.s.db.QueryRow("PRAGMA page_size").Scan(&size)
	if sum != machines*rounds*150 {
		t.Fatalf("readings lost: %d", sum)
	}
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	t.Logf("10 min of 30 machines took %v (%.0fx real time); slowest report %v, slowest save %v; %d rows, %d MB on disk, heap %d MB",
		took.Round(time.Millisecond), 600/took.Seconds(), worst, flushed, rows, pages*size>>20, ms.HeapAlloc>>20)
}
