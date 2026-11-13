package checkbox_test

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"slices"
	"strings"
	"testing"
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
			checkbox.Checkbox(c, &checked, checkbox.CheckboxOptions{Label: "Notifications", Description: description, Disabled: disabled, Invalid: true}).OnChange(func() { changes++ })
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
	disabled = true
	description = ""
	tt.Frame()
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
	on := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			c.Key("mixed")
			checkbox.CheckboxState(c, &state, checkbox.CheckboxOptions{Label: "All"})
			c.Key("heart")
			checkbox.IconCheckbox(c, &on, checkbox.IconCheckboxOptions{Label: "Favorite", Icon: icons.Heart(), CheckedIcon: icons.HeartFilled()})
		})
	}, 300, 180)
	if !checkboxAccess(t, tt, "All").Mixed {
		t.Fatal("missing mixed semantics")
	}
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
}
func TestCheckboxGroupDerivesMixedSkipsDisabledAndNotifiesOnce(t *testing.T) {
	first, second, locked := true, false, true
	changes := 0
	disabled := false
	items := []checkbox.CheckboxItem{{ID: "a", Label: "First", Checked: &first}, {ID: "b", Label: "Second", Checked: &second}, {ID: "locked", Label: "Locked", Checked: &locked, Disabled: true}}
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
	items := []checkbox.CheckboxItem{{ID: "branch", Label: "Branch", Children: []checkbox.CheckboxItem{{ID: "a", Label: "A", Checked: &a}, {ID: "b", Label: "B", Checked: &b}}}, {ID: "frozen", Label: "Frozen branch", Disabled: true, Children: []checkbox.CheckboxItem{{ID: "lock", Label: "Frozen value", Checked: &locked}}}, {ID: "nil", Label: "Unavailable"}}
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
				checkbox.Checkbox(c, &on, checkbox.CheckboxOptions{Label: label, Description: strings.Repeat("描述内容 ", 12), Color: color})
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
