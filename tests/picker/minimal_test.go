package picker_test

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMinimalSelectPreservesNativeBehaviorAndIdentity(t *testing.T) {
	for _, search := range []bool{false, true} {
		for _, width := range []int{160, 640} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("search=%v/width=%d/dark=%v", search, width, dark), func(t *testing.T) {
					selected := ui.NewSignal("a")
					other := ui.NewSignal("b")
					query := ui.NewSignal("")
					changes := 0
					loading := ui.NewSignal(false)
					failed := ui.NewSignal(false)
					disabled := ui.NewSignal(false)
					mode := theme.AppearanceLight
					if dark {
						mode = theme.AppearanceDark
					}
					h := testkit.New(t, func() {
						ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(8), s.Gap(16)).Children(func() {
							o := picker.SelectOptions{
								Label:     prop.Str("Channel"),
								Variant:   picker.SelectMinimal,
								Clearable: true,
								Loading:   loading.Get,
								Error: func() string {
									if failed.Get() {
										return "Choices unavailable"
									}
									return ""
								},
								OnChange: func() { changes++ },
							}
							if search {
								o.Query = query
							}
							picker.Select(selected, []picker.SelectOption{
								{ID: "a", Label: "很长的中文名称 and an extended English selected label", Group: "Published"},
								{ID: "locked", Label: "Locked", Group: "Drafts", Disabled: true},
								{ID: "b", Label: "Beta", Group: "Drafts"},
							}, o).Disabled(disabled)
							picker.Select(other, pickerChoices(), picker.SelectOptions{Label: prop.Str("Other"), Variant: picker.SelectMinimal})
						})
					}, testkit.WithSize(float32(width), 500), testkit.WithMode(mode))

					role := ui.RolePopUpButton
					if search {
						role = ui.RoleComboBox
					}
					node, ok := h.AccessByRole(role, "Channel")
					if !ok || node.Bounds.X < 8 || node.Bounds.X+node.Bounds.W > float32(width-7) {
						t.Fatalf("minimal trigger escaped: %v", node.Bounds)
					}
					pickerClickRole(t, h.Tester, role, "Channel")
					if search {
						h.Type("Beta")
						if query.Peek() != "Beta" || changes != 0 || selected.Peek() != "a" {
							t.Fatalf("typing reset editor or confirmed a value: query=%q selected=%q changes=%d", query.Peek(), selected.Peek(), changes)
						}
					} else {
						h.Key(0, ui.KeyDown)
					}
					h.Key(0, ui.KeyEnter)
					if selected.Peek() != "b" || other.Peek() != "b" || changes != 1 {
						t.Fatalf("native confirmation/instance boundary failed: %q/%q/%d", selected.Peek(), other.Peek(), changes)
					}
					for _, unavailable := range []string{"loading", "error"} {
						loading.Set(unavailable == "loading")
						failed.Set(unavailable == "error")
						h.Frame()
						pickerClickRole(t, h.Tester, role, "Channel")
						if loading.Peek() && !h.HasText("正在读取选项…") {
							t.Fatalf("missing loading state: %v", h.Texts())
						}
						if failed.Peek() && !h.HasText("Choices unavailable") {
							t.Fatal("missing failure")
						}
						h.Key(0, ui.KeyDown)
						h.Key(0, ui.KeyEnter)
						h.Key(0, ui.KeyEscape)
						if selected.Peek() != "b" || changes != 1 {
							t.Fatal("unavailable options changed value")
						}
					}
					loading.Set(false)
					failed.Set(false)
					h.Frame()
					if search {
						pickerClickRole(t, h.Tester, role, "Channel")
						h.Type("no result")
						if !h.HasText("没有匹配项") {
							t.Fatal("missing empty state")
						}
						h.Key(0, ui.KeyEscape)
					}
					h.MustClick("清空选择")
					if selected.Peek() != "" || query.Peek() != "" || changes != 2 || other.Peek() != "b" {
						t.Fatal("clear crossed instance boundaries")
					}
					disabled.Set(true)
					h.Frame()
					pickerClickRole(t, h.Tester, role, "Channel")
					if n, _ := h.AccessByRole(role, "Channel"); n.Expanded {
						t.Fatal("disabled popup opened")
					}
				})
			}
		}
	}
}

