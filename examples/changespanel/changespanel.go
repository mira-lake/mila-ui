// Package changespanelexamples contains canonical, compilable Mila UI changes panel usage examples.
package changespanelexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

// PanelState groups caller-owned per-panel states for changes panel examples.
type PanelState struct {
	Changes changespanel.State
}

// PanelPrefs groups caller-owned persistent panel preferences.
type PanelPrefs struct {
	Changes changespanel.Prefs
}

// ThreadInfo03 demonstrates the revision-bound Changes review panel with staging,
// viewed tracking, and review note workflows.
//
//mila:example ChangesPanel-01
func ThreadInfo03(
	state *PanelState,
	prefs *PanelPrefs,
	data *ui.Signal[*changespanel.Data],
	saveChangesPrefs func(changespanel.Prefs),
	setScope func(changespanel.Scope),
	selectFile, stageFile, unstageFile, confirmRevert func(string),
	markViewed func(path, revision string, viewed bool),
	attachSelection func(changespanel.SelectionRef),
	addNote, sendNote func(changespanel.ReviewNote),
	editNote func(id, body string),
	deleteNote func(string),
	sendNotesToChat func([]changespanel.ReviewNote),
	openFile, revealFile func(string),
) {
	// Retain state.Changes per panel and publish revision-stamped snapshots through data.
	changespanel.Panel(&state.Changes, data, changespanel.Options{
		Width:             360,
		Prefs:             &prefs.Changes,
		OnPrefsChange:     saveChangesPrefs,
		OnScopeChange:     setScope,
		OnSelectFile:      selectFile,
		OnStageFile:       stageFile,
		OnUnstageFile:     unstageFile,
		OnRevertFile:      confirmRevert,
		OnViewedChange:    markViewed,
		OnAttachToChat:    attachSelection,
		OnAddNote:         addNote,
		OnSendNoteNow:     sendNote,
		OnEditNote:        editNote,
		OnDeleteNote:      deleteNote,
		OnSendNotes:       sendNotesToChat,
		OnOpenInWorkspace: openFile,
		OnOpenExternal:    revealFile,
	}).Key("thread-changes").Style(style.Width(360))
}

// StandaloneDiffView demonstrates mounting DiffView for a promoted single-file diff tab.
func StandaloneDiffView(
	state *changespanel.DiffViewState,
	file *ui.Signal[*changespanel.File],
) ui.Element {
	return changespanel.DiffView(state, file, changespanel.DiffViewOptions{
		ScopeKey:    "uncommitted",
		MissingPath: prop.Str("view.go"),
	}).Key("standalone-diff-view")
}
