package checkbox_test

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func checkboxAccess(t *testing.T, h *testkit.Harness, name string) ui.AccessInfo {
	t.Helper()
	return h.MustAccessByRole(ui.RoleCheckBox, name)
}

func checkboxClick(t *testing.T, h *testkit.Harness, name string) {
	t.Helper()
	a := checkboxAccess(t, h, name)
	h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + min(float32(16), a.Bounds.H/2)})
}

func TestCheckboxNativeInputDescriptionAndDisabled(t *testing.T) {
	checked := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	description := ui.NewSignal("A meaningful explanation")
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			checkbox.Checkbox(checked, checkbox.Options{
				Label:       prop.Str("Notifications"),
				Description: description.Get,
				Invalid:     prop.True,
			}).Disabled(disabled).OnChange(func() { changes++ })
			ui.Button("Next")
		})
	}, testkit.WithSize(320, 300), testkit.WithMode(theme.AppearanceDark))

	a := checkboxAccess(t, h, "Notifications")
	if a.Checked || a.Mixed || !a.Invalid || a.Description != "A meaningful explanation" {
		t.Fatalf("initial=%+v", a)
	}
	// Click the label end, outside the square mark.
	h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W - 8, Y: a.Bounds.Y + 16})
	if !checked.Peek() || changes != 1 {
		t.Fatalf("label click checked=%v changes=%d", checked.Peek(), changes)
	}
	h.Key(0, ui.KeySpace)
	if checked.Peek() || changes != 2 {
		t.Fatalf("space checked=%v changes=%d", checked.Peek(), changes)
	}
	pt := ui.Point{X: a.Bounds.X + 16, Y: a.Bounds.Y + 16}
	h.Press(pt, 0)
	disabled.Set(true)
	description.Set("")
	h.Release(pt)
	h.Frame()
	a = checkboxAccess(t, h, "Notifications")
	if !a.Disabled || a.Description != "" {
		t.Fatalf("disabled/description=%+v", a)
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Next") {
		t.Fatal("disabled checkbox kept Tab focus")
	}
	checkboxClick(t, h, "Notifications")
	if checked.Peek() || changes != 2 {
		t.Fatal("disabled changed value or notified")
	}
}

func TestCheckboxAncestorDisableBetweenPressAndReleaseBlocksEdit(t *testing.T) {
	checked := ui.NewSignal(false)
	parentDisabled := ui.NewSignal(false)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Disabled(parentDisabled.Get).Style(s.Width(300), s.Padding(16)).Children(func() {
			checkbox.Checkbox(checked, checkbox.Options{Label: prop.Str("Accept")}).OnChange(func() { changes++ })
		})
	}, testkit.WithSize(320, 120))

	a := checkboxAccess(t, h, "Accept")
	pt := ui.Point{X: a.Bounds.X + 16, Y: a.Bounds.Y + 16}
	h.Press(pt, 0)
	parentDisabled.Set(true)
	h.Release(pt)
	h.Frame()
	if checked.Peek() || changes != 0 {
		t.Fatalf("ancestor disable during press mutated checkbox: checked=%v changes=%d", checked.Peek(), changes)
	}
}

func TestCheckboxMixedAndIconSemantics(t *testing.T) {
	state := ui.NewSignal(ui.CheckMixed)
	on := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			checkbox.TriState(state, checkbox.Options{Label: prop.Str("All")}).Disabled(disabled)
			checkbox.IconCheckbox(on, checkbox.IconCheckboxOptions{
				Label:       prop.Str("Favorite"),
				Icon:        icons.Heart,
				CheckedIcon: icons.HeartFilled,
			}).Disabled(disabled)
		})
	}, testkit.WithSize(300, 180))

	mixed := checkboxAccess(t, h, "All")
	pt := ui.Point{X: mixed.Bounds.X + 16, Y: mixed.Bounds.Y + 16}
	h.Press(pt, 0)
	disabled.Set(true)
	h.Release(pt)
	h.Frame()
	if state.Peek() != ui.CheckMixed || !checkboxAccess(t, h, "All").Mixed {
		t.Fatal("an unavailable mixed checkbox changed state")
	}
	disabled.Set(false)
	h.Frame()
	checkboxClick(t, h, "All")
	if state.Peek() != ui.CheckOn {
		t.Fatal("mixed did not select")
	}
	h.Key(0, ui.KeySpace)
	if state.Peek() != ui.CheckOff {
		t.Fatal("checked did not clear")
	}
	a := checkboxAccess(t, h, "Favorite")
	before := bytes.Clone(h.Image().Pix)
	checkboxClick(t, h, "Favorite")
	h.Advance(time.Second)
	b := checkboxAccess(t, h, "Favorite")
	if !on.Peek() || !b.Checked || a.Bounds != b.Bounds || a.Bounds.W != 36 || bytes.Equal(before, h.Image().Pix) {
		t.Fatalf("icon geometry/semantics %+v -> %+v", a, b)
	}
	h.Key(0, ui.KeySpace)
	if on.Peek() {
		t.Fatal("icon is not keyboard toggleable")
	}
	pt = ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2}
	h.Press(pt, 0)
	disabled.Set(true)
	h.Release(pt)
	h.Frame()
	if on.Peek() || checkboxAccess(t, h, "Favorite").Checked {
		t.Fatal("disabling a pressed icon checkbox changed its value")
	}
}

