package quotapool

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	levelAnimDuration = 220 * time.Millisecond
	rippleDuration    = 720 * time.Millisecond
)

var (
	centerNumAnim    = ui.Animation{Duration: levelAnimDuration}
	hoverScaleSpring = ui.Animation{Spring: ui.SpringOptions{Stiffness: 360, Damping: 26}}
)

// Indicator renders a standalone compact subscription quota pool widget.
//
// In [VariantCornerBadge], the provider icon sits in an upper-right badge carved
// cleanly from the outer ring arc while the primary remaining percentage is
// centered inside the water basin. In [VariantSubmergedLogo], the outer ring
// completes a full 360-degree circle and the centered provider mark splits into
// wet/dry dual tones along the live wave contour.
//
// Liquid motion stays completely still at rest (zero idle frames) and ripples
// gently for a bounded duration when the reserve level changes or the pointer
// enters the control.
func Indicator[V PoolSource](pool V, o IndicatorOptions) ui.Element {
	return buildIndicator(source(pool), o)
}

func buildIndicator(read ui.Reader[Pool], o IndicatorOptions) ui.Element {
	click := readers.Live(o.OnClick, o.OnClickFunc)
	interactive := readers.Live(o.Interactive, o.InteractiveFunc)
	root := indicatorRoot(o)
	root.Children(func() {
		ui.DynamicOn(func() bool { return interactive() || click() != nil }, func(on bool) {
			mountIndicator(root, read, o, on, nil)
		})
	})
	return root
}

func indicatorRoot(o IndicatorOptions) ui.Element {
	rawSize := readers.Live(o.Size, o.SizeFunc)
	size := func() s.Length { return s.Px(metercore.ClampPoolSize(rawSize(), DefaultSize)) }
	return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true))
}

type indicatorTarget struct {
	primary, secondary, scale, nudge float32
	still, hover                     bool
	id                               string
}

