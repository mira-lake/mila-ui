package tabs

import (
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"unsafe"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	probeOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.MinWidth(1),
		s.MinHeight(1),
	)
	passiveOverlayStyle = s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
	)
)

func constEmptyString() string { return "" }
func constFalse() bool         { return false }
func constTrue() bool          { return true }

type boolReaderFunc struct {
	get  func() bool
	peek func() bool
}

// Get reads the boolean value and tracks dependencies.
func (r boolReaderFunc) Get() bool { return r.get() }

// Peek reads the boolean value without subscribing.
func (r boolReaderFunc) Peek() bool { return r.peek() }

func isNilReader[T any](r ui.Reader[T]) bool {
	if r == nil {
		return true
	}
	switch x := any(r).(type) {
	case *ui.Signal[T]:
		return x == nil
	case *ui.Memo[T]:
		return x == nil
	case *ui.Async[T]:
		return x == nil
	case boolReaderFunc:
		return x.get == nil || x.peek == nil
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

func closureInstanceID(fn func()) uintptr {
	if fn == nil {
		return 0
	}
	return *(*uintptr)(unsafe.Pointer(&fn))
}

func boolOpt(static bool, fn func() bool) (read func() bool, dyn bool, initial bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	if static {
		return constTrue, false, true
	}
	return constFalse, false, false
}

func stringOpt(static string, fn func() string) (read func() string, dyn bool, initial string) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	if static == "" {
		return constEmptyString, false, ""
	}
	return func() string { return static }, false, static
}

func float32Opt(static float32, fn func() float32) (read func() float32, dyn bool, initial float32) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() float32 { return static }, false, static
}

func variantOpt(static Variant, fn func() Variant) (read func() Variant, dyn bool, initial Variant) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() Variant { return static }, false, static
}

func overflowOpt(static TabOverflowMode, fn func() TabOverflowMode) (read func() TabOverflowMode, dyn bool, initial TabOverflowMode) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() TabOverflowMode { return static }, false, static
}

func colorOpt(static s.Color, fn func() s.Color) (read func() s.Color, dyn bool, initial s.Color) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() s.Color { return static }, false, static
}

func searchOpt(static *TabSearchOptions, fn func() *TabSearchOptions) (read func() *TabSearchOptions, dyn bool, initial *TabSearchOptions) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() *TabSearchOptions { return static }, false, static
}

func signalPtrOpt(static *ui.Signal[string], fn func() *ui.Signal[string]) (read func() *ui.Signal[string], dyn bool, initial *ui.Signal[string]) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() *ui.Signal[string] { return static }, false, static
}

type funcSlot struct {
	fn  func()
	gen uint64
}

func funcOpt(static func(), fn func() func()) (read func() funcSlot, dyn bool, initial funcSlot) {
	if fn != nil {
		var prevFn func()
		var gen uint64
		hasPrev := false
		m := ui.NewMemoFunc(func() funcSlot {
			f := fn()
			if !hasPrev || closureInstanceID(f) != closureInstanceID(prevFn) {
				gen++
				hasPrev = true
			}
			runtime.KeepAlive(prevFn)
			prevFn = f
			return funcSlot{fn: f, gen: gen}
		}, func(a, b funcSlot) bool {
			return a.gen == b.gen && (a.fn == nil) == (b.fn == nil)
		})
		return m.Get, true, m.Peek()
	}
	init := funcSlot{fn: static, gen: 1}
	return func() funcSlot { return init }, false, init
}

func listSource[T any, V ui.ListValue[T]](v V) (read func() []T, dyn bool) {
	switch x := any(v).(type) {
	case []T:
		return func() []T { return x }, false
	case func() []T:
		if x == nil {
			return func() []T { return nil }, false
		}
		return x, true
	case *ui.Signal[[]T]:
		if x == nil {
			return func() []T { return nil }, false
		}
		return x.Get, true
	case *ui.Memo[[]T]:
		if x == nil {
			return func() []T { return nil }, false
		}
		return x.Get, true
	case *ui.Async[[]T]:
		if x == nil {
			return func() []T { return nil }, false
		}
		return x.Get, true
	case ui.Reader[[]T]:
		if isNilReader(x) {
			return func() []T { return nil }, false
		}
		return x.Get, true
	default:
		return func() []T { return nil }, false
	}
}

