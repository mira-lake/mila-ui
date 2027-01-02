package filter_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filter"
)

func TestFilterKeepFocusToolbarPreservesEditor(t *testing.T) {
	cases := []struct {
		name    string
		style   filter.MenuStyle
		trigger ui.AccessRole
		action  string
		chip    bool
	}{
		{name: "click-menu-escape", style: filter.ClickMenu, trigger: ui.RoleButton, action: "escape"},
		{name: "click-menu-choose", style: filter.ClickMenu, trigger: ui.RoleButton, action: "choose"},
		{name: "cascading-menu-escape", style: filter.CascadingMenu, trigger: ui.RoleMenuButton, action: "escape"},
		{name: "cascading-menu-choose", style: filter.CascadingMenu, trigger: ui.RoleMenuButton, action: "choose"},
		{name: "chip-click-menu-escape", style: filter.ClickMenu, trigger: ui.RoleButton, action: "escape", chip: true},
		{name: "chip-click-menu-choose", style: filter.ClickMenu, trigger: ui.RoleButton, action: "choose", chip: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var st filter.State
			var initConds []filter.Condition
			if tc.chip {
				initConds = editConditions()
			}
			conds := ui.NewSignalFunc(initConds, nil)
			editorText := ui.NewSignal("")
			changes := 0

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
					ui.TextInput(editorText).Label("Editor").Style(s.Width(280), s.Height(36))
					ui.Row().KeepFocus().Style(s.Width(s.Fill)).Children(func() {
						filter.Editor(&st, conds, fields(), filter.Options{
							MenuStyle: tc.style,
							OnChange: func(next []filter.Condition) {
								changes++
								conds.Set(next)
							},
						})
					})
				})
			}, testkit.WithSize(960, 560), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			editor := h.MustAccessByRole(ui.RoleTextField, "Editor")
			h.ClickAt(editor.Bounds.Center())
			h.Type("hi")
			h.Frame()
			if !h.MustAccessByRole(ui.RoleTextField, "Editor").Focused {
				t.Fatal("editor did not receive initial focus")
			}

			if tc.chip {
				click(t, h.Tester, ui.RoleButton, statusChip)
			} else {
				click(t, h.Tester, tc.trigger, "Add filter")
			}
			h.SettleFrames(2)
			if !st.Open() {
				t.Fatal("filter menu did not open")
			}

			switch tc.action {
			case "escape":
				h.Key(0, ui.KeyEscape)
			case "choose":
				if tc.chip {
					click(t, h.Tester, ui.RoleMenuItemRadio, "Idle")
				} else if tc.style == filter.ClickMenu {
					click(t, h.Tester, ui.RoleMenuItem, "Run status")
					click(t, h.Tester, ui.RoleMenuItemRadio, "Running")
				} else {
					fieldItem := access(t, h.Tester, ui.RoleMenuItem, "Run status")
					h.MoveTo(fieldItem.Bounds.Center())
					h.SettleFrames(2)
					opt := access(t, h.Tester, ui.RoleMenuItemRadio, "Running")
					h.ClickAt(opt.Bounds.Center())
				}
			}
			h.SettleFrames(2)

			if st.Open() {
				t.Fatal("filter menu remained open")
			}
			if tc.action == "choose" && changes != 1 {
				t.Fatalf("changes = %d, want 1", changes)
			}
			ed := h.MustAccessByRole(ui.RoleTextField, "Editor")
			if !ed.Focused || h.Focused("Add filter") || h.Focused("Run status · Idle") || h.Focused(statusChip) {
				t.Fatalf("KeepFocus toolbar %s stole editor focus: editorFocused=%t addFocused=%t",
					tc.name, ed.Focused, h.Focused("Add filter"))
			}
			h.Type("!")
			h.Frame()
			if editorText.Peek() != "hi!" {
				t.Fatalf("editor text after close = %q, want %q", editorText.Peek(), "hi!")
			}
		})
	}
}

