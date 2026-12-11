package status

import (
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
	if len(m.from) == len(m.to) {
		copy(m.from, m.to)
	}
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

func (m *barColorMotion) adopt(segments []BarSegment, targets []s.Color, now time.Time, reduced bool) {
	n := len(segments)
	if n == 0 {
		m.keys = m.keys[:0]
		m.from = m.from[:0]
		m.to = m.to[:0]
		m.initialized = false
		m.started = time.Time{}
		return
	}

	// Fast unchanged path: zero allocations when segment count, keys, and
	// target colors match the committed slice.
	if m.initialized && len(m.keys) == n && len(m.to) == n {
		same := true
		for i, seg := range segments {
			if m.keys[i].id != seg.ID || m.to[i] != targets[i] {
				same = false
				break
			}
		}
		if same {
			if reduced {
				copy(m.from, m.to)
				m.started = time.Time{}
			}
			return
		}
	}

	if !m.initialized || reduced {
		m.keys = fillSegmentKeys(m.keys[:0], segments)
		m.from = append(m.from[:0], targets...)
		m.to = append(m.to[:0], targets...)
		m.initialized = true
		m.started = time.Time{}
		return
	}

	prevProgress := m.progress(now, false)
	prevByKey := make(map[barSegmentKey]s.Color, len(m.keys))
	for i, k := range m.keys {
		prevByKey[k] = m.from[i].Mix(m.to[i], prevProgress)
	}

	newKeys := fillSegmentKeys(make([]barSegmentKey, 0, n), segments)
	newFrom := make([]s.Color, n)
	newTo := make([]s.Color, n)
	changed := false
	for i, k := range newKeys {
		target := targets[i]
		newTo[i] = target
		if old, ok := prevByKey[k]; ok {
			newFrom[i] = old
			if old != target {
				changed = true
			}
		} else {
			newFrom[i] = target
		}
	}

	m.keys = newKeys
	m.from = newFrom
	m.to = newTo
	if changed {
		m.started = now
	} else {
		m.started = time.Time{}
	}
}

func fillSegmentKeys(dst []barSegmentKey, segments []BarSegment) []barSegmentKey {
	seen := make(map[string]int, len(segments))
	for _, seg := range segments {
		occ := seen[seg.ID]
		seen[seg.ID] = occ + 1
		dst = append(dst, barSegmentKey{id: seg.ID, occurrence: occ})
	}
	return dst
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
	lastFilterID BarStatusID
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

func (f *barFilterMotion) set(filterID BarStatusID, now time.Time, reduced bool) float32 {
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
