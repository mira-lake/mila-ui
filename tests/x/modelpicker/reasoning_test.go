package modelpicker_test

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/modelpicker"
)

func sampleReasoningLevels() []modelpicker.Level {
	return []modelpicker.Level{
		{ID: "low", Label: "Low"},
		{ID: "medium", Label: "Medium"},
		{ID: "high", Label: "High"},
		{ID: "xhigh", Label: "Extra High", ShortLabel: "Max", Ultra: true},
	}
}

func renderTestReasoningSlider[V ui.ListValue[modelpicker.Level]](kind string, selected *ui.Signal[string], levels V, defaultID prop.Text, onChange func(string)) ui.Element {
	if kind == "basic" {
		return modelpicker.BasicSlider(selected, levels, modelpicker.BasicSliderOptions{
			Label: prop.Str("Effort"), DefaultID: defaultID, OnChange: onChange,
		})
	}
	return modelpicker.ReasoningSlider(selected, levels, modelpicker.ReasoningSliderOptions{
		Label: prop.Str("Effort"), DefaultID: defaultID, OnChange: onChange,
	})
}

func TestReasoningSliderDefaultDot(t *testing.T) {
	for _, kind := range []string{"capsule", "basic"} {
		t.Run(kind, func(t *testing.T) {
			levels := sampleReasoningLevels()
			selected, defaultID := ui.NewSignal("low"), ui.NewSignal("")
			var changes []string
			h := testkit.New(t, func() {
				renderTestReasoningSlider(kind, selected, levels, defaultID.Get, func(id string) {
					changes = append(changes, id)
				})
			}, testkit.WithSize(400, 120), testkit.WithReduceMotion(true))
			h.Frame()
			bounds := func() []ui.Rect {
				var boxes []ui.Rect
				for _, level := range levels {
					boxes = append(boxes, h.MustAccessByRole(ui.RoleButton, level.Label).Bounds)
				}
				return append(boxes, h.MustAccessByRole(ui.RoleSlider, "Effort").Bounds)
			}
			boxes, plain := bounds(), h.SnapshotRGBA()
			for _, tc := range []struct {
				id    string
				dotAt int
			}{
				{"medium", 1}, {"high", 2}, {"unknown", -1},
				{"medium", 1}, {"low", -1},
				{"high", 2}, {"", -1},
				{"medium", 1},
			} {
				id := tc.id
				defaultID.Set(id)
				h.Frame()
				if got := bounds(); !slices.Equal(got, boxes) {
					t.Fatalf("default %q moved controls: %v -> %v", id, boxes, got)
				}
				if selected.Peek() != "low" || len(changes) != 0 {
					t.Fatalf("default %q changed selection: value=%q callbacks=%q", id, selected.Peek(), changes)
				}
				img := h.Image()
				diff, count := testkit.DiffBounds(plain, img)
				if tc.dotAt < 0 {
					if count != 0 {
						t.Errorf("default %q changed %d pixels in %v, want none", id, count, diff)
					}
					continue
				}
				r := boxes[tc.dotAt]
				x, bottom := int(r.X+r.W/2), int(r.Y+r.H)
				// Allow antialiasing around a 3 DIP dot at the foot of the label.
				foot := image.Rect(x-4, bottom-5, x+4, bottom+1)
				if count < 4 || diff.Dx() < 2 || diff.Dy() < 2 || diff.Dx() > 5 || diff.Dy() > 5 || !diff.In(foot) {
					t.Errorf("default %q changed %d pixels in %v, want a small dot within %v", id, count, diff, foot)
					continue
				}
				c := img.RGBAAt(diff.Min.X+diff.Dx()/2, diff.Min.Y+diff.Dy()/2)
				if max(c.R, c.G, c.B)-min(c.R, c.G, c.B) > 40 {
					t.Errorf("default %q dot color %v looks saturated", id, c)
				}
			}
			r := boxes[1]
			h.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H - 2})
			if selected.Peek() != "medium" || !slices.Equal(changes, []string{"medium"}) {
				t.Fatalf("clicking marked label: value=%q callbacks=%q, want medium once", selected.Peek(), changes)
			}
		})
	}
}

