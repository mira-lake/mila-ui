package picker

import (
	"maps"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	passiveOutlineStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.ZIndex(10),
	)
)

func mapOpt(static map[string]string, fn func() map[string]string) (read func() map[string]string, dyn bool) {
	if fn != nil {
		m := ui.NewMemoFunc(func() map[string]string {
			raw := fn()
			if len(raw) == 0 {
				return nil
			}
			return maps.Clone(raw)
		}, maps.Equal)
		return m.Get, true
	}
	if len(static) == 0 {
		return func() map[string]string { return nil }, false
	}
	cp := maps.Clone(static)
	return func() map[string]string { return cp }, false
}

// cloneTreeNodes copies a caller-owned tree iteratively in preorder, tracking
// visited physical node pointers so self-cycles, mutual cycles, empty-ID cycles,
// and shared DAG subtrees terminate in O(unique physical nodes) without
// recursion while preserving empty-ID descendants for closed-state label lookup.
func cloneTreeNodes(nodes []TreeSelectNode) []TreeSelectNode {
	if len(nodes) == 0 {
		return nil
	}
	type frame struct {
		src     []TreeSelectNode
		cursor  int
		dst     []TreeSelectNode
		written int
		target  *[]TreeSelectNode
	}
	var rootOut []TreeSelectNode
	var stackBuf [16]frame
	stack := append(stackBuf[:0], frame{
		src:    nodes,
		dst:    make([]TreeSelectNode, len(nodes)),
		target: &rootOut,
	})
	visited := make(map[*TreeSelectNode]struct{}, len(nodes))

	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.cursor >= len(top.src) {
			if top.written == 0 {
				*top.target = nil
			} else {
				*top.target = top.dst[:top.written]
			}
			stack = stack[:len(stack)-1]
			continue
		}
		raw := &top.src[top.cursor]
		top.cursor++
		if _, seen := visited[raw]; seen {
			continue
		}
		visited[raw] = struct{}{}

		idx := top.written
		top.written++
		top.dst[idx] = *raw
		top.dst[idx].Children = nil

		if len(raw.Children) > 0 {
			stack = append(stack, frame{
				src:    raw.Children,
				dst:    make([]TreeSelectNode, len(raw.Children)),
				target: &top.dst[idx].Children,
			})
		}
	}
	return rootOut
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

func selectOptionsEqual(a, b []SelectOption) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func searchOptionsEqual(a, b []SearchOption) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

type selectSnapshot struct {
	list []SelectOption
	byID map[string]int
	gen  uint64
}

func newSelectSnapshotMemo[V ui.ListValue[SelectOption]](choices V) (*ui.Memo[selectSnapshot], func() []SelectOption) {
	readRaw := readers.ListOf[SelectOption](choices).Getter()
	var gen uint64
	m := ui.NewMemoFunc(func() selectSnapshot {
		raw := readRaw()
		gen++
		if len(raw) == 0 {
			return selectSnapshot{gen: gen}
		}
		cp := slices.Clone(raw)
		byID := make(map[string]int, len(cp))
		for i, ch := range cp {
			if ch.ID == "" {
				continue
			}
			if _, exists := byID[ch.ID]; !exists {
				byID[ch.ID] = i
			}
		}
		return selectSnapshot{list: cp, byID: byID, gen: gen}
	}, func(a, b selectSnapshot) bool {
		return selectOptionsEqual(a.list, b.list)
	})
	return m, readRaw
}

type searchSnapshot struct {
	list []SearchOption
	byID map[string]int
	gen  uint64
}

func newSearchSnapshotMemo[V ui.ListValue[SearchOption]](options V) (*ui.Memo[searchSnapshot], func() []SearchOption) {
	readRaw := readers.ListOf[SearchOption](options).Getter()
	var gen uint64
	m := ui.NewMemoFunc(func() searchSnapshot {
		raw := readRaw()
		gen++
		if len(raw) == 0 {
			return searchSnapshot{gen: gen}
		}
		cp := slices.Clone(raw)
		byID := make(map[string]int, len(cp))
		for i, opt := range cp {
			if opt.ID == "" {
				continue
			}
			if _, exists := byID[opt.ID]; !exists {
				byID[opt.ID] = i
			}
		}
		return searchSnapshot{list: cp, byID: byID, gen: gen}
	}, func(a, b searchSnapshot) bool {
		return searchOptionsEqual(a.list, b.list)
	})
	return m, readRaw
}

