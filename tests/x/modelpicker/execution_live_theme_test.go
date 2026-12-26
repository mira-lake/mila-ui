package modelpicker_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestLiveThemeExecutionSearch(t *testing.T) {
	var state, next modelpicker.State
	t.Cleanup(state.Dismiss)
	t.Cleanup(next.Dismiss)
	owner := ui.NewSignal(&state)
	app := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
	var field *ui.TextInputElement
	mounts := 0
	tt := testkit.NewDeferred(t, func() {
		theme.WithAppearance(app, func() {
			ui.DynamicOn(owner.Get, func(st *modelpicker.State) {
				modelpicker.Picker(st, modelpicker.Options{
					Models:  testkit.Fixed([]modelpicker.Model{{ID: "alpha", Label: "Alpha"}}),
					ModelID: prop.Str("alpha"),
					OnSearchInput: func(inp *ui.TextInputElement) {
						mounts++
						field = inp
					},
				})
			})
		}).Style(s.Padding(24))
	}, 760, 560, testkit.WithReduceMotion(true))
	tt.MustClick("Alpha")
	tt.MustClick("Search models…")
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
		if !testkit.ColorNear(got, want) {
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

func TestExecutionDismissFocus(t *testing.T) {
	for _, closeBy := range []string{"outside field", "outside while searching", "outside button", "empty space", "escape", "confirm"} {
		t.Run(closeBy, func(t *testing.T) {
			var state modelpicker.State
			t.Cleanup(state.Dismiss)
			value := ui.NewSignal("")
			selected := ""
			tt := testkit.NewDeferred(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(8)).Children(func() {
					ui.TextInput(value).Label("Draft")
					ui.Button("Outside")
					ui.Spacer()
					modelpicker.Picker(&state, modelpicker.Options{
						Models:  testkit.Fixed([]modelpicker.Model{{ID: "alpha", Label: "Alpha"}}),
						ModelID: prop.Str("alpha"), SearchPlaceholder: prop.Str("Filter models"),
						OnModelChange: func(id string) {
							selected = id
							state.Dismiss()
						},
					})
				})
			}, 760, 600, testkit.WithReduceMotion(true))
			tt.MustClick("Alpha")
			tt.MustClick("Filter models")
			tt.Type("Al")
			if closeBy == "confirm" {
				tt.Key(0, ui.KeyEnter)
				if selected != "alpha" {
					t.Fatalf("confirmed model = %q", selected)
				}
			} else if closeBy == "outside while searching" {
				tt.MustClick("Draft")
			} else {
				tt.Key(0, ui.KeyEscape)
				if !state.Open || state.Query != "" {
					t.Fatal("first Escape should collapse search only")
				}
				switch closeBy {
				case "outside field":
					tt.MustClick("Draft")
				case "outside button":
					tt.MustClick("Outside")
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
