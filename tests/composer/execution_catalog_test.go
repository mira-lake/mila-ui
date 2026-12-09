package composer_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/slider"
)

func checkExecutionOptions(t *testing.T, tt *ui.Tester, want ...string) {
	t.Helper()
	var got []string
	for _, n := range tt.AccessAll() {
		if n.Role == ui.RoleOption {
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
	tt := newComposerTester(700, 500, false, func(c *ui.Context) {
		composer.ExecutionPanel(c, &state, opts, 0)
	})

	m := &opts.Models[0]
	for _, field := range []*string{&m.Label, &m.ShortLabel, &m.Provider, &m.ProviderID, &m.Meta, &m.ID} {
		before := *field
		*field = "Signal-écho"
		tt.Frame()
		checkExecutionOptions(t, tt, m.Label)
		*field = before
		tt.Frame()
		checkExecutionOptions(t, tt)
	}

	m.Label, m.ShortLabel = "Model AB", "CD"
	state.Query = "b c"
	tt.Frame()
	checkExecutionOptions(t, tt, "Model AB")
	state.Query = "c b"
	tt.Frame()
	checkExecutionOptions(t, tt)
	state.Query = " \t "
	tt.Frame()
	checkExecutionOptions(t, tt)
	m.ProviderID = "empty"
	tt.Frame()
	checkExecutionOptions(t, tt, "Model AB")
	opts.Models = append(opts.Models, composer.ExecutionModel{ID: "next", Label: "Second model"})
	opts.Providers = nil
	state.Query = "b c"
	tt.Frame()
	checkExecutionOptions(t, tt, "Model AB")
	state.Query = ""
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
			tt := newComposerTester(740, 560, false, func(c *ui.Context) {
				frameOpts := opts
				frameOpts.Models = slices.Clone(opts.Models)
				for i := range frameOpts.Models {
					if frameOpts.Models[i].ID == "a" && levelLabel != "" {
						lbl := levelLabel
						frameOpts.Models[i].RenderLevel = func(ctx composer.ExecutionLevelContext) {
							ui.ButtonBase(c).Size(100, 24).Label(lbl).OnClick(func() {
								ctx.OnSelect(ctx.Levels[0].ID)
							})
						}
					}
				}
				if panelLevelLabel != "" {
					lbl := panelLevelLabel
					frameOpts.RenderLevel = func(ctx composer.ExecutionLevelContext) {
						ui.ButtonBase(c).Size(100, 24).Label(lbl).OnClick(func() {
							ctx.OnSelect(ctx.Levels[0].ID)
						})
					}
				}
				if entry == "picker" {
					composer.ExecutionPicker(c, &state, frameOpts)
				} else {
					composer.ExecutionPanel(c, &state, frameOpts, 0)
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
				got, ok := tt.AccessByRole(ui.RoleOption, label)
				if !ok || got.Description != want {
					t.Fatalf("%q description = %q, present = %v, want %q", label, got.Description, ok, want)
				}
			}
			describe("Twin", "East · 8k")
			describe("TWIN", "West · 16k")

			opts.Providers[0].Label = "East channel"
			opts.Models[0].Disabled = true
			opts.OnModelChange = record("model")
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
			tt.Frame()
			checkExecutionOptions(t, tt, "TWIN", "Twin")
			describe("TWIN", "W2 · 16k")
			click(t, tt, "New level")

			levelLabel = ""
			panelLevelLabel = "Panel level"
			opts.Models[1].ProviderID = "west"
			tt.Frame()
			describe("Twin", "W2 · 8k")
			opts.Providers[1].Badge = ""
			tt.Frame()
			describe("Twin", "8k")
			describe("TWIN", "16k")
			click(t, tt, "Panel level")

			click(t, tt, "Favorites")
			checkExecutionOptions(t, tt, "Twin")
			opts.Models[0].Favorite, opts.Models[1].Favorite = true, false
			tt.Frame()
			checkExecutionOptions(t, tt, "TWIN")
			row := executionBounds(t, tt, ui.RoleOption, "TWIN")
			tt.Move(row.X+row.W/2, row.Y+row.H/2)
			click(t, tt, "Unfavorite TWIN")

			row = executionBounds(t, tt, ui.RoleOption, "TWIN")
			x, y := row.X+row.W/2, row.Y+row.H/2
			tt.Press(x, y)
			opts.OnModelChange = record("latest model")
			tt.Release(x, y)
			tt.Press(x, y)
			opts.Models[0].ID = "replacement"
			tt.Frame()
			tt.Release(x, y)
			click(t, tt, "TWIN")
			if want := []string{"model b", "model b", "level high", "level high", "star b", "latest model b", "latest model replacement"}; !slices.Equal(actions, want) {
				t.Fatalf("actions = %q, want %q", actions, want)
			}

			click(t, tt, "Search models…")
			tt.Type("twin")
			opts.Models = opts.Models[:1]
			tt.Frame()
			checkExecutionOptions(t, tt, "TWIN")
			opts.Models = nil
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
			tt.Frame()
			if entry == "picker" {
				click(t, tt, "New model")
			}
			checkExecutionOptions(t, tt, "New model")
		})
	}
}
