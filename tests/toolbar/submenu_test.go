package toolbar_test

import (
	"bytes"
	"fmt"
	"math"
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

func TestInlineSubmenuWidthUsesBodySize(t *testing.T) {
	const label = "Workspace changes"
	groups := []toolbar.Group{{Items: []toolbar.Item{{
		ID: "review", Label: "Review",
		Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "changes", Label: label}}}},
	}}}}
	opt := theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 15}}
	app := theme.NewAppearance(opt)
	body := app.Tokens().Typography.Body
	toolbarSize := ui.NewSignal[float32](0)
	var labelWidth float32
	h := testkit.New(t, func() {
		c := ui.Current()
		if lay := c.ShapeText(label, s.Of(s.Font(ui.Untrack(c.Theme).Font), s.FontSize(body), s.FontWeight(s.Semibold)), 0); lay != nil {
			labelWidth = lay.Width
		}
		ui.DynamicOn(toolbarSize.Get, func(sz float32) {
			toolbar.Toolbar(nil, groups, toolbar.Options{Width: 480, FontSize: sz})
		})
	}, testkit.WithSize(800, 260), testkit.WithAppearanceOptions(opt), testkit.WithReduceMotion(true))
	tt := h.Tester
	mustClick(t, tt, "Review")
	reference := mustAccess(t, tt, ui.RoleMenu, "Review").Bounds.W
	for _, size := range []float32{app.Tokens().Typography.Caption, body + 8} {
		toolbarSize.Set(size)
		tt.Frame()
		mustClick(t, tt, "Review")
		panel := mustAccess(t, tt, ui.RoleMenu, "Review").Bounds
		if panel.W != reference {
			t.Errorf("toolbar size %.1f changed submenu width to %.1f, want %.1f", size, panel.W, reference)
		}
		row := mustAccess(t, tt, ui.RoleMenuItem, label).Bounds
		// Standard menu rows have 10 DIP of horizontal padding on each side.
		if row.W-20+1 < labelWidth {
			t.Errorf("toolbar size %.1f: row content width %.1f clips %.1f DIP label", size, row.W-20, labelWidth)
		}
	}
}

func TestInlineMenuRetiresWhenScrolledOutOfView(t *testing.T) {
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.Box().Style(s.Overflow(s.Scroll), s.Width(320), s.Height(100)).TrackScroll(scroll).Children(func() {
			toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{
				{ID: "run", Label: "Run", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "job", Label: "Job"}}}}},
			}}}, toolbar.Options{Width: 250})
			ui.Box().Style(s.Height(400), s.NoShrink(true))
		})
	}, testkit.WithSize(440, 300), testkit.WithReduceMotion(true))
	tt := h.Tester
	mustClick(t, tt, "Run")
	scroll.ScrollTo(0, 12)
	tt.Frame()
	mustAccess(t, tt, ui.RoleMenuItem, "Job")
	scroll.ScrollTo(0, 100)
	tt.Frame()
	tt.Advance(time.Second)
	if _, open := tt.AccessByRole(ui.RoleMenu, "Run"); open {
		t.Fatal("scrolled-away trigger retained its popup")
	}
	h.AssertBudget("dismissed-idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		tt.Advance(time.Second)
	})
	if tt.Timers() != 0 {
		t.Fatalf("dismissed popup requested more timers: %d", tt.Timers())
	}
	scroll.ScrollTo(0, 0)
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleMenu, "Run"); open {
		t.Fatal("returning the trigger reopened the popup")
	}
	mustClick(t, tt, "Run")
	mustAccess(t, tt, ui.RoleMenuItem, "Job")
}

func TestInlineMenuLateAncestorDisable(t *testing.T) {
	for _, tc := range []struct {
		name               string
		withAction, nested bool
	}{
		{"bound only", false, false},
		{"bound and callback", true, false},
		{"nested bound and callback", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checked := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			calls := 0
			children := []menu.MenuGroup{{Items: []menu.Entry{
				{ID: "plain", Label: "Command"},
				{ID: "grid", Label: "Grid", Checked: checked},
			}}}
			if tc.nested {
				children = []menu.MenuGroup{{Items: []menu.Entry{{ID: "display", Label: "Display", Children: children}}}}
			}
			h := testkit.New(t, func() {
				parent := ui.Column()
				parent.Children(func() {
					o := toolbar.Options{Width: 250}
					if tc.withAction {
						o.OnAction = func(id string) {
							if id != "grid" || !checked.Peek() {
								t.Errorf("dispatch %q with checked=%t", id, checked.Peek())
							}
							calls++
						}
					}
					toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{{ID: "view", Label: "View", Children: children}}}}, o)
				})
				parent.Disabled(disabled)
			}, testkit.WithSize(500, 240), testkit.WithReduceMotion(true))
			tt := h.Tester
			open := func() {
				t.Helper()
				mustClick(t, tt, "View")
				if tc.nested {
					tt.Key(0, ui.KeyHome)
					tt.Key(0, ui.KeyRight)
				}
			}
			open()
			if mustAccess(t, tt, ui.RoleMenuItem, "Command").Disabled == tc.withAction {
				t.Fatal("incorrect availability for an unbound command")
			}
			r := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Grid").Bounds
			pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
			tt.Press(pt, 0)
			disabled.Set(true)
			tt.Release(pt)
			tt.Frame()
			if _, open := tt.AccessByRole(ui.RoleMenu, "View"); open || checked.Peek() || calls != 0 {
				t.Fatalf("disabled release: open=%t checked=%t calls=%d", open, checked.Peek(), calls)
			}
			disabled.Set(false)
			tt.Frame()
			open()
			mustClick(t, tt, "Grid")
			wantCalls := 0
			if tc.withAction {
				wantCalls = 1
			}
			if !checked.Peek() || calls != wantCalls {
				t.Fatalf("fresh activation: checked=%t calls=%d, want true and %d", checked.Peek(), calls, wantCalls)
			}
		})
	}
}

