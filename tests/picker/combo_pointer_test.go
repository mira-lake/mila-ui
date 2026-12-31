package picker_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMultiSelectPointerAfterConfirmation(t *testing.T) {
	for _, path := range []string{"direct", "stepped", "virtual"} {
		t.Run(path, func(t *testing.T) {
			size := 5
			if path == "virtual" {
				size = 5000
			}
			choices := emptyMultiSelectChoices(size)
			choices[4].Disabled = true
			changes := 0
			h, ids, _ := mountMultiWindow(t, ui.NewSignalFunc(choices, nil), []string{"0", "1"}, multiTestMode{}, 520, 440, picker.MultiSelectOptions{
				SelectOptions: picker.SelectOptions{OnChange: func() { changes++ }},
				Removable:     true,
			})
			pickerClickRole(t, h.Tester, ui.RoleComboBox, "Items")
			from := h.MustAccessByRole(ui.RoleListItem, "Option 2").Bounds.Center()
			h.MoveTo(from)
			h.ClickAt(from)
			assertFocusedOption(t, h, "Option 2")
			to := h.MustAccessByRole(ui.RoleListItem, "Option 3").Bounds.Center()
			if path == "stepped" {
				dy := (to.Y - from.Y) / 4
				h.MoveTo(ui.Point{X: from.X, Y: from.Y + dy})
				h.MoveTo(ui.Point{X: to.X, Y: to.Y - dy})
				assertFocusedOption(t, h, "Option 3")
			}
			h.MoveTo(to)
			assertFocusedOption(t, h, "Option 3")
			if got, want := h.Image().RGBAAt(int(to.X), int(to.Y)), pickerPixel(h.Tokens().Peek().Surface.Hover); got != want {
				t.Errorf("hovered row fill = %v, want %v", got, want)
			}
			if !h.Focused("Items") || !slices.Equal(ids.Peek(), []string{"0", "1", "2"}) || changes != 1 {
				t.Fatalf("hover: editor focus=%t ids=%v changes=%d", h.Focused("Items"), ids.Peek(), changes)
			}
			h.Key(0, ui.KeyEnter)
			if !slices.Equal(ids.Peek(), []string{"0", "1", "2", "3"}) || changes != 2 {
				t.Fatalf("Enter: ids=%v changes=%d", ids.Peek(), changes)
			}
			h.MoveTo(h.MustAccessByRole(ui.RoleListItem, "Option 4").Bounds.Center())
			assertFocusedOption(t, h, "Option 3")
			h.Key(0, ui.KeyEscape)
			pickerClickRole(t, h.Tester, ui.RoleComboBox, "Items")
			assertFocusedOption(t, h, "")
			h.AssertClean()
		})
	}
}

func TestComboPointerMotionWithinRow(t *testing.T) {
	for _, kind := range []string{"Select", "MultiSelect", "SearchSelect"} {
		t.Run(kind, func(t *testing.T) {
			f := newComboSubmitTest(t, kind)
			f.Key(0, ui.KeyDown)
			p := f.MustAccessByRole(ui.RoleListItem, "Beta").Bounds.Center()
			f.MoveTo(p)
			assertFocusedOption(t, f.Harness, "Alpha")
			p.X++
			f.MoveTo(p)
			assertFocusedOption(t, f.Harness, "Beta")
			f.Key(0, ui.KeyUp)
			f.MoveTo(f.MustAccessByRole(ui.RoleListItem, "Beta Plus").Bounds.Center())
			f.HoldModifiers(ui.Shift)
			f.HoldModifiers(0)
			assertFocusedOption(t, f.Harness, "Alpha")
			f.check(t, "", true)
			f.Key(0, ui.KeyEnter)
			f.checkChoice(t, kind, "", "alpha")
		})
	}
}

func TestMultiSelectPointerStationaryOnRefresh(t *testing.T) {
	options := emptyMultiSelectChoices(5000)
	choices := ui.NewSignalFunc(options, nil)
	f := mountNavCombo(t, "MultiSelect", choices)
	pickerClickRole(t, f.Tester, ui.RoleComboBox, "Choice")
	p := f.MustAccessByRole(ui.RoleListItem, "Option 2").Bounds.Center()
	f.MoveTo(f.MustAccessByRole(ui.RoleListItem, "Option 0").Bounds.Center())
	f.MoveTo(f.MustAccessByRole(ui.RoleListItem, "Option 1").Bounds.Center())
	f.MoveTo(p)
	assertFocusedOption(t, f.Harness, "Option 2")

	reordered := slices.Clone(options)
	reordered[2], reordered[3] = reordered[3], reordered[2]
	choices.Set(reordered)
	f.SettleFrames(2)
	f.HoldModifiers(ui.Shift)
	f.HoldModifiers(0)
	assertFocusedOption(t, f.Harness, "Option 2")
	f.Key(0, ui.KeyDown)
	f.Scroll(p, 0, 1200)
	f.SettleFrames(2)
	if row := focusedOption(t, f.Harness); row.Name != "Option 4" || !row.Offscreen {
		t.Fatalf("after scroll: %+v", row)
	}
	f.check(t, "", true)
	f.Key(0, ui.KeyEnter)
	f.check(t, "", true, "4")
	f.AssertClean()
}

