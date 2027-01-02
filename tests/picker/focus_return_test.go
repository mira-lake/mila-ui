package picker_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
)

type popupPickerKind struct {
	name  string
	multi bool
	tree  bool
}

var allPopupPickerKinds = []popupPickerKind{
	{name: "select-native"},
	{name: "select-popup-search"},
	{name: "multiselect-popup-search", multi: true},
	{name: "tree-select", tree: true},
	{name: "tree-multiselect", multi: true, tree: true},
}

func focusReturnFlatChoices() []picker.SelectOption {
	return []picker.SelectOption{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
	}
}

func focusReturnTreeNodes() []picker.TreeSelectNode {
	return []picker.TreeSelectNode{
		{ID: "a", Label: "Alpha", Selectable: true},
		{ID: "b", Label: "Beta", Selectable: true},
		{ID: "c", Label: "Gamma", Selectable: true},
	}
}

func mountPopupPickerKind(kind popupPickerKind, label string, onChange func()) {
	choices := focusReturnFlatChoices()
	nodes := focusReturnTreeNodes()
	switch kind.name {
	case "select-native":
		sel := ui.NewSignal("a")
		picker.Select(sel, choices, picker.SelectOptions{
			Label:    prop.Str(label),
			OnChange: onChange,
		})
	case "select-popup-search":
		sel := ui.NewSignal("a")
		query := ui.NewSignal("")
		picker.Select(sel, choices, picker.SelectOptions{
			Label:             prop.Str(label),
			Query:             query,
			PopupSearch:       true,
			SearchPlaceholder: prop.Str("Filter"),
			OnChange:          onChange,
		})
	case "multiselect-popup-search":
		ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
		query := ui.NewSignal("")
		picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
			SelectOptions: picker.SelectOptions{
				Label:             prop.Str(label),
				Query:             query,
				PopupSearch:       true,
				SearchPlaceholder: prop.Str("Filter"),
				OnChange:          onChange,
			},
		})
	case "tree-select":
		sel := ui.NewSignal("a")
		var st picker.TreeSelectState
		picker.TreeSelect(sel, &st, nodes, picker.TreeSelectOptions{
			Label:    prop.Str(label),
			OnChange: onChange,
		})
	case "tree-multiselect":
		ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
		var st picker.TreeSelectState
		picker.TreeMultiSelect(ids, &st, nodes, picker.TreeMultiSelectOptions{
			TreeSelectOptions: picker.TreeSelectOptions{
				Label:    prop.Str(label),
				OnChange: onChange,
			},
		})
	}
}

func assertPopupOpen(t *testing.T, h *testkit.Harness, label string, want bool) {
	t.Helper()
	trig := h.MustAccessByRole(ui.RolePopUpButton, label)
	if trig.Expanded != want {
		t.Fatalf("%s expanded = %t, want %t", label, trig.Expanded, want)
	}
}

func confirmSecondOption(t *testing.T, h *testkit.Harness, kind popupPickerKind) {
	t.Helper()
	role := ui.RoleListItem
	if kind.tree {
		role = ui.RoleTreeItem
	}
	opt := h.MustAccessByRole(role, "Beta")
	h.ClickAt(opt.Bounds.Center())
	h.SettleFrames(2)
}

func tapTrigger(t *testing.T, h *testkit.Harness, label string) {
	t.Helper()
	p := h.MustAccessByRole(ui.RolePopUpButton, label).Bounds.Center()
	h.FingerDown(p)
	h.FingerUp(p)
	h.SettleFrames(2)
}

