package picker_test

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestComboIMEComposingConsumesEscapeAndArrows(t *testing.T) {
	for _, kind := range []string{"Select", "MultiSelect", "SearchSelect"} {
		t.Run(kind+"/escape-in-dialog", func(t *testing.T) {
			dialogOpen := ui.NewSignal(true)
			query := ui.NewSignal("")
			single := ui.NewSignal("")
			ids := ui.NewSignalFunc([]string(nil), slices.Equal)
			choices := pickerChoices()
			var searchOpts []picker.SearchOption
			for _, c := range choices {
				searchOpts = append(searchOpts, picker.SearchOption{ID: c.ID, Label: c.Label})
			}
			h := testkit.New(t, func() {
				ui.DialogBase(dialogOpen, func(_, panel ui.Element) {
					panel.Style(s.Width(280), s.Padding(12))
					o := picker.SelectOptions{Label: prop.Str("Choice"), Query: query}
					switch kind {
					case "Select":
						picker.Select(single, choices, o)
					case "MultiSelect":
						picker.MultiSelect(ids, choices, picker.MultiSelectOptions{SelectOptions: o})
					case "SearchSelect":
						picker.SearchSelect(query, single, searchOpts, picker.SearchOptions{Label: o.Label})
					}
				})
			}, testkit.WithSize(420, 320))

			// Focus combobox via Tab while its popup stays closed.
			h.Key(0, ui.KeyTab)
			h.Frame()
			cb := h.MustAccessByRole(ui.RoleComboBox, "Choice")
			if !cb.Focused || cb.Expanded {
				t.Fatalf("expected closed focused combobox: %+v", cb)
			}

			// Enter IME composition and press Escape via KeyPress so engine key dispatch runs.
			h.Compose("p", 1)
			h.KeyPress(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			h.Frame()
			if !dialogOpen.Peek() {
				t.Fatalf("%s: Escape during IME composition leaked out and closed enclosing Dialog", kind)
			}
		})

		t.Run(kind+"/arrows-do-not-leak-to-shortcuts-or-focusgroup", func(t *testing.T) {
			query := ui.NewSignal("")
			single := ui.NewSignal("")
			ids := ui.NewSignalFunc([]string(nil), slices.Equal)
			choices := pickerChoices()
			var searchOpts []picker.SearchOption
			for _, c := range choices {
				searchOpts = append(searchOpts, picker.SearchOption{ID: c.ID, Label: c.Label})
			}
			downLeaked, upLeaked := 0, 0
			h := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyDown, func() { downLeaked++ })
				ui.Shortcut(0, ui.KeyUp, func() { upLeaked++ })
				ui.Column().FocusGroup(ui.Vertical).Style(s.Width(280), s.Padding(12), s.Gap(8)).Children(func() {
					ui.Button("Above")
					o := picker.SelectOptions{Label: prop.Str("Choice"), Query: query}
					switch kind {
					case "Select":
						picker.Select(single, choices, o)
					case "MultiSelect":
						picker.MultiSelect(ids, choices, picker.MultiSelectOptions{SelectOptions: o})
					case "SearchSelect":
						picker.SearchSelect(query, single, searchOpts, picker.SearchOptions{Label: o.Label})
					}
					ui.Button("Below")
				})
			}, testkit.WithSize(420, 320))

			pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choice")
			h.Frame()
			h.Compose("p", 1)
			h.KeyPress(0, ui.KeyDown)
			h.KeyRelease(0, ui.KeyDown)
			h.KeyPress(0, ui.KeyUp)
			h.KeyRelease(0, ui.KeyUp)
			h.Frame()
			if downLeaked != 0 || upLeaked != 0 {
				t.Fatalf("%s: arrows during IME composition leaked to window shortcuts (down=%d up=%d)", kind, downLeaked, upLeaked)
			}
			if cb := h.MustAccessByRole(ui.RoleComboBox, "Choice"); !cb.Focused || !cb.Expanded {
				t.Fatalf("%s: arrows during IME composition moved focus or closed popup: %+v", kind, cb)
			}
		})
	}
}

