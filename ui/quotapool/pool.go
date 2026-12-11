package quotapool

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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

type indicatorAnimState struct {
	core metercore.RippleState
}

func (s *indicatorAnimState) settle(primary, secondary float32, hovered bool) {
	s.core.Settle(primary, secondary, hovered)
}

func (s *indicatorAnimState) ripple(p *ui.Painter, pace motion.FramePace, paint *poolPaintParams, primary, secondary float32) {
	phaseDelta, energy, active := s.core.Step(p.Now(), rippleDuration, primary, secondary, paint.hovered, paint.primaryTier == metercore.HealthUnknown)
	if !active {
		return
	}
	paint.wavePhase += phaseDelta
	paint.waveEnergy = energy
	motion.RequestFrame(p, pace)
}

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
func Indicator(c *ui.Context, pool Pool, o IndicatorOptions) ui.Element {
	interactivePace := motion.PaceOf(c, motion.CadenceInteractive)
	size := metercore.ClampPoolSize(o.Size, DefaultSize)
	proj := metercore.ProjectPoolIndicator(metercore.PoolIndicatorInput{
		Primary:          pool.Primary,
		PrimaryUnknown:   pool.PrimaryUnknown,
		HasSecondary:     pool.HasSecondary,
		Secondary:        pool.Secondary,
		SecondaryUnknown: pool.SecondaryUnknown,
		WarnAt:           pool.WarnAt,
		DangerAt:         pool.DangerAt,
		Badge:            pool.Badge,
		Size:             size,
		CornerBadge:      o.Variant == VariantCornerBadge,
		HidePercent:      o.HidePercent,
	})

	label := o.Label
	if label == "" {
		label = pool.Label
	}
	if label == "" {
		label = i18n.Text(c, "quotaPoolLabel", nil)
	}
	if proj.Badge != "" {
		label = label + " · " + proj.Badge
	}

	valueText := accessiblePoolValue(c, pool, proj.PrimaryVal, proj.PrimaryTier, proj.SecondaryVal, proj.SecondaryTier)
	interactive := o.Interactive || o.OnClick != nil

	poolDisabled := pool.Disabled || o.Disabled
	var root ui.Element
	if interactive {
		// An interactive pool makes the entire custom-painted circle the hit target.
		root = ui.ButtonBase(c).Size(size, size).Shrink(0).Center().Radius(size / 2).
			Label(label).Value(valueText).Disabled(poolDisabled)
		if !root.IsDisabled() {
			root.Cursor(ui.CursorPointer)
		}
		if o.OnClick != nil {
			root.OnClick(o.OnClick)
		}
	} else {
		root = ui.Box(c).Size(size, size).Shrink(0).Center().Radius(size / 2).
			Label(label).Value(valueText).Disabled(poolDisabled)
		if proj.PrimaryTier != metercore.HealthUnknown {
			root.Role(ui.RoleMeter).Range(0, 100, proj.PrimaryVal)
		} else {
			root.Role(ui.RoleGroup)
		}
	}

	anim := ui.Local(root, "quotapool-anim", func() indicatorAnimState { return indicatorAnimState{} })
	reduced := motion.Reduced(c, o.ReduceMotion)
	disabled := poolDisabled || root.IsDisabled()
	var owner *motionOwner
	if !reduced && !poolDisabled {
		owner = bindMotionOwner(c, root)
		disabled = disabled || owner.disabled
	}
	still := reduced || disabled || !motionInView(c, root)
	hovered := !disabled && root.Hovered()

	if still {
		anim.settle(proj.PrimaryTarget, proj.SecondaryTarget, hovered)
	}

	var primaryFrac, secondaryFrac float32
	if still {
		primaryFrac = root.Jump("qp-primary", proj.PrimaryTarget)
		secondaryFrac = root.Jump("qp-secondary", proj.SecondaryTarget)
	} else {
		primaryFrac = root.AnimateTo("qp-primary", proj.PrimaryTarget, ui.Animation{Duration: levelAnimDuration})
		secondaryFrac = root.AnimateTo("qp-secondary", proj.SecondaryTarget, ui.Animation{Duration: levelAnimDuration})
	}

	if interactive {
		pressed := !disabled && root.Pressed()
		focusVisible := !disabled && root.FocusVisible()
		targetScale := metercore.IndicatorTargetScale(interactive, disabled, reduced, pressed, hovered, focusVisible, o.Selected)
		var scale float32
		if still {
			scale = root.Jump("qp-scale", targetScale)
		} else {
			scale = root.AnimateTo("qp-scale", targetScale, hoverScaleSpring)
		}
		if math.Abs(float64(scale-1)) > 0.0005 {
			root.Scale(scale, scale)
		}
		if z := metercore.IndicatorZIndex(hovered, focusVisible, pressed, o.Selected, disabled, scale); z > 0 {
			root.ZIndex(z)
		}
	}

	tok := theme.TokensOf(c)
	params := poolPaintParams{
		icon:           pool.Icon,
		color:          pool.Color,
		secondaryColor: pool.SecondaryColor,
		hasSecondary:   pool.HasSecondary,
		active:         pool.Active && !disabled,
		variant:        o.Variant,
		primaryFrac:    primaryFrac,
		secondaryFrac:  secondaryFrac,
		primaryTier:    proj.PrimaryTier,
		secondaryTier:  proj.SecondaryTier,
		hovered:        hovered,
		selected:       o.Selected && !disabled,
		hasCenterText:  proj.CenterText != "",
		wavePhase:      metercore.RestingWavePhase,
	}
	paths := ui.Local(root, "wave-paths", func() wavePaths { return wavePaths{} })
	secondaryTone := semanticToneSpec(tok, proj.SecondaryTier, pool.SecondaryColor)
	colors := poolColors{
		primary:        semanticToneSpec(tok, proj.PrimaryTier, pool.Color),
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
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			anim.settle(proj.PrimaryTarget, proj.SecondaryTarget, hovered)
			return
		}
		paint := params
		if owner != nil && owner.disabledAtPaint(c) {
			paint.primaryFrac, paint.secondaryFrac = proj.PrimaryTarget, proj.SecondaryTarget
			anim.settle(proj.PrimaryTarget, proj.SecondaryTarget, hovered)
		} else if !still {
			anim.ripple(p, interactivePace, &paint, proj.PrimaryTarget, proj.SecondaryTarget)
		}
		paintPool(p, r, paint, colors, paths)
	})

	hasCenterText := proj.CenterText != ""
	if hasCenterText || proj.Badge != "" {
		root.Children(func() {
			if hasCenterText {
				txtColor := centerNumeralColor(tok, proj.PrimaryTier, primaryFrac)
				centerVal := math.NaN()
				if proj.PrimaryTier != metercore.HealthUnknown {
					centerVal = proj.PrimaryVal
				}
				motion.NumericText(c, proj.CenterText, centerVal, motion.NumericOptions{
					Animation:    &centerNumAnim,
					ReduceMotion: still,
				}).
					FontSize(proj.CenterFontSize).
					FontWeight(600).
					TextColor(txtColor).
					SingleLine().
					AccessHidden(true)
			}
			if proj.Badge != "" {
				ui.Box(c).Absolute().Bottom(-1).End(-1).
					Height(proj.BadgeHeight).MinWidth(proj.BadgeHeight).Padding(0, proj.BadgePadH).
					Radius(proj.BadgeHeight/2).Center().
					Background(tok.Surface.Raised).Border(theme.BorderWidthBase, tok.Border.Base).
					AccessHidden(true).
					Children(func() {
						ui.Text(c, proj.Badge).
							FontSize(proj.BadgeFontSize).
							FontWeight(650).
							TextColor(tok.Text.Secondary).
							SingleLine().
							AccessHidden(true)
					})
			}
		})
	}

	return root
}

func centerNumeralColor(tok theme.Tokens, tier metercore.HealthTier, primaryFrac float32) ui.Color {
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

func accessiblePoolValue(c *ui.Context, pool Pool, primaryVal float64, primaryTier metercore.HealthTier, secondaryVal float64, secondaryTier metercore.HealthTier) string {
	var primaryText string
	switch {
	case primaryTier == metercore.HealthUnknown:
		primaryText = i18n.Text(c, "quotaPoolUnknown", nil)
	case primaryVal <= 0:
		primaryText = i18n.Text(c, "quotaPoolDepleted", nil)
	default:
		primaryText = fmt.Sprintf("%s %d%%", i18n.Text(c, "quotaPoolLeft", nil), int(math.Round(primaryVal)))
	}
	if !pool.HasSecondary {
		return primaryText
	}
	var secondaryText string
	if secondaryTier == metercore.HealthUnknown {
		secondaryText = i18n.Text(c, "quotaPoolUnknown", nil)
	} else {
		secondaryText = fmt.Sprintf("%s %d%%", i18n.Text(c, "quotaPoolSecondaryWindow", nil), int(math.Round(secondaryVal)))
	}
	return primaryText + ", " + secondaryText
}
