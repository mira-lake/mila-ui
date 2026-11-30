package selectionbar_test

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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

func hostOptions(count int, calls map[string]int, clear func()) selectionbar.Options {
	return selectionbar.Options{
		Count: count, Total: 12,
		Noun: "project", NounPlural: "projects",
		Actions: barActions(calls, true),
		OnClear: clear,
	}
}

func TestBarAppearsForHostCountAndReportsActionsOnly(t *testing.T) {
	count := 0
	calls := map[string]int{}
	clears := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			selectionbar.Bar(c, hostOptions(count, calls, func() { clears++ }))
		})
	}, 700, 400)
	tt.SetLocale("en")
	tt.Frame()
	if tt.HasText("Archive") || tt.HasText("3") {
		t.Fatal("bar rendered without a host selection")
	}
	count = 3
	tt.Frame()
	for _, label := range []string{"3", "projects", "Archive", "Mark reviewed", "Delete", "Clear selection"} {
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("missing %q with three selected", label)
		}
	}
	if !slices.Contains(tt.Announcements(), "3 projects selected") {
		t.Fatalf("count was not announced once: %v", tt.Announcements())
	}
	if err := tt.Click("Archive"); err != nil {
		t.Fatal(err)
	}
	if calls["archive"] != 1 || calls["review"] != 0 || clears != 0 {
		t.Fatalf("one activation ran the wrong callbacks: %v clear=%d", calls, clears)
	}
	if count != 3 || !tt.HasText("Archive") {
		t.Fatal("the bar changed the host selection after an action")
	}
	if err := tt.Click("Clear selection"); err != nil {
		t.Fatal(err)
	}
	if clears != 1 {
		t.Fatalf("clear callback ran %d times, want 1", clears)
	}
	if !tt.HasText("Archive") {
		t.Fatal("the bar cleared itself instead of waiting for the host")
	}
	// The host is the only owner of the selection; it clears the count now.
	count = 0
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("Archive") {
		t.Fatal("bar stayed after the host cleared its selection")
	}
}

func TestBarKeepsActionPositionsAcrossCountChanges(t *testing.T) {
	count := 1
	calls := map[string]int{}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			selectionbar.Bar(c, hostOptions(count, calls, func() {}))
		})
	}, 700, 400)
	tt.SetLocale("en")
	tt.Frame()
	before, ok := tt.Find("Archive")
	if !ok {
		t.Fatal("missing action")
	}
	for _, n := range []int{2, 9, 10, 12} {
		count = n
		tt.Frame()
		after, ok := tt.Find("Archive")
		if !ok {
			t.Fatalf("action disappeared at count %d", n)
		}
		if before != after {
			t.Fatalf("count %d moved the action: %+v -> %+v", n, before, after)
		}
	}
	if !tt.HasText("12") || !tt.HasText("projects") {
		t.Fatal("bar did not show the current host count and noun")
	}
}

func TestBarMotionPaintsWithoutRebuildingAndExitCleansUp(t *testing.T) {
	count := 3
	builds := 0
	calls := map[string]int{}
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			selectionbar.Bar(c, hostOptions(count, calls, func() {}))
		})
	}, 700, 400)
	tt.SetLocale("en")
	tt.Frame()
	builds = 0
	tt.Advance(700 * time.Millisecond)
	if builds != 0 {
		t.Fatalf("entrance rebuilt the view %d times; AnimatePose should only paint", builds)
	}
	if tt.FramePending() {
		t.Fatal("entrance never settled")
	}

	count = 5
	tt.Frame()
	builds = 0
	tt.Advance(600 * time.Millisecond)
	if builds != 0 {
		t.Fatalf("count transition rebuilt the view %d times; ContentTransition should only paint", builds)
	}
	if tt.FramePending() {
		t.Fatal("count transition never settled")
	}
	action, ok := tt.Find("Archive")
	if !ok {
		t.Fatal("missing action after count transition")
	}

	count = 0
	tt.Frame()
	builds = 0
	tt.Advance(100 * time.Millisecond)
	if builds != 0 {
		t.Fatalf("exit fade rebuilt the view %d times", builds)
	}
	tt.Advance(100 * time.Millisecond)
	if builds != 1 {
		t.Fatalf("exit removal used %d builds, want one native wake-up", builds)
	}
	if tt.HasText("Archive") || tt.FramePending() {
		t.Fatal("exit left a surface or a pending frame")
	}
	before := calls["archive"]
	tt.ClickAt(action.X+action.W/2, action.Y+action.H/2)
	if calls["archive"] != before {
		t.Fatal("an invisible action area stayed clickable after exit")
	}
}

