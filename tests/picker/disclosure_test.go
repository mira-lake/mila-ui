package picker_test

import (
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var pickerPaintBudget = testkit.Budget{
	Made: testkit.Zero, Measured: testkit.Zero, Arranged: testkit.Zero, Shaped: testkit.Zero, Restyled: testkit.Zero,
}

func pickerIdle(t *testing.T, h *testkit.Harness) {
	t.Helper()
	if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("animating=%t requested=%t timers=%d", h.Animating(), h.FrameRequested(), h.Timers())
	}
}

func pickerPatch(h *testkit.Harness, center ui.Point, radius int) []color.RGBA {
	img := h.Image()
	var pixels []color.RGBA
	for y := -radius; y < radius; y++ {
		for x := -radius; x < radius; x++ {
			pixels = append(pixels, img.RGBAAt(int(center.X)+x, int(center.Y)+y))
		}
	}
	return pixels
}

// The chevron's long axis turns with the icon. Its signed angle modulo
// half a turn distinguishes a slight overshoot from stopping short.
func disclosureTilt(pixels []color.RGBA) float64 {
	side := int(math.Sqrt(float64(len(pixels))))
	var xx, yy, xy float64
	for i, p := range pixels {
		weight := math.Abs(float64(p.R) - float64(pixels[0].R))
		x := float64(i%side) + 0.5 - float64(side)/2
		y := float64(i/side) + 0.5 - float64(side)/2
		xx += weight * x * x
		yy += weight * y * y
		xy += weight * x * y
	}
	return math.Atan2(2*xy, xx-yy) * 90 / math.Pi
}

// Compare the central ink on the two sides of the button midline.
func chevronPointsDown(pixels []color.RGBA) bool {
	side := int(math.Sqrt(float64(len(pixels))))
	var moment float64
	for i, p := range pixels {
		if x := i % side; x == side/2-1 || x == side/2 {
			moment += (float64(i/side) + 0.5 - float64(side)/2) * math.Abs(float64(p.R)-float64(pixels[0].R))
		}
	}
	return moment > 0
}

func TestDisclosureTurnsOnlyTheChevron(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"single", theme.AppearanceLight},
		{"multiple", theme.AppearanceBlack},
		{"popup", theme.AppearanceDark},
		{"tree", theme.AppearanceLight},
	} {
		t.Run(tc.name, func(t *testing.T) {
			role := ui.RolePopUpButton
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
					o := picker.SelectOptions{Label: "Choice", Clearable: true}
					switch tc.name {
					case "single":
						picker.Select(ui.NewSignal("a"), pickerChoices(), o)
					case "multiple":
						role = ui.RoleComboBox
						picker.MultiSelect(ui.NewSignalFunc([]string{"a"}, slices.Equal), pickerChoices(), picker.MultiSelectOptions{SelectOptions: o})
					case "popup":
						o.PopupSearch, o.Query, o.Variant = true, ui.NewSignal(""), picker.SelectMinimal
						picker.Select(ui.NewSignal("a"), pickerChoices(), o)
					case "tree":
						picker.TreeSelect(ui.NewSignal("last"), nil, treeChoices(), picker.TreeSelectOptions{Label: "Choice", Clearable: true})
					}
				})
			}, testkit.WithMode(tc.mode), testkit.WithSize(300, 320))
			h.SetLocale("en")
			if tc.name == "tree" {
				h.SetDirection(ui.RightToLeft)
			}
			h.Frame()
			btn := h.MustAccessByRole(ui.RoleButton, "Toggle options").Bounds
			icon := func() []color.RGBA { return pickerPatch(h, btn.Center(), 6) }
			clearCenter := h.MustAccessByRole(ui.RoleButton, "Clear selection").Bounds.Center()
			h.MoveTo(h.MustAccessByRole(role, "Choice").Bounds.Center())
			down := icon()
			pickerClickRole(t, h.Tester, role, "Choice")
			if !h.MustAccessByRole(role, "Choice").Expanded || !h.Animating() {
				t.Fatal("popup did not open immediately with a moving disclosure")
			}
			h.Frame()
			clearPixels := pickerPatch(h, clearCenter, 6)
			mid := icon()
			h.AssertBudget("turn", pickerPaintBudget, func() { h.SettleFrames(6) })
			peak := disclosureTilt(icon())
			elapsed := 128*time.Millisecond + h.SettleMotion(112*time.Millisecond)
			up := icon()
			t.Logf("mid %.2f°, overshoot %.2f°, final tilt %.2f°, settled in %v", disclosureTilt(mid), peak, disclosureTilt(up), elapsed)
			if math.Abs(disclosureTilt(mid)) < 25 || peak < 1 || peak > 9 || math.Abs(disclosureTilt(up)) > 1.5 || elapsed < 140*time.Millisecond || !chevronPointsDown(down) || chevronPointsDown(up) {
				t.Fatal("missing intermediate turn, light overshoot or up endpoint")
			}
			if h.MustAccessByRole(ui.RoleButton, "Toggle options").Bounds != btn || !slices.Equal(clearPixels, pickerPatch(h, clearCenter, 6)) {
				t.Fatal("disclosure moved the button or changed the clear icon")
			}
			h.Key(0, ui.KeyEscape)
			if h.MustAccessByRole(role, "Choice").Expanded || !h.Animating() {
				t.Fatal("Escape did not dismiss immediately and start the return turn")
			}
			h.SettleMotion(224 * time.Millisecond)
			if !slices.Equal(icon(), down) {
				t.Fatal("disclosure did not return to the original closed glyph")
			}
		})
	}
}

