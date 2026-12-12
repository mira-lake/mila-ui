package composer_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/slider"
)

func checkExecutionOptions(t *testing.T, tt *testkit.Harness, want ...string) {
	t.Helper()
	var got []string
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleListItem {
			got = append(got, n.Name)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("options = %q, want %q", got, want)
	}
}

func TestExecutionCatalogMatchesEditedFields(t *testing.T) {
	state := composer.ExecutionState{Query: "  ÉChO  "}
	opts := composer.ExecutionOptions{
		Models:    []composer.ExecutionModel{{ID: "base", Label: "Model"}},
		Providers: []composer.ExecutionProvider{{ID: "empty", Label: "Empty"}},
	}
	rev := ui.NewSignal(0)
	tt := newComposerTester(t, 700, 500, false, func() {
		composer.ExecutionPanel(&state, composer.ExecutionOptions{OptionsFunc: func() composer.ExecutionOptions { rev.Get(); return opts }}, 0)
	})

	m := &opts.Models[0]
	for _, field := range []*string{&m.Label, &m.ShortLabel, &m.Provider, &m.ProviderID, &m.Meta, &m.ID} {
		before := *field
		*field = "Signal-écho"
		rev.Set(rev.Peek() + 1)
		tt.Frame()
		checkExecutionOptions(t, tt, m.Label)
		*field = before
		rev.Set(rev.Peek() + 1)
		tt.Frame()
		checkExecutionOptions(t, tt)
	}

	m.Label, m.ShortLabel = "Model AB", "CD"
	state.Query = "b c"
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	checkExecutionOptions(t, tt, "Model AB")
	state.Query = "c b"
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	checkExecutionOptions(t, tt)
	state.Query = " \t "
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	checkExecutionOptions(t, tt)
	m.ProviderID = "empty"
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	checkExecutionOptions(t, tt, "Model AB")
	opts.Models = append(opts.Models, composer.ExecutionModel{ID: "next", Label: "Second model"})
	opts.Providers = nil
	state.Query = "b c"
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	checkExecutionOptions(t, tt, "Model AB")
	state.Query = ""
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	checkExecutionOptions(t, tt, "Model AB", "Second model")
}

