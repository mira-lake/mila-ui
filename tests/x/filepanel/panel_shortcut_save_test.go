package filepanel_test

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestFilesPanelSaveShortcutAcrossPanelFocus(t *testing.T) {
	for _, tc := range []struct {
		name string
		path string
		mode markdowneditor.Mode
	}{
		{name: "markdown-rich", path: "README.md", mode: markdowneditor.ModeRich},
		{name: "markdown-source", path: "README.md", mode: markdowneditor.ModeSource},
		{name: "code", path: "src/main.go"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state filepanel.State
			defer state.Reset()
			if tc.mode != "" {
				state.Markdown.SetMode(tc.mode)
			}

			docs := map[string]*filepanel.Document{
				"README.md":     {Path: "README.md", Revision: "r1", Content: "# Title\n\nInitial body.\n"},
				"docs/guide.md": {Path: "docs/guide.md", Revision: "r1", Content: "# Guide\n"},
				"src/main.go":   {Path: "src/main.go", Revision: "r1", Content: "package main\n\nfunc main() {}\n"},
			}
			openFiles := []string{"README.md", "docs/guide.md", "src/main.go"}
			active := tc.path
			rev := 1
			var saves []string
			var outsideSaves int

			dataSig := ui.NewSignal(&filepanel.Data{
				Tree:      sampleFilesTree(),
				RootPath:  "/workspace/atlas",
				OpenFiles: openFiles,
				Document:  docs[active],
			})
			syncData := func() {
				dataSig.Set(&filepanel.Data{
					Tree:      sampleFilesTree(),
					RootPath:  "/workspace/atlas",
					OpenFiles: append([]string(nil), openFiles...),
					Document:  docs[active],
				})
			}

			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
			tt := panelTester(t, func() {
				ui.Current().SetTheme(app.Theme)
				host := ui.Column().Style(s.Size(s.Fill)).OnKey(func(k ui.KeyEvent) bool {
					if (k.Mods == ui.Ctrl || k.Mods == ui.Cmd) && k.Key == ui.KeyS {
						outsideSaves++
						return true
					}
					return false
				})
				host.Children(func() {
					ui.Button("Outside").Key("outside-btn")
					filepanel.Panel(&state, dataSig, filepanel.Options{
						Width: 760,
						OnSelectFile: func(p string) {
							active = p
							syncData()
						},
						OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
							saves = append(saves, req.Path+":"+req.Content)
							rev++
							nextRev := fmt.Sprintf("r%d", rev)
							docs[req.Path] = &filepanel.Document{
								Path:     req.Path,
								Revision: nextRev,
								Content:  req.Content,
							}
							complete(nextRev, nil)
							if active == req.Path {
								syncData()
							}
						},
					}).Key("files-panel")
				})
			}, 760, 620)
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			editDoc := func(token string) {
				t.Helper()
				clickEditorBody(t, tt, tc.path)
				tt.Type(token)
				tt.Frame()
				if !state.HasUnsavedChanges(tc.path) {
					t.Fatalf("typing %q did not mark %s dirty", token, tc.path)
				}
			}

			// 1. After clicking away to another tab and clicking back on the dirty tab, Ctrl+S saves.
			editDoc(" alpha")
			guideTab, ok := tt.AccessByRole(ui.RoleTab, "guide.md")
			if !ok {
				t.Fatal("missing guide.md tab")
			}
			tt.ClickAt(guideTab.Bounds.Center())
			tt.Frame()

			tabLabel := "README.md"
			if tc.path == "src/main.go" {
				tabLabel = "main.go"
			}
			activeTab, ok := tt.AccessByRole(ui.RoleTab, tabLabel)
			if !ok {
				t.Fatalf("missing active tab %q", tabLabel)
			}
			tt.ClickAt(activeTab.Bounds.Center())
			tt.Frame()
			if !tt.Focused(tabLabel) {
				t.Fatalf("expected active tab %q focused after click", tabLabel)
			}
			tt.Key(ui.Ctrl, ui.KeyS)
			tt.Frame()
			if len(saves) != 1 || state.HasUnsavedChanges(tc.path) || !strings.Contains(saves[0], "alpha") {
				t.Fatalf("Ctrl+S on active tab did not save: saves=%q dirty=%v outside=%d", saves, state.HasUnsavedChanges(tc.path), outsideSaves)
			}

			// 2. While search input has focus, its own editing shortcuts remain intact,
			// IME composition consumes Ctrl+S without saving or bubbling to the host,
			// and Ctrl+S saves once composition ends.
			editDoc(" beta")
			clickNamed(t, tt, "Search files")
			tt.Compose("wen", 3)
			tt.Frame()
			tt.Key(ui.Ctrl, ui.KeyS)
			tt.Frame()
			if len(saves) != 1 || outsideSaves != 0 || !state.HasUnsavedChanges(tc.path) {
				t.Fatalf("Ctrl+S during search IME composition saved or bubbled: saves=%q outside=%d dirty=%v", saves, outsideSaves, state.HasUnsavedChanges(tc.path))
			}
			tt.Compose("", 0)
			tt.Frame()
			tt.Type("guide")
			tt.Frame()
			if state.Tree.Query != "guide" {
				t.Fatalf("search typing failed: query=%q", state.Tree.Query)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Key(0, ui.KeyBackspace)
			tt.Frame()
			if state.Tree.Query != "" {
				t.Fatalf("search Ctrl+A + Backspace did not clear query: %q", state.Tree.Query)
			}
			tt.Key(ui.Ctrl, ui.KeyS)
			tt.Frame()
			if len(saves) != 2 || outsideSaves != 0 || state.HasUnsavedChanges(tc.path) {
				t.Fatalf("Ctrl+S from search input after composition did not save once: saves=%q outside=%d dirty=%v", saves, outsideSaves, state.HasUnsavedChanges(tc.path))
			}

			// 3. Open overlay (options menu): Ctrl+S must not hijack while overlay has focus, and Escape closes it.
			editDoc(" gamma")
			clickNamed(t, tt, "File view options")
			if _, ok := tt.AccessByRole(ui.RoleMenu, "File view options"); !ok {
				t.Fatal("options menu did not open")
			}
			tt.Key(ui.Ctrl, ui.KeyS)
			tt.Frame()
			if len(saves) != 2 || !state.HasUnsavedChanges(tc.path) {
				t.Fatalf("Ctrl+S saved while options overlay had focus: saves=%q dirty=%v", saves, state.HasUnsavedChanges(tc.path))
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if _, stillOpen := tt.AccessByRole(ui.RoleMenu, "File view options"); stillOpen {
				t.Fatal("Escape did not close options menu")
			}

			// 4. Focus outside the panel: Ctrl+S must not trigger panel save and must reach host.
			clickNamed(t, tt, "Outside")
			tt.Key(ui.Ctrl, ui.KeyS)
			tt.Frame()
			if len(saves) != 2 || outsideSaves != 1 || !state.HasUnsavedChanges(tc.path) {
				t.Fatalf("Ctrl+S outside panel: saves=%q outside=%d dirty=%v", saves, outsideSaves, state.HasUnsavedChanges(tc.path))
			}

			// 5. Positive control: Ctrl+S directly inside editor saves on first press.
			clickEditorBody(t, tt, tc.path)
			tt.Key(ui.Ctrl, ui.KeyS)
			tt.Frame()
			if len(saves) != 3 || state.HasUnsavedChanges(tc.path) {
				t.Fatalf("direct editor Ctrl+S did not save: saves=%q dirty=%v", saves, state.HasUnsavedChanges(tc.path))
			}
		})
	}
}

