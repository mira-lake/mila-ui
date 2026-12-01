package expandabletext

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures a plain-text preview. Lines defaults to three. FontSize
// defaults to the current theme; LineHeight is a multiplier, defaulting to 1.6.
// Font defaults to the theme family. Empty MoreLabel and LessLabel use the
// current locale. ReduceMotion also honors the system.
// Lines is a maximum line-box budget; trailing empty preview lines are omitted.
// The component has no content slot: links are literal, never hidden controls.
type Options struct {
	Lines                      int
	FontSize, LineHeight       float32
	Font, MoreLabel, LessLabel string
	ReduceMotion               bool
	// FadeBackground uses a painted edge over this opaque host surface instead
	// of masking the entire text viewport. Translucent values keep the alpha mask.
	FadeBackground ui.Color
	// Duration sets the height transition time; nonpositive values use 240 ms.
	Duration time.Duration
	// Ease uses native easing; nil uses ui.EaseOut. Use a monotone 0..1 curve.
	Ease ui.Easing
}

type measurement struct {
	value                            string
	font                             ui.Font
	primed, overflow                 bool
	lines                            int
	width, preview, fadeHeight, full float32
}

// Text displays value without modifying it. Keep expanded with the original
// object and window, and key each instance by stable object ID before calling.
// A nil expanded pointer keeps the complete text open. Replacing or appending
// value never resets host state. Native selection is available only when fully
// open (and for short text); while folding it is disabled to prevent invisible
// selection/focus. Full-text copy belongs to the host and always uses value.
// The full plain text remains accessible while visually clamped. The returned
// element is build-scoped, not persistent state.
func Text(c *ui.Context, expanded *bool, value string, o Options) ui.Element {
	t := c.Theme()
	tok := theme.TokensOf(c)
	size := positive(o.FontSize, t.FontSize)
	leading := positive(o.LineHeight, 1.6)
	lines := o.Lines
	if lines <= 0 {
		lines = 3
	}
	family := o.Font
	if family == "" {
		family = t.Font
	}
	font := ui.Font{Family: family, Size: size, Weight: 400, LineHeight: leading, Lang: c.Locale()}
	more, less := o.MoreLabel, o.LessLabel
	if more == "" {
		more = i18n.Text(c, "expandableTextMore", nil)
	}
	if less == "" {
		less = i18n.Text(c, "expandableTextLess", nil)
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(4)
	cache := ui.Local(root, "measurement", func() measurement { return measurement{} })
	reduceMotion := motion.Reduced(c, o.ReduceMotion)
	return root.Children(func() {
		c.Key("body")
		clip := ui.Column(c).FillWidth().MinWidth(0).Shrink(0).ClipY()
		var body ui.Element
		clip.Children(func() {
			c.Key("text")
			body = ui.Text(c, value).FillWidth().MinWidth(0).Shrink(0).Font(font.Family).FontSize(font.Size).FontWeight(font.Weight).LineHeight(font.LineHeight).PreserveSpaces().Lang(font.Lang)
		})
		width := clip.LayoutBounds().W
		full := body.LayoutBounds().H
		changed := width > 0 && (cache.lines != lines || cache.value != value || cache.font != font || cache.width != width)
		if changed {
			layout := ui.ShapeText(value, font, width)
			_, full = layout.Size()
			preview, fadeHeight, overflow := previewMeasure(layout, value, lines)
			*cache = measurement{primed: true, value: value, font: font, width: width, full: full, lines: lines, preview: preview, fadeHeight: fadeHeight, overflow: overflow}
		} else if width > 0 {
			full = cache.full
		}

		open := expanded == nil || *expanded
		limit := cache.preview
		if width <= 0 {
			limit = float32(lines) * size * leading
			// Bound the first folded paint while actual wrapping is unknown.
			// A maximum lets short text keep its natural height.
			if !open {
				clip.MaxHeight(limit)
			}
		}
		overflow := cache.overflow && expanded != nil
		target := full
		if overflow && !open {
			target = limit
		}
		duration := o.Duration
		if duration <= 0 {
			duration = 240 * time.Millisecond
		}
		height := target
		if reduceMotion || changed || c.WindowHidden() || !root.InView() {
			clip.Jump("height", target)
		} else {
			height = clip.AnimateTo("height", target, ui.Animation{Duration: duration, Ease: o.Ease})
		}
		if !cache.primed {
			cache.primed = true
			c.Invalidate()
		}
		if open && height >= full || width > 0 && !overflow {
			body.Selectable()
		} else {
			body.Unselectable()
		}
		bg, fadeHeight := o.FadeBackground, cache.fadeHeight
		fade := float32(0)
		// Let the native text determine the resting open height, including
		// inherited typography that ShapeText cannot measure.
		if overflow && height < full {
			clip.Height(height)
			fade = min(float32(1), (full-height)/max(1, fadeHeight))
			if bg.A != 255 {
				// The mask uses alpha only. Control border is opaque even
				// when the host overrides its canvas with a translucent color.
				coverage := tok.Border.Control
				start := max(float32(0), 1-fadeHeight/max(1, height))
				clip.MaskLinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
					{Color: coverage, At: 0}, {Color: coverage, At: start},
					{Color: coverage.Alpha(1 - fade), At: 1},
				}})
			}
		}
		services := c.Services()
		// DrawOver has a single slot. Keep the width notification active
		// even when painting the opaque edge, without retaining build values.
		clip.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if r.W != width {
				services.Invalidate()
			}
			if bg.A == 255 && fade > 0 {
				h := min(fadeHeight, r.H)
				r.Y, r.H = r.Y+r.H-h, h
				p.FillGradient(r, ui.LinearGradient{From: ui.Transparent, To: bg.Alpha(fade), Angle: 180}, 0)
			}
		})
		if !overflow {
			return
		}
		c.Key("toggle")
		label := more
		if open {
			label = less
		}
		b := ui.ButtonBase(c).AlignSelf(ui.Start).MinHeight(28).Padding(2, 4).MarginStart(-4).Gap(5).
			AlignItems(ui.Center).Label(label).Expanded(open).Cursor(ui.CursorPointer)
		// One geometric progress keeps the label and chevron in step with
		// height, including a mid-flight reversal and reduced motion.
		var progress float32
		if denom := full - limit; denom > 0 {
			progress = max(float32(0), min(1, (height-limit)/denom))
		}
		ink := tok.Text.Muted
		if b.Pressed() {
			ink = tok.Action.OnGhost
			b.Background(tok.Action.GhostPressed)
		} else if b.Hovered() {
			ink = tok.Action.OnGhost
			b.Background(tok.Action.GhostHover)
		}
		b.Radius(tok.Radius.Control)

		b.Children(func() {
			mw, _ := c.MeasureText(0, ui.Span{Font: t.Font, Text: more, Size: tok.Typography.Label})
			lw, _ := c.MeasureText(0, ui.Span{Font: t.Font, Text: less, Size: tok.Typography.Label})
			ui.Box(c).Width(max(mw, lw)).Children(func() {
				// Reserve the wider label; only the button exposes a name.
				ui.Text(c, more).FontSize(tok.Typography.Label).TextColor(ink).Opacity(1 - progress).AccessHidden(true)
				ui.Text(c, less).Absolute().Start(0).Top(0).FontSize(tok.Typography.Label).TextColor(ink).Opacity(progress).AccessHidden(true)
			})
			ui.Icon(c, icons.ChevronDown()).Size(12, 12).TextColor(ink).Rotate(180 * progress)
		})
		b.OnClick(func() { *expanded = !*expanded })
	})
}

func positive(v, fallback float32) float32 {
	if v <= 0 || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return fallback
	}
	return v
}
