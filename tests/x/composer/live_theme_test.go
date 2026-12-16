package composer_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestLiveThemeExecutionSearch(t *testing.T) {
	var state, next composer.ExecutionState
	t.Cleanup(state.Dismiss)
	t.Cleanup(next.Dismiss)
	owner := ui.NewSignal(&state)
	app := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
	var field *ui.TextInputElement
	mounts := 0
	tt := newTester(t, func() {
		theme.WithAppearance(app, func() {
			ui.DynamicOn(owner.Get, func(st *composer.ExecutionState) {
				composer.ExecutionPicker(st, composer.ExecutionOptions{
					Models:  modelsVal([]composer.ExecutionModel{{ID: "alpha", Label: "Alpha"}}),
					ModelID: prop.Str("alpha"),
					OnSearchInput: func(inp *ui.TextInputElement) {
						mounts++
						field = inp
					},
				})
			})
		}).Style(s.Padding(24))
	}, 760, 560, testkit.WithReduceMotion(true))
	click(t, tt, "Alpha")
	click(t, tt, "Search models…")
	tt.Type("Alpha")
	tt.Key(0, ui.KeyLeft)
	tt.Key(ui.Shift, ui.KeyLeft)
	tt.Key(ui.Shift, ui.KeyLeft)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack, theme.AppearanceLight} {
		app.Set(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
		tt.SettleFrames(2)
		if mounts != 1 || !state.Open || !field.Focused() || state.Query != "Alpha" {
			t.Fatalf("theme %v: mounts=%d open=%t query=%q", mode, mounts, state.Open, state.Query)
		}
		row, ok := tt.AccessByRole(ui.RoleListItem, "Alpha")
		if !ok {
			t.Fatal("missing filtered model")
		}
		r := row.Bounds
		got := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
		tok := app.Peek().Tokens()
		want := theme.Composite(tok.Selection.Surface, theme.Composite(tok.Surface.Subtle, tok.Surface.Canvas))
		if tok.Traits.FlatRestingSurfaces {
			want = tok.Surface.Canvas
		}
		if !composerColorNear(got, want) {
			t.Errorf("%v: model row pixel %v, want %v", mode, got, want)
		}
	}
	tt.SetLocale("zh-Hans")
	if mounts != 1 || !tt.Focused("搜索模型…") {
		t.Fatal("search field lost focus or failed to update its label")
	}
	tt.Type("to")
	if state.Query != "Altoa" {
		t.Fatalf("search lost insertion point: %q", state.Query)
	}
	owner.Set(&next)
	tt.SettleFrames(2)
	if field.Valid() || state.Open || state.Query != "" || next.Open || next.Query != "" {
		t.Fatal("search survived a change of execution owner")
	}
}

func TestLiveThemeMenuFocus(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	app := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
	tt := newTester(t, func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(24)).Children(func() {
			composer.Composer(state, composer.Options{
				Toolbar: composer.ToolbarOptions{Actions: actionsVal([]composer.ToolbarAction{
					{ID: "first", Label: "First"},
					{ID: "second", Label: "Second", Description: "Another action", Pinnable: true},
				})},
			})
		})
	}, 720, 520, testkit.WithReduceMotion(true))
	click(t, tt, "More actions")
	if err := tt.Focus("Second"); err != nil {
		t.Fatal(err)
	}
	app.Set(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack}))
	tt.SettleFrames(2)
	item, ok := tt.AccessByRole(ui.RoleButton, "Second")
	if !ok || !item.Focused {
		t.Fatalf("menu item after theme change: present=%t focused=%t", ok, item.Focused)
	}
	r := item.Bounds
	got := tt.Image().RGBAAt(int(r.X+r.W-12), int(r.Y+r.H/2))
	if !composerColorNear(got, app.Peek().Tokens().Surface.Canvas) {
		t.Fatalf("menu row retained its old fill: %v", got)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Pin Second to toolbar") {
		t.Fatal("Tab did not move to the pin")
	}
}

