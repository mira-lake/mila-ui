# Path Picker

`ui/pathpicker` provides filesystem-agnostic directory and file path selection
controls backed by a host-driven asynchronous loader. Both Gallery forms live
in **Reading & Developer → Path Picker**:

- **`PathPicker-01`** (Path Browser and Dialog): full directory and file navigation via `pathpicker.Browser` and `pathpicker.PathPickerDialog`.
- **`PathPicker-02`** (Inline Path Input): single-line form field via `pathpicker.PathInput` with an anchored completion popover and a joined browse button that launches `PathPickerDialog`.

## Host ownership and asynchronous loading

Applications retain one zero-ready [`State`](../../ui/pathpicker/state.go) per
picker instance and supply directory contents asynchronously through
`Options.OnLoadDirectory` and `State.ApplyDirectoryResult`. The package never
reads or writes the local filesystem directly.

`State` is single-threaded UI state: **`State.ApplyDirectoryResult` and
`State.ApplyCreateResult` must always be called on the original UI thread**,
never directly from a background goroutine. Perform remote RPC or disk I/O off
the UI thread. Capture `c := ui.Current()` before starting the goroutine
and deliver the result with `c.Post` or `Window.Update`. Check for teardown
inside the posted callback.

Every navigation and folder-creation request receives a monotonically
increasing `RequestID`. Echo `RequestID` back in `DirectoryResult` and
`CreateResult` so out-of-order, duplicate terminal, and post-`Close` replies
are discarded automatically and never overwrite newer navigation or drafts.
`LoadRequest.Done` closes on completion, replacement, unmount or disposal.
Use it to stop outstanding reads and still echo the request ID on delivery.
When a path input and its dialog share callbacks, use `LoadRequest.Inline`
and `CreateRequest.Inline` to keep the input's suggestions separate from
the dialog's listing. Each surface owns its current directory and request IDs.
Reserve `DirectoryResult{RequestID: 0}` for explicit host preloading.
With a matching request ID, a directory reply can omit `Path`. A supplied
path must normalize to the requested directory. A create reply without an
ID cannot close or change an unsubmitted folder draft. A successful reply
must identify a child folder. Unresolved parent steps such as `../..` do
not consume a pending creation request.

When handling `Options.OnToggleFavorite`, update `Options.Favorites` to
reflect accepted changes. A folder also stays starred while its
`Entry.Favorite` flag is set. Stars and favorite places update immediately.
The list keeps its order through filtering and same-directory updates.
Refresh, revisit the directory or reopen the picker to sort favorites first.

Call the model’s `Close()` method to retire its picker with `State.Close()`.

Create the model once with `NewModel`. The dialog follows `Open` and resets it
on confirmation, cancellation, Escape or backdrop dismissal. Setting `Open`
to false from the host closes the dialog without calling `OnCancel`.
The example simulates listing and creation. Only confirmation updates `Chosen`.

```go
package pathpickerdialogexample

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type Model struct {
	Closed bool
	Open   *ui.Signal[bool]
	Picker pathpicker.State
	Chosen *ui.Signal[string]
}

func NewModel() *Model {
	return &Model{Open: ui.NewSignal(false), Chosen: ui.NewSignal("")}
}

func (m *Model) Close() {
	m.Closed = true
	m.Picker.Close()
}

func (m *Model) View() {
	c := ui.Current()
	button.Button("Choose Directory", button.Options{
		Style: button.Style{Variant: button.Neutral},
	}).OnClick(func() {
		if m.Picker.CurrentPath() == "" {
			m.Picker.SetPath("~/workspaces")
		}
		m.Open.Set(true)
	})

	pathpicker.PathPickerDialog(m.Open, &m.Picker, pathpicker.DialogOptions{
		Options: pathpicker.Options{
			ContextSubtitle: prop.Str("Remote · ~/workspaces"),
			HomePath:        prop.Str("~"),
			PathStyle:       pathpicker.PathStylePOSIX,
			CreatePolicy:    pathpicker.CreateExplicit,
			OnLoadDirectory: func(r pathpicker.LoadRequest) {
				go func() {
					// Perform async filesystem or RPC listing off the UI thread.
					entries := []pathpicker.Entry{
						{Name: "mila-ui", IsDir: true, GitRepo: true, GitBranch: "main"},
						{Name: "atlas-api", IsDir: true, GitRepo: true, GitBranch: "feat/sync"},
					}
					if r.IncludeHidden {
						entries = append(entries, pathpicker.Entry{Name: ".git", IsDir: true, Hidden: true})
					}
					select {
					case <-r.Done:
						return
					default:
					}
					c.Post(func() {
						if m.Closed {
							return
						}
						m.Picker.ApplyDirectoryResult(pathpicker.DirectoryResult{
							RequestID: r.RequestID,
							Path:      r.Path,
							Status:    pathpicker.LoadReady,
							Entries:   entries,
						})
					})
				}()
			},
			OnCreateDirectory: func(r pathpicker.CreateRequest) {
				go func() {
					// Create the directory here and report any failure in ErrorMessage.
					c.Post(func() {
						if m.Closed {
							return
						}
						m.Picker.ApplyCreateResult(pathpicker.CreateResult{
							RequestID:   r.RequestID,
							ParentPath:  r.ParentPath,
							CreatedPath: r.FullPath,
							Entry:       &pathpicker.Entry{Name: r.Name, Path: r.FullPath, IsDir: true},
						})
					})
				}()
			},
			OnConfirm: func(ev pathpicker.ConfirmEvent) {
				m.Chosen.Set(ev.Path)
			},
		},
	})
}
```