func TestMultiSelectPointerAfterFilterAndKeyboardConfirm(t *testing.T) {
	f := newComboSubmitTest(t, "MultiSelect")
	f.Type("plus")
	p := f.MustAccessByRole(ui.RoleListItem, "Beta Plus").Bounds.Center()
	f.Press(p, 0)
	p.X++
	f.Release(p)
	f.check(t, "", true, "plus")
	// Clearing the filter puts Alpha at the release point.
	f.MoveTo(p)
	assertFocusedOption(t, f.Harness, "Beta Plus")
	f.Key(0, ui.KeyUp)
	f.Key(0, ui.KeyEnter)
	f.check(t, "", true, "plus", "beta")
	assertFocusedOption(t, f.Harness, "Beta")
	f.MoveTo(f.MustAccessByRole(ui.RoleListItem, "Beta Plus").Bounds.Center())
	assertFocusedOption(t, f.Harness, "Beta Plus")
}

func TestComboPointerPanelReturnsUnderCursor(t *testing.T) {
	for _, kind := range []string{"Select", "MultiSelect", "SearchSelect"} {
		t.Run(kind, func(t *testing.T) {
			options := emptyMultiSelectChoices(4)
			choices := ui.NewSignalFunc(options, nil)
			f := mountNavCombo(t, kind, choices)
			pickerClickRole(t, f.Tester, ui.RoleComboBox, "Choice")
			outside := f.MustAccessByRole(ui.RoleListItem, "Option 3").Bounds.Center()
			choices.Set(options[:2])
			f.SettleFrames(2)
			if f.MustAccessByRole(ui.RoleList, "Choice").Bounds.Contains(outside) {
				t.Fatal("pointer target still inside shortened panel")
			}
			f.MoveTo(f.MustAccessByRole(ui.RoleListItem, "Option 0").Bounds.Center())
			f.MoveTo(f.MustAccessByRole(ui.RoleListItem, "Option 1").Bounds.Center())
			assertFocusedOption(t, f.Harness, "Option 1")
			f.MoveTo(outside)
			choices.Set(options)
			f.SettleFrames(2)
			if !f.MustAccessByRole(ui.RoleListItem, "Option 3").Bounds.Contains(outside) {
				t.Fatal("expanded panel did not cover the pointer")
			}
			f.HoldModifiers(ui.Shift)
			assertFocusedOption(t, f.Harness, "Option 1")
			f.check(t, "", true)
			f.Key(ui.Shift, ui.KeyEnter)
			f.checkChoice(t, kind, "", "1")
		})
	}
}

func TestComboPointerDragEnd(t *testing.T) {
	for _, tc := range []struct {
		kind   string
		button int
		cancel bool
	}{
		{"Select", 0, false},
		{"SearchSelect", 0, false},
		{"MultiSelect", 1, false},
		{"MultiSelect", 0, true},
	} {
		name := tc.kind
		if tc.cancel {
			name += "/cancel"
		}
		t.Run(name, func(t *testing.T) {
			f := newComboSubmitTest(t, tc.kind)
			a := f.MustAccessByRole(ui.RoleListItem, "Alpha").Bounds.Center()
			b := f.MustAccessByRole(ui.RoleListItem, "Beta").Bounds.Center()
			f.MoveTo(b)
			f.PressButton(a, tc.button, 1)
			assertFocusedOption(t, f.Harness, "Alpha")
			f.MoveTo(b)
			if tc.cancel {
				f.CancelPress()
			} else {
				f.ReleaseButton(b, tc.button)
			}
			f.HoldModifiers(ui.Shift)
			assertFocusedOption(t, f.Harness, "Alpha")
			f.check(t, "", true)
			f.Key(ui.Shift, ui.KeyEnter)
			f.checkChoice(t, tc.kind, "", "alpha")
		})
	}
}

