package picker

import (
	"maps"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pickercore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var passiveOutlineStyle = s.Of(
	s.Position(s.Absolute),
	s.Insets(0),
	s.ZIndex(10),
)

func nilStringMap() map[string]string { return nil }

func mapOpt(fn func() map[string]string) func() map[string]string {
	if fn == nil {
		return nilStringMap
	}
	m := ui.NewMemoFunc(func() map[string]string {
		raw := fn()
		if len(raw) == 0 {
			return nil
		}
		return maps.Clone(raw)
	}, maps.Equal)
	return m.Get
}

// pickerDisabled mirrors effective disabled state (including ancestor chains)
// on a picker host without modifying the returned root's Disabled binding, and
// coordinates capture-phase press tracking on internal child controls.
type pickerDisabled struct {
	gate           *overlay.AvailabilityGate
	c              *ui.Context
	host           ui.Element
	leaf           ui.Element
	size           ui.Reader[ui.Size]
	eff            ui.Reader[bool]
	sentinel       ui.Element
	writable       bool
	alive          bool
	pressedInFrame bool
	pressGen       uint64
	deferredBlur   func()
}

func newPickerDisabled(host ui.Element, writable bool) *pickerDisabled {
	c := ui.Current()
	d := &pickerDisabled{
		c:        c,
		host:     host,
		sentinel: paintutil.DisabledProbe(host),
		writable: writable,
		alive:    true,
	}
	d.gate = overlay.TrackAvailability(host, d, nil)
	if leaf, ok := paintutil.PassiveCanvas(host, paintutil.WatchDisabledStyle); ok {
		d.leaf = leaf
		d.size = leaf.Size()
	} else {
		d.eff = paintutil.EffectiveDisabled(host)
	}
	ui.OnCleanup(func() {
		d.alive = false
		d.host = ui.Element{}
		d.leaf = ui.Element{}
		d.sentinel = ui.Element{}
	})
	return d
}

// Get subscribes to the effective disabled state (true = disabled).
func (d *pickerDisabled) Get() bool {
	if d == nil || !d.writable {
		return true
	}
	if d.size != nil {
		sz := d.size.Get()
		return !d.alive || !d.host.Valid() || !d.leaf.Valid() || sz.Width > 0
	}
	return !d.alive || !d.host.Valid() || d.eff.Get()
}

// Peek samples the effective disabled state without subscribing.
func (d *pickerDisabled) Peek() bool {
	if d == nil || !d.writable {
		return true
	}
	if d.size != nil {
		return !d.alive || !d.host.Valid() || !d.leaf.Valid() || d.size.Peek().Width > 0
	}
	return !d.alive || !d.host.Valid() || d.eff.Peek()
}

// syncNow flushes pending reactive disabled bindings and checks the synchronous
// transform probe so zero-frame ancestor disables block clicks and keys immediately.
func (d *pickerDisabled) syncNow() bool {
	if d == nil || !d.writable {
		return true
	}
	ui.Flush()
	if !d.alive || !d.host.Valid() {
		return true
	}
	if !d.sentinel.Valid() {
		return d.Peek()
	}
	if !paintutil.DisabledNow(d.host, d.sentinel) {
		return false
	}
	// If the host itself has a singular transform, fall back to layout state.
	_, _, ok := d.host.WindowToLocal(0, 0)
	return ok || d.Peek()
}

func (d *pickerDisabled) beginFramePress() uint64 {
	if d == nil {
		return 0
	}
	d.pressGen++
	d.pressedInFrame = true
	return d.pressGen
}

func (d *pickerDisabled) endFramePress(gen uint64) {
	if d == nil || gen == 0 || gen != d.pressGen {
		return
	}
	if d.c != nil {
		d.c.Post(func() {
			if d.alive && d.pressGen == gen {
				d.pressedInFrame = false
				if resume := d.deferredBlur; resume != nil {
					d.deferredBlur = nil
					resume()
				}
			}
		})
	} else {
		d.pressedInFrame = false
	}
}

func (d *pickerDisabled) cancelFramePress(gen uint64) {
	if d == nil || gen == 0 || gen != d.pressGen {
		return
	}
	d.pressedInFrame = false
	if d.deferredBlur != nil {
		d.endFramePress(gen)
	}
}

// deferBlur reconciles focus after the internal press has either activated
// the trigger or released outside it. A closed panel cannot reclaim focus.
func (d *pickerDisabled) deferBlur(panel ui.Element, resume func()) bool {
	if !d.pressedIn() {
		return false
	}
	d.deferredBlur = func() {
		if panel.Valid() && !ui.Untrack(panel.FocusWithin) {
			resume()
		}
	}
	return true
}

func (d *pickerDisabled) trackPress(el ui.Element) {
	if d == nil || !el.Valid() {
		return
	}
	var lastGen uint64
	mount.ObserveInput(el, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			lastGen = d.beginFramePress()
			// Non-clickable container space does not capture PointerRelease, so
			// post a generation-guarded clear; any clickable descendant inside el
			// advances pressGen synchronously after this outermost observer.
			d.endFramePress(lastGen)
		case ui.InputPointerUp:
			d.endFramePress(lastGen)
		}
	})
}

