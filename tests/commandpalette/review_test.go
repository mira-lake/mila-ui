package commandpalette_test

import (
	"fmt"
	"runtime"
	"testing"
	"weak"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSearchFieldsAndLiveReplacement(t *testing.T) {
	for _, query := range []string{" ALPHA\tBeTa\nGAMMA delta DOC-42 ", "中文 beta"} {
		t.Run(query, func(t *testing.T) {
			s := commandpalette.State{Open: ui.NewSignal(true), Query: ui.NewSignal(query)}
			items := []commandpalette.Item{
				{ID: "alpha", Label: "中文 Beta", Detail: "Gamma", Keywords: "Delta", Meta: "DOC-42"},
				{ID: "other", Label: "Beta"},
			}
			var chosen []string
			revision := ui.NewSignal(0)
			publish := func() { revision.Update(func(i int) int { return i + 1 }) }
			tt := tester(t, func() {
				commandpalette.Palette(&s, func() []commandpalette.Item { revision.Get(); return items }, commandpalette.Options{Title: prop.Str("Commands"), OnChoose: func(id string) {
					if s.Open.Peek() {
						t.Error("callback preceded dismissal")
					}
					chosen = append(chosen, id)
				}})
			}, 600, 500)
			if _, ok := tt.AccessByRole(ui.RoleListItem, "中文 Beta"); !ok {
				t.Fatal("searched fields did not match")
			}
			if _, ok := tt.AccessByRole(ui.RoleListItem, "Beta"); ok {
				t.Fatal("query words did not AND")
			}
			// Mutating the existing backing array must take effect without an identity change.
			items[0].Meta = "removed"
			items[0].Label = "Replaced"
			publish()
			tt.Frame()
			tt.Key(0, ui.KeyEnter)
			if len(chosen) != 0 {
				t.Fatal("stale result invoked")
			}
			s.Query.Set("replaced")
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
			s := commandpalette.State{Open: ui.NewSignal(true), Query: ui.NewSignal("café")}
			items := []commandpalette.Item{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}
			set(&items[0], "CAFÉ 1")
			var chosen []string
			revision := ui.NewSignal(0)
			publish := func() { revision.Update(func(i int) int { return i + 1 }) }
			tt := tester(t, func() {
				commandpalette.Palette(&s, func() []commandpalette.Item { revision.Get(); return items }, commandpalette.Options{OnChoose: func(id string) { chosen = append(chosen, id) }})
			}, 600, 500)
			if first, ok := tt.AccessByRole(ui.RoleListItem, items[0].Label); !ok || !first.Selected {
				t.Fatal("initial match was not selected")
			}
			set(&items[0], "Retired")
			set(&items[1], "CAFÉ 2")
			publish()
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleListItem, items[0].Label); ok {
				t.Fatal("edited nonmatching item remained visible")
			}
			if next, ok := tt.AccessByRole(ui.RoleListItem, items[1].Label); !ok || !next.Selected {
				t.Fatal("new match was not selected")
			}
			tt.Key(0, ui.KeyEnter)
			if s.Open.Peek() || len(chosen) != 1 || chosen[0] != items[1].ID {
				t.Fatalf("after editing %s: open=%t choices=%v", field, s.Open.Peek(), chosen)
			}
		})
	}
}

