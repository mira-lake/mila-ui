package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestProjectNavigationWorkbenchRegistrationAndActions(t *testing.T) {
	entry, ok := LookupCatalogCode("ProjectNavigation-04")
	if !ok || entry.Index != 796 || entry.Legacy || entry.NavigationGroup != "AI 组件" || entry.NavigationModule != "项目与会话导航" {
		t.Fatalf("ProjectNavigation-04 not discoverable: ok=%v entry=%+v", ok, entry)
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-04")
	tt := ui.NewTesterWith(s.View, 1280, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	// Collapsed fix/scroll-clip worktree exposes its right-anchored running count badge.
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "fix/scroll-clip · 1 个运行中会话"); !ok {
		t.Fatal("collapsed fix/scroll-clip worktree missing running count badge")
	}

	// Atomic worktree + session creation adds a new worktree and selects its running session.
	wtBtn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "ActNewWorktreeSession"))
	if !ok {
		t.Fatal("missing ActNewWorktreeSession button")
	}
	beforeWTs := len(s.NavWorkbench.Form.Projects[0].Worktrees)
	tt.ClickAt(wtBtn.Bounds.X+wtBtn.Bounds.W/2, wtBtn.Bounds.Y+wtBtn.Bounds.H/2)
	tt.Frame()
	if got := len(s.NavWorkbench.Form.Projects[0].Worktrees); got != beforeWTs+1 {
		t.Fatalf("worktrees after atomic create = %d, want %d", got, beforeWTs+1)
	}
	if !tt.HasText("feat/task-01") {
		t.Fatal("newly created worktree branch missing")
	}

	// Batch +3 creation adds another worktree (+2 sessions) and 1 session in main.
	batchBtn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "ActBatchThree"))
	if !ok {
		t.Fatal("missing ActBatchThree button")
	}
	beforeMain := len(s.NavWorkbench.Form.Projects[0].Worktrees[0].Sessions)
	tt.ClickAt(batchBtn.Bounds.X+batchBtn.Bounds.W/2, batchBtn.Bounds.Y+batchBtn.Bounds.H/2)
	tt.Frame()
	if len(s.NavWorkbench.Form.Projects[0].Worktrees) != beforeWTs+2 || len(s.NavWorkbench.Form.Projects[0].Worktrees[0].Sessions) != beforeMain+1 {
		t.Fatal("batch +3 did not populate new worktree and main session")
	}

	// Hibernate toggle flips newly selected running session to Hibernated and back.
	hibBtn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "ActToggleHibernate"))
	if !ok {
		t.Fatal("missing ActToggleHibernate button")
	}
	tt.ClickAt(hibBtn.Bounds.X+hibBtn.Bounds.W/2, hibBtn.Bounds.Y+hibBtn.Bounds.H/2)
	tt.Frame()
	lastWT := s.NavWorkbench.Form.Projects[0].Worktrees[len(s.NavWorkbench.Form.Projects[0].Worktrees)-1]
	if lastWT.Sessions[0].Status.Tone != status.SessionHibernated {
		t.Fatalf("hibernate toggle tone = %q, want hibernated", lastWT.Sessions[0].Status.Tone)
	}

	// Remove selected standalone worktree removes the batch worktree cleanly.
	remWTBtn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "ActRemoveWorktree"))
	if !ok {
		t.Fatal("missing ActRemoveWorktree button")
	}
	tt.ClickAt(remWTBtn.Bounds.X+remWTBtn.Bounds.W/2, remWTBtn.Bounds.Y+remWTBtn.Bounds.H/2)
	tt.Frame()
	if len(s.NavWorkbench.Form.Projects[0].Worktrees) != beforeWTs+1 {
		t.Fatal("remove worktree did not remove the selected standalone worktree")
	}

	// Toggle ShowWorktrees off flattens to 2 levels without affecting Module state.
	sw, ok := tt.AccessByRole(ui.RoleSwitch, navWorkbenchCopy("zh-Hans", "ShowWorktreesToggle"))
	if !ok {
		t.Fatal("missing ShowWorktrees switch")
	}
	tt.ClickAt(sw.Bounds.X+sw.Bounds.W/2, sw.Bounds.Y+sw.Bounds.H/2)
	tt.Frame()
	if s.NavWorkbench.Form.ShowWorktrees || s.NavWorkbench.Module.initialized {
		t.Fatal("ShowWorktrees switch leaked out of ProjectNavigation-04 detail state")
	}
	if _, ok := tt.Find("独立工作树：feat/session-nav"); !ok {
		t.Fatal("flattened mode missing standalone worktree icon badge")
	}

	source := navWorkbenchSource(&s.NavWorkbench.Form)
	if !strings.Contains(source, "ShowWorktrees:    false") {
		t.Fatalf("unexpected generated workbench source: %s", source)
	}
	if allocations := testing.AllocsPerRun(20, func() { navWorkbenchSource(&s.NavWorkbench.Form) }); allocations != 0 {
		t.Fatal("unchanged workbench source regenerated on steady frames")
	}
}

func TestProjectNavigationWorkbenchEvidence(t *testing.T) {
	dir := os.Getenv("MILA_WORKBENCH_EVIDENCE")
	if dir == "" {
		return
	}
	for _, m := range []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	} {
		s := New()
		s.ComponentsOnly = true
		s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: m.mode}))
		s.RestoreBrowserLocation("#components/ProjectNavigation-04")
		tt := ui.NewTesterWith(s.View, 1280, 1200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
		tt.Advance(300 * time.Millisecond)

		capture := func(suffix string) {
			f, err := os.Create(filepath.Join(dir, fmt.Sprintf("wb-%s-%s.png", m.name, suffix)))
			if err != nil {
				t.Fatal(err)
			}
			err, closeErr := png.Encode(f, tt.Image()), f.Close()
			if err != nil || closeErr != nil {
				t.Fatalf("capture %s-%s failed: %v %v", m.name, suffix, err, closeErr)
			}
		}
		capture("worktrees")

		if m.mode == theme.AppearanceDark {
			// Also capture after atomic worktree+session create and flattened ShowWorktrees=false.
			if btn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "ActNewWorktreeSession")); ok {
				tt.ClickAt(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
				tt.Advance(300 * time.Millisecond)
				capture("after-create-wt")
			}
			if sw, ok := tt.AccessByRole(ui.RoleSwitch, navWorkbenchCopy("zh-Hans", "ShowWorktreesToggle")); ok {
				tt.ClickAt(sw.Bounds.X+sw.Bounds.W/2, sw.Bounds.Y+sw.Bounds.H/2)
				tt.Advance(300 * time.Millisecond)
				capture("flattened")
			}
		}
		s.Close()
	}
}
