package selectionbar_test

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func constInt(v int) func() int { return func() int { return v } }

func barActions(calls map[string]int, destructive bool) []selectionbar.Action {
	actions := []selectionbar.Action{
		{ID: "archive", Label: "Archive", Icon: icons.Archive(), OnClick: func() { calls["archive"]++ }},
		{ID: "review", Label: "Mark reviewed", Icon: icons.CheckCheck(), OnClick: func() { calls["review"]++ }},
	}
	if destructive {
		actions = append(actions, selectionbar.Action{
			ID: "delete", Label: "Delete", Icon: icons.Trash2(), Destructive: true,
			OnClick: func() { calls["delete"]++ },
		})
	}
	return actions
}

func TestBarAppearsForHostCountAndReportsActionsOnly(t *testing.T) {
	count := ui.NewSignal(0)
	calls := map[string]int{}
	clears := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			selectionbar.Bar(count, barActions(calls, true), selectionbar.Options{
				Total:      constInt(12),
				Noun:       prop.Str("project"),
				NounPlural: prop.Str("projects"),
				OnClear:    func() { clears++ },
			})
		})
	}, testkit.WithSize(700, 400))
	h.UseScreenReader()
	h.SetLocale("en")
	h.Frame()
	if h.HasText("Archive") || h.HasText("3") {
		t.Fatal("bar rendered without a host selection")
	}

	count.Set(3)
	h.Frame()
	for _, label := range []string{"3", "projects", "Archive", "Mark reviewed", "Delete", "Clear selection"} {
		if _, ok := h.Find(label); !ok {
			t.Fatalf("missing %q with three selected", label)
		}
	}
	if !slices.Contains(h.Announcements(), "3 projects selected") {
		t.Fatalf("count was not announced once: %v", h.Announcements())
	}
	h.MustClick("Archive")
	if calls["archive"] != 1 || calls["review"] != 0 || clears != 0 {
		t.Fatalf("one activation ran the wrong callbacks: %v clear=%d", calls, clears)
	}
	if count.Peek() != 3 || !h.HasText("Archive") {
		t.Fatal("the bar changed the host selection after an action")
	}
	h.MustClick("Clear selection")
	if clears != 1 {
		t.Fatalf("clear callback ran %d times, want 1", clears)
	}
	if !h.HasText("Archive") {
		t.Fatal("the bar cleared itself instead of waiting for the host")
	}
	// The host is the only owner of the selection; it clears the count now.
	count.Set(0)
	h.Frame()
	h.Advance(200 * time.Millisecond)
	if h.HasText("Archive") {
		t.Fatal("bar stayed after the host cleared its selection")
	}
}

func TestBarKeepsActionPositionsAcrossCountChanges(t *testing.T) {
	count := ui.NewSignal(1)
	calls := map[string]int{}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			selectionbar.Bar(count, barActions(calls, true), selectionbar.Options{
				Total:      constInt(12),
				Noun:       prop.Str("project"),
				NounPlural: prop.Str("projects"),
				OnClear:    func() {},
			})
		})
	}, testkit.WithSize(700, 400))
	h.SetLocale("en")
	h.Advance(time.Second)
	before := h.MustFind("Archive")
	for _, n := range []int{2, 9, 10, 12} {
		count.Set(n)
		h.Frame()
		after := h.MustFind("Archive")
		if before != after {
			t.Fatalf("count %d moved the action: %+v -> %+v", n, before, after)
		}
	}
	if !h.HasText("12") || !h.HasText("projects") {
		t.Fatal("bar did not show the current host count and noun")
	}
}

