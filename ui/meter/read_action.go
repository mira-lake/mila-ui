package meter

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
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
	target := ContextRead{Ref: ref}
	label := i18n.Text(c, "capacityRead", nil)
	c.Key(s.readKey(target))
	b := button.IconButton(c, label, icons.Maximize2(), button.Style{
		Variant: button.Quiet,
		Size:    button.Small,
	})
	if b.Focused() {
		b.Bind(&s.focusedRead)
	}
	if !b.Pressed() && !b.Hovered() && !b.Focused() {
		b.TextColor(tok.Text.Tertiary)
	}
	b.OnClick(func() {
		if s.canRead(target) {
			read(target)
		}
	})
}