func TestBarFocusStaysInCollectionAndReturnsAfterClear(t *testing.T) {
	count := 2
	returnFocus := true
	var collection ui.Handle
	requestCollection := true
	focusedCollection := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Gap(8).Children(func() {
			collectionButton := ui.Button(c, "Collection").Bind(&collection)
			if requestCollection {
				collection.Focus(c)
				requestCollection = false
			}
			focusedCollection = collection.Focused(c)
			_ = collectionButton
			selectionbar.Bar(c, selectionbar.Options{
				Count: count, Total: 12, Noun: "project", NounPlural: "projects",
				Actions: barActions(map[string]int{}, false),
				OnClear: func() { count = 0 },
				ReturnFocus: func() *ui.Handle {
					if returnFocus {
						return &collection
					}
					return nil
				}(),
			})
		})
	}, 700, 300)
	tt.SetLocale("en")
	tt.Frame()
	if !focusedCollection {
		t.Fatal("appearing bar took focus from the collection")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Archive") {
		t.Fatal("Tab did not reach the first action")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Mark reviewed") {
		t.Fatal("Tab did not reach the second action")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Clear selection") {
		t.Fatal("Tab did not reach the clear control")
	}
	// The clear callback is the host's; the bar must then return focus to the
	// host's chosen collection.
	tt.Key(0, ui.KeyEnter)
	tt.Advance(200 * time.Millisecond)
	if !tt.Focused("Collection") {
		t.Fatal("focus did not return to the host's collection after the bar left")
	}
}

func TestBarDoesNotStealFocusWhenSelectionClearsElsewhere(t *testing.T) {
	count := 2
	var editor ui.Handle
	requestEditor := true
	focusedEditor := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Gap(8).Children(func() {
			ui.Button(c, "Editor").Bind(&editor)
			if requestEditor {
				editor.Focus(c)
				requestEditor = false
			}
			focusedEditor = editor.Focused(c)
			selectionbar.Bar(c, selectionbar.Options{
				Count: count, Total: 12, Noun: "project", NounPlural: "projects",
				Actions:     barActions(map[string]int{}, false),
				OnClear:     func() { count = 0 },
				ReturnFocus: &editor,
			})
		})
	}, 700, 300)
	tt.SetLocale("en")
	tt.Frame()
	if !focusedEditor {
		t.Fatal("appearing bar took focus from the editor")
	}
	// The host's selection is cleared elsewhere, not through the bar. The bar
	// must leave without pulling focus to ReturnFocus.
	count = 0
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if !tt.Focused("Editor") {
		t.Fatal("external selection change moved focus")
	}
}

func TestBarKeyboardSkipsDisabledAndBusyActions(t *testing.T) {
	count := 2
	calls := map[string]int{}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			selectionbar.Bar(c, selectionbar.Options{
				Count: count, Total: 12, Noun: "project", NounPlural: "projects",
				Actions: []selectionbar.Action{
					{ID: "archive", Label: "Archive", OnClick: func() { calls["archive"]++ }},
					{ID: "merge", Label: "Merge", Disabled: true, OnClick: func() { calls["merge"]++ }},
					{ID: "export", Label: "Export", Busy: true, OnClick: func() { calls["export"]++ }},
				},
				OnClear: func() {},
			})
		})
	}, 700, 300)
	tt.SetLocale("en")
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Archive") {
		t.Fatal("Tab did not reach the enabled action")
	}
	tt.Key(0, ui.KeyEnter)
	if calls["archive"] != 1 {
		t.Fatal("Enter did not run the enabled action")
	}
	tt.Key(0, ui.KeyTab)
	if tt.Focused("Merge") || tt.Focused("Export") {
		t.Fatal("disabled or busy action took keyboard focus")
	}
	if !tt.Focused("Clear selection") {
		t.Fatal("Tab did not skip unavailable actions")
	}
	tt.Key(0, ui.KeySpace)
	if calls["merge"] != 0 || calls["export"] != 0 {
		t.Fatal("unavailable action fired")
	}
	tt.Key(0, ui.KeyEscape)
	if calls["archive"] != 1 || calls["merge"] != 0 || calls["export"] != 0 {
		t.Fatal("Escape ran an action")
	}
	if !tt.HasText("Archive") {
		t.Fatal("Escape dismissed the bar without a host selection change")
	}
}

