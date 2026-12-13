package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ExpandingIconButton is a native action which reveals its visible label on
// hover, focus, or when Style.Selected is true (smoothly collapsing back to
// icon-only when deselected). It executes on the first activation, including
// touch, and keeps a meaningful accessible name while collapsed.
// Text is capped at 200 DIPs; the tooltip retains the complete label.
func ExpandingIconButton[S ui.StringValue](label S, icon *ui.SVG, style Style) ui.Element {
	return mountExpandingIconButton(buttonLabel(label), icon, style)
}

func mountExpandingIconButton(label textLabel, icon *ui.SVG, style Style) ui.Element {
	c := ui.Current()
	readLabel, labelDyn, initLabel := label.read, label.live, label.initial
	style.IconOnly = true
	sr := resolveStyleReaders(style)

	b := motionButtonBase(ui.RoleButton, sr.busyStatic)
	probe := observeButton(b, true, sr.disabled, nil)
	styleButtonInternal(b, style, styleInternalOpts{applySize: true, probe: probe})
	b.Style(s.AlignSelf(s.Start))
	bindTextLabel(b, readLabel, labelDyn, initLabel)

	tokens := probe.Tokens()
	labelWidthMemo := ui.NewMemo(func() float32 {
		tok := tokens.Get()
		return measureButtonLabelWidth(c, tok, readLabel(), buttonFontSize(*tok, style))
	})
	unavailable := func() bool {
		return sr.disabled() || sr.busy() || probe.Get()
	}

	mountExpandingButton(c, b, tokens, style, readLabel, labelWidthMemo.Get, labelWidthMemo.Get, unavailable, func() {
		if icon != nil {
			sz := style.Size.IconSize()
			ui.Icon(icon).Style(s.Width(sz), s.Height(sz)).AccessHidden(true)
		}
	})
	return b
}

func mountExpandingButton(
	c *ui.Context,
	b ui.Element,
	tokens ui.Reader[*theme.Tokens],
	style Style,
	readShown func() string,
	readShownWidth func() float32,
	readReserveWidth func() float32,
	readUnavailable func() bool,
	icon func(),
) {
	sr := resolveStyleReaders(style)
	winHidden := c.WindowHidden()
	hovered := ui.NewSignal(false).OwnedWrite()
	attachHoverProbe(b, hovered.Set, nil)

	expandedMemo := ui.NewMemo(func() bool {
		if readUnavailable() {
			return false
		}
		return sr.selected() || hovered.Get() || b.Focused()
	})

	// Suppress the duplicate tooltip while the label is visibly expanded; keep
	// it when collapsed, disabled, or truncated beyond the 200-DIP cap.
	b.Tooltip(func() string {
		if !expandedMemo.Get() || readShownWidth() > 200 {
			return readShown()
		}
		return ""
	})

	initAmount := float32(0)
	if expandedMemo.Peek() {
		initAmount = 1
	}
	amount := ui.NewAnimated(initAmount, ui.Animation{Duration: theme.DurationNormal})

	readers.WatchSnapshot(func() [2]bool {
		return [2]bool{expandedMemo.Get(), sr.reduced.Get() || winHidden.Get()}
	}, func(next, _ [2]bool) {
		target := float32(0)
		if next[0] {
			target = 1
		}
		if next[1] {
			amount.Jump(target)
		} else {
			amount.Set(target)
		}
	})

	h := style.Size.Height()
	extraMemo := readers.Memo(func() [2]float32 {
		tok := tokens.Get()
		textW := min(readReserveWidth(), 200)
		extra := textW + paintutil.NativeSpace(tok, 3)
		return [2]float32{textW, extra}
	})

	// The fixed leading slot keeps the glyph still while the trailing label
	// grows. Start anchoring preserves this relationship in RTL layouts.
	b.Style(s.Dynamic(func() s.Attr {
		extra := extraMemo.Get()[1]
		return s.Of(
			s.Width(h+extra*amount.Get()),
			s.Padding(0),
			s.Gap(0),
		)
	}))

	b.Children(func() {
		ui.Box().Style(
			s.Width(h),
			s.Height(h),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
		).AccessHidden(true).Children(icon)

		ui.Row().Style(
			s.Dynamic(func() s.Attr {
				extra := extraMemo.Get()[1]
				return s.Width(extra * amount.Get())
			}),
			s.NoShrink(true),
			s.Overflow(s.ClipX),
			s.Align(s.Center),
			ui.LiveOpacity(amount),
		).AccessHidden(true).Children(func() {
			ui.Text(readShown).Style(
				s.Dynamic(func() s.Attr {
					return s.Width(extraMemo.Get()[0])
				}),
				s.NoShrink(true),
				s.SingleLine(true),
				s.Ellipsis("…"),
			)
		})
	})
}
