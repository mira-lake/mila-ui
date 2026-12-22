package composer_test

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestExecutionActiveModelFollowsCatalog(t *testing.T) {
	for _, initial := range []string{"", "alpha"} {
		t.Run("initial "+initial, func(t *testing.T) {
			var state composer.ExecutionState
			t.Cleanup(state.Dismiss)
			selected := ui.NewSignal(initial)
			removed := ui.NewSignal(false)
			models := []composer.ExecutionModel{{ID: "alpha", Label: "Alpha"}, {ID: "beta", Label: "Beta"}}
			tt := newComposerTester(t, 760, 550, false, func() {
				withReducedMotion(func() {
					composer.ExecutionPanel(&state, composer.ExecutionOptions{
						Models: func() []composer.ExecutionModel {
							if removed.Get() {
								return models[1:]
							}
							return models
						},
						ModelID:       selected.Get,
						OnModelChange: selected.Set,
						Permissions:   permsVal(sampleExecutionPermissions()),
						PermissionID:  prop.Str("readonly"),
						RenderLevel: func(ctx ui.Reader[*composer.ExecutionLevelContext]) {
							ui.Text(func() string { return "Level for " + ctx.Get().Model.Label })
						},
					}, 520)
				})
			})
			if initial == "" {
				if tt.HasText("Level for Alpha") {
					t.Fatal("unexpected settings before selection")
				}
				click(t, tt, "Alpha")
			}
			if !tt.HasText("Level for Alpha") {
				t.Error("missing level after first selection")
			}
			removed.Set(true)
			tt.Frame()
			if tt.HasText("Level for ") || tt.HasText("Level for Alpha") {
				t.Error("settings survived removal of the selected model")
			}
			if _, ok := tt.AccessByRole(ui.RoleRadio, "Read-only"); !ok {
				t.Fatal("permissions disappeared")
			}
			click(t, tt, "Beta")
			if !tt.HasText("Level for Beta") {
				t.Fatal("settings did not return")
			}
		})
	}
}

func TestExecutionPermissionRequestFollowsHost(t *testing.T) {
	for _, n := range []int{2, 4} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			var state composer.ExecutionState
			t.Cleanup(state.Dismiss)
			permissions := append(sampleExecutionPermissions(), composer.ExecutionPermission{ID: "extra", Label: "Extra"})[:n]
			host := ui.NewSignal(permissions[0].ID)
			requested := ""
			accept := false
			tt := newComposerTester(t, 780, 540, false, func() {
				ui.Button("Away")
				withReducedMotion(func() {
					composer.ExecutionPanel(&state, composer.ExecutionOptions{
						Permissions:  permsVal(permissions),
						PermissionID: host.Get,
						OnPermissionChange: func(id string) {
							requested = id
							if accept {
								host.Set(id)
							}
						},
					}, 520)
				})
			})
			radio := func(i int) ui.AccessInfo {
				t.Helper()
				label := permissions[i].Label
				if n <= 3 && permissions[i].ShortLabel != "" {
					label = permissions[i].ShortLabel
				}
				item, ok := tt.AccessByRole(ui.RoleRadio, label)
				if !ok {
					t.Fatalf("missing permission %q", label)
				}
				return item
			}
			face := func(i int) color.RGBA {
				tt.MustFocus("Away")
				tt.MoveTo(ui.Point{X: 1, Y: 1})
				r := radio(i).Bounds
				return tt.Image().RGBAAt(int(r.X+10), int(r.Y+r.H/2))
			}
			start := face(0)
			click(t, tt, radio(1).Name)
			if requested != permissions[1].ID || host.Peek() != permissions[0].ID || !radio(0).Checked || radio(1).Checked {
				t.Errorf("rejected request %q, host %q, checked %t/%t", requested, host.Peek(), radio(0).Checked, radio(1).Checked)
			}
			if got := face(0); got != start {
				t.Errorf("rejected permission changed fill %v to %v", start, got)
			}
			accept = true
			click(t, tt, radio(1).Name)
			if host.Peek() != permissions[1].ID || radio(0).Checked || !radio(1).Checked {
				t.Fatal("accepted permission not selected")
			}
			if face(0) == start {
				t.Fatal("old permission retained selected fill")
			}
		})
	}
}

