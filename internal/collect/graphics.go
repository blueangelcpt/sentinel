package collect

import (
	"strings"
	"time"
)

// gpuEngine is one part of a graphics adapter as Windows lists them.
type gpuEngine struct {
	kind uint32 // DXGK_ENGINE_TYPE
	name string
}

// key is the reading an engine has of its own, or "" if it only counts towards
// the overall load.
func (e gpuEngine) key() string {
	switch {
	case e.kind == 2:
		return "dec"
	case e.kind == 3:
		return "enc"
	case strings.HasPrefix(strings.ToLower(e.name), "compute"):
		return "compute"
	}
	return ""
}

// engineLoads turns two readings of the engines' running times, in units of
// 100 ns, into percentages. An adapter is as busy as its busiest engine, which
// is also how Task Manager counts. Nothing is said when a counter went back.
func engineLoads(engines []gpuEngine, before, after []uint64, elapsed time.Duration) map[string]float64 {
	if len(before) != len(engines) || len(after) != len(engines) || elapsed <= 0 {
		return nil
	}
	out := map[string]float64{}
	for i, e := range engines {
		if after[i] < before[i] {
			return nil
		}
		v := min(100, float64(after[i]-before[i])*100/float64(elapsed/100))
		out["util"] = max(out["util"], v)
		if k := e.key(); k != "" {
			out[k] = max(out[k], v)
		}
	}
	return out
}
