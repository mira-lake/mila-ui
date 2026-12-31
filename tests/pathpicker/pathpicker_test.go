package pathpicker_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func placesOf(items ...pathpicker.Place) func() []pathpicker.Place {
	return func() []pathpicker.Place { return items }
}

type fakeFS struct {
	dirs   map[string][]pathpicker.Entry
	errors map[string]pathpicker.LoadStatus
	reqs   []pathpicker.LoadRequest
	deferL bool
}

func newFakeFS() *fakeFS {
	return &fakeFS{
		dirs: map[string][]pathpicker.Entry{
			"~": {
				{Name: "workspaces", IsDir: true},
				{Name: "documents", IsDir: true},
				{Name: "restricted", IsDir: true},
				{Name: ".config", IsDir: true, Hidden: true},
				{Name: ".zshrc", IsDir: false, Hidden: true, Size: 840},
			},
			"~/workspaces": {
				{Name: "mila-ui", IsDir: true, GitRepo: true, GitBranch: "main", Favorite: true},
				{Name: "backend-api", IsDir: true, GitRepo: true, GitBranch: "feat/auth"},
				{Name: "empty-sandbox", IsDir: true},
				{Name: ".git-cache", IsDir: true},
				{Name: "README.md", IsDir: false, Size: 2048},
				{Name: "config.json", IsDir: false, Size: 512},
			},
			"~/workspaces/mila-ui": {
				{Name: "ui", IsDir: true},
				{Name: "docs", IsDir: true},
				{Name: ".git", IsDir: true},
				{Name: "go.mod", IsDir: false, Size: 1024},
				{Name: "README.md", IsDir: false, Size: 6144},
			},
			"~/workspaces/mila-ui/ui": {
				{Name: "pathpicker", IsDir: true},
				{Name: "composer", IsDir: true},
			},
			"~/workspaces/empty-sandbox": {},
		},
		errors: map[string]pathpicker.LoadStatus{
			"~/restricted": pathpicker.LoadPermissionDenied,
		},
	}
}

func (f *fakeFS) load(state *pathpicker.State) func(pathpicker.LoadRequest) {
	return func(req pathpicker.LoadRequest) {
		f.reqs = append(f.reqs, req)
		if f.deferL {
			return
		}
		f.deliver(state, req)
	}
}

func (f *fakeFS) deliver(state *pathpicker.State, req pathpicker.LoadRequest) bool {
	if st, ok := f.errors[req.Path]; ok {
		return state.ApplyDirectoryResult(pathpicker.DirectoryResult{
			RequestID: req.RequestID,
			Path:      req.Path,
			Status:    st,
		})
	}
	entries, ok := f.dirs[req.Path]
	if !ok {
		return state.ApplyDirectoryResult(pathpicker.DirectoryResult{
			RequestID: req.RequestID,
			Path:      req.Path,
			Status:    pathpicker.LoadNotFound,
		})
	}
	return state.ApplyDirectoryResult(pathpicker.DirectoryResult{
		RequestID: req.RequestID,
		Path:      req.Path,
		Status:    pathpicker.LoadReady,
		Entries:   entries,
	})
}

func focusOmnibar(t testing.TB, tt *ui.Tester) {
	t.Helper()
	ed, ok := tt.AccessByRole(ui.RoleComboBox, "")
	if !ok {
		t.Fatal("expected path omnibar combobox")
	}
	tt.ClickAt(ui.Point{X: ed.Bounds.X + ed.Bounds.W - 12, Y: ed.Bounds.Y + ed.Bounds.H/2})
}

func newEnTester(t testing.TB, view func(), w, h int) *ui.Tester {
	t.Helper()
	ready := ui.NewSignal(false)
	tt := testkit.New(t, func() { ui.Show(ready, view) }, testkit.WithSize(float32(w), float32(h)), testkit.WithoutTheme()).Tester
	tt.SetLocale("en")
	ready.Set(true)
	tt.Frame()
	tt.Frame()
	return tt
}

func TestStalenessGuardDiscardsOlderDirectoryResponses(t *testing.T) {
	fs := newFakeFS()
	fs.deferL = true
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()

	tt := newEnTester(t, func() {
		pathpicker.Browser(state, pathpicker.Options{
			HomePath:        prop.Str("~"),
			OnLoadDirectory: fs.load(state),
		})
	}, 780, 540)

	if len(fs.reqs) != 1 || fs.reqs[0].Path != "~/workspaces" {
		t.Fatalf("expected initial request for ~/workspaces, got %+v", fs.reqs)
	}
	firstReq := fs.reqs[0]
	if !tt.HasText("Loading directory") {
		t.Fatal("expected loading state while request is in flight")
	}

	// Navigate to a newer directory before the first request returns.
	state.Navigate("~/workspaces/mila-ui", fs.load(state))
	tt.Frame()
	if len(fs.reqs) != 2 || fs.reqs[1].Path != "~/workspaces/mila-ui" {
		t.Fatalf("expected second request for ~/workspaces/mila-ui, got %+v", fs.reqs)
	}
	secondReq := fs.reqs[1]

	// Deliver newer response first.
	if !fs.deliver(state, secondReq) {
		t.Fatal("expected newer response to be accepted")
	}
	tt.Frame()
	if !tt.HasText("docs") || tt.HasText("backend-api") {
		t.Fatal("expected newer directory entries to be displayed")
	}

	// Now deliver stale older response — must be ignored!
	if fs.deliver(state, firstReq) {
		t.Fatal("stale older RequestID should have been rejected")
	}
	tt.Frame()
	if !tt.HasText("docs") || tt.HasText("backend-api") {
		t.Fatal("stale response overwrote newer directory entries")
	}
}

func TestKeyboardFlowMatchesComposerMuscleMemory(t *testing.T) {
	fs := newFakeFS()
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	var confirmed []pathpicker.ConfirmEvent

	tt := newEnTester(t, func() {
		pathpicker.Browser(state, pathpicker.Options{
			HomePath:        prop.Str("~"),
			OnLoadDirectory: fs.load(state),
			OnConfirm:       func(ev pathpicker.ConfirmEvent) { confirmed = append(confirmed, ev) },
		})
	}, 780, 540)

	focusOmnibar(t, tt)

	// 1. Enter with no child highlighted confirms current directory ("~/workspaces").
	tt.Key(0, ui.KeyEnter)
	if len(confirmed) != 1 || confirmed[0].Path != "~/workspaces" || !confirmed[0].IsDir {
		t.Fatalf("Enter on current dir = %+v, want ~/workspaces", confirmed)
	}

	// 2. Down highlights first folder (mila-ui, favorited first), Tab drills into it.
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if state.SelectedPath() != "~/workspaces/mila-ui" {
		t.Fatalf("after Down, SelectedPath = %q, want ~/workspaces/mila-ui", state.SelectedPath())
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if state.CurrentPath() != "~/workspaces/mila-ui" {
		t.Fatalf("after Tab drill-down, CurrentPath = %q, want ~/workspaces/mila-ui", state.CurrentPath())
	}
	if !tt.HasText("docs") {
		t.Fatal("expected children of mila-ui after Tab drill-down")
	}

	// 3. Typing filter "u" + '/' drills into highlighted folder ~/workspaces/mila-ui/ui.
	tt.Type("u")
	tt.Frame()
	tt.Type("/")
	tt.Frame()
	if state.CurrentPath() != "~/workspaces/mila-ui/ui" {
		t.Fatalf("after filter + '/', CurrentPath = %q, want ~/workspaces/mila-ui/ui", state.CurrentPath())
	}

	// 4. Backspace with empty filter segment steps cleanly up to parent.
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if state.CurrentPath() != "~/workspaces/mila-ui" {
		t.Fatalf("after Backspace at empty filter, CurrentPath = %q, want ~/workspaces/mila-ui", state.CurrentPath())
	}

	// 5. Left/Right arrows are never hijacked — caret moves left and edits normally.
	tt.Type("do")
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if state.CurrentPath() != "~/workspaces/mila-ui" {
		t.Fatalf("Left/Right unexpectedly changed directory to %q", state.CurrentPath())
	}

	// 6. Enter confirms highlighted filtered match ("docs").
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(confirmed) != 2 || confirmed[1].Path != "~/workspaces/mila-ui/docs" {
		t.Fatalf("Enter on filtered match = %+v, want ~/workspaces/mila-ui/docs", confirmed)
	}
}

func TestHiddenDotfilesToggleAndLeadingDotReveal(t *testing.T) {
	fs := newFakeFS()
	state := pathpicker.NewState("~/workspaces/mila-ui")
	defer state.Close()

	tt := newEnTester(t, func() {
		pathpicker.Browser(state, pathpicker.Options{
			HomePath:        prop.Str("~"),
			OnLoadDirectory: fs.load(state),
		})
	}, 780, 540)

	// .git is hidden by default.
	if tt.HasText(".git") {
		t.Fatal("expected .git to be hidden by default")
	}

	// Typing leading '.' automatically reveals .git without mutating ShowHidden().
	focusOmnibar(t, tt)
	tt.Type(".g")
	tt.Frame()
	if !tt.HasText(".git") {
		t.Fatal("expected leading '.' query to auto-reveal .git")
	}
	if state.ShowHidden() {
		t.Fatal("leading '.' reveal must not flip persistent ShowHidden preference")
	}

	// Clearing filter hides .git immediately from the option list (and from the CTA after swap settles).
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleListItem, ".git"); ok {
		t.Fatal("expected .git option to hide immediately once leading dot query is cleared")
	}
	tt.Advance(200 * time.Millisecond)
	if tt.HasText(".git") {
		t.Fatal("expected .git to be completely gone once CTA text swap settles")
	}

	// Explicit toggle reveals .git persistently.
	toggle, ok := tt.AccessByRole(ui.RoleButton, "Show hidden items")
	if !ok {
		t.Fatal("expected Show hidden items button")
	}
	tt.ClickAt(ui.Point{X: toggle.Bounds.X + toggle.Bounds.W/2, Y: toggle.Bounds.Y + toggle.Bounds.H/2})
	tt.Frame()
	if !state.ShowHidden() || !tt.HasText(".git") {
		t.Fatal("expected explicit dotfiles toggle to reveal .git")
	}
}

