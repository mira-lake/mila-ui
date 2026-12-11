package tabs_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

func TestTabsCloseCallbackRevalidatesLiveItems(t *testing.T) {
	for _, trigger := range []string{"click", "delete"} {
		for _, mutation := range []string{"swap", "remove", "disable", "unclosable"} {
			t.Run(trigger+"/"+mutation, func(t *testing.T) {
				items := []tabs.Item{
					{ID: "alpha", Label: "Alpha", Closable: true},
					{ID: "beta", Label: "Beta", Closable: true},
				}
				selected := "alpha"
				var closed []string
				arm := false
				tt := ui.NewTester(func(c *ui.Context) {
					tabs.Tabs(c, &selected, items, tabs.Options{
						ReduceMotion: true,
						OnClose: func(id string) {
							closed = append(closed, id)
						},
					})
					if arm {
						arm = false
						switch mutation {
						case "swap":
							items[0], items[1] = items[1], items[0]
						case "remove":
							items[0] = tabs.Item{ID: "gamma", Label: "Gamma", Closable: true}
						case "disable":
							items[0].Disabled = true
						case "unclosable":
							items[0].Closable = false
						}
					}
				}, 480, 200)
				tt.SetLocale("en")
				tt.Frame()

				if trigger == "click" {
					btn, ok := tt.AccessByRole(ui.RoleButton, "Close Alpha")
					if !ok {
						t.Fatal("missing Close Alpha button")
					}
					x, y := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
					tt.Press(x, y)
					arm = true
					tt.Release(x, y)
				} else {
					tt.Key(0, ui.KeyTab)
					if !tt.Focused("Alpha") {
						t.Fatal("Alpha tab did not receive focus")
					}
					arm = true
					tt.Key(0, ui.KeyDelete)
				}

				switch mutation {
				case "swap":
					if !slices.Equal(closed, []string{"alpha"}) {
						t.Fatalf("swap closed %v, want [alpha]", closed)
					}
				case "remove", "disable", "unclosable":
					if len(closed) != 0 {
						t.Fatalf("%s unexpectedly closed %v", mutation, closed)
					}
				}
			})
		}
	}
}

func TestTabsKeyboardReorderRevalidatesLiveItems(t *testing.T) {
	for _, mutation := range []string{"swap-to-end", "remove", "disable"} {
		t.Run(mutation, func(t *testing.T) {
			items := []tabs.Item{
				{ID: "alpha", Label: "Alpha"},
				{ID: "beta", Label: "Beta"},
			}
			selected := "alpha"
			var moves []string
			arm := false
			tt := ui.NewTester(func(c *ui.Context) {
				tabs.Tabs(c, &selected, items, tabs.Options{
					Variant:      tabs.Deck,
					ReduceMotion: true,
					OnReorder: func(id string, to int) {
						moves = append(moves, id)
					},
				})
				if arm {
					arm = false
					switch mutation {
					case "swap-to-end":
						// Alpha is now already at the right edge (index 1); Alt+Shift+Right must be a no-op.
						items[0], items[1] = items[1], items[0]
					case "remove":
						items[0] = tabs.Item{ID: "gamma", Label: "Gamma"}
					case "disable":
						items[0].Disabled = true
					}
				}
			}, 480, 200)
			tt.Frame()
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Alpha") {
				t.Fatal("Alpha tab did not receive focus")
			}

			arm = true
			tt.Key(ui.Alt|ui.Shift, ui.KeyRight)
			if len(moves) != 0 {
				t.Fatalf("%s unexpectedly emitted OnReorder: %v", mutation, moves)
			}
		})
	}
}