func TestIconCheckboxTooltipDoesNotRepeatAccessibleName(t *testing.T) {
	const label = "Favorite"
	checked := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			checkbox.IconCheckbox(checked, checkbox.IconCheckboxOptions{Label: prop.Str(label)})
		})
	}, testkit.WithSize(200, 120))

	a := checkboxAccess(t, h, label)
	if a.Description != "" {
		t.Errorf("description = %q, want empty because the tooltip repeats the name", a.Description)
	}
	tooltipVisible := func() bool {
		_, present := h.AccessByRole(ui.RoleTooltip, label)
		return present
	}
	h.MoveTo(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	h.Advance(time.Second)
	if !tooltipVisible() {
		t.Fatal("hover did not show the tooltip")
	}
	h.MoveTo(ui.Point{X: 180, Y: 100})
	h.Frame()
	h.Key(0, ui.KeyTab)
	if !checkboxAccess(t, h, label).Focused || !tooltipVisible() {
		t.Fatal("keyboard focus did not show the tooltip")
	}
	h.Key(0, ui.KeyEscape)
	if tooltipVisible() || checked.Peek() {
		t.Fatal("Escape did not dismiss the tooltip without toggling")
	}
}

func TestCheckboxStateColorsUseOpaqueFill(t *testing.T) {
	accent := s.RGBA(10, 20, 30, .25)
	for _, tc := range []struct {
		name                 string
		color, fill, markInk s.Color
	}{
		{"custom", s.RGBA(235, 225, 215, .125), s.RGB(235, 225, 215), s.RGB(0, 0, 0)},
		{"accent fallback", s.Color{}, s.RGB(10, 20, 30), s.RGB(255, 255, 255)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := ui.NewSignal(ui.CheckMixed)
			palette := theme.Resolve(theme.AppearanceLight, false).Native
			customNative := *palette
			customNative.Accent = accent
			h := testkit.New(t, func() {
				ui.Current().SetTheme(&customNative)
				checkbox.TriState(state, checkbox.Options{Label: prop.Str("Select all"), Color: func() s.Color { return tc.color }, HideLabel: true})
			}, testkit.WithSize(100, 100), testkit.WithoutTheme())
			a := checkboxAccess(t, h, "Select all")
			for _, wantState := range []ui.CheckState{ui.CheckMixed, ui.CheckOn} {
				if state.Peek() != wantState {
					t.Fatalf("state = %v, want %v", state.Peek(), wantState)
				}
				pixel := h.Image().RGBAAt(int(a.Bounds.X+9), int(a.Bounds.Y+13))
				if pixel.R != tc.fill.R || pixel.G != tc.fill.G || pixel.B != tc.fill.B {
					t.Errorf("state %v mark fill pixel = %v, want %v", state.Peek(), pixel, tc.fill)
				}
				// The thin mixed-state stroke can straddle two pixel rows.
				center := ui.Rect{X: a.Bounds.X + 10, Y: a.Bounds.Y + 11, W: 9, H: 7}
				if !h.AreaHasColor(center, tc.markInk, 32) {
					t.Errorf("state %v missing contrasting mark ink %v", state.Peek(), tc.markInk)
				}
				checkboxClick(t, h, "Select all")
				h.Advance(time.Second)
			}
		})
	}
}

func TestCheckboxMarkAndFocusAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/highContrast=%t", mode, highContrast), func(t *testing.T) {
				checked := ui.NewSignal(false)
				invalid := ui.NewSignal(false)
				disabled := ui.NewSignal(false)
				h := testkit.New(t, func() {
					tokens := theme.TokensOf()
					ui.Column().Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
						s.Padding(20),
						s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
					).Children(func() {
						checkbox.Checkbox(checked, checkbox.Options{
							Label:     prop.Str("Select"),
							HideLabel: true,
							Invalid:   invalid.Get,
						}).Disabled(disabled)
					})
				}, testkit.WithSize(100, 100), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast}))

				tok := h.Tokens().Peek()
				r := checkboxAccess(t, h, "Select").Bounds
				hasColor := func(x, y int, want s.Color) bool {
					p := h.Image().RGBAAt(int(r.X)+x, int(r.Y)+y)
					return p.R == want.R && p.G == want.G && p.B == want.B && p.A == want.A
				}
				if !hasColor(14, 9, tok.Border.Control) || !hasColor(9, 13, tok.Surface.Inset) {
					t.Fatal("unchecked mark did not use the control border and inset surface")
				}
				h.Key(0, ui.KeyTab)
				if !h.Focused("Select") || !hasColor(14, -3, tok.Focus.Ring) || !hasColor(14, 9, tok.Border.Control) {
					t.Fatal("native focus did not leave the unchecked mark boundary intact")
				}
				h.Key(0, ui.KeySpace)
				h.Advance(time.Second)
				wantChecked := tok.Action.Primary
				if mode == theme.AppearanceBlack {
					wantChecked = tok.Text.Primary
				}
				if !checked.Peek() || !hasColor(9, 13, wantChecked) {
					t.Fatal("native activation did not paint the checked fill")
				}
				invalid.Set(true)
				h.Frame()
				if !hasColor(14, -3, tok.Focus.InvalidRing) || !hasColor(14, 9, tok.Status.Danger.Mark) {
					t.Fatal("invalid state did not paint independent focus and boundary colors")
				}
				disabled.Set(true)
				h.SettleFrames(2)
				if !hasColor(9, 13, tok.Disabled.Surface) || !checkboxAccess(t, h, "Select").Disabled {
					t.Fatal("disabled checked mark did not use the disabled surface")
				}
			})
		}
	}
}

