package changespanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderSavedCard(state *State, o Options, entry *changeDiffEntry, k string, saved savedAnnotation) ui.Element {
	source := entry.source
	note := saved.note
	current := func() bool {
		_, ok := entry.savedNotes[k]
		return ok && entry.source == source && state.diffEntries[entry.key] == entry && fileMatchesIdentity(derefChangesData(panelchrome.PeekPtr(state.source)), source)
	}
	var clicks mount.RowClicks[ui.Element]
	edit := func() bool {
		if !current() {
			return false
		}
		state.finishEdit(o)
		if !current() || state.staleEdit != "" {
			return false
		}
		data := derefChangesData(panelchrome.PeekPtr(state.source))
		data.Scope = changesActiveScope(data)
		key := noteIdentity(source.RootPath, note)
		target, ok := findSavedNote(state.applyNoteEdits(data), key)
		if !ok {
			return false
		}
		state.edit = &noteEdit{
			source:      source,
			card:        k,
			key:         key,
			original:    target.Body,
			text:        ui.NewSignal(target.Body),
			focusInput:  true,
			fullContext: state.ShowFullFile[note.Path],
		}
		state.Refresh()
		return true
	}
	remove := func() bool {
		if !current() {
			return false
		}
		o.OnDeleteNote(note.ID)
		return true
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	side := editor.DiffNew
	if note.OldSide {
		side = editor.DiffOld
	}
	label := formatLineRangeLabelLive(c, side, note.Line, note.EndLine)
	card := ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(theme.SpaceHairline, theme.SpaceTight))
	return card.Children(func() {
		ui.Column().Style(
			s.Width(s.Fill), s.NoShrink(true), s.MinWidth(0),
			s.Padding(theme.SpaceMicro, theme.SpaceTight), s.Gap(theme.SpaceHairline),
			paintutil.SurfaceRaised(tokens), s.BorderWidth(theme.BorderWidthBase),
			paintutil.BorderBase(tokens), paintutil.ControlRadius(tokens), s.Overflow(s.Clip),
		).Children(func() {
			var restoreFocus bool
			render := func(e *noteEdit) {
				focus := restoreFocus
				restoreFocus = false
				finish := func() bool {
					if e != nil && state.edit == e {
						state.finishEdit(o)
						restoreFocus = ui.Untrack(card.FocusWithin)
						return true
					}
					return false
				}
				ui.Row().Key("note-head").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
					ui.Text(label).Key("note-range").Style(panelchrome.MonoFont(tokens), panelchrome.MutedMicro(tokens), s.FontFeatures("tnum"), s.SingleLine(true), s.NoShrink(true))
					ui.Box().Style(s.Grow(1), s.MinWidth(0)).AccessHidden(true)
					if e != nil {
						done := button.Button(i18n.Live(c, "threadPanelChangesDone"), button.Options{Style: button.Style{Size: button.Mini, Variant: button.Primary}}).Key("note-done")
						// Keep the delete slot empty until the editor closes.
						if o.OnDeleteNote != nil && note.ID != "" {
							done.Style(s.MarginEnd(button.Mini.Height() + theme.SpaceMicro))
						}
						panelchrome.BindClick(done.OnKey(mount.RepeatActivation), clicks.Guard(done, done, finish))
						return
					}
					style := button.Style{Variant: button.Quiet, Size: button.Mini}
					if saved.view != nil {
						pencil := button.IconButton(i18n.Live(c, "threadPanelChangesEditNote"), icons.Pencil(), style).Key("note-edit").Disabled(func() bool { return saved.view.Get().blocked })
						saved.bindAction(pencil, clicks.Guard(pencil, pencil, edit))
						if focus {
							panelchrome.FocusWhenMounted(pencil)
						}
					}
					if o.OnDeleteNote != nil && note.ID != "" {
						del := button.IconButton(i18n.Live(c, "threadPanelChangesDeleteNote"), icons.Trash2(), style).Key("note-delete")
						saved.bindAction(del, clicks.Guard(del, del, remove))
					}
				})
				if e != nil {
					renderNoteEditor(e, func() { finish() })
					return
				}
				body := prop.Str(note.Body)
				if saved.view != nil {
					body = func() string { return saved.view.Get().body }
				}
				ui.Text(body).Key("note-body").Style(panelchrome.PrimaryCaption(tokens), s.LineHeight(theme.LineHeightCaption), s.Width(s.Fill), s.MinWidth(0)).Selectable()
			}
			if saved.view == nil {
				render(nil)
			} else {
				ui.DynamicOn(func() *noteEdit { return saved.view.Get().edit }, render)
			}
		})
	})
}

// An editable card survives body changes. Discard a press spanning a
// replacement so it cannot edit or delete text the user has not seen.
func (saved savedAnnotation) bindAction(b ui.Element, action func()) {
	b.OnKey(mount.RepeatActivation)
	if saved.view == nil {
		panelchrome.BindClick(b, action)
		return
	}
	blocked := mount.GuardTargetRelease(b, func() func() bool {
		body := saved.view.Peek().body
		return func() bool { return saved.view.Peek().body == body }
	})
	panelchrome.BindClick(b, func() {
		if !blocked() {
			action()
		}
	})
}
