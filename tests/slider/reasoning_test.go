package slider_test

import (
	"fmt"
	"image/color"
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

func renderTestReasoningSlider(c *ui.Context, style string, selected *string, levels []slider.ReasoningLevel, onChange func(string)) ui.Element {
	if style == "basic" {
		return slider.BasicReasoningSlider(c, selected, levels, slider.BasicReasoningSliderOptions{
			Label: "Effort", ReduceMotion: true, OnChange: onChange,
		})
	}
	return slider.ReasoningSlider(c, selected, levels, slider.ReasoningSliderOptions{
		Label: "Effort", ReduceMotion: true, OnChange: onChange,
	})
}

func TestReasoningSliderFirstStopSelection(t *testing.T) {
	for _, style := range []string{"capsule", "basic"} {
		for _, tc := range []struct {
			name, initial string
			removeCurrent bool
			clickLabel    bool
			beforeInput   string
		}{
			{name: "stale Home", initial: "old"},
			{name: "stale label", initial: "old", clickLabel: true},
			{name: "known Home", initial: "high"},
			{name: "host edit before Home", initial: "high", beforeInput: "old"},
			{name: "removed Home", initial: "old", removeCurrent: true},
			{name: "removed label", initial: "old", removeCurrent: true, clickLabel: true},
		} {
			t.Run(style+"/"+tc.name, func(t *testing.T) {
				levels := []slider.ReasoningLevel{{ID: "low", Label: "Low"}, {ID: "high", Label: "High"}}
				if tc.removeCurrent {
					levels = []slider.ReasoningLevel{levels[1], levels[0], {ID: "old", Label: "Old"}}
				}
				selected := tc.initial
				var changes []string
				onChange := func(id string) {
					if id != selected {
						t.Fatalf("callback %q saw bound value %q", id, selected)
					}
					changes = append(changes, id)
				}
				homeKeys := 0
				tt := ui.NewTester(func(c *ui.Context) {
					c.Key("effort")
					track := renderTestReasoningSlider(c, style, &selected, levels, onChange)
					track.ObserveInput(func(ev ui.InputEvent) {
						if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyHome && ev.Mods == 0 {
							homeKeys++
						}
					})
				}, 320, 120)
				tt.Frame()
				if tc.removeCurrent {
					if got := sliderAccess(t, tt, ui.RoleSlider, "Effort").Now; got != 2 {
						t.Fatalf("old stop before removal: native position %v, want 2", got)
					}
					levels = levels[:2]
					tt.Frame()
				}
				tt.Key(0, ui.KeyTab)
				if !sliderAccess(t, tt, ui.RoleSlider, "Effort").Focused {
					t.Fatal("Tab did not focus the track")
				}
				tt.Key(ui.Shift, ui.KeyHome)
				if selected != tc.initial || len(changes) != 0 {
					t.Fatalf("before selection: bound value %q, callbacks %q", selected, changes)
				}
				if tc.beforeInput != "" {
					// The key can arrive before a frame shows the host's edit.
					selected = tc.beforeInput
				}
				first := levels[0]
				for attempt := 1; attempt <= 2; attempt++ {
					if tc.clickLabel {
						r := sliderAccess(t, tt, ui.RoleButton, first.Label).Bounds
						tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
					} else {
						tt.Key(0, ui.KeyHome)
						if homeKeys != attempt {
							t.Fatalf("track observed %d of %d Home presses", homeKeys, attempt)
						}
					}
					tt.Frame()
					if selected != first.ID || !slices.Equal(changes, []string{first.ID}) {
						t.Fatalf("attempt %d: bound value %q, callbacks %q; want %q once", attempt, selected, changes, first.ID)
					}
				}
			})
		}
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

func TestReasoningSliderSemanticTrackAcrossAppearances(t *testing.T) {
	for _, o := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight}, {Mode: theme.AppearanceDark}, {Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		name := string(o.Mode)
		if o.HighContrast {
			name += "-high-contrast"
		}
		t.Run(name, func(t *testing.T) {
			a := theme.NewAppearance(o)
			tok := theme.TokensForAppearance(a)
			selected := ""
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(a.Theme)
				ui.Column(c).Fill().Padding(20).Children(func() {
					slider.ReasoningSlider(c, &selected, sampleReasoningLevels(), slider.ReasoningSliderOptions{
						Label: "Reasoning effort", Speed: slider.ReasoningSpeedUltrafast, ReduceMotion: true,
					})
				})
			}, 440, 120)
			r := sliderAccess(t, tt, ui.RoleSlider, "Reasoning effort").Bounds
			pixel := func(x, y float32) color.RGBA { return tt.Image().RGBAAt(int(x), int(y)) }
			rgba := func(c ui.Color) color.RGBA { return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A} }
			y := r.Y + r.H/2 - 6
			if got := pixel(r.X+r.W/2, y); got != rgba(tok.Surface.Inset) {
				t.Errorf("empty track = %v, want %v", got, rgba(tok.Surface.Inset))
			}
			rim := tok.Border.Subtle
			if o.Mode == theme.AppearanceBlack || o.HighContrast {
				rim = tok.Border.Control
			}
			if got := pixel(r.X+r.W/2, r.Y+6); got != rgba(theme.Composite(rim, tok.Surface.Inset)) {
				t.Errorf("empty rim = %v, want %v", got, rgba(theme.Composite(rim, tok.Surface.Inset)))
			}
			maxStop := sliderAccess(t, tt, ui.RoleButton, "Extra High").Bounds
			tt.ClickAt(maxStop.X+maxStop.W/2, maxStop.Y+maxStop.H/2)
			if selected != "xhigh" {
				t.Fatal("clicking the end stop did not adopt it")
			}
			// Mirror the sample points and clear the end thumb whichever side it occupies.
			const sampleInset = 48
			left, right := r.X+sampleInset, r.X+r.W-sampleInset
			checkGradient := func(start, end float32) {
				t.Helper()
				teal, purple := pixel(start, y), pixel(end, y)
				// The ambient glows also tint the base gradient. Compare the
				// color bias of the two ends after the layers are composited.
				greenBias := func(c color.RGBA) int { return int(c.G) - int(c.R) }
				blueBias := func(c color.RGBA) int { return int(c.B) - int(c.G) }
				if greenBias(teal) < greenBias(purple)+25 || blueBias(purple) < blueBias(teal)+20 {
					t.Errorf("gradient lacks distinct teal and purple ends: %v to %v", teal, purple)
				}
			}
			checkGradient(left, right)
			tt.SetDirection(ui.RightToLeft)
			checkGradient(right, left)
		})
	}
}