func (d *pickerDisabled) pressedIn() bool {
	return d != nil && d.pressedInFrame
}

// bindPickerClick guards clicks on an internal picker button against
// secondary-button capture steal, mid-press ancestor disabling (zero-frame,
// re-enable resurrection, or same-release outer ObserveInput), and optional
// frame-press tracking without touching the returned picker root's ObserveInput
// slot.
func releaseFramePress(dis *pickerDisabled, gen *uint64) {
	if *gen != 0 {
		g := *gen
		*gen = 0
		dis.endFramePress(g)
	}
}

func bindPickerClick(el ui.Element, dis *pickerDisabled, trackInFrame bool, extraAllow func() bool, onClick func()) {
	if !el.Valid() || onClick == nil {
		return
	}
	if !trackInFrame {
		// Leave touch drags available to the enclosing scroll view.
		blocked := mount.GuardPassiveRelease(el)
		el.OnClick(func() {
			if blocked() {
				return
			}
			if extraAllow != nil && !extraAllow() {
				return
			}
			if dis != nil && dis.syncNow() {
				return
			}
			onClick()
		})
		return
	}
	c := ui.Current()
	alive := true

	var (
		pointerActive   bool
		primaryDown     bool
		awaitingRelease bool
		pressCanceled   bool
		clearPosted     bool
		framePressGen   uint64
	)
	ui.OnCleanup(func() {
		alive = false
		if trackInFrame && dis != nil && framePressGen != 0 {
			dis.cancelFramePress(framePressGen)
			framePressGen = 0
		}
	})
	scheduleClear := func(clearCanceled bool) {
		if clearPosted {
			if clearCanceled {
				c.Post(func() {
					if alive && !awaitingRelease {
						pressCanceled = false
					}
				})
			}
			return
		}
		clearPosted = true
		c.Post(func() {
			clearPosted = false
			if alive && !awaitingRelease {
				pointerActive = false
				primaryDown = false
				if clearCanceled {
					pressCanceled = false
				}
			}
		})
	}
	mount.ObserveInput(el, func(ev ui.InputEvent) {
		if trackInFrame && dis != nil {
			switch ev.Kind {
			case ui.InputPointerDown:
				// Post a generation-guarded release so presses intercepted before
				// OnPointer (such as a context menu) never pin pressedInFrame.
				dis.endFramePress(dis.beginFramePress())
			case ui.InputPointerUp:
				releaseFramePress(dis, &framePressGen)
			}
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				pressCanceled = false
				awaitingRelease = true
			}
		case ui.InputPointerUp:
			if ev.Button == 0 && !ev.Canceled {
				awaitingRelease = false
			}
		case ui.InputKeyDown:
			pressCanceled = false
		}
	})
	el.OnPress(func(down bool) {
		if !down && trackInFrame && dis != nil {
			releaseFramePress(dis, &framePressGen)
		}
		if !down && awaitingRelease {
			pressCanceled = true
			primaryDown = false
			awaitingRelease = false
			scheduleClear(false)
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pointerActive = true
			primaryDown = ev.Button == 0
			pressCanceled = false
			if trackInFrame && dis != nil && ev.Button == 0 {
				framePressGen = dis.beginFramePress()
			}
		case ui.PointerCancel:
			pointerActive = false
			primaryDown = false
			awaitingRelease = false
			pressCanceled = false
			if trackInFrame && dis != nil && framePressGen != 0 {
				gen := framePressGen
				framePressGen = 0
				dis.cancelFramePress(gen)
			}
		case ui.PointerRelease:
			if trackInFrame && dis != nil {
				releaseFramePress(dis, &framePressGen)
			}
			if ev.Button != 0 {
				primaryDown = false
				if !awaitingRelease {
					pointerActive = false
				}
			} else {
				scheduleClear(true)
			}
		}
	})
	el.OnClick(func() {
		if pressCanceled {
			pressCanceled = false
			pointerActive = false
			primaryDown = false
			awaitingRelease = false
			return
		}
		if pointerActive {
			pointerActive = false
			ok := primaryDown && !awaitingRelease
			primaryDown = false
			awaitingRelease = false
			if !ok {
				return
			}
		}
		if extraAllow != nil && !extraAllow() {
			return
		}
		if dis != nil && dis.syncNow() {
			return
		}
		onClick()
	})
}

