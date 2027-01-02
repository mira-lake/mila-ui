package actioncluster

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var disabledLayoutStyle = s.Of(
	s.Position(s.Absolute),
	s.Size(0),
	s.Disabled(s.Width(1)),
)

type clusterAnchor struct {
	host, triggerWrap, trigger ui.Element
	focusProbe                 ui.Element
	disProbe                   ui.Element
	disLeaf                    ui.Element
	triggerInView              ui.Reader[bool]
	knownKeepFocus             bool
	inPressDown                bool
	pointerToggle              bool
	pressSawFocus              bool
	avail                      *overlay.AvailabilityGate
	guard                      func() bool
	bounds                     *ui.Signal[*ui.Rect]
	pressed                    *ui.Signal[bool]
	disabled                   ui.Reader[bool]
	unavailable                *ui.Memo[bool]
}

func newClusterAnchor() clusterAnchor {
	return clusterAnchor{
		bounds:  ui.NewSignalFunc[*ui.Rect](nil, nil),
		pressed: ui.NewSignal(false),
	}
}

func (a *clusterAnchor) disabledNow() bool {
	return paintutil.DisabledNow(a.trigger, a.disProbe)
}

func (a *clusterAnchor) disabledFrom(av overlay.Availability) bool {
	return av.Disabled && (!a.disProbe.Valid() || a.disabledNow())
}

func (a *clusterAnchor) canAct() bool {
	if a.avail == nil {
		return false
	}
	av := a.avail.Peek()
	if av.CanAct() {
		return true
	}
	// A paint-time anchor probe can lag one frame behind an ancestor re-enable.
	return av.Disabled && av.InView && !av.BeforeLayout && !av.Unpainted &&
		!av.IgnoreInput && !av.Hidden && !av.Inactive &&
		a.disProbe.Valid() && !mount.DisabledSync(a.trigger, a.disProbe)
}

func (a *clusterAnchor) readBounds() ui.Rect {
	if r := a.bounds.Get(); r != nil {
		return *r
	}
	return ui.Rect{}
}

func (a *clusterAnchor) peekBounds() ui.Rect {
	if r := a.bounds.Peek(); r != nil {
		return *r
	}
	return ui.Rect{}
}

func (a *clusterAnchor) setBounds(b ui.Rect) {
	cp := b
	a.bounds.Set(&cp)
}

func (a *clusterAnchor) changedBounds() (ui.Rect, bool) {
	b := a.trigger.Bounds()
	return b, validRect(b) && b != a.peekBounds()
}

func observeDisabled(target ui.Element) (ui.Reader[bool], ui.Element) {
	if !target.Valid() {
		return paintutil.EffectiveDisabled(target), ui.Element{}
	}
	leaf, ok := paintutil.PassiveLeaf(target, disabledLayoutStyle)
	if !ok {
		return paintutil.EffectiveDisabled(target), ui.Element{}
	}
	alive := mount.Alive()
	size := leaf.Size()
	return readers.Pair[bool]{
		Read: func() bool {
			sz := size.Get()
			return !*alive || !target.Valid() || !leaf.Valid() || sz.Width > 0
		},
		Sample: func() bool {
			return !*alive || !target.Valid() || !leaf.Valid() || size.Peek().Width > 0
		},
	}, leaf
}

type clusterAppearance struct {
	tokens    ui.Reader[*theme.Tokens]
	tipTokens *ui.Signal[*theme.Tokens]
	palette   *ui.Memo[*clusterPalette]
	size      Size
	icon      func() *ui.SVG
	closeIcon func() *ui.SVG
	labels    func() (string, string)
}

func newClusterAppearance(c *ui.Context, trigger ui.Element, o Options, tokens ui.Reader[*theme.Tokens]) *clusterAppearance {
	tipTokens := ui.NewSignal(ui.Untrack(tokens.Get)).OwnedWrite()
	ui.Watch(tokens.Get, func(next, _ *theme.Tokens) {
		tipTokens.Set(next)
	})
	return &clusterAppearance{
		tokens:    tokens,
		tipTokens: tipTokens,
		palette: ui.NewMemoFunc(func() *clusterPalette {
			value := resolvePalette(tokens.Get())
			// Re-enter the trigger for every memo evaluation. Reading the
			// window alone misses changes to a local direction override.
			direction := c.Direction
			trigger.Children(func() { value.rtl = direction() == ui.RightToLeft })
			return &value
		}, func(a, b *clusterPalette) bool { return *a == *b }),
		size:      o.Size,
		icon:      o.Icon,
		closeIcon: o.CloseIcon,
		labels:    func() (string, string) { return fallbackLabels(c, prop.ReadText(o.Label), prop.ReadText(o.CloseLabel)) },
	}
}

func (look *clusterAppearance) readIcon() *ui.SVG {
	if look.icon == nil {
		return nil
	}
	return look.icon()
}

func (look *clusterAppearance) readCloseIcon() *ui.SVG {
	if look.closeIcon == nil {
		return nil
	}
	return look.closeIcon()
}

func (look *clusterAppearance) peekIcon() *ui.SVG {
	if look.icon == nil {
		return nil
	}
	return readers.UntrackValue(look.icon)
}

func (look *clusterAppearance) peekCloseIcon() *ui.SVG {
	if look.closeIcon == nil {
		return nil
	}
	return readers.UntrackValue(look.closeIcon)
}

func (look *clusterAppearance) closeLabel() string {
	_, label := look.labels()
	return label
}

