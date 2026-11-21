package slider_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleReasoningLevels() []slider.ReasoningLevel {
	return []slider.ReasoningLevel{
		{ID: "low", Label: "Low"},
		{ID: "medium", Label: "Medium"},
		{ID: "high", Label: "High"},
		{ID: "xhigh", Label: "Extra High", ShortLabel: "Max", Ultra: true, Warning: "Uses more tokens and takes longer"},
	}
}

func TestReasoningSliderClickLabelsAndKeyboard(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		levels := sampleReasoningLevels()
		selected := "medium"
		var changed []string
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Width(280).Padding(16).Children(func() {
				c.Key("reasoning")
				slider.ReasoningSlider(c, &selected, levels, slider.ReasoningSliderOptions{
					Label: "Reasoning effort",
					OnChange: func(id string) {
						changed = append(changed, id)
					},
				})
			})
		}, 340, 140)
		if rtl {
			tt.SetDirection(ui.RightToLeft)
		}
		tt.Frame()

		a := sliderAccess(t, tt, ui.RoleSlider, "Reasoning effort")
		if a.Min != 0 || a.Max != 3 || a.Now != 1 || a.Step != 1 {
			t.Fatalf("rtl=%v unexpected slider range: %+v", rtl, a)
		}

		// Click the "Extra High" / "Max" stop label button directly.
		maxBtn := sliderAccess(t, tt, ui.RoleButton, "Extra High")
		tt.ClickAt(maxBtn.Bounds.X+maxBtn.Bounds.W/2, maxBtn.Bounds.Y+maxBtn.Bounds.H/2)
		tt.Frame()
		if selected != "xhigh" {
			t.Fatalf("rtl=%v clicking Max label: got %q want xhigh", rtl, selected)
		}

		// Focus slider by clicking its track and step with keyboard (Home -> ArrowRight -> End).
		tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
		tt.Frame()
		tt.Key(0, ui.KeyHome)
		tt.Frame()
		if selected != "low" {
			t.Fatalf("rtl=%v Home key: got %q want low", rtl, selected)
		}

		tt.Key(0, ui.KeyRight)
		tt.Frame()
		wantAfterRight := "medium"
		if rtl {
			// In RTL, ArrowRight decrements or stays at min (0 -> low).
			wantAfterRight = "low"
		}
		if selected != wantAfterRight {
			t.Fatalf("rtl=%v ArrowRight: got %q want %q", rtl, selected, wantAfterRight)
		}

		tt.Key(0, ui.KeyEnd)
		tt.Frame()
		if selected != "xhigh" {
			t.Fatalf("rtl=%v End key: got %q want xhigh", rtl, selected)
		}

		if len(changed) == 0 || !slices.Contains(changed, "xhigh") || !slices.Contains(changed, "low") {
			t.Fatalf("rtl=%v expected OnChange events, got %v", rtl, changed)
		}
	}
}

func TestReasoningSliderFastIndependenceAndFrameBudget(t *testing.T) {
	levels := sampleReasoningLevels()
	selected := "high"
	fast := false
	reduceMotion := false

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(280).Padding(16).Children(func() {
			c.Key("reasoning")
			slider.ReasoningSlider(c, &selected, levels, slider.ReasoningSliderOptions{
				Label:        "Effort",
				Fast:         fast,
				ReduceMotion: reduceMotion,
			})
		})
	}, 340, 140)

	// Settle any initial frame.
	tt.Frame()
	tt.Frame()
	if tt.FramePending() {
		t.Fatalf("normal level with Fast=false should have zero idle pending animations")
	}

	// Enabling Fast activates streaming particles without changing effort level.
	fast = true
	tt.Frame()
	if selected != "high" {
		t.Fatalf("Fast toggle mutated selected effort: %q", selected)
	}
	if !tt.FramePending() {
		t.Fatalf("expected active animation frame when Fast=true")
	}

	// ReduceMotion suppresses continuous particle animation frames.
	reduceMotion = true
	tt.Frame()
	tt.Frame()
	if tt.FramePending() {
		t.Fatalf("expected zero pending animation when ReduceMotion=true")
	}

	// Ultra level with Fast=false and ReduceMotion=false drives gentle drift frames.
	reduceMotion = false
	fast = false
	selected = "xhigh"
	tt.Frame()
	if !tt.FramePending() {
		t.Fatalf("expected active animation frame on Ultra level")
	}
}

