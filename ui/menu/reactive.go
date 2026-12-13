package menu

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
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

// Changing pointer flags while replacing menu siblings can immediately
// retarget hover. Attach an inert leaf without modifying those flags.
func observeMenuHost(el ui.Element, track bool) *paintutil.HostProbe {
	probe := paintutil.NewHostProbe(track, nil, nil)
	probe.AttachLeaf(el)
	return probe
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

	canvas, _ := paintutil.PassiveCanvas(panel, paintutil.ProbeStyle)
	canvas.Draw(func(_ *ui.Painter, _ ui.Rect) {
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
		pendingDX = dx
		if pending || dx == dxSig.Peek() {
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
	return dxSig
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
	readers.WatchSnapshot(func() [2]bool {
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
