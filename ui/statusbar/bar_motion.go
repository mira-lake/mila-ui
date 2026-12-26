package statusbar

import (
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type barSegmentKey struct {
	id         string
	occurrence int
}

type barColorMotion struct {
	initialized bool
	keys        []barSegmentKey
	from        []s.Color
	to          []s.Color
	started     time.Time
}

func (m *barColorMotion) snap() {
	m.from = m.to
	m.started = time.Time{}
}

func (m *barColorMotion) progress(now time.Time, reduced bool) float32 {
	if reduced || !m.initialized || m.started.IsZero() {
		return 1
	}
	elapsed := now.Sub(m.started)
	if elapsed <= 0 {
		return 0
	}
	if elapsed >= theme.DurationNormal {
		return 1
	}
	return ui.EaseOut(float32(elapsed) / float32(theme.DurationNormal))
}

func (m *barColorMotion) adopt(keys []barSegmentKey, targets []s.Color, now time.Time, reduced bool) {
	if len(keys) == 0 {
		*m = barColorMotion{}
		return
	}
	// Prepared keys and targets are immutable. Only an active transition needs
	// a separate slice of source colors.
	if reduced || !m.initialized {
		*m = barColorMotion{initialized: true, keys: keys, from: targets, to: targets}
		return
	}
	sameKeys := slices.Equal(m.keys, keys)
	if sameKeys && slices.Equal(m.to, targets) {
		return
	}
	progress := m.progress(now, false)
	var prev map[barSegmentKey]s.Color
	if !sameKeys {
		prev = make(map[barSegmentKey]s.Color, len(m.keys))
		for i, k := range m.keys {
			prev[k] = m.colorAt(i, progress)
		}
	}
	from := slices.Clone(targets)
	changed := false
	for i, k := range keys {
		var old s.Color
		if sameKeys {
			old = m.colorAt(i, progress)
		} else {
			var ok bool
			old, ok = prev[k]
			if !ok {
				continue
			}
		}
		if old != targets[i] {
			from[i] = old
			changed = true
		}
	}
	m.keys, m.from, m.to = keys, from, targets
	if changed {
		m.started = now
	} else {
		m.snap()
	}
}

func segmentKeys(segments []Segment) ([]barSegmentKey, []bool) {
	keys := make([]barSegmentKey, len(segments))
	counts := make(map[string]int, len(segments))
	for i, seg := range segments {
		keys[i] = barSegmentKey{seg.ID, counts[seg.ID]}
		counts[seg.ID]++
	}
	ambiguous := make([]bool, len(keys))
	for i, key := range keys {
		ambiguous[i] = key.id == "" || counts[key.id] > 1
	}
	return keys, ambiguous
}

func (m *barColorMotion) colorAt(i int, p float32) s.Color {
	if i < 0 || i >= len(m.to) {
		return s.Color{}
	}
	if p >= 1 || i >= len(m.from) {
		return m.to[i]
	}
	return m.from[i].Mix(m.to[i], p)
}

type barFilterMotion struct {
	active       bool
	lastFilterID StatusID
	from         float32
	to           float32
	started      time.Time
}

func (f *barFilterMotion) snap() {
	f.from = f.to
	f.started = time.Time{}
	if !f.active {
		f.lastFilterID = ""
	}
}

func (f *barFilterMotion) set(filterID StatusID, now time.Time, reduced bool) float32 {
	active := filterID != ""
	if active {
		f.lastFilterID = filterID
	}
	target := float32(0)
	if active {
		target = 1
	}
	if reduced {
		f.active = active
		f.from = target
		f.to = target
		f.started = time.Time{}
		if !active {
			f.lastFilterID = ""
		}
		return target
	}
	if f.active != active {
		cur := f.value(now, false)
		f.active = active
		f.from = cur
		f.to = target
		f.started = now
	}
	val := f.value(now, false)
	if !active && val <= 0 {
		f.lastFilterID = ""
	}
	return val
}

func (f *barFilterMotion) value(now time.Time, reduced bool) float32 {
	if reduced || f.started.IsZero() {
		return f.to
	}
	elapsed := now.Sub(f.started)
	if elapsed <= 0 {
		return f.from
	}
	if elapsed >= theme.DurationFast {
		return f.to
	}
	t := ui.EaseOut(float32(elapsed) / float32(theme.DurationFast))
	return f.from + (f.to-f.from)*t
}

func (f *barFilterMotion) animating(now time.Time, reduced bool) bool {
	return !reduced && !f.started.IsZero() && f.from != f.to && now.Sub(f.started) < theme.DurationFast
}
