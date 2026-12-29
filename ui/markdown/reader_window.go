package markdown

import (
	"math"
	"slices"
	"sort"
	"strconv"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// flowWindow has no scroll of its own. Its parent sees one continuous
// document, including the space occupied by sections outside the clip.
type flowWindow struct {
	el              ui.Element
	sections        []flowSection
	sizes           *flowSizes
	active, scratch []int
	prefix          []float32
	mountedOrder    []int
	activeKeys      []string
	activeRev       *ui.Signal[uint64]
	mounted         map[int]*nativemd.ViewElement
	selected        flowRange
	initial         ui.Rect
	shownY          float32
	targetY         float32
	placed          bool
	menuPending     bool
	up              bool
}

// setActive takes ownership of next (which must be strictly ascending) and
// reuses string keys across the overlapping index range.
func (f *flowWindow) setActive(next []int) {
	if slices.Equal(f.active, next) {
		return
	}
	oldActive, oldKeys := f.active, f.activeKeys
	keys := make([]string, len(next))
	j := 0
	for i, idx := range next {
		for j < len(oldActive) && oldActive[j] < idx {
			j++
		}
		if j < len(oldActive) && oldActive[j] == idx {
			keys[i] = oldKeys[j]
			j++
		} else {
			keys[i] = strconv.Itoa(idx)
		}
	}
	f.active = next
	f.activeKeys = keys
	if f.activeRev != nil {
		f.activeRev.Set(f.activeRev.Peek() + 1)
	}
}

type flowRange struct{ first, end int }

func (f *flowWindow) height(i int) float32 {
	if h := f.sizes.heights[i]; h != 0 {
		return max(0, h)
	}
	// The tail is always mounted. Reserve just its leading gap until
	// its first measurement. A full section's estimate would push the
	// preceding text out of the window and immediately bring it back.
	if i == len(f.sections)-1 {
		return f.sections[i].gap
	}
	return f.sizes.estimate + f.sections[i].gap
}

// ContentSize includes estimated heights for sections outside the window.
func (f *flowWindow) ContentSize() (float32, float32) {
	f.ensurePrefix()
	return 0, f.prefix[len(f.sections)]
}

func (f *flowWindow) ensurePrefix() {
	if len(f.prefix) == len(f.sections)+1 {
		return
	}
	f.prefix = append(f.prefix[:0], 0)
	for i := range f.sections {
		f.prefix = append(f.prefix, f.prefix[i]+f.height(i))
	}
}

// The first visible section may shrink enough to move past the top of
// the viewport. Stick to its nearer edge through the whole resize,
// including any later layout pass that fits tables at the same width.
func (s *flowSizes) anchorEnd(i int, above, below float32, resizing bool) bool {
	if resizing && s.edge != i && s.edge != i+1 {
		s.edge = i
		if above > below {
			s.edge++
		}
	}
	return s.edge == i+1
}

// Place measures mounted sections and selects the next visible range.
func (f *flowWindow) Place(w, h float32) {
	shown := f.el.Shown()
	if w <= 0 {
		return
	}
	vis := shown
	reading := vis.H > 0 && vis.Y > 0 && vis.Y+vis.H < h-1
	// A virtual list can place the row again before moving it. Until
	// Shown catches up, the measured heights already use the corrected
	// position. Keep the same reading edge across those placements.
	if reading && shown.Y == f.shownY {
		vis.Y = f.targetY
	}
	// Measuring the menu's offscreen sections can move the viewport.
	// Keep the selection targets when our own Reveal or bottom clamp
	// takes effect; a sharp shrink can leave Shown empty until the
	// enclosing scroll view clamps on the same layout pass.
	wantY := min(max(0, f.targetY), max(0, h-shown.H))
	clampingShrink := f.menuPending && shown.H <= 0 && h > 0 && f.targetY >= h
	if !clampingShrink && (shown.H <= 0 || shown.Y != f.shownY && math.Abs(float64(shown.Y-wantY)) > 1) {
		f.menuPending = false
	}
	if !clampingShrink {
		f.shownY = shown.Y
	}
	if vis.H > 0 && vis.Y != f.targetY {
		f.up = vis.Y < f.targetY
	}
	resizing := !f.placed || w != f.sizes.width
	if !reading || !resizing && math.Abs(float64(vis.Y-f.targetY)) > 1 {
		f.sizes.edge = -1
	}
	f.placed = true
	f.sizes.width = w
	var before, y, adjust float32
	measuring := false
	estimate := f.sizes.estimate
	tail := len(f.sections) - 1
	// A batch can move the end by several screens. Until the new tail
	// is measured, the old clip would mount sections that the reader
	// following the end will never see.
	pendingTail := tail >= 0 && f.sizes.heights[tail] == 0
	f.ensurePrefix()
	active := f.scratch[:0]
	f.mountedOrder = f.mountedOrder[:0]
	for i := range f.mounted {
		f.mountedOrder = append(f.mountedOrder, i)
	}
	slices.Sort(f.mountedOrder)
	mounted := f.mountedOrder
	lo, hi := tail, tail
	if vis.H > 0 && !pendingTail {
		lo = sort.Search(len(f.sections), func(i int) bool { return f.prefix[i+1] >= vis.Y-vis.H })
		hi = sort.Search(len(f.sections), func(i int) bool { return f.prefix[i] > vis.Y+2*vis.H })
	}
	changed := false
	for i := 0; i <= tail; i++ {
		// Skip runs outside the clip, preserving mounted and selected rows.
		if !f.menuPending && i >= 2 && i < tail && estimate == f.sizes.estimate && f.initial.Y <= y {
			for len(mounted) > 0 && mounted[0] < i {
				mounted = mounted[1:]
			}
			next := tail
			if len(mounted) > 0 {
				next = min(next, mounted[0])
			}
			if i < hi {
				next = min(next, max(i, lo))
			}
			if i < f.selected.end {
				next = min(next, max(i, f.selected.first))
			}
			if next > i {
				y += f.prefix[next] - before
				before = f.prefix[next]
				i = next - 1
				continue
			}
		}

		unmeasured := f.sizes.heights[i] == 0
		old := f.height(i)
		end := before + old
		view := f.mounted[i]
		// Keep both ends for native Select All. Pin an active selection
		// and its anchor even when a drag scrolls it out of the viewport.
		// A single view already measured its entire prefix. Measure that
		// prefix once on entry to keep the same document coordinate.
		prefix := f.initial.Y > y && unmeasured
		near := vis.H > 0 && end >= vis.Y-vis.H && before <= vis.Y+2*vis.H
		if f.menuPending || i < 2 || i == tail || prefix || i >= f.selected.first && i < f.selected.end ||
			near && (!pendingTail || view != nil) ||
			view != nil && ui.Untrack(view.Element.FocusWithin) {
			active = append(active, i)
		}
		height := old
		if view != nil {
			if _, measured := view.Element.MeasureWithin(w, 1e30); measured >= 0 {
				height = measured
				changed = changed || height != old
				// Zero marks an unmeasured section. A section containing
				// only hidden anchors has a real height of zero.
				f.sizes.heights[i] = measured
				if measured == 0 {
					f.sizes.heights[i] = -1
				}
				// Rewrapping the first sections would move every unmeasured
				// section at once. That correction can exceed the parent's
				// current scroll range and resume following the end.
				if i == 1 && !reading && f.sizes.heights[0] > 0 && measured > f.sections[i].gap {
					estimate = (f.sizes.heights[0] + measured - f.sections[i].gap) / 2
				}
			}
			view.Element.Place(0, y, w, height)
		} else if unmeasured {
			height = estimate + f.sections[i].gap
			measuring = measuring || prefix
		}
		// A fast upward scroll can land inside an unmeasured section.
		// Keep its bottom aligned with the text already on screen.
		if end <= vis.Y || unmeasured && f.up && before < vis.Y {
			adjust += height - old
		} else if reading && before < vis.Y && !unmeasured && f.sections[i].sealed &&
			f.sizes.anchorEnd(i, vis.Y-before, end-vis.Y, resizing) {
			adjust += height - old
		}
		before = end
		y += height
	}
	if changed || f.sizes.estimate != estimate {
		f.prefix = f.prefix[:0]
	}
	f.sizes.estimate = estimate
	if slices.Equal(f.active, active) {
		f.scratch = active
	} else {
		f.scratch = f.active
		f.setActive(active)
	}
	if pendingTail && f.sizes.heights[tail] != 0 && math.Abs(float64(y-h)) < 0.5 {
		// A changed content height normally triggers the next placement.
		f.el.Relayout()
	}
	// Measurements above the reader move the same point on the page.
	// Reveal that corrected slice in the outer scroll container. At the
	// end, let the parent's normal follow policy decide where to land.
	if f.initial.Y > 0 {
		if !measuring {
			f.el.Reveal(f.initial)
			f.initial = ui.Rect{}
		}
	} else if adjust != 0 && reading {
		// Reveal adds a delta relative to the row's current position.
		shown.Y += adjust
		f.el.Reveal(shown)
		vis.Y += adjust
	}
	if !clampingShrink {
		f.targetY = vis.Y
	}
}

func (f *flowWindow) mountAll() {
	if len(f.active) >= len(f.sections) {
		return
	}
	all := make([]int, len(f.sections))
	for i := range all {
		all[i] = i
	}
	f.setActive(all)
}

func (f *flowWindow) bindSelection(c *ui.Context, source *ui.Memo[renderedSource], guards readerActionGuards) {
	copyMarkdown := func(stamp uint64) {
		if f.menuPending && f.el.Valid() {
			f.menuPending = false
			f.el.Relayout()
		}
		if guards.isInactiveNow() || guards.actionStamp() != stamp || !f.el.Valid() {
			return
		}
		text := source.Peek().text
		if parts := selectedTexts(f.el); len(parts) > 0 {
			text = nativemd.CopyMarkdown(parts)
		}
		c.Clipboard().SetData(transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.Text, []byte(text)),
			transfer.Bytes(transfer.Markdown, []byte(text)),
		)))
	}
	f.el.OnShortcut(ui.Cmd|ui.Shift, ui.KeyC, func() { copyMarkdown(guards.actionStamp()) })
	f.el.ContextMenu(func(menu *ui.Menu) {
		// The menu dispatches directly to the native selection owner. Keep
		// its targets mounted until selection, new input or a viewport move.
		f.menuPending = true
		f.el.Relayout()
		menu.EditItems()
		stamp := guards.actionStamp()
		menu.Item(fenceCopyText(c, "copyAsMarkdown")).OnClick(func() { copyMarkdown(stamp) })
	})
	// Selectable wraps an existing menu to focus the selection owner and
	// collapse a selection when the pointer is outside it.
	f.el.Selectable().CopyData(nativemd.CopyData)
	var nextRange, prevRange flowRange
	readers.Watch(func() bool {
		parts := f.el.SelectedTexts()
		if len(parts) == 0 {
			nextRange = flowRange{}
			return nextRange == prevRange
		}
		from, to := parts[0].Element.Bounds().Center().Y, parts[len(parts)-1].Element.Bounds().Center().Y
		r := flowRange{first: len(f.sections)}
		for i, v := range f.mounted {
			b := v.Element.Bounds()
			if b.Y <= to && b.Y+b.H >= from {
				r.first = min(r.first, i)
				r.end = max(r.end, i+1)
			}
		}
		nextRange = r
		return nextRange == prevRange
	}, func() {
		if nextRange.end > 0 {
			f.menuPending = false
		}
		f.selected = nextRange
		f.el.Relayout()
		prevRange = nextRange
	})
	// Native Select All snapshots the currently mounted text nodes. Include
	// the middle before it computes the selection and paints its highlights.
	mount.ObserveInput(f.el, func(ev ui.InputEvent) {
		selectAll := ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyA && ev.Mods == ui.Cmd ||
			ev.Kind == ui.InputCommand && ev.Text == "selectAll"
		if f.menuPending && (ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputKeyDown) {
			f.menuPending = false
			f.el.Relayout()
		}
		// The native text list is cached per frame. A command sharing a
		// frame with an earlier pointer hit may still see the old list.
		if selectAll && c.FocusSelectsText() {
			f.mountAll()
		}
	})
}
