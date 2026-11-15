package expandabletext

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
)

// Options configures a plain-text preview. Lines defaults to three. FontSize
// defaults to the current theme; LineHeight is a multiplier, defaulting to 1.6.
// Font defaults to the theme family. MoreLabel and LessLabel are host-localized
// and default to Read more and Show less. ReduceMotion also honors the system.
// The component has no content slot: links are literal, never hidden controls.
type Options struct {
	Lines                      int
	FontSize, LineHeight       float32
	Font, MoreLabel, LessLabel string
	ReduceMotion               bool
}

type measurement struct {
	value, family, locale      string
	primed                     bool
	width, size, leading, full float32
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
	size := positive(o.FontSize, c.Theme().FontSize)
	leading := positive(o.LineHeight, 1.6)
	lines := o.Lines
	if lines <= 0 {
		lines = 3
	}
	family := o.Font
	if family == "" {
		family = c.Theme().Font
	}
	more, less := o.MoreLabel, o.LessLabel
	if more == "" {
		more = "Read more"
	}
	if less == "" {
		less = "Show less"
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(4)
	cache := ui.Local(root, "measurement", func() measurement { return measurement{} })
	return root.Children(func() {
		c.Key("body")
		clip := ui.Column(c).FillWidth().MinWidth(0).Shrink(0).ClipY()
		var body ui.Element
		clip.Children(func() {
			c.Key("text")
			body = ui.Text(c, value).FillWidth().MinWidth(0).Shrink(0).Font(family).FontSize(size).FontWeight(400).LineHeight(leading).PreserveSpaces().Lang(c.Locale())
		})
		width := clip.LayoutBounds().W
		services := c.Services()
		// Bounds belong to the committed layout. Request one settling build if
		// this frame lays out a different width; retain no element or Context.
		clip.DrawOver(func(_ *ui.Painter, r ui.Rect) {
			if r.W != width {
				services.Invalidate()
			}
		})
		full := body.Bounds().H
		changed := width > 0 && (cache.value != value || cache.locale != c.Locale() || cache.family != family || cache.width != width || cache.size != size || cache.leading != leading)
		if changed {
			layout := ui.ShapeText(value, ui.Font{Family: family, Size: size, Weight: 400, LineHeight: leading, Lang: c.Locale()}, width)
			_, full = layout.Size()
			*cache = measurement{primed: true, locale: c.Locale(), value: value, family: family, width: width, size: size, leading: leading, full: full}
		} else if width > 0 {
			full = cache.full
		}

		limit := float32(lines) * size * leading
		overflow := full > limit+.5 && expanded != nil
		open := expanded == nil || *expanded
		target := full
		if overflow && !open {
			target = limit
		}
		height := target
		if o.ReduceMotion || changed || !root.InView() {
			clip.Jump("height", target)
		} else {
			height = clip.AnimateTo("height", target, ui.Animation{Duration: 420 * time.Millisecond})
		}
		if full > 0 {
			clip.Height(height)
		} else if !cache.primed {
			cache.primed = true
			c.Invalidate()
		}
		if !overflow || open && height >= full-.5 {
			body.Selectable()
		}
		// Coverage fades the glyphs themselves, so every underlying surface works.
		if overflow && height < full-.5 {
			fade := min(float32(1), (full-height)/max(1, size*leading))
			start := max(float32(0), 1-size*leading/max(1, height))
			clip.MaskLinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: ui.RGB(255, 255, 255), At: 0}, {Color: ui.RGB(255, 255, 255), At: start},
				{Color: ui.RGB(255, 255, 255).Alpha(1 - fade), At: 1},
			}})
		}
		c.Key("toggle")
		label := more
		if open {
			label = less
		}
		b := ui.ButtonBase(c).AlignSelf(ui.Start).MinHeight(28).Padding(2, 4).Gap(5).
			AlignItems(ui.Center).Label(label).Expanded(open).Hidden(!overflow).Cursor(ui.CursorPointer)
		progress := float32(0)
		if open {
			progress = 1
		}
		if o.ReduceMotion || !root.InView() {
			b.Jump("label", progress)
		} else {
			progress = b.AnimateTo("label", progress, ui.Animation{Duration: 180 * time.Millisecond})
		}
		b.Children(func() {
			mw, _ := c.MeasureText(0, ui.Span{Text: more, Size: 13})
			lw, _ := c.MeasureText(0, ui.Span{Text: less, Size: 13})
			ui.Box(c).Width(max(mw, lw)).Children(func() {
				// Both labels own layout space; only the button exposes a name.
				ui.Text(c, more).FontSize(13).TextColor(c.Theme().TextMuted).Opacity(1 - progress).AccessHidden(true)
				ui.Text(c, less).Absolute().Start(0).Top(0).FontSize(13).TextColor(c.Theme().TextMuted).Opacity(progress).AccessHidden(true)
			})
			ui.Icon(c, icons.ChevronDown()).Size(12, 12).TextColor(c.Theme().TextMuted).Rotate(180 * progress)
		})
		if overflow {
			b.OnClick(func() { *expanded = !*expanded })
		}
	})
}

func positive(v, fallback float32) float32 {
	if v <= 0 || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		return fallback
	}
	return v
}
