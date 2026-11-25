package commandpalette_test

import (
	"fmt"
	"runtime"
	"testing"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
)

func TestSearchFieldsAndLiveReplacement(t *testing.T) {
	for _, query := range []string{" ALPHA\tBeTa\nGAMMA delta DOC-42 ", "中文 beta"} {
		t.Run(query, func(t *testing.T) {
			s := commandpalette.State{Open: true, Query: query}
			items := []commandpalette.Item{
				{ID: "alpha", Label: "中文 Beta", Detail: "Gamma", Keywords: "Delta", Meta: "DOC-42"},
				{ID: "other", Label: "Beta"},
			}
			var chosen []string
			tt := ui.NewTester(func(c *ui.Context) {
				commandpalette.Palette(c, &s, items, commandpalette.Options{Title: "Commands", OnChoose: func(id string) {
					if s.Open {
						t.Error("callback preceded dismissal")
					}
					chosen = append(chosen, id)
				}})
			}, 600, 500)
			if _, ok := tt.AccessByRole(ui.RoleOption, "中文 Beta"); !ok {
				t.Fatal("searched fields did not match")
			}
			if _, ok := tt.AccessByRole(ui.RoleOption, "Beta"); ok {
				t.Fatal("query words did not AND")
			}
			// Mutating the existing backing array must take effect without an identity change.
			items[0].Meta = "removed"
			items[0].Label = "Replaced"
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if len(chosen) != 0 {
				t.Fatal("stale result invoked")
			}
			s.Query = "replaced"
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if len(chosen) != 1 || chosen[0] != "alpha" {
				t.Fatalf("replacement choice: %v", chosen)
			}
		})
	}
}

func TestSameQueryTracksEditedSearchFields(t *testing.T) {
	fields := map[string]func(*commandpalette.Item, string){
		"id":       func(i *commandpalette.Item, v string) { i.ID = v },
		"label":    func(i *commandpalette.Item, v string) { i.Label = v },
		"detail":   func(i *commandpalette.Item, v string) { i.Detail = v },
		"keywords": func(i *commandpalette.Item, v string) { i.Keywords = v },
		"meta":     func(i *commandpalette.Item, v string) { i.Meta = v },
	}
	for field, set := range fields {
		t.Run(field, func(t *testing.T) {
			s := commandpalette.State{Open: true, Query: "café"}
			items := []commandpalette.Item{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}
			set(&items[0], "CAFÉ 1")
			var chosen []string
			tt := ui.NewTester(func(c *ui.Context) {
				commandpalette.Palette(c, &s, items, commandpalette.Options{OnChoose: func(id string) { chosen = append(chosen, id) }})
			}, 600, 500)
			if first, ok := tt.AccessByRole(ui.RoleOption, items[0].Label); !ok || !first.Selected {
				t.Fatal("initial match was not selected")
			}
			set(&items[0], "Retired")
			set(&items[1], "CAFÉ 2")
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleOption, items[0].Label); ok {
				t.Fatal("edited nonmatching item remained visible")
			}
			if next, ok := tt.AccessByRole(ui.RoleOption, items[1].Label); !ok || !next.Selected {
				t.Fatal("new match was not selected")
			}
			tt.Key(0, ui.KeyEnter)
			if s.Open || len(chosen) != 1 || chosen[0] != items[1].ID {
				t.Fatalf("after editing %s: open=%t choices=%v", field, s.Open, chosen)
			}
		})
	}
}