func TestMinimalMultiSelectRetainsChipsSearchAndClear(t *testing.T) {
	ids := ui.NewSignalFunc([]string{"a", "missing"}, slices.Equal)
	query := ui.NewSignal("")
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(220)).Children(func() {
			picker.MultiSelect(ids, pickerChoices(), picker.MultiSelectOptions{
				SelectOptions: picker.SelectOptions{
					Label:         prop.Str("Choices"),
					Variant:       picker.SelectMinimal,
					Query:         query,
					Clearable:     true,
					MissingLabels: func() map[string]string { return map[string]string{"missing": "Original unavailable choice"} },
					OnChange:      func() { changes++ },
				},
				Removable: true,
			})
		})
	}, testkit.WithSize(240, 500))

	if !h.HasText("Original unavailable choice") {
		t.Fatal("minimal trigger missing out-of-catalog chip label")
	}
	if _, hasSingleRemove := h.AccessByRole(ui.RoleButton, "移除 Original unavailable choice"); hasSingleRemove {
		t.Fatal("minimal trigger chip unexpectedly exposed per-chip remove button")
	}
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choices")
	h.Type("Gamma")
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(ids.Peek(), []string{"a", "missing", "c"}) || changes != 1 {
		t.Fatal("minimal multiple confirmation failed")
	}
	if node, _ := h.AccessByRole(ui.RoleComboBox, "Choices"); !node.Expanded {
		t.Fatal("minimal multiple confirmation closed popup")
	}
	h.Key(0, ui.KeyEscape)
	h.MustClick("清空选择")
	if len(ids.Peek()) != 0 || changes != 2 {
		t.Fatalf("minimal clear-all failed: ids=%v changes=%d", ids.Peek(), changes)
	}
}

func TestMinimalPopupKeepsLongChoicesReadable(t *testing.T) {
	for _, search := range []bool{false, true} {
		for _, width := range []int{200, 640} {
			selected := ui.NewSignal("stable")
			query := ui.NewSignal("")
			long := "Preview — extended seasonal observations and reference appendices"
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
					o := picker.SelectOptions{Label: prop.Str("Channel"), Variant: picker.SelectMinimal}
					if search {
						o.Query = query
					}
					picker.Select(selected, []picker.SelectOption{{ID: "stable", Label: "Stable"}, {ID: "preview", Label: long}}, o)
				})
			}, testkit.WithSize(float32(width), 500))

			role := ui.RolePopUpButton
			if search {
				role = ui.RoleComboBox
			}
			trigger, _ := h.AccessByRole(role, "Channel")
			pickerClickRole(t, h.Tester, role, "Channel")
			choice, ok := h.Find(long)
			if !ok || choice.X < 0 || choice.X+choice.W > float32(width) {
				t.Fatalf("popup escaped narrow viewport: %v", choice)
			}
			if width == 640 && (choice.W <= trigger.Bounds.W || choice.H > 100) {
				t.Fatalf("short trigger squeezed the long candidate: trigger=%v choice=%v", trigger.Bounds, choice)
			}
		}
	}
}

func TestMinimalSearchCollapsesWithoutReplacingItsEditor(t *testing.T) {
	selected := ui.NewSignal("stable")
	query := ui.NewSignal("")
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12), s.Gap(20)).Children(func() {
			picker.Select(selected, []picker.SelectOption{{ID: "stable", Label: "Stable"}}, picker.SelectOptions{
				Label:     prop.Str("Channel"),
				Variant:   picker.SelectMinimal,
				Query:     query,
				Clearable: true,
				OnChange:  func() { changes++ },
			})
			ui.Button("Next")
		})
	}, testkit.WithSize(640, 400))

	closed, _ := h.AccessByRole(ui.RoleGroup, "Channel")
	if closed.Bounds.W > 200 {
		t.Fatalf("idle search editor added empty width: %v", closed.Bounds)
	}
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Channel")
	h.Type("draft")
	h.Key(ui.Cmd, ui.KeyA)
	h.Key(0, ui.KeyBackspace)
	h.MustClick("Next")
	collapsed, _ := h.AccessByRole(ui.RoleGroup, "Channel")
	if query.Peek() != "" || collapsed.Bounds.W > closed.Bounds.W+1 {
		t.Fatal("empty editor did not return to compact geometry")
	}
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Channel")
	h.Key(ui.Cmd, ui.KeyZ)
	if query.Peek() != "draft" || selected.Peek() != "stable" || changes != 0 {
		t.Fatalf("collapse replaced editor history or selection: query=%q selected=%q changes=%d", query.Peek(), selected.Peek(), changes)
	}
}