func TestExecutionDefaultEffortFollowsModel(t *testing.T) {
	for _, kind := range []string{"basic", "capsule"} {
		t.Run(kind, func(t *testing.T) {
			var state composer.ExecutionState
			t.Cleanup(state.Dismiss)
			def := ui.NewSignal("low")
			effort := ui.NewSignal("low")
			model := composer.ExecutionModel{
				ID: "alpha", Label: "Alpha",
				SupportedEfforts: []slider.ReasoningLevel{{ID: "low", Label: "Low"}, {ID: "high", Label: "High"}},
			}
			if kind == "capsule" {
				model.RenderLevel = composer.ReasoningLevelRenderer()
			}
			tt := newComposerTester(t, 740, 570, false, func() {
				withReducedMotion(func() {
					composer.ExecutionPanel(&state, composer.ExecutionOptions{
						ModelID: prop.Str(model.ID), Effort: effort.Get, OnEffortChange: effort.Set,
						Models: func() []composer.ExecutionModel {
							m := model
							m.DefaultEffort = def.Get()
							return []composer.ExecutionModel{m}
						},
					}, 560)
				})
			})
			tt.SetDirection(ui.RightToLeft)
			tt.Frame()
			high := tt.MustAccessByRole(ui.RoleButton, "High")
			before := tt.SnapshotRGBA()
			def.Set("high")
			tt.Frame()
			diff, count := testkit.DiffBounds(before, tt.Image())
			r := high.Bounds
			if count == 0 || float32(diff.Min.X) < r.X || float32(diff.Max.X) > r.X+r.W ||
				float32(diff.Min.Y) < r.Y+r.H-5 || effort.Peek() != "low" {
				t.Fatalf("default changed %d pixels in %v, expected a marker under %v with the original selection", count, diff, r)
			}
			click(t, tt, "High")
			tt.Frame()
			atDefault := tt.SnapshotRGBA()
			def.Set("")
			tt.Frame()
			if diff, count := testkit.DiffBounds(atDefault, tt.Image()); count != 0 || effort.Peek() != "high" {
				t.Fatalf("marker remained after selecting the default: diff=%v effort=%q", diff, effort.Peek())
			}
		})
	}
}

func TestExecutionLiveEffortContextAndTrigger(t *testing.T) {
	var state composer.ExecutionState
	t.Cleanup(state.Dismiss)
	effort := ui.NewSignal("low")
	mounts := 0
	tt := newComposerTester(t, 740, 570, false, func() {
		withReducedMotion(func() {
			composer.ExecutionPicker(&state, composer.ExecutionOptions{
				ModelID: prop.Str("alpha"),
				Models: modelsVal([]composer.ExecutionModel{{
					ID: "alpha", Label: "Alpha",
					SupportedEfforts: []slider.ReasoningLevel{{ID: "low", Label: "Low"}, {ID: "high", Label: "High", Ultra: true}},
				}}),
				Effort: effort.Get,
				RenderLevel: func(ctx ui.Reader[*composer.ExecutionLevelContext]) {
					mounts++
					ui.Text(func() string {
						v := ctx.Get()
						return fmt.Sprintf("Selection %s %s %t", v.SelectedID, v.ActiveLevel.ID, v.ActiveLevel.Ultra)
					})
				},
			})
		})
	})
	click(t, tt, "Alpha · Low")
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	if !tt.HasText("Selection low low false") {
		t.Fatal("missing initial level")
	}
	edge := func(label string) color.RGBA {
		t.Helper()
		trigger, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok || !trigger.Expanded {
			t.Fatalf("missing open trigger %q", label)
		}
		r := trigger.Bounds
		return tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y))
	}
	low := edge("Alpha · Low")
	effort.Set("high")
	tt.Frame()
	if mounts != 1 || !tt.HasText("Selection high high true") {
		t.Errorf("live context stale, mounts %d", mounts)
	}
	high := edge("Alpha · High")
	if high == low {
		t.Error("trigger kept the normal border at the highest level")
	}
	effort.Set("low")
	tt.Frame()
	if mounts != 1 || edge("Alpha · Low") != low || !tt.HasText("Selection low low false") {
		t.Fatal("original level and border did not return in place")
	}
}

