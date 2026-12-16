package picker_test

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type multiTestMode struct {
	name  string
	popup bool
	role  ui.AccessRole
}

var multiTestModes = []multiTestMode{
	{"inline", false, ui.RoleComboBox},
	{"popup-search", true, ui.RolePopUpButton},
}

func emptyMultiSelectChoices(n int) []picker.SelectOption {
	choices := make([]picker.SelectOption, n)
	for i := range choices {
		id := strconv.Itoa(i)
		choices[i] = picker.SelectOption{ID: id, Label: "Option " + id}
	}
	return choices
}

func itemChoices(n int, grouped, variable bool) []picker.SelectOption {
	out := make([]picker.SelectOption, n)
	for i := range out {
		opt := picker.SelectOption{
			ID:    strconv.Itoa(i),
			Label: fmt.Sprintf("Item %03d", i),
		}
		if grouped {
			opt.Group = fmt.Sprintf("Group %02d", i/10)
		}
		if variable && i%4 == 0 {
			opt.Description = "Extra detail line for variable row height"
			opt.Meta = "v2"
		}
		out[i] = opt
	}
	return out
}

func mountMultiWindow(
	t *testing.T,
	choices *ui.Signal[[]picker.SelectOption],
	initialIDs []string,
	mode multiTestMode,
	w, hPx float32,
	opts picker.MultiSelectOptions,
) (*testkit.Harness, *ui.Signal[[]string], *ui.Signal[string]) {
	t.Helper()
	ids := ui.NewSignalFunc(slices.Clone(initialIDs), slices.Equal)
	query := ui.NewSignal("")
	if opts.Label == nil {
		opts.Label = prop.Str("Items")
	}
	opts.Query = query
	opts.PopupSearch = mode.popup
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
			picker.MultiSelect(ids, choices, opts)
		})
	}, testkit.WithSize(w, hPx), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	return h, ids, query
}

func countMountedOptions(h *testkit.Harness) int {
	n := 0
	for _, a := range h.AccessAll() {
		if a.Role == ui.RoleListItem {
			n++
		}
	}
	return n
}

func focusedOption(t *testing.T, h *testkit.Harness) ui.AccessInfo {
	t.Helper()
	for _, a := range h.AccessAll() {
		if a.Role == ui.RoleListItem && a.Focused {
			return a
		}
	}
	t.Fatal("no focused RoleListItem found")
	return ui.AccessInfo{}
}

func topVisibleOption(t *testing.T, h *testkit.Harness) ui.AccessInfo {
	t.Helper()
	var best ui.AccessInfo
	for _, a := range h.AccessAll() {
		if a.Role == ui.RoleListItem && !a.Offscreen && a.Bounds.H > 0 {
			if best.Name == "" || a.Bounds.Y < best.Bounds.Y {
				best = a
			}
		}
	}
	if best.Name == "" {
		t.Fatal("no visible RoleListItem found")
	}
	return best
}

func assertPopupAccessInvariants(t *testing.T, h *testkit.Harness, listLabel string, wantSetSize, maxMounted int) []ui.AccessInfo {
	t.Helper()
	var lists, items []ui.AccessInfo
	for _, a := range h.AccessAll() {
		switch a.Role {
		case ui.RoleList:
			lists = append(lists, a)
		case ui.RoleListItem:
			if a.Name == "" {
				t.Fatalf("empty RoleListItem leaked: %+v", a)
			}
			items = append(items, a)
		}
	}
	if len(lists) != 1 || lists[0].Name != listLabel || !lists[0].Selectable || !lists[0].Multiselectable {
		t.Fatalf("listbox semantics = %+v, want 1 selectable+multiselectable %q", lists, listLabel)
	}
	if maxMounted > 0 && len(items) > maxMounted {
		t.Fatalf("mounted RoleListItem count = %d, exceeds cap %d", len(items), maxMounted)
	}
	for _, it := range items {
		if !it.Selectable {
			t.Fatalf("option %q lost Selectable state: %+v", it.Name, it)
		}
		if wantSetSize > 0 && (it.SetSize != wantSetSize || it.PosInSet < 1 || it.PosInSet > wantSetSize) {
			t.Fatalf("option %q position = %d of %d, want 1..%d", it.Name, it.PosInSet, it.SetSize, wantSetSize)
		}
	}
	return items
}

