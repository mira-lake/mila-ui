package pathpicker_test

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func loadedWork(t testing.TB, entries ...pathpicker.Entry) *pathpicker.State {
	t.Helper()
	st := pathpicker.NewState("/work")
	t.Cleanup(st.Close)
	if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/work", Entries: entries}) {
		t.Fatal("preload rejected")
	}
	return st
}

func TestInputReplacesAutomaticSelection(t *testing.T) {
	for _, action := range []string{"external", "dialog", "backspace", "parent"} {
		t.Run(action, func(t *testing.T) {
			st := loadedWork(t, pathpicker.Entry{Name: "docx", IsDir: true}, pathpicker.Entry{Name: "doc", IsDir: true})
			value := ui.NewSignal("/work/docx")
			var got string
			tt := newEnTester(t, func() {
				pathpicker.PathInput(value, st, pathpicker.InputOptions{Options: pathpicker.Options{OnConfirm: func(ev pathpicker.ConfirmEvent) { got = ev.Path }}})
			}, 780, 540)
			want := "/work/doc"
			switch action {
			case "dialog":
				st.OpenDialog()
				tt.Frame()
				if err := tt.Click("Clear filter"); err != nil {
					t.Fatal(err)
				}
				tt.Frame()
				p := centerOf(t, tt, ui.RoleListItem, "doc")
				browserPress(tt, p, 1)
				if err := tt.Click(`Select "doc"`); err != nil {
					t.Fatal(err)
				}
				if got != want {
					t.Fatalf("dialog confirmed %q", got)
				}
				got = ""
			case "backspace":
				focusOmnibar(t, tt)
				tt.Key(0, ui.KeyBackspace)
			case "parent":
				value.Set("/work/")
				want = "/work"
			default:
				value.Set(want)
			}
			tt.Frame()
			focusOmnibar(t, tt)
			tt.Key(0, ui.KeyEnter)
			if got != want {
				t.Fatalf("confirmed %q, want %q", got, want)
			}
		})
	}
}

func TestBrowseRelativeInputUsesResolvedDirectory(t *testing.T) {
	for _, value := range []string{"sub/a", "sub/", "../../other/"} {
		t.Run(value, func(t *testing.T) {
			st := pathpicker.NewState("/a/b/c")
			defer st.Close()
			var paths []string
			tt := newEnTester(t, func() {
				pathpicker.PathInput(ui.NewSignal(value), st, pathpicker.InputOptions{Options: pathpicker.Options{OnLoadDirectory: func(req pathpicker.LoadRequest) { paths = append(paths, req.Path) }}})
			}, 780, 540)
			st.OpenDialog()
			tt.Frame()
			if len(paths) != 2 || paths[1] != paths[0] {
				t.Fatalf("loads %v", paths)
			}
		})
	}
}

func TestInputSynchronousDirectoryJump(t *testing.T) {
	for _, action := range []string{"enter", "replace", "readonly", "unmount", "disable"} {
		t.Run(action, func(t *testing.T) {
			st := loadedWork(t, pathpicker.Entry{Name: "sub", IsDir: true})
			value, ro, show := ui.NewSignal("/work/sub"), ui.NewSignal(false), ui.NewSignal(true)
			var paths []string
			changes := 0
			disabled := ui.NewSignal(false)
			tt := newEnTester(t, func() {
				ui.Show(show, func() {
					pathpicker.PathInput(value, st, pathpicker.InputOptions{ReadOnly: ro.Get, OnChange: func(string) { changes++ }, Options: pathpicker.Options{Mode: pathpicker.ModeFile, OnLoadDirectory: func(req pathpicker.LoadRequest) {
						paths = append(paths, req.Path)
						if req.Path == "/work/sub" {
							switch action {
							case "replace":
								value.Set("/other/")
							case "readonly":
								ro.Set(true)
							case "unmount":
								show.Set(false)
							case "disable":
								disabled.Set(true)
							}
						}
						st.ApplyDirectoryResult(pathpicker.DirectoryResult{RequestID: req.RequestID, Path: req.Path, Entries: []pathpicker.Entry{{Name: "sub", IsDir: true}}})
					}}}).Disabled(disabled.Get)
				})
			}, 780, 540)
			focusOmnibar(t, tt)
			if action == "enter" || action == "replace" {
				tt.Key(0, ui.KeyEnter)
			} else {
				tt.Key(0, ui.KeyTab)
			}
			tt.Frame()
			want := "/work/sub"
			wantChanges := 0
			if action == "enter" {
				want += "/"
				wantChanges = 1
				if len(paths) != 1 {
					t.Errorf("loads %v", paths)
				}
			}
			if action == "replace" {
				want = "/other/"
			}
			if changes != wantChanges || value.Peek() != want {
				t.Errorf("changes=%d value=%q loads=%v", changes, value.Peek(), paths)
			}
			if action != "unmount" {
				ed, ok := tt.AccessByRole(ui.RoleComboBox, "")
				if !ok || ed.Value != want {
					t.Fatalf("editor=%q want %q", ed.Value, want)
				}
			}
		})
	}
}