func TestHostResultsReadCurrentItemsAndAction(t *testing.T) {
	s := commandpalette.State{Open: ui.NewSignal(true), Query: ui.NewSignal("unrelated")}
	items := []commandpalette.Item{
		{ID: "a", Label: "First", Group: "Actions", Shortcut: []string{"F2"}},
		{ID: "b", Label: "Second", Group: "Actions"},
	}
	o := commandpalette.Options{Title: prop.Str("Commands"), HostFiltered: prop.True, OnChoose: func(id string) {
		t.Errorf("retired handler received %q", id)
	}}
	itemsFn, opts, publish := bindCatalog(&items, &o)
	tt := tester(t, func() { commandpalette.Palette(&s, itemsFn, opts) }, 640, 500)
	if !tt.HasText("F2") || !tt.HasText("Actions") {
		t.Fatal("initial shortcut or heading missing")
	}
	// A host may supply a fresh slice with the same result membership.
	items = append([]commandpalette.Item(nil), items...)
	items[0].Shortcut = []string{"F6"}
	publish()
	tt.Frame()
	if !tt.HasText("F6") || tt.HasText("F2") {
		t.Fatal("shortcut read from previous catalog")
	}
	items[0].Shortcut[0] = "F8"
	publish()
	tt.Frame()
	if !tt.HasText("F8") || tt.HasText("F6") {
		t.Fatal("in-place shortcut edit did not reach the keycap")
	}
	items[0].Label, items[0].Detail, items[0].Meta = "Renamed", "New detail", "DOC-7"
	items[0].Disabled = true
	publish()
	tt.Frame()
	first, ok := tt.AccessByRole(ui.RoleListItem, "Renamed")
	if !ok || !first.Disabled || first.Selected || first.Description != "New detail" || !tt.HasText("DOC-7") || tt.HasText("First") {
		t.Fatalf("edited row: %+v, text %v", first, tt.Texts())
	}
	if second, ok := tt.AccessByRole(ui.RoleListItem, "Second"); !ok || !second.Selected || !tt.Focused("Commands") {
		t.Fatal("disabling the active item lost the next choice or editor focus")
	}
	tt.ClickAt(ui.Point{X: first.Bounds.X + first.Bounds.W/2, Y: first.Bounds.Y + first.Bounds.H/2})
	if !s.Open.Peek() {
		t.Fatal("disabled option dismissed the palette")
	}
	items[1].ID, items[1].Group = "updated", "Documents"
	publish()
	tt.Frame()
	if !tt.HasText("Documents") {
		t.Fatal("edited group heading missing")
	}
	var chosen []string
	o.OnChoose = func(id string) { chosen = append(chosen, id) }
	publish()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if s.Open.Peek() || len(chosen) != 1 || chosen[0] != "updated" {
		t.Fatalf("updated command: open=%t choices=%v", s.Open.Peek(), chosen)
	}
}

func TestFirstDuplicateOwnsSearchAndGroup(t *testing.T) {
	s := commandpalette.State{Open: ui.NewSignal(true), Query: ui.NewSignal("guide")}
	items := []commandpalette.Item{
		{ID: "shared", Label: "Archived", Group: "Archive"},
		{ID: "shared", Label: "Guide", Group: "Documents"},
	}
	var chosen []string
	o := commandpalette.Options{OnChoose: func(id string) { chosen = append(chosen, id) }}
	itemsFn, opts, publish := bindCatalog(&items, &o)
	tt := tester(t, func() { commandpalette.Palette(&s, itemsFn, opts) }, 600, 500)
	if tt.HasText("Guide") || tt.HasText("Documents") || tt.HasText("Archive") {
		t.Fatal("a filtered ID contributed a duplicate or a heading")
	}
	o.HostFiltered = prop.True
	publish()
	tt.Frame()
	if !tt.HasText("Archived") || !tt.HasText("Archive") || tt.HasText("Guide") {
		t.Fatal("host-filtered results lost the first occurrence")
	}
	o.HostFiltered = prop.False
	items[0], items[1] = items[1], items[0]
	publish()
	tt.Frame()
	if !tt.HasText("Guide") || !tt.HasText("Documents") || tt.HasText("Archive") {
		t.Fatal("headings or results did not follow the reordered items")
	}
	if err := tt.Click("Guide"); err != nil {
		t.Fatal(err)
	}
	if s.Open.Peek() || len(chosen) != 1 || chosen[0] != "shared" {
		t.Fatalf("pointer choice after reorder: open=%t choices=%v", s.Open.Peek(), chosen)
	}
}