func TestMultiSelectVirtualFirstEnterAfterFilterMaintainsViewport(t *testing.T) {
	for _, grouped := range []bool{false, true} {
		shape := "plain"
		if grouped {
			shape = "grouped"
		}
		choices := itemChoices(320, grouped, grouped)
		for _, mode := range multiTestModes {
			t.Run(shape+"/"+mode.name, func(t *testing.T) {
				choicesSig := ui.NewSignalFunc(choices, nil)
				h, ids, query := mountMultiWindow(t, choicesSig, []string{"12", "missing"}, mode, 520, 440, picker.MultiSelectOptions{
					Removable: true,
				})

				pickerClickRole(t, h.Tester, mode.role, "Items")
				h.Frame()
				for range 17 {
					h.Key(0, ui.KeyDown)
				}
				h.Scroll(h.MustAccessByRole(ui.RoleList, "Items").Bounds.Center(), 0, 180)
				h.Type("Item 31")
				h.SettleFrames(3)

				picked := focusedOption(t, h)
				if picked.Offscreen || !strings.HasPrefix(picked.Name, "Item 31") {
					t.Fatalf("pre-confirm focused option = %+v", picked)
				}
				pickedID := strings.TrimPrefix(picked.Name, "Item ")

				h.Key(0, ui.KeyEnter)
				h.SettleFrames(3)

				if query.Peek() != "" || !slices.Contains(ids.Peek(), pickedID) {
					t.Fatalf("first Enter state wrong: query=%q ids=%v wantID=%s", query.Peek(), ids.Peek(), pickedID)
				}
				if after := h.MustAccessByRole(ui.RoleListItem, picked.Name); !after.Focused || !after.Selected || after.Offscreen {
					t.Fatalf("after first Enter row %q lost viewport/focus: %+v", picked.Name, after)
				}
				if top := topVisibleOption(t, h); top.Name == "Item 000" {
					t.Fatalf("viewport jumped back to top (%q) after first Enter", top.Name)
				}
				if grouped {
					if _, ok := h.AccessByRole(ui.RoleHeading, "Group 31"); !ok {
						t.Fatal("missing Group 31 heading near confirmed row")
					}
				}
				h.MustAccessByRole(ui.RoleButton, "Remove missing")
				h.AssertClean()
			})
		}
	}
}