func TestKeepFocusToolbarPopupPickersReturnFocusToEditor(t *testing.T) {
	modes := []string{"escape", "select-or-toggle", "reclick-trigger", "touch-tap"}
	for _, kind := range allPopupPickerKinds {
		for _, mode := range modes {
			t.Run(kind.name+"/"+mode, func(t *testing.T) {
				editorText := ui.NewSignal("")
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
						ui.TextInput(editorText).Label("Editor").Style(s.Width(280), s.Height(36))
						ui.Row().KeepFocus().Style(s.Width(280), s.Gap(8)).Children(func() {
							mountPopupPickerKind(kind, "Picker", nil)
						})
					})
				}, testkit.WithSize(460, 420), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				editor := h.MustAccessByRole(ui.RoleTextField, "Editor")
				h.ClickAt(editor.Bounds.Center())
				h.Type("hi")
				h.Frame()
				if !h.MustAccessByRole(ui.RoleTextField, "Editor").Focused {
					t.Fatal("editor did not receive initial focus")
				}

				if mode == "touch-tap" {
					tapTrigger(t, h, "Picker")
				} else {
					pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Picker")
					h.SettleFrames(2)
				}
				assertPopupOpen(t, h, "Picker", true)

				switch mode {
				case "escape", "touch-tap":
					h.Key(0, ui.KeyEscape)
					h.SettleFrames(2)
				case "select-or-toggle":
					confirmSecondOption(t, h, kind)
					if kind.multi {
						pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Picker")
						h.SettleFrames(2)
					}
				case "reclick-trigger":
					pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Picker")
					h.SettleFrames(2)
				}

				assertPopupOpen(t, h, "Picker", false)
				ed := h.MustAccessByRole(ui.RoleTextField, "Editor")
				trig := h.MustAccessByRole(ui.RolePopUpButton, "Picker")
				if !ed.Focused || trig.Focused {
					t.Fatalf("KeepFocus toolbar picker stole focus from editor: editorFocused=%t triggerFocused=%t", ed.Focused, trig.Focused)
				}
				h.Type("!")
				h.Frame()
				if editorText.Peek() != "hi!" {
					t.Fatalf("editor could not continue typing after picker close: got %q, want %q", editorText.Peek(), "hi!")
				}
			})
		}
	}
}

func TestNormalPopupPickersReturnFocusToTrigger(t *testing.T) {
	modes := []string{"mouse-click-esc", "mouse-click-confirm", "touch-tap", "keyboard-enter", "keyboard-space"}
	for _, kind := range allPopupPickerKinds {
		for _, mode := range modes {
			t.Run(kind.name+"/"+mode, func(t *testing.T) {
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
						ui.Button("Before").Style(s.Width(120), s.Height(32))
						ui.Box().Style(s.Width(280)).Children(func() {
							mountPopupPickerKind(kind, "Picker", nil)
						})
						ui.Button("After").Style(s.Width(120), s.Height(32))
					})
				}, testkit.WithSize(460, 420), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				switch mode {
				case "mouse-click-esc":
					pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Picker")
					h.SettleFrames(2)
					assertPopupOpen(t, h, "Picker", true)
					h.Key(0, ui.KeyEscape)
					h.SettleFrames(2)
				case "mouse-click-confirm":
					pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Picker")
					h.SettleFrames(2)
					assertPopupOpen(t, h, "Picker", true)
					confirmSecondOption(t, h, kind)
					if kind.multi {
						pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Picker")
						h.SettleFrames(2)
					}
				case "touch-tap":
					tapTrigger(t, h, "Picker")
					assertPopupOpen(t, h, "Picker", true)
					h.Key(0, ui.KeyEscape)
					h.SettleFrames(2)
				case "keyboard-enter":
					h.Key(0, ui.KeyTab)
					h.Key(0, ui.KeyTab)
					if !h.MustAccessByRole(ui.RolePopUpButton, "Picker").Focused {
						t.Fatal("Tab did not reach Picker trigger")
					}
					h.Key(0, ui.KeyEnter)
					h.SettleFrames(2)
					assertPopupOpen(t, h, "Picker", true)
					h.Key(0, ui.KeyEscape)
					h.SettleFrames(2)
				case "keyboard-space":
					h.Key(0, ui.KeyTab)
					h.Key(0, ui.KeyTab)
					if !h.MustAccessByRole(ui.RolePopUpButton, "Picker").Focused {
						t.Fatal("Tab did not reach Picker trigger")
					}
					h.Key(0, ui.KeySpace)
					h.SettleFrames(2)
					assertPopupOpen(t, h, "Picker", true)
					h.Key(0, ui.KeyEscape)
					h.SettleFrames(2)
				}

				assertPopupOpen(t, h, "Picker", false)
				if !h.MustAccessByRole(ui.RolePopUpButton, "Picker").Focused {
					t.Fatalf("close did not return focus to trigger (beforeFocused=%t afterFocused=%t)",
						h.Focused("Before"), h.Focused("After"))
				}
			})
		}
	}
}

