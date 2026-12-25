package sidebar_test

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestNavRailDuplicateItemIDsRenderDistinctButtons(t *testing.T) {
	firstClicks, secondClicks := 0, 0
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(320), s.Height(320)).Children(func() {
			sidebar.NavRail([]sidebar.NavRailItem{
				{ID: "dup", Label: "First", Icon: icons.Home(), OnClick: func() { firstClicks++ }},
				{ID: "dup", Label: "Second", Icon: icons.ListChecks(), OnClick: func() { secondClicks++ }},
			}, sidebar.NavRailOptions{})
		})
	}, testkit.WithSize(320, 320), testkit.WithReduceMotion(true))
	h.Frame()

	firstBtn, hasFirst := h.AccessByRole(ui.RoleButton, "First")
	secondBtn, hasSecond := h.AccessByRole(ui.RoleButton, "Second")
	if !hasFirst || !hasSecond {
		t.Fatalf("expected both duplicate-ID items to render; hasFirst=%t hasSecond=%t", hasFirst, hasSecond)
	}
	h.ClickAt(testkit.AccessCenter(firstBtn))
	h.Frame()
	h.ClickAt(testkit.AccessCenter(secondBtn))
	h.Frame()
	if firstClicks != 1 || secondClicks != 1 {
		t.Fatalf("unexpected click counts: first=%d second=%d, want 1 and 1", firstClicks, secondClicks)
	}
}

func TestSidebarSubtreeRTLKeyboardNavigation(t *testing.T) {
	open := false
	ver := ui.NewSignal(0)
	h := testkit.New(t, func() {
		ui.Column().Direction(ui.RightToLeft).Style(s.Width(280), s.Height(320)).Children(func() {
			sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
				_ = ver.Get()
				return []sidebar.SidebarNode{{
					ID: "grp", Label: "Group", Open: &open,
					Children: []sidebar.SidebarNode{{ID: "leaf", Label: "Leaf"}},
				}}
			}, sidebar.Options{
				Label: prop.Str("Nav"),
				OnToggle: func(_ string, next bool) {
					open = next
					ver.Set(ver.Peek() + 1)
				},
			})
		})
	}, testkit.WithSize(320, 320), testkit.WithReduceMotion(true))
	h.Frame()

	h.MustFocus("Group")
	h.Frame()
	h.Key(0, ui.KeyLeft)
	h.Frame()
	if !open {
		t.Fatal("in Direction(ui.RightToLeft) subtree, KeyLeft failed to expand group")
	}
	h.Key(0, ui.KeyRight)
	h.Frame()
	if open {
		t.Fatal("in Direction(ui.RightToLeft) subtree, KeyRight failed to collapse group")
	}
}

func TestWorkspaceTreeSubtreeRTLKeyboardNavigation(t *testing.T) {
	var st sidebar.WorkspaceState
	open := false
	ver := ui.NewSignal(0)
	h := testkit.New(t, func() {
		ui.Column().Direction(ui.RightToLeft).Style(s.Width(280), s.Height(320)).Children(func() {
			sidebar.WorkspaceTree(&st, func() []sidebar.WorkspaceProject {
				_ = ver.Get()
				return []sidebar.WorkspaceProject{{
					ID:    "p1",
					Label: "Alpha",
					Open:  &open,
					Sessions: []sidebar.WorkspaceSession{
						{ID: "s1", Title: "Main"},
					},
				}}
			}, sidebar.WorkspaceTreeOptions{
				Label: prop.Str("Workspaces"),
				OnProjectToggle: func(_ string, next bool) {
					open = next
					ver.Set(ver.Peek() + 1)
				},
			})
		})
	}, testkit.WithSize(320, 320), testkit.WithReduceMotion(true))
	h.Frame()

	row, ok := h.AccessByRole(ui.RoleTreeItem, "Alpha")
	if !ok {
		t.Fatalf("missing project row; access=%v", h.AccessAll())
	}
	h.ClickAt(testkit.AccessCenter(row))
	h.Frame()
	// Reset open to false after click so we explicitly test keyboard Left/Right.
	open = false
	ver.Set(ver.Peek() + 1)
	h.Frame()

	h.Key(0, ui.KeyLeft)
	h.Frame()
	if !open {
		t.Fatal("in Direction(ui.RightToLeft) subtree, WorkspaceTree KeyLeft failed to expand project")
	}
	h.Key(0, ui.KeyRight)
	h.Frame()
	if open {
		t.Fatal("in Direction(ui.RightToLeft) subtree, WorkspaceTree KeyRight failed to collapse project")
	}
}