func TestRowClickRequiresSameCompletedTarget(t *testing.T) {
	for _, kind := range []string{"draft", "browser", "completion"} {
		t.Run(kind, func(t *testing.T) {
			st := loadedWork(t, pathpicker.Entry{Name: "item", IsDir: kind != "draft"})
			value := ui.NewSignal("/work/")
			var got string
			tt := newEnTester(t, func() {
				opts := pathpicker.Options{Mode: pathpicker.ModeFile, OnConfirm: func(ev pathpicker.ConfirmEvent) { got = ev.Path }}
				if kind == "browser" {
					pathpicker.Browser(st, opts)
					return
				}
				if kind == "completion" {
					opts.Mode = pathpicker.ModeDirectory
				}
				pathpicker.PathInput(value, st, pathpicker.InputOptions{Options: opts})
			}, 780, 540)
			if kind == "draft" {
				st.OpenDialog()
				tt.Frame()
			} else if kind == "completion" {
				focusOmnibar(t, tt)
				tt.Frame()
			}
			p := centerOf(t, tt, ui.RoleListItem, "item")
			if kind == "browser" {
				browserPress(tt, p, 1)
				st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "/work", Entries: []pathpicker.Entry{{Name: "item"}}})
				tt.Frame()
			} else {
				tt.PressButton(p, 0, 1)
				tt.CancelPress()
			}
			browserPress(tt, p, 2)
			want := ""
			if kind == "completion" {
				want = "/work/item"
			}
			if got != want {
				t.Fatalf("confirmed %q, value %q", got, value.Peek())
			}
		})
	}
}

func TestCompletionHoverReentry(t *testing.T) {
	st := loadedWork(t, pathpicker.Entry{Name: "alpha", IsDir: true}, pathpicker.Entry{Name: "beta", IsDir: true})
	tt := newEnTester(t, func() { pathpicker.PathInput(ui.NewSignal("/work/"), st, pathpicker.InputOptions{}) }, 780, 540)
	focusOmnibar(t, tt)
	p := centerOf(t, tt, ui.RoleListItem, "alpha")
	tt.MoveTo(p)
	tt.Key(0, ui.KeyDown)
	if st.SelectedPath() != "/work/beta" {
		t.Fatalf("keyboard selected %q", st.SelectedPath())
	}
	tt.MoveTo(ui.Point{X: 2, Y: 530})
	tt.MoveTo(p)
	tt.Frame()
	if st.SelectedPath() != "/work/alpha" {
		t.Fatalf("hover selected %q", st.SelectedPath())
	}
}

func TestClearFilterOnlyClearsPressedText(t *testing.T) {
	st := loadedWork(t, pathpicker.Entry{Name: "backend", IsDir: true})
	tt := newEnTester(t, func() { pathpicker.Browser(st, pathpicker.Options{}) }, 780, 540)
	focusOmnibar(t, tt)
	tt.Type("ba")
	p := centerOf(t, tt, ui.RoleButton, "Clear filter")
	tt.PressButton(p, 0, 1)
	tt.Type("ck")
	tt.ReleaseButton(p, 0)
	if ed, _ := tt.AccessByRole(ui.RoleComboBox, ""); ed.Value != "/work/back" {
		t.Fatalf("editor %q", ed.Value)
	}
}