func TestAnonymousInlineMenusRetainSeparateOpenState(t *testing.T) {
	var called string
	items := []toolbar.Item{
		{Label: "Export", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "pdf", Label: "PDF"}}}}},
		{Label: "Import", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "text", Label: "Text file"}}}}},
	}
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, []toolbar.Group{{Items: items}}, toolbar.Options{
			Width: 350, OnAction: func(id string) { called = id },
		})
	}, testkit.WithSize(440, 300), testkit.WithReduceMotion(true))
	tt := h.Tester
	for _, pair := range [][2]string{{"Import", "Text file"}, {"Export", "PDF"}} {
		mustClick(t, tt, pair[0])
		tt.Frame()
		tt.Advance(time.Second)
		mustAccess(t, tt, ui.RoleMenuItem, pair[1])
		if tt.Timers() != 0 {
			t.Fatalf("open menu did not settle: timers=%d", tt.Timers())
		}
		tt.Key(0, ui.KeyEscape)
	}
	mustClick(t, tt, "Import")
	mustClick(t, tt, "Text file")
	if called != "text" {
		t.Fatalf("anonymous trigger dispatched %q", called)
	}
}

func TestInlineMenuCommitsOnlyTheActivatedBinding(t *testing.T) {
	for _, id := range []string{"sync", ""} {
		t.Run("id="+id, func(t *testing.T) {
			first := ui.NewSignal(false)
			second := ui.NewSignal(false)
			nested := ui.NewSignal(false)
			var calls []string
			literal := "\x000:" + id
			items := []menu.Entry{
				{ID: id, Label: "Run sync"},
				{ID: id, Label: "Auto sync", Checked: first},
				{ID: id, Label: "Sync files", Checked: second},
				{ID: literal, Label: "Literal command"},
				{ID: "advanced", Label: "Advanced", Children: []menu.MenuGroup{{Items: []menu.Entry{
					{ID: id, Label: "Sync folders", Checked: nested},
				}}}},
			}
			h := testkit.New(t, func() {
				toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{{
					ID: "tools", Label: "Tools", Children: []menu.MenuGroup{{Items: items}},
				}}}}, toolbar.Options{Width: 280, OnAction: func(id string) { calls = append(calls, id) }})
			}, testkit.WithSize(500, 300))
			tt := h.Tester
			for _, tc := range []struct {
				label, wantID string
				first, second bool
			}{
				{"Run sync", id, false, false},
				{"Auto sync", id, true, false},
				{"Literal command", literal, true, false},
				{"Sync files", id, true, true},
			} {
				mustClick(t, tt, "Tools")
				mustClick(t, tt, tc.label)
				if first.Peek() != tc.first || second.Peek() != tc.second || len(calls) != 1 || calls[0] != tc.wantID {
					t.Fatalf("%s: bindings (%t, %t), dispatch %q", tc.label, first.Peek(), second.Peek(), calls)
				}
				calls = calls[:0]
			}
			mustClick(t, tt, "Tools")
			tt.Key(0, ui.KeyEnd)
			tt.Key(0, ui.KeyRight)
			mustClick(t, tt, "Sync folders")
			if !first.Peek() || !second.Peek() || !nested.Peek() || len(calls) != 1 || calls[0] != id {
				t.Fatalf("nested action: bindings (%t, %t, %t), dispatch %q", first.Peek(), second.Peek(), nested.Peek(), calls)
			}
		})
	}
}

func TestInlineMenuKeysAcrossFolding(t *testing.T) {
	for _, tc := range []struct{ name, id string }{{"anonymous", ""}, {"repeated ID", "files"}} {
		t.Run(tc.name, func(t *testing.T) {
			width := ui.NewSignal[float32](620)
			items := []toolbar.Item{
				{ID: tc.id, Label: "Export documents", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "pdf", Label: "PDF"}}}}},
				{ID: tc.id, Label: "Import", Pinned: true, Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "text", Label: "Text file"}}}}},
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
					toolbar.Toolbar(nil, []toolbar.Group{{Items: items}}, toolbar.Options{MoreLabel: prop.Str("More")})
				})
			}, testkit.WithSize(720, 300), testkit.WithReduceMotion(true))
			tt := h.Tester
			settleLayout(t, tt)
			mustClick(t, tt, "Export documents")
			mustAccess(t, tt, ui.RoleMenuItem, "PDF")
			width.Set(160)
			tt.Frame()
			settleLayout(t, tt)
			mustAccess(t, tt, ui.RoleMenuButton, "More")
			if _, ok := tt.AccessByRole(ui.RoleMenu, "Import"); ok {
				t.Fatal("pinned trigger adopted the folded trigger's popup")
			}
			mustClick(t, tt, "Import")
			mustAccess(t, tt, ui.RoleMenuItem, "Text file")
			width.Set(620)
			tt.Frame()
			settleLayout(t, tt)
			mustAccess(t, tt, ui.RoleMenuItem, "Text file")
			width.Set(40)
			tt.Frame()
			settleLayout(t, tt)
			if !tt.Focused("More") {
				t.Fatal("folding the remaining trigger did not return focus to More")
			}
		})
	}
}

func TestOverflowMenuGapAfterFlip(t *testing.T) {
	bottom := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(
			s.Size(s.Fill, s.Fill),
			s.Padding(20),
			s.Dynamic(func() s.Attr {
				if bottom.Get() {
					return s.Justify(s.End)
				}
				return s.Justify(s.Start)
			}),
		).Children(func() {
			toolbar.Toolbar(nil, []toolbar.Group{{Items: []toolbar.Item{{ID: "run", Label: "Run checks"}}}},
				toolbar.Options{Width: 35, MoreLabel: prop.Str("More")})
		})
	}, testkit.WithSize(440, 280), testkit.WithReduceMotion(true))
	tt := h.Tester
	mustClick(t, tt, "More")
	for _, b := range []bool{false, true, true, false} {
		bottom.Set(b)
		tt.Frame()
		trigger := mustAccess(t, tt, ui.RoleMenuButton, "More").Bounds
		panel := mustAccess(t, tt, ui.RoleMenu, "More").Bounds
		gap := panel.Y - trigger.Y - trigger.H
		if b {
			gap = trigger.Y - panel.Y - panel.H
		}
		if math.Abs(float64(gap-4)) > .1 {
			t.Fatalf("bottom=%t: gap=%g, trigger=%v panel=%v", b, gap, trigger, panel)
		}
	}
}