func (ctrl *clusterControl) mountTrigger(c *ui.Context, o Options, active *ui.Signal[bool]) *clusterAppearance {
	a := &ctrl.anchor
	hovered := ui.NewSignal(false)
	diameter := s.Px(o.Size.TriggerDiameter())

	// Host carries hover tracking, viewport visibility, and stable overlay ownership
	// without touching caller-owned Disabled or event slots on the returned trigger.
	a.host = ui.Box().Style(s.Shrink(0), s.Position(s.Relative), s.Size(diameter))
	a.host.OnHover(func(in bool) {
		if ctrl.alive {
			ctrl.st.hostHovered = in
			hovered.Set(in)
			ctrl.hoverTrigger(in)
		}
	})

	var look *clusterAppearance
	a.host.Children(func() {
		a.triggerWrap = ui.Box().
			Style(s.Shrink(0), s.Position(s.Relative), s.Size(diameter)).
			PassThrough(true).
			DimDisabled(false)
		a.triggerWrap.Children(func() {
			trigger := ui.ButtonBase().
				Role(ui.RoleMenuButton).
				HasPopup(ui.PopupMenu).
				Expanded(ctrl.open).
				AccessHidden(ctrl.open)
			a.trigger = trigger
			a.triggerInView = trigger.InView(ui.InViewOptions{})
			trigger.OnFocus(func(bool) {
				if a.inPressDown {
					a.pressSawFocus = true
				}
			})
			ui.Watch(func() bool {
				return ctrl.open.Get() && !trigger.Focused()
			}, func(inert, _ bool) {
				ctrl.setTriggerInert(inert)
			})
			a.disProbe = paintutil.DisabledProbe(trigger)
			a.disabled, a.disLeaf = observeDisabled(trigger)
			liveDisabled := readers.Pair[bool]{
				Read: func() bool {
					_ = a.disabled.Get()
					return a.disabledNow()
				},
				Sample: func() bool {
					return mount.DisabledSync(a.trigger, a.disProbe)
				},
			}
			a.avail = overlay.TrackAvailability(a.host, liveDisabled, nil)
			a.unavailable = ui.NewMemo(func() bool {
				av := a.avail.Get()
				return av.Hidden || av.Disabled
			})
			tokens := paintutil.ObserveTheme(trigger)
			look = newClusterAppearance(c, trigger, o, tokens)

			trigger.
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
						if active.Get() {
							return nil
						}
						sh := look.tokens.Get().Shadow.Floating
						if sh.Color.A == 0 {
							return nil
						}
						return []s.BoxShadow{sh.BoxShadow()}
					}),
				).
				Label(func() string {
					expanded := ctrl.open.Get()
					label, closeLabel := look.labels()
					if expanded {
						return closeLabel
					}
					return label
				})

			overlay.BindAnchorLifecycle(trigger)
			paintutil.BindFocusRing(trigger, look.tokens, nil)
			attachClusterTooltip(trigger, func() string {
				if ctrl.open.Get() {
					return ""
				}
				label, _ := look.labels()
				return label
			}, look.tipTokens)

			bindTriggerClick(trigger, a, func() { ctrl.toggle() })
			if ctrl.hoverOpen {
				trigger.OnPress(func(down bool) {
					ctrl.st.triggerPressed = down
					if down {
						ctrl.st.hoverDwell.Reset()
					}
				})
			}
			trigger.OnKey(func(k ui.KeyEvent) bool {
				return ctrl.escapePress.Handle(k) || mount.RepeatActivation(k) || ctrl.triggerKey(k)
			})

			// Internal foreground, focus sentinel, and bounds probe leave all
			// caller-facing slots on trigger available.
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
					paintTriggerForeground(p, r, pal.triggerPalette, look.size.IconSize(), 0, look.peekIcon(), look.peekCloseIcon(), hov, prs, unavail)
				})

				// Non-tabbable internal focus sentinel inside trigger lets
				// cluster-owned activations and external shortcuts verify live
				// self or ancestor availability (including Hidden and IgnoreInput)
				// synchronously before paint. External-focus KeepFocus pointer
				// clicks never touch this sentinel.
				a.focusProbe = ui.Box().
					Style(s.Position(s.Absolute), s.InsetStart(0), s.Top(0), s.Width(0), s.Height(0)).
					Focusable().
					TabStop(false).
					PassThrough(true).
					AccessHidden(true).
					DimDisabled(false)
			})

			if boundsProbe, ok := paintutil.PassiveLeaf(trigger, paintutil.ProbeStyle); ok {
				boundsProbe.Draw(func(_ *ui.Painter, _ ui.Rect) {
					if !ctrl.alive || !a.trigger.Valid() {
						return
					}
					if b, changed := a.changedBounds(); changed {
						c.Post(func() {
							if ctrl.alive {
								a.setBounds(b)
							}
						})
					}
				})
			}

			type triggerFaceKey struct {
				palette                       *clusterPalette
				icon, closeIcon               *ui.SVG
				hovered, pressed, unavailable bool
			}
			paintutil.RepaintOn(func() any {
				return triggerFaceKey{
					palette:     look.palette.Get(),
					icon:        look.readIcon(),
					closeIcon:   look.readCloseIcon(),
					hovered:     hovered.Get(),
					pressed:     a.pressed.Get(),
					unavailable: a.unavailable.Get(),
				}
			}, face)
		})
	})
	return look
}

func clusterFace() ui.Element {
	return ui.Box().
		Style(paintutil.CanvasStyle).
		PassThrough(true).
		IgnoreInput(true).
		AccessHidden(true)
}

func attachClusterTooltip(anchor ui.Element, label func() string, tokens ui.Reader[*theme.Tokens]) {
	tipText := ui.NewSignal("").OwnedWrite()
	ui.Effect(func() {
		tipText.Set(label())
	})
	ui.TooltipBase(anchor, tipText, func(tip ui.Element) {
		tip.Style(paintutil.LabelTipStyle(tokens))
		ui.Text(tipText)
	})
}
