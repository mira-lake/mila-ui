package toolbar_test

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestInlineSubmenuWidthUsesBodySize(t *testing.T) {
	const label = "Workspace changes"
	groups := []toolbar.Group{{Items: []toolbar.Item{{
		ID: "review", Label: "Review",
		Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "changes", Label: label}}}},
	}}}}
	app := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: 15}})
	body := app.Tokens().Typography.Body
	var toolbarSize, labelWidth float32
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		labelWidth, _ = c.MeasureText(0, ui.Span{Text: label, Font: c.Theme().Font, Size: body, Weight: 600})
		toolbar.Toolbar(c, nil, groups, toolbar.Options{Width: 480, FontSize: toolbarSize, ReduceMotion: true})
	}, 800, 260)
	mustClick(t, tt, "Review")
	reference := mustAccess(t, tt, ui.RoleMenu, "Review").Bounds.W
	for _, size := range []float32{app.Tokens().Typography.Caption, body + 8} {
		toolbarSize = size
		tt.Frame()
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
	var scroll ui.ScrollState
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Scroll(c).Size(320, 100).TrackScroll(&scroll).Children(func() {
			toolbar.Toolbar(c, nil, []toolbar.Group{{Items: []toolbar.Item{
				{ID: "run", Label: "Run", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "job", Label: "Job"}}}}},
			}}}, toolbar.Options{Width: 250, ReduceMotion: true})
			ui.Box(c).Height(400).Shrink(0)
		})
	}, 440, 300)
	mustClick(t, tt, "Run")
	scroll.Y = 12
	tt.Frame()
	mustAccess(t, tt, ui.RoleMenuItem, "Job")
	scroll.Y = 100
	tt.Frame()
	tt.Advance(time.Second)
	if _, open := tt.AccessByRole(ui.RoleMenu, "Run"); open {
		t.Fatal("scrolled-away trigger retained its popup")
	}
	before := builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("dismissed popup requested more frames")
	}
	scroll.Y = 0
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
			checked, disabled, calls := false, false, 0
			children := []menu.MenuGroup{{Items: []menu.Entry{
				{ID: "plain", Label: "Command"},
				{ID: "grid", Label: "Grid", Checked: &checked},
			}}}
			if tc.nested {
				children = []menu.MenuGroup{{Items: []menu.Entry{{ID: "display", Label: "Display", Children: children}}}}
			}
			tt := ui.NewTester(func(c *ui.Context) {
				parent := ui.Column(c)
				parent.Children(func() {
					o := toolbar.Options{Width: 250, ReduceMotion: true}
					if tc.withAction {
						o.OnAction = func(id string) {
							if id != "grid" || !checked {
								t.Errorf("dispatch %q with checked=%t", id, checked)
							}
							calls++
						}
					}
					toolbar.Toolbar(c, nil, []toolbar.Group{{Items: []toolbar.Item{{ID: "view", Label: "View", Children: children}}}}, o)
				})
				parent.Disabled(disabled)
			}, 500, 240)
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
			x, y := r.X+r.W/2, r.Y+r.H/2
			tt.Press(x, y)
			disabled = true
			tt.Release(x, y)
			tt.Frame()
			if _, open := tt.AccessByRole(ui.RoleMenu, "View"); open || checked || calls != 0 {
				t.Fatalf("disabled release: open=%t checked=%t calls=%d", open, checked, calls)
			}
			disabled = false
			tt.Frame()
			open()
			mustClick(t, tt, "Grid")
			wantCalls := 0
			if tc.withAction {
				wantCalls = 1
			}
			if !checked || calls != wantCalls {
				t.Fatalf("fresh activation: checked=%t calls=%d, want true and %d", checked, calls, wantCalls)
			}
		})
	}
}

