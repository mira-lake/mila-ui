package quotapool

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
	centerDown    bool
	wasHovered    bool
	rippleStart   time.Time
	rippleUntil   time.Time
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

	var root ui.Element
	if interactive {
		root = ui.ButtonBase(c).Size(size, size).Shrink(0).Center().Radius(size / 2).
			Label(label).Value(valueText).Disabled(pool.Disabled)
		if !root.IsDisabled() {
			root.Cursor(ui.CursorPointer)
		}
		if o.OnClick != nil {
			root.OnClick(o.OnClick)
		}
	} else {
		root = ui.Box(c).Size(size, size).Shrink(0).Center().Radius(size / 2).
			Label(label).Value(valueText)
		if primaryTier != healthUnknown {
			root.Role(ui.RoleMeter).Range(0, 100, primaryVal)
		} else {
			root.Role(ui.RoleGroup)
		}
	}

	disabled := pool.Disabled || root.IsDisabled()
	anim := ui.Local(root, "quotapool-anim", func() indicatorAnimState { return indicatorAnimState{} })
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	still := reduced || disabled
	now := c.Now()
	hovered := !disabled && root.Hovered()

	centerText := ""
	if o.Variant == VariantCornerBadge && !o.HidePercent {
		centerText = formatCenterPercent(pool, size)
	}
	if !anim.initialized {
		anim.initialized = true
		anim.lastPrimary = primaryTarget
		anim.lastSecondary = secondaryTarget
		anim.wasHovered = hovered
	} else {
		if math.Abs(float64(primaryTarget-anim.lastPrimary)) > 0.002 ||
			math.Abs(float64(secondaryTarget-anim.lastSecondary)) > 0.002 {
			if !still && !c.WindowHidden() {
				anim.rippleStart = now
				anim.rippleUntil = now.Add(rippleDuration)
			}
			anim.centerDown = primaryTarget < anim.lastPrimary
			anim.lastPrimary = primaryTarget
			anim.lastSecondary = secondaryTarget
		}
		if hovered && !anim.wasHovered && !still && !c.WindowHidden() && primaryTier != healthUnknown && primaryTarget > 0.001 && primaryTarget < 0.99 {
			anim.rippleStart = now
			anim.rippleUntil = now.Add(rippleDuration)
		}
		anim.wasHovered = hovered
	}
	if still || c.WindowHidden() {
		anim.rippleStart = time.Time{}
		anim.rippleUntil = time.Time{}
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
		if !disabled {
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
			scale = root.Jump("qp-scale", 1)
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

	rippleStart := anim.rippleStart
	rippleUntil := anim.rippleUntil
	selected := o.Selected && !disabled
	variant := o.Variant
	paintPoolCopy := pool
	paintPoolCopy.Disabled = disabled

	root.Draw(func(p *ui.Painter, r ui.Rect) {
		wavePhase := restingWavePhase
		var waveEnergy float32
		if !still && !rippleUntil.IsZero() {
			tNow := p.Now()
			if tNow.Before(rippleUntil) {
				elapsed := tNow.Sub(rippleStart).Seconds()
				remain := rippleUntil.Sub(tNow).Seconds() / rippleDuration.Seconds()
				if remain < 0 {
					remain = 0
				}
				wavePhase = restingWavePhase + elapsed*5.2
				waveEnergy = float32(remain * remain)
				p.AnimationFrame()
			}
		}

		paintPool(p, r, poolPaintParams{
			pool:          paintPoolCopy,
			variant:       variant,
			primaryFrac:   primaryFrac,
			secondaryFrac: secondaryFrac,
			primaryTier:   primaryTier,
			secondaryTier: secondaryTier,
			wavePhase:     wavePhase,
			waveEnergy:    waveEnergy,
			hovered:       hovered,
			selected:      selected,
			hasCenterText: centerText != "",
		})
	})

	t := c.Theme()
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
				txtColor := centerNumeralColor(t, primaryTier, primaryFrac, pool.Color)
				txt := ui.Text(c, centerText).
					FontSize(fontSize).
					FontWeight(600).
					FontFeatures("tnum").
					TextColor(txtColor).
					SingleLine().
					AccessHidden(true)
				if !still {
					txt.ContentTransition(ui.ContentTransition{
						Numeric:   true,
						Down:      anim.centerDown,
						Animation: &centerNumAnim,
					})
				}
			}
			if badge != "" {
				tok := theme.TokensFor(t)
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

func centerNumeralColor(t *ui.Theme, tier healthTier, primaryFrac float32, _ ui.Color) ui.Color {
	tok := theme.TokensFor(t)
	switch tier {
	case healthUnknown:
		return tok.Text.Muted
	case healthDanger:
		if primaryFrac <= 0.45 {
			return tok.Status.Danger.Text
		}
		return tok.Text.Primary
	case healthWarn:
		if primaryFrac <= 0.45 && t.Dark {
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
