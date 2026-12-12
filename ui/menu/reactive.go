package menu

import (
	"reflect"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var uiColorOps = menucore.ColorOps[s.Color]{
	Alpha:         func(c s.Color) uint8 { return c.A },
	Mix:           s.Color.Mix,
	Composite:     theme.Composite,
	Luminance:     theme.RelativeLuminance,
	ContrastRatio: theme.ContrastRatio,
	ContrastPole:  theme.ContrastPole,
	FitInk:        paintutil.FitInk,
	Transparent:   s.Transparent,
}

func isNilReader[T any](r ui.Reader[T]) bool {
	if r == nil {
		return true
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Ptr, reflect.Interface, reflect.Slice, reflect.Map, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

func readBoolReader(r ui.Reader[bool]) bool {
	if isNilReader(r) {
		return false
	}
	return r.Get()
}

func peekBoolReader(r ui.Reader[bool]) bool {
	if isNilReader(r) {
		return false
	}
	return r.Peek()
}

func isWritableBoolReader(r ui.Reader[bool]) bool {
	sig, ok := r.(*ui.Signal[bool])
	return ok && sig != nil
}

func toggleBoolReader(r ui.Reader[bool]) {
	if sig, ok := r.(*ui.Signal[bool]); ok && sig != nil {
		sig.Set(!sig.Peek())
	}
}

type boolReaderFunc struct {
	get  func() bool
	peek func() bool
}

// Get reads the boolean value and tracks dependencies.
func (f boolReaderFunc) Get() bool { return f.get() }

// Peek reads the boolean value without subscribing.
func (f boolReaderFunc) Peek() bool { return f.peek() }

type colorReaderFunc struct {
	get  func() s.Color
	peek func() s.Color
}

// Get reads the current color and tracks dependencies.
func (f colorReaderFunc) Get() s.Color { return f.get() }

// Peek reads the current color without subscribing.
func (f colorReaderFunc) Peek() s.Color { return f.peek() }

func optString(static string, fn func() string) (read func() string, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() string { return static }, false
}

func optBool(static bool, fn func() bool) (read func() bool, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() bool { return static }, false
}

func optFloat32(static float32, fn func() float32) (read func() float32, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() float32 { return static }, false
}

func optPlacement(static Placement, fn func() Placement) (read func() Placement, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() Placement { return static }, false
}

func optTrailingMode(static TrailingIconMode, fn func() TrailingIconMode) (read func() TrailingIconMode, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() TrailingIconMode { return static }, false
}

func optSVG(static *ui.SVG, fn func() *ui.SVG) (read func() *ui.SVG, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() *ui.SVG { return static }, false
}

func optIdentity(static *MenuIdentity, fn func() *MenuIdentity) (read func() *MenuIdentity, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, nil)
		return m.Get, true
	}
	return func() *MenuIdentity { return static }, false
}

func optFooter(static []MenuFooterAction, fn func() []MenuFooterAction) (read func() []MenuFooterAction, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, nil)
		return m.Get, true
	}
	return func() []MenuFooterAction { return static }, false
}

func optActions(static []ActionItem, fn func() []ActionItem) (read func() []ActionItem, dynamic bool) {
	if fn != nil {
		m := ui.NewMemoFunc(fn, nil)
		return m.Get, true
	}
	return func() []ActionItem { return static }, false
}

func optOpenSignal(static *ui.Signal[bool], fn func() *ui.Signal[bool]) (read func() *ui.Signal[bool], dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() *ui.Signal[bool] { return static }, false
}

func optActionState(static *ActionMenuState, fn func() *ActionMenuState) (read func() *ActionMenuState, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() *ActionMenuState { return static }, false
}

func optElement(static ui.Element, fn func() ui.Element) (read func() ui.Element, dynamic bool) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true
	}
	return func() ui.Element { return static }, false
}

func listSource[T any, V ui.ListValue[T]](v V) (read func() []T, dynamic bool) {
	switch x := any(v).(type) {
	case []T:
		return func() []T { return x }, false
	case func() []T:
		if x == nil {
			return func() []T { return nil }, false
		}
		m := ui.NewMemoFunc(x, nil)
		return m.Get, true
	case *ui.Signal[[]T]:
		if x == nil {
			return func() []T { return nil }, false
		}
		m := ui.NewMemoFunc(x.Get, nil)
		return m.Get, true
	case *ui.Memo[[]T]:
		if x == nil {
			return func() []T { return nil }, false
		}
		m := ui.NewMemoFunc(x.Get, nil)
		return m.Get, true
	case *ui.Async[[]T]:
		if x == nil {
			return func() []T { return nil }, false
		}
		m := ui.NewMemoFunc(x.Get, nil)
		return m.Get, true
	default:
		return func() []T { return nil }, false
	}
}