func TestDirectoryContextFilesAndSingleFileExtensionFilter(t *testing.T) {
	fs := newFakeFS()
	stateDir := pathpicker.NewState("~/workspaces/mila-ui")
	defer stateDir.Close()

	ttDir := newEnTester(t, func() {
		pathpicker.Browser(stateDir, pathpicker.Options{
			Mode:                     pathpicker.ModeDirectory,
			ShowFilesInDirectoryMode: true,
			HomePath:                 prop.Str("~"),
			OnLoadDirectory:          fs.load(stateDir),
		})
	}, 780, 540)
	if !ttDir.HasText("go.mod") || !ttDir.HasText("Ref") {
		t.Fatal("expected muted context files when ShowFilesInDirectoryMode is true")
	}
	// Keyboard Down cycles only selectable folders, never context-only files.
	focusOmnibar(t, ttDir)
	ttDir.Key(0, ui.KeyDown)
	ttDir.Key(0, ui.KeyDown)
	ttDir.Key(0, ui.KeyDown)
	ttDir.Frame()
	if strings.HasSuffix(stateDir.SelectedPath(), "go.mod") || strings.HasSuffix(stateDir.SelectedPath(), "README.md") {
		t.Fatalf("context file should never become selected: %q", stateDir.SelectedPath())
	}

	// Single-file mode with AllowedExtensions filters out non-matching files.
	stateFile := pathpicker.NewState("~/workspaces/mila-ui")
	defer stateFile.Close()
	var picked pathpicker.ConfirmEvent
	ttFile := newEnTester(t, func() {
		pathpicker.Browser(stateFile, pathpicker.Options{
			Mode:              pathpicker.ModeFile,
			AllowedExtensions: []string{".mod"},
			HomePath:          prop.Str("~"),
			OnLoadDirectory:   fs.load(stateFile),
			OnConfirm:         func(ev pathpicker.ConfirmEvent) { picked = ev },
		})
	}, 780, 540)
	if !ttFile.HasText("go.mod") {
		t.Fatal("expected matching .mod file to be shown")
	}
	if ttFile.HasText("README.md") {
		t.Fatal("expected non-matching .md file to be filtered out")
	}
	focusOmnibar(t, ttFile)
	ttFile.Type("go.mod")
	ttFile.Frame()
	ttFile.Key(0, ui.KeyEnter)
	ttFile.Frame()
	if picked.Path != "~/workspaces/mila-ui/go.mod" || picked.IsDir {
		t.Fatalf("expected file confirmation for go.mod, got %+v", picked)
	}
}

