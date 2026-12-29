package toolbar_test

import (
	"bytes"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarUpdateRollback(t *testing.T) {
	for _, sw := range []bool{false, true} {
		t.Run(fmt.Sprint(sw), func(t *testing.T) {
			checked := ui.NewSignal(false)
			called := false
			h := testkit.New(t, func() {
				item := toolbar.Item{
					Label: "Pin", Checked: checked, Switch: sw, Variant: toolbar.VariantFilter,
					OnClick: func() { called = checked.Peek(); checked.Set(false) },
				}
				toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{item}}}, toolbar.Options{Width: 250})
			}, testkit.WithReduceMotion(true))
			tt := h.Tester
			mustClick(t, tt, "Pin")
			role := ui.RoleToggleButton
			if sw {
				role = ui.RoleSwitch
			}
			if !called || checked.Peek() || mustAccess(t, tt, role, "Pin").Checked {
				t.Fatal("callback rollback did not reach the control")
			}
		})
	}
}

func TestToolbarUpdateInlineStyle(t *testing.T) {
	danger := ui.NewSignal(false)
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, func() []toolbar.Group {
			return []toolbar.Group{{Items: []toolbar.Item{{ID: "view", Label: "View", Danger: danger.Get(), Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "grid", Label: "Grid"}}}}}, {ID: "next", Label: "Next"}}}}
		}, toolbar.Options{Width: 300, OnAction: func(string) {}})
	}, testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	mustAccess(t, tt, ui.RoleMenuItem, "Grid")
	danger.Set(true)
	tt.Frame()
	if !tt.Focused("Grid") {
		t.Error("style edit lost menu focus")
	}
	tt.Key(0, ui.KeyEscape)
	if !tt.Focused("View") {
		t.Error("did not restore trigger focus")
	}
}

func openUpdatingMenu(t *testing.T, groups []toolbar.Group, width float32) (*ui.Tester, func(), *[]string) {
	t.Helper()
	rev := ui.NewSignal(0)
	var actions []string
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, func() []toolbar.Group { _ = rev.Get(); return groups }, toolbar.Options{Width: width, MoreLabel: prop.Str("More"), OnAction: func(id string) { actions = append(actions, id) }})
	}, testkit.WithSize(850, 450), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	return tt, func() { rev.Set(rev.Peek() + 1); tt.Frame() }, &actions
}

func TestToolbarUpdateMenuOrder(t *testing.T) {
	items := []toolbar.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma"}}
	groups := []toolbar.Group{{Label: "Old", Items: items}}
	tt, update, _ := openUpdatingMenu(t, groups, 40)
	items[1], items[2] = items[2], items[1]
	groups[0].Label = ""
	update()
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Old"); ok {
		t.Error("stale group label")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Gamma") {
		t.Error("Down did not follow reordered rows")
	}
	tt.Key(0, ui.KeyHome)
	groups[0].Items = items[1:]
	update()
	if !tt.Focused("Gamma") {
		t.Error("missing focus after deletion")
	}
}

func TestToolbarUpdateFoldedPress(t *testing.T) {
	var hits int
	hit := func() { hits++ }
	items := []toolbar.Item{
		{Label: "First", Icon: icons.Pin(), OnClick: hit},
		{Label: "Second", Icon: icons.Pin(), OnClick: hit},
		{Label: "Third", Icon: icons.Pin(), OnClick: hit},
	}
	groups := []toolbar.Group{{Items: items}}
	rev := ui.NewSignal(0)
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, func() []toolbar.Group { _ = rev.Get(); return groups }, toolbar.Options{Width: 76, MoreLabel: prop.Str("More")})
	}, testkit.WithSize(600, 300), testkit.WithReduceMotion(true))
	tt := h.Tester
	mustClick(t, tt, "More")
	r := mustAccess(t, tt, ui.RoleMenuItem, "Second").Bounds
	p := ui.Point{X: r.X + 20, Y: r.Y + 10}
	tt.Press(p, 0)
	items[0].ShowLabel = true
	rev.Set(1)
	tt.Frame()
	mustAccess(t, tt, ui.RoleMenuItem, "First")
	tt.Release(p)
	if hits != 0 {
		t.Fatal("release activated another command")
	}
}