func TestKeepFocusToolbarUnfocusedWindowFallsBackToTrigger(t *testing.T) {
	for _, kind := range allPopupPickerKinds {
		for _, mode := range []string{"mouse-click", "touch-tap"} {
			t.Run(kind.name+"/"+mode, func(t *testing.T) {
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
						ui.Row().KeepFocus().Style(s.Width(280)).Children(func() {
							mountPopupPickerKind(kind, "Picker", nil)
						})
					})
				}, testkit.WithSize(460, 420), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				if mode == "touch-tap" {
					tapTrigger(t, h, "Picker")
				} else {
					pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Picker")
					h.SettleFrames(2)
				}
				assertPopupOpen(t, h, "Picker", true)
				h.Key(0, ui.KeyEscape)
				h.SettleFrames(2)

				assertPopupOpen(t, h, "Picker", false)
				if !h.MustAccessByRole(ui.RolePopUpButton, "Picker").Focused {
					t.Fatal("KeepFocus picker in unfocused window dropped focus to nil instead of falling back to trigger")
				}
			})
		}
	}
}

func TestPickerCallbackHostFocusAndDialogPreserved(t *testing.T) {
	singleKinds := []popupPickerKind{
		{name: "select-native"},
		{name: "select-popup-search"},
		{name: "tree-select", tree: true},
	}

	for _, kind := range singleKinds {
		t.Run(kind.name+"/host-focus", func(t *testing.T) {
			var dest ui.Element
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
					ui.Box().Style(s.Width(280)).Children(func() {
						mountPopupPickerKind(kind, "Picker", func() {
							if dest.Valid() {
								dest.Focus()
							}
						})
					})
					dest = ui.Button("Destination").Style(s.Width(140), s.Height(32))
				})
			}, testkit.WithSize(460, 420), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Picker")
			h.SettleFrames(2)
			confirmSecondOption(t, h, kind)

			if !h.Focused("Destination") {
				t.Fatalf("OnChange dest.Focus() was clobbered (triggerFocused=%t)", h.MustAccessByRole(ui.RolePopUpButton, "Picker").Focused)
			}
		})

		t.Run(kind.name+"/open-dialog", func(t *testing.T) {
			dlgOpen := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
					ui.Box().Style(s.Width(280)).Children(func() {
						mountPopupPickerKind(kind, "Picker", func() {
							dlgOpen.Set(true)
						})
					})
					surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Confirm")}, func() {
						ui.Button("DialogAction").OnClick(func() { dlgOpen.Set(false) }).Focus()
					}, nil, nil)
				})
			}, testkit.WithSize(460, 420), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Picker")
			h.SettleFrames(2)
			confirmSecondOption(t, h, kind)

			if !dlgOpen.Peek() || !h.Focused("DialogAction") {
				t.Fatalf("OnChange dialog did not open with focus: open=%t dialogBtnFocused=%t",
					dlgOpen.Peek(), h.Focused("DialogAction"))
			}
			h.Key(0, ui.KeyEscape)
			h.SettleFrames(2)
			if dlgOpen.Peek() {
				t.Fatal("Escape did not close dialog")
			}
			if !h.MustAccessByRole(ui.RolePopUpButton, "Picker").Focused {
				t.Fatal("closing dialog opened from OnChange did not return focus to trigger")
			}
		})

		t.Run(kind.name+"/keepfocus-open-dialog", func(t *testing.T) {
			editorText := ui.NewSignal("")
			dlgOpen := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
					ui.TextInput(editorText).Label("Editor").Style(s.Width(280), s.Height(36))
					ui.Row().KeepFocus().Style(s.Width(280)).Children(func() {
						mountPopupPickerKind(kind, "Picker", func() {
							dlgOpen.Set(true)
						})
					})
					surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Confirm")}, func() {
						ui.Button("DialogAction").OnClick(func() { dlgOpen.Set(false) }).Focus()
					}, nil, nil)
				})
			}, testkit.WithSize(460, 420), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			editor := h.MustAccessByRole(ui.RoleTextField, "Editor")
			h.ClickAt(editor.Bounds.Center())
			h.Frame()

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Picker")
			h.SettleFrames(2)
			confirmSecondOption(t, h, kind)

			if !dlgOpen.Peek() || !h.Focused("DialogAction") {
				t.Fatalf("KeepFocus OnChange dialog did not open with focus: open=%t dialogBtnFocused=%t",
					dlgOpen.Peek(), h.Focused("DialogAction"))
			}
			h.Key(0, ui.KeyEscape)
			h.SettleFrames(2)
			if dlgOpen.Peek() {
				t.Fatal("Escape did not close dialog")
			}
			if !h.MustAccessByRole(ui.RoleTextField, "Editor").Focused {
				t.Fatal("closing dialog opened from KeepFocus OnChange did not return focus to editor")
			}
		})
	}

	t.Run("search-select/host-focus", func(t *testing.T) {
		query := ui.NewSignal("")
		var dest ui.Element
		choices := []picker.SearchOption{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				ui.Box().Style(s.Width(280)).Children(func() {
					picker.SearchSelect(query, "", choices, picker.SearchOptions{
						Label: prop.Str("Search"),
						OnSelect: func(string) {
							if dest.Valid() {
								dest.Focus()
							}
						},
					})
				})
				dest = ui.Button("Destination").Style(s.Width(140), s.Height(32))
			})
		}, testkit.WithSize(460, 420), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Search")
		h.SettleFrames(2)
		opt := h.MustAccessByRole(ui.RoleListItem, "Beta")
		h.ClickAt(opt.Bounds.Center())
		h.SettleFrames(2)
		if !h.Focused("Destination") {
			t.Fatal("OnSelect dest.Focus() was clobbered")
		}
	})

	t.Run("search-select/open-dialog", func(t *testing.T) {
		query := ui.NewSignal("")
		dlgOpen := ui.NewSignal(false)
		choices := []picker.SearchOption{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				ui.Box().Style(s.Width(280)).Children(func() {
					picker.SearchSelect(query, "", choices, picker.SearchOptions{
						Label:    prop.Str("Search"),
						OnSelect: func(string) { dlgOpen.Set(true) },
					})
				})
				surface.Dialog(dlgOpen, surface.DialogOptions{Title: prop.Str("Confirm")}, func() {
					ui.Button("DialogAction").OnClick(func() { dlgOpen.Set(false) }).Focus()
				}, nil, nil)
			})
		}, testkit.WithSize(460, 420), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Search")
		h.SettleFrames(2)
		opt := h.MustAccessByRole(ui.RoleListItem, "Beta")
		h.ClickAt(opt.Bounds.Center())
		h.SettleFrames(2)
		if !dlgOpen.Peek() || !h.Focused("DialogAction") {
			t.Fatalf("OnSelect dialog did not open with focus: open=%t dialogBtnFocused=%t", dlgOpen.Peek(), h.Focused("DialogAction"))
		}
		h.Key(0, ui.KeyEscape)
		h.SettleFrames(2)
		if !h.MustAccessByRole(ui.RoleComboBox, "Search").Focused {
			t.Fatal("closing dialog opened from OnSelect did not return focus to SearchSelect")
		}
	})
}