func TestReasoningSliderDefaultDotEdgeLabels(t *testing.T) {
	levels := []modelpicker.Level{
		{ID: "low", Label: "Low", ShortLabel: "L"},
		{ID: "medium", Label: "Medium"},
		{ID: "high", Label: "High", ShortLabel: "H"},
	}
	for _, kind := range []string{"capsule", "basic"} {
		for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			t.Run(fmt.Sprintf("%s/%v", kind, dir), func(t *testing.T) {
				selected, def := ui.NewSignal("medium"), ui.NewSignal("")
				h := testkit.New(t, func() {
					renderTestReasoningSlider(kind, selected, levels, def.Get, nil)
				}, testkit.WithSize(340, 120), testkit.WithReduceMotion(true))
				h.SetDirection(dir)
				h.Frame()
				plain := h.SnapshotRGBA()
				for _, level := range []modelpicker.Level{levels[0], levels[2]} {
					r := h.MustAccessByRole(ui.RoleButton, level.Label).Bounds
					area := image.Rect(int(r.X), int(r.Y), int(r.X+r.W), int(r.Y+r.H))
					ink, ok := testkit.PaintedBounds(plain.SubImage(area), plain.RGBAAt(0, 0), 24)
					if !ok || ink.Dx() >= area.Dx()/2 {
						t.Fatalf("expected a short label at %v, got %v", area, ink)
					}
					def.Set(level.ID)
					h.Frame()
					dot, count := testkit.DiffBounds(plain, h.Image())
					// Compare the mark to the actual glyph, allowing 2 DIP for rounding and bearings.
					delta := (dot.Min.X + dot.Max.X) - (ink.Min.X + ink.Max.X)
					if count == 0 || delta < -4 || delta > 4 || dot.Min.Y < ink.Max.Y {
						t.Errorf("%s dot %v should sit under label %v in button %v", level.ID, dot, ink, area)
					}
				}
			})
		}
	}
}

func TestReasoningSliderDefaultDotHidden(t *testing.T) {
	for _, kind := range []string{"capsule", "basic"} {
		for _, tc := range []struct {
			name, current string
			width         float32
		}{
			{"empty", "", 400},
			{"stale", "stale", 400},
			{"compact", "high", 100},
		} {
			t.Run(kind+"/"+tc.name, func(t *testing.T) {
				selected, defaultID := ui.NewSignal(tc.current), ui.NewSignal("")
				h := testkit.New(t, func() {
					renderTestReasoningSlider(kind, selected, sampleReasoningLevels(), defaultID.Get, nil)
				}, testkit.WithSize(tc.width, 120), testkit.WithReduceMotion(true))
				h.Frame()
				if tc.name == "compact" && (!h.HasText("High") || !h.HasText("3 / 4")) {
					t.Fatalf("missing compact readout: %q", h.Texts())
				}
				plain := h.SnapshotRGBA()
				defaultID.Set("medium")
				h.Frame()
				if diff, count := testkit.DiffBounds(plain, h.Image()); count != 0 {
					t.Errorf("default changed %d pixels in %v, want none", count, diff)
				}
			})
		}
	}
}

func TestReasoningSliderFirstStopSelection(t *testing.T) {
	for _, kind := range []string{"capsule", "basic"} {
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
			t.Run(kind+"/"+tc.name, func(t *testing.T) {
				initLevels := []modelpicker.Level{{ID: "low", Label: "Low"}, {ID: "high", Label: "High"}}
				if tc.removeCurrent {
					initLevels = []modelpicker.Level{initLevels[1], initLevels[0], {ID: "old", Label: "Old"}}
				}
				levelsSig := ui.NewSignalFunc(initLevels, slices.Equal)
				selected := ui.NewSignal(tc.initial)
				var changes []string
				onChange := func(id string) {
					if id != selected.Peek() {
						t.Fatalf("callback %q saw bound value %q", id, selected.Peek())
					}
					changes = append(changes, id)
				}
				homeKeys := 0
				h := testkit.New(t, func() {
					track := renderTestReasoningSlider(kind, selected, levelsSig, nil, onChange)
					track.ObserveInput(func(ev ui.InputEvent) {
						if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyHome && ev.Mods == 0 {
							homeKeys++
						}
					})
				}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
				h.Frame()
				if tc.removeCurrent {
					if got := h.MustAccessByRole(ui.RoleSlider, "Effort").Now; got != 2 {
						t.Fatalf("old stop before removal: native position %v, want 2", got)
					}
					levelsSig.Set(initLevels[:2])
					h.Frame()
				}
				h.Key(0, ui.KeyTab)
				if !h.MustAccessByRole(ui.RoleSlider, "Effort").Focused {
					t.Fatal("Tab did not focus the track")
				}
				h.Key(ui.Shift, ui.KeyHome)
				if selected.Peek() != tc.initial || len(changes) != 0 {
					t.Fatalf("before selection: bound value %q, callbacks %q", selected.Peek(), changes)
				}
				if tc.beforeInput != "" {
					// The key can arrive before a frame shows the host's edit.
					selected.Set(tc.beforeInput)
				}
				first := levelsSig.Peek()[0]
				for attempt := 1; attempt <= 2; attempt++ {
					if tc.clickLabel {
						r := h.MustAccessByRole(ui.RoleButton, first.Label).Bounds
						h.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
					} else {
						h.Key(0, ui.KeyHome)
						if homeKeys != attempt {
							t.Fatalf("track observed %d of %d Home presses", homeKeys, attempt)
						}
					}
					h.Frame()
					if selected.Peek() != first.ID || !slices.Equal(changes, []string{first.ID}) {
						t.Fatalf("attempt %d: bound value %q, callbacks %q; want %q once", attempt, selected.Peek(), changes, first.ID)
					}
				}
			})
		}
	}
}