func TestCheckboxStateAdoptsValueAfterInterruptedPress(t *testing.T) {
	for _, interruption := range []string{"disabled", "unmounted"} {
		t.Run(interruption, func(t *testing.T) {
			const label = "Select all"
			adopted := ui.NewSignal(ui.CheckMixed)
			changes := 0
			mounted := ui.NewSignal(true)
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.Show(mounted, func() {
						checkbox.TriState(adopted, checkbox.Options{
							Label:     prop.Str(label),
							HideLabel: true,
						}).Disabled(disabled).OnChange(func() {
							changes++
						})
					})
					ui.Button("Next")
				})
			}, testkit.WithSize(150, 100))

			a := checkboxAccess(t, h, label)
			pt := ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2}
			h.Press(pt, 0)
			if interruption == "disabled" {
				disabled.Set(true)
				h.Frame()
				a := checkboxAccess(t, h, label)
				if !a.Disabled || !a.Mixed || a.Focusable {
					t.Fatalf("disabled accessibility state = %+v", a)
				}
				h.Key(0, ui.KeySpace)
				h.Key(0, ui.KeyTab)
				if !h.Focused("Next") {
					t.Fatal("Tab did not leave the disabled checkbox")
				}
			} else {
				mounted.Set(false)
				h.Frame()
				h.Frame()
				if _, present := h.AccessByRole(ui.RoleCheckBox, label); present {
					t.Fatal("unmounted checkbox remains in the accessibility tree")
				}
				mounted.Set(true)
				h.Frame()
			}
			h.Release(pt)
			if adopted.Peek() != ui.CheckMixed || changes != 0 {
				t.Fatalf("interrupted press adopted %v with %d callbacks", adopted.Peek(), changes)
			}
			disabled.Set(false)
			h.Frame()
			checkboxClick(t, h, label)
			if a := checkboxAccess(t, h, label); adopted.Peek() != ui.CheckOn || changes != 1 || !a.Checked || !a.Focused {
				t.Fatalf("fresh click adopted %v with %d callbacks, accessibility = %+v", adopted.Peek(), changes, a)
			}
			h.Key(0, ui.KeySpace)
			if adopted.Peek() != ui.CheckOff || changes != 2 {
				t.Fatalf("Space adopted %v with %d callbacks", adopted.Peek(), changes)
			}
		})
	}
}

func TestCheckboxGroupDerivesMixedSkipsDisabledAndNotifiesOnce(t *testing.T) {
	first := ui.NewSignal(true)
	second := ui.NewSignal(false)
	locked := ui.NewSignal(true)
	changes := 0
	disabled := ui.NewSignal(false)
	items := ui.NewSignalFunc([]checkbox.Item{
		{ID: "a", Label: prop.Str("First"), Checked: first},
		{ID: "b", Label: prop.Str("Second"), Checked: second},
		{ID: "locked", Label: prop.Str("Locked"), Checked: locked, Disabled: prop.True},
	}, func(_, _ []checkbox.Item) bool { return false })
	h := testkit.New(t, func() {
		checkbox.Group(items, checkbox.CheckboxGroupOptions{
			Label:    prop.Str("All"),
			OnChange: func() { changes++ },
		}).Disabled(disabled)
	}, testkit.WithSize(400, 400))

	if !checkboxAccess(t, h, "All").Mixed {
		t.Fatal("initial parent not mixed")
	}
	checkboxClick(t, h, "All")
	if !first.Peek() || !second.Peek() || !locked.Peek() || changes != 1 || !checkboxAccess(t, h, "All").Checked {
		t.Fatalf("all select %v %v %v changes=%d", first.Peek(), second.Peek(), locked.Peek(), changes)
	}
	h.Key(0, ui.KeySpace)
	if first.Peek() || second.Peek() || !locked.Peek() || changes != 2 || checkboxAccess(t, h, "All").Mixed {
		t.Fatal("batch changed disabled value or counted it")
	}
	checkboxClick(t, h, "First")
	if !first.Peek() || changes != 3 || !checkboxAccess(t, h, "All").Mixed {
		t.Fatal("leaf not propagated once")
	}
	reversed := slices.Clone(items.Peek())
	slices.Reverse(reversed)
	items.Set(reversed)
	h.Frame()
	if !h.Focused("First") {
		t.Fatal("reorder lost original focus")
	}
	h.Key(0, ui.KeySpace)
	if first.Peek() || changes != 4 {
		t.Fatal("reorder targeted wrong value")
	}
	first.Set(true)
	h.Frame()
	disabled.Set(true)
	h.Frame()
	if !checkboxAccess(t, h, "All").Mixed {
		t.Fatal("disabling the group changed its aggregate display")
	}
	checkboxClick(t, h, "All")
	if !first.Peek() || second.Peek() || !locked.Peek() || changes != 4 {
		t.Fatal("disabled group changed values")
	}
}

func TestCheckboxNestedSelectionAndEmptyAvailability(t *testing.T) {
	a := ui.NewSignal(true)
	b := ui.NewSignal(false)
	locked := ui.NewSignal(true)
	items := ui.NewSignalFunc([]checkbox.Item{
		{ID: "branch", Label: prop.Str("Branch"), Children: []checkbox.Item{
			{ID: "a", Label: prop.Str("A"), Checked: a},
			{ID: "b", Label: prop.Str("B"), Checked: b},
		}},
		{ID: "frozen", Label: prop.Str("Frozen branch"), Disabled: prop.True, Children: []checkbox.Item{
			{ID: "lock", Label: prop.Str("Frozen value"), Checked: locked},
		}},
		{ID: "nil", Label: prop.Str("Unavailable")},
	}, func(_, _ []checkbox.Item) bool { return false })
	h := testkit.New(t, func() {
		checkbox.Group(items, checkbox.CheckboxGroupOptions{Label: prop.Str("Root")})
	}, testkit.WithSize(300, 500))

	if !checkboxAccess(t, h, "Root").Mixed || !checkboxAccess(t, h, "Branch").Mixed || !checkboxAccess(t, h, "Frozen value").Disabled {
		t.Fatal("branch semantics")
	}
	checkboxClick(t, h, "Branch")
	if !b.Peek() || !checkboxAccess(t, h, "Root").Checked {
		t.Fatal("nested aggregation failed")
	}
	checkboxClick(t, h, "Root")
	if a.Peek() || b.Peek() || !locked.Peek() {
		t.Fatal("root touched unavailable branch")
	}
	items.Set(nil)
	h.Frame()
	root := checkboxAccess(t, h, "Root")
	if !root.Disabled || root.Checked || root.Mixed {
		t.Fatalf("empty root=%+v", root)
	}
}

