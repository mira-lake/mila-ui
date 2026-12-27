package modelpicker_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func TestExecutionShortLabelOnly(t *testing.T) {
	f := newExecutionSearchTest(t, true)
	f.MustClick("Filter models")
	f.Type("zzq")
	f.models[2].Meta = "other"
	f.settings.Set(1)
	f.SettleFrames(2)
	checkPickerOptions(t, f.Harness)
	f.models[2].ShortLabel = "zzq"
	f.settings.Set(2)
	f.SettleFrames(2)
	checkPickerOptions(t, f.Harness, "Beta")
	f.models[2].ShortLabel = ""
	f.settings.Set(3)
	f.SettleFrames(2)
	checkPickerOptions(t, f.Harness)
	f.Key(0, ui.KeyEnter)
	f.check(t, "zzq")
}

func TestExecutionSubmitQueryChanged(t *testing.T) {
	for _, action := range []string{"collapse", "edit"} {
		t.Run(action, func(t *testing.T) {
			f := newExecutionSearchTest(t, true)
			f.MustClick("Filter models")
			f.Type("Beta")
			f.betweenBuilds(func() { f.Key(0, ui.KeyEnter) }, func() {
				if action == "collapse" {
					f.Key(0, ui.KeyEscape)
				} else {
					f.state.SetQuery("Gamma")
				}
			})
			f.SettleFrames(2)
			if len(f.changes) != 0 {
				t.Fatalf("stale submit delivered %v", f.changes)
			}
		})
	}
}

func TestExecutionInvalidModels(t *testing.T) {
	f := newExecutionSearchTest(t, true)
	f.MustClick("Filter models")
	f.model = ""
	f.models = []modelpicker.Model{{Label: "Test empty"}, {ID: "a", Label: "Test first"}, {ID: "a", Label: "Test duplicate"}, {ID: "b", Label: "Test last"}}
	f.settings.Set(1)
	f.SettleFrames(2)
	f.Type("Test")
	if empty := f.MustAccessByRole(ui.RoleListItem, "Test empty"); empty.Selected || !empty.Disabled {
		t.Fatal("empty ID should be disabled and unselected")
	}
	f.Key(0, ui.KeyDown)
	f.Key(0, ui.KeyEnter)
	f.check(t, "Test", "b")
	checkPickerOptions(t, f.Harness, "Test empty", "Test first", "Test last")
}

func TestExecutionEffortRetry(t *testing.T) {
	for _, kind := range []string{"basic", "capsule"} {
		t.Run(kind, func(t *testing.T) {
			var state modelpicker.State
			m := modelpicker.Model{ID: "a", Label: "Alpha", SupportedEfforts: []modelpicker.Level{{ID: "low", Label: "Low"}, {ID: "high", Label: "High"}}}
			if kind == "capsule" {
				m.RenderLevel = modelpicker.ReasoningLevelRenderer()
			}
			effort := ui.NewSignal("low")
			var requests []string
			accept := false
			h := testkit.NewToolbar(t, 760, 560, false, func() {
				modelpicker.Panel(&state, modelpicker.Options{Models: testkit.Fixed([]modelpicker.Model{m}), ModelID: prop.Str("a"), Effort: effort.Get, OnEffortChange: func(id string) {
					requests = append(requests, id)
					if accept {
						effort.Set(id)
					}
				}}, 640)
			})
			slider := func() ui.AccessInfo { return h.MustAccessByRole(ui.RoleSlider, "Reasoning effort") }
			for range 2 {
				h.MustClick("High")
				h.SettleFrames(2)
				if slider().Now != 0 {
					t.Error("rejected request left slider on high")
				}
			}
			if !slices.Equal(requests, []string{"high", "high"}) {
				t.Fatalf("requests = %v", requests)
			}
			effort.Set("high")
			h.SettleFrames(2)
			if slider().Now != 1 {
				t.Fatal("delayed acceptance lost")
			}
			accept = true
			r := slider().Bounds
			left, right := r.Center(), r.Center()
			left.X = r.X + 5
			right.X = r.X + r.W - 5
			h.PressButton(left, 0, 1)
			h.MoveTo(right)
			h.ReleaseButton(right, 0)
			if !slices.Equal(requests, []string{"high", "high", "low", "high"}) {
				t.Fatalf("drag requests = %v", requests)
			}
		})
	}
}