func TestHostResultsReadCurrentItemsAndAction(t *testing.T) {
	s := commandpalette.State{Open: true, Query: "unrelated"}
	items := []commandpalette.Item{
		{ID: "a", Label: "First", Group: "Actions", Shortcut: []string{"F2"}},
		{ID: "b", Label: "Second", Group: "Actions"},
	}
	o := commandpalette.Options{Title: "Commands", HostFiltered: true, OnChoose: func(id string) {
		t.Errorf("retired handler received %q", id)
	}}
	tt := ui.NewTester(func(c *ui.Context) { commandpalette.Palette(c, &s, items, o) }, 640, 500)
	if !tt.HasText("F2") || !tt.HasText("Actions") {
		t.Fatal("initial shortcut or heading missing")
	}
	// A host may supply a fresh slice with the same result membership.
	items = append([]commandpalette.Item(nil), items...)
	items[0].Shortcut = []string{"F6"}
	tt.Frame()
	if !tt.HasText("F6") || tt.HasText("F2") {
		t.Fatal("shortcut read from previous catalog")
	}
	items[0].Shortcut[0] = "F8"
	tt.Frame()
	if !tt.HasText("F8") || tt.HasText("F6") {
		t.Fatal("in-place shortcut edit did not reach the keycap")
	}
	items[0].Label, items[0].Detail, items[0].Meta = "Renamed", "New detail", "DOC-7"
	items[0].Disabled = true
	tt.Frame()
	first, ok := tt.AccessByRole(ui.RoleOption, "Renamed")
	if !ok || !first.Disabled || first.Selected || first.Description != "New detail" || !tt.HasText("DOC-7") || tt.HasText("First") {
		t.Fatalf("edited row: %+v, text %v", first, tt.Texts())
	}
	if second, ok := tt.AccessByRole(ui.RoleOption, "Second"); !ok || !second.Selected || !tt.Focused("Commands") {
		t.Fatal("disabling the active item lost the next choice or editor focus")
	}
	tt.ClickAt(first.Bounds.X+first.Bounds.W/2, first.Bounds.Y+first.Bounds.H/2)
	if !s.Open {
		t.Fatal("disabled option dismissed the palette")
	}
	items[1].ID, items[1].Group = "updated", "Documents"
	tt.Frame()
	if !tt.HasText("Documents") {
		t.Fatal("edited group heading missing")
	}
	var chosen []string
	o.OnChoose = func(id string) { chosen = append(chosen, id) }
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if s.Open || len(chosen) != 1 || chosen[0] != "updated" {
		t.Fatalf("updated command: open=%t choices=%v", s.Open, chosen)
	}
}

func TestFirstDuplicateOwnsSearchAndGroup(t *testing.T) {
	s := commandpalette.State{Open: true, Query: "guide"}
	items := []commandpalette.Item{
		{ID: "shared", Label: "Archived", Group: "Archive"},
		{ID: "shared", Label: "Guide", Group: "Documents"},
	}
	var chosen []string
	o := commandpalette.Options{OnChoose: func(id string) { chosen = append(chosen, id) }}
	tt := ui.NewTester(func(c *ui.Context) { commandpalette.Palette(c, &s, items, o) }, 600, 500)
	if tt.HasText("Guide") || tt.HasText("Documents") || tt.HasText("Archive") {
		t.Fatal("a filtered ID contributed a duplicate or a heading")
	}
	o.HostFiltered = true
	tt.Frame()
	if !tt.HasText("Archived") || !tt.HasText("Archive") || tt.HasText("Guide") {
		t.Fatal("host-filtered results lost the first occurrence")
	}
	o.HostFiltered = false
	items[0], items[1] = items[1], items[0]
	tt.Frame()
	if !tt.HasText("Guide") || !tt.HasText("Documents") || tt.HasText("Archive") {
		t.Fatal("headings or results did not follow the reordered items")
	}
	if err := tt.Click("Guide"); err != nil {
		t.Fatal(err)
	}
	if s.Open || len(chosen) != 1 || chosen[0] != "shared" {
		t.Fatalf("pointer choice after reorder: open=%t choices=%v", s.Open, chosen)
	}
}