func tabItemsEqual(a, b []Item) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID ||
			a[i].Label != b[i].Label ||
			a[i].Subtitle != b[i].Subtitle ||
			a[i].Icon != b[i].Icon ||
			a[i].Disabled != b[i].Disabled ||
			a[i].Closable != b[i].Closable ||
			a[i].Attention != b[i].Attention ||
			(a[i].Content == nil) != (b[i].Content == nil) ||
			closureInstanceID(a[i].Content) != closureInstanceID(b[i].Content) {
			return false
		}
	}
	return true
}

func tabSearchEntriesEqual(a, b []TabSearchEntry) bool {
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

type tabRowRef struct {
	key string
	id  string
}

type tabSnapshot struct {
	list       []Item
	rows       []tabRowRef
	byKey      map[string]int
	byID       map[string]int
	contentVer map[string]uint64
	gen        uint64
}

func newTabSnapshotMemo[V ui.ListValue[Item]](items V) (*ui.Memo[tabSnapshot], func() []Item, bool) {
	readRaw, dyn := listSource[Item](items)
	var gen uint64
	var verSeq uint64
	var prevContent map[string]func()
	var prevVer map[string]uint64
	m := ui.NewMemoFunc(func() tabSnapshot {
		raw := readRaw()
		gen++
		if len(raw) == 0 {
			prevContent = nil
			prevVer = nil
			return tabSnapshot{gen: gen}
		}
		cp := slices.Clone(raw)
		rows := make([]tabRowRef, len(cp))
		byKey := make(map[string]int, len(cp))
		byID := make(map[string]int, len(cp))
		nextContent := make(map[string]func(), len(cp))
		nextVer := make(map[string]uint64, len(cp))
		for i, it := range cp {
			var key string
			if it.ID != "" {
				if _, exists := byID[it.ID]; !exists {
					byID[it.ID] = i
					key = "tab:" + it.ID
				} else {
					key = "tabdup:" + strconv.Itoa(i) + ":" + it.ID
				}
			} else {
				key = "tabempty:" + strconv.Itoa(i)
			}
			rows[i] = tabRowRef{key: key, id: it.ID}
			byKey[key] = i
			nextContent[key] = it.Content
			if it.Content == nil {
				nextVer[key] = 0
			} else if prevFn, ok := prevContent[key]; ok && prevFn != nil && closureInstanceID(it.Content) == closureInstanceID(prevFn) {
				nextVer[key] = prevVer[key]
			} else {
				verSeq++
				nextVer[key] = verSeq
			}
		}
		runtime.KeepAlive(prevContent)
		prevContent = nextContent
		prevVer = nextVer
		return tabSnapshot{
			list:       cp,
			rows:       rows,
			byKey:      byKey,
			byID:       byID,
			contentVer: nextVer,
			gen:        gen,
		}
	}, func(a, b tabSnapshot) bool {
		return tabItemsEqual(a.list, b.list)
	})
	return m, readRaw, dyn
}

func combineReduce(local bool, fn func() bool) ui.Reader[bool] {
	if fn != nil {
		m := ui.NewMemo(fn)
		return motion.Reduced(m)
	}
	return motion.Reduced(local)
}

func resolveColor(t *ui.Theme, c s.Color) s.Color {
	if t != nil && c.Themed() {
		return t.Resolve(c)
	}
	return c
}

func resolvePaintTokens(tok *theme.Tokens, native *ui.Theme) *theme.Tokens {
	if native != nil && (tok == nil || tok.Native == nil || *native != *tok.Native) {
		return theme.TokensPtrFor(native)
	}
	if tok != nil {
		return tok
	}
	return theme.Resolve(theme.AppearanceLight, false)
}

type scopedTokensReader struct {
	base     ui.Reader[*theme.Tokens]
	override *ui.Signal[*ui.Theme]
}

// Get reads the nearest theme tokens and tracks dependencies.
func (r scopedTokensReader) Get() *theme.Tokens {
	base := r.base.Get()
	if r.override != nil {
		if ov := r.override.Get(); ov != nil {
			return theme.TokensPtrFor(ov)
		}
	}
	return base
}

// Peek reads the nearest theme tokens without subscribing.
func (r scopedTokensReader) Peek() *theme.Tokens {
	if r.override != nil {
		if ov := r.override.Peek(); ov != nil {
			return theme.TokensPtrFor(ov)
		}
	}
	return r.base.Peek()
}

func tryMountPassiveCanvas(host ui.Element, attr s.Attr) (canvas ui.Element, ok bool) {
	if !host.Valid() {
		return ui.Element{}, false
	}
	defer func() {
		if recover() != nil {
			canvas = ui.Element{}
			ok = false
		}
	}()
	host.Children(func() {
		canvas = ui.Box().
			Style(attr).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})
	return canvas, canvas.Valid()
}

type themeSampleSync struct {
	override   *ui.Signal[*ui.Theme]
	pending    *ui.Theme
	hasPending bool
	postQueued bool
}

func sameThemePtr(a, b *ui.Theme) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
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
	if sameThemePtr(cur, want) {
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
			if !sameThemePtr(ts.override.Peek(), latest) {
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
	baseTokens    ui.Reader[*theme.Tokens]
	themeSync     themeSampleSync
	alive         bool
}

func attachDisabledProbe(host, sentinelHost ui.Element, ownDisabled func() bool, shouldPost func(bool) bool, onChange func(bool)) *disabledProbe {
	c := ui.Current()
	p := &disabledProbe{
		c:          c,
		baseTokens: theme.TokensOf(),
		themeSync:  themeSampleSync{override: ui.NewSignal[*ui.Theme](nil).OwnedWrite()},
		alive:      true,
	}
	if !host.Valid() {
		return p
	}
	ui.OnCleanup(func() { p.alive = false })
	if sentinelHost.Valid() {
		p.sentinel = attachDisabledSentinel(sentinelHost)
	}
	probeBox, ok := tryMountPassiveCanvas(host, probeOverlayStyle)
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
			if shouldPost != nil && !shouldPost(d) {
				if !p.postQueued {
					p.lastNotified = d
				}
				return
			}
			if !p.postQueued {
				p.postQueued = true
				c.Post(func() {
					p.postQueued = false
					if !p.alive {
						return
					}
					latest := p.disabled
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

func (p *disabledProbe) attachSentinel(host ui.Element) {
	if p == nil || !host.Valid() {
		return
	}
	p.sentinel = attachDisabledSentinel(host)
}

// Tokens returns the token reader for this subtree.
func (p *disabledProbe) Tokens() ui.Reader[*theme.Tokens] {
	if p == nil || p.baseTokens == nil {
		return theme.TokensOf()
	}
	return scopedTokensReader{base: p.baseTokens, override: p.themeSync.override}
}

// Get reads the disabled state and tracks dependencies.
func (p *disabledProbe) Get() bool {
	if p == nil {
		return false
	}
	return p.disabled
}

// Peek reads the disabled state without subscribing.
func (p *disabledProbe) Peek() bool {
	if p == nil {
		return false
	}
	return p.disabled
}

// IsDisabledSync checks effective availability at the time of the event.
func (p *disabledProbe) IsDisabledSync() bool {
	if p == nil {
		return false
	}
	return p.sentinel.isDisabledSync(p)
}

// DisabledEdges returns the generation used to invalidate presses across disabled changes.
func (p *disabledProbe) DisabledEdges() uint64 {
	if p == nil {
		return 0
	}
	return p.disabledEdges
}

// pressReleaseGuard defends an internal component-owned action button against
// same-turn ancestor Disabled(true) between press and release, transient
// ancestor disable/re-enable cycles, secondary-button capture transfer onto an
// unpressed sibling button, SelectedID owner swaps while held, and focus loss
// while pressed, without poisoning keyboard, accessibility, or rapid touch
// activations.
type pressReleaseGuard struct {
	c               *ui.Context
	btn             ui.Element
	probe           *disabledProbe
	alive           bool
	primaryDown     bool
	pressed         bool
	pressSeq        uint64
	activeTicket    uint64
	fromPointer     bool
	observedUp      bool
	canceled        bool
	hadFocus        bool
	blocked         bool
	pressedEdges    uint64
	readOwnerGen    func() uint64
	pressedOwnerGen uint64
	spaceDown       bool
	spaceOwnerGen   uint64
	isDisabled      func() bool
}

func (g *pressReleaseGuard) blockNextClick() {
	g.blocked = true
	g.c.Post(func() {
		if g.alive {
			g.blocked = false
		}
	})
}

func attachPressReleaseGuard(btn ui.Element, probe *disabledProbe, isDisabled func() bool) *pressReleaseGuard {
	return attachTabPressReleaseGuard(btn, probe, isDisabled, nil)
}

func attachTabPressReleaseGuard(btn ui.Element, probe *disabledProbe, isDisabled func() bool, readOwnerGen func() uint64) *pressReleaseGuard {
	c := ui.Current()
	g := &pressReleaseGuard{
		c:            c,
		btn:          btn,
		probe:        probe,
		alive:        true,
		readOwnerGen: readOwnerGen,
		isDisabled:   isDisabled,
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
				if g.readOwnerGen != nil {
					g.pressedOwnerGen = g.readOwnerGen()
				}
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
				ownerOK := g.readOwnerGen == nil || g.pressedOwnerGen == g.readOwnerGen()
				if !g.primaryDown || !ownerOK {
					g.blockNextClick()
				} else {
					g.observedUp = true
				}
			}
		case ui.InputKeyDown:
			if ev.Key == ui.KeySpace && ev.Mods == 0 && !ev.Repeat {
				g.spaceDown = true
				if g.readOwnerGen != nil {
					g.spaceOwnerGen = g.readOwnerGen()
				}
			}
		case ui.InputKeyUp:
			if ev.Key == ui.KeySpace && g.spaceDown {
				if g.readOwnerGen != nil && g.spaceOwnerGen != g.readOwnerGen() {
					g.blockNextClick()
				}
				g.spaceDown = false
			}
		}
	})

	if g.readOwnerGen != nil {
		ui.Watch(btn.Focused, func(on, _ bool) {
			if !on {
				g.spaceDown = false
			}
		})
	}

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
				if g.readOwnerGen != nil {
					g.pressedOwnerGen = g.readOwnerGen()
				}
				if g.probe != nil {
					g.pressedEdges = g.probe.DisabledEdges()
				}
			} else {
				g.primaryDown = false
				g.pressed = false
				g.activeTicket = 0
				g.observedUp = false
				g.hadFocus = false
			}
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			edgesOK := g.probe == nil || g.pressedEdges == g.probe.DisabledEdges()
			focusOK := !g.hadFocus || ui.Untrack(btn.Focused)
			ownerOK := g.readOwnerGen == nil || g.pressedOwnerGen == g.readOwnerGen()
			disNow := (g.probe != nil && g.probe.IsDisabledSync()) || (g.isDisabled != nil && g.isDisabled())
			if !g.primaryDown || !g.pressed || g.activeTicket == 0 || !g.observedUp || !edgesOK || !focusOK || !ownerOK || disNow {
				g.blockNextClick()
			}
			g.primaryDown = false
			g.pressed = false
			g.activeTicket = 0
			g.observedUp = false
			g.hadFocus = false
		case ui.PointerCancel:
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

// attachPressReleaseGuardNoPointer protects a clickable element without
// attaching Element.OnPointer, allowing enclosing scroll containers to pan
// natively under touch gestures (both quick swipes and held pans).
func attachPressReleaseGuardNoPointer(
	btn ui.Element,
	probe *disabledProbe,
	isDisabled func() bool,
	readOwnerGen func() uint64,
	onPressState func(down, canceled bool),
) *pressReleaseGuard {
	c := ui.Current()
	g := &pressReleaseGuard{
		c:            c,
		btn:          btn,
		probe:        probe,
		alive:        true,
		readOwnerGen: readOwnerGen,
		isDisabled:   isDisabled,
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
				g.canceled = false
				g.blocked = false
				if g.readOwnerGen != nil {
					g.pressedOwnerGen = g.readOwnerGen()
				}
			} else {
				g.primaryDown = false
				g.pressed = false
				g.activeTicket = 0
				g.fromPointer = false
				g.observedUp = false
				g.canceled = false
				g.hadFocus = false
			}
		case ui.InputPointerUp:
			if ev.Button != 0 {
				return
			}
			if ev.Canceled {
				g.canceled = true
			} else {
				ownerOK := g.readOwnerGen == nil || g.pressedOwnerGen == g.readOwnerGen()
				if !g.primaryDown || !ownerOK {
					g.blockNextClick()
				} else {
					g.observedUp = true
				}
			}
		case ui.InputKeyDown:
			if ev.Key == ui.KeySpace && ev.Mods == 0 && !ev.Repeat {
				g.spaceDown = true
				if g.readOwnerGen != nil {
					g.spaceOwnerGen = g.readOwnerGen()
				}
			}
		case ui.InputKeyUp:
			if ev.Key == ui.KeySpace && g.spaceDown {
				if g.readOwnerGen != nil && g.spaceOwnerGen != g.readOwnerGen() {
					g.blockNextClick()
				}
				g.spaceDown = false
			}
		}
	})

	if g.readOwnerGen != nil {
		ui.Watch(btn.Focused, func(on, _ bool) {
			if !on {
				g.spaceDown = false
			}
		})
	}

	btn.OnPress(func(down bool) {
		if down {
			g.pressSeq++
			g.activeTicket = g.pressSeq
			g.pressed = true
			g.hadFocus = ui.Untrack(btn.Focused)
			g.blocked = false
			if !g.fromPointer && g.readOwnerGen != nil {
				g.pressedOwnerGen = g.readOwnerGen()
			}
			if g.probe != nil {
				g.pressedEdges = g.probe.DisabledEdges()
			}
			if onPressState != nil {
				onPressState(true, false)
			}
			return
		}
		edgesOK := g.probe == nil || g.pressedEdges == g.probe.DisabledEdges()
		focusOK := !g.hadFocus || ui.Untrack(btn.Focused)
		ownerOK := g.readOwnerGen == nil || g.pressedOwnerGen == g.readOwnerGen()
		disNow := (g.probe != nil && g.probe.IsDisabledSync()) || (g.isDisabled != nil && g.isDisabled())
		obsOK := !g.fromPointer || (g.primaryDown && g.observedUp)
		canceled := g.canceled
		if !g.pressed || g.activeTicket == 0 || !obsOK || !edgesOK || !focusOK || !ownerOK || disNow {
			g.blockNextClick()
		}
		g.primaryDown = false
		g.pressed = false
		g.activeTicket = 0
		g.fromPointer = false
		g.observedUp = false
		g.canceled = false
		g.hadFocus = false
		if onPressState != nil {
			onPressState(false, canceled)
		}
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

func readElementDirection(c *ui.Context, el ui.Element) ui.Direction {
	dir := c.Direction()
	if el.Valid() {
		el.Children(func() {
			dir = ui.Untrack(c.Direction)
		})
	}
	return dir
}

func watchElementDirection(c *ui.Context, el ui.Element) ui.Reader[ui.Direction] {
	initDir := ui.Untrack(func() ui.Direction { return readElementDirection(c, el) })
	dirSig := ui.NewSignal(initDir).OwnedWrite()
	ui.Watch(func() ui.Direction {
		return readElementDirection(c, el)
	}, func(next, _ ui.Direction) {
		dirSig.Set(next)
	})
	return dirSig
}