func TestToolbarUpdateSubmenuAncestor(t *testing.T) {
	checked := ui.NewSignal(false)
	parent := []menu.Entry{{ID: "folder", Label: "Folder", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "leaf", Label: "Leaf", Checked: checked}}}}}}
	groups := []toolbar.Group{{Items: []toolbar.Item{{ID: "tools", Label: "Tools", Children: []menu.MenuGroup{{Items: parent}}}}}}
	tt, update, calls := openUpdatingMenu(t, groups, 40)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	r := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Leaf").Bounds
	pt := ui.Point{X: r.X + 12, Y: r.Y + 12}
	tt.Press(pt, 0)
	parent[0].Disabled = true
	update()
	parent[0].Disabled = false
	update()
	tt.Release(pt)
	if checked.Peek() || len(*calls) > 0 {
		t.Fatal("ancestor interruption did not cancel press")
	}
}

func TestToolbarUpdateSubmenuControl(t *testing.T) {
	checked := ui.NewSignal(false)
	entries := []menu.Entry{{ID: "sync", Label: "Sync", Checked: checked, Control: menu.ControlSwitch, Value: "Today"}}
	groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: []menu.MenuGroup{{Items: entries}}}}}}
	tt, _, _ := openUpdatingMenu(t, groups, 40)
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("Today") {
		t.Error("missing current value")
	}
	mustClick(t, tt, "Sync")
	if !checked.Peek() || !tt.HasText("Sync") {
		t.Fatal("switch should toggle and stay open")
	}
}

func TestToolbarUpdateZeroWidth(t *testing.T) {
	w := ui.NewSignal[float32](250)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(w.Get()) })).Children(func() {
			toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{{Label: "Save"}}}}, toolbar.Options{})
		})
	}, testkit.WithSize(500, 240), testkit.WithReduceMotion(true))
	tt := h.Tester
	mustAccess(t, tt, ui.RoleButton, "Save")
	w.Set(0)
	tt.Frame()
	tt.Frame()
	if a, ok := tt.AccessByRole(ui.RoleButton, "Save"); ok && a.Bounds.W > 0 {
		t.Errorf("zero width leaves button %+v", a.Bounds)
	}
	w.Set(250)
	tt.Frame()
	tt.Frame()
	mustAccess(t, tt, ui.RoleButton, "Save")
}

func TestToolbarUpdateBadgeWidth(t *testing.T) {
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{{Label: "Save", Icon: icons.Pin(), IconBadge: &badge.Item{Text: "Pending changes"}}, {Label: "Next"}}}}, toolbar.Options{Width: 500})
	})
	if w := mustAccess(t, h.Tester, ui.RoleButton, "Save").Bounds.W; w < 80 {
		t.Fatalf("long badge only got %g", w)
	}
}

func TestToolbarUpdateBusyFilter(t *testing.T) {
	busy := ui.NewSignal(true)
	checked := ui.NewSignal(true)
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, func() []toolbar.Group {
			return []toolbar.Group{{Items: []toolbar.Item{{Label: "All", Checked: checked, Variant: toolbar.VariantFilter, Busy: busy.Get(), Disabled: !busy.Get()}}}}
		}, toolbar.Options{Width: 240})
	}, testkit.WithReduceMotion(true))
	tt := h.Tester
	before := bytes.Clone(tt.Image().Pix)
	busy.Set(false)
	tt.Frame()
	tt.Frame()
	if !bytes.Equal(before, tt.Image().Pix) {
		t.Error("busy filter uses active ink")
	}
}

