package picker_test

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMinimalSelectPreservesNativeBehaviorAndIdentity(t *testing.T) {
	for _, search := range []bool{false, true} {
		for _, width := range []int{160, 640} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("search=%v/width=%d/dark=%v", search, width, dark), func(t *testing.T) {
					selected, other, query := "a", "b", ""
					changes := 0
					variant := picker.SelectMinimal
					loading, failed, disabled := false, false, false
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(dark))
						ui.Column(c).Fill().Padding(8).Gap(16).Children(func() {
							o := picker.SelectOptions{Label: "Channel", Variant: variant, Clearable: true, Loading: loading, Disabled: disabled, OnChange: func() { changes++ }}
							if search {
								o.Query = &query
							}
							if failed {
								o.Error = "Choices unavailable"
							}
							c.Key("first")
							picker.Select(c, &selected, []picker.SelectOption{
								{ID: "a", Label: "很长的中文名称 and an extended English selected label", Group: "Published"},
								{ID: "locked", Label: "Locked", Group: "Drafts", Disabled: true},
								{ID: "b", Label: "Beta", Group: "Drafts"},
							}, o)
							c.Key("second")
							picker.Select(c, &other, pickerChoices(), picker.SelectOptions{Label: "Other", Variant: picker.SelectMinimal})
						})
					}, width, 500)
					role := ui.RolePopUpButton
					if search {
						role = ui.RoleComboBox
					}
					node, ok := tt.AccessByRole(role, "Channel")
					if !ok || node.Bounds.X < 8 || node.Bounds.X+node.Bounds.W > float32(width-7) {
						t.Fatalf("minimal trigger escaped: %v", node.Bounds)
					}
					pickerClickRole(t, tt, role, "Channel")
					if search {
						tt.Type("Beta")
						// Appearance changes retain the editor, query and popup identity.
						variant = picker.SelectDefault
						tt.Frame()
						variant = picker.SelectMinimal
						tt.Frame()
						if query != "Beta" || changes != 0 || selected != "a" {
							t.Fatalf("appearance reset editor or confirmed a value: query=%q selected=%q changes=%d", query, selected, changes)
						}
					} else {
						tt.Key(0, ui.KeyDown)
					}
					tt.Key(0, ui.KeyEnter)
					if selected != "b" || other != "b" || changes != 1 {
						t.Fatalf("native confirmation/instance boundary failed: %q/%q/%d", selected, other, changes)
					}
					for _, unavailable := range []string{"loading", "error"} {
						loading, failed = unavailable == "loading", unavailable == "error"
						tt.Frame()
						pickerClickRole(t, tt, role, "Channel")
						if loading && !tt.HasText("正在读取选项…") {
							t.Fatalf("missing loading state: %v", tt.Texts())
						}
						if failed && !tt.HasText("Choices unavailable") {
							t.Fatal("missing failure")
						}
						tt.Key(0, ui.KeyDown)
						tt.Key(0, ui.KeyEnter)
						tt.Key(0, ui.KeyEscape)
						if selected != "b" || changes != 1 {
							t.Fatal("unavailable options changed value")
						}
					}
					loading, failed = false, false
					tt.Frame()
					if search {
						pickerClickRole(t, tt, role, "Channel")
						tt.Type("no result")
						if !tt.HasText("没有匹配项") {
							t.Fatal("missing empty state")
						}
						tt.Key(0, ui.KeyEscape)
					}
					if err := tt.Click("清空选择"); err != nil {
						t.Fatal(err)
					}
					if selected != "" || query != "" || changes != 2 || other != "b" {
						t.Fatal("clear crossed instance boundaries")
					}
					disabled = true
					tt.Frame()
					pickerClickRole(t, tt, role, "Channel")
					if n, _ := tt.AccessByRole(role, "Channel"); n.Expanded {
						t.Fatal("disabled popup opened")
					}
				})
			}
		}
	}
}

