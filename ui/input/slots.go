package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func bindTextLabel(el ui.Element, label prop.Text) {
	if label != nil {
		el.Label(label)
	}
}

type groupLabel struct {
	read    func() string
	dynamic bool
}

func groupLabelFor[S ui.StringValue](text S) groupLabel {
	read, dynamic, _ := readers.MemoString(text)
	return groupLabel{read: read, dynamic: dynamic}
}

func (t groupLabel) bindLabel(el ui.Element) {
	if t.dynamic {
		el.Label(t.read)
	} else if label := t.read(); label != "" {
		el.Label(label)
	}
}

func (t groupLabel) element() ui.Element {
	if t.dynamic {
		return ui.Text(t.read)
	}
	return ui.Text(t.read())
}

func (t groupLabel) optional() ui.Element {
	el := t.element()
	if t.dynamic {
		el.Hidden(func() bool { return t.read() == "" })
	}
	return el
}

func fieldFontSize(tok *theme.Tokens, size theme.ControlSize) float32 {
	if size == theme.ControlCompact || size == theme.ControlMini {
		return tok.Typography.Caption
	}
	return tok.Typography.Body
}

func effectiveControlRadius(tok *theme.Tokens, sz theme.ControlSize, app Appearance, pill bool) float32 {
	if app == Underlined || app == Borderless {
		return 0
	}
	if pill {
		return tok.Radius.Pill
	}
	return fieldRadius(tok, sz)
}

func fieldRadius(tok *theme.Tokens, sz theme.ControlSize) float32 {
	if sz == theme.ControlCompact || sz == theme.ControlMini {
		return tok.Radius.Small
	}
	return tok.Radius.Control
}

func fieldEditorHeight(size theme.ControlSize, app Appearance) float32 {
	if app == Borderless {
		return size.Height()
	}
	return size.Height() - 2*theme.BorderWidthBase
}

func fieldActionGeometry(size theme.ControlSize) (side, margin float32) {
	side, margin = size.Height()-8, 3
	if size.Height() < theme.ControlHeightSmall {
		side, margin = size.Height()-4, 1
	}
	return max(float32(16), side), margin
}

func fieldPadding(size theme.ControlSize, app Appearance) (outer, gap float32) {
	outer, gap = 12, 8
	if size == theme.ControlCompact || size == theme.ControlMini {
		outer, gap = 8, 6
	}
	if app == Borderless {
		outer = 0
	}
	return outer, gap
}

func (state fieldState) affixRow(leading bool, content func()) {
	outer, gap := fieldPadding(state.size, state.appearance)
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

func (state fieldState) affixIcon(icon func() *ui.SVG) {
	if icon == nil {
		return
	}
	ui.Show(func() bool { return icon() != nil }, func() {
		ui.Icon(icon).AccessHidden(true).Style(
			s.Size(state.size.IconSize()),
			s.TextColor(func() s.Color {
				tok := state.tokens.Get()
				if state.disabled.Get() {
					return tok.Disabled.Text
				}
				return tok.Text.Muted
			}),
		)
	})
}

func (state fieldState) textStyle(affix bool) s.Attr {
	return s.Of(
		s.FontSize(func() float32 { return fieldFontSize(state.tokens.Get(), state.size) }),
		s.TextColor(func() s.Color {
			tok := state.tokens.Get()
			if state.disabled.Get() {
				return tok.Disabled.Text
			}
			if affix {
				return tok.Text.Muted
			}
			return tok.Text.Primary
		}),
	)
}

func (state fieldState) affixText(text prop.Text, layout s.Attr) {
	if text == nil {
		return
	}
	ui.Show(func() bool { return text() != "" }, func() {
		ui.Text(text).AccessHidden(true).Style(s.SingleLine(true), layout, state.textStyle(true))
	})
}

func (state fieldState) bindEditorStyle(ed ui.Element, hasLeading, hasTrailing func() bool, mono bool) {
	outer, _ := fieldPadding(state.size, state.appearance)
	var padAttr s.Attr
	if hasLeading == nil && hasTrailing == nil {
		padAttr = s.Padding(s.Pad(0, outer, 0, outer).Logical())
	} else {
		padAttr = s.Dynamic(func() s.Attr {
			start, end := outer, outer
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
		fontAttr = s.Font(func() string { return resolveFontFamily(state.tokens.Get(), true) })
	}
	ed.Style(
		s.Grow(1),
		s.MinWidth(0),
		s.Height(fieldEditorHeight(state.size, state.appearance)),
		padAttr,
		fontAttr,
		s.FontSize(func() float32 { return fieldFontSize(state.tokens.Get(), state.size) }),
		paintutil.EditorInk(state.tokens),
	)
}

// bindReveal builds the shared inline password visibility toggle button.
// Callers supply outer sizing and corner radius for their trailing slot.
func bindReveal(reveal *ui.Signal[bool], size theme.ControlSize, disabled ui.Reader[bool]) ui.Element {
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
	btn := button.Button(labelFn, button.Options{
		Icon: iconFn,
		Style: button.Style{
			Variant:  button.Quiet,
			Size:     size,
			IconOnly: true,
		},
	}).Disabled(func() bool { return reveal == nil || disabled.Get() }).DimDisabled(false)
	btn.OnClick(func() {
		ui.Flush()
		if reveal == nil || disabled.Peek() {
			return
		}
		reveal.Set(!reveal.Peek())
	})
	return btn
}
