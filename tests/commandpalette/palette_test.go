package commandpalette_test

import (
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestShortcutColumnsAndFooterWrapping(t *testing.T) {
	for _, width := range []int{320, 960} {
		for _, locale := range []string{"en", "zh-Hans"} {
			t.Run(fmt.Sprintf("%d-%s", width, locale), func(t *testing.T) {
				s := commandpalette.State{Open: ui.NewSignal(true)}
				items := []commandpalette.Item{
					{ID: "home", Label: "Home", Shortcut: []string{"G", "H"}},
					{ID: "inbox", Label: "Inbox", Shortcut: []string{"G", "I"}},
					{ID: "notes", Label: "Notes", Shortcut: []string{"G", "N"}},
					{ID: "workspace", Label: "Workspace", Shortcut: []string{"G", "W"}},
				}
				tt := tester(t, func() {
					commandpalette.Palette(&s, items, commandpalette.Options{OnSearch: func(string) {}})
				}, float32(width), 500)
				tt.SetLocale(locale)
				find := func(text string) ui.Rect {
					t.Helper()
					r, ok := tt.Find(text)
					if !ok {
						t.Fatalf("missing visible text %q", text)
					}
					return r
				}
				var firstX, lastCenter float32
				for i, item := range items {
					s.Query.Set(item.ID)
					tt.Frame()
					first, last := find("G"), find(item.Shortcut[1])
					center := last.X + last.W/2
					if i == 0 {
						firstX, lastCenter = first.X, center
					}
					if math.Abs(float64(first.X-firstX)) > 0.5 || math.Abs(float64(center-lastCenter)) > 0.5 {
						t.Fatalf("shortcut columns moved for %s: first=%v last center=%v; want %v, %v", item.ID, first.X, center, firstX, lastCenter)
					}
				}
				labels := []string{"navigate", "select", "search mode"}
				if locale == "zh-Hans" {
					labels = []string{"导航", "确认", "搜索模式"}
				}
				for i, key := range []string{"↓", "↵", "Tab"} {
					cap, label := find(key), find(labels[i])
					if math.Abs(float64(cap.Y+cap.H/2-label.Y-label.H/2)) > 0.5 {
						t.Fatalf("footer key %s separated from %s: cap=%+v label=%+v", key, labels[i], cap, label)
					}
				}
			})
		}
	}
}

func TestTypingSelectionDismissalAndFocus(t *testing.T) {
	var s commandpalette.State
	var chosen []string
	items := []commandpalette.Item{
		{ID: "create", Label: "Create note", Group: "Actions", Icon: icons.Plus()},
		{ID: "blocked", Label: "Unavailable", Group: "Actions", Disabled: true},
		{ID: "doc", Label: "中文手册", Group: "Documents", Keywords: "guide", Meta: "DOC-109"},
	}
	tt := testkit.New(t, func() {
		ui.Button("Open").OnClick(func() { s.Open.Set(true) })
		commandpalette.Palette(&s, items, commandpalette.Options{Title: prop.Str("Commands"), OnChoose: func(id string) { chosen = append(chosen, id) }})
	}, testkit.WithoutTheme(), testkit.WithSize(800, 640))
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Commands") {
		t.Fatal("search did not receive initial focus")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if s.Open.Peek() || len(chosen) != 1 || chosen[0] != "doc" {
		t.Fatalf("skip/confirm: open=%t choices=%v", s.Open.Peek(), chosen)
	}
	if !tt.Focused("Open") {
		t.Fatal("confirmation did not return focus")
	}
	tt.Click("Open")
	for range 4 {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("Open") {
			t.Fatal("focus escaped modal")
		}
	}
	tt.Type("中文")
	if s.Query.Peek() != "中文" {
		t.Fatalf("lost native input: %q", s.Query.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	if s.Open.Peek() || s.Query.Peek() != "中文" || !tt.Focused("Open") {
		t.Fatal("escape lost query or focus")
	}
	tt.Click("Open")
	tt.Key(0, ui.KeyEnter)
	if len(chosen) != 2 || chosen[1] != "doc" {
		t.Fatalf("reopen: %v", chosen)
	}
	tt.Click("Open")
	dlg := tt.MustAccessByRole(ui.RoleDialog, "Commands")
	tt.ClickOutside(dlg.Bounds)
	if s.Open.Peek() || len(chosen) != 2 || !tt.Focused("Open") {
		t.Fatal("backdrop invoked or failed focus return")
	}
}

func TestResultsChangesAndHostStates(t *testing.T) {
	s := commandpalette.State{Open: ui.NewSignal(true)}
	items := []commandpalette.Item{{ID: "a", Label: "Alpha", Keywords: "first"}, {ID: "b", Label: "Beta"}}
	o := commandpalette.Options{Title: prop.Str("Commands")}
	chosen, searches := 0, 0
	o.OnChoose = func(string) { chosen++ }
	o.OnSearch = func(q string) {
		searches++
		if q != "alpha" {
			t.Errorf("search query: %q", q)
		}
	}
	itemsFn, opts, publish := bindCatalog(&items, &o)
	tt := tester(t, func() { commandpalette.Palette(&s, itemsFn, opts) }, 600, 500)
	tt.SetLocale("en")
	tt.Type("zzzzz")
	tt.Key(0, ui.KeyEnter)
	if !s.Open.Peek() || chosen != 0 || !tt.HasText("No matching commands") {
		t.Fatal("empty results invoked or missing empty copy")
	}
	s.Query.Set("")
	o.Loading = prop.True
	publish()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if chosen != 0 || !tt.HasText("Loading commands…") {
		t.Fatal("loading confirmed")
	}
	o.Loading = prop.False
	o.Error = prop.Str("Failed to load")
	publish()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if chosen != 0 || !tt.HasText("Failed to load") {
		t.Fatal("error confirmed")
	}
	o.Error = nil
	items = []commandpalette.Item{{ID: "b", Label: "Beta", Disabled: true}}
	publish()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if chosen != 0 {
		t.Fatal("disabled invoked")
	}
	items = []commandpalette.Item{{ID: "b", Label: "Beta"}}
	s.Query.Set("alpha")
	o.HostFiltered = prop.True
	publish()
	tt.Frame()
	// Host results must remain selectable even if the local query does not match.
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Beta"); !ok {
		t.Fatal("host-filtered result lost")
	}
	tt.Key(0, ui.KeyTab)
	if s.Open.Peek() || searches != 1 || chosen != 0 {
		t.Fatalf("Tab handoff: open=%t search=%d chosen=%d", s.Open.Peek(), searches, chosen)
	}
	tt.Frame()
	tt.Frame()
	if searches != 1 {
		t.Fatal("search callback repeated")
	}
}

func TestLongListWrapScrollAndGeometry(t *testing.T) {
	for _, size := range [][2]int{{320, 360}, {390, 680}, {1280, 900}} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d-dark-%t", size[0], dark), func(t *testing.T) {
				s := commandpalette.State{Open: ui.NewSignal(true)}
				items := make([]commandpalette.Item, 40)
				for i := range items {
					items[i] = commandpalette.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Command %02d", i), Group: fmt.Sprintf("Group %d", i/5), Icon: icons.FileText(), Meta: "DOC-109", Shortcut: []string{"G", "N"}}
				}
				items[3].Label = "A very long command title that must truncate without moving the metadata column"
				items[4].Detail = "Supporting information remains readable and can wrap onto another line."
				chosen := ""
				tt := tester(t, func() {
					ui.Current().SetTheme(theme.Theme(dark))
					commandpalette.Palette(&s, items, commandpalette.Options{Title: prop.Str("Commands"), OnChoose: func(id string) { chosen = id }})
				}, float32(size[0]), float32(size[1]))
				tt.SetLocale("en")
				panel, ok := tt.AccessByRole(ui.RoleDialog, "Commands")
				if !ok || panel.Bounds.X < 11 || panel.Bounds.Y < 11 || panel.Bounds.X+panel.Bounds.W > float32(size[0])-11 || panel.Bounds.Y+panel.Bounds.H > float32(size[1])-11 {
					t.Fatalf("unbounded panel %+v", panel)
				}
				tt.Key(0, ui.KeyUp)
				last, ok := tt.AccessByRole(ui.RoleListItem, "Command 39")
				if !ok || !last.Selected || last.Offscreen || last.Bounds.Y < panel.Bounds.Y+45 || last.Bounds.Y+last.Bounds.H > panel.Bounds.Y+panel.Bounds.H-35 {
					t.Fatalf("last row not selected/visible: %+v", last)
				}
				tt.Key(0, ui.KeyDown)
				first, ok := tt.AccessByRole(ui.RoleListItem, "Command 00")
				if !ok || !first.Selected || first.Offscreen {
					t.Fatalf("wrap to first %+v", first)
				}
				if dir := os.Getenv("MILA_EVIDENCE"); dir != "" {
					f, err := os.Create(filepath.Join(dir, fmt.Sprintf("palette-%d-dark-%t.png", size[0], dark)))
					if err != nil {
						t.Fatal(err)
					}
					if err := png.Encode(f, tt.Image()); err != nil {
						t.Fatal(err)
					}
					f.Close()
				}
				tt.Key(0, ui.KeyEnter)
				if chosen != "0" {
					t.Fatalf("wrap choice %q", chosen)
				}
			})
		}
	}
}

