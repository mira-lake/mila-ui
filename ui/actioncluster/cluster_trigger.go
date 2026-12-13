package actioncluster

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type clusterAnchor struct {
	host, trigger  ui.Element
	probe          *paintutil.HostProbe
	focusProbe     ui.Element
	guard          func() bool
	bounds         *ui.Signal[ui.Rect]
	pressed        *ui.Signal[bool]
	ownUnavailable *ui.Memo[bool]

	unavailable *ui.Memo[bool]
}

func newClusterAnchor(disabled *ui.Memo[bool], hidden ui.Reader[bool]) clusterAnchor {
	own := ui.NewMemo(func() bool { return disabled.Get() || hidden.Get() })
	ancestor := paintutil.NewHostProbe(true, own.Peek, nil)
	return clusterAnchor{
		bounds:         ui.NewSignal(ui.Rect{}),
		pressed:        ui.NewSignal(false),
		ownUnavailable: own,
		probe:          ancestor,
		unavailable:    ui.NewMemo(func() bool { return own.Get() || ancestor.Get() }),
	}
}

func (a *clusterAnchor) changedBounds() (ui.Rect, bool) {
	b := a.trigger.Bounds()
	return b, b.W > 0 && b.H > 0 && b != a.bounds.Peek()
}

type clusterAppearance struct {
	tokens          ui.Reader[*theme.Tokens]
	palette         *ui.Memo[*clusterPalette]
	size            func() Size
	icon, closeIcon *ui.SVG
	labels          func() (string, string)
}

func newClusterAppearance(c *ui.Context, o Options, tokens ui.Reader[*theme.Tokens]) *clusterAppearance {
	return &clusterAppearance{
		tokens: tokens,
		palette: ui.NewMemoFunc(func() *clusterPalette {
			value := resolvePalette(tokens.Get(), c.Preferences().HighContrast)
			return &value
		}, func(a, b *clusterPalette) bool { return *a == *b }),
		size: o.size,
		icon: o.Icon, closeIcon: o.CloseIcon,
		labels: func() (string, string) { return fallbackLabels(c, o.label(), o.closeLabel()) },
	}
}

func (look *clusterAppearance) closeLabel() string {
	_, label := look.labels()
	return label
}

func (ctrl *clusterControl) bindFocusRing(btn ui.Element, look *clusterAppearance) {
	readers.WatchSnapshot(look.tokens.Get, func(tok, _ *theme.Tokens) {
		if ctrl.alive && btn.Valid() && tok != nil {
			tok.ConfigureFocusRing(btn, false)
		}
	})
}