func TestSelectComboFieldNonInputClicksPreserveOpenQuery(t *testing.T) {
	t.Run("multi-count-badge-click-and-drag-off", func(t *testing.T) {
		ids := ui.NewSignalFunc([]string{"claude", "openai"}, slices.Equal)
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
				picker.MultiSelect(ids, providerChoices(), picker.MultiSelectOptions{
					SelectOptions: picker.SelectOptions{
						Label: prop.Str("Providers"),
						Query: query,
					},
				})
			})
		}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Providers")
		h.Type("qw")
		h.Frame()
		countRect := h.MustFind("2 selected")

		h.ClickAt(countRect.Center())
		h.Frame()
		if cb := h.MustAccessByRole(ui.RoleComboBox, "Providers"); !cb.Expanded || !h.Focused("Providers") || query.Peek() != "qw" {
			t.Fatalf("clicking count cleared query or closed popup: cb=%+v focused=%t query=%q", cb, h.Focused("Providers"), query.Peek())
		}
		if _, ok := h.AccessByRole(ui.RoleListItem, "Claude"); ok {
			t.Fatal("clicking count reset filtered list to unfiltered options")
		}

		// Press on count and drag outside before release must also keep popup and query.
		h.Press(countRect.Center(), 0)
		h.MoveTo(ui.Point{X: 460, Y: 340})
		h.Release(ui.Point{X: 460, Y: 340})
		h.Frame()
		if cb := h.MustAccessByRole(ui.RoleComboBox, "Providers"); !cb.Expanded || !h.Focused("Providers") || query.Peek() != "qw" {
			t.Fatalf("dragging off count cleared query or closed popup: cb=%+v focused=%t query=%q", cb, h.Focused("Providers"), query.Peek())
		}
	})

	t.Run("multi-removable-chip-click", func(t *testing.T) {
		ids := ui.NewSignalFunc([]string{"claude", "openai"}, slices.Equal)
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
				picker.MultiSelect(ids, providerChoices(), picker.MultiSelectOptions{
					SelectOptions: picker.SelectOptions{
						Label: prop.Str("Providers"),
						Query: query,
					},
					Removable: true,
				})
			})
		}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Providers")
		h.Type("qw")
		h.Frame()
		chipRect := h.MustFind("Claude")
		h.ClickAt(chipRect.Center())
		h.Frame()
		if cb := h.MustAccessByRole(ui.RoleComboBox, "Providers"); !cb.Expanded || !h.Focused("Providers") || query.Peek() != "qw" {
			t.Fatalf("clicking selected chip cleared query or closed popup: cb=%+v focused=%t query=%q", cb, h.Focused("Providers"), query.Peek())
		}
	})

	t.Run("leading-padding-click-and-drag-off", func(t *testing.T) {
		sel := ui.NewSignal("")
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
				picker.Select(sel, providerChoices(), picker.SelectOptions{
					Label: prop.Str("Provider"),
					Query: query,
				})
			})
		}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Provider")
		h.Type("qw")
		h.Frame()
		grp := h.MustAccessByRole(ui.RoleGroup, "Provider")
		padPt := ui.Point{X: grp.Bounds.X + 4, Y: grp.Bounds.Y + grp.Bounds.H/2}

		h.ClickAt(padPt)
		h.Frame()
		if cb := h.MustAccessByRole(ui.RoleComboBox, "Provider"); !cb.Expanded || !h.Focused("Provider") || query.Peek() != "qw" {
			t.Fatalf("clicking leading padding cleared query or closed popup: cb=%+v focused=%t query=%q", cb, h.Focused("Provider"), query.Peek())
		}

		h.Press(padPt, 0)
		h.MoveTo(ui.Point{X: 460, Y: 340})
		h.Release(ui.Point{X: 460, Y: 340})
		h.Frame()
		if cb := h.MustAccessByRole(ui.RoleComboBox, "Provider"); !cb.Expanded || !h.Focused("Provider") || query.Peek() != "qw" {
			t.Fatalf("dragging off leading padding cleared query or closed popup: cb=%+v focused=%t query=%q", cb, h.Focused("Provider"), query.Peek())
		}
	})

	t.Run("touch-leading-padding-across-frames", func(t *testing.T) {
		sel := ui.NewSignal("")
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
				picker.Select(sel, providerChoices(), picker.SelectOptions{
					Label: prop.Str("Provider"),
					Query: query,
				})
			})
		}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Provider")
		h.Type("qw")
		h.Frame()
		grp := h.MustAccessByRole(ui.RoleGroup, "Provider")
		padPt := ui.Point{X: grp.Bounds.X + 4, Y: grp.Bounds.Y + grp.Bounds.H/2}

		h.FingerDown(padPt)
		h.FingerUp(padPt)
		if cb := h.MustAccessByRole(ui.RoleComboBox, "Provider"); !cb.Expanded || !h.Focused("Provider") || query.Peek() != "qw" {
			t.Fatalf("touch tap on leading padding cleared query or closed popup: cb=%+v focused=%t query=%q", cb, h.Focused("Provider"), query.Peek())
		}
	})

	t.Run("mouse-leading-padding-preserves-ime-composition", func(t *testing.T) {
		sel := ui.NewSignal("")
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12)).Children(func() {
				picker.Select(sel, providerChoices(), picker.SelectOptions{
					Label: prop.Str("Provider"),
					Query: query,
				})
			})
		}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Provider")
		h.Frame()
		h.Compose("ni", 2)
		h.Frame()
		grp := h.MustAccessByRole(ui.RoleGroup, "Provider")
		padPt := ui.Point{X: grp.Bounds.X + 4, Y: grp.Bounds.Y + grp.Bounds.H/2}

		h.Press(padPt, 0)
		h.Frame()
		h.Release(padPt)
		h.Frame()
		if query.Peek() != "" {
			t.Fatalf("pressing leading padding committed IME preedit via blur: query=%q", query.Peek())
		}
		// While IME composition is still active, Escape is consumed by the combobox without closing the popup.
		h.Key(0, ui.KeyEscape)
		h.Frame()
		if cb := h.MustAccessByRole(ui.RoleComboBox, "Provider"); !cb.Expanded || !h.Focused("Provider") {
			t.Fatalf("pressing leading padding ended IME composition or closed popup: cb=%+v focused=%t", cb, h.Focused("Provider"))
		}
		h.Type("q")
		h.Frame()
		if query.Peek() != "q" {
			t.Fatalf("IME commit after leading padding click did not update query: got %q", query.Peek())
		}
	})

	t.Run("first-primary-press-and-drag-on-unfocused-editor", func(t *testing.T) {
		sel := ui.NewSignal("")
		query := ui.NewSignal("hello")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(420), s.Padding(12), s.Gap(8)).Children(func() {
				ui.Button("Before")
				picker.Select(sel, providerChoices(), picker.SelectOptions{
					Label: prop.Str("Provider"),
					Query: query,
				})
			})
		}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Before").Bounds.Center())
		h.Frame()
		cb := h.MustAccessByRole(ui.RoleComboBox, "Provider")
		startPt := ui.Point{X: cb.Bounds.X + 2, Y: cb.Bounds.Center().Y}
		endPt := ui.Point{X: cb.Bounds.X + cb.Bounds.W - 4, Y: cb.Bounds.Center().Y}

		h.Press(startPt, 0)
		h.MoveTo(endPt)
		h.Release(endPt)
		h.Frame()
		cbAfter := h.MustAccessByRole(ui.RoleComboBox, "Provider")
		if !h.Focused("Provider") {
			t.Fatalf("first press-and-drag on unfocused editor did not focus it: %+v", cbAfter)
		}
		if cbAfter.SelStart == cbAfter.SelEnd {
			t.Fatalf("first press-and-drag on unfocused editor did not select text: %+v", cbAfter)
		}
	})
}

