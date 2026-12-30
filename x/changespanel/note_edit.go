package changespanel

import (
	"slices"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type noteEdit struct {
	key                     noteKey
	source                  threadcore.ChangeFileIdentity
	card                    string
	original                string
	text                    *ui.Signal[string]
	focusInput, focusPencil bool
}

// A host may publish several edits after the next copy or send. Keep the
// superseded bodies until the corresponding snapshots arrive in order.
type pendingBody struct {
	previous []string
	latest   string
}

func (state *State) applyNoteEdits(data Data) Data {
	pending := state.pendingNotes[data.Scope]
	if len(pending) == 0 {
		return data
	}
	var notes []ReviewNote
	next := make(map[noteKey]pendingBody, len(pending))
	for i, n := range data.Notes {
		k := noteIdentity(data.RootPath, n)
		p, ok := pending[k]
		if !ok {
			continue
		}
		index := slices.Index(p.previous, n.Body)
		if index < 0 {
			continue
		}
		p.previous = p.previous[index:]
		next[k] = p
		if notes == nil {
			notes = slices.Clone(data.Notes)
		}
		notes[i].Body = p.latest
	}
	state.pendingNotes[data.Scope] = next
	if notes != nil {
		data.Notes = notes
	}
	return data
}

func (e *noteEdit) present(data Data) bool {
	return slices.ContainsFunc(data.Notes, func(n ReviewNote) bool {
		return noteIdentity(data.RootPath, n) == e.key
	})
}

func (state *State) invalidateEdit() {
	if text := state.edit.text.Peek(); strings.TrimSpace(text) != "" {
		state.staleEdit = &inlineDraft{text: text, stale: true}
	}
	state.edit = nil
}

func (state *State) syncNoteEdit(data Data, dupPaths map[string]bool, identities map[threadcore.ChangeEntryKey]threadcore.ChangeFileIdentity, o Options) {
	e := state.edit
	if e == nil {
		return
	}
	if Scope(e.source.Scope) != data.Scope {
		state.commitEdit(o)
		return
	}
	key := threadcore.ChangeEntryKeyOf(e.source.Path, e.source.Staged, data.AllowStaging, dupPaths)
	if identities[key] != e.source || !e.present(data) {
		state.invalidateEdit()
		return
	}
	if !state.resolveEntryExpanded(key) {
		state.commitEdit(o)
	}
}

func (state *State) finishEdit(o Options) {
	if state.edit == nil {
		return
	}
	data := derefChangesData(panelchrome.PeekPtr(state.source))
	if !fileMatchesIdentity(data, state.edit.source) || !state.edit.present(data) {
		state.invalidateEdit()
	} else {
		state.commitEdit(o)
	}
	state.Refresh()
}

func (state *State) commitEdit(o Options) {
	e := state.edit
	state.edit = nil
	body := e.text.Peek()
	if strings.TrimSpace(body) == "" || body == e.original {
		return
	}
	if state.pendingNotes == nil {
		state.pendingNotes = make(map[Scope]map[noteKey]pendingBody)
	}
	scope := Scope(e.source.Scope)
	pending := state.pendingNotes[scope]
	if pending == nil {
		pending = make(map[noteKey]pendingBody)
		state.pendingNotes[scope] = pending
	}
	p := pending[e.key]
	p.previous = append(p.previous, e.original)
	p.latest = body
	pending[e.key] = p
	o.OnEditNote(e.key.note.ID, body)
}

func renderNoteEditor(state *State, o Options, e *noteEdit) func() {
	c := ui.Current()
	finish := func() {
		if state.edit == e {
			e.focusPencil = true
			state.finishEdit(o)
		}
	}
	ed := textarea.TextArea(e.text, textarea.Options{Label: i18n.Live(c, "threadPanelChangesEditNote"), Borderless: true, MinLines: 1, MaxLines: 10})
	ed.Key("note-input").Style(panelchrome.PrimaryCaption(theme.TokensOf()), s.LineHeight(theme.LineHeightCaption), s.NoShrink(true))
	preedit := overlay.TrackPreedit(ed, nil)
	ed.OnTextKey(func(k ui.TextKey) bool {
		if overlay.TextKeyComposing(k, preedit.Marked()) {
			return false
		}
		if (k.Key == ui.KeyEscape && k.Mods == 0) || (k.Key == ui.KeyEnter && k.Mods&(ui.Ctrl|ui.Super) != 0 && k.Mods&(ui.Shift|ui.Alt) == 0) {
			finish()
			return true
		}
		return false
	})
	if e.focusInput {
		e.focusInput = false
		end := utf8.RuneCountInString(e.text.Peek())
		ed.SetTextSelection(end, end)
		panelchrome.FocusWhenMounted(ed.Element)
	}
	return finish
}