func TestReasoningSliderClickLabelsAndKeyboard(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		levels := sampleReasoningLevels()
		selected := ui.NewSignal("medium")
		var changed []string
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(16)).Children(func() {
				modelpicker.ReasoningSlider(selected, levels, modelpicker.ReasoningSliderOptions{
					Label: prop.Str("Reasoning effort"),
					OnChange: func(id string) {
						changed = append(changed, id)
					},
				})
			})
		}, testkit.WithSize(340, 140), testkit.WithMode(theme.AppearanceLight))
		if rtl {
			h.SetDirection(ui.RightToLeft)
		}
		h.Frame()

		a := h.MustAccessByRole(ui.RoleSlider, "Reasoning effort")
		if a.Min != 0 || a.Max != 3 || a.Now != 1 || a.Step != 1 {
			t.Fatalf("rtl=%v unexpected slider range: %+v", rtl, a)
		}

		// Click the "Extra High" / "Max" stop label button directly.
		maxBtn := h.MustAccessByRole(ui.RoleButton, "Extra High")
		h.ClickAt(ui.Point{X: maxBtn.Bounds.X + maxBtn.Bounds.W/2, Y: maxBtn.Bounds.Y + maxBtn.Bounds.H/2})
		h.Frame()
		if selected.Peek() != "xhigh" {
			t.Fatalf("rtl=%v clicking Max label: got %q want xhigh", rtl, selected.Peek())
		}

		// Focus slider by clicking its track and step with keyboard (Home -> ArrowRight -> End).
		h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
		h.Frame()
		h.Key(0, ui.KeyHome)
		h.Frame()
		if selected.Peek() != "low" {
			t.Fatalf("rtl=%v Home key: got %q want low", rtl, selected.Peek())
		}

		h.Key(0, ui.KeyRight)
		h.Frame()
		wantAfterRight := "medium"
		if rtl {
			wantAfterRight = "low"
		}
		if selected.Peek() != wantAfterRight {
			t.Fatalf("rtl=%v ArrowRight: got %q want %q", rtl, selected.Peek(), wantAfterRight)
		}

		h.Key(0, ui.KeyEnd)
		h.Frame()
		if selected.Peek() != "xhigh" {
			t.Fatalf("rtl=%v End key: got %q want xhigh", rtl, selected.Peek())
		}

		if len(changed) == 0 || !slices.Contains(changed, "xhigh") || !slices.Contains(changed, "low") {
			t.Fatalf("rtl=%v expected OnChange events, got %v", rtl, changed)
		}
	}
}

func TestReasoningSliderFastIndependenceAndFrameBudget(t *testing.T) {
	levels := sampleReasoningLevels()
	selected := ui.NewSignal("high")
	fast := ui.NewSignal(false)
	reduceMotion := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Padding(16)).Children(func() {
			theme.WithReducedMotion(reduceMotion, func() {
				modelpicker.ReasoningSlider(selected, levels, modelpicker.ReasoningSliderOptions{
					Label: prop.Str("Effort"),
					Speed: func() modelpicker.Speed {
						if fast.Get() {
							return modelpicker.SpeedFast
						}
						return modelpicker.SpeedStandard
					},
				})
			})
		})
	}, testkit.WithSize(340, 140), testkit.WithMode(theme.AppearanceDark))

	h.Frame()
	h.Frame()
	if h.MotionPending() {
		t.Fatalf("normal level with Fast=false should have zero idle pending animations")
	}

	// Enabling Fast activates streaming particles without changing effort level.
	fast.Set(true)
	h.Frame()
	if selected.Peek() != "high" {
		t.Fatalf("Fast toggle mutated selected effort: %q", selected.Peek())
	}
	if !h.MotionPending() {
		t.Fatalf("expected active animation frame when Fast=true")
	}

	// ReduceMotion suppresses continuous particle animation frames.
	reduceMotion.Set(true)
	h.Frame()
	h.Frame()
	if h.MotionPending() {
		t.Fatalf("expected zero pending animation when ReduceMotion=true")
	}

	// Ultra level with Fast=false and ReduceMotion=false drives gentle drift frames.
	reduceMotion.Set(false)
	fast.Set(false)
	selected.Set("xhigh")
	h.Frame()
	if !h.MotionPending() {
		t.Fatalf("expected active animation frame on Ultra level")
	}
}

