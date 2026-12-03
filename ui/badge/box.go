package badge

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type badgeExitSnapshot struct {
	opts Options
	text string
}

func badgeDisabledState(el ui.Element) *bool {
	disabled := el.IsDisabled()
	late := ui.Local(el, "badge-disabled", func() bool { return disabled })
	if disabled {
		*late = true
	}
	return late
}

func watchBadgeMotion(c *ui.Context, el ui.Element, late *bool, active bool) {
	if el.IsDisabled() || (!active && !*late) {
		return
	}
	watch := paintutil.BindDisabledWatch(c, el)
	el.Draw(func(_ *ui.Painter, _ ui.Rect) { watch.Sample(c, late) })
}

// The target can create its own keyed children in the same scope.
type badgeBoxKey string

type cutoutScopeKey struct{}

func scopedCutoutColor(c *ui.Context) *ui.Color {
	return ui.Local(c.Root(), cutoutScopeKey{}, func() ui.Color { return ui.Color{} })
}

// WithCutoutColor supplies the painted backdrop for corner badges built
// synchronously inside build. Use it inside a card or panel's Children callback.
// A nested scope can supply a different backdrop. A zero color restores the
// theme canvas fallback. Explicit badge colors and NoCutout still take precedence.
func WithCutoutColor(c *ui.Context, color ui.Color, build func()) {
	current := scopedCutoutColor(c)
	previous := *current
	*current = color
	defer func() { *current = previous }()
	build()
}

// BadgeBox wraps target without changing target's layout dimensions and anchors
// a corner count, dot or presence badge over it. Toggling Invisible (or Count
// dropping to zero without ShowZero) scales the badge smoothly around its
// corner anchor and omits the overlay node once settled at zero. The overlay
// leaves pointer input to the target.
func BadgeBox(c *ui.Context, o Options, target func()) ui.Element {
	wrap := ui.Row(c).Shrink(0).Center().Disabled(o.Disabled)

	visible := BadgeVisible(o)
	last := ui.Local(wrap, "mila-badge-last", func() badgeExitSnapshot { return badgeExitSnapshot{} })

	targetScale := float32(0)
	if visible {
		targetScale = 1
	}
	wrapLate := badgeDisabledState(wrap)
	var scale float32
	const scaleKey = "mila-badge-scale"
	reduceMotion := motion.Reduced(c, o.ReduceMotion) || *wrapLate || c.WindowHidden() ||
		!wrap.InView()
	if reduceMotion {
		scale = wrap.Jump(scaleKey, targetScale)
	} else {
		anim := ui.Animation{Duration: 140 * time.Millisecond}
		if visible {
			anim = ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: .12}}
		}
		scale = wrap.AnimateTo(scaleKey, targetScale, anim)
	}

	watchBadgeMotion(c, wrap, wrapLate, !wrap.Settled(scaleKey))

	wrap.Children(func() {
		if target != nil {
			target()
		}
		if scale <= .01 {
			if !visible {
				*last = badgeExitSnapshot{}
			}
			return
		}

		if visible {
			*last = badgeExitSnapshot{opts: o, text: BadgeDisplayText(o)}
		}
		renderOpts := last.opts
		// The outgoing glyph is paint-only while it scales away.
		renderOpts.Decorative = renderOpts.Decorative || !visible

		tok := theme.TokensOf(c)
		cutout := renderOpts.CutoutColor
		if !renderOpts.NoCutout && cutout.A == 0 {
			cutout = *scopedCutoutColor(c)
			if cutout.A == 0 {
				cutout = tok.Surface.Canvas
			}
		}
		ringWidth := float32(0)
		if !renderOpts.NoCutout && cutout.A != 0 {
			ringWidth = 2
			if renderOpts.Size == BadgeSmall {
				ringWidth = 1.5
			}
		}

		anchor := renderOpts.Anchor
		if renderOpts.Presence != PresenceNone && !renderOpts.AnchorSet && anchor == BadgeTopEnd {
			anchor = BadgeBottomEnd
		}
		insetPct := float32(0)
		if renderOpts.Overlap == BadgeCircular {
			insetPct = badgeCircularInsetPct
		}

		rtl := c.Direction() == ui.RightToLeft
		onRight := (anchor == BadgeTopEnd || anchor == BadgeBottomEnd) != rtl
		onBottom := anchor == BadgeBottomEnd || anchor == BadgeBottomStart

		c.Key(badgeBoxKey("indicator"))
		ind := renderBadgeIndicator(c, tok, renderOpts, last.text, cutout, ringWidth, true).Absolute().ZIndex(1).IgnoreInput(true)
		overhang := float32(50)
		if renderOpts.Size == BadgeSmall && renderOpts.Overlap == BadgeRectangular {
			overhang = 34
		}
		tx, ty := -overhang, -overhang
		if onRight {
			ind.RightPercent(insetPct)
			tx = overhang
		} else {
			ind.LeftPercent(insetPct)
		}
		if onBottom {
			ind.BottomPercent(insetPct)
			ty = overhang
		} else {
			ind.TopPercent(insetPct)
		}
		if scale < .999 || scale > 1.001 {
			ind.Scale(scale, scale)
		}
		x, y := badgeOffset(renderOpts.Offset[0]), badgeOffset(renderOpts.Offset[1])
		if x != 0 || y != 0 {
			ind.Translate(x, y)
		}
		ind.TranslatePercent(tx, ty)
	})
	return wrap
}

func badgeOffset(v float32) float32 {
	if v >= -math.MaxFloat32 && v <= math.MaxFloat32 {
		return v
	}
	return 0
}