type treeSnapshot struct {
	nodes []TreeSelectNode
	gen   uint64
}

func newTreeSnapshotMemo[V ui.ListValue[TreeSelectNode]](nodes V) (*ui.Memo[treeSnapshot], func() []TreeSelectNode) {
	readRaw := readers.ListOf[TreeSelectNode](nodes).Getter()
	var gen uint64
	m := ui.NewMemoFunc(func() treeSnapshot {
		raw := readRaw()
		gen++
		if len(raw) == 0 {
			return treeSnapshot{gen: gen}
		}
		return treeSnapshot{nodes: cloneTreeNodes(raw), gen: gen}
	}, func(a, b treeSnapshot) bool {
		return treeNodesEqual(a.nodes, b.nodes)
	})
	return m, readRaw
}

// themeSampleSync coalesces paint-time native ui.Themed(signal) samples into at
// most one queued post per drain, so reversing sequences (base -> override -> base)
// never commit a stale override after returning to the base theme.
type themeSampleSync struct {
	override   *ui.Signal[*ui.Theme]
	pending    *ui.Theme
	hasPending bool
	postQueued bool
}

func newThemeSampleSync() themeSampleSync {
	return themeSampleSync{
		override: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
	}
}

func (ts *themeSampleSync) sample(nt *ui.Theme, baseTok *theme.Tokens, post func(func()), alive *bool) {
	var want *ui.Theme
	if nt != nil && (baseTok == nil || baseTok.Native == nil || *nt != *baseTok.Native) {
		cp := *nt
		want = &cp
	}
	cur := ts.override.Peek()
	if ts.hasPending {
		cur = ts.pending
	}
	if paintutil.SameTheme(cur, want) {
		return
	}
	ts.pending = want
	ts.hasPending = true
	if !ts.postQueued {
		ts.postQueued = true
		post(func() {
			ts.postQueued = false
			if alive != nil && !*alive {
				return
			}
			latest := ts.pending
			ts.hasPending = false
			if !paintutil.SameTheme(ts.override.Peek(), latest) {
				ts.override.Set(latest)
			}
		})
	}
}

// disabledSentinel mounts a non-focusable, zero-size passive box inside host
// whose :disabled style applies a singular 3D projection. Querying
// WindowToLocal(0, 0) checks host/ancestor Disabled synchronously after
// ui.Flush() with zero focus, blur, Space, hover, layout, or frame side effects.
type disabledSentinel struct {
	host ui.Element
	el   ui.Element
}

func attachDisabledSentinel(host ui.Element) disabledSentinel {
	if !host.Valid() {
		return disabledSentinel{}
	}
	var el ui.Element
	func() {
		defer func() { _ = recover() }()
		host.Children(func() {
			el = ui.Box().
				Style(
					s.Position(s.Absolute),
					s.Top(0),
					s.Left(0),
					s.Width(0),
					s.Height(0),
					s.Disabled(s.Pose(s.Transform{Perspective: 100, RotateY: 90})),
				).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				DimDisabled(false)
		})
	}()
	return disabledSentinel{host: host, el: el}
}

func (ds disabledSentinel) isDisabledSync(probe *disabledProbe) bool {
	ui.Flush()
	if ds.el.Valid() {
		_, _, sentOK := ds.el.WindowToLocal(0, 0)
		if !sentOK {
			if !ds.host.Valid() {
				return true
			}
			_, _, hostOK := ds.host.WindowToLocal(0, 0)
			if hostOK {
				return true
			}
			return probe != nil && probe.Peek()
		}
		return false
	}
	return probe != nil && probe.Peek()
}

// disabledProbe tracks inherited or caller-chained native Disabled state and
// dynamic native ui.Themed(signal) overrides on a host element through one
// passive child canvas without touching host Draw or DrawOver slots, paired
// with a zero-focus singular-transform sentinel for zero-frame synchronous
// disabled checks across overlay layers.
//
// Draw only snapshots the painted state and schedules a deduplicated c.Post
// for reactive signal updates so sibling subtrees are never mutated mid-paint.
type disabledProbe struct {
	c             *ui.Context
	probeBox      ui.Element
	sentinel      disabledSentinel
	disabled      bool
	lastNotified  bool
	postQueued    bool
	disabledEdges uint64
	disSig        *ui.Signal[bool]
	baseTokens    ui.Reader[*theme.Tokens]
	themeSync     themeSampleSync
	alive         bool
}