func TestRemovedCatalogReleasedWhileOpen(t *testing.T) {
	for _, mode := range []string{"smaller", "miss", "empty", "loading", "error"} {
		t.Run(mode, func(t *testing.T) {
			s := commandpalette.State{Open: true, Query: "project"}
			items := make([]commandpalette.Item, 1000)
			for i := range items {
				items[i] = commandpalette.Item{ID: fmt.Sprint(i), Label: "Open project"}
			}
			// A shortcut outside the viewport is owned only by the catalog.
			items[len(items)-1].Shortcut = []string{"F2", "F3"}
			shortcut := weak.Make(&items[len(items)-1].Shortcut[0])
			o := commandpalette.Options{}
			tt := ui.NewTester(func(c *ui.Context) { commandpalette.Palette(c, &s, items, o) }, 600, 500)
			if !tt.HasText("Open project") {
				t.Fatal("catalog did not open")
			}
			items = nil
			switch mode {
			case "smaller":
				items = []commandpalette.Item{{ID: "new", Label: "New project"}}
			case "miss":
				items = []commandpalette.Item{{ID: "new", Label: "Unrelated"}}
			case "loading":
				o.Loading = true
			case "error":
				o.Error = "Unavailable"
			}
			tt.Frame()
			tt.Frame()
			runtime.GC()
			if shortcut.Value() != nil {
				t.Fatal("removed catalog still holds its offscreen shortcut")
			}
			runtime.KeepAlive(tt)
		})
	}
}

// BenchmarkPaletteFrame measures the public rendering path, including native
// Tester frame work. Data setup and initial layout are outside the timed region.
func BenchmarkPaletteFrame(b *testing.B) {
	items := make([]commandpalette.Item, 1000)
	for i := range items {
		items[i] = commandpalette.Item{ID: fmt.Sprint(i), Label: "Open project", Detail: "Project documentation", Keywords: "workspace guide", Meta: "DOC-42", Group: "Projects"}
	}
	for _, mode := range []string{"closed", "miss", "match", "loading", "error", "host"} {
		b.Run(mode, func(b *testing.B) {
			s := commandpalette.State{Open: mode != "closed", Query: "PROJECT guide"}
			o := commandpalette.Options{Title: "Commands", Loading: mode == "loading", HostFiltered: mode == "host"}
			if mode == "miss" {
				s.Query = "not-present"
			}
			if mode == "error" {
				o.Error = "Unavailable"
			}
			tt := ui.NewTester(func(c *ui.Context) { commandpalette.Palette(c, &s, items, o) }, 800, 640)
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				tt.Frame()
			}
		})
	}
}

func TestUnavailableResultsDoNotScanItems(t *testing.T) {
	items := make([]commandpalette.Item, 1000)
	for i := range items {
		items[i] = commandpalette.Item{ID: fmt.Sprint(i), Label: "Project", Keywords: "guide"}
	}
	for _, mode := range []string{"closed", "loading", "error"} {
		t.Run(mode, func(t *testing.T) {
			s := commandpalette.State{Open: mode != "closed", Query: "PROJECT"}
			o := commandpalette.Options{Loading: mode == "loading"}
			if mode == "error" {
				o.Error = "Unavailable"
			}
			var current []commandpalette.Item
			tt := ui.NewTester(func(c *ui.Context) { commandpalette.Palette(c, &s, current, o) }, 800, 640)
			empty := testing.AllocsPerRun(10, tt.Frame)
			current = items
			full := testing.AllocsPerRun(10, tt.Frame)
			if full > empty+10 {
				t.Fatalf("unavailable results allocate with item count: empty=%g full=%g", empty, full)
			}
		})
	}
}