func TestPickerInsideNonModalPopoverKeepsSiblingFocus(t *testing.T) {
	kinds := []popupPickerKind{
		{name: "select-native"},
		{name: "select-popup-search"},
		{name: "tree-select", tree: true},
	}
	for _, kind := range kinds {
		for _, mode := range []string{"click-sibling", "tab-sibling"} {
			t.Run(kind.name+"/"+mode, func(t *testing.T) {
				popOpen := ui.NewSignal(false)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
						anchor := ui.Button("OpenPopover").OnClick(func() { popOpen.Set(true) }).Style(s.Width(140), s.Height(32))
						surface.Popover(anchor, popOpen, func() {
							ui.Column().Style(s.Width(280), s.Gap(12), s.Padding(8)).Children(func() {
								ui.Button("ApplyInsidePopover").Style(s.Width(180), s.Height(32))
								ui.Box().Style(s.Width(240)).Children(func() {
									mountPopupPickerKind(kind, "Picker", nil)
								})
								ui.Button("AfterInsidePopover").Style(s.Width(180), s.Height(32))
							})
						})
					})
				}, testkit.WithSize(640, 560), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				h.MustClick("OpenPopover")
				h.SettleFrames(2)
				if !popOpen.Peek() {
					t.Fatal("popover did not open")
				}

				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Picker")
				h.SettleFrames(2)
				assertPopupOpen(t, h, "Picker", true)

				var want string
				if mode == "click-sibling" {
					want = "ApplyInsidePopover"
					h.MustClick(want)
				} else {
					want = "AfterInsidePopover"
					h.Key(0, ui.KeyTab)
				}
				h.SettleFrames(2)

				if !popOpen.Peek() {
					t.Fatalf("popover closed unexpectedly during %s", mode)
				}
				assertPopupOpen(t, h, "Picker", false)
				if !h.Focused(want) {
					t.Fatalf("sibling button %q lost focus inside non-modal Popover (popOpen=%t)", want, popOpen.Peek())
				}
			})
		}
	}
}

