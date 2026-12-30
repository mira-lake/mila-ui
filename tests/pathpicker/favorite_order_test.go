package pathpicker_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/pathpicker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestFavoriteStaysUnderPointer(t *testing.T) {
	for _, surface := range []string{"browser", "dialog", "compact", "rtl", "narrow"} {
		t.Run(surface, func(t *testing.T) {
			st := loadedWork(t, pathpicker.Entry{Name: "alpha", IsDir: true}, pathpicker.Entry{Name: "beta", IsDir: true}, pathpicker.Entry{Name: "omega", IsDir: true})
			value, open := ui.NewSignal("/work/"), ui.NewSignal(true)
			fav := ui.NewSignal("")
			var calls []string
			opts := pathpicker.Options{
				Favorites: func() []pathpicker.Place {
					if p := fav.Get(); p != "" {
						return []pathpicker.Place{{Label: "Saved", Path: p}}
					}
					return nil
				},
				OnToggleFavorite: func(path string, on bool) {
					calls = append(calls, fmt.Sprintf("%s=%t", path, on))
					if on {
						fav.Set(path)
					} else {
						fav.Set("")
					}
				},
			}
			if surface == "narrow" {
				opts.Width = 440
			}
			h := newEnTester(t, func() {
				switch surface {
				case "dialog":
					pathpicker.PathPickerDialog(open, st, pathpicker.DialogOptions{Options: opts})
				case "compact":
					pathpicker.PathInput(value, st, pathpicker.InputOptions{Options: opts})
				default:
					pathpicker.Browser(st, opts)
				}
			}, 820, 600)
			if surface == "rtl" {
				h.SetDirection(ui.RightToLeft)
			}
			focusOmnibar(t, h)
			h.Key(0, ui.KeyDown)
			star := func(name string) ui.Point {
				t.Helper()
				h.MoveTo(centerOf(t, h, ui.RoleListItem, name))
				h.Frame()
				return centerOf(t, h, ui.RoleButton, "Add to favorites "+name)
			}
			p := star("omega")
			selected := st.SelectedPath()
			row, _ := h.AccessByRole(ui.RoleListItem, "omega")
			h.ClickAt(p)
			h.Frame()
			after, ok := h.AccessByRole(ui.RoleListItem, "omega")
			if !ok || after.Bounds != row.Bounds || after.ID != row.ID || st.SelectedPath() != selected {
				t.Errorf("row moved %v -> %v, selection %q -> %q", row.Bounds, after.Bounds, selected, st.SelectedPath())
			}
			if ed, _ := h.AccessByRole(ui.RoleComboBox, ""); !ed.Focused || after.Selected != row.Selected {
				t.Error("favorite changed keyboard focus or highlight")
			}
			if b, ok := h.AccessByRole(ui.RoleButton, "Remove from favorites omega"); !ok || !b.Selected || b.Bounds.Center() != p || b.Description != "Remove from favorites" {
				t.Errorf("updated star %+v", b)
			}
			if _, ok := h.AccessByRole(ui.RoleTooltip, "Remove from favorites"); !ok {
				t.Error("hovered star did not show updated tip")
			}
			if _, ok := h.AccessByRole(ui.RoleButton, "Saved"); !ok {
				t.Error("favorite missing from places")
			}
			h.PressButton(p, 0, 2)
			h.ReleaseButton(p, 0)
			if !slices.Equal(calls, []string{"/work/omega=true", "/work/omega=false"}) {
				t.Fatalf("calls %v", calls)
			}
			if b, ok := h.AccessByRole(ui.RoleButton, "Add to favorites omega"); !ok || b.Selected || b.Bounds.Center() != p {
				t.Fatalf("star not restored: %+v", b)
			}
			if _, ok := h.AccessByRole(ui.RoleTooltip, "Add to favorites"); !ok {
				t.Error("tip not restored after removing favorite")
			}
			if _, ok := h.AccessByRole(ui.RoleButton, "Saved"); ok {
				t.Error("removed favorite still in places")
			}
			next := star("beta")
			if _, ok := h.AccessByRole(ui.RoleTooltip, "Add to favorites"); ok {
				t.Error("tip stayed open after pointer left the star")
			}
			h.ClickAt(next)
			h.ClickAt(star("omega"))
			if !slices.Equal(calls[2:], []string{"/work/beta=true", "/work/omega=true"}) {
				t.Fatalf("rapid clicks: %v", calls)
			}
			if surface == "browser" {
				h.SetLocale("zh-Hans")
				h.Frame()
				if _, ok := h.AccessByRole(ui.RoleTooltip, "从收藏夹移除"); !ok {
					t.Fatal("missing localized removal tip")
				}
			}
			if surface == "dialog" {
				open.Set(false)
				h.Frame()
				open.Set(true)
				h.Frame()
			} else if surface == "compact" {
				h.Key(0, ui.KeyEscape)
				h.Key(0, ui.KeyDown)
			} else {
				return
			}
			if centerOf(t, h, ui.RoleListItem, "omega").Y >= centerOf(t, h, ui.RoleListItem, "alpha").Y {
				t.Fatal("reopening did not rerank favorites")
			}
		})
	}
}