func TestTabsSearchDeferredCallbacksRevalidateLiveItems(t *testing.T) {
	for _, action := range []string{"select-click", "enter", "close-click"} {
		for _, mutation := range []string{"swap", "remove", "disable", "query-mismatch", "unclosable"} {
			if mutation == "unclosable" && action != "close-click" {
				continue
			}
			t.Run(action+"/"+mutation, func(t *testing.T) {
				items := []tabs.Item{
					{ID: "alpha", Label: "Alpha Report", Closable: true},
					{ID: "beta", Label: "Beta Notes", Closable: true},
				}
				selected := "beta"
				var activated, closed []string
				arm := false
				tt := ui.NewTester(func(c *ui.Context) {
					tabs.Tabs(c, &selected, items, tabs.Options{
						Overflow:     tabs.TabOverflowCompress,
						ReduceMotion: true,
						OnSelect:     func(id string) { activated = append(activated, id) },
						OnClose:      func(id string) { closed = append(closed, id) },
						Search:       &tabs.TabSearchOptions{Label: "Search tabs"},
					})
					if arm {
						arm = false
						switch mutation {
						case "swap":
							items[0], items[1] = items[1], items[0]
						case "remove":
							items[0] = tabs.Item{ID: "gamma", Label: "Gamma", Closable: true}
						case "disable":
							items[0].Disabled = true
						case "query-mismatch":
							items[0].Label = "Zebra"
						case "unclosable":
							items[0].Closable = false
						}
					}
				}, 700, 420)
				tt.SetLocale("en")
				tt.Frame()

				trigger, ok := tt.AccessByRole(ui.RoleButton, "Search tabs")
				if !ok {
					t.Fatal("missing Search tabs trigger")
				}
				clickAccess(tt, trigger)
				tt.Frame()
				tt.Type("alpha")
				tt.Frame()

				dlg, ok := tt.AccessByRole(ui.RoleDialog, "Search tabs")
				if !ok {
					t.Fatal("search dialog not open")
				}

				switch action {
				case "select-click":
					row, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Alpha Report")
					if !ok {
						t.Fatal("missing Alpha Report row")
					}
					x, y := row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2
					tt.Press(x, y)
					arm = true
					tt.Release(x, y)
				case "enter":
					arm = true
					tt.Key(0, ui.KeyEnter)
				case "close-click":
					btn, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Close Alpha Report")
					if !ok {
						t.Fatal("missing Close Alpha Report button")
					}
					x, y := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2
					tt.Press(x, y)
					arm = true
					tt.Release(x, y)
				}

				switch mutation {
				case "swap":
					if action == "close-click" {
						if !slices.Equal(closed, []string{"alpha"}) {
							t.Fatalf("swap close-click closed %v, want [alpha]", closed)
						}
					} else {
						if selected != "alpha" || !slices.Equal(activated, []string{"alpha"}) {
							t.Fatalf("swap %s selected=%q activated=%v, want alpha [alpha]", action, selected, activated)
						}
					}
				default:
					if len(activated) != 0 || len(closed) != 0 || selected != "beta" {
						t.Fatalf("%s/%s unexpectedly mutated state: selected=%q activated=%v closed=%v", action, mutation, selected, activated, closed)
					}
				}
			})
		}
	}
}

func TestTabsSearchRecentRestoreRevalidatesLiveSearchOptions(t *testing.T) {
	for _, action := range []string{"click", "enter"} {
		for _, mutation := range []string{"replace-list", "clear-handler", "swap-handler"} {
			t.Run(action+"/"+mutation, func(t *testing.T) {
				var oldCalls, newCalls []string
				searchOpts := &tabs.TabSearchOptions{
					Label: "Search tabs",
					RecentlyClosed: []tabs.TabSearchEntry{
						{ID: "old-1", Label: "Archived Alpha", Subtitle: "archive/alpha"},
					},
					OnRestoreClosed: func(id string) {
						oldCalls = append(oldCalls, id)
					},
				}
				selected := ""
				arm := false
				tt := ui.NewTester(func(c *ui.Context) {
					tabs.Tabs(c, &selected, nil, tabs.Options{
						Overflow:     tabs.TabOverflowCompress,
						ReduceMotion: true,
						Search:       searchOpts,
					})
					if arm {
						arm = false
						switch mutation {
						case "replace-list":
							// Replace RecentlyClosed slice header on the live TabSearchOptions after build.
							searchOpts.RecentlyClosed = []tabs.TabSearchEntry{
								{ID: "live-2", Label: "Fresh Workspace Tab", Subtitle: "new/live"},
							}
						case "clear-handler":
							searchOpts.OnRestoreClosed = nil
						case "swap-handler":
							searchOpts.OnRestoreClosed = func(id string) {
								newCalls = append(newCalls, id)
							}
						}
					}
				}, 640, 380)
				tt.SetLocale("en")
				tt.Frame()

				trigger, ok := tt.AccessByRole(ui.RoleButton, "Search tabs")
				if !ok {
					t.Fatal("missing Search tabs trigger")
				}
				clickAccess(tt, trigger)
				tt.Frame()

				dlg, ok := tt.AccessByRole(ui.RoleDialog, "Search tabs")
				if !ok {
					t.Fatal("search dialog not open")
				}

				if action == "click" {
					row, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Archived Alpha")
					if !ok {
						t.Fatal("missing Archived Alpha recent row")
					}
					x, y := row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2
					tt.Press(x, y)
					arm = true
					tt.Release(x, y)
				} else {
					arm = true
					tt.Key(0, ui.KeyEnter)
				}

				switch mutation {
				case "replace-list":
					if action == "click" {
						if len(oldCalls) != 0 {
							t.Fatalf("click restored removed entry from stale list: %v", oldCalls)
						}
					} else {
						if !slices.Equal(oldCalls, []string{"live-2"}) {
							t.Fatalf("enter on replaced live list restored %v, want [live-2]", oldCalls)
						}
					}
				case "clear-handler":
					if len(oldCalls) != 0 {
						t.Fatalf("cleared OnRestoreClosed still invoked old handler: %v", oldCalls)
					}
				case "swap-handler":
					if len(oldCalls) != 0 || !slices.Equal(newCalls, []string{"old-1"}) {
						t.Fatalf("swapped handler calls old=%v new=%v, want old=[] new=[old-1]", oldCalls, newCalls)
					}
				}
			})
		}
	}
}

