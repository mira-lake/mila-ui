package buttonface

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TextLabel holds the normalized static or reactive form of a button label.
type TextLabel struct {
	Read    func() string
	Live    bool
	Initial string
}

// Label normalizes any ui.StringValue into a TextLabel.
func Label[S ui.StringValue](label S) TextLabel {
	read, live, initial := readers.String(label)
	return TextLabel{Read: read, Live: live, Initial: initial}
}

// LiveLabel builds a dynamic TextLabel backed by read, or an empty static label
// when read is nil.
func LiveLabel(read prop.Text) TextLabel {
	if read == nil {
		return TextLabel{Read: readers.Empty}
	}
	return TextLabel{Read: read, Live: true, Initial: ui.Untrack(read)}
}

// BindTextLabel binds label onto el's accessible name, avoiding reactive
// subscriptions when the label is static.
func BindTextLabel(el ui.Element, label TextLabel) {
	if label.Live {
		el.Label(label.Read)
	} else {
		el.Label(label.Initial)
	}
}

// BindTextTooltip binds label onto el's tooltip, avoiding reactive
// subscriptions when the label is static.
func BindTextTooltip(el ui.Element, label TextLabel) {
	if label.Live {
		el.Tooltip(label.Read)
	} else {
		el.Tooltip(label.Initial)
	}
}

// MeasureLabelWidth measures a medium-weight button label under tok at fontSize.
func MeasureLabelWidth(c *ui.Context, tok *theme.Tokens, label string, fontSize float32) float32 {
	if label == "" || c == nil {
		return 0
	}
	var font string
	if tok != nil && tok.Native != nil {
		font = tok.Native.Font
	}
	if font != "" {
		return c.ShapeText(label, s.Of(s.Font(font), s.FontSize(fontSize), s.FontWeight(s.Medium), s.SingleLine(true)), 0).Width
	}
	return c.ShapeText(label, s.Of(s.FontSize(fontSize), s.FontWeight(s.Medium), s.SingleLine(true)), 0).Width
}

// ContentOptions configures default icon, label, custom content, and outline
// progress children inside a styled button.
type ContentOptions struct {
	Style     Style
	Icon      func() *ui.SVG
	EndIcon   func() *ui.SVG
	Progress  bool
	IconAngle prop.Float32
	// TrackIcon supplies the host's availability policy for a rotating slot.
	// A slot without an availability source applies its angle immediately.
	TrackIcon func(ui.Element) prop.Bool
	Content   func()
}

// LiveButton builds a labeled button with the host control's focus policy.
func LiveButton(label prop.Text, o ContentOptions, cfg StyleOpts) ui.Element {
	b := ui.ButtonBase()
	cfg.ApplySize = true
	cfg.TabStop = prop.True
	StyleButton(b, o.Style, cfg)
	text := LiveLabel(label)
	BindTextLabel(b, text)
	RenderContent(b, text, o, cfg.VariantRead, nil)
	if o.Style.IconOnly {
		BindTextTooltip(b, text)
	}
	return b
}

// RenderTrailing adds a decorative trailing icon matching size when icon is non-nil.
func RenderTrailing(icon func() *ui.SVG, size Size) {
	if icon == nil {
		return
	}
	sz := size.IconSize()
	ui.Icon(icon).Style(s.Width(sz), s.Height(sz), s.NoShrink(true)).AccessHidden(true).
		Hidden(func() bool { return icon() == nil })
}

// RenderContent mounts default or custom button children onto b and attaches
// outline progress when Progress and Style.Busy are set.
func RenderContent(
	b ui.Element,
	label TextLabel,
	o ContentOptions,
	variantRead func() Variant,
	radiiFn func(*theme.Tokens) [4]float32,
) {
	if !b.Valid() {
		return
	}
	hasLeading := o.Icon != nil || o.Style.IconOnly

	if o.Content != nil {
		b.Children(o.Content)
	} else {
		b.Children(func() {
			if hasLeading {
				Icon(o)
			}
			if !o.Style.IconOnly {
				if label.Live {
					ui.Text(label.Read).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
				} else {
					ui.Text(label.Initial).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
				}
				RenderTrailing(o.EndIcon, o.Style.Size)
			}
		})
	}

	if o.Progress && o.Style.Busy != nil {
		AttachProgress(b, o.Style.Busy, o.Style, variantRead, radiiFn)
	}
}

// Icon mounts the leading icon slot for a styled button, including optional
// reduced-motion-aware rotation driven by o.IconAngle.
func Icon(o ContentOptions) {
	sz := o.Style.Size.IconSize()
	slot := ui.Box().Style(
		s.Width(sz),
		s.Height(sz),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
	).AccessHidden(true)
	if !o.Style.IconOnly && o.Icon != nil {
		iconFn := o.Icon
		slot.Hidden(func() bool { return iconFn() == nil })
	}
	slot.Children(func() {
		if o.Icon == nil {
			return
		}
		iconFn := o.Icon
		glyph := ui.Icon(iconFn).Style(s.Width(sz), s.Height(sz)).AccessHidden(true)
		if o.Style.IconOnly {
			glyph.Hidden(func() bool { return iconFn() == nil })
		}
		if o.IconAngle != nil {
			angleFn := o.IconAngle
			reduced := motion.Reduced()
			var canAnimate prop.Bool
			if o.TrackIcon != nil {
				canAnimate = o.TrackIcon(slot)
			}
			anim := ui.NewAnimated(0, ui.Animation{Duration: 200 * time.Millisecond})
			initialized := false
			readers.WatchUint64(func() uint64 {
				angle := angleFn()
				if math.IsNaN(float64(angle)) || math.IsInf(float64(angle), 0) {
					angle = anim.Target()
				}
				bits := uint64(math.Float32bits(angle)) << 1
				if reduced.Get() || !prop.ReadBool(canAnimate) || o.Style.IconOnly && iconFn() == nil {
					bits |= 1
				}
				return bits
			}, func(next, _ uint64) {
				angle := math.Float32frombits(uint32(next >> 1))
				if !initialized || next&1 != 0 {
					initialized = true
					anim.Jump(angle)
				} else {
					anim.Set(angle)
				}
			})
			glyph.Style(ui.LivePose(ui.AnimatedPose{Rotate: anim}))
		}
	})
}
