package collect

import (
	"testing"
	"time"
)

func TestEngineLoads(t *testing.T) {
	e := []gpuEngine{{1, ""}, {2, ""}, {2, ""}, {0, "Compute 0"}, {6, ""}}
	zero := make([]uint64, 5)
	got := engineLoads(e, zero, []uint64{2_500_000, 1_000_000, 4_000_000, 500_000, 0}, time.Second)
	if got["util"] != 40 || got["dec"] != 40 || got["compute"] != 5 {
		t.Error(got)
	}
	if _, ok := got["enc"]; ok {
		t.Error("an adapter without an encoder engine got a reading for it")
	}
	if v := engineLoads(e, zero, []uint64{20_000_000, 0, 0, 0, 0}, time.Second)["util"]; v != 100 {
		t.Error("over 100%:", v)
	}
	if engineLoads(e, []uint64{9, 0, 0, 0, 0}, zero, time.Second) != nil || engineLoads(e, nil, zero, time.Second) != nil {
		t.Error("a load was made up without two good readings")
	}
}