func TestThreeCreatePoliciesAndInlineCreationValidation(t *testing.T) {
	t.Run("CreateForbidden", func(t *testing.T) {
		fs := newFakeFS()
		state := pathpicker.NewState("~/workspaces")
		defer state.Close()
		confirmed := false
		tt := newEnTester(t, func() {
			pathpicker.Browser(state, pathpicker.Options{
				CreatePolicy:    pathpicker.CreateForbidden,
				HomePath:        prop.Str("~"),
				OnLoadDirectory: fs.load(state),
				OnConfirm:       func(pathpicker.ConfirmEvent) { confirmed = true },
			})
		}, 780, 540)
		if _, ok := tt.AccessByRole(ui.RoleButton, "New Folder"); ok {
			t.Fatal("CreateForbidden must hide New Folder button")
		}
		focusOmnibar(t, tt)
		tt.Type("does-not-exist")
		tt.Frame()
		if !tt.HasText("Path does not exist") {
			t.Fatal("expected Path does not exist notice")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if confirmed {
			t.Fatal("CreateForbidden must block confirm for nonexistent path")
		}
	})

	t.Run("CreateExplicit", func(t *testing.T) {
		fs := newFakeFS()
		state := pathpicker.NewState("~/workspaces")
		defer state.Close()
		var created []pathpicker.CreateRequest
		confirmed := false
		tt := newEnTester(t, func() {
			pathpicker.Browser(state, pathpicker.Options{
				CreatePolicy:    pathpicker.CreateExplicit,
				HomePath:        prop.Str("~"),
				OnLoadDirectory: fs.load(state),
				OnCreateDirectory: func(req pathpicker.CreateRequest) {
					created = append(created, req)
					state.ApplyCreateResult(pathpicker.CreateResult{
						RequestID:   req.RequestID,
						ParentPath:  req.ParentPath,
						CreatedPath: req.FullPath,
						Entry:       &pathpicker.Entry{Name: req.Name, Path: req.FullPath, IsDir: true},
					})
				},
				OnConfirm: func(pathpicker.ConfirmEvent) { confirmed = true },
			})
		}, 780, 540)

		// Typing nonexistent path does NOT auto-create on Enter.
		focusOmnibar(t, tt)
		tt.Type("ghost-dir")
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if confirmed || len(created) > 0 {
			t.Fatal("CreateExplicit must not auto-create typed nonexistent path on Enter")
		}

		// Dismiss the prefilled draft, then reopen it from the toolbar.
		tt.Key(0, ui.KeyEscape)
		nfBtn, ok := tt.AccessByRole(ui.RoleButton, "New Folder")
		if !ok {
			t.Fatal("expected New Folder button under CreateExplicit")
		}
		tt.ClickAt(ui.Point{X: nfBtn.Bounds.X + nfBtn.Bounds.W/2, Y: nfBtn.Bounds.Y + nfBtn.Bounds.H/2})
		tt.Frame()
		tt.Type("mila-ui")
		tt.Frame()
		if !tt.HasText("already exists") {
			t.Fatal("expected duplicate name validation warning")
		}
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("fresh-service")
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(created) != 1 || created[0].FullPath != "~/workspaces/fresh-service" {
			t.Fatalf("expected explicit create request, got %+v", created)
		}
		if !tt.HasText("fresh-service") {
			t.Fatal("expected newly created folder to appear immediately in list")
		}
	})

	t.Run("CreateAuto", func(t *testing.T) {
		fs := newFakeFS()
		state := pathpicker.NewState("~/workspaces")
		defer state.Close()
		var got pathpicker.ConfirmEvent
		tt := newEnTester(t, func() {
			pathpicker.Browser(state, pathpicker.Options{
				CreatePolicy:    pathpicker.CreateAuto,
				HomePath:        prop.Str("~"),
				OnLoadDirectory: fs.load(state),
				OnConfirm:       func(ev pathpicker.ConfirmEvent) { got = ev },
			})
		}, 780, 540)
		focusOmnibar(t, tt)
		tt.Type("auto-new")
		tt.Frame()
		if !tt.HasText("Create & Select") {
			t.Fatal("expected primary CTA to switch to Create & Select under CreateAuto")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if got.Path != "~/workspaces/auto-new" || !got.WillCreate || !got.IsDir {
			t.Fatalf("expected WillCreate confirm event, got %+v", got)
		}
	})
}

func TestPermissionDeniedEmptyAndWindowsPaths(t *testing.T) {
	fs := newFakeFS()
	state := pathpicker.NewState("~/restricted")
	defer state.Close()

	tt := newEnTester(t, func() {
		pathpicker.Browser(state, pathpicker.Options{
			HomePath:        prop.Str("~"),
			OnLoadDirectory: fs.load(state),
		})
	}, 780, 540)
	if !tt.HasText("Permission denied") {
		t.Fatal("expected Permission denied card")
	}

	// Clicking Go to parent recovers cleanly to "~".
	goParent, ok := tt.AccessByRole(ui.RoleButton, "Go to parent")
	if !ok {
		t.Fatal("expected Go to parent recovery action")
	}
	retry, _ := tt.AccessByRole(ui.RoleButton, "Retry")
	testkit.AssertButtonOrder(t, ui.LeftToRight, goParent.Bounds, retry.Bounds)
	img := tt.Image()
	hasBorder := func(r ui.Rect) bool {
		x, y := int(r.Center().X), int(r.Y)
		bg := img.RGBAAt(x, y-2)
		return img.RGBAAt(x, y) != bg || img.RGBAAt(x, y+1) != bg
	}
	if !hasBorder(retry.Bounds) || hasBorder(goParent.Bounds) {
		t.Fatal("only Retry should have a visible border at rest")
	}
	tt.ClickAt(ui.Point{X: goParent.Bounds.X + goParent.Bounds.W/2, Y: goParent.Bounds.Y + goParent.Bounds.H/2})
	tt.Frame()
	if state.CurrentPath() != "~" {
		t.Fatalf("after Go to parent, CurrentPath = %q, want ~", state.CurrentPath())
	}

	// Windows drive path support.
	winState := pathpicker.NewState(`C:\Projects`)
	defer winState.Close()
	ttWin := newEnTester(t, func() {
		pathpicker.Browser(winState, pathpicker.Options{
			PathStyle: pathpicker.PathStyleWindows,
			OnLoadDirectory: func(req pathpicker.LoadRequest) {
				if req.Path == `C:\Projects` {
					winState.ApplyDirectoryResult(pathpicker.DirectoryResult{
						RequestID: req.RequestID,
						Path:      req.Path,
						Status:    pathpicker.LoadReady,
						Entries:   []pathpicker.Entry{{Name: "Studio", IsDir: true}},
					})
				} else if req.Path == `C:\Projects\Studio` {
					winState.ApplyDirectoryResult(pathpicker.DirectoryResult{
						RequestID: req.RequestID,
						Path:      req.Path,
						Status:    pathpicker.LoadReady,
						Entries:   []pathpicker.Entry{},
					})
				}
			},
		})
	}, 780, 540)
	ttWin.Frame()
	if !ttWin.HasText(`C:\`) || !ttWin.HasText("Studio") {
		t.Fatal("expected Windows drive breadcrumb and Studio folder")
	}
	focusOmnibar(t, ttWin)
	ttWin.Key(0, ui.KeyDown)
	ttWin.Key(0, ui.KeyTab)
	ttWin.Frame()
	if winState.CurrentPath() != `C:\Projects\Studio` {
		t.Fatalf("Windows Tab drill-down gave %q, want C:\\Projects\\Studio", winState.CurrentPath())
	}
	if !ttWin.HasText("This directory is empty") {
		t.Fatal("expected empty directory message in C:\\Projects\\Studio")
	}
}

func TestPathPickerDialogAndPathInputCompletionAndBrowse(t *testing.T) {
	fs := newFakeFS()
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	value := ui.NewSignal("~/workspaces/")
	var changed []string
	var confirmed []pathpicker.ConfirmEvent

	tt := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			pathpicker.PathInput(value, state, pathpicker.InputOptions{
				Label: prop.Str("Workspace directory"),
				Options: pathpicker.Options{
					HomePath:        prop.Str("~"),
					Favorites:       placesOf(pathpicker.Place{Label: "mila-ui", Path: "~/workspaces/mila-ui"}),
					OnLoadDirectory: fs.load(state),
					OnConfirm:       func(ev pathpicker.ConfirmEvent) { confirmed = append(confirmed, ev) },
				},
				OnChange: func(v string) { changed = append(changed, v) },
			})
		})
	}, 840, 620)
	tt.Frame()

	// Focusing PathInput opens the completion popover with matching entries.
	field, ok := tt.AccessByRole(ui.RoleComboBox, "Workspace directory")
	if !ok {
		t.Fatal("expected PathInput combobox")
	}
	tt.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
	tt.Frame()
	if !tt.HasText("backend-api") {
		t.Fatal("expected completion popover to open on focus and show backend-api")
	}

	// Typing fuzzy filter "back" + Enter selects backend-api and closes popover.
	tt.Type("back")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if value.Peek() != "~/workspaces/backend-api" {
		t.Fatalf("after Enter in PathInput completion, value = %q, want ~/workspaces/backend-api", value)
	}
	if len(confirmed) != 1 || confirmed[0].Path != "~/workspaces/backend-api" {
		t.Fatalf("expected confirm event for backend-api, got %+v", confirmed)
	}

	// Clicking trailing Browse button launches PathPickerDialog.
	browseBtn, ok := tt.AccessByRole(ui.RoleButton, "Browse")
	if !ok {
		t.Fatal("expected trailing Browse button on PathInput")
	}
	tt.ClickAt(ui.Point{X: browseBtn.Bounds.X + browseBtn.Bounds.W/2, Y: browseBtn.Bounds.Y + browseBtn.Bounds.H/2})
	tt.Frame()
	if !tt.HasText("Select Directory") {
		t.Fatal("expected PathPickerDialog to open from Browse trigger")
	}
	// Escape closes the dialog cleanly.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("Select Directory") {
		t.Fatal("expected Escape to close PathPickerDialog")
	}
}

func TestAllThreeAppearancesAndReduceMotion(t *testing.T) {
	modes := []theme.AppearanceMode{
		theme.AppearanceLight,
		theme.AppearanceDark,
		theme.AppearanceBlack,
	}
	for _, mode := range modes {
		fs := newFakeFS()
		state := pathpicker.NewState("~/workspaces")
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		open := ui.NewSignal(true)
		tt := newEnTester(t, func() {
			theme.AdoptOptions(ui.NewSignal(app.Options))
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				pathpicker.PathPickerDialog(open, state, pathpicker.DialogOptions{
					Options: pathpicker.Options{
						ContextSubtitle: prop.Str("Remote · ~/workspaces"),
						HomePath:        prop.Str("~"),
						Favorites:       placesOf(pathpicker.Place{Label: "mila-ui", Path: "~/workspaces/mila-ui"}),
						Recent:          placesOf(pathpicker.Place{Label: "backend-api", Path: "~/workspaces/backend-api"}),
						OnLoadDirectory: fs.load(state),
					},
				})
			})
		}, 900, 640)
		tt.Frame()
		if !tt.HasText("Remote · ~/workspaces") || !tt.HasText("mila-ui") {
			t.Fatalf("appearance %v failed to render dialog content", mode)
		}
		state.Close()
	}
}

func TestMouseBreadcrumbPlacesAndFavoriteInteractions(t *testing.T) {
	fs := newFakeFS()
	state := pathpicker.NewState("~/workspaces/mila-ui")
	defer state.Close()
	var favToggles []string

	tt := newEnTester(t, func() {
		pathpicker.Browser(state, pathpicker.Options{
			HomePath:        prop.Str("~"),
			Shortcuts:       placesOf(pathpicker.Place{Label: "Home", Path: "~"}),
			Favorites:       placesOf(pathpicker.Place{Label: "mila-ui", Path: "~/workspaces/mila-ui"}),
			Recent:          placesOf(pathpicker.Place{Label: "backend-api", Path: "~/workspaces/backend-api"}),
			OnLoadDirectory: fs.load(state),
			OnToggleFavorite: func(path string, fav bool) {
				flag := "off"
				if fav {
					flag = "on"
				}
				favToggles = append(favToggles, path+":"+flag)
			},
		})
	}, 780, 540)

	// Single click selects "docs" without drilling in.
	docsOpt, ok := tt.AccessByRole(ui.RoleListItem, "docs")
	if !ok {
		t.Fatal("expected docs folder option")
	}
	tt.ClickAt(ui.Point{X: docsOpt.Bounds.X + docsOpt.Bounds.W/2, Y: docsOpt.Bounds.Y + docsOpt.Bounds.H/2})
	tt.Frame()
	if state.CurrentPath() != "~/workspaces/mila-ui" {
		t.Fatalf("single click should select rather than drill; CurrentPath = %q", state.CurrentPath())
	}
	if state.SelectedPath() != "~/workspaces/mila-ui/docs" {
		t.Fatalf("single click SelectedPath = %q, want ~/workspaces/mila-ui/docs", state.SelectedPath())
	}

	// Clicking trailing favorite star on highlighted row toggles favorite without changing directory.
	favBtn, ok := tt.AccessByRole(ui.RoleButton, "Add to favorites docs")
	if !ok {
		t.Fatal("expected favorite star button on active row")
	}
	tt.ClickAt(ui.Point{X: favBtn.Bounds.X + favBtn.Bounds.W/2, Y: favBtn.Bounds.Y + favBtn.Bounds.H/2})
	tt.Frame()
	if len(favToggles) != 1 || favToggles[0] != "~/workspaces/mila-ui/docs:on" {
		t.Fatalf("favorite toggles = %v, want [~/workspaces/mila-ui/docs:on]", favToggles)
	}

	// Clicking breadcrumb ancestor "workspaces" jumps cleanly to ~/workspaces.
	crumb, ok := tt.AccessByRole(ui.RoleButton, "workspaces")
	if !ok {
		t.Fatal("expected workspaces breadcrumb button")
	}
	tt.ClickAt(ui.Point{X: crumb.Bounds.X + crumb.Bounds.W/2, Y: crumb.Bounds.Y + crumb.Bounds.H/2})
	tt.Frame()
	if state.CurrentPath() != "~/workspaces" {
		t.Fatalf("breadcrumb click CurrentPath = %q, want ~/workspaces", state.CurrentPath())
	}

	// Clicking Places rail entry "backend-api" jumps to ~/workspaces/backend-api.
	placeBtn, ok := tt.AccessByRole(ui.RoleButton, "backend-api")
	if !ok {
		t.Fatal("expected backend-api in Places rail")
	}
	tt.ClickAt(ui.Point{X: placeBtn.Bounds.X + placeBtn.Bounds.W/2, Y: placeBtn.Bounds.Y + placeBtn.Bounds.H/2})
	tt.Frame()
	if state.CurrentPath() != "~/workspaces/backend-api" {
		t.Fatalf("places click CurrentPath = %q, want ~/workspaces/backend-api", state.CurrentPath())
	}
}

func TestHiddenRouteAndDisabledAncestorSuspendDialog(t *testing.T) {
	fs := newFakeFS()
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	open := ui.NewSignal(true)
	hidden := ui.NewSignal(false)
	disabled := ui.NewSignal(false)

	tt := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Hidden(hidden).Disabled(disabled).Children(func() {
			pathpicker.PathPickerDialog(open, state, pathpicker.DialogOptions{
				Options: pathpicker.Options{
					HomePath:        prop.Str("~"),
					OnLoadDirectory: fs.load(state),
				},
			})
		})
	}, 840, 620)
	if !tt.HasText("Select Directory") {
		t.Fatal("expected dialog visible initially")
	}

	disabled.Set(true)
	tt.Frame()
	tt.Frame()
	if open.Peek() || tt.HasText("Select Directory") {
		t.Fatal("disabled ancestor must close dialog")
	}

	disabled.Set(false)
	open.Set(true)
	tt.Frame()
	if !tt.HasText("Select Directory") {
		t.Fatal("expected dialog to reopen cleanly after ancestor re-enabled")
	}
	hidden.Set(true)
	tt.Frame()
	tt.Frame()
	if tt.HasText("Select Directory") {
		t.Fatal("hidden route must suspend dialog rendering")
	}
}

func TestRelativePathInputDoesNotDriftAcrossRebuilds(t *testing.T) {
	dirs := map[string][]pathpicker.Entry{
		"/work": {
			{Name: "sub", IsDir: true},
		},
		"/work/sub": {
			{Name: "alpha", IsDir: true},
			{Name: "beta", IsDir: true},
		},
	}
	var reqs []string
	state := pathpicker.NewState("/work")
	defer state.Close()

	load := func(req pathpicker.LoadRequest) {
		reqs = append(reqs, req.Path)
		entries, ok := dirs[req.Path]
		st := pathpicker.LoadReady
		if !ok {
			st = pathpicker.LoadNotFound
		}
		state.ApplyDirectoryResult(pathpicker.DirectoryResult{
			RequestID: req.RequestID,
			Path:      req.Path,
			Status:    st,
			Entries:   entries,
		})
	}

	tt := newEnTester(t, func() {
		pathpicker.Browser(state, pathpicker.Options{
			OnLoadDirectory: load,
		})
	}, 780, 540)

	focusOmnibar(t, tt)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("sub/a")
	for range 5 {
		tt.Frame()
	}
	if state.CurrentPath() != "/work/sub" {
		t.Fatalf("relative path 'sub/a' drifted to %q, want /work/sub", state.CurrentPath())
	}
	if state.SelectedPath() != "/work/sub/alpha" {
		t.Fatalf("expected alpha matched under /work/sub, got %q", state.SelectedPath())
	}

	// Trailing separator relative path "sub/" resolves cleanly relative to /work without drifting.
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("sub/")
	for range 5 {
		tt.Frame()
	}
	if state.CurrentPath() != "/work/sub" {
		t.Fatalf("relative path 'sub/' drifted to %q, want /work/sub", state.CurrentPath())
	}
	for _, r := range reqs {
		if strings.Contains(r, "/sub/sub") {
			t.Fatalf("detected drifted directory request: %v", reqs)
		}
	}
}

func TestPathInputEmptyMountAndDialogCancelIsolation(t *testing.T) {
	fs := newFakeFS()
	var state pathpicker.State
	defer state.Close()

	value := ui.NewSignal("")
	var changes []string
	var confirms []pathpicker.ConfirmEvent
	cancels := 0

	tt := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			pathpicker.PathInput(value, &state, pathpicker.InputOptions{
				Label: prop.Str("Workspace directory"),
				Options: pathpicker.Options{
					HomePath:        prop.Str("~"),
					Shortcuts:       placesOf(pathpicker.Place{Label: "workspaces", Path: "~/workspaces"}),
					OnLoadDirectory: fs.load(&state),
					OnConfirm:       func(ev pathpicker.ConfirmEvent) { confirms = append(confirms, ev) },
					OnCancel:        func() { cancels++ },
				},
				OnChange: func(v string) { changes = append(changes, v) },
			})
		})
	}, 840, 620)
	tt.Frame()
	tt.Frame()

	// Empty *value mount must NEVER pollute *value or fire OnChange.
	if value.Peek() != "" {
		t.Fatalf("empty PathInput mount polluted value = %q", value)
	}
	if len(changes) != 0 {
		t.Fatalf("empty PathInput mount fired OnChange: %v", changes)
	}

	// Open modal dialog via Browse, navigate around with Down + Tab, then cancel with Escape.
	browseBtn, ok := tt.AccessByRole(ui.RoleButton, "Browse")
	if !ok {
		t.Fatal("expected Browse button")
	}
	tt.ClickAt(ui.Point{X: browseBtn.Bounds.X + browseBtn.Bounds.W/2, Y: browseBtn.Bounds.Y + browseBtn.Bounds.H/2})
	tt.Frame()
	if !tt.HasText("Select Directory") {
		t.Fatal("expected PathPickerDialog to open")
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()

	if tt.HasText("Select Directory") {
		t.Fatal("expected Escape to close dialog")
	}
	if value.Peek() != "" {
		t.Fatalf("cancelling browse dialog mutated outer value to %q", value)
	}
	if len(changes) != 0 || len(confirms) != 0 || cancels != 1 {
		t.Fatalf("unexpected callbacks on cancel: changes=%v confirms=%v cancels=%d", changes, confirms, cancels)
	}

	// Open Browse again, drill into workspaces, and explicitly confirm -> writes back to *value.
	browseBtn, ok = tt.AccessByRole(ui.RoleButton, "Browse")
	if !ok {
		t.Fatal("expected Browse button")
	}
	tt.ClickAt(ui.Point{X: browseBtn.Bounds.X + browseBtn.Bounds.W/2, Y: browseBtn.Bounds.Y + browseBtn.Bounds.H/2})
	tt.Frame()
	wsPlace, ok := tt.AccessByRole(ui.RoleButton, "workspaces")
	if !ok {
		t.Fatal("expected workspaces shortcut in dialog")
	}
	tt.ClickAt(ui.Point{X: wsPlace.Bounds.X + wsPlace.Bounds.W/2, Y: wsPlace.Bounds.Y + wsPlace.Bounds.H/2})
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()

	if value.Peek() != "~/workspaces" {
		t.Fatalf("confirmed dialog value = %q, want ~/workspaces", value)
	}
	if len(changes) != 1 || changes[0] != "~/workspaces" || len(confirms) != 1 || confirms[0].Path != "~/workspaces" {
		t.Fatalf("unexpected callbacks on confirm: changes=%v confirms=%+v", changes, confirms)
	}
}

func TestCloseAndTerminalLoadTokenConsumption(t *testing.T) {
	// 1. After Close(), in-flight non-zero RequestID replies are discarded.
	fs := newFakeFS()
	fs.deferL = true
	s1 := pathpicker.NewState("~/workspaces")
	tt1 := newEnTester(t, func() {
		pathpicker.Browser(s1, pathpicker.Options{
			HomePath:        prop.Str("~"),
			OnLoadDirectory: fs.load(s1),
		})
	}, 780, 540)
	_ = tt1
	if len(fs.reqs) != 1 {
		t.Fatalf("expected 1 load request, got %d", len(fs.reqs))
	}
	req1 := fs.reqs[0]
	s1.Close()
	if fs.deliver(s1, req1) {
		t.Fatal("in-flight load response must be rejected after Close()")
	}

	// 2. Duplicate terminal delivery with the same RequestID and path-mismatched
	// replies are rejected; RequestID == 0 explicit pre-load still succeeds.
	fs2 := newFakeFS()
	fs2.deferL = true
	s2 := pathpicker.NewState("~/workspaces")
	defer s2.Close()
	tt2 := newEnTester(t, func() {
		pathpicker.Browser(s2, pathpicker.Options{
			HomePath:        prop.Str("~"),
			OnLoadDirectory: fs2.load(s2),
		})
	}, 780, 540)
	req := fs2.reqs[0]

	// Mismatched directory with matching RequestID must be rejected.
	if s2.ApplyDirectoryResult(pathpicker.DirectoryResult{
		RequestID: req.RequestID,
		Path:      "~/workspaces/mila-ui",
		Status:    pathpicker.LoadReady,
		Entries:   []pathpicker.Entry{{Name: "wrong", IsDir: true}},
	}) {
		t.Fatal("response with mismatched directory must be rejected")
	}

	// Valid terminal delivery consumes the token.
	if !fs2.deliver(s2, req) {
		t.Fatal("expected valid response to be accepted")
	}
	tt2.Frame()
	if !tt2.HasText("mila-ui") {
		t.Fatal("expected mila-ui after first terminal response")
	}

	// Second terminal delivery with the same RequestID must be rejected.
	if s2.ApplyDirectoryResult(pathpicker.DirectoryResult{
		RequestID:    req.RequestID,
		Path:         req.Path,
		Status:       pathpicker.LoadError,
		ErrorMessage: "late duplicate",
	}) {
		t.Fatal("duplicate terminal response for consumed RequestID must be rejected")
	}
	tt2.Frame()
	if !tt2.HasText("mila-ui") {
		t.Fatal("duplicate terminal response corrupted ready entries")
	}

	// Explicit pre-load with RequestID == 0 remains supported.
	preload := pathpicker.NewState("~/workspaces")
	defer preload.Close()
	if !preload.ApplyDirectoryResult(pathpicker.DirectoryResult{
		Path:    "~/workspaces",
		Status:  pathpicker.LoadReady,
		Entries: []pathpicker.Entry{{Name: "preloaded-dir", IsDir: true}},
	}) {
		t.Fatal("RequestID == 0 explicit preload should remain accepted")
	}
}

func TestCreateTokenInvalidatedOnCloseDirChangeAndReopen(t *testing.T) {
	fs := newFakeFS()
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	var createReqs []pathpicker.CreateRequest
	open := ui.NewSignal(true)

	tt := newEnTester(t, func() {
		pathpicker.PathPickerDialog(open, state, pathpicker.DialogOptions{
			Options: pathpicker.Options{
				HomePath:        prop.Str("~"),
				CreatePolicy:    pathpicker.CreateExplicit,
				OnLoadDirectory: fs.load(state),
				OnCreateDirectory: func(req pathpicker.CreateRequest) {
					createReqs = append(createReqs, req)
				},
			},
		})
	}, 840, 620)

	// Start create #1 and submit.
	state.BeginCreateFolder("first-folder")
	tt.Frame()
	createBtn, ok := tt.AccessByRole(ui.RoleButton, "Create")
	if !ok {
		t.Fatal("expected Create button")
	}
	tt.ClickAt(ui.Point{X: createBtn.Bounds.X + createBtn.Bounds.W/2, Y: createBtn.Bounds.Y + createBtn.Bounds.H/2})
	tt.Frame()
	if len(createReqs) != 1 {
		t.Fatalf("expected 1 create request, got %d", len(createReqs))
	}
	req1 := createReqs[0]

	// Case A: Reopening a fresh draft invalidates req1 so its late error is ignored.
	state.BeginCreateFolder("second-folder")
	tt.Frame()
	if state.ApplyCreateResult(pathpicker.CreateResult{
		RequestID:    req1.RequestID,
		ParentPath:   req1.ParentPath,
		ErrorMessage: "stale error from first draft",
	}) {
		t.Fatal("stale create response must be rejected after BeginCreateFolder reopen")
	}
	tt.Frame()
	if tt.HasText("stale error from first draft") {
		t.Fatal("stale create error leaked into reopened draft")
	}

	// Submit create #2, then change directory by editing the omnibar across directories.
	createBtn, ok = tt.AccessByRole(ui.RoleButton, "Create")
	if !ok {
		t.Fatal("expected Create button for second draft")
	}
	tt.ClickAt(ui.Point{X: createBtn.Bounds.X + createBtn.Bounds.W/2, Y: createBtn.Bounds.Y + createBtn.Bounds.H/2})
	tt.Frame()
	if len(createReqs) != 2 {
		t.Fatalf("expected 2 create requests, got %d", len(createReqs))
	}
	req2 := createReqs[1]

	focusOmnibar(t, tt)
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("~/workspaces/mila-ui/")
	tt.Frame()
	if state.ApplyCreateResult(pathpicker.CreateResult{
		RequestID:   req2.RequestID,
		ParentPath:  req2.ParentPath,
		CreatedPath: req2.FullPath,
	}) {
		t.Fatal("stale create response from previous directory must be rejected")
	}

	// Case C: Submit create #3, then close dialog -> late error must be rejected.
	state.BeginCreateFolder("third-folder")
	tt.Frame()
	createBtn, ok = tt.AccessByRole(ui.RoleButton, "Create")
	if !ok {
		t.Fatal("expected Create button for third draft")
	}
	tt.ClickAt(ui.Point{X: createBtn.Bounds.X + createBtn.Bounds.W/2, Y: createBtn.Bounds.Y + createBtn.Bounds.H/2})
	tt.Frame()
	if len(createReqs) != 3 {
		t.Fatalf("expected 3 create requests, got %d", len(createReqs))
	}
	req3 := createReqs[2]

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() {
		t.Fatal("expected Escape to close dialog")
	}
	if state.ApplyCreateResult(pathpicker.CreateResult{
		RequestID:    req3.RequestID,
		ParentPath:   req3.ParentPath,
		ErrorMessage: "stale after close",
	}) {
		t.Fatal("stale create response after closing dialog must be rejected")
	}
}

func TestRemoteIncludeHiddenReloadOnToggleAndLeadingDot(t *testing.T) {
	allEntries := []pathpicker.Entry{
		{Name: "ui", IsDir: true},
		{Name: ".git", IsDir: true, Hidden: true},
		{Name: ".env", IsDir: false, Hidden: true},
	}
	makeRemoteLoader := func(state *pathpicker.State, reqs *[]pathpicker.LoadRequest) func(pathpicker.LoadRequest) {
		return func(req pathpicker.LoadRequest) {
			*reqs = append(*reqs, req)
			var out []pathpicker.Entry
			for _, e := range allEntries {
				if !req.IncludeHidden && (e.Hidden || strings.HasPrefix(e.Name, ".")) {
					continue
				}
				out = append(out, e)
			}
			state.ApplyDirectoryResult(pathpicker.DirectoryResult{
				RequestID: req.RequestID,
				Path:      req.Path,
				Status:    pathpicker.LoadReady,
				Entries:   out,
			})
		}
	}

	// Subtest 1: Typing leading '.' re-requests with IncludeHidden: true.
	sDot := pathpicker.NewState("~/repo")
	defer sDot.Close()
	var dotReqs []pathpicker.LoadRequest
	ttDot := newEnTester(t, func() {
		pathpicker.Browser(sDot, pathpicker.Options{
			HomePath:        prop.Str("~"),
			OnLoadDirectory: makeRemoteLoader(sDot, &dotReqs),
		})
	}, 780, 540)
	if len(dotReqs) != 1 || dotReqs[0].IncludeHidden {
		t.Fatalf("initial remote load should request IncludeHidden=false, got %+v", dotReqs)
	}
	if ttDot.HasText(".git") {
		t.Fatal("expected .git absent before hidden reload")
	}
	focusOmnibar(t, ttDot)
	ttDot.Type(".g")
	ttDot.Frame()
	if len(dotReqs) != 2 || !dotReqs[1].IncludeHidden {
		t.Fatalf("typing '.' should re-request with IncludeHidden=true, got %+v", dotReqs)
	}
	if !ttDot.HasText(".git") {
		t.Fatal("expected .git visible after remote hidden reload")
	}

	// Subtest 2: Clicking Show hidden toggle re-requests once, then toggles locally without redundant loads.
	sToggle := pathpicker.NewState("~/repo")
	defer sToggle.Close()
	var toggleReqs []pathpicker.LoadRequest
	ttToggle := newEnTester(t, func() {
		pathpicker.Browser(sToggle, pathpicker.Options{
			HomePath:        prop.Str("~"),
			OnLoadDirectory: makeRemoteLoader(sToggle, &toggleReqs),
		})
	}, 780, 540)
	btn, ok := ttToggle.AccessByRole(ui.RoleButton, "Show hidden items")
	if !ok {
		t.Fatal("expected Show hidden items button")
	}
	ttToggle.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
	ttToggle.Frame()
	if len(toggleReqs) != 2 || !toggleReqs[1].IncludeHidden {
		t.Fatalf("toggle hidden should re-request with IncludeHidden=true, got %+v", toggleReqs)
	}
	if !ttToggle.HasText(".git") {
		t.Fatal("expected .git after toggling hidden on")
	}

	// Toggling off and back on in the same directory reuses the full snapshot without extra network calls.
	hideBtn, ok := ttToggle.AccessByRole(ui.RoleButton, "Hide dotfiles")
	if !ok {
		t.Fatal("expected Hide dotfiles button")
	}
	ttToggle.ClickAt(ui.Point{X: hideBtn.Bounds.X + hideBtn.Bounds.W/2, Y: hideBtn.Bounds.Y + hideBtn.Bounds.H/2})
	ttToggle.Frame()
	showBtn, ok := ttToggle.AccessByRole(ui.RoleButton, "Show hidden items")
	if !ok {
		t.Fatal("expected Show hidden items button again")
	}
	ttToggle.ClickAt(ui.Point{X: showBtn.Bounds.X + showBtn.Bounds.W/2, Y: showBtn.Bounds.Y + showBtn.Bounds.H/2})
	ttToggle.Frame()
	if len(toggleReqs) != 2 {
		t.Fatalf("expected no redundant remote reload once full snapshot is loaded, got %d requests", len(toggleReqs))
	}
}

func TestCreateAutoNeverMarksExistingFileOrDisabledDirAsWillCreate(t *testing.T) {
	entries := []pathpicker.Entry{
		{Name: "app", IsDir: true},
		{Name: "locked-dir", IsDir: true, Disabled: true},
		{Name: "README.md", IsDir: false, Size: 512},
	}

	for _, showFiles := range []bool{false, true} {
		state := pathpicker.NewState("~/workspaces")
		var confirmed []pathpicker.ConfirmEvent
		tt := newEnTester(t, func() {
			pathpicker.Browser(state, pathpicker.Options{
				Mode:                     pathpicker.ModeDirectory,
				ShowFilesInDirectoryMode: showFiles,
				CreatePolicy:             pathpicker.CreateAuto,
				HomePath:                 prop.Str("~"),
				OnLoadDirectory: func(req pathpicker.LoadRequest) {
					state.ApplyDirectoryResult(pathpicker.DirectoryResult{
						RequestID: req.RequestID,
						Path:      req.Path,
						Status:    pathpicker.LoadReady,
						Entries:   entries,
					})
				},
				OnConfirm: func(ev pathpicker.ConfirmEvent) { confirmed = append(confirmed, ev) },
			})
		}, 780, 540)

		// Existing file README.md must NEVER trigger WillCreate or confirm.
		focusOmnibar(t, tt)
		tt.Type("README.md")
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		if tt.HasText("Create & Select") {
			t.Fatalf("showFiles=%v: existing file README.md wrongly offered Create & Select", showFiles)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(confirmed) != 0 {
			t.Fatalf("showFiles=%v: existing file README.md confirmed unexpectedly: %+v", showFiles, confirmed)
		}

		// Existing disabled directory locked-dir must NEVER trigger WillCreate or confirm.
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("~/workspaces/locked-dir")
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		if tt.HasText("Create & Select") {
			t.Fatalf("showFiles=%v: disabled directory locked-dir wrongly offered Create & Select", showFiles)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(confirmed) != 0 {
			t.Fatalf("showFiles=%v: disabled directory locked-dir confirmed unexpectedly: %+v", showFiles, confirmed)
		}

		// Genuine nonexistent directory still triggers CreateAuto properly.
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("~/workspaces/brand-new")
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		if !tt.HasText("Create & Select") {
			t.Fatalf("showFiles=%v: nonexistent brand-new should offer Create & Select", showFiles)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(confirmed) != 1 || confirmed[0].Path != "~/workspaces/brand-new" || !confirmed[0].WillCreate {
			t.Fatalf("showFiles=%v: expected WillCreate confirm for brand-new, got %+v", showFiles, confirmed)
		}
		state.Close()
	}
}

func TestPOSIXTrailingSpaceSiblingsStayDistinct(t *testing.T) {
	state := pathpicker.NewState("/work")
	defer state.Close()
	var picked pathpicker.ConfirmEvent

	tt := newEnTester(t, func() {
		pathpicker.Browser(state, pathpicker.Options{
			PathStyle: pathpicker.PathStylePOSIX,
			OnLoadDirectory: func(req pathpicker.LoadRequest) {
				state.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      req.Path,
					Status:    pathpicker.LoadReady,
					Entries: []pathpicker.Entry{
						{Name: "log", IsDir: true},
						{Name: "log ", IsDir: true},
					},
				})
			},
			OnConfirm: func(ev pathpicker.ConfirmEvent) { picked = ev },
		})
	}, 780, 540)

	if _, ok := tt.AccessByRole(ui.RoleListItem, "log"); !ok {
		t.Fatal("expected 'log' option")
	}
	if _, ok := tt.AccessByRole(ui.RoleListItem, "log "); !ok {
		t.Fatal("expected distinct 'log ' option")
	}

	focusOmnibar(t, tt)
	tt.Type("log ")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if picked.Path != "/work/log " || picked.Name != "log " {
		t.Fatalf("expected distinct POSIX trailing-space confirm, got %+v", picked)
	}
}

func TestLargeDirectoryVirtualizationAndPerformance(t *testing.T) {
	const count = 10000
	entries := make([]pathpicker.Entry, count)
	for i := range count {
		entries[i] = pathpicker.Entry{
			Name:  fmt.Sprintf("dir-%04d", i),
			IsDir: true,
		}
	}

	// 1. Browser virtualizes 10k entries and supports keyboard wrap to the far end.
	state := pathpicker.NewState("~/big")
	defer state.Close()
	tt := newEnTester(t, func() {
		pathpicker.Browser(state, pathpicker.Options{
			HomePath: prop.Str("~"),
			OnLoadDirectory: func(req pathpicker.LoadRequest) {
				state.ApplyDirectoryResult(pathpicker.DirectoryResult{
					RequestID: req.RequestID,
					Path:      req.Path,
					Status:    pathpicker.LoadReady,
					Entries:   entries,
				})
			},
		})
	}, 780, 540)

	if !tt.HasText("dir-0000") {
		t.Fatal("expected first virtualized row dir-0000 visible")
	}
	if tt.HasText("dir-9999") {
		t.Fatal("offscreen row dir-9999 should not be materialized on initial render")
	}

	// KeyUp from no selection wraps straight to last row dir-9999 and scrolls it into view.
	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if state.SelectedPath() != "~/big/dir-9999" {
		t.Fatalf("after KeyUp wrap, SelectedPath = %q, want ~/big/dir-9999", state.SelectedPath())
	}
	if !tt.HasText("dir-9999") {
		t.Fatal("expected virtualized scroll to materialize dir-9999")
	}

	// Filtering narrows cleanly on 10k entries.
	tt.Type("dir-999")
	tt.Frame()
	if !tt.HasText("dir-9990") {
		t.Fatal("expected fuzzy query to match dir-9990")
	}

	// 2. PathInput completion popover also virtualizes 10k entries.
	inState := pathpicker.NewState("~/big")
	defer inState.Close()
	val := ui.NewSignal("~/big/")
	ttIn := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24)).Children(func() {
			pathpicker.PathInput(val, inState, pathpicker.InputOptions{
				Label: prop.Str("Big directory"),
				Options: pathpicker.Options{
					HomePath: prop.Str("~"),
					OnLoadDirectory: func(req pathpicker.LoadRequest) {
						inState.ApplyDirectoryResult(pathpicker.DirectoryResult{
							RequestID: req.RequestID,
							Path:      req.Path,
							Status:    pathpicker.LoadReady,
							Entries:   entries,
						})
					},
				},
			})
		})
	}, 840, 620)
	cb, ok := ttIn.AccessByRole(ui.RoleComboBox, "Big directory")
	if !ok {
		t.Fatal("expected Big directory combobox")
	}
	ttIn.ClickAt(ui.Point{X: cb.Bounds.X + cb.Bounds.W/2, Y: cb.Bounds.Y + cb.Bounds.H/2})
	ttIn.Frame()
	if !ttIn.HasText("dir-0000") {
		t.Fatal("expected popover to display dir-0000")
	}
	if ttIn.HasText("dir-9999") {
		t.Fatal("popover materialized offscreen row dir-9999 instead of virtualizing")
	}
}

func TestIdleZeroFrameChurnDistinguishingCaretBlink(t *testing.T) {
	// 1. Unfocused Browser and PathInput must request ZERO frames over a long idle window.
	fs := newFakeFS()
	bState := pathpicker.NewState("~/workspaces")
	defer bState.Close()
	inState := pathpicker.NewState("~/workspaces")
	defer inState.Close()
	val := ui.NewSignal("~/workspaces")

	ttIdle := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Gap(12), s.Padding(12)).Children(func() {
			pathpicker.Browser(bState, pathpicker.Options{
				HomePath:        prop.Str("~"),
				OnLoadDirectory: fs.load(bState),
				Height:          360,
			})

			pathpicker.PathInput(val, inState, pathpicker.InputOptions{
				Label: prop.Str("Idle path"),
				Options: pathpicker.Options{
					HomePath:        prop.Str("~"),
					OnLoadDirectory: fs.load(inState),
				},
			})
		})
	}, 820, 640)
	ttIdle.Advance(500 * time.Millisecond)
	before := ttIdle.Stats().Frames
	ttIdle.Advance(3 * time.Second)
	if ttIdle.Stats().Frames != before || ttIdle.Timers() != 0 {
		t.Fatalf("unfocused idle Browser/PathInput requested spontaneous frames: before=%d after=%d pending=%v", before, ttIdle.Stats().Frames, ttIdle.Timers() != 0)
	}

	// 2. Open PathPickerDialog:
	//    (a) While omnibar holds text focus, only bounded SDK caret-blink frames occur (no 60fps spin).
	//    (b) Once focus moves to a non-text button (Cancel), ZERO frames occur over 3s.
	dlgState := pathpicker.NewState("~/workspaces")
	defer dlgState.Close()
	open := ui.NewSignal(true)
	ttDlg := newEnTester(t, func() {
		pathpicker.PathPickerDialog(open, dlgState, pathpicker.DialogOptions{
			Options: pathpicker.Options{
				HomePath:        prop.Str("~"),
				OnLoadDirectory: fs.load(dlgState),
			},
		})
	}, 900, 640)
	ttDlg.Advance(300 * time.Millisecond)
	focusedBefore := ttDlg.Stats().Frames
	ttDlg.Advance(3 * time.Second)
	focusedDelta := ttDlg.Stats().Frames - focusedBefore
	if focusedDelta > 15 {
		t.Fatalf("focused dialog spun beyond SDK caret-blink cadence: %d frames in 3s", focusedDelta)
	}

	// Move focus away from the text input (Tab to non-text control / clear caret) and verify 0 frames.
	for range 12 {
		ttDlg.Key(0, ui.KeyTab)
		ttDlg.Frame()
		if cb, ok := ttDlg.AccessByRole(ui.RoleComboBox, ""); ok && !cb.Focused {
			break
		}
	}
	ttDlg.Advance(300 * time.Millisecond)
	unfocusedBefore := ttDlg.Stats().Frames
	ttDlg.Advance(3 * time.Second)
	if ttDlg.Stats().Frames != unfocusedBefore || ttDlg.Timers() != 0 {
		t.Fatalf("open dialog without text caret requested spontaneous frames: before=%d after=%d pending=%v", unfocusedBefore, ttDlg.Stats().Frames, ttDlg.Timers() != 0)
	}
}

func benchmarkDirectory(b *testing.B, dirs []string, prefixes []string, count int) (*pathpicker.State, *ui.Tester, func(pathpicker.LoadRequest)) {
	fs := fakeFS{dirs: make(map[string][]pathpicker.Entry)}
	for i, dir := range dirs {
		rows := make([]pathpicker.Entry, count)
		for j := range rows {
			rows[j] = pathpicker.Entry{Name: fmt.Sprintf("%s-%04d", prefixes[i], j), IsDir: true}
		}
		fs.dirs[dir] = rows
	}
	state := pathpicker.NewState(dirs[0])
	b.Cleanup(state.Close)
	load := func(req pathpicker.LoadRequest) {
		if !fs.deliver(state, req) {
			b.Fatal("directory response rejected")
		}
	}
	opts := pathpicker.Options{HomePath: prop.Str("~"), OnLoadDirectory: load}
	tt := newEnTester(b, func() { pathpicker.Browser(state, opts) }, 780, 540)
	tt.SetReduceMotion(true)
	tt.Advance(time.Second)
	tt.Frame()
	b.ReportAllocs()
	return state, tt, load
}

func BenchmarkLargeDirectoryBrowserWarmFrame(b *testing.B) {
	_, tt, _ := benchmarkDirectory(b, []string{"~/big"}, []string{"dir"}, 10000)
	for b.Loop() {
		tt.Frame()
	}
}

func BenchmarkLargeDirectoryBrowserFilterInput(b *testing.B) {
	state, tt, _ := benchmarkDirectory(b, []string{"~/big"}, []string{"dir"}, 10000)
	focusOmnibar(b, tt)
	filtered := false
	toggle := func() {
		if filtered {
			tt.Key(0, ui.KeyBackspace)
		} else {
			tt.Type("9")
		}
		// Editing the omnibar requests a follow-up layout frame.
		if tt.FrameRequested() {
			tt.Frame()
		}
		filtered = !filtered
	}
	check := func() {
		b.Helper()
		if state.CurrentPath() != "~/big" || tt.HasText("dir-0000") == filtered || filtered && !tt.HasText("dir-9000") {
			b.Fatalf("unexpected directory listing after filter, filtered=%t", filtered)
		}
	}
	for range 2 {
		toggle()
		check()
	}
	for b.Loop() {
		toggle()
	}
	check()
}

func BenchmarkLargeDirectoryBrowserSwitch(b *testing.B) {
	dirs := []string{"~/dir-a", "~/dir-b"}
	names := []string{"alpha", "beta"}
	state, tt, load := benchmarkDirectory(b, dirs, names, 2000)
	idx := 0
	switchDir := func() {
		idx ^= 1
		state.Navigate(dirs[idx], load)
		tt.Frame()
	}
	check := func() {
		b.Helper()
		if state.CurrentPath() != dirs[idx] || !tt.HasText(names[idx]+"-0000") || tt.HasText(names[1-idx]+"-0000") {
			b.Fatalf("expected %s entries at %s", names[idx], dirs[idx])
		}
	}
	for range 2 {
		switchDir()
		check()
	}
	for b.Loop() {
		switchDir()
	}
	check()
}

func TestHelpTipDisclosureInBrowserAndDialog(t *testing.T) {
	// 1. PathPickerDialog: Esc closes HelpTip first, second Esc cancels dialog; F1 toggles HelpTip.
	fs := newFakeFS()
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	open := ui.NewSignal(true)
	cancels := 0

	tt := newEnTester(t, func() {
		pathpicker.PathPickerDialog(open, state, pathpicker.DialogOptions{
			Options: pathpicker.Options{
				HomePath:        prop.Str("~"),
				OnLoadDirectory: fs.load(state),
				OnCancel:        func() { cancels++ },
			},
		})
	}, 840, 620)

	// Footer should stay clean (grouped shortcuts live inside the top-right '?' HelpTip).
	if tt.HasText("Move selection") {
		t.Fatal("help popover should be closed initially")
	}
	helpBtn, ok := tt.AccessByRole(ui.RoleButton, "Navigation & Shortcuts")
	if !ok {
		t.Fatal("expected top-right '?' HelpTip trigger in PathPickerDialog")
	}
	tt.ClickAt(ui.Point{X: helpBtn.Bounds.X + helpBtn.Bounds.W/2, Y: helpBtn.Bounds.Y + helpBtn.Bounds.H/2})
	tt.Frame()

	for _, want := range []string{"Navigation & Shortcuts", "Navigation", "Selection & Tips", "Move selection", "Open folder", "Reveal hidden dotfiles"} {
		if !tt.HasText(want) {
			t.Fatalf("expected opened PathPicker HelpTip to display %q", want)
		}
	}

	// First Escape while omnibar is focused closes ONLY HelpTip, keeping PathPickerDialog open.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("Move selection") {
		t.Fatal("first Escape must close HelpTip popover")
	}
	if !open.Peek() || cancels != 0 {
		t.Fatalf("first Escape must not dismiss PathPickerDialog: open=%v cancels=%d", open, cancels)
	}

	// F1 from focused omnibar toggles HelpTip open and closed.
	tt.Key(0, ui.KeyF1)
	tt.Frame()
	if !tt.HasText("Move selection") {
		t.Fatal("F1 must open HelpTip from omnibar")
	}
	tt.KeyPress(0, ui.KeyEscape)
	tt.KeyRepeat(0, ui.KeyEscape)
	tt.KeyRelease(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("Move selection") || !open.Peek() || cancels != 0 {
		t.Fatalf("Escape after F1 must close only HelpTip: open=%v cancels=%d", open, cancels)
	}

	// Second Escape now cancels PathPickerDialog exactly once.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() || cancels != 1 {
		t.Fatalf("second Escape must cancel dialog once: open=%v cancels=%d", open, cancels)
	}

	// 2. Titleless Browser fallback places '?' in breadcrumb toolbar and Esc closes only HelpTip.
	stInline := pathpicker.NewState("~/workspaces")
	defer stInline.Close()
	ttInline := newEnTester(t, func() {
		pathpicker.Browser(stInline, pathpicker.Options{
			HomePath:        prop.Str("~"),
			OnLoadDirectory: fs.load(stInline),
		})
	}, 780, 540)
	inlineHelp, ok := ttInline.AccessByRole(ui.RoleButton, "Navigation & Shortcuts")
	if !ok {
		t.Fatal("expected trailing breadcrumb '?' HelpTip in titleless Browser")
	}
	ttInline.ClickAt(ui.Point{X: inlineHelp.Bounds.X + inlineHelp.Bounds.W/2, Y: inlineHelp.Bounds.Y + inlineHelp.Bounds.H/2})
	ttInline.Frame()
	if !ttInline.HasText("Move selection") {
		t.Fatal("expected titleless Browser HelpTip to open")
	}
	ttInline.Key(0, ui.KeyEscape)
	ttInline.Frame()
	if ttInline.HasText("Move selection") {
		t.Fatal("Escape must close titleless Browser HelpTip")
	}

	// 3. PathInput completion popover: hover '?' + Esc closes ONLY help; F1 opens keyboard help.
	val := ui.NewSignal("~/workspaces/")
	stInput := pathpicker.NewState("~/workspaces")
	defer stInput.Close()
	ttInput := newEnTester(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			pathpicker.PathInput(val, stInput, pathpicker.InputOptions{
				Label: prop.Str("Workspace Path"),
				Options: pathpicker.Options{
					HomePath:        prop.Str("~"),
					OnLoadDirectory: fs.load(stInput),
				},
			})
		})
	}, 700, 500)

	cb, ok := ttInput.AccessByRole(ui.RoleComboBox, "Workspace Path")
	if !ok {
		t.Fatal("expected PathInput combobox")
	}
	ttInput.ClickAt(ui.Point{X: cb.Bounds.X + cb.Bounds.W - 16, Y: cb.Bounds.Y + cb.Bounds.H/2})
	ttInput.Frame()
	if !ttInput.HasText("mila-ui") {
		t.Fatal("expected completion popover open with entries")
	}
	popHelp, ok := ttInput.AccessByRole(ui.RoleButton, "Navigation & Shortcuts")
	if !ok {
		t.Fatal("expected compact '?' HelpTip inside PathInput popover header")
	}
	ttInput.MoveTo(ui.Point{X: popHelp.Bounds.X + popHelp.Bounds.W/2, Y: popHelp.Bounds.Y + popHelp.Bounds.H/2})
	ttInput.Advance(250 * time.Millisecond)
	if !ttInput.HasText("Move selection") {
		t.Fatal("hovering '?' inside PathInput completion popover must open help card")
	}
	// First Escape closes ONLY the hover help card while keeping completion popover & focus alive.
	ttInput.Key(0, ui.KeyEscape)
	ttInput.Frame()
	if ttInput.HasText("Move selection") {
		t.Fatal("first Escape must close PathInput hover help card")
	}
	if !ttInput.HasText("mila-ui") {
		t.Fatal("first Escape must keep PathInput completion popover open")
	}
	// Keyboard F1 opens help inside PathInput without closing completion popover, and Esc returns to input.
	ttInput.MoveTo(ui.Point{X: 4, Y: 4})
	ttInput.Frame()
	ttInput.Key(0, ui.KeyF1)
	ttInput.Frame()
	ttInput.Frame()
	if !ttInput.HasText("Move selection") || !ttInput.HasText("mila-ui") {
		t.Fatal("F1 must open PathInput help card while keeping completion popover open")
	}
	ttInput.Key(0, ui.KeyEscape)
	ttInput.Frame()
	ttInput.Frame()
	if ttInput.HasText("Move selection") || !ttInput.HasText("mila-ui") {
		t.Fatal("Escape after F1 must close help card and keep completion popover open")
	}
	// Second Escape closes the completion popover cleanly.
	ttInput.Key(0, ui.KeyEscape)
	ttInput.Frame()
	if ttInput.HasText("mila-ui") {
		t.Fatal("second Escape must close PathInput completion popover")
	}
}

func TestMissingPathExplicitCreationAndParentHighlightRestore(t *testing.T) {
	t.Run("CreateExplicit_offers_direct_create_on_missing_directory", func(t *testing.T) {
		fs := newFakeFS()
		state := pathpicker.NewState("~/workspaces")
		defer state.Close()
		var created []pathpicker.CreateRequest
		var confirmed []pathpicker.ConfirmEvent

		tt := newEnTester(t, func() {
			pathpicker.Browser(state, pathpicker.Options{
				CreatePolicy:    pathpicker.CreateExplicit,
				HomePath:        prop.Str("~"),
				OnLoadDirectory: fs.load(state),
				OnCreateDirectory: func(req pathpicker.CreateRequest) {
					created = append(created, req)
					if _, ok := fs.dirs[req.ParentPath]; !ok {
						state.ApplyCreateResult(pathpicker.CreateResult{
							RequestID:    req.RequestID,
							ParentPath:   req.ParentPath,
							ErrorMessage: "Parent directory does not exist",
						})
						return
					}
					entry := pathpicker.Entry{Name: req.Name, Path: req.FullPath, IsDir: true}
					fs.dirs[req.ParentPath] = append(fs.dirs[req.ParentPath], entry)
					fs.dirs[req.FullPath] = []pathpicker.Entry{}
					state.ApplyCreateResult(pathpicker.CreateResult{
						RequestID:   req.RequestID,
						ParentPath:  req.ParentPath,
						CreatedPath: req.FullPath,
						Entry:       &entry,
					})
				},
				OnConfirm: func(ev pathpicker.ConfirmEvent) { confirmed = append(confirmed, ev) },
			})
		}, 780, 540)

		// Typing "~/workspaces/nope/" navigates into a nonexistent path (LoadNotFound).
		focusOmnibar(t, tt)
		tt.Type("nope/")
		tt.Frame()
		if !tt.HasText("Path does not exist") {
			t.Fatal("expected Path does not exist card for ~/workspaces/nope/")
		}
		// Under CreateExplicit with OnCreateDirectory, the empty state must provide
		// a working explicit creation button instead of leaving all create controls disabled.
		createBtn, ok := tt.AccessByRole(ui.RoleButton, `Create folder "nope"`)
		if !ok || createBtn.Disabled {
			t.Fatalf("expected enabled Create folder \"nope\" button on missing path card: ok=%v btn=%+v", ok, createBtn)
		}
		tt.ClickAt(ui.Point{X: createBtn.Bounds.X + createBtn.Bounds.W/2, Y: createBtn.Bounds.Y + createBtn.Bounds.H/2})
		tt.Frame()
		if len(created) != 1 || created[0].ParentPath != "~/workspaces" || created[0].Name != "nope" || created[0].FullPath != "~/workspaces/nope" {
			t.Fatalf("explicit create request mismatch: %+v", created)
		}
		if state.CurrentPath() != "~/workspaces/nope" || !tt.HasText("This directory is empty") {
			t.Fatalf("creating missing directory did not transition into ready empty directory: current=%q texts=%v", state.CurrentPath(), tt.Texts())
		}
		// Footer confirm button should now be enabled and confirm ~/workspaces/nope.
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(confirmed) != 1 || confirmed[0].Path != "~/workspaces/nope" || confirmed[0].WillCreate {
			t.Fatalf("confirm after explicit create = %+v, want ~/workspaces/nope with WillCreate=false", confirmed)
		}
	})

	t.Run("CreateForbidden_and_no_callback_never_promise_creation", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			policy pathpicker.CreatePolicy
		}{
			{"CreateForbidden", pathpicker.CreateForbidden},
			{"CreateExplicitWithoutCallback", pathpicker.CreateExplicit},
		} {
			t.Run(tc.name, func(t *testing.T) {
				fs := newFakeFS()
				state := pathpicker.NewState("~/workspaces")
				defer state.Close()
				tt := newEnTester(t, func() {
					pathpicker.Browser(state, pathpicker.Options{
						CreatePolicy:    tc.policy,
						HomePath:        prop.Str("~"),
						OnLoadDirectory: fs.load(state),
					})
				}, 780, 540)

				focusOmnibar(t, tt)
				tt.Type("nope/")
				tt.Frame()
				if tt.HasText("create a folder explicitly") {
					t.Fatalf("%s promised folder creation with no available creation action: texts=%v", tc.name, tt.Texts())
				}
				if _, ok := tt.AccessByRole(ui.RoleButton, "Go to parent"); !ok {
					t.Fatalf("%s missing Go to parent recovery action", tc.name)
				}
			})
		}
	})

	t.Run("Up_navigation_restores_origin_subdirectory_highlight", func(t *testing.T) {
		fs := newFakeFS()
		state := pathpicker.NewState("~/workspaces")
		defer state.Close()

		tt := newEnTester(t, func() {
			pathpicker.Browser(state, pathpicker.Options{
				HomePath:        prop.Str("~"),
				OnLoadDirectory: fs.load(state),
			})
		}, 780, 540)

		// Drill into backend-api, then click Up to parent -> backend-api stays highlighted.
		state.Navigate("~/workspaces/backend-api", fs.load(state))
		tt.Frame()
		if state.CurrentPath() != "~/workspaces/backend-api" {
			t.Fatalf("drill CurrentPath = %q, want ~/workspaces/backend-api", state.CurrentPath())
		}
		upBtn, ok := tt.AccessByRole(ui.RoleButton, "Up to parent directory")
		if !ok {
			t.Fatal("missing Up to parent directory button")
		}
		tt.ClickAt(ui.Point{X: upBtn.Bounds.X + upBtn.Bounds.W/2, Y: upBtn.Bounds.Y + upBtn.Bounds.H/2})
		tt.Frame()
		if state.CurrentPath() != "~/workspaces" {
			t.Fatalf("after Up, CurrentPath = %q, want ~/workspaces", state.CurrentPath())
		}
		if state.SelectedPath() != "~/workspaces/backend-api" {
			t.Fatalf("after Up from backend-api, SelectedPath = %q, want ~/workspaces/backend-api", state.SelectedPath())
		}
	})

	t.Run("POSIX_trailing_space_name_preserves_exact_target", func(t *testing.T) {
		fs := newFakeFS()
		state := pathpicker.NewState("~/workspaces")
		defer state.Close()
		var created []pathpicker.CreateRequest

		tt := newEnTester(t, func() {
			pathpicker.Browser(state, pathpicker.Options{
				CreatePolicy:    pathpicker.CreateExplicit,
				PathStyle:       pathpicker.PathStylePOSIX,
				HomePath:        prop.Str("~"),
				OnLoadDirectory: fs.load(state),
				OnCreateDirectory: func(req pathpicker.CreateRequest) {
					created = append(created, req)
					entry := pathpicker.Entry{Name: req.Name, Path: req.FullPath, IsDir: true}
					fs.dirs[req.ParentPath] = append(fs.dirs[req.ParentPath], entry)
					fs.dirs[req.FullPath] = []pathpicker.Entry{}
					state.ApplyCreateResult(pathpicker.CreateResult{
						RequestID:   req.RequestID,
						ParentPath:  req.ParentPath,
						CreatedPath: req.FullPath,
						Entry:       &entry,
					})
				},
			})
		}, 780, 540)

		focusOmnibar(t, tt)
		tt.Type("new /")
		tt.Frame()
		createBtn, ok := tt.AccessByRole(ui.RoleButton, `Create folder "new "`)
		if !ok || createBtn.Disabled {
			t.Fatalf("expected enabled Create folder \"new \" button: ok=%v btn=%+v", ok, createBtn)
		}
		tt.ClickAt(ui.Point{X: createBtn.Bounds.X + createBtn.Bounds.W/2, Y: createBtn.Bounds.Y + createBtn.Bounds.H/2})
		tt.Frame()
		if len(created) != 1 || created[0].Name != "new " || created[0].FullPath != "~/workspaces/new " {
			t.Fatalf("trailing-space POSIX create request trimmed unexpectedly: %+v", created)
		}
		if state.CurrentPath() != "~/workspaces/new " || !tt.HasText("This directory is empty") {
			t.Fatalf("trailing-space create did not enter ready directory: current=%q texts=%v", state.CurrentPath(), tt.Texts())
		}
	})

	t.Run("Async_create_and_refresh_race_both_orders", func(t *testing.T) {
		for _, createFirst := range []bool{true, false} {
			name := "refresh_finishes_before_create"
			if createFirst {
				name = "create_finishes_before_stale_refresh"
			}
			t.Run(name, func(t *testing.T) {
				fs := newFakeFS()
				state := pathpicker.NewState("~/workspaces")
				defer state.Close()
				var pendingLoads []pathpicker.LoadRequest
				var pendingCreates []pathpicker.CreateRequest
				holdLoads := false

				tt := newEnTester(t, func() {
					pathpicker.Browser(state, pathpicker.Options{
						CreatePolicy: pathpicker.CreateExplicit,
						HomePath:     prop.Str("~"),
						OnLoadDirectory: func(req pathpicker.LoadRequest) {
							if holdLoads {
								pendingLoads = append(pendingLoads, req)
								return
							}
							fs.load(state)(req)
						},
						OnCreateDirectory: func(req pathpicker.CreateRequest) {
							pendingCreates = append(pendingCreates, req)
						},
					})
				}, 780, 540)

				focusOmnibar(t, tt)
				tt.Type("nope/")
				tt.Frame()
				createBtn, ok := tt.AccessByRole(ui.RoleButton, `Create folder "nope"`)
				if !ok || createBtn.Disabled {
					t.Fatalf("expected enabled Create folder button: ok=%v btn=%+v", ok, createBtn)
				}
				tt.ClickAt(ui.Point{X: createBtn.Bounds.X + createBtn.Bounds.W/2, Y: createBtn.Bounds.Y + createBtn.Bounds.H/2})
				tt.Frame()
				if len(pendingCreates) != 1 {
					t.Fatalf("expected 1 in-flight create request, got %d", len(pendingCreates))
				}

				// Trigger Refresh while creation is still in flight.
				holdLoads = true
				refreshBtn, ok := tt.AccessByRole(ui.RoleButton, "Refresh directory")
				if !ok || refreshBtn.Disabled {
					t.Fatalf("expected enabled Refresh button: ok=%v btn=%+v", ok, refreshBtn)
				}
				tt.ClickAt(ui.Point{X: refreshBtn.Bounds.X + refreshBtn.Bounds.W/2, Y: refreshBtn.Bounds.Y + refreshBtn.Bounds.H/2})
				tt.Frame()
				if len(pendingLoads) != 1 {
					t.Fatalf("expected 1 in-flight refresh load request, got %d", len(pendingLoads))
				}

				createReq := pendingCreates[0]
				loadReq := pendingLoads[0]
				entry := pathpicker.Entry{Name: createReq.Name, Path: createReq.FullPath, IsDir: true}

				if createFirst {
					if !state.ApplyCreateResult(pathpicker.CreateResult{
						RequestID:   createReq.RequestID,
						ParentPath:  createReq.ParentPath,
						CreatedPath: createReq.FullPath,
						Entry:       &entry,
					}) {
						t.Fatal("ApplyCreateResult rejected active create during overlapping Refresh")
					}
					tt.Frame()
					if !tt.HasText("This directory is empty") {
						t.Fatalf("expected LoadReady empty directory after create succeeded: texts=%v", tt.Texts())
					}
					if state.ApplyDirectoryResult(pathpicker.DirectoryResult{
						RequestID: loadReq.RequestID,
						Path:      loadReq.Path,
						Status:    pathpicker.LoadNotFound,
					}) {
						t.Fatal("stale LoadNotFound refresh reply should be rejected after create succeeded")
					}
					tt.Frame()
					if !tt.HasText("This directory is empty") || tt.HasText("Path does not exist") {
						t.Fatalf("stale refresh overwrote created directory: texts=%v", tt.Texts())
					}
				} else {
					if !state.ApplyDirectoryResult(pathpicker.DirectoryResult{
						RequestID: loadReq.RequestID,
						Path:      loadReq.Path,
						Status:    pathpicker.LoadNotFound,
					}) {
						t.Fatal("expected Refresh LoadNotFound reply to apply before create finishes")
					}
					tt.Frame()
					if !state.ApplyCreateResult(pathpicker.CreateResult{
						RequestID:   createReq.RequestID,
						ParentPath:  createReq.ParentPath,
						CreatedPath: createReq.FullPath,
						Entry:       &entry,
					}) {
						t.Fatal("ApplyCreateResult rejected active create after Refresh finished")
					}
					tt.Frame()
					if !tt.HasText("This directory is empty") {
						t.Fatalf("expected LoadReady empty directory after create succeeded: texts=%v", tt.Texts())
					}
				}
			})
		}
	})

	t.Run("Disabled_or_hidden_browser_invalidates_inflight_missing_dir_create", func(t *testing.T) {
		for _, mode := range []string{"disabled_ancestor", "window_hidden", "hidden_route"} {
			t.Run(mode, func(t *testing.T) {
				fs := newFakeFS()
				state := pathpicker.NewState("~/workspaces")
				defer state.Close()
				var pendingCreates []pathpicker.CreateRequest
				disabled := ui.NewSignal(false)
				hidden := ui.NewSignal(false)

				tt := newEnTester(t, func() {
					ui.Box().Disabled(disabled).Hidden(hidden).Children(func() {
						pathpicker.Browser(state, pathpicker.Options{
							CreatePolicy:    pathpicker.CreateExplicit,
							HomePath:        prop.Str("~"),
							OnLoadDirectory: fs.load(state),
							OnCreateDirectory: func(req pathpicker.CreateRequest) {
								pendingCreates = append(pendingCreates, req)
							},
						})
					})
				}, 780, 540)

				focusOmnibar(t, tt)
				tt.Type("nope/")
				tt.Frame()
				createBtn, ok := tt.AccessByRole(ui.RoleButton, `Create folder "nope"`)
				if !ok || createBtn.Disabled {
					t.Fatalf("expected enabled Create folder button: ok=%v btn=%+v", ok, createBtn)
				}
				tt.ClickAt(ui.Point{X: createBtn.Bounds.X + createBtn.Bounds.W/2, Y: createBtn.Bounds.Y + createBtn.Bounds.H/2})
				tt.Frame()
				if len(pendingCreates) != 1 {
					t.Fatalf("expected 1 in-flight create request, got %d", len(pendingCreates))
				}

				switch mode {
				case "disabled_ancestor":
					disabled.Set(true)
					tt.Frame()
					tt.Frame()
				case "window_hidden":
					tt.SetWindowHidden(true)
					tt.Frame()
				case "hidden_route":
					hidden.Set(true)
					tt.Frame()
					tt.Frame()
				}

				req := pendingCreates[0]
				entry := pathpicker.Entry{Name: req.Name, Path: req.FullPath, IsDir: true}
				if state.ApplyCreateResult(pathpicker.CreateResult{
					RequestID:   req.RequestID,
					ParentPath:  req.ParentPath,
					CreatedPath: req.FullPath,
					Entry:       &entry,
				}) {
					t.Fatalf("%s did not invalidate in-flight missing-directory create request", mode)
				}

				disabled.Set(false)
				hidden.Set(false)
				tt.SetWindowHidden(false)
				tt.Frame()
				if !tt.HasText("Path does not exist") {
					t.Fatalf("stale create mutated missing directory state after %s: texts=%v", mode, tt.Texts())
				}
			})
		}
	})
}