func TestReasoningSliderEdgeCasesAndDisabled(t *testing.T) {
	levels := sampleReasoningLevels()
	selected := ui.NewSignal("")
	disabled := ui.NewSignal(false)
	changes := 0

	// Statically empty levels slice renders nothing cleanly and returns zero Element.
	emptySel := ui.NewSignal("low")
	emptyH := testkit.New(t, func() {
		el := modelpicker.ReasoningSlider(emptySel, []modelpicker.Level(nil), modelpicker.ReasoningSliderOptions{Label: prop.Str("Empty")})
		if el.Valid() {
			t.Fatalf("expected zero ui.Element for empty levels")
		}
	}, testkit.WithSize(260, 100), testkit.WithMode(theme.AppearanceLight))
	emptyH.Frame()

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Padding(16)).Children(func() {
			modelpicker.ReasoningSlider(selected, levels, modelpicker.ReasoningSliderOptions{
				Label:    prop.Str("Effort"),
				OnChange: func(string) { changes++ },
			}).Disabled(disabled)
		})
	}, testkit.WithSize(340, 140), testkit.WithMode(theme.AppearanceLight))
	h.Frame()

	// Unknown / empty initial selection remains empty until interaction.
	if selected.Peek() != "" {
		t.Fatalf("expected empty initial selection to stay empty, got %q", selected.Peek())
	}

	// Disabled blocks label clicks and keyboard navigation.
	disabled.Set(true)
	h.Frame()
	highBtn := h.MustAccessByRole(ui.RoleButton, "High")
	h.ClickAt(ui.Point{X: highBtn.Bounds.X + highBtn.Bounds.W/2, Y: highBtn.Bounds.Y + highBtn.Bounds.H/2})
	h.Frame()
	if selected.Peek() != "" || changes != 0 {
		t.Fatalf("disabled slider mutated selection=%q changes=%d", selected.Peek(), changes)
	}

	// Re-enabling allows choosing a stop from unfilled state.
	disabled.Set(false)
	h.Frame()
	highBtn = h.MustAccessByRole(ui.RoleButton, "High")
	h.ClickAt(ui.Point{X: highBtn.Bounds.X + highBtn.Bounds.W/2, Y: highBtn.Bounds.Y + highBtn.Bounds.H/2})
	h.Frame()
	if selected.Peek() != "high" || changes != 1 {
		t.Fatalf("expected high with 1 change, got selection=%q changes=%d", selected.Peek(), changes)
	}
}

func TestReasoningSliderSixStopsLayoutAndUltraOnly(t *testing.T) {
	levels := []modelpicker.Level{
		{ID: "low", Label: "Low", ShortLabel: "low"},
		{ID: "medium", Label: "Medium", ShortLabel: "med"},
		{ID: "high", Label: "High", ShortLabel: "high"},
		{ID: "xhigh", Label: "Extra High", ShortLabel: "xhigh"},
		{ID: "max", Label: "Max", ShortLabel: "max"},
		{ID: "ultra", Label: "Ultra", ShortLabel: "ultra", Ultra: true},
	}
	selected := ui.NewSignal("max")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(288), s.Padding(0)).Children(func() {
			modelpicker.ReasoningSlider(selected, levels, modelpicker.ReasoningSliderOptions{
				Label: prop.Str("Reasoning effort"),
			})
		})
	}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceDark))
	h.Frame()
	h.Frame()

	// "max" is not marked Ultra so it must not run continuous ambient glow frames.
	if h.MotionPending() {
		t.Fatalf("expected zero pending animation on non-Ultra max stop")
	}

	// All 6 stop buttons must lay out in ascending X order without overlap and click cleanly.
	var prevRight float32 = -1
	for _, lvl := range levels {
		btn := h.MustAccessByRole(ui.RoleButton, lvl.Label)
		if btn.Bounds.W <= 0 || btn.Bounds.H <= 0 {
			t.Fatalf("stop %q has degenerate bounds: %+v", lvl.ID, btn.Bounds)
		}
		if prevRight > 0 && btn.Bounds.X < prevRight-0.5 {
			t.Fatalf("stop %q overlaps previous stop: prevRight=%.1f curr=%+v", lvl.ID, prevRight, btn.Bounds)
		}
		prevRight = btn.Bounds.X + btn.Bounds.W
		h.ClickAt(ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2})
		h.Frame()
		if selected.Peek() != lvl.ID {
			t.Fatalf("clicking stop %q selected %q", lvl.ID, selected.Peek())
		}
	}

	// Ending on genuine Ultra stop activates gentle drift frames.
	if !h.MotionPending() {
		t.Fatalf("expected active ambient animation on Ultra stop")
	}
}