func tapButton(t *testing.T, h *testkit.Harness, role ui.AccessRole, label string) {
	t.Helper()
	p := h.MustAccessByRole(role, label).Bounds.Center()
	h.FingerDown(p)
	h.FingerUp(p)
	h.SettleFrames(2)
}

func TestPopupPickersOpenedFromFocusedEditorNormalVsKeepFocus(t *testing.T) {
	entries := []string{"mouse-trigger", "touch-trigger", "mouse-disclosure", "touch-disclosure"}
	closeModes := []string{"escape", "confirm", "reclick-disclosure"}

	for _, kind := range allPopupPickerKinds {
		for _, keepFocus := range []bool{false, true} {
			scope := "normal"
			if keepFocus {
				scope = "keepfocus"
			}
			for _, entry := range entries {
				for _, closeMode := range closeModes {
					if closeMode == "reclick-disclosure" && entry != "mouse-disclosure" {
						continue
					}
					t.Run(kind.name+"/"+scope+"/"+entry+"/"+closeMode, func(t *testing.T) {
						editorText := ui.NewSignal("")
						h := testkit.New(t, func() {
							ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
								ui.TextInput(editorText).Label("Editor").Style(s.Width(280), s.Height(36))
								row := ui.Row().Style(s.Width(280), s.Gap(8))
								if keepFocus {
									row.KeepFocus()
								}
								row.Children(func() {
									mountPopupPickerKind(kind, "Picker", nil)
								})
							})
						}, testkit.WithSize(460, 420), testkit.WithReduceMotion(true))
						h.SetLocale("en")
						h.Frame()

						editor := h.MustAccessByRole(ui.RoleTextField, "Editor")
						h.ClickAt(editor.Bounds.Center())
						h.Type("hi")
						h.Frame()
						if !h.MustAccessByRole(ui.RoleTextField, "Editor").Focused {
							t.Fatal("editor did not receive initial focus")
						}

						switch entry {
						case "mouse-trigger":
							pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Picker")
							h.SettleFrames(2)
						case "touch-trigger":
							tapButton(t, h, ui.RolePopUpButton, "Picker")
						case "mouse-disclosure":
							pickerClickRole(t, h.Tester, ui.RoleButton, "Toggle options")
							h.SettleFrames(2)
						case "touch-disclosure":
							tapButton(t, h, ui.RoleButton, "Toggle options")
						}
						assertPopupOpen(t, h, "Picker", true)

						switch closeMode {
						case "escape":
							h.Key(0, ui.KeyEscape)
							h.SettleFrames(2)
						case "confirm":
							confirmSecondOption(t, h, kind)
							if kind.multi {
								h.Key(0, ui.KeyEscape)
								h.SettleFrames(2)
							}
						case "reclick-disclosure":
							pickerClickRole(t, h.Tester, ui.RoleButton, "Toggle options")
							h.SettleFrames(2)
						}

						assertPopupOpen(t, h, "Picker", false)
						ed := h.MustAccessByRole(ui.RoleTextField, "Editor")
						trig := h.MustAccessByRole(ui.RolePopUpButton, "Picker")
						if keepFocus {
							if !ed.Focused || trig.Focused {
								t.Fatalf("KeepFocus %s/%s stole editor focus: editorFocused=%t triggerFocused=%t", entry, closeMode, ed.Focused, trig.Focused)
							}
							h.Type("!")
							h.Frame()
							if editorText.Peek() != "hi!" {
								t.Fatalf("editor text after close = %q, want %q", editorText.Peek(), "hi!")
							}
						} else {
							if !trig.Focused || ed.Focused {
								t.Fatalf("normal %s/%s did not return focus to trigger: editorFocused=%t triggerFocused=%t", entry, closeMode, ed.Focused, trig.Focused)
							}
						}
					})
				}
			}
		}
	}
}