func TestExecutionCatalogUsesCurrentOwners(t *testing.T) {
	for _, entry := range []string{"picker", "panel"} {
		t.Run(entry, func(t *testing.T) {
			var state composer.ExecutionState
			var actions []string
			record := func(action string) func(string) {
				return func(id string) { actions = append(actions, action+" "+id) }
			}
			levelLabel := "First level"
			panelLevelLabel := ""
			opts := composer.ExecutionOptions{
				Providers: []composer.ExecutionProvider{{ID: "east", Label: "East"}, {ID: "west", Label: "West"}},
				Models: []composer.ExecutionModel{
					{ID: "a", ProviderID: "east", Label: "Twin", Favorite: true, Meta: "8k ctx",
						SupportedEfforts: []slider.ReasoningLevel{{ID: "low"}}},
					{ID: "b", ProviderID: "west", Label: "TWIN", Meta: "16k context"},
				},
				ModelID: "a", OnModelChange: record("old model"), OnEffortChange: record("old level"),
				OnToggleFavorite: record("old star"), ReduceMotion: true,
			}
			rev := ui.NewSignal(0)
			tt := newComposerTester(t, 740, 560, false, func() {
				settings := composer.ExecutionOptions{OptionsFunc: func() composer.ExecutionOptions {
					rev.Get()
					frameOpts := opts
					frameOpts.Models = slices.Clone(opts.Models)
					for i := range frameOpts.Models {
						if frameOpts.Models[i].ID == "a" && levelLabel != "" {
							lbl := levelLabel
							frameOpts.Models[i].RenderLevel = func(ctx composer.ExecutionLevelContext) {
								ui.ButtonBase().Style(s.Width(100), s.Height(24)).Label(lbl).OnClick(func() {
									ctx.OnSelect(ctx.Levels[0].ID)
								})
							}
						}
					}
					if panelLevelLabel != "" {
						lbl := panelLevelLabel
						frameOpts.RenderLevel = func(ctx composer.ExecutionLevelContext) {
							ui.ButtonBase().Style(s.Width(100), s.Height(24)).Label(lbl).OnClick(func() {
								ctx.OnSelect(ctx.Levels[0].ID)
							})
						}
					}
					return frameOpts
				}}
				if entry == "picker" {
					composer.ExecutionPicker(&state, settings)
				} else {
					composer.ExecutionPanel(&state, settings, 0)
				}
			})
			if entry == "picker" {
				click(t, tt, "Twin")
			}
			click(t, tt, "Search models…")
			tt.Type("twin")
			checkExecutionOptions(t, tt, "Twin", "TWIN")
			describe := func(label, want string) {
				t.Helper()
				got, ok := tt.AccessByRole(ui.RoleListItem, label)
				if !ok || got.Description != want {
					t.Fatalf("%q description = %q, present = %v, want %q", label, got.Description, ok, want)
				}
			}
			describe("Twin", "East · 8k")
			describe("TWIN", "West · 16k")

			opts.Providers[0].Label = "East channel"
			opts.Models[0].Disabled = true
			opts.OnModelChange = record("model")
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			describe("Twin", "East channel · 8k")
			tt.Key(0, ui.KeyEnter)
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)

			opts.Models = slices.Clone(opts.Models)
			slices.Reverse(opts.Models)
			opts.Providers = slices.Clone(opts.Providers)
			opts.Providers[1].Badge = "W2"
			levelLabel = "New level"
			opts.Models[1].SupportedEfforts = []slider.ReasoningLevel{{ID: "high"}}
			opts.OnEffortChange = record("level")
			opts.OnToggleFavorite = record("star")
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			checkExecutionOptions(t, tt, "TWIN", "Twin")
			describe("TWIN", "W2 · 16k")
			click(t, tt, "New level")

			levelLabel = ""
			panelLevelLabel = "Panel level"
			opts.Models[1].ProviderID = "west"
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			describe("Twin", "W2 · 8k")
			opts.Providers[1].Badge = ""
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			describe("Twin", "8k")
			describe("TWIN", "16k")
			click(t, tt, "Panel level")

			click(t, tt, "Favorites")
			checkExecutionOptions(t, tt, "Twin")
			opts.Models[0].Favorite, opts.Models[1].Favorite = true, false
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			checkExecutionOptions(t, tt, "TWIN")
			row := executionBounds(t, tt, ui.RoleListItem, "TWIN")
			tt.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
			click(t, tt, "Unfavorite TWIN")

			row = executionBounds(t, tt, ui.RoleListItem, "TWIN")
			x, y := row.X+row.W/2, row.Y+row.H/2
			tt.Press(ui.Point{X: x, Y: y}, 0)
			opts.OnModelChange = record("latest model")
			rev.Set(rev.Peek() + 1)
			tt.Release(ui.Point{X: x, Y: y})
			tt.Press(ui.Point{X: x, Y: y}, 0)
			opts.Models[0].ID = "replacement"
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			tt.Release(ui.Point{X: x, Y: y})
			click(t, tt, "TWIN")
			if want := []string{"model b", "model b", "level high", "level high", "star b", "latest model b", "latest model replacement"}; !slices.Equal(actions, want) {
				t.Fatalf("actions = %q, want %q", actions, want)
			}

			click(t, tt, "Search models…")
			tt.Type("twin")
			opts.Models = opts.Models[:1]
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			checkExecutionOptions(t, tt, "TWIN")
			opts.Models = nil
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			checkExecutionOptions(t, tt)
			if state.Open {
				t.Fatal("empty catalog kept the picker open")
			}
			state.Close()
			opts.RenderLevel = nil
			opts.Models = []composer.ExecutionModel{{ID: "c", Label: "New model", ProviderID: "new"}}
			opts.Providers = []composer.ExecutionProvider{{ID: "new", Label: "New provider"}}
			opts.ModelID, opts.ProviderID = "c", "new"
			rev.Set(rev.Peek() + 1)
			tt.SettleFrames(2)
			if entry == "picker" {
				click(t, tt, "New model")
			}
			checkExecutionOptions(t, tt, "New model")
		})
	}
}