func TestCheckboxWrapAndCustomColorsRetainState(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			on := ui.NewSignal(true)
			width := ui.NewSignal(float32(220))
			label := strings.Repeat("可读的长选项说明 ", 8)
			colorSig := ui.NewSignal(s.Hex("#cf1760"))
			h := testkit.New(t, func() {
				ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
					checkbox.Checkbox(on, checkbox.Options{
						Label:       prop.Str(label),
						Description: prop.Str(strings.Repeat("描述内容 ", 12)),
						Color:       colorSig.Get,
					})
				})
			}, testkit.WithSize(700, 800), testkit.WithMode(mode))

			a := checkboxAccess(t, h, label)
			if a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > 220.1 || a.Bounds.H < 60 {
				t.Fatalf("long text geometry=%v", a.Bounds)
			}
			wantCol := colorSig.Peek()
			pixel := h.Image().RGBAAt(int(a.Bounds.X+4), int(a.Bounds.Y+13))
			if pixel.R != wantCol.R || pixel.G != wantCol.G || pixel.B != wantCol.B {
				t.Fatalf("custom selection fill=%v", pixel)
			}
			checkboxClick(t, h, label)
			width.Set(640)
			colorSig.Set(s.Hex("#86c5f4"))
			h.Frame()
			h.SetLocale("en")
			if on.Peek() || checkboxAccess(t, h, label).Checked {
				t.Fatal("appearance/width/locale reset selection")
			}
		})
	}
}

func TestCheckboxNilPointersAndReduceMotionPropagation(t *testing.T) {
	t.Run("nil and typed-nil readers render safe read-only off state even with Disabled(false)", func(t *testing.T) {
		changes := 0
		var typedNilBool *ui.Signal[bool]
		var typedNilState *ui.Signal[ui.CheckState]
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(8)).Children(func() {
				checkbox.Checkbox(nil, checkbox.Options{Label: prop.Str("NilBool")}).OnChange(func() { changes++ })
				checkbox.Checkbox(typedNilBool, checkbox.Options{Label: prop.Str("NilBoolForced")}).Disabled(false).OnChange(func() { changes++ })
				checkbox.TriState(typedNilState, checkbox.Options{Label: prop.Str("NilState")}).Disabled(false).OnChange(func() { changes++ })
				checkbox.IconCheckbox(typedNilBool, checkbox.IconCheckboxOptions{Label: prop.Str("NilIcon"), Icon: icons.Heart, CheckedIcon: icons.HeartFilled}).Disabled(false).OnChange(func() { changes++ })
			})
		}, testkit.WithSize(280, 220))

		if a := checkboxAccess(t, h, "NilBool"); !a.Disabled || a.Checked || a.Mixed {
			t.Fatalf("NilBool state = %+v, want disabled unchecked", a)
		}
		for _, name := range []string{"NilBool", "NilBoolForced", "NilState", "NilIcon"} {
			checkboxClick(t, h, name)
			h.Key(0, ui.KeySpace)
			a := checkboxAccess(t, h, name)
			if a.Checked || a.Mixed {
				t.Fatalf("%s toggled despite nil reader: %+v", name, a)
			}
		}
		if changes != 0 {
			t.Fatalf("nil-bound checkboxes fired OnChange %d times", changes)
		}
	})

	t.Run("Scoped ReduceMotion snaps Checkbox IconCheckbox and nested CheckboxGroup immediately", func(t *testing.T) {
		leafA := ui.NewSignal(false)
		leafB := ui.NewSignal(false)
		iconOn := ui.NewSignal(false)
		h := testkit.New(t, func() {
			tokens := theme.TokensOf()
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(8),
					s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
				).Children(func() {
					checkbox.IconCheckbox(iconOn, checkbox.IconCheckboxOptions{
						Label:       prop.Str("Fav"),
						Icon:        icons.Heart,
						CheckedIcon: icons.HeartFilled,
					})
					checkbox.Group([]checkbox.Item{
						{ID: "a", Label: prop.Str("LeafA"), Checked: leafA},
						{ID: "branch", Label: prop.Str("Branch"), Children: []checkbox.Item{
							{ID: "b", Label: prop.Str("LeafB"), Checked: leafB},
						}},
					}, checkbox.CheckboxGroupOptions{
						Label: prop.Str("All"),
					})
				})
			})
		}, testkit.WithSize(280, 260), testkit.WithMode(theme.AppearanceDark))

		checkboxClick(t, h, "Fav")
		if !iconOn.Peek() || h.FrameRequested() {
			t.Fatalf("IconCheckbox with ReduceMotion scheduled animation: on=%v pending=%v", iconOn.Peek(), h.FrameRequested())
		}
		checkboxClick(t, h, "LeafB")
		if !leafB.Peek() || h.FrameRequested() {
			t.Fatalf("nested CheckboxGroup leaf with ReduceMotion scheduled animation: leafB=%v pending=%v", leafB.Peek(), h.FrameRequested())
		}
		checkboxClick(t, h, "All")
		if !leafA.Peek() || !leafB.Peek() || h.FrameRequested() {
			t.Fatalf("CheckboxGroup select-all with ReduceMotion scheduled animation: a=%v b=%v pending=%v", leafA.Peek(), leafB.Peek(), h.FrameRequested())
		}
	})
}