func mountIndicator(root ui.Element, pools ui.Reader[Pool], o IndicatorOptions, interactive bool, item *railItem) {
	c := ui.Current()
	size := readers.Live(o.Size, o.SizeFunc)
	variant := readers.Live(o.Variant, o.VariantFunc)
	hide := readers.Live(o.HidePercent, o.HidePercentFunc)
	selected := readers.Live(o.Selected, o.SelectedFunc)
	disabled := readers.Live(o.Disabled, o.DisabledFunc)
	label := readers.Live(o.Label, o.LabelFunc)
	click := readers.Live(o.OnClick, o.OnClickFunc)
	projection := ui.NewMemoFunc(func() *metercore.PoolIndicatorProjection {
		pool := pools.Get()
		value := metercore.ProjectPoolIndicator(metercore.PoolIndicatorInput{
			Primary: pool.Primary, PrimaryUnknown: pool.PrimaryUnknown,
			HasSecondary: pool.HasSecondary, Secondary: pool.Secondary, SecondaryUnknown: pool.SecondaryUnknown,
			WarnAt: pool.WarnAt, DangerAt: pool.DangerAt, Badge: pool.Badge,
			Size: metercore.ClampPoolSize(size(), DefaultSize), CornerBadge: variant() == VariantCornerBadge, HidePercent: hide(),
		})

		return &value
	}, func(a, b *metercore.PoolIndicatorProjection) bool { return *a == *b })
	name := func() string {
		text := label()
		if text == "" {
			text = pools.Get().Label
		}
		if text == "" {
			text = i18n.TextFor(i18n.ResolveLocaleIn(c), "quotaPoolLabel", nil)
		}
		if badge := projection.Get().Badge; badge != "" {
			text += " · " + badge
		}
		return text
	}
	value := func() string {
		v := projection.Get()
		return accessiblePoolValue(i18n.ResolveLocaleIn(c), pools.Get(), v.PrimaryVal, v.PrimaryTier, v.SecondaryVal, v.SecondaryTier)
	}
	ownDisabled := func() bool { return pools.Get().Disabled || disabled() }
	var face ui.Element
	if interactive {
		face = ui.ButtonBase().Label(name).Value(value).Style(s.Cursor(s.CursorPointer))
	} else {
		face = ui.Box()
		face.Children(func() {
			ui.DynamicOn(func() bool { return projection.Get().PrimaryTier != metercore.HealthUnknown }, func(known bool) {
				sem := ui.Box().Style(paintutil.CanvasStyle).IgnoreInput(true).PassThrough(true).Label(name).Value(value)
				if known {
					sem.Role(ui.RoleMeter).Range(0, 100, func() float64 { return projection.Get().PrimaryVal })
				} else {
					sem.Role(ui.RoleGroup)
				}
			})
		})
	}
	face.Style(s.Width(s.Fill), s.Height(s.Fill), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.RadiusPill)).Disabled(ownDisabled)
	// A rail owns the ancestor and theme probes for all of its faces.
	// Only the readings, child disablement and visibility vary by row.
	var h *host
	if item == nil {
		h = observeHost(face)
	} else {
		h = item.rail.host
	}
	still := h.still(face, ownDisabled, readers.Live(o.ReduceMotion, o.ReduceMotionFunc))
	hover, pressed := ui.NewSignal(false), ui.NewSignal(false)
	face.OnHover(func(in bool) {
		hover.Set(in)
		if item != nil {
			item.hover(in)
		}
	})
	if interactive {
		if item != nil {
			item.bind(face, pressed)
		} else {
			mount.ObservePress(face, pressed.Set)
			face.OnPressOutside(func() { pressed.Set(false) })
			bindAction(face, h.HostProbe, func() cardAction { return cardAction{id: pools.Peek().ID} }, func() bool {
				return !h.IsDisabledSync() && !ui.Untrack(ownDisabled)
			}, func(bool) {
				if cb := peekAction(click); cb != nil {
					cb()
				}
			})
		}
	}
	target := ui.NewMemoFunc(func() *indicatorTarget {
		v := projection.Get()
		off := h.Get() || ownDisabled()
		over := !off && hover.Get()
		focus := !off && face.FocusVisible()
		down := !off && pressed.Get()
		sel := !off && selected()
		snap := still.Get()
		scale := metercore.IndicatorTargetScale(interactive, off, snap, down, over, focus, sel)
		var shift float32
		if item != nil {
			shift = metercore.RailItemTargetX(off, snap, over, focus, sel)
		}
		return &indicatorTarget{v.PrimaryTarget, v.SecondaryTarget, scale, shift, snap, over, pools.Get().ID}
	}, func(a, b *indicatorTarget) bool { return *a == *b })
	initial := target.Peek()
	primary, secondary := ui.NewAnimated(initial.primary, centerNumAnim), ui.NewAnimated(initial.secondary, centerNumAnim)
	scale, nudge := ui.NewAnimated(initial.scale, hoverScaleSpring), ui.NewAnimated(initial.nudge, hoverScaleSpring)
	clock := newPaintClock(face, motion.CadenceInteractive)
	var ripple metercore.RippleState
	readers.WatchSnapshot(func() indicatorTarget { return *target.Get() }, func(next, prev indicatorTarget) {
		snap := next.still || h.IsDisabledSync() || next.id != prev.id
		if snap {
			clock.stop()
			ripple.Settle(next.primary, next.secondary, next.hover)
		}
		move(primary, next.primary, snap)
		move(secondary, next.secondary, snap)
		move(scale, next.scale, snap)
		move(nudge, next.nudge, snap)
	})
	if interactive {
		face.Style(ui.LivePose(func() s.Transform {
			pose := s.Transform{Scale: scale.Get(), X: nudge.Get()}
			if item != nil && item.rail.horizontal() {
				pose.Y, pose.X = pose.X, 0
			} else if c.Direction() == ui.RightToLeft {
				pose.X = -pose.X
			}
			return pose
		}))
		face.Style(s.ZIndex(func() int {
			return metercore.IndicatorZIndex(hover.Get(), face.FocusVisible(), pressed.Get(), selected(), ownDisabled() || h.Get(), scale.Get())
		}))
	}
	ui.OnCleanup(func() { primary.Stop(); secondary.Stop(); scale.Stop(); nudge.Stop() })
	paint := ui.NewMemoFunc(func() *poolPaintParams {
		pool, proj, t := pools.Get(), projection.Get(), target.Get()
		return &poolPaintParams{
			icon: pool.Icon, color: pool.Color, secondaryColor: pool.SecondaryColor,
			hasSecondary: pool.HasSecondary, active: pool.Active, variant: variant(),
			primaryFrac: primary.Get(), secondaryFrac: secondary.Get(),
			primaryTier: proj.PrimaryTier, secondaryTier: proj.SecondaryTier,
			hovered: t.hover, selected: selected(), hasCenterText: proj.CenterText != "", wavePhase: metercore.RestingWavePhase,
		}
	}, func(a, b *poolPaintParams) bool { return *a == *b })
	ui.Effect(func() { paint.Get(); target.Get(); h.tokens.Get(); face.Repaint() })
	var paths wavePaths
	face.Draw(func(p *ui.Painter, r ui.Rect) {
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		params, t := *paint.Peek(), target.Peek()
		if p.Disabled() {
			params.hovered, params.selected, params.active = false, false, false
		}
		if t.still || p.Disabled() {
			params.primaryFrac, params.secondaryFrac = t.primary, t.secondary
			ripple.Settle(t.primary, t.secondary, params.hovered)
		} else if phase, energy, active := ripple.Step(p.Now(), rippleDuration, t.primary, t.secondary, params.hovered, params.primaryTier == metercore.HealthUnknown); active {
			params.wavePhase += phase
			params.waveEnergy = energy
			clock.request(p)
		}
		tok := h.paintTokens(p)
		params.color = p.Theme().Resolve(params.color)
		params.secondaryColor = p.Theme().Resolve(params.secondaryColor)
		paintPool(p, r, params, indicatorColors(tok, params), &paths)
	})
	face.Children(func() {
		ui.Show(func() bool { return projection.Get().CenterText != "" }, func() {
			theme.WithReducedMotion(still, func() {
				motion.NumericText(func() string { return projection.Get().CenterText }, func() float64 {
					proj := projection.Get()
					if proj.PrimaryTier == metercore.HealthUnknown {
						return math.NaN()
					}
					return proj.PrimaryVal
				}, motion.NumericOptions{Animation: &centerNumAnim}).Style(
					s.FontSize(func() float32 { return projection.Get().CenterFontSize }), s.FontWeight(600), s.SingleLine(true),
					s.TextColor(func() s.Color { return centerNumeralColor(h.tokens.Get(), projection.Get().PrimaryTier, primary.Get()) }),
				).AccessHidden(true)
			})
		})
		ui.Show(func() bool { return projection.Get().Badge != "" }, func() {
			ui.Box().Style(s.Position(s.Absolute), s.Bottom(-1), s.InsetEnd(-1), s.Align(s.Center), s.Justify(s.Center),
				s.Dynamic(func() s.Attr {
					proj, tok := projection.Get(), h.tokens.Get()
					return s.Of(s.Height(proj.BadgeHeight), s.MinWidth(proj.BadgeHeight), s.Padding(0, proj.BadgePadH), s.Radius(proj.BadgeHeight/2), s.Background(tok.Surface.Raised), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Base))
				})).AccessHidden(true).Children(func() {
				ui.Text(func() string { return projection.Get().Badge }).Style(s.FontSize(func() float32 { return projection.Get().BadgeFontSize }), s.FontWeight(650), paintutil.SecondaryText(h.tokens), s.SingleLine(true)).AccessHidden(true)
			})
		})
	})
}