func TestReasoningSliderAmbientGlowsMirrorInRTL(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, speed := range []slider.ReasoningSpeed{slider.ReasoningSpeedStandard, slider.ReasoningSpeedUltrafast} {
			t.Run(fmt.Sprintf("%s/speed=%v", mode, speed), func(t *testing.T) {
				selected := "xhigh"
				a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(a.Theme)
					ui.Column(c).Fill().Padding(20).Children(func() {
						slider.ReasoningSlider(c, &selected, sampleReasoningLevels(), slider.ReasoningSliderOptions{
							Label: "Reasoning effort", Speed: speed, ReduceMotion: true,
						})
					})
				}, 440, 120)
				r := sliderAccess(t, tt, ui.RoleSlider, "Reasoning effort").Bounds
				ltr := tt.Image()
				tt.SetDirection(ui.RightToLeft)
				rtl := tt.Image()
				left, right := int(r.X), int(r.X+r.W)-1
				middle := int(r.Y + r.H/2)
				// Sample the interior gradient and all three glow pools, clear
				// of the rounded caps, thumb, and tick marks.
				for y := middle - 9; y <= middle-4; y++ {
					for x := left + 38; x <= right-38; x++ {
						a, b := ltr.RGBAAt(x, y), rtl.RGBAAt(left+right-x, y)
						delta := max(int(a.R)-int(b.R), int(b.R)-int(a.R),
							int(a.G)-int(b.G), int(b.G)-int(a.G),
							int(a.B)-int(b.B), int(b.B)-int(a.B))
						if delta > 2 {
							t.Fatalf("mirrored track pixel at (%d, %d): LTR=%v RTL=%v", x, y, a, b)
						}
					}
				}
			})
		}
	}
}