func TestFavoriteOrderAcrossHostUpdates(t *testing.T) {
	fs := newFakeFS()
	const dir = "C:\\work"
	fs.dirs[dir] = []pathpicker.Entry{{Name: "alpha", IsDir: true}, {Name: "omega", IsDir: true}}
	st := pathpicker.NewState(dir)
	defer st.Close()
	fav := ui.NewSignal(false)
	load := fs.load(st)
	var requested bool
	h := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{HomePath: prop.Str(dir), OnLoadDirectory: load,
			Favorites: func() []pathpicker.Place {
				if fav.Get() {
					return []pathpicker.Place{{Path: "c:/WORK/OMEGA"}}
				}
				return nil
			},
			OnToggleFavorite: func(_ string, on bool) { requested = on },
		})
	}, 820, 600)
	assertOrder := func(first, second string) {
		t.Helper()
		h.Frame()
		if centerOf(t, h, ui.RoleListItem, first).Y >= centerOf(t, h, ui.RoleListItem, second).Y {
			t.Errorf("want %q before %q: %v", first, second, h.Texts())
		}
	}
	h.MoveTo(centerOf(t, h, ui.RoleListItem, "omega"))
	h.Frame()
	p := centerOf(t, h, ui.RoleButton, "Add to favorites omega")
	h.ClickAt(p)
	if !requested {
		t.Fatal("missing request")
	}
	assertOrder("alpha", "omega")
	fav.Set(true)
	assertOrder("alpha", "omega")
	if _, ok := h.AccessByRole(ui.RoleButton, "Remove from favorites omega"); !ok {
		t.Fatal("missing asynchronous update")
	}
	fav.Set(false)
	assertOrder("alpha", "omega")
	if centerOf(t, h, ui.RoleButton, "Add to favorites omega") != p {
		t.Fatal("rejection moved star")
	}
	reload := func(entries ...pathpicker.Entry) {
		t.Helper()
		fs.dirs[dir] = entries
		if !st.ApplyDirectoryResult(pathpicker.DirectoryResult{Path: "c:/WORK", Entries: entries}) {
			t.Fatal("update rejected")
		}
		h.Frame()
	}
	a, z := fs.dirs[dir][0], fs.dirs[dir][1]
	z.Favorite = true
	reload(a, z)
	assertOrder("alpha", "omega")
	if _, ok := h.AccessByRole(ui.RoleButton, "Remove from favorites omega"); !ok {
		t.Fatal("missing entry update")
	}
	z.Name = "OMEGA"
	reload(z, pathpicker.Entry{Name: "beta", IsDir: true, Favorite: true}, a)
	assertOrder("beta", "alpha")
	assertOrder("alpha", "OMEGA")
	reload(z, a)
	focusOmnibar(t, h)
	h.Key(0, ui.KeyEnd)
	h.Type("om")
	h.Key(0, ui.KeyBackspace)
	h.Key(0, ui.KeyBackspace)
	assertOrder("alpha", "OMEGA")
	if err := h.Click("Refresh directory"); err != nil {
		t.Fatal(err)
	}
	assertOrder("OMEGA", "alpha")
	z.Favorite = false
	reload(z, a)
	assertOrder("OMEGA", "alpha")
	st.Navigate("C:\\other", load)
	h.Frame()
	st.Navigate(dir, load)
	assertOrder("alpha", "OMEGA")
}