func TestPickerRightClickContextMenuDoesNotLeakFramePress(t *testing.T) {
	for _, popupSearch := range []bool{false, true} {
		t.Run(fmt.Sprintf("context-menu/popupSearch=%t", popupSearch), func(t *testing.T) {
			sel := ui.NewSignal("a")
			query := ui.NewSignal("")
			h := testkit.New(t, func() {
				ui.Column().
					Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).
					ContextMenu(func(m *ui.Menu) {
						m.Item("Copy")
					}).
					Children(func() {
						ui.Button("Outside")
						o := picker.SelectOptions{Label: prop.Str("Choice"), Clearable: true}
						if popupSearch {
							o.Query = query
							o.PopupSearch = true
						}
						picker.Select(sel, pickerChoices(), o)
					})
			}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
			h.Frame()
			trig := h.MustAccessByRole(ui.RolePopUpButton, "Choice")
			if !trig.Expanded {
				t.Fatal("picker did not open")
			}

			// Right-press on trigger opens context menu and bypasses PointerPress/Release on trigger.
			h.PressButton(trig.Bounds.Center(), 1, 1)
			h.ReleaseButton(ui.Point{X: 400, Y: 340}, 1)
			h.Frame()
			// Dismiss the context menu.
			h.Key(0, ui.KeyEscape)
			h.Frame()

			// If picker remained open, an outside click must dismiss it (pressedInFrame must not be stuck).
			if cur, _ := h.AccessByRole(ui.RolePopUpButton, "Choice"); cur.Expanded {
				outside := h.MustAccessByRole(ui.RoleButton, "Outside")
				h.ClickAt(outside.Bounds.Center())
				h.Frame()
				if after, _ := h.AccessByRole(ui.RolePopUpButton, "Choice"); after.Expanded {
					t.Fatal("picker stayed stuck open on outside click after right-click context menu")
				}
			}

			// Reopen and verify normal outside click still works cleanly.
			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
			h.Frame()
			if reopened := h.MustAccessByRole(ui.RolePopUpButton, "Choice"); !reopened.Expanded {
				t.Fatal("picker failed to reopen after context menu")
			}
			outside := h.MustAccessByRole(ui.RoleButton, "Outside")
			if list, ok := h.AccessByRole(ui.RoleList, "Choice"); ok && list.Bounds.Contains(outside.Bounds.Center()) {
				t.Fatalf("test setup error: Outside %v overlapped popup %v", outside.Bounds, list.Bounds)
			}
			h.ClickAt(outside.Bounds.Center())
			h.Frame()
			if after, _ := h.AccessByRole(ui.RolePopUpButton, "Choice"); after.Expanded {
				t.Fatal("reopened picker failed to dismiss on outside click")
			}
		})
	}

	t.Run("secondary-press-without-context-menu-then-outside-click", func(t *testing.T) {
		sel := ui.NewSignal("a")
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				ui.Button("Outside")
				picker.Select(sel, pickerChoices(), picker.SelectOptions{
					Label:       prop.Str("Choice"),
					Query:       query,
					PopupSearch: true,
				})
			})
		}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
		h.Frame()
		trig := h.MustAccessByRole(ui.RolePopUpButton, "Choice")
		// Hold right button on trigger, then left-click Outside without releasing right button first.
		h.PressButton(trig.Bounds.Center(), 1, 1)
		h.ClickAt(h.MustAccessByRole(ui.RoleButton, "Outside").Bounds.Center())
		h.ReleaseButton(trig.Bounds.Center(), 1)
		h.Frame()
		if after, _ := h.AccessByRole(ui.RolePopUpButton, "Choice"); after.Expanded {
			t.Fatal("picker stayed stuck open after secondary press stolen by primary outside click")
		}
	})
}