func TestRemovedCatalogReleasedWhileOpen(t *testing.T) {
	for _, mode := range []string{"smaller", "miss", "empty", "loading", "error"} {
		t.Run(mode, func(t *testing.T) {
			s := commandpalette.State{Open: ui.NewSignal(true), Query: ui.NewSignal("project")}
			items := make([]commandpalette.Item, 1000)
			for i := range items {
				items[i] = commandpalette.Item{ID: fmt.Sprint(i), Label: "Open project"}
			}
			// A shortcut outside the viewport is owned only by the catalog.
			items[len(items)-1].Shortcut = []string{"F2", "F3"}
			shortcut := weak.Make(&items[len(items)-1].Shortcut[0])
			o := commandpalette.Options{}
			itemsFn, opts, publish := bindCatalog(&items, &o)
			tt := tester(t, func() { commandpalette.Palette(&s, itemsFn, opts) }, 600, 500)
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
				o.Loading = prop.True
			case "error":
				o.Error = prop.Str("Unavailable")
			}
			publish()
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
			s := commandpalette.State{Open: ui.NewSignal(mode != "closed"), Query: ui.NewSignal("PROJECT guide")}
			o := commandpalette.Options{Title: prop.Str("Commands"), Loading: prop.Flag(mode == "loading"), HostFiltered: prop.Flag(mode == "host")}
			if mode == "miss" {
				s.Query.Set("not-present")
			}
			if mode == "error" {
				o.Error = prop.Str("Unavailable")
			}
			tt := tester(b, func() { commandpalette.Palette(&s, items, o) }, 800, 640)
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
			s := commandpalette.State{Open: ui.NewSignal(mode != "closed"), Query: ui.NewSignal("PROJECT")}
			o := commandpalette.Options{Loading: prop.Flag(mode == "loading")}
			if mode == "error" {
				o.Error = prop.Str("Unavailable")
			}
			var current []commandpalette.Item
			reads := 0
			revision := ui.NewSignal(0)
			publish := func() { revision.Update(func(i int) int { return i + 1 }) }
			tt := tester(t, func() {
				commandpalette.Palette(&s, func() []commandpalette.Item { reads++; revision.Get(); return current }, o)
			}, 800, 640)
			empty := testing.AllocsPerRun(10, tt.Frame)
			current = items
			publish()
			tt.Frame()
			full := testing.AllocsPerRun(10, tt.Frame)
			if reads != 0 {
				t.Fatalf("unavailable results read the catalog %d times", reads)
			}
			if full > empty+10 {
				t.Fatalf("unavailable results allocate with item count: empty=%g full=%g", empty, full)
			}
		})
	}
}

func TestPaletteScopeDismissal(t *testing.T) {
	for _, cause := range []string{"window", "route", "disabled", "unmount", "replacement"} {
		t.Run(cause, func(t *testing.T) {
			first := commandpalette.State{Open: ui.NewSignal(true), Query: ui.NewSignal("alpha")}
			second := commandpalette.State{Open: ui.NewSignal(true), Query: ui.NewSignal("beta")}
			current := ui.NewSignal(&first)
			hidden, disabled, mounted := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true)
			calls := 0
			items := []commandpalette.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
			tt := tester(t, func() {
				ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Hidden(hidden).Disabled(disabled).Children(func() {
					ui.Show(mounted, func() {
						ui.DynamicOn(current.Get, func(st *commandpalette.State) {
							commandpalette.Palette(st, items, commandpalette.Options{Title: prop.Str("Commands"), OnChoose: func(string) { calls++ }})
						})
					})
				})
			}, 600, 450)
			if !tt.Focused("Commands") {
				t.Fatal("initial palette did not receive focus")
			}
			switch cause {
			case "window":
				tt.SetWindowHidden(true)
				if first.Open.Peek() {
					t.Fatal("window hide did not dismiss palette")
				}
				tt.SetWindowHidden(false)
			case "route":
				hidden.Set(true)
			case "disabled":
				disabled.Set(true)
			case "unmount":
				mounted.Set(false)
			case "replacement":
				current.Set(&second)
			}
			tt.Frame()
			tt.Frame()
			if first.Open.Peek() || first.Query.Peek() != "alpha" || calls != 0 {
				t.Fatalf("retired palette open=%t query=%q callbacks=%d", first.Open.Peek(), first.Query.Peek(), calls)
			}
			_, visible := tt.AccessByRole(ui.RoleDialog, "Commands")
			if visible != (cause == "replacement") {
				t.Fatalf("dialog visibility after %s = %t", cause, visible)
			}
			if cause == "replacement" {
				tt.Key(0, ui.KeyEnter)
				if second.Open.Peek() || calls != 1 {
					t.Fatalf("replacement did not receive input: open=%t callbacks=%d", second.Open.Peek(), calls)
				}
			}
		})
	}
}

