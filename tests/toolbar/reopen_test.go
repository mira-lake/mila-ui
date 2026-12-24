package toolbar_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	if !tt.Focused("More") {
		t.Fatal("choosing an item after reopening lost the overflow trigger")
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

func TestToolbarProgrammaticMoreFocus(t *testing.T) {
	for _, tc := range []struct{ change, from, want string }{
		{"escape", "Editor", "Editor"},
		{"choose", "Editor", "Editor"},
		{"disable bar", "Editor", "Editor"},
		{"hide more", "Editor", "Editor"},
		{"escape", "Next", "Next"},
		{"choose", "Next", "Next"},
		{"move outside", "Next", "Editor"},
		{"remove", "Next", "More"},
		{"disable", "Next", "More"},
		{"fold", "Next", "More"},
	} {
		t.Run(tc.from+"/"+tc.change, func(t *testing.T) {
			state := toolbar.NewState()
			disabled := ui.NewSignal(false)
			items := ui.NewSignalFunc([]toolbar.Item{
				{ID: "first", Label: "First", Icon: icons.Play()},
				{ID: "next", Label: "Next", Icon: icons.Download()},
				{ID: "save", Label: "Save all documents"},
			}, nil)
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.TextInput(ui.NewSignal("")).Label("Editor")
					toolbar.Toolbar(state, func() []toolbar.Group {
						return []toolbar.Group{{Items: items.Get()}}
					}, toolbar.Options{Width: 120, MoreLabel: prop.Str("More")}).Disabled(disabled.Get)
				})
			}, testkit.WithSize(460, 300), testkit.WithReduceMotion(true))
			tt := h.Tester
			h.MustFocus(tc.from)
			state.SetMoreOpen(true)
			tt.Frame()
			mustAccess(t, tt, ui.RoleMenuItem, "Save all documents")
			commands := slices.Clone(items.Peek())
			switch tc.change {
			case "choose":
				mustClick(t, tt, "Save all documents")
			case "disable bar":
				disabled.Set(true)
				tt.Frame()
				disabled.Set(false)
			case "move outside":
				h.MustFocus("Editor")
				state.Dismiss()
			case "hide more":
				items.Set(commands[:2])
			case "remove", "disable", "fold":
				switch tc.change {
				case "remove":
					commands = slices.Delete(commands, 1, 2)
				case "disable":
					commands[1].Disabled = true
				case "fold":
					commands[1].Icon = nil
				}
				items.Set(commands)
				tt.Frame()
				mustAccess(t, tt, ui.RoleMenuButton, "More")
				if tc.change == "fold" {
					mustAccess(t, tt, ui.RoleMenuItem, "Next")
				}
				tt.Key(0, ui.KeyEscape)
			default:
				tt.Key(0, ui.KeyEscape)
			}
			tt.Frame()
			if state.IsMoreOpen() || !tt.Focused(tc.want) {
				t.Fatalf("closing overflow did not focus %q (open=%v)", tc.want, state.IsMoreOpen())
			}
			commands = slices.Clone(items.Peek())
			commands[0].Disabled = true
			items.Set(commands)
			tt.Frame()
			if !tt.Focused(tc.want) {
				t.Fatalf("updating commands moved focus away from %q", tc.want)
			}
		})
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
