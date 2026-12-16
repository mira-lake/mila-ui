package sidebar_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestWorkspaceRowMenuAndBadgeRetainWindowLocaleOnOutOfTurnUpdates(t *testing.T) {
	tone := ui.NewSignal(session.Idle)
	unread := ui.NewSignal(false)
	presence := ui.NewSignal(badge.PresenceOnline)
	var wsState sidebar.WorkspaceState
	menuState := menu.NewActionMenuState()
	defer menuState.Dismiss()

	h := testkit.New(t, func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
			sidebar.WorkspaceTree(&wsState, func() []sidebar.WorkspaceProject {
				return []sidebar.WorkspaceProject{{
					ID: "proj", Label: "studio-app", Expanded: true,
					Worktrees: []sidebar.WorkspaceWorktree{{
						ID: "wt", Branch: "main", Primary: true, Expanded: true,
						Sessions: []sidebar.WorkspaceSession{{
							ID:    "sess-1",
							Title: "Build pipeline",
							Status: sidebar.SessionStatus{
								Tone:   tone.Get(),
								Unread: unread.Get(),
							},
						}},
					}},
				}}
			}, sidebar.WorkspaceTreeOptions{
				Label:      prop.Str("Workspace"),
				SelectedID: prop.Str("sess-1"),
				OnSessionRow: func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, s sidebar.WorkspaceSession, row ui.Element) {
					sidebar.SessionActionMenu(menuState, sidebar.SessionMenuOptions{
						ObjectID: s.ID,
						Title:    prop.Str(s.Title),
						Tone:     tone.Get,
					}, row)
				},
			}).Style(style.Width(320), style.Height(180))

			sidebar.Sidebar(nil, func() []sidebar.SidebarNode {
				b := badge.Item{Presence: presence.Get()}
				return []sidebar.SidebarNode{{
					ID:            "nav-1",
					Label:         "Cluster",
					TrailingBadge: &b,
				}}
			}, sidebar.Options{
				Label:      prop.Str("Nav"),
				SelectedID: prop.Str("nav-1"),
			}).Style(style.Width(320), style.Height(80))
		})
	}, testkit.WithSize(400, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	findTreeItem := func(prefix string) string {
		t.Helper()
		for _, a := range h.AccessAll() {
			if a.Role == ui.RoleTreeItem && strings.HasPrefix(a.Name, prefix) {
				return a.Name
			}
		}
		t.Fatalf("missing tree item %q in %v", prefix, h.AccessAll())
		return ""
	}

	// Mutate signals outside a window turn: retained rows must stay strictly English.
	tone.Set(session.Running)
	unread.Set(true)
	presence.Set(badge.PresenceBusy)
	h.Frame()

	rowName := findTreeItem("Build pipeline")
	if !strings.Contains(rowName, "Running") || !strings.Contains(strings.ToLower(rowName), "unread") || strings.Contains(rowName, "运行") {
		t.Fatalf("out-of-turn workspace row label mixed or lost English locale: %q", rowName)
	}
	navName := findTreeItem("Cluster")
	if !strings.Contains(navName, "Busy") || strings.Contains(navName, "忙碌") {
		t.Fatalf("out-of-turn sidebar badge label lost English locale: %q", navName)
	}

	// Open session menu and verify subtitle uses English, not zh-Hans fallback.
	if err := h.Click("Build pipeline actions"); err != nil {
		t.Fatalf("open session menu: %v", err)
	}
	h.Frame()
	if !h.HasText("Running") || h.HasText("运行中") {
		t.Fatalf("session menu subtitle lost English locale: texts=%v", h.Texts())
	}

	// Switching window locale dynamically updates retained row label to zh-Hans.
	h.SetLocale("zh-Hans")
	h.Frame()
	zhRow := findTreeItem("Build pipeline")
	if !strings.Contains(zhRow, "正在执行") || !strings.Contains(zhRow, "未读") {
		t.Fatalf("locale switch to zh-Hans did not update workspace row label: %q", zhRow)
	}
}