func TestOverflowSubmenuKeepsRichEntry(t *testing.T) {
	entry := ui.NewSignalFunc(menu.Entry{
		ID: "editor", Label: "Editor", Prefix: "E", Description: "Ready", InlineDescription: true,
		Avatar:       &badge.AvatarItem{Monogram: "AV", Presence: badge.PresenceOnline, StatusLabel: "Connected"},
		TrailingIcon: icons.Download(), Highlight: &menu.MenuHighlight{Background: s.Hex("#133457"), Text: s.Hex("#ffffff")},
	}, nil)
	h := testkit.New(t, func() {
		toolbar.Toolbar(nil, func() []toolbar.Group {
			return []toolbar.Group{{Items: []toolbar.Item{{ID: "target", Label: "Switch target",
				Children: []menu.MenuGroup{{Items: []menu.Entry{entry.Get()}}},
			}}}}
		}, toolbar.Options{Width: 36, MenuWidth: 280, MoreLabel: prop.Str("More"), OnAction: func(string) {}})
	}, testkit.WithSize(720, 360), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyRight)
	row := mustAccess(t, tt, ui.RoleMenuItem, "Editor")
	if !tt.HasText("E") || !tt.HasText("AV") || !strings.Contains(row.Description, "Connected") || !strings.Contains(row.Description, "Ready") {
		t.Fatalf("missing submenu content: description=%q, texts=%q", row.Description, tt.Texts())
	}
	pix := bytes.Clone(tt.Image().Pix)
	cur := entry.Peek()
	cur.TrailingIcon = icons.Play()
	entry.Set(cur)
	tt.Frame()
	if bytes.Equal(pix, tt.Image().Pix) {
		t.Fatal("trailing icon did not change")
	}
	pix = bytes.Clone(tt.Image().Pix)
	cur = entry.Peek()
	cur.Highlight = nil
	entry.Set(cur)
	tt.Frame()
	if bytes.Equal(pix, tt.Image().Pix) {
		t.Fatal("highlight did not change on the keyboard-selected row")
	}
	checked := ui.NewSignal(true)
	cur = entry.Peek()
	cur.Checked = checked
	entry.Set(cur)
	tt.Frame()
	pix = bytes.Clone(tt.Image().Pix)
	cur = entry.Peek()
	cur.Highlight = &menu.MenuHighlight{}
	entry.Set(cur)
	tt.Frame()
	if !bytes.Equal(pix, tt.Image().Pix) {
		t.Fatal("an empty highlight changed the selected check mark")
	}
	row = mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Editor")
	cur = entry.Peek()
	cur.InlineDescription = false
	entry.Set(cur)
	tt.Frame()
	if stacked := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Editor"); stacked.Bounds.H <= row.Bounds.H {
		t.Fatalf("inline and stacked descriptions have heights %g and %g", row.Bounds.H, stacked.Bounds.H)
	}
}

func TestInlineMenuSearchDrillDownRespectsSubmenuSourceGuardAndDuplicateIDs(t *testing.T) {
	coreChecked := ui.NewSignal(false)
	firstDup := ui.NewSignal(false)
	secondDup := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	var actions []string

	children := []menu.MenuGroup{{
		ID: "root",
		Items: []menu.Entry{{
			ID:                "filter",
			Label:             "Filter",
			SearchPlaceholder: "Search filters...",
			Children: []menu.MenuGroup{{
				ID: "facets",
				Items: []menu.Entry{
					{
						ID:    "ws",
						Label: "Workspace",
						Children: []menu.MenuGroup{{
							ID: "ws-opts",
							Items: []menu.Entry{
								{ID: "core", Label: "core-sdk", Checked: coreChecked, Control: menu.ControlCheckbox},
							},
						}},
					},
					{
						ID:    "group-a",
						Label: "Alpha",
						Children: []menu.MenuGroup{{
							ID: "a-opts",
							Items: []menu.Entry{
								{ID: "dup", Label: "dup-alpha", Checked: firstDup, Control: menu.ControlCheckbox},
							},
						}},
					},
					{
						ID:    "group-b",
						Label: "Beta",
						Children: []menu.MenuGroup{{
							ID: "b-opts",
							Items: []menu.Entry{
								{ID: "dup", Label: "dup-beta", Checked: secondDup, Control: menu.ControlCheckbox},
							},
						}},
					},
				},
			}},
		}},
	}}

	h := testkit.New(t, func() {
		parent := ui.Column()
		parent.Children(func() {
			toolbar.Toolbar(nil, []toolbar.Group{{
				Items: []toolbar.Item{{ID: "view", Label: "View", Children: children}},
			}}, toolbar.Options{
				Width:    260,
				OnAction: func(id string) { actions = append(actions, id) },
			})
		})
		parent.Disabled(disabled)
	}, testkit.WithSize(720, 420), testkit.WithPreferences(ui.Preferences{ReduceMotion: true}))
	tt := h.Tester

	// 1. Open View -> hover Filter -> search "dup" -> toggle second duplicate-ID item only.
	mustClick(t, tt, "View")
	filterItem := mustAccess(t, tt, ui.RoleMenuItem, "Filter")
	tt.MoveTo(ui.Point{X: filterItem.Bounds.X + filterItem.Bounds.W/2, Y: filterItem.Bounds.Y + filterItem.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	tt.Type("dup")
	dupBeta := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "dup-beta")
	tt.ClickAt(ui.Point{X: dupBeta.Bounds.X + dupBeta.Bounds.W/2, Y: dupBeta.Bounds.Y + dupBeta.Bounds.H/2})
	tt.Frame()
	if firstDup.Peek() || !secondDup.Peek() || len(actions) != 1 || actions[0] != "dup" {
		t.Fatalf("duplicate-ID drill-down toggle hit wrong binding: first=%v second=%v actions=%v", firstDup.Peek(), secondDup.Peek(), actions)
	}

	// Move pointer off the list rows so clearing the search does not immediately
	// hover-open the newly revealed Alpha submenu under the stationary cursor.
	tt.MoveTo(ui.Point{X: 700, Y: 400})

	// 2. Refocus search input via '/', clear "dup" with Escape, search "core", then disable
	//    the toolbar ancestor before activating promoted core-sdk: SubmenuSource display copy
	//    must prevent mutating coreChecked and block OnAction.
	tt.Key(0, ui.KeySlash)
	tt.Key(0, ui.KeyEscape)
	tt.Type("core")
	coreItem := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "core-sdk")
	disabled.Set(true)
	tt.ClickAt(ui.Point{X: coreItem.Bounds.X + coreItem.Bounds.W/2, Y: coreItem.Bounds.Y + coreItem.Bounds.H/2})
	tt.Frame()
	if coreChecked.Peek() || len(actions) != 1 {
		t.Fatalf("promoted leaf bypassed SubmenuSource host guard when ancestor disabled: coreChecked=%v actions=%v", coreChecked.Peek(), actions)
	}
}

