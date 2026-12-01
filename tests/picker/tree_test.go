package picker_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
	"reflect"
	"testing"
)

func treeChoices() []picker.TreeSelectNode {
	return []picker.TreeSelectNode{
		{ID: "group", Label: "Category", Children: []picker.TreeSelectNode{
			{ID: "a", Label: "Alpha", Selectable: true},
			{ID: "nested", Label: "Branch", Selectable: true, Children: []picker.TreeSelectNode{
				{ID: "b", Label: "Beta", Selectable: true},
			}},
			{ID: "locked", Label: "Locked", Selectable: true, Disabled: true},
			{ID: "c", Label: "Gamma", Selectable: true},
		}},
		{ID: "last", Label: "Last", Selectable: true},
	}
}

type treeFixture struct {
	state   picker.TreeSelectState
	value   string
	nodes   []picker.TreeSelectNode
	options picker.TreeSelectOptions
	changes int
	tt      *ui.Tester
}

func newTreeFixture() *treeFixture {
	f := &treeFixture{nodes: treeChoices()}
	f.options = picker.TreeSelectOptions{Label: "Choice", Clearable: true, OnChange: func() { f.changes++ }}
	f.tt = ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(280).Children(func() {
			c.Key("tree")
			picker.TreeSelect(c, &f.value, &f.state, f.nodes, f.options)
			ui.Button(c, "Next")
		})
	}, 320, 500)
	return f
}
func (f *treeFixture) open(t *testing.T) {
	t.Helper()
	pickerClickRole(t, f.tt, ui.RolePopUpButton, "Choice")
}
func treeFocused(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTreeItem, label)
	if !ok || !a.Focused {
		t.Fatalf("expected tree focus on %s: %+v", label, a)
	}
}
func treeOpen(t *testing.T, f *treeFixture, want bool) {
	t.Helper()
	a, ok := f.tt.AccessByRole(ui.RolePopUpButton, "Choice")
	if !ok || a.Expanded != want {
		t.Fatalf("popup open=%v, want %v", a.Expanded, want)
	}
}
func treeArrow(t *testing.T, f *treeFixture, label string) {
	t.Helper()
	a, ok := f.tt.AccessByRole(ui.RoleTreeItem, label)
	if !ok {
		t.Fatal(label)
	}
	f.tt.ClickAt(a.Bounds.X+20+16*float32(a.Level-1), a.Bounds.Y+a.Bounds.H/2)
}
func TestTreeSelectDisclosureAndExplicitSelection(t *testing.T) {
	f := newTreeFixture()
	f.open(t)
	treeOpen(t, f, true)
	treeArrow(t, f, "Category")
	if !f.state.Expanded("group") || f.value != "" || f.changes != 0 {
		t.Fatal("disclosure selected or failed")
	}
	treeOpen(t, f, true)
	treeArrow(t, f, "Branch")
	if !f.state.Expanded("nested") || f.value != "" || f.changes != 0 {
		t.Fatal("selectable branch arrow selected")
	}
	pickerClickRole(t, f.tt, ui.RoleTreeItem, "Beta")
	if f.value != "b" || f.changes != 1 {
		t.Fatalf("value=%q changes=%d", f.value, f.changes)
	}
	treeOpen(t, f, false)
	f.open(t)
	// A selectable parent label confirms independently of its disclosure.
	a, _ := f.tt.AccessByRole(ui.RoleTreeItem, "Branch")
	f.tt.ClickAt(a.Bounds.X+a.Bounds.W-20, a.Bounds.Y+a.Bounds.H/2)
	if f.value != "nested" || f.changes != 2 {
		t.Fatalf("parent value=%q changes=%d", f.value, f.changes)
	}
}
func TestTreeSelectNativeKeyboardAndEscape(t *testing.T) {
	f := newTreeFixture()
	f.open(t)
	treeFocused(t, f.tt, "Category")
	f.tt.Key(0, ui.KeyRight)
	if !f.state.Expanded("group") {
		t.Fatal("Right did not expand")
	}
	f.tt.Key(0, ui.KeyRight)
	treeFocused(t, f.tt, "Alpha")
	f.tt.Key(0, ui.KeyDown)
	treeFocused(t, f.tt, "Branch")
	f.tt.Key(0, ui.KeyRight)
	f.tt.Key(0, ui.KeyRight)
	treeFocused(t, f.tt, "Beta")
	f.tt.Key(0, ui.KeyLeft)
	treeFocused(t, f.tt, "Branch")
	f.tt.Key(0, ui.KeyLeft)
	if f.state.Expanded("nested") {
		t.Fatal("Left did not collapse")
	}
	f.tt.Key(0, ui.KeyDown)
	treeFocused(t, f.tt, "Gamma")
	f.tt.Key(0, ui.KeyUp)
	treeFocused(t, f.tt, "Branch")
	f.tt.Key(0, ui.KeyEscape)
	treeOpen(t, f, false)
	a, _ := f.tt.AccessByRole(ui.RolePopUpButton, "Choice")
	if !a.Focused || f.value != "" || f.changes != 0 {
		t.Fatalf("Escape value/focus: %+v", a)
	}
	f.tt.Key(0, ui.KeyDown)
	treeOpen(t, f, true)
	f.tt.Key(0, ui.KeyEnd)
	treeFocused(t, f.tt, "Last")
	f.tt.Key(0, ui.KeyEnter)
	if f.value != "last" || f.changes != 1 {
		t.Fatal("Enter failed")
	}
}
func TestTreeSelectFoldedFocusHostValueAndClear(t *testing.T) {
	f := newTreeFixture()
	f.state.SetExpanded("group", true)
	f.state.SetExpanded("nested", true)
	f.value = "b"
	f.tt.Frame()
	f.open(t)
	treeFocused(t, f.tt, "Beta")
	f.state.SetExpanded("group", false)
	f.tt.Frame()
	treeFocused(t, f.tt, "Category")
	if f.value != "b" || !f.tt.HasText("Beta") || f.changes != 0 {
		t.Fatal("fold lost selection")
	}
	f.value = "missing"
	f.options.MissingLabels = map[string]string{"missing": "Previous choice"}
	f.nodes = nil
	f.tt.Frame()
	if f.value != "missing" || !f.tt.HasText("Previous choice") || f.changes != 0 {
		t.Fatal("host value discarded")
	}
	f.tt.Key(0, ui.KeyEscape)
	if err := f.tt.Click("清空选择"); err != nil {
		t.Fatal(err)
	}
	if f.value != "" || f.changes != 1 {
		t.Fatal("clear absent value failed")
	}
}
func TestTreeSelectUnavailableAndDismissal(t *testing.T) {
	f := newTreeFixture()
	f.state.SetExpanded("group", true)
	f.open(t)
	pickerClickRole(t, f.tt, ui.RoleTreeItem, "Locked")
	if f.value != "" || f.changes != 0 {
		t.Fatal("disabled confirmed")
	}
	f.tt.Key(0, ui.KeyEscape)
	f.options.Disabled = true
	f.tt.Frame()
	f.open(t)
	treeOpen(t, f, false)
	f.options.Disabled = false
	f.tt.Frame()
	f.open(t)
	f.tt.Key(0, ui.KeyTab)
	treeOpen(t, f, false)
	f.open(t)
	f.tt.ClickAt(310, 480)
	treeOpen(t, f, false)
	if f.value != "" || f.changes != 0 {
		t.Fatal("dismissal selected")
	}
}

