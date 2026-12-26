package server

import (
	"database/sql"
	"log/slog"
	"math"
	"sync"
	"time"
)

// Three resolutions are kept. Each bucket holds minimum, maximum, sum and
// count, so a short spike survives in every one of them.
var tiers = []int64{10_000, 60_000, 900_000}

type bucketKey struct {
	tier    int
	machine string
	key     string
	t       int64
}
type bucket struct {
	min, max, sum float64
	n             int64
}

func (b *bucket) add(o bucket) {
	if b.n == 0 {
		*b = o
		return
	}
	b.min, b.max = math.Min(b.min, o.min), math.Max(b.max, o.max)
	b.sum += o.sum
	b.n += o.n
}

type history struct {
	db      *store
	mu      sync.Mutex
	pending map[bucketKey]*bucket
	series  map[[2]string]int64
	flushMu sync.Mutex
}

func newHistory(db *store) *history {
	return &history{db: db, pending: map[bucketKey]*bucket{}, series: map[[2]string]int64{}}
}

func (h *history) record(machine string, at int64, values map[string]*float64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for k, v := range values {
		if v == nil {
			continue
		}
		for tier, size := range tiers {
			bk := bucketKey{tier, machine, k, at - at%size}
			b := h.pending[bk]
			if b == nil {
				b = &bucket{}
				h.pending[bk] = b
			}
			b.add(bucket{*v, *v, *v, 1})
		}
	}
}

func (h *history) seriesID(tx *sql.Tx, machine, key string) (int64, error) {
	k := [2]string{machine, key}
	h.mu.Lock()
	id, ok := h.series[k]
	h.mu.Unlock()
	if ok {
		return id, nil
	}
	if _, err := tx.Exec("INSERT INTO series (machine, key) VALUES (?, ?) ON CONFLICT DO NOTHING", machine, key); err != nil {
		return 0, err
	}
	err := tx.QueryRow("SELECT id FROM series WHERE machine = ? AND key = ?", machine, key).Scan(&id)
	return id, err
}

// flush writes everything pending in one transaction. If it fails, the data
// goes back into the queue for the next attempt.
func (h *history) flush() error {
	h.flushMu.Lock()
	defer h.flushMu.Unlock()
	h.mu.Lock()
	batch := h.pending
	h.pending = map[bucketKey]*bucket{}
	h.mu.Unlock()
	ids := map[[2]string]int64{}
	err := func() error {
		if len(batch) == 0 {
			return nil
		}
		tx, err := h.db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		st, err := tx.Prepare(`INSERT INTO history VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO UPDATE SET
			min = min(min, excluded.min), max = max(max, excluded.max), sum = sum + excluded.sum, n = n + excluded.n`)
		if err != nil {
			return err
		}
		for k, b := range batch {
			sk := [2]string{k.machine, k.key}
			id, ok := ids[sk]
			if !ok {
				if id, err = h.seriesID(tx, k.machine, k.key); err != nil {
					return err
				}
				ids[sk] = id
			}
			if _, err := st.Exec(k.tier, id, k.t, b.min, b.max, b.sum, b.n); err != nil {
				return err
			}
		}
		return tx.Commit()
	}()
	h.mu.Lock()
	defer h.mu.Unlock()
	if err != nil {
		for k, b := range batch {
			if p := h.pending[k]; p != nil {
				p.add(*b)
			} else {
				h.pending[k] = b
			}
		}
		return err
	}
	for k, id := range ids {
		h.series[k] = id
	}
	return nil
}

type retention struct {
	RawDays    int `json:"rawDays"`
	MinuteDays int `json:"minuteDays"`
	HourDays   int `json:"hourDays"`
}

func (r retention) days() [3]int { return [3]int{r.RawDays, r.MinuteDays, r.HourDays} }

// prune works series by series, so each delete is a short range on the key.
func (h *history) prune(r retention, now int64) {
	rows, err := h.db.Query("SELECT id FROM series")
	if err != nil {
		slog.Error("history prune", "error", err)
		return
	}
	var ids []int64
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		ids = append(ids, id)
	}
	rows.Close()
	for tier, d := range r.days() {
		for _, id := range ids {
			if _, err := h.db.Exec("DELETE FROM history WHERE tier = ? AND series = ? AND t < ?", tier, id, now-int64(d)*86_400_000); err != nil {
				slog.Error("history prune", "error", err)
				return
			}
		}
	}
	h.db.Exec("DELETE FROM events WHERE at < ?", now-int64(r.HourDays)*86_400_000)
	h.db.Exec("PRAGMA wal_checkpoint(TRUNCATE)")
}