func TestInlineSubmenuWidthFitsIconLabelShortcutAndSelected(t *testing.T) {
	selOff := ui.NewSignal(false)
	selOn := ui.NewSignal(true)
	entries := []menu.Entry{
		{ID: "body", Label: "正文", Icon: icons.Pilcrow(), Selected: selOff, Shortcut: &menu.MenuShortcut{Hint: "Ctrl+Alt+0", Modifiers: ui.Ctrl | ui.Alt, Key: ui.Key0}},
		{ID: "h1", Label: "一级标题", Icon: icons.Heading1(), Selected: selOn, Shortcut: &menu.MenuShortcut{Hint: "Ctrl+Alt+1", Modifiers: ui.Ctrl | ui.Alt, Key: ui.Key1}},
		{ID: "h2", Label: "Heading 2", Icon: icons.Heading2(), Selected: selOff, Shortcut: &menu.MenuShortcut{Hint: "Ctrl+Alt+2", Modifiers: ui.Ctrl | ui.Alt, Key: ui.Key2}},
		{ID: "h3", Label: "三级标题", Icon: icons.Heading3(), Selected: selOff, Shortcut: &menu.MenuShortcut{Hint: "Ctrl+Alt+3", Modifiers: ui.Ctrl | ui.Alt, Key: ui.Key3}},
	}
	groups := []toolbar.Group{{Items: []toolbar.Item{{
		ID: "heading", Label: "H1", Icon: icons.Heading1(),
		Children: []menu.MenuGroup{{ID: "levels", Items: entries}},
	}}}}
	opt := theme.AppearanceOptions{Mode: theme.AppearanceDark}
	app := theme.NewAppearance(opt)
	body := app.Tokens().Typography.Body
	caption := app.Tokens().Typography.Caption
	measuredLabel := make(map[string]float32, len(entries))
	measuredHint := make(map[string]float32, len(entries))
	h := testkit.New(t, func() {
		c := ui.Current()
		font := ui.Untrack(c.Theme).Font
		for _, e := range entries {
			if lw := c.ShapeText(e.Label, s.Of(s.Font(font), s.FontSize(body), s.FontWeight(s.Semibold)), 0); lw != nil {
				measuredLabel[e.ID] = float32(math.Ceil(float64(lw.Width)))
			}
			if sw := c.ShapeText(e.Shortcut.Hint, s.Of(s.Font(font), s.FontSize(caption)), 0); sw != nil {
				measuredHint[e.ID] = float32(math.Ceil(float64(sw.Width)))
			}
		}
		toolbar.Toolbar(nil, groups, toolbar.Options{Width: 480, OnAction: func(string) {}})
	}, testkit.WithSize(800, 320), testkit.WithAppearanceOptions(opt), testkit.WithReduceMotion(true))
	tt := h.Tester
	mustClick(t, tt, "H1")
	const (
		rowPadX      float32 = 20
		itemGap      float32 = 10
		leadingIcon  float32 = theme.IconDefault
		trailingMark float32 = 16
	)
	for _, e := range entries {
		row := mustAccess(t, tt, ui.RoleMenuItemRadio, e.Label).Bounds
		need := rowPadX + leadingIcon + itemGap + measuredLabel[e.ID] + itemGap + measuredHint[e.ID] + itemGap + trailingMark
		if row.W+0.5 < need {
			t.Errorf("entry %q (%s): row width %.1f < required %.1f (label=%.1f hint=%.1f)", e.ID, e.Label, row.W, need, measuredLabel[e.ID], measuredHint[e.ID])
		}
	}
}

func TestToolbarStateCloseDismissesMountedInlineMenu(t *testing.T) {
	var state toolbar.State
	var called string
	groups := []toolbar.Group{{Items: []toolbar.Item{{
		ID: "heading", Label: "Heading", Icon: icons.Heading1(),
		Children: []menu.MenuGroup{{Items: []menu.Entry{
			{ID: "h1", Label: "Heading 1"},
			{ID: "h2", Label: "Heading 2"},
		}}},
	}}}}
	h := testkit.New(t, func() {
		toolbar.Toolbar(&state, groups, toolbar.Options{
			Width:    420,
			OnAction: func(id string) { called = id },
		})
	}, testkit.WithSize(640, 260), testkit.WithReduceMotion(true))
	tt := h.Tester

	mustClick(t, tt, "Heading")
	mustAccess(t, tt, ui.RoleMenu, "Heading")

	state.Dismiss()
	tt.Frame()
	if _, open := tt.AccessByRole(ui.RoleMenu, "Heading"); open {
		t.Fatal("toolbar.State.Close() left mounted inline dropdown menu open")
	}
	if trig := mustAccess(t, tt, ui.RoleMenuButton, "Heading"); trig.Disabled {
		t.Fatal("toolbar trigger unexpectedly disabled after State.Close()")
	}

	// Reopening and invoking an item works cleanly after State.Close().
	mustClick(t, tt, "Heading")
	mustClick(t, tt, "Heading 2")
	if called != "h2" {
		t.Fatalf("after reopen called = %q, want %q", called, "h2")
	}
}

