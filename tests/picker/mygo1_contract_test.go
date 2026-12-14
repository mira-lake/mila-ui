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

func TestPickerNilTypedNilAndConstantClosures(t *testing.T) {
	var nilChoices *ui.Signal[[]picker.SelectOption]
	var nilSearch *ui.Signal[[]picker.SearchOption]
	var nilTree *ui.Signal[[]picker.TreeSelectNode]
	var nilStr *ui.Signal[string]

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Gap(8)).Children(func() {
			picker.Select(nil, nilChoices, picker.SelectOptions{
				Label:             func() string { return "ConstLabel" },
				Placeholder:       func() string { return "ConstPH" },
				Loading:           func() bool { return false },
				Error:             func() string { return "" },
				Clearable:         true,
				PopupWidth:        240,
				PopupMaxHeight:    200,
				SearchPlaceholder: func() string { return "Search..." },
			})
			picker.MultiSelect(nil, nilChoices, picker.MultiSelectOptions{
				SelectOptions: picker.SelectOptions{
					Label: func() string { return "MultiNil" },
				},
				Removable: true,
			})
			picker.SearchSelect(nil, nilStr, nilSearch, picker.SearchOptions{
				Label:       func() string { return "SearchNil" },
				Placeholder: func() string { return "Find..." },
				EmptyText:   func() string { return "None" },
			})
			picker.TreeSelect(nil, nil, nilTree, picker.TreeSelectOptions{
				Label: func() string { return "TreeNil" },
			})
			picker.TreeMultiSelect(nil, nil, nilTree, picker.TreeMultiSelectOptions{
				TreeSelectOptions: picker.TreeSelectOptions{
					Label: func() string { return "TreeMultiNil" },
				},
				Cascade: true,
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
				Label:     prop.Str("Owned"),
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

func TestPickerReactiveTextAndDisabledUpdates(t *testing.T) {
	selected := ui.NewSignal("")
	labelSig := ui.NewSignal("DynamicLabel")
	phSig := ui.NewSignal("DynamicPH")
	disSig := ui.NewSignal(true)
	h := testkit.New(t, func() {
		picker.Select(selected, pickerChoices(), picker.SelectOptions{
			Label:       labelSig.Get,
			Placeholder: phSig.Get,
		}).Disabled(disSig)
	}, testkit.WithSize(320, 200))

	btn := h.MustAccessByRole(ui.RolePopUpButton, "DynamicLabel")
	if !btn.Disabled || !h.HasText("DynamicPH") {
		t.Fatalf("reactive options did not apply: btn=%+v texts=%v", btn, h.Texts())
	}
	disSig.Set(false)
	labelSig.Set("RenamedLabel")
	phSig.Set("RenamedPH")
	h.Frame()
	btn = h.MustAccessByRole(ui.RolePopUpButton, "RenamedLabel")
	if btn.Disabled || !h.HasText("RenamedPH") {
		t.Fatalf("reactive updates did not apply: btn=%+v texts=%v", btn, h.Texts())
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
					Label: prop.Str("ThemedChoice"),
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
				Label:     prop.Str("Choice"),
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
			SelectOptions: picker.SelectOptions{Label: prop.Str("Tags")},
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

func TestPickerDisabledContractWithAllConstructors(t *testing.T) {
	choices := []picker.SelectOption{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	}
	searchChoices := []picker.SearchOption{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	}
	treeNodes := []picker.TreeSelectNode{
		{ID: "a", Label: "Alpha", Selectable: true},
		{ID: "b", Label: "Beta", Selectable: true},
	}

	kinds := []string{
		"select_native",
		"select_inline_search",
		"select_popup_search",
		"multi_inline",
		"multi_popup_search",
		"search_select",
		"tree_select",
		"tree_multi_select",
	}
	for _, kind := range kinds {
		t.Run(kind, func(t *testing.T) {
			var fires int
			loading := ui.NewSignal(false)

			role := ui.RolePopUpButton
			if kind == "select_inline_search" || kind == "multi_inline" || kind == "search_select" {
				role = ui.RoleComboBox
			}

			testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
				Build: func() ui.Element {
					val := ui.NewSignal("a")
					ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
					q := ui.NewSignal("")
					onChange := func() { fires++ }
					switch kind {
					case "select_native":
						return picker.Select(val, choices, picker.SelectOptions{
							Label:    prop.Str("Field"),
							Loading:  loading.Get,
							OnChange: onChange,
						})
					case "select_inline_search":
						return picker.Select(val, choices, picker.SelectOptions{
							Label:    prop.Str("Field"),
							Query:    q,
							Loading:  loading.Get,
							OnChange: onChange,
						})
					case "select_popup_search":
						return picker.Select(val, choices, picker.SelectOptions{
							Label:       prop.Str("Field"),
							Query:       q,
							PopupSearch: true,
							Loading:     loading.Get,
							OnChange:    onChange,
						})
					case "multi_inline":
						return picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
							SelectOptions: picker.SelectOptions{
								Label:    prop.Str("Field"),
								Query:    q,
								Loading:  loading.Get,
								OnChange: onChange,
							},
						})
					case "multi_popup_search":
						return picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
							SelectOptions: picker.SelectOptions{
								Label:       prop.Str("Field"),
								Query:       q,
								PopupSearch: true,
								Loading:     loading.Get,
								OnChange:    onChange,
							},
						})
					case "search_select":
						return picker.SearchSelect(q, val, searchChoices, picker.SearchOptions{
							Label:   prop.Str("Field"),
							Loading: loading.Get,
							OnSelect: func(id string) {
								val.Set(id)
								fires++
							},
						}).Element
					case "tree_select":
						return picker.TreeSelect(val, nil, treeNodes, picker.TreeSelectOptions{
							Label:    prop.Str("Field"),
							Loading:  loading.Get,
							OnChange: onChange,
						})
					case "tree_multi_select":
						return picker.TreeMultiSelect(ids, nil, treeNodes, picker.TreeMultiSelectOptions{
							TreeSelectOptions: picker.TreeSelectOptions{
								Label:    prop.Str("Field"),
								Loading:  loading.Get,
								OnChange: onChange,
							},
						})
					}
					return ui.Element{}
				},
				ChurnInternal: func(h *testkit.Harness) {
					loading.Set(true)
					h.Frame()
					loading.Set(false)
					h.Frame()
				},
				Trigger: func(h *testkit.Harness) {
					if a, ok := h.AccessByRole(role, "Field"); ok && a.Bounds.W > 0 && a.Bounds.H > 0 {
						h.ClickAt(testkit.AccessCenter(a))
					}
					switch kind {
					case "search_select":
						h.Type("Bet")
						h.Key(0, ui.KeyEnter)
					case "tree_select", "tree_multi_select":
						if row, ok := h.AccessByRole(ui.RoleTreeItem, "Beta"); ok {
							h.ClickAt(testkit.AccessCenter(row))
						}
					default:
						if row, ok := h.AccessByRole(ui.RoleListItem, "Beta"); ok {
							h.ClickAt(testkit.AccessCenter(row))
						}
					}
				},
				Fires: func() int { return fires },
			})
		})
	}
}