func TestDisclosureReversesInPlaceAndStops(t *testing.T) {
	for _, stop := range []string{"settle", "reduce", "disable", "inactive", "hide", "offscreen", "unmount"} {
		t.Run(stop, func(t *testing.T) {
			reduced, disabled, show := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true)
			shift := ui.NewSignal(float32(0))
			h := testkit.New(t, func() {
				ui.Show(show, func() {
					picker.Select(ui.NewSignal(""), pickerChoices(), picker.SelectOptions{Label: "Choice", ReduceMotionFunc: reduced.Get}).Disabled(disabled).Style(s.Dynamic(func() s.Attr { return s.X(shift.Get()) }))
				})
			}, testkit.WithSize(280, 320))
			h.SetLocale("en")
			h.Frame()
			center := h.MustAccessByRole(ui.RoleButton, "Toggle options").Bounds.Center()
			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
			h.Frame()
			before := disclosureTilt(pickerPatch(h, center, 6))
			h.Key(0, ui.KeyEscape)
			after := disclosureTilt(pickerPatch(h, center, 6))
			if math.Abs(before) < 30 || math.Abs(after) < 30 || !h.Animating() {
				t.Fatalf("turn jumped on reversal: %.1f -> %.1f", before, after)
			}
			switch stop {
			case "settle":
				h.SettleMotion(240 * time.Millisecond)
			case "reduce":
				reduced.Set(true)
			case "disable":
				disabled.Set(true)
			case "inactive":
				h.SetWindowActive(false)
			case "hide":
				h.SetWindowHidden(true)
			case "offscreen":
				shift.Set(320)
			case "unmount":
				show.Set(false)
			}
			h.SettleFrames(2)
			pickerIdle(t, h)
		})
	}
}

func TestDisclosurePointerOwnershipAndSystemReduction(t *testing.T) {
	value := ui.NewSignal("a")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(15), s.Width(260), s.Pose(s.Transform{X: 18, Y: 4, Scale: 1.1})).Children(func() {
			picker.Select(value, pickerChoices(), picker.SelectOptions{Label: "Choice", Clearable: true})
		})
	}, testkit.WithSize(320, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	clear := h.MustAccessByRole(ui.RoleButton, "Clear selection").Bounds.Center()
	toggle := h.MustAccessByRole(ui.RoleButton, "Toggle options").Bounds.Center()
	for _, button := range []int{1, 2} {
		h.PressButton(clear, 0, 1)
		h.PressButton(toggle, button, 1)
		h.ReleaseButton(toggle, 0)
		h.ReleaseButton(toggle, button)
		if value.Peek() != "a" || h.MustAccessByRole(ui.RolePopUpButton, "Choice").Expanded {
			t.Fatalf("button %d stole the primary action", button)
		}
	}
	h.ClickAt(toggle)
	if !h.MustAccessByRole(ui.RolePopUpButton, "Choice").Expanded || h.Animating() || chevronPointsDown(pickerPatch(h, toggle, 6)) {
		t.Fatal("reduced disclosure did not open and turn immediately")
	}
	h.Key(0, ui.KeyEscape)
	if h.Animating() || !chevronPointsDown(pickerPatch(h, toggle, 6)) {
		t.Fatal("reduced disclosure did not return immediately")
	}
	h.ClickAt(clear)
	if value.Peek() != "" {
		t.Fatal("transformed clear hit target was lost")
	}
}

func TestDisclosureQueryReplacementDoesNotReplay(t *testing.T) {
	owner := ui.NewSignal(ui.NewSignal(""))
	h := testkit.New(t, func() {
		picker.Select(ui.NewSignal("a"), pickerChoices(), picker.SelectOptions{Label: "City", QueryFunc: owner.Get})
	}, testkit.WithSize(320, 280))
	h.SetLocale("en")
	h.Frame()
	toggle := h.MustAccessByRole(ui.RoleButton, "Toggle options").Bounds.Center()
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "City")
	if !h.Animating() {
		t.Fatal("disclosure did not start")
	}
	owner.Set(ui.NewSignal(""))
	h.Frame()
	if h.Animating() || h.MustAccessByRole(ui.RoleComboBox, "City").Expanded || !chevronPointsDown(pickerPatch(h, toggle, 6)) {
		t.Fatal("old query left an open or moving disclosure")
	}
}