func TestBarNarrowWidthWrapsEveryActionIntoView(t *testing.T) {
	calls := map[string]int{}
	actions := []selectionbar.Action{
		{ID: "archive", Label: "Archive selected projects and notify owners", Icon: icons.Archive(), OnClick: func() { calls["archive"]++ }},
		{ID: "review", Label: "Mark every selected project reviewed", Icon: icons.CheckCheck(), OnClick: func() { calls["review"]++ }},
		{ID: "delete", Label: "Delete selected projects permanently", Icon: icons.Trash2(), Destructive: true, OnClick: func() { calls["delete"]++ }},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(10).Children(func() {
			selectionbar.Bar(c, selectionbar.Options{
				Count: 3, Total: 12, Noun: "project", NounPlural: "projects",
				Actions: actions, OnClear: func() { calls["clear"]++ },
			})
		})
	}, 240, 400)
	tt.SetLocale("en")
	tt.Frame()
	rows := map[float32]bool{}
	for _, label := range []string{"3", "projects", "Archive selected projects and notify owners", "Mark every selected project reviewed", "Delete selected projects permanently", "Clear selection"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("narrow bar lost %q", label)
		}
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
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		if calls[name] != 1 {
			t.Fatalf("%q did not run once: %v", label, calls)
		}
	}
}

func TestBarActionIdentitySurvivesLabelSwap(t *testing.T) {
	count := 2
	a, b := 0, 0
	first := true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		firstLabel, secondLabel := "Archive first", "Archive second"
		if !first {
			firstLabel, secondLabel = "Archive second", "Archive first"
		}
		ui.Column(c).Fill().Padding(20).Children(func() {
			selectionbar.Bar(c, selectionbar.Options{
				Count: count, Total: 12, Noun: "project", NounPlural: "projects",
				Actions: []selectionbar.Action{
					{Label: firstLabel, OnClick: func() { a++ }},
					{ID: "position-0", Label: secondLabel, OnClick: func() { b++ }},
				},
			})
		})
	}, 700, 300)
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Archive first"); err != nil {
		t.Fatal(err)
	}
	first = false
	tt.Frame()
	if err := tt.Click("Archive second"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Archive first"); err != nil {
		t.Fatal(err)
	}
	if a != 2 || b != 1 {
		t.Fatalf("labels steered callbacks: a=%d b=%d", a, b)
	}
}

func TestBarMultipleInstancesStayIndependent(t *testing.T) {
	one, two := 1, 2
	calls := map[string]int{}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Gap(8).Children(func() {
			c.Key("one")
			selectionbar.Bar(c, selectionbar.Options{
				Count: one, Total: 12, Noun: "report", NounPlural: "reports",
				Actions: []selectionbar.Action{{ID: "archive", Label: "Archive one", OnClick: func() { calls["one"]++ }}},
			})
			c.Key("two")
			selectionbar.Bar(c, selectionbar.Options{
				Count: two, Total: 12, Noun: "report", NounPlural: "reports",
				Actions: []selectionbar.Action{{ID: "archive", Label: "Archive two", OnClick: func() { calls["two"]++ }}},
			})
		})
	}, 700, 300)
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("1") || !tt.HasText("2") {
		t.Fatal("instances did not start from their own counts")
	}
	one = 4
	tt.Frame()
	if !tt.HasText("4") || !tt.HasText("2") {
		t.Fatal("one instance changed the other's count")
	}
	if err := tt.Click("Archive two"); err != nil {
		t.Fatal(err)
	}
	if calls["two"] != 1 || calls["one"] != 0 {
		t.Fatalf("action crossed instances: %v", calls)
	}
}