func combineReduce(static bool, fn func() bool) ui.Reader[bool] {
	sys := motion.Reduced(false)
	if fn != nil {
		m := ui.NewMemo(fn)
		return ui.NewMemo(func() bool { return sys.Get() || m.Get() })
	}
	if static {
		return ui.NewSignal(true)
	}
	return sys
}

func nativeThemeMatchesTokens(pt *ui.Theme, tok *theme.Tokens) bool {
	if pt == nil || tok == nil || tok.Native == nil {
		return false
	}
	a, b := *pt, *tok.Native
	a.DisableAutoDimming = b.DisableAutoDimming
	if !a.BorderStrong.IsSet() {
		a.BorderStrong = b.BorderStrong
	}
	return a == b
}

func resolvePaintTokens(pt *ui.Theme, tok *theme.Tokens) *theme.Tokens {
	if pt != nil && (tok == nil || !nativeThemeMatchesTokens(pt, tok)) {
		return theme.TokensPtrFor(pt)
	}
	if tok != nil {
		return tok
	}
	return theme.TokensPtrFor(pt)
}

func resolveColor(tok *theme.Tokens, col s.Color) s.Color {
	if col == (s.Color{}) {
		return col
	}
	if tok != nil && tok.Native != nil {
		return tok.Native.Resolve(col)
	}
	return col
}

func resolveColorWithTheme(pt *ui.Theme, tok *theme.Tokens, col s.Color) s.Color {
	if col == (s.Color{}) {
		return col
	}
	if pt != nil {
		return pt.Resolve(col)
	}
	return resolveColor(tok, col)
}

// tryMountChild runs build inside el.Children, returning false only when el is
// invalid or is an SDK leaf text element that forbids child nodes. Unrelated
// panics are re-panicked untouched.
func tryMountChild(el ui.Element, build func()) (ok bool) {
	if !el.Valid() {
		return false
	}
	defer func() {
		if r := recover(); r != nil {
			if msg, isStr := r.(string); isStr && strings.Contains(msg, "not a Text") {
				ok = false
				return
			}
			panic(r)
		}
	}()
	el.Children(build)
	return true
}

// tryMountDisposableCatcher mounts an inert full-inset input catcher inside
// target that owns a disposable ContextMenuBase binding without overwriting
// target's own onMenu slot. OnCleanup calls catcher.Remove(), synchronously
// removing the catcher node from target so retired targets revert cleanly to
// their own host interactions.
func tryMountDisposableCatcher(target ui.Element, passThrough ui.Reader[bool]) (catcher ui.Element, ok bool) {
	ok = tryMountChild(target, func() {
		catcher = ui.Box().
			Style(s.Position(s.Absolute), s.Insets(0), s.ZIndex(1<<20)).
			PassThrough(passThrough.Get).
			AccessHidden(true).
			DimDisabled(false)
	})
	if !ok || !catcher.Valid() {
		return ui.Element{}, false
	}
	ui.OnCleanup(func() {
		catcher.Remove()
	})
	return catcher, true
}

type hostProbe struct {
	c            *ui.Context
	tokensBase   ui.Reader[*theme.Tokens]
	overrideSig  *ui.Signal[*ui.Theme]
	disSig       *ui.Signal[bool]
	syncDisProbe ui.Element
	mounted      bool
	disabled     bool
	lastNotified bool
	alive        bool
	postGen      uint64
	pending      bool
	latestDis    bool
	latestHasOv  bool
	latestOv     ui.Theme
	onDisabled   func(bool)
}