func TestBarMotionPaintsWithoutRebuildingAndExitCleansUp(t *testing.T) {
	count := ui.NewSignal(3)
	calls := map[string]int{}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			selectionbar.Bar(count, barActions(calls, true), selectionbar.Options{
				Total:      constInt(12),
				Noun:       prop.Str("project"),
				NounPlural: prop.Str("projects"),
				OnClear:    func() {},
			})
		})
	}, testkit.WithSize(700, 400))
	h.SetLocale("en")
	h.Frame()

	h.AssertBudget("entrance-paint", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(700 * time.Millisecond)
	})
	if h.FrameRequested() || h.Animating() {
		t.Fatal("entrance never settled")
	}

	count.Set(5)
	h.Frame()
	h.AssertBudget("count-transition-paint", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.SettleMotion(2 * time.Second)
	})
	if h.FrameRequested() || h.Animating() {
		t.Fatal("count transition never settled")
	}
	action := h.MustFind("Archive")

	count.Set(0)
	h.Frame()
	h.AssertBudget("exit-fade-paint", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(80 * time.Millisecond)
	})
	h.Advance(140 * time.Millisecond)
	if h.HasText("Archive") || h.FrameRequested() || h.Animating() || h.Timers() != 0 {
		t.Fatalf("exit left a surface, pending frame, or timer: hasText=%v pending=%v animating=%v timers=%d",
			h.HasText("Archive"), h.FrameRequested(), h.Animating(), h.Timers())
	}
	before := calls["archive"]
	h.ClickAt(ui.Point{X: action.X + action.W/2, Y: action.Y + action.H/2})
	if calls["archive"] != before {
		t.Fatal("an invisible action area stayed clickable after exit")
	}
}

func TestBarFocusStaysInCollectionAndReturnsAfterClear(t *testing.T) {
	count := ui.NewSignal(2)
	var collection ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(8)).Children(func() {
			ui.Button("Collection").Ref(&collection).AutoFocus()
			selectionbar.Bar(count, barActions(map[string]int{}, false), selectionbar.Options{
				Total:       constInt(12),
				Noun:        prop.Str("project"),
				NounPlural:  prop.Str("projects"),
				OnClear:     func() { count.Set(0) },
				ReturnFocus: &collection,
			})
		})
	}, testkit.WithSize(700, 300))
	h.SetLocale("en")
	h.Frame()
	if !h.Focused("Collection") {
		t.Fatal("appearing bar took focus from the collection")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Archive") {
		t.Fatal("Tab did not reach the first action")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Mark reviewed") {
		t.Fatal("Tab did not reach the second action")
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Clear selection") {
		t.Fatal("Tab did not reach the clear control")
	}
	h.Key(0, ui.KeyEnter)
	h.Advance(200 * time.Millisecond)
	if !h.Focused("Collection") {
		t.Fatal("focus did not return to the host's collection after the bar left")
	}
}

func TestBarDoesNotStealFocusWhenSelectionClearsElsewhere(t *testing.T) {
	count := ui.NewSignal(2)
	var editor ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(8)).Children(func() {
			ui.Button("Editor").Ref(&editor).AutoFocus()
			selectionbar.Bar(count, barActions(map[string]int{}, false), selectionbar.Options{
				Total:       constInt(12),
				Noun:        prop.Str("project"),
				NounPlural:  prop.Str("projects"),
				OnClear:     func() { count.Set(0) },
				ReturnFocus: &editor,
			})
		})
	}, testkit.WithSize(700, 300))
	h.SetLocale("en")
	h.Frame()
	if !h.Focused("Editor") {
		t.Fatal("appearing bar took focus from the editor")
	}
	count.Set(0)
	h.Frame()
	h.Advance(200 * time.Millisecond)
	if !h.Focused("Editor") {
		t.Fatal("external selection change moved focus")
	}
}

