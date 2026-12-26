package pathpicker_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
)

func TestBrowserRendersRowsOnFirstFrameAfterFilterShrink(t *testing.T) {
	const dir = "/projects"
	state := pathpicker.NewState(dir)
	defer state.Close()
	entries := make([]pathpicker.Entry, 600)
	for i := range entries {
		ext := ".txt"
		if i < 50 {
			ext = ".md"
		}
		entries[i] = pathpicker.Entry{Name: fmt.Sprintf("file-%03d%s", i, ext)}
	}
	state.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: dir, Entries: entries})
	tt := newEnTester(t, func() {
		pathpicker.Browser(state, pathpicker.Options{Mode: pathpicker.ModeFile})
	}, 780, 540)
	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyUp)
	if !tt.HasText("file-599.txt") {
		t.Fatal("expected to reach the bottom of the long list")
	}
	state.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: dir, Status: pathpicker.LoadReady, Entries: entries[:50]})
	tt.Frame()
	if !tt.HasText("file-049.md") || tt.HasText("file-599.txt") {
		t.Fatalf("filtered rows were not visible immediately: %v", tt.Texts())
	}
}

func TestBrowserRevealsActiveRowBelowInlineCreation(t *testing.T) {
	const dir = "/projects"
	state := pathpicker.NewState(dir)
	defer state.Close()
	entries := make([]pathpicker.Entry, 100)
	for i := range entries {
		entries[i] = pathpicker.Entry{Name: fmt.Sprintf("folder-%03d", i), IsDir: true}
	}
	state.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: dir, Entries: entries})
	tt := newEnTester(t, func() {
		pathpicker.Browser(state, pathpicker.Options{OnCreateDirectory: func(pathpicker.CreateRequest) {}})
	}, 780, 540)
	state.BeginCreateFolder(strings.Repeat("invalid/", 8))
	tt.Frame()
	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyUp)
	row, ok := tt.AccessByRole(ui.RoleListItem, "folder-099")
	viewport, visible := tt.AccessByRole(ui.RoleList, dir)
	if !ok || !row.Selected || !visible || row.Bounds.H == 0 ||
		row.Bounds.Y+row.Bounds.H > viewport.Bounds.Y+viewport.Bounds.H {
		t.Fatalf("last folder should be visible and selected with the create row mounted: row=%+v viewport=%+v", row, viewport)
	}
}

func TestBrowserRefreshesCachedFiltersAndSiblingNames(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	defer state.Close()
	fs := newFakeFS()
	exts := []string{".md", ".go"}
	rev := ui.NewSignal(0)
	load := fs.load(state)
	tt := newEnTester(t, func() {
		ui.DynamicOn(rev.Get, func(int) {
			pathpicker.Browser(state, pathpicker.Options{
				Mode:              pathpicker.ModeFile,
				AllowedExtensions: exts,
				OnLoadDirectory:   load,
				OnCreateDirectory: func(pathpicker.CreateRequest) {},
			})
		})
	}, 780, 540)
	if !tt.HasText("README.md") || tt.HasText("config.json") {
		t.Fatal("initial extension filter did not select the Markdown file")
	}
	exts[0] = ".json"
	rev.Set(1)
	tt.Frame()
	if tt.HasText("README.md") || !tt.HasText("config.json") {
		t.Fatal("changing an extension in place left stale file matches")
	}
	state.BeginCreateFolder("archive")
	tt.Frame()
	checkCreate := func(wantEnabled bool) {
		t.Helper()
		btn, ok := tt.AccessByRole(ui.RoleButton, "Create")
		if !ok || btn.Disabled == wantEnabled {
			t.Fatalf("Create present=%v disabled=%v, want enabled=%v", ok, btn.Disabled, wantEnabled)
		}
	}
	checkCreate(true)
	fs.dirs["~/workspaces"] = []pathpicker.Entry{{Name: "archive", IsDir: true}}
	state.Refresh(load)
	tt.Frame()
	checkCreate(false)
	fs.dirs["~/workspaces"] = nil
	state.Refresh(load)
	tt.Frame()
	checkCreate(true)
}

// BenchmarkFolderDraftWarmFrame measures steady-state warm frames while an
// inline folder creation draft is open above a 10,000-entry directory.
func BenchmarkFolderDraftWarmFrame(b *testing.B) {
	entries := make([]pathpicker.Entry, 10000)
	for i := range entries {
		entries[i] = pathpicker.Entry{Name: fmt.Sprintf("dir-%04d", i), IsDir: true}
	}
	state := pathpicker.NewState("/projects")
	defer state.Close()
	state.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/projects", Entries: entries})
	state.BeginCreateFolder("archive")
	opts := pathpicker.Options{Mode: pathpicker.ModeFile, AllowedExtensions: []string{".md", ".go"}}
	tt := newEnTester(b, func() { pathpicker.Browser(state, opts) }, 780, 540)
	tt.SetReduceMotion(true)
	tt.Advance(time.Second)
	tt.Frame()
	b.ReportAllocs()
	for b.Loop() {
		tt.Frame()
	}
}

