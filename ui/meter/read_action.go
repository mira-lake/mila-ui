package meter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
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
	cats := s.snapshot.Categories
	return s.core.CanRead(
		metercore.ContextRead{Ref: toCoreRef(target.Ref), Category: target.Category},
		s.snapshot.Readable,
		len(cats),
		func(i int) (string, bool) { return cats[i].ID, cats[i].Readable },
	)
}

func contextCategoryReadRow(c *ui.Context, s *ContextCapacityState, ref ContextRef, cat ContextCategory, row metercore.CapacityCategoryRow, read func(ContextRead)) (ui.Element, bool) {
	tok := theme.TokensOf(c)
	if !row.Addressable || !cat.Readable || read == nil {
		return ui.Row(c.Key(itemKeyString(row.Key))).FillWidth().MinWidth(0).MinHeight(24).Radius(tok.Radius.Control), false
	}
	label := metercore.CategoryReadLabel(cat.Name, row.Amount, cat.Value.Quality, row.Share)
	return s.readButton(c, ContextRead{Ref: ref, Category: cat.ID}, read).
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
