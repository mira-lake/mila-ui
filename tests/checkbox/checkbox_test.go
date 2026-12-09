package checkbox_test

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func checkboxAccess(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleCheckBox, name)
	if !ok {
		t.Fatalf("missing checkbox %q", name)
	}
	return a
}
func checkboxClick(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	a := checkboxAccess(t, tt, name)
	tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+min(float32(16), a.Bounds.H/2))
}

func TestCheckboxNativeInputDescriptionAndDisabled(t *testing.T) {
	checked, disabled := false, false
	description := "A meaningful explanation"
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Width(300).Children(func() {
			c.Key("option")
			checkbox.Checkbox(c, &checked, checkbox.Options{Label: "Notifications", Description: description, Disabled: disabled, Invalid: true}).OnChange(func() { changes++ })
			ui.Button(c, "Next")
		})
	}, 320, 300)
	a := checkboxAccess(t, tt, "Notifications")
	if a.Checked || a.Mixed || !a.Invalid || a.Description != description {
		t.Fatalf("initial=%+v", a)
	}
	// Click the label end, outside the square mark.
	tt.ClickAt(a.Bounds.X+a.Bounds.W-8, a.Bounds.Y+16)
	if !checked || changes != 1 {
		t.Fatalf("label click checked=%v changes=%d", checked, changes)
	}
	tt.Key(0, ui.KeySpace)
	if checked || changes != 2 {
		t.Fatalf("space checked=%v changes=%d", checked, changes)
	}
	x, y := a.Bounds.X+16, a.Bounds.Y+16
	tt.Press(x, y)
	disabled = true
	description = ""
	tt.Release(x, y)
	a = checkboxAccess(t, tt, "Notifications")
	if !a.Disabled || a.Description != "" {
		t.Fatalf("disabled/description=%+v", a)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Next") {
		t.Fatal("disabled checkbox kept Tab focus")
	}
	checkboxClick(t, tt, "Notifications")
	if checked || changes != 2 {
		t.Fatal("disabled changed value or notified")
	}
}
func TestCheckboxMixedAndIconSemantics(t *testing.T) {
	state := ui.CheckMixed
	on, disabled := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			c.Key("mixed")
			checkbox.CheckboxState(c, &state, checkbox.Options{Label: "All", Disabled: disabled})
			c.Key("heart")
			checkbox.IconCheckbox(c, &on, checkbox.IconCheckboxOptions{Label: "Favorite", Icon: icons.Heart(), CheckedIcon: icons.HeartFilled(), Disabled: disabled})
		})
	}, 300, 180)
	mixed := checkboxAccess(t, tt, "All")
	x, y := mixed.Bounds.X+16, mixed.Bounds.Y+16
	tt.Press(x, y)
	disabled = true
	tt.Release(x, y)
	if state != ui.CheckMixed || !checkboxAccess(t, tt, "All").Mixed {
		t.Fatal("an unavailable mixed checkbox changed state")
	}
	disabled = false
	tt.Frame()
	checkboxClick(t, tt, "All")
	if state != ui.CheckOn {
		t.Fatal("mixed did not select")
	}
	tt.Key(0, ui.KeySpace)
	if state != ui.CheckOff {
		t.Fatal("checked did not clear")
	}
	a := checkboxAccess(t, tt, "Favorite")
	before := bytes.Clone(tt.Image().Pix)
	checkboxClick(t, tt, "Favorite")
	b := checkboxAccess(t, tt, "Favorite")
	if !on || !b.Checked || a.Bounds != b.Bounds || a.Bounds.W != 36 || bytes.Equal(before, tt.Image().Pix) {
		t.Fatalf("icon geometry/semantics %+v ->%+v", a, b)
	}
	tt.Key(0, ui.KeySpace)
	if on {
		t.Fatal("icon is not keyboard toggleable")
	}
	x, y = b.Bounds.X+b.Bounds.W/2, b.Bounds.Y+b.Bounds.H/2
	tt.Press(x, y)
	disabled = true
	tt.Release(x, y)
	if on || checkboxAccess(t, tt, "Favorite").Checked {
		t.Fatal("disabling a pressed icon checkbox changed its value")
	}
}

