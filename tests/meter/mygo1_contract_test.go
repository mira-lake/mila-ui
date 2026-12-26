package meter_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/prop"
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

func TestUsageColorOutsideWindow(t *testing.T) {
	if !meter.UsageColor(nil, 0).IsSet() || !meter.UsageColor(theme.TokensPtrFor(nil), 2).IsSet() {
		t.Fatal("UsageColor outside window returned unset color")
	}
}

func TestMeterDisabledContractAcrossWidgets(t *testing.T) {
	t.Run("CapacityBar", func(t *testing.T) {
		val := ui.NewSignal(40.0)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return meter.CapacityBar(val, 100.0, meter.CapacityBarOptions{Label: prop.Str("Bar")})
			},
			ChurnInternal: func(h *testkit.Harness) {
				val.Set(70)
				h.Frame()
				val.Set(40)
				h.Frame()
			},
		})
	})

	t.Run("ReadingRow", func(t *testing.T) {
		val := ui.NewSignal(40.0)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return meter.ReadingRow(val, 100.0, meter.ReadingRowOptions{
					Label:     prop.Str("Row"),
					ValueText: prop.Str("40%"),
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				val.Set(70)
				h.Frame()
				val.Set(40)
				h.Frame()
			},
		})
	})

	t.Run("CapacityReading", func(t *testing.T) {
		val := ui.NewSignal(40.0)
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return meter.CapacityReading(val, 100.0, meter.CapacityReadingOptions{
					Label:     prop.Str("CapRead"),
					ValueText: prop.Str("40%"),
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				val.Set(70)
				h.Frame()
				val.Set(40)
				h.Frame()
			},
		})
	})

	t.Run("UsageMeter", func(t *testing.T) {
		used := ui.NewSignal(6.0)
		segs := []meter.UsageSegment{
			{ID: "docs", Label: "Docs", Value: 4},
			{ID: "cache", Label: "Cache", Value: 2},
		}
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return meter.UsageMeter(used, 10.0, meter.UsageMeterOptions{
					Label:    prop.Str("Storage"),
					Segments: func() []meter.UsageSegment { return segs },
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				used.Set(8.0)
				h.Frame()
				used.Set(6.0)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				if b, ok := h.AccessByRole(ui.RoleToggleButton, "Docs, 4.0"); ok {
					h.ClickAt(testkit.AccessCenter(b))
					h.MoveTo(ui.Point{X: 355, Y: 175})
				}
			},
		})
	})
}

func TestMeterZeroOptions(t *testing.T) {
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Gap(8)).Children(func() {
			meter.CapacityBar(40.0, 100.0, meter.CapacityBarOptions{})
			meter.ReadingRow(40.0, 100.0, meter.ReadingRowOptions{})
			meter.CapacityReading(40.0, 100.0, meter.CapacityReadingOptions{})
			meter.UsageMeter(40.0, 100.0, meter.UsageMeterOptions{})
		})
	}, testkit.WithSize(420, 600), testkit.WithMode(theme.AppearanceLight))
	h.Frame()
}

func TestUsageColorTracksThemeSwitchWithExplicitTokens(t *testing.T) {
	testkit.AssertMeterTokenColor(t, func(tokens *theme.Tokens) s.Color {
		return meter.UsageColor(tokens, 0)
	})
}
