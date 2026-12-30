package inputframe

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// BindTextLabel attaches an optional reactive accessibility label to el.
func BindTextLabel(el ui.Element, label prop.Text) {
	if label != nil {
		el.Label(label)
	}
}

// AffixRow mounts a leading or trailing decorative row with shared padding and
// spacing inside a field frame.
func (state FieldState) AffixRow(leading bool, content func()) {
	outer, gap := FieldPadding(state.Size, state.Appearance)
	start, end := outer, gap
	if !leading {
		start, end = end, start
	}
	ui.Row().Style(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(gap),
		s.Padding(s.Pad(0, end, 0, start).Logical()),
	).Children(content)
}

// AffixIcon mounts a conditional decorative icon colored by state's theme and
// disabled readers.
func (state FieldState) AffixIcon(icon func() *ui.SVG) {
	if icon == nil {
		return
	}
	ui.Show(func() bool { return icon() != nil }, func() {
		ui.Icon(icon).AccessHidden(true).Style(
			s.Size(state.Size.IconSize()),
			s.TextColor(func() s.Color {
				tok := state.Tokens.Get()
				if !readers.IsNil(state.Disabled) && state.Disabled.Get() {
					return tok.Disabled.Text
				}
				return tok.Text.Muted
			}),
		)
	})
}

// TextStyle returns the shared font size and semantic text color attributes
// for field content (affix == false) or affix labels (affix == true).
func (state FieldState) TextStyle(affix bool) s.Attr {
	return s.Of(
		s.FontSize(func() float32 { return FieldFontSize(state.Tokens.Get(), state.Size) }),
		s.TextColor(func() s.Color {
			tok := state.Tokens.Get()
			if !readers.IsNil(state.Disabled) && state.Disabled.Get() {
				return tok.Disabled.Text
			}
			if affix {
				return tok.Text.Muted
			}
			return tok.Text.Primary
		}),
	)
}

// AffixText mounts a conditional single-line decorative affix text node.
func (state FieldState) AffixText(text prop.Text, layout s.Attr) {
	if text == nil {
		return
	}
	ui.Show(func() bool { return text() != "" }, func() {
		ui.Text(text).AccessHidden(true).Style(s.SingleLine(true), layout, state.TextStyle(true))
	})
}

// BindEditorStyle applies shared layout, padding, typography, and ink styles
// to a native single-line editor inside a field frame.
func (state FieldState) BindEditorStyle(ed ui.Element, hasLeading, hasTrailing func() bool, mono bool) {
	state.BindEditorStyleWithAppearance(ed, hasLeading, hasTrailing, mono, nil)
}

// BindEditorStyleWithAppearance keeps the native editor mounted when a
// segment changes its frame. A nil reader uses the fixed field appearance.
func (state FieldState) BindEditorStyleWithAppearance(ed ui.Element, hasLeading, hasTrailing func() bool, mono bool, appearance func() Appearance) {
	size := state.Size
	height := s.Height(FieldEditorHeight(size, state.Appearance))
	if appearance != nil {
		height = s.Height(func() float32 { return FieldEditorHeight(size, appearance()) })
	}
	outer, _ := FieldPadding(state.Size, state.Appearance)
	var padAttr s.Attr
	if appearance == nil && hasLeading == nil && hasTrailing == nil {
		padAttr = s.Padding(s.Pad(0, outer, 0, outer).Logical())
	} else {
		padAttr = s.Dynamic(func() s.Attr {
			pad := outer
			if appearance != nil {
				pad, _ = FieldPadding(size, appearance())
			}
			start, end := pad, pad
			if hasLeading != nil && hasLeading() {
				start = 0
			}
			if hasTrailing != nil && hasTrailing() {
				end = 0
			}
			return s.Padding(s.Pad(0, end, 0, start).Logical())
		})
	}
	var fontAttr s.Attr
	if mono {
		fontAttr = s.Font(func() string { return ResolveFontFamily(state.Tokens.Get(), true) })
	}
	ed.Style(
		s.Grow(1),
		s.MinWidth(0),
		height,
		padAttr,
		fontAttr,
		s.FontSize(func() float32 { return FieldFontSize(state.Tokens.Get(), state.Size) }),
		paintutil.EditorInk(state.Tokens),
	)
}

// BindReveal wires the localized visibility label, eye icon, disabled gating,
// and click toggling for an inline password visibility button created by
// buildButton. Callers supply the button constructor (for example ui/button) so
// this L0 package stays independent of higher-layer controls.
func BindReveal(
	reveal *ui.Signal[bool],
	disabled ui.Reader[bool],
	buildButton func(label func() string, icon func() *ui.SVG) ui.Element,
) ui.Element {
	if buildButton == nil {
		return ui.Element{}
	}
	c := ui.Current()
	labelFn := func() string {
		loc := i18n.ResolveLocaleIn(c)
		if reveal != nil && reveal.Get() {
			return i18n.TextFor(loc, "passwordHide", nil)
		}
		return i18n.TextFor(loc, "passwordShow", nil)
	}
	iconFn := func() *ui.SVG {
		if reveal != nil && reveal.Get() {
			return icons.EyeOff()
		}
		return icons.Eye()
	}
	hasDisabled := !readers.IsNil(disabled)
	btn := buildButton(labelFn, iconFn).
		Disabled(func() bool { return reveal == nil || (hasDisabled && disabled.Get()) }).
		DimDisabled(false)
	// Leaving the button, even temporarily, cancels a reveal gesture.
	var canceled uint64
	var secondary bool
	blocked := mount.GuardTargetRelease(btn, func() func() bool {
		generation := canceled
		visible := reveal != nil && reveal.Peek()
		return func() bool { return generation == canceled && reveal != nil && reveal.Peek() == visible }
	})
	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if secondary {
				canceled++
			}
			secondary = ev.Button != 0
		case ui.PointerMove, ui.PointerRelease:
			r := btn.LayoutBounds()
			if ev.X < 0 || ev.X >= r.W || ev.Y < 0 || ev.Y >= r.H {
				canceled++
			}
			if ev.Kind == ui.PointerRelease {
				secondary = false
			}
		case ui.PointerCancel:
			secondary = false
		}
	})
	btn.OnKey(mount.RepeatActivation)
	btn.OnClick(func() {
		if blocked() || reveal == nil || (hasDisabled && disabled.Peek()) {
			return
		}
		reveal.Set(!reveal.Peek())
	})
	return btn
}
