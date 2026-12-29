// Package pathpickerexamples contains canonical, compilable Mila UI path picker usage examples.
package pathpickerexamples

import (
	"path"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// WorkspacePicker holds host-owned modal state for PathPicker01.
type WorkspacePicker struct {
	Open    *ui.Signal[bool]
	Picker  *pathpicker.State
	Chosen  string
	Created map[string][]pathpicker.Entry
}

// NewWorkspacePicker creates retained state for PathPicker01.
func NewWorkspacePicker() *WorkspacePicker {
	return &WorkspacePicker{
		Open:    ui.NewSignal(false),
		Picker:  pathpicker.NewState("~"),
		Created: map[string][]pathpicker.Entry{},
	}
}

// Close releases retained path picker resources on permanent retirement.
func (m *WorkspacePicker) Close() { m.Picker.Close() }

// SettingsForm holds host-owned input value and completion state for PathPicker02.
type SettingsForm struct {
	Dir     *ui.Signal[string]
	State   *pathpicker.State
	Adopted string
	Created map[string][]pathpicker.Entry
}

// NewSettingsForm creates retained state for PathPicker02.
func NewSettingsForm() *SettingsForm {
	return &SettingsForm{
		Dir:     ui.NewSignal("~/workspaces/"),
		State:   pathpicker.NewState("~"),
		Created: map[string][]pathpicker.Entry{},
	}
}

// Close releases retained path picker resources on permanent retirement.
func (m *SettingsForm) Close() { m.State.Close() }

// PathPicker01 demonstrates launching a modal path picker dialog with asynchronous host directory loading.
//
//mila:example PathPicker-01
func PathPicker01(model *WorkspacePicker) {
	// Retain model.Open = ui.NewSignal(false) and model.Picker = pathpicker.NewState("~")
	// on the window model, and call model.Picker.Close() on permanent retirement.
	button.Button("Browse", button.Options{}).OnClick(func() { model.Open.Set(true) })
	pathpicker.PathPickerDialog(model.Open, model.Picker, pathpicker.DialogOptions{
		Options: pathpicker.Options{
			Mode:                     pathpicker.ModeDirectory,
			ShowFilesInDirectoryMode: true,
			CreatePolicy:             pathpicker.CreateExplicit,
			IconTint:                 theme.Tint{},
			ContextSubtitle:          prop.Str("Remote · ~/workspaces"),
			PathStyle:                pathpicker.PathStylePOSIX,
			HomePath:                 prop.Str("~"),
			OnLoadDirectory: func(req pathpicker.LoadRequest) {
				// Carry req.RequestID into the result even when loading asynchronously.
				entries := append([]pathpicker.Entry{{Name: "mila-ui", IsDir: true, GitBranch: "main"}}, model.Created[req.Path]...)
				model.Picker.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      req.Path,
					Status:    pathpicker.LoadReady,
					Entries:   entries,
				})
			},
			OnCreateDirectory: func(req pathpicker.CreateRequest) {
				entry := pathpicker.Entry{Name: req.Name, Path: req.FullPath, IsDir: true}
				if model.Created == nil {
					model.Created = map[string][]pathpicker.Entry{}
				}
				model.Created[req.ParentPath] = append(model.Created[req.ParentPath], entry)
				model.Picker.ApplyCreateResult(pathpicker.CreateResult{
					RequestID:   req.RequestID,
					ParentPath:  req.ParentPath,
					CreatedPath: req.FullPath,
					Entry:       &entry,
				})
			},
			OnConfirm: func(ev pathpicker.ConfirmEvent) { model.Chosen = ev.Path },
		},
	})
}

// PathPicker02 demonstrates a single-line path input with completion popover and joined browse dialog.
//
//mila:example PathPicker-02
func PathPicker02(model *SettingsForm) {
	// Retain model.Dir = ui.NewSignal("~/workspaces/") and model.State = pathpicker.NewState("~")
	// on the window model, and call model.State.Close() on permanent retirement.
	entriesFor := func(dir string) []pathpicker.Entry {
		return append([]pathpicker.Entry{{Name: "mila-ui", IsDir: true, GitBranch: "main"}}, model.Created[dir]...)
	}
	pathpicker.PathInput(model.Dir, model.State, pathpicker.InputOptions{
		Label:            prop.Str("Workspace directory"),
		Compact:          false,
		ReadOnly:         prop.False,
		HideBrowseButton: false,
		Options: pathpicker.Options{
			CreatePolicy: pathpicker.CreateAuto,
			IconTint:     theme.Tint{},
			HomePath:     prop.Str("~"),
			PathStyle:    pathpicker.PathStylePOSIX,
			OnLoadDirectory: func(req pathpicker.LoadRequest) {
				model.State.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      req.Path,
					Status:    pathpicker.LoadReady,
					Entries:   entriesFor(req.Path),
				})
			},
			OnCreateDirectory: func(req pathpicker.CreateRequest) {
				entry := pathpicker.Entry{Name: req.Name, Path: req.FullPath, IsDir: true}
				if model.Created == nil {
					model.Created = map[string][]pathpicker.Entry{}
				}
				model.Created[req.ParentPath] = append(model.Created[req.ParentPath], entry)
				model.State.ApplyCreateResult(pathpicker.CreateResult{
					RequestID:   req.RequestID,
					ParentPath:  req.ParentPath,
					CreatedPath: req.FullPath,
					Entry:       &entry,
				})
			},
			OnConfirm: func(ev pathpicker.ConfirmEvent) {
				if ev.WillCreate {
					if model.Created == nil {
						model.Created = map[string][]pathpicker.Entry{}
					}
					parent := path.Dir(ev.Path)
					model.Created[parent] = append(model.Created[parent], pathpicker.Entry{Name: ev.Name, Path: ev.Path, IsDir: true})
					model.State.ApplyDirectoryResult(pathpicker.DirectoryResult{
						Path:    parent,
						Status:  pathpicker.LoadReady,
						Entries: entriesFor(parent),
					})
				}
				model.Adopted = ev.Path
			},
		},
	})
}