func TestAnonymousInlineMenusRetainSeparateOpenState(t *testing.T) {
	var called string
	tt := ui.NewTester(func(c *ui.Context) {
		items := []toolbar.Item{
			{Label: "Export", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "pdf", Label: "PDF"}}}}},
			{Label: "Import", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "text", Label: "Text file"}}}}},
		}
		toolbar.Toolbar(c, nil, []toolbar.Group{{Items: items}}, toolbar.Options{
			Width: 350, ReduceMotion: true, OnAction: func(id string) { called = id },
		})
	}, 440, 300)
	for _, pair := range [][2]string{{"Import", "Text file"}, {"Export", "PDF"}} {
		mustClick(t, tt, pair[0])
		tt.Frame()
		tt.Advance(time.Second)
		mustAccess(t, tt, ui.RoleMenuItem, pair[1])
		if tt.FramePending() {
			t.Fatal("open menu did not settle")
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
			var first, second, nested bool
			var calls []string
			literal := "\x000:" + id
			items := []menu.Entry{
				{ID: id, Label: "Run sync"},
				{ID: id, Label: "Auto sync", Checked: &first},
				{ID: id, Label: "Sync files", Checked: &second},
				{ID: literal, Label: "Literal command"},
				{ID: "advanced", Label: "Advanced", Children: []menu.MenuGroup{{Items: []menu.Entry{
					{ID: id, Label: "Sync folders", Checked: &nested},
				}}}},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				toolbar.Toolbar(c, nil, []toolbar.Group{{Items: []toolbar.Item{{
					ID: "tools", Label: "Tools", Children: []menu.MenuGroup{{Items: items}},
				}}}}, toolbar.Options{Width: 280, OnAction: func(id string) { calls = append(calls, id) }})
			}, 500, 300)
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
				if first != tc.first || second != tc.second || len(calls) != 1 || calls[0] != tc.wantID {
					t.Fatalf("%s: bindings (%t, %t), dispatch %q", tc.label, first, second, calls)
				}
				calls = calls[:0]
			}
			mustClick(t, tt, "Tools")
			tt.Key(0, ui.KeyEnd)
			tt.Key(0, ui.KeyRight)
			mustClick(t, tt, "Sync folders")
			if !first || !second || !nested || len(calls) != 1 || calls[0] != id {
				t.Fatalf("nested action: bindings (%t, %t, %t), dispatch %q", first, second, nested, calls)
			}
		})
	}
}

func TestInlineMenuKeysAcrossFolding(t *testing.T) {
	for _, tc := range []struct{ name, id string }{{"anonymous", ""}, {"repeated ID", "files"}} {
		t.Run(tc.name, func(t *testing.T) {
			width := float32(620)
			items := []toolbar.Item{
				{ID: tc.id, Label: "Export documents", Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "pdf", Label: "PDF"}}}}},
				{ID: tc.id, Label: "Import", Pinned: true, Children: []menu.MenuGroup{{Items: []menu.Entry{{ID: "text", Label: "Text file"}}}}},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				toolbar.Toolbar(c, nil, []toolbar.Group{{Items: items}}, toolbar.Options{Width: width, MoreLabel: "More", ReduceMotion: true})
			}, 720, 300)
			mustClick(t, tt, "Export documents")
			mustAccess(t, tt, ui.RoleMenuItem, "PDF")
			width = 160
			tt.Frame()
			mustAccess(t, tt, ui.RoleMenuButton, "More")
			if _, ok := tt.AccessByRole(ui.RoleMenu, "Import"); ok {
				t.Fatal("pinned trigger adopted the folded trigger's popup")
			}
			mustClick(t, tt, "Import")
			mustAccess(t, tt, ui.RoleMenuItem, "Text file")
			width = 620
			tt.Frame()
			mustAccess(t, tt, ui.RoleMenuItem, "Text file")
			width = 40
			tt.Frame()
			if !tt.Focused("More") {
				t.Fatal("folding the remaining trigger did not return focus to More")
			}
		})
	}
}

func TestOverflowMenuGapAfterFlip(t *testing.T) {
	bottom := false
	tt := ui.NewTester(func(c *ui.Context) {
		parent := ui.Column(c).Fill().Padding(20)
		if bottom {
			parent.Justify(ui.End)
		}
		parent.Children(func() {
			toolbar.Toolbar(c, nil, []toolbar.Group{{Items: []toolbar.Item{{ID: "run", Label: "Run checks"}}}},
				toolbar.Options{Width: 35, MoreLabel: "More", ReduceMotion: true})
		})
	}, 440, 280)
	mustClick(t, tt, "More")
	for _, bottom = range []bool{false, true, true, false} {
		tt.Frame()
		trigger := mustAccess(t, tt, ui.RoleMenuButton, "More").Bounds
		panel := mustAccess(t, tt, ui.RoleMenu, "More").Bounds
		gap := panel.Y - trigger.Y - trigger.H
		if bottom {
			gap = trigger.Y - panel.Y - panel.H
		}
		if math.Abs(float64(gap-4)) > .1 {
			t.Fatalf("bottom=%t: gap=%g, trigger=%v panel=%v", bottom, gap, trigger, panel)
		}
	}
}

