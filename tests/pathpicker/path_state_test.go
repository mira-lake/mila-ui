package pathpicker_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestPathReplacementDropsPriorDirectoryStatus(t *testing.T) {
	for _, status := range []pathpicker.LoadStatus{pathpicker.LoadReady, pathpicker.LoadNotFound, pathpicker.LoadPermissionDenied, pathpicker.LoadLoading} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			st := pathpicker.NewState("/old")
			defer st.Close()
			var req pathpicker.LoadRequest
			if status == pathpicker.LoadLoading {
				st.Navigate("/old", func(r pathpicker.LoadRequest) { req = r })
			} else {
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/old", Status: status, ErrorMessage: "prior failure"})
			}
			var got pathpicker.ConfirmEvent
			tt := newEnTester(t, func() {
				pathpicker.Browser(st, pathpicker.Options{CreatePolicy: pathpicker.CreateAuto, OnConfirm: func(ev pathpicker.ConfirmEvent) { got = ev }})
			}, 780, 540)
			focusOmnibar(t, tt)
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("/new/")
			tt.Frame()
			if req.Done != nil {
				select {
				case <-req.Done:
				default:
					t.Error("prior read is still active")
				}
				if st.ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: req.RequestID, Path: "/old"}) {
					t.Error("stale result accepted")
				}
			}
			tt.Key(0, ui.KeyEnter)
			if got.WillCreate || got.Path != "/new" || tt.HasText("prior failure") {
				t.Fatalf("idle directory inherited previous status: %+v", got)
			}
		})
	}
}

func TestInitialDirectoryResolvesOnce(t *testing.T) {
	for _, path := range []string{"sub/deep", "/work/a\\b", "~/code"} {
		t.Run(path, func(t *testing.T) {
			st := pathpicker.NewState(path)
			defer st.Close()
			var paths []string
			newEnTester(t, func() {
				pathpicker.Browser(st, pathpicker.Options{HomePath: prop.Str("/home/u"), PathStyle: pathpicker.PathStylePOSIX, OnLoadDirectory: func(r pathpicker.LoadRequest) { paths = append(paths, r.Path) }})
			}, 780, 540)
			if len(paths) != 1 || paths[0] != path {
				t.Fatalf("requested %q", paths)
			}
		})
	}
}

func TestRepeatedNavigationSharesActiveRead(t *testing.T) {
	for _, method := range []string{"SetPath", "Navigate"} {
		t.Run(method, func(t *testing.T) {
			st := pathpicker.NewState("/work")
			defer st.Close()
			var reqs []pathpicker.LoadRequest
			load := func(r pathpicker.LoadRequest) { reqs = append(reqs, r) }
			tt := newEnTester(t, func() { pathpicker.Browser(st, pathpicker.Options{OnLoadDirectory: load}) }, 780, 540)
			for range 3 {
				if method == "SetPath" {
					st.SetPath("/work")
				} else {
					st.Navigate("/work", load)
				}
				tt.Frame()
			}
			if len(reqs) != 1 {
				t.Fatalf("%d redundant reads", len(reqs)-1)
			}
			st.Refresh(load)
			if len(reqs) != 2 {
				t.Fatal("explicit refresh missing")
			}
		})
	}
}

func TestBoundFieldOwnsTextAcrossSetPath(t *testing.T) {
	st := loadedWork(t)
	value := ui.NewSignal("/work/")
	changes := 0
	tt := newEnTester(t, func() { pathpicker.PathInput(value, st, pathpicker.InputOptions{OnChange: func(string) { changes++ }}) }, 780, 540)
	st.SetPath("/new")
	tt.Frame()
	if ed, _ := tt.AccessByRole(ui.RoleComboBox, ""); ed.Value != value.Peek() {
		t.Errorf("editor %q value %q", ed.Value, value.Peek())
	}
	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyDown)
	if changes != 0 || value.Peek() != "/work/" {
		t.Fatalf("changes=%d value=%q", changes, value.Peek())
	}
}

func TestManualSelectionVisibleAfterReordering(t *testing.T) {
	for _, action := range []string{"filter", "favorite", "refresh"} {
		t.Run(action, func(t *testing.T) {
			var entries []pathpicker.Entry
			for i := range 100 {
				entries = append(entries, pathpicker.Entry{Name: fmt.Sprintf("dir-%02d", i), IsDir: true})
			}
			st := loadedWork(t, entries...)
			fav := ui.NewSignal(false)
			tt := newEnTester(t, func() {
				pathpicker.Browser(st, pathpicker.Options{Favorites: func() []pathpicker.Place {
					if fav.Get() {
						return []pathpicker.Place{{Path: "/work/dir-99"}}
					}
					return nil
				}})
			}, 780, 540)
			focusOmnibar(t, tt)
			tt.Key(0, ui.KeyUp)
			tt.Frame()
			switch action {
			case "filter":
				tt.Type("d")
			case "favorite":
				fav.Set(true)
			case "refresh":
				entries[99].Favorite = true
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/work", Entries: entries})
			}
			tt.Frame()
			tt.Frame()
			if row, ok := tt.AccessByRole(ui.RoleListItem, "dir-99"); !ok || !row.Selected || row.Bounds.H == 0 {
				t.Fatalf("selected %q not visible", st.SelectedPath())
			}
		})
	}
}

func TestInputEscapeSurvivesRemountUntilEdit(t *testing.T) {
	st := loadedWork(t, pathpicker.Entry{Name: "alpha", IsDir: true})
	show, value := ui.NewSignal(true), ui.NewSignal("/work/")
	tt := newEnTester(t, func() { ui.Show(show, func() { pathpicker.PathInput(value, st, pathpicker.InputOptions{}) }) }, 780, 540)
	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyEscape)
	show.Set(false)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	focusOmnibar(t, tt)
	if tt.HasText("alpha") {
		t.Fatal("Escape dismissal lost")
	}
	tt.Type("a")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleListItem, "alpha"); !ok {
		t.Fatal("editing did not reopen suggestions")
	}
}

func TestPlaceBranchDescription(t *testing.T) {
	st := loadedWork(t)
	branch := ui.NewSignal("main")
	tt := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{Favorites: func() []pathpicker.Place {
			return []pathpicker.Place{{Path: "/repo", Label: "repo", GitBranch: branch.Get()}}
		}})
	}, 780, 540)
	for _, want := range []string{"main", "topic"} {
		branch.Set(want)
		tt.Frame()
		if place, ok := tt.AccessByRole(ui.RoleButton, "repo"); !ok || place.Description != "/repo · "+want {
			t.Fatalf("branch description %q", place.Description)
		}
	}
}