func TestCompletionVisibleSelection(t *testing.T) {
	for _, single := range []bool{false, true} {
		t.Run(fmt.Sprint(single), func(t *testing.T) {
			var entries []pathpicker.Entry
			for i := range 60 {
				entries = append(entries, pathpicker.Entry{Name: fmt.Sprintf("lib-%02d", i), IsDir: true})
			}
			st := loadedWork(t, entries...)
			width := ui.NewSignal(float32(540))
			tt := newEnTester(t, func() {
				ui.Column().Style(s.Width(width.Get)).Children(func() {
					opts := pathpicker.InputOptions{}
					if single {
						opts.MaxSuggestions = 1
						opts.Favorites = placesOf(pathpicker.Place{Label: "Quick", Path: "/other"})
					}
					pathpicker.PathInput(ui.NewSignal("/work/"), st, opts)
				})
			}, 810, 550)
			focusOmnibar(t, tt)
			name := "lib-00"
			if single {
				tt.Key(0, ui.KeyDown)
			} else {
				tt.Key(0, ui.KeyUp)
				tt.Frame()
				width.Set(560)
				name = "lib-59"
			}
			tt.Frame()
			tt.Frame()
			row, ok := tt.AccessByRole(ui.RoleListItem, name)
			if !ok || !row.Selected || row.Bounds.W == 0 || row.Offscreen || row.Bounds.H < 24 {
				t.Fatalf("selected=%q row=%+v", st.SelectedPath(), row)
			}
			if single {
				tt.Key(0, ui.KeyEnd)
				tt.Type("l")
				tt.Frame()
				list, ok := tt.AccessByRole(ui.RoleList, "/work")
				if !ok || list.Bounds.H < row.Bounds.H || list.Bounds.H >= 2*row.Bounds.H {
					t.Fatalf("filtered viewport height %v for one row of height %v", list.Bounds.H, row.Bounds.H)
				}
			}
		})
	}
}

func TestDeepHomeBreadcrumbs(t *testing.T) {
	home := strings.Repeat("/a", 130)
	st := pathpicker.NewState(home + "/work/project")
	defer st.Close()
	tt := newEnTester(t, func() { pathpicker.Browser(st, pathpicker.Options{HomePath: prop.Str(home)}) }, 780, 540)
	if !tt.HasExactText("~") || tt.HasExactText("a") {
		t.Fatalf("breadcrumbs %v", tt.Texts())
	}
}

func BenchmarkDirectoryCommonPrefix(b *testing.B) {
	for _, n := range []int{10000, 100000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			_, tt, _ := benchmarkDirectory(b, []string{"~/big"}, []string{"dir"}, n)
			focusOmnibar(b, tt)
			for i := 0; b.Loop(); i++ {
				if i%2 == 0 {
					tt.Type("d")
				} else {
					tt.Key(0, ui.KeyBackspace)
				}
				if tt.FrameRequested() {
					tt.Frame()
				}
			}
		})
	}
}

func BenchmarkSelectionMovement(b *testing.B) {
	_, tt, _ := benchmarkDirectory(b, []string{"~/big"}, []string{"dir"}, 10000)
	focusOmnibar(b, tt)
	tt.Type("d")
	tt.Frame()
	for i := 0; b.Loop(); i++ {
		if i%2 == 0 {
			tt.Key(0, ui.KeyDown)
		} else {
			tt.Key(0, ui.KeyUp)
		}
		tt.Frame()
	}
}

func TestFileCompletionRechecksExactNameAfterEdit(t *testing.T) {
	st := loadedWork(t, pathpicker.Entry{Name: "app.go"}, pathpicker.Entry{Name: "app.go.bak"})
	value := ui.NewSignal("/work/app.go.")
	var got string
	tt := newEnTester(t, func() {
		pathpicker.PathInput(value, st, pathpicker.InputOptions{Options: pathpicker.Options{Mode: pathpicker.ModeFile, OnConfirm: func(ev pathpicker.ConfirmEvent) { got = ev.Path }}})
	}, 780, 540)
	focusOmnibar(t, tt)
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyEnter)
	if got != "/work/app.go" {
		t.Fatalf("confirmed %q", got)
	}
}

func TestInputHighlightDoesNotReadDialogMetadata(t *testing.T) {
	st := loadedWork(t, pathpicker.Entry{Name: "alpha", IsDir: true}, pathpicker.Entry{Name: "beta", IsDir: true})
	var titles, recent int
	tt := newEnTester(t, func() {
		pathpicker.PathInput(ui.NewSignal("/work/"), st, pathpicker.InputOptions{DialogTitle: func() string { titles++; return "Browse folders" }, Options: pathpicker.Options{Recent: func() []pathpicker.Place { recent++; return nil }}})
	}, 780, 540)
	focusOmnibar(t, tt)
	titles, recent = 0, 0
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if titles != 0 || recent != 0 {
		t.Fatalf("title reads %d recent reads %d", titles, recent)
	}
}