func TestMinimalSingleSearchWithoutClearKeepsLongValueOnOneRow(t *testing.T) {
	for _, width := range []int{160, 280, 640} {
		selected := ui.NewSignal("long")
		query := ui.NewSignal("")
		clicks := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(8)).Children(func() {
				picker.Select(selected, []picker.SelectOption{{ID: "long", Label: "很长的父会话标题 — Improve the change review workflow"}}, picker.SelectOptions{
					Label:   prop.Str("Parent"),
					Variant: picker.SelectMinimal,
					Query:   query,
				})
				ui.Button("Next").OnClick(func() { clicks++ })
			})
		}, testkit.WithSize(float32(width), 300))

		idle, _ := h.AccessByRole(ui.RoleGroup, "Parent")
		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Parent")
		focused, _ := h.AccessByRole(ui.RoleGroup, "Parent")
		if idle.Bounds.H != 24 || focused.Bounds.H != idle.Bounds.H {
			t.Fatalf("width=%d single value wrapped: %v -> %v", width, idle.Bounds, focused.Bounds)
		}
		h.Key(0, ui.KeyEscape)
		next, ok := h.AccessByRole(ui.RoleButton, "Next")
		if !ok {
			t.Fatal("missing following action")
		}
		h.ClickAt(ui.Point{X: next.Bounds.X + next.Bounds.W/2, Y: next.Bounds.Y + next.Bounds.H/2})
		after, _ := h.AccessByRole(ui.RoleGroup, "Parent")
		if clicks != 1 || after.Bounds.H != idle.Bounds.H {
			t.Fatalf("width=%d focus loss moved following action: clicks=%d, %v -> %v", width, clicks, idle.Bounds, after.Bounds)
		}
	}
}

func TestMinimalSearchFocusPreservesCompactWidthAndBreathingRoom(t *testing.T) {
	for _, initial := range []string{"stable", "preview", ""} {
		for _, width := range []int{200, 640} {
			selected := ui.NewSignal(initial)
			query := ui.NewSignal("")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
					picker.Select(selected, []picker.SelectOption{
						{ID: "stable", Label: "Stable"},
						{ID: "preview", Label: "Preview — extended seasonal observations and reference appendices"},
					}, picker.SelectOptions{Label: prop.Str("Channel"), Variant: picker.SelectMinimal, Query: query, Clearable: true})
				})
			}, testkit.WithSize(float32(width), 240), testkit.WithMode(theme.AppearanceDark))

			idle, ok := h.AccessByRole(ui.RoleGroup, "Channel")
			if !ok || idle.Bounds.H != 24 {
				t.Fatalf("initial=%q width=%d unexpected idle bounds: %v", initial, width, idle.Bounds)
			}
			if initial == "" && idle.Bounds.W > 140 {
				t.Fatalf("width=%d empty minimal search bloated to %v", width, idle.Bounds)
			}
			if initial == "stable" && idle.Bounds.W > 140 {
				t.Fatalf("width=%d short minimal search bloated to %v", width, idle.Bounds)
			}
			if initial != "" {
				label := "Stable"
				if initial == "preview" {
					label = "Preview — extended seasonal observations and reference appendices"
				}
				textRect := h.MustFind(label)
				if textRect.X-idle.Bounds.X < 7 {
					t.Fatalf("initial=%q width=%d lacks leading hover breathing room: group=%v text=%v", initial, width, idle.Bounds, textRect)
				}
			}
			pickerClickRole(t, h.Tester, ui.RoleComboBox, "Channel")
			focused, _ := h.AccessByRole(ui.RoleGroup, "Channel")
			if focused.Bounds != idle.Bounds {
				t.Fatalf("initial=%q width=%d focus inflated/wrapped trigger: %v -> %v", initial, width, idle.Bounds, focused.Bounds)
			}
			h.Type("Pre")
			typing, _ := h.AccessByRole(ui.RoleGroup, "Channel")
			if typing.Bounds.H != 24 {
				t.Fatalf("initial=%q width=%d typing wrapped: %v", initial, width, typing.Bounds)
			}
			if width == 640 {
				if initial == "preview" {
					if typing.Bounds != focused.Bounds {
						t.Fatalf("initial=%q short query shifted trigger from open summary width: focused=%v typing=%v", initial, focused.Bounds, typing.Bounds)
					}
				} else if typing.Bounds.W > 180 {
					t.Fatalf("initial=%q short query bloated trigger: %v", initial, typing.Bounds)
				}
			}
		}
	}
}