func TestExecutionResizeKeepsSearch(t *testing.T) {
	for _, withProviders := range []bool{false, true} {
		t.Run(fmt.Sprint(withProviders), func(t *testing.T) {
			var state composer.ExecutionState
			t.Cleanup(state.Dismiss)
			mounts := 0
			var field *ui.TextInputElement
			opts := composer.ExecutionOptions{
				ModelID: prop.Str("alpha"),
				Models:  modelsVal([]composer.ExecutionModel{{ID: "alpha", Label: "Alpha", ProviderID: "source"}}),
				OnSearchInput: func(el *ui.TextInputElement) {
					field = el
					mounts++
				},
			}
			if withProviders {
				opts.Providers = providersVal([]composer.ExecutionProvider{{ID: "source", Label: "Source"}})
			}
			tt := newComposerTester(t, 790, 720, false, func() { withReducedMotion(func() { composer.ExecutionPicker(&state, opts) }) })
			click(t, tt, "Alpha")
			click(t, tt, "Search models…")
			tt.Type("Alpha")
			tt.Key(0, ui.KeyLeft)
			tt.Key(ui.Shift, ui.KeyLeft)
			width := func() float32 {
				t.Helper()
				row, ok := tt.AccessByRole(ui.RoleListItem, "Alpha")
				if !ok || !row.Selected || !state.Open || mounts != 1 || !field.Focused() || state.Query != "Alpha" {
					t.Fatalf("model, focus or query lost on resize, mounts %d, query %q", mounts, state.Query)
				}
				return row.Bounds.W
			}
			wide := width()
			tt.Resize(500, 720)
			if got := width(); got <= wide {
				t.Errorf("model column stayed narrow at compact window size: %v, wide %v", got, wide)
			}
			tt.Resize(790, 720)
			if got := width(); got != wide {
				t.Errorf("model column did not return to its original width: %v, want %v", got, wide)
			}
			tt.Type("t")
			if state.Query != "Alpta" {
				t.Fatalf("selection lost on resize: %q", state.Query)
			}
		})
	}
}

func TestExecutionResizeKeepsModelScroll(t *testing.T) {
	var state composer.ExecutionState
	t.Cleanup(state.Dismiss)
	models := make([]composer.ExecutionModel, 24)
	for i := range models {
		models[i] = composer.ExecutionModel{ID: fmt.Sprint(i), Label: fmt.Sprintf("Choice %02d", i)}
	}
	selected := ""
	tt := newComposerTester(t, 780, 740, false, func() {
		withReducedMotion(func() {
			composer.ExecutionPanel(&state, composer.ExecutionOptions{
				Models: modelsVal(models), ModelID: prop.Str("0"), OnModelChange: func(id string) { selected = id },
			}, 520)
		})
	})
	click(t, tt, "Search models…")
	tt.Type("Choice")
	row := func() ui.Rect {
		t.Helper()
		item, ok := tt.AccessByRole(ui.RoleListItem, "Choice 03")
		if !ok || item.Offscreen {
			t.Fatal("missing fourth choice")
		}
		return item.Bounds
	}
	offset := func() float32 {
		t.Helper()
		input, ok := tt.AccessByRole(ui.RoleTextField, "Search models…")
		if !ok || !input.Focused || input.Value != "Choice" {
			t.Fatal("search lost focus or text")
		}
		return row().Y - input.Bounds.Y
	}
	start := offset()
	r := row()
	tt.Scroll(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0, 68)
	scrolled := offset()
	if scrolled >= start {
		t.Fatal("list did not scroll")
	}
	for _, w := range []float32{500, 780} {
		tt.Resize(w, 740)
		if got := offset(); got != scrolled {
			t.Fatalf("width %v reset model scroll: %v, want %v", w, got, scrolled)
		}
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if selected != "1" {
		t.Fatalf("keyboard selection after resizing: %q", selected)
	}
}