func TestSidebarChromeDynamicSubtreeTheme(t *testing.T) {
	lightTok := theme.Resolve(theme.AppearanceLight, false)
	darkTok := theme.Resolve(theme.AppearanceDark, false)
	light := *lightTok.Native
	dark := *darkTok.Native
	subTheme := ui.NewSignal(&light)
	var filterState sidebar.WorkspaceFilterState
	filterState.SearchQuery = "nomatch"

	var headerEl, footerEl, sessionCardEl, worktreeCardEl, emptyEl ui.Element
	h := testkit.New(t, func() {
		ui.Themed(subTheme).Style(s.Width(320), s.Padding(8), s.Gap(6), s.Background(s.RGB(128, 128, 128))).Children(func() {
			headerEl = sidebar.Header(sidebar.HeaderOptions{})
			footerEl = sidebar.Footer(sidebar.FooterOptions{})
			sessionCardEl = sidebar.SessionHoverCardContent(sidebar.SessionHoverCardOptions{
				Title:       prop.Str("Main Session"),
				Program:     prop.Str("Agent"),
				ProgramIcon: icons.Terminal,
				Fields: func() []sidebar.SessionHoverField {
					return []sidebar.SessionHoverField{{Label: "Branch", Value: "main"}}
				},
			})
			worktreeCardEl = sidebar.WorktreeHoverCardContent(sidebar.WorktreeHoverCardOptions{
				Branch:        prop.Str("feat/rtl"),
				SyncSummary:   prop.Str("0 ahead"),
				ChangeSummary: prop.Str("clean"),
			})
			emptyEl = sidebar.WorkspaceEmptyFilterFooter(&filterState, sidebar.WorkspaceEmptyFilterOptions{})
		})
	}, testkit.WithSize(360, 620), testkit.WithReduceMotion(true))
	h.SettleFrames(3)

	crop := func(el ui.Element) []byte {
		b := el.Bounds()
		img := h.Image()
		var out []byte
		x0, y0 := max(0, int(b.X)), max(0, int(b.Y))
		x1, y1 := min(img.Bounds().Dx(), int(b.X+b.W)), min(img.Bounds().Dy(), int(b.Y+b.H))
		for y := y0; y < y1; y++ {
			off := img.PixOffset(x0, y)
			out = append(out, img.Pix[off:off+(x1-x0)*4]...)
		}
		return out
	}

	beforeHeader := crop(headerEl)
	beforeFooter := crop(footerEl)
	beforeSession := crop(sessionCardEl)
	beforeWorktree := crop(worktreeCardEl)
	beforeEmpty := crop(emptyEl)

	subTheme.Set(&dark)
	h.SettleFrames(4)

	if bytes.Equal(beforeHeader, crop(headerEl)) {
		t.Error("sidebar.Header ignored dynamic ui.Themed subtree switch")
	}
	if bytes.Equal(beforeFooter, crop(footerEl)) {
		t.Error("sidebar.Footer ignored dynamic ui.Themed subtree switch")
	}
	if bytes.Equal(beforeSession, crop(sessionCardEl)) {
		t.Error("sidebar.SessionHoverCardContent ignored dynamic ui.Themed subtree switch")
	}
	if bytes.Equal(beforeWorktree, crop(worktreeCardEl)) {
		t.Error("sidebar.WorktreeHoverCardContent ignored dynamic ui.Themed subtree switch")
	}
	if bytes.Equal(beforeEmpty, crop(emptyEl)) {
		t.Error("sidebar.WorkspaceEmptyFilterFooter ignored dynamic ui.Themed subtree switch")
	}
}