func TestPickerCallerRootObserveInputPreserved(t *testing.T) {
	choices := []picker.SelectOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
	searchChoices := []picker.SearchOption{{ID: "a", Label: "Alpha"}}
	treeNodes := []picker.TreeSelectNode{{ID: "a", Label: "Alpha", Selectable: true}}

	for _, kind := range []string{"select", "popup_search", "multi", "search", "tree", "tree_multi"} {
		t.Run(kind, func(t *testing.T) {
			seen := 0
			val := ui.NewSignal("a")
			ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
			q := ui.NewSignal("")
			role := ui.RolePopUpButton
			if kind == "multi" || kind == "search" {
				role = ui.RoleComboBox
			}

			h := testkit.New(t, func() {
				var root ui.Element
				switch kind {
				case "select":
					root = picker.Select(val, choices, picker.SelectOptions{Label: prop.Str("Field")})
				case "popup_search":
					root = picker.Select(val, choices, picker.SelectOptions{Label: prop.Str("Field"), Query: q, PopupSearch: true})
				case "multi":
					root = picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
						SelectOptions: picker.SelectOptions{Label: prop.Str("Field"), Query: q},
					})
				case "search":
					root = picker.SearchSelect(q, val, searchChoices, picker.SearchOptions{Label: prop.Str("Field")}).Element
				case "tree":
					root = picker.TreeSelect(val, nil, treeNodes, picker.TreeSelectOptions{Label: prop.Str("Field")})
				case "tree_multi":
					root = picker.TreeMultiSelect(ids, nil, treeNodes, picker.TreeMultiSelectOptions{
						TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Field")},
					})
				}
				root.ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputPointerDown {
						seen++
					}
				})
			}, testkit.WithSize(360, 260))

			pickerClickRole(t, h.Tester, role, "Field")
			if seen == 0 {
				t.Fatalf("%s clobbered caller root ObserveInput", kind)
			}
		})
	}
}