func TestWavePaletteScopeDismissal(t *testing.T) {
	for _, cause := range []string{"window", "route", "disabled", "unmount", "replacement"} {
		t.Run(cause, func(t *testing.T) {
			first := commandpalette.State{Open: true, Query: "alpha"}
			second := commandpalette.State{Open: true, Query: "beta"}
			current := &first
			var hidden, disabled, unmounted bool
			calls := 0
			items := []commandpalette.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Hidden(hidden).Disabled(disabled).Children(func() {
					if !unmounted {
						c.Key("commands")
						commandpalette.Palette(c, current, items, commandpalette.Options{Title: "Commands", OnChoose: func(string) { calls++ }})
					}
				})
			}, 600, 450)
			if !tt.Focused("Commands") {
				t.Fatal("initial palette did not receive focus")
			}
			switch cause {
			case "window":
				tt.SetWindowHidden(true)
				if first.Open {
					t.Fatal("window hide did not dismiss palette")
				}
				tt.SetWindowHidden(false)
			case "route":
				hidden = true
			case "disabled":
				disabled = true
			case "unmount":
				unmounted = true
			case "replacement":
				current = &second
			}
			tt.Frame()
			tt.Frame()
			if first.Open || first.Query != "alpha" || calls != 0 {
				t.Fatalf("retired palette open=%t query=%q callbacks=%d", first.Open, first.Query, calls)
			}
			_, visible := tt.AccessByRole(ui.RoleDialog, "Commands")
			if visible != (cause == "replacement") {
				t.Fatalf("dialog visibility after %s = %t", cause, visible)
			}
			if cause == "replacement" {
				tt.Key(0, ui.KeyEnter)
				if second.Open || calls != 1 {
					t.Fatalf("replacement did not receive input: open=%t callbacks=%d", second.Open, calls)
				}
			}
		})
	}
}

func TestWavePaletteReentrantReopen(t *testing.T) {
	s := commandpalette.State{Open: true}
	var chosen []string
	tt := ui.NewTester(func(c *ui.Context) {
		commandpalette.Palette(c, &s, []commandpalette.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}},
			commandpalette.Options{Title: "Commands", OnChoose: func(id string) {
				if s.Open {
					t.Error("palette still open in callback")
				}
				chosen = append(chosen, id)
				s.Open = len(chosen) == 1
			}})
	}, 600, 450)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(chosen) != 1 || chosen[0] != "b" || !s.Open || !tt.Focused("Commands") {
		t.Fatalf("reentrant reopening failed: chosen=%v open=%t", chosen, s.Open)
	}
	tt.Key(0, ui.KeyEnter)
	if len(chosen) != 2 || chosen[1] != "a" || s.Open {
		t.Fatalf("new opening inherited previous navigation: chosen=%v open=%t", chosen, s.Open)
	}
}

func TestWavePaletteIMECommit(t *testing.T) {
	s := commandpalette.State{Open: true}
	chosen := ""
	tt := ui.NewTester(func(c *ui.Context) {
		commandpalette.Palette(c, &s, []commandpalette.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}},
			commandpalette.Options{Title: "Commands", OnChoose: func(id string) { chosen = id }})
	}, 600, 450)
	tt.Compose("Beta", 4)
	tt.Key(0, ui.KeyEnter)
	if !s.Open || s.Query != "" || chosen != "" {
		t.Fatal("composition Enter reached the command palette")
	}
	tt.Type("Beta")
	if !s.Open || s.Query != "Beta" || chosen != "" {
		t.Fatalf("IME commit invoked a command: open=%t query=%q chosen=%q", s.Open, s.Query, chosen)
	}
	tt.Key(0, ui.KeyEnter)
	if s.Open || chosen != "b" {
		t.Fatalf("explicit Enter failed: open=%t chosen=%q", s.Open, chosen)
	}
}

func TestWavePaletteInvalidIDs(t *testing.T) {
	defer func() {
		if failure := recover(); failure != nil {
			t.Errorf("invalid catalog panicked: %v", failure)
		}
	}()
	s := commandpalette.State{Open: true}
	chosen := ""
	tt := ui.NewTester(func(c *ui.Context) {
		commandpalette.Palette(c, &s, []commandpalette.Item{
			{Label: "Missing ID"},
			{ID: "a", Label: "Alpha", Disabled: true},
			{ID: "a", Label: "Conflicting Alpha"},
			{ID: "b", Label: "Beta"},
		}, commandpalette.Options{Title: "Commands", OnChoose: func(id string) { chosen = id }})
	}, 600, 450)
	if tt.HasText("Missing ID") || tt.HasText("Conflicting Alpha") {
		t.Fatalf("invalid results remained available: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if chosen != "b" || s.Open {
		t.Fatalf("invalid item shadowed the available command: chosen=%q open=%t", chosen, s.Open)
	}
}