func TestBarReducedMotionSettlesAndEmptyStateDoesNotMount(t *testing.T) {
	count := 2
	builds := 0
	tt := ui.NewTesterWith(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			selectionbar.Bar(c, selectionbar.Options{
				Count: count, Total: 12, Noun: "project", NounPlural: "projects",
				Actions:      barActions(map[string]int{}, false),
				ReduceMotion: true,
			})
		})
	}, 700, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	builds = 0
	tt.Advance(700 * time.Millisecond)
	if builds != 0 || tt.FramePending() {
		t.Fatalf("reduced-motion bar rebuilt or kept frames: builds=%d pending=%v", builds, tt.FramePending())
	}
	count = 0
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("Archive") || tt.FramePending() {
		t.Fatal("reduced-motion exit left a surface or frames")
	}
}

func TestBarZeroAndNilHostInputsStayInert(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			selectionbar.Bar(c, selectionbar.Options{Count: -3})
			selectionbar.Bar(c, selectionbar.Options{
				Count: 2, Total: 4,
				Actions: []selectionbar.Action{{ID: "noop", Label: "Unavailable"}},
			})
		})
	}, 500, 300)
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("Unavailable") {
		t.Fatal("nil-callback action disappeared instead of staying readable")
	}
	clear, ok := tt.AccessByRole(ui.RoleButton, "Clear selection")
	if !ok || !clear.Disabled {
		t.Fatal("a bar without OnClear should keep its clear control readable but disabled")
	}
	if unavailable, ok := tt.AccessByRole(ui.RoleButton, "Unavailable"); !ok || !unavailable.Disabled {
		t.Fatal("an action without a callback should stay readable but disabled")
	}
}

func TestBarDefaultNounsFollowWindowLanguage(t *testing.T) {
	for _, language := range []string{"en", "zh-Hans"} {
		t.Run(language, func(t *testing.T) {
			count := 1
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Padding(20).Children(func() {
					selectionbar.Bar(c, selectionbar.Options{Count: count, Total: 3})
				})
			}, 500, 200)
			tt.SetLocale(language)
			tt.Frame()
			want := "item"
			if language == "zh-Hans" {
				want = "项"
			}
			if !tt.HasText(want) {
				t.Fatalf("%s singular default missing: %v", language, tt.Texts())
			}
			count = 2
			tt.Frame()
			want = "items"
			if language == "zh-Hans" {
				want = "项"
			}
			if !tt.HasText(want) {
				t.Fatalf("%s plural default missing: %v", language, tt.Texts())
			}
		})
	}
}

func TestBarFloatingWithinBoundedHost(t *testing.T) {
	count := 2
	calls := map[string]int{}
	var container ui.Handle
	var action, panel ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			ui.Box(c).FillWidth().Height(220).Clip().Bind(&container).Background(c.Theme().Surface).Children(func() {
				ui.Box(c).Absolute().Left(10).Right(10).Bottom(10).AlignItems(ui.Center).Children(func() {
					selectionbar.Bar(c, selectionbar.Options{
						Count: count, Total: 12, Noun: "project", NounPlural: "projects",
						Actions:  barActions(calls, false),
						OnClear:  func() {},
						Floating: true,
					})
				})
			})
			panel = container.Bounds(c)
		})
	}, 600, 400)
	tt.SetLocale("en")
	tt.Frame()
	var ok bool
	action, ok = tt.Find("Archive")
	if !ok {
		t.Fatal("floating bar action missing")
	}
	if panel.W <= 0 || panel.H <= 0 || action.X < panel.X || action.X+action.W > panel.X+panel.W ||
		action.Y < panel.Y || action.Y+action.H > panel.Y+panel.H {
		t.Fatalf("floating bar escaped its bounded host: panel=%+v action=%+v", panel, action)
	}
	toolbar, ok := tt.AccessByRole(ui.RoleToolbar, "Selection actions")
	offset := toolbar.Bounds.X + toolbar.Bounds.W/2 - (panel.X + panel.W/2)
	if !ok || offset > 1 || offset < -1 {
		t.Fatalf("floating bar is not centered inside its host: toolbar=%+v panel=%+v", toolbar.Bounds, panel)
	}
	if err := tt.Click("Archive"); err != nil {
		t.Fatal(err)
	}
	if calls["archive"] != 1 {
		t.Fatal("floating bar action did not run")
	}
}