func TestMinimalMultiSelectRetainsChipsSearchAndClear(t *testing.T) {
	ids, query := []string{"a", "missing"}, ""
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(220).Children(func() {
			picker.MultiSelect(c, &ids, pickerChoices(), picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{
				Label: "Choices", Variant: picker.SelectMinimal, Query: &query, Clearable: true,
				MissingLabels: map[string]string{"missing": "Original unavailable choice"}, OnChange: func() { changes++ },
			}, Removable: true})
		})
	}, 240, 500)
	if !tt.HasText("Original unavailable choice") {
		t.Fatal("minimal trigger missing out-of-catalog chip label")
	}
	if _, hasSingleRemove := tt.AccessByRole(ui.RoleButton, "移除 Original unavailable choice"); hasSingleRemove {
		t.Fatal("minimal trigger chip unexpectedly exposed per-chip remove button")
	}
	pickerClickRole(t, tt, ui.RoleComboBox, "Choices")
	tt.Type("Gamma")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(ids, []string{"a", "missing", "c"}) || changes != 1 {
		t.Fatal("minimal multiple confirmation failed")
	}
	if node, _ := tt.AccessByRole(ui.RoleComboBox, "Choices"); !node.Expanded {
		t.Fatal("minimal multiple confirmation closed popup")
	}
	tt.Key(0, ui.KeyEscape)
	if err := tt.Click("清空选择"); err != nil {
		t.Fatal(err)
	}
	if len(ids) != 0 || changes != 2 {
		t.Fatalf("minimal clear-all failed: ids=%v changes=%d", ids, changes)
	}
}

func TestMinimalPopupKeepsLongChoicesReadable(t *testing.T) {
	for _, search := range []bool{false, true} {
		for _, width := range []int{200, 640} {
			selected, query := "stable", ""
			long := "Preview — extended seasonal observations and reference appendices"
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(12).Children(func() {
					o := picker.SelectOptions{Label: "Channel", Variant: picker.SelectMinimal}
					if search {
						o.Query = &query
					}
					picker.Select(c, &selected, []picker.SelectOption{{ID: "stable", Label: "Stable"}, {ID: "preview", Label: long}}, o)
				})
			}, width, 500)
			role := ui.RolePopUpButton
			if search {
				role = ui.RoleComboBox
			}
			trigger, _ := tt.AccessByRole(role, "Channel")
			pickerClickRole(t, tt, role, "Channel")
			choice, ok := tt.Find(long)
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
	selected, query := "stable", ""
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Gap(20).Children(func() {
			picker.Select(c, &selected, []picker.SelectOption{{ID: "stable", Label: "Stable"}}, picker.SelectOptions{
				Label: "Channel", Variant: picker.SelectMinimal, Query: &query, Clearable: true, OnChange: func() { changes++ },
			})
			ui.Button(c, "Next")
		})
	}, 640, 400)
	closed, _ := tt.AccessByRole(ui.RoleGroup, "Channel")
	if closed.Bounds.W > 200 {
		t.Fatalf("idle search editor added empty width: %v", closed.Bounds)
	}
	pickerClickRole(t, tt, ui.RoleComboBox, "Channel")
	tt.Type("draft")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	collapsed, _ := tt.AccessByRole(ui.RoleGroup, "Channel")
	if query != "" || collapsed.Bounds.W > closed.Bounds.W+1 {
		t.Fatal("empty editor did not return to compact geometry")
	}
	pickerClickRole(t, tt, ui.RoleComboBox, "Channel")
	tt.Key(ui.Cmd, ui.KeyZ)
	if query != "draft" || selected != "stable" || changes != 0 {
		t.Fatalf("collapse replaced editor history or selection: query=%q selected=%q changes=%d", query, selected, changes)
	}
}