func TestReasoningSliderLevelSwapEndsStaleDragCapture(t *testing.T) {
	levels := sampleReasoningLevels()
	selected := "low"
	var changes []string
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(288).Padding(16).Children(func() {
			c.Key("reasoning-level-swap")
			slider.ReasoningSlider(c, &selected, levels, slider.ReasoningSliderOptions{
				Label:        "Reasoning effort",
				ReduceMotion: true,
				OnChange: func(id string) {
					changes = append(changes, id)
				},
			})
		})
	}, 340, 140)
	tt.Frame()

	track := sliderAccess(t, tt, ui.RoleSlider, "Reasoning effort")
	r := track.Bounds
	midY := r.Y + r.H/2
	rightX := r.X + r.W - 16

	// Start dragging at the right end.
	tt.Press(rightX, midY)
	tt.Frame()
	if selected != "xhigh" {
		t.Fatalf("press right end: got %q want xhigh", selected)
	}

	// Updating only labels keeps active capture alive.
	levels = []slider.ReasoningLevel{
		{ID: "low", Label: "Low Renamed", ShortLabel: "lo"},
		{ID: "medium", Label: "Medium Renamed", ShortLabel: "md"},
		{ID: "high", Label: "High Renamed", ShortLabel: "hi"},
		{ID: "xhigh", Label: "Extra High Renamed", ShortLabel: "xh", Ultra: true},
	}
	tt.Frame()
	tt.Move(r.X+16, midY)
	tt.Frame()
	if selected != "low" {
		t.Fatalf("label-only update should preserve active drag capture: got %q want low", selected)
	}
	tt.Move(rightX, midY)
	tt.Frame()

	// Swapping the ordered stop IDs must retire the old capture so residual
	// pointer moves and release cannot overwrite the replacement set.
	changes = nil
	levels = []slider.ReasoningLevel{
		{ID: "fast", Label: "Fast"},
		{ID: "balanced", Label: "Balanced"},
		{ID: "deep", Label: "Deep"},
	}
	selected = "fast"
	tt.Frame()
	tt.Move(rightX-2, midY)
	tt.Frame()
	tt.Release(rightX-2, midY)
	tt.Frame()
	if selected != "fast" || len(changes) != 0 {
		t.Fatalf("stale drag capture mutated swapped levels: selected=%q changes=%v", selected, changes)
	}

	// Fresh click on the replacement set still adopts normally.
	tt.ClickAt(rightX, midY)
	tt.Frame()
	if selected != "deep" || !slices.Equal(changes, []string{"deep"}) {
		t.Fatalf("fresh click after level swap failed: selected=%q changes=%v", selected, changes)
	}
}

func TestReasoningSliderLevelIDBoundariesDuringDrag(t *testing.T) {
	for _, style := range []string{"basic", "capsule"} {
		t.Run(style, func(t *testing.T) {
			levels := []slider.ReasoningLevel{{ID: "a", Label: "One"}, {ID: "b\x00c", Label: "Two"}}
			selected := levels[0].ID
			var changes []string
			onChange := func(id string) {
				changes = append(changes, id)
				if id == "b\x00c" {
					// Replace the model in place during the old control's callback.
					levels[0].ID, levels[1].ID = "a\x00b", "c"
					selected = levels[0].ID
				}
			}
			tt := ui.NewTester(func(c *ui.Context) {
				c.Key("levels")
				renderTestReasoningSlider(c, style, &selected, levels, onChange)
			}, 320, 140)
			tt.Frame()
			r := sliderAccess(t, tt, ui.RoleSlider, "Effort").Bounds
			x, y := r.X+r.W-16, r.Y+r.H/2
			tt.Press(x, y)
			tt.Frame()
			tt.Move(x-1, y)
			tt.Frame()
			tt.Release(x-1, y)
			tt.Frame()
			if selected != "a\x00b" || !slices.Equal(changes, []string{"b\x00c"}) {
				t.Fatalf("old drag reached replacement: selected=%q, changes=%q", selected, changes)
			}
			tt.ClickAt(x, y)
			if selected != "c" || !slices.Equal(changes, []string{"b\x00c", "c"}) {
				t.Fatalf("new click: selected=%q, changes=%q", selected, changes)
			}
		})
	}
}