func TestCheckboxDynamicNativeThemedSubtreeUpdatesLive(t *testing.T) {
	lightNative := theme.Resolve(theme.AppearanceLight, false).Native
	blackNative := theme.Resolve(theme.AppearanceBlack, false).Native
	subTheme := ui.NewSignal(lightNative)
	checked := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.Themed(subTheme).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			checkbox.Checkbox(checked, checkbox.Options{Label: prop.Str("Accept"), HideLabel: true})
		})
	}, testkit.WithSize(100, 100), testkit.WithMode(theme.AppearanceLight))

	r := checkboxAccess(t, h, "Accept").Bounds
	lightFill := theme.Resolve(theme.AppearanceLight, false).Action.Primary
	px := h.Image().RGBAAt(int(r.X+9), int(r.Y+13))
	if px.R != lightFill.R || px.G != lightFill.G || px.B != lightFill.B {
		t.Fatalf("initial light fill = %v, want %v", px, lightFill)
	}

	subTheme.Set(blackNative)
	h.Frame()
	h.Frame()
	blackFill := theme.Resolve(theme.AppearanceBlack, false).Text.Primary
	px = h.Image().RGBAAt(int(r.X+9), int(r.Y+13))
	if px.R != blackFill.R || px.G != blackFill.G || px.B != blackFill.B {
		t.Fatalf("switched OLED fill = %v, want %v", px, blackFill)
	}
}

func TestCheckboxStateHostDisabledNotClearedByInterruptedRelease(t *testing.T) {
	adopted := ui.NewSignal(ui.CheckMixed)
	clicks := 0
	var el ui.Element

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
			el = checkbox.TriState(adopted, checkbox.Options{Label: prop.Str("Aggregate")}).OnChange(func() {
				clicks++
			})
			ui.Button("After")
		})
	}, testkit.WithSize(240, 140))

	a := checkboxAccess(t, h, "Aggregate")
	pt := ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2}
	h.Press(pt, 0)
	// Caller directly disables the returned element while pressed.
	el.Disabled(true)
	h.Release(pt)
	// Drain Post queue across frames to ensure no deferred reset clears caller's Disabled(true).
	h.Frame()
	h.Frame()

	if clicks != 0 || adopted.Peek() != ui.CheckMixed {
		t.Fatalf("host-disabled release fired click=%d state=%v", clicks, adopted.Peek())
	}
	a = checkboxAccess(t, h, "Aggregate")
	if !a.Disabled || a.Focusable {
		t.Fatalf("expected element to remain disabled and non-focusable, got %+v", a)
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("After") {
		t.Fatal("Tab should skip the host-disabled CheckboxState")
	}
	h.Key(0, ui.KeySpace)
	if clicks != 0 || adopted.Peek() != ui.CheckMixed {
		t.Fatalf("keyboard Space activated disabled CheckboxState: clicks=%d state=%v", clicks, adopted.Peek())
	}
}

func TestCheckboxGroupSelectAllAncestorDisableBetweenPressAndRelease(t *testing.T) {
	parentDis := ui.NewSignal(false)
	leaf := ui.NewSignal(false)
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Disabled(parentDis.Get).Style(s.Padding(16)).Children(func() {
			checkbox.Group([]checkbox.Item{
				{ID: "a", Label: prop.Str("Alpha"), Checked: leaf},
			}, checkbox.CheckboxGroupOptions{
				Label:    prop.Str("All items"),
				OnChange: func() { changes++ },
			})
		})
	}, testkit.WithSize(260, 160))

	a := checkboxAccess(t, h, "All items")
	pt := ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2}
	h.Press(pt, 0)
	parentDis.Set(true)
	h.Release(pt)
	if leaf.Peek() || changes != 0 {
		t.Fatalf("ancestor-disabled select-all mutated leaf=%v changes=%d", leaf.Peek(), changes)
	}
}

func TestCheckboxOffElementAbortedReleaseDoesNotBlockNextSpace(t *testing.T) {
	parentDis := ui.NewSignal(false)
	checked := ui.NewSignal(false)
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Disabled(parentDis.Get).Style(s.Width(240), s.Height(160), s.Padding(16)).Children(func() {
			checkbox.Checkbox(checked, checkbox.Options{Label: prop.Str("Enable")}).OnChange(func() { changes++ })
		})
	}, testkit.WithSize(260, 180))

	a := checkboxAccess(t, h, "Enable")
	inside := ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2}
	outside := ui.Point{X: 250, Y: 170}

	h.Press(inside, 0)
	parentDis.Set(true)
	h.Release(outside)
	if checked.Peek() || changes != 0 {
		t.Fatalf("aborted off-element release toggled checkbox: checked=%v changes=%d", checked.Peek(), changes)
	}

	parentDis.Set(false)
	h.Key(0, ui.KeyTab)
	if !checkboxAccess(t, h, "Enable").Focused {
		t.Fatal("Tab did not focus re-enabled checkbox")
	}
	h.Key(0, ui.KeySpace)
	if !checked.Peek() || changes != 1 {
		t.Fatalf("first Space after off-element aborted release failed: checked=%v changes=%d", checked.Peek(), changes)
	}
}

func TestCheckboxDisabledContractAllConstructors(t *testing.T) {
	t.Run("Checkbox", func(t *testing.T) {
		checked := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return checkbox.Checkbox(checked, checkbox.Options{Label: prop.Str("Single")}).OnChange(func() { fires++ })
			},
			Trigger: func(h *testkit.Harness) { checkboxClick(t, h, "Single") },
			Fires:   func() int { return fires },
		})
	})

	t.Run("CheckboxState", func(t *testing.T) {
		state := ui.NewSignal(ui.CheckMixed)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return checkbox.TriState(state, checkbox.Options{Label: prop.Str("Tri")}).OnChange(func() { fires++ })
			},
			Trigger: func(h *testkit.Harness) { checkboxClick(t, h, "Tri") },
			Fires:   func() int { return fires },
		})
	})

	t.Run("IconCheckbox", func(t *testing.T) {
		on := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return checkbox.IconCheckbox(on, checkbox.IconCheckboxOptions{
					Label:       prop.Str("Star"),
					Icon:        icons.Heart,
					CheckedIcon: icons.HeartFilled,
				}).OnChange(func() { fires++ })
			},
			Trigger: func(h *testkit.Harness) { checkboxClick(t, h, "Star") },
			Fires:   func() int { return fires },
		})
	})

	t.Run("CheckboxGroup", func(t *testing.T) {
		leaf := ui.NewSignal(false)
		fires := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return checkbox.Group([]checkbox.Item{
					{ID: "leaf", Label: prop.Str("Leaf"), Checked: leaf},
				}, checkbox.CheckboxGroupOptions{
					Label:    prop.Str("Group"),
					OnChange: func() { fires++ },
				})
			},
			Trigger: func(h *testkit.Harness) { checkboxClick(t, h, "Leaf") },
			Fires:   func() int { return fires },
		})
	})
}

