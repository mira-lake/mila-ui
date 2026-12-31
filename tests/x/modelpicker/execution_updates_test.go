package modelpicker_test

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestExecutionActiveModelFollowsCatalog(t *testing.T) {
	for _, initial := range []string{"", "alpha"} {
		t.Run("initial "+initial, func(t *testing.T) {
			var state modelpicker.State
			t.Cleanup(state.Dismiss)
			selected := ui.NewSignal(initial)
			removed := ui.NewSignal(false)
			models := []modelpicker.Model{{ID: "alpha", Label: "Alpha"}, {ID: "beta", Label: "Beta"}}
			tt := testkit.NewToolbar(t, 760, 550, false, func() {
				testkit.WithReducedMotion(func() {
					modelpicker.Panel(&state, modelpicker.Options{
						Models: func() []modelpicker.Model {
							if removed.Get() {
								return models[1:]
							}
							return models
						},
						ModelID:       selected.Get,
						OnModelChange: selected.Set,
						Permissions:   testkit.Fixed(sampleExecutionPermissions()),
						PermissionID:  prop.Str("readonly"),
						RenderLevel: func(ctx ui.Reader[*modelpicker.LevelContext]) {
							ui.Text(func() string { return "Level for " + ctx.Get().Model.Label })
						},
					}, 520)
				})
			})
			if initial == "" {
				if tt.HasText("Level for Alpha") {
					t.Fatal("unexpected settings before selection")
				}
				tt.MustClick("Alpha")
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
			tt.MustClick("Beta")
			if !tt.HasText("Level for Beta") {
				t.Fatal("settings did not return")
			}
		})
	}
}

func TestExecutionPermissionRequestFollowsHost(t *testing.T) {
	for _, n := range []int{2, 4} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			var state modelpicker.State
			t.Cleanup(state.Dismiss)
			permissions := append(sampleExecutionPermissions(), modelpicker.Permission{ID: "extra", Label: "Extra"})[:n]
			host := ui.NewSignal(permissions[0].ID)
			requested := ""
			accept := false
			tt := testkit.NewToolbar(t, 780, 540, false, func() {
				ui.Button("Away")
				testkit.WithReducedMotion(func() {
					modelpicker.Panel(&state, modelpicker.Options{
						Permissions:  testkit.Fixed(permissions),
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
			tt.MustClick(radio(1).Name)
			if requested != permissions[1].ID || host.Peek() != permissions[0].ID || !radio(0).Checked || radio(1).Checked {
				t.Errorf("rejected request %q, host %q, checked %t/%t", requested, host.Peek(), radio(0).Checked, radio(1).Checked)
			}
			if got := face(0); got != start {
				t.Errorf("rejected permission changed fill %v to %v", start, got)
			}
			accept = true
			tt.MustClick(radio(1).Name)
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
			var state modelpicker.State
			t.Cleanup(state.Dismiss)
			def := ui.NewSignal("low")
			effort := ui.NewSignal("low")
			model := modelpicker.Model{
				ID: "alpha", Label: "Alpha",
				SupportedEfforts: []modelpicker.Level{{ID: "low", Label: "Low"}, {ID: "high", Label: "High"}},
			}
			if kind == "capsule" {
				model.RenderLevel = modelpicker.ReasoningLevelRenderer()
			}
			tt := testkit.NewToolbar(t, 740, 570, false, func() {
				testkit.WithReducedMotion(func() {
					modelpicker.Panel(&state, modelpicker.Options{
						ModelID: prop.Str(model.ID), Effort: effort.Get, OnEffortChange: effort.Set,
						Models: func() []modelpicker.Model {
							m := model
							m.DefaultEffort = def.Get()
							return []modelpicker.Model{m}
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
			tt.MustClick("High")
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
	var state modelpicker.State
	t.Cleanup(state.Dismiss)
	effort := ui.NewSignal("low")
	mounts := 0
	tt := testkit.NewToolbar(t, 740, 570, false, func() {
		testkit.WithReducedMotion(func() {
			modelpicker.Picker(&state, modelpicker.Options{
				ModelID: prop.Str("alpha"),
				Models: testkit.Fixed([]modelpicker.Model{{
					ID: "alpha", Label: "Alpha",
					SupportedEfforts: []modelpicker.Level{{ID: "low", Label: "Low"}, {ID: "high", Label: "High", Ultra: true}},
				}}),
				Effort: effort.Get,
				RenderLevel: func(ctx ui.Reader[*modelpicker.LevelContext]) {
					mounts++
					ui.Text(func() string {
						v := ctx.Get()
						return fmt.Sprintf("Selection %s %s %t", v.SelectedID, v.ActiveLevel.ID, v.ActiveLevel.Ultra)
					})
				},
			})
		})
	})
	tt.MustClick("Alpha · Low")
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
			var state modelpicker.State
			t.Cleanup(state.Dismiss)
			mounts := 0
			var field *ui.TextInputElement
			opts := modelpicker.Options{
				ModelID: prop.Str("alpha"),
				Models:  testkit.Fixed([]modelpicker.Model{{ID: "alpha", Label: "Alpha", ProviderID: "source"}}),
				OnSearchInput: func(el *ui.TextInputElement) {
					field = el
					mounts++
				},
			}
			if withProviders {
				opts.Providers = testkit.Fixed([]modelpicker.Provider{{ID: "source", Label: "Source"}})
			}
			tt := testkit.NewToolbar(t, 790, 720, false, func() { testkit.WithReducedMotion(func() { modelpicker.Picker(&state, opts) }) })
			tt.MustClick("Alpha")
			tt.MustClick("Search models…")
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
	var state modelpicker.State
	t.Cleanup(state.Dismiss)
	models := make([]modelpicker.Model, 24)
	for i := range models {
		models[i] = modelpicker.Model{ID: fmt.Sprint(i), Label: fmt.Sprintf("Choice %02d", i)}
	}
	selected := ""
	tt := testkit.NewToolbar(t, 780, 740, false, func() {
		testkit.WithReducedMotion(func() {
			modelpicker.Panel(&state, modelpicker.Options{
				Models: testkit.Fixed(models), ModelID: prop.Str("0"), OnModelChange: func(id string) { selected = id },
			}, 520)
		})
	})
	tt.MustClick("Search models…")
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

func TestExecutionTriggerDisambiguatesLiveSources(t *testing.T) {
	var state modelpicker.State
	t.Cleanup(state.Dismiss)
	models := []modelpicker.Model{
		{ID: "one", Label: "Twin", ProviderID: "a"},
		{ID: "two", Label: "TWIN", ProviderID: "b", Provider: "Remote"},
	}
	providers := []modelpicker.Provider{{ID: "a", Label: "Local"}, {ID: "b", Label: "Team"}}
	selected := ui.NewSignal("one")
	catalog, channels := ui.NewSignal(0), ui.NewSignal(0)
	renderCalls := 0
	h := testkit.NewToolbar(t, 760, 560, false, func() {
		modelpicker.Picker(&state, modelpicker.Options{
			CompactTrigger: func() bool { renderCalls++; return false },
			Models:         func() []modelpicker.Model { catalog.Get(); return models },
			Providers:      func() []modelpicker.Provider { channels.Get(); return providers },
			ProviderID:     prop.Str("a"), ModelID: selected.Get,
		})
	})
	check := func(label string) {
		t.Helper()
		h.Frame()
		h.MustAccessByRole(ui.RoleButton, label)
	}
	check("Twin · Local")
	width := h.MustFind("Twin · Local").W
	before := renderCalls
	models[1].Favorite = true
	catalog.Notify()
	check("Twin · Local")
	if before == 0 || renderCalls != before {
		t.Errorf("unrelated favorite rebuilt trigger content: renders %d -> %d", before, renderCalls)
	}
	providers[0].Label = "A much longer channel name"
	channels.Notify()
	check("Twin · A much longer channel name")
	if got := h.MustFind("Twin · A much longer channel name").W; got != width {
		t.Errorf("source changed the compact width from %v to %v", width, got)
	}
	providers[0].Label = "Local"
	channels.Notify()
	check("Twin · Local")
	h.MustHover("Twin · Local")
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, "Twin · Local")
	selected.Set("two")
	check("TWIN · Team")
	h.MustAccessByRole(ui.RoleTooltip, "TWIN · Team")
	providers[1].Badge = "EU"
	channels.Notify()
	check("TWIN · EU")
	h.MustAccessByRole(ui.RoleTooltip, "TWIN · EU")
	h.MoveTo(ui.Point{})
	providers = nil
	channels.Notify()
	check("TWIN · Remote")
	models[1].ProviderID, models[1].Provider = "", ""
	models[0].ProviderID = ""
	catalog.Notify()
	check("TWIN")
	models[1].ProviderID = "b"
	models[0].Label = "Other"
	catalog.Notify()
	check("TWIN")
}

func TestExecutionSearchRespectsControlledProvider(t *testing.T) {
	var state modelpicker.State
	t.Cleanup(state.Dismiss)
	selected := ui.NewSignal("first")
	h := testkit.NewToolbar(t, 760, 560, false, func() {
		modelpicker.Panel(&state, modelpicker.Options{
			Models: testkit.Fixed([]modelpicker.Model{
				{ID: "first", Label: "First", ProviderID: "a"},
				{ID: "second", Label: "Second", ProviderID: "b"},
			}),
			Providers:  testkit.Fixed([]modelpicker.Provider{{ID: "a", Label: "Local"}, {ID: "b", Label: "Team"}}),
			ProviderID: prop.Str("a"), ModelID: selected.Get, OnModelChange: selected.Set,
			OnProviderChange: func(id string) { t.Errorf("search requested provider %q", id) },
		}, 640)
	})
	h.MustClick("Search models…")
	h.Type("Sec")
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(2)
	h.Type("ond")
	if selected.Peek() != "second" || state.Query != "Second" {
		t.Fatalf("selection=%q, query=%q", selected.Peek(), state.Query)
	}
	h.Key(0, ui.KeyEscape)
	checkPickerOptions(t, h, "First")
}

func TestExecutionKeyboardScroll(t *testing.T) {
	var state modelpicker.State
	t.Cleanup(state.Dismiss)
	outer := ui.NewScrollState()
	models := make([]modelpicker.Model, 20)
	for i := range models {
		models[i] = modelpicker.Model{ID: fmt.Sprint(i), Label: fmt.Sprintf("Choice %02d", i)}
	}
	selected := ui.NewSignal("0")
	h := testkit.NewToolbar(t, 760, 640, false, func() {
		testkit.WithReducedMotion(func() {
			ui.ScrollView().TrackScroll(outer).Style(s.Width(640), s.Height(190)).Children(func() {
				modelpicker.Panel(&state, modelpicker.Options{
					Models: testkit.Fixed(models), ModelID: selected.Get, OnModelChange: selected.Set,
				}, 520)
			})
		})
	})
	h.MustClick("Search models…")
	h.Type("Choice")
	for range 12 {
		h.Key(0, ui.KeyDown)
	}
	h.SettleFrames(2)
	if outer.MaxY() == 0 || h.MustAccessByRole(ui.RoleListItem, "Choice 12").Offscreen || !h.MustAccessByRole(ui.RoleListItem, "Choice 00").Offscreen {
		t.Error("keyboard navigation did not reveal the target in the clipped panel")
	}
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(2)
	if selected.Peek() != "12" {
		t.Errorf("keyboard selected model %s", selected.Peek())
	}
}

func TestExecutionReopenRevealsSelectedModel(t *testing.T) {
	var state modelpicker.State
	t.Cleanup(state.Dismiss)
	models := make([]modelpicker.Model, 20)
	for i := range models {
		models[i] = modelpicker.Model{ID: fmt.Sprint(i), Label: fmt.Sprintf("Choice %02d", i), ProviderID: "local"}
	}
	selected := ui.NewSignal("0")
	h := testkit.NewToolbar(t, 760, 640, false, func() {
		testkit.WithReducedMotion(func() {
			modelpicker.Picker(&state, modelpicker.Options{
				Providers:  testkit.Fixed([]modelpicker.Provider{{ID: "local", Label: "Local"}, {ID: "remote", Label: "Remote"}}),
				ProviderID: prop.Str("local"),
				Models:     testkit.Fixed(models), ModelID: selected.Get, OnModelChange: selected.Set,
			})
		})
	})
	h.MustClick("Choice 00")
	h.MustClick("Search models…")
	h.Type("19")
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(2)
	h.Key(0, ui.KeyEscape)
	check := func() {
		t.Helper()
		row := h.MustAccessByRole(ui.RoleListItem, "Choice 19")
		if row.Offscreen || !row.Selected {
			t.Errorf("last row offscreen=%t selected=%t", row.Offscreen, row.Selected)
		}
	}
	check()
	h.MustClick("Search models…")
	h.Type("00")
	h.MustClick("Local")
	check()
	h.Key(0, ui.KeyEscape)
	h.MustClick("Choice 19")
	check()
	h.Scroll(h.MustAccessByRole(ui.RoleListItem, "Choice 19").Bounds.Center(), 0, -600)
	h.MustClick("Local")
	if !h.MustAccessByRole(ui.RoleListItem, "Choice 19").Offscreen {
		t.Error("clicking the rail without searching interrupted browsing")
	}
	selected.Set("18")
	h.Frame()
	if !h.MustAccessByRole(ui.RoleListItem, "Choice 18").Offscreen {
		t.Error("a live selection update interrupted browsing")
	}
}

func TestExecutionSelectionKeepsScrolledRow(t *testing.T) {
	var state modelpicker.State
	t.Cleanup(state.Dismiss)
	models := make([]modelpicker.Model, 24)
	for i := range models {
		models[i] = modelpicker.Model{ID: fmt.Sprint(i), Label: fmt.Sprintf("Choice %02d", i)}
	}
	selected := ui.NewSignal("0")
	h := testkit.NewToolbar(t, 780, 740, false, func() {
		testkit.WithReducedMotion(func() {
			modelpicker.Panel(&state, modelpicker.Options{
				Models: testkit.Fixed(models), ModelID: selected.Get, OnModelChange: selected.Set,
			}, 520)
		})
	})
	h.Scroll(h.MustAccessByRole(ui.RoleListItem, "Choice 02").Bounds.Center(), 0, 1200)
	point := h.MustAccessByRole(ui.RoleListItem, "Choice 23").Bounds.Center()
	h.ClickAt(point)
	if selected.Peek() != "23" {
		t.Fatalf("first click selected %q", selected.Peek())
	}
	h.ClickAt(point)
	if selected.Peek() != "23" {
		t.Fatalf("second click selected %q", selected.Peek())
	}
}
