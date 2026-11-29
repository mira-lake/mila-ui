package segmented_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
)

func TestSegmentedCurrentBindingCallbackAndOptionMetadata(t *testing.T) {
	type mode string
	models := []mode{"b", "missing"}
	model, generation := 0, 1
	type receipt struct {
		generation int
		value      string
	}
	var receipts []receipt
	options := []segmented.SegmentOption{
		{ID: "a", Label: "Alpha", Description: "First choice", Icon: icons.List()},
		{ID: "b", Label: "Beta", Description: "Second choice", Icon: icons.LayoutGrid()},
		{ID: "c", Label: "Gamma", Disabled: true},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		bound, current := &models[model], generation
		segmented.Segmented(c.Key("mode"), bound, options, segmented.Options{
			Label: "Mode", IconOnly: true, ReduceMotion: true,
			OnChange: func(id string) {
				if id != string(*bound) {
					t.Errorf("callback value %q precedes binding %q", id, *bound)
				}
				receipts = append(receipts, receipt{current, id})
			},
		})
	}, 520, 160)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Beta") {
		t.Fatal("Tab did not enter the caller's selected ID")
	}
	// Rebuild in place with new content, order, availability and callback.
	options[1].Label = "Updated beta"
	options[1].Description = "Current description"
	options[1].Icon = icons.Columns3()
	options[0], options[1] = options[1], options[0]
	options[2].Disabled = false
	generation++
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleRadio, "Updated beta")
	if !ok || !info.Focused || !info.Checked || info.Description != "Current description" {
		t.Fatalf("stable ID lost current metadata or focus: %+v", info)
	}
	tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	tt.Advance(time.Second)
	if !tt.HasText("Updated beta") || tt.HasText("Beta") {
		t.Fatal("icon-only tooltip retained an old label")
	}
	if !tt.HasText("Gamma") {
		t.Fatal("icon-only option without an icon lost its visible fallback")
	}
	tt.Key(0, ui.KeyRight)
	if models[0] != "a" || len(receipts) != 1 || receipts[0] != (receipt{2, "a"}) {
		t.Fatalf("selection used stale order/callback: models=%v receipts=%v", models, receipts)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if len(receipts) != 1 {
		t.Fatalf("current choice/rebuild emitted another callback: %v", receipts)
	}
	// Rebind the same keyed native controls to a different original host field.
	model, generation = 1, 3
	tt.Frame()
	if models[1] != "missing" || len(receipts) != 1 {
		t.Fatal("rebinding selected a render-time default")
	}
	if err := tt.Click("Gamma"); err != nil {
		t.Fatal(err)
	}
	if models[0] != "a" || models[1] != "c" || len(receipts) != 2 || receipts[1] != (receipt{3, "c"}) {
		t.Fatalf("selection used a stale binding/callback: models=%v receipts=%v", models, receipts)
	}
	// A removed ID, empty ID, disabled current ID and empty option list remain
	// host-owned, and content-only changes never masquerade as input.
	options = options[:2]
	for _, id := range []mode{"c", "", "missing", "a"} {
		models[1] = id
		options[1].Disabled = true
		tt.Frame()
		if models[1] != id || len(receipts) != 2 {
			t.Fatalf("render replaced host ID %q: models=%v receipts=%v", id, models, receipts)
		}
	}
	options = nil
	tt.Frame()
	if models[1] != "a" || len(receipts) != 2 {
		t.Fatal("empty options changed caller state")
	}
}

func TestSegmentedInheritedDisabledAndNativeDirections(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			t.Run(fmt.Sprint(vertical, direction), func(t *testing.T) {
				selected, changes, disabled := "b", 0, false
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Column(c).Fill().Gap(12).Children(func() {
						ui.Button(c, "Before")
						ui.Column(c).Disabled(disabled).Children(func() {
							segmented.Segmented(c.Key("mode"), &selected, []segmented.SegmentOption{
								{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"},
								{ID: "c", Label: "Blocked", Disabled: true}, {ID: "d", Label: "Delta"},
							}, segmented.Options{Label: "Mode", Vertical: vertical, ReduceMotion: true, OnChange: func(string) { changes++ }})
						})
						ui.Button(c, "After")
					})
				}, 520, 400)
				tt.SetDirection(direction)
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Beta") {
					t.Fatal("Tab did not enter selected choice")
				}
				key, want := ui.KeyRight, "d"
				if vertical {
					key = ui.KeyDown
				} else if direction == ui.RightToLeft {
					want = "a"
				}
				tt.Key(0, key)
				if selected != want || changes != 1 {
					t.Fatalf("native directional selection=%q changes=%d, want %q/1", selected, changes, want)
				}
				tt.Key(0, ui.KeyHome)
				if selected != "a" || !tt.Focused("Alpha") {
					t.Fatal("Home did not choose first enabled ID")
				}
				tt.Key(0, ui.KeyEnd)
				if selected != "d" || !tt.Focused("Delta") {
					t.Fatal("End did not choose last enabled ID")
				}
				before := changes
				tt.Key(0, ui.KeyEnd)
				tt.Key(0, ui.KeySpace)
				if changes != before {
					t.Fatal("already-current keyboard choice emitted a callback")
				}
				disabled = true
				tt.Frame()
				info, ok := tt.AccessByRole(ui.RoleRadio, "Delta")
				if !ok || !info.Disabled || !info.Checked {
					t.Fatalf("inherited disabled lost native semantics: %+v", info)
				}
				tt.Key(0, ui.KeyHome)
				tt.Key(0, ui.KeySpace)
				if err := tt.Click("Alpha"); err != nil {
					t.Fatal(err)
				}
				if selected != "d" || changes != before {
					t.Fatal("inherited disabled group accepted input")
				}
				disabled = false
				tt.Frame()
				if err := tt.Click("Delta"); err != nil {
					t.Fatal(err)
				}
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("After") {
					t.Fatal("radio group added more than one Tab stop")
				}
				tt.Key(ui.Shift, ui.KeyTab)
				if !tt.Focused("Delta") {
					t.Fatal("reverse Tab did not restore the current choice")
				}
			})
		}
	}
}

