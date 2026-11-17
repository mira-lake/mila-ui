package meter_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	meterui "github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestContextWindowCategoriesKeepMapActionAndIndependentPreferences(t *testing.T) {
	v := windowSnapshot(false)
	outer, categories, files := true, true, false
	o := windowOptions(&outer, &files)
	o.CategoriesExpanded = &categories
	calls := 0
	o.OnCompact = func() { calls++ }
	tt := windowTester(&v, &o)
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
	tt.ClickAt(trigger.Bounds.X+4, trigger.Bounds.Y+trigger.Bounds.H/2)
	if categories || !outer || !files {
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
	if tt.HasText("AGENTS.md") || !tt.HasText("128.6k 可用") || !tt.HasText("预留缓冲 · 28.0k") {
		t.Fatal("category collapse hid the budget or left file children visible")
	}
	if err := tt.Click("压缩上下文"); err != nil || calls != 1 {
		t.Fatal("compaction action became unavailable with the categories hidden")
	}
	v = windowSnapshot(true)
	tt.Frame()
	tt.Advance(time.Second)
	if categories || !tt.HasText("122.0k") || !tt.HasText("325.0k 可用") {
		t.Fatal("a new snapshot replaced the category preference")
	}
	for range 2 {
		if err := tt.Click("上下文"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
	}
	if categories || !files {
		t.Fatal("outer folding replaced independent category/file preferences")
	}
	if err := tt.Click("分类明细"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !categories || !files || !tt.HasText("AGENTS.md") || !tt.HasText("Messages, 42.0k, 8.8%") {
		t.Fatal("reopening did not restore current categories and the file preference")
	}
}

func TestContextWindowCategoryDisclosureKeyboardLocalityAndReducedMotion(t *testing.T) {
	for _, mode := range []string{"animated", "instance-reduced", "system-reduced"} {
		t.Run(mode, func(t *testing.T) {
			v := windowSnapshot(false)
			o := windowOptions(nil, nil)
			o.ReduceMotion = mode == "instance-reduced"
			object := "first"
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(360).Children(func() {
					c.Key(object)
					meterui.ContextWindow(c, v, o)
					ui.Button(c, "After")
				})
			}, 500, 900)
			if mode == "system-reduced" {
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			}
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
			if !ok || trigger.Expanded || !tt.Focused("分类明细") || tt.FramePending() {
				t.Fatal("Enter/Space failed to toggle and settle the local disclosure")
			}
			v = windowSnapshot(true)
			tt.Frame()
			tt.Advance(time.Second)
			trigger, _ = tt.AccessByRole(ui.RoleDisclosure, "分类明细")
			if trigger.Expanded {
				t.Fatal("window-local category preference followed a snapshot revision")
			}
			object = "second"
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
		v := windowSnapshot(false)
		categories := true
		o := windowOptions(nil, nil)
		o.CategoriesExpanded = &categories
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(dark))
			ui.Column(c).Width(260).Padding(12).Children(func() { meterui.ContextWindow(c, v, o) })
		}, 300, 1000)
		tt.SetLocale("en")
		trigger, ok := tt.AccessByRole(ui.RoleDisclosure, "Context categories")
		threshold, thresholdPresent := tt.Find("Compaction threshold: 80%")
		if !ok || !thresholdPresent || threshold.X < trigger.Bounds.X || threshold.X+threshold.W > trigger.Bounds.X+trigger.Bounds.W {
			t.Fatal("the English caption escaped its narrow trigger")
		}
		x, y := int(trigger.Bounds.X+trigger.Bounds.W/2), int(trigger.Bounds.Y+trigger.Bounds.H-2)
		before := tt.Image().RGBAAt(x, y)
		tt.Move(trigger.Bounds.X+2, trigger.Bounds.Y+trigger.Bounds.H/2)
		tt.Advance(time.Second)
		if tt.Image().RGBAAt(x, y) == before {
			t.Fatal("hovering the leading caption did not tint the complete row")
		}
		if err := tt.Click("Messages, 257.0k, 54.1%"); err != nil {
			t.Fatal(err)
		}
		categories = false
		tt.Frame()
		tt.Advance(time.Second)
		if !tt.Focused("Context categories") {
			t.Fatal("host collapse stranded focus inside hidden categories")
		}
	}
}

func TestContextWindowCategoryDisclosureAbsentWithoutDetails(t *testing.T) {
	v := windowSnapshot(false)
	v.Categories = nil
	o := windowOptions(nil, nil)
	o.Usage.Files = nil
	categories := false
	o.CategoriesExpanded = &categories
	tt := windowTester(&v, &o)
	if _, ok := tt.AccessByRole(ui.RoleDisclosure, "分类明细"); ok || !tt.HasText("每格约 2.4k") {
		t.Fatal("an empty list gained a meaningless disclosure or lost the map caption")
	}
	v = windowSnapshot(false)
	tt.Frame()
	trigger, ok := tt.AccessByRole(ui.RoleDisclosure, "分类明细")
	if !ok || trigger.Expanded || categories {
		t.Fatal("arriving categories replaced the caller's closed preference")
	}
}
