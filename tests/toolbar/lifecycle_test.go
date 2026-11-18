package toolbar_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarMoreKeyDoesNotCollideWithAction(t *testing.T) {
	var calls []string
	tt := ui.NewTester(func(c *ui.Context) {
		toolbar.Toolbar(c, nil, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
			{ID: "mila-toolbar-more", Label: "Original action", Icon: icons.Play()},
			{ID: "other", Label: "Secondary action with a long label"},
		}}}, toolbar.Options{Width: 76, OnAction: func(id string) { calls = append(calls, id) }})
	}, 400, 240)
	tt.SetLocale("en")
	mustClick(t, tt, "Original action")
	mustClick(t, tt, "More actions")
	mustClick(t, tt, "Secondary action with a long label")
	if !slices.Equal(calls, []string{"mila-toolbar-more", "other"}) {
		t.Fatalf("dispatched %v", calls)
	}
}

func TestToolbarHostReplacementCancelsPopupAndPress(t *testing.T) {
	type host struct {
		bar   toolbar.State
		calls []string
	}
	first, second := new(host), new(host)
	current := first
	tt := ui.NewTester(func(c *ui.Context) {
		h := current
		toolbar.Toolbar(c, &h.bar, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
			{ID: "run", Label: "Run"},
			{ID: "target", Label: "Target", Children: []menu.MenuGroup{{ID: "env", Items: []menu.MenuEntry{
				{ID: "stage", Label: "Staging"},
			}}}},
		}}}, toolbar.Options{Width: 300, OnAction: func(id string) { h.calls = append(h.calls, id) }})
	}, 400, 240)
	mustClick(t, tt, "Target")
	mustAccess(t, tt, ui.RoleMenuItem, "Staging")

	current = second
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Staging"); ok {
		t.Fatal("replacement inherited previously open inline menu")
	}

	run := mustAccess(t, tt, ui.RoleButton, "Run").Bounds
	x, y := run.X+run.W/2, run.Y+run.H/2
	tt.Press(x, y)
	current = first
	tt.Frame()
	tt.Release(x, y)
	if len(first.calls)+len(second.calls) != 0 {
		t.Fatalf("press crossed host replacement: first=%v second=%v", first.calls, second.calls)
	}
	mustClick(t, tt, "Run")
	if !slices.Equal(first.calls, []string{"run"}) {
		t.Fatalf("fresh activation dispatched %v", first.calls)
	}
}

func TestToolbarFocusRecoversWhenCurrentItemBecomesUnavailable(t *testing.T) {
	unavailable := false
	tt := ui.NewTester(func(c *ui.Context) {
		toolbar.Toolbar(c, nil, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
			{ID: "first", Label: "First", Busy: unavailable},
			{ID: "middle", Label: "Middle"},
			{ID: "last", Label: "Last"},
		}}}, toolbar.Options{Width: 500, ReduceMotion: true})
	}, 560, 240)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("First") {
		t.Fatal("expected focus on First before it became busy")
	}
	unavailable = true
	tt.Frame()
	if !tt.Focused("Middle") {
		t.Fatal("focus did not recover to the nearest enabled inline action")
	}
}

func TestToolbarMoreFitsBelowDefaultTriggerWidth(t *testing.T) {
	for _, align := range []toolbar.Align{toolbar.AlignStart, toolbar.AlignEnd} {
		width := float32(22)
		tt := ui.NewTester(func(c *ui.Context) {
			toolbar.Toolbar(c, nil, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
				{ID: "run", Label: "Run a long operation", Pinned: true},
			}}}, toolbar.Options{Label: "Actions", Width: width, Chrome: true, Align: align, ReduceMotion: true})
		}, 340, 240)
		tt.SetLocale("en")
		bar := mustAccess(t, tt, ui.RoleToolbar, "Actions").Bounds
		more := mustAccess(t, tt, ui.RoleMenuButton, "More actions").Bounds
		if bar.W > width || more.W <= 0 || more.X < bar.X || more.X+more.W > bar.X+bar.W {
			t.Fatalf("align=%d width=%g bar=%+v More=%+v", align, width, bar, more)
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		mustAccess(t, tt, ui.RoleMenuItem, "Run a long operation")
	}
}