func TestTabsSearchEmptyIDRecentlyClosedRestoresOnClickAndEnter(t *testing.T) {
	for _, action := range []string{"click", "enter"} {
		t.Run(action, func(t *testing.T) {
			var restored []string
			selected := ""
			tt := ui.NewTester(func(c *ui.Context) {
				tabs.Tabs(c, &selected, nil, tabs.Options{
					Overflow:     tabs.TabOverflowCompress,
					ReduceMotion: true,
					Search: &tabs.TabSearchOptions{
						Label: "Search tabs",
						RecentlyClosed: []tabs.TabSearchEntry{
							{ID: "", Label: "Untitled Scratchpad", Subtitle: "scratch"},
						},
						OnRestoreClosed: func(id string) {
							restored = append(restored, id)
						},
					},
				})
			}, 640, 380)
			tt.SetLocale("en")
			tt.Frame()

			trigger, ok := tt.AccessByRole(ui.RoleButton, "Search tabs")
			if !ok {
				t.Fatal("missing Search tabs trigger")
			}
			clickAccess(tt, trigger)
			tt.Frame()

			dlg, ok := tt.AccessByRole(ui.RoleDialog, "Search tabs")
			if !ok {
				t.Fatal("search dialog not open")
			}

			if action == "click" {
				row, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Untitled Scratchpad")
				if !ok || row.Disabled {
					t.Fatalf("expected enabled Untitled Scratchpad row: ok=%v info=%+v", ok, row)
				}
				clickAccess(tt, row)
			} else {
				tt.Key(0, ui.KeyEnter)
			}
			tt.Frame()

			if !slices.Equal(restored, []string{""}) {
				t.Fatalf("%s on empty-ID recent entry restored %v, want [\"\"]", action, restored)
			}
			if _, ok := tt.AccessByRole(ui.RoleDialog, "Search tabs"); ok {
				t.Fatalf("popover remained open after %s restore of empty-ID recent entry", action)
			}
		})
	}
}

func TestTabsSearchRecentRowDisabledWithoutRestoreCallback(t *testing.T) {
	selected := "a"
	tt := ui.NewTester(func(c *ui.Context) {
		tabs.Tabs(c, &selected, []tabs.Item{{ID: "a", Label: "Alpha"}}, tabs.Options{
			Overflow:     tabs.TabOverflowCompress,
			ReduceMotion: true,
			Search: &tabs.TabSearchOptions{
				Label: "Search tabs",
				RecentlyClosed: []tabs.TabSearchEntry{
					{ID: "old-1", Label: "Archived Doc", Subtitle: "docs/archive.md"},
				},
			},
		})
	}, 640, 380)
	tt.SetLocale("en")
	tt.Frame()

	trigger, ok := tt.AccessByRole(ui.RoleButton, "Search tabs")
	if !ok {
		t.Fatal("missing Search tabs trigger")
	}
	clickAccess(tt, trigger)
	tt.Frame()

	dlg, ok := tt.AccessByRole(ui.RoleDialog, "Search tabs")
	if !ok {
		t.Fatal("search dialog not open")
	}
	row, ok := accessInRect(tt, dlg.Bounds, ui.RoleButton, "Archived Doc")
	if !ok {
		t.Fatal("missing Archived Doc recent row")
	}
	if !row.Disabled {
		t.Fatalf("recent row without OnRestoreClosed must be disabled in access tree: %+v", row)
	}
	clickAccess(tt, row)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Search tabs"); !ok {
		t.Fatal("clicking disabled recent row without OnRestoreClosed dismissed popover")
	}
}