func TestIconCheckboxTooltipDoesNotRepeatAccessibleName(t *testing.T) {
	const label = "Favorite"
	var checked bool
	tt := ui.NewTester(func(c *ui.Context) {
		checkbox.IconCheckbox(c, &checked, checkbox.IconCheckboxOptions{Label: label})
	}, 200, 120)
	a := checkboxAccess(t, tt, label)
	if a.Description != "" {
		t.Errorf("description = %q, want empty because the tooltip repeats the name", a.Description)
	}
	tooltipVisible := func() bool {
		_, present := tt.AccessByRole(ui.RoleTooltip, label)
		return present
	}
	tt.Move(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
	tt.Advance(time.Second)
	if !tooltipVisible() {
		t.Fatal("hover did not show the tooltip")
	}
	tt.Move(180, 100)
	tt.Key(0, ui.KeyTab)
	if !checkboxAccess(t, tt, label).Focused || !tooltipVisible() {
		t.Fatal("keyboard focus did not show the tooltip")
	}
	tt.Key(0, ui.KeyEscape)
	if tooltipVisible() || checked {
		t.Fatal("Escape did not dismiss the tooltip without toggling")
	}
}

func TestCheckboxStateColorsUseOpaqueFill(t *testing.T) {
	accent := ui.RGBA(10, 20, 30, .25)
	for _, tc := range []struct {
		name                 string
		color, fill, markInk ui.Color
	}{
		{"custom", ui.RGBA(235, 225, 215, .125), ui.RGB(235, 225, 215), ui.RGB(0, 0, 0)},
		{"accent fallback", ui.Color{}, ui.RGB(10, 20, 30), ui.RGB(255, 255, 255)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := ui.CheckMixed
			var fill, ink ui.Color
			palette := theme.Theme(false)
			palette.Accent = accent
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(palette)
				fill, ink = checkbox.StateColors(c, tc.color)
				checkbox.CheckboxState(c, &state, checkbox.Options{Label: "Select all", Color: tc.color, HideLabel: true})
			}, 100, 100)
			if fill != tc.fill || ink != tc.markInk {
				t.Errorf("StateColors = (%v, %v), want (%v, %v)", fill, ink, tc.fill, tc.markInk)
			}
			a := checkboxAccess(t, tt, "Select all")
			for _, wantState := range []ui.CheckState{ui.CheckMixed, ui.CheckOn} {
				if state != wantState {
					t.Fatalf("state = %v, want %v", state, wantState)
				}
				pixel := tt.Image().RGBAAt(int(a.Bounds.X+9), int(a.Bounds.Y+13))
				if pixel.R != tc.fill.R || pixel.G != tc.fill.G || pixel.B != tc.fill.B {
					t.Errorf("state %v mark fill pixel = %v, want %v", state, pixel, tc.fill)
				}
				checkboxClick(t, tt, "Select all")
			}
		})
	}
}

func TestCheckboxMarkAndFocusAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/highContrast=%t", mode, highContrast), func(t *testing.T) {
				a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
				tok := a.Tokens()
				checked, invalid, disabled := false, false, false
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(a.Theme)
					ui.Column(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
						checkbox.Checkbox(c, &checked, checkbox.Options{Label: "Select", HideLabel: true, Invalid: invalid, Disabled: disabled})
					})
				}, 100, 100)
				r := checkboxAccess(t, tt, "Select").Bounds
				hasColor := func(x, y int, want ui.Color) bool {
					p := tt.Image().RGBAAt(int(r.X)+x, int(r.Y)+y)
					return p.R == want.R && p.G == want.G && p.B == want.B && p.A == want.A
				}
				if !hasColor(14, 9, tok.Border.Control) || !hasColor(9, 13, tok.Surface.Inset) {
					t.Fatal("unchecked mark did not use the control border and inset surface")
				}
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Select") || !hasColor(14, -3, tok.Focus.Ring) || !hasColor(14, 9, tok.Border.Control) {
					t.Fatal("native focus did not leave the unchecked mark boundary intact")
				}
				tt.Key(0, ui.KeySpace)
				tt.Advance(time.Second)
				wantChecked := tok.Action.Primary
				if mode == theme.AppearanceBlack {
					wantChecked = tok.Text.Primary
				}
				if !checked || !hasColor(9, 13, wantChecked) {
					t.Fatal("native activation did not paint the checked fill")
				}
				invalid = true
				tt.Frame()
				if !hasColor(14, -3, tok.Focus.InvalidRing) || !hasColor(14, 9, tok.Status.Danger.Mark) {
					t.Fatal("invalid state did not paint independent focus and boundary colors")
				}
				disabled = true
				tt.Frame()
				if !hasColor(9, 13, tok.Disabled.Surface) || !checkboxAccess(t, tt, "Select").Disabled {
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
			adopted := ui.CheckMixed
			changes := 0
			mounted, disabled := true, false
			tt := ui.NewTester(func(c *ui.Context) {
				if mounted {
					derived := adopted
					checkbox.CheckboxState(c.Key("all"), &derived, checkbox.Options{
						Label: label, HideLabel: true, Disabled: disabled,
					}).OnClick(func() {
						adopted = derived
						changes++
					})
				}
				ui.Button(c, "Next")
			}, 150, 100)
			a := checkboxAccess(t, tt, label)
			x, y := a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2
			tt.Press(x, y)
			if interruption == "disabled" {
				disabled = true
				tt.Frame()
				a := checkboxAccess(t, tt, label)
				if !a.Disabled || !a.Mixed || a.Focusable {
					t.Fatalf("disabled accessibility state = %+v", a)
				}
				tt.Key(0, ui.KeySpace)
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Next") {
					t.Fatal("Tab did not leave the disabled checkbox")
				}
			} else {
				mounted = false
				tt.Frame()
				tt.Frame()
				if _, present := tt.AccessByRole(ui.RoleCheckBox, label); present {
					t.Fatal("unmounted checkbox remains in the accessibility tree")
				}
				mounted = true
				tt.Frame()
			}
			tt.Release(x, y)
			if adopted != ui.CheckMixed || changes != 0 {
				t.Fatalf("interrupted press adopted %v with %d callbacks", adopted, changes)
			}
			disabled = false
			tt.Frame()
			checkboxClick(t, tt, label)
			if a := checkboxAccess(t, tt, label); adopted != ui.CheckOn || changes != 1 || !a.Checked || !a.Focused {
				t.Fatalf("fresh click adopted %v with %d callbacks, accessibility = %+v", adopted, changes, a)
			}
			tt.Key(0, ui.KeySpace)
			if adopted != ui.CheckOff || changes != 2 {
				t.Fatalf("Space adopted %v with %d callbacks", adopted, changes)
			}
		})
	}
}
func TestCheckboxGroupDerivesMixedSkipsDisabledAndNotifiesOnce(t *testing.T) {
	first, second, locked := true, false, true
	changes := 0
	disabled := false
	items := []checkbox.Item{{ID: "a", Label: "First", Checked: &first}, {ID: "b", Label: "Second", Checked: &second}, {ID: "locked", Label: "Locked", Checked: &locked, Disabled: true}}
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key("group")
		checkbox.CheckboxGroup(c, checkbox.CheckboxGroupOptions{Label: "All", Items: items, Disabled: disabled, OnChange: func() { changes++ }})
	}, 400, 400)
	if !checkboxAccess(t, tt, "All").Mixed {
		t.Fatal("initial parent not mixed")
	}
	checkboxClick(t, tt, "All")
	if !first || !second || !locked || changes != 1 || !checkboxAccess(t, tt, "All").Checked {
		t.Fatalf("all select %v %v %v changes%d", first, second, locked, changes)
	}
	tt.Key(0, ui.KeySpace)
	if first || second || !locked || changes != 2 || checkboxAccess(t, tt, "All").Mixed {
		t.Fatal("batch changed disabled value or counted it")
	}
	checkboxClick(t, tt, "First")
	if !first || changes != 3 || !checkboxAccess(t, tt, "All").Mixed {
		t.Fatal("leaf not propagated once")
	}
	slices.Reverse(items)
	tt.Frame()
	if !tt.Focused("First") {
		t.Fatal("reorder lost original focus")
	}
	tt.Key(0, ui.KeySpace)
	if first || changes != 4 {
		t.Fatal("reorder targeted wrong value")
	}
	first = true
	tt.Frame()
	disabled = true
	tt.Frame()
	if !checkboxAccess(t, tt, "All").Mixed {
		t.Fatal("disabling the group changed its aggregate display")
	}
	checkboxClick(t, tt, "All")
	if !first || second || !locked || changes != 4 {
		t.Fatal("disabled group changed values")
	}
}
func TestCheckboxNestedSelectionAndEmptyAvailability(t *testing.T) {
	a, b, locked := true, false, true
	items := []checkbox.Item{{ID: "branch", Label: "Branch", Children: []checkbox.Item{{ID: "a", Label: "A", Checked: &a}, {ID: "b", Label: "B", Checked: &b}}}, {ID: "frozen", Label: "Frozen branch", Disabled: true, Children: []checkbox.Item{{ID: "lock", Label: "Frozen value", Checked: &locked}}}, {ID: "nil", Label: "Unavailable"}}
	tt := ui.NewTester(func(c *ui.Context) {
		checkbox.CheckboxGroup(c, checkbox.CheckboxGroupOptions{Label: "Root", Items: items})
	}, 300, 500)
	if !checkboxAccess(t, tt, "Root").Mixed || !checkboxAccess(t, tt, "Branch").Mixed || !checkboxAccess(t, tt, "Frozen value").Disabled {
		t.Fatal("branch semantics")
	}
	checkboxClick(t, tt, "Branch")
	if !b || !checkboxAccess(t, tt, "Root").Checked {
		t.Fatal("nested aggregation failed")
	}
	checkboxClick(t, tt, "Root")
	if a || b || !locked {
		t.Fatal("root touched unavailable branch")
	}
	items = nil
	tt.Frame()
	root := checkboxAccess(t, tt, "Root")
	if !root.Disabled || root.Checked || root.Mixed {
		t.Fatalf("empty root=%+v", root)
	}
}
func TestCheckboxWrapAndCustomColorsRetainState(t *testing.T) {
	for _, dark := range []bool{false, true} {
		on := true
		width := float32(220)
		label := strings.Repeat("可读的长选项说明 ", 8)
		color := ui.Hex("#cf1760")
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(dark))
			ui.Column(c).Width(width).Children(func() {
				c.Key("long")
				checkbox.Checkbox(c, &on, checkbox.Options{Label: label, Description: strings.Repeat("描述内容 ", 12), Color: color})
			})
		}, 700, 800)
		a := checkboxAccess(t, tt, label)
		if a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > width+.1 || a.Bounds.H < 60 {
			t.Fatalf("long text geometry=%v", a.Bounds)
		}
		pixel := tt.Image().RGBAAt(int(a.Bounds.X+4), int(a.Bounds.Y+13))
		if pixel.R != color.R || pixel.G != color.G || pixel.B != color.B {
			t.Fatalf("custom selection fill=%v", pixel)
		}
		checkboxClick(t, tt, label)
		width = 640
		color = ui.Hex("#86c5f4")
		tt.Frame()
		tt.SetLocale("en")
		if on || checkboxAccess(t, tt, label).Checked {
			t.Fatal("appearance/width/locale reset selection")
		}
	}
}

