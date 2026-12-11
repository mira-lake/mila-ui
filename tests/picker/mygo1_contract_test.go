package picker_test

import (
	"bytes"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPickerNilTypedNilAndConstantClosures(t *testing.T) {
	var nilChoices *ui.Signal[[]picker.SelectOption]
	var nilSearch *ui.Signal[[]picker.SearchOption]
	var nilTree *ui.Signal[[]picker.TreeSelectNode]
	var nilStr *ui.Signal[string]

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Gap(8)).Children(func() {
			picker.Select(nil, nilChoices, picker.SelectOptions{
				Label:                 "Static",
				LabelFunc:             func() string { return "ConstLabel" },
				Placeholder:           "StaticPH",
				PlaceholderFunc:       func() string { return "ConstPH" },
				DisabledFunc:          func() bool { return false },
				LoadingFunc:           func() bool { return false },
				ErrorFunc:             func() string { return "" },
				ClearableFunc:         func() bool { return true },
				PopupWidthFunc:        func() float32 { return 240 },
				PopupMaxHeightFunc:    func() float32 { return 200 },
				ReduceMotionFunc:      func() bool { return true },
				SearchPlaceholderFunc: func() string { return "Search..." },
			})
			picker.MultiSelect(nil, nilChoices, picker.MultiSelectOptions{
				SelectOptions: picker.SelectOptions{
					LabelFunc: func() string { return "MultiNil" },
				},
				RemovableFunc: func() bool { return true },
			})
			picker.SearchSelect(nil, nilStr, nilSearch, picker.SearchOptions{
				LabelFunc:       func() string { return "SearchNil" },
				PlaceholderFunc: func() string { return "Find..." },
				EmptyTextFunc:   func() string { return "None" },
			})
			picker.TreeSelect(nil, nil, nilTree, picker.TreeSelectOptions{
				LabelFunc: func() string { return "TreeNil" },
			})
			picker.TreeMultiSelect(nil, nil, nilTree, picker.TreeMultiSelectOptions{
				TreeSelectOptions: picker.TreeSelectOptions{
					LabelFunc: func() string { return "TreeMultiNil" },
				},
				CascadeFunc: func() bool { return true },
			})
		})
	}, testkit.WithSize(360, 420))

	if btn := h.MustAccessByRole(ui.RolePopUpButton, "ConstLabel"); !btn.Disabled {
		t.Fatalf("nil selected Select should render disabled: %+v", btn)
	}
	if cb := h.MustAccessByRole(ui.RoleComboBox, "MultiNil"); !cb.Disabled {
		t.Fatalf("nil selected MultiSelect should render disabled: %+v", cb)
	}
	if cb := h.MustAccessByRole(ui.RoleComboBox, "SearchNil"); !cb.Disabled {
		t.Fatalf("nil query SearchSelect should render disabled: %+v", cb)
	}
	if btn := h.MustAccessByRole(ui.RolePopUpButton, "TreeNil"); !btn.Disabled {
		t.Fatalf("nil selected TreeSelect should render disabled: %+v", btn)
	}
	if btn := h.MustAccessByRole(ui.RolePopUpButton, "TreeMultiNil"); !btn.Disabled {
		t.Fatalf("nil selected TreeMultiSelect should render disabled: %+v", btn)
	}
	h.AssertClean()
}

func TestPickerCallerDisabledOwnershipPreserved(t *testing.T) {
	selected := ui.NewSignal("a")
	callerDis := ui.NewSignal(true)
	changes := 0

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280)).Children(func() {
			picker.Select(selected, pickerChoices(), picker.SelectOptions{
				Label:     "Owned",
				Clearable: true,
				OnChange:  func() { changes++ },
			}).Disabled(callerDis)
		})
	}, testkit.WithSize(320, 240))

	btn := h.MustAccessByRole(ui.RolePopUpButton, "Owned")
	if !btn.Disabled {
		t.Fatalf("caller-chained Disabled(true) was overwritten: %+v", btn)
	}
	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Owned")
	if btn := h.MustAccessByRole(ui.RolePopUpButton, "Owned"); btn.Expanded {
		t.Fatal("disabled picker opened")
	}

	callerDis.Set(false)
	h.Frame()
	btn = h.MustAccessByRole(ui.RolePopUpButton, "Owned")
	if btn.Disabled {
		t.Fatalf("caller-chained Disabled(false) did not re-enable: %+v", btn)
	}
	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Owned")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "b" || changes != 1 {
		t.Fatalf("re-enabled picker failed to confirm: selected=%q changes=%d", selected.Peek(), changes)
	}
}

