package quotapool

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	levelAnimDuration = 220 * time.Millisecond
	rippleDuration    = 720 * time.Millisecond
	restingWavePhase  = 0.55
)

var (
	centerNumAnim    = ui.Animation{Duration: levelAnimDuration}
	hoverScaleSpring = ui.Animation{Spring: ui.SpringOptions{Stiffness: 360, Damping: 26}}
)

type indicatorAnimState struct {
	initialized   bool
	lastPrimary   float32
	lastSecondary float32
	wasHovered    bool
	rippleStart   time.Time
}

func (s *indicatorAnimState) settle(primary, secondary float32, hovered bool) {
	*s = indicatorAnimState{initialized: true, lastPrimary: primary, lastSecondary: secondary, wasHovered: hovered}
}

func (s *indicatorAnimState) ripple(p *ui.Painter, pace motion.FramePace, paint *poolPaintParams, primary, secondary float32) {
	if !s.initialized {
		s.settle(primary, secondary, paint.hovered)
		return
	}
	changed := math.Abs(float64(primary-s.lastPrimary)) > 0.002 || math.Abs(float64(secondary-s.lastSecondary)) > 0.002
	entered := paint.hovered && !s.wasHovered && paint.primaryTier != healthUnknown && primary > 0.001 && primary < 0.99
	if changed || entered {
		s.rippleStart = p.Now()
	}
	if changed {
		s.lastPrimary, s.lastSecondary = primary, secondary
	}
	s.wasHovered = paint.hovered
	if s.rippleStart.IsZero() {
		return
	}
	elapsed := p.Now().Sub(s.rippleStart)
	if elapsed >= rippleDuration {
		s.rippleStart = time.Time{}
		return
	}
	remain := 1 - elapsed.Seconds()/rippleDuration.Seconds()
	paint.wavePhase += elapsed.Seconds() * 5.2
	paint.waveEnergy = float32(remain * remain)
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
	size := clampSize(o.Size)
	primaryVal, primaryTier := classifyHealth(pool.Primary, pool.PrimaryUnknown, pool.WarnAt, pool.DangerAt)
	secondaryVal, secondaryTier := classifyHealth(pool.Secondary, pool.SecondaryUnknown || !pool.HasSecondary, pool.WarnAt, pool.DangerAt)
	if !pool.HasSecondary {
		secondaryTier = healthNormal
	}

	primaryTarget := float32(primaryVal / 100)
	if primaryTier == healthUnknown {
		primaryTarget = 0
	}
	secondaryTarget := float32(secondaryVal / 100)
	if !pool.HasSecondary || secondaryTier == healthUnknown {
		secondaryTarget = 0
	}

	label := o.Label
	if label == "" {
		label = pool.Label
	}
	if label == "" {
		label = i18n.Text(c, "quotaPoolLabel", nil)
	}
	if badge := shortBadgeText(pool.Badge); badge != "" {
		label = label + " · " + badge
	}

	valueText := accessiblePoolValue(c, pool, primaryVal, primaryTier, secondaryVal, secondaryTier)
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
		if primaryTier != healthUnknown {
			root.Role(ui.RoleMeter).Range(0, 100, primaryVal)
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

	centerText := ""
	if o.Variant == VariantCornerBadge && !o.HidePercent {
		centerText = formatCenterPercent(primaryVal, primaryTier, size)
	}
	if still {
		anim.settle(primaryTarget, secondaryTarget, hovered)
	}

	var primaryFrac, secondaryFrac float32
	if still {
		primaryFrac = root.Jump("qp-primary", primaryTarget)
		secondaryFrac = root.Jump("qp-secondary", secondaryTarget)
	} else {
		primaryFrac = root.AnimateTo("qp-primary", primaryTarget, ui.Animation{Duration: levelAnimDuration})
		secondaryFrac = root.AnimateTo("qp-secondary", secondaryTarget, ui.Animation{Duration: levelAnimDuration})
	}

	if interactive {
		targetScale := float32(1)
		pressed := !disabled && root.Pressed()
		focusVisible := !disabled && root.FocusVisible()
		if !disabled && !reduced {
			switch {
			case pressed:
				targetScale = 0.90
			case hovered || focusVisible:
				targetScale = 1.15
			case o.Selected:
				targetScale = 1.06
			}
		}
		var scale float32
		if still {
			scale = root.Jump("qp-scale", targetScale)
		} else {
			scale = root.AnimateTo("qp-scale", targetScale, hoverScaleSpring)
		}
		if math.Abs(float64(scale-1)) > 0.0005 {
			root.Scale(scale, scale)
		}
		switch {
		case hovered || focusVisible || pressed || scale > 1.02:
			root.ZIndex(2)
		case o.Selected && !disabled:
			root.ZIndex(1)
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
		primaryTier:    primaryTier,
		secondaryTier:  secondaryTier,
		hovered:        hovered,
		selected:       o.Selected && !disabled,
		hasCenterText:  centerText != "",
		wavePhase:      restingWavePhase,
	}
	paths := ui.Local(root, "wave-paths", func() wavePaths { return wavePaths{} })
	secondaryTone := semanticToneSpec(tok, secondaryTier, pool.SecondaryColor)
	colors := poolColors{
		primary:        semanticToneSpec(tok, primaryTier, pool.Color),
		secondaryMark:  secondaryTone.Mark,
		light:          tok.Mode == theme.AppearanceLight,
		black:          tok.Mode == theme.AppearanceBlack,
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
			anim.settle(primaryTarget, secondaryTarget, hovered)
			return
		}
		paint := params
		if owner != nil && owner.disabledAtPaint(c) {
			paint.primaryFrac, paint.secondaryFrac = primaryTarget, secondaryTarget
			anim.settle(primaryTarget, secondaryTarget, hovered)
		} else if !still {
			anim.ripple(p, interactivePace, &paint, primaryTarget, secondaryTarget)
		}
		paintPool(p, r, paint, colors, paths)
	})

	badge := shortBadgeText(pool.Badge)
	hasCenterText := centerText != ""
	if hasCenterText || badge != "" {
		root.Children(func() {
			if hasCenterText {
				fontSize := clampFloat32(size*0.285, 8.5, 22)
				if len(centerText) >= 4 {
					fontSize *= 0.84
				} else if len(centerText) == 3 && size <= 42 {
					fontSize *= 0.88
				}
				txtColor := centerNumeralColor(tok, primaryTier, primaryFrac)
				centerVal := math.NaN()
				if primaryTier != healthUnknown {
					centerVal = primaryVal
				}
				motion.NumericText(c, centerText, centerVal, motion.NumericOptions{
					Animation:    &centerNumAnim,
					ReduceMotion: still,
				}).
					FontSize(fontSize).
					FontWeight(600).
					TextColor(txtColor).
					SingleLine().
					AccessHidden(true)
			}
			if badge != "" {
				badgeFont := clampFloat32(size*0.195, 6.8, 11.5)
				badgeH := clampFloat32(size*0.30, 10.5, 18.0)
				padH := clampFloat32(size*0.085, 2.2, 5.0)
				ui.Box(c).Absolute().Bottom(-1).End(-1).
					Height(badgeH).MinWidth(badgeH).Padding(0, padH).
					Radius(badgeH/2).Center().
					Background(tok.Surface.Raised).Border(theme.BorderWidthBase, tok.Border.Base).
					AccessHidden(true).
					Children(func() {
						ui.Text(c, badge).
							FontSize(badgeFont).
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

func centerNumeralColor(tok theme.Tokens, tier healthTier, primaryFrac float32) ui.Color {
	switch tier {
	case healthUnknown:
		return tok.Text.Muted
	case healthDanger:
		if primaryFrac <= 0.45 {
			return tok.Status.Danger.Text
		}
		return tok.Text.Primary
	case healthWarn:
		if primaryFrac <= 0.45 && tok.Mode != theme.AppearanceLight {
			return tok.Status.Warning.Text
		}
		return tok.Text.Primary
	default:
		return tok.Text.Primary
	}
}

func accessiblePoolValue(c *ui.Context, pool Pool, primaryVal float64, primaryTier healthTier, secondaryVal float64, secondaryTier healthTier) string {
	var primaryText string
	switch {
	case primaryTier == healthUnknown:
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
	if secondaryTier == healthUnknown {
		secondaryText = i18n.Text(c, "quotaPoolUnknown", nil)
	} else {
		secondaryText = fmt.Sprintf("%s %d%%", i18n.Text(c, "quotaPoolSecondaryWindow", nil), int(math.Round(secondaryVal)))
	}
	return primaryText + ", " + secondaryText
}