func TestMultiSelectVirtualThresholdCrossingsPreserveViewport(t *testing.T) {
	for _, grouped := range []bool{false, true} {
		shape := "plain"
		if grouped {
			shape = "grouped"
		}
		all := itemChoices(132, grouped, grouped)
		for _, mode := range multiTestModes {
			t.Run(shape+"/"+mode.name, func(t *testing.T) {
				wantLabel, wantID := "Item 119", "119"
				if mode.popup {
					wantLabel, wantID = "Item 120", "120"
				}
				opts := picker.MultiSelectOptions{Removable: true}

				// 129 -> 128 -> 129 stays on virtual viewport; close+reopen at 128 returns to eager.
				choicesSig := ui.NewSignalFunc(slices.Clone(all[:129]), nil)
				h, ids, _ := mountMultiWindow(t, choicesSig, []string{"12", "missing"}, mode, 520, 440, opts)
				pickerClickRole(t, h.Tester, mode.role, "Items")
				h.Frame()
				for range 120 {
					h.Key(0, ui.KeyDown)
				}
				h.SettleFrames(2)
				if row := h.MustAccessByRole(ui.RoleListItem, wantLabel); !row.Focused || row.Offscreen {
					t.Fatalf("initial 129 Down 120 row = %+v", row)
				}
				choicesSig.Set(slices.Clone(all[:128]))
				h.SettleFrames(3)
				if row := h.MustAccessByRole(ui.RoleListItem, wantLabel); !row.Focused || row.Offscreen {
					t.Fatalf("129->128 lost viewport/focus: %+v (top=%q)", row, topVisibleOption(t, h).Name)
				}
				choicesSig.Set(slices.Clone(all[:129]))
				h.SettleFrames(3)
				if row := h.MustAccessByRole(ui.RoleListItem, wantLabel); !row.Focused || row.Offscreen {
					t.Fatalf("128->129 back lost viewport/focus: %+v", row)
				}
				h.Key(0, ui.KeyEnter)
				if !slices.Contains(ids.Peek(), wantID) {
					t.Fatalf("Enter after 129->128->129 did not toggle %s: %v", wantID, ids.Peek())
				}
				h.Key(0, ui.KeyEscape)
				choicesSig.Set(slices.Clone(all[:128]))
				h.Frame()
				pickerClickRole(t, h.Tester, mode.role, "Items")
				h.Frame()
				if got := countMountedOptions(h); got != 128 {
					t.Fatalf("reopen at 128 mounted %d rows, want 128 (eager)", got)
				}
				h.AssertClean()

				// Reverse 128 -> 129 -> 128 -> 129 keeps active row on-screen before any key is pressed.
				choicesSig2 := ui.NewSignalFunc(slices.Clone(all[:128]), nil)
				h2, ids2, _ := mountMultiWindow(t, choicesSig2, []string{"12", "missing"}, mode, 520, 440, opts)
				pickerClickRole(t, h2.Tester, mode.role, "Items")
				h2.Frame()
				for range 120 {
					h2.Key(0, ui.KeyDown)
				}
				h2.SettleFrames(2)
				choicesSig2.Set(slices.Clone(all[:129]))
				h2.SettleFrames(3)
				if row := h2.MustAccessByRole(ui.RoleListItem, wantLabel); !row.Focused || row.Offscreen {
					t.Fatalf("128->129 active row not visible before key: %+v (top=%q)", row, topVisibleOption(t, h2).Name)
				}
				h2.Key(0, ui.KeyEnter)
				if !slices.Contains(ids2.Peek(), wantID) {
					t.Fatalf("Enter after 128->129 did not toggle %s: %v", wantID, ids2.Peek())
				}
				choicesSig2.Set(slices.Clone(all[:128]))
				h2.SettleFrames(2)
				choicesSig2.Set(slices.Clone(all[:129]))
				h2.SettleFrames(2)
				if row := h2.MustAccessByRole(ui.RoleListItem, wantLabel); !row.Focused || row.Offscreen {
					t.Fatalf("repeated 128<->129 lost active row: %+v", row)
				}
				h2.AssertClean()

				// Manual wheel scroll away from active row must not snap back on 128->129 or later refresh.
				choicesSig3 := ui.NewSignalFunc(slices.Clone(all[:128]), nil)
				h3, _, _ := mountMultiWindow(t, choicesSig3, []string{"12", "missing"}, mode, 520, 440, opts)
				pickerClickRole(t, h3.Tester, mode.role, "Items")
				h3.Frame()
				listCenter := h3.MustAccessByRole(ui.RoleList, "Items").Bounds.Center()
				h3.MoveTo(listCenter)
				h3.Key(0, ui.KeyDown)
				activeLabel := focusedOption(t, h3).Name
				h3.Scroll(listCenter, 0, 1400)
				h3.SettleFrames(2)
				if a := h3.MustAccessByRole(ui.RoleListItem, activeLabel); !a.Offscreen {
					t.Fatalf("setup expected active row %q offscreen after wheel scroll: %+v", activeLabel, a)
				}
				beforeTop := topVisibleOption(t, h3).Name
				choicesSig3.Set(slices.Clone(all[:129]))
				h3.SettleFrames(3)
				if a := h3.MustAccessByRole(ui.RoleListItem, activeLabel); !a.Focused || !a.Offscreen {
					t.Fatalf("128->129 pulled manually scrolled viewport back to %q: %+v", activeLabel, a)
				}
				if afterTop := topVisibleOption(t, h3).Name; afterTop == "Item 000" {
					t.Fatalf("128->129 reset manual scroll to top (was %q)", beforeTop)
				}
				choicesSig3.Set(slices.Clone(all[:131]))
				h3.SettleFrames(2)
				if a := h3.MustAccessByRole(ui.RoleListItem, activeLabel); !a.Focused || !a.Offscreen {
					t.Fatalf("data refresh pulled manually scrolled viewport back to %q", activeLabel)
				}
				h3.AssertClean()
			})
		}
	}
}