// cloneTreeNodes copies a caller-owned tree iteratively in preorder, tracking
// visited physical node pointers so self-cycles, mutual cycles, empty-ID cycles,
// and shared DAG subtrees terminate without recursion while preserving empty-ID
// descendants for closed-state label lookup. For V distinct nodes and E child
// entries, traversal takes O(V + E) time and O(V) space, even when child slices
// overlap on the active stack.
func cloneTreeNodes(nodes []TreeSelectNode) []TreeSelectNode {
	if len(nodes) == 0 {
		return nil
	}
	type frame struct {
		src    []TreeSelectNode
		cursor int
		dst    []TreeSelectNode
	}
	var stackBuf [16]frame
	stack := append(stackBuf[:0], frame{src: nodes})
	visited := make(map[*TreeSelectNode]struct{}, len(nodes))
	var completed map[*TreeSelectNode]int
	// Reserve at most twice the longest input slice plus one extra slot per
	// copied node. Nested suffixes would otherwise reserve quadratic space.
	maxSrcLen := len(nodes)
	budget := 2 * maxSrcLen

	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.cursor >= len(top.src) {
			out := top.dst
			if len(out) < len(top.src) {
				// Only overlapping slices need a shortcut for repeated visits.
				// A later slice starting here may extend beyond this prefix.
				if completed == nil {
					completed = make(map[*TreeSelectNode]int)
				}
				base := &top.src[0]
				if len(top.src) > completed[base] {
					completed[base] = len(top.src)
				}
				if len(out) > 0 && len(out)*2 < cap(out) {
					out = slices.Clone(out)
				}
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				return out
			}
			parent := &stack[len(stack)-1]
			parent.dst[len(parent.dst)-1].Children = out
			continue
		}

		i := top.cursor
		raw := &top.src[i]
		top.cursor = i + 1
		if _, seen := visited[raw]; seen {
			if completed != nil {
				if skip := completed[raw]; skip > 1 {
					top.cursor = i + skip
				}
			}
			continue
		}
		visited[raw] = struct{}{}

		if top.dst == nil {
			if len(top.src) > maxSrcLen {
				budget += 2 * (len(top.src) - maxSrcLen)
				maxSrcLen = len(top.src)
			}
			extra := min(len(top.src)-i-1, budget)
			budget -= extra
			top.dst = make([]TreeSelectNode, 0, 1+extra)
		} else {
			budget++
		}
		node := *raw
		node.Children = nil
		top.dst = append(top.dst, node)

		if len(raw.Children) > 0 {
			start := 0
			if completed != nil {
				start = completed[&raw.Children[0]]
				if start >= len(raw.Children) {
					continue
				}
			}
			stack = append(stack, frame{src: raw.Children, cursor: start})
		}
	}
	return nil
}