func TestPickerMidPressDisableReenableDoesNotResurrectClick(t *testing.T) {
	choices := []picker.SelectOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
	val := ui.NewSignal("a")
	ancDis := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16)).KeepFocus().Disabled(ancDis).Children(func() {
			picker.Select(val, choices, picker.SelectOptions{
				Label:     prop.Str("Choice"),
				Clearable: true,
			})
		})
	}, testkit.WithSize(320, 200), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	clearInfo := h.MustAccessByRole(ui.RoleButton, "Clear selection")
	clearPt := testkit.AccessCenter(clearInfo)

	// Press clear -> disable -> frame -> re-enable -> frame -> release must NOT clear selection.
	h.Press(clearPt, 0)
	ancDis.Set(true)
	h.Frame()
	ancDis.Set(false)
	h.Frame()
	h.Release(clearPt)
	h.Frame()

	if val.Peek() != "a" {
		t.Fatalf("mid-press disable/re-enable resurrected Clear click: val=%q, want \"a\"", val.Peek())
	}

	// Subsequent normal click on Clear works cleanly.
	h.ClickAt(clearPt)
	h.Frame()
	if val.Peek() != "" {
		t.Fatalf("normal Clear click after canceled press failed: val=%q, want empty", val.Peek())
	}
}

func TestPickerDragOutReleaseClearsPressedInFrameForOutsideDismiss(t *testing.T) {
	choices := []picker.SelectOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
	val := ui.NewSignal("a")

	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(24), s.Gap(24)).Children(func() {
			picker.Select(val, choices, picker.SelectOptions{Label: prop.Str("Pick")})
			ui.Button("Outside")
		})
	}, testkit.WithSize(360, 260), testkit.WithReduceMotion(true))
	h.Frame()

	trig := h.MustAccessByRole(ui.RolePopUpButton, "Pick")
	outside := h.MustAccessByRole(ui.RoleButton, "Outside")
	trigPt := testkit.AccessCenter(trig)
	outsidePt := testkit.AccessCenter(outside)

	// Press trigger -> drag outside -> release outside.
	h.Press(trigPt, 0)
	h.MoveTo(outsidePt)
	h.Release(outsidePt)
	h.Frame()

	// Trigger keeps focus from the initial press; open via keyboard, then click outside -> popup MUST dismiss.
	h.Key(0, ui.KeyDown)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleListItem, "Beta"); !ok {
		t.Fatal("keyboard Down did not open picker popup")
	}

	h.ClickAt(outsidePt)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleListItem, "Beta"); ok {
		t.Fatal("drag-out release left pressedInFrame stuck true, blocking outside-click dismissal")
	}
}