func TestBarKeyboardSkipsDisabledAndBusyActions(t *testing.T) {
	calls := map[string]int{}
	count := ui.NewSignal(2)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			selectionbar.Bar(count, []selectionbar.Action{
				{ID: "archive", Label: "Archive", OnClick: func() { calls["archive"]++ }},
				{ID: "merge", Label: "Merge", Disabled: true, OnClick: func() { calls["merge"]++ }},
				{ID: "export", Label: "Export", Busy: true, OnClick: func() { calls["export"]++ }},
			}, selectionbar.Options{
				Total:      constInt(12),
				Noun:       prop.Str("project"),
				NounPlural: prop.Str("projects"),
				OnClear:    func() {},
			})
		})
	}, testkit.WithSize(700, 300))
	h.SetLocale("en")
	h.Frame()
	h.Key(0, ui.KeyTab)
	if !h.Focused("Archive") {
		t.Fatal("Tab did not reach the enabled action")
	}
	h.Key(0, ui.KeyEnter)
	if calls["archive"] != 1 {
		t.Fatal("Enter did not run the enabled action")
	}
	h.Key(0, ui.KeyTab)
	if h.Focused("Merge") || h.Focused("Export") {
		t.Fatal("disabled or busy action took keyboard focus")
	}
	if !h.Focused("Clear selection") {
		t.Fatal("Tab did not skip unavailable actions")
	}
	h.Key(0, ui.KeySpace)
	if calls["merge"] != 0 || calls["export"] != 0 {
		t.Fatal("unavailable action fired")
	}
	h.Key(0, ui.KeyEscape)
	if calls["archive"] != 1 || calls["merge"] != 0 || calls["export"] != 0 {
		t.Fatal("Escape ran an action")
	}
	if !h.HasText("Archive") {
		t.Fatal("Escape dismissed the bar without a host selection change")
	}
}

func TestBarNarrowWidthWrapsEveryActionIntoView(t *testing.T) {
	calls := map[string]int{}
	count := ui.NewSignal(3)
	actions := []selectionbar.Action{
		{ID: "archive", Label: "Archive selected projects and notify owners", Icon: icons.Archive(), OnClick: func() { calls["archive"]++ }},
		{ID: "review", Label: "Mark every selected project reviewed", Icon: icons.CheckCheck(), OnClick: func() { calls["review"]++ }},
		{ID: "delete", Label: "Delete selected projects permanently", Icon: icons.Trash2(), Destructive: true, OnClick: func() { calls["delete"]++ }},
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(10)).Children(func() {
			selectionbar.Bar(count, actions, selectionbar.Options{
				Total:      constInt(12),
				Noun:       prop.Str("project"),
				NounPlural: prop.Str("projects"),
				OnClear:    func() { calls["clear"]++ },
			})
		})
	}, testkit.WithSize(240, 400))
	h.SetLocale("en")
	h.Advance(time.Second)
	rows := map[float32]bool{}
	for _, label := range []string{"3", "projects", "Archive selected projects and notify owners", "Mark every selected project reviewed", "Delete selected projects permanently", "Clear selection"} {
		r := h.MustFind(label)
		if r.X < 10 || r.X+r.W > 230 {
			t.Fatalf("%q escaped the 240 DIP host: %+v", label, r)
		}
		rows[r.Y] = true
	}
	if len(rows) < 3 {
		t.Fatalf("narrow bar did not wrap actions: %v", rows)
	}
	for label, name := range map[string]string{
		"Archive selected projects and notify owners": "archive",
		"Mark every selected project reviewed":        "review",
		"Delete selected projects permanently":        "delete",
		"Clear selection":                             "clear",
	} {
		h.MustClick(label)
		if calls[name] != 1 {
			t.Fatalf("%q did not run once: %v", label, calls)
		}
	}
}