## Inline form path input (`PathInput`)

Bind a caller-owned `*ui.Signal[string]` and retained `*pathpicker.State` to
`pathpicker.PathInput`. `NewFormModel` starts with an empty field. The picker
can load its home directory without writing that path into the form.
Focusing the field or typing path separators opens an anchored completion
popover with fuzzy match highlighting, quick-jump favorite
and recent chips, `Tab` folder drill-down, and `Backspace` parent stepping. The
joined trailing button opens `PathPickerDialog` at the current path. Inline edits
write the resolved path to the binding before calling `InputOptions.OnChange`.
The browse dialog uses an independent draft. Only confirmation writes back to
the binding, so canceling preserves the form value. Deliver replies for both
the input and its attached draft to the same `State` with the original request ID.

Use `m.Workspace.Set(path)` to change the form value from the host. To switch
owners while mounted, wrap `PathInput` or `PathPickerDialog` in `ui.DynamicOn`
keyed by the owner's state pointer. Keep each pointer stable for its owner's lifetime.

```go
package pathpickerinputexample

import (
	"path"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type FormModel struct {
	Workspace *ui.Signal[string]
	Adopted   *ui.Signal[string]
	State     pathpicker.State
	Created   map[string][]pathpicker.Entry
}

func NewFormModel() *FormModel {
	return &FormModel{
		Workspace: ui.NewSignal(""),
		Adopted:   ui.NewSignal(""),
		Created:   map[string][]pathpicker.Entry{},
	}
}

func (m *FormModel) Close() {
	m.State.Close()
}

func (m *FormModel) View() {
	entriesFor := func(dir string) []pathpicker.Entry {
		return append([]pathpicker.Entry{
			{Name: "mila-ui", IsDir: true, GitBranch: "main"},
		}, m.Created[dir]...)
	}
	pathpicker.PathInput(m.Workspace, &m.State, pathpicker.InputOptions{
		Label: prop.Str("Workspace directory"),
		Options: pathpicker.Options{
			CreatePolicy: pathpicker.CreateAuto,
			HomePath:     prop.Str("~"),
			PathStyle:    pathpicker.PathStylePOSIX,
			OnLoadDirectory: func(req pathpicker.LoadRequest) {
				m.State.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      req.Path,
					Status:    pathpicker.LoadReady,
					Entries:   entriesFor(req.Path),
				})
			},
			OnCreateDirectory: func(req pathpicker.CreateRequest) {
				entry := pathpicker.Entry{Name: req.Name, Path: req.FullPath, IsDir: true}
				m.Created[req.ParentPath] = append(m.Created[req.ParentPath], entry)
				m.State.ApplyCreateResult(pathpicker.CreateResult{
					RequestID:   req.RequestID,
					ParentPath:  req.ParentPath,
					CreatedPath: req.FullPath,
					Entry:       &entry,
				})
			},
			OnConfirm: func(ev pathpicker.ConfirmEvent) {
				if ev.WillCreate {
					// Create ev.Path before adopting it; fall back on error.
					parent := path.Dir(ev.Path)
					m.Created[parent] = append(m.Created[parent], pathpicker.Entry{Name: ev.Name, Path: ev.Path, IsDir: true})
					m.State.ApplyDirectoryResult(pathpicker.DirectoryResult{
						Path:    parent,
						Status:  pathpicker.LoadReady,
						Entries: entriesFor(parent),
					})
				}
				m.Adopted.Set(ev.Path)
			},
		},
	})
}
```

## Modes, hidden dotfiles, and creation policies