func TestToolbarUpdateMixedInputs(t *testing.T) {
	dis := ui.NewSignal(false)
	hits := 0
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, func() []toolbar.Group {
			return []toolbar.Group{{Items: []toolbar.Item{{Label: "Run", Disabled: dis.Get(), OnClick: func() { hits++ }}}}}
		}, toolbar.Options{Width: 240})
	}, testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Key(0, ui.KeyTab)
	b := mustAccess(t, tt, ui.RoleButton, "Run").Bounds
	p := ui.Point{X: b.X + 10, Y: b.Y + 10}
	tt.Press(p, 0)
	dis.Set(true)
	tt.Frame()
	dis.Set(false)
	tt.Frame()
	if !tt.Focused("Run") {
		tt.Key(0, ui.KeyTab)
	}
	tt.KeyPress(0, ui.KeySpace)
	tt.KeyRelease(0, ui.KeySpace)
	if hits != 1 {
		t.Fatalf("keyboard activation count %d", hits)
	}
	tt.Release(p)
	if hits != 1 {
		t.Errorf("got %d actions", hits)
	}
}

func TestToolbarUpdateHiddenMore(t *testing.T) {
	var state toolbar.State
	state.SetMoreOpen(true)
	h := testkit.New(t, func() {
		ui.Column().Hidden(true).Children(func() {
			toolbar.Toolbar(&state, []toolbar.Group{{Items: []toolbar.Item{{Label: "Save changes"}}}}, toolbar.Options{Width: 40})
		})
	}, testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Frame()
	tt.Frame()
	if state.IsMoreOpen() {
		t.Error("initial intent not retired")
	}
	state.SetMoreOpen(true)
	tt.Frame()
	tt.Frame()
	if state.IsMoreOpen() {
		t.Error("hidden trigger accepted reopen")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("hidden toolbar did not settle")
	}
}

func TestToolbarUpdateSharedSubmenu(t *testing.T) {
	shared := []menu.MenuGroup{{Items: []menu.Entry{{ID: "first", Label: "First"}}}, {Items: []menu.Entry{{ID: "next", Label: "Next"}}}}
	shared[1].Items[0].Children = shared[:1]
	groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: shared}}}}
	tt, _, _ := openUpdatingMenu(t, groups, 40)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("First") {
		t.Error("shorter shared slice mistaken for cycle")
	}
}

func TestToolbarUpdateLongHint(t *testing.T) {
	hint := strings.Repeat("Shift+", 100)
	groups := []toolbar.Group{{Items: []toolbar.Item{{ID: "run", Label: "Run", Shortcut: &menu.MenuShortcut{Hint: hint}}}}}
	tt, _, _ := openUpdatingMenu(t, groups, 40)
	r, ok := tt.Find("Run")
	if !ok || r.W <= 0 {
		t.Error("shortcut consumed label width")
	}
	if hintBox, found := tt.Find(hint); !found || hintBox.W >= r.W {
		t.Errorf("hint %+v overflows row %+v", hintBox, r)
	}
}

func BenchmarkToolbarUpdates(b *testing.B) {
	for _, resize := range []bool{false, true} {
		b.Run(fmt.Sprintf("resize=%t", resize), func(b *testing.B) {
			items := make([]toolbar.Item, 64)
			for i := range items {
				items[i] = toolbar.Item{ID: fmt.Sprint(i), Label: "Command"}
			}
			rev := ui.NewSignal(0)
			h := testkit.New(b, func() {
				toolbar.Toolbar(nil, func() []toolbar.Group { _ = rev.Get(); return []toolbar.Group{{Items: items}} }, toolbar.Options{Width: 350})
			}, testkit.WithSize(700, 200), testkit.WithReduceMotion(true))
			tt := h.Tester
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				if resize {
					tt.Resize(float32(700+i%2), 200)
				} else {
					rev.Set(i)
				}
				tt.Frame()
			}
		})
	}
}

func TestToolbarUpdateCompactSize(t *testing.T) {
	var last float32
	for _, sz := range []theme.ControlSize{theme.ControlSmall, theme.ControlCompact, theme.ControlMini} {
		h := testkit.New(t, func() {
			toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{{Label: "Sync", Checked: ui.NewSignal(false), Switch: true}}}}, toolbar.Options{Size: sz, Width: 250})
		})
		w := mustAccess(t, h.Tester, ui.RoleSwitch, "Sync").Bounds.W
		if last > 0 && w >= last {
			t.Errorf("size %d switch width %g after %g", sz, w, last)
		}
		last = w
	}
}