func TestBarActionIdentitySurvivesLabelSwapAndDuplicateIDsStayIsolated(t *testing.T) {
	a, b := 0, 0
	first := ui.NewSignal(true)
	count := ui.NewSignal(2)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			selectionbar.Bar(count, func() []selectionbar.Action {
				firstLabel, secondLabel := "Archive first", "Archive second"
				if !first.Get() {
					firstLabel, secondLabel = "Archive second", "Archive first"
				}
				return []selectionbar.Action{
					{Label: firstLabel, OnClick: func() { a++ }},
					{ID: "position-0", Label: secondLabel, OnClick: func() { b++ }},
				}
			}, selectionbar.Options{
				Total:      constInt(12),
				Noun:       prop.Str("project"),
				NounPlural: prop.Str("projects"),
			})
		})
	}, testkit.WithSize(700, 300))
	h.SetLocale("en")
	h.Advance(time.Second)
	h.MustClick("Archive first")
	first.Set(false)
	h.Frame()
	h.MustClick("Archive second")
	h.MustClick("Archive first")
	if a != 2 || b != 1 {
		t.Fatalf("labels steered callbacks: a=%d b=%d", a, b)
	}

	// Duplicate IDs are disallowed by contract, yet must never overwrite
	// earlier entries or misdispatch callbacks if a caller passes them.
	dupFirst, dupSecond := 0, 0
	dupCount := ui.NewSignal(2)
	h2 := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			selectionbar.Bar(dupCount, []selectionbar.Action{
				{ID: "same", Label: "First action", OnClick: func() { dupFirst++ }},
				{ID: "same", Label: "Second action", OnClick: func() { dupSecond++ }},
			}, selectionbar.Options{})
		})
	}, testkit.WithSize(500, 180))
	h2.SetLocale("en")
	h2.Advance(time.Second)
	h2.MustClick("First action")
	h2.MustClick("Second action")
	if dupFirst != 1 || dupSecond != 1 {
		t.Fatalf("duplicate IDs misdispatched callbacks: first=%d second=%d", dupFirst, dupSecond)
	}
}

func TestBarMultipleInstancesStayIndependent(t *testing.T) {
	one := ui.NewSignal(1)
	two := ui.NewSignal(2)
	calls := map[string]int{}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20), s.Gap(8)).Children(func() {
			selectionbar.Bar(one, []selectionbar.Action{{ID: "archive", Label: "Archive one", OnClick: func() { calls["one"]++ }}}, selectionbar.Options{
				Total: constInt(12), Noun: prop.Str("report"), NounPlural: prop.Str("reports"),
			})
			selectionbar.Bar(two, []selectionbar.Action{{ID: "archive", Label: "Archive two", OnClick: func() { calls["two"]++ }}}, selectionbar.Options{
				Total: constInt(12), Noun: prop.Str("report"), NounPlural: prop.Str("reports"),
			})
		})
	}, testkit.WithSize(700, 300))
	h.SetLocale("en")
	h.Advance(time.Second)
	if !h.HasText("1") || !h.HasText("2") {
		t.Fatal("instances did not start from their own counts")
	}
	one.Set(4)
	h.Frame()
	if !h.HasText("4") || !h.HasText("2") {
		t.Fatal("one instance changed the other's count")
	}
	h.MustClick("Archive two")
	if calls["two"] != 1 || calls["one"] != 0 {
		t.Fatalf("action crossed instances: %v", calls)
	}
}

func TestBarReducedMotionSettlesAndEmptyStateDoesNotMount(t *testing.T) {
	count := ui.NewSignal(2)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				selectionbar.Bar(count, barActions(map[string]int{}, false), selectionbar.Options{
					Total:      constInt(12),
					Noun:       prop.Str("project"),
					NounPlural: prop.Str("projects"),
				})
			})
		})
	}, testkit.WithSize(700, 300), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	h.AssertBudget("reduced-entrance", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(700 * time.Millisecond)
	})
	if h.FrameRequested() || h.Animating() {
		t.Fatal("reduced-motion bar kept frames")
	}
	count.Set(0)
	h.Frame()
	h.Advance(200 * time.Millisecond)
	if h.HasText("Archive") || h.FrameRequested() || h.Animating() || h.Timers() != 0 {
		t.Fatal("reduced-motion exit left a surface, frames, or timers")
	}
}

func TestBarZeroAndNilHostInputsStayInert(t *testing.T) {
	neg := ui.NewSignal(-3)
	pos := ui.NewSignal(2)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			selectionbar.Bar(nil, []selectionbar.Action{{ID: "nil", Label: "Never"}}, selectionbar.Options{})
			selectionbar.Bar(neg, []selectionbar.Action(nil), selectionbar.Options{})
			selectionbar.Bar(pos, []selectionbar.Action{{ID: "noop", Label: "Unavailable"}}, selectionbar.Options{
				Total: constInt(4),
			})
		})
	}, testkit.WithSize(500, 300))
	h.SetLocale("en")
	h.Advance(time.Second)
	if h.HasText("Never") {
		t.Fatal("nil count signal rendered actions")
	}
	if !h.HasText("Unavailable") {
		t.Fatal("nil-callback action disappeared instead of staying readable")
	}
	clearBtn := h.MustAccessByRole(ui.RoleButton, "Clear selection")
	if !clearBtn.Disabled {
		t.Fatal("a bar without OnClear should keep its clear control readable but disabled")
	}
	unavailable := h.MustAccessByRole(ui.RoleButton, "Unavailable")
	if !unavailable.Disabled {
		t.Fatal("an action without a callback should stay readable but disabled")
	}
}

