package contextmeter_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	meterui "github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/contextmeter"
)

func TestContextWindowCategoriesKeepMapActionAndIndependentPreferences(t *testing.T) {
	st := newWindowState(false, true)
	calls := 0
	h := windowTester(t, st, contextmeter.ContextWindowOptions{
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
						ui.DynamicOn(active.Get, func(st *contextmeter.ContextCapacityState) {
							contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{})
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
			if !ok || trigger.Expanded || !tt.Focused("分类明细") || testkit.HasPendingWork(tt) {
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
				contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{})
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
	st := contextmeter.NewContextCapacityState(empty)
	st.SetCategoriesExpanded(false)
	h := windowTester(t, st, contextmeter.ContextWindowOptions{})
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

func TestContextWindowHoverStationaryAndVisibleAmount(t *testing.T) {
	t.Run("stationary-transitions", func(t *testing.T) {
		snap := windowSnapshot(false)
		snap.Categories[4].Name = "History summary"
		snap.Categories[5].Name = "Messages and tool results"
		st := contextmeter.NewContextCapacityState(snap)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(380)).Children(func() {
				contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{OnCompact: func() {}})
			})
		}, testkit.WithSize(500, 900), testkit.WithMode(theme.AppearanceLight))
		tt := h.Tester
		tt.SetLocale("en")
		tt.Frame()

		roleRect := func(role ui.AccessRole, name string) ui.Rect {
			t.Helper()
			info, ok := tt.AccessByRole(role, name)
			if !ok {
				t.Fatalf("missing %v %q in %v", role, name, tt.Texts())
			}
			return info.Bounds
		}
		textRect := func(text string) ui.Rect {
			t.Helper()
			r, ok := tt.Find(text)
			if !ok {
				t.Fatalf("missing text %q in %v", text, tt.Texts())
			}
			return r
		}

		grid := roleRect(ui.RoleMeter, "")
		trigIdle := roleRect(ui.RoleDisclosure, "Context categories")
		threshIdle := textRect("Compaction threshold: 80%")
		capIdle := textRect("About 2.4k per cell")
		histIdle := roleRect(ui.RoleToggleButton, "History summary, 0, 0.0%")
		msgIdle := roleRect(ui.RoleToggleButton, "Messages and tool results, 257.0k, 54.1%")
		compactIdle := roleRect(ui.RoleButton, "Compact context")

		row := windowGridRow(t, tt, grid, 1)
		step := row[1].X - row[0].X
		blueCell := ui.Point{X: row[0].X + 5*step + row[0].W/2, Y: row[0].Y + 3*step + row[0].H/2}
		blank := ui.Point{X: 490, Y: 890}
		msgUpper := ui.Point{X: msgIdle.X + msgIdle.W/2, Y: msgIdle.Y + 4}
		msgLower := ui.Point{X: msgIdle.X + msgIdle.W/2, Y: msgIdle.Y + msgIdle.H - 4}
		histMid := ui.Point{X: histIdle.X + histIdle.W/2, Y: histIdle.Y + histIdle.H/2}

		tt.MoveTo(blank)
		tt.Advance(time.Second)
		madeBefore := tt.Stats().Made
		for _, tc := range []struct {
			stage, want string
			pt          ui.Point
		}{
			{"last-row-upper", "Messages and tool results · 257.0k", msgUpper},
			{"leave-after-upper", "About 2.4k per cell", blank},
			{"last-row-lower", "Messages and tool results · 257.0k", msgLower},
			{"legend-to-blue-same", "Messages and tool results · 257.0k", blueCell},
			{"blue-to-zero-diff", "History summary · 0", histMid},
			{"zero-to-blue-diff", "Messages and tool results · 257.0k", blueCell},
			{"blue-to-last-same", "Messages and tool results · 257.0k", msgUpper},
			{"final-leave", "About 2.4k per cell", blank},
		} {
			tt.MoveTo(tc.pt)
			tt.Advance(time.Second)
			capRect := textRect(tc.want)
			if capRect.Y != capIdle.Y || capRect.H != capIdle.H ||
				roleRect(ui.RoleDisclosure, "Context categories") != trigIdle ||
				textRect("Compaction threshold: 80%") != threshIdle ||
				roleRect(ui.RoleToggleButton, "History summary, 0, 0.0%") != histIdle ||
				roleRect(ui.RoleToggleButton, "Messages and tool results, 257.0k, 54.1%") != msgIdle ||
				roleRect(ui.RoleButton, "Compact context") != compactIdle ||
				testkit.HasPendingWork(tt) {
				t.Fatalf("%s shifted layout or failed to settle (cap=%+v idle=%+v)", tc.stage, capRect, capIdle)
			}
		}
		if got := tt.Stats().Made; got != madeBefore {
			t.Fatalf("pointer hover rebuilt elements: made %d -> %d", madeBefore, got)
		}
		tt.MoveTo(row[0].Center())
		tt.Advance(time.Second)
		if !tt.HasText("System · 12.0k") {
			t.Fatal("first cell did not inspect System")
		}
		updateState(t, st, func(cur *contextmeter.ContextSnapshot) {
			cur.Categories[1].Value.Amount += cur.Categories[0].Value.Amount
			cur.Categories[0].Value.Amount = 0
		})
		tt.Advance(time.Second)
		info, ok := tt.AccessByRole(ui.RoleDisclosure, "Context categories")
		if !ok || !tt.HasText("Tools · 31.0k") || !strings.Contains(info.Description, "Tools · 31.0k") || testkit.HasPendingWork(tt) {
			t.Fatalf("inspection did not follow the cell under a stationary pointer: %q %v", info.Description, tt.Texts())
		}
	})

	t.Run("long-name-visible-amount-and-edges", func(t *testing.T) {
		const longName = "Extended repository symbol index and cross-workspace conversation history"
		for _, tc := range []struct {
			name      string
			width     float32
			threshold float64
		}{
			{"standard-360", 360, 0.8},
			{"narrow-220", 220, 0.8},
			{"narrow-no-threshold", 220, 0},
		} {
			t.Run(tc.name, func(t *testing.T) {
				snap := windowSnapshot(false)
				snap.Threshold = tc.threshold
				snap.Categories = []contextmeter.ContextCategory{
					{ID: "long", Name: longName, Value: contextmeter.ContextAmount{Known: true, Amount: 257000}, Color: meterui.UsageColor(nil, 2)},
					{ID: "empty", Name: "", Value: contextmeter.ContextAmount{Known: true, Amount: 61400}, Color: meterui.UsageColor(nil, 0)},
					{ID: "zero", Name: "Empty summary", Value: contextmeter.ContextAmount{Known: true, Amount: 0}, Color: meterui.UsageColor(nil, 4)},
				}
				st := contextmeter.NewContextCapacityState(snap)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(tc.width)).Children(func() {
						contextmeter.ContextWindow(st, contextmeter.ContextWindowOptions{})
					})
				}, testkit.WithSize(max(tc.width+40, 300), 900), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				tt := h.Tester
				tt.SetLocale("en")
				tt.Frame()

				trigIdle := h.MustAccessByRole(ui.RoleDisclosure, "Context categories")
				longRow := h.MustAccessByRole(ui.RoleToggleButton, longName+", 257.0k, 54.1%")
				zeroRow := h.MustAccessByRole(ui.RoleToggleButton, "Empty summary, 0, 0.0%")
				emptyRow := h.MustAccessByRole(ui.RoleToggleButton, ", 61.4k, 12.9%")

				// Changing the hovered long-name amount must visibly alter pixels inside the header caption.
				tt.MoveTo(ui.Point{X: longRow.Bounds.X + 20, Y: longRow.Bounds.Y + longRow.Bounds.H/2})
				tt.Frame()
				if got, _ := tt.AccessByRole(ui.RoleDisclosure, "Context categories"); !tt.HasText(longName+" · 257.0k") || got.Bounds != trigIdle.Bounds {
					t.Fatalf("long hover caption/bounds mismatch: got=%+v want=%+v texts=%v", got.Bounds, trigIdle.Bounds, tt.Texts())
				}
				imgBefore := testkit.CropRGBA(tt.Image(), trigIdle.Bounds)
				updateState(t, st, func(cur *contextmeter.ContextSnapshot) {
					cur.Categories[0].Value.Amount = 247000
					cur.Categories[1].Value.Amount = 71400
				})
				tt.Frame()
				changed := testkit.DiffPixels(imgBefore, testkit.CropRGBA(tt.Image(), trigIdle.Bounds))
				if changed == 0 || !tt.HasText(longName+" · 247.0k") {
					t.Fatalf("trailing amount clipped away under long name at width %.0f (changed=%d)", tc.width, changed)
				}
				if got, _ := tt.AccessByRole(ui.RoleToggleButton, "Empty summary, 0, 0.0%"); got.Bounds != zeroRow.Bounds {
					t.Fatalf("legend shifted on long hover: %+v vs %+v", got.Bounds, zeroRow.Bounds)
				}
				if tc.threshold == 0 {
					return
				}
				for _, edge := range []struct {
					pt   ui.Point
					want string
				}{
					{ui.Point{X: emptyRow.Bounds.X + 20, Y: emptyRow.Bounds.Y + emptyRow.Bounds.H/2}, "71.4k"},
					{ui.Point{X: zeroRow.Bounds.X + 20, Y: zeroRow.Bounds.Y + zeroRow.Bounds.H/2}, "Empty summary · 0"},
				} {
					tt.MoveTo(edge.pt)
					tt.Frame()
					if got, _ := tt.AccessByRole(ui.RoleDisclosure, "Context categories"); !tt.HasText(edge.want) || got.Bounds != trigIdle.Bounds {
						t.Fatalf("edge %q shifted trigger or lost caption: got=%+v want=%+v", edge.want, got.Bounds, trigIdle.Bounds)
					}
				}
				tt.MoveTo(ui.Point{X: 1, Y: 1})
				updateState(t, st, func(cur *contextmeter.ContextSnapshot) { cur.Window.Known = false })
				tt.Frame()
				if got, _ := tt.AccessByRole(ui.RoleDisclosure, "Context categories"); !tt.HasText("Distribution unknown") || got.Bounds.H != trigIdle.Bounds.H {
					t.Fatalf("unknown window lost fallback or changed trigger height: got=%+v wantH=%g", got.Bounds, trigIdle.Bounds.H)
				}
			})
		}
	})
}