func TestReasoningSliderEdgeCasesAndDisabled(t *testing.T) {
	levels := sampleReasoningLevels()
	selected := ""
	disabled := false
	changes := 0

	// Empty levels slice renders nothing cleanly.
	emptySel := "low"
	emptyTT := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		c.Key("empty")
		el := slider.ReasoningSlider(c, &emptySel, nil, slider.ReasoningSliderOptions{Label: "Empty"})
		if el.ID() != 0 {
			t.Fatalf("expected zero ui.Element for empty levels")
		}
	}, 260, 100)
	emptyTT.Frame()

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Width(280).Padding(16).Children(func() {
			c.Key("reasoning")
			slider.ReasoningSlider(c, &selected, levels, slider.ReasoningSliderOptions{
				Label:    "Effort",
				Disabled: disabled,
				OnChange: func(string) { changes++ },
			})
		})
	}, 340, 140)
	tt.Frame()

	// Unknown / empty initial selection remains empty until interaction.
	if selected != "" {
		t.Fatalf("expected empty initial selection to stay empty, got %q", selected)
	}

	// Disabled blocks label clicks and keyboard navigation.
	disabled = true
	tt.Frame()
	highBtn := sliderAccess(t, tt, ui.RoleButton, "High")
	tt.ClickAt(highBtn.Bounds.X+highBtn.Bounds.W/2, highBtn.Bounds.Y+highBtn.Bounds.H/2)
	tt.Frame()
	if selected != "" || changes != 0 {
		t.Fatalf("disabled slider mutated selection=%q changes=%d", selected, changes)
	}

	// Re-enabling allows choosing a stop from unfilled state.
	disabled = false
	tt.Frame()
	highBtn = sliderAccess(t, tt, ui.RoleButton, "High")
	tt.ClickAt(highBtn.Bounds.X+highBtn.Bounds.W/2, highBtn.Bounds.Y+highBtn.Bounds.H/2)
	tt.Frame()
	if selected != "high" || changes != 1 {
		t.Fatalf("expected high with 1 change, got selection=%q changes=%d", selected, changes)
	}
}

func TestReasoningSliderSixStopsLayoutAndUltraOnly(t *testing.T) {
	levels := []slider.ReasoningLevel{
		{ID: "low", Label: "Low", ShortLabel: "low"},
		{ID: "medium", Label: "Medium", ShortLabel: "med"},
		{ID: "high", Label: "High", ShortLabel: "high"},
		{ID: "xhigh", Label: "Extra High", ShortLabel: "xhigh"},
		{ID: "max", Label: "Max", ShortLabel: "max"},
		{ID: "ultra", Label: "Ultra", ShortLabel: "ultra", Ultra: true, Warning: "Uses more tokens and takes longer"},
	}
	selected := "max"
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(288).Padding(0).Children(func() {
			c.Key("reasoning-6")
			slider.ReasoningSlider(c, &selected, levels, slider.ReasoningSliderOptions{
				Label: "Reasoning effort",
			})
		})
	}, 320, 120)
	tt.Frame()
	tt.Frame()

	// "max" is not marked Ultra so it must not run continuous ambient glow frames.
	if tt.FramePending() {
		t.Fatalf("expected zero pending animation on non-Ultra max stop")
	}

	// All 6 stop buttons must lay out in ascending X order without overlap and click cleanly.
	var prevRight float32 = -1
	for _, lvl := range levels {
		btn := sliderAccess(t, tt, ui.RoleButton, lvl.Label)
		if btn.Bounds.W <= 0 || btn.Bounds.H <= 0 {
			t.Fatalf("stop %q has degenerate bounds: %+v", lvl.ID, btn.Bounds)
		}
		if prevRight > 0 && btn.Bounds.X < prevRight-0.5 {
			t.Fatalf("stop %q overlaps previous stop: prevRight=%.1f curr=%+v", lvl.ID, prevRight, btn.Bounds)
		}
		prevRight = btn.Bounds.X + btn.Bounds.W
		tt.ClickAt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
		tt.Frame()
		if selected != lvl.ID {
			t.Fatalf("clicking stop %q selected %q", lvl.ID, selected)
		}
	}

	// Ending on genuine Ultra stop activates gentle drift frames.
	if !tt.FramePending() {
		t.Fatalf("expected active ambient animation on Ultra stop")
	}
}