func TestPaletteReentrantReopen(t *testing.T) {
	s := commandpalette.State{Open: ui.NewSignal(true)}
	var chosen []string
	tt := tester(t, func() {
		commandpalette.Palette(&s, []commandpalette.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}},
			commandpalette.Options{Title: prop.Str("Commands"), OnChoose: func(id string) {
				if s.Open.Peek() {
					t.Error("palette still open in callback")
				}
				chosen = append(chosen, id)
				s.Open.Set(len(chosen) == 1)
			}})
	}, 600, 450)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(chosen) != 1 || chosen[0] != "b" || !s.Open.Peek() || !tt.Focused("Commands") {
		t.Fatalf("reentrant reopening failed: chosen=%v open=%t", chosen, s.Open.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	if len(chosen) != 2 || chosen[1] != "a" || s.Open.Peek() {
		t.Fatalf("new opening inherited previous navigation: chosen=%v open=%t", chosen, s.Open.Peek())
	}
}

func TestPaletteIMECommit(t *testing.T) {
	s := commandpalette.State{Open: ui.NewSignal(true)}
	chosen := ""
	tt := tester(t, func() {
		commandpalette.Palette(&s, []commandpalette.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}},
			commandpalette.Options{Title: prop.Str("Commands"), OnChoose: func(id string) { chosen = id }})
	}, 600, 450)
	tt.Compose("Beta", 4)
	tt.Key(0, ui.KeyEnter)
	if !s.Open.Peek() || s.Query.Peek() != "" || chosen != "" {
		t.Fatal("composition Enter reached the command palette")
	}
	tt.Type("Beta")
	if !s.Open.Peek() || s.Query.Peek() != "Beta" || chosen != "" {
		t.Fatalf("IME commit invoked a command: open=%t query=%q chosen=%q", s.Open.Peek(), s.Query.Peek(), chosen)
	}
	tt.Key(0, ui.KeyEnter)
	if s.Open.Peek() || chosen != "b" {
		t.Fatalf("explicit Enter failed: open=%t chosen=%q", s.Open.Peek(), chosen)
	}
}