func TestBarDefaultNounsFollowWindowLanguage(t *testing.T) {
	for _, language := range []string{"en", "zh-Hans"} {
		t.Run(language, func(t *testing.T) {
			count := ui.NewSignal(1)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
					selectionbar.Bar(count, []selectionbar.Action(nil), selectionbar.Options{Total: constInt(3)})
				})
			}, testkit.WithSize(500, 200))
			h.SetLocale(language)
			h.Frame()
			want := "item"
			if language == "zh-Hans" {
				want = "项"
			}
			if !h.HasText(want) {
				t.Fatalf("%s singular default missing: %v", language, h.Texts())
			}
			count.Set(2)
			h.Frame()
			want = "items"
			if language == "zh-Hans" {
				want = "项"
			}
			if !h.HasText(want) {
				t.Fatalf("%s plural default missing: %v", language, h.Texts())
			}
		})
	}
}

func TestBarFloatingWithinBoundedHost(t *testing.T) {
	calls := map[string]int{}
	count := ui.NewSignal(2)
	var container ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			ui.Box().Ref(&container).Style(
				s.Width(s.Fill),
				s.Height(220),
				s.Overflow(s.Clip),
				s.Background(s.Palette.Surface),
			).Children(func() {
				ui.Column().Style(
					s.Position(s.Absolute),
					s.Left(10),
					s.Right(10),
					s.Bottom(10),
					s.Align(s.Center),
				).Children(func() {
					selectionbar.Bar(count, barActions(calls, false), selectionbar.Options{
						Total:      constInt(12),
						Noun:       prop.Str("project"),
						NounPlural: prop.Str("projects"),
						OnClear:    func() {},
						Floating:   true,
					})
				})
			})
		})
	}, testkit.WithSize(600, 400))
	h.SetLocale("en")
	h.Advance(time.Second)
	panel := container.Bounds()
	action := h.MustFind("Archive")
	if panel.W <= 0 || panel.H <= 0 || action.X < panel.X || action.X+action.W > panel.X+panel.W ||
		action.Y < panel.Y || action.Y+action.H > panel.Y+panel.H {
		t.Fatalf("floating bar escaped its bounded host: panel=%+v action=%+v", panel, action)
	}
	toolbar := h.MustAccessByRole(ui.RoleToolbar, "Selection actions")
	offset := toolbar.Bounds.X + toolbar.Bounds.W/2 - (panel.X + panel.W/2)
	if offset > 1 || offset < -1 {
		t.Fatalf("floating bar is not centered inside its host: toolbar=%+v panel=%+v", toolbar.Bounds, panel)
	}
	h.MustClick("Archive")
	if calls["archive"] != 1 {
		t.Fatal("floating bar action did not run")
	}
}

func TestBarLongActionLabelsClipWithFullAccessibleName(t *testing.T) {
	label := strings.Repeat("archive every selected project and notify its owners ", 3)
	count := ui.NewSignal(3)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(10)).Children(func() {
			selectionbar.Bar(count, []selectionbar.Action{{ID: "archive", Label: label, OnClick: func() {}}}, selectionbar.Options{
				Total:      constInt(12),
				Noun:       prop.Str("project"),
				NounPlural: prop.Str("projects"),
			})
		})
	}, testkit.WithSize(240, 300))
	h.SetLocale("en")
	h.Advance(time.Second)
	r := h.MustFind(label)
	if r.X+r.W > 230 {
		t.Fatalf("long action label escaped its slot: %+v", r)
	}
	btn := h.MustAccessByRole(ui.RoleButton, label)
	if btn.Bounds.W > 216 {
		t.Fatalf("long action button was not constrained: %+v", btn)
	}
}