func move(anim *ui.Animated, target float32, snap bool) {
	if snap {
		if anim.Peek() != target || !ui.Untrack(anim.Settled) {
			anim.Jump(target)
			anim.Stop()
		}
	} else if anim.Target() != target {
		anim.Set(target)
	}
}

func indicatorColors(tok *theme.Tokens, params poolPaintParams) poolColors {
	secondaryTone := semanticToneSpec(tok, params.secondaryTier, params.secondaryColor)
	return poolColors{
		primary:        semanticToneSpec(tok, params.primaryTier, params.color),
		secondaryMark:  secondaryTone.Mark,
		light:          tok.Mode == theme.AppearanceLight,
		black:          tok.Traits.StrokeElevation,
		borderHairline: tok.Border.Hairline,
		borderBase:     tok.Border.Base,
		borderControl:  tok.Border.Control,
		borderStrong:   tok.Border.Strong,
		borderSubtle:   tok.Border.Subtle,
		disabledBorder: tok.Disabled.Border,
		disabledIcon:   tok.Disabled.Icon,
		surfaceCanvas:  tok.Surface.Canvas,
		surfaceInset:   tok.Surface.Inset,
		surfaceRaised:  tok.Surface.Raised,
		textMuted:      tok.Text.Muted,
		textPrimary:    tok.Text.Primary,
	}
}

func centerNumeralColor(tok *theme.Tokens, tier metercore.HealthTier, primaryFrac float32) s.Color {
	switch tier {
	case metercore.HealthUnknown:
		return tok.Text.Muted
	case metercore.HealthDanger:
		if primaryFrac <= 0.45 {
			return tok.Status.Danger.Text
		}
		return tok.Text.Primary
	case metercore.HealthWarn:
		if primaryFrac <= 0.45 && tok.Mode != theme.AppearanceLight {
			return tok.Status.Warning.Text
		}
		return tok.Text.Primary
	default:
		return tok.Text.Primary
	}
}

func accessiblePoolValue(locale string, pool Pool, primaryVal float64, primaryTier metercore.HealthTier, secondaryVal float64, secondaryTier metercore.HealthTier) string {
	var primaryText string
	switch {
	case primaryTier == metercore.HealthUnknown:
		primaryText = i18n.TextFor(locale, "quotaPoolUnknown", nil)
	case primaryVal <= 0:
		primaryText = i18n.TextFor(locale, "quotaPoolDepleted", nil)
	default:
		primaryText = fmt.Sprintf("%s %d%%", i18n.TextFor(locale, "quotaPoolLeft", nil), int(math.Round(primaryVal)))
	}
	if !pool.HasSecondary {
		return primaryText
	}
	var secondaryText string
	if secondaryTier == metercore.HealthUnknown {
		secondaryText = i18n.TextFor(locale, "quotaPoolUnknown", nil)
	} else {
		secondaryText = fmt.Sprintf("%s %d%%", i18n.TextFor(locale, "quotaPoolSecondaryWindow", nil), int(math.Round(secondaryVal)))
	}
	return primaryText + ", " + secondaryText
}
