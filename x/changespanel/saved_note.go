package changespanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderSavedCard(state *State, o Options, entry *changeDiffEntry, k string, saved savedAnnotation) ui.Element {
	mountedSource := entry.source
	// A superseded card can still receive input before the next layout.
	current := func(body string) (ReviewNote, bool) {
		item, ok := entry.savedNotes[k]
		return item.note, ok && item.note.Body == body && entry.source == mountedSource && fileMatchesIdentity(derefChangesData(panelchrome.PeekPtr(state.source)), mountedSource)
	}
	card := ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(theme.SpaceHairline, theme.SpaceTight))
	card.Children(func() {
		var last *noteEdit
		render := func(v noteView) {
			var remove, edit func()
			if o.OnDeleteNote != nil && saved.note.ID != "" {
				remove = func() {
					if note, ok := current(v.body); ok {
						o.OnDeleteNote(note.ID)
					}
				}
			}
			if saved.view != nil {
				edit = func() {
					note, ok := current(v.body)
					if !ok || state.staleEdit != nil {
						return
					}
					state.finishEdit(o)
					state.edit = &noteEdit{
						source:     mountedSource,
						card:       k,
						key:        noteIdentity(mountedSource.RootPath, note),
						original:   v.body,
						text:       ui.NewSignal(v.body),
						focusInput: true,
					}
					state.Refresh()
				}
			}
			renderInlineSavedNote(state, o, saved.note, v, edit, remove, last != nil && last.focusPencil)
			last = v.edit
		}
		if saved.view == nil {
			render(noteView{body: saved.note.Body})
		} else {
			ui.DynamicOn(saved.view.Get, render)
		}
	})
	return card
}

func renderInlineSavedNote(state *State, o Options, note ReviewNote, v noteView, onEdit, onDelete func(), focus bool) {
	c := ui.Current()
	tokens := theme.TokensOf()
	side := editor.DiffNew
	if note.OldSide {
		side = editor.DiffOld
	}
	rangeLabel := formatLineRangeLabelLive(c, side, note.Line, note.EndLine)

	ui.Column().Style(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.MinWidth(0),
		s.Padding(theme.SpaceMicro, theme.SpaceTight),
		s.Gap(theme.SpaceHairline),
		paintutil.SurfaceRaised(tokens),
		s.BorderWidth(theme.BorderWidthBase),
		paintutil.BorderBase(tokens),
		paintutil.ControlRadius(tokens),
		s.Overflow(s.Clip),
	).Children(func() {
		// Reuse the action row below the editor so switching modes costs no extra line.
		var finish func()
		if v.edit != nil {
			finish = renderNoteEditor(state, o, v.edit)
		}
		ui.Row().Key("note-head").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
			if note.Line > 0 {
				ui.Text(rangeLabel).Key("note-range").Style(panelchrome.MonoFont(tokens), panelchrome.MutedMicro(tokens), s.FontFeatures("tnum"), s.SingleLine(true), s.NoShrink(true))
			}
			ui.Box().Style(s.Grow(1), s.MinWidth(0)).AccessHidden(true)
			if finish != nil {
				panelchrome.BindClick(button.Button(i18n.Live(c, "threadPanelChangesDone"), button.Options{Style: button.Style{Size: button.Mini, Variant: button.Primary}}).Key("note-done"), finish)
				return
			}
			if onEdit != nil {
				pencil := button.IconButton(i18n.Live(c, "threadPanelChangesEditNote"), icons.Pencil(), button.Style{Variant: button.Quiet, Size: button.Mini}).Key("note-edit").Disabled(v.blocked)
				panelchrome.BindClick(pencil, onEdit)
				if focus {
					panelchrome.FocusWhenMounted(pencil)
				}
			}
			if onDelete != nil {
				delLabel := i18n.Live(c, "threadPanelChangesDeleteNote")
				panelchrome.BindClick(button.IconButton(delLabel, icons.Trash2(), button.Style{
					Variant: button.Quiet,
					Size:    button.Mini,
				}).Key("note-delete"), onDelete)
			}
		})
		if v.edit != nil {
			return
		}
		ui.Text(v.body).Key("note-body").Style(panelchrome.PrimaryCaption(tokens), s.LineHeight(theme.LineHeightCaption), s.Width(s.Fill), s.MinWidth(0)).Selectable()
	})
}