func TestBarReversesDuringExitWithoutLosingSelection(t *testing.T) {
	count := ui.NewSignal(2)
	calls := map[string]int{}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			selectionbar.Bar(count, []selectionbar.Action{{ID: "archive", Label: "Archive", OnClick: func() { calls["archive"]++ }}}, selectionbar.Options{
				Total:      constInt(12),
				Noun:       prop.Str("project"),
				NounPlural: prop.Str("projects"),
				OnClear:    func() { count.Set(0) },
			})
		})
	}, testkit.WithSize(700, 300))
	h.SetLocale("en")
	h.Advance(time.Second)
	count.Set(0)
	h.Frame()
	// Return a selection while the old bar is still fading.
	count.Set(1)
	h.Frame()
	h.Advance(400 * time.Millisecond)
	if !h.HasText("1") || !h.HasText("project") || !h.HasText("Archive") {
		t.Fatalf("re-selection did not keep the bar: %v", h.Texts())
	}
	h.MustClick("Archive")
	if calls["archive"] != 1 {
		t.Fatal("reversed bar was not interactive")
	}
}

func TestBarDecrementKeepsDirectionAcrossFrame(t *testing.T) {
	count := ui.NewSignal(3)
	h := testkit.New(t, func() {
		selectionbar.Bar(count, []selectionbar.Action(nil), selectionbar.Options{Total: constInt(12)})
	}, testkit.WithSize(400, 160))
	h.Advance(time.Second)
	count.Set(2)
	h.Frame()
	h.Advance(30 * time.Millisecond)
	// Confirm pure paint work during decrement without layout churn.
	h.AssertBudget("decrement-step", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(40 * time.Millisecond)
	})
	h.Advance(time.Second)
	if h.FrameRequested() || h.Animating() {
		t.Fatal("decrement did not settle")
	}
}

func TestBarScopedReducedMotionMatchesSystemPreference(t *testing.T) {
	render := func(system bool) []byte {
		count := ui.NewSignal(1)
		h := testkit.New(t, func() {
			if !system {
				theme.WithReducedMotion(ui.NewSignal(true), func() {
					selectionbar.Bar(count, []selectionbar.Action(nil), selectionbar.Options{Total: constInt(12)})
				})
				return
			}
			selectionbar.Bar(count, []selectionbar.Action(nil), selectionbar.Options{Total: constInt(12)})
		}, testkit.WithSize(400, 160), testkit.WithReduceMotion(system))
		h.Advance(time.Second)
		count.Set(2)
		h.Frame()
		h.Advance(50 * time.Millisecond)
		return slices.Clone(h.Image().Pix)
	}
	if !bytes.Equal(render(false), render(true)) {
		t.Fatal("scoped reduced motion still moves count content unlike the system preference")
	}
}

func TestBarExternalAndDelayedClearRecoverOnlyFocusInsideBar(t *testing.T) {
	for _, delayed := range []bool{false, true} {
		t.Run(fmt.Sprint(delayed), func(t *testing.T) {
			count := ui.NewSignal(2)
			var collection ui.Element
			requested := false
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill)).Children(func() {
					ui.Button("Unrelated")
					ui.Button("Collection").Ref(&collection)
					selectionbar.Bar(count, []selectionbar.Action{{ID: "archive", Label: "Archive", OnClick: func() { requested = true }}}, selectionbar.Options{
						ReturnFocus: &collection,
					})
				})
			}, testkit.WithSize(500, 200))
			h.Advance(time.Second)
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyTab)
			if !h.Focused("Archive") {
				t.Fatal("action did not receive focus")
			}
			if delayed {
				h.Key(0, ui.KeyEnter)
				if !requested {
					t.Fatal("host action was not requested")
				}
				h.Frame()
			}
			count.Set(0)
			h.Frame()
			h.Advance(200 * time.Millisecond)
			if !h.Focused("Collection") {
				t.Fatal("disappearing bar lost focus instead of returning to the collection")
			}
		})
	}
}