func (h *history) forget(machine string) error {
	h.flushMu.Lock()
	defer h.flushMu.Unlock()
	h.mu.Lock()
	for k := range h.pending {
		if k.machine == machine {
			delete(h.pending, k)
		}
	}
	for k := range h.series {
		if k[0] == machine {
			delete(h.series, k)
		}
	}
	h.mu.Unlock()
	if _, err := h.db.Exec("DELETE FROM history WHERE tier IN (0,1,2) AND series IN (SELECT id FROM series WHERE machine = ?)", machine); err != nil {
		return err
	}
	_, err := h.db.Exec("DELETE FROM series WHERE machine = ?", machine)
	return err
}

type seriesResult struct {
	Min []*float64 `json:"min"`
	Avg []*float64 `json:"avg"`
	Max []*float64 `json:"max"`
}

// pick chooses the finest resolution that is still kept for the whole range
// and does not have to be read in needless detail.
func pick(from, to, now int64, buckets int, r retention) int {
	step := (to - from) / int64(buckets)
	d := r.days()
	for tier := range tiers {
		if now-from > int64(d[tier])*86_400_000 && tier < len(tiers)-1 {
			continue
		}
		if tier < len(tiers)-1 && step >= tiers[tier+1] {
			continue
		}
		return tier
	}
	return len(tiers) - 1
}

// query may return fewer buckets than asked: never narrower than the stored
// resolution, because that would draw gaps where there are none.
func (h *history) query(ids [][2]string, from, to int64, buckets int, r retention, sampleMs int64) ([]int64, []seriesResult, error) {
	tier := pick(from, to, time.Now().UnixMilli(), buckets, r)
	res := tiers[tier]
	if sampleMs*2 > res {
		res = sampleMs * 2
	}
	buckets = int(max(1, min(int64(buckets), (to-from)/res)))
	step := float64(to-from) / float64(buckets)
	times := make([]int64, buckets)
	for i := range times {
		times[i] = from + int64((float64(i)+0.5)*step)
	}
	out := make([]seriesResult, len(ids))
	acc := make([][]bucket, len(ids))
	put := func(s int, t int64, b bucket) {
		i := int(float64(t-from) / step)
		if t < from || t >= to || i < 0 || i >= buckets {
			return
		}
		acc[s][i].add(b)
	}
	want := map[[2]string]int{}
	for s, id := range ids {
		acc[s] = make([]bucket, buckets)
		want[id] = s
	}
	// Hold flushMu so a batch is either still in memory or in the database,
	// never counted in both.
	h.flushMu.Lock()
	defer h.flushMu.Unlock()
	h.mu.Lock()
	for k, b := range h.pending {
		if k.tier == tier {
			if s, ok := want[[2]string{k.machine, k.key}]; ok {
				put(s, k.t, *b)
			}
		}
	}
	h.mu.Unlock()
	for id, s := range want {
		rows, err := h.db.Query(`SELECT t, min, max, sum, n FROM history WHERE tier = ? AND t >= ? AND t < ? AND series =
			(SELECT id FROM series WHERE machine = ? AND key = ?)`, tier, from, to, id[0], id[1])
		if err != nil {
			return nil, nil, err
		}
		for rows.Next() {
			var t int64
			var b bucket
			if err := rows.Scan(&t, &b.min, &b.max, &b.sum, &b.n); err != nil {
				rows.Close()
				return nil, nil, err
			}
			put(s, t, b)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, nil, err
		}
	}
	for s := range ids {
		r := seriesResult{make([]*float64, buckets), make([]*float64, buckets), make([]*float64, buckets)}
		for i, b := range acc[s] {
			if b.n > 0 {
				avg := b.sum / float64(b.n)
				lo, hi := b.min, b.max
				r.Min[i], r.Avg[i], r.Max[i] = &lo, &avg, &hi
			}
		}
		out[s] = r
	}
	return times, out, nil
}

// dayStats returns the last 24 hours' minimum, average and maximum.
func (h *history) dayStats(now int64) (map[[2]string][3]float64, error) {
	rows, err := h.db.Query(`SELECT s.machine, s.key, min(h.min), sum(h.sum)/sum(h.n), max(h.max)
		FROM series s JOIN history h ON h.tier = 1 AND h.series = s.id AND h.t >= ? GROUP BY s.id`, now-86_400_000)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[[2]string][3]float64{}
	for rows.Next() {
		var k [2]string
		var v [3]float64
		if err := rows.Scan(&k[0], &k[1], &v[0], &v[1], &v[2]); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}