func (ctrl *clusterControl) mountTrigger(look *clusterAppearance, active *ui.Signal[bool]) {
	a := &ctrl.anchor
	hovered := ui.NewSignal(false)
	diameter := func() s.Length { return s.Px(look.size().TriggerDiameter()) }

	// Keep the option binding independent of Disabled on the returned button.
	a.host = ui.Box().Disabled(a.ownUnavailable).Style(s.Shrink(0), s.Position(s.Relative), s.Size(diameter))
	a.host.OnHover(func(in bool) {
		if ctrl.alive {
			ctrl.st.hostHovered = in
			hovered.Set(in)
			ctrl.hoverTrigger(in)
		}
	})

	a.host.Children(func() {
		trigger := ui.ButtonBase().
			Style(
				s.Shrink(0), s.Position(s.Relative), s.Size(diameter),
				s.Radius(theme.RadiusPill),
				s.Background(func() s.Color {
					if active.Get() {
						return s.Transparent
					}
					return look.palette.Get().surface
				}),
				s.BorderWidth(func() float32 {
					if active.Get() {
						return 0
					}
					return look.palette.Get().borderW
				}),
				s.BorderColor(func() s.Color {
					if active.Get() {
						return s.Transparent
					}
					if a.unavailable.Get() {
						return look.tokens.Get().Disabled.Border
					}
					return look.palette.Get().border
				}),
				s.Shadow(func() []s.BoxShadow {
					if active.Get() || look.palette.Get().suppressShadows {
						return nil
					}
					return []s.BoxShadow{look.tokens.Get().Shadow.Floating.BoxShadow()}
				}),
			).
			Role(ui.RoleMenuButton).
			HasPopup(ui.PopupMenu).
			Expanded(ctrl.open).
			Label(func() string {
				expanded := ctrl.open.Get()
				label, closeLabel := look.labels()
				if expanded {
					return closeLabel
				}
				return label
			})
		a.trigger = trigger
		overlay.BindAnchorLifecycle(trigger)
		ctrl.bindFocusRing(trigger, look)
		attachClusterTooltip(trigger, func() string {
			if ctrl.open.Get() {
				return ""
			}
			label, _ := look.labels()
			return label
		}, look.tokens)
		trigger.OnKey(ctrl.triggerKey)
		bindTriggerClick(trigger, a, ctrl.toggle)

		// The internal foreground leaves the trigger's paint slots available.
		var face ui.Element
		trigger.Children(func() {
			face = clusterFace().DimDisabled(false).Hidden(active)
			face.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if active.Peek() {
					return
				}
				pal := *look.palette.Peek()
				unavail := a.unavailable.Peek() || p.Disabled()
				hov := !unavail && hovered.Peek()
				prs := !unavail && a.pressed.Peek()
				paintTriggerForeground(p, r, pal.triggerPalette, look.size().IconSize(), 0, look.icon, look.closeIcon, hov, prs, unavail)
			})
		})

		type faceState struct {
			palette                       clusterPalette
			size                          Size
			hovered, pressed, unavailable bool
		}
		readers.WatchSnapshot(func() faceState {
			return faceState{*look.palette.Get(), look.size(), hovered.Get(), a.pressed.Get(), a.unavailable.Get()}
		}, func(_, _ faceState) {
			if ctrl.alive && face.Valid() && !active.Peek() {
				face.Repaint()
			}
		})
		ctrl.trackAnchor()
	})
}

func clusterFace() ui.Element {
	return ui.Box().
		Style(paintutil.CanvasStyle).
		PassThrough(true).
		IgnoreInput(true).
		AccessHidden(true)
}

func (ctrl *clusterControl) trackAnchor() {
	c := ui.Current()
	a := &ctrl.anchor
	// Non-tabbable internal focus sentinel inside host lets floating-layer
	// activations verify live ancestor availability synchronously before paint.
	// PassThrough keeps it out of pointer hit-testing without marking it inert.
	a.focusProbe = ui.Box().
		Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(0), s.Height(0)).
		Focusable().
		TabStop(false).
		PassThrough(true).
		AccessHidden(true).
		DimDisabled(false)

	a.probe.BeforePaint = func() {
		if !ctrl.alive || !a.trigger.Valid() {
			return
		}
		if b, changed := a.changedBounds(); changed {
			c.Post(func() {
				if ctrl.alive {
					a.bounds.Set(b)
				}
			})
		}
	}
	a.probe.Attach(a.trigger)
	a.probe.IsOpen = ctrl.open.Peek
	a.probe.Close = func() { ctrl.open.Set(false) }
}

func attachClusterTooltip(anchor ui.Element, label func() string, tokens ui.Reader[*theme.Tokens]) {
	c := ui.Current()
	ui.TooltipBase(anchor, label, func(tip ui.Element) {
		tip.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			t := c.Theme()
			attrs := []s.Attr{
				s.MaxWidth(t.Space(80)),
				s.Padding(t.Space(1.25), t.Space(2)),
				s.Radius(t.Space(1.25)),
				s.Background(tok.Surface.Inverse),
				s.TextColor(tok.Text.OnInverse),
				s.FontSize(tok.Typography.Label),
			}
			if tok.Traits.StrokeElevation {
				attrs = append(attrs, s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Control))
			}
			if !tok.Traits.SuppressShadows {
				attrs = append(attrs, tok.Shadow.Card.Attr())
			}
			return s.Of(attrs...)
		}))
		ui.Text(label)
	})
}