func TestMultiSelectVirtualWindowBeyond4096SemanticsAndInteraction(t *testing.T) {
	const total = 5000
	choices := make([]picker.SelectOption, total)
	for i := range choices {
		opt := picker.SelectOption{
			ID:    strconv.Itoa(i),
			Label: fmt.Sprintf("Option %04d", i),
			Group: fmt.Sprintf("Group %03d", i/20),
		}
		if i%5 == 0 {
			opt.Description = "Extended description wrapping onto additional detail for variable row height"
			opt.Meta = "v2"
		}
		if i%7 == 0 {
			opt.Icon = icons.Folder()
		}
		if i == 0 || i == 2 || i == total-1 || i == total-3 {
			opt.Disabled = true
		}
		choices[i] = opt
	}

	for _, mode := range multiTestModes {
		t.Run(mode.name, func(t *testing.T) {
			changes := 0
			choicesSig := ui.NewSignalFunc(choices, nil)
			h, ids, query := mountMultiWindow(t, choicesSig, []string{"0", "missing-old", strconv.Itoa(total - 2)}, mode, 460, 420, picker.MultiSelectOptions{
				SelectOptions: picker.SelectOptions{
					Label:         prop.Str("Choices"),
					MissingLabels: func() map[string]string { return map[string]string{"missing-old": "Archived"} },
					OnChange:      func() { changes++ },
				},
				Removable: true,
			})

			pickerClickRole(t, h.Tester, mode.role, "Choices")
			h.Frame()
			assertPopupAccessInvariants(t, h, "Choices", total, 24)
			if _, ok := h.AccessByRole(ui.RoleHeading, "Group 000"); !ok {
				t.Fatal("missing initial group heading")
			}
			opt0 := h.MustAccessByRole(ui.RoleListItem, "Option 0000")
			if !opt0.Disabled || !opt0.Selected || opt0.PosInSet != 1 || opt0.SetSize != total ||
				!strings.Contains(opt0.Description, "Extended description") || !strings.Contains(opt0.Description, "v2") {
				t.Fatalf("Option 0000 semantics = %+v", opt0)
			}
			h.MustAccessByRole(ui.RoleButton, "Remove Option 0000")
			h.MustAccessByRole(ui.RoleButton, "Remove Archived")

			// Single-match and multi-match filter near 5000 -> FIRST Enter must keep row visible & focused.
			tailID := strconv.Itoa(total - 2)
			tailLabel := fmt.Sprintf("Option %04d", total-2)
			h.Type(tailLabel)
			h.SettleFrames(2)
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(3)
			if slices.Contains(ids.Peek(), tailID) || query.Peek() != "" {
				t.Fatalf("single-result first Enter failed: ids=%v query=%q", ids.Peek(), query.Peek())
			}
			if row := h.MustAccessByRole(ui.RoleListItem, tailLabel); row.Offscreen || !row.Focused || row.Selected || row.PosInSet != total-1 {
				t.Fatalf("after single-result first Enter tail row = %+v", row)
			}

			h.Type("Option 49")
			h.SettleFrames(2)
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(3)
			if !slices.Contains(ids.Peek(), "4900") || query.Peek() != "" {
				t.Fatalf("multi-result first Enter failed: ids=%v query=%q", ids.Peek(), query.Peek())
			}
			if row := h.MustAccessByRole(ui.RoleListItem, "Option 4900"); row.Offscreen || !row.Focused || !row.Selected {
				t.Fatalf("after multi-result first Enter row = %+v", row)
			}

			// Jump to tail past 4096, repeated Enter toggles, disabled skip, hover gate, wheel+click, Tab chip, reopen.
			if !mode.popup {
				h.Key(0, ui.KeyEscape)
				h.Key(0, ui.KeyUp)
			} else {
				h.Type(tailLabel)
				h.Key(0, ui.KeyEnter)
			}
			h.SettleFrames(2)
			assertPopupAccessInvariants(t, h, "Choices", total, 24)
			tailRow := h.MustAccessByRole(ui.RoleListItem, tailLabel)
			if tailRow.Offscreen || !tailRow.Focused {
				t.Fatalf("tail row = %+v", tailRow)
			}
			beforeChanges := changes
			hadTail := slices.Contains(ids.Peek(), tailID)
			h.Key(0, ui.KeyEnter)
			if slices.Contains(ids.Peek(), tailID) == hadTail || changes != beforeChanges+1 {
				t.Fatalf("first tail toggle failed: ids=%v changes=%d", ids.Peek(), changes)
			}
			h.Key(0, ui.KeyEnter)
			if slices.Contains(ids.Peek(), tailID) != hadTail || changes != beforeChanges+2 {
				t.Fatalf("second tail toggle failed: ids=%v changes=%d", ids.Peek(), changes)
			}

			prevEnabledID := strconv.Itoa(total - 4)
			prevEnabledLabel := fmt.Sprintf("Option %04d", total-4)
			h.Key(0, ui.KeyUp)
			prevRow := h.MustAccessByRole(ui.RoleListItem, prevEnabledLabel)
			if prevRow.Offscreen || !prevRow.Focused || prevRow.PosInSet != total-3 {
				t.Fatalf("Up did not skip disabled row: %+v", prevRow)
			}

			prevPt := testkit.AccessCenter(prevRow)
			h.MoveTo(prevPt)
			h.MoveTo(ui.Point{X: prevPt.X + 4, Y: prevPt.Y})
			h.MoveTo(testkit.AccessCenter(tailRow))
			h.Frame()
			if row := h.MustAccessByRole(ui.RoleListItem, tailLabel); !row.Focused {
				t.Fatalf("pointer hover did not highlight %q: %+v", tailLabel, row)
			}
			h.Key(0, ui.KeyUp)
			h.Frame()
			h.Key(0, ui.KeyEnter)
			if !slices.Contains(ids.Peek(), prevEnabledID) {
				t.Fatalf("stationary pointer stole highlight or Enter missed %s: ids=%v", prevEnabledID, ids.Peek())
			}

			h.Scroll(h.MustAccessByRole(ui.RoleList, "Choices").Bounds.Center(), 0, -400)
			h.Frame()
			visible := assertPopupAccessInvariants(t, h, "Choices", total, 24)
			var clickTarget ui.AccessInfo
			for _, it := range visible {
				if !it.Offscreen && !it.Disabled && it.Bounds.H > 10 {
					clickTarget = it
					break
				}
			}
			if clickTarget.Name == "" {
				t.Fatal("no visible enabled option after wheel scroll")
			}
			beforeClick := len(ids.Peek())
			h.ClickAt(testkit.AccessCenter(clickTarget))
			h.Frame()
			if len(ids.Peek()) == beforeClick {
				t.Fatalf("clicking scrolled-in row %q did not toggle selection", clickTarget.Name)
			}

			focusedRemove := false
			for range 6 {
				h.Key(0, ui.KeyTab)
				if btn, ok := h.AccessByRole(ui.RoleButton, "Remove Archived"); ok && btn.Focused {
					focusedRemove = true
					break
				}
			}
			if !focusedRemove {
				t.Fatal("Remove Archived chip not reachable via Tab")
			}
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if slices.Contains(ids.Peek(), "missing-old") {
				t.Fatalf("Enter on unavailable chip did not remove missing-old: %v", ids.Peek())
			}

			h.Key(0, ui.KeyEscape)
			h.Frame()
			pickerClickRole(t, h.Tester, mode.role, "Choices")
			h.Frame()
			assertPopupAccessInvariants(t, h, "Choices", total, 24)
			if top := h.MustAccessByRole(ui.RoleListItem, "Option 0000"); top.Offscreen {
				t.Fatalf("reopened popup did not start at top: %+v", top)
			}
			h.AssertClean()
		})
	}
}