func TestCheckboxGroupReadOnlyBoolReadersAreDisabledAndNonTabbable(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := ui.NewSignal(true)
		memo := ui.NewMemo(func() bool { return source.Get() })
		asyncKey := ui.NewSignal(1)
		var asyncVal *ui.Async[bool]
		var typedNil *ui.Signal[bool]
		writable := ui.NewSignal(false)
		changes := 0

		h := testkit.New(t, func() {
			asyncVal = ui.NewAsync(asyncKey.Get, func(_ context.Context, k int) (bool, error) {
				return k%2 == 1, nil
			})
			ui.Column().Style(s.Width(300), s.Padding(16), s.Gap(8)).Children(func() {
				checkbox.Group([]checkbox.Item{
					{ID: "memo", Label: prop.Str("MemoBox"), Checked: memo},
					{ID: "async", Label: prop.Str("AsyncBox"), Checked: asyncVal},
					{ID: "nil", Label: prop.Str("NilBox"), Checked: typedNil},
					{ID: "rw", Label: prop.Str("WritableBox"), Checked: writable},
				}, checkbox.CheckboxGroupOptions{
					Label:    prop.Str("Readers"),
					OnChange: func() { changes++ },
				})
			})
		}, testkit.WithSize(320, 320))

		// Let async fetch settle and drain Post callbacks.
		synctest.Wait()
		h.Frame()

		for _, name := range []string{"MemoBox", "AsyncBox", "NilBox"} {
			a := checkboxAccess(t, h, name)
			if a.Role != ui.RoleCheckBox || !a.Disabled || a.Focusable {
				t.Fatalf("%s read-only access = %+v, want disabled non-focusable checkbox", name, a)
			}
			checkboxClick(t, h, name)
			h.Key(0, ui.KeySpace)
		}
		if !checkboxAccess(t, h, "MemoBox").Checked {
			t.Fatal("Memo-bound read-only checkbox did not reflect true value")
		}
		if !asyncVal.Peek() || !checkboxAccess(t, h, "AsyncBox").Checked {
			t.Fatalf("Async-bound read-only checkbox did not reflect true value: peek=%v acc=%+v", asyncVal.Peek(), checkboxAccess(t, h, "AsyncBox"))
		}
		if checkboxAccess(t, h, "NilBox").Checked {
			t.Fatal("typed-nil checkbox should display unchecked")
		}

		// Updating memo source updates checked display while remaining disabled.
		source.Set(false)
		h.Frame()
		if checkboxAccess(t, h, "MemoBox").Checked || !checkboxAccess(t, h, "MemoBox").Disabled {
			t.Fatal("MemoBox did not stay live-synced and disabled after source update")
		}

		// Tab skips all read-only checkboxes (after group select-all) and reaches WritableBox.
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyTab)
		w := checkboxAccess(t, h, "WritableBox")
		if !w.Focused || w.Disabled {
			t.Fatalf("Tab did not land on WritableBox: %+v", w)
		}
		h.Key(0, ui.KeySpace)
		if !writable.Peek() || changes != 1 {
			t.Fatalf("WritableBox did not toggle once: checked=%v changes=%d", writable.Peek(), changes)
		}
	})
}