func TestTreeSelectCategoryReopenAndStableIDs(t *testing.T) {
	f := newTreeFixture()
	f.open(t)
	f.tt.Key(0, ui.KeyEnter)
	if !f.state.Expanded("group") || f.value != "" || f.changes != 0 {
		t.Fatal("category Enter confirmed")
	}
	f.tt.Key(0, ui.KeyRight)
	f.tt.Key(0, ui.KeyEnter)
	if f.value != "a" || f.changes != 1 {
		t.Fatal("leaf confirmation failed")
	}
	f.open(t)
	treeFocused(t, f.tt, "Alpha")
	f.tt.Key(0, ui.KeyEnter)
	if f.changes != 1 {
		t.Fatal("unchanged confirmation emitted change")
	}
	f.nodes[0].Children[0].Label = "Duplicate"
	f.nodes[0].Children[3].Label = "Duplicate"
	f.nodes[0].Children[0], f.nodes[0].Children[3] = f.nodes[0].Children[3], f.nodes[0].Children[0]
	f.tt.Frame()
	if f.value != "a" || f.changes != 1 {
		t.Fatal("reorder replaced value")
	}
	f.open(t)
	f.tt.Key(0, ui.KeyEscape)
	if !f.state.Expanded("group") || f.value != "a" || f.changes != 1 {
		t.Fatal("reopen lost state")
	}
}
func TestTreeSelectStatusAndClearTabDismissal(t *testing.T) {
	for _, status := range []string{"loading", "error", "empty"} {
		t.Run(status, func(t *testing.T) {
			f := newTreeFixture()
			f.value = "b"
			switch status {
			case "loading":
				f.options.Loading = true
			case "error":
				f.options.Error = "Unavailable"
			case "empty":
				f.nodes = nil
			}
			f.tt.Frame()
			f.open(t)
			f.tt.Key(0, ui.KeyDown)
			f.tt.Key(0, ui.KeyEnter)
			if f.value != "b" || f.changes != 0 {
				t.Fatal("status confirmed")
			}
			f.tt.Key(0, ui.KeyEscape)
			treeOpen(t, f, false)
			f.open(t)
			// Clear is a separate ordinary Tab stop; moving past it dismisses.
			f.tt.Key(0, ui.KeyTab)
			f.tt.Key(0, ui.KeyTab)
			treeOpen(t, f, false)
			if f.value != "b" || f.changes != 0 {
				t.Fatal("Tab changed value")
			}
		})
	}
}