func TestReasoningSliderUltrafastSpeedAndReduceMotion(t *testing.T) {
	levels := sampleReasoningLevels()
	selected := ui.NewSignal("high")
	speed := ui.NewSignal(modelpicker.SpeedStandard)
	reduceMotion := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(288), s.Padding(16)).Children(func() {
			theme.WithReducedMotion(reduceMotion, func() {
				modelpicker.ReasoningSlider(selected, levels, modelpicker.ReasoningSliderOptions{
					Label: prop.Str("Effort"),
					Speed: speed.Get,
				})
			})
		})
	}, testkit.WithSize(340, 140), testkit.WithMode(theme.AppearanceDark))

	h.Frame()
	h.Frame()
	if h.MotionPending() {
		t.Fatalf("expected zero idle frames on Standard speed")
	}

	speed.Set(modelpicker.SpeedUltrafast)
	h.Frame()
	if selected.Peek() != "high" {
		t.Fatalf("Ultrafast speed mutated selected stop: %q", selected.Peek())
	}
	if !h.MotionPending() {
		t.Fatalf("expected active warp stream frames on Ultrafast speed")
	}

	reduceMotion.Set(true)
	h.Frame()
	h.Frame()
	if h.MotionPending() {
		t.Fatalf("expected zero pending frames on Ultrafast when ReduceMotion=true")
	}
}

func TestReasoningSliderSiblingKeysIsolated(t *testing.T) {
	levels := sampleReasoningLevels()
	selA := ui.NewSignal("low")
	selB := ui.NewSignal("high")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Gap(12)).Children(func() {
			modelpicker.ReasoningSlider(selA, levels, modelpicker.ReasoningSliderOptions{Label: prop.Str("Slider A")})
			modelpicker.ReasoningSlider(selB, levels, modelpicker.ReasoningSliderOptions{Label: prop.Str("Slider B")})
		})
	}, testkit.WithSize(340, 220), testkit.WithMode(theme.AppearanceDark))
	h.Frame()

	slA := h.MustAccessByRole(ui.RoleSlider, "Slider A")
	h.ClickAt(ui.Point{X: slA.Bounds.X + slA.Bounds.W - 16, Y: slA.Bounds.Y + slA.Bounds.H/2})
	h.Frame()
	if selA.Peek() != "xhigh" {
		t.Fatalf("expected Slider A to select xhigh, got %q", selA.Peek())
	}
	if selB.Peek() != "high" {
		t.Fatalf("Slider A interaction mutated Slider B: %q", selB.Peek())
	}
}

func TestReasoningSliderHitTestMatchesPaintedInsetLTRAndRTL(t *testing.T) {
	levels := []modelpicker.Level{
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
			selected := ui.NewSignal("low")
			h := testkit.New(t, func() {
				ui.Column().Direction(tc.dir).Style(s.Width(288), s.Padding(16)).Children(func() {
					modelpicker.ReasoningSlider(selected, levels, modelpicker.ReasoningSliderOptions{
						Label: prop.Str("Effort"),
					})
				})
			}, testkit.WithSize(340, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.Frame()

			sl := h.MustAccessByRole(ui.RoleSlider, "Effort")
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
					h.ClickAt(ui.Point{X: x, Y: cy})
					h.Frame()
					if selected.Peek() != want.ID {
						t.Fatalf("%s click stop %d (%q) at x=%.1f (dx=%.1f) selected %q (bounds=%+v)", tc.name, i, want.ID, x, dx, selected.Peek(), sl.Bounds)
					}
				}
			}

			// Verify drag near painted boundaries tracks the same inset coordinate range.
			h.PressButton(ui.Point{X: stopX(0), Y: cy}, 0, 1)
			h.Frame()
			dragTarget := stopX(4)
			if tc.dir == ui.RightToLeft {
				dragTarget -= 0.40 * stepW
			} else {
				dragTarget += 0.40 * stepW
			}
			h.MoveTo(ui.Point{X: dragTarget, Y: cy})
			h.Frame()
			if selected.Peek() != "max" {
				t.Fatalf("%s drag near stop 4 boundary got %q, want max", tc.name, selected.Peek())
			}
			h.ReleaseButton(ui.Point{X: stopX(5), Y: cy}, 0)
			h.Frame()
			if selected.Peek() != "ultra" {
				t.Fatalf("%s drag release at stop 5 got %q, want ultra", tc.name, selected.Peek())
			}
		})
	}
}