func attachDisabledProbe(host, sentinelHost ui.Element, withSignal bool, ownDisabled func() bool, onChange func(bool)) *disabledProbe {
	c := ui.Current()
	p := &disabledProbe{
		c:          c,
		baseTokens: theme.TokensOf(),
		themeSync:  newThemeSampleSync(),
		alive:      true,
	}
	if withSignal {
		p.disSig = ui.NewSignal(false).OwnedWrite()
	}
	if sentinelHost.Valid() {
		p.sentinel = attachDisabledSentinel(sentinelHost)
	} else if host.Valid() {
		p.sentinel = attachDisabledSentinel(host)
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() { p.alive = false })
	probeBox, ok := paintutil.PassiveCanvas(host, paintutil.ProbeStyle)
	if !ok {
		return p
	}
	p.probeBox = probeBox
	probeBox.Draw(func(painter *ui.Painter, _ ui.Rect) {
		if !p.alive {
			return
		}
		p.themeSync.sample(painter.Theme(), p.baseTokens.Peek(), c.Post, &p.alive)

		d := painter.Disabled() && (ownDisabled == nil || !ui.Untrack(ownDisabled))
		if d && !p.disabled {
			p.disabledEdges++
		}
		if d != p.disabled {
			p.disabled = d
			if !p.postQueued {
				p.postQueued = true
				c.Post(func() {
					p.postQueued = false
					if !p.alive {
						return
					}
					latest := p.disabled
					if p.disSig != nil && p.disSig.Peek() != latest {
						p.disSig.Set(latest)
					}
					if latest != p.lastNotified {
						p.lastNotified = latest
						if onChange != nil {
							onChange(latest)
						}
					}
				})
			}
		}
	})
	return p
}

// Tokens returns the token reader for this subtree.
func (p *disabledProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return paintutil.ScopedTokens{Base: p.baseTokens, Override: p.themeSync.override}
}

// Get reads the disabled state and tracks dependencies.
func (p *disabledProbe) Get() bool {
	if p == nil {
		return false
	}
	if p.disSig != nil {
		_ = p.disSig.Get()
	}
	if p.disabled && p.sentinel.el.Valid() {
		if _, _, ok := p.sentinel.el.WindowToLocal(0, 0); ok {
			return false
		}
	}
	return p.disabled
}

// Peek reads the disabled state without subscribing.
func (p *disabledProbe) Peek() bool {
	if p == nil {
		return false
	}
	if p.disabled && p.sentinel.el.Valid() {
		if _, _, ok := p.sentinel.el.WindowToLocal(0, 0); ok {
			return false
		}
	}
	return p.disabled
}

// DisabledEdges returns the generation used to invalidate presses across disabled changes.
func (p *disabledProbe) DisabledEdges() uint64 {
	if p == nil {
		return 0
	}
	return p.disabledEdges
}

// IsDisabledSync checks effective availability at the time of the event.
func (p *disabledProbe) IsDisabledSync() bool {
	if p == nil {
		return false
	}
	return p.sentinel.isDisabledSync(p)
}

// pressReleaseGuard defends an internal component-owned action button or option
// row against same-turn ancestor Disabled(true) between press and release,
// same-release outer-observer disabling, transient ancestor disable/re-enable
// cycles, secondary-button capture transfer onto an unpressed sibling while
// secondary stays held, and focus loss while pressed, without poisoning
// keyboard, accessibility, or rapid touch activations.
type pressReleaseGuard struct {
	c            *ui.Context
	btn          ui.Element
	probe        *disabledProbe
	alive        bool
	primaryDown  bool
	pressed      bool
	pressSeq     uint64
	activeTicket uint64
	fromPointer  bool
	observedUp   bool
	hadFocus     bool
	blocked      bool
	pressedEdges uint64
	isDisabled   func() bool
}

func attachPressReleaseGuard(btn ui.Element, probe *disabledProbe, isDisabled func() bool) *pressReleaseGuard {
	return attachOptionPressGuard(btn, probe, isDisabled, nil)
}