func TestPickerClearButtonUnmountedDuringFlushDoesNotMutateOrNotify(t *testing.T) {
	for _, kind := range []string{"native", "inline-single", "inline-multi", "popup-search"} {
		for _, mode := range []string{"direct-set", "observe-input-up"} {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				single := ui.NewSignal("a")
				ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
				query := ui.NewSignal("")
				changes := 0
				armObserve := false
				observed := false
				h := testkit.New(t, func() {
					col := ui.Column().Style(s.Width(320), s.Padding(12))
					if mode == "observe-input-up" {
						col.ObserveInput(func(ev ui.InputEvent) {
							if armObserve && ev.Kind == ui.InputPointerUp && ev.Button == 0 {
								observed = true
								single.Set("")
								ids.Set(nil)
							}
						})
					}
					col.Children(func() {
						o := picker.SelectOptions{
							Label:     prop.Str("Choice"),
							Clearable: true,
							OnChange:  func() { changes++ },
						}
						switch kind {
						case "native":
							picker.Select(single, pickerChoices(), o)
						case "inline-single":
							o.Query = query
							picker.Select(single, pickerChoices(), o)
						case "inline-multi":
							o.Query = query
							picker.MultiSelect(ids, pickerChoices(), picker.MultiSelectOptions{SelectOptions: o})
						case "popup-search":
							o.Query = query
							o.PopupSearch = true
							picker.Select(single, pickerChoices(), o)
						}
					})
				}, testkit.WithSize(360, 260), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				clr := h.MustAccessByRole(ui.RoleButton, "Clear selection")
				p := clr.Bounds.Center()
				h.Press(p, 0)
				if mode == "direct-set" {
					// Host clears selection before release without running a frame.
					single.Set("")
					ids.Set(nil)
				} else {
					armObserve = true
				}
				h.Release(p)
				h.Frame()
				if mode == "observe-input-up" && !observed {
					t.Fatalf("%s: outer ObserveInput did not observe InputPointerUp", kind)
				}
				if _, ok := h.AccessByRole(ui.RoleButton, "Clear selection"); ok {
					t.Fatalf("%s/%s: clear button should be unmounted after selection cleared", kind, mode)
				}
				if changes != 0 {
					t.Fatalf("%s/%s: OnChange fired %d times when clear button unmounted before release", kind, mode, changes)
				}
			})
		}
	}

	t.Run("popup-search-inner-query-clear/direct-set", func(t *testing.T) {
		sel := ui.NewSignal("a")
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().
				Style(s.Width(320), s.Padding(12)).
				Children(func() {
					picker.Select(sel, []picker.SelectOption{
						{ID: "a", Label: "Alpha"},
						{ID: "b", Label: "Beta"},
						{ID: "c", Label: "Gamma"},
					}, picker.SelectOptions{
						Label:       prop.Str("Choice"),
						Query:       query,
						PopupSearch: true,
					})
				})
		}, testkit.WithSize(360, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
		h.Type("a")
		h.Frame()
		clr := h.MustAccessByRole(ui.RoleButton, "Clear selection")
		p := clr.Bounds.Center()
		h.Press(p, 0)
		// Host clears query before release (unmounting clearBtn), then moves highlight to Beta.
		query.Set("")
		h.Key(0, ui.KeyDown)
		h.Frame()
		if beta := h.MustAccessByRole(ui.RoleListItem, "Beta"); !beta.Focused {
			t.Fatalf("expected Beta highlighted before release: %+v", beta)
		}
		h.Release(p)
		h.Frame()
		if beta := h.MustAccessByRole(ui.RoleListItem, "Beta"); !beta.Focused {
			t.Fatalf("unmounted inner query clear button overwrote active highlight: beta=%+v", beta)
		}
	})
}

func TestPopupSearchOpenDuringStatusQueryEditRecovery(t *testing.T) {
	choices := []picker.SelectOption{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	}

	for _, statusKind := range []string{"loading", "error"} {
		for _, editQuery := range []bool{true, false} {
			name := fmt.Sprintf("%s/edit=%t", statusKind, editQuery)
			t.Run(name, func(t *testing.T) {
				sel := ui.NewSignal("b")
				query := ui.NewSignal("")
				loading := ui.NewSignal(statusKind == "loading")
				errText := ui.NewSignal("")
				if statusKind == "error" {
					errText.Set("Offline")
				}
				changes := 0
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(320), s.Padding(12)).Children(func() {
						picker.Select(sel, choices, picker.SelectOptions{
							Label:       prop.Str("Choice"),
							Query:       query,
							PopupSearch: true,
							Loading:     loading.Get,
							Error:       errText.Get,
							OnChange:    func() { changes++ },
						})
					})
				}, testkit.WithSize(360, 320), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
				h.Frame()
				if editQuery {
					h.Type("a")
					h.Frame()
				}
				loading.Set(false)
				errText.Set("")
				h.Frame()
				h.Frame()

				if editQuery {
					alpha := h.MustAccessByRole(ui.RoleListItem, "Alpha")
					if !alpha.Focused {
						beta := h.MustAccessByRole(ui.RoleListItem, "Beta")
						t.Fatalf("edited query during %s should highlight first match Alpha, got alpha=%+v beta=%+v", statusKind, alpha, beta)
					}
					h.Key(0, ui.KeyEnter)
					h.Frame()
					if sel.Peek() != "a" || changes != 1 {
						t.Fatalf("Enter after %s query edit did not confirm Alpha: sel=%q changes=%d", statusKind, sel.Peek(), changes)
					}
				} else {
					beta := h.MustAccessByRole(ui.RoleListItem, "Beta")
					if !beta.Focused {
						alpha := h.MustAccessByRole(ui.RoleListItem, "Alpha")
						t.Fatalf("unedited %s open should restore selected Beta, got alpha=%+v beta=%+v", statusKind, alpha, beta)
					}
				}
			})
		}
	}

	t.Run("async-remote-search-arrival-restores-highlight-and-enter", func(t *testing.T) {
		sel := ui.NewSignal("")
		query := ui.NewSignal("")
		list := ui.NewSignalFunc(choices, nil)
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(12)).Children(func() {
				picker.Select(sel, list, picker.SelectOptions{
					Label:       prop.Str("Choice"),
					Query:       query,
					PopupSearch: true,
					OnChange:    func() { changes++ },
				})
			})
		}, testkit.WithSize(360, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
		h.Type("gam")
		h.Frame()
		// Host asynchronously populates matching choices without changing query.
		list.Set([]picker.SelectOption{
			{ID: "g", Label: "Gamma"},
			{ID: "d", Label: "Delta"},
		})
		h.Frame()
		gamma := h.MustAccessByRole(ui.RoleListItem, "Gamma")
		if !gamma.Focused {
			t.Fatalf("async arrival with unchanged query did not highlight Gamma: %+v", gamma)
		}
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if sel.Peek() != "g" || changes != 1 {
			t.Fatalf("Enter after async arrival did not confirm Gamma: sel=%q changes=%d", sel.Peek(), changes)
		}
	})
}