func TestMinimalDisabledDoesNotHighlightOnHover(t *testing.T) {
	for _, inherited := range []bool{false, true} {
		for _, search := range []bool{false, true} {
			t.Run(fmt.Sprintf("inherited=%v/search=%v", inherited, search), func(t *testing.T) {
				selected := ui.NewSignal("stable")
				query := ui.NewSignal("")
				disabled := ui.NewSignal(true)
				h := testkit.New(t, func() {
					col := ui.Column().Style(s.Dynamic(func() s.Attr {
						return s.Of(s.Size(s.Fill, s.Fill), s.Background(theme.TokensOf().Get().Surface.Base), s.Padding(12))
					}))
					if inherited {
						col.Disabled(disabled)
					}
					col.Children(func() {
						o := picker.SelectOptions{Label: prop.Str("Channel"), Variant: picker.SelectMinimal}
						if search {
							o.Query = query
						}
						el := picker.Select(selected, []picker.SelectOption{{ID: "stable", Label: "Stable"}}, o)
						if !inherited {
							el.Disabled(disabled)
						}
					})
				}, testkit.WithSize(320, 120), testkit.WithMode(theme.AppearanceDark))

				grp, ok := h.AccessByRole(ui.RoleGroup, "Channel")
				if !ok || !grp.Disabled {
					t.Fatal("missing disabled channel group")
				}
				px, py := int(grp.Bounds.X+3), int(grp.Bounds.Y+3)
				resting := h.Image().RGBAAt(px, py)
				h.MoveTo(ui.Point{X: grp.Bounds.X + 16, Y: grp.Bounds.Y + 12})
				if got := h.Image().RGBAAt(px, py); got != resting {
					t.Fatalf("disabled minimal select changed background on hover: %v -> %v", resting, got)
				}
				disabled.Set(false)
				h.Frame()
				h.MoveTo(ui.Point{X: grp.Bounds.X + 16, Y: grp.Bounds.Y + 12})
				if got := h.Image().RGBAAt(px, py); got == resting {
					t.Fatal("enabled minimal select did not show hover background at left breathing room")
				}
			})
		}
	}
}

func TestMinimalSearchReservesEditorSpaceDuringComposition(t *testing.T) {
	for _, initial := range []string{"stable", "long", ""} {
		for _, width := range []int{160, 320} {
			t.Run(fmt.Sprintf("selected=%q/width=%d", initial, width), func(t *testing.T) {
				selected := ui.NewSignal(initial)
				query := ui.NewSignal("")
				changes := 0
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
						picker.Select(selected, []picker.SelectOption{
							{ID: "stable", Label: "Stable"},
							{ID: "long", Label: "A long selected label that fills the available row"},
							{ID: "preview", Label: "预览"},
						}, picker.SelectOptions{
							Label:     prop.Str("Channel"),
							Variant:   picker.SelectMinimal,
							Query:     query,
							Clearable: true,
							OnChange:  func() { changes++ },
						})
					})
				}, testkit.WithSize(float32(width), 240))

				pickerClickRole(t, h.Tester, ui.RoleComboBox, "Channel")
				before, _ := h.AccessByRole(ui.RoleComboBox, "Channel")
				h.Compose("预览", 2)
				composing, _ := h.AccessByRole(ui.RoleComboBox, "Channel")
				if composing.Bounds.W < 72 || composing.Bounds.H != 24 || composing.Bounds.X+composing.Bounds.W > float32(width-12) {
					t.Fatalf("composition has no bounded editing space: %v", composing.Bounds)
				}
				if query.Peek() != "" || selected.Peek() != initial || changes != 0 {
					t.Fatalf("preedit changed values: %q/%q/%d", query.Peek(), selected.Peek(), changes)
				}
				h.Compose("", 0)
				cancelled, _ := h.AccessByRole(ui.RoleComboBox, "Channel")
				if cancelled.Bounds != before.Bounds {
					t.Fatalf("cancelled composition did not restore compact bounds: %v -> %v", before.Bounds, cancelled.Bounds)
				}
				h.Compose("预览", 2)
				h.Type("预览")
				h.Key(0, ui.KeyEnter)
				if selected.Peek() != "preview" || query.Peek() != "" || changes != 1 {
					t.Fatalf("committed composition could not select normally: %q/%q/%d", selected.Peek(), query.Peek(), changes)
				}
			})
		}
	}
}

