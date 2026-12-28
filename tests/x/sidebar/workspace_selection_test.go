package sidebar_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func TestWorkspaceSessionSelectionMark(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			tok := theme.TokensFor(app.Theme)
			projects := reorderSampleProjects()
			disabled := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Current().SetTheme(app.Theme)
				sidebar.WorkspaceTree(nil, projects, sidebar.WorkspaceTreeOptions{
					SelectedID:       prop.Str("s-a1"),
					ShowWorktrees:    true,
					OnReorderSession: func(_, _, _ string, _ int) {},
				}).Style(style.Width(340), style.Height(320)).Disabled(disabled.Get)
			}, testkit.WithoutTheme(), testkit.WithSize(360, 340), testkit.WithReduceMotion(true)).Tester

			current := treeItemBoundsByPrefix(t, tt, "Alpha One")
			other := treeItemBoundsByPrefix(t, tt, "Alpha Two")
			rtl := false
			hasMark := func(row ui.Rect) bool {
				img := tt.Image()
				// The summary can have a separate two-pixel edge at the boundary.
				for inset := 2; inset < 8; inset++ {
					x := int(row.X) + inset
					if rtl {
						x = int(row.X+row.W) - inset - 1
					}
					if colorCloseRGBA(img.RGBAAt(x, int(row.Center().Y)), tok.Selection.Mark, 5) {
						return true
					}
				}
				return false
			}
			for _, hovered := range []ui.Rect{other, current} {
				tt.MoveTo(hovered.Center())
				tt.Frame()
				if !hasMark(current) || hasMark(other) {
					t.Fatalf("only current session should be marked when hovering %v", hovered)
				}
			}
			for _, row := range []ui.Rect{other, current} {
				pt := row.Center()
				tt.Press(pt, 0)
				pt.Y += 12
				tt.MoveTo(pt)
				tt.Frame()
				if tt.Cursor() != style.CursorGrabbing {
					t.Fatal("drag did not start")
				}
				if hasMark(current) != (row == other) {
					t.Errorf("drag of %v hid a stationary mark or kept a lifted one", row)
				}
				tt.Release(pt)
				tt.Frame()
				if !hasMark(current) {
					t.Fatal("selection mark missing after release")
				}
			}
			disabled.Set(true)
			tt.Frame()
			if hasMark(current) {
				t.Fatal("disabled tree kept an active selection mark")
			}
			disabled.Set(false)
			rtl = true
			tt.SetDirection(ui.RightToLeft)
			tt.Frame()
			if !hasMark(treeItemBoundsByPrefix(t, tt, "Alpha One")) {
				t.Fatal("selection mark did not move to the right edge")
			}
			main := treeItemBoundsByPrefix(t, tt, "main")
			tt.ClickAt(main.Center())
			if projects[0].Worktrees[0].Expanded || hasMark(main) {
				t.Fatal("collapsed worktree summary should not carry the session mark")
			}
		})
	}
}
