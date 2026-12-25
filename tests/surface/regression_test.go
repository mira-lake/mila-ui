package surface_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

func TestDrawerZeroFrameOwnerDisableBlocksActionClick(t *testing.T) {
	open := ui.NewSignal(true)
	ownerDis := ui.NewSignal(false)
	clicks := 0

	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill, s.Fill)).Disabled(ownerDis).Children(func() {
			surface.Drawer(open, surface.DrawerOptions{Title: prop.Str("Sheet")}, func() {
				ui.Button("Confirm").OnClick(func() { clicks++ })
			}, nil, nil)
		})
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
	h.SettleMotion(time.Second)

	btn := h.MustAccessByRole(ui.RoleButton, "Confirm")
	pt := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}

	// Disable the owner synchronously without an intervening paint frame.
	ownerDis.Set(true)
	h.Press(pt, 0)
	h.Release(pt)

	if clicks != 0 {
		t.Fatalf("drawer action executed after zero-frame owner disable: clicks=%d", clicks)
	}
	if _, stillOpen := h.AccessByRole(ui.RoleDialog, "Sheet"); stillOpen {
		t.Fatal("drawer remained open after input under disabled owner")
	}
}
