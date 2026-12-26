package meter_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMeterSecondaryAndMiddleButtonCaptureIsolation(t *testing.T) {
	for _, nonPrimary := range []int{1, 2} {
		t.Run("usage-legend-button-"+string(rune('0'+nonPrimary)), func(t *testing.T) {
			// UsageMeter legend buttons A != B.
			o := usageMotionOptions()
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(380)).Children(func() {
					meter.UsageMeter(6.0, 10.0, o)
				})
			}, testkit.WithSize(420, 320), testkit.WithMode(theme.AppearanceLight))
			tt := h.Tester
			a, okA := tt.AccessByRole(ui.RoleToggleButton, "Documents, 4.0 GB")
			b, okB := tt.AccessByRole(ui.RoleToggleButton, "Cache, 2.0 GB")
			if !okA || !okB {
				t.Fatalf("missing legend targets: A=%t B=%t", okA, okB)
			}
			testkit.AssertDisjoint(t, a.Bounds, b.Bounds)
			ptA := ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2}
			ptB := ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2}

			// Critical steal case: primary pressed on A, non-primary steals on B,
			// primary released ON B (where SDK would fire Click on B without guard),
			// non-primary released LAST on B.
			tt.PressButton(ptA, 0, 1)
			tt.PressButton(ptB, nonPrimary, 1)
			tt.ReleaseButton(ptB, 0)
			tt.ReleaseButton(ptB, nonPrimary)
			tt.Frame()
			if aNow, _ := tt.AccessByRole(ui.RoleToggleButton, "Documents, 4.0 GB"); aNow.Checked {
				t.Fatal("non-primary capture triggered spurious toggle on A")
			}
			if bNow, _ := tt.AccessByRole(ui.RoleToggleButton, "Cache, 2.0 GB"); bNow.Checked {
				t.Fatal("non-primary capture release on ptB triggered spurious toggle on B")
			}

			// Move-away negative case: release primary at ptA, non-primary last at ptB.
			tt.PressButton(ptA, 0, 1)
			tt.PressButton(ptB, nonPrimary, 1)
			tt.ReleaseButton(ptA, 0)
			tt.ReleaseButton(ptB, nonPrimary)
			tt.Frame()
			if aNow, _ := tt.AccessByRole(ui.RoleToggleButton, "Documents, 4.0 GB"); aNow.Checked {
				t.Fatal("move-away sequence toggled A")
			}
			if bNow, _ := tt.AccessByRole(ui.RoleToggleButton, "Cache, 2.0 GB"); bNow.Checked {
				t.Fatal("move-away sequence toggled B")
			}

			// Subsequent legitimate primary click on B and keyboard Space on A both succeed.
			tt.ClickAt(ptB)
			tt.Frame()
			if bNow, _ := tt.AccessByRole(ui.RoleToggleButton, "Cache, 2.0 GB"); !bNow.Checked {
				t.Fatal("legitimate primary click on B failed after steal")
			}
			if err := tt.Focus("Documents, 4.0 GB"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeySpace)
			tt.Frame()
			if aNow, _ := tt.AccessByRole(ui.RoleToggleButton, "Documents, 4.0 GB"); !aNow.Checked {
				t.Fatal("follow-up keyboard activation was poisoned after non-primary sequence")
			}
		})

	}
}
