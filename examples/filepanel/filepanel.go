// Package filepanelexamples contains canonical, compilable Mila UI file panel usage examples.
package filepanelexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

// PanelState groups caller-owned state for file panel examples.
type PanelState struct {
	Files filepanel.State
}

// PanelPrefs groups caller-owned persistent preferences for file panel examples.
type PanelPrefs struct {
	Files filepanel.Prefs
}

// ThreadInfo05 demonstrates a responsive workspace filepanel.Panel sized to its enclosing slot.
//
//mila:example FilePanel-01
func ThreadInfo05(
	state *PanelState,
	prefs *PanelPrefs,
	data *ui.Signal[*filepanel.Data],
	saveFilesPrefs func(filepanel.Prefs),
	selectFile, closeFile func(string),
	closeFiles func([]string),
	openFileInMainTab, showCopiedPath func(string),
	markDraft func(path, content string),
	saveFile func(req filepanel.SaveRequest, complete func(string, error)),
	openLink func(string),
) {
	// Retain state.Files per panel and call Reset on cleanup.
	ui.OnCleanup(state.Files.Reset)
	slot := ui.Column().Style(style.Size(style.Fill), style.Align(style.Center))
	size := slot.Size()
	slot.Children(func() {
		width := ui.NewMemo(func() float32 {
			return min(float32(760), max(float32(380), size.Get().Width-24))
		})
		filepanel.Panel(&state.Files, data, filepanel.Options{
			Prefs:         &prefs.Files,
			OnPrefsChange: saveFilesPrefs,
			ReadOnly:      prop.False,
			OnSelectFile:  selectFile,
			OnCloseFile:   closeFile,
			OnCloseFiles:  closeFiles,
			OnOpenInTab:   openFileInMainTab,
			OnCopyPath:    showCopiedPath,
			OnChange:      markDraft,
			OnSave:        saveFile,
			OnLink:        openLink,
		}).Key("thread-files").Style(style.Width(width.Get))
	})
}

// StandaloneFileView demonstrates a promoted single-document filepanel.View tab.
func StandaloneFileView(
	state *filepanel.ViewState,
	prefs *filepanel.Prefs,
	doc *ui.Signal[*filepanel.Document],
	savePrefs func(filepanel.Prefs),
	saveFile func(req filepanel.SaveRequest, complete func(string, error)),
) {
	// The tab owner calls state.Reset only when permanently closing the document.
	filepanel.View(state, doc, filepanel.ViewOptions{
		RetainOnUnmount: true,
		Prefs:           prefs,
		OnPrefsChange:   savePrefs,
		OnSave:          saveFile,
	}).Key("standalone-file-view")
}