func TestInlineSubmenuIconWithCheckedWidth(t *testing.T) {
	checked := ui.NewSignal(true)
	measure := func(entry menu.Entry) float32 {
		groups := []toolbar.Group{{Items: []toolbar.Item{{
			ID: "view", Label: "View",
			Children: []menu.MenuGroup{{Items: []menu.Entry{entry}}},
		}}}}
		h := testkit.New(t, func() {
			toolbar.Toolbar(nil, groups, toolbar.Options{
				Width:    480,
				OnAction: func(string) {},
			})
		}, testkit.WithSize(720, 260), testkit.WithReduceMotion(true))
		mustClick(t, h.Tester, "View")
		return mustAccess(t, h.Tester, ui.RoleMenu, "View").Bounds.W
	}

	shortcut := &menu.MenuShortcut{Hint: "Ctrl+G", Modifiers: ui.Ctrl, Key: ui.KeyG}
	iconOnly := measure(menu.Entry{ID: "grid", Label: "Grid view", Icon: icons.LayoutGrid(), Shortcut: shortcut})
	iconChecked := measure(menu.Entry{ID: "grid", Label: "Grid view", Icon: icons.LayoutGrid(), Checked: checked, Shortcut: shortcut})
	if iconOnly <= 180 || iconOnly >= 340 {
		// Use a slightly longer label only if clamped to min/max width.
		iconOnly = measure(menu.Entry{ID: "grid", Label: "Show grid lines", Icon: icons.LayoutGrid(), Shortcut: shortcut})
		iconChecked = measure(menu.Entry{ID: "grid", Label: "Show grid lines", Icon: icons.LayoutGrid(), Checked: checked, Shortcut: shortcut})
	}
	if iconOnly >= 340 {
		t.Fatalf("icon-only test row unexpectedly clamped to max auto width: %.1f", iconOnly)
	}
	if iconChecked != iconOnly {
		t.Fatalf("Icon+Checked menu width %.1f != Icon-only width %.1f (extra trailing mark reserved)", iconChecked, iconOnly)
	}

	avatar := &badge.AvatarItem{Monogram: "AV", Presence: badge.PresenceOnline}
	avatarOnly := measure(menu.Entry{ID: "acct", Label: "Owner", Avatar: avatar, Shortcut: shortcut})
	avatarChecked := measure(menu.Entry{ID: "acct", Label: "Owner", Avatar: avatar, Checked: checked, Shortcut: shortcut})
	if avatarOnly >= 340 {
		t.Fatalf("avatar-only test row unexpectedly clamped to max auto width: %.1f", avatarOnly)
	}
	if avatarChecked <= avatarOnly {
		t.Fatalf("Avatar+Checked menu width %.1f should exceed Avatar-only width %.1f for trailing check mark", avatarChecked, avatarOnly)
	}
}

func TestInlineSubmenuHiddenBadgesTakeNoSpace(t *testing.T) {
	render := func(hidden bool) []byte {
		e := menu.Entry{ID: "workspace", Label: "Workspace changes", Checked: ui.NewSignal(false)}
		if hidden {
			e.Badge = &badge.Item{Text: "New", Invisible: true}
			e.IconBadge = &badge.Item{Dot: true, Invisible: true}
		}
		groups := []toolbar.Group{{Items: []toolbar.Item{{
			ID: "view", Label: "View", Children: []menu.MenuGroup{{Items: []menu.Entry{e}}},
		}}}}
		h := testkit.New(t, func() { toolbar.Toolbar(nil, groups, toolbar.Options{Width: 480, OnAction: func(string) {}}) }, testkit.WithSize(720, 260), testkit.WithReduceMotion(true))
		mustClick(t, h.Tester, "View")
		panel := mustAccess(t, h.Tester, ui.RoleMenu, "View").Bounds
		return testkit.CropRGBA(h.Image(), panel).Pix
	}
	if !bytes.Equal(render(false), render(true)) {
		t.Fatal("invisible badges changed the submenu layout")
	}
}

func TestToolbarSubmenuSearchAcrossLayouts(t *testing.T) {
	for _, width := range []float32{420, 36} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			checked := ui.NewSignal(false)
			children := []menu.MenuGroup{{Items: []menu.Entry{{
				ID: "find", Label: "Find", SearchPlaceholder: "Search options",
				Children: []menu.MenuGroup{{Items: []menu.Entry{
					{Label: "Other"},
					{Label: "Branch", Children: []menu.MenuGroup{{Items: []menu.Entry{
						{Label: "Match", Control: menu.ControlCheckbox, Checked: checked},
					}}}},
				}}},
			}}}}
			groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: children}}}}
			tt, _, calls := openUpdatingMenu(t, groups, width)
			if width == 36 {
				tt.Key(0, ui.KeyRight)
			}
			tt.Key(0, ui.KeyRight)
			tt.Type("Match")
			if tt.HasText("Other") {
				t.Fatal("search did not filter the submenu")
			}
			mustClick(t, tt, "Match")
			if !checked.Peek() || len(*calls) != 1 || (*calls)[0] != "" || !tt.HasText("Match") {
				t.Fatalf("anonymous search result checked=%t actions=%q", checked.Peek(), *calls)
			}
		})
	}
}

func TestToolbarSubmenuSkipsEmptyHeadingWidth(t *testing.T) {
	for _, width := range []float32{420, 36} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			children := []menu.MenuGroup{{Items: []menu.Entry{{Label: "Run"}}}, {}}
			groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: children}}}}
			tt, update, _ := openUpdatingMenu(t, groups, width)
			if width == 36 {
				tt.Key(0, ui.KeyRight)
			}
			panel := func() float32 { return mustAccess(t, tt, ui.RoleMenu, "Tools").Bounds.W }
			want := panel()
			children[1].ActionLabel = strings.Repeat("Reset", 16)
			children[1].OnAction = func() {}
			update()
			if got := panel(); got != want {
				t.Fatalf("empty group widened menu from %g to %g", want, got)
			}
		})
	}
}

func TestToolbarSubmenuPressReplacement(t *testing.T) {
	for _, width := range []float32{420, 36} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			reset := 0
			children := []menu.MenuGroup{{ActionLabel: "Reset", OnAction: func() { reset++ }, Items: []menu.Entry{{Label: "First", KeepOpen: true}}}}
			groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: children}}}}
			tt, update, calls := openUpdatingMenu(t, groups, width)
			if width == 36 {
				tt.Key(0, ui.KeyRight)
			}
			p := mustAccess(t, tt, ui.RoleMenuItem, "Reset").Bounds.Center()
			tt.Press(p, 0)
			children[0].ActionLabel = "Clear"
			update()
			tt.Release(p)
			if reset != 0 {
				t.Error("replacement heading action ran")
			}
			p = mustAccess(t, tt, ui.RoleMenuItem, "First").Bounds.Center()
			tt.Press(p, 0)
			children[0].Items[0].Label = "Second"
			update()
			tt.Release(p)
			if len(*calls) > 0 {
				t.Error("replacement anonymous entry ran")
			}
		})
	}
}