func TestReasoningSliderUltrafastSpeedAndReduceMotion(t *testing.T) {
	levels := sampleReasoningLevels()
	selected := "high"
	speed := slider.ReasoningSpeedStandard
	reduceMotion := false

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(288).Padding(16).Children(func() {
			c.Key("reasoning-speed")
			slider.ReasoningSlider(c, &selected, levels, slider.ReasoningSliderOptions{
				Label:        "Effort",
				Speed:        speed,
				ReduceMotion: reduceMotion,
			})
		})
	}, 340, 140)

	tt.Frame()
	tt.Frame()
	if tt.FramePending() {
		t.Fatalf("expected zero idle frames on Standard speed")
	}

	speed = slider.ReasoningSpeedUltrafast
	tt.Frame()
	if selected != "high" {
		t.Fatalf("Ultrafast speed mutated selected stop: %q", selected)
	}
	if !tt.FramePending() {
		t.Fatalf("expected active warp stream frames on Ultrafast speed")
	}

	reduceMotion = true
	tt.Frame()
	tt.Frame()
	if tt.FramePending() {
		t.Fatalf("expected zero pending frames on Ultrafast when ReduceMotion=true")
	}
}

func TestReasoningSliderSiblingKeysIsolated(t *testing.T) {
	levels := sampleReasoningLevels()
	selA := "low"
	selB := "high"

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(300).Gap(12).Children(func() {
			c.Key("slider-a")
			slider.ReasoningSlider(c, &selA, levels, slider.ReasoningSliderOptions{Label: "Slider A"})
			c.Key("slider-b")
			slider.ReasoningSlider(c, &selB, levels, slider.ReasoningSliderOptions{Label: "Slider B"})
		})
	}, 340, 220)
	tt.Frame()

	slA := sliderAccess(t, tt, ui.RoleSlider, "Slider A")
	tt.ClickAt(slA.Bounds.X+slA.Bounds.W-16, slA.Bounds.Y+slA.Bounds.H/2)
	tt.Frame()
	if selA != "xhigh" {
		t.Fatalf("expected Slider A to select xhigh, got %q", selA)
	}
	if selB != "high" {
		t.Fatalf("Slider A interaction mutated Slider B: %q", selB)
	}
}

func TestReasoningSliderHitTestMatchesPaintedInsetLTRAndRTL(t *testing.T) {
	levels := []slider.ReasoningLevel{
		{ID: "low", Label: "Low", ShortLabel: "low"},
		{ID: "medium", Label: "Medium", ShortLabel: "med"},
		{ID: "high", Label: "High", ShortLabel: "high"},
		{ID: "xhigh", Label: "Extra High", ShortLabel: "xhigh"},
		{ID: "max", Label: "Max", ShortLabel: "max"},
		{ID: "ultra", Label: "Ultra", ShortLabel: "ultra", Ultra: true},
	}

	for _, tc := range []struct {
		name string
		dir  ui.Direction
	}{
		{name: "LTR", dir: ui.LeftToRight},
		{name: "RTL", dir: ui.RightToLeft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := "low"
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Direction(tc.dir).Width(288).Padding(16).Children(func() {
					c.Key("six-stop")
					slider.ReasoningSlider(c, &selected, levels, slider.ReasoningSliderOptions{
						Label:        "Effort",
						ReduceMotion: true,
					})
				})
			}, 340, 140)
			tt.Frame()

			sl := sliderAccess(t, tt, ui.RoleSlider, "Effort")
			const inset = float32(16)
			span := sl.Bounds.W - 2*inset
			stepW := span / float32(len(levels)-1)
			cy := sl.Bounds.Y + sl.Bounds.H/2
			stopX := func(i int) float32 {
				frac := float32(i) / float32(len(levels)-1)
				if tc.dir == ui.RightToLeft {
					frac = 1 - frac
				}
				return sl.Bounds.X + inset + frac*span
			}
			for i, want := range levels {
				// Test both sides near the painted stop boundary (±0.42*stepW) to ensure
				// hit testing shares the exact 16-DIP inset range with painted ticks/thumb.
				offsets := []float32{0}
				if i > 0 {
					offsets = append(offsets, -0.42*stepW)
				}
				if i < len(levels)-1 {
					offsets = append(offsets, 0.42*stepW)
				}
				for _, dx := range offsets {
					if tc.dir == ui.RightToLeft {
						dx = -dx
					}
					x := stopX(i) + dx
					tt.ClickAt(x, cy)
					tt.Frame()
					if selected != want.ID {
						t.Fatalf("%s click stop %d (%q) at x=%.1f (dx=%.1f) selected %q (bounds=%+v)", tc.name, i, want.ID, x, dx, selected, sl.Bounds)
					}
				}
			}

			// Verify drag near painted boundaries tracks the same inset coordinate range.
			tt.Press(stopX(0), cy)
			tt.Frame()
			dragTarget := stopX(4)
			if tc.dir == ui.RightToLeft {
				dragTarget -= 0.40 * stepW
			} else {
				dragTarget += 0.40 * stepW
			}
			tt.Move(dragTarget, cy)
			tt.Frame()
			if selected != "max" {
				t.Fatalf("%s drag near stop 4 boundary got %q, want max", tc.name, selected)
			}
			tt.Release(stopX(5), cy)
			tt.Frame()
			if selected != "ultra" {
				t.Fatalf("%s drag release at stop 5 got %q, want ultra", tc.name, selected)
			}
		})
	}
}

