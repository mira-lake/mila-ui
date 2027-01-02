package checkbox_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCheckboxReenableBeforePaintAcceptsClick(t *testing.T) {
	t.Run("direct-disabled-reenabled-before-paint", func(t *testing.T) {
		checked := ui.NewSignal(false)
		disabled := ui.NewSignal(true)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				checkbox.Checkbox(checked, checkbox.Options{
					Label: prop.Str("Enable alerts"),
				}).Disabled(disabled)
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		target := h.MustAccessByRole(ui.RoleCheckBox, "Enable alerts")
		disabled.Set(false)
		ui.Flush()
		h.ClickAt(target.Bounds.Center())

		if !checked.Peek() {
			t.Fatal("re-enabled checkbox before paint dropped click")
		}
	})

	t.Run("ancestor-disabled-still-blocks-click", func(t *testing.T) {
		checked := ui.NewSignal(false)
		ancestorDisabled := ui.NewSignal(true)

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Disabled(ancestorDisabled).Children(func() {
				checkbox.Checkbox(checked, checkbox.Options{
					Label: prop.Str("Enable alerts"),
				})
			})
		}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))
		h.SettleFrames(2)

		target := h.MustAccessByRole(ui.RoleCheckBox, "Enable alerts")
		h.ClickAt(target.Bounds.Center())
		if checked.Peek() {
			t.Fatal("ancestor-disabled checkbox accepted click")
		}

		ancestorDisabled.Set(false)
		ui.Flush()
		h.ClickAt(target.Bounds.Center())
		if !checked.Peek() {
			t.Fatal("ancestor-reenabled checkbox before paint dropped click")
		}
	})
}