func TestCheckboxNilPointersAndReduceMotionPropagation(t *testing.T) {
	t.Run("nil pointers render safe read-only off state even with Disabled(false)", func(t *testing.T) {
		changes := 0
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			ui.Column(c).Fill().Padding(16).Gap(8).Children(func() {
				c.Key("nil-bool")
				checkbox.Checkbox(c, nil, checkbox.Options{Label: "NilBool"}).OnChange(func() { changes++ })
				c.Key("nil-bool-reenable")
				checkbox.Checkbox(c, nil, checkbox.Options{Label: "NilBoolForced"}).Disabled(false).OnChange(func() { changes++ })
				c.Key("nil-state")
				checkbox.CheckboxState(c, nil, checkbox.Options{Label: "NilState"}).Disabled(false).OnChange(func() { changes++ })
				c.Key("nil-icon")
				checkbox.IconCheckbox(c, nil, checkbox.IconCheckboxOptions{Label: "NilIcon", Icon: icons.Heart(), CheckedIcon: icons.HeartFilled()}).Disabled(false).OnChange(func() { changes++ })
			})
		}, 280, 220)

		if a := checkboxAccess(t, tt, "NilBool"); !a.Disabled || a.Checked || a.Mixed {
			t.Fatalf("NilBool state = %+v, want disabled unchecked", a)
		}
		for _, name := range []string{"NilBool", "NilBoolForced", "NilState", "NilIcon"} {
			checkboxClick(t, tt, name)
			tt.Key(0, ui.KeySpace)
			a := checkboxAccess(t, tt, name)
			if a.Checked || a.Mixed {
				t.Fatalf("%s toggled despite nil pointer: %+v", name, a)
			}
		}
		if changes != 0 {
			t.Fatalf("nil-bound checkboxes fired OnChange %d times", changes)
		}
	})

	t.Run("ReduceMotion option snaps Checkbox IconCheckbox and nested CheckboxGroup immediately", func(t *testing.T) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		tok := app.Tokens()
		leafA, leafB := false, false
		iconOn := false
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			ui.Column(c).Fill().Padding(16).Gap(8).Background(tok.Surface.Canvas).Children(func() {
				c.Key("icon")
				checkbox.IconCheckbox(c, &iconOn, checkbox.IconCheckboxOptions{
					Label:        "Fav",
					Icon:         icons.Heart(),
					CheckedIcon:  icons.HeartFilled(),
					ReduceMotion: true,
				})
				c.Key("group")
				checkbox.CheckboxGroup(c, checkbox.CheckboxGroupOptions{
					Label:        "All",
					ReduceMotion: true,
					Items: []checkbox.Item{
						{ID: "a", Label: "LeafA", Checked: &leafA},
						{ID: "branch", Label: "Branch", Children: []checkbox.Item{
							{ID: "b", Label: "LeafB", Checked: &leafB},
						}},
					},
				})
			})
		}, 280, 260)

		checkboxClick(t, tt, "Fav")
		if !iconOn || tt.FramePending() {
			t.Fatalf("IconCheckbox with ReduceMotion scheduled animation: on=%v pending=%v", iconOn, tt.FramePending())
		}
		checkboxClick(t, tt, "LeafB")
		if !leafB || tt.FramePending() {
			t.Fatalf("nested CheckboxGroup leaf with ReduceMotion scheduled animation: leafB=%v pending=%v", leafB, tt.FramePending())
		}
		checkboxClick(t, tt, "All")
		if !leafA || !leafB || tt.FramePending() {
			t.Fatalf("CheckboxGroup select-all with ReduceMotion scheduled animation: a=%v b=%v pending=%v", leafA, leafB, tt.FramePending())
		}
	})
}