func TestReasoningSliderStaleAndSingleStopActivation(t *testing.T) {
	levels := sampleReasoningLevels()
	selected := "legacy-stale-id"
	changes := 0

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(288).Padding(16).Children(func() {
			c.Key("stale")
			slider.ReasoningSlider(c, &selected, levels, slider.ReasoningSliderOptions{
				Label: "Stale Effort",
				OnChange: func(string) {
					changes++
				},
			})
		})
	}, 340, 140)
	tt.Frame()

	// Clicking stop 0 on the track must activate levels[0] even when *selected is a stale non-empty ID.
	sl := sliderAccess(t, tt, ui.RoleSlider, "Stale Effort")
	tt.ClickAt(sl.Bounds.X+16, sl.Bounds.Y+sl.Bounds.H/2)
	tt.Frame()
	if selected != "low" || changes != 1 {
		t.Fatalf("clicking stop 0 with stale selection got selected=%q changes=%d, want low/1", selected, changes)
	}

	// Single-stop slider with stale selection should also activate stop 0 on click.
	singleLevels := []slider.ReasoningLevel{{ID: "only", Label: "Only", ShortLabel: "only"}}
	singleSel := "unknown"
	singleChanges := 0
	ttSingle := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(240).Padding(16).Children(func() {
			c.Key("single")
			slider.ReasoningSlider(c, &singleSel, singleLevels, slider.ReasoningSliderOptions{
				Label: "Single Effort",
				OnChange: func(string) {
					singleChanges++
				},
			})
		})
	}, 280, 140)
	ttSingle.Frame()

	slSingle := sliderAccess(t, ttSingle, ui.RoleSlider, "Single Effort")
	ttSingle.ClickAt(slSingle.Bounds.X+slSingle.Bounds.W/2, slSingle.Bounds.Y+slSingle.Bounds.H/2)
	ttSingle.Frame()
	if singleSel != "only" || singleChanges != 1 {
		t.Fatalf("clicking single-stop slider with stale selection got selected=%q changes=%d, want only/1", singleSel, singleChanges)
	}
}

func TestWaveReasoningEmptyCatalogDoesNotRekeyNextControl(t *testing.T) {
	selected := "low"
	levels := sampleReasoningLevels()
	var siblingID uint64
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("reasoning")
		slider.ReasoningSlider(c, &selected, levels, slider.ReasoningSliderOptions{Label: "Effort"})
		siblingID = ui.Button(c, "Next control").ID()
	}, 340, 140)
	if err := tt.Click("Next control"); err != nil {
		t.Fatal(err)
	}
	initialID := siblingID
	levels = nil
	tt.Frame()
	if siblingID != initialID || !tt.Focused("Next control") {
		t.Fatal("empty reasoning catalog replaced its sibling's identity or focus")
	}
}