func TestClearableKeyboardTabOrderAndFocusRecovery(t *testing.T) {
	t.Run("popup-search-clearable-shift-tab-lands-on-before", func(t *testing.T) {
		for _, startEmpty := range []bool{false, true} {
			t.Run(fmt.Sprintf("startEmpty=%t", startEmpty), func(t *testing.T) {
				initial := []string{"alpha"}
				if startEmpty {
					initial = nil
				}
				ids := ui.NewSignalFunc(initial, slices.Equal)
				query := ui.NewSignal("")
				choices := []picker.SelectOption{
					{ID: "alpha", Label: "Alpha"},
					{ID: "beta", Label: "Beta"},
				}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(320), s.Padding(16), s.Gap(8)).Children(func() {
						ui.Button("Before")
						picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
							SelectOptions: picker.SelectOptions{
								Label:       prop.Str("Models"),
								Query:       query,
								PopupSearch: true,
								Clearable:   true,
							},
						})
						ui.Button("After")
					})
				}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Models")
				h.Frame()
				if startEmpty {
					// Select an option while open so clearBtn mounts while popup is already open.
					h.Key(0, ui.KeyEnter)
					h.Frame()
					if !slices.Equal(ids.Peek(), []string{"alpha"}) {
						t.Fatalf("failed to select alpha while open: %v", ids.Peek())
					}
				}
				h.Key(ui.Shift, ui.KeyTab)
				h.Frame()
				if !h.Focused("Before") {
					t.Fatalf("Shift+Tab from open Clearable PopupSearch did not focus Before (clear focused=%t)", h.Focused("Clear selection"))
				}

				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Models")
				h.Frame()
				h.Key(0, ui.KeyTab)
				h.Frame()
				if !h.Focused("After") {
					t.Fatal("Tab from open Clearable PopupSearch did not focus After")
				}
			})
		}
	})

	t.Run("select-combo-keyboard-clear-returns-focus-to-input", func(t *testing.T) {
		for _, multi := range []bool{false, true} {
			t.Run(fmt.Sprintf("multi=%t", multi), func(t *testing.T) {
				single := ui.NewSignal("a")
				ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
				query := ui.NewSignal("")
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(320), s.Padding(16), s.Gap(8)).Children(func() {
						o := picker.SelectOptions{
							Label:     prop.Str("Choice"),
							Query:     query,
							Clearable: true,
						}
						if multi {
							picker.MultiSelect(ids, pickerChoices(), picker.MultiSelectOptions{SelectOptions: o})
						} else {
							picker.Select(single, pickerChoices(), o)
						}
						ui.Button("After")
					})
				}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				h.Key(0, ui.KeyTab) // Focus combobox (closed).
				h.Key(0, ui.KeyTab) // Focus Clear selection.
				if !h.Focused("Clear selection") {
					t.Fatal("could not Tab to Clear selection")
				}
				h.Key(0, ui.KeyEnter)
				h.Frame()
				cb := h.MustAccessByRole(ui.RoleComboBox, "Choice")
				if !cb.Focused {
					t.Fatalf("keyboard clear dropped focus instead of returning to combobox: %+v", cb)
				}
			})
		}
	})

	t.Run("select-combo-clearable-tabs-to-unavailable-chip-remove", func(t *testing.T) {
		ids := ui.NewSignalFunc([]string{"missing"}, slices.Equal)
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(16), s.Gap(8)).Children(func() {
				picker.MultiSelect(ids, pickerChoices(), picker.MultiSelectOptions{
					SelectOptions: picker.SelectOptions{
						Label:     prop.Str("Choice"),
						Query:     query,
						Clearable: true,
					},
				})
				ui.Button("After")
			})
		}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choice")
		h.Frame()
		h.Key(0, ui.KeyTab)
		h.Frame()
		rem, ok := h.AccessByRole(ui.RoleButton, "Remove missing")
		if !ok || !rem.Focused {
			t.Fatalf("Tab from open Clearable selectCombo did not reach unavailable chip remove button: ok=%t focused=%t", ok, rem.Focused)
		}
		h.Key(ui.Shift, ui.KeyTab)
		h.Frame()
		if cb := h.MustAccessByRole(ui.RoleComboBox, "Choice"); !cb.Focused || !cb.Expanded {
			t.Fatalf("Shift+Tab from unavailable chip did not return to combobox: %+v", cb)
		}
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)
		h.Frame()
		if len(ids.Peek()) != 0 {
			t.Fatalf("Enter on unavailable chip did not remove missing: %v", ids.Peek())
		}
	})
}