func TestSinglePickerSyncFocusReturnUnmountSkipsStaleCommit(t *testing.T) {
	singleKinds := []popupPickerKind{
		{name: "select-native"},
		{name: "select-popup-search"},
		{name: "tree-select", tree: true},
	}

	for _, kind := range singleKinds {
		t.Run(kind.name, func(t *testing.T) {
			editorText := ui.NewSignal("")
			live := ui.NewSignal(true)
			selected := ui.NewSignal("a")
			query := ui.NewSignal("")
			var treeState picker.TreeSelectState

			armUnmount := false
			retired := false
			calls := 0
			staleCallback := false

			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
					ed := ui.TextInput(editorText).Label("Editor").Style(s.Width(280), s.Height(36))
					ed.OnFocus(func(on bool) {
						if on && armUnmount {
							armUnmount = false
							live.Set(false)
							selected.Set("c")
						}
					})
					ui.Row().KeepFocus().Style(s.Width(280)).Children(func() {
						ui.Show(live, func() {
							ui.OnCleanup(func() { retired = true })
							onChange := func() {
								calls++
								if retired {
									staleCallback = true
								}
							}
							switch kind.name {
							case "select-native":
								picker.Select(selected, focusReturnFlatChoices(), picker.SelectOptions{
									Label:    prop.Str("Picker"),
									OnChange: onChange,
								})
							case "select-popup-search":
								picker.Select(selected, focusReturnFlatChoices(), picker.SelectOptions{
									Label:             prop.Str("Picker"),
									Query:             query,
									PopupSearch:       true,
									SearchPlaceholder: prop.Str("Filter"),
									OnChange:          onChange,
								})
							case "tree-select":
								picker.TreeSelect(selected, &treeState, focusReturnTreeNodes(), picker.TreeSelectOptions{
									Label:    prop.Str("Picker"),
									OnChange: onChange,
								})
							}
						})
					})
				})
			}, testkit.WithSize(460, 420), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			editor := h.MustAccessByRole(ui.RoleTextField, "Editor")
			h.ClickAt(editor.Bounds.Center())
			h.Frame()

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Picker")
			h.SettleFrames(2)
			assertPopupOpen(t, h, "Picker", true)

			armUnmount = true
			confirmSecondOption(t, h, kind)

			if !retired {
				t.Fatal("picker instance did not unmount during editor focus return")
			}
			if selected.Peek() != "c" || calls != 0 || staleCallback {
				t.Fatalf("unmounted picker committed stale value or fired callback: value=%q calls=%d stale=%t retired=%t",
					selected.Peek(), calls, staleCallback, retired)
			}
		})
	}
}