func TestMultiSelectVirtualFilterReorderStatusIMEAndEdgePlacement(t *testing.T) {
	for _, mode := range multiTestModes {
		t.Run(mode.name, func(t *testing.T) {
			choicesSig := ui.NewSignalFunc(itemChoices(300, false, false), nil)
			ids := ui.NewSignalFunc([]string{"ghost"}, slices.Equal)
			query := ui.NewSignal("")
			loading := ui.NewSignal(false)
			errText := ui.NewSignal("")
			mounted := ui.NewSignal(true)

			h := testkit.New(t, func() {
				ui.Show(mounted, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12), s.Justify(s.End)).Children(func() {
						picker.MultiSelect(ids, choicesSig, picker.MultiSelectOptions{
							SelectOptions: picker.SelectOptions{
								Label:          prop.Str("Items"),
								Variant:        picker.SelectMinimal,
								Placement:      picker.SelectAboveStart,
								PopupMaxHeight: 180,
								Query:          query,
								PopupSearch:    mode.popup,
								Loading:        loading.Get,
								Error:          errText.Get,
								MissingLabels:  func() map[string]string { return map[string]string{"ghost": "Stale Tag"} },
							},
						})
					})
				})
			}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			pickerClickRole(t, h.Tester, mode.role, "Items")
			h.Frame()
			trig := h.MustAccessByRole(mode.role, "Items")
			list := h.MustAccessByRole(ui.RoleList, "Items")
			if list.Bounds.Y < 10 || list.Bounds.Y+list.Bounds.H > trig.Bounds.Y+1 {
				t.Fatalf("upward popup out of bounds: trig=%+v list=%+v", trig.Bounds, list.Bounds)
			}
			fullHeight := list.Bounds.H
			assertPopupAccessInvariants(t, h, "Items", 300, 24)

			h.Type("Item 299")
			h.Frame()
			if filtered := assertPopupAccessInvariants(t, h, "Items", 1, 24); len(filtered) != 1 || filtered[0].Name != "Item 299" {
				t.Fatalf("filtered single item = %+v", filtered)
			}
			if shrunk := h.MustAccessByRole(ui.RoleList, "Items").Bounds.H; shrunk >= fullHeight-20 {
				t.Fatalf("virtual list did not shrink for 1 row: shrunk=%g full=%g", shrunk, fullHeight)
			}

			h.Key(ui.Cmd, ui.KeyA)
			h.Type("no-such-item")
			h.Frame()
			if countMountedOptions(h) != 0 || !h.HasText("No matching options") {
				t.Fatalf("empty filter state wrong: mounted=%d", countMountedOptions(h))
			}
			h.MustAccessByRole(ui.RoleButton, "Remove Stale Tag")
			h.Key(0, ui.KeyEnter)
			if !slices.Equal(ids.Peek(), []string{"ghost"}) {
				t.Fatalf("Enter on empty filter mutated ids: %v", ids.Peek())
			}

			if mode.popup {
				pickerClickRole(t, h.Tester, ui.RoleButton, "Clear selection")
			} else {
				h.Key(ui.Cmd, ui.KeyA)
				h.Key(0, ui.KeyBackspace)
			}
			h.Frame()
			assertPopupAccessInvariants(t, h, "Items", 300, 24)

			// IME Enter guard, committed selection, reorder, disable highlight clear + tail jump, status recovery.
			h.Compose("Item 250", 8)
			h.Key(0, ui.KeyEnter)
			if slices.Contains(ids.Peek(), "250") {
				t.Fatal("IME composition Enter prematurely toggled option")
			}
			h.Type("Item 250")
			h.Frame()
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(2)
			if !slices.Contains(ids.Peek(), "250") || query.Peek() != "" {
				t.Fatalf("post-IME Enter failed: ids=%v query=%q", ids.Peek(), query.Peek())
			}
			if row := h.MustAccessByRole(ui.RoleListItem, "Item 250"); !row.Focused || row.Offscreen {
				t.Fatalf("post-IME confirmed row not visible: %+v", row)
			}

			reordered := slices.Clone(choicesSig.Peek())
			reordered[0], reordered[250] = reordered[250], reordered[0]
			choicesSig.Set(reordered)
			h.Frame()
			h.Key(0, ui.KeyEnter)
			if slices.Contains(ids.Peek(), "250") {
				t.Fatalf("Enter after reorder toggled wrong row: %v", ids.Peek())
			}
			reordered = slices.Clone(choicesSig.Peek())
			reordered[0].Disabled = true
			choicesSig.Set(reordered)
			h.Frame()
			before := slices.Clone(ids.Peek())
			h.Key(0, ui.KeyEnter)
			if !slices.Equal(ids.Peek(), before) {
				t.Fatalf("Enter toggled newly disabled active option: %v", ids.Peek())
			}
			h.Key(0, ui.KeyUp)
			h.SettleFrames(2)
			if tail := h.MustAccessByRole(ui.RoleListItem, "Item 299"); tail.Offscreen || !tail.Focused {
				t.Fatalf("KeyUp after cleared highlight did not jump to tail: %+v", tail)
			}
			h.Key(0, ui.KeyEnter)
			if !slices.Contains(ids.Peek(), "299") {
				t.Fatalf("Enter after tail jump did not toggle 299: %v", ids.Peek())
			}

			loading.Set(true)
			h.Frame()
			if _, ok := h.AccessByRole(ui.RoleStatus, ""); !ok {
				t.Fatal("missing loading status")
			}
			loading.Set(false)
			errText.Set("Network error")
			h.Frame()
			if !h.HasText("Network error") {
				t.Fatal("missing error status")
			}
			errText.Set("")
			h.SetMode(theme.AppearanceBlack)
			h.SettleFrames(3)
			assertPopupAccessInvariants(t, h, "Items", 300, 24)
			if tail := h.MustAccessByRole(ui.RoleListItem, "Item 299"); tail.Offscreen || (mode.popup && !tail.Focused) {
				t.Fatalf("status recovery did not restore viewport: %+v", tail)
			}

			mounted.Set(false)
			h.SettleFrames(4)
			h.AssertClean()
		})
	}
}