func TestOverflowSubmenuKeepsRichEntry(t *testing.T) {
	entry := menu.Entry{ID: "editor", Label: "Editor", Prefix: "E", Description: "Ready", InlineDescription: true,
		Avatar:       &badge.PresenceAvatarOptions{Monogram: "AV", Presence: badge.PresenceOnline, StatusLabel: "Connected"},
		TrailingIcon: icons.Download(), Highlight: &menu.MenuHighlight{Background: ui.Hex("#133457"), Text: ui.Hex("#ffffff")},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		toolbar.Toolbar(c, nil, []toolbar.Group{{Items: []toolbar.Item{{ID: "target", Label: "Switch target",
			Children: []menu.MenuGroup{{Items: []menu.Entry{entry}}},
		}}}}, toolbar.Options{Width: 36, MenuWidth: 280, MoreLabel: "More", ReduceMotion: true, OnAction: func(string) {}})
	}, 720, 360)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyRight)
	row := mustAccess(t, tt, ui.RoleMenuItem, "Editor")
	if !tt.HasText("E") || !tt.HasText("AV") || !strings.Contains(row.Description, "Connected") || !strings.Contains(row.Description, "Ready") {
		t.Fatalf("missing submenu content: description=%q, texts=%q", row.Description, tt.Texts())
	}
	pix := bytes.Clone(tt.Image().Pix)
	entry.TrailingIcon = icons.Play()
	tt.Frame()
	if bytes.Equal(pix, tt.Image().Pix) {
		t.Fatal("trailing icon did not change")
	}
	pix = bytes.Clone(tt.Image().Pix)
	entry.Highlight = nil
	tt.Frame()
	if bytes.Equal(pix, tt.Image().Pix) {
		t.Fatal("highlight did not change on the keyboard-selected row")
	}
	checked := true
	entry.Checked = &checked
	tt.Frame()
	pix = bytes.Clone(tt.Image().Pix)
	entry.Highlight = &menu.MenuHighlight{}
	tt.Frame()
	if !bytes.Equal(pix, tt.Image().Pix) {
		t.Fatal("an empty highlight changed the selected check mark")
	}
	row = mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Editor")
	entry.InlineDescription = false
	tt.Frame()
	if stacked := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Editor"); stacked.Bounds.H <= row.Bounds.H {
		t.Fatalf("inline and stacked descriptions have heights %g and %g", row.Bounds.H, stacked.Bounds.H)
	}
}

func TestInlineMenuSearchDrillDownRespectsSubmenuSourceGuardAndDuplicateIDs(t *testing.T) {
	coreChecked := false
	firstDup, secondDup := false, false
	disabled := false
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
								{ID: "core", Label: "core-sdk", Checked: &coreChecked, Control: menu.MenuControlCheckbox},
							},
						}},
					},
					{
						ID:    "group-a",
						Label: "Alpha",
						Children: []menu.MenuGroup{{
							ID: "a-opts",
							Items: []menu.Entry{
								{ID: "dup", Label: "dup-alpha", Checked: &firstDup, Control: menu.MenuControlCheckbox},
							},
						}},
					},
					{
						ID:    "group-b",
						Label: "Beta",
						Children: []menu.MenuGroup{{
							ID: "b-opts",
							Items: []menu.Entry{
								{ID: "dup", Label: "dup-beta", Checked: &secondDup, Control: menu.MenuControlCheckbox},
							},
						}},
					},
				},
			}},
		}},
	}}

	tt := ui.NewTesterWith(func(c *ui.Context) {
		parent := ui.Column(c)
		parent.Children(func() {
			toolbar.Toolbar(c, nil, []toolbar.Group{{
				Items: []toolbar.Item{{ID: "view", Label: "View", Children: children}},
			}}, toolbar.Options{
				Width: 260, ReduceMotion: true,
				OnAction: func(id string) { actions = append(actions, id) },
			})
		})
		parent.Disabled(disabled)
	}, 720, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	// 1. Open View -> hover Filter -> search "dup" -> toggle second duplicate-ID item only.
	mustClick(t, tt, "View")
	filterItem := mustAccess(t, tt, ui.RoleMenuItem, "Filter")
	tt.Move(filterItem.Bounds.X+filterItem.Bounds.W/2, filterItem.Bounds.Y+filterItem.Bounds.H/2)
	tt.Advance(250 * time.Millisecond)
	tt.Type("dup")
	dupBeta := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "dup-beta")
	tt.ClickAt(dupBeta.Bounds.X+dupBeta.Bounds.W/2, dupBeta.Bounds.Y+dupBeta.Bounds.H/2)
	tt.Frame()
	if firstDup || !secondDup || len(actions) != 1 || actions[0] != "dup" {
		t.Fatalf("duplicate-ID drill-down toggle hit wrong binding: first=%v second=%v actions=%v", firstDup, secondDup, actions)
	}

	// 2. Refocus search input via '/', clear "dup" with Escape, search "core", then disable
	//    the toolbar ancestor before activating promoted core-sdk: SubmenuSource display copy
	//    must prevent mutating coreChecked and block OnAction.
	tt.Key(0, ui.KeySlash)
	tt.Key(0, ui.KeyEscape)
	tt.Type("core")
	coreItem := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "core-sdk")
	disabled = true
	tt.ClickAt(coreItem.Bounds.X+coreItem.Bounds.W/2, coreItem.Bounds.Y+coreItem.Bounds.H/2)
	tt.Frame()
	if coreChecked || len(actions) != 1 {
		t.Fatalf("promoted leaf bypassed SubmenuSource host guard when ancestor disabled: coreChecked=%v actions=%v", coreChecked, actions)
	}
}