func TestToolbarUpdateClippedMore(t *testing.T) {
	var state toolbar.State
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(32), s.Overflow(s.Clip)).Children(func() {
			toolbar.Toolbar(&state, []toolbar.Group{{Items: []toolbar.Item{{Label: "Pin", Icon: icons.Pin()}, {Label: "Save changes"}}}}, toolbar.Options{Width: 76, MoreLabel: prop.Str("More")})
		})
	}, testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Frame()
	tt.Frame()
	state.SetMoreOpen(true)
	tt.Frame()
	tt.Frame()
	if state.IsMoreOpen() {
		t.Error("clipped anchor allowed opening")
	}
}

func TestToolbarUpdateHiddenLabel(t *testing.T) {
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{{Label: "Sync", Icon: icons.Pin(), Checked: ui.NewSignal(false), Switch: true}}}}, toolbar.Options{Width: 240})
	}, testkit.WithReduceMotion(true))
	tt := h.Tester
	r := mustAccess(t, tt, ui.RoleSwitch, "Sync").Bounds
	tt.MoveTo(ui.Point{X: r.X + 10, Y: r.Y + 10})
	tt.Advance(time.Second)
	mustAccess(t, tt, ui.RoleTooltip, "Sync")
}
func TestToolbarUpdateFilterBadgeCutoutMatchesCompositedSurface(t *testing.T) {
	host := theme.Theme(false)
	host.SurfaceHover = s.RGBA(20, 90, 160, .35)
	bo := ui.NewSignal(badge.Item{Dot: true})
	var state toolbar.State
	h := testkit.New(t, func() {
		ui.Current().SetTheme(host)
		toolbar.Toolbar(&state, func() []toolbar.Group {
			cur := bo.Get()
			return []toolbar.Group{{ID: "tools", Items: []toolbar.Item{{ID: "action", Label: "Action", Variant: toolbar.VariantFilter, Icon: icons.Pin(), IconBadge: &cur}}}}
		}, toolbar.Options{})
	}, testkit.WithSize(360, 240), testkit.WithReduceMotion(true))
	tt := h.Tester

	r, ok := tt.Find("Action")
	if !ok {
		t.Fatal("missing action")
	}
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	pixels := append([]byte(nil), tt.Image().Pix...)
	tok := theme.TokensFor(host)
	next := bo.Peek()
	next.CutoutColor = theme.Composite(tok.Surface.Hover, tok.Surface.Canvas)
	bo.Set(next)
	tt.Frame()
	if !bytes.Equal(pixels, tt.Image().Pix) {
		t.Error("automatic ring differs from explicit composited color")
	}
}

func TestToolbarUpdateBranchSource(t *testing.T) {
	old := []menu.MenuGroup{{Items: []menu.Entry{{ID: "run", Label: "Run"}}}}
	groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: old}}}}
	tt, update, _ := openUpdatingMenu(t, groups, 40)
	tt.Key(0, ui.KeyRight)
	groups[0].Items[0].Children = []menu.MenuGroup{{Items: []menu.Entry{{ID: "branch", Label: "Branch", Children: old}}}}
	update()
	mustClick(t, tt, "Branch")
	mustAccess(t, tt, ui.RoleMenuItem, "Run")
}

func TestToolbarUpdateReleasedBindings(t *testing.T) {
	sig := ui.NewSignal(false)
	ref := weak.Make(sig)
	children := []menu.MenuGroup{{Items: []menu.Entry{{ID: "run", Label: "Run", Checked: sig}}}}
	groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: children}}}}
	tt, update, _ := openUpdatingMenu(t, groups, 300)
	mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Run")
	tt.Key(0, ui.KeyEscape)
	children[0].Items[0].Checked = ui.NewSignal(true)
	update()
	tt.Frame()
	sig = nil
	runtime.GC()
	runtime.GC()
	if ref.Value() != nil {
		t.Error("closed projection retained old binding")
	}
	runtime.KeepAlive(tt)
}

func TestToolbarUpdateEmptyItems(t *testing.T) {
	items := make([]toolbar.Item, 100)
	ref := weak.Make(&items[0])
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, []toolbar.Group{{Items: items[:0]}}, toolbar.Options{Width: 240})
	})
	items = nil
	runtime.GC()
	runtime.GC()
	if ref.Value() != nil {
		t.Error("empty group retained backing array")
	}
	runtime.KeepAlive(h)
}