func TestPaletteInvalidIDs(t *testing.T) {
	defer func() {
		if failure := recover(); failure != nil {
			t.Errorf("invalid catalog panicked: %v", failure)
		}
	}()
	s := commandpalette.State{Open: ui.NewSignal(true)}
	chosen := ""
	tt := tester(t, func() {
		commandpalette.Palette(&s, []commandpalette.Item{
			{Label: "Missing ID"},
			{ID: "a", Label: "Alpha", Disabled: true},
			{ID: "a", Label: "Conflicting Alpha"},
			{ID: "b", Label: "Beta"},
		}, commandpalette.Options{Title: prop.Str("Commands"), OnChoose: func(id string) { chosen = id }})
	}, 600, 450)
	if tt.HasText("Missing ID") || tt.HasText("Conflicting Alpha") {
		t.Fatalf("invalid results remained available: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if chosen != "b" || s.Open.Peek() {
		t.Fatalf("invalid item shadowed the available command: chosen=%q open=%t", chosen, s.Open.Peek())
	}
}

func TestQueryRevealsActiveResult(t *testing.T) {
	s := commandpalette.NewState()
	s.Open.Set(true)
	items := make([]commandpalette.Item, 100)
	for i := range items {
		items[i] = commandpalette.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Command %d", i)}
	}
	tt := tester(t, func() { commandpalette.Palette(s, items, commandpalette.Options{}) }, 600, 420, true)
	pt := optionPoint(t, tt, "Command 1")
	tt.Scroll(pt, 0, 1500)
	tt.Frame()
	if row, ok := tt.AccessByRole(ui.RoleListItem, "Command 0"); ok && !row.Offscreen {
		t.Fatal("did not scroll away")
	}
	tt.Type("command")
	tt.Frame()
	optionPoint(t, tt, "Command 0")
}

func TestResultRefreshViewport(t *testing.T) {
	for _, mode := range []string{"browse", "height", "replace", "repeat", "restore", "click", "twice", "move", "enable"} {
		t.Run(mode, func(t *testing.T) {
			s := commandpalette.NewState()
			s.Open.Set(true)
			items := make([]commandpalette.Item, 80)
			for i := range items {
				items[i] = commandpalette.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Command %d", i)}
			}
			data := ui.NewSignalFunc(items, nil)
			chosen := ""
			tt := tester(t, func() {
				commandpalette.Palette(s, data.Get, commandpalette.Options{OnChoose: func(id string) { chosen = id }})
			}, 600, 390, true)
			switch mode {
			case "browse":
				tt.Scroll(optionPoint(t, tt, "Command 1"), 0, 1200)
				tt.Frame()
				data.Set(append([]commandpalette.Item{{ID: "new", Label: "New"}}, items...))
				tt.Frame()
				if row, ok := tt.AccessByRole(ui.RoleListItem, "Command 0"); ok && !row.Offscreen {
					t.Fatal("interrupted browsing")
				}
			case "twice", "move":
				tt.Key(0, ui.KeyDown)
				optionPoint(t, tt, "Command 1")
				if mode == "twice" {
					items[1], items[40] = items[40], items[1]
					data.Set(items)
					ui.Flush()
					items[40], items[75] = items[75], items[40]
				} else {
					items[1], items[75] = items[75], items[1]
				}
				data.Set(items)
				tt.Frame()
				optionPoint(t, tt, "Command 1")
				tt.Key(0, ui.KeyEnter)
				if chosen != "1" {
					t.Fatalf("changed selection %q", chosen)
				}
			case "enable":
				tt.Scroll(optionPoint(t, tt, "Command 1"), 0, 1200)
				tt.Frame()
				for i := range items {
					items[i].Disabled = true
				}
				data.Set(items)
				tt.Frame()
				for i := range items {
					items[i].Disabled = false
				}
				data.Set(items)
				tt.Frame()
				if row, ok := tt.AccessByRole(ui.RoleListItem, "Command 0"); ok && !row.Offscreen {
					t.Fatal("re-enable interrupted browsing")
				}
				tt.Key(0, ui.KeyEnter)
				if chosen != "" {
					t.Fatalf("submitted hidden item %q on re-enable", chosen)
				}
			case "replace", "restore", "click":
				pt := optionPoint(t, tt, "Command 1")
				tt.Scroll(pt, 0, 1200)
				tt.Frame()
				data.Set(items[1:])
				tt.Frame()
				if row, ok := tt.AccessByRole(ui.RoleListItem, "Command 1"); ok && !row.Offscreen {
					t.Fatal("replacement interrupted browsing")
				}
				tt.Key(0, ui.KeyEnter)
				if chosen != "" {
					t.Fatalf("submitted hidden replacement %q", chosen)
				}
				if mode != "replace" {
					tt.Scroll(pt, 0, -1500)
					tt.Frame()
					first := optionPoint(t, tt, "Command 1")
					if mode == "click" {
						tt.ClickAt(first)
					} else {
						tt.Key(0, ui.KeyEnter)
					}
					if chosen != "1" {
						t.Fatalf("visible replacement blocked: %q", chosen)
					}
					return
				}
				tt.Key(0, ui.KeyDown)
				tt.Key(0, ui.KeyEnter)
				if chosen != "2" {
					t.Fatalf("navigation did not resume: %q", chosen)
				}
			case "height":
				for i := range 5 {
					tt.Key(0, ui.KeyDown)
					items[i].Detail = "More information"
				}
				optionPoint(t, tt, "Command 5")
				data.Set(items)
				tt.Frame()
				optionPoint(t, tt, "Command 5")
			case "repeat":
				tt.KeyRepeat(0, ui.KeyEscape)
				if !s.Open.Peek() {
					t.Fatal("repeat dismissed palette")
				}
				tt.KeyRelease(0, ui.KeyEscape)
				tt.Key(0, ui.KeyEscape)
				if s.Open.Peek() {
					t.Fatal("new press did not dismiss palette")
				}
			}
		})
	}
}
