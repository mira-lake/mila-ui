package codechrome

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BindTruncatedTooltip mounts a dynamic tooltip overlay inside host only while
// target's text is truncated. Rebuilding the anchor on truncation transitions
// refreshes stationary pointer hover state when width or copy changes, and the
// dynamic tooltip text stays current while shown.
func BindTruncatedTooltip(host, target ui.Element, text func() string) {
	if !host.Valid() || !target.Valid() || text == nil {
		return
	}
	cut := target.Truncated()
	host.Children(func() {
		ui.Show(cut.Get, func() {
			ui.Box().
				Style(s.Position(s.Absolute), s.Insets(0)).
				AccessHidden(true).
				Tooltip(text)
		})
	})
}

// TruncatedText renders single-line ellipsized text inside a box host and
// attaches a dynamic truncation tooltip via BindTruncatedTooltip.
func TruncatedText(text func() string, boxStyle, textStyle s.Attr) ui.Element {
	var txt ui.Element
	box := ui.Box().Style(s.MinWidth(0), s.Overflow(s.Clip), boxStyle)
	box.Children(func() {
		txt = ui.Text(text).Style(
			s.MinWidth(0),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.Overflow(s.Clip),
			textStyle,
		)
	})
	BindTruncatedTooltip(box, txt, text)
	return box
}
