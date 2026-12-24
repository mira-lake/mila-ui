package composer_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/x/composer"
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
	models := []composer.ExecutionModel{{ID: "base", Label: "Model"}}
	providers := []composer.ExecutionProvider{{ID: "empty", Label: "Empty"}}
	rev := ui.NewSignal(0)
	tt := newComposerTester(t, 700, 500, false, func() {
		composer.ExecutionPanel(&state, composer.ExecutionOptions{
			Models:    func() []composer.ExecutionModel { rev.Get(); return models },
			Providers: func() []composer.ExecutionProvider { rev.Get(); return providers },
		}, 0)
	})

	m := &models[0]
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
	models = append(models, composer.ExecutionModel{ID: "next", Label: "Second model"})
	providers = nil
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
			providers := []composer.ExecutionProvider{{ID: "east", Label: "East"}, {ID: "west", Label: "West"}}
			models := []composer.ExecutionModel{
				{ID: "a", ProviderID: "east", Label: "Twin", Favorite: true, Meta: "8k ctx",
					SupportedEfforts: []slider.ReasoningLevel{{ID: "low"}}},
				{ID: "b", ProviderID: "west", Label: "TWIN", Meta: "16k context"},
			}
			modelID := "a"
			providerID := ""
			onModel := record("old model")
			onEffort := record("old level")
			onStar := record("old star")
			hasPanelLevel := true
			rev := ui.NewSignal(0)
			tt := newComposerTester(t, 740, 560, false, func() {
				withReducedMotion(func() {
					var panelRenderer composer.ExecutionLevelRenderer
					panelRenderer = func(ctx ui.Reader[*composer.ExecutionLevelContext]) {
						ui.Dynamic(func() {
							rev.Get()
							lbl := panelLevelLabel
							if lbl == "" {
								return
							}
							ui.ButtonBase().Style(s.Width(100), s.Height(24)).Label(lbl).OnClick(func() {
								c := ctx.Peek()
								c.OnSelect(c.Levels[0].ID)
							})
						})
					}
					ui.DynamicOn(func() bool { rev.Get(); return hasPanelLevel }, func(usePanelLevel bool) {
						settings := composer.ExecutionOptions{
							Providers: func() []composer.ExecutionProvider { rev.Get(); return providers },
							Models: func() []composer.ExecutionModel {
								rev.Get()
								out := slices.Clone(models)
								for i := range out {
									if out[i].ID == "a" && levelLabel != "" {
										out[i].RenderLevel = func(ctx ui.Reader[*composer.ExecutionLevelContext]) {
											ui.Dynamic(func() {
												rev.Get()
												lbl := levelLabel
												ui.ButtonBase().Style(s.Width(100), s.Height(24)).Label(lbl).OnClick(func() {
													c := ctx.Peek()
													c.OnSelect(c.Levels[0].ID)
												})
											})
										}
									}
								}
								return out
							},
							ModelID:          func() string { rev.Get(); return modelID },
							ProviderID:       func() string { rev.Get(); return providerID },
							OnModelChange:    func(id string) { onModel(id) },
							OnEffortChange:   func(id string) { onEffort(id) },
							OnToggleFavorite: func(id string) { onStar(id) },
						}
						if usePanelLevel {
							settings.RenderLevel = panelRenderer
						}
						if entry == "picker" {
							composer.ExecutionPicker(&state, settings)
						} else {
							composer.ExecutionPanel(&state, settings, 0)
						}
					})
				})
			})
			_ = prop.Str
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

			providers[0].Label = "East channel"
			models[0].Disabled = true
			onModel = record("model")
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			describe("Twin", "East channel · 8k")
			tt.Key(0, ui.KeyEnter)
			tt.Key(0, ui.KeyDown)
			tt.Key(0, ui.KeyEnter)

			models = slices.Clone(models)
			slices.Reverse(models)
			providers = slices.Clone(providers)
			providers[1].Badge = "W2"
			levelLabel = "New level"
			models[1].SupportedEfforts = []slider.ReasoningLevel{{ID: "high"}}
			onEffort = record("level")
			onStar = record("star")
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			checkExecutionOptions(t, tt, "TWIN", "Twin")
			describe("TWIN", "W2 · 16k")
			click(t, tt, "New level")

			levelLabel = ""
			panelLevelLabel = "Panel level"
			models[1].ProviderID = "west"
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			describe("Twin", "W2 · 8k")
			providers[1].Badge = ""
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			describe("Twin", "8k")
			describe("TWIN", "16k")
			click(t, tt, "Panel level")

			click(t, tt, "Favorites")
			checkExecutionOptions(t, tt, "Twin")
			models[0].Favorite, models[1].Favorite = true, false
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			checkExecutionOptions(t, tt, "TWIN")
			row := executionBounds(t, tt, ui.RoleListItem, "TWIN")
			tt.MoveTo(ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2})
			click(t, tt, "Unfavorite TWIN")

			row = executionBounds(t, tt, ui.RoleListItem, "TWIN")
			x, y := row.X+row.W/2, row.Y+row.H/2
			tt.Press(ui.Point{X: x, Y: y}, 0)
			onModel = record("latest model")
			rev.Set(rev.Peek() + 1)
			tt.Release(ui.Point{X: x, Y: y})
			tt.Press(ui.Point{X: x, Y: y}, 0)
			models[0].ID = "replacement"
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			tt.Release(ui.Point{X: x, Y: y})
			click(t, tt, "TWIN")
			if want := []string{"model b", "model b", "level high", "level high", "star b", "latest model b", "latest model replacement"}; !slices.Equal(actions, want) {
				t.Fatalf("actions = %q, want %q", actions, want)
			}

			click(t, tt, "Search models…")
			tt.Type("twin")
			models = models[:1]
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			checkExecutionOptions(t, tt, "TWIN")
			models = nil
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			checkExecutionOptions(t, tt)
			executionBounds(t, tt, ui.RoleButton, "East channel")
			if entry == "picker" && !state.Open {
				t.Fatal("picker closed while providers were still available")
			}
			providers = nil
			rev.Set(rev.Peek() + 1)
			tt.Frame()
			if state.Open {
				t.Fatal("empty catalog kept the picker open")
			}
			state.Dismiss()
			hasPanelLevel = false
			models = []composer.ExecutionModel{{ID: "c", Label: "New model", ProviderID: "new"}}
			providers = []composer.ExecutionProvider{{ID: "new", Label: "New provider"}}
			modelID, providerID = "c", "new"
			rev.Set(rev.Peek() + 1)
			tt.SettleFrames(2)
			if entry == "picker" {
				click(t, tt, "New model")
			}
			checkExecutionOptions(t, tt, "New model")
		})
	}
}