func TestToolbarUpdateMenuControlPresentation(t *testing.T) {
	checked := ui.NewSignal(false)
	entries := []menu.Entry{
		{ID: "sync", Label: "Sync", Checked: checked, Value: "Today"},
		{ID: "other", Label: "Other"},
	}
	children := []menu.MenuGroup{{Label: "Options", Items: entries}}
	groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: children}}}}
	tt, update, _ := openUpdatingMenu(t, groups, 40)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnd)
	if got := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Sync").Description; got != "Today" {
		t.Errorf("value description %q", got)
	}
	for _, kind := range []menu.MenuControl{menu.ControlCheckbox, menu.ControlVisibility} {
		before := bytes.Clone(tt.Image().Pix)
		entries[0].Control = kind
		update()
		if bytes.Equal(tt.Image().Pix, before) {
			t.Errorf("missing control %d", kind)
		}
		mustClick(t, tt, "Sync")
		if !tt.HasText("Other") {
			t.Fatal("control closed menu")
		}
		tt.Key(0, ui.KeyEnd)
	}
	entries[0].Control = menu.ControlDefault
	update()
	before := bytes.Clone(tt.Image().Pix)
	entries[0].Active = true
	update()
	if bytes.Equal(tt.Image().Pix, before) {
		t.Error("active style was ignored")
	}
}

func TestToolbarUpdateMenuGroupAction(t *testing.T) {
	calls := 0
	children := []menu.MenuGroup{{
		ID: "options", Label: "Options", ActionLabel: "Reset", OnAction: func() { calls++ },
		Items: []menu.Entry{{ID: "run", Label: "Run"}},
	}}
	groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: children}}}}
	tt, _, _ := openUpdatingMenu(t, groups, 40)
	tt.Key(0, ui.KeyRight)
	mustClick(t, tt, "Reset")
	if calls != 1 || !tt.HasText("Run") {
		t.Fatal("header action must run once and keep menu open")
	}
	pt := mustAccess(t, tt, ui.RoleMenuItem, "Reset").Bounds.Center()
	tt.Press(pt, 0)
	children[0].OnAction = nil
	tt.Release(pt)
	if calls != 1 {
		t.Fatal("retired header action ran on release")
	}
}

func TestToolbarUpdateAnonymousSubmenuParent(t *testing.T) {
	leaf := func() []menu.MenuGroup {
		return []menu.MenuGroup{{Items: []menu.Entry{{ID: "run", Label: "Run"}}}}
	}
	parents := []menu.Entry{{Label: "First", Children: leaf()}, {Label: "Second", Children: leaf()}}
	groups := []toolbar.Group{{Items: []toolbar.Item{{ID: "tools", Label: "Tools", Children: []menu.MenuGroup{{Items: parents}}}}}}
	tt, update, calls := openUpdatingMenu(t, groups, 40)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	r := mustAccess(t, tt, ui.RoleMenuItem, "Run").Bounds
	pt := ui.Point{X: r.X + 12, Y: r.Y + 12}
	tt.Press(pt, 0)
	parents[0], parents[1] = parents[1], parents[0]
	update()
	tt.Release(pt)
	if len(*calls) != 0 {
		t.Fatal("release activated a command under a replacement parent")
	}
}

func TestToolbarUpdateBranchToAction(t *testing.T) {
	items := []toolbar.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "job", Label: "Job"}}}}}, {ID: "c", Label: "Gamma"}}
	tt, update, actions := openUpdatingMenu(t, []toolbar.Group{{Items: items}}, 40)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Job") {
		t.Fatal("missing child focus")
	}
	items[1].Children = nil
	update()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if len(*actions) != 1 || (*actions)[0] != "c" {
		t.Fatalf("navigation after branch removal: %v", *actions)
	}
}