func TestMultiSelectVirtualLoadingQueryChangeOverridesStaleHandoff(t *testing.T) {
	for _, popupSearch := range []bool{true, false} {
		t.Run(fmt.Sprintf("popupSearch=%t", popupSearch), func(t *testing.T) {
			choices := make([]picker.SelectOption, 200)
			for i := range choices {
				choices[i] = picker.SelectOption{
					ID:    strconv.Itoa(i),
					Label: fmt.Sprintf("Item %03d", i),
				}
			}
			ids := ui.NewSignalFunc([]string(nil), slices.Equal)
			query := ui.NewSignal("")
			loading := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(320), s.Padding(12)).Children(func() {
					picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
						SelectOptions: picker.SelectOptions{
							Label:       prop.Str("Items"),
							Query:       query,
							PopupSearch: popupSearch,
							Loading:     loading.Get,
						},
					})
				})
			}, testkit.WithSize(400, 420), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			role := ui.RoleComboBox
			if popupSearch {
				role = ui.RolePopUpButton
			}
			pickerClickRole(t, h.Tester, role, "Items")
			h.Frame()
			h.Frame()

			// Scroll down far enough that Item 150 is near the top of the viewport.
			list := h.MustAccessByRole(ui.RoleList, "Items")
			h.Scroll(list.Bounds.Center(), 0, 5400)
			h.Frame()
			h.Frame()
			top := topVisibleOption(t, h)
			if top.Name < "Item 100" || top.Name > "Item 199" {
				t.Fatalf("expected virtual list top visible row in Item 100..199 after scroll, got %q", top.Name)
			}

			// Enter Loading, change query to "Item 1" (matches Item 100..Item 199), then finish Loading.
			loading.Set(true)
			h.Frame()
			h.Type("Item 1")
			h.Frame()
			loading.Set(false)
			h.Frame()
			h.Frame()
			h.Frame()

			firstMatch, ok := h.AccessByRole(ui.RoleListItem, "Item 100")
			if !ok || firstMatch.Offscreen || !firstMatch.Focused {
				t.Fatalf("new query's first match Item 100 was overridden by stale handoff: ok=%t info=%+v", ok, firstMatch)
			}
		})
	}

	for _, tc := range []struct {
		name     string
		nextText string
		resetTop bool
	}{
		{"case-change", "item", true},
		{"trailing-space", "Item ", true},
		{"unchanged", "Item", false},
	} {
		t.Run("popup-search-folded/"+tc.name, func(t *testing.T) {
			choices := make([]picker.SelectOption, 200)
			for i := range choices {
				choices[i] = picker.SelectOption{
					ID:    strconv.Itoa(i),
					Label: fmt.Sprintf("Item %03d", i),
				}
			}
			ids := ui.NewSignalFunc([]string(nil), slices.Equal)
			query := ui.NewSignal("Item")
			loading := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(320), s.Padding(12)).Children(func() {
					picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
						SelectOptions: picker.SelectOptions{
							Label:       prop.Str("Items"),
							Query:       query,
							PopupSearch: true,
							Loading:     loading.Get,
						},
					})
				})
			}, testkit.WithSize(400, 420), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Items")
			h.Frame()
			h.Frame()
			list := h.MustAccessByRole(ui.RoleList, "Items")
			h.Scroll(list.Bounds.Center(), 0, 5400)
			h.Frame()
			h.Frame()
			topBefore := topVisibleOption(t, h)
			if topBefore.Name < "Item 100" || topBefore.Name > "Item 199" {
				t.Fatalf("expected scrolled top visible row in Item 100..199, got %q", topBefore.Name)
			}

			loading.Set(true)
			h.Frame()
			query.Set(tc.nextText)
			h.Frame()
			loading.Set(false)
			h.Frame()
			h.Frame()
			h.Frame()

			firstMatch, ok := h.AccessByRole(ui.RoleListItem, "Item 000")
			if tc.resetTop {
				if !ok || firstMatch.Offscreen || !firstMatch.Focused {
					t.Fatalf("%s: expected Item 000 focused and visible after raw query edit, got ok=%t info=%+v top=%q",
						tc.name, ok, firstMatch, topVisibleOption(t, h).Name)
				}
			} else {
				topAfter := topVisibleOption(t, h)
				if topAfter.Name < "Item 100" || topAfter.Name > "Item 199" {
					t.Fatalf("unchanged query lost scrolled viewport on Loading recovery: before=%q after=%q", topBefore.Name, topAfter.Name)
				}
			}
		})
	}
}