func attachHostProbe(el ui.Element, withDisabledSig bool, onDisabled func(bool)) *hostProbe {
	c := ui.Current()
	base := theme.TokensOf()
	p := &hostProbe{
		c:           c,
		tokensBase:  base,
		overrideSig: ui.NewSignal[*ui.Theme](nil).OwnedWrite(),
		alive:       true,
		onDisabled:  onDisabled,
	}
	if withDisabledSig {
		p.disSig = ui.NewSignal(false).OwnedWrite()
	}
	var paintProbe ui.Element
	ui.OnCleanup(func() {
		p.alive = false
		p.postGen++
		p.syncDisProbe.Remove()
		paintProbe.Remove()
	})
	if !el.Valid() {
		return p
	}
	p.mounted = tryMountChild(el, func() {
		// A hit predicate keeps both probes inert without refreshing hover
		// during a dynamic replacement under a stationary pointer.
		// Zero-focus singular-transform disabled probe allows synchronous
		// own-or-ancestor disabled checks with zero frames via WindowToLocal.
		p.syncDisProbe = ui.Box().
			Style(
				s.Position(s.Absolute),
				s.Width(1),
				s.Height(1),
				s.Disabled(s.Skew(45, 45)),
			).
			HitTest(func(float32, float32, ui.Rect) bool { return false }).
			AccessHidden(true).
			DimDisabled(false)

		paintProbe = ui.Box().
			Style(s.Position(s.Absolute), s.Insets(0), s.MinWidth(1), s.MinHeight(1)).
			HitTest(func(float32, float32, ui.Rect) bool { return false }).
			AccessHidden(true).
			DimDisabled(false).
			Draw(func(pt *ui.Painter, _ ui.Rect) {
				if !p.alive {
					return
				}
				d := pt.Disabled()
				hasOv := false
				var ovVal ui.Theme
				if native := pt.Theme(); native != nil {
					if curBase := p.tokensBase.Peek(); !nativeThemeMatchesTokens(native, curBase) {
						hasOv = true
						ovVal = *native
					}
				}
				p.recordSample(d, hasOv, ovVal, c.Post)
			})
	})
	return p
}

// recordSample stores the latest painted disabled/theme sample and ensures at
// most one queued post is in flight so A->B->B->A sequences coalesce cleanly
// without publishing stale intermediate state and cancel cleanly on unmount.
func (p *hostProbe) recordSample(d bool, hasOv bool, ovVal ui.Theme, enqueue func(func())) {
	if !p.alive {
		return
	}
	p.disabled = d
	p.latestDis = d
	p.latestHasOv = hasOv
	p.latestOv = ovVal

	curOv := p.overrideSig.Peek()
	ovDiff := (hasOv != (curOv != nil)) || (hasOv && *curOv != ovVal)
	disDiff := (p.disSig != nil && d != p.disSig.Peek()) || (p.onDisabled != nil && d != p.lastNotified)
	if (!disDiff && !ovDiff) || p.pending {
		return
	}
	p.pending = true
	gen := p.postGen
	enqueue(func() {
		p.pending = false
		if !p.alive || gen != p.postGen {
			return
		}
		if p.disSig != nil && p.disSig.Peek() != p.latestDis {
			p.disSig.Set(p.latestDis)
		}
		committedOv := p.overrideSig.Peek()
		if p.latestHasOv {
			if committedOv == nil || *committedOv != p.latestOv {
				cp := p.latestOv
				p.overrideSig.Set(&cp)
			}
		} else if committedOv != nil {
			p.overrideSig.Set(nil)
		}
		if p.latestDis != p.lastNotified {
			p.lastNotified = p.latestDis
			if p.onDisabled != nil {
				p.onDisabled(p.latestDis)
			}
		}
	})
}

// Mounted reports whether the host probe is still mounted.
func (p *hostProbe) Mounted() bool {
	return p != nil && p.mounted
}

// SyncDisabled synchronously reports whether the probed element or any ancestor
// is currently disabled without requiring a frame or moving focus.
func (p *hostProbe) SyncDisabled() bool {
	if p == nil {
		return false
	}
	if p.syncDisProbe.Valid() {
		_, _, ok := p.syncDisProbe.WindowToLocal(0, 0)
		return !ok
	}
	return p.disabled
}

// Tokens returns the token reader for this subtree.
func (p *hostProbe) Tokens() ui.Reader[*theme.Tokens] {
	return ui.NewMemo(func() *theme.Tokens {
		base := p.tokensBase.Get()
		if ov := p.overrideSig.Get(); ov != nil {
			return theme.TokensPtrFor(ov)
		}
		return base
	})
}

// Disabled returns the disabled state observed by the host.
func (p *hostProbe) Disabled() ui.Reader[bool] {
	if p.disSig != nil {
		return p.disSig
	}
	return boolReaderFunc{
		get:  func() bool { return p.disabled },
		peek: func() bool { return p.disabled },
	}
}

