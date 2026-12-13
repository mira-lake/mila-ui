package segmented

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// StyleChoice styles one native SegmentedBase segment or TabsBase tab.
// It preserves the primitive's radio/tab semantics, keyboard model, and any
// caller-installed Draw, DrawOver, OnHover, OnPointer, or Disabled bindings.
// Wrap the native track/list for narrow containers; labels can wrap within items.
func StyleChoice[S ui.BoolValue](item ui.Element, selected S) ui.Element {
	if !item.Valid() {
		return item
	}
	readSel, _, _ := readers.MemoBool(selected)
	return mountStyleChoice(item, readSel)
}

func mountStyleChoice(item ui.Element, readSel func() bool) ui.Element {
	c := ui.Current()
	dirReader := mount.WatchDirection(c, item)

	probe, overlay := attachOverlayProbe(item, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens) {
		if !ui.Untrack(readSel) {
			return
		}
		tok.PaintSelectionMark(p, r, dirReader.Peek())
	})
	tokens := probe.Tokens()

	item.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		sel := readSel()
		textCol := tok.Text.Muted
		weight := s.Regular
		if sel {
			textCol = tok.Selection.Text
			weight = s.Semibold
		}
		rest := tok.InteractiveSurface(sel, false, false)
		hover := tok.InteractiveSurface(sel, true, false)
		press := tok.InteractiveSurface(sel, false, true)
		return s.Of(
			s.MinHeight(button.Medium.Height()),
			s.Padding(8, 12),
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			tok.InteractiveStyle(sel, false, false),
			s.TextColor(textCol),
			s.FontWeight(weight),
			s.Checked(
				s.Background(rest),
				s.TextColor(textCol),
			),
			s.Hover(s.Background(hover)),
			s.Pressed(s.Background(press)),
			s.Disabled(s.Background(rest)),
		)
	}))

	ui.Effect(func() {
		tok := tokens.Get()
		tok.ConfigureFocusRing(item, false)
	})

	if overlay.Valid() {
		type markKey struct {
			tok *theme.Tokens
			sel bool
			dir ui.Direction
		}
		initialized := false
		readers.WatchSnapshot(func() markKey {
			return markKey{
				tok: tokens.Get(),
				sel: readSel(),
				dir: dirReader.Get(),
			}
		}, func(_, _ markKey) {
			if initialized && overlay.Valid() {
				overlay.Repaint()
			}
			initialized = true
		})
	}
	return item
}