func TestMultiSelectSmallCatalogKeepsEagerPath(t *testing.T) {
	choicesSig := ui.NewSignalFunc(emptyMultiSelectChoices(32), nil)
	for _, mode := range multiTestModes {
		t.Run(mode.name, func(t *testing.T) {
			h, _, _ := mountMultiWindow(t, choicesSig, nil, mode, 400, 320, picker.MultiSelectOptions{})
			pickerClickRole(t, h.Tester, mode.role, "Items")
			h.Frame()
			if got := countMountedOptions(h); got != 32 {
				t.Fatalf("32-option MultiSelect mounted %d rows, want 32 (eager)", got)
			}
			h.AssertClean()
		})
	}
}

func BenchmarkMultiSelectEmptyPopupOpen(b *testing.B) {
	sizes := []int{32, 128, 256, 512, 2048, 5000}
	forMultiSelectBenchModes(b, sizes, func(b *testing.B, popup bool, count int) {
		choices := emptyMultiSelectChoices(count)
		h, _, triggerPt, _ := mountMultiSelectBench(b, choices, nil, popup)
		checkOpen := func(want bool) {
			b.Helper()
			if _, ok := h.AccessByRole(ui.RoleList, ""); ok != want {
				b.Fatalf("popup open=%t, want %t", ok, want)
			}
		}

		checkOpen(false)
		h.ClickAt(triggerPt)
		checkOpen(true)
		if _, ok := h.AccessByRole(ui.RoleListItem, "Option 0"); !ok {
			b.Fatal("popup did not mount first visible option row")
		}
		mounted := countMountedOptions(h)
		h.Key(0, ui.KeyEscape)
		checkOpen(false)

		beforeMade := h.Stats().Made
		h.ClickAt(triggerPt)
		madeOnOpen := h.Stats().Made - beforeMade
		h.Key(0, ui.KeyEscape)
		checkOpen(false)

		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			h.ClickAt(triggerPt)
			b.StopTimer()
			checkOpen(true)
			h.Key(0, ui.KeyEscape)
			checkOpen(false)
			b.StartTimer()
		}
		b.ReportMetric(float64(mounted), "mounted-rows")
		b.ReportMetric(float64(madeOnOpen), "nodes-made")
	})
}

