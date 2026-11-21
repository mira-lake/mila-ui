package markdown

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type readerFind struct {
	open         bool
	returnFocus  bool
	query        string
	scope, input ui.Handle
	native       nativeFind
}

func (s *MarkdownState) findCommands(c *ui.Context, enabled, visible bool) {
	if !visible {
		s.find.close(c, false)
	}
	if !enabled {
		if s.find.open {
			s.find.close(c, true)
		}
		return
	}
	s.find.scope.OnShortcut(c, ui.Cmd, ui.KeyF, func() { s.find.show(c) })
	if s.find.open {
		s.find.scope.OnShortcut(c, 0, ui.KeyEscape, func() { s.find.close(c, true) })
	}
}

func (f *readerFind) show(c *ui.Context) {
	f.open, f.returnFocus = true, false
	f.input.Focus(c)
}

func (f *readerFind) close(c *ui.Context, restoreFocus bool) {
	f.open, f.returnFocus = false, restoreFocus
	f.input.CancelFocus(c)
}

func (s *MarkdownState) findBar(c *ui.Context) {
	t := c.Theme()
	codechrome.FindSurface(c, ui.Column(c.Key("find-bar"))).FillWidth().Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(4).AlignItems(ui.Center).Children(func() {
			field := input.StyleInput(c, ui.TextInputBase(c.Key("find-query"), &s.find.query)).Bind(&s.find.input).AutoFocus().Height(28).FontSize(13).Padding(0, 6).Grow(1).MinWidth(0).Background(t.Background).Label(i18n.Text(c, "codeBlockQuery", nil))
			// Observe the input method through the event, never a retained Element.
			field.OnTextKey(func(k ui.TextKey) bool {
				if findComposing(k) {
					return false
				}
				if k.Key != ui.KeyEnter || k.Mods & ^ui.Shift != 0 {
					return false
				}
				delta := 1
				if k.Mods&ui.Shift != 0 {
					delta = -1
				}
				s.find.native.move(delta)
				return true
			})
			button.IconButton(c.Key("find-close"), i18n.Text(c, "codeBlockCloseFind", nil), icons.X(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).Size(24, 24).KeepFocus().OnClick(func() { s.find.close(c, true) })
		})
		ui.Row(c).FillWidth().MinWidth(0).Gap(2).AlignItems(ui.Center).Children(func() {
			status := fmt.Sprintf("%d/%d", s.find.native.current(), s.find.native.count())
			ui.Text(c, status).FontSize(theme.FontCaption).TextColor(t.TextMuted).Grow(1).Role(ui.RoleStatus).Label(status)
			button.IconButton(c.Key("find-previous"), i18n.Text(c, "codeBlockPrevious", nil), icons.ArrowUp(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).Size(24, 24).KeepFocus().Disabled(s.find.native.count() == 0).OnClick(func() { s.find.native.move(-1); s.find.input.Focus(c) })
			button.IconButton(c.Key("find-next"), i18n.Text(c, "codeBlockNext", nil), icons.ArrowDown(), button.ButtonStyle{Variant: button.Quiet, Size: button.Small}).Size(24, 24).KeepFocus().Disabled(s.find.native.count() == 0).OnClick(func() { s.find.native.move(1); s.find.input.Focus(c) })
		})
	})
}
