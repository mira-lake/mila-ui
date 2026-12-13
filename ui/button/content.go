package button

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

// Options selects content for an ordinary action, independently of its face.
// Icon and EndIcon return decorative, caller-supplied, read-only SVG resources.
type Options struct {
	Style   Style
	Icon    func() *ui.SVG
	EndIcon func() *ui.SVG
	// Progress paints a traveling line on the outline while Busy, without changing content.
	// Reduced motion uses a static outline. It never starts work.
	Progress bool
	// IconAngle returns a target rotation in degrees, animated through native MyGo.
	// The caller owns the target. Reduced motion applies it immediately.
	IconAngle func() float32
	// Content replaces the default icon and label children inside the styled
	// button when non-nil while preserving Label(label), focus ring,
	// hover/press surface, OLED borders, and motion. Callers must still supply
	// a meaningful label for accessibility.
	Content func()
}

// Button builds a native action with shared appearance and explicit content.
// OnClick runs the caller's action; the library never changes Busy or claims
// completion.
func Button[S ui.StringValue](label S, o Options) ui.Element {
	return buildButton(buttonLabel(label), o, styleInternalOpts{applySize: true, tabStop: prop.True}, nil)
}

type textLabel struct {
	read    func() string
	live    bool
	initial string
}

func buttonLabel[S ui.StringValue](label S) textLabel {
	read, live, initial := readers.String(label)
	return textLabel{read, live, initial}
}

func buildButton(label textLabel, o Options, cfg styleInternalOpts, radiiFn func(*theme.Tokens) [4]float32) ui.Element {
	b := ui.ButtonBase()
	styleButtonInternal(b, o.Style, cfg)
	readLabel, labelDyn, initLabel := label.read, label.live, label.initial
	bindTextLabel(b, readLabel, labelDyn, initLabel)
	renderContentInternal(b, readLabel, labelDyn, initLabel, o, cfg.variantRead, radiiFn)
	if o.Style.IconOnly {
		bindTextTooltip(b, readLabel, labelDyn, initLabel)
	}
	return b
}

// IconButton builds a square action with a required meaningful label and tooltip.
// Busy keeps the glyph and paints progress around the outline.
func IconButton[S ui.StringValue](label S, icon *ui.SVG, style Style) ui.Element {
	style.IconOnly = true
	return Button(label, Options{Style: style, Icon: staticSVG(icon), Progress: true})
}

// LoadingButton paints progress on the outline without inserting content. It shares
// Button's native action semantics; the host owns Busy and the actual outcome.
func LoadingButton[S ui.StringValue](label S, o Options) ui.Element {
	o.Progress = true
	return Button(label, o)
}

// RenderContent adds label and decorative icons to b, plus outline progress
// when requested and busy. A disabled target shows a static outline. It sets no
// action or accessible label.
func RenderContent[S ui.StringValue](b ui.Element, label S, o Options) {
	readLabel, labelDyn, initLabel := readers.String(label)
	renderContentInternal(b, readLabel, labelDyn, initLabel, o, nil, nil)
}

func renderTrailing(icon func() *ui.SVG, size Size) {
	if icon == nil {
		return
	}
	sz := size.IconSize()
	ui.Icon(icon).Style(s.Width(sz), s.Height(sz), s.NoShrink(true)).AccessHidden(true).
		Hidden(func() bool { return icon() == nil })
}

func renderContentInternal(
	b ui.Element,
	readLabel func() string,
	labelDyn bool,
	initLabel string,
	o Options,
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
				buttonIcon(o)
			}
			if !o.Style.IconOnly {
				if labelDyn {
					ui.Text(readLabel).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
				} else {
					ui.Text(initLabel).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
				}
				renderTrailing(o.EndIcon, o.Style.Size)
			}
		})
	}

	if o.Progress && o.Style.Busy != nil {
		attachButtonProgress(b, o.Style.Busy, o.Style, variantRead, radiiFn)
	}
}

func buttonIcon(o Options) {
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
		glyph := ui.Icon(iconFn).Style(s.Width(sz), s.Height(sz)).AccessHidden(true).
			Hidden(func() bool { return iconFn() == nil })
		if o.IconAngle != nil {
			angleFn := o.IconAngle
			reduced := motion.Reduced(false)
			initAngle := ui.Untrack(angleFn)
			anim := ui.NewAnimated(initAngle, ui.Animation{Duration: 200 * time.Millisecond})
			c := ui.Current()
			hidden := c.WindowHidden()
			readers.WatchUint64(func() uint64 {
				angle := angleFn()
				bits := uint64(math.Float32bits(angle)) << 1
				if reduced.Get() || hidden.Get() {
					bits |= 1
				}
				return bits
			}, func(next, _ uint64) {
				angle := math.Float32frombits(uint32(next >> 1))
				if next&1 != 0 {
					anim.Jump(angle)
				} else {
					anim.Set(angle)
				}
			})
			glyph.Style(ui.LivePose(ui.AnimatedPose{Rotate: anim}))
		}
	})
}