func TestClearingAutomaticFilterRestoresDirectoryTarget(t *testing.T) {
	st := loadedWork(t, pathpicker.Entry{Name: "child", IsDir: true})
	var got string
	tt := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{OnConfirm: func(ev pathpicker.ConfirmEvent) { got = ev.Path }})
	}, 780, 540)
	focusOmnibar(t, tt)
	tt.Type("c")
	if row, ok := tt.AccessByRole(ui.RoleListItem, "child"); !ok || !row.Selected || st.SelectedPath() != "/work/child" {
		t.Fatal("missing automatic match")
	}
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleListItem, "child"); !ok || row.Selected || st.SelectedPath() != "/work" {
		t.Fatalf("stale highlight %q", st.SelectedPath())
	}
	tt.Key(0, ui.KeyEnter)
	if got != "/work" {
		t.Fatalf("confirmed %q after clearing the filter", got)
	}
}

func TestPendingPathLabel(t *testing.T) {
	for _, kind := range []string{"input", "browser", "dialog"} {
		t.Run(kind, func(t *testing.T) {
			st := loadedWork(t)
			var source *ui.AsyncSource[string]
			tt := newEnTester(t, func() {
				label, supply := ui.NewAsyncSource[string]()
				source = supply
				opts := pathpicker.Options{Title: label.Get}
				switch kind {
				case "input":
					pathpicker.PathInput(ui.NewSignal("/work/"), st, pathpicker.InputOptions{Label: label.Get})
				case "browser":
					pathpicker.Browser(st, opts)
				case "dialog":
					pathpicker.PathPickerDialog(ui.NewSignal(true), st, pathpicker.DialogOptions{Options: opts})
				}
			}, 780, 540)
			source.Resolve("Choose path")
			tt.Frame()
			if _, ok := tt.AccessNamed("Choose path"); !ok && !tt.HasText("Choose path") {
				t.Fatal("missing resolved label")
			}
		})
	}
}

func TestFavoriteReleaseAfterHostUpdate(t *testing.T) {
	st := loadedWork(t, pathpicker.Entry{Name: "docs", IsDir: true})
	fav := ui.NewSignal(false)
	var calls []bool
	h := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{
			Favorites: func() []pathpicker.Place {
				if fav.Get() {
					return []pathpicker.Place{{Path: "/work/docs"}}
				}
				return nil
			},
			OnToggleFavorite: func(_ string, on bool) {
				calls = append(calls, on)
				fav.Set(on)
			},
		})
	}, 840, 620)
	h.ClickAt(centerOf(t, h, ui.RoleListItem, "docs"))
	star := centerOf(t, h, ui.RoleButton, "Add to favorites docs")
	h.PressButton(star, 0, 1)
	fav.Set(true)
	h.Frame()
	if star != centerOf(t, h, ui.RoleButton, "Remove from favorites docs") {
		t.Fatal("star moved during press")
	}
	h.ReleaseButton(star, 0)
	if len(calls) != 0 {
		t.Fatalf("host already added favorite, got %v", calls)
	}
	h.ClickAt(star)
	h.ClickAt(star)
	if len(calls) != 2 || calls[0] || !calls[1] {
		t.Fatalf("fresh clicks: got %v, want [false true]", calls)
	}
}

func TestFavoriteReleaseAfterWindowsCaseChange(t *testing.T) {
	const dir = `C:\work`
	st := pathpicker.NewState(dir)
	defer st.Close()
	load := func(name string) {
		t.Helper()
		if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: dir, Entries: []pathpicker.Entry{{Name: name, IsDir: true}}}) {
			t.Fatal("directory update rejected")
		}
	}
	load("docs")
	var added []string
	h := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{
			PathStyle: pathpicker.PathStyleWindows,
			OnToggleFavorite: func(path string, on bool) {
				if on {
					added = append(added, path)
				}
			},
		})
	}, 840, 620)
	h.ClickAt(centerOf(t, h, ui.RoleListItem, "docs"))
	star := centerOf(t, h, ui.RoleButton, "Add to favorites docs")
	h.PressButton(star, 0, 1)
	load("Docs")
	h.Frame()
	h.ReleaseButton(star, 0)
	if len(added) != 1 || added[0] != `C:\work\Docs` {
		t.Fatalf("added %q after a case-only refresh", added)
	}
}