func TestCheckboxGroupDynamicSameIDTransitionsLeafBranchAndSignal(t *testing.T) {
	sigA := ui.NewSignal(false)
	sigB := ui.NewSignal(true)
	child1 := ui.NewSignal(true)
	child2 := ui.NewSignal(false)
	changes := 0

	items := ui.NewSignalFunc([]checkbox.Item{
		{ID: "node", Label: prop.Str("Node"), Checked: sigA},
	}, func(_, _ []checkbox.Item) bool { return false })

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(320), s.Padding(16)).Children(func() {
			checkbox.Group(items, checkbox.CheckboxGroupOptions{
				Label:    prop.Str("Root"),
				OnChange: func() { changes++ },
			})
		})
	}, testkit.WithSize(360, 260))

	// Step 1: leaf bound to sigA.
	checkboxClick(t, h, "Node")
	if !sigA.Peek() || changes != 1 || !checkboxAccess(t, h, "Root").Checked {
		t.Fatalf("step 1 leaf(sigA): sigA=%v changes=%d root=%+v", sigA.Peek(), changes, checkboxAccess(t, h, "Root"))
	}

	// Step 2: same ID switches to a branch with two children.
	items.Set([]checkbox.Item{
		{
			ID:    "node",
			Label: prop.Str("Node branch"),
			Children: []checkbox.Item{
				{ID: "c1", Label: prop.Str("Child 1"), Checked: child1},
				{ID: "c2", Label: prop.Str("Child 2"), Checked: child2},
			},
		},
	})
	h.Frame()

	rootAcc := checkboxAccess(t, h, "Root")
	branchAcc := checkboxAccess(t, h, "Node branch")
	if !rootAcc.Mixed || !branchAcc.Mixed {
		t.Fatalf("step 2 branch rollup: root=%+v branch=%+v", rootAcc, branchAcc)
	}
	if _, ok := h.AccessByRole(ui.RoleCheckBox, "Child 1"); !ok {
		t.Fatal("step 2 missing Child 1 in access tree")
	}
	checkboxClick(t, h, "Child 2")
	if !child2.Peek() || !checkboxAccess(t, h, "Node branch").Checked || !checkboxAccess(t, h, "Root").Checked {
		t.Fatalf("step 2 clicking Child 2 failed: child2=%v branch=%+v root=%+v", child2.Peek(), checkboxAccess(t, h, "Node branch"), checkboxAccess(t, h, "Root"))
	}
	if !sigA.Peek() {
		t.Fatal("step 2 unexpectedly mutated old sigA")
	}

	// Step 3: same ID transitions back to leaf bound to sigB (initially true).
	items.Set([]checkbox.Item{
		{ID: "node", Label: prop.Str("Node leaf B"), Checked: sigB},
	})
	h.Frame()

	if _, ok := h.AccessByRole(ui.RoleCheckBox, "Child 1"); ok {
		t.Fatal("step 3 stale Child 1 remained in access tree")
	}
	if !checkboxAccess(t, h, "Node leaf B").Checked || !checkboxAccess(t, h, "Root").Checked {
		t.Fatalf("step 3 leaf(sigB) initial state wrong: leaf=%+v root=%+v", checkboxAccess(t, h, "Node leaf B"), checkboxAccess(t, h, "Root"))
	}
	checkboxClick(t, h, "Node leaf B")
	if sigB.Peek() || !sigA.Peek() {
		t.Fatalf("step 3 click did not toggle sigB cleanly: sigA=%v sigB=%v", sigA.Peek(), sigB.Peek())
	}
	if checkboxAccess(t, h, "Root").Checked || checkboxAccess(t, h, "Root").Mixed {
		t.Fatalf("step 3 root should be unchecked after sigB cleared: %+v", checkboxAccess(t, h, "Root"))
	}
}

func TestCheckboxGroupDisabledDoesNotDoubleDimUnderNativeTheme(t *testing.T) {
	leaf := ui.NewSignal(true)
	native := *theme.Resolve(theme.AppearanceBlack, false).Native
	native.DisableAutoDimming = false

	h := testkit.New(t, func() {
		ui.Current().SetTheme(&native)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Background(native.Background)).Children(func() {
			checkbox.Group([]checkbox.Item{
				{ID: "locked", Label: prop.Str("System notifications"), Checked: leaf, Disabled: prop.True},
			}, checkbox.CheckboxGroupOptions{
				Label: prop.Str("Preferences"),
			}).Disabled(true)
		})
	}, testkit.WithSize(360, 160), testkit.WithoutTheme())

	tok := theme.TokensFor(&native)
	r := h.MustFind("System notifications")
	img := h.Image()
	var peak uint8
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if px := img.RGBAAt(x, y); px.R > peak {
				peak = px.R
			}
		}
	}
	if peak < tok.Disabled.Text.R-4 {
		t.Fatalf("disabled checkbox group double-dimmed label peak R=%d, want near Disabled.Text R=%d", peak, tok.Disabled.Text.R)
	}
}

func TestGroupReleaseAfterReplacement(t *testing.T) {
	for _, label := range []string{"All", "Branch"} {
		t.Run(label, func(t *testing.T) {
			a, b := ui.NewSignal(false), ui.NewSignal(false)
			tree := func(v *ui.Signal[bool]) []checkbox.Item {
				return []checkbox.Item{{ID: "branch", Label: prop.Str("Branch"), Children: []checkbox.Item{{ID: "a", Label: prop.Str("Alpha"), Checked: v}}}}
			}
			items := ui.NewSignalFunc(tree(a), nil)
			calls := 0
			h := testkit.New(t, func() {
				checkbox.Group(items, checkbox.CheckboxGroupOptions{Label: prop.Str("All"), OnChange: func() { calls++ }})
			})
			p := h.MustAccessByRole(ui.RoleCheckBox, label).Bounds.Center()
			press := func() { h.Press(p, 0) }
			release := func() { h.Release(p) }
			if label == "Branch" {
				h.Key(0, ui.KeyTab)
				h.Key(0, ui.KeyTab)
				press = func() { h.KeyPress(0, ui.KeySpace) }
				release = func() { h.KeyRelease(0, ui.KeySpace) }
			}
			press()
			items.Set(tree(b))
			h.Frame()
			release()
			if a.Peek() || b.Peek() || calls != 0 {
				t.Fatalf("replacement changed selection %v %v, calls %d", a.Peek(), b.Peek(), calls)
			}
			press()
			items.Set(tree(b))
			h.Frame()
			release()
			if !b.Peek() || calls != 1 {
				t.Fatal("equivalent publication blocked selection")
			}
		})
	}
}

func TestGroupRetainsStaticChildren(t *testing.T) {
	a, b := ui.NewSignal(false), ui.NewSignal(false)
	children := []checkbox.Item{{ID: "a", Label: prop.Str("Alpha"), Checked: a}}
	h := testkit.New(t, func() {
		checkbox.Group([]checkbox.Item{{ID: "branch", Label: prop.Str("Branch"), Children: children}}, checkbox.CheckboxGroupOptions{Label: prop.Str("All")})
	})
	children[0] = checkbox.Item{ID: "b", Label: prop.Str("Beta"), Checked: b}
	h.MustClick("All")
	if !a.Peek() || b.Peek() {
		t.Fatalf("selected original %v, replacement %v", a.Peek(), b.Peek())
	}
}

