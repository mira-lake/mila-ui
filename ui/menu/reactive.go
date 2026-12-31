package menu

import (
	"strings"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func toRGBA8(c s.Color) colorcore.RGBA8 {
	return colorcore.RGBA8{R: c.R, G: c.G, B: c.B, A: c.A}
}

func fromRGBA8(c colorcore.RGBA8) s.Color {
	if c == (colorcore.RGBA8{}) {
		return s.Transparent
	}
	return theme.SRGBA8(c.R, c.G, c.B, c.A)
}

func toggleBoolReader(r ui.Reader[bool]) {
	if sig, ok := r.(*ui.Signal[bool]); ok && sig != nil {
		sig.Set(!sig.Peek())
	}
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
			if msg, isStr := r.(string); isStr && strings.HasPrefix(msg, "ui: elements go inside a RichText, not a Text:") {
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
			Style(s.Position(s.Absolute), s.Insets(0), s.ZIndex(32767)).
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

type sizeDisabledReader struct{ size ui.Reader[ui.Size] }

// Get reports whether the observed probe has non-zero width, indicating disabled state.
func (r sizeDisabledReader) Get() bool { return r.size != nil && r.size.Get().Width > 0 }

// Peek reports whether the observed probe has non-zero width without subscribing.
func (r sizeDisabledReader) Peek() bool { return r.size != nil && r.size.Peek().Width > 0 }

type menuHost struct {
	host      ui.Element
	tokens    ui.Reader[*theme.Tokens]
	effDis    ui.Reader[bool]
	syncProbe ui.Element
}

func observeMenuTarget(el ui.Element, withTheme bool) menuHost {
	var tokens ui.Reader[*theme.Tokens]
	if withTheme {
		tokens = paintutil.ObserveTheme(el)
	}
	probe, ok := paintutil.PassiveLeaf(el, paintutil.WatchDisabledStyle)
	if !ok {
		return menuHost{host: el, tokens: tokens}
	}
	ui.OnCleanup(func() {
		if probe.Valid() {
			probe.Remove()
		}
	})
	return menuHost{
		host:      el,
		tokens:    tokens,
		effDis:    sizeDisabledReader{size: probe.Size()},
		syncProbe: probe,
	}
}

func (h menuHost) disabled() bool {
	if h.effDis == nil {
		return false
	}
	return h.effDis.Get()
}

func (h menuHost) disabledSync() bool {
	if h.syncProbe.Valid() && h.host.Valid() {
		return paintutil.DisabledNow(h.host, h.syncProbe)
	}
	if h.effDis != nil {
		return h.effDis.Peek()
	}
	return false
}

type staticSVGReader struct{ svg *ui.SVG }

// Get returns the static SVG asset.
func (r staticSVGReader) Get() *ui.SVG { return r.svg }

// Peek returns the static SVG asset without subscribing.
func (r staticSVGReader) Peek() *ui.SVG { return r.svg }

func menuHeaderStyle(tokens ui.Reader[*theme.Tokens]) s.Attr {
	return s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		r := theme.NestedRadius(tok.Radius.Panel, theme.BorderWidthBase)
		return s.Of(s.Background(tok.RestingSurface(tok.Surface.Overlay)), s.Radius(r, r, 0, 0))
	})
}

type menuMeasure struct {
	ctx    *ui.Context
	widths textmeasure.Table
}

func measureTextIn(c *menuMeasure, text, font string, size float32, weight s.Weight, features string) float32 {
	if text == "" {
		return 0
	}
	return c.widths.MeasureIn(c.ctx, textmeasure.Key{
		Text:     text,
		Font:     font,
		Size:     size,
		Weight:   weight,
		Features: features,
	})
}

func bindPropLabel(el ui.Element, label prop.Text) {
	if label != nil {
		el.Label(func() string { return label() })
	}
}

func attachSideClamp(c *ui.Context, panel ui.Element, edgeMargin float32, anchor ui.Element, dir ui.Reader[ui.Direction], gap float32) ui.Reader[float32] {
	dxSig := ui.NewSignal[float32](0).OwnedWrite()
	if !panel.Valid() {
		return dxSig
	}
	wc := weak.Make(c)
	alive := true
	pending := false
	var pendingDX float32
	ui.OnCleanup(func() {
		alive = false
		panel = ui.Element{}
	})

	canvas, _ := paintutil.PassiveCanvas(panel, paintutil.ProbeStyle)
	if dir != nil {
		readers.WatchInt(func() int { return int(dir.Get()) }, func(_, _ int) { canvas.Repaint() })
	}
	canvas.Draw(func(_ *ui.Painter, _ ui.Rect) {
		ctx := wc.Value()
		if !alive || ctx == nil || !panel.Valid() {
			return
		}
		vw := ctx.Size().Peek().Width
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
		// Native submenu placement snapshots direction on open. Follow later
		// direction changes without replacing the focused menu or its editor.
		if dir != nil && anchor.Valid() {
			r := anchor.Bounds()
			left, right := r.X-gap-lb.W, r.X+r.W+gap
			if dir.Peek() == ui.RightToLeft && left >= margin {
				dx = left - lb.X
			}
			if dir.Peek() != ui.RightToLeft && right+lb.W <= vw-margin {
				dx = right - lb.X
			}
		}
		if lb.X+dx+lb.W > vw-margin {
			dx = (vw - margin) - (lb.X + lb.W)
		}
		if lb.X+dx < margin {
			dx = margin - lb.X
		}
		pendingDX = dx
		if pending || dx == dxSig.Peek() {
			return
		}
		pending = true
		ctx.Post(func() {
			pending = false
			if alive && dxSig.Peek() != pendingDX {
				dxSig.Set(pendingDX)
			}
		})
	})
	return dxSig
}

// kbRevealGuard preserves keyboard focus on the item just revealed by a menu
// navigation key when the resulting scroll causes a stationary pointer underneath
// to trigger a hover-focus steal on a different sibling during that same frame's
// pre-paint rehover pass. The guard expires as soon as the frame paints so any
// subsequent real pointer movement moves focus normally.
type kbRevealGuard struct {
	reveal    mount.FocusReveal
	order     *ui.Signal[int]
	panel     ui.Element
	parent    *kbRevealGuard
	opener    ui.Element
	frameSize ui.Size
	armed     bool
	kbTarget  ui.Element
}

func attachKBRevealGuard(panel ui.Element, parent *kbRevealGuard, parts *ui.MenuParts) *kbRevealGuard {
	size := ui.Current().Size()
	g := &kbRevealGuard{panel: panel, parent: parent, opener: parts.Trigger, frameSize: size.Peek(), order: ui.NewSignal(0).OwnedWrite()}
	if !panel.Valid() {
		return g
	}
	// The native popup sorts existing commands on the next key after a
	// registration. Invalidate that order without unmounting live commands.
	ui.Dynamic(func() {
		if g.order.Get() != 0 {
			parts.Item().Disabled(true).Hidden(true).AccessHidden(true)
		}
	})
	ui.AfterFrame(func() { g.frameSize = size.Peek(); g.armed = false; g.kbTarget = ui.Element{} })
	panel.OnPointerMove(func(_, _ float32) {
		g.frameSize = size.Peek()
		g.armed = false
		g.kbTarget = ui.Element{}
	})
	panel.OnKey(func(k ui.KeyEvent) bool {
		if mount.RepeatEscape(k) || k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) && panel.Focused() {
			return true
		}
		g.kbTarget = ui.Element{}
		switch k.Key {
		case ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown:
			g.armed = k.Mods&^ui.Shift == 0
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

// Each submenu has a separate native focus tree. Only its openers can
// regain pointer focus while the same branch remains open across a resize.
func (g *kbRevealGuard) rehoveredOpener(size ui.Size) bool {
	for ; g.parent != nil; g = g.parent {
		if g.parent.frameSize != size && ui.Untrack(g.opener.Focused) && !ui.Untrack(g.opener.FocusVisible) {
			return true
		}
	}
	return false
}

func (g *kbRevealGuard) watchItem(item ui.Element, disabled ui.Reader[bool]) {
	if g == nil || !item.Valid() {
		return
	}
	c := ui.Current()
	g.reveal.Track(item)
	handoff := mount.HandoffOnRemoval{Target: g.panel}
	handoff.Watch(item)
	alive := true
	ui.OnCleanup(func() {
		alive = false
		if g.kbTarget == item {
			g.kbTarget = ui.Element{}
		}
	})
	readers.WatchInt(func() int {
		bits := 0
		if item.Focused() {
			bits |= 1
		}
		if item.FocusVisible() {
			bits |= 2
		}
		return bits
	}, func(cur, prev int) {
		if !alive {
			return
		}
		if prev&1 != 0 && cur&1 == 0 && disabled != nil && disabled.Peek() {
			c.Post(func() { restorePanelFocus(c, g.panel) })
		}
		if cur == 3 && g.armed {
			g.kbTarget = item
			g.armed = false

			return
		}
		if prev == 3 && cur == 0 && g.rehoveredOpener(c.Size().Peek()) && item.Valid() {
			item.Focus(ui.FocusOptions{PreventScroll: true, FocusVisible: true})
			return
		}
		if prev == 3 && cur == 0 && g.kbTarget == item {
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
	drag                       *overlay.MenuDrag
	active, enter, space, held *ui.Signal[bool]
}

func (p *entryPress) cancel(pressed *ui.Signal[bool]) {
	if p.enter == pressed {
		p.enter = nil
	}
	if p.space == pressed {
		p.space = nil
	}
	if p.active == pressed {
		p.active = nil
		pressed.Set(false)
	}
}

// A retained row can change its target without becoming disabled.
func (p *entryPress) watchTarget(pressed *ui.Signal[bool], read func() any) {
	var next, previous any
	readers.Watch(func() bool {
		next = read()
		return readers.Same(previous, next)
	}, func() {
		previous = next
		p.cancel(pressed)
	})
}

func (p *entryPress) bind(item ui.Element, pressed *ui.Signal[bool], disabled ui.Reader[bool], click func()) {
	c := ui.Current()
	blur := func() {
		if p.held == pressed {
			p.held = nil
		}
		p.cancel(pressed)
	}
	ui.OnCleanup(blur)
	if disabled != nil {
		ui.Watch(func() bool { return pressed.Get() && disabled.Get() }, func(off, _ bool) {
			if off {
				p.cancel(pressed)
			}
		})
	}
	suspended := false
	restore := func() {
		if suspended && item.Valid() {
			suspended = false
			item.OnClick(click)
		}
	}
	suspend := func() {
		// Native selection closes the popup before running OnClick.
		suspended = true
		item.OnClick(nil)
		c.Post(restore)
	}
	item.OnClick(click)
	item.OnFocus(func(in bool) {
		if !in {
			blur()
		}
	})
	mount.ObserveInput(item, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerUp && p.active == nil && p.drag.Reject() {
			suspend()
		}
		if ev.Kind != ui.InputKeyUp {
			return
		}
		switch ev.Key {
		case ui.KeyEnter:
			if p.enter == pressed {
				p.enter = nil
			}
		case ui.KeySpace:
			// Blur ends the native hold. Rebinding cancels only our target.
			if p.held == pressed {
				if p.space != pressed {
					suspend()
				}
				p.space, p.held = nil, nil
			}
		}
	})
	// The next input may arrive before a posted restoration runs.
	item.OnKey(func(k ui.KeyEvent) bool {
		restore()
		if k.Mods == 0 {
			switch k.Key {
			case ui.KeyEnter:
				if k.Repeat {
					return p.enter != pressed
				}
				p.enter = pressed
			case ui.KeySpace:
				if k.Repeat {
					return p.space != pressed
				}
				p.space, p.held = pressed, pressed
			}
		}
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
				if item.Valid() {
					item.Focus(ui.FocusOptions{PreventScroll: true})
				}
			}
		case ui.PointerCancel, ui.PointerRelease:
			matched := p.active == pressed
			if matched {
				p.active = nil
				pressed.Set(false)
			}
			// Native hit testing includes children extending past the row.
			if ev.Kind == ui.PointerRelease && ev.Button == 0 && !matched {
				suspend()
			}
		}
	})
}