func TestExecutionProviderViewport(t *testing.T) {
	for _, width := range []float32{400, 640} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			var state modelpicker.State
			providers := make([]modelpicker.Provider, 18)
			for i := range providers {
				id := fmt.Sprintf("Channel %d", i)
				providers[i] = modelpicker.Provider{ID: id, Label: id}
			}
			rev := ui.NewSignal(0)
			h := testkit.NewToolbar(t, 820, 680, false, func() {
				testkit.WithReducedMotion(func() {
					modelpicker.Panel(&state, modelpicker.Options{Providers: func() []modelpicker.Provider { rev.Get(); return providers }, ProviderID: prop.Str("Channel 0"), Models: testkit.Fixed([]modelpicker.Model{{ID: "one", Label: "One", ProviderID: "Channel 0"}})}, width)
				})
			})
			first := func() ui.Rect { return h.MustAccessByRole(ui.RoleButton, "Channel 0").Bounds }
			h.SettleFrames(3)
			if width == 640 {
				state.Dismiss()
				state.Dismiss()
				h.SettleFrames(3)
				h.MoveTo(first().Center())
				h.Frame()
				h.MustClick("Scroll providers down")
				h.SettleFrames(2)
				if first().H > 0 {
					t.Error("first provider still visible after scrolling")
				}
				h.MustClick("Scroll providers up")
				h.SettleFrames(2)
				if first().H == 0 {
					t.Error("first provider did not return")
				}
			}
			providers[0], providers[17] = providers[17], providers[0]
			rev.Set(1)
			h.SettleFrames(5)
			if first().Empty() {
				t.Fatalf("selected provider clipped after reorder: %v", first())
			}
		})
	}
}

func TestExecutionProviderFocusAndEscape(t *testing.T) {
	var state modelpicker.State
	providers := []modelpicker.Provider{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}, {ID: "c", Label: "Third"}}
	rev := ui.NewSignal(0)
	escapes := 0
	selected := ui.NewSignal("a")
	requests := 0
	h := testkit.NewToolbar(t, 820, 680, false, func() {
		ui.Column().OnShortcut(0, ui.KeyEscape, func() { escapes++ }).Children(func() {
			ui.Button("Away")
			modelpicker.Panel(&state, modelpicker.Options{Providers: func() []modelpicker.Provider { rev.Get(); return providers }, ProviderID: selected.Get, OnProviderChange: func(string) { requests++ }, Models: testkit.Fixed([]modelpicker.Model{{ID: "one", Label: "One", ProviderID: "a"}})}, 640)
		})
	})
	h.MustClick("Search models…")
	h.Key(0, ui.KeyEscape)
	if escapes != 0 {
		t.Fatal("search escape leaked")
	}
	h.MustFocus("First")
	h.Key(0, ui.KeyEscape)
	if escapes != 1 {
		t.Error("inline panel swallowed escape")
	}
	h.Key(0, ui.KeyDown)
	if requests != 1 || !h.Focused("Second") {
		t.Fatal("arrow failed to move focus")
	}
	h.MustFocus("Away")
	providers[2].Label = "Other"
	rev.Set(1)
	h.SettleFrames(3)
	if !h.Focused("Away") {
		t.Error("provider update stole focus")
	}
	selected.Set("b")
	h.SettleFrames(2)
	if !h.Focused("Away") {
		t.Error("delayed acceptance stole focus")
	}
}

func TestExecutionPermissionShortName(t *testing.T) {
	h := testkit.NewToolbar(t, 640, 480, false, func() {
		modelpicker.Picker(&modelpicker.State{}, modelpicker.Options{Permissions: testkit.Fixed([]modelpicker.Permission{{ID: "ask", ShortLabel: "Ask"}}), PermissionID: prop.Str("ask")})
	})
	h.MustAccessByRole(ui.RoleButton, "Ask")
}