func TestTreeSelectNarrowRowsKeepWholeHitArea(t *testing.T) {
	for _, dark := range []bool{false, true} {
		state := picker.TreeSelectState{}
		state.SetExpanded("group", true)
		state.SetExpanded("nested", true)
		selected := "b"
		long := "A long resource label with enough words to wrap in a narrow picker"
		nodes := treeChoices()
		nodes[0].Children[1].Children[0].Label = long
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(dark))
			ui.Column(c).Width(220).Children(func() {
				picker.TreeSelect(c, &selected, &state, nodes, picker.TreeSelectOptions{Label: "Choice", Clearable: true})
			})
		}, 260, 500)
		pickerClickRole(t, tt, ui.RolePopUpButton, "Choice")
		root, _ := tt.AccessByRole(ui.RoleTreeItem, "Category")
		child, _ := tt.AccessByRole(ui.RoleTreeItem, long)
		if root.Bounds.X != child.Bounds.X || root.Bounds.W != child.Bounds.W || child.Bounds.W > 220 || child.Bounds.H <= root.Bounds.H {
			t.Fatalf("dark=%v broken row area/wrapping: root=%v child=%v", dark, root.Bounds, child.Bounds)
		}
		tt.Move(child.Bounds.X+child.Bounds.W-8, child.Bounds.Y+8)
		if selected != "b" {
			t.Fatal("hover changed value")
		}
		if child.Level != 3 {
			t.Fatalf("tree level %d", child.Level)
		}
		tt.Key(0, ui.KeyEscape)
		if selected != "b" {
			t.Fatal("narrow presentation changed value")
		}
	}
}

func TestTreeSelectTabFollowsTriggerOrder(t *testing.T) {
	for _, value := range []string{"", "a"} {
		for _, reverse := range []bool{false, true} {
			f := newTreeFixture()
			f.value = value
			f.tt.Frame()
			f.open(t)
			mods := ui.Modifiers(0)
			want := "Next"
			if value != "" {
				want = "清空选择"
			}
			if reverse {
				mods = ui.Shift
				want = "Choice"
			}
			f.tt.Key(mods, ui.KeyTab)
			treeOpen(t, f, false)
			if _, visible := f.tt.AccessByRole(ui.RolePopup, ""); visible {
				t.Fatal("Tab left a visible popup after dismissal")
			}
			if !f.tt.Focused(want) {
				t.Fatalf("value=%q reverse=%v: Tab did not focus %q", value, reverse, want)
			}
			if f.value != value || f.changes != 0 {
				t.Fatal("Tab changed the host value")
			}
		}
	}
}

func TestTreeSelectDisclosureButtonClosesOpenPopup(t *testing.T) {
	f := newTreeFixture()
	f.open(t)
	pickerClickRole(t, f.tt, ui.RoleButton, "展开或收起选项")
	treeOpen(t, f, false)
	if f.value != "" || f.changes != 0 {
		t.Fatal("disclosure changed the value")
	}
}