func TestReasoningSliderNarrowAndLongLabelsCompactFallbackLTRAndRTL(t *testing.T) {
	sixStops := []slider.ReasoningLevel{
		{ID: "low", Label: "Low", ShortLabel: "low"},
		{ID: "medium", Label: "Medium", ShortLabel: "med"},
		{ID: "high", Label: "High", ShortLabel: "high"},
		{ID: "xhigh", Label: "Extra High", ShortLabel: "xhigh"},
		{ID: "max", Label: "Max", ShortLabel: "max"},
		{ID: "ultra", Label: "Ultra", ShortLabel: "ultra", Ultra: true},
	}
	longStops := []slider.ReasoningLevel{
		{ID: "minimal", Label: "Minimal"},
		{ID: "balanced", Label: "Balanced"},
		{ID: "deep", Label: "Deep Thinking"},
		{ID: "extended", Label: "Extended Reasoning"},
		{ID: "max", Label: "Maximum Budget", Ultra: true},
	}

	for _, rtl := range []bool{false, true} {
		dirName := "LTR"
		if rtl {
			dirName = "RTL"
		}
		for _, width := range []float32{200, 160, 120} {
			t.Run(fmt.Sprintf("%s/six-stops-w%.0f", dirName, width), func(t *testing.T) {
				selected := "high"
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(true))
					ui.Column(c).Width(width).Padding(0).Children(func() {
						c.Key("narrow-six")
						slider.ReasoningSlider(c, &selected, sixStops, slider.ReasoningSliderOptions{
							Label:        "Reasoning effort",
							ReduceMotion: true,
						})
					})
				}, int(width)+40, 120)
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				tt.Frame()

				if _, ok := tt.AccessByRole(ui.RoleButton, "High"); ok {
					t.Fatalf("%s width=%.0f: expected overlapping 6-stop buttons to collapse to compact readout", dirName, width)
				}
				if !tt.HasText("High") || !tt.HasText("3 / 6") {
					t.Fatalf("%s width=%.0f: expected compact active readout High + 3 / 6, texts=%q", dirName, width, tt.Texts())
				}
				track := sliderAccess(t, tt, ui.RoleSlider, "Reasoning effort")
				tt.ClickAt(track.Bounds.X+track.Bounds.W/2, track.Bounds.Y+track.Bounds.H/2)
				tt.Key(0, ui.KeyEnd)
				if selected != "ultra" || !tt.HasText("Ultra") || !tt.HasText("6 / 6") {
					t.Fatalf("%s width=%.0f: End key in compact mode gave selected=%q texts=%q", dirName, width, selected, tt.Texts())
				}
			})
		}

		t.Run(dirName+"/long-labels-w220", func(t *testing.T) {
			selected := "extended"
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Width(220).Padding(8).Children(func() {
					c.Key("narrow-long")
					slider.ReasoningSlider(c, &selected, longStops, slider.ReasoningSliderOptions{
						Label:        "Reasoning effort",
						ReduceMotion: true,
					})
				})
			}, 260, 120)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()

			if _, ok := tt.AccessByRole(ui.RoleButton, "Deep Thinking"); ok {
				t.Fatalf("%s: expected crowded long stop labels to collapse into compact readout", dirName)
			}
			if !tt.HasText("Extended Reasoning") || !tt.HasText("4 / 5") {
				t.Fatalf("%s: expected compact readout Extended Reasoning + 4 / 5, texts=%q", dirName, tt.Texts())
			}
		})

		t.Run(dirName+"/wide-six-stops-disjoint", func(t *testing.T) {
			selected := "medium"
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Width(320).Padding(0).Children(func() {
					c.Key("wide-six")
					slider.ReasoningSlider(c, &selected, sixStops, slider.ReasoningSliderOptions{
						Label:        "Reasoning effort",
						ReduceMotion: true,
					})
				})
			}, 360, 120)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()

			var boxes []ui.Rect
			for _, lvl := range sixStops {
				btn := sliderAccess(t, tt, ui.RoleButton, lvl.Label)
				if btn.Bounds.W <= 0 || btn.Bounds.H <= 0 {
					t.Fatalf("%s stop %q degenerate bounds %+v", dirName, lvl.ID, btn.Bounds)
				}
				boxes = append(boxes, btn.Bounds)
			}
			for i := 1; i < len(boxes); i++ {
				if rtl {
					if boxes[i].X+boxes[i].W > boxes[i-1].X+0.5 {
						t.Fatalf("RTL stops %d and %d overlap: prev=%+v curr=%+v", i-1, i, boxes[i-1], boxes[i])
					}
				} else {
					if boxes[i].X < boxes[i-1].X+boxes[i-1].W-0.5 {
						t.Fatalf("LTR stops %d and %d overlap: prev=%+v curr=%+v", i-1, i, boxes[i-1], boxes[i])
					}
				}
			}
		})
	}
}
