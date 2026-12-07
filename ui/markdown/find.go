package markdown

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type readerFind struct {
	session      *findSession
	sessionGen   uint64
	returnFocus  bool
	query        string
	scope, input ui.Handle
	native       nativeFind
}

func (s *State) findCommands(c *ui.Context, enabled, visible bool) {
	if !visible {
		s.find.close(false)
		return
	}
	if !enabled {
		if s.find.session != nil {
			s.find.close(true)
		}
		return
	}
	s.find.scope.OnShortcut(c, ui.Cmd, ui.KeyF, func() { s.find.show(c) })
	if s.find.session != nil {
		s.find.scope.OnShortcut(c, 0, ui.KeyEscape, func() { s.find.close(true) })
	}
}

func (f *readerFind) show(c *ui.Context) {
	if f.session == nil {
		f.session = &findSession{}
		f.sessionGen++
	}
	f.returnFocus = false
	f.input.Focus(c)
}

func (f *readerFind) close(restoreFocus bool) {
	f.session = nil
	f.returnFocus = restoreFocus
	f.input.CancelFocus()
}

func (s *State) findBar(c *ui.Context, source, indexedQuery string) {
	keys := s.find.session
	if keys.source != source {
		// Retire clicks on the previous results while keeping the query editor focused.
		keys.source = source
		keys.resultsRevision++
		keys.navigation = findNavigation{}
	}
	move := func(delta int) {
		if s.find.session == keys {
			s.find.requestMove(indexedQuery, s.find.query, delta)
			s.find.input.Focus(c)
		}
	}
	tok := theme.TokensOf(c)
	codechrome.FindSurface(c, ui.Column(c.Key("find-bar"))).FillWidth().Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Gap(4).AlignItems(ui.Center).Children(func() {
			var field ui.Element
			ui.Column(c.Key("find-query-slot")).Grow(1).MinWidth(0).Children(func() {
				field = input.Input(c.Key("find-query"), &s.find.query, input.Options{
					Size:  button.Small,
					Label: i18n.Text(c, "codeBlockQuery", nil),
				}).Bind(&s.find.input).AutoFocus().FontSize(tok.Typography.Label).Padding(0, 6).Grow(1)
			})
			s.find.bindQueryKeys(c, field, indexedQuery)
			button.IconButton(c.Key("find-close"), i18n.Text(c, "codeBlockCloseFind", nil), icons.X(), button.Style{Variant: button.Quiet, Size: button.Small}).Size(24, 24).KeepFocus().OnClick(func() { s.find.close(true) })
		})
		ui.Row(c.Key(keys.resultsRevision)).FillWidth().MinWidth(0).Gap(2).AlignItems(ui.Center).Children(func() {
			status := fmt.Sprintf("%d/%d", s.find.native.current(), s.find.native.count())
			ui.Text(c, status).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Grow(1).Role(ui.RoleStatus).Label(status)
			button.IconButton(c.Key("find-previous"), i18n.Text(c, "codeBlockPrevious", nil), icons.ArrowUp(), button.Style{Variant: button.Quiet, Size: button.Small}).Size(24, 24).KeepFocus().Disabled(s.find.native.count() == 0).OnClick(func() { move(-1) })
			button.IconButton(c.Key("find-next"), i18n.Text(c, "codeBlockNext", nil), icons.ArrowDown(), button.Style{Variant: button.Quiet, Size: button.Small}).Size(24, 24).KeepFocus().Disabled(s.find.native.count() == 0).OnClick(func() { move(1) })
		})
	})
}

type findNavigation struct {
	query string
	delta int
}

type findSession struct {
	pressed, waiting []bool
	source           string
	resultsRevision  uint64
	navigation       findNavigation
}

func (f *readerFind) bindQueryKeys(c *ui.Context, field ui.Element, indexedQuery string) {
	// A scoped Escape precedes OnTextKey. Only an ordinary keydown in
	// this field can close it when that shortcut is delivered.
	keys := f.session
	if !field.Focused() {
		keys.waiting = nil
		keys.navigation = findNavigation{}
	}
	if field.Shortcut(0, ui.KeyEscape) {
		keys.waiting = append(keys.waiting, keys.pressed...)
		if len(keys.waiting) > 0 {
			if !keys.waiting[0] {
				f.close(true)
				return
			}
			keys.waiting = keys.waiting[1:]
		}
	}
	keys.pressed = nil
	marked := field.Composing()
	field.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputCompose, ui.InputText:
			marked = ev.Kind == ui.InputCompose && ev.Text != ""
		case ui.InputKeyDown:
			if ev.Key == ui.KeyEscape && ev.Mods == 0 {
				keys.pressed = append(keys.pressed, marked)
			}
		}
	})

	pending := &keys.navigation
	if pending.delta != 0 {
		if pending.query != f.query {
			*pending = findNavigation{}
		} else if pending.query == indexedQuery {
			f.native.move(pending.delta)
			*pending = findNavigation{}
			c.Invalidate()
		}
	}
	field.OnTextKey(func(k ui.TextKey) bool {
		if k.Key != ui.KeyEnter || k.Mods & ^ui.Shift != 0 {
			return false
		}
		if f.session != keys || overlay.TextKeyComposing(k, marked) {
			return true
		}
		delta := 1
		if k.Mods == ui.Shift {
			delta = -1
		}
		f.requestMove(indexedQuery, k.Text(), delta)
		return true
	})
}

// A commit can precede navigation before the native view has indexed the new query.
func (f *readerFind) requestMove(indexedQuery, query string, delta int) {
	pending := &f.session.navigation
	if query == indexedQuery {
		*pending = findNavigation{}
		f.native.move(delta)
		return
	}
	if pending.query != query {
		*pending = findNavigation{query: query}
	}
	pending.delta += delta
	if pending.delta == 0 {
		*pending = findNavigation{}
	}
}