// PeekDisabled reads the disabled flag without subscribing.
func (p *hostProbe) PeekDisabled() bool {
	return p.disabled
}

func readElementDir(c *ui.Context, el ui.Element) ui.Direction {
	dir := c.Direction()
	if el.Valid() {
		el.Children(func() {
			dir = ui.Untrack(c.Direction)
		})
	}
	return dir
}

func watchElementDir(c *ui.Context, el ui.Element) ui.Reader[ui.Direction] {
	initDir := ui.Untrack(func() ui.Direction { return readElementDir(c, el) })
	dirSig := ui.NewSignal(initDir).OwnedWrite()
	alive := true
	ui.OnCleanup(func() { alive = false })
	ui.Watch(func() ui.Direction {
		return readElementDir(c, el)
	}, func(next, _ ui.Direction) {
		if alive && dirSig.Peek() != next {
			dirSig.Set(next)
		}
	})
	return dirSig
}

func measureTextIn(c *ui.Context, text, font string, size float32, weight s.Weight, features string) float32 {
	if text == "" {
		return 0
	}
	var m textmeasure.Single
	return m.MeasureIn(c, textmeasure.Key{
		Text:     text,
		Font:     font,
		Size:     size,
		Weight:   weight,
		Features: features,
	})
}

func bindLabelOpt(el ui.Element, read func() string, dyn bool) {
	if dyn {
		el.Label(read)
	} else if v := ui.Untrack(read); v != "" {
		el.Label(v)
	}
}

func attachSideClamp(c *ui.Context, panel ui.Element, edgeMargin float32) ui.Reader[float32] {
	dxSig := ui.NewSignal[float32](0).OwnedWrite()
	if !panel.Valid() {
		return dxSig
	}
	alive := true
	pending := false
	var pendingDX float32
	ui.OnCleanup(func() { alive = false })

	panel.Children(func() {
		ui.Box().
			Style(s.Position(s.Absolute), s.Insets(0), s.MinWidth(1), s.MinHeight(1)).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false).
			Draw(func(_ *ui.Painter, _ ui.Rect) {
				if !alive || !panel.Valid() {
					return
				}
				vw := c.Size().Peek().Width
				if vw <= 0 {
					return
				}
				lb := panel.LayoutBounds()
				if lb.W <= 0 {
					return
				}
				margin := edgeMargin
				if margin <= 0 {
					margin = 12
				}
				if 2*margin+lb.W > vw {
					margin = max(float32(0), (vw-lb.W)/2)
				}
				var dx float32
				if lb.X+lb.W > vw-margin {
					dx = (vw - margin) - (lb.X + lb.W)
				}
				if lb.X+dx < margin {
					dx = margin - lb.X
				}
				if dx == dxSig.Peek() {
					return
				}
				pendingDX = dx
				if pending {
					return
				}
				pending = true
				c.Post(func() {
					pending = false
					if alive && dxSig.Peek() != pendingDX {
						dxSig.Set(pendingDX)
					}
				})
			})
	})
	return dxSig
}

// sideClampShift computes the horizontal translation needed to keep a side-attached
// popup (SideRight/SideLeft) inside the window margins on its very first frame,
// mirroring MyGo's layoutLayer side placement before attachSideClamp's post-layout check.
func sideClampShift(vw, margin, gap, w float32, anchor ui.Rect, side ui.Side) float32 {
	if (side != ui.SideRight && side != ui.SideLeft) || vw <= 0 || w <= 0 || anchor.W <= 0 {
		return 0
	}
	if margin <= 0 {
		margin = 12
	}
	right := vw - margin - (anchor.X + anchor.W + gap)
	left := anchor.X - gap - margin
	if side == ui.SideRight && w > right && left > right {
		side = ui.SideLeft
	} else if side == ui.SideLeft && w > left && right > left {
		side = ui.SideRight
	}
	x := anchor.X + anchor.W + gap
	if side == ui.SideLeft {
		x = anchor.X - gap - w
	}
	effMargin := margin
	if 2*effMargin+w > vw {
		effMargin = max(float32(0), (vw-w)/2)
	}
	var dx float32
	if x+w > vw-effMargin {
		dx = (vw - effMargin) - (x + w)
	}
	if x+dx < effMargin {
		dx = effMargin - x
	}
	return dx
}