func TestSelectFlushLeadingAndReduceMotion(t *testing.T) {
	t.Run("FlushLeading removes leading inset only on SelectMinimal", func(t *testing.T) {
		s1, s2, s3, s4 := ui.NewSignal("a"), ui.NewSignal("a"), ui.NewSignal("a"), ui.NewSignal("a")
		q1, q2 := ui.NewSignal(""), ui.NewSignal("")
		choices := []picker.SelectOption{{ID: "a", Label: "Alpha"}}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
				picker.Select(s1, choices, picker.SelectOptions{Label: prop.Str("MinDefault"), Variant: picker.SelectMinimal})
				picker.Select(s2, choices, picker.SelectOptions{Label: prop.Str("MinFlush"), Variant: picker.SelectMinimal, FlushLeading: true})
				picker.Select(s3, choices, picker.SelectOptions{Label: prop.Str("PopDefault"), Variant: picker.SelectMinimal, Query: q1, PopupSearch: true})
				picker.Select(s4, choices, picker.SelectOptions{Label: prop.Str("PopFlush"), Variant: picker.SelectMinimal, Query: q2, PopupSearch: true, FlushLeading: true})
			})
		}, testkit.WithSize(300, 240))

		minDef := h.MustAccessByRole(ui.RolePopUpButton, "MinDefault")
		minFlush := h.MustAccessByRole(ui.RolePopUpButton, "MinFlush")
		if minFlush.Bounds.W >= minDef.Bounds.W-4 {
			t.Fatalf("FlushLeading did not remove leading inset on SelectMinimal: defaultW=%.1f flushW=%.1f", minDef.Bounds.W, minFlush.Bounds.W)
		}
		popDef := h.MustAccessByRole(ui.RolePopUpButton, "PopDefault")
		popFlush := h.MustAccessByRole(ui.RolePopUpButton, "PopFlush")
		if popFlush.Bounds.W >= popDef.Bounds.W-4 {
			t.Fatalf("FlushLeading did not remove leading inset on PopupSearch SelectMinimal: defaultW=%.1f flushW=%.1f", popDef.Bounds.W, popFlush.Bounds.W)
		}
	})

	t.Run("ReduceMotion stops loading spinner frames in Select and TreeSelect", func(t *testing.T) {
		for _, reduced := range []bool{false, true} {
			t.Run(fmt.Sprintf("reduced=%t", reduced), func(t *testing.T) {
				sel := ui.NewSignal("")
				h := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
						picker.Select(sel, []picker.SelectOption(nil), picker.SelectOptions{
							Label:   prop.Str("Choices"),
							Loading: prop.True,
						})
					})
				}, testkit.WithSize(300, 240), testkit.WithReduceMotion(reduced))
				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
				h.Frame()
				if !h.HasText("正在读取选项…") {
					t.Fatalf("missing loading text: %v", h.Texts())
				}
				if reduced && h.FrameRequested() {
					t.Fatal("Select with ReduceMotion: true kept scheduling loading spinner frames")
				}
				first := bytes.Clone(h.Image().Pix)
				h.Advance(250 * time.Millisecond)
				if moved := !bytes.Equal(first, h.Image().Pix); moved == reduced {
					t.Fatalf("Select loading spinner animated=%t under reduced=%t", moved, reduced)
				}

				treeVal := ui.NewSignal("")
				var treeState picker.TreeSelectState
				h2 := testkit.New(t, func() {
					ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
						picker.TreeSelect(treeVal, &treeState, []picker.TreeSelectNode(nil), picker.TreeSelectOptions{
							Label:   prop.Str("Tree"),
							Loading: prop.True,
						})
					})
				}, testkit.WithSize(300, 240), testkit.WithReduceMotion(reduced))
				pickerClickRole(t, h2.Tester, ui.RolePopUpButton, "Tree")
				h2.Frame()
				if !h2.HasText("正在读取选项…") {
					t.Fatalf("missing tree loading text: %v", h2.Texts())
				}
				if reduced && h2.FrameRequested() {
					t.Fatal("TreeSelect with ReduceMotion: true kept scheduling loading spinner frames")
				}
				first2 := bytes.Clone(h2.Image().Pix)
				h2.Advance(250 * time.Millisecond)
				if moved := !bytes.Equal(first2, h2.Image().Pix); moved == reduced {
					t.Fatalf("TreeSelect loading spinner animated=%t under reduced=%t", moved, reduced)
				}
			})
		}
	})
}