func TestGroupReleaseWithRepeatedIDs(t *testing.T) {
	for _, change := range []string{"reorder", "duplicate first", "duplicate last"} {
		t.Run(change, func(t *testing.T) {
			a, b := ui.NewSignal(false), ui.NewSignal(false)
			first := checkbox.Item{ID: "a", Label: prop.Str("Alpha"), Checked: a}
			last := checkbox.Item{ID: "a", Label: prop.Str("Beta"), Checked: b}
			next := []checkbox.Item{last, first}
			if change == "duplicate first" {
				last.ID = "b"
				next = []checkbox.Item{first, first}
			} else if change == "duplicate last" {
				next = []checkbox.Item{last, last}
			}
			items := ui.NewSignalFunc([]checkbox.Item{first, last}, nil)
			calls := 0
			h := testkit.New(t, func() {
				checkbox.Group(items, checkbox.CheckboxGroupOptions{Label: prop.Str("All"), OnChange: func() { calls++ }})
			})
			p := h.MustAccessByRole(ui.RoleCheckBox, "All").Bounds.Center()
			h.Press(p, 0)
			items.Set(next)
			h.Frame()
			h.Release(p)
			if change == "reorder" {
				if !a.Peek() || !b.Peek() || calls != 1 {
					t.Fatalf("reordered targets got %v %v, calls %d", a.Peek(), b.Peek(), calls)
				}
			} else if a.Peek() || b.Peek() || calls != 0 {
				t.Fatalf("changed targets got %v %v, calls %d", a.Peek(), b.Peek(), calls)
			}
		})
	}
}

func TestUnavailableCheckboxBlocksParentClick(t *testing.T) {
	calls := 0
	var box ui.Element
	h := testkit.New(t, func() {
		ui.ButtonBase().OnClick(func() { calls++ }).Children(func() {
			box = checkbox.Checkbox(nil, checkbox.Options{Label: prop.Str("Locked")})
		})
	})
	h.ClickAt(box.Bounds().Center())
	if calls != 0 {
		t.Fatal("unavailable checkbox activated its parent")
	}
}

func TestUnavailableCheckboxIgnoresHostEnable(t *testing.T) {
	for _, kind := range []string{"dynamic", "static", "direct"} {
		t.Run(kind, func(t *testing.T) {
			calls := 0
			disabled := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.ButtonBase().Style(s.Width(260)).OnClick(func() { calls++ }).Children(func() {
					items := []checkbox.Item{{ID: "memo", Label: prop.Str("Locked"), Checked: ui.NewMemo(func() bool { return disabled.Get() })}}
					switch kind {
					case "dynamic":
						checkbox.Group(ui.NewSignalFunc(items, nil), checkbox.CheckboxGroupOptions{})
					case "static":
						items[0].Disabled = prop.False
						checkbox.Group(items, checkbox.CheckboxGroupOptions{})
					default:
						checkbox.Checkbox(nil, checkbox.Options{Label: prop.Str("Locked")}).Disabled(disabled)
					}
				})
			})
			disabled.Set(false)
			h.Frame()
			h.ClickAt(h.MustFind("Locked").Center())
			if calls != 0 {
				t.Fatal("read-only checkbox activated its parent")
			}
		})
	}
}

func TestSelectAllAfterExpiry(t *testing.T) {
	a, b := ui.NewSignal(false), ui.NewSignal(false)
	h := testkit.New(t, func() {
		c := ui.Current()
		until := c.Now().Add(time.Second)
		checkbox.Group([]checkbox.Item{{ID: "a", Label: prop.Str("First"), Checked: a}, {ID: "b", Label: prop.Str("Second"), Checked: b, Disabled: func() bool { return !c.Now().Before(until) }}}, checkbox.CheckboxGroupOptions{Label: prop.Str("All")})
	})
	h.Advance(2 * time.Second)
	h.ClickAt(checkboxAccess(t, h, "All").Bounds.Center())
	if !a.Peek() || b.Peek() {
		t.Fatalf("first=%t expired=%t", a.Peek(), b.Peek())
	}
	all := checkboxAccess(t, h, "All")
	if !all.Checked || all.Mixed || all.Disabled || !checkboxAccess(t, h, "Second").Disabled {
		t.Errorf("checked=%v mixed=%v disabled=%v expired disabled=%v", all.Checked, all.Mixed, all.Disabled, checkboxAccess(t, h, "Second").Disabled)
	}
	h.ClickAt(all.Bounds.Center())
	if a.Peek() || b.Peek() || checkboxAccess(t, h, "All").Checked {
		t.Fatal("second click did not clear the selection")
	}
}

func TestSelectAllEligibilityChangesWithTime(t *testing.T) {
	for _, change := range []string{"expires", "unlocks"} {
		t.Run(change, func(t *testing.T) {
			locked := change == "unlocks"
			checked := ui.NewSignal(false)
			h := testkit.New(t, func() {
				c := ui.Current()
				deadline := c.Now().Add(time.Second)
				items := []checkbox.Item{{
					ID: "branch", Label: prop.Str("Branch"),
					Children: []checkbox.Item{{
						ID: "a", Label: prop.Str("First"), Checked: checked,
						Disabled: func() bool { return c.Now().Before(deadline) == locked },
					}},
				}}
				checkbox.Group(ui.NewSignalFunc(items, nil), checkbox.CheckboxGroupOptions{Label: prop.Str("All")})
			})
			all := checkboxAccess(t, h, "All")
			if all.Disabled != locked {
				t.Fatal("unexpected initial eligibility")
			}
			h.Advance(2 * time.Second)
			h.ClickAt(all.Bounds.Center())
			for _, name := range []string{"All", "Branch", "First"} {
				row := checkboxAccess(t, h, name)
				if row.Disabled == locked || row.Checked != locked || checked.Peek() != locked {
					t.Errorf("%s disabled=%v checked=%v value=%v", name, row.Disabled, row.Checked, checked.Peek())
				}
			}
		})
	}
}