func TestOverflowEscapeRepeat(t *testing.T) {
	items := []toolbar.Item{{ID: "a", Label: "Tools", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "b", Label: "Job"}}}}}}
	calls := 0
	tt := testkit.New(t, func() {
		ui.Row().OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape {
				calls++
				return true
			}
			return false
		}).Children(func() {
			toolbar.Toolbar(nil, []toolbar.Group{{Items: items}}, toolbar.Options{Width: 40, MoreLabel: prop.Str("More"), OnAction: func(string) {}})
		})
	}, testkit.WithSize(850, 450), testkit.WithReduceMotion(true)).Tester
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Job") {
		t.Fatal("child not focused")
	}
	tt.KeyPress(0, ui.KeyEscape)
	tt.KeyRepeat(0, ui.KeyEscape)
	tt.KeyRelease(0, ui.KeyEscape)
	if tt.HasText("Job") || !tt.HasText("Tools") {
		t.Fatal("held Escape did not close just the child")
	}
	tt.KeyPress(0, ui.KeyEscape)
	tt.KeyRepeat(0, ui.KeyEscape)
	tt.KeyRelease(0, ui.KeyEscape)
	if calls != 0 {
		t.Fatal("repeat reached host")
	}
	if tt.HasText("Tools") {
		t.Fatal("second press did not close parent")
	}
}

func TestToolbarSiblingRoleChange(t *testing.T) {
	for _, mode := range []string{"submenu", "press"} {
		t.Run(mode, func(t *testing.T) {
			items := []toolbar.Item{
				{ID: "tools", Label: "Tools", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "task", Label: "Task"}}}}},
				{ID: "save", Label: "Save"},
				{ID: "other", Label: "Other"},
			}
			tt, update, actions := openUpdatingMenu(t, []toolbar.Group{{Items: items}}, 40)
			want := "task"
			var pt ui.Point
			if mode == "submenu" {
				tt.Key(0, ui.KeyRight)
				if !tt.Focused("Task") {
					t.Fatal("missing child focus")
				}
			} else {
				want = "save"
				tt.Key(0, ui.KeyDown)
				pt = mustAccess(t, tt, ui.RoleMenuItem, "Save").Bounds.Center()
				tt.Press(pt, 0)
			}
			items[2].Checked = ui.NewSignal(false)
			update()
			if mode == "submenu" {
				if !tt.Focused("Task") {
					t.Error("lost child focus")
				}
				tt.Key(0, ui.KeyEnter)
			} else {
				tt.Release(pt)
			}
			if len(*actions) != 1 || (*actions)[0] != want {
				t.Fatalf("actions %v, want %s", *actions, want)
			}
		})
	}
}

func TestToolbarReplaceUnfocusedBranch(t *testing.T) {
	for _, focus := range []string{"Editor", "Save", "Hovered"} {
		t.Run(focus, func(t *testing.T) {
			branch := ui.NewSignal(true)
			var editor ui.Element
			h := testkit.New(t, func() {
				toolbar.Toolbar(nil, func() []toolbar.Group {
					tools := toolbar.Item{ID: "tools", Label: "Tools"}
					if branch.Get() {
						tools.Children = []menu.MenuGroup{{Items: []menu.Entry{{ID: "task", Label: "Task"}}}}
					}
					return []toolbar.Group{{Items: []toolbar.Item{tools, {ID: "save", Label: "Save"}}}}
				}, toolbar.Options{Width: 40, MoreLabel: prop.Str("More"), OnAction: func(string) {}})
				editor = ui.TextInput(ui.NewSignal("")).Label("Editor")
			}, testkit.WithReduceMotion(true))
			h.MustClick("More")
			h.MoveTo(h.MustFind("Tools").Center())
			h.Advance(time.Second)
			if !h.HasText("Task") {
				t.Fatal("missing submenu")
			}
			if focus == "Editor" {
				h.MoveTo(h.MustFind("Task").Center())
			}
			if focus != "Save" {
				focus = "Editor"
				editor.Focus()
			} else {
				h.Key(0, ui.KeyDown)
			}
			if !h.Focused(focus) || !h.HasText("Task") {
				t.Fatal("missing focus or submenu", h.Texts())
			}
			branch.Set(false)
			h.SettleFrames(2)
			if !h.Focused(focus) {
				t.Fatalf("lost %s focus, tools focused=%v", focus, h.Focused("Tools"))
			}
		})
	}
}