func attachOptionPressGuard(btn ui.Element, probe *disabledProbe, isDisabled func() bool, onPressVisual func(bool)) *pressReleaseGuard {
	c := ui.Current()
	g := &pressReleaseGuard{
		c:          c,
		btn:        btn,
		probe:      probe,
		alive:      true,
		isDisabled: isDisabled,
	}
	if !btn.Valid() {
		return g
	}
	ui.OnCleanup(func() { g.alive = false })

	btn.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				g.primaryDown = true
				g.observedUp = false
				g.blocked = false
			} else {
				g.primaryDown = false
				g.pressed = false
				g.activeTicket = 0
				g.observedUp = false
				g.hadFocus = false
			}
		case ui.InputPointerUp:
			if ev.Button != 0 {
				return
			}
			if !ev.Canceled {
				if !g.primaryDown {
					g.blocked = true
					c.Post(func() {
						if g.alive {
							g.blocked = false
						}
					})
				} else {
					g.observedUp = true
				}
			}
		}
	})

	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				g.pressSeq++
				g.activeTicket = g.pressSeq
				g.primaryDown = true
				g.pressed = true
				g.observedUp = false
				g.hadFocus = ui.Untrack(btn.Focused)
				g.blocked = false
				if g.probe != nil {
					g.pressedEdges = g.probe.DisabledEdges()
				}
				if onPressVisual != nil && (g.isDisabled == nil || !g.isDisabled()) {
					onPressVisual(true)
				}
			} else {
				g.primaryDown = false
				g.pressed = false
				g.activeTicket = 0
				g.observedUp = false
				g.hadFocus = false
				if onPressVisual != nil {
					onPressVisual(false)
				}
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			if onPressVisual != nil {
				onPressVisual(false)
			}
			edgesOK := g.probe == nil || g.pressedEdges == g.probe.DisabledEdges()
			focusOK := !g.hadFocus || ui.Untrack(btn.Focused)
			disNow := (g.probe != nil && g.probe.IsDisabledSync()) || (g.isDisabled != nil && g.isDisabled())
			if !g.primaryDown || !g.pressed || g.activeTicket == 0 || !g.observedUp || !edgesOK || !focusOK || disNow {
				g.blocked = true
				c.Post(func() {
					if g.alive {
						g.blocked = false
					}
				})
			}
			g.primaryDown = false
			g.pressed = false
			g.activeTicket = 0
			g.observedUp = false
			g.hadFocus = false
		case ui.PointerCancel:
			if onPressVisual != nil {
				onPressVisual(false)
			}
			g.primaryDown = false
			g.pressed = false
			g.activeTicket = 0
			g.observedUp = false
			g.hadFocus = false
			g.blocked = false
		}
	})

	btn.OnKey(func(ui.KeyEvent) bool {
		g.blocked = false
		return false
	})

	return g
}

// attachPressReleaseGuardNoPointer defends a clickable composed control without
// overwriting its internal OnPointer handler.
func attachPressReleaseGuardNoPointer(btn ui.Element, probe *disabledProbe, isDisabled func() bool) *pressReleaseGuard {
	c := ui.Current()
	g := &pressReleaseGuard{
		c:          c,
		btn:        btn,
		probe:      probe,
		alive:      true,
		isDisabled: isDisabled,
	}
	if !btn.Valid() {
		return g
	}
	ui.OnCleanup(func() { g.alive = false })

	btn.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				g.primaryDown = true
				g.fromPointer = true
				g.observedUp = false
				g.blocked = false
			} else {
				g.primaryDown = false
				g.fromPointer = false
				g.pressed = false
				g.activeTicket = 0
				g.observedUp = false
				g.hadFocus = false
			}
		case ui.InputPointerUp:
			if ev.Button != 0 {
				return
			}
			if !ev.Canceled {
				if !g.primaryDown {
					g.blocked = true
					c.Post(func() {
						if g.alive {
							g.blocked = false
						}
					})
				} else {
					g.observedUp = true
				}
			}
		}
	})

	btn.OnPress(func(down bool) {
		if down {
			g.pressSeq++
			g.activeTicket = g.pressSeq
			g.pressed = true
			g.hadFocus = ui.Untrack(btn.Focused)
			g.blocked = false
			if g.probe != nil {
				g.pressedEdges = g.probe.DisabledEdges()
			}
			return
		}
		edgesOK := g.probe == nil || g.pressedEdges == g.probe.DisabledEdges()
		focusOK := !g.hadFocus || ui.Untrack(btn.Focused)
		disNow := (g.probe != nil && g.probe.IsDisabledSync()) || (g.isDisabled != nil && g.isDisabled())
		obsOK := !g.fromPointer || (g.primaryDown && g.observedUp)
		if !g.pressed || g.activeTicket == 0 || !obsOK || !edgesOK || !focusOK || disNow {
			g.blocked = true
			c.Post(func() {
				if g.alive {
					g.blocked = false
				}
			})
		}
		g.primaryDown = false
		g.pressed = false
		g.activeTicket = 0
		g.fromPointer = false
		g.observedUp = false
		g.hadFocus = false
	})

	btn.OnKey(func(ui.KeyEvent) bool {
		g.blocked = false
		g.fromPointer = false
		return false
	})

	return g
}