func TestMinimalSingleSearchWithoutClearKeepsLongValueOnOneRow(t *testing.T) {
	for _, width := range []int{160, 280, 640} {
		selected, query := "long", ""
		clicks := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(8).Children(func() {
				picker.Select(c, &selected, []picker.SelectOption{{ID: "long", Label: "很长的父会话标题 — Improve the change review workflow"}}, picker.SelectOptions{Label: "Parent", Variant: picker.SelectMinimal, Query: &query})
				ui.Button(c, "Next").OnClick(func() { clicks++ })
			})
		}, width, 300)
		idle, _ := tt.AccessByRole(ui.RoleGroup, "Parent")
		pickerClickRole(t, tt, ui.RoleComboBox, "Parent")
		focused, _ := tt.AccessByRole(ui.RoleGroup, "Parent")
		if idle.Bounds.H != 24 || focused.Bounds.H != idle.Bounds.H {
			t.Fatalf("width=%d single value wrapped: %v -> %v", width, idle.Bounds, focused.Bounds)
		}
		tt.Key(0, ui.KeyEscape)
		next, ok := tt.AccessByRole(ui.RoleButton, "Next")
		if !ok {
			t.Fatal("missing following action")
		}
		tt.ClickAt(next.Bounds.X+next.Bounds.W/2, next.Bounds.Y+next.Bounds.H/2)
		after, _ := tt.AccessByRole(ui.RoleGroup, "Parent")
		if clicks != 1 || after.Bounds.H != idle.Bounds.H {
			t.Fatalf("width=%d focus loss moved following action: clicks=%d, %v -> %v", width, clicks, idle.Bounds, after.Bounds)
		}
	}
}

func TestMinimalSearchFocusPreservesCompactWidthAndBreathingRoom(t *testing.T) {
	for _, initial := range []string{"stable", "preview", ""} {
		for _, width := range []int{200, 640} {
			selected, query := initial, ""
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Fill().Padding(12).Children(func() {
					picker.Select(c, &selected, []picker.SelectOption{
						{ID: "stable", Label: "Stable"},
						{ID: "preview", Label: "Preview — extended seasonal observations and reference appendices"},
					}, picker.SelectOptions{Label: "Channel", Variant: picker.SelectMinimal, Query: &query, Clearable: true})
				})
			}, width, 240)
			idle, ok := tt.AccessByRole(ui.RoleGroup, "Channel")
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
				textRect, found := tt.Find(label)
				if !found {
					t.Fatalf("initial=%q width=%d missing selected label", initial, width)
				}
				if textRect.X-idle.Bounds.X < 7 {
					t.Fatalf("initial=%q width=%d lacks leading hover breathing room: group=%v text=%v", initial, width, idle.Bounds, textRect)
				}
			}
			pickerClickRole(t, tt, ui.RoleComboBox, "Channel")
			focused, _ := tt.AccessByRole(ui.RoleGroup, "Channel")
			if focused.Bounds != idle.Bounds {
				t.Fatalf("initial=%q width=%d focus inflated/wrapped trigger: %v -> %v", initial, width, idle.Bounds, focused.Bounds)
			}
			tt.Type("Pre")
			typing, _ := tt.AccessByRole(ui.RoleGroup, "Channel")
			if typing.Bounds.H != 24 {
				t.Fatalf("initial=%q width=%d typing wrapped: %v", initial, width, typing.Bounds)
			}
			if width == 640 && typing.Bounds.W > 180 {
				t.Fatalf("initial=%q short query bloated trigger: %v", initial, typing.Bounds)
			}
		}
	}
}