func TestPickerFuncPrecedenceOverStaticFields(t *testing.T) {
	selected := ui.NewSignal("")
	labelSig := ui.NewSignal("DynamicLabel")
	phSig := ui.NewSignal("DynamicPH")
	disSig := ui.NewSignal(true)
	h := testkit.New(t, func() {
		picker.Select(selected, pickerChoices(), picker.SelectOptions{
			Label:           "StaticLabel",
			LabelFunc:       labelSig.Get,
			Placeholder:     "StaticPH",
			PlaceholderFunc: phSig.Get,
			Disabled:        false,
			DisabledFunc:    disSig.Get,
		})
	}, testkit.WithSize(320, 200))

	btn := h.MustAccessByRole(ui.RolePopUpButton, "DynamicLabel")
	if !btn.Disabled || !h.HasText("DynamicPH") {
		t.Fatalf("*Func did not override static fields: btn=%+v texts=%v", btn, h.Texts())
	}
	disSig.Set(false)
	labelSig.Set("RenamedLabel")
	phSig.Set("RenamedPH")
	h.Frame()
	btn = h.MustAccessByRole(ui.RolePopUpButton, "RenamedLabel")
	if btn.Disabled || !h.HasText("RenamedPH") {
		t.Fatalf("reactive *Func updates did not apply: btn=%+v texts=%v", btn, h.Texts())
	}
}

func TestPickerDynamicThemedSubtreeUpdatesPaint(t *testing.T) {
	selected := ui.NewSignal("a")
	light := theme.Resolve(theme.AppearanceLight, false).Native
	dark := theme.Resolve(theme.AppearanceDark, false).Native
	curTheme := ui.NewSignal(light)

	h := testkit.New(t, func() {
		ui.Themed(curTheme).Children(func() {
			ui.Column().Style(s.Width(280), s.Padding(12)).Children(func() {
				picker.Select(selected, pickerChoices(), picker.SelectOptions{
					Label: "ThemedChoice",
				})
			})
		})
	}, testkit.WithSize(320, 160), testkit.WithMode(theme.AppearanceLight))

	h.Frame()
	before := bytes.Clone(h.Image().Pix)
	curTheme.Set(dark)
	h.Frame()
	h.Frame()
	if bytes.Equal(before, h.Image().Pix) {
		t.Fatal("dynamic ui.Themed(signal) switch did not repaint picker")
	}
}

func TestPickerSecondaryPressDoesNotTriggerClear(t *testing.T) {
	selected := ui.NewSignal("a")
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280)).Children(func() {
			picker.Select(selected, pickerChoices(), picker.SelectOptions{
				Label:     "Choice",
				Clearable: true,
				OnChange:  func() { changes++ },
			})
		})
	}, testkit.WithSize(320, 160))

	clearBtn := h.MustAccessByRole(ui.RoleButton, "清空选择")
	p := ui.Point{X: clearBtn.Bounds.X + clearBtn.Bounds.W/2, Y: clearBtn.Bounds.Y + clearBtn.Bounds.H/2}
	h.PressButton(p, 1, 1)
	h.ReleaseButton(p, 0)
	if selected.Peek() != "a" || changes != 0 {
		t.Fatalf("secondary press + primary release cleared value: selected=%q changes=%d", selected.Peek(), changes)
	}
	// Subsequent normal click still works cleanly (no poisoned guard).
	h.MustClick("清空选择")
	if selected.Peek() != "" || changes != 1 {
		t.Fatalf("normal click after guarded release failed: selected=%q changes=%d", selected.Peek(), changes)
	}
}

func TestPickerMultiSelectInPlaceSliceMutationPropagates(t *testing.T) {
	backing := []picker.SelectOption{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	}
	choicesSig := ui.NewSignalFunc(backing, nil)
	ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
	h := testkit.New(t, func() {
		picker.MultiSelect(ids, choicesSig, picker.MultiSelectOptions{
			SelectOptions: picker.SelectOptions{Label: "Tags"},
			Removable:     true,
		})
	}, testkit.WithSize(360, 240))

	if !h.HasText("Alpha") {
		t.Fatal("initial label missing")
	}
	backing[0].Label = "Alpha Renamed"
	choicesSig.Set(backing)
	h.Frame()
	if !h.HasText("Alpha Renamed") {
		t.Fatalf("in-place slice mutation did not propagate: %v", h.Texts())
	}
}