func TestSelectPopupMaxHeightNonFiniteFallback(t *testing.T) {
	choices := itemChoices(16, false, false)

	for _, tc := range []struct {
		name        string
		maxH        float32
		popupSearch bool
	}{
		{"native-pos-inf", float32(math.Inf(1)), false},
		{"popup-search-pos-inf", float32(math.Inf(1)), true},
		{"popup-search-nan", float32(math.NaN()), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sel := ui.NewSignal("0")
			query := ui.NewSignal("")
			changes := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(280), s.Padding(16)).Children(func() {
					o := picker.SelectOptions{
						Label:          prop.Str("Choices"),
						PopupMaxHeight: tc.maxH,
						OnChange:       func() { changes++ },
					}
					if tc.popupSearch {
						o.Query = query
						o.PopupSearch = true
					}
					picker.Select(sel, choices, o)
				})
			}, testkit.WithSize(480, 600), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
			h.Frame()
			list := h.MustAccessByRole(ui.RoleList, "Choices")
			if list.Bounds.H < 250 {
				t.Fatalf("%s: popup list height collapsed/shrank to %.1f DIP (want ~280)", tc.name, list.Bounds.H)
			}
			h.Key(0, ui.KeyDown)
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if sel.Peek() != "1" || changes != 1 {
				t.Fatalf("%s: confirmation failed with non-finite PopupMaxHeight: sel=%q changes=%d", tc.name, sel.Peek(), changes)
			}
		})
	}
}

func TestOLEDChipBorderFollowsThemeSmallRadius(t *testing.T) {
	ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
	query := ui.NewSignal("")
	var tok theme.Tokens
	h := testkit.New(t, func() {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack, Radius: theme.RadiusSharp})
		theme.WithAppearance(app, func() {
			tok = *theme.TokensOf().Peek()
			ui.Column().Style(s.Width(280), s.Padding(16), s.Background(tok.Surface.Canvas)).Children(func() {
				picker.MultiSelect(ids, pickerChoices(), picker.MultiSelectOptions{
					SelectOptions: picker.SelectOptions{
						Label: prop.Str("Choices"),
						Query: query,
					},
					Removable: true,
				})
			})
		})
	}, testkit.WithSize(360, 200), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	wantBorder := pickerPixel(tok.Selection.Border)
	// Locate the chip label and scan to the chip's top-left corner.
	labelRect := h.MustFind("Same")
	img := h.Image()
	// Find top-most border pixel above labelRect.Center().X.
	topY := -1
	midX := int(labelRect.X + labelRect.W/2)
	for y := int(labelRect.Y); y >= max(0, int(labelRect.Y)-16); y-- {
		if img.RGBAAt(midX, y) == wantBorder {
			topY = y
		}
	}
	if topY < 0 {
		t.Fatalf("could not locate OLED chip top border color %v above %v", wantBorder, labelRect)
	}
	// Find left-most border pixel along midY of the chip.
	leftX := -1
	midY := int(labelRect.Y + labelRect.H/2)
	for x := int(labelRect.X); x >= max(0, int(labelRect.X)-20); x-- {
		if img.RGBAAt(x, midY) == wantBorder {
			leftX = x
		}
	}
	if leftX < 0 {
		t.Fatalf("could not locate OLED chip left border color %v left of %v", wantBorder, labelRect)
	}
	// With Radius.Small == 0, the sharp corner pixel (leftX, topY) must paint the border.
	if got := img.RGBAAt(leftX, topY); got != wantBorder {
		t.Fatalf("OLED chip corner (%d,%d) = %v, want sharp border %v (hardcoded radius ignored Radius.Small=0)", leftX, topY, got, wantBorder)
	}
}

func TestSelectMinimalRTLRightEdgeClampAndDisabledInvalid(t *testing.T) {
	t.Run("rtl-flush-leading-right-edge-clamped", func(t *testing.T) {
		sel := ui.NewSignal("a")
		h := testkit.New(t, func() {
			ui.Column().Direction(ui.RightToLeft).Style(s.Dynamic(func() s.Attr {
				return s.Of(s.Size(s.Fill, s.Fill), s.Background(theme.TokensOf().Get().Surface.Canvas))
			})).Children(func() {
				picker.Select(sel, []picker.SelectOption{{ID: "a", Label: "Alpha"}}, picker.SelectOptions{
					Label:        prop.Str("Channel"),
					Variant:      picker.SelectMinimal,
					FlushLeading: true,
				})
			})
		}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Key(0, ui.KeyTab)
		h.Frame()

		grp := h.MustAccessByRole(ui.RoleGroup, "Channel")
		tok := h.Tokens().Peek()
		ring := pickerPixel(tok.Focus.Ring)
		img := h.Image()
		midY := int(grp.Bounds.Y + grp.Bounds.H/2)
		hits := 0
		for x := 236; x < 240; x++ {
			p := img.RGBAAt(x, midY)
			if absInt(int(p.R)-int(ring.R))+absInt(int(p.G)-int(ring.G))+absInt(int(p.B)-int(ring.B)) <= 24 {
				hits++
			}
		}
		if hits == 0 {
			t.Fatalf("RTL FlushLeading at right window edge clipped its right focus border (bounds=%v ring=%v)", grp.Bounds, ring)
		}
	})

	t.Run("disabled-invalid-suppresses-invalid-ring", func(t *testing.T) {
		sel := ui.NewSignal("a")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Dynamic(func() s.Attr {
				return s.Of(s.Size(s.Fill, s.Fill), s.Background(theme.TokensOf().Get().Surface.Canvas), s.Padding(16))
			})).Children(func() {
				picker.Select(sel, []picker.SelectOption{{ID: "a", Label: "Alpha"}}, picker.SelectOptions{
					Label:   prop.Str("Channel"),
					Variant: picker.SelectMinimal,
					Invalid: prop.True,
				}).Disabled(true)
			})
		}, testkit.WithSize(280, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		grp := h.MustAccessByRole(ui.RoleGroup, "Channel")
		tok := h.Tokens().Peek()
		invRing := pickerPixel(tok.Focus.InvalidRing)
		img := h.Image()
		for x := int(grp.Bounds.X); x < int(grp.Bounds.X+grp.Bounds.W); x++ {
			p := img.RGBAAt(x, int(grp.Bounds.Y))
			if absInt(int(p.R)-int(invRing.R))+absInt(int(p.G)-int(invRing.G))+absInt(int(p.B)-int(invRing.B)) <= 24 {
				t.Fatalf("disabled SelectMinimal still painted InvalidRing pixel %v at (%d,%d)", p, x, int(grp.Bounds.Y))
			}
		}
	})
}