func TestToolbarHiddenAndRemountedPopupLifecycle(t *testing.T) {
	var state toolbar.State
	hidden, mounted := false, true
	clicks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ui.Button(c, "Outside")
			ui.Column(c).Hidden(hidden).Children(func() {
				if mounted {
					toolbar.Toolbar(c, &state, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
						{ID: "run", Label: "Run a long operation", OnClick: func() { clicks++ }},
					}}}, toolbar.Options{Width: 56, ReduceMotion: true})
				}
			})
		})
	}, 340, 240)
	tt.SetLocale("en")
	mustClick(t, tt, "More actions")
	row := mustAccess(t, tt, ui.RoleMenuItem, "Run a long operation").Bounds
	x, y := row.X+row.W/2, row.Y+row.H/2
	tt.Press(x, y)
	hidden = true
	tt.Frame()
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "Run a long operation"); ok {
		t.Fatal("hidden toolbar left an accessible popup")
	}
	tt.Release(x, y)
	if clicks != 0 || tt.FramePending() {
		t.Fatalf("hidden toolbar dispatched %d actions or scheduled an idle frame", clicks)
	}
	// Caller-owned open intent is cleared when leaving the owning view.
	state.Close()
	mounted = false
	tt.Frame()
	hidden, mounted = false, true
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenu, "More actions"); ok {
		t.Fatal("closed toolbar remounted with a popup")
	}
	mustClick(t, tt, "More actions")
	mustClick(t, tt, "Run a long operation")
	if clicks != 1 {
		t.Fatalf("remounted action dispatched %d times", clicks)
	}
}

func TestToolbarOpenInlineMenuFoldsAndReturnsFocus(t *testing.T) {
	width := float32(320)
	var actions []string
	tt := ui.NewTester(func(c *ui.Context) {
		toolbar.Toolbar(c, nil, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
			{ID: "first", Label: "First", Icon: icons.Play()},
			{ID: "target", Label: "Target", Children: []menu.MenuGroup{{ID: "env", Items: []menu.MenuEntry{
				{ID: "stage", Label: "Staging"},
			}}}},
			{ID: "last", Label: "Long secondary command"},
		}}}, toolbar.Options{Width: width, OnAction: func(id string) { actions = append(actions, id) }, ReduceMotion: true})
	}, 420, 280)
	tt.SetLocale("en")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	mustAccess(t, tt, ui.RoleMenuItem, "Staging")
	width = 80
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleMenu, "Target"); ok || !tt.Focused("More actions") {
		t.Fatal("folding the open inline menu did not close it and recover focus to More")
	}
	tt.Key(0, ui.KeyEnter)
	mustAccess(t, tt, ui.RoleMenuItem, "Target")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	mustAccess(t, tt, ui.RoleMenuItem, "Staging")
	tt.Key(0, ui.KeyEscape)
	mustAccess(t, tt, ui.RoleMenu, "More actions")
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("More actions") || len(actions) != 0 {
		t.Fatalf("Escape recovery: More focused=%v, actions=%v", tt.Focused("More actions"), actions)
	}
}

func TestToolbarSubmenuRadioAndViewportContract(t *testing.T) {
	for _, width := range []float32{0, 260} {
		var calls []string
		selected := true
		tt := ui.NewTester(func(c *ui.Context) {
			toolbar.Toolbar(c, nil, []toolbar.Group{{ID: "actions", Items: []toolbar.Item{
				{ID: "target", Label: "Execution target", Children: []menu.MenuGroup{{ID: "env", Items: []menu.MenuEntry{
					{ID: "prod", Label: "Production", Selected: &selected},
				}}}},
			}}}, toolbar.Options{Width: 40, MenuWidth: width, OnAction: func(id string) { calls = append(calls, id) }})
		}, 132, 310)
		tt.SetLocale("en")
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		root := mustAccess(t, tt, ui.RoleMenu, "More actions").Bounds
		tt.Key(0, ui.KeyRight)
		child := mustAccess(t, tt, ui.RoleMenu, "Execution target").Bounds
		for _, bounds := range []ui.Rect{root, child} {
			if bounds.W <= 0 || bounds.X < 11.9 || bounds.X+bounds.W > 120.1 {
				t.Fatalf("MenuWidth=%g panel outside viewport margins: %+v", width, bounds)
			}
		}
		if !mustAccess(t, tt, ui.RoleMenuItemRadio, "Production").Checked {
			t.Fatal("overflow child lost its read-only selected state")
		}
		tt.Key(0, ui.KeyEnter)
		if !selected || !slices.Equal(calls, []string{"prod"}) {
			t.Fatalf("radio activation mutated selection or dispatched wrong ID: selected=%v actions=%v", selected, calls)
		}
	}
}