// treeNodesEqual compares two finite cloned trees iteratively without recursion.
func treeNodesEqual(a, b []TreeSelectNode) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 {
		return true
	}
	type pair struct {
		a      []TreeSelectNode
		b      []TreeSelectNode
		cursor int
	}
	var stackBuf [16]pair
	stack := append(stackBuf[:0], pair{a: a, b: b})
	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.cursor >= len(top.a) {
			stack = stack[:len(stack)-1]
			continue
		}
		i := top.cursor
		top.cursor++
		na, nb := &top.a[i], &top.b[i]
		if na.ID != nb.ID ||
			na.Label != nb.Label ||
			na.Description != nb.Description ||
			na.Icon != nb.Icon ||
			na.Selectable != nb.Selectable ||
			na.Disabled != nb.Disabled ||
			len(na.Children) != len(nb.Children) {
			return false
		}
		if len(na.Children) > 0 {
			stack = append(stack, pair{a: na.Children, b: nb.Children})
		}
	}
	return true
}

type optionSnapshot[T comparable] struct {
	list  []T
	index pickercore.OptionIndex
	gen   uint64
}

type selectSnapshot = optionSnapshot[SelectOption]

func newSelectSnapshotMemo(choices readers.List[SelectOption]) (*ui.Memo[*selectSnapshot], func() []SelectOption) {
	return newOptionSnapshot(choices, func(items []SelectOption) pickercore.OptionCatalog { return selectOptionCatalog(items) })
}

// Keep one immutable list and index across filtering, labels and rows.
// Activation still validates against the host at the time of the event.
func newOptionSnapshot[T comparable](source readers.List[T], catalog func([]T) pickercore.OptionCatalog) (*ui.Memo[*optionSnapshot[T]], func() []T) {
	read := source.Getter()
	var current *optionSnapshot[T]
	var gen uint64
	m := ui.NewMemo(func() *optionSnapshot[T] {
		items := read()
		if current != nil && slices.Equal(current.list, items) {
			return current
		}
		if source.Live != nil {
			items = slices.Clone(items)
		}
		gen++
		current = &optionSnapshot[T]{list: items, index: pickercore.IndexOptions(catalog(items)), gen: gen}
		return current
	})
	return m, read
}

type treeSnapshot struct {
	nodes []TreeSelectNode
	gen   uint64
}

func newTreeSnapshotMemo(nodes readers.List[TreeSelectNode]) (*ui.Memo[*treeSnapshot], func() []TreeSelectNode) {
	if nodes.Live == nil {
		// Rendering and cascade actions must share the same mounted subtree.
		snap := &treeSnapshot{nodes: cloneTreeNodes(nodes.Static), gen: 1}
		return ui.NewMemo(func() *treeSnapshot { return snap }), func() []TreeSelectNode { return snap.nodes }
	}
	readRaw := nodes.Live
	var gen uint64
	m := ui.NewMemoFunc(func() *treeSnapshot {
		raw := readRaw()
		gen++
		if len(raw) == 0 {
			return &treeSnapshot{gen: gen}
		}
		return &treeSnapshot{nodes: cloneTreeNodes(raw), gen: gen}
	}, func(a, b *treeSnapshot) bool {
		return treeNodesEqual(a.nodes, b.nodes)
	})
	return m, readRaw
}

const minimalFlushLeadingOutset float32 = 6

type minimalRepaintSnap struct {
	stamp uint64
	winW  float32
	bits  uint8
}

func minimalRTLWinWidth(isRTL bool, winSize ui.Reader[ui.Size]) float32 {
	if isRTL && winSize != nil {
		return winSize.Get().Width
	}
	return 0
}