func TestKeepFocusTreePickerLoadingTransitionEscapeReturnsToEditor(t *testing.T) {
	for _, multi := range []bool{false, true} {
		name := "tree-select"
		if multi {
			name = "tree-multiselect"
		}
		for _, mode := range []string{"escape-while-loading", "recover-navigate-and-close"} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				editorText := ui.NewSignal("")
				loading := ui.NewSignal(false)
				nodes := ui.NewSignalFunc(focusReturnTreeNodes(), nil)
				single := ui.NewSignal("a")
				ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
				var st picker.TreeSelectState

				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
						ui.TextInput(editorText).Label("Editor").Style(s.Width(280), s.Height(36))
						ui.Row().KeepFocus().Style(s.Width(280)).Children(func() {
							opts := picker.TreeSelectOptions{
								Label:   prop.Str("Picker"),
								Loading: loading.Get,
							}
							if multi {
								picker.TreeMultiSelect(ids, &st, nodes, picker.TreeMultiSelectOptions{TreeSelectOptions: opts})
							} else {
								picker.TreeSelect(single, &st, nodes, opts)
							}
						})
					})
				}, testkit.WithSize(460, 420), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				editor := h.MustAccessByRole(ui.RoleTextField, "Editor")
				h.ClickAt(editor.Bounds.Center())
				h.Type("hi")
				h.Frame()

				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Picker")
				h.SettleFrames(2)
				assertPopupOpen(t, h, "Picker", true)

				loading.Set(true)
				h.SettleFrames(3)
				assertPopupOpen(t, h, "Picker", true)

				if mode == "escape-while-loading" {
					h.Key(0, ui.KeyEscape)
					h.SettleFrames(2)
				} else {
					nodes.Set([]picker.TreeSelectNode{
						{ID: "x", Label: "First", Selectable: true},
						{ID: "y", Label: "Last", Selectable: true},
					})
					loading.Set(false)
					h.SettleFrames(3)
					assertPopupOpen(t, h, "Picker", true)
					h.Key(0, ui.KeyEnd)
					h.SettleFrames(2)
					h.Key(0, ui.KeyEnter)
					h.SettleFrames(2)
					if multi {
						if !slices.Contains(ids.Peek(), "y") {
							t.Fatalf("keyboard navigation after recovery did not toggle y: %v", ids.Peek())
						}
						h.Key(0, ui.KeyEscape)
						h.SettleFrames(2)
					} else if single.Peek() != "y" {
						t.Fatalf("keyboard navigation after recovery selected %q, want y", single.Peek())
					}
				}

				assertPopupOpen(t, h, "Picker", false)
				ed := h.MustAccessByRole(ui.RoleTextField, "Editor")
				trig := h.MustAccessByRole(ui.RolePopUpButton, "Picker")
				if !ed.Focused || trig.Focused {
					t.Fatalf("KeepFocus tree picker after loading transition failed to return editor focus: editorFocused=%t triggerFocused=%t",
						ed.Focused, trig.Focused)
				}
				h.Type("!")
				h.Frame()
				if editorText.Peek() != "hi!" {
					t.Fatalf("editor could not continue typing: got %q, want %q", editorText.Peek(), "hi!")
				}
			})
		}
	}
}