func TestReasoningSliderStaleAndSingleStopActivation(t *testing.T) {
	levels := sampleReasoningLevels()
	selected := ui.NewSignal("legacy-stale-id")
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(288), s.Padding(16)).Children(func() {
			modelpicker.ReasoningSlider(selected, levels, modelpicker.ReasoningSliderOptions{
				Label: prop.Str("Stale Effort"),
				OnChange: func(string) {
					changes++
				},
			})
		})
	}, testkit.WithSize(340, 140), testkit.WithMode(theme.AppearanceDark))
	h.Frame()

	// Clicking stop 0 on the track must activate levels[0] even when selected is a stale non-empty ID.
	sl := h.MustAccessByRole(ui.RoleSlider, "Stale Effort")
	h.ClickAt(ui.Point{X: sl.Bounds.X + 16, Y: sl.Bounds.Y + sl.Bounds.H/2})
	h.Frame()
	if selected.Peek() != "low" || changes != 1 {
		t.Fatalf("clicking stop 0 with stale selection got selected=%q changes=%d, want low/1", selected.Peek(), changes)
	}

	// Single-stop slider with stale selection should also activate stop 0 on click.
	singleLevels := []modelpicker.Level{{ID: "only", Label: "Only", ShortLabel: "only"}}
	singleSel := ui.NewSignal("unknown")
	singleChanges := 0
	hSingle := testkit.New(t, func() {
		ui.Column().Style(s.Width(240), s.Padding(16)).Children(func() {
			modelpicker.ReasoningSlider(singleSel, singleLevels, modelpicker.ReasoningSliderOptions{
				Label: prop.Str("Single Effort"),
				OnChange: func(string) {
					singleChanges++
				},
			})
		})
	}, testkit.WithSize(280, 140), testkit.WithMode(theme.AppearanceDark))
	hSingle.Frame()

	slSingle := hSingle.MustAccessByRole(ui.RoleSlider, "Single Effort")
	hSingle.ClickAt(ui.Point{X: slSingle.Bounds.X + slSingle.Bounds.W/2, Y: slSingle.Bounds.Y + slSingle.Bounds.H/2})
	hSingle.Frame()
	if singleSel.Peek() != "only" || singleChanges != 1 {
		t.Fatalf("clicking single-stop slider with stale selection got selected=%q changes=%d, want only/1", singleSel.Peek(), singleChanges)
	}
}

func TestReasoningEmptyCatalogDoesNotRekeyNextControl(t *testing.T) {
	selected := ui.NewSignal("low")
	levels := ui.NewSignalFunc(sampleReasoningLevels(), slices.Equal)
	var sibling ui.Element
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			modelpicker.ReasoningSlider(selected, levels, modelpicker.ReasoningSliderOptions{Label: prop.Str("Effort")})
			sibling = ui.Button("Next control")
		})
	}, testkit.WithSize(340, 140))
	h.MustClick("Next control")
	initialValid := sibling.Valid()
	levels.Set(nil)
	h.Frame()
	if !initialValid || !sibling.Valid() || !h.Focused("Next control") {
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
			tok := theme.NewAppearance(o).Tokens()
			selected := ui.NewSignal("")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
					modelpicker.ReasoningSlider(selected, sampleReasoningLevels(), modelpicker.ReasoningSliderOptions{
						Label: prop.Str("Reasoning effort"),
						Speed: func() modelpicker.Speed { return modelpicker.SpeedUltrafast },
					})
				})
			}, testkit.WithSize(440, 120), testkit.WithAppearanceOptions(o), testkit.WithReduceMotion(true))
			r := h.MustAccessByRole(ui.RoleSlider, "Reasoning effort").Bounds
			pixel := func(x, y float32) color.RGBA { return h.Image().RGBAAt(int(x), int(y)) }
			y := r.Y + r.H/2 - 6
			if got := pixel(r.X+r.W/2, y); got != testkit.ColorFromStyle(tok.Surface.Inset) {
				t.Errorf("empty track = %v, want %v", got, testkit.ColorFromStyle(tok.Surface.Inset))
			}
			rim := tok.Border.Subtle
			if o.Mode == theme.AppearanceBlack || o.HighContrast {
				rim = tok.Border.Control
			}
			if got := pixel(r.X+r.W/2, r.Y+6); got != testkit.ColorFromStyle(theme.Composite(rim, tok.Surface.Inset)) {
				t.Errorf("empty rim = %v, want %v", got, testkit.ColorFromStyle(theme.Composite(rim, tok.Surface.Inset)))
			}
			maxStop := h.MustAccessByRole(ui.RoleButton, "Extra High").Bounds
			h.ClickAt(ui.Point{X: maxStop.X + maxStop.W/2, Y: maxStop.Y + maxStop.H/2})
			if selected.Peek() != "xhigh" {
				t.Fatal("clicking the end stop did not adopt it")
			}
			const sampleInset = 48
			left, right := r.X+sampleInset, r.X+r.W-sampleInset
			checkGradient := func(start, end float32) {
				t.Helper()
				teal, purple := pixel(start, y), pixel(end, y)
				greenBias := func(c color.RGBA) int { return int(c.G) - int(c.R) }
				blueBias := func(c color.RGBA) int { return int(c.B) - int(c.G) }
				if greenBias(teal) < greenBias(purple)+25 || blueBias(purple) < blueBias(teal)+20 {
					t.Errorf("gradient lacks distinct teal and purple ends: %v to %v", teal, purple)
				}
			}
			checkGradient(left, right)
			h.SetDirection(ui.RightToLeft)
			checkGradient(right, left)
		})
	}
}