func TestMinimalDisabledDoesNotHighlightOnHover(t *testing.T) {
	for _, inherited := range []bool{false, true} {
		for _, search := range []bool{false, true} {
			t.Run(fmt.Sprintf("inherited=%v/search=%v", inherited, search), func(t *testing.T) {
				selected, query := "stable", ""
				disabled := true
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(true))
					ui.Column(c).Fill().Background(c.Theme().Surface).Padding(12).Disabled(inherited && disabled).Children(func() {
						o := picker.SelectOptions{Label: "Channel", Variant: picker.SelectMinimal, Disabled: !inherited && disabled}
						if search {
							o.Query = &query
						}
						picker.Select(c, &selected, []picker.SelectOption{{ID: "stable", Label: "Stable"}}, o)
					})
				}, 320, 120)
				grp, ok := tt.AccessByRole(ui.RoleGroup, "Channel")
				if !ok || !grp.Disabled {
					t.Fatal("missing disabled channel group")
				}
				px, py := int(grp.Bounds.X+3), int(grp.Bounds.Y+3)
				resting := tt.Image().RGBAAt(px, py)
				tt.Move(grp.Bounds.X+16, grp.Bounds.Y+12)
				if got := tt.Image().RGBAAt(px, py); got != resting {
					t.Fatalf("disabled minimal select changed background on hover: %v -> %v", resting, got)
				}
				disabled = false
				tt.Frame()
				tt.Move(grp.Bounds.X+16, grp.Bounds.Y+12)
				if got := tt.Image().RGBAAt(px, py); got == resting {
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
				selected, query, changes := initial, "", 0
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Column(c).Fill().Padding(12).Children(func() {
						picker.Select(c, &selected, []picker.SelectOption{
							{ID: "stable", Label: "Stable"},
							{ID: "long", Label: "A long selected label that fills the available row"},
							{ID: "preview", Label: "预览"},
						}, picker.SelectOptions{Label: "Channel", Variant: picker.SelectMinimal, Query: &query, Clearable: true, OnChange: func() { changes++ }})
					})
				}, width, 240)
				pickerClickRole(t, tt, ui.RoleComboBox, "Channel")
				before, _ := tt.AccessByRole(ui.RoleComboBox, "Channel")
				tt.Compose("预览", 2)
				composing, _ := tt.AccessByRole(ui.RoleComboBox, "Channel")
				if composing.Bounds.W < 72 || composing.Bounds.H != 24 || composing.Bounds.X+composing.Bounds.W > float32(width-12) {
					t.Fatalf("composition has no bounded editing space: %v", composing.Bounds)
				}
				if query != "" || selected != initial || changes != 0 {
					t.Fatalf("preedit changed values: %q/%q/%d", query, selected, changes)
				}
				tt.Compose("", 0)
				cancelled, _ := tt.AccessByRole(ui.RoleComboBox, "Channel")
				if cancelled.Bounds != before.Bounds {
					t.Fatalf("cancelled composition did not restore compact bounds: %v -> %v", before.Bounds, cancelled.Bounds)
				}
				tt.Compose("预览", 2)
				tt.Type("预览")
				tt.Key(0, ui.KeyEnter)
				if selected != "preview" || query != "" || changes != 1 {
					t.Fatalf("committed composition could not select normally: %q/%q/%d", selected, query, changes)
				}
			})
		}
	}
}

