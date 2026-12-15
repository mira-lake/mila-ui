package numberinput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/inputframe"
	"github.com/mira-lake/mila-ui/ui/prop"
)

var (
	numberPrefixStyle = s.Of(s.NoShrink(true), s.Padding(s.Pad(0, 4, 0, 12).Logical()))
	numberSuffixStyle = s.Of(s.NoShrink(true), s.Padding(s.Pad(0, 6, 0, 0).Logical()))
)

// numberStyle keeps the rolling display and the persistent editor on the same metrics.
type numberStyle struct {
	inputframe.FieldState
	prefix, suffix prop.Text
}

func (ns *numberStyle) padding() s.Attr {
	padStart := float32(12)
	if prop.ReadText(ns.prefix) != "" {
		padStart = 0
	}
	padEnd := float32(8)
	if prop.ReadText(ns.suffix) != "" {
		padEnd = 4
	}
	return s.Padding(s.Pad(0, padEnd, 0, padStart).Logical())
}

func (ns *numberStyle) dynamicPadding() s.Attr {
	if ns.prefix == nil && ns.suffix == nil {
		return ns.padding()
	}
	return s.Dynamic(func() s.Attr { return ns.padding() })
}

func (ns *numberStyle) editor(ed ui.Element, showEditor ui.Reader[bool]) {
	ed.Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(inputframe.FieldEditorHeight(ns.Size, ns.Appearance)),
		ns.dynamicPadding(),
		s.FontFeatures("tnum"),
		s.FontSize(func() float32 { return inputframe.FieldFontSize(ns.Tokens.Get(), ns.Size) }),
		s.Dynamic(func() s.Attr {
			tok := ns.Tokens.Get()
			if !showEditor.Get() {
				// Stay laid out at opacity 1 so EffectiveDisabled's paint probe
				// keeps observing while the rolling display layer is visible.
				return s.Of(
					s.TextColor(s.Transparent),
					s.PlaceholderColor(s.Transparent),
					s.CaretColor(s.Transparent),
					s.SelectionColor(s.Transparent),
					s.Disabled(
						s.TextColor(s.Transparent),
						s.PlaceholderColor(s.Transparent),
					),
				)
			}
			ink := tok.Text.Primary
			if ns.Disabled.Get() {
				ink = tok.Disabled.Text
			}
			return s.Of(
				s.TextColor(ink),
				s.PlaceholderColor(tok.Text.Muted),
				s.CaretColor(ink),
				s.SelectionColor(tok.Selection.TextSurface),
				s.Disabled(
					s.TextColor(tok.Disabled.Text),
					s.PlaceholderColor(tok.Disabled.Text),
				),
			)
		}),
	)
}

func (ns *numberStyle) display(slot ui.Element, showEditor ui.Reader[bool], scrub bool) {
	slot.Style(
		s.ColumnStart(1),
		s.RowStart(1),
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Height(inputframe.FieldEditorHeight(ns.Size, ns.Appearance)),
		ns.dynamicPadding(),
		s.Align(s.Center),
		s.Justify(s.Start),
		s.Dynamic(func() s.Attr {
			if showEditor.Get() {
				return s.Invisible(true)
			}
			if ns.Disabled.Get() || ns.ReadOnly.Get() {
				return s.Attr{}
			}
			if scrub {
				return s.Cursor(s.CursorResizeEW)
			}
			return s.Cursor(s.CursorText)
		}),
	)
}