func TestSidebarRowHoverAndSelectAvoidRebuildingAndReshaping(t *testing.T) {
	selected := ui.NewSignal("home")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Height(320)).Children(func() {
			sidebar.Sidebar(nil, []sidebar.SidebarNode{
				{ID: "home", Label: "Home", Icon: icons.Home(), Badge: "3"},
				{ID: "tasks", Label: "Tasks", Icon: icons.ListChecks(), Badge: "7"},
				{ID: "files", Label: "Files", Icon: icons.Folder()},
			}, sidebar.Options{
				Label:      prop.Str("Nav"),
				SelectedID: selected.Get,
			})
		})
	}, testkit.WithSize(300, 320), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	tasksRow := h.MustAccessByRole(ui.RoleTreeItem, "Tasks · 7")
	center := testkit.AccessCenter(tasksRow)

	beforeHover := h.Stats()
	h.MoveTo(center)
	h.Frame()
	h.MoveTo(ui.Point{X: 295, Y: 315})
	h.Frame()
	afterHover := h.Stats()
	if made := afterHover.Made - beforeHover.Made; made != 0 {
		t.Errorf("hovering sidebar row built %d nodes (want 0)", made)
	}
	if shaped := afterHover.Shaped - beforeHover.Shaped; shaped != 0 {
		t.Errorf("hovering sidebar row reshaped text %d times (want 0)", shaped)
	}

	beforeSel := h.Stats()
	selected.Set("tasks")
	h.Frame()
	afterSel := h.Stats()
	if made := afterSel.Made - beforeSel.Made; made != 0 {
		t.Errorf("switching SelectedID built %d nodes across icon/badge rows (want 0)", made)
	}
}

func TestSidebarIconBadgeHoverPressAndSelectAvoidRebuilding(t *testing.T) {
	selected := ui.NewSignal("default")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Height(320)).Children(func() {
			sidebar.Sidebar(nil, []sidebar.SidebarNode{
				{ID: "default", Label: "Inbox", Icon: icons.Home(), IconBadge: &badge.Item{Count: 3}},
				{ID: "custom", Label: "Alerts", Icon: icons.Bell(), IconBadge: &badge.Item{Count: 5, CutoutColor: s.RGB(24, 24, 24)}},
				{ID: "nocut", Label: "Checks", Icon: icons.ListChecks(), IconBadge: &badge.Item{Count: 7, NoCutout: true}},
			}, sidebar.Options{
				Label:      prop.Str("Nav"),
				SelectedID: selected.Get,
			})
		})
	}, testkit.WithSize(300, 320), testkit.WithReduceMotion(true))
	h.SettleFrames(2)

	cases := []struct {
		name  string
		label string
	}{
		{"DefaultCutout", "Inbox · 3"},
		{"CustomCutout", "Alerts · 5"},
		{"NoCutout", "Checks · 7"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			row, ok := h.AccessByRole(ui.RoleTreeItem, tc.label)
			if !ok {
				t.Fatalf("missing sidebar row %q; access=%v", tc.label, h.AccessAll())
			}
			center := testkit.AccessCenter(row)

			beforeHover := h.Stats()
			h.MoveTo(center)
			h.Frame()
			afterHover := h.Stats()
			if made := afterHover.Made - beforeHover.Made; made != 0 {
				t.Errorf("%s hover built %d nodes (want 0)", tc.name, made)
			}

			beforePress := h.Stats()
			h.PressButton(center, 0, 1)
			h.Frame()
			h.ReleaseButton(center, 0)
			h.Frame()
			h.MoveTo(ui.Point{X: 295, Y: 315})
			h.Frame()
			afterPress := h.Stats()
			if made := afterPress.Made - beforePress.Made; made != 0 {
				t.Errorf("%s press/release built %d nodes (want 0)", tc.name, made)
			}
		})
	}

	beforeSel := h.Stats()
	selected.Set("nocut")
	h.Frame()
	afterSel := h.Stats()
	if made := afterSel.Made - beforeSel.Made; made != 0 {
		t.Errorf("switching SelectedID across IconBadge rows built %d nodes (want 0)", made)
	}
}
