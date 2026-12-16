package toolbar_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarProgrammaticMoreAfterInlineCloseUsesLiveItem(t *testing.T) {
	var state toolbar.State
	var calls []string
	label := ui.NewSignal("Original command")
	version := ui.NewSignal("old")
	h := testkit.New(t, func() {
		groups := ui.NewMemoFunc(func() []toolbar.Group {
			name, callback := label.Get(), version.Get()
			return []toolbar.Group{{Items: []toolbar.Item{
				{ID: "view", Label: "View", Pinned: true, Children: []menu.MenuGroup{{
					Items: []menu.Entry{{ID: "zoom", Label: "Zoom"}},
				}}},
				{ID: "run", Label: name, OnClick: func() { calls = append(calls, name, callback) }},
			}}}
		}, nil)
		toolbar.Toolbar(&state, groups, toolbar.Options{
			Width:     140,
			MoreLabel: prop.Str("More"),
			OnAction:  func(id string) { calls = append(calls, id) },
		})
	}, testkit.WithSize(440, 260), testkit.WithReduceMotion(true))
	tt := h.Tester

	mustClick(t, tt, "View")
	mustAccess(t, tt, ui.RoleMenuItem, "Zoom")
	state.Dismiss()
	tt.Frame()
	state.SetMoreOpen(true)
	tt.Frame()
	mustAccess(t, tt, ui.RoleMenuItem, "Original command")
	label.Set("Updated command")
	tt.Frame()
	pt := mustAccess(t, tt, ui.RoleMenuItem, "Updated command").Bounds.Center()
	tt.Press(pt, 0)
	version.Set("new")
	tt.Frame()
	tt.Release(pt)
	if !slices.Equal(calls, []string{"Updated command", "new", "run"}) || state.IsMoreOpen() {
		t.Fatalf("after activation calls = %q, More open = %t", calls, state.IsMoreOpen())
	}
}

func TestToolbarMoreReopensInOneCallback(t *testing.T) {
	var state toolbar.State
	var post func(func())
	var restarts, saves int
	reopen := func() {
		state.Dismiss()
		state.SetMoreOpen(true)
	}
	h := testkit.New(t, func() {
		post = ui.Current().Post
		toolbar.Toolbar(&state, []toolbar.Group{{Items: []toolbar.Item{
			{ID: "restart", Label: "Restart", KeepOpen: true, OnClick: func() {
				restarts++
				reopen()
			}},
			{ID: "save", Label: "Save", OnClick: func() { saves++ }},
		}}}, toolbar.Options{Width: 40, MoreLabel: prop.Str("More")})
	}, testkit.WithSize(640, 320), testkit.WithReduceMotion(true))
	tt := h.Tester

	mustClick(t, tt, "More")
	mustClick(t, tt, "Restart")
	tt.Frame()
	mustClick(t, tt, "Save")
	if restarts != 1 || saves != 1 || state.IsMoreOpen() {
		t.Fatalf("after restart: restarts=%d saves=%d open=%t", restarts, saves, state.IsMoreOpen())
	}

	mustClick(t, tt, "More")
	pt := mustAccess(t, tt, ui.RoleMenuItem, "Save").Bounds.Center()
	tt.Press(pt, 0)
	post(reopen)
	tt.Frame()
	tt.Release(pt)
	if saves != 1 || !state.IsMoreOpen() {
		t.Fatalf("release from previous menu: saves=%d open=%t", saves, state.IsMoreOpen())
	}
	mustClick(t, tt, "Save")
	if saves != 2 || state.IsMoreOpen() {
		t.Fatalf("fresh press: saves=%d open=%t", saves, state.IsMoreOpen())
	}
}

func TestToolbarFoldedSubmenuRetiresWhenParentUnavailable(t *testing.T) {
	for _, reason := range []string{"disabled", "busy"} {
		t.Run(reason, func(t *testing.T) {
			var state toolbar.State
			checked := ui.NewSignal(false)
			unavailable := ui.NewSignal(false)
			var actions []string
			h := testkit.New(t, func() {
				toolbar.Toolbar(&state, func() []toolbar.Group {
					blocked := unavailable.Get()
					return []toolbar.Group{{Items: []toolbar.Item{
						{ID: "view", Label: "View", Disabled: blocked && reason == "disabled", Busy: blocked && reason == "busy",
							Children: []menu.MenuGroup{{Items: []menu.Entry{
								{ID: "zoom", Label: "Zoom", Checked: checked, KeepOpen: true},
							}}},
						},
						{ID: "other", Label: "Other", KeepOpen: true},
					}}}
				}, toolbar.Options{
					Width: 40, MoreLabel: prop.Str("More"),
					OnAction: func(id string) { actions = append(actions, id) },
				})
			}, testkit.WithSize(720, 420), testkit.WithReduceMotion(true))
			tt := h.Tester

			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			tt.Key(0, ui.KeyRight)
			pt := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Zoom").Bounds.Center()
			tt.Press(pt, 0)
			unavailable.Set(true)
			tt.Frame()
			tt.Release(pt)
			if checked.Peek() || len(actions) != 0 || !state.IsMoreOpen() {
				t.Fatalf("stale release: checked=%t actions=%q open=%t", checked.Peek(), actions, state.IsMoreOpen())
			}
			if _, ok := tt.AccessByRole(ui.RoleMenu, "View"); ok {
				t.Fatal("unavailable parent retained its submenu")
			}
			mustClick(t, tt, "Other")
			unavailable.Set(false)
			tt.Frame()
			mustClick(t, tt, "View")
			mustClick(t, tt, "Zoom")
			if !checked.Peek() || !slices.Equal(actions, []string{"other", "zoom"}) {
				t.Fatalf("after recovery: checked=%t actions=%q", checked.Peek(), actions)
			}
		})
	}
}