// AllowClick checks whether the current activation can still reach the action.
func (g *pressReleaseGuard) AllowClick() bool {
	if g == nil || !g.alive {
		return false
	}
	ui.Flush()
	if g.blocked {
		g.blocked = false
		return false
	}
	if g.probe != nil && g.probe.IsDisabledSync() {
		return false
	}
	if g.isDisabled != nil && g.isDisabled() {
		return false
	}
	return true
}

func attachMinimalOutline(
	host ui.Element,
	tokens ui.Reader[*theme.Tokens],
	readVariant func() SelectVariant,
	readInvalid func() bool,
	readFocused func() bool,
	readDisabled func() bool,
) {
	canvas, ok := paintutil.PassiveCanvas(host, passiveOutlineStyle)
	if !ok {
		return
	}
	canvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if ui.Untrack(readVariant) != SelectMinimal {
			return
		}
		dis := p.Disabled() || ui.Untrack(readDisabled)
		inv := ui.Untrack(readInvalid)
		foc := ui.Untrack(readFocused) && !dis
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
		p.Border(r, edge, w, tok.Radius.Control)
	})

	type outlineKey struct {
		tok     *theme.Tokens
		variant SelectVariant
		invalid bool
		focused bool
		dis     bool
	}
	initialized := false
	readers.WatchSnapshot(func() outlineKey {
		return outlineKey{
			tok:     tokens.Get(),
			variant: readVariant(),
			invalid: readInvalid(),
			focused: readFocused(),
			dis:     readDisabled(),
		}
	}, func(_, _ outlineKey) {
		if initialized && canvas.Valid() {
			canvas.Repaint()
		}
		initialized = true
	})
}

func attachStrongHighlightBorder(
	row ui.Element,
	tokens ui.Reader[*theme.Tokens],
	readHighlighted func() bool,
	readDisabled func() bool,
	readRadius func() float32,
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
		if !tok.Traits.StrongBorders {
			return
		}
		edge := paintutil.Color(p.Theme(), tok.Focus.Ring)
		p.Border(r, edge, theme.BorderWidthBase, ui.Untrack(readRadius))
	})

	type hlKey struct {
		tok    *theme.Tokens
		hl     bool
		dis    bool
		radius float32
	}
	initialized := false
	readers.WatchSnapshot(func() hlKey {
		return hlKey{
			tok:    tokens.Get(),
			hl:     readHighlighted(),
			dis:    readDisabled(),
			radius: readRadius(),
		}
	}, func(_, _ hlKey) {
		if initialized && canvas.Valid() {
			canvas.Repaint()
		}
		initialized = true
	})
}

func attachOLEDChipBorder(chip ui.Element, tokens ui.Reader[*theme.Tokens]) {
	canvas, ok := paintutil.PassiveCanvas(chip, passiveOutlineStyle)
	if !ok {
		return
	}
	canvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		if !tok.Traits.StrokeElevation {
			return
		}
		edge := paintutil.Color(p.Theme(), tok.Selection.Border)
		p.Border(r, edge, theme.BorderWidthBase, 4)
	})
	initialized := false
	ui.Watch(tokens.Get, func(_, _ *theme.Tokens) {
		if initialized && canvas.Valid() {
			canvas.Repaint()
		}
		initialized = true
	})
}