// keepFocusWhileDisabled overlays an inert KeepFocus shield on a disabled menu item
// so clicking it never clears keyboard focus out of the open menu panel.
func keepFocusWhileDisabled(dis ui.Reader[bool]) {
	if isNilReader(dis) {
		return
	}
	ui.Box().
		Style(s.Position(s.Absolute), s.Insets(0)).
		PassThrough(func() bool { return !dis.Get() }).
		OnClick(func() {}).
		KeepFocus().
		AccessHidden(true).
		DimDisabled(false)
}

// kbRevealGuard preserves keyboard focus on the item just revealed by a menu
// navigation key when the resulting scroll causes a stationary pointer underneath
// to trigger a hover-focus steal on a different sibling during that same frame's
// pre-paint rehover pass. The guard expires as soon as the frame paints so any
// subsequent real pointer movement moves focus normally.
type kbRevealGuard struct {
	panel    ui.Element
	probe    ui.Element
	armed    bool
	kbTarget ui.Element
}

func attachKBRevealGuard(panel ui.Element) *kbRevealGuard {
	g := &kbRevealGuard{panel: panel}
	if !panel.Valid() {
		return g
	}
	panel.Children(func() {
		g.probe = ui.Box().
			Style(s.Position(s.Absolute), s.Width(1), s.Height(1)).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false).
			Draw(func(_ *ui.Painter, _ ui.Rect) {
				g.armed = false
				g.kbTarget = ui.Element{}
			})
	})
	panel.OnPointerMove(func(_, _ float32) {
		g.armed = false
		g.kbTarget = ui.Element{}
	})
	panel.OnKey(func(k ui.KeyEvent) bool {
		g.kbTarget = ui.Element{}
		switch k.Key {
		case ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown:
			g.armed = k.Mods == 0
		default:
			if k.Mods == 0 && ((k.Key >= ui.KeyA && k.Key <= ui.KeyZ) || (k.Key >= ui.Key0 && k.Key <= ui.Key9)) {
				g.armed = true
			} else {
				g.armed = false
			}
		}
		return false
	})
	return g
}

func (g *kbRevealGuard) watchItem(item ui.Element) {
	if g == nil || !item.Valid() {
		return
	}
	alive := true
	ui.OnCleanup(func() {
		alive = false
		if g.kbTarget == item {
			g.kbTarget = ui.Element{}
		}
	})
	ui.Watch(func() [2]bool {
		return [2]bool{item.Focused(), item.FocusVisible()}
	}, func(cur, prev [2]bool) {
		if !alive {
			return
		}
		if cur[0] && cur[1] && g.armed {
			g.kbTarget = item
			g.armed = false
			if g.probe.Valid() {
				g.probe.Repaint()
			}
			return
		}
		if prev[0] && prev[1] && !cur[0] && !cur[1] && g.kbTarget == item {
			g.kbTarget = ui.Element{}
			if item.Valid() && g.panel.Valid() && ui.Untrack(g.panel.FocusWithin) {
				item.Focus(ui.FocusOptions{PreventScroll: true})
			}
		}
	})
}

// entryPress shares the current press across the menu and its submenus.
// A competing press can transfer capture without canceling the old row.
type entryPress struct {
	active *ui.Signal[bool]
}

func (p *entryPress) bind(item ui.Element, pressed *ui.Signal[bool], click func()) {
	c := ui.Current()
	ui.OnCleanup(func() {
		if p.active == pressed {
			p.active = nil
		}
	})
	suspended := false
	restore := func() {
		if suspended && item.Valid() {
			suspended = false
			item.OnClick(click)
		}
	}
	item.OnClick(click)
	// The next input may arrive before a posted restoration runs.
	item.OnKey(func(ui.KeyEvent) bool {
		restore()
		return false
	})
	item.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			restore()
			if p.active != nil {
				p.active.Set(false)
				p.active = nil
			}
			if ev.Button == 0 {
				p.active = pressed
				pressed.Set(true)
			}
		case ui.PointerCancel, ui.PointerRelease:
			matched := p.active == pressed
			if matched {
				p.active = nil
				pressed.Set(false)
			}
			if ev.Kind == ui.PointerRelease && ev.Button == 0 && !matched {
				// Native selection closes the popup before running OnClick.
				// Remove the click for this release so neither step runs.
				suspended = true
				item.OnClick(nil)
				c.Post(restore)
			}
		}
	})
}