func TestSelectFlushLeadingAndReduceMotion(t *testing.T) {
	t.Run("FlushLeading removes leading inset only on SelectMinimal", func(t *testing.T) {
		s1, s2, s3, s4 := "a", "a", "a", "a"
		q1, q2 := "", ""
		choices := []picker.SelectOption{{ID: "a", Label: "Alpha"}}
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
			ui.Column(c).Fill().Padding(12).Gap(8).Children(func() {
				c.Key("min-default")
				picker.Select(c, &s1, choices, picker.SelectOptions{Label: "MinDefault", Variant: picker.SelectMinimal})
				c.Key("min-flush")
				picker.Select(c, &s2, choices, picker.SelectOptions{Label: "MinFlush", Variant: picker.SelectMinimal, FlushLeading: true})
				c.Key("pop-default")
				picker.Select(c, &s3, choices, picker.SelectOptions{Label: "PopDefault", Variant: picker.SelectMinimal, Query: &q1, PopupSearch: true})
				c.Key("pop-flush")
				picker.Select(c, &s4, choices, picker.SelectOptions{Label: "PopFlush", Variant: picker.SelectMinimal, Query: &q2, PopupSearch: true, FlushLeading: true})
			})
		}, 300, 240)

		minDef, ok1 := tt.AccessByRole(ui.RolePopUpButton, "MinDefault")
		minFlush, ok2 := tt.AccessByRole(ui.RolePopUpButton, "MinFlush")
		if !ok1 || !ok2 {
			t.Fatalf("missing minimal triggers: def=%v flush=%v", ok1, ok2)
		}
		if minFlush.Bounds.W >= minDef.Bounds.W-4 {
			t.Fatalf("FlushLeading did not remove leading inset on SelectMinimal: defaultW=%.1f flushW=%.1f", minDef.Bounds.W, minFlush.Bounds.W)
		}
		popDef, ok3 := tt.AccessByRole(ui.RolePopUpButton, "PopDefault")
		popFlush, ok4 := tt.AccessByRole(ui.RolePopUpButton, "PopFlush")
		if !ok3 || !ok4 {
			t.Fatalf("missing popup-search minimal triggers: def=%v flush=%v", ok3, ok4)
		}
		if popFlush.Bounds.W >= popDef.Bounds.W-4 {
			t.Fatalf("FlushLeading did not remove leading inset on PopupSearch SelectMinimal: defaultW=%.1f flushW=%.1f", popDef.Bounds.W, popFlush.Bounds.W)
		}
	})

	t.Run("ReduceMotion stops loading spinner frames in Select and TreeSelect", func(t *testing.T) {
		for _, reduced := range []bool{false, true} {
			t.Run(fmt.Sprintf("reduced=%t", reduced), func(t *testing.T) {
				sel := ""
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
					ui.Column(c).Fill().Padding(12).Children(func() {
						picker.Select(c.Key("sel"), &sel, nil, picker.SelectOptions{
							Label:        "Choices",
							Loading:      true,
							ReduceMotion: reduced,
						})
					})
				}, 300, 240)
				pickerClickRole(t, tt, ui.RolePopUpButton, "Choices")
				tt.Frame()
				if !tt.HasText("正在读取选项…") {
					t.Fatalf("missing loading text: %v", tt.Texts())
				}
				if reduced && tt.FramePending() {
					t.Fatal("Select with ReduceMotion: true kept scheduling loading spinner frames")
				}
				first := bytes.Clone(tt.Image().Pix)
				tt.Advance(250 * time.Millisecond)
				if moved := !bytes.Equal(first, tt.Image().Pix); moved == reduced {
					t.Fatalf("Select loading spinner animated=%t under reduced=%t", moved, reduced)
				}

				treeVal := ""
				var treeState picker.TreeSelectState
				tt2 := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
					ui.Column(c).Fill().Padding(12).Children(func() {
						picker.TreeSelect(c.Key("tree"), &treeVal, &treeState, nil, picker.TreeSelectOptions{
							Label:        "Tree",
							Loading:      true,
							ReduceMotion: reduced,
						})
					})
				}, 300, 240)
				pickerClickRole(t, tt2, ui.RolePopUpButton, "Tree")
				tt2.Frame()
				if !tt2.HasText("正在读取选项…") {
					t.Fatalf("missing tree loading text: %v", tt2.Texts())
				}
				if reduced && tt2.FramePending() {
					t.Fatal("TreeSelect with ReduceMotion: true kept scheduling loading spinner frames")
				}
				first2 := bytes.Clone(tt2.Image().Pix)
				tt2.Advance(250 * time.Millisecond)
				if moved := !bytes.Equal(first2, tt2.Image().Pix); moved == reduced {
					t.Fatalf("TreeSelect loading spinner animated=%t under reduced=%t", moved, reduced)
				}
			})
		}
	})
}