func TestReasoningSliderAmbientGlowsMirrorInRTL(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, speed := range []modelpicker.Speed{modelpicker.SpeedStandard, modelpicker.SpeedUltrafast} {
			t.Run(fmt.Sprintf("%s/speed=%v", mode, speed), func(t *testing.T) {
				selected := ui.NewSignal("xhigh")
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
						modelpicker.ReasoningSlider(selected, sampleReasoningLevels(), modelpicker.ReasoningSliderOptions{
							Label: prop.Str("Reasoning effort"),
							Speed: func() modelpicker.Speed { return speed },
						})
					})
				}, testkit.WithSize(440, 120), testkit.WithMode(mode), testkit.WithReduceMotion(true))
				r := h.MustAccessByRole(ui.RoleSlider, "Reasoning effort").Bounds
				ltr := h.Image()
				h.SetDirection(ui.RightToLeft)
				rtl := h.Image()
				left, right := int(r.X), int(r.X+r.W)-1
				middle := int(r.Y + r.H/2)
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
	levels := ui.NewSignalFunc(sampleReasoningLevels(), slices.Equal)
	selected := ui.NewSignal("low")
	var changes []string
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(288), s.Padding(16)).Children(func() {
			modelpicker.ReasoningSlider(selected, levels, modelpicker.ReasoningSliderOptions{
				Label: prop.Str("Reasoning effort"),
				OnChange: func(id string) {
					changes = append(changes, id)
				},
			})
		})
	}, testkit.WithSize(340, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()

	track := h.MustAccessByRole(ui.RoleSlider, "Reasoning effort")
	r := track.Bounds
	midY := r.Y + r.H/2
	rightX := r.X + r.W - 16

	// Start dragging at the right end.
	h.PressButton(ui.Point{X: rightX, Y: midY}, 0, 1)
	h.Frame()
	if selected.Peek() != "xhigh" {
		t.Fatalf("press right end: got %q want xhigh", selected.Peek())
	}

	// Updating only labels keeps active capture alive.
	levels.Set([]modelpicker.Level{
		{ID: "low", Label: "Low Renamed", ShortLabel: "lo"},
		{ID: "medium", Label: "Medium Renamed", ShortLabel: "md"},
		{ID: "high", Label: "High Renamed", ShortLabel: "hi"},
		{ID: "xhigh", Label: "Extra High Renamed", ShortLabel: "xh", Ultra: true},
	})
	h.Frame()
	h.MoveTo(ui.Point{X: r.X + 16, Y: midY})
	h.Frame()
	if selected.Peek() != "low" {
		t.Fatalf("label-only update should preserve active drag capture: got %q want low", selected.Peek())
	}
	h.MoveTo(ui.Point{X: rightX, Y: midY})
	h.Frame()

	// Swapping the ordered stop IDs must retire the old capture so residual
	// pointer moves and release cannot overwrite the replacement set.
	changes = nil
	levels.Set([]modelpicker.Level{
		{ID: "fast", Label: "Fast"},
		{ID: "balanced", Label: "Balanced"},
		{ID: "deep", Label: "Deep"},
	})
	selected.Set("fast")
	h.Frame()
	h.MoveTo(ui.Point{X: rightX - 2, Y: midY})
	h.Frame()
	h.ReleaseButton(ui.Point{X: rightX - 2, Y: midY}, 0)
	h.Frame()
	if selected.Peek() != "fast" || len(changes) != 0 {
		t.Fatalf("stale drag capture mutated swapped levels: selected=%q changes=%v", selected.Peek(), changes)
	}

	// Fresh click on the replacement set still adopts normally.
	h.ClickAt(ui.Point{X: rightX, Y: midY})
	h.Frame()
	if selected.Peek() != "deep" || !slices.Equal(changes, []string{"deep"}) {
		t.Fatalf("fresh click after level swap failed: selected=%q changes=%v", selected.Peek(), changes)
	}
}