func TestComboPointerFractionalPanelShift(t *testing.T) {
	inset := ui.NewSignal(float32(12))
	value, query := ui.NewSignal(""), ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Dynamic(func() s.Attr {
			return s.Padding(12, inset.Get())
		})).Children(func() {
			picker.Select(value, emptyMultiSelectChoices(2), picker.SelectOptions{
				Label: prop.Str("Choice"), Query: query, PopupWidth: 200,
			})
		})
	}, testkit.WithSize(480, 320))
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choice")
	h.Key(0, ui.KeyDown)
	before := h.MustAccessByRole(ui.RoleList, "Choice").Bounds
	p := h.MustAccessByRole(ui.RoleListItem, "Option 1").Bounds.Center()
	p.X = before.X + 88.1
	h.MoveTo(p)
	inset.Set(20.3)
	h.SettleFrames(2)
	after := h.MustAccessByRole(ui.RoleList, "Choice").Bounds
	if before.X == after.X || !after.Contains(p) {
		t.Fatalf("panel shift from %+v to %+v at %+v", before, after, p)
	}
	// The same window point can round differently relative to the new origin.
	h.HoldModifiers(ui.Shift)
	h.HoldModifiers(0)
	assertFocusedOption(t, h, "Option 0")
	p.X += 0.125
	h.MoveTo(p)
	assertFocusedOption(t, h, "Option 1")
	h.Key(0, ui.KeyEnter)
	if value.Peek() != "1" {
		t.Fatalf("after subpixel move, selection = %q", value.Peek())
	}
}

func TestMultiSelectPointerReentryAndCanceledPress(t *testing.T) {
	f := newComboSubmitTest(t, "MultiSelect")
	a := f.MustAccessByRole(ui.RoleListItem, "Alpha").Bounds.Center()
	b := f.MustAccessByRole(ui.RoleListItem, "Beta").Bounds.Center()
	plus := f.MustAccessByRole(ui.RoleListItem, "Beta Plus").Bounds.Center()
	f.ClickAt(a)
	f.MoveTo(f.MustAccessByRole(ui.RoleComboBox, "Choice").Bounds.Center())
	f.MoveTo(b)
	assertFocusedOption(t, f.Harness, "Alpha")
	b.X++
	f.MoveTo(b)
	assertFocusedOption(t, f.Harness, "Beta")

	for _, button := range []int{0, 1} {
		f.PressButton(b, button, 1)
		f.MoveTo(plus)
		f.Key(0, ui.KeyUp)
		if button == 0 {
			f.CancelPress()
		} else {
			f.ReleaseButton(plus, button)
		}
		f.MoveTo(b)
		assertFocusedOption(t, f.Harness, "Alpha")
		b.X++
		f.MoveTo(b)
		assertFocusedOption(t, f.Harness, "Beta")
		f.check(t, "", true, "alpha")
	}
	f.Press(a, 0)
	f.MoveTo(b)
	f.SetFocused(false)
	f.SetFocused(true)
	f.check(t, "", false, "alpha")
}

func TestMultiSelectRepeatAfterQueryExpansion(t *testing.T) {
	for _, mode := range multiTestModes {
		for _, next := range []string{"double", "independent", "type", "confirm"} {
			t.Run(mode.name+"/"+next, func(t *testing.T) {
				choices := ui.NewSignalFunc(emptyMultiSelectChoices(5), nil)
				h, ids, query := mountMultiWindow(t, choices, []string{"0", "1"}, mode, 520, 440, picker.MultiSelectOptions{})
				pickerClickRole(t, h.Tester, mode.role, "Items")
				h.Type("3")
				point := h.MustAccessByRole(ui.RoleListItem, "Option 3").Bounds.Center()
				h.ClickAt(point)
				if query.Peek() != "" || !slices.Equal(ids.Peek(), []string{"0", "1", "3"}) {
					t.Fatalf("first click: query %q selection %v", query.Peek(), ids.Peek())
				}
				count := 1
				want := []string{"1", "3"}
				switch next {
				case "double":
					h.ClickCount(point, 2)
					if !slices.Equal(ids.Peek(), []string{"0", "1", "3"}) {
						t.Fatalf("repeat toggled another option: %v", ids.Peek())
					}
				case "type":
					h.Type("0")
					count = 2
				case "confirm":
					h.Key(0, ui.KeyDown)
					h.Key(0, ui.KeyEnter)
					count = 2
					want = append(want, "4")
				}
				h.ClickCount(point, count)
				if !slices.Equal(ids.Peek(), want) {
					t.Fatalf("click on Option 0: got %v, want %v", ids.Peek(), want)
				}
			})
		}
	}
}
