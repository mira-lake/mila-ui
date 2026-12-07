package meter

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Key native input to the displayed target. The host can also update the
// state after this button is built, before MyGo dispatches its click.
func (s *ContextCapacityState) readButton(c *ui.Context, target ContextRead, read func(ContextRead)) ui.Element {
	b := ui.ButtonBase(c.Key(s.readKey(target)))
	if b.Focused() {
		b.Bind(&s.focusedRead)
	}
	return b.OnClick(func() {
		if s.canRead(target) {
			read(target)
		}
	})
}

func (s *ContextCapacityState) canRead(target ContextRead) bool {
	if !s.open || s.snapshot.Ref != target.Ref {
		return false
	}
	if target.Category == "" {
		return s.snapshot.Readable
	}
	if !s.expanded {
		return false
	}
	found := false
	for _, cat := range s.snapshot.Categories {
		if cat.ID == target.Category {
			if found || !cat.Readable {
				return false
			}
			found = true
		}
	}
	return found
}

func contextCategoryReadRow(c *ui.Context, s *ContextCapacityState, ref ContextRef, row contextCapacityCatRow, read func(ContextRead)) (ui.Element, bool) {
	tok := theme.TokensOf(c)
	if !row.addressable || !row.cat.Readable || read == nil {
		return ui.Row(c.Key(row.key.String())).FillWidth().MinWidth(0).MinHeight(24).Radius(tok.Radius.Control), false
	}
	label := row.cat.Name + ", " + row.amount
	if quality := row.cat.Value.Quality; quality != "" && !strings.Contains(row.amount, quality) {
		label += ", " + quality
	}
	if row.share != "—" {
		label += ", " + row.share
	}
	return s.readButton(c, ContextRead{Ref: ref, Category: row.cat.ID}, read).
		FillWidth().MinWidth(0).MinHeight(24).Padding(0).Radius(tok.Radius.Control).Label(label).Cursor(ui.CursorPointer), true
}

func contextFullReadButton(c *ui.Context, s *ContextCapacityState, ref ContextRef, read func(ContextRead), tok *theme.Tokens) {
	label := i18n.Text(c, "capacityRead", nil)
	b := s.readButton(c, ContextRead{Ref: ref}, read).Size(28, 28).Radius(tok.Radius.Control).
		AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer).Label(label).Tooltip(label)
	fg := tok.Text.Tertiary
	if b.Pressed() {
		b.Background(tok.Surface.Pressed)
		fg = tok.Text.Primary
	} else if b.Hovered() || b.Focused() {
		b.Background(tok.Surface.Hover)
		fg = tok.Text.Primary
	}
	b.Children(func() {
		ui.Icon(c, icons.Maximize2()).Size(14, 14).TextColor(fg).Shrink(0).AccessHidden(true)
	})
}