func TestPathStyleChangeReindexesLoadedSnapshot(t *testing.T) {
	state := pathpicker.NewState("~")
	defer state.Close()
	state.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "~", Entries: []pathpicker.Entry{{Name: "Demo", IsDir: true}}})
	style := ui.NewSignal(pathpicker.PathStylePOSIX)
	tt := newEnTester(t, func() {
		ui.DynamicOn(style.Get, func(ps pathpicker.PathStyle) {
			pathpicker.Browser(state, pathpicker.Options{
				PathStyle:        ps,
				Favorites:        placesOf(pathpicker.Place{Path: "~/demo"}),
				OnToggleFavorite: func(string, bool) {},
			})
		})
	}, 780, 540)
	favorite := func() bool {
		_, ok := tt.AccessByRole(ui.RoleButton, "Remove from favorites Demo")
		return ok
	}
	if favorite() {
		t.Fatal("POSIX paths with different case matched")
	}
	style.Set(pathpicker.PathStyleWindows)
	tt.Frame()
	if !favorite() {
		t.Fatal("switching to Windows kept the old case-sensitive index")
	}
	style.Set(pathpicker.PathStylePOSIX)
	tt.Frame()
	if favorite() {
		t.Fatal("switching back to POSIX kept the case-insensitive index")
	}
}

func TestBrowserCloseIsPermanentAndCannotBeReused(t *testing.T) {
	state := pathpicker.NewState("~/workspaces")
	fs := newFakeFS()
	tt := newEnTester(t, func() {
		pathpicker.Browser(state, pathpicker.Options{OnLoadDirectory: fs.load(state)})
	}, 780, 540)
	if !tt.HasText("mila-ui") {
		t.Fatal("initial snapshot was missing")
	}
	reqBefore := len(fs.reqs)
	state.Close()
	state.Close()
	fs.dirs["~/workspaces"] = []pathpicker.Entry{{Name: "other", IsDir: true}}
	state.SetPath("~/workspaces/mila-ui")
	state.Navigate("~/workspaces", fs.load(state))
	state.Refresh(fs.load(state))
	tt.Frame()
	if len(fs.reqs) != reqBefore || tt.HasText("other") {
		t.Fatalf("closed browser accepted reuse: reqs=%d (before=%d) hasOther=%v", len(fs.reqs), reqBefore, tt.HasText("other"))
	}
	if el := pathpicker.Browser(state, pathpicker.Options{}); el.Valid() {
		t.Fatal("closed state must not mount a new Browser")
	}
}