func TestBarLongActionLabelsClipWithFullAccessibleName(t *testing.T) {
	label := strings.Repeat("archive every selected project and notify its owners ", 3)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(10).Children(func() {
			selectionbar.Bar(c, selectionbar.Options{
				Count: 3, Total: 12, Noun: "project", NounPlural: "projects",
				Actions: []selectionbar.Action{{ID: "archive", Label: label, OnClick: func() {}}},
			})
		})
	}, 240, 300)
	tt.SetLocale("en")
	tt.Frame()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatal("long action label lost its accessible name")
	}
	if r.X+r.W > 230 {
		t.Fatalf("long action label escaped its slot: %+v", r)
	}
	if button, ok := tt.AccessByRole(ui.RoleButton, label); !ok || button.Bounds.W > 216 {
		t.Fatalf("long action button was not constrained: %+v %v", button, ok)
	}
}

func TestBarReversesDuringExitWithoutLosingSelection(t *testing.T) {
	count := 2
	calls := map[string]int{}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			selectionbar.Bar(c, selectionbar.Options{
				Count: count, Total: 12, Noun: "project", NounPlural: "projects",
				Actions: []selectionbar.Action{{ID: "archive", Label: "Archive", OnClick: func() { calls["archive"]++ }}},
				OnClear: func() { count = 0 },
			})
		})
	}, 700, 300)
	tt.SetLocale("en")
	tt.Frame()
	count = 0
	tt.Frame()
	// Return a selection while the old bar is still fading.
	count = 1
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("1") || !tt.HasText("project") || !tt.HasText("Archive") {
		t.Fatalf("re-selection did not keep the bar: %v", tt.Texts())
	}
	if err := tt.Click("Archive"); err != nil {
		t.Fatal(err)
	}
	if calls["archive"] != 1 {
		t.Fatal("reversed bar was not interactive")
	}
}

// A decrement must keep its travel direction when unrelated host input rebuilds
// the view halfway through the paint-only transition.
func TestBarDecrementKeepsDirectionAcrossRebuild(t *testing.T) {
	count := 3
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		selectionbar.Bar(c, selectionbar.Options{Count: count, Total: 12})
	}, 400, 160)
	tt.Advance(time.Second)
	count = 2
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	before := slices.Clone(tt.Image().Pix)
	tt.Frame() // Same time and facts: no pixel should jump.
	if !bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("unchanged rebuild changed the in-flight decrement")
	}
}

func TestBarInstanceReducedMotionMatchesSystemPreference(t *testing.T) {
	render := func(system bool) []byte {
		count := 1
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			selectionbar.Bar(c, selectionbar.Options{Count: count, Total: 12, ReduceMotion: !system})
		}, 400, 160, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: system}})
		tt.Advance(time.Second)
		count = 2
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		return slices.Clone(tt.Image().Pix)
	}
	if !bytes.Equal(render(false), render(true)) {
		t.Fatal("instance reduced motion still moves count content unlike the system preference")
	}
}

func TestBarExternalAndDelayedClearRecoverOnlyFocusInsideBar(t *testing.T) {
	for _, delayed := range []bool{false, true} {
		t.Run(fmt.Sprint(delayed), func(t *testing.T) {
			count := 2
			var collection ui.Handle
			requested := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Children(func() {
					ui.Button(c, "Unrelated")
					ui.Button(c, "Collection").Bind(&collection)
					selectionbar.Bar(c, selectionbar.Options{
						Count: count, ReturnFocus: &collection,
						Actions: []selectionbar.Action{{ID: "archive", Label: "Archive", OnClick: func() { requested = true }}},
					})
				})
			}, 500, 200)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Archive") {
				t.Fatal("action did not receive focus")
			}
			if delayed {
				tt.Key(0, ui.KeyEnter)
				if !requested {
					t.Fatal("host action was not requested")
				}
				tt.Frame() // Host is still waiting for its result.
			}
			count = 0
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			if !tt.Focused("Collection") {
				t.Fatal("disappearing bar lost focus instead of returning to the collection")
			}
		})
	}
}

