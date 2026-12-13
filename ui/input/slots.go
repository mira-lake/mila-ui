package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Static slots need no group. A dynamic slot owns its children and their
// subscriptions only while its condition holds.
func showSlot(dynamic bool, visible func() bool, build func()) {
	if dynamic {
		ui.Show(visible, build)
	} else if ui.Untrack(visible) {
		build()
	}
}

type fieldIcon struct {
	read    func() *ui.SVG
	dynamic bool
}

func fieldIconFor(icon *ui.SVG, fn func() *ui.SVG) fieldIcon {
	read, dynamic := readers.Option(icon, fn)
	return fieldIcon{read: read, dynamic: dynamic}
}

func (icon fieldIcon) present() bool { return icon.read() != nil }

func (icon fieldIcon) element() ui.Element {
	if icon.dynamic {
		return ui.Icon(icon.read).AccessHidden(true)
	}
	return ui.Icon(icon.read()).AccessHidden(true)
}

type fieldText struct {
	read    func() string
	dynamic bool
}

func fieldTextFor(value string, fn func() string) fieldText {
	read, dynamic := readers.Option(value, fn)
	return fieldText{read: read, dynamic: dynamic}
}

func groupText[S ui.StringValue](text S) fieldText {
	read, dynamic, _ := readers.MemoString(text)
	return fieldText{read, dynamic}
}

func (t fieldText) bindLabel(el ui.Element) {
	if t.dynamic {
		el.Label(t.read)
	} else if label := t.read(); label != "" {
		el.Label(label)
	}
}

func (t fieldText) optional() ui.Element {
	el := t.element()
	if t.dynamic {
		el.Hidden(func() bool { return !t.present() })
	}
	return el
}

func (t fieldText) present() bool { return t.read() != "" }

func (t fieldText) element() ui.Element {
	if t.dynamic {
		return ui.Text(t.read)
	}
	return ui.Text(t.read())
}

func peekSize(read func() theme.ControlSize) (size theme.ControlSize) {
	readers.Untrack(func() { size = read() })
	return size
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

func fieldActionStyle(size theme.ControlSize, radius float32) s.Attr {
	side, margin := size.Height()-8, float32(3)
	if size.Height() < theme.ControlHeightSmall {
		side, margin = size.Height()-4, 1
	}
	return s.Of(
		s.Size(max(float32(16), side)),
		s.Margin(margin),
		s.Radius(theme.NestedRadius(radius, 2)),
		s.BorderWidth(0),
		s.BorderColor(s.Transparent),
	)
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
	ui.Row().Style(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			outer, gap := fieldPadding(state.size(), state.appearance())
			start, end := outer, gap
			if !leading {
				start, end = end, start
			}
			return s.Of(s.Gap(gap), s.Padding(s.Pad(0, end, 0, start).Logical()))
		}),
	).Children(content)
}

func (state fieldState) affixIcon(icon fieldIcon) {
	icon.element().Style(s.Dynamic(func() s.Attr {
		tok := state.tokens.Get()
		hint := tok.Text.Muted
		if state.disabled.Get() {
			hint = tok.Disabled.Text
		}
		return s.Of(s.Size(state.size().IconSize()), s.TextColor(hint), s.Disabled(s.TextColor(tok.Disabled.Text)))
	}))
}

func (state fieldState) textStyle(affix bool) s.Attr {
	tok := state.tokens.Get()
	ink := tok.Text.Primary
	if affix {
		ink = tok.Text.Muted
	}
	if state.disabled.Get() {
		ink = tok.Disabled.Text
	}
	return s.Of(s.FontSize(fieldFontSize(tok, state.size())), s.TextColor(ink), s.Disabled(s.TextColor(tok.Disabled.Text)))
}

func (state fieldState) affixText(text fieldText, layout s.Attr) {
	showSlot(text.dynamic, text.present, func() {
		text.element().AccessHidden(true).Style(s.SingleLine(true), layout,
			s.Dynamic(func() s.Attr { return state.textStyle(true) }))
	})
}

func (state fieldState) editorStyle(leading, trailing bool, mono func() bool) s.Attr {
	tok := state.tokens.Get()
	size, app := state.size(), state.appearance()
	outer, _ := fieldPadding(size, app)
	start, end := outer, outer
	if leading {
		start = 0
	}
	if trailing {
		end = 0
	}
	ink, hint := tok.Text.Primary, tok.Text.Muted
	if state.disabled.Get() {
		ink, hint = tok.Disabled.Text, tok.Disabled.Text
	}
	var font s.Attr
	if mono != nil {
		font = s.Font(resolveFontFamily(tok, mono()))
	}
	return s.Of(
		s.Height(fieldEditorHeight(size, app)),
		s.Padding(s.Pad(0, end, 0, start).Logical()),
		font,
		s.FontSize(fieldFontSize(tok, size)),
		s.TextColor(ink),
		s.PlaceholderColor(hint),
		s.CaretColor(ink),
		s.SelectionColor(tok.Selection.TextSurface),
		s.Disabled(s.TextColor(tok.Disabled.Text), s.PlaceholderColor(tok.Disabled.Text)),
	)
}
