package picker_test

import (
	"bytes"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPickerTriggerCaptureAndAvailability(t *testing.T) {
	for _, kind := range []string{"single", "popup", "chips", "tree"} {
		t.Run(kind, func(t *testing.T) {
			selected := ui.NewSignal("a")
			ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
			disabled := ui.NewSignal(false)
			label := ui.NewSignal("Choice")
			popup := ui.PopupListBox
			changes := 0
			changed := func() { changes++ }
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(340), s.Gap(10)).Disabled(disabled).Children(func() {
					picker.Select(ui.NewSignal(""), pickerChoices(), picker.SelectOptions{Label: prop.Str("Other")})
					o := picker.SelectOptions{Label: label.Get, Clearable: true, OnChange: changed}
					switch kind {
					case "single":
						picker.Select(selected, pickerChoices(), o)
					case "popup":
						o.Query, o.PopupSearch = ui.NewSignal(""), true
						picker.Select(selected, pickerChoices(), o)
					case "chips":
						o.Query, o.PopupSearch = ui.NewSignal(""), true
						picker.MultiSelect(ids, pickerChoices(), picker.MultiSelectOptions{SelectOptions: o, Removable: true})
					case "tree":
						popup = ui.PopupTree
						picker.TreeSelect(selected, nil, treeChoices(), picker.TreeSelectOptions{
							Label: label.Get, Clearable: true, OnChange: changed,
						})
					}
				})
			}, testkit.WithSize(380, 440))
			label.Set("Renamed")
			h.Frame()
			trigger := func() ui.AccessInfo { return h.MustAccessByRole(ui.RolePopUpButton, "Renamed") }
			if a := trigger(); !a.Focusable || a.HasPopup != popup || a.Bounds.W <= 0 || a.Bounds.H != 34 {
				t.Fatalf("unexpected trigger: %+v", a)
			}
			other := pickerCenter(h.MustAccessByRole(ui.RolePopUpButton, "Other").Bounds)
			for _, target := range []ui.Rect{
				trigger().Bounds,
				h.MustAccessByRole(ui.RoleButton, "清空选择").Bounds,
				h.MustAccessByRole(ui.RoleButton, "展开或收起选项").Bounds,
			} {
				pt := pickerCenter(target)
				for _, button := range []int{1, 2} {
					h.PressButton(other, 0, 1)
					h.PressButton(pt, button, 1)
					h.ReleaseButton(pt, 0)
					h.ReleaseButton(pt, button)
					if trigger().Expanded || changes != 0 || selected.Peek() != "a" || !slices.Equal(ids.Peek(), []string{"a"}) {
						t.Fatalf("button %d stole capture at %v", button, pt)
					}
				}
				h.PressButton(pt, 0, 1)
				disabled.Set(true)
				h.ReleaseButton(pt, 0)
				if a := trigger(); !a.Disabled || a.Expanded || changes != 0 {
					t.Fatalf("disabled release at %v: %+v, changes=%d", pt, a, changes)
				}
				disabled.Set(false)
				h.Frame()
			}
			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Renamed")
			if !trigger().Expanded {
				t.Fatal("subsequent primary click did not open the picker")
			}
			h.Key(0, ui.KeyEscape)
			if trigger().Expanded || changes != 0 {
				t.Fatal("escape failed to dismiss without committing")
			}
		})
	}
}

func TestPickerTriggerFocusSurvivesThemeRoundTrip(t *testing.T) {
	light := theme.Resolve(theme.AppearanceLight, false).Native
	current := ui.NewSignal(light)
	h := testkit.New(t, func() {
		ui.Themed(current).Children(func() {
			ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
				picker.Select(ui.NewSignal("c"), pickerChoices(), picker.SelectOptions{
					Label: prop.Str("Choice"), Clearable: true,
				})
			})
		})
	}, testkit.WithSize(320, 100))
	h.Key(0, ui.KeyTab)
	h.SettleFrames(3)
	before := bytes.Clone(h.Image().Pix)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack, theme.AppearanceLight} {
		current.Set(theme.Resolve(mode, false).Native)
		h.SettleFrames(3)
	}
	if !h.MustAccessByRole(ui.RolePopUpButton, "Choice").Focused || !bytes.Equal(before, h.Image().Pix) {
		t.Fatal("keyboard focus or the field outline changed after returning to the initial theme")
	}
}
