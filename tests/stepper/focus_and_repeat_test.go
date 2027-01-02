package stepper_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/stepper"
)

func TestStepperHeldEnterFiresOnce(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts stepper.Options
	}{
		{name: "horizontal-inline"},
		{name: "horizontal-below", opts: stepper.Options{LabelsBelow: true}},
		{name: "vertical", opts: stepper.Options{Vertical: true}},
		{name: "dots", opts: stepper.Options{Style: stepper.Dots}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var model stepper.State
			if err := model.Replace([]stepper.StepItem{
				{ID: "one", Title: "Step One", State: status.Done},
				{ID: "two", Title: "Step Two", State: status.Pending},
			}, "one"); err != nil {
				t.Fatal(err)
			}
			var selected []string
			opts := tc.opts
			opts.Current = model.Current
			opts.OnSelect = func(id string) { selected = append(selected, id) }

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(480)).Children(func() {
					stepper.Stepper(model.StepItems, opts)
				})
			}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			h.MustFocus("Step One")
			h.KeyPress(0, ui.KeyEnter)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)
			h.Frame()

			if !slices.Equal(selected, []string{"one"}) {
				t.Fatalf("%s: held Enter fired OnSelect %v, want [one]", tc.name, selected)
			}

			// A fresh Enter press triggers OnSelect again.
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if !slices.Equal(selected, []string{"one", "one"}) {
				t.Fatalf("%s: fresh Enter did not fire OnSelect: %v", tc.name, selected)
			}
		})
	}
}