func BenchmarkToolbarFoldedSubmenu(b *testing.B) {
	children := []menu.MenuGroup{{Label: "Options", Items: []menu.Entry{
		{ID: "sync", Label: "Sync", Checked: ui.NewSignal(false), Control: menu.ControlSwitch, Value: "Today"},
		{ID: "show", Label: "Show", Checked: ui.NewSignal(true), Control: menu.ControlVisibility},
		{ID: "pin", Label: "Pin", Checked: ui.NewSignal(true), Control: menu.ControlCheckbox},
	}}}
	groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: children}}}}
	h := testkit.New(b, func() {
		toolbar.Toolbar(nil, groups, toolbar.Options{Width: 36})
	}, testkit.WithSize(850, 450), testkit.WithReduceMotion(true))
	tt := h.Tester
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	b.ReportAllocs()
	for b.Loop() {
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyLeft)
	}
}

func TestToolbarSubmenuReorderBeforeOpen(t *testing.T) {
	for _, width := range []float32{420, 36} {
		for _, withFlag := range []bool{true, false} {
			t.Run(fmt.Sprintf("%g/withFlag=%t", width, withFlag), func(t *testing.T) {
				a, b := ui.NewSignal(false), ui.NewSignal(false)
				branch := func(label string, sig *ui.Signal[bool]) menu.Entry {
					return menu.Entry{ID: label, Label: label, Children: []menu.MenuGroup{{ID: "nested", Items: []menu.Entry{{ID: "leaf", Label: label + " option", Checked: sig}}}}}
				}
				items := []menu.Entry{branch("First", a), branch("Other", b)}
				if withFlag {
					items = append(items, menu.Entry{ID: "flag", Label: "Flag", Checked: ui.NewSignal(false)})
				}
				groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: []menu.MenuGroup{{Items: items}}}}}}
				tt, _, calls := openUpdatingMenu(t, groups, width)
				if width == 36 {
					tt.Key(0, ui.KeyRight)
				}
				items[0], items[1] = items[1], items[0]
				tt.Key(0, ui.KeyRight)
				if tt.HasText("Other option") {
					t.Fatal("wrong branch opened")
				}
				mustClick(t, tt, "First option")
				if !a.Peek() || b.Peek() || len(*calls) != 1 || (*calls)[0] != "leaf" {
					t.Fatalf("first=%v other=%v actions=%q", a.Peek(), b.Peek(), *calls)
				}
			})
		}
	}
}

func TestToolbarClonedRootSubmenuDoesNotPinReplacedChildTree(t *testing.T) {
	type heldTreePayload struct {
		id  int
		buf [4096]byte
	}
	sigB := ui.NewSignal(false)
	items := []menu.Entry{
		{ID: "first", Label: "First"},
		{ID: "other", Label: "Other", Children: []menu.MenuGroup{{ID: "o", Items: []menu.Entry{{ID: "o-leaf", Label: "Other leaf"}}}}},
		{ID: "empty", Label: "Empty"},
	}
	var weakOld, weakEmpty weak.Pointer[heldTreePayload]
	func() {
		payload := &heldTreePayload{id: 1}
		weakOld = weak.Make(payload)
		empty := &heldTreePayload{id: 2}
		weakEmpty = weak.Make(empty)
		items[2].Children = []menu.MenuGroup{{OnAction: func() { _ = empty.id }}}[:0]
		items[0].Children = []menu.MenuGroup{{
			ID:          "old-tree",
			ActionLabel: "Old",
			OnAction:    func() { _ = payload.id },
			Items:       []menu.Entry{{ID: "old-leaf", Label: "Old leaf"}},
		}}
	}()
	groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: []menu.MenuGroup{{Items: items}}}}}}
	tt, _, calls := openUpdatingMenu(t, groups, 420)
	if !tt.HasText("First") {
		t.Fatal("root branch submenu did not open")
	}

	// Replace First.Children in place while the cloned root popup stays open.
	items[2].Children = nil
	items[0].Children = []menu.MenuGroup{{
		ID:    "new-tree",
		Items: []menu.Entry{{ID: "fresh-leaf", Label: "Fresh leaf", Checked: sigB}},
	}}
	for range 8 {
		runtime.GC()
		if weakOld.Value() == nil && weakEmpty.Value() == nil {
			break
		}
	}
	leaked := weakOld.Value() != nil || weakEmpty.Value() != nil
	runtime.KeepAlive(tt)
	runtime.KeepAlive(groups)
	if leaked {
		t.Fatal("cloned root submenu pinned replaced initial child subtree")
	}

	tt.Key(0, ui.KeyRight)
	if tt.HasText("Old leaf") || !tt.HasText("Fresh leaf") {
		t.Fatalf("expected Fresh leaf after in-place replacement, got texts=%q", tt.Texts())
	}
	mustClick(t, tt, "Fresh leaf")
	if !sigB.Peek() || len(*calls) != 1 || (*calls)[0] != "fresh-leaf" {
		t.Fatalf("fresh leaf dispatch failed: checked=%v calls=%q", sigB.Peek(), *calls)
	}
}

func TestToolbarSubmenuReplacedBinding(t *testing.T) {
	for _, width := range []float32{420, 36} {
		for _, publish := range []bool{false, true} {
			t.Run(fmt.Sprintf("%g/publish=%t", width, publish), func(t *testing.T) {
				old, next := ui.NewSignal(false), ui.NewSignal(false)
				items := []menu.Entry{{ID: "flag", Label: "Flag", Checked: old, KeepOpen: true}, {ID: "plain", Label: "Plain", KeepOpen: true}}
				groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: []menu.MenuGroup{{Items: items}}}}}}
				tt, update, calls := openUpdatingMenu(t, groups, width)
				if width == 36 {
					tt.Key(0, ui.KeyRight)
				}
				for i, role := range []ui.AccessRole{ui.RoleMenuItemCheckBox, ui.RoleMenuItem} {
					p := mustAccess(t, tt, role, items[i].Label).Bounds.Center()
					tt.Press(p, 0)
					items[i].Checked = next
					if publish {
						update()
					}
					tt.Release(p)
					if old.Peek() || next.Peek() || len(*calls) > 0 {
						t.Errorf("binding change activated %s", items[i].Label)
					}
				}
			})
		}
	}
}

