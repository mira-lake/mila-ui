package quotapool

import (
	"math"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// PoolSource supplies a snapshot or a reactive quota reading.
type PoolSource interface {
	Pool | func() Pool | *ui.Signal[Pool] | *ui.Memo[Pool] | *ui.Async[Pool]
}

// Copy mutable host data at publication. Updates and callbacks can reuse their
// own slices without changing the selected reading partway through an action.
func clonePool(p Pool) Pool {
	if p.Icon != nil {
		icon := *p.Icon
		p.Icon = &icon
	}
	p.Groups = slices.Clone(p.Groups)
	for i := range p.Groups {
		wins := slices.Clone(p.Groups[i].Windows)
		for j, w := range wins {
			if w.Elapsed != nil {
				v := *w.Elapsed
				wins[j].Elapsed = &v
			}
		}
		p.Groups[i].Windows = wins
	}
	return p
}

type footerReader struct {
	src ui.Reader[Pool]
	id  string
}

// Get reads a snapshot of the footer pool and tracks dependencies.
func (r *footerReader) Get() Pool {
	if r.src != nil {
		if p := r.src.Get(); p.ID == r.id {
			return clonePool(p)
		}
	}
	return Pool{}
}

// Peek reads a snapshot of the footer pool without subscribing.
func (r *footerReader) Peek() Pool {
	if r.src != nil {
		if p := r.src.Peek(); p.ID == r.id {
			return clonePool(p)
		}
	}
	return Pool{}
}

func samePool(a, b Pool) bool {
	return a.ID == b.ID && a.Label == b.Label && a.Account == b.Account && a.Updated == b.Updated &&
		sameIcon(a.Icon, b.Icon) && a.Badge == b.Badge && equalNumber(a.Primary, b.Primary) && a.PrimaryUnknown == b.PrimaryUnknown &&
		a.HasSecondary == b.HasSecondary && equalNumber(a.Secondary, b.Secondary) && a.SecondaryUnknown == b.SecondaryUnknown &&
		equalNumber(a.WarnAt, b.WarnAt) && equalNumber(a.DangerAt, b.DangerAt) && a.Color == b.Color &&
		a.SecondaryColor == b.SecondaryColor && a.Active == b.Active && a.Refreshing == b.Refreshing && a.Disabled == b.Disabled &&
		sameGroups(a.Groups, b.Groups)
}

func sameIcon(a, b *ui.SVG) bool {
	return a == b || a != nil && b != nil && *a == *b
}

func sameGroups(a, b []Group) bool {
	// The memo sees the same immutable group slice when a notification
	// reused its previous snapshot. No second traversal is needed.
	if len(a) > 0 && len(a) == len(b) && &a[0] == &b[0] {
		return true
	}
	return slices.EqualFunc(a, b, func(x, y Group) bool {
		return x.ID == y.ID && x.Title == y.Title && x.Subtitle == y.Subtitle && slices.EqualFunc(x.Windows, y.Windows, sameWindow)
	})
}

// A repeated non-finite reading must not invalidate a mounted card.
func equalNumber(a, b float64) bool { return a == b || math.IsNaN(a) && math.IsNaN(b) }

func sameWindow(a, b Window) bool {
	if a.Elapsed != b.Elapsed && (a.Elapsed == nil || b.Elapsed == nil || !equalNumber(*a.Elapsed, *b.Elapsed)) {
		return false
	}
	return a.ID == b.ID && a.Label == b.Label && equalNumber(a.Remaining, b.Remaining) && a.Unknown == b.Unknown &&
		a.ValueText == b.ValueText && a.ValueLabel == b.ValueLabel && a.Detail == b.Detail && a.Meta == b.Meta &&
		a.Color == b.Color && equalNumber(a.WarnAt, b.WarnAt) && equalNumber(a.DangerAt, b.DangerAt)
}

type poolReader struct{ value ui.Reader[*Pool] }

// Get subscribes to the current immutable pool snapshot.
func (r poolReader) Get() Pool { return *r.value.Get() }

// Peek samples the current pool without subscribing.
func (r poolReader) Peek() Pool { return *r.value.Peek() }

func source(v any) ui.Reader[Pool] {
	var read func() Pool
	switch x := v.(type) {
	case Pool:
		snapshot := clonePool(x)
		return poolReader{ui.NewSignal(&snapshot)}
	case func() Pool:
		read = x
	case ui.Reader[Pool]:
		if !readers.IsNil(x) {
			read = x.Get
		}
	}
	if read == nil {
		return poolReader{ui.NewSignal(&Pool{})}
	}
	var published *Pool
	return poolReader{ui.NewMemoFunc(func() *Pool {
		next := read()
		if published == nil || !samePool(*published, next) {
			snapshot := clonePool(next)
			published = &snapshot
		}
		return published
	}, func(a, b *Pool) bool { return a == b })}
}

type railSnapshot struct {
	pools   []Pool
	rows    []metercore.ResolvedRailPool
	keys    []string
	sources map[string]metercore.RailSource
	index   map[metercore.RailSource]int
}

func snapshot(pools []Pool) *railSnapshot {
	snap := &railSnapshot{
		pools:   make([]Pool, len(pools)),
		keys:    make([]string, len(pools)),
		sources: make(map[string]metercore.RailSource, len(pools)),
		index:   make(map[metercore.RailSource]int, len(pools)),
	}
	in := make([]metercore.RailPoolInput, len(pools))
	for i, p := range pools {
		snap.pools[i] = clonePool(p)
		in[i] = metercore.RailPoolInput{ID: p.ID, Disabled: p.Disabled}
	}
	snap.rows, _ = metercore.ResolveRailPools(nil, nil, in)
	for i, row := range snap.rows {
		snap.index[row.Key] = i
		snap.keys[i] = railRowKey(row.Key).String()
		snap.sources[snap.keys[i]] = row.Key
	}
	return snap
}

func railSource(v readers.List[Pool]) ui.Reader[*railSnapshot] {
	if v.Live == nil {
		return ui.NewSignal(snapshot(v.Static))
	}
	read := v.Live
	var published *railSnapshot
	return ui.NewMemo(func() *railSnapshot {
		pools := read()
		if published == nil || !slices.EqualFunc(published.pools, pools, samePool) {
			published = snapshot(pools)
		}
		return published
	})
}

func (sn *railSnapshot) row(k metercore.RailSource) *metercore.ResolvedRailPool {
	if i, ok := sn.index[k]; ok {
		return &sn.rows[i]
	}
	return nil
}

func (sn *railSnapshot) pool(k metercore.RailSource) Pool {
	if i, ok := sn.index[k]; ok {
		return sn.pools[i]
	}
	return Pool{Disabled: true}
}