func TestStepperFocusedRemovalHandsOffFocus(t *testing.T) {
	t.Run("remove-focused-skips-disabled-and-blocks-inherited-repeat", func(t *testing.T) {
		var model stepper.State
		if err := model.Replace([]stepper.StepItem{
			{ID: "one", Title: "Step One", State: status.Done},
			{ID: "disabled", Title: "Step Disabled", State: status.Pending, Disabled: true},
			{ID: "three", Title: "Step Three", State: status.Pending},
		}, "one"); err != nil {
			t.Fatal(err)
		}
		var selected []string
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(520)).Children(func() {
				stepper.Stepper(model.StepItems, stepper.Options{
					Current: model.Current,
					OnSelect: func(id string) {
						selected = append(selected, id)
						if id == "one" {
							_ = model.Replace([]stepper.StepItem{
								{ID: "disabled", Title: "Step Disabled", State: status.Pending, Disabled: true},
								{ID: "three", Title: "Step Three", State: status.Pending},
							}, "three")
						}
					},
				})
			})
		}, testkit.WithSize(560, 240), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Step One")
		h.KeyPress(0, ui.KeyEnter)
		h.Frame()
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		h.Frame()

		if !h.Focused("Step Three") {
			t.Fatal("removing focused step did not hand focus to nearest enabled sibling Step Three")
		}
		if !slices.Equal(selected, []string{"one"}) {
			t.Fatalf("inherited repeat activated newly focused step: selected=%v", selected)
		}
	})

	t.Run("disjoint-replacement-hands-off-focus", func(t *testing.T) {
		var model stepper.State
		if err := model.Replace([]stepper.StepItem{
			{ID: "a", Title: "Alpha", State: status.Done},
			{ID: "b", Title: "Beta", State: status.Pending},
		}, "a"); err != nil {
			t.Fatal(err)
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(480)).Children(func() {
				stepper.Stepper(model.StepItems, stepper.Options{
					Current:  model.Current,
					OnSelect: func(string) {},
				})
			})
		}, testkit.WithSize(520, 240), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.MustFocus("Beta")
		h.Frame()
		if err := model.Replace([]stepper.StepItem{
			{ID: "x", Title: "Xray", State: status.Pending},
			{ID: "y", Title: "Yankee", State: status.Pending},
		}, "x"); err != nil {
			t.Fatal(err)
		}
		h.Frame()

		if !h.Focused("Yankee") && !h.Focused("Xray") {
			t.Fatal("disjoint step replacement dropped focus completely")
		}
	})

	t.Run("respects-host-blur-external-focus-and-window-state", func(t *testing.T) {
		for _, mode := range []string{"host-blur", "external-focus", "inactive", "hidden"} {
			t.Run(mode, func(t *testing.T) {
				var model stepper.State
				if err := model.Replace([]stepper.StepItem{
					{ID: "one", Title: "Step One", State: status.Done},
					{ID: "two", Title: "Step Two", State: status.Pending},
				}, "one"); err != nil {
					t.Fatal(err)
				}
				var c *ui.Context
				var outside ui.Element
				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Column().Style(s.Width(480)).Children(func() {
						outside = ui.Button("Outside")
						stepper.Stepper(model.StepItems, stepper.Options{
							Current:  model.Current,
							OnSelect: func(string) {},
						})
					})
				}, testkit.WithSize(520, 240), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				removeFirst := func() {
					if err := model.Replace([]stepper.StepItem{
						{ID: "two", Title: "Step Two", State: status.Pending},
					}, "two"); err != nil {
						t.Fatal(err)
					}
				}

				switch mode {
				case "external-focus":
					outside.Focus()
					h.Frame()
					removeFirst()
					h.Frame()
					if !outside.Focused() {
						t.Fatal("removing unfocused step stole external focus")
					}
				case "host-blur":
					h.MustFocus("Step One")
					h.Frame()
					removeFirst()
					ui.Flush()
					c.Blur()
					h.SettleFrames(2)
					if ui.Untrack(c.Root().FocusWithin) {
						t.Fatal("step removal handoff overrode host Blur")
					}
				case "inactive":
					h.MustFocus("Step One")
					h.Frame()
					h.SetWindowActive(false)
					removeFirst()
					h.SettleFrames(2)
					if h.Focused("Step Two") {
						t.Fatal("step removal handed off focus while window was inactive")
					}
				case "hidden":
					h.MustFocus("Step One")
					h.Frame()
					h.SetWindowHidden(true)
					removeFirst()
					h.SettleFrames(2)
					if h.Focused("Step Two") {
						t.Fatal("step removal handed off focus while window was hidden")
					}
				}
			})
		}
	})

	t.Run("remove-focused-while-enabling-only-neighbor", func(t *testing.T) {
		for _, mode := range []string{"handoff", "host-blur", "host-redirect"} {
			t.Run(mode, func(t *testing.T) {
				var model stepper.State
				if err := model.Replace([]stepper.StepItem{
					{ID: "alpha", Title: "Alpha", State: status.Done},
					{ID: "beta", Title: "Beta", State: status.Pending, Disabled: true},
				}, "alpha"); err != nil {
					t.Fatal(err)
				}
				var c *ui.Context
				var outside ui.Element
				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Column().Style(s.Width(480)).Children(func() {
						outside = ui.Button("Outside")
						stepper.Stepper(model.StepItems, stepper.Options{
							Current:  model.Current,
							OnSelect: func(string) {},
						})
					})
				}, testkit.WithSize(520, 240), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				h.MustFocus("Alpha")
				h.Frame()
				if err := model.Replace([]stepper.StepItem{
					{ID: "beta", Title: "Beta", State: status.Pending, Disabled: false},
				}, "beta"); err != nil {
					t.Fatal(err)
				}
				switch mode {
				case "host-blur":
					ui.Flush()
					c.Blur()
				case "host-redirect":
					ui.Flush()
					outside.Focus()
				}
				h.SettleFrames(3)

				switch mode {
				case "handoff":
					if !h.Focused("Beta") {
						t.Fatal("removing Alpha while enabling only neighbor Beta left Beta unfocused")
					}
				case "host-blur":
					if ui.Untrack(c.Root().FocusWithin) {
						t.Fatal("deferred handoff to newly enabled Beta overrode host Blur")
					}
				case "host-redirect":
					if !outside.Focused() {
						t.Fatal("deferred handoff to newly enabled Beta overrode explicit host focus")
					}
				}
			})
		}
	})
}