func TestPointerAndInstanceIsolation(t *testing.T) {
	var a, b commandpalette.State
	chosen := 0
	items := []commandpalette.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
	tt := tester(t, func() {
		ui.Button("First").OnClick(func() { a.Open.Set(true) })
		ui.Button("Second").OnClick(func() { b.Open.Set(true) })
		commandpalette.Palette(&a, items, commandpalette.Options{Title: prop.Str("First palette"), OnChoose: func(string) { chosen++ }})
		commandpalette.Palette(&b, items, commandpalette.Options{Title: prop.Str("Second palette"), OnChoose: func(string) { chosen++ }})
	}, 800, 640)
	tt.Click("First")
	tt.Type("beta")
	target, ok := tt.AccessByRole(ui.RoleListItem, "Beta")
	if !ok {
		t.Fatal("missing Beta option")
	}
	tt.ClickAt(ui.Point{X: target.Bounds.X + target.Bounds.W/2, Y: target.Bounds.Y + target.Bounds.H/2})
	tt.Frame()
	tt.Frame()
	if chosen != 1 || a.Open.Peek() || a.Query.Peek() != "beta" {
		t.Fatalf("pointer action: chosen=%d open=%t query=%q", chosen, a.Open.Peek(), a.Query.Peek())
	}
	tt.Click("Second")
	if b.Query.Peek() != "" || !b.Open.Peek() || !tt.Focused("Second palette") {
		t.Fatal("instances share input/focus")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("Second") {
		t.Fatal("second focus return")
	}
}

func TestPreparedResultsKeepSelectionVisibleAfterReorder(t *testing.T) {
	s := commandpalette.State{Open: ui.NewSignal(true)}
	items := make([]commandpalette.Item, 30)
	for i := range items {
		items[i] = commandpalette.Item{ID: fmt.Sprint(i), Label: fmt.Sprintf("Command %02d", i)}
	}
	revision := ui.NewSignal(0)
	publish := func() { revision.Update(func(i int) int { return i + 1 }) }
	tt := tester(t, func() {
		commandpalette.Palette(&s, func() []commandpalette.Item { revision.Get(); return items }, commandpalette.Options{Title: prop.Str("Commands"), HostFiltered: prop.True})
	}, 600, 400)
	first := items[0]
	items = append(items[1:], first)
	publish()
	tt.Frame()
	selected, ok := tt.AccessByRole(ui.RoleListItem, "Command 00")
	if !ok || !selected.Selected || selected.Offscreen {
		t.Fatalf("retained selected ID scrolled out of view after result update: %+v", selected)
	}
}

func TestLongErrorStaysWithinBody(t *testing.T) {
	s := commandpalette.State{Open: ui.NewSignal(true)}
	message := "Unavailable"
	revision := ui.NewSignal(0)
	publish := func() { revision.Update(func(i int) int { return i + 1 }) }
	tt := tester(t, func() {
		commandpalette.Palette(&s, []commandpalette.Item(nil), commandpalette.Options{Title: prop.Str("Commands"), Error: func() string { revision.Get(); return message }})
	}, 320, 360)
	panel, _ := tt.AccessByRole(ui.RoleDialog, "Commands")
	baseline := tt.Image()
	message = strings.Repeat("The command directory is unavailable. ", 30)
	publish()
	tt.Frame()
	actual := tt.Image()
	// The footer and pixels outside the panel must not gain error text.
	for y := int(panel.Bounds.Y+panel.Bounds.H) - 36; y < actual.Bounds().Max.Y; y++ {
		for x := 0; x < actual.Bounds().Max.X; x++ {
			r, g, b, a := baseline.At(x, y).RGBA()
			nr, ng, nb, na := actual.At(x, y).RGBA()
			if r != nr || g != ng || b != nb || a != na {
				t.Fatalf("long error painted over footer/outside panel at (%d,%d)", x, y)
			}
		}
	}
	if dir := os.Getenv("MILA_EVIDENCE"); dir != "" {
		f, err := os.Create(filepath.Join(dir, "palette-long-error.png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, actual); err != nil {
			t.Fatal(err)
		}
	}
}

func TestQueryAndFocusSurvivePresentationChanges(t *testing.T) {
	s := commandpalette.State{Open: ui.NewSignal(true)}
	dark := false
	o := commandpalette.Options{Title: prop.Str("Commands"), Width: 360}
	revision := ui.NewSignal(0)
	publish := func() { revision.Update(func(i int) int { return i + 1 }) }
	tt := tester(t, func() {
		c := ui.Current()
		ui.Watch(revision.Get, func(int, int) { c.SetTheme(theme.Theme(dark)) })
		commandpalette.Palette(&s, []commandpalette.Item{{ID: "a", Label: "中文 Alpha"}}, o)
	}, 390, 680)
	tt.Type("中文")
	dark = true
	tt.SetLocale("en")
	publish()
	tt.Frame()
	if s.Query.Peek() != "中文" || !tt.Focused("Commands") {
		t.Fatal("presentation changes replaced editor/focus")
	}
	tt.Type(" alpha")
	if s.Query.Peek() != "中文 alpha" {
		t.Fatalf("input continued in the wrong editor: %q", s.Query.Peek())
	}
}

func TestTopAnchoredPositionStableWhileFiltering(t *testing.T) {
	items := make([]commandpalette.Item, 20)
	for i := range items {
		items[i] = commandpalette.Item{
			ID:    fmt.Sprintf("item-%02d", i),
			Label: fmt.Sprintf("Action %02d", i),
			Group: fmt.Sprintf("Group %d", i/5),
		}
	}
	for _, size := range [][2]int{{1280, 900}, {600, 500}, {320, 360}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			s := commandpalette.State{Open: ui.NewSignal(true)}
			o := commandpalette.Options{Title: prop.Str("Commands")}
			itemsFn, opts, publish := bindCatalog(&items, &o)
			tt := tester(t, func() {
				commandpalette.Palette(&s, itemsFn, opts)
			}, float32(size[0]), float32(size[1]))
			tt.SetLocale("en")
			panel0, ok := tt.AccessByRole(ui.RoleDialog, "Commands")
			if !ok {
				t.Fatal("missing dialog")
			}
			input0, ok := tt.AccessByRole(ui.RoleComboBox, "Commands")
			if !ok {
				t.Fatal("missing query input")
			}
			for _, step := range []struct {
				name    string
				query   string
				loading bool
				errText string
			}{
				{"group", "Group 1", false, ""},
				{"single", "Action 19", false, ""},
				{"empty", "no-match-xyz", false, ""},
				{"loading", "", true, ""},
				{"error", "", false, "Load failed"},
				{"all-again", "", false, ""},
			} {
				s.Query.Set(step.query)
				o.Loading, o.Error = prop.Flag(step.loading), prop.Str(step.errText)
				publish()
				tt.Frame()
				panel, ok := tt.AccessByRole(ui.RoleDialog, "Commands")
				if !ok {
					t.Fatalf("%s: dialog disappeared", step.name)
				}
				input, ok := tt.AccessByRole(ui.RoleComboBox, "Commands")
				if !ok {
					t.Fatalf("%s: query input disappeared", step.name)
				}
				if math.Abs(float64(panel.Bounds.Y-panel0.Bounds.Y)) > 0.5 || math.Abs(float64(input.Bounds.Y-input0.Bounds.Y)) > 0.5 {
					t.Fatalf("%s: dialog jumped vertically: panel Y %v -> %v, input Y %v -> %v",
						step.name, panel0.Bounds.Y, panel.Bounds.Y, input0.Bounds.Y, input.Bounds.Y)
				}
				if panel.Bounds.Y < 11.5 || panel.Bounds.Y+panel.Bounds.H > float32(size[1])-11.5 {
					t.Fatalf("%s: panel out of viewport bounds: %+v", step.name, panel.Bounds)
				}
			}
		})
	}
}