func TestTreeSelectPopupKeepsFieldAlignment(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, above := range []bool{false, true} {
			state := picker.TreeSelectState{}
			value := "a"
			tt := ui.NewTester(func(c *ui.Context) {
				pane := ui.Column(c).Width(280).Margin(0, 12)
				if rtl {
					pane.Direction(ui.RightToLeft)
				}
				if above {
					pane.Padding(220, 0, 0)
				}
				pane.Children(func() {
					picker.TreeSelect(c, &value, &state, treeChoices(), picker.TreeSelectOptions{Label: "Choice", Clearable: true})
				})
			}, 320, 320)
			pickerClickRole(t, tt, ui.RolePopUpButton, "Choice")
			field, _ := tt.AccessByRole(ui.RoleGroup, "Choice")
			popup, ok := tt.AccessByRole(ui.RolePopup, "")
			if !ok || popup.Bounds.X != field.Bounds.X || popup.Bounds.W != field.Bounds.W {
				t.Fatalf("rtl=%v above=%v: popup/field edges differ: %v / %v", rtl, above, popup.Bounds, field.Bounds)
			}
			gap := popup.Bounds.Y - field.Bounds.Y - field.Bounds.H
			if above {
				gap = field.Bounds.Y - popup.Bounds.Y - popup.Bounds.H
			}
			if gap != 4 {
				t.Fatalf("rtl=%v above=%v: popup gap=%v, want 4", rtl, above, gap)
			}
		}
	}
}

func TestTreeSelectOutsidePressKeepsTargetFocus(t *testing.T) {
	state := picker.TreeSelectState{}
	selected := "a"
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Gap(16).Children(func() {
			ui.Column(c).Width(280).Children(func() {
				picker.TreeSelect(c, &selected, &state, treeChoices(), picker.TreeSelectOptions{Label: "Choice", Clearable: true, OnChange: func() { changes++ }})
			})
			ui.Button(c, "Outside")
		})
	}, 600, 400)
	pickerClickRole(t, tt, ui.RolePopUpButton, "Choice")
	if err := tt.Click("Outside"); err != nil {
		t.Fatal(err)
	}
	trigger, _ := tt.AccessByRole(ui.RolePopUpButton, "Choice")
	if trigger.Expanded || !tt.Focused("Outside") || selected != "a" || changes != 0 {
		t.Fatal("outside dismissal stole focus or changed the value")
	}
}

func TestTreeSelectTriggerClosesOpenPopup(t *testing.T) {
	f := newTreeFixture()
	f.open(t)
	f.open(t)
	treeOpen(t, f, false)
	if _, visible := f.tt.AccessByRole(ui.RolePopup, ""); visible {
		t.Fatal("trigger left the popup visible")
	}
}

func TestTreeSelectFocusSurvivesUnrelatedOverlay(t *testing.T) {
	state := picker.TreeSelectState{}
	state.SetExpanded("group", true)
	state.SetExpanded("nested", true)
	selected := "b"
	hint := false
	tt := ui.NewTester(func(c *ui.Context) {
		if hint {
			ui.Overlay(c, func() { ui.Text(c, "Hint").Absolute().Top(360).Left(12) })
		}
		ui.Column(c).Width(280).Children(func() {
			picker.TreeSelect(c, &selected, &state, treeChoices(), picker.TreeSelectOptions{Label: "Choice", Clearable: true})
		})
	}, 320, 420)
	pickerClickRole(t, tt, ui.RolePopUpButton, "Choice")
	treeFocused(t, tt, "Beta")
	for _, visible := range []bool{true, false} {
		hint = visible
		tt.Frame()
		treeFocused(t, tt, "Beta")
		trigger, _ := tt.AccessByRole(ui.RolePopUpButton, "Choice")
		if !trigger.Expanded || selected != "b" {
			t.Fatal("another overlay dismissed the tree or changed its value")
		}
	}
}