func TestExecutionPermissionDisabledBeforeRelease(t *testing.T) {
	for _, count := range []int{2, 4} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			perms := []modelpicker.Permission{{ID: "a", Label: "First"}, {ID: "b", Label: "Second"}, {ID: "c", Label: "Third"}, {ID: "d", Label: "Fourth"}}
			rev := ui.NewSignal(0)
			var changes []string
			h := testkit.NewToolbar(t, 760, 560, false, func() {
				modelpicker.Panel(&modelpicker.State{}, modelpicker.Options{Permissions: func() []modelpicker.Permission { rev.Get(); return perms[:count] }, PermissionID: prop.Str("a"), OnPermissionChange: func(id string) { changes = append(changes, id) }}, 640)
			})
			h.MustClick("Second")
			pt := h.MustFind("Second").Center()
			h.PressButton(pt, 0, 1)
			perms[1].Disabled = true
			rev.Set(1)
			h.ReleaseButton(pt, 0)
			if !slices.Equal(changes, []string{"b"}) {
				t.Fatalf("permission requests = %v", changes)
			}
		})
	}
}

func BenchmarkExecutionSearchStep(b *testing.B) {
	models := make([]modelpicker.Model, 100)
	for i := range models {
		id := fmt.Sprint(i)
		models[i] = modelpicker.Model{ID: id, Label: "Item " + id}
	}
	h := testkit.NewToolbar(b, 760, 560, false, func() {
		modelpicker.Panel(&modelpicker.State{}, modelpicker.Options{Models: testkit.Fixed(models)}, 640)
	})
	h.MustClick("Search models…")
	h.Type("Item")
	b.ReportAllocs()
	for b.Loop() {
		h.Key(0, ui.KeyDown)
		h.Frame()
	}
}

func BenchmarkExecutionProviderScroll(b *testing.B) {
	providers := make([]modelpicker.Provider, 24)
	for i := range providers {
		id := fmt.Sprintf("Channel %d", i)
		providers[i] = modelpicker.Provider{ID: id, Label: id}
	}
	h := testkit.NewToolbar(b, 820, 680, false, func() {
		testkit.WithReducedMotion(func() {
			modelpicker.Panel(&modelpicker.State{}, modelpicker.Options{Providers: testkit.Fixed(providers), ProviderID: prop.Str("Channel 0"), Models: testkit.Fixed([]modelpicker.Model{{ID: "one", Label: "One", ProviderID: "Channel 0"}})}, 640)
		})
	})
	pt := h.MustAccessByRole(ui.RoleButton, "Channel 1").Bounds.Center()
	h.MoveTo(pt)
	h.Frame()
	h.MustClick("Scroll providers down")
	h.MoveTo(pt)
	h.SettleFrames(2)
	h.MustAccessByRole(ui.RoleButton, "Scroll providers up")
	delta := float32(6)
	b.ReportAllocs()
	for b.Loop() {
		h.Wheel(pt, 0, delta, false, 0)
		h.Frame()
		delta = -delta
	}
}

// Keep the visible result small so row styling does not dominate catalog reads.
func BenchmarkExecutionLargeCatalogStep(b *testing.B) {
	models := make([]modelpicker.Model, 1000)
	for i := range models {
		id := fmt.Sprint(i)
		models[i] = modelpicker.Model{ID: id, Label: "Item " + id}
	}
	models[0].Label = "Target A"
	models[999].Label = "Target B"
	h := testkit.NewToolbar(b, 760, 560, false, func() {
		modelpicker.Panel(&modelpicker.State{}, modelpicker.Options{Models: testkit.Fixed(models)}, 640)
	})
	h.MustClick("Search models…")
	h.Type("Target")
	h.SettleFrames(2)
	b.ReportAllocs()
	for b.Loop() {
		h.Key(0, ui.KeyDown)
		h.Frame()
	}
}