func TestBarCompactHostContainsLongNounAndActions(t *testing.T) {
	for _, width := range []float32{180, 240} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			noun := strings.Repeat("selected document ", 8)
			action := "Archive selected documents and notify owners"
			count := ui.NewSignal(123456789)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(10)).Children(func() {
					selectionbar.Bar(count, []selectionbar.Action{{ID: "archive", Label: action, OnClick: func() {}}}, selectionbar.Options{
						Total: constInt(123456789),
						Noun:  prop.Str(noun),
					})
				})
			}, testkit.WithSize(width, 300))
			h.SetLocale("en")
			h.Advance(time.Second)
			for _, label := range []string{"123456789", noun, action, "Clear selection"} {
				r := h.MustFind(label)
				if r.X < 10 || r.X+r.W > width-10 {
					t.Fatalf("%q escapes compact host: %+v", label, r)
				}
			}
		})
	}
}

func TestBarLiveReductionSettlesSpatialEntranceAndKeepsFocus(t *testing.T) {
	count := ui.NewSignal(0)
	reduce := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(20)).Children(func() {
			theme.WithReducedMotion(reduce, func() {
				selectionbar.Bar(count, []selectionbar.Action{{ID: "archive", Label: "Archive", OnClick: func() {}}}, selectionbar.Options{})
			})
		})
	}, testkit.WithSize(400, 160))
	h.SetLocale("en")
	count.Set(2)
	h.Frame()
	h.Advance(40 * time.Millisecond)
	h.Key(0, ui.KeyTab)
	toolbar := func() ui.Rect {
		t.Helper()
		return h.MustAccessByRole(ui.RoleToolbar, "Selection actions").Bounds
	}
	moving := toolbar()
	if moving.Y <= 20 || !h.Focused("Archive") {
		t.Fatalf("expected moving, focused entrance, bounds=%+v", moving)
	}
	reduce.Set(true)
	h.Frame()
	rest := toolbar()
	if rest.Y != 20 || !h.Focused("Archive") {
		t.Fatalf("reduction did not settle travel or preserve focus, bounds=%+v", rest)
	}
	reduce.Set(false)
	h.Frame()
	if got := toolbar(); got != rest {
		t.Fatalf("disabling reduction restarted travel: %+v, want %+v", got, rest)
	}
	h.Advance(time.Second)
	if h.FrameRequested() || h.Animating() || !h.Focused("Archive") {
		t.Fatal("bar kept animating or lost focus after settling")
	}
}

func TestBarExitSnapshotIsolatedFromInPlaceHostMutationAndShrink(t *testing.T) {
	count := ui.NewSignal(3)
	actions := []selectionbar.Action{
		{ID: "a1", Label: "Archive", OnClick: func() {}},
		{ID: "a2", Label: "Move", OnClick: func() {}},
		{ID: "a3", Label: "Delete", Destructive: true, OnClick: func() {}},
	}
	actionsSig := ui.NewSignalFunc(actions, nil)
	h := testkit.New(t, func() {
		selectionbar.Bar(count, actionsSig, selectionbar.Options{
			Total: constInt(10),
		})
	}, testkit.WithSize(640, 160))
	h.SetLocale("en")
	h.Advance(time.Second)

	// 1. Mutate the host's actions slice in place while exiting; the frozen exit snapshot must not change.
	count.Set(0)
	actions[0].Label = "MutatedInPlace"
	h.Frame()
	if !h.HasText("Archive") || h.HasText("MutatedInPlace") {
		t.Fatalf("exit snapshot aliased host actions slice: texts=%v", h.Texts())
	}
	h.Advance(time.Second)

	// 2. Re-open with 3 actions, then shrink to 1 action, then clear and exit.
	actions = []selectionbar.Action{
		{ID: "a1", Label: "Archive", OnClick: func() {}},
		{ID: "a2", Label: "Move", OnClick: func() {}},
		{ID: "a3", Label: "Delete", Destructive: true, OnClick: func() {}},
	}
	actionsSig.Set(actions)
	count.Set(3)
	h.Advance(time.Second)
	actions = actions[:1]
	actionsSig.Set(actions)
	count.Set(1)
	h.Frame()
	if !h.HasText("Archive") || h.HasText("Move") || h.HasText("Delete") {
		t.Fatalf("shrunk actions leaked removed items: texts=%v", h.Texts())
	}
	count.Set(0)
	actions[0].Label = "MutatedAfterShrink"
	h.Frame()
	if !h.HasText("Archive") || h.HasText("Move") || h.HasText("Delete") || h.HasText("MutatedAfterShrink") {
		t.Fatalf("exit after shrink leaked stale or mutated actions: texts=%v", h.Texts())
	}
	h.Advance(time.Second)
	if h.HasText("Archive") {
		t.Fatalf("exited bar did not unmount cleanly: texts=%v", h.Texts())
	}
}