func TestFavoriteKeepsScrolledListing(t *testing.T) {
	entries := make([]pathpicker.Entry, 2000)
	for i := range entries {
		entries[i] = pathpicker.Entry{Name: fmt.Sprintf("dir-%04d", i), IsDir: true}
	}
	st := loadedWork(t, entries...)
	fav := ui.NewSignal("")
	h := newEnTester(t, func() {
		pathpicker.Browser(st, pathpicker.Options{HomePath: prop.Str("/work"), Favorites: func() []pathpicker.Place {
			if path := fav.Get(); path != "" {
				return []pathpicker.Place{{Path: path}}
			}
			return nil
		}, OnToggleFavorite: func(p string, _ bool) { fav.Set(p) }})
	}, 820, 600)
	list, _ := h.AccessByRole(ui.RoleList, "/work")
	h.Scroll(list.Bounds.Center(), 0, 36000)
	h.Frame()
	p := list.Bounds.Center()
	h.MoveTo(p)
	h.Frame()
	for _, row := range h.AccessAll() {
		if row.Role != ui.RoleListItem || p.Y < row.Bounds.Y || p.Y >= row.Bounds.Y+row.Bounds.H {
			continue
		}
		if row.Name < "dir-0900" || row.Name > "dir-1100" {
			t.Fatalf("not scrolled: %q", row.Name)
		}
		star := centerOf(t, h, ui.RoleButton, "Add to favorites "+row.Name)
		h.ClickAt(star)
		h.Frame()
		if after, ok := h.AccessByRole(ui.RoleListItem, row.Name); !ok || after.ID != row.ID || after.Bounds != row.Bounds || centerOf(t, h, ui.RoleButton, "Remove from favorites "+row.Name) != star {
			t.Fatalf("row %q moved or remounted", row.Name)
		}
		return
	}
	t.Fatal("missing middle row")
}

func TestFavoriteTipAndKeyboard(t *testing.T) {
	for _, action := range []string{"down", "up", "dialog", "browser help", "dialog help", "compact help"} {
		t.Run(action, func(t *testing.T) {
			entries := []pathpicker.Entry{{Name: "alpha", IsDir: true}, {Name: "beta", IsDir: true}, {Name: "omega", IsDir: true}}
			if action == "browser help" || action == "dialog help" {
				for i := range 6 {
					entries = append(entries, pathpicker.Entry{Name: fmt.Sprintf("dir%d", i), IsDir: true})
				}
			}
			st := loadedWork(t, entries...)
			open, fav := ui.NewSignal(true), ui.NewSignal(false)
			value := ui.NewSignal("/work/")
			var confirmed string
			o := pathpicker.Options{
				Favorites: func() []pathpicker.Place {
					if fav.Get() {
						return []pathpicker.Place{{Path: "/work/omega"}}
					}
					return nil
				},
				OnToggleFavorite: func(_ string, on bool) { fav.Set(on) },
				OnConfirm:        func(e pathpicker.ConfirmEvent) { confirmed = e.Path },
			}
			h := newEnTester(t, func() {
				switch action {
				case "dialog", "dialog help":
					pathpicker.PathPickerDialog(open, st, pathpicker.DialogOptions{Options: o})
				case "browser help":
					pathpicker.Browser(st, o)
				default:
					pathpicker.PathInput(value, st, pathpicker.InputOptions{Options: o})
				}
			}, 820, 600)
			focusOmnibar(t, h)
			h.MoveTo(centerOf(t, h, ui.RoleListItem, "omega"))
			h.Frame()
			h.ClickAt(centerOf(t, h, ui.RoleButton, "Add to favorites omega"))
			h.Frame()
			tip := func() bool {
				_, ok := h.AccessByRole(ui.RoleTooltip, "Remove from favorites")
				return ok
			}
			if !tip() {
				t.Fatal("missing post-click tip")
			}
			if action == "browser help" || action == "dialog help" || action == "compact help" {
				h.Key(0, ui.KeyF1)
				if !h.HasText("Move selection") || tip() {
					t.Errorf("help=%v tip=%v", h.HasText("Move selection"), tip())
				}
				h.Key(0, ui.KeyEscape)
				if h.HasText("Move selection") || tip() || !open.Peek() {
					t.Fatalf("unexpected layers after closing help: %v", h.Texts())
				}
				return
			}
			if action == "up" {
				h.Key(0, ui.KeyDown)
			}
			h.Key(0, ui.KeyEscape)
			if action == "dialog" {
				if open.Peek() || tip() {
					t.Fatal("one Escape must dismiss dialog and tip")
				}
				return
			}
			if ed, _ := h.AccessByRole(ui.RoleComboBox, ""); ed.Expanded || tip() {
				t.Fatal("one Escape must dismiss completion and tip")
			}
			key, want := ui.KeyDown, "omega"
			if action == "up" {
				h.MoveTo(ui.Point{X: 5, Y: 5})
				key, want = ui.KeyUp, "beta"
			}
			h.Key(0, key)
			if row, ok := h.AccessByRole(ui.RoleListItem, want); !ok || !row.Selected {
				t.Errorf("want %s highlighted, selected %s", want, st.SelectedPath())
			}
			h.Key(0, ui.KeyEnter)
			if confirmed != "/work/"+want {
				t.Fatalf("confirmed %q, want %q", confirmed, want)
			}
		})
	}
}
