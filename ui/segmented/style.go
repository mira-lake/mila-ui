package segmented

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	tokens := paintutil.ObserveTheme(item)

	overlay := attachOverlayCanvas(item, tokens, func(p *ui.Painter, r ui.Rect, tok *theme.Tokens) {
		if !ui.Untrack(readSel) {
			return
		}
		tok.PaintSelectionMark(p, r, dirReader.Peek())
	})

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

	paintutil.BindFocusRing(item, tokens, nil)

	if overlay.Valid() {
		var (
			lastStamp uint64
			lastSel   bool
			lastDir   ui.Direction
			rev       uint64
			sampled   bool
		)
		readers.WatchUint64(func() uint64 {
			st := paintutil.TokenStamp(tokens.Get())
			sel := readSel()
			dir := dirReader.Get()
			if !sampled {
				sampled = true
				lastStamp, lastSel, lastDir = st, sel, dir
				return rev
			}
			if st != lastStamp || sel != lastSel || dir != lastDir {
				lastStamp, lastSel, lastDir = st, sel, dir
				rev++
			}
			return rev
		}, func(next, _ uint64) {
			if next > 0 && overlay.Valid() {
				overlay.Repaint()
			}
		})
	}
	return item
}
