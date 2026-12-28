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
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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
func Indicator(pool func() Pool, o IndicatorOptions) ui.Element {
	return buildIndicator(source(pool), o)
}

func buildIndicator(read ui.Reader[Pool], o IndicatorOptions) ui.Element {
	size := metercore.ClampPoolSize(o.Size, DefaultSize)
	interactive := o.Interactive || o.OnClick != nil
	root := indicatorRoot(size)
	root.Children(func() {
		mountIndicator(observeHost(root), read, o, size, interactive, nil)
	})
	return root
}

func indicatorRoot(size float32) ui.Element {
	return ui.Box().Style(s.Width(s.Px(size)), s.Height(s.Px(size)), s.NoShrink(true))
}

type indicatorTarget struct {
	primary, secondary, scale, nudge float32
	still, hover                     bool
	id                               string
}

func projectIndicator(pools ui.Reader[Pool], o IndicatorOptions, size float32) *ui.Memo[*metercore.PoolIndicatorProjection] {
	cornerBadge := o.Variant == VariantCornerBadge
	return ui.NewMemoFunc(func() *metercore.PoolIndicatorProjection {
		pool := pools.Get()
		value := metercore.ProjectPoolIndicator(metercore.PoolIndicatorInput{
			Primary: pool.Primary, PrimaryUnknown: pool.PrimaryUnknown,
			HasSecondary: pool.HasSecondary, Secondary: pool.Secondary, SecondaryUnknown: pool.SecondaryUnknown,
			WarnAt: pool.WarnAt, DangerAt: pool.DangerAt, Badge: pool.Badge,
			Size: size, CornerBadge: cornerBadge, HidePercent: o.HidePercent,
		})
		return &value
	}, func(a, b *metercore.PoolIndicatorProjection) bool { return *a == *b })
}

func mountIndicator(h *host, pools ui.Reader[Pool], o IndicatorOptions, size float32, interactive bool, item *railItem) {
	c := ui.Current()
	projection := projectIndicator(pools, o, size)
	name := func() string {
		text := prop.ReadText(o.Label)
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
	poolDisabled := func() bool { return pools.Get().Disabled }
	var face ui.Element
	if interactive {
		face = ui.ButtonBase().Label(name).Value(value).Style(s.Cursor(s.CursorPointer))
	} else {
		face = ui.Box()
		face.Children(func() {
			paintutil.MeterSemantics(func() paintutil.MeterReading {
				v := projection.Get()
				return paintutil.MeterReading{
					Known: v.PrimaryTier != metercore.HealthUnknown,
					Min:   0,
					Max:   100,
					Value: v.PrimaryVal,
					Label: name(),
					Text:  value(),
				}
			})
		})
	}
	if item != nil {
		face.Key(poolItemKeyString(item.key.Native)).Style(s.Width(s.Px(size)), s.Height(s.Px(size)))
	} else {
		face.Style(s.Width(s.Fill), s.Height(s.Fill))
	}
	face.Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.RadiusPill)).Disabled(poolDisabled)

	// A rail owns the ancestor, theme, and reduced-motion probes for all of its faces.
	// Only the readings, per-pool disablement, and viewport visibility vary by row.
	var still ui.Reader[bool]
	gate := overlay.TrackAvailability(face, nil, nil)
	faceView := ui.NewMemo(func() bool { return gate.Get().InView })
	if item == nil {
		still = ui.NewMemo(func() bool {
			a := gate.Get()
			return h.disabled.Get() || poolDisabled() || h.reduced.Get() || a.Inactive || a.Hidden || !a.InView
		})
	} else {
		still = ui.NewMemo(func() bool {
			return item.rail.still.Get() || poolDisabled() || !faceView.Get()
		})
	}

	hover, pressed := ui.NewSignal(false), ui.NewSignal(false)
	face.OnHover(func(in bool) {
		hover.Set(in)
		if item != nil {
			item.hover(in)
		}
	})
	if interactive {
		if item != nil {
			item.bind(face, faceView, pressed)
			// Once a card opens, its heading identifies the pool. Suppress
			// name hints across the whole rail, including the closing frame.
			label := func() string {
				if item.rail.hasCard.Get() {
					return ""
				}
				if account := pools.Get().Account; account != "" {
					return name() + " · " + account
				}
				return name()
			}
			ui.TooltipBase(face, label, func(tip ui.Element) {
				// The native layer can outlive the rail's memo on unmount.
				empty := func() bool { return item.rail.cardPresent() }
				tip.Hidden(empty).IgnoreInput(empty).AccessHidden(empty)
			})
			if !item.rail.o.Horizontal {
				readers.WatchBool(h.rtl.Get, func(rtl, _ bool) {
					face.TooltipPlacement(edgePlacement(rtl, theme.SpaceControl))
				})
			}
		} else {
			mount.ObservePress(face, pressed.Set)
			face.OnPressOutside(func() { pressed.Set(false) })
			if o.OnClick != nil {
				bindAction(face, func() cardAction { return cardAction{id: pools.Peek().ID} }, func() bool {
					return !h.disabledNow() && !pools.Peek().Disabled
				}, func(bool) {
					o.OnClick()
				})
			}
		}
	}

	primary := bindIndicatorMotion(c, face, h, pools, projection, still, hover, pressed, o, interactive, item)
	mountIndicatorOverlays(face, pools, h, projection, still, primary)
}