func TestReducedMotionLoadingArcRepaintsOnHairlineTokenChange(t *testing.T) {
	var base theme.Tokens
	var tokSig *ui.Signal[*theme.Tokens]
	sel := ui.NewSignal("")
	query := ui.NewSignal("")
	h := testkit.New(t, func() {
		base = *theme.TokensOf().Peek()
		base.Border.Hairline = s.RGB(20, 20, 250)
		tokSig = ui.NewSignal(&base)
		theme.WithTokens(tokSig, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
				picker.Select(sel, []picker.SelectOption(nil), picker.SelectOptions{
					Label:   prop.Str("Choices"),
					Query:   query,
					Loading: prop.True,
				})
			})
		})
	}, testkit.WithSize(320, 220), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choices")
	h.Frame()
	if h.FrameRequested() {
		h.Frame()
	}
	if h.FrameRequested() {
		t.Fatal("reduced-motion loading status kept requesting idle frames")
	}
	status := h.MustAccessByRole(ui.RoleStatus, "")
	before := testkit.CloneRGBA(h.Image())

	// Change ONLY Border.Hairline without altering Overlay, Text.Muted, or other borders.
	next := base
	next.Border.Hairline = s.RGB(250, 20, 20)
	tokSig.Set(&next)
	if !h.FrameRequested() {
		t.Fatal("reduced-motion static loading arc did not request a repaint when only Border.Hairline changed")
	}
	h.Frame()

	// Inspect the leading arc region inside the status row.
	arcRect := treeInsetRect(ui.Rect{X: status.Bounds.X, Y: status.Bounds.Y, W: 36, H: status.Bounds.H}, 0)
	diffs := 0
	after := h.Image()
	for y := arcRect.Min.Y; y < arcRect.Max.Y; y++ {
		for x := arcRect.Min.X; x < arcRect.Max.X; x++ {
			if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
				diffs++
			}
		}
	}
	if diffs == 0 {
		t.Fatalf("reduced-motion static loading arc pixels did not update when Border.Hairline changed (status=%v, got %v)", status.Bounds, color.RGBA{})
	}
}

func BenchmarkMultiSelectHighlightStep(b *testing.B) {
	choices := make([]picker.SelectOption, 128)
	for i := range choices {
		choices[i] = picker.SelectOption{
			ID:          strconv.Itoa(i),
			Label:       fmt.Sprintf("Model %03d", i),
			Description: "Extended description text for row contrast and highlight measurement",
			Meta:        "128k",
		}
	}
	for _, popupSearch := range []bool{false, true} {
		name := "inline"
		role := ui.RoleComboBox
		if popupSearch {
			name = "popup-search"
			role = ui.RolePopUpButton
		}
		b.Run(name, func(b *testing.B) {
			ids := ui.NewSignalFunc([]string{"0"}, slices.Equal)
			query := ui.NewSignal("")
			h := testkit.New(b, func() {
				ui.Column().Style(s.Width(360), s.Padding(12)).Children(func() {
					picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
						SelectOptions: picker.SelectOptions{
							Label:       prop.Str("Models"),
							Query:       query,
							PopupSearch: popupSearch,
						},
					})
				})
			}, testkit.WithSize(420, 420), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			h.ClickAt(h.MustAccessByRole(role, "Models").Bounds.Center())
			h.Frame()
			h.Key(0, ui.KeyDown)
			h.Frame()
			b.ResetTimer()
			for b.Loop() {
				h.Key(0, ui.KeyDown)
				h.Key(0, ui.KeyUp)
			}
		})
	}
}

func BenchmarkPopupSearchLoadingInput(b *testing.B) {
	choices := make([]picker.SelectOption, 4000)
	for i := range choices {
		choices[i] = picker.SelectOption{
			ID:          strconv.Itoa(i),
			Label:       fmt.Sprintf("Option %04d", i),
			Description: "Catalog entry suppressed while loading",
			Meta:        "v1",
		}
	}
	sel := ui.NewSignal("0")
	query := ui.NewSignal("")
	loading := ui.NewSignal(true)
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(360), s.Padding(12)).Children(func() {
			picker.Select(sel, choices, picker.SelectOptions{
				Label:       prop.Str("Models"),
				Query:       query,
				PopupSearch: true,
				Loading:     loading.Get,
			})
		})
	}, testkit.WithSize(420, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.ClickAt(h.MustAccessByRole(ui.RolePopUpButton, "Models").Bounds.Center())
	h.Frame()
	b.ResetTimer()
	i := 0
	for b.Loop() {
		if i&1 == 0 {
			query.Set("a")
		} else {
			query.Set("b")
		}
		i++
		h.Frame()
	}
}
