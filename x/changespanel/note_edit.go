package changespanel

import (
	"slices"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type noteEdit struct {
	key            noteKey
	source         threadcore.ChangeFileIdentity
	card           string
	original, base string
	fullContext    bool
	text           *ui.Signal[string]
	focusInput     bool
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
		if n.Body == p.latest || index < 0 {
			continue
		}
		clear(p.previous[:index])
		p.previous = p.previous[index:]
		next[k] = p
		if notes == nil {
			notes = slices.Clone(data.Notes)
		}
		notes[i].Body = p.latest
	}
	if len(next) == 0 {
		delete(state.pendingNotes, data.Scope)
	} else {
		state.pendingNotes[data.Scope] = next
	}
	if notes != nil {
		data.Notes = notes
	}
	return data
}

func (e *noteEdit) visible(files []File, prefs *Prefs, noiseOpen bool) bool {
	file, ok := findChangeFile(files, e.source.Path, e.source.Staged, e.source.AllowStaging)
	return ok && (!prefs.SeparateNoiseFiles() || noiseOpen || !isNoiseChangeFile(file))
}

func findSavedNote(data Data, key noteKey) (ReviewNote, bool) {
	for _, n := range data.Notes {
		if noteIdentity(data.RootPath, n) == key {
			return n, true
		}
	}
	return ReviewNote{}, false
}

// A scope change can coincide with unmount. In either path the edit
// belongs to the prior queue, whose file is absent from the new snapshot.
func (state *State) reconcileEdit(data Data, validFile, finish bool, o Options) {
	e := state.edit
	if e.source.RootPath == data.RootPath && Scope(e.source.Scope) != changesActiveScope(data) {
		state.commitEdit(o)
		return
	}
	note, ok := findSavedNote(data, e.key)
	if !validFile || !ok {
		if text := e.text.Peek(); strings.TrimSpace(text) != "" {
			state.staleEdit = text
		}
		state.edit = nil
		return
	}
	e.base = note.Body
	if finish {
		state.commitEdit(o)
	}
}

func (state *State) syncNoteEdit(data Data, dupPaths map[string]bool, identities map[threadcore.ChangeEntryKey]threadcore.ChangeFileIdentity, o Options) {
	if e := state.edit; e != nil {
		key := threadcore.ChangeEntryKeyOf(e.source.Path, e.source.Staged, data.AllowStaging, dupPaths)
		folded := !state.resolveEntryExpanded(key) || e.fullContext && !state.ShowFullFile[e.source.Path]
		state.reconcileEdit(data, identities[key] == e.source, folded, o)
	}
}

func (state *State) finishEdit(o Options) {
	if state.edit == nil {
		return
	}
	data := derefChangesData(panelchrome.PeekPtr(state.source))
	state.reconcileEdit(data, fileMatchesIdentity(data, state.edit.source), true, o)
	state.pruneNoteScopes(data)
	state.Refresh()
}

func (state *State) commitEdit(o Options) {
	e := state.edit
	state.edit = nil
	body := e.text.Peek()
	if o.OnEditNote == nil || strings.TrimSpace(body) == "" || body == e.original {
		return
	}
	scope := Scope(e.source.Scope)
	pending := state.pendingNotes[scope]
	if body == e.base {
		delete(pending, e.key)
		if len(pending) == 0 {
			delete(state.pendingNotes, scope)
		}
	} else {
		if state.pendingNotes == nil {
			state.pendingNotes = make(map[Scope]map[noteKey]pendingBody)
		}
		if pending == nil {
			pending = make(map[noteKey]pendingBody)
			state.pendingNotes[scope] = pending
		}
		p := pending[e.key]
		// Match only the latest host baseline and outstanding local writes.
		if !slices.Contains(p.previous, e.base) || p.latest == e.base {
			p.previous = []string{e.base}
		} else if p.latest != body {
			// Editing back to a previous value moves it to the latest slot.
			if i := slices.Index(p.previous, body); i >= 0 {
				p.previous = slices.Delete(p.previous, i, i+1)
			}
			p.previous = append(p.previous, p.latest)
		}
		p.latest = body
		pending[e.key] = p
	}
	o.OnEditNote(e.key.note.ID, body)
}

func bindNoteKeys(ed *ui.TextAreaElement, finish, cancel func()) {
	repeated := false
	mount.ObserveInput(ed.Element, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown {
			repeated = ev.Repeat
		}
	})
	preedit := overlay.TrackPreedit(ed, nil)
	ed.OnTextKey(func(k ui.TextKey) bool {
		if overlay.TextKeyComposing(k, preedit.Marked()) {
			return false
		}
		if repeated && (k.Key == ui.KeyEnter || k.Key == ui.KeyEscape) {
			return true
		}
		if k.Key == ui.KeyEscape && k.Mods == 0 {
			cancel()
			return true
		}
		if k.Key == ui.KeyEnter && k.Mods&(ui.Ctrl|ui.Super) != 0 && k.Mods&(ui.Shift|ui.Alt) == 0 {
			finish()
			return true
		}
		return false
	})
}

func renderNoteEditor(e *noteEdit, finish func()) {
	ed := textarea.TextArea(e.text, textarea.Options{Label: i18n.Live(ui.Current(), "threadPanelChangesEditNote"), Borderless: true, MinLines: 1, MaxLines: 10})
	ed.Key("note-input").Style(panelchrome.PrimaryCaption(theme.TokensOf()), s.LineHeight(theme.LineHeightCaption), s.NoShrink(true))
	bindNoteKeys(ed, finish, finish)
	if e.focusInput {
		e.focusInput = false
		end := utf8.RuneCountInString(e.text.Peek())
		ed.SetTextSelection(end, end)
		panelchrome.FocusWhenMounted(ed.Element)
	}
}