func TestFileViewSaveShortcutFromHeaderFocus(t *testing.T) {
	var state filepanel.ViewState
	defer state.Reset()
	docSig := ui.NewSignal(&filepanel.Document{
		Path:     "src/main.go",
		Revision: "r1",
		Content:  "package main\n",
	})
	var saves []string
	var outsideSaves int

	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := panelTester(t, func() {
		ui.Current().SetTheme(app.Theme)
		host := ui.Column().Style(s.Size(s.Fill)).OnKey(func(k ui.KeyEvent) bool {
			if (k.Mods == ui.Ctrl || k.Mods == ui.Cmd) && k.Key == ui.KeyS {
				outsideSaves++
				return true
			}
			return false
		})
		host.Children(func() {
			ui.Button("Outside").Key("outside-btn")
			filepanel.View(&state, docSig, filepanel.ViewOptions{
				OnSave: func(req filepanel.SaveRequest, complete func(string, error)) {
					saves = append(saves, req.Content)
					complete("r2", nil)
				},
			}).Key("file-view")
		})
	}, 720, 520)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	clickEditorBody(t, tt, "src/main.go")
	tt.Type("// edit\n")
	tt.Frame()
	if !state.HasUnsavedChanges() {
		t.Fatal("expected dirty View")
	}

	optsBtn, ok := tt.AccessByRole(ui.RoleMenuButton, "File view options")
	if !ok {
		t.Fatal("missing File view options button")
	}
	if err := tt.Focus(optsBtn.Name); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	tt.Key(ui.Ctrl, ui.KeyS)
	tt.Frame()
	if len(saves) != 1 || state.HasUnsavedChanges() || outsideSaves != 0 {
		t.Fatalf("Ctrl+S on View header failed: saves=%q dirty=%v outside=%d", saves, state.HasUnsavedChanges(), outsideSaves)
	}
}