func TestToolbarSubmenuSwitchAvatar(t *testing.T) {
	for _, width := range []float32{420, 36} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			checked := ui.NewSignal(false)
			items := []menu.Entry{{ID: "sync", Label: "Sync", Avatar: &badge.AvatarItem{Monogram: "AV"}, Control: menu.ControlSwitch, Checked: checked, IconBadge: &badge.Item{Dot: true}}}
			groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: []menu.MenuGroup{{Items: items}}}}}}
			tt, update, _ := openUpdatingMenu(t, groups, width)
			if width == 36 {
				tt.Key(0, ui.KeyRight)
			}
			if !tt.HasText("AV") {
				t.Error("missing avatar")
			}
			before := bytes.Clone(tt.Image().Pix)
			items[0].IconBadge = nil
			update()
			if bytes.Equal(tt.Image().Pix, before) {
				t.Error("missing icon badge")
			}
		})
	}
}

func TestToolbarPlainSubmenuNewBinding(t *testing.T) {
	items := []menu.Entry{{ID: "plain", Label: "Plain"}}
	groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: []menu.MenuGroup{{Items: items}}}}}}
	tt, _, calls := openUpdatingMenu(t, groups, 420)
	p := mustAccess(t, tt, ui.RoleMenuItem, "Plain").Bounds.Center()
	tt.Press(p, 0)
	next := ui.NewSignal(false)
	items[0].Checked = next
	tt.Release(p)
	if next.Peek() || len(*calls) > 0 {
		t.Error("plain action acquired a binding during press")
	}
}

func TestToolbarSubmenuHighlightAndCheckWidth(t *testing.T) {
	for _, width := range []float32{420, 36} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			checked := ui.NewSignal(false)
			highlight := &menu.MenuHighlight{Background: theme.TokensFor(theme.Theme(false)).Status.Info.Text}
			items := []menu.Entry{{ID: "grid", Label: "Show workspace grid", Icon: icons.LayoutGrid(), Checked: checked, Active: true, Highlight: highlight, Value: "Today", KeepOpen: true}}
			groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: []menu.MenuGroup{{Items: items}}}}}}
			tt, update, _ := openUpdatingMenu(t, groups, width)
			if width == 36 {
				tt.Key(0, ui.KeyRight)
			}
			before := bytes.Clone(tt.Image().Pix)
			items[0].Active = false
			update()
			if !bytes.Equal(tt.Image().Pix, before) {
				t.Error("active ink overrode custom highlight")
			}
			labelWidth := func() float32 {
				r, ok := tt.Find("Show workspace grid")
				if !ok {
					t.Fatal("missing label")
				}
				return r.W
			}
			w := labelWidth()
			checked.Set(true)
			tt.Frame()
			if got := labelWidth(); got != w {
				t.Errorf("checking icon row changed width from %g to %g", w, got)
			}
		})
	}
}

func TestToolbarAnonymousBranchBeforeOpen(t *testing.T) {
	for _, width := range []float32{420, 36} {
		for _, change := range []string{"replace", "reorder", "ambiguous"} {
			t.Run(fmt.Sprintf("%g/%s", width, change), func(t *testing.T) {
				first, other := ui.NewSignal(false), ui.NewSignal(false)
				branch := func(label string, sig *ui.Signal[bool]) menu.Entry {
					return menu.Entry{Label: label, Children: []menu.MenuGroup{{Items: []menu.Entry{
						{ID: "leaf", Label: label + " option", Checked: sig},
					}}}}
				}
				items := []menu.Entry{branch("First", first), branch("Other", other), branch("Last", other)}
				groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: []menu.MenuGroup{{Items: items}}}}}}
				tt, _, calls := openUpdatingMenu(t, groups, width)
				if width == 36 {
					tt.Key(0, ui.KeyRight)
				}
				switch change {
				case "replace":
					items[0] = branch("Other", other)
				case "reorder":
					items[0], items[1] = items[1], items[0]
				case "ambiguous":
					items[0], items[1] = items[1], items[0]
					items[2] = branch("First", other)
				}
				tt.Key(0, ui.KeyRight)
				if tt.HasText("Other option") || tt.HasText("Last option") {
					t.Fatal("opened a different anonymous branch")
				}
				if change == "reorder" {
					mustClick(t, tt, "First option")
					if !first.Peek() || other.Peek() || len(*calls) != 1 || (*calls)[0] != "leaf" {
						t.Fatalf("first=%v other=%v actions=%q", first.Peek(), other.Peek(), *calls)
					}
				} else if mustAccess(t, tt, ui.RoleMenuItem, "First").Expanded || tt.HasText("First option") || first.Peek() || other.Peek() || len(*calls) != 0 {
					t.Fatal("missing or ambiguous branch stayed actionable")
				}
			})
		}
	}
}

func TestToolbarSubmenuOptionalColumnsStayLive(t *testing.T) {
	for _, width := range []float32{420, 36} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			items := []menu.Entry{{ID: "view", Label: "View", KeepOpen: true}}
			groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: []menu.MenuGroup{{Items: items}}}}}}
			tt, update, calls := openUpdatingMenu(t, groups, width)
			if width == 36 {
				tt.Key(0, ui.KeyRight)
			}
			panelWidth := func() float32 { return mustAccess(t, tt, ui.RoleMenu, "Tools").Bounds.W }
			initial := panelWidth()
			items[0].Value = "Current workspace"
			items[0].Shortcut = &menu.MenuShortcut{Hint: "Ctrl+K"}
			update()
			if !tt.HasText("Current workspace") || !tt.HasText("Ctrl+K") || panelWidth() <= initial {
				t.Fatal("optional columns did not grow the open menu")
			}
			items[0].Value = "Recent"
			items[0].Shortcut = &menu.MenuShortcut{Hint: "Ctrl+J"}
			update()
			if tt.HasText("Current workspace") || !tt.HasText("Recent") || !tt.HasText("Ctrl+J") {
				t.Fatal("retained columns did not refresh")
			}
			items[0].Value, items[0].Shortcut = "", nil
			update()
			if tt.HasText("Recent") || tt.HasText("Ctrl+J") || panelWidth() != initial {
				t.Fatal("removed columns still affected the open menu")
			}
			mustClick(t, tt, "View")
			if len(*calls) != 1 || (*calls)[0] != "view" {
				t.Fatalf("actions=%q", *calls)
			}
		})
	}
}