func TestReasoningSliderLevelIDBoundariesDuringDrag(t *testing.T) {
	for _, kind := range []string{"basic", "capsule"} {
		t.Run(kind, func(t *testing.T) {
			levels := ui.NewSignalFunc([]modelpicker.Level{{ID: "a", Label: "One"}, {ID: "b\x00c", Label: "Two"}}, slices.Equal)
			selected := ui.NewSignal("a")
			var changes []string
			onChange := func(id string) {
				changes = append(changes, id)
				if id == "b\x00c" {
					// Replace the catalog during the old control's callback.
					levels.Set([]modelpicker.Level{{ID: "a\x00b", Label: "One"}, {ID: "c", Label: "Two"}})
					selected.Set("a\x00b")
				}
			}
			h := testkit.New(t, func() {
				renderTestReasoningSlider(kind, selected, levels, nil, onChange)
			}, testkit.WithSize(320, 140), testkit.WithReduceMotion(true))
			h.Frame()
			r := h.MustAccessByRole(ui.RoleSlider, "Effort").Bounds
			x, y := r.X+r.W-16, r.Y+r.H/2
			h.PressButton(ui.Point{X: x, Y: y}, 0, 1)
			h.Frame()
			h.MoveTo(ui.Point{X: x - 1, Y: y})
			h.Frame()
			h.ReleaseButton(ui.Point{X: x - 1, Y: y}, 0)
			h.Frame()
			if selected.Peek() != "a\x00b" || !slices.Equal(changes, []string{"b\x00c"}) {
				t.Fatalf("old drag reached replacement: selected=%q, changes=%q", selected.Peek(), changes)
			}
			h.ClickAt(ui.Point{X: x, Y: y})
			if selected.Peek() != "c" || !slices.Equal(changes, []string{"b\x00c", "c"}) {
				t.Fatalf("new click: selected=%q, changes=%q", selected.Peek(), changes)
			}
		})
	}
}

func TestReasoningSliderNarrowAndLongLabelsCompactFallbackLTRAndRTL(t *testing.T) {
	sixStops := []modelpicker.Level{
		{ID: "low", Label: "Low", ShortLabel: "low"},
		{ID: "medium", Label: "Medium", ShortLabel: "med"},
		{ID: "high", Label: "High", ShortLabel: "high"},
		{ID: "xhigh", Label: "Extra High", ShortLabel: "xhigh"},
		{ID: "max", Label: "Max", ShortLabel: "max"},
		{ID: "ultra", Label: "Ultra", ShortLabel: "ultra", Ultra: true},
	}
	longStops := []modelpicker.Level{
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
				selected := ui.NewSignal("high")
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(width), s.Padding(0)).Children(func() {
						modelpicker.ReasoningSlider(selected, sixStops, modelpicker.ReasoningSliderOptions{
							Label: prop.Str("Reasoning effort"),
						})
					})
				}, testkit.WithSize(width+40, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
				if rtl {
					h.SetDirection(ui.RightToLeft)
				}
				h.Frame()

				if _, ok := h.AccessByRole(ui.RoleButton, "High"); ok {
					t.Fatalf("%s width=%.0f: expected overlapping 6-stop buttons to collapse to compact readout", dirName, width)
				}
				if !h.HasText("High") || !h.HasText("3 / 6") {
					t.Fatalf("%s width=%.0f: expected compact active readout High + 3 / 6, texts=%q", dirName, width, h.Texts())
				}
				track := h.MustAccessByRole(ui.RoleSlider, "Reasoning effort")
				h.ClickAt(ui.Point{X: track.Bounds.X + track.Bounds.W/2, Y: track.Bounds.Y + track.Bounds.H/2})
				h.Key(0, ui.KeyEnd)
				if selected.Peek() != "ultra" || !h.HasText("Ultra") || !h.HasText("6 / 6") {
					t.Fatalf("%s width=%.0f: End key in compact mode gave selected=%q texts=%q", dirName, width, selected.Peek(), h.Texts())
				}
			})
		}

		t.Run(dirName+"/long-labels-w220", func(t *testing.T) {
			selected := ui.NewSignal("extended")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(220), s.Padding(8)).Children(func() {
					modelpicker.ReasoningSlider(selected, longStops, modelpicker.ReasoningSliderOptions{
						Label: prop.Str("Reasoning effort"),
					})
				})
			}, testkit.WithSize(260, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			if rtl {
				h.SetDirection(ui.RightToLeft)
			}
			h.Frame()

			if _, ok := h.AccessByRole(ui.RoleButton, "Deep Thinking"); ok {
				t.Fatalf("%s: expected crowded long stop labels to collapse into compact readout", dirName)
			}
			if !h.HasText("Extended Reasoning") || !h.HasText("4 / 5") {
				t.Fatalf("%s: expected compact readout Extended Reasoning + 4 / 5, texts=%q", dirName, h.Texts())
			}
		})

		t.Run(dirName+"/wide-six-stops-disjoint", func(t *testing.T) {
			selected := ui.NewSignal("medium")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(320), s.Padding(0)).Children(func() {
					modelpicker.ReasoningSlider(selected, sixStops, modelpicker.ReasoningSliderOptions{
						Label: prop.Str("Reasoning effort"),
					})
				})
			}, testkit.WithSize(360, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			if rtl {
				h.SetDirection(ui.RightToLeft)
			}
			h.Frame()

			var boxes []ui.Rect
			for _, lvl := range sixStops {
				btn := h.MustAccessByRole(ui.RoleButton, lvl.Label)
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