func TestBarCompactHostContainsLongNounAndActions(t *testing.T) {
	for _, width := range []int{180, 240} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			noun := strings.Repeat("selected document ", 8)
			action := "Archive selected documents and notify owners"
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(10).Children(func() {
					selectionbar.Bar(c, selectionbar.Options{
						Count: 123456789, Total: 123456789, Noun: noun,
						Actions: []selectionbar.Action{{ID: "archive", Label: action, OnClick: func() {}}},
					})
				})
			}, width, 300)
			tt.SetLocale("en")
			tt.Advance(time.Second)
			for _, label := range []string{"123456789", noun, action, "Clear selection"} {
				r, ok := tt.Find(label)
				if !ok || r.X < 10 || r.X+r.W > float32(width-10) {
					t.Fatalf("%q escapes compact host: %+v (found %v)", label, r, ok)
				}
			}
		})
	}
}

func TestBarLiveReductionSettlesSpatialEntranceAndKeepsFocus(t *testing.T) {
	visible, reduce := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		count := 0
		if visible {
			count = 2
		}
		ui.Column(c).Fill().Padding(20).Children(func() {
			selectionbar.Bar(c, selectionbar.Options{Count: count, ReduceMotion: reduce,
				Actions: []selectionbar.Action{{ID: "archive", Label: "Archive", OnClick: func() {}}},
			})
		})
	}, 400, 160)
	tt.SetLocale("en")
	visible = true
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	tt.Key(0, ui.KeyTab)
	toolbar := func() ui.Rect {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleToolbar, "Selection actions")
		if !ok {
			t.Fatal("selection bar missing")
		}
		return info.Bounds
	}
	moving := toolbar()
	if moving.Y <= 20 || !tt.Focused("Archive") {
		t.Fatalf("expected moving, focused entrance, bounds=%+v", moving)
	}
	reduce = true
	tt.Frame()
	rest := toolbar()
	if rest.Y != 20 || !tt.Focused("Archive") {
		t.Fatalf("reduction did not settle travel or preserve focus, bounds=%+v", rest)
	}
	reduce = false
	tt.Frame()
	if got := toolbar(); got != rest {
		t.Fatalf("disabling reduction restarted travel: %+v, want %+v", got, rest)
	}
	tt.Advance(time.Second)
	if tt.FramePending() || !tt.Focused("Archive") {
		t.Fatal("bar kept animating or lost focus after settling")
	}
}

func TestBarExitSnapshotIsolatedFromInPlaceHostMutationAndShrink(t *testing.T) {
	count := 3
	actions := []selectionbar.Action{
		{ID: "a1", Label: "Archive", OnClick: func() {}},
		{ID: "a2", Label: "Move", OnClick: func() {}},
		{ID: "a3", Label: "Delete", Destructive: true, OnClick: func() {}},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		selectionbar.Bar(c, selectionbar.Options{
			Count:   count,
			Total:   10,
			Actions: actions,
		})
	}, 640, 160)
	tt.SetLocale("en")
	tt.Advance(time.Second)

	// 1. Mutate the host's actions slice in place while exiting; the frozen exit snapshot must not change.
	count = 0
	actions[0].Label = "MutatedInPlace"
	tt.Frame()
	if !tt.HasText("Archive") || tt.HasText("MutatedInPlace") {
		t.Fatalf("exit snapshot aliased host actions slice: texts=%v", tt.Texts())
	}
	tt.Advance(time.Second)

	// 2. Re-open with 3 actions, then shrink to 1 action, then clear and exit:
	//    reused buffer must drop the shrunken tail and render only the surviving action during exit.
	actions = []selectionbar.Action{
		{ID: "a1", Label: "Archive", OnClick: func() {}},
		{ID: "a2", Label: "Move", OnClick: func() {}},
		{ID: "a3", Label: "Delete", Destructive: true, OnClick: func() {}},
	}
	count = 3
	tt.Advance(time.Second)
	actions = actions[:1]
	count = 1
	tt.Frame()
	if !tt.HasText("Archive") || tt.HasText("Move") || tt.HasText("Delete") {
		t.Fatalf("shrunk actions leaked removed items: texts=%v", tt.Texts())
	}
	count = 0
	actions[0].Label = "MutatedAfterShrink"
	tt.Frame()
	if !tt.HasText("Archive") || tt.HasText("Move") || tt.HasText("Delete") || tt.HasText("MutatedAfterShrink") {
		t.Fatalf("exit after shrink leaked stale or mutated actions: texts=%v", tt.Texts())
	}
	tt.Advance(time.Second)
	if tt.HasText("Archive") {
		t.Fatalf("exited bar did not unmount cleanly: texts=%v", tt.Texts())
	}
}
