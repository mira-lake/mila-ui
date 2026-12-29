package reorderablelistexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	reorderablelistexamples "github.com/mira-lake/mila-ui/examples/reorderablelist"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestReorderableListExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("ReorderList-07", func(t *testing.T) {
		tiles := ui.NewSignalFunc([]reorderlist.GridItem{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}}, nil)
		selected := ui.NewSignal("")
		var opened string
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			reorderablelistexamples.ReorderableGrid01(tiles, selected, func(id string) { opened = id })
		}, 540, 340)
		defer tt.Close()
		if err := tt.Click("First"); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Alt, ui.KeyDown)
		if opened != "a" || tiles.Peek()[1].ID != "a" {
			t.Fatalf("activation %q, order %v", opened, tiles.Peek())
		}
	})
	t.Run("ReorderList-06", func(t *testing.T) {
		m := &reorderablelistexamples.PriorityModel{Items: ui.NewSignalFunc([]reorderlist.Item{{ID: "one", Title: "First", Detail: "Available"}, {ID: "two", Title: "Second"}}, nil)}
		tt := ui.NewTester(func() { theme.AdoptAppearance(app); reorderablelistexamples.ReorderableList06(m) }, 540, 340)
		defer tt.Close()
		if !tt.HasText("First") || !tt.HasText("Available") {
			t.Fatal("missing header or body")
		}
	})

	t.Run("ReorderList-01", func(t *testing.T) {
		model := &reorderablelistexamples.PriorityModel{
			Items: ui.NewSignalFunc([]reorderlist.Item{
				{ID: "model-opus", Title: "Claude Opus 4.6", Detail: "Architecture review", Icon: icons.Sparkles()},
				{ID: "model-gpt", Title: "GPT-5.4 Thinking", Detail: "Structured code edits", Icon: icons.Cpu()},
				{ID: "model-gemini", Title: "Gemini 3.1 Pro", Detail: "Long-context retrieval", Icon: icons.Compass()},
			}, nil),
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				reorderablelistexamples.ReorderableList01(model)
			})
		}, 640, 420)
		defer tt.Close()
		model.List.FocusHandle("model-opus")
		tt.Frame()
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if got := model.Items.Peek()[0].ID; got != "model-gpt" {
			t.Fatalf("first item after KeyDown = %q, want model-gpt", got)
		}
	})

	t.Run("ReorderList-02", func(t *testing.T) {
		enabled := ui.NewSignal(true)
		model := &reorderablelistexamples.CommandModel{
			Entries: ui.NewSignalFunc([]reorderablelistexamples.CommandEntry{
				{ID: "cmd-review", Title: "Review diff", Detail: "Inspect staged changes", Shortcut: "⌘⇧R", Enabled: enabled},
				{ID: "cmd-guard", Title: "Safety check", Detail: "Pinned rule", Shortcut: "⌘⇧G", Enabled: ui.NewSignal(true), Locked: true},
			}, nil),
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				reorderablelistexamples.ReorderableList02(model)
			})
		}, 680, 420)
		defer tt.Close()
		if err := tt.Click("Remove Review diff"); err != nil {
			t.Fatalf("click Remove: %v", err)
		}
		if got := len(model.Entries.Peek()); got != 1 {
			t.Fatalf("entries after remove = %d, want 1", got)
		}
	})

	t.Run("ReorderList-03", func(t *testing.T) {
		model := &reorderablelistexamples.PriorityModel{
			Items: ui.NewSignalFunc([]reorderlist.Item{
				{ID: "a", Title: "Alpha"},
				{ID: "b", Title: "Beta"},
			}, nil),
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				reorderablelistexamples.ReorderableList03(model)
			})
		}, 560, 360)
		defer tt.Close()
		if _, ok := tt.AccessByRole(ui.RoleList, "Compact command order"); !ok {
			t.Fatal("missing compact list")
		}
	})

	t.Run("ReorderList-04", func(t *testing.T) {
		model := &reorderablelistexamples.GroupsModel{
			Groups: ui.NewSignalFunc([]reorderlist.Group{
				{ID: "favorites", Title: "Favorites", Items: []reorderlist.Item{{ID: "cmd-a", Title: "Format"}}},
				{ID: "available", Title: "Available", Items: []reorderlist.Item{{ID: "cmd-b", Title: "Lint"}}},
			}, nil),
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				reorderablelistexamples.ReorderableList04(model)
			})
		}, 560, 460)
		defer tt.Close()
		if !tt.HasText("Favorites") || !tt.HasText("Lint") {
			t.Fatal("missing grouped items")
		}
	})

	t.Run("ReorderList-05", func(t *testing.T) {
		model := &reorderablelistexamples.VisibilityModel{
			Groups: ui.NewSignalFunc([]reorderlist.Group{
				{ID: "visible", Title: "Visible", Items: []reorderlist.Item{{ID: "m1", Title: "Sol"}}},
				{ID: "hidden", Title: "Hidden", Items: []reorderlist.Item{{ID: "m2", Title: "Nova"}}},
			}, nil),
			Visible: map[string]*ui.Signal[bool]{
				"m1": ui.NewSignal(true),
				"m2": ui.NewSignal(false),
			},
			FastMode: map[string]bool{"m1": true},
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
				reorderablelistexamples.ReorderableList05(model)
			})
		}, 680, 480)
		defer tt.Close()
		fastCount := 0
		for _, txt := range tt.Texts() {
			if txt == "Fast mode" {
				fastCount++
			}
		}
		if fastCount != 1 {
			t.Fatalf("Fast mode tag count = %d, want 1 (selective)", fastCount)
		}
		model.Groups.Set(reorderlist.MoveToGroup(model.Groups.Peek(), "m2", "visible", -1))
		tt.Frame()
		if sw, ok := tt.AccessByRole(ui.RoleSwitch, "Show Nova"); !ok || !sw.Checked {
			t.Error("Nova switch does not reflect external move")
		}
		if !model.Visible["m2"].Peek() {
			t.Fatal("external move left Nova switched off")
		}
		if err := tt.Click("Show Sol"); err != nil {
			t.Fatalf("click Show Sol: %v", err)
		}
		if model.Visible["m1"].Peek() {
			t.Fatal("m1 should now be hidden")
		}
	})
}