func TestSegmentedReleaseUsesCurrentAvailabilityAndBinding(t *testing.T) {
	type mode string
	for _, scenario := range []struct {
		name     string
		disabled bool
		reorder  bool
	}{
		{name: "option disabled", disabled: true},
		{name: "reordered and rebound", reorder: true},
		{name: "reordered and disabled", disabled: true, reorder: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			models := [2]mode{"a", "other"}
			model := 0
			var changes []string
			options := []segmented.SegmentOption{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Beta"},
				{ID: "c", Label: "Gamma"},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				bound := &models[model]
				segmented.Segmented(c.Key("mode"), bound, options, segmented.Options{
					Label: "Mode", ReduceMotion: true,
					OnChange: func(id string) {
						if mode(id) != *bound {
							t.Fatalf("callback value %q precedes binding %q", id, *bound)
						}
						changes = append(changes, id)
					},
				})
			}, 510, 150)
			b := radioMotionBounds(t, tt, "Beta")
			x, y := b.X+b.W/2, b.Y+b.H/2
			tt.Press(x, y)
			model = 1
			options[1].Disabled = scenario.disabled
			if scenario.reorder {
				options[1], options[2] = options[2], options[1]
			}
			// The release is routed from the last painted frame. Availability
			// and the bound value may already have changed in the model.
			tt.Release(x, y)
			beta, ok := tt.AccessByRole(ui.RoleRadio, "Beta")
			if !ok || beta.Disabled != scenario.disabled || beta.Checked != !scenario.disabled {
				t.Errorf("Beta semantics after release: %+v, found=%t", beta, ok)
			}
			if scenario.disabled {
				if models != [2]mode{"a", "other"} || len(changes) != 0 {
					t.Fatalf("unavailable release wrote to host: models=%v changes=%v", models, changes)
				}
				for i := range options {
					options[i].Disabled = false
				}
				tt.Frame()
				if err := tt.Click("Beta"); err != nil {
					t.Fatal(err)
				}
			}
			if models != [2]mode{"a", "b"} || len(changes) != 1 || changes[0] != "b" || !tt.Focused("Beta") {
				t.Fatalf("enabled input lost its ID, binding or focus: models=%v changes=%v", models, changes)
			}
		})
	}
}

func TestQueuedReleaseAfterGroupDisabled(t *testing.T) {
	selected, disabled, changes := "a", false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		segmented.Segmented(c, &selected, []segmented.SegmentOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, segmented.Options{Disabled: disabled, OnChange: func(string) { changes++ }})
	}, 500, 200)
	beta, ok := tt.AccessByRole(ui.RoleRadio, "Beta")
	if !ok {
		t.Fatal("missing Beta")
	}
	b := beta.Bounds
	x, y := b.X+b.W/2, b.Y+b.H/2
	tt.Press(x, y)
	disabled = true
	tt.Release(x, y)
	if selected != "a" || changes != 0 {
		t.Fatalf("disabled release selected %q, callbacks %d", selected, changes)
	}
}

func TestQueuedReleaseAfterAncestorDisabled(t *testing.T) {
	selected, disabled, changes := "a", false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Disabled(disabled).Children(func() {
			segmented.Segmented(c, &selected, []segmented.SegmentOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, segmented.Options{OnChange: func(string) { changes++ }})
		})
	}, 500, 200)
	beta, ok := tt.AccessByRole(ui.RoleRadio, "Beta")
	if !ok {
		t.Fatal("missing Beta")
	}
	b := beta.Bounds
	x, y := b.X+b.W/2, b.Y+b.H/2
	tt.Press(x, y)
	disabled = true
	tt.Release(x, y)
	if selected != "a" || changes != 0 {
		t.Fatalf("disabled release selected %q, callbacks %d", selected, changes)
	}
}