func BenchmarkMultiSelectPopupScroll(b *testing.B) {
	sizes := []int{32, 512, 2048}
	forMultiSelectBenchModes(b, sizes, func(b *testing.B, popup bool, count int) {
		choices := emptyMultiSelectChoices(count)
		h, _, triggerPt, _ := mountMultiSelectBench(b, choices, nil, popup)
		h.ClickAt(triggerPt)
		h.Frame()
		scrollPt := h.MustAccessByRole(ui.RoleList, "").Bounds.Center()
		opt0Before := h.MustAccessByRole(ui.RoleListItem, "Option 0")
		if opt0Before.Offscreen {
			b.Fatal("Option 0 initially offscreen")
		}

		// Verify outside the timed loop that wheel scroll actually moves the viewport.
		h.Scroll(scrollPt, 0, 180)
		h.Frame()
		if opt0After, ok := h.AccessByRole(ui.RoleListItem, "Option 0"); ok && !opt0After.Offscreen && opt0After.Bounds.Y >= opt0Before.Bounds.Y-1 {
			b.Fatalf("wheel scroll did not move viewport: before=%+v after=%+v", opt0Before.Bounds, opt0After.Bounds)
		}
		h.Scroll(scrollPt, 0, -180)
		h.Frame()
		if opt0Reset := h.MustAccessByRole(ui.RoleListItem, "Option 0"); opt0Reset.Offscreen {
			b.Fatalf("reverse wheel scroll did not return Option 0 into view: %+v", opt0Reset)
		}

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; b.Loop(); i++ {
			dy := float32(180)
			if i&1 == 1 {
				dy = -180
			}
			h.Scroll(scrollPt, 0, dy)
		}
		b.ReportMetric(float64(countMountedOptions(h)), "mounted-rows")
	})
}