func TestTreeSelectOpenPopupSurvivesHostAvailabilityChanges(t *testing.T) {
	for _, replacement := range []string{"loading", "error", "empty"} {
		t.Run(replacement, func(t *testing.T) {
			f := newTreeFixture()
			f.value = "a"
			f.state.SetExpanded("group", true)
			f.tt.Frame()
			f.open(t)
			treeFocused(t, f.tt, "Alpha")

			f.value = "host-only"
			f.options.MissingLabels = map[string]string{"host-only": "Host choice"}
			switch replacement {
			case "loading":
				f.options.Loading = true
			case "error":
				f.options.Error = "Unavailable"
			case "empty":
				f.nodes = nil
			}
			f.tt.Frame()
			treeOpen(t, f, true)
			trigger, _ := f.tt.AccessByRole(ui.RolePopUpButton, "Choice")
			if !trigger.Focused || trigger.Value != "Host choice" {
				t.Fatalf("missing restored trigger focus or host label: %+v", trigger)
			}
			if replacement == "empty" {
				if !f.tt.HasText("没有匹配项") {
					t.Fatal("missing empty state")
				}
			} else if _, ok := f.tt.AccessByRole(ui.RoleStatus, ""); !ok {
				t.Fatal("missing availability status")
			}
			if f.value != "host-only" || f.changes != 0 {
				t.Fatalf("host update changed selection: %q (%d callbacks)", f.value, f.changes)
			}

			f.nodes = []picker.TreeSelectNode{
				{ID: "x", Label: "Duplicate", Selectable: true},
				{ID: "y", Label: "Duplicate", Selectable: true},
			}
			f.options.Loading, f.options.Error = false, ""
			f.tt.Frame()
			treeOpen(t, f, true)
			f.tt.Key(0, ui.KeyEnd)
			f.tt.Key(0, ui.KeyEnter)
			if f.value != "y" || f.changes != 1 {
				t.Fatalf("replacement confirmation selected %q (%d callbacks), want y once", f.value, f.changes)
			}
		})
	}
}

func TestTreeSelectDeepChoiceFitsNarrowPopup(t *testing.T) {
	var state picker.TreeSelectState
	var selected string
	nodes := []picker.TreeSelectNode{{ID: "leaf", Label: "Deep leaf", Selectable: true}}
	for id := 'a'; id <= 'l'; id++ {
		key := string(id)
		nodes = []picker.TreeSelectNode{{ID: key, Label: key, Children: nodes}}
		state.SetExpanded(key, true)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(180).Children(func() {
			picker.TreeSelect(c, &selected, &state, nodes, picker.TreeSelectOptions{Label: "Choice"})
		})
	}, 220, 320)
	pickerClickRole(t, tt, ui.RolePopUpButton, "Choice")
	tt.Key(0, ui.KeyEnd)
	row, ok := tt.AccessByRole(ui.RoleTreeItem, "Deep leaf")
	panel, _ := tt.AccessByRole(ui.RolePopup, "")
	if !ok || !row.Focused || row.Offscreen || row.Bounds.X+row.Bounds.W > panel.Bounds.X+panel.Bounds.W {
		t.Fatalf("deep row escaped narrow popup: row=%+v panel=%v", row, panel.Bounds)
	}
	pickerClickRole(t, tt, ui.RoleTreeItem, "Deep leaf")
	if selected != "leaf" {
		t.Fatalf("deep row click selected %q", selected)
	}
}

func TestTreeSelectRowTurnoverKeepsWindowHandlesBounded(t *testing.T) {
	var state picker.TreeSelectState
	var selection string
	node := picker.TreeSelectNode{ID: "initial", Label: "Initial", Selectable: true}
	var registered int
	tt := ui.NewTester(func(c *ui.Context) {
		picker.TreeSelect(c, &selection, &state, []picker.TreeSelectNode{node}, picker.TreeSelectOptions{Label: "Choice"})
		registered = reflect.ValueOf(c).Elem().FieldByName("rt").Elem().FieldByName("refs").Len()
	}, 320, 420)
	warmHandles := 0
	for i := range 12 {
		node.ID, node.Label = fmt.Sprint(i), fmt.Sprintf("Choice %d", i)
		tt.Frame()
		pickerClickRole(t, tt, ui.RolePopUpButton, "Choice")
		treeFocused(t, tt, node.Label)
		tt.Key(0, ui.KeyEscape)
		if i == 0 {
			warmHandles = registered
		}
		if registered > warmHandles {
			t.Fatalf("replacement %d grew the window handle count from %d to %d", i, warmHandles, registered)
		}
	}
}