func TestToolbarSubmenuAddsSearchWhileOpen(t *testing.T) {
	for _, width := range []float32{420, 36} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			items := []menu.Entry{{ID: "find", Label: "Find", Children: []menu.MenuGroup{{Items: []menu.Entry{
				{ID: "one", Label: "First"}, {ID: "two", Label: "Second"},
			}}}}}
			groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: []menu.MenuGroup{{Items: items}}}}}}
			tt, update, _ := openUpdatingMenu(t, groups, width)
			if width == 36 {
				tt.Key(0, ui.KeyRight)
			}
			tt.Key(0, ui.KeyRight)
			for _, action := range []string{"click", "Ctrl+F", "/"} {
				items[0].SearchPlaceholder = "Filter entries"
				update()
				if tt.Focused("Filter entries") {
					t.Fatal("adding search unexpectedly took focus")
				}
				switch action {
				case "click":
					if !tt.Focused("First") {
						t.Fatal("adding search moved focus off the first item")
					}
					mustClick(t, tt, "Filter entries")
				case "Ctrl+F":
					tt.Key(ui.Ctrl, ui.KeyF)
				case "/":
					tt.Key(0, ui.KeySlash)
				}
				if !tt.Focused("Filter entries") {
					t.Fatalf("%s did not focus dynamically added search", action)
				}
				tt.Type("Second")
				if tt.HasText("First") || !tt.HasText("Second") {
					t.Fatalf("dynamic search focused=%v, texts=%v", tt.Focused("Filter entries"), tt.Texts())
				}
				items[0].SearchPlaceholder = ""
				update()
				if !tt.HasText("First") || !tt.HasText("Second") {
					t.Fatal("removed search retained its filter")
				}
			}
		})
	}
}

func TestToolbarSearchMeasuresDescendants(t *testing.T) {
	width := func(label, prefix string) float32 {
		results := []menu.MenuGroup{{Items: []menu.Entry{{ID: "result", Label: label, Prefix: prefix}}}}
		mixed := []menu.MenuGroup{{Items: []menu.Entry{{Label: "Other"}, {Label: "Group", Children: results}}}}
		find := menu.Entry{Label: "Find", SearchPlaceholder: "Filter", Children: mixed}
		children := []menu.MenuGroup{{Items: []menu.Entry{find}}}
		groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: children}}}}
		tt, _, calls := openUpdatingMenu(t, groups, 420)
		tt.Key(0, ui.KeyRight)
		w := mustAccess(t, tt, ui.RoleMenuItem, "Other").Bounds.W
		tt.Type("Match")
		mustClick(t, tt, label)
		if len(*calls) != 1 || (*calls)[0] != "result" {
			t.Fatalf("search dispatched %q", *calls)
		}
		return w
	}
	short := width("Match", "")
	long := width("Match a much longer command with several words", "Commands")
	if long <= short {
		t.Fatalf("search width short=%g long=%g", short, long)
	}
}

func TestToolbarSubmenuRepeatAfterRebind(t *testing.T) {
	old, next := ui.NewSignal(false), ui.NewSignal(false)
	items := []menu.Entry{{ID: "flag", Label: "Flag", Checked: old, KeepOpen: true}}
	groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: []menu.MenuGroup{{Items: items}}}}}}
	tt, update, calls := openUpdatingMenu(t, groups, 420)
	tt.Key(0, ui.KeyHome)
	tt.KeyPress(0, ui.KeyEnter)
	if !old.Peek() {
		t.Fatal("initial Enter failed")
	}
	items[0].Checked = next
	update()
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.KeyRelease(0, ui.KeyEnter)
	if next.Peek() || len(*calls) != 1 {
		t.Fatalf("replacement activated, calls=%v", *calls)
	}
	tt.Key(0, ui.KeyEnter)
	if !next.Peek() {
		t.Fatal("fresh Enter failed")
	}
}

func BenchmarkToolbarLargeSubmenuOpen(b *testing.B) {
	for _, count := range []int{100, 500, 1000} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			entries := make([]menu.Entry, count)
			for i := range entries {
				label := fmt.Sprintf("Action %d", i)
				entries[i] = menu.Entry{ID: label, Label: label}
			}
			groups := []toolbar.Group{{Items: []toolbar.Item{{ID: "tools", Label: "Tools", Children: []menu.MenuGroup{{Items: entries}}}}}}
			h := testkit.New(b, func() {
				toolbar.Toolbar(nil, groups, toolbar.Options{Width: 36, OnAction: func(string) {}})
			}, testkit.WithSize(850, 450), testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyEnter)
			b.ReportAllocs()
			for b.Loop() {
				h.Key(0, ui.KeyRight)
				h.Key(0, ui.KeyLeft)
			}
		})
	}
}

func TestPointerReleaseKeepsKeyboardSubmenu(t *testing.T) {
	groups := []toolbar.Group{{Items: []toolbar.Item{{Label: "Tools", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "task", Label: "Task"}}}}}}}}
	h := testkit.New(t, func() { toolbar.Toolbar(nil, groups, toolbar.Options{Width: 36, OnAction: func(string) {}}) }, testkit.WithSize(600, 350), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyEnter)
	p := h.MustAccessByRole(ui.RoleMenuItem, "Tools").Bounds.Center()
	h.Press(p, 0)
	h.Key(0, ui.KeyRight)
	if !h.Focused("Task") {
		t.Fatal("keyboard did not open submenu")
	}
	h.Release(p)
	if !h.Focused("Task") {
		t.Fatal("release dismissed keyboard submenu")
	}
}