func TestWindowsReturnSelectionAndFavoritesUseFoldedPaths(t *testing.T) {
	const parent = `C:\work`
	for _, group := range [][]string{{"Σ", "ς", "σ"}, {"K", "k", "K"}, {"S", "s", "ſ"}} {
		for _, entry := range group {
			for _, alias := range group {
				t.Run(entry+"/"+alias, func(t *testing.T) {
					path := parent + `\` + alias
					s := pathpicker.NewState(path)
					defer s.Close()
					fs := newFakeFS()
					fs.dirs[path] = nil
					fs.dirs[parent] = []pathpicker.Entry{{Name: "aaa", IsDir: true}, {Name: entry, IsDir: true}}
					tt := newEnTester(t, func() {
						pathpicker.Browser(s, pathpicker.Options{PathStyle: pathpicker.PathStyleWindows, OnLoadDirectory: fs.load(s), Favorites: placesOf(pathpicker.Place{Path: path}), OnToggleFavorite: func(string, bool) {}})
					}, 780, 540)
					focusOmnibar(t, tt)
					tt.Key(0, ui.KeyEnd)
					tt.Key(0, ui.KeyBackspace)
					row, ok := tt.AccessByRole(ui.RoleListItem, entry)
					if !ok || !row.Selected {
						t.Fatalf("selected path = %q, want %q", s.SelectedPath(), entry)
					}
					if _, ok := tt.AccessByRole(ui.RoleButton, "Remove from favorites "+entry); !ok {
						t.Fatal("missing favorite")
					}
				})
			}
		}
	}
}

func TestWindowsDistinctFilesConfirmTheirOriginalPaths(t *testing.T) {
	const dir = `C:\work`
	for _, name := range []string{"İ.txt", "i.txt"} {
		t.Run(name, func(t *testing.T) {
			s := pathpicker.NewState(dir)
			defer s.Close()
			fs := newFakeFS()
			fs.dirs[dir] = []pathpicker.Entry{{Name: "İ.txt"}, {Name: "i.txt"}}
			var got string
			tt := newEnTester(t, func() {
				pathpicker.Browser(s, pathpicker.Options{Mode: pathpicker.ModeFile, PathStyle: pathpicker.PathStyleWindows, OnLoadDirectory: fs.load(s), OnConfirm: func(e pathpicker.ConfirmEvent) { got = e.Path }})
			}, 780, 540)
			row, ok := tt.AccessByRole(ui.RoleListItem, name)
			if !ok {
				t.Fatal("missing row")
			}
			tt.ClickAt(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if got != dir+`\`+name {
				t.Fatalf("confirmed %q", got)
			}
		})
	}
}

func TestBrowserAlternatingFilterSelectionFavoritesAndHidden(t *testing.T) {
	const dir = "/projects"
	state := pathpicker.NewState(dir)
	defer state.Close()
	state.ApplyDirectoryResult(pathpicker.DirectoryResult{
		Path: dir,
		Entries: []pathpicker.Entry{
			{Name: "alpha", IsDir: true},
			{Name: "dir-900", IsDir: true},
			{Name: "locked-90", IsDir: true, Disabled: true},
			{Name: ".env-9", IsDir: true},
			{Name: "notes-9.md"},
		},
	})
	hasFav := ui.NewSignal(true)
	tt := newEnTester(t, func() {
		pathpicker.Browser(state, pathpicker.Options{
			Mode:                     pathpicker.ModeDirectory,
			ShowFilesInDirectoryMode: true,
			Favorites: func() []pathpicker.Place {
				if hasFav.Get() {
					return []pathpicker.Place{{Path: "/projects/dir-900"}}
				}
				return nil
			},
			OnToggleFavorite: func(string, bool) {},
		})
	}, 780, 540)
	step := func(fn func()) {
		fn()
		if tt.FrameRequested() {
			tt.Frame()
		}
	}

	focusOmnibar(t, tt)
	step(func() { tt.Type("9") })
	if tt.HasText("alpha") || tt.HasText(".env-9") || state.SelectedPath() != "/projects/dir-900" {
		t.Fatalf("filter '9': selected=%q texts=%v", state.SelectedPath(), tt.Texts())
	}
	if row, ok := tt.AccessByRole(ui.RoleListItem, "locked-90"); !ok || !row.Disabled || row.Selected {
		t.Fatalf("disabled row mismatch: ok=%t row=%+v", ok, row)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Remove from favorites dir-900"); !ok {
		t.Fatal("missing favorite state while filtered")
	}

	step(func() { tt.Key(0, ui.KeyBackspace) })
	if !tt.HasText("alpha") || state.SelectedPath() != "/projects/dir-900" {
		t.Fatalf("after clear: hasAlpha=%t selected=%q", tt.HasText("alpha"), state.SelectedPath())
	}

	step(func() { tt.Type(".e") })
	if !tt.HasText(".env-9") || state.SelectedPath() != "/projects/.env-9" {
		t.Fatalf("leading-dot reveal: hasEnv=%t selected=%q", tt.HasText(".env-9"), state.SelectedPath())
	}

	step(func() { tt.Type("zzz") })
	if tt.HasText(".env-9") || state.SelectedPath() != dir {
		t.Fatalf("zero-match query kept stale selection: %q", state.SelectedPath())
	}

	for range 5 {
		step(func() { tt.Key(0, ui.KeyBackspace) })
	}
	hasFav.Set(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Remove from favorites dir-900"); ok {
		t.Fatal("clearing Favorites left stale favorite state")
	}
}

func TestPopoverAndCreateRowAvoidRedundantRemounts(t *testing.T) {
	const dir = "/projects"

	t.Run("popover row navigation keeps header and quick places mounted", func(t *testing.T) {
		val := ui.NewSignal(dir + "/")
		state := pathpicker.NewState(dir)
		defer state.Close()
		state.ApplyDirectoryResult(pathpicker.DirectoryResult{
			Path: dir,
			Entries: []pathpicker.Entry{
				{Name: "alpha", IsDir: true},
				{Name: "beta", IsDir: true},
			},
		})
		tt := newEnTester(t, func() {
			pathpicker.PathInput(val, state, pathpicker.InputOptions{
				Options: pathpicker.Options{
					Favorites: func() []pathpicker.Place { return []pathpicker.Place{{Label: "Fav", Path: "/fav"}} },
				},
			})
		}, 780, 540)

		focusOmnibar(t, tt)
		tt.Key(0, ui.KeyDown)
		base := len(tt.Remakes())

		tt.Key(0, ui.KeyDown)
		for _, r := range tt.Remakes()[base:] {
			if r.Remade() && strings.Contains(r.At, "popover.go:") {
				t.Fatalf("moving active row remounted popover subtree at %s", r.At)
			}
		}
	})

	t.Run("inline create row typing keeps action buttons mounted", func(t *testing.T) {
		state := pathpicker.NewState(dir)
		defer state.Close()
		state.ApplyDirectoryResult(pathpicker.DirectoryResult{
			Path:    dir,
			Entries: []pathpicker.Entry{{Name: "existing", IsDir: true}},
		})
		tt := newEnTester(t, func() {
			pathpicker.Browser(state, pathpicker.Options{
				OnCreateDirectory: func(pathpicker.CreateRequest) {},
			})
		}, 780, 540)

		state.BeginCreateFolder("a")
		tt.Frame()
		base := len(tt.Remakes())

		tt.Type("b")
		for _, r := range tt.Remakes()[base:] {
			if r.Remade() && strings.Contains(r.At, "create_row.go:") {
				t.Fatalf("typing valid folder name remounted create_row buttons at %s", r.At)
			}
		}
	})

	t.Run("typing during deferred load keeps loading skeleton mounted", func(t *testing.T) {
		state := pathpicker.NewState(dir)
		defer state.Close()
		var loads []pathpicker.LoadRequest
		tt := newEnTester(t, func() {
			pathpicker.Browser(state, pathpicker.Options{
				Mode: pathpicker.ModeFile,
				OnLoadDirectory: func(req pathpicker.LoadRequest) {
					loads = append(loads, req)
				},
			})
		}, 780, 540)
		if len(loads) != 1 {
			t.Fatalf("expected 1 in-flight load, got %d", len(loads))
		}

		focusOmnibar(t, tt)
		base := len(tt.Remakes())
		tt.Type("abc")
		for _, r := range tt.Remakes()[base:] {
			if r.Remade() && strings.Contains(r.At, "viewport.go:") {
				t.Fatalf("typing while directory is loading remounted loading skeleton at %s", r.At)
			}
		}
	})
}

func TestFilterKeepsSuggestionPanelAndList(t *testing.T) {
	for _, source := range []string{"favorites", "recent"} {
		t.Run(source, func(t *testing.T) {
			st := loadedWork(t, pathpicker.Entry{Name: "alpha", IsDir: true}, pathpicker.Entry{Name: "alpine", IsDir: true})
			value := ui.NewSignal("/work/")
			opts := pathpicker.InputOptions{}
			places := placesOf(pathpicker.Place{Label: "Quick", Path: "/other"})
			if source == "favorites" {
				opts.Favorites = places
			} else {
				opts.Recent = places
			}
			tt := newEnTester(t, func() { pathpicker.PathInput(value, st, opts) }, 780, 540)
			focusOmnibar(t, tt)
			tt.Frame()
			ids := func() [2]uint64 {
				t.Helper()
				var result [2]uint64
				for _, node := range tt.Access().Nodes {
					if node.Label == "Path suggestions" {
						result[0] = node.ID
					}
					if node.Role == ui.RoleList && node.Label == "/work" {
						result[1] = node.ID
					}
				}
				if result[0] == 0 || result[1] == 0 {
					t.Fatalf("missing panel or list %v, texts %v", result, tt.Texts())
				}
				return result
			}
			before := ids()
			tt.Type("a")
			tt.Frame()
			filtered := ids()
			if filtered != before || tt.HasExactText("Quick") {
				t.Errorf("filter changed nodes %v -> %v or retained shortcuts", before, filtered)
			}
			tt.Key(0, ui.KeyBackspace)
			tt.Frame()
			if after := ids(); after != filtered || !tt.HasExactText("Quick") {
				t.Errorf("clear changed nodes %v -> %v or lost shortcuts", filtered, after)
			}
		})
	}
}

func BenchmarkFilterToggleWithShortcuts(b *testing.B) {
	st := loadedWork(b, pathpicker.Entry{Name: "alpha", IsDir: true}, pathpicker.Entry{Name: "alpine", IsDir: true})
	value := ui.NewSignal("/work/")
	tt := newEnTester(b, func() {
		pathpicker.PathInput(value, st, pathpicker.InputOptions{Options: pathpicker.Options{Favorites: placesOf(pathpicker.Place{Label: "Quick", Path: "/other"})}})
	}, 780, 540)
	tt.SetReduceMotion(true)
	focusOmnibar(b, tt)
	tt.Frame()
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		if i%2 == 0 {
			tt.Type("a")
		} else {
			tt.Key(0, ui.KeyBackspace)
		}
		tt.Frame()
	}
}
