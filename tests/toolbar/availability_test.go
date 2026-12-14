package toolbar_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarInheritedDisabledFace(t *testing.T) {
	inherited := ui.NewSignal(false)
	checked := ui.NewSignal(true)
	appearance := theme.Theme(false)
	appearance.DisableAutoDimming = true

	for _, late := range []bool{false, true} {
		t.Run(map[bool]string{false: "before", true: "after"}[late], func(t *testing.T) {
			inherited.Set(false)
			h := testkit.New(t, func() {
				ui.Current().SetTheme(appearance)
				parent := ui.Column()
				if !late {
					parent.Disabled(inherited)
				}
				parent.Children(func() {
					toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{
						{ID: "pin", Label: "Pin", Checked: checked, Pinned: true},
						{ID: "sync", Label: "Sync", Checked: checked, Switch: true, Pinned: true},
						{ID: "send", Label: "Send", Variant: toolbar.VariantPrimary, Pinned: true},
						{ID: "read", Label: "Read recent updates", Badge: &badge.Item{Dot: true}},
					}}}, toolbar.Options{
						Width:     285,
						MoreLabel: prop.Str("More"),
					}).Disabled(func() bool { return !inherited.Get() })
				})
				if late {
					parent.Disabled(inherited)
				}
			}, testkit.WithSize(440, 140), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.Frame()
			mustAccess(t, tt, ui.RoleToggleButton, "Pin")
			mustAccess(t, tt, ui.RoleSwitch, "Sync")
			mustAccess(t, tt, ui.RoleButton, "Send")
			more := mustAccess(t, tt, ui.RoleMenuButton, "More")
			explicit := bytes.Clone(tt.Image().Pix)

			inherited.Set(true)
			tt.Frame()
			tt.Frame()
			if got := mustAccess(t, tt, ui.RoleMenuButton, "More"); got.Description != more.Description || !got.Disabled {
				t.Fatalf("late=%t: inherited disabled More = %+v, explicit = %+v", late, got, more)
			}
			if !bytes.Equal(explicit, tt.Image().Pix) {
				t.Fatalf("late=%t: inherited and explicit disabled faces differ", late)
			}
		})
	}
}

func TestToolbarControlsAvailableAfterHiddenLayout(t *testing.T) {
	hidden := ui.NewSignal(false)
	checked := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Hidden(hidden).Children(func() {
			toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{
				{ID: "pin", Label: "Pin", Checked: checked},
			}}}, toolbar.Options{Width: 240})
		})
	}, testkit.WithSize(320, 140), testkit.WithReduceMotion(true))
	tt := h.Tester
	hidden.Set(true)
	tt.Frame()
	tt.Frame()
	h.AssertBudget("hidden-idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		tt.Advance(time.Second)
	})
	if tt.Timers() != 0 {
		t.Fatalf("hidden controls scheduled an idle timer: %d", tt.Timers())
	}
	hidden.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if got := mustAccess(t, tt, ui.RoleToggleButton, "Pin"); got.Disabled {
		t.Fatal("returned control still reflects the hidden layout")
	}
	mustClick(t, tt, "Pin")
	if !checked.Peek() {
		t.Fatal("returned control lost its first click")
	}
}
