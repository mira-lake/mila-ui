package meter_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	meterui "github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestContextWindowCategoriesKeepMapActionAndIndependentPreferences(t *testing.T) {
	st := newWindowState(false, true)
	calls := 0
	h := windowTester(t, st, meterui.ContextWindowOptions{
		OnCompact: func() { calls++ },
	})
	tt := h.Tester
	before, _ := tt.AccessByRole(ui.RoleMeter, "")
	trigger, ok := tt.AccessByRole(ui.RoleDisclosure, "分类明细")
	if !ok || !trigger.Expanded || trigger.Bounds.W < before.Bounds.W {
		t.Fatal("category trigger must cover the whole caption row")
	}
	if err := tt.Click("Files, 21.2k, 4.5%"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	buttonBefore, _ := tt.AccessByRole(ui.RoleButton, "压缩上下文")
	// The caption's leading text, far from its trailing arrow, is also a target.
	tt.ClickAt(ui.Point{X: trigger.Bounds.X + 4, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
	if st.CategoriesExpanded() || !st.WindowExpanded() {
		t.Fatal("category collapse changed another disclosure preference")
	}
	if _, ok := tt.AccessByRole(ui.RoleToggleButton, "Messages, 257.0k, 54.1%"); ok {
		t.Fatal("closing category rows remained accessible during their exit")
	}
	tt.Advance(80 * time.Millisecond)
	buttonDuring, _ := tt.AccessByRole(ui.RoleButton, "压缩上下文")
	tt.Advance(time.Second)
	after, ok := tt.AccessByRole(ui.RoleMeter, "")
	buttonAfter, actionPresent := tt.AccessByRole(ui.RoleButton, "压缩上下文")
	if !ok || after.Bounds != before.Bounds || !actionPresent || buttonAfter.Bounds.Y >= buttonDuring.Bounds.Y || buttonDuring.Bounds.Y >= buttonBefore.Bounds.Y {
		t.Fatal("collapse hid/moved the map or did not naturally close the space above the action")
	}
	if !tt.HasText("128.6k 可用") || !tt.HasText("预留缓冲 · 28.0k") {
		t.Fatal("category collapse hid the budget")
	}
	if err := tt.Click("压缩上下文"); err != nil || calls != 1 {
		t.Fatal("compaction action became unavailable with the categories hidden")
	}
	if !st.Update(st.Snapshot().Ref, windowSnapshot(true)) {
		t.Fatal("snapshot update rejected")
	}
	tt.Frame()
	tt.Advance(time.Second)
	if st.CategoriesExpanded() || !tt.HasText("122.0k") || !tt.HasText("325.0k 可用") {
		t.Fatal("a new snapshot replaced the category preference")
	}
	for range 2 {
		if err := tt.Click("上下文"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
	}
	if st.CategoriesExpanded() {
		t.Fatal("outer folding replaced the independent category preference")
	}
	if err := tt.Click("分类明细"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !st.CategoriesExpanded() || !tt.HasText("Messages, 42.0k, 8.8%") {
		t.Fatal("reopening did not restore current categories")
	}
}

func TestContextWindowCategoryDisclosureKeyboardLocalityAndReducedMotion(t *testing.T) {
	for _, mode := range []string{"animated", "scoped-reduced", "system-reduced"} {
		t.Run(mode, func(t *testing.T) {
			first := newWindowState(false, true)
			second := newWindowState(false, true)
			active := ui.NewSignal(first)
			localReduce := ui.NewSignal(mode == "scoped-reduced")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(360)).Children(func() {
					theme.WithReducedMotion(localReduce, func() {
						ui.DynamicOn(active.Get, func(st *meterui.ContextCapacityState) {
							meterui.ContextWindow(st, meterui.ContextWindowOptions{})
						})
					})
					ui.Button("After")
				})
			}, testkit.WithSize(500, 900), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(mode == "system-reduced"))
			tt := h.Tester
			if err := tt.Click("分类明细"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("After") {
				t.Fatal("hidden categories retained keyboard stops")
			}
			tt.Key(ui.Shift, ui.KeyTab)
			for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
				tt.Key(0, key)
				tt.Advance(time.Second)
			}
			trigger, ok := tt.AccessByRole(ui.RoleDisclosure, "分类明细")
			if !ok || trigger.Expanded || !tt.Focused("分类明细") || hasPendingWork(tt) {
				t.Fatal("Enter/Space failed to toggle and settle the local disclosure")
			}
			if !first.Update(first.Snapshot().Ref, windowSnapshot(true)) {
				t.Fatal("snapshot update rejected")
			}
			tt.Frame()
			tt.Advance(time.Second)
			trigger, _ = tt.AccessByRole(ui.RoleDisclosure, "分类明细")
			if trigger.Expanded {
				t.Fatal("window-local category preference followed a snapshot revision")
			}
			active.Set(second)
			tt.Frame()
			trigger, _ = tt.AccessByRole(ui.RoleDisclosure, "分类明细")
			if !trigger.Expanded {
				t.Fatal("a new original object inherited another window's category preference")
			}
		})
	}
}

func TestContextWindowCategoryDisclosureNarrowHoverAndFocusRecovery(t *testing.T) {
	for _, dark := range []bool{false, true} {
		mode := theme.AppearanceLight
		if dark {
			mode = theme.AppearanceDark
		}
		st := newWindowState(false, true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(260), s.Padding(12)).Children(func() {
				meterui.ContextWindow(st, meterui.ContextWindowOptions{})
			})
		}, testkit.WithSize(300, 1000), testkit.WithMode(mode))
		tt := h.Tester
		tt.SetLocale("en")
		trigger, ok := tt.AccessByRole(ui.RoleDisclosure, "Context categories")
		threshold, thresholdPresent := tt.Find("Compaction threshold: 80%")
		if !ok || !thresholdPresent || threshold.X < trigger.Bounds.X || threshold.X+threshold.W > trigger.Bounds.X+trigger.Bounds.W {
			t.Fatal("the English caption escaped its narrow trigger")
		}
		x, y := int(trigger.Bounds.X+trigger.Bounds.W/2), int(trigger.Bounds.Y+trigger.Bounds.H-2)
		before := tt.Image().RGBAAt(x, y)
		tt.MoveTo(ui.Point{X: trigger.Bounds.X + 2, Y: trigger.Bounds.Y + trigger.Bounds.H/2})
		tt.Advance(time.Second)
		if tt.Image().RGBAAt(x, y) == before {
			t.Fatal("hovering the leading caption did not tint the complete row")
		}
		if err := tt.Click("Messages, 257.0k, 54.1%"); err != nil {
			t.Fatal(err)
		}
		st.SetCategoriesExpanded(false)
		tt.Frame()
		tt.Advance(time.Second)
		if !tt.Focused("Context categories") {
			t.Fatal("host collapse stranded focus inside hidden categories")
		}
	}
}

func TestContextWindowCategoryDisclosureAbsentWithoutDetails(t *testing.T) {
	empty := windowSnapshot(false)
	empty.Categories = nil
	st := meterui.NewContextCapacityState(empty)
	st.SetCategoriesExpanded(false)
	h := windowTester(t, st, meterui.ContextWindowOptions{})
	tt := h.Tester
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "分类明细"); ok || !tt.HasText("每格约 2.4k") {
		t.Fatal("an empty list gained a meaningless disclosure or lost the map caption")
	}
	if !st.Update(empty.Ref, windowSnapshot(false)) {
		t.Fatal("categories arrival update rejected")
	}
	tt.Frame()
	trigger, ok := tt.AccessByRole(ui.RoleDisclosure, "分类明细")
	if !ok || trigger.Expanded || st.CategoriesExpanded() {
		t.Fatal("arriving categories replaced the caller's closed preference")
	}
}
