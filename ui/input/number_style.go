package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	numberPrefixStyle = s.Of(s.NoShrink(true), s.Padding(s.Pad(0, 4, 0, 12).Logical()))
	numberSuffixStyle = s.Of(s.NoShrink(true), s.Padding(s.Pad(0, 6, 0, 0).Logical()))
)

// numberStyle keeps the rolling display and the editor on the same metrics.
type numberStyle struct {
	fieldState
	prefix, suffix fieldText
}

func (ns *numberStyle) geometry(size theme.ControlSize) (s.Attr, s.Attr) {
	padStart := float32(12)
	if ns.prefix.present() {
		padStart = 0
	}
	padEnd := float32(8)
	if ns.suffix.present() {
		padEnd = 4
	}
	return s.Height(fieldEditorHeight(size, ns.appearance())), s.Padding(s.Pad(0, padEnd, 0, padStart).Logical())
}

func (ns *numberStyle) editor(ed ui.Element, core *inputcore.NumberState) {
	tok := ns.tokens.Peek()
	size := ui.Untrack(ns.size)
	width := core.DisplaySlotWidth()
	if width <= 0 {
		font := resolveFontFamily(tok, false)
		tw := ui.ShapeText(core.Draft, s.Of(s.Font(font), s.FontSize(fieldFontSize(tok, size)), s.FontFeatures("tnum")), 0).Width
		width = core.EditWidth(tw)
	}
	ed.Style(
		s.Width(width),
		s.Grow(1),
		s.MinWidth(0),
		s.FontFeatures("tnum"),
		s.Dynamic(func() s.Attr {
			tok := ns.tokens.Get()
			sz := ns.size()
			height, padding := ns.geometry(sz)
			ink := tok.Text.Primary
			if ns.disabled.Get() {
				ink = tok.Disabled.Text
			}
			return s.Of(
				height,
				padding,
				s.FontSize(fieldFontSize(tok, sz)),
				s.TextColor(ink),
				s.CaretColor(ink),
				s.SelectionColor(tok.Selection.TextSurface),
				s.Disabled(s.TextColor(tok.Disabled.Text)),
			)
		}),
	)
}

func (ns *numberStyle) display(slot ui.Element, readScrub func() bool) {
	slot.Style(
		s.Grow(1),
		s.MinWidth(0),
		s.Align(s.Center),
		s.Justify(s.Start),
		s.Dynamic(func() s.Attr {
			height, padding := ns.geometry(ns.size())
			dis, ro := ns.disabled.Get(), ns.readOnly.Get()
			var cursor s.Attr
			if !dis && !ro {
				if readScrub() {
					cursor = s.Cursor(s.CursorResizeEW)
				} else {
					cursor = s.Cursor(s.CursorText)
				}
			}
			return s.Of(height, padding, cursor)
		}),
	)
}