func TestCheckboxAndSelectAllHeldEnterDoesNotRepeat(t *testing.T) {
	t.Run("standalone-checkbox-and-tristate-and-icon", func(t *testing.T) {
		checked := ui.NewSignal(false)
		tri := ui.NewSignal(ui.CheckOff)
		iconChecked := ui.NewSignal(false)
		boolChanges, triChanges, iconChanges := 0, 0, 0

		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(8)).Children(func() {
				checkbox.Checkbox(checked, checkbox.Options{
					Label: prop.Str("Plain"),
				}).OnChange(func() { boolChanges++ })
				checkbox.TriState(tri, checkbox.Options{
					Label: prop.Str("Tri"),
				}).OnChange(func() { triChanges++ })
				checkbox.IconCheckbox(iconChecked, checkbox.IconCheckboxOptions{
					Label: prop.Str("Pin"),
				}).OnChange(func() { iconChanges++ })
			})
		}, testkit.WithSize(320, 240), testkit.WithReduceMotion(true))
		h.Frame()

		for _, tc := range []struct {
			label   string
			changes *int
			isOn    func() bool
		}{
			{"Plain", &boolChanges, checked.Peek},
			{"Tri", &triChanges, func() bool { return tri.Peek() == ui.CheckOn }},
			{"Pin", &iconChanges, iconChecked.Peek},
		} {
			h.MustFocus(tc.label)
			h.KeyPress(0, ui.KeyEnter)
			h.Advance(400 * time.Millisecond)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRepeat(0, ui.KeyEnter)
			h.KeyRelease(0, ui.KeyEnter)

			if *tc.changes != 1 || !tc.isOn() {
				t.Fatalf("%s held Enter: changes=%d on=%v, want 1/true", tc.label, *tc.changes, tc.isOn())
			}

			h.Key(0, ui.KeyEnter)
			if *tc.changes != 2 || tc.isOn() {
				t.Fatalf("%s fresh Enter after release: changes=%d on=%v, want 2/false", tc.label, *tc.changes, tc.isOn())
			}
		}
	})

	t.Run("group-select-all-and-leaf", func(t *testing.T) {
		a, b := ui.NewSignal(false), ui.NewSignal(false)
		changes := 0

		h := testkit.New(t, func() {
			checkbox.Group([]checkbox.Item{
				{ID: "a", Label: prop.Str("Alpha"), Checked: a},
				{ID: "b", Label: prop.Str("Beta"), Checked: b},
			}, checkbox.CheckboxGroupOptions{
				Label:    prop.Str("All items"),
				OnChange: func() { changes++ },
			})
		}, testkit.WithSize(320, 200), testkit.WithReduceMotion(true))
		h.Frame()

		h.Key(0, ui.KeyTab)
		all := h.MustAccessByRole(ui.RoleCheckBox, "All items")
		if !all.Focused {
			t.Fatal("setup: expected Tab to focus SelectAll checkbox")
		}
		h.KeyPress(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		if changes != 1 || !a.Peek() || !b.Peek() {
			t.Fatalf("SelectAll held Enter: changes=%d a=%v b=%v, want 1/true/true", changes, a.Peek(), b.Peek())
		}

		h.MustFocus("Alpha")
		h.KeyPress(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		if changes != 2 || a.Peek() {
			t.Fatalf("leaf held Enter: changes=%d a=%v, want 2/false", changes, a.Peek())
		}
	})
}

func TestCheckboxGroupRemovalFocusHandoff(t *testing.T) {
	t.Run("remove-focused-leaf-hands-off-to-sibling-prevent-scroll-and-ignore-repeat", func(t *testing.T) {
		a, b, d := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		items := ui.NewSignalFunc([]checkbox.Item{
			{ID: "a", Label: prop.Str("Alpha"), Checked: a},
			{ID: "b", Label: prop.Str("Beta"), Checked: b},
			{ID: "d", Label: prop.Str("Delta"), Checked: d},
		}, nil)
		scroll := ui.NewScrollState()
		changes := 0

		h := testkit.New(t, func() {
			ui.ScrollView().TrackScroll(scroll).Style(s.Width(360), s.Height(160)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(220))
					checkbox.Group(items, checkbox.CheckboxGroupOptions{
						Label: prop.Str("Choices"),
						OnChange: func() {
							changes++
							if a.Peek() {
								items.Set([]checkbox.Item{
									{ID: "b", Label: prop.Str("Beta"), Checked: b},
									{ID: "d", Label: prop.Str("Delta"), Checked: d},
								})
							}
						},
					})
				})
			})
		}, testkit.WithSize(400, 200), testkit.WithReduceMotion(true))

		h.MustFocus("Alpha")
		scroll.ScrollTo(0, 0)
		h.Frame()

		h.KeyPress(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRepeat(0, ui.KeyEnter)
		h.KeyRelease(0, ui.KeyEnter)
		h.Frame()

		if !h.Focused("Beta") {
			t.Fatal("removing focused Alpha did not hand off focus to Beta")
		}
		if b.Peek() || changes != 1 {
			t.Fatalf("inherited Enter repeat toggled Beta: b=%v changes=%d", b.Peek(), changes)
		}
		if y := scroll.Y(); y != 0 {
			t.Fatalf("removal handoff scrolled outer ScrollView to Y=%.1f, want 0", y)
		}
	})

	t.Run("remove-skips-disabled-leaf-and-falls-back-to-select-all", func(t *testing.T) {
		a, b := ui.NewSignal(false), ui.NewSignal(false)
		items := ui.NewSignalFunc([]checkbox.Item{
			{ID: "a", Label: prop.Str("Alpha"), Checked: a},
			{ID: "b", Label: prop.Str("Beta"), Checked: b, Disabled: prop.True},
		}, nil)

		h := testkit.New(t, func() {
			checkbox.Group(items, checkbox.CheckboxGroupOptions{
				Label: prop.Str("Choices"),
			})
		}, testkit.WithSize(360, 200), testkit.WithReduceMotion(true))

		// Replace Alpha with a nested branch so Beta is disabled and SelectAll stays enabled via sub-leaf.
		sub := ui.NewSignal(false)
		items.Set([]checkbox.Item{
			{ID: "a", Label: prop.Str("Alpha"), Checked: a},
			{ID: "b", Label: prop.Str("Beta"), Checked: b, Disabled: prop.True},
			{ID: "sub", Label: prop.Str("Sub"), Checked: sub},
		})
		h.Frame()
		h.MustFocus("Alpha")

		// Remove Alpha and Sub leaving only Beta (disabled): SelectAll also disables, no crash.
		// First remove only Alpha while Beta is disabled: focus should skip Beta and land on Sub.
		items.Set([]checkbox.Item{
			{ID: "b", Label: prop.Str("Beta"), Checked: b, Disabled: prop.True},
			{ID: "sub", Label: prop.Str("Sub"), Checked: sub},
		})
		h.Frame()
		if !h.Focused("Sub") {
			t.Fatal("removing Alpha did not skip disabled Beta to focus Sub")
		}
	})

	t.Run("remove-all-leaves-in-subgroup-falls-back-to-parent-select-all", func(t *testing.T) {
		a, b := ui.NewSignal(false), ui.NewSignal(false)
		subItems := ui.NewSignalFunc([]checkbox.Item{
			{ID: "a", Label: prop.Str("Leaf A"), Checked: a},
		}, nil)
		rootItems := ui.NewSignalFunc([]checkbox.Item{
			{ID: "g", Label: prop.Str("Nested"), Children: subItems.Get()},
			{ID: "b", Label: prop.Str("Root B"), Checked: b},
		}, nil)

		h := testkit.New(t, func() {
			checkbox.Group(func() []checkbox.Item {
				return rootItems.Get()
			}, checkbox.CheckboxGroupOptions{
				Label: prop.Str("Root All"),
			})
		}, testkit.WithSize(360, 240), testkit.WithReduceMotion(true))
		h.Frame()

		h.MustFocus("Leaf A")
		rootItems.Set([]checkbox.Item{
			{ID: "b", Label: prop.Str("Root B"), Checked: b},
		})
		h.Frame()
		if !h.Focused("Root B") {
			t.Fatal("removing nested group holding focus did not hand off to sibling Root B")
		}

		// Real subgroup fallback: subgroup retains only a disabled leaf while
		// parent still has an eligible leaf, so parent SelectAll receives focus.
		subLeafA, subLeafB, parentLeaf := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		subChildren := ui.NewSignalFunc([]checkbox.Item{
			{ID: "sa", Label: prop.Str("Sub A"), Checked: subLeafA},
			{ID: "sb", Label: prop.Str("Sub B"), Checked: subLeafB, Disabled: prop.True},
		}, nil)
		h2 := testkit.New(t, func() {
			checkbox.Group(func() []checkbox.Item {
				return []checkbox.Item{
					{ID: "g", Label: prop.Str("Nested"), Children: subChildren.Get()},
					{ID: "p", Label: prop.Str("Parent Leaf"), Checked: parentLeaf},
				}
			}, checkbox.CheckboxGroupOptions{Label: prop.Str("Top All")})
		}, testkit.WithSize(360, 260), testkit.WithReduceMotion(true))
		h2.Frame()
		h2.MustFocus("Sub A")
		subChildren.Set([]checkbox.Item{
			{ID: "sb", Label: prop.Str("Sub B"), Checked: subLeafB, Disabled: prop.True},
		})
		h2.Frame()
		h2.Frame()
		topAll := h2.MustAccessByRole(ui.RoleCheckBox, "Top All")
		if !topAll.Focused {
			t.Fatal("removing last enabled leaf in subgroup did not fall back precisely to parent SelectAll")
		}
	})

	t.Run("same-flush-remove-and-mutate-retained-item", func(t *testing.T) {
		t.Run("leaf-becomes-branch-with-writable-child", func(t *testing.T) {
			a, b, z := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
			items := ui.NewSignalFunc([]checkbox.Item{
				{ID: "a", Label: prop.Str("Alpha"), Checked: a},
				{ID: "b", Label: prop.Str("Beta"), Checked: b},
			}, nil)

			h := testkit.New(t, func() {
				checkbox.Group(items, checkbox.CheckboxGroupOptions{
					Label: prop.Str("Choices"),
				})
			}, testkit.WithSize(360, 260), testkit.WithReduceMotion(true))
			h.Frame()

			h.MustFocus("Alpha")
			items.Set([]checkbox.Item{
				{ID: "b", Label: prop.Str("Beta"), Children: []checkbox.Item{
					{ID: "z", Label: prop.Str("Zeta"), Checked: z},
				}},
			})
			h.Frame()
			h.Frame()

			if !h.Focused("Zeta") {
				t.Fatalf("same-flush remove+leaf->branch did not focus child Zeta (choicesFocused=%v)",
					h.MustAccessByRole(ui.RoleCheckBox, "Choices").Focused)
			}
		})

		t.Run("disabled-or-nil-leaf-becomes-writable-leaf", func(t *testing.T) {
			for _, startNil := range []bool{false, true} {
				name := "disabled-to-enabled"
				if startNil {
					name = "nil-to-writable"
				}
				t.Run(name, func(t *testing.T) {
					a, b := ui.NewSignal(false), ui.NewSignal(false)
					bItem := checkbox.Item{ID: "b", Label: prop.Str("Beta"), Checked: b, Disabled: prop.True}
					if startNil {
						bItem = checkbox.Item{ID: "b", Label: prop.Str("Beta"), Checked: nil}
					}
					items := ui.NewSignalFunc([]checkbox.Item{
						{ID: "a", Label: prop.Str("Alpha"), Checked: a},
						bItem,
					}, nil)

					h := testkit.New(t, func() {
						checkbox.Group(items, checkbox.CheckboxGroupOptions{
							Label: prop.Str("Choices"),
						})
					}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
					h.Frame()

					h.MustFocus("Alpha")
					items.Set([]checkbox.Item{
						{ID: "b", Label: prop.Str("Beta"), Checked: b},
					})
					h.Frame()
					h.Frame()

					if !h.Focused("Beta") {
						t.Fatalf("%s: expected Beta to take focus rather than falling back to root SelectAll (allFocused=%v)",
							name, h.MustAccessByRole(ui.RoleCheckBox, "Choices").Focused)
					}
				})
			}
		})
	})

	t.Run("mid-wait-host-blur-and-redirect", func(t *testing.T) {
		for _, action := range []string{"blur", "redirect", "handoff"} {
			t.Run(action, func(t *testing.T) {
				phase := ui.NewSignal(0)
				a, b, z := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
				var c *ui.Context
				var outside ui.Element

				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Column().Style(s.Gap(8)).Children(func() {
						outside = ui.Button("Outside")
						checkbox.Group(func() []checkbox.Item {
							if phase.Get() == 0 {
								return []checkbox.Item{
									{ID: "a", Label: prop.Str("Alpha"), Checked: a},
									{ID: "b", Label: prop.Str("Beta"), Checked: nil},
									{ID: "z", Label: prop.Str("Zeta"), Checked: z},
								}
							}
							return []checkbox.Item{
								{ID: "b", Label: prop.Str("Beta"), Checked: b},
								{ID: "z", Label: prop.Str("Zeta"), Checked: z},
							}
						}, checkbox.CheckboxGroupOptions{Label: prop.Str("Choices")})
					})
					m := ui.NewMemo(phase.Get)
					n := ui.NewMemo(m.Get)
					ui.Watch(n.Get, func(v, _ int) {
						if v == 1 {
							switch action {
							case "blur":
								c.Blur()
							case "redirect":
								outside.Focus()
							}
						}
					})
				}, testkit.WithSize(400, 240), testkit.WithReduceMotion(true))
				h.Frame()

				h.MustFocus("Alpha")
				phase.Set(1)
				ui.Flush()
				h.Frame()
				h.Frame()

				switch action {
				case "blur":
					if ui.Untrack(c.Root().FocusWithin) || h.Focused("Beta") || h.Focused("Zeta") {
						t.Fatalf("mid-wait host c.Blur() overridden: rootFocus=%v beta=%v zeta=%v",
							ui.Untrack(c.Root().FocusWithin), h.Focused("Beta"), h.Focused("Zeta"))
					}
				case "redirect":
					if !outside.Focused() {
						t.Fatal("mid-wait host redirect to Outside overridden")
					}
				case "handoff":
					if !h.Focused("Beta") {
						t.Fatalf("expected normal handoff to newly-writable Beta (zetaFocused=%v)", h.Focused("Zeta"))
					}
				}
			})
		}
	})

	t.Run("retained-subgroup-child-mutations", func(t *testing.T) {
		t.Run("subgroup-leaf-disabled-to-enabled", func(t *testing.T) {
			a, leafC, z := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
			items := ui.NewSignalFunc([]checkbox.Item{
				{ID: "a", Label: prop.Str("Alpha"), Checked: a},
				{ID: "b", Label: prop.Str("Branch B"), Children: []checkbox.Item{
					{ID: "c", Label: prop.Str("Leaf C"), Checked: leafC, Disabled: prop.True},
				}},
				{ID: "z", Label: prop.Str("Zeta"), Checked: z},
			}, nil)

			h := testkit.New(t, func() {
				checkbox.Group(items, checkbox.CheckboxGroupOptions{Label: prop.Str("Root All")})
			}, testkit.WithSize(360, 280), testkit.WithReduceMotion(true))
			h.Frame()

			h.MustFocus("Alpha")
			items.Set([]checkbox.Item{
				{ID: "b", Label: prop.Str("Branch B"), Children: []checkbox.Item{
					{ID: "c", Label: prop.Str("Leaf C"), Checked: leafC},
				}},
				{ID: "z", Label: prop.Str("Zeta"), Checked: z},
			})
			ui.Flush()
			h.Frame()
			h.Frame()

			if !h.Focused("Leaf C") {
				t.Fatalf("expected Leaf C inside retained subgroup B to take focus (zetaFocused=%v)", h.Focused("Zeta"))
			}
		})

		t.Run("subgroup-child-leaf-becomes-branch", func(t *testing.T) {
			a, leafC, leafD, z := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
			items := ui.NewSignalFunc([]checkbox.Item{
				{ID: "a", Label: prop.Str("Alpha"), Checked: a},
				{ID: "b", Label: prop.Str("Branch B"), Children: []checkbox.Item{
					{ID: "c", Label: prop.Str("Node C"), Checked: leafC},
				}},
				{ID: "z", Label: prop.Str("Zeta"), Checked: z},
			}, nil)

			h := testkit.New(t, func() {
				checkbox.Group(items, checkbox.CheckboxGroupOptions{Label: prop.Str("Root All")})
			}, testkit.WithSize(360, 300), testkit.WithReduceMotion(true))
			h.Frame()

			h.MustFocus("Alpha")
			items.Set([]checkbox.Item{
				{ID: "b", Label: prop.Str("Branch B"), Children: []checkbox.Item{
					{ID: "c", Label: prop.Str("Node C"), Children: []checkbox.Item{
						{ID: "d", Label: prop.Str("Leaf D"), Checked: leafD},
					}},
				}},
				{ID: "z", Label: prop.Str("Zeta"), Checked: z},
			})
			ui.Flush()
			h.Frame()
			h.Frame()

			if !h.Focused("Leaf D") {
				t.Fatalf("expected Leaf D inside subgroup C->B to take focus (zetaFocused=%v)", h.Focused("Zeta"))
			}
		})

		t.Run("subgroup-leaf-replaced-by-new-key", func(t *testing.T) {
			a, leafC, leafD, z := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
			items := ui.NewSignalFunc([]checkbox.Item{
				{ID: "a", Label: prop.Str("Alpha"), Checked: a},
				{ID: "b", Label: prop.Str("Branch B"), Children: []checkbox.Item{
					{ID: "d", Label: prop.Str("Leaf D"), Checked: leafD},
				}},
				{ID: "z", Label: prop.Str("Zeta"), Checked: z},
			}, nil)

			h := testkit.New(t, func() {
				checkbox.Group(items, checkbox.CheckboxGroupOptions{Label: prop.Str("Root All")})
			}, testkit.WithSize(360, 280), testkit.WithReduceMotion(true))
			h.Frame()

			h.MustFocus("Alpha")
			items.Set([]checkbox.Item{
				{ID: "b", Label: prop.Str("Branch B"), Children: []checkbox.Item{
					{ID: "c", Label: prop.Str("Leaf C"), Checked: leafC},
				}},
				{ID: "z", Label: prop.Str("Zeta"), Checked: z},
			})
			ui.Flush()
			h.Frame()
			h.Frame()

			if !h.Focused("Leaf C") {
				t.Fatalf("expected new Leaf C inside retained subgroup B to take focus (branchBAll=%v zeta=%v)",
					h.MustAccessByRole(ui.RoleCheckBox, "Branch B").Focused, h.Focused("Zeta"))
			}
		})
	})

	t.Run("respects-external-focus-host-blur-and-explicit-redirect", func(t *testing.T) {
		for _, mode := range []string{"external", "blur-before-flush", "blur-after-flush", "redirect", "inactive", "hidden"} {
			t.Run(mode, func(t *testing.T) {
				a, b := ui.NewSignal(false), ui.NewSignal(false)
				items := ui.NewSignalFunc([]checkbox.Item{
					{ID: "a", Label: prop.Str("Alpha"), Checked: a},
					{ID: "b", Label: prop.Str("Beta"), Checked: b},
				}, nil)
				var c *ui.Context
				var outside ui.Element

				h := testkit.New(t, func() {
					c = ui.Current()
					ui.Column().Style(s.Gap(8)).Children(func() {
						outside = ui.Button("Outside")
						checkbox.Group(items, checkbox.CheckboxGroupOptions{
							Label: prop.Str("Choices"),
						})
					})
				}, testkit.WithSize(360, 220), testkit.WithReduceMotion(true))
				h.Frame()

				switch mode {
				case "external":
					outside.Focus()
					h.Frame()
					items.Set([]checkbox.Item{{ID: "b", Label: prop.Str("Beta"), Checked: b}})
					h.Frame()
					if !outside.Focused() {
						t.Fatal("removing unfocused item stole external focus")
					}
				case "blur-before-flush":
					h.MustFocus("Alpha")
					items.Set([]checkbox.Item{{ID: "b", Label: prop.Str("Beta"), Checked: b}})
					c.Blur()
					h.Frame()
					if h.Focused("Beta") || ui.Untrack(c.Root().FocusWithin) {
						t.Fatal("removal handoff overrode host c.Blur() before flush")
					}
				case "blur-after-flush":
					h.MustFocus("Alpha")
					items.Set([]checkbox.Item{{ID: "b", Label: prop.Str("Beta"), Checked: b}})
					ui.Flush()
					c.Blur()
					h.Frame()
					if h.Focused("Beta") || ui.Untrack(c.Root().FocusWithin) {
						t.Fatal("removal handoff overrode host c.Blur() after flush")
					}
				case "redirect":
					h.MustFocus("Alpha")
					items.Set([]checkbox.Item{{ID: "b", Label: prop.Str("Beta"), Checked: b}})
					outside.Focus()
					h.Frame()
					if !outside.Focused() {
						t.Fatal("removal handoff overrode explicit host focus redirect")
					}
				case "inactive":
					h.MustFocus("Alpha")
					h.SetWindowActive(false)
					items.Set([]checkbox.Item{{ID: "b", Label: prop.Str("Beta"), Checked: b}})
					h.Frame()
					if h.Focused("Beta") {
						t.Fatal("removal handoff focused Beta while window inactive")
					}
				case "hidden":
					h.MustFocus("Alpha")
					h.SetWindowHidden(true)
					items.Set([]checkbox.Item{{ID: "b", Label: prop.Str("Beta"), Checked: b}})
					h.Frame()
					if h.Focused("Beta") {
						t.Fatal("removal handoff focused Beta while window hidden")
					}
				}
			})
		}
	})
}