func minimalVisualRect(r ui.Rect, winW float32, flushLeading, rtl bool) ui.Rect {
	if !flushLeading {
		return r
	}
	if rtl {
		outset := minimalFlushLeadingOutset
		if winW > 0 {
			outset = min(outset, max(0, winW-(r.X+r.W)))
		}
		r.W += outset
		return r
	}
	outset := min(minimalFlushLeadingOutset, max(0, r.X))
	r.X -= outset
	r.W += outset
	return r
}

func attachMinimalOutline(
	host ui.Element,
	tokens ui.Reader[*theme.Tokens],
	ro *resolvedSelectOpts,
	readFocused func() bool,
	dis *pickerDisabled,
	rtl ui.Reader[bool],
	winSize ui.Reader[ui.Size],
) {
	canvas, ok := paintutil.PassiveCanvas(host, passiveOutlineStyle)
	if !ok {
		return
	}
	canvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
		disNow := p.Disabled() || dis.Peek()
		inv := ui.Untrack(func() bool { return ro.isInvalid() }) && !disNow
		foc := ui.Untrack(readFocused) && !disNow
		if !inv && !foc {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		edge := tok.Focus.Ring
		if inv {
			edge = tok.Focus.InvalidRing
		}
		edge = paintutil.Color(p.Theme(), edge)
		w := max(theme.BorderWidthBase, tok.Focus.Width)
		winW := float32(0)
		if winSize != nil {
			winW = winSize.Peek().Width
		}
		p.Border(minimalVisualRect(r, winW, ro.flushLeading, rtl.Peek()), edge, w, tok.Radius.Control)
	})

	paintutil.RepaintOn(func() any {
		var bits uint8
		if ro.isInvalid() {
			bits |= 1
		}
		if readFocused() {
			bits |= 2
		}
		if dis.Get() {
			bits |= 4
		}
		isRTL := rtl.Get()
		if isRTL {
			bits |= 8
		}
		return minimalRepaintSnap{
			stamp: paintutil.TokenStamp(tokens.Get()),
			winW:  minimalRTLWinWidth(ro.flushLeading && isRTL, winSize),
			bits:  bits,
		}
	}, canvas)
}

func attachStrongHighlightBorder(
	row ui.Element,
	tokens ui.Reader[*theme.Tokens],
	readHighlighted func() bool,
	readDisabled func() bool,
) {
	canvas, ok := paintutil.PassiveCanvas(row, passiveOutlineStyle)
	if !ok {
		return
	}
	canvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if p.Disabled() || ui.Untrack(readDisabled) || !ui.Untrack(readHighlighted) {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		ring, draw := tok.HighlightOutline()
		if !draw {
			return
		}
		edge := paintutil.Color(p.Theme(), ring)
		p.Border(r, edge, theme.BorderWidthBase, tok.Radius.Control)
	})

	type highlightOutlineSnap struct {
		stamp uint64
		bits  uint8
	}
	paintutil.RepaintOn(func() any {
		var bits uint8
		if readHighlighted() {
			bits |= 1
		}
		if readDisabled() {
			bits |= 2
		}
		return highlightOutlineSnap{
			stamp: paintutil.TokenStamp(tokens.Get()),
			bits:  bits,
		}
	}, canvas)
}

func attachOLEDChipBorder(chip ui.Element, tokens ui.Reader[*theme.Tokens]) {
	canvas, ok := paintutil.PassiveCanvas(chip, passiveOutlineStyle)
	if !ok {
		return
	}
	canvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		frame := themerecipe.DividerFrame(tok, tok.Selection.Border)
		if frame.Width <= 0 {
			return
		}
		p.Border(r, paintutil.Color(p.Theme(), frame.Color), frame.Width, tok.Radius.Small)
	})
	initialized := false
	readers.WatchUint64(func() uint64 {
		return paintutil.TokenStamp(tokens.Get())
	}, func(_, _ uint64) {
		if initialized && canvas.Valid() {
			canvas.Repaint()
		}
		initialized = true
	})
}