- **Selection modes**: `ModeDirectory` (default) selects a single directory; set `ShowFilesInDirectoryMode: true` to display files below directories as muted, non-selectable context rows. `ModeFile` selects a single file and supports case-insensitive extension filtering via `AllowedExtensions` (for example `[]string{".go", ".md"}`).
- **Hidden dotfiles**: Entries whose name starts with `.` (or have `Entry.Hidden == true`) are omitted by default. Users can toggle explicit dotfile visibility from the toolbar, or type a leading `.` in the active path segment to temporarily reveal dotfiles without changing `State.ShowHidden()`.
- **Directory creation policies**:
  1. `CreateForbidden`: omits the inline New Folder button; typing a nonexistent path displays a "Path does not exist" notice and disables confirmation.
  2. `CreateExplicit` (default) exposes the inline New Folder button and validates
     the name before invoking `OnCreateDirectory`. Validation checks empty names,
     dot segments, illegal path characters, reserved Windows names, and
     duplicates. Confirmation stays disabled for nonexistent paths.
     In a directory browser or dialog with a creation callback, Enter on a valid
     unmatched name in a loaded directory opens a prefilled draft. Press Enter
     again to request creation. With partial matches, Enter selects the highlighted
     item. New Folder preselects the typed name if valid and unused.
     The compact completion list does not open a draft. In
     directory mode, a not-found result for the current
     directory also offers a named create action when the parent path can be
     resolved, the name passes validation, and `OnCreateDirectory` is supplied.
     A successful creation receipt for that directory supersedes overlapping
     older load requests for it.
  3. `CreateAuto`: exposes inline creation and also switches the primary confirm button to "Create & Select" when a nonexistent directory path is entered, delivering `ConfirmEvent{WillCreate: true}` to `OnConfirm`.
- **Cross-platform paths**: `PathStyleAuto` detects POSIX (`/` and `~/`) and Windows (`C:\`, `D:\`, `\\server\share`) paths automatically; callers may force `PathStylePOSIX` or `PathStyleWindows`.
  POSIX folder names can contain a literal backslash. Windows treats both
  slash forms as separators. Windows sibling lookup, duplicate checks and
  creation replies ignore case and trailing ASCII spaces in existing names.
  A trailing ASCII space is still invalid in a proposed Windows folder name.
  A newly created hidden folder stays visible across a refresh that changes
  only the case of its Windows path. A relative path that reduces to just
  whitespace normalizes to the empty string. Parent navigation stops at
  unresolved `..` steps.
- When a directory is missing, `CreateAuto` validates the names of all folders
  in the normalized target below its root before offering creation.

## Keyboard and pointer contract

In `Browser` and the standalone dialog, a single click selects a row.
Releasing the second click on the same selected row enters a directory or
confirms a selectable file. In `PathInput`'s completion popover under default
`ModeDirectory`, a single click on a directory row confirms and closes the
popover immediately (do not double-click); use `Tab`, typing `/`, or the row's
folder chevron to drill down while keeping completion open. The action buttons
keep their space as selection changes, and the branch badge gains color on
selection.

The omnibar and `PathInput` support these gestures.

- `←` / `→` are never intercepted and remain dedicated to native text caret movement.
- `↑` / `↓` move highlight across selectable entries, skipping muted context files.
- `Tab`, typing `/`, or clicking a row's folder chevron drills into a directory while keeping browsing or completion open (in `Browser` and dialogs, double-clicking a directory row also drills into it).
- `Backspace` at the end of the input when the active filter segment is empty steps smoothly up to the parent directory.
- `Enter` confirms the highlighted item (or the current directory when no child is highlighted in `ModeDirectory`; in `ModeFile`, pressing `Enter` on a highlighted folder drills into it). With `CreateExplicit` and a creation callback, press `Enter` on a valid unmatched folder name in a loaded directory to edit it in the browser or dialog, then press `Enter` again to create it.
- `F1` toggles contextual keyboard help.
- `Escape` closes the open keyboard help or cancels a folder-creation draft
  first. Otherwise it closes the completion popover or dismisses
  `PathPickerDialog` without confirming.
- Active IME preedit sessions are preserved without stealing `Enter`, `Escape`, `Tab`, `Backspace`, or arrow keys.
- A compact circular `?` [`helptip.HelpTip`](help-tip.md) trigger in the browser header (and inside the `PathInput` completion header) discloses the grouped keyboard cheat sheet on demand so the footer stays single-line and uncluttered.

## Appearances and reduced motion

Moon Light, Moon Dark, OLED Pure Black, and High Contrast resolve automatically
from `ui/theme` semantic tokens. OLED Pure Black keeps pure `#000000` surfaces
with crisp uniform 1-DIP hairline outlines and zero shadows. `Options.IconTint` scales
directory and file entry icon saturation through `theme.Tint` (`0%` neutral
monochrome to `100%` vivid semantic tint, defaulting to `40%`), while disabled
and muted context rows remain `0%` monochrome. Reduced motion follows
`theme.WithReducedMotion` and the window's system `ReduceMotion` preference.