func bindIndicatorMotion(
	c *ui.Context,
	face ui.Element,
	h *host,
	pools ui.Reader[Pool],
	projection *ui.Memo[*metercore.PoolIndicatorProjection],
	still ui.Reader[bool],
	hover, pressed *ui.Signal[bool],
	o IndicatorOptions,
	interactive bool,
	item *railItem,
) *ui.Animated {
	alive := mount.Alive()
	poolDisabled := func() bool { return pools.Get().Disabled }
	isSelected := func() bool { return prop.ReadBool(o.Selected) }

	target := ui.NewMemoFunc(func() *indicatorTarget {
		v := projection.Get()
		off := h.disabled.Get() || poolDisabled()
		over := !off && hover.Get()
		focus := !off && face.Valid() && face.FocusVisible()
		down := !off && pressed.Get()
		sel := !off && isSelected()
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
	pacer := mount.NewFramePacer(c, face)
	pace := motion.PaceOf(motion.CadenceInteractive)
	var ripple metercore.RippleState

	readers.WatchSnapshot(target.Get, func(next, prev *indicatorTarget) {
		if next == nil {
			return
		}
		snap := next.still || h.disabledNow() || prev == nil || next.id != prev.id
		if snap {
			pacer.Cancel()
			ripple.Settle(next.primary, next.secondary, next.hover)
		}
		move(primary, next.primary, snap)
		move(secondary, next.secondary, snap)
		move(scale, next.scale, snap)
		move(nudge, next.nudge, snap)
	})

	if interactive {
		horizontal := item != nil && item.rail.o.Horizontal
		face.Style(ui.LivePose(func() s.Transform {
			pose := s.Transform{Scale: scale.Get(), X: nudge.Get()}
			if horizontal {
				pose.Y, pose.X = pose.X, 0
			} else if h.rtl.Get() {
				pose.X = -pose.X
			}
			return pose
		}))
		face.Style(s.ZIndex(func() int {
			return metercore.IndicatorZIndex(hover.Get(), face.Valid() && face.FocusVisible(), pressed.Get(), isSelected(), poolDisabled() || h.disabled.Get(), scale.Get())
		}))
	}

	ui.OnCleanup(func() {
		primary.Stop()
		secondary.Stop()
		scale.Stop()
		nudge.Stop()
		face = ui.Element{}
	})

	paint := ui.NewMemoFunc(func() *poolPaintParams {
		pool, proj, t := pools.Get(), projection.Get(), target.Get()
		return &poolPaintParams{
			icon: pool.Icon, color: pool.Color, secondaryColor: pool.SecondaryColor,
			hasSecondary: pool.HasSecondary, active: pool.Active, variant: o.Variant,
			primaryFrac: primary.Get(), secondaryFrac: secondary.Get(),
			primaryTier: proj.PrimaryTier, secondaryTier: proj.SecondaryTier,
			hovered: t.hover, selected: isSelected(), hasCenterText: proj.CenterText != "", wavePhase: metercore.RestingWavePhase,
		}
	}, func(a, b *poolPaintParams) bool { return *a == *b })

	ui.Effect(func() {
		paint.Get()
		target.Get()
		h.tokens.Get()
		if *alive && face.Valid() {
			face.Repaint()
		}
	})

	var paths wavePaths
	face.Draw(func(p *ui.Painter, r ui.Rect) {
		if !*alive || !paintutil.VisibleOverlap(r, p.Visible()) {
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
			pacer.Request(p, pace.Peek())
		}
		tok := h.paintTokens(p)
		params.color = p.Theme().Resolve(params.color)
		params.secondaryColor = p.Theme().Resolve(params.secondaryColor)
		paintPool(p, r, params, indicatorColors(tok, params), &paths)
	})

	return primary
}

func mountIndicatorOverlays(
	face ui.Element,
	pools ui.Reader[Pool],
	h *host,
	projection *ui.Memo[*metercore.PoolIndicatorProjection],
	still ui.Reader[bool],
	primary *ui.Animated,
) {
	face.Children(func() {
		ui.Show(func() bool { return projection.Get().CenterText != "" }, func() {
			mount.KeyedString(func() string { return pools.Get().ID }, func(string) {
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
		paintutil.Snap(anim, target)
	} else if anim.Target() != target {
		anim.Set(target)
	}
}

func indicatorColors(tok *theme.Tokens, params poolPaintParams) poolColors {
	var secondary s.Color
	if params.hasSecondary {
		secondary = semanticToneSpec(tok, params.secondaryTier, params.secondaryColor).Mark
	}
	return poolColors{
		primary:        semanticToneSpec(tok, params.primaryTier, params.color),
		secondaryMark:  secondary,
		light:          theme.RelativeLuminance(tok.Surface.Canvas) >= 0.5,
		ringTrack:      tok.Surface.Well,
		borderBase:     tok.Border.Base,
		borderControl:  tok.Border.Control,
		borderStrong:   tok.Border.Strong,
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
		if primaryFrac <= 0.45 && theme.RelativeLuminance(tok.Surface.Canvas) < 0.5 {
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