func TestBarThemesRTLAndUnmountCancelsExitTimer(t *testing.T) {
	for _, tc := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		t.Run(fmt.Sprintf("%s-hc=%t", tc.Mode, tc.HighContrast), func(t *testing.T) {
			mounted := ui.NewSignal(true)
			count := ui.NewSignal(2)
			rootDrawn := false
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16)).Children(func() {
					ui.Show(mounted, func() {
						selectionbar.Bar(count, []selectionbar.Action{{ID: "a", Label: "Apply", OnClick: func() {}}}, selectionbar.Options{
							Total:    constInt(8),
							Floating: true,
							OnClear:  func() { count.Set(0) },
						}).Draw(func(*ui.Painter, ui.Rect) {
							rootDrawn = true
						})
					})
				})
			}, testkit.WithSize(500, 200), testkit.WithAppearanceOptions(tc))
			h.SetLocale("en")
			h.Advance(time.Second)
			if !rootDrawn {
				t.Fatal("caller Draw hook on root was clobbered")
			}
			h.SetDirection(ui.RightToLeft)
			h.Frame()
			if !h.HasText("Apply") {
				t.Fatal("RTL lost bar action")
			}
			// Trigger exit then unmount immediately: exit timer must cancel cleanly.
			count.Set(0)
			h.Frame()
			mounted.Set(false)
			h.Frame()
			if h.Timers() != 0 {
				t.Fatalf("unmounting during exit left %d dangling timer(s)", h.Timers())
			}
		})
	}
}

func TestBarOffscreenAndConstantClosuresStayIdleAndClean(t *testing.T) {
	count := ui.NewSignal(0)
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(400), s.Height(100)).Children(func() {
			ui.Box().Style(s.Height(600), s.NoShrink(true))
			selectionbar.Bar(count, func() []selectionbar.Action {
				return []selectionbar.Action{{ID: "a", Label: "Apply", OnClick: func() {}}}
			}, selectionbar.Options{
				Total:      constInt(10),
				Noun:       prop.Str("item"),
				NounPlural: prop.Str("items"),
			})
		})
	}, testkit.WithSize(420, 120))
	h.Frame()

	count.Set(3)
	h.Frame()
	if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
		t.Fatalf("offscreen entrance kept frames or timers: req=%v anim=%v timers=%d", h.FrameRequested(), h.Animating(), h.Timers())
	}
	count.Set(0)
	h.Frame()
	if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
		t.Fatalf("offscreen exit kept frames or timers: req=%v anim=%v timers=%d", h.FrameRequested(), h.Animating(), h.Timers())
	}
}

func TestBarDisabledContract(t *testing.T) {
	count := ui.NewSignal(2)
	total := ui.NewSignal(8)
	fires := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return selectionbar.Bar(count, []selectionbar.Action{
				{ID: "archive", Label: "Archive", OnClick: func() { fires++ }},
			}, selectionbar.Options{
				Total:   total.Get,
				Noun:    prop.Str("item"),
				OnClear: func() {},
			})
		},
		ChurnInternal: func(h *testkit.Harness) {
			total.Set(12)
			h.Frame()
		},
		Trigger: func(h *testkit.Harness) {
			h.ClickAt(h.MustFind("Archive").Center())
		},
		Fires: func() int { return fires },
	})
}
