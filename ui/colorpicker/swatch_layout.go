package colorpicker

import (
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type swatchSnapshot struct {
	rev     uint64
	entries []swatchItemKey
	keys    []string
}

type swatchSlot struct {
	key    swatchItemKey
	rect   ui.Rect
	rowIdx int
}

type swatchRowBand struct {
	top, bottom float32
	first, last int
}

type swatchLayoutSnapshot struct {
	order  []s.Color
	slots  []swatchSlot
	rows   []swatchRowBand
	bounds ui.Rect
}

func (l *swatchLayoutSnapshot) hitTest2D(pt ui.Point, shown ui.Rect) (swatchItemKey, bool) {
	if !shown.Contains(pt) || len(l.slots) == 0 || len(l.rows) == 0 {
		return swatchItemKey{}, false
	}
	if pt.Y < l.bounds.Y-swatchDragVerticalSlop || pt.Y > l.bounds.Y+l.bounds.H+swatchDragVerticalSlop {
		return swatchItemKey{}, false
	}
	bestRow := -1
	bestRowDist := float32(math.Inf(1))
	for i, band := range l.rows {
		if band.bottom <= shown.Y || band.top >= shown.Y+shown.H {
			continue
		}
		cy := (band.top + band.bottom) * 0.5
		d := pt.Y - cy
		if d < 0 {
			d = -d
		}
		if d < bestRowDist {
			bestRowDist = d
			bestRow = i
		}
	}
	if bestRow < 0 {
		return swatchItemKey{}, false
	}
	band := l.rows[bestRow]
	bestSlot := band.first
	bestColDist := float32(math.Inf(1))
	for i := band.first; i <= band.last; i++ {
		r := l.slots[i].rect
		cx := r.X + r.W*0.5
		d := pt.X - cx
		if d < 0 {
			d = -d
		}
		if d < bestColDist {
			bestColDist = d
			bestSlot = i
		}
	}
	return l.slots[bestSlot].key, true
}

func memoizeSwatches(fn func() []s.Color) (func() []s.Color, func()) {
	if fn == nil {
		return func() []s.Color { return nil }, func() {}
	}
	refresh := ui.NewSignal(false).OwnedWrite()
	m := ui.NewMemoFunc(func() *[]s.Color {
		refresh.Get()
		value := slices.Clone(fn())
		return &value
	}, func(a, b *[]s.Color) bool { return slices.Equal(*a, *b) })
	return func() []s.Color { return *m.Get() }, refresh.Notify
}

type swatchStore struct {
	ords                  map[swatchIdentity]int
	keyStrings            map[swatchItemKey]string
	keyByID               map[string]swatchItemKey
	snapRev               uint64
	entriesMemo           *ui.Memo[*swatchSnapshot]
	tileButtons           map[swatchItemKey]ui.Element
	addBtnEl              ui.Element
	row                   ui.Element
	layout                swatchLayoutSnapshot
	lastRowSize           ui.Size
	layoutDirty           bool
	pendingFocus          *swatchFocus
	transferringDragFocus bool
}

func newSwatchStore(readSwatches func() []s.Color) *swatchStore {
	st := &swatchStore{
		ords:        make(map[swatchIdentity]int),
		keyStrings:  make(map[swatchItemKey]string),
		keyByID:     make(map[string]swatchItemKey),
		tileButtons: make(map[swatchItemKey]ui.Element),
		layoutDirty: true,
	}
	st.entriesMemo = ui.NewMemoFunc(func() *swatchSnapshot {
		return st.buildSnapshot(readSwatches())
	}, func(a, b *swatchSnapshot) bool {
		return slices.Equal(a.entries, b.entries)
	})
	return st
}

func (s *swatchStore) buildSnapshot(swatches []s.Color) *swatchSnapshot {
	s.snapRev++
	if len(swatches) == 0 {
		if len(s.keyStrings) > 64 {
			clear(s.keyStrings)
			clear(s.keyByID)
		}
		return &swatchSnapshot{rev: s.snapRev}
	}
	clear(s.ords)
	entries := make([]swatchItemKey, len(swatches))
	keys := make([]string, len(swatches))
	for i, sw := range swatches {
		id := swatchIDFor(sw)
		ord := s.ords[id]
		s.ords[id] = ord + 1
		key := swatchItemKey{id: id, ord: ord}
		entries[i] = key
		ks, ok := s.keyStrings[key]
		if !ok {
			ks = key.String()
			s.keyStrings[key] = ks
			s.keyByID[ks] = key
		}
		keys[i] = ks
	}
	if capLimit := max(64, len(entries)*2); len(s.keyStrings) > capLimit {
		nextStrings := make(map[swatchItemKey]string, len(entries))
		nextByID := make(map[string]swatchItemKey, len(entries))
		for i, key := range entries {
			ks := keys[i]
			nextStrings[key] = ks
			nextByID[ks] = key
		}
		s.keyStrings = nextStrings
		s.keyByID = nextByID
	}
	return &swatchSnapshot{
		rev:     s.snapRev,
		entries: entries,
		keys:    keys,
	}
}

func (s *swatchStore) keyForID(id string) swatchItemKey {
	return s.keyByID[id]
}

func (s *swatchStore) markLayoutDirty() {
	s.layoutDirty = true
}

func (s *swatchStore) refreshLayout(liveSwatches []s.Color, drag *swatchDrag) {
	if !s.row.Valid() {
		return
	}
	rowRect := s.row.LayoutBounds()
	if !finiteRect32(rowRect) || rowRect.W <= 0 || rowRect.H <= 0 {
		return
	}
	snap := s.entriesMemo.Peek()
	slots := s.layout.slots[:0]
	rows := s.layout.rows[:0]
	var minX, minY, maxX, maxY float32
	hasBounds := false

	for _, key := range snap.entries {
		btn, ok := s.tileButtons[key]
		if !ok || !btn.Valid() {
			continue
		}
		b := btn.LayoutBounds()
		if !finiteRect32(b) || b.W <= 0 || b.H <= 0 {
			continue
		}
		lr := ui.Rect{X: b.X - rowRect.X, Y: b.Y - rowRect.Y, W: b.W, H: b.H}
		rowIdx := len(rows) - 1
		if rowIdx < 0 || math.Abs(float64(lr.Y-rows[rowIdx].top)) > float64(swatchSize*0.5) {
			rowIdx = len(rows)
			rows = append(rows, swatchRowBand{
				top:    lr.Y,
				bottom: lr.Y + lr.H,
				first:  len(slots),
				last:   len(slots),
			})
		} else {
			band := &rows[rowIdx]
			if lr.Y < band.top {
				band.top = lr.Y
			}
			if lr.Y+lr.H > band.bottom {
				band.bottom = lr.Y + lr.H
			}
			band.last = len(slots)
		}
		slots = append(slots, swatchSlot{key: key, rect: lr, rowIdx: rowIdx})
		if !hasBounds {
			minX, minY, maxX, maxY = lr.X, lr.Y, lr.X+lr.W, lr.Y+lr.H
			hasBounds = true
		} else {
			minX = min(minX, lr.X)
			minY = min(minY, lr.Y)
			maxX = max(maxX, lr.X+lr.W)
			maxY = max(maxY, lr.Y+lr.H)
		}
	}

	orderChanged := !slices.Equal(s.layout.order, liveSwatches)
	s.layout.order = append(s.layout.order[:0], liveSwatches...)
	s.layout.slots = slots
	s.layout.rows = rows
	if hasBounds {
		s.layout.bounds = ui.Rect{X: minX, Y: minY, W: maxX - minX, H: maxY - minY}
	} else {
		s.layout.bounds = ui.Rect{}
	}
	s.lastRowSize = ui.Size{Width: rowRect.W, Height: rowRect.H}
	s.layoutDirty = false

	if drag != nil && drag.active && orderChanged {
		if drag.source.index(s.layout.order) < 0 {
			drag.cancel(true)
		} else {
			drag.lastTarget = drag.source
		}
	}
}

func (s *swatchStore) applyFocusIfAdopted(
	curSwatches []s.Color,
	drag *swatchDrag,
	editableFn func() bool,
	canMutateFn func() bool,
) {
	f := s.pendingFocus
	if f == nil {
		return
	}
	// A callback or a later adoption can hand focus to another control.
	c := ui.Current()
	within := ui.Untrack(s.row.FocusWithin)
	if !within && (c.FocusInOverlay() || ui.Untrack(c.Root().FocusWithin)) {
		s.pendingFocus = nil
		return
	}
	if !slices.Equal(f.order, curSwatches) {
		return
	}
	s.pendingFocus = nil
	// A removed tile remains valid while animating out. Only removal
	// and filling the last slot retire the source of a focus request.
	if !within && f.kind != swatchRemove && f.kind != swatchAdd {
		return
	}
	if f.kind == swatchDrop && drag != nil && drag.active && f.index >= 0 && f.index < len(curSwatches) {
		drag.source = swatchKeyAt(curSwatches, f.index)
		drag.lastTarget = drag.source
	}
	if !ui.Untrack(editableFn) {
		return
	}
	if f.index == -1 {
		if ui.Untrack(canMutateFn) && s.addBtnEl.Valid() {
			s.addBtnEl.Focus(ui.FocusOptions{PreventScroll: true})
		}
		return
	}
	if f.index >= 0 && f.index < len(curSwatches) {
		targetKey := swatchKeyAt(curSwatches, f.index)
		if btn, ok := s.tileButtons[targetKey]; ok && btn.Valid() {
			if f.kind == swatchDrop && drag != nil && drag.active {
				s.transferringDragFocus = true
			}
			btn.Focus(ui.FocusOptions{PreventScroll: true})
			s.transferringDragFocus = false
		}
	}
}

func (s *swatchStore) dispose() {
	clear(s.tileButtons)
	clear(s.ords)
	clear(s.keyStrings)
	clear(s.keyByID)
	s.addBtnEl = ui.Element{}
	s.row = ui.Element{}
	s.pendingFocus = nil
	s.layout = swatchLayoutSnapshot{}
}