func TestLiveThemeGoalMetrics(t *testing.T) {
	var state composer.GoalState
	t.Cleanup(state.Dismiss)
	app := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
	ratio := ui.NewSignal(.5)
	tt := newTester(t, func() {
		theme.AdoptAppearance(app)
		composer.GoalPopover(&state, composer.GoalOptions{
			Status:      goalStatusVal(composer.GoalPaused),
			Title:       prop.Str("Current goal"),
			Summary:     prop.Str("In progress"),
			Elapsed:     prop.Str("3m"),
			BudgetRatio: ratio.Get,
			OnResume:    func() {},
		})
	}, 640, 480, testkit.WithReduceMotion(true))
	click(t, tt, "Goal")
	tt.MustFocus("Resume")
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack, theme.AppearanceLight} {
		app.Set(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
		tt.SettleFrames(2)
		if !tt.Focused("Resume") || !tt.HasText("3m") {
			t.Fatalf("%v: lost the goal panel focus or metric", mode)
		}
		tok := app.Peek().Tokens()
		for _, tc := range []struct {
			ratio float64
			label string
			ink   s.Color
		}{{.5, "50%", tok.Status.Info.Mark}, {.9, "90%", tok.Status.Danger.Mark}} {
			ratio.Set(tc.ratio)
			tt.SettleFrames(2)
			r, ok := tt.Find("Budget")
			if !ok || !tt.HasText(tc.label) {
				t.Fatalf("missing budget or %s", tc.label)
			}
			img := tt.Image()
			found := false
			for y := int(r.Y + r.H); y < int(r.Y+r.H)+12; y++ {
				if composerColorNear(img.RGBAAt(int(r.X+r.W/2), y), tc.ink) {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("%v: no %v budget fill under %s", mode, tc.ink, tc.label)
			}
		}
	}
}

func TestExecutionDismissFocus(t *testing.T) {
	for _, closeBy := range []string{"outside field", "outside while searching", "outside button", "empty space", "escape", "confirm"} {
		t.Run(closeBy, func(t *testing.T) {
			var state composer.ExecutionState
			t.Cleanup(state.Dismiss)
			value := ui.NewSignal("")
			selected := ""
			tt := newTester(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(8)).Children(func() {
					ui.TextInput(value).Label("Draft")
					ui.Button("Outside")
					ui.Spacer()
					composer.ExecutionPicker(&state, composer.ExecutionOptions{
						Models:  modelsVal([]composer.ExecutionModel{{ID: "alpha", Label: "Alpha"}}),
						ModelID: prop.Str("alpha"), SearchPlaceholder: prop.Str("Filter models"),
						OnModelChange: func(id string) {
							selected = id
							state.Dismiss()
						},
					})
				})
			}, 760, 600, testkit.WithReduceMotion(true))
			click(t, tt, "Alpha")
			click(t, tt, "Filter models")
			tt.Type("Al")
			if closeBy == "confirm" {
				tt.Key(0, ui.KeyEnter)
				if selected != "alpha" {
					t.Fatalf("confirmed model = %q", selected)
				}
			} else if closeBy == "outside while searching" {
				click(t, tt, "Draft")
			} else {
				tt.Key(0, ui.KeyEscape)
				if !state.Open || state.Query != "" {
					t.Fatal("first Escape should collapse search only")
				}
				switch closeBy {
				case "outside field":
					click(t, tt, "Draft")
				case "outside button":
					click(t, tt, "Outside")
				case "empty space":
					draftRect, ok := tt.Find("Draft")
					if !ok {
						t.Fatal("missing Draft field")
					}
					tt.ClickAt(ui.Point{X: max(float32(2), draftRect.X/4), Y: max(float32(2), draftRect.Y/4)})
				case "escape":
					tt.Key(0, ui.KeyEscape)
				}
			}
			tt.Frame()
			if state.Open {
				t.Fatal("picker stayed open")
			}
			switch closeBy {
			case "outside field", "outside while searching":
				tt.Type("next")
				if !tt.Focused("Draft") || value.Peek() != "next" {
					t.Fatalf("outside field lost focus, text = %q", value.Peek())
				}
			case "outside button":
				if !tt.Focused("Outside") {
					t.Fatal("outside button lost focus")
				}
			default:
				if !tt.Focused("Alpha") {
					t.Fatal("focus did not return to the trigger")
				}
			}
		})
	}
}

func TestLiveThemeCompletionFilter(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	mode := ui.NewSignal(theme.AppearanceLight)
	tt := newTester(t, func() {
		theme.Adopt(mode)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Padding(16)).Children(func() {
			composer.Composer(state, composer.Options{
				Completion: composer.CompletionOptions{Items: itemsVal([]composer.CompletionItem{
					{ID: "notes", Trigger: composer.TriggerMention, Label: "notes.md", ShortToken: "notes.md"},
				})},
				Toolbar: composer.ToolbarOptions{Actions: actionsVal([]composer.ToolbarAction{
					{ID: "references", Label: "References", Completion: composer.TriggerMention},
				})},
			})
		})
	}, 640, 480, testkit.WithReduceMotion(true))
	click(t, tt, "More actions")
	click(t, tt, "References")
	tt.Type("nt")
	tt.Key(0, ui.KeyLeft)
	mode.Set(theme.AppearanceBlack)
	tt.SettleFrames(2)
	field, ok := tt.AccessByRole(ui.RoleTextField, "Filter…")
	if !ok || !field.Focused {
		t.Fatal("completion filter lost focus after a palette change")
	}
	r := field.Bounds
	got := tt.Image().RGBAAt(int(r.X+r.W*.7), int(r.Y+r.H/2))
	if !composerColorNear(got, theme.Resolve(theme.AppearanceBlack, false).Surface.Inset) {
		t.Errorf("completion filter kept its previous background: %v", got)
	}
	tt.Type("o")
	field, ok = tt.AccessByRole(ui.RoleTextField, "Filter…")
	if !ok || !field.Focused || field.Value != "not" {
		t.Fatalf("filter after insertion: focused=%t value=%q", field.Focused, field.Value)
	}
	tt.Key(0, ui.KeyEscape)
	tt.SetLocale("zh-Hans")
	click(t, tt, "更多操作")
	click(t, tt, "References")
	tt.Type("not")
	field, ok = tt.AccessByRole(ui.RoleTextField, "筛选…")
	if !ok || !field.Focused || field.Value != "not" {
		t.Fatalf("localized filter after insertion: focused=%t value=%q", field.Focused, field.Value)
	}
}
