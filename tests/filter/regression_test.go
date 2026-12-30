package filter_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/filter"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCascadingMenuScrollsLongLists(t *testing.T) {
	eq := []filter.Operator{{ID: "eq", Label: "is"}}

	t.Run("submenu-30-options", func(t *testing.T) {
		opts := make([]filter.Option, 30)
		for i := range opts {
			opts[i] = filter.Option{ID: "o-" + strconv.Itoa(i+1), Label: "Option " + strconv.Itoa(i+1)}
		}
		fs := []filter.Field{{
			ID: "many", Label: "Many options", Kind: filter.Choice, Operators: eq, Options: opts,
		}}
		var state filter.State
		values := ui.NewSignalFunc([]filter.Condition(nil), nil)
		h := testkit.New(t, func() {
			filter.Editor(&state, values, fs, filter.Options{
				MenuStyle: filter.CascadingMenu,
				OnChange:  func(next []filter.Condition) { values.Set(next) },
			})
		}, testkit.WithSize(1080, 580), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		click(t, h.Tester, ui.RoleMenuButton, "Add filter")
		h.Key(0, ui.KeyHome)
		h.Key(0, ui.KeyRight)
		h.Advance(time.Second)

		subPanel := access(t, h.Tester, ui.RoleMenu, "Many options")
		firstBefore := access(t, h.Tester, ui.RoleMenuItemRadio, "Option 1").Bounds
		h.Scroll(subPanel.Bounds.Center(), 0, 120)
		h.Advance(300 * time.Millisecond)
		firstAfter := access(t, h.Tester, ui.RoleMenuItemRadio, "Option 1").Bounds
		if !(firstAfter.Y < firstBefore.Y) {
			t.Fatalf("submenu did not scroll on wheel: before Y=%v after Y=%v (panel=%+v)", firstBefore.Y, firstAfter.Y, subPanel.Bounds)
		}

		// Pressing End must reveal the 30th item inside the submenu viewport.
		h.Key(0, ui.KeyEnd)
		h.Frame()
		lastItem := access(t, h.Tester, ui.RoleMenuItemRadio, "Option 30")
		if lastItem.Bounds.H <= 0 || lastItem.Bounds.Y < subPanel.Bounds.Y-1 || lastItem.Bounds.Y+lastItem.Bounds.H > subPanel.Bounds.Y+subPanel.Bounds.H+1 {
			t.Fatalf("Option 30 not visible in submenu after End: item=%+v panel=%+v", lastItem.Bounds, subPanel.Bounds)
		}
		h.Key(0, ui.KeyEnter)
		cur := values.Peek()
		if len(cur) != 1 || len(cur[0].Values) != 1 || cur[0].Values[0] != "o-30" {
			t.Fatalf("Enter on revealed Option 30 committed %+v", cur)
		}
	})

	t.Run("parent-30-fields", func(t *testing.T) {
		fs := make([]filter.Field, 30)
		for i := range fs {
			fs[i] = filter.Field{
				ID:        "f-" + strconv.Itoa(i+1),
				Label:     "Field " + strconv.Itoa(i+1),
				Kind:      filter.Choice,
				Operators: eq,
				Options:   []filter.Option{{ID: "v1", Label: "Value 1"}},
			}
		}
		var state filter.State
		values := ui.NewSignalFunc([]filter.Condition(nil), nil)
		h := testkit.New(t, func() {
			filter.Editor(&state, values, fs, filter.Options{
				MenuStyle: filter.CascadingMenu,
				OnChange:  func(next []filter.Condition) { values.Set(next) },
			})
		}, testkit.WithSize(1080, 580), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		click(t, h.Tester, ui.RoleMenuButton, "Add filter")
		parentPanel := access(t, h.Tester, ui.RoleMenu, "Add filter")
		firstBefore := access(t, h.Tester, ui.RoleMenuItem, "Field 1").Bounds
		h.Scroll(parentPanel.Bounds.Center(), 0, 120)
		h.Advance(300 * time.Millisecond)
		firstAfter := access(t, h.Tester, ui.RoleMenuItem, "Field 1").Bounds
		if !(firstAfter.Y < firstBefore.Y) {
			t.Fatalf("parent menu did not scroll on wheel: before Y=%v after Y=%v", firstBefore.Y, firstAfter.Y)
		}

		h.Key(0, ui.KeyEnd)
		h.Frame()
		lastField := access(t, h.Tester, ui.RoleMenuItem, "Field 30")
		if lastField.Bounds.H <= 0 || lastField.Bounds.Y < parentPanel.Bounds.Y-1 || lastField.Bounds.Y+lastField.Bounds.H > parentPanel.Bounds.Y+parentPanel.Bounds.H+1 {
			t.Fatalf("Field 30 not visible in parent menu after End: item=%+v panel=%+v", lastField.Bounds, parentPanel.Bounds)
		}
	})
}

func TestClickMenuPageKeysSkipDisabledOptions(t *testing.T) {
	eq := []filter.Operator{{ID: "eq", Label: "is"}}
	opts := make([]filter.Option, 50)
	for i := range opts {
		opts[i] = filter.Option{
			ID:       "o-" + strconv.Itoa(i),
			Label:    "Option " + strconv.Itoa(i),
			Disabled: i != 0 && i != 49,
		}
	}
	fs := []filter.Field{{ID: "many", Label: "Many", Kind: filter.Choice, Operators: eq, Options: opts}}
	var state filter.State
	values := ui.NewSignalFunc([]filter.Condition(nil), nil)
	h := testkit.New(t, func() {
		filter.Editor(&state, values, fs, filter.Options{
			MenuStyle: filter.ClickMenu,
			OnChange:  func(next []filter.Condition) { values.Set(next) },
		})
	}, testkit.WithSize(720, 560), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	click(t, h.Tester, ui.RoleButton, "Add filter")
	click(t, h.Tester, ui.RoleMenuItem, "Many")
	h.Key(0, ui.KeyPageDown)
	h.Key(0, ui.KeyPageDown)
	h.Key(0, ui.KeyPageDown)
	h.Key(0, ui.KeyEnter)
	cur := values.Peek()
	if len(cur) != 1 || len(cur[0].Values) != 1 || cur[0].Values[0] != "o-49" {
		t.Fatalf("PageDown onto disabled items committed %+v, want o-49", cur)
	}

	// PageUp from last enabled skips disabled rows back to first enabled.
	click(t, h.Tester, ui.RoleButton, "Add filter")
	click(t, h.Tester, ui.RoleMenuItem, "Many")
	h.Key(0, ui.KeyEnd)
	h.Key(0, ui.KeyPageUp)
	h.Key(0, ui.KeyEnter)
	cur = values.Peek()
	if len(cur) != 1 || len(cur[0].Values) != 1 || cur[0].Values[0] != "o-0" {
		t.Fatalf("PageUp onto disabled items committed %+v, want o-0", cur)
	}
}

func TestClickMenuEmptyOptionID(t *testing.T) {
	eq := []filter.Operator{{ID: "eq", Label: "is"}}

	t.Run("typeahead-selects-empty-id", func(t *testing.T) {
		fs := []filter.Field{{
			ID: "fruit", Label: "Fruit", Kind: filter.Choice, Operators: eq,
			Options: []filter.Option{
				{ID: "b", Label: "Banana"},
				{ID: "c", Label: "Cherry"},
				{ID: "", Label: "Apple"},
			},
		}}
		var state filter.State
		values := ui.NewSignalFunc([]filter.Condition(nil), nil)
		h := testkit.New(t, func() {
			filter.Editor(&state, values, fs, filter.Options{
				MenuStyle: filter.ClickMenu,
				OnChange:  func(next []filter.Condition) { values.Set(next) },
			})
		}, testkit.WithSize(720, 560), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		click(t, h.Tester, ui.RoleButton, "Add filter")
		click(t, h.Tester, ui.RoleMenuItem, "Fruit")
		h.Key(0, ui.KeyA)
		h.Key(0, ui.KeyEnter)
		cur := values.Peek()
		if len(cur) != 1 || len(cur[0].Values) != 1 || cur[0].Values[0] != "" {
			t.Fatalf("typeahead for empty-ID option committed %+v, want empty ID", cur)
		}
	})

	t.Run("reorder-preserves-empty-id", func(t *testing.T) {
		fs := []filter.Field{{
			ID: "fruit", Label: "Fruit", Kind: filter.Choice, Operators: eq,
			Options: []filter.Option{
				{ID: "", Label: "Apple"},
				{ID: "b", Label: "Banana"},
				{ID: "c", Label: "Cherry"},
			},
		}}
		fsSig := ui.NewSignalFunc(fs, nil)
		var state filter.State
		values := ui.NewSignalFunc([]filter.Condition(nil), nil)
		h := testkit.New(t, func() {
			filter.Editor(&state, values, fsSig, filter.Options{
				MenuStyle: filter.ClickMenu,
				OnChange:  func(next []filter.Condition) { values.Set(next) },
			})
		}, testkit.WithSize(720, 560), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		click(t, h.Tester, ui.RoleButton, "Add filter")
		click(t, h.Tester, ui.RoleMenuItem, "Fruit")
		// Active item is index 0 (ID == ""). Swap index 0 and 2.
		fs[0].Options[0], fs[0].Options[2] = fs[0].Options[2], fs[0].Options[0]
		fsSig.Set(fs)
		h.Frame()
		h.Key(0, ui.KeyEnter)
		cur := values.Peek()
		if len(cur) != 1 || len(cur[0].Values) != 1 || cur[0].Values[0] != "" {
			t.Fatalf("reordering empty-ID option committed %+v, want empty ID", cur)
		}
	})
}

func TestCascadingMenuFocusPreservationAndOptionRecovery(t *testing.T) {
	t.Run("unrelated-field-removal-keeps-submenu-focus", func(t *testing.T) {
		fs := fields()
		fsSig := ui.NewSignalFunc(fs, nil)
		var state filter.State
		values := ui.NewSignalFunc([]filter.Condition(nil), nil)
		h := testkit.New(t, func() {
			filter.Editor(&state, values, fsSig, filter.Options{
				MenuStyle: filter.CascadingMenu,
				OnChange:  func(next []filter.Condition) { values.Set(next) },
			})
		}, testkit.WithSize(1000, 640), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		click(t, h.Tester, ui.RoleMenuButton, "Add filter")
		h.Key(0, ui.KeyHome)
		h.Key(0, ui.KeyRight)
		h.Key(0, ui.KeyDown) // focus second option (p2)

		// Remove unrelated 5th field (Last activity).
		fs = fs[:4]
		fsSig.Set(fs)
		h.Frame()

		// Keyboard navigation must remain inside field 0's submenu.
		h.Key(0, ui.KeyDown) // move to third option (p3)
		h.Key(0, ui.KeyEnter)
		cur := values.Peek()
		if len(cur) != 1 || cur[0].Field != "project" || len(cur[0].Values) != 1 || cur[0].Values[0] != "p3" {
			t.Fatalf("unrelated field removal stole submenu focus; committed %+v, want project=p3", cur)
		}
	})

	t.Run("remove-focused-option-recovers-neighbor", func(t *testing.T) {
		fs := fields()
		fsSig := ui.NewSignalFunc(fs, nil)
		var state filter.State
		values := ui.NewSignalFunc([]filter.Condition(nil), nil)
		h := testkit.New(t, func() {
			filter.Editor(&state, values, fsSig, filter.Options{
				MenuStyle: filter.CascadingMenu,
				OnChange:  func(next []filter.Condition) { values.Set(next) },
			})
		}, testkit.WithSize(1000, 640), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		click(t, h.Tester, ui.RoleMenuButton, "Add filter")
		h.Key(0, ui.KeyHome)
		h.Key(0, ui.KeyRight)
		h.Key(0, ui.KeyDown) // focus p2

		// Remove p2 while it is focused.
		fs[0].Options = []filter.Option{fs[0].Options[0], fs[0].Options[2]}
		fsSig.Set(fs)
		h.Frame()

		// Focus must move to surviving neighbor so Enter selects it.
		h.Key(0, ui.KeyEnter)
		cur := values.Peek()
		if len(cur) != 1 || cur[0].Field != "project" || len(cur[0].Values) != 1 || cur[0].Values[0] != "p3" {
			t.Fatalf("removing focused option lost focus; committed %+v, want project=p3", cur)
		}
	})

	t.Run("disable-focused-option-recovers-neighbor", func(t *testing.T) {
		fs := fields()
		fsSig := ui.NewSignalFunc(fs, nil)
		var state filter.State
		values := ui.NewSignalFunc([]filter.Condition(nil), nil)
		h := testkit.New(t, func() {
			filter.Editor(&state, values, fsSig, filter.Options{
				MenuStyle: filter.CascadingMenu,
				OnChange:  func(next []filter.Condition) { values.Set(next) },
			})
		}, testkit.WithSize(1000, 640), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		click(t, h.Tester, ui.RoleMenuButton, "Add filter")
		h.Key(0, ui.KeyHome)
		h.Key(0, ui.KeyRight) // focus p1

		// Disable p1 while it is focused.
		fs[0].Options[0].Disabled = true
		fsSig.Set(fs)
		h.Frame()

		h.Key(0, ui.KeyEnter)
		cur := values.Peek()
		if len(cur) != 1 || cur[0].Field != "project" || len(cur[0].Values) != 1 || cur[0].Values[0] != "p2" {
			t.Fatalf("disabling focused option lost focus; committed %+v, want project=p2", cur)
		}
	})

	t.Run("remove-all-options-returns-focus-to-trigger", func(t *testing.T) {
		fs := fields()
		fsSig := ui.NewSignalFunc(fs, nil)
		var state filter.State
		values := ui.NewSignalFunc([]filter.Condition(nil), nil)
		h := testkit.New(t, func() {
			filter.Editor(&state, values, fsSig, filter.Options{
				MenuStyle: filter.CascadingMenu,
				OnChange:  func(next []filter.Condition) { values.Set(next) },
			})
		}, testkit.WithSize(1000, 640), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		click(t, h.Tester, ui.RoleMenuButton, "Add filter")
		h.Key(0, ui.KeyHome)
		h.Key(0, ui.KeyRight) // focus p1

		// Remove all options of Project while its submenu holds focus.
		fs[0].Options = nil
		fsSig.Set(fs)
		h.Frame()

		// Focus returns to Project trigger so Down + Right opens Run status submenu.
		h.Key(0, ui.KeyDown)
		h.Key(0, ui.KeyRight)
		access(t, h.Tester, ui.RoleMenuItemRadio, "Running")
	})
}

func TestClickMenuBackPreservesFieldIdentityAfterReorder(t *testing.T) {
	for _, viaClick := range []bool{false, true} {
		name := "key-left"
		if viaClick {
			name = "back-button"
		}
		t.Run(name, func(t *testing.T) {
			fs := fields()
			fsSig := ui.NewSignalFunc(fs, nil)
			var state filter.State
			values := ui.NewSignalFunc([]filter.Condition(nil), nil)
			h := testkit.New(t, func() {
				filter.Editor(&state, values, fsSig, filter.Options{
					MenuStyle: filter.ClickMenu,
					OnChange:  func(next []filter.Condition) { values.Set(next) },
				})
			}, testkit.WithSize(720, 560), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			click(t, h.Tester, ui.RoleButton, "Add filter")
			click(t, h.Tester, ui.RoleMenuItem, "Project")
			access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")

			// Swap Project (0) and Run status (1) while inside Project values.
			fs[0], fs[1] = fs[1], fs[0]
			fsSig.Set(fs)
			h.Frame()

			if viaClick {
				click(t, h.Tester, ui.RoleButton, "Back to fields")
			} else {
				h.Key(0, ui.KeyLeft)
			}
			h.Key(0, ui.KeyEnter)
			// Must re-enter Project (Atlas), not Run status (Running).
			access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
		})
	}
}

func TestOpenMenuRepositionsOnWidthAndRTLChange(t *testing.T) {
	t.Run("click-menu-width-shrink", func(t *testing.T) {
		width := ui.NewSignal[float32](600)
		var state filter.State
		h := testkit.New(t, func() {
			ui.Row().Style(s.Size(s.Fill, s.Fill)).Children(func() {
				ui.Box().Style(s.Width(220))
				ui.Column().Style(s.Width(width)).Children(func() {
					filter.Editor(&state, []filter.Condition(nil), fields(), filter.Options{
						MenuStyle: filter.ClickMenu,
					})
				})
			})
		}, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		click(t, h.Tester, ui.RoleButton, "Add filter")
		width.Set(320)
		h.Frame()
		h.Frame()
		panel := access(t, h.Tester, ui.RoleDialog, "Add filter").Bounds
		if panel.X < 220-1 || panel.X+panel.W > 540+1 {
			t.Fatalf("ClickMenu did not reposition after container shrank to 320: panel=%+v (want within [220, 540])", panel)
		}
		// Keyboard focus must remain inside the re-anchored ClickMenu list.
		h.Key(0, ui.KeyDown)
		h.Key(0, ui.KeyEnter)
		access(t, h.Tester, ui.RoleMenuItemRadio, "Running")
	})

	t.Run("cascade-submenu-rtl-switch", func(t *testing.T) {
		var state filter.State
		h := testkit.New(t, func() {
			ui.Row().Style(s.Size(s.Fill, s.Fill), s.Padding(24, 380)).Children(func() {
				ui.Column().Style(s.Width(320)).Children(func() {
					filter.Editor(&state, []filter.Condition(nil), fields(), filter.Options{
						MenuStyle: filter.CascadingMenu,
					})
				})
			})
		}, testkit.WithSize(1080, 600), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		click(t, h.Tester, ui.RoleMenuButton, "Add filter")
		h.Key(0, ui.KeyHome)
		h.Key(0, ui.KeyRight)
		h.Advance(time.Second)

		parentLTR := access(t, h.Tester, ui.RoleMenu, "Add filter").Bounds
		childLTR := access(t, h.Tester, ui.RoleMenu, "Project").Bounds
		if !(childLTR.X >= parentLTR.X+parentLTR.W-1) {
			t.Fatalf("expected LTR submenu on right: parent=%+v child=%+v", parentLTR, childLTR)
		}

		h.SetDirection(ui.RightToLeft)
		h.Frame()
		h.Frame()

		parentRTL := access(t, h.Tester, ui.RoleMenu, "Add filter").Bounds
		childRTL := access(t, h.Tester, ui.RoleMenu, "Project").Bounds
		if !(childRTL.X+childRTL.W <= parentRTL.X+1) {
			t.Fatalf("CascadingMenu submenu stayed on right after switching to RTL: parent=%+v child=%+v", parentRTL, childRTL)
		}
	})
}

func TestLongConditionChipTruncatesAndKeepsActionsVisible(t *testing.T) {
	longText := strings.Repeat("超长筛选条件内容", 200)
	fs := []filter.Field{{
		ID: "notes", Label: "Notes", Kind: filter.Text,
		Operators: []filter.Operator{{ID: "contains", Label: "contains"}},
	}}
	conds := []filter.Condition{{
		ID: "c1", Field: "notes", Operator: "contains", Text: longText,
	}}
	var state filter.State
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			filter.Editor(&state, conds, fs, filter.Options{
				OnChange: func([]filter.Condition) {},
			})
		})
	}, testkit.WithSize(320, 440), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	rm := access(t, h.Tester, ui.RoleButton, "Remove Notes: "+longText)
	add := access(t, h.Tester, ui.RoleButton, "Add filter")
	if rm.Bounds.H <= 0 || rm.Bounds.Y+rm.Bounds.H > 440 {
		t.Fatalf("remove button pushed outside viewport: %+v", rm.Bounds)
	}
	if add.Bounds.H <= 0 || add.Bounds.Y+add.Bounds.H > 440 {
		t.Fatalf("Add filter button pushed outside viewport: %+v", add.Bounds)
	}
	if !strings.Contains(rm.Description, longText) {
		t.Fatal("truncated chip lost full text in accessible description")
	}
}

func TestUnaryPrimaryOperatorChipText(t *testing.T) {
	fs := []filter.Field{
		{ID: "flag", Label: "Flag", Kind: filter.Choice, Operators: []filter.Operator{{ID: "set", Label: "is set", Unary: true}}},
		{ID: "title", Label: "Title", Kind: filter.Text, Operators: []filter.Operator{
			{ID: "contains", Label: "contains"},
			{ID: "empty", Label: "is empty", Unary: true},
		}},
	}
	conds := []filter.Condition{
		{ID: "u1", Field: "flag", Operator: "set"},
		{ID: "u2", Field: "title", Operator: "empty"},
	}
	var state filter.State
	h := testkit.New(t, func() {
		filter.Editor(&state, conds, fs, filter.Options{
			OnChange: func([]filter.Condition) {},
		})
	}, testkit.WithSize(760, 240), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	if p := filter.Validate(fs, conds); len(p) != 0 {
		t.Fatalf("unexpected validation problems: %+v", p)
	}
	access(t, h.Tester, ui.RoleText, "Flag · is set")
	access(t, h.Tester, ui.RoleButton, "Remove Flag: is set")
	access(t, h.Tester, ui.RoleText, "Title · is empty")
	access(t, h.Tester, ui.RoleButton, "Remove Title: is empty")
}

func TestDuplicateOptionIDMatchesAcrossMenuStyles(t *testing.T) {
	eq := []filter.Operator{{ID: "eq", Label: "is"}}
	fs := []filter.Field{{
		ID: "dupfield", Label: "DupField", Kind: filter.Choice, Operators: eq,
		Options: []filter.Option{
			{ID: "dup", Label: "First", Disabled: true},
			{ID: "dup", Label: "Second", Disabled: false},
			{ID: "clean", Label: "Clean", Disabled: false},
		},
	}}
	for _, menu := range menuVariants {
		t.Run(menu.name, func(t *testing.T) {
			var state filter.State
			values := ui.NewSignalFunc([]filter.Condition(nil), nil)
			changes := 0
			h := testkit.New(t, func() {
				filter.Editor(&state, values, fs, filter.Options{
					MenuStyle: menu.style,
					OnChange:  func(next []filter.Condition) { values.Set(next); changes++ },
				})
			}, testkit.WithSize(1000, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			click(t, h.Tester, menu.trigger, "Add filter")
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			h.Advance(time.Second)

			dupItem := access(t, h.Tester, ui.RoleMenuItemRadio, "First")
			if !dupItem.Disabled {
				t.Fatalf("%s: duplicate option ID row was enabled, want disabled", menu.name)
			}
			absent(t, h.Tester, ui.RoleMenuItemRadio, "Second")
			// Selecting via keyboard skips disabled duplicate and picks Clean.
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyEnter)
			cur := values.Peek()
			if changes != 1 || len(cur) != 1 || cur[0].Values[0] != "clean" {
				t.Fatalf("%s: expected Clean selected, got %+v (changes=%d)", menu.name, cur, changes)
			}
		})
	}
}

func TestSameBatchNilVsEmptySliceDropsStaleRelease(t *testing.T) {
	cases := []struct {
		name   string
		before []filter.Condition
		after  []filter.Condition
	}{
		{
			name:   "values-nil-to-empty",
			before: []filter.Condition{{ID: "c1", Field: "project", Operator: "eq", Values: nil}},
			after:  []filter.Condition{{ID: "c1", Field: "project", Operator: "eq", Values: []string{}}},
		},
		{
			name:   "conditions-nil-to-empty",
			before: nil,
			after:  []filter.Condition{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name+"/menu", func(t *testing.T) {
			var st filter.State
			conds := ui.NewSignalFunc(tc.before, nil)
			calls := 0
			var pt ui.Point
			var h *testkit.Harness
			h = testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyF2, func() {
					conds.Set(tc.after)
					h.ReleaseButton(pt, 0)
				})
				filter.Editor(&st, conds, fields(), filter.Options{
					MenuStyle: filter.ClickMenu,
					OnChange: func(next []filter.Condition) {
						calls++
						conds.Set(next)
					},
				})
			}, testkit.WithSize(900, 480), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			click(t, h.Tester, ui.RoleButton, "Add filter")
			h.Key(0, ui.KeyHome)
			h.Key(0, ui.KeyRight)
			pt = access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目").Bounds.Center()
			h.PressButton(pt, 0, 1)
			h.Key(0, ui.KeyF2)
			if calls != 0 {
				t.Fatalf("%s: same-batch nil/empty slice change allowed stale release (calls=%d)", tc.name, calls)
			}
		})
	}

	t.Run("values-nil-to-empty/clear-button", func(t *testing.T) {
		var st filter.State
		conds := ui.NewSignalFunc([]filter.Condition{{ID: "c1", Field: "project", Operator: "eq", Values: nil}}, nil)
		calls := 0
		var pt ui.Point
		var h *testkit.Harness
		h = testkit.New(t, func() {
			ui.Shortcut(0, ui.KeyF2, func() {
				conds.Set([]filter.Condition{{ID: "c1", Field: "project", Operator: "eq", Values: []string{}}})
				h.ReleaseButton(pt, 0)
			})
			filter.Editor(&st, conds, fields(), filter.Options{
				MenuStyle: filter.ClickMenu,
				OnChange: func(next []filter.Condition) {
					calls++
					conds.Set(next)
				},
			})
		}, testkit.WithSize(900, 480), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		pt = access(t, h.Tester, ui.RoleButton, "Clear all").Bounds.Center()
		h.PressButton(pt, 0, 1)
		h.Key(0, ui.KeyF2)
		if calls != 0 {
			t.Fatalf("same-batch nil->empty Values allowed stale Clear release (calls=%d)", calls)
		}
	})

	t.Run("values-nil-to-empty/remove-button", func(t *testing.T) {
		var st filter.State
		raw := []filter.Condition{{ID: "c1", Field: "project", Operator: "eq", Values: nil}}
		conds := ui.NewSignalFunc(raw, nil)
		calls := 0
		h := testkit.New(t, func() {
			filter.Editor(&st, conds, fields(), filter.Options{
				MenuStyle: filter.ClickMenu,
				OnChange: func(next []filter.Condition) {
					calls++
					conds.Set(next)
				},
			})
		}, testkit.WithSize(900, 480), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		pt := access(t, h.Tester, ui.RoleButton, "Remove Project: ").Bounds.Center()
		h.PressButton(pt, 0, 1)
		// Same-epoch transition from Values: nil to empty non-nil slice must cancel removal.
		raw[0].Values = []string{}
		h.ReleaseButton(pt, 0)
		if calls != 0 {
			t.Fatalf("nil->empty Values transition allowed stale Remove release (calls=%d)", calls)
		}
	})
}

func TestClickMenuSameBatchConditionChangeDropsKeyboardCommit(t *testing.T) {
	var st filter.State
	conds := ui.NewSignalFunc([]filter.Condition{
		{ID: "c1", Field: "project", Operator: "eq", Values: []string{"p1"}},
	}, nil)
	calls := 0
	var h *testkit.Harness
	h = testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyF3, func() {
			conds.Set([]filter.Condition{
				{ID: "c1", Field: "project", Operator: "eq", Values: []string{"p2"}},
			})
			// Dispatch Enter inside the same event batch before reactive Watch flushes.
			h.Key(0, ui.KeyEnter)
		})
		filter.Editor(&st, conds, fields(), filter.Options{
			MenuStyle: filter.ClickMenu,
			OnChange: func(next []filter.Condition) {
				calls++
				conds.Set(next)
			},
		})
	}, testkit.WithSize(900, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	click(t, h.Tester, ui.RoleButton, "Add filter")
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeyRight)
	h.Key(0, ui.KeyEnd) // highlight p3
	h.Key(0, ui.KeyF3)
	if calls != 0 {
		t.Fatalf("same-batch condition change before Watch flush allowed keyboard Enter commit (calls=%d conds=%+v)", calls, conds.Peek())
	}
	if cur := conds.Peek(); len(cur) != 1 || cur[0].Values[0] != "p2" {
		t.Fatalf("host conditions corrupted: %+v", cur)
	}
}

func TestChipRemoveGuardInPlaceVsSyncedUpdate(t *testing.T) {
	t.Run("in-place-edit-same-epoch-removes", func(t *testing.T) {
		var st filter.State
		raw := []filter.Condition{{ID: "c1", Field: "project", Operator: "eq", Values: []string{"p1"}}}
		conds := ui.NewSignalFunc(raw, nil)
		changes := 0
		h := testkit.New(t, func() {
			filter.Editor(&st, conds, fields(), filter.Options{
				OnChange: func(next []filter.Condition) { changes++; conds.Set(next) },
			})
		}, testkit.WithSize(720, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		pt := access(t, h.Tester, ui.RoleButton, "Remove Project: Atlas").Bounds.Center()
		h.Press(pt, 0)
		// In-place edit without notifying signal keeps the same source epoch.
		raw[0].Values = []string{"p2"}
		h.Release(pt)
		if changes != 1 || len(conds.Peek()) != 0 {
			t.Fatalf("in-place edit same epoch should allow remove: changes=%d conds=%+v", changes, conds.Peek())
		}
	})

	t.Run("synced-signal-update-cancels-remove", func(t *testing.T) {
		var st filter.State
		conds := ui.NewSignalFunc([]filter.Condition{{ID: "c1", Field: "project", Operator: "eq", Values: []string{"p1"}}}, nil)
		changes := 0
		h := testkit.New(t, func() {
			filter.Editor(&st, conds, fields(), filter.Options{
				OnChange: func(next []filter.Condition) { changes++; conds.Set(next) },
			})
		}, testkit.WithSize(720, 320), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		pt := access(t, h.Tester, ui.RoleButton, "Remove Project: Atlas").Bounds.Center()
		h.Press(pt, 0)
		conds.Set(slices.Clone([]filter.Condition{{ID: "c1", Field: "project", Operator: "eq", Values: []string{"p2"}}}))
		h.Frame()
		h.Release(pt)
		if changes != 0 || len(conds.Peek()) != 1 || conds.Peek()[0].Values[0] != "p2" {
			t.Fatalf("synced signal update should cancel held remove: changes=%d conds=%+v", changes, conds.Peek())
		}
	})
}

func TestClickMenuReorderPreservesRowButtonAcrossIndexChange(t *testing.T) {
	fs := fields()
	fsSig := ui.NewSignalFunc(fs, nil)
	values := ui.NewSignalFunc([]filter.Condition(nil), nil)
	var st filter.State
	changes := 0
	h := testkit.New(t, func() {
		filter.Editor(&st, values, fsSig, filter.Options{
			MenuStyle: filter.ClickMenu,
			OnChange:  func(next []filter.Condition) { values.Set(next); changes++ },
		})
	}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	click(t, h.Tester, ui.RoleButton, "Add filter")
	click(t, h.Tester, ui.RoleMenuItem, "Project")

	// Press on "中文项目" (index 2), reorder it to index 0 while held, and release
	// on its new bounds. Because row controls are keyed by presentation rather
	// than SourceIndex, the ButtonBase stays mounted and completes the click.
	before := access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目").Bounds
	h.Press(before.Center(), 0)
	fs[0].Options[0], fs[0].Options[2] = fs[0].Options[2], fs[0].Options[0]
	fsSig.Set(fs)
	h.Frame()
	after := access(t, h.Tester, ui.RoleMenuItemRadio, "中文项目").Bounds
	if after.Y == before.Y {
		t.Fatalf("fixture did not move row: before=%+v after=%+v", before, after)
	}
	h.Release(after.Center())
	cur := values.Peek()
	if changes != 1 || len(cur) != 1 || len(cur[0].Values) != 1 || cur[0].Values[0] != "p3" {
		t.Fatalf("reordering identical row rebuilt ButtonBase and dropped held press: changes=%d conds=%+v", changes, cur)
	}
}

func TestSetConditionsBeforeDismissUpdatesChipsAndGuardsRemoval(t *testing.T) {
	for _, tc := range []struct {
		name          string
		setBeforeDism bool
	}{
		{"set-then-dismiss", true},
		{"dismiss-then-set", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st filter.State
			condA := []filter.Condition{{ID: "same", Field: "project", Operator: "eq", Values: []string{"p1"}}}
			condB := []filter.Condition{{ID: "same", Field: "project", Operator: "eq", Values: []string{"p3"}}}
			conds := ui.NewSignalFunc(condA, nil)
			changes := 0
			h := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyF4, func() {
					if tc.setBeforeDism {
						conds.Set(condB)
						st.Dismiss()
					} else {
						st.Dismiss()
						conds.Set(condB)
					}
				})
				filter.Editor(&st, conds, fields(), filter.Options{
					MenuStyle: filter.ClickMenu,
					OnChange: func(next []filter.Condition) {
						changes++
						conds.Set(next)
					},
				})
			}, testkit.WithSize(720, 320), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			rmA := access(t, h.Tester, ui.RoleButton, "Remove Project: Atlas")
			pt := rmA.Bounds.Center()
			h.Press(pt, 0)
			h.Key(0, ui.KeyF4)
			h.Frame()

			// Chip must reflect B immediately rather than staying stuck on A.
			access(t, h.Tester, ui.RoleButton, "Project · 中文项目")
			absent(t, h.Tester, ui.RoleButton, "Project · Atlas")

			// Releasing the stale press held from A must not remove B.
			h.Release(pt)
			h.Frame()
			if changes != 0 || len(conds.Peek()) != 1 || conds.Peek()[0].Values[0] != "p3" {
				t.Fatalf("%s: stale press deleted B or chip stayed stale: changes=%d conds=%+v", tc.name, changes, conds.Peek())
			}
		})
	}
}

func TestCascadingMenuFocusAfterClosingOtherSubmenuAndRTLRemount(t *testing.T) {
	t.Run("close-submenu-a-enter-b-delete-a-keeps-b-focus", func(t *testing.T) {
		fs := fields()
		fsSig := ui.NewSignalFunc(fs, nil)
		values := ui.NewSignalFunc([]filter.Condition(nil), nil)
		var st filter.State
		h := testkit.New(t, func() {
			filter.Editor(&st, values, fsSig, filter.Options{
				MenuStyle: filter.CascadingMenu,
				OnChange:  func(next []filter.Condition) { values.Set(next) },
			})
		}, testkit.WithSize(1000, 640), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		click(t, h.Tester, ui.RoleMenuButton, "Add filter")
		// Enter field 0 (Project) submenu, then exit back to parent via Escape.
		h.Key(0, ui.KeyHome)
		h.Key(0, ui.KeyRight)
		access(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")
		h.Key(0, ui.KeyEscape)
		absent(t, h.Tester, ui.RoleMenuItemRadio, "Atlas")

		// Move to field 1 (Run status) submenu and focus Running.
		h.Key(0, ui.KeyDown)
		h.Key(0, ui.KeyRight)
		access(t, h.Tester, ui.RoleMenuItemRadio, "Running")

		// Remove field 0 (Project) while focus is inside Run status submenu.
		fsSig.Set(fs[1:])
		h.Frame()

		// Focus must stay on Running inside Run status submenu, not jump back to parent.
		h.Key(0, ui.KeyEnter)
		cur := values.Peek()
		if len(cur) != 1 || cur[0].Field != "status" || len(cur[0].Values) != 1 || cur[0].Values[0] != "running" {
			t.Fatalf("removing previously exited field A stole focus from submenu B: committed %+v, want status=running", cur)
		}
	})

	t.Run("rtl-switch-while-submenu-focused-keeps-option-focus", func(t *testing.T) {
		values := ui.NewSignalFunc([]filter.Condition(nil), nil)
		var st filter.State
		h := testkit.New(t, func() {
			ui.Row().Style(s.Size(s.Fill, s.Fill), s.Padding(24, 380)).Children(func() {
				ui.Column().Style(s.Width(320)).Children(func() {
					filter.Editor(&st, values, fields(), filter.Options{
						MenuStyle: filter.CascadingMenu,
						OnChange:  func(next []filter.Condition) { values.Set(next) },
					})
				})
			})
		}, testkit.WithSize(1080, 600), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		click(t, h.Tester, ui.RoleMenuButton, "Add filter")
		h.Key(0, ui.KeyHome)
		h.Key(0, ui.KeyRight)
		h.Key(0, ui.KeyDown) // focus p2 ("Atlas")
		h.Advance(time.Second)

		h.SetDirection(ui.RightToLeft)
		h.Frame()
		h.Frame()

		parentRTL := access(t, h.Tester, ui.RoleMenu, "Add filter").Bounds
		childRTL := access(t, h.Tester, ui.RoleMenu, "Project").Bounds
		if !(childRTL.X+childRTL.W <= parentRTL.X+1) {
			t.Fatalf("submenu did not flip to left in RTL: parent=%+v child=%+v", parentRTL, childRTL)
		}
		// Enter must still commit p2 rather than acting on the parent trigger.
		h.Key(0, ui.KeyEnter)
		cur := values.Peek()
		if len(cur) != 1 || cur[0].Field != "project" || len(cur[0].Values) != 1 || cur[0].Values[0] != "p2" {
			t.Fatalf("RTL submenu remount lost focused option: committed %+v, want project=p2", cur)
		}
	})
}

func TestClickMenuDoubleReanchorKeepsEndItemVisible(t *testing.T) {
	eq := []filter.Operator{{ID: "eq", Label: "is"}}
	opts := make([]filter.Option, 50)
	for i := range opts {
		opts[i] = filter.Option{ID: "o-" + strconv.Itoa(i), Label: "Option " + strconv.Itoa(i+1)}
	}
	fs := []filter.Field{{ID: "many", Label: "Many", Kind: filter.Choice, Operators: eq, Options: opts}}

	for _, tc := range []struct {
		name     string
		reanchor func(h *testkit.Harness, width *ui.Signal[float32])
	}{
		{
			name: "width-threshold",
			reanchor: func(h *testkit.Harness, width *ui.Signal[float32]) {
				width.Set(320)
				h.Frame()
				h.Frame()
				width.Set(600)
				h.Frame()
				h.Frame()
				h.Frame()
			},
		},
		{
			name: "rtl-toggle",
			reanchor: func(h *testkit.Harness, _ *ui.Signal[float32]) {
				h.SetDirection(ui.RightToLeft)
				h.Frame()
				h.Frame()
				h.SetDirection(ui.LeftToRight)
				h.Frame()
				h.Frame()
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			width := ui.NewSignal[float32](600)
			values := ui.NewSignalFunc([]filter.Condition(nil), nil)
			var st filter.State
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(width)).Children(func() {
					filter.Editor(&st, values, fs, filter.Options{
						MenuStyle: filter.ClickMenu,
						OnChange:  func(next []filter.Condition) { values.Set(next) },
					})
				})
			}, testkit.WithSize(720, 560), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			click(t, h.Tester, ui.RoleButton, "Add filter")
			click(t, h.Tester, ui.RoleMenuItem, "Many")
			h.Key(0, ui.KeyEnd)
			h.Frame()

			// Re-anchor twice so a fresh List mounts while Stage and
			// ValueIndex stay unchanged.
			tc.reanchor(h, width)

			panel := access(t, h.Tester, ui.RoleDialog, "Add filter").Bounds
			last := access(t, h.Tester, ui.RoleMenuItemRadio, "Option 50").Bounds
			if last.H <= 0 || last.Y < panel.Y-1 || last.Y+last.H > panel.Y+panel.H+1 {
				t.Fatalf("Option 50 scrolled out of view after double re-anchor: item=%+v panel=%+v", last, panel)
			}
			h.Key(0, ui.KeyEnter)
			cur := values.Peek()
			if len(cur) != 1 || len(cur[0].Values) != 1 || cur[0].Values[0] != "o-49" {
				t.Fatalf("Enter after double re-anchor committed %+v, want o-49", cur)
			}
		})
	}
}

func TestClickMenuEnterFieldReadsInPlaceMutatedOptions(t *testing.T) {
	fs := fields()
	values := ui.NewSignalFunc([]filter.Condition(nil), nil)
	var st filter.State
	h := testkit.New(t, func() {
		filter.Editor(&st, values, fs, filter.Options{
			MenuStyle: filter.ClickMenu,
			OnChange:  func(next []filter.Condition) { values.Set(next) },
		})
	}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	click(t, h.Tester, ui.RoleButton, "Add filter")
	// Mutate Project's options in place without calling a reactive Signal.
	fs[0].Options = []filter.Option{{ID: "fresh", Label: "Fresh option"}}
	h.Key(0, ui.KeyRight)
	access(t, h.Tester, ui.RoleMenuItemRadio, "Fresh option")
	h.Key(0, ui.KeyRight)
	access(t, h.Tester, ui.RoleMenuItemRadio, "Fresh option")
	h.Key(0, ui.KeyEnter)
	cur := values.Peek()
	if len(cur) != 1 || cur[0].Field != "project" || len(cur[0].Values) != 1 || cur[0].Values[0] != "fresh" {
		t.Fatalf("entering field after in-place option replacement committed %+v, want fresh", cur)
	}
}

func TestLabelsInvalidOverridesDiagnosticPrefix(t *testing.T) {
	fs := []filter.Field{{
		ID: "due", Label: "Due date", Kind: filter.Date,
		Operators: []filter.Operator{{ID: "is"}},
	}}
	conds := []filter.Condition{{ID: "c1", Field: "due", Operator: "is", Text: "bad-date"}}
	var st filter.State
	h := testkit.New(t, func() {
		filter.Editor(&st, conds, fs, filter.Options{
			Labels: filter.Labels{
				Remove:  prop.Str("Remove"),
				Invalid: prop.Str("Attention needed"),
			},
			OnChange: func([]filter.Condition) {},
		})
	}, testkit.WithSize(760, 240), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	rm := access(t, h.Tester, ui.RoleButton, "Remove Due date: bad-date")
	want := "Attention needed · Use YYYY-MM-DD: Due date · bad-date"
	got := strings.TrimPrefix(rm.Description, "Remove Due date: bad-date\n")
	if got != want {
		t.Fatalf("custom Labels.Invalid description = %q, want %q", got, want)
	}
}

func TestFilterRefreshViewport(t *testing.T) {
	for _, style := range []filter.MenuStyle{filter.ClickMenu, filter.CascadingMenu} {
		for _, mode := range []string{"move", "browse", "disable", "delete", "branch", "hover", "replace", "field", "escape", "right", "enter", "twice", "type", "remove"} {
			if style != filter.ClickMenu && (mode == "twice" || mode == "type" || mode == "remove") {
				continue
			}
			scrollField := mode == "field" || mode == "right" || mode == "enter"
			if (mode == "branch" || scrollField || mode == "escape") && style != filter.CascadingMenu {
				continue
			}
			t.Run(strconv.Itoa(int(style))+"/"+mode, func(t *testing.T) {
				fs := fields()[:1]
				opts := make([]filter.Option, 100)
				for i := range opts {
					opts[i] = filter.Option{ID: strconv.Itoa(i), Label: "Choice " + strconv.Itoa(i)}
				}
				if mode == "type" {
					opts[3].Label = "Zebra"
				}
				fs[0].Options = opts
				if mode == "branch" || scrollField {
					for i := range 40 {
						f := fs[0]
						f.ID = strconv.Itoa(i)
						f.Label = "Field " + f.ID
						fs = append(fs, f)
					}
				}
				data := ui.NewSignalFunc(fs, nil)
				var st filter.State
				var got []filter.Condition
				h := testkit.New(t, func() {
					filter.Editor(&st, []filter.Condition(nil), data, filter.Options{MenuStyle: style, OnChange: func(v []filter.Condition) { got = v }})
				}, testkit.WithSize(960, 520), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				role := ui.RoleButton
				if style == filter.CascadingMenu {
					role = ui.RoleMenuButton
				}
				click(t, h.Tester, role, "Add filter")
				h.Key(0, ui.KeyHome)
				if scrollField {
					b := access(t, h.Tester, ui.RoleMenu, "Add filter").Bounds
					h.Scroll(ui.Point{X: b.X + 2, Y: b.Center().Y}, 0, 600)
					h.Frame()
					if !access(t, h.Tester, ui.RoleMenuItem, fs[0].Label).Offscreen {
						t.Fatal("field did not scroll away")
					}
					if mode != "field" {
						if !access(t, h.Tester, ui.RoleMenuItem, fs[0].Label).Focused {
							t.Fatal("missing focus on scrolled field")
						}
						key := ui.KeyRight
						if mode == "enter" {
							key = ui.KeyEnter
						}
						h.Key(0, key)
						if access(t, h.Tester, ui.RoleMenuItem, fs[0].Label).Offscreen {
							t.Fatalf("field offscreen, child=%t", h.HasText("Choice 0"))
						}
						if !h.HasText("Choice 0") {
							h.Key(0, key)
						}
						if !h.HasText("Choice 0") {
							t.Fatal("cannot reopen submenu")
						}
						return
					}
					data.Set(fs[1:])
					h.Frame()
					if !access(t, h.Tester, ui.RoleMenuItem, fs[1].Label).Offscreen {
						t.Fatal("removal interrupted browsing")
					}
					return
				}
				h.Key(0, ui.KeyRight)
				h.Key(0, ui.KeyDown)
				row := access(t, h.Tester, ui.RoleMenuItemRadio, "Choice 1")
				visible := func(name string) bool { r, ok := h.AccessByRole(ui.RoleMenuItemRadio, name); return ok && !r.Offscreen }
				if mode == "escape" {
					if !visible("Choice 1") {
						t.Fatal("child not open")
					}
					h.KeyPress(0, ui.KeyEscape)
					h.KeyRepeat(0, ui.KeyEscape)
					h.KeyRelease(0, ui.KeyEscape)
					if visible("Choice 1") || !h.HasText(fs[0].Label) {
						t.Fatal("held Escape did not close just the child")
					}
					h.Key(0, ui.KeyEscape)
					if h.HasText(fs[0].Label) {
						t.Fatal("second press did not close parent")
					}
					return
				}
				if mode == "remove" || mode == "browse" || mode == "replace" {
					pt := row.Bounds.Center()
					if style == filter.CascadingMenu {
						pt.X = access(t, h.Tester, ui.RoleMenu, fs[0].Label).Bounds.X + 2
					}
					h.Scroll(pt, 0, 900)
					h.Frame()
					if visible("Choice 1") {
						t.Fatal("did not scroll")
					}
				}
				switch mode {
				case "branch":
					fs[0], fs[40] = fs[40], fs[0]
				case "hover":
					h.MoveTo(access(t, h.Tester, ui.RoleMenuItemRadio, "Choice 2").Bounds.Center())
					opts[2], opts[99] = opts[99], opts[2]
				case "remove":
					fs[0].Options = append(opts[:1], opts[2:]...)
				case "twice":
					opts[1], opts[40] = opts[40], opts[1]
					data.Set(fs)
					ui.Flush()
					opts[40], opts[80] = opts[80], opts[40]
				case "type":
					h.MoveTo(access(t, h.Tester, ui.RoleMenuItemRadio, "Choice 2").Bounds.Center())
					h.Key(0, ui.KeyZ)
					opts[3], opts[99] = opts[99], opts[3]
				case "replace":
					opts[1].Disabled = true
				case "move", "browse":
					opts[1], opts[99] = opts[99], opts[1]
				default:
					h.Key(0, ui.KeyEnd)
					if !visible("Choice 99") {
						t.Fatal("End did not reveal last row")
					}
					if mode == "delete" {
						fs[0].Options = opts[:99]
					} else {
						opts[99].Disabled = true
					}
				}
				data.Set(fs)
				h.Frame()
				switch mode {
				case "branch":
					h.Frame()
					if !access(t, h.Tester, ui.RoleMenuItem, fs[40].Label).Offscreen {
						t.Fatal("field did not move out of view")
					}
					if h.HasText("Choice 1") || !access(t, h.Tester, ui.RoleMenu, "Add filter").Focused {
						t.Fatal("child still open or parent not focused")
					}
					h.Key(0, ui.KeyEnter)
					if len(got) > 0 {
						t.Fatal("orphaned branch submitted")
					}
				case "type":
					if !visible("Zebra") {
						t.Error("lost type-ahead selection")
					}
					h.Key(0, ui.KeyEnter)
					if len(got) != 1 || len(got[0].Values) != 1 || got[0].Values[0] != "3" {
						t.Fatalf("type-ahead did not select Zebra: %v", got)
					}
				case "move", "twice":
					if !visible("Choice 1") {
						t.Fatal("lost highlighted row")
					}
				case "hover":
					if visible("Choice 2") {
						t.Fatal("followed pointer target")
					}
				case "replace", "remove":
					if visible("Choice 0") || visible("Choice 2") {
						t.Fatal("replacement interrupted browsing")
					}
					h.Key(0, ui.KeyEnter)
					if len(got) != 0 {
						t.Fatalf("submitted hidden replacement %v", got)
					}
				case "browse":
					if visible("Choice 1") || visible("Choice 0") {
						t.Fatal("interrupted browsing")
					}
				default:
					firstVisible := visible("Choice 0")
					h.Key(0, ui.KeyEnter)
					if !firstVisible && len(got) > 0 && got[0].Values[0] == "0" {
						t.Fatal("submitted invisible replacement")
					}
				}
			})
		}
	}
}

func TestFilterEscapeReturnsToHostAfterRelease(t *testing.T) {
	for _, style := range []filter.MenuStyle{filter.ClickMenu, filter.CascadingMenu} {
		t.Run(strconv.Itoa(int(style)), func(t *testing.T) {
			calls := 0
			var st filter.State
			h := testkit.New(t, func() {
				ui.Column().OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEscape {
						calls++
						return true
					}
					return false
				}).Children(func() {
					filter.Editor(&st, []filter.Condition(nil), fields(), filter.Options{MenuStyle: style, OnChange: func([]filter.Condition) {}})
				})
			}, testkit.WithSize(960, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			role := ui.RoleButton
			if style == filter.CascadingMenu {
				role = ui.RoleMenuButton
			}
			click(t, h.Tester, role, "Add filter")
			h.Key(0, ui.KeyHome)
			if !h.HasText(fields()[0].Label) {
				t.Fatal("missing field")
			}
			h.KeyPress(0, ui.KeyEscape)
			if h.HasText(fields()[0].Label) || calls != 0 {
				t.Fatal("did not close just the menu")
			}
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			if calls != 0 {
				t.Fatal("repeat reached host")
			}
			h.Key(0, ui.KeyEscape)
			if calls != 1 {
				t.Fatal("fresh press did not reach host")
			}
		})
	}
}