func TestFilterExternalButtonFocusEscapeDoesNotStealFocus(t *testing.T) {
	cases := []struct {
		name    string
		style   filter.MenuStyle
		trigger ui.AccessRole
		chip    bool
	}{
		{name: "click-menu-add", style: filter.ClickMenu, trigger: ui.RoleButton},
		{name: "click-menu-chip", style: filter.ClickMenu, trigger: ui.RoleButton, chip: true},
		{name: "cascading-menu-add", style: filter.CascadingMenu, trigger: ui.RoleMenuButton},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var st filter.State
			var initConds []filter.Condition
			if tc.chip {
				initConds = editConditions()
			}
			conds := ui.NewSignalFunc(initConds, nil)
			var outside ui.Element

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
					filter.Editor(&st, conds, fields(), filter.Options{
						MenuStyle: tc.style,
						OnChange:  func(next []filter.Condition) { conds.Set(next) },
					})
					outside = ui.Button("Outside").Style(s.Width(140), s.Height(32))
				})
			}, testkit.WithSize(960, 560), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			if tc.chip {
				click(t, h.Tester, ui.RoleButton, statusChip)
			} else {
				click(t, h.Tester, tc.trigger, "Add filter")
			}
			h.SettleFrames(2)
			if !st.Open() {
				t.Fatal("filter menu did not open")
			}

			outside.Focus()
			h.Frame()
			if !h.Focused("Outside") {
				t.Fatal("Outside did not receive focus")
			}

			h.Key(0, ui.KeyEscape)
			h.SettleFrames(2)

			if st.Open() {
				t.Fatal("Escape did not close filter menu")
			}
			if !h.Focused("Outside") || h.Focused("Add filter") || h.Focused(statusChip) {
				t.Fatalf("Escape while focus was on Outside stole focus: outsideFocused=%t addFocused=%t",
					h.Focused("Outside"), h.Focused("Add filter"))
			}
		})
	}
}

func TestFilterNormalReturnFocusAndOnChangeHostFocus(t *testing.T) {
	cases := []struct {
		name      string
		style     filter.MenuStyle
		trigger   ui.AccessRole
		action    string
		hostFocus bool
	}{
		{name: "click-menu-escape", style: filter.ClickMenu, trigger: ui.RoleButton, action: "escape"},
		{name: "click-menu-choose", style: filter.ClickMenu, trigger: ui.RoleButton, action: "choose"},
		{name: "click-menu-choose-dest-focus", style: filter.ClickMenu, trigger: ui.RoleButton, action: "choose", hostFocus: true},
		{name: "cascading-menu-escape", style: filter.CascadingMenu, trigger: ui.RoleMenuButton, action: "escape"},
		{name: "cascading-menu-choose", style: filter.CascadingMenu, trigger: ui.RoleMenuButton, action: "choose"},
		{name: "cascading-menu-choose-dest-focus", style: filter.CascadingMenu, trigger: ui.RoleMenuButton, action: "choose", hostFocus: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var st filter.State
			conds := ui.NewSignalFunc([]filter.Condition(nil), nil)
			var dest ui.Element
			changes := 0

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
					filter.Editor(&st, conds, fields(), filter.Options{
						MenuStyle: tc.style,
						OnChange: func(next []filter.Condition) {
							changes++
							conds.Set(next)
							if tc.hostFocus && dest.Valid() {
								dest.Focus()
							}
						},
					})
					dest = ui.Button("Destination").Style(s.Width(140), s.Height(32))
				})
			}, testkit.WithSize(960, 560), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			click(t, h.Tester, tc.trigger, "Add filter")
			h.SettleFrames(2)
			if !st.Open() {
				t.Fatal("filter menu did not open")
			}

			if tc.action == "escape" {
				h.Key(0, ui.KeyEscape)
			} else if tc.style == filter.ClickMenu {
				click(t, h.Tester, ui.RoleMenuItem, "Run status")
				click(t, h.Tester, ui.RoleMenuItemRadio, "Running")
			} else {
				fieldItem := access(t, h.Tester, ui.RoleMenuItem, "Run status")
				h.MoveTo(fieldItem.Bounds.Center())
				h.SettleFrames(2)
				opt := access(t, h.Tester, ui.RoleMenuItemRadio, "Running")
				h.ClickAt(opt.Bounds.Center())
			}
			h.SettleFrames(2)

			if st.Open() {
				t.Fatal("filter menu stayed open")
			}
			if tc.hostFocus {
				if changes != 1 || !h.Focused("Destination") || h.Focused("Add filter") {
					t.Fatalf("OnChange dest.Focus() clobbered: changes=%d destFocused=%t addFocused=%t",
						changes, h.Focused("Destination"), h.Focused("Add filter"))
				}
				return
			}
			if !h.Focused("Add filter") {
				t.Fatalf("normal %s did not return focus to Add filter", tc.name)
			}
		})
	}
}
