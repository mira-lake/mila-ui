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
	if !ok || entry.Index != 796 || entry.Legacy || entry.NavigationGroup != "AI 协同与编排" || entry.NavigationModule != "项目与会话导航" {
		t.Fatalf("ProjectNavigation-04 not discoverable: ok=%v entry=%+v", ok, entry)
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-04")
	tt := ui.NewTesterWith(s.View, 1280, 1900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

	// Collapsed fix/scroll-clip worktree exposes its host node and right-anchored running count badge,
	// empty chore/sandbox stays visible, and Agent/CLI tags stay hidden at rest (hover-only default).
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "fix/scroll-clip · east2 · 1 个运行中会话"); !ok {
		t.Fatal("collapsed fix/scroll-clip worktree missing node or running count badge")
	}
	if !tt.HasText("chore/sandbox") {
		t.Fatal("empty 0-session worktree chore/sandbox missing")
	}
	// Debug lab controls sit above quick display toggles under the Debug & Controls heading.
	debugHeading, okDbg := tt.Find(navWorkbenchCopy("zh-Hans", "DebugControlsTitle"))
	labBtn, okLab := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "ActNewWorktreeSession"))
	nodeSw, ok := tt.AccessByRole(ui.RoleSwitch, navWorkbenchCopy("zh-Hans", "ShowWorktreeNodesToggle"))
	if !okDbg || !okLab || !ok {
		t.Fatalf("missing workbench control layout elements: debugHeading=%v labBtn=%v nodeSw=%v", okDbg, okLab, ok)
	}
	if !(debugHeading.Y < labBtn.Bounds.Y && labBtn.Bounds.Y < nodeSw.Bounds.Y) {
		t.Fatalf("workbench control order wrong: headingY=%.1f labBtnY=%.1f nodeSwY=%.1f", debugHeading.Y, labBtn.Bounds.Y, nodeSw.Bounds.Y)
	}
	// Toggling ShowWorktreeNodes off hides worktree node badges and updates generated source.
	tt.ClickAt(nodeSw.Bounds.X+nodeSw.Bounds.W/2, nodeSw.Bounds.Y+nodeSw.Bounds.H/2)
	tt.Frame()
	if s.NavWorkbench.Form.ShowWorktreeNodes {
		t.Fatal("ShowWorktreeNodesToggle did not toggle off")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "fix/scroll-clip · 1 个运行中会话"); !ok {
		t.Fatal("hiding worktree nodes did not drop node name from accessible label")
	}
	if !strings.Contains(navWorkbenchSource(&s.NavWorkbench.Form), "HideWorktreeNodes:   true") {
		t.Fatal("hiding worktree nodes did not update generated source")
	}
	// Restore ShowWorktreeNodes=true for subsequent assertions.
	tt.ClickAt(nodeSw.Bounds.X+nodeSw.Bounds.W/2, nodeSw.Bounds.Y+nodeSw.Bounds.H/2)
	tt.Frame()
	if _, okA := tt.Find("运行类型：Agent"); okA {
		t.Fatal("Agent runtime tag unexpectedly shown at rest under default RuntimeTagHover mode")
	}
	if _, okC := tt.Find("运行类型：CLI"); okC {
		t.Fatal("CLI runtime tag unexpectedly shown at rest under default RuntimeTagHover mode")
	}

	// Single-clicking an expanded worktree containing the selected session collapses it;
	// after moving the pointer away, its summary count badges must stay visibly rendered.
	if wtBox, ok := tt.Find("feat/session-nav"); ok {
		tt.ClickAt(wtBox.X+wtBox.W/2, wtBox.Y+wtBox.H/2)
		tt.Frame()
		tt.Move(0, 0)
		tt.Frame()
		if s.NavWorkbench.Form.Projects[0].Worktrees[1].Expanded {
			t.Fatal("clicking feat/session-nav did not collapse the worktree")
		}
		if _, ok := tt.AccessByRole(ui.RoleTreeItem, "feat/session-nav · desk · 1 个活跃终端 · 3 个活跃后台子任务 · 1 个运行中会话"); !ok {
			t.Fatal("collapsed feat/session-nav missing rollup summary accessible label")
		}
		shellBadge, okS := tt.Find("1 个活跃终端")
		workerBadge, okW := tt.Find("3 个活跃后台子任务")
		if !okS || !okW || shellBadge.W <= 0 || workerBadge.W <= 0 {
			t.Fatalf("collapsed feat/session-nav missing rollup badges after pointer leaves: shell=%v worker=%v", okS, okW)
		}
		img := tt.Image()
		bg := img.At(int(workerBadge.X)-2, int(workerBadge.Y+workerBadge.H/2))
		diff := 0
		for py := int(workerBadge.Y); py < int(workerBadge.Y+workerBadge.H); py++ {
			for px := int(workerBadge.X); px < int(workerBadge.X+workerBadge.W); px++ {
				if img.At(px, py) != bg {
					diff++
				}
			}
		}
		if diff == 0 {
			t.Fatal("collapsed feat/session-nav rollup badges faded invisible after pointer left")
		}
		// Re-expand via a distinct single click (past the double-click window) for subsequent assertions.
		tt.Advance(700 * time.Millisecond)
		tt.ClickAt(wtBox.X+wtBox.W/2, wtBox.Y+wtBox.H/2)
		tt.Frame()
		tt.Move(0, 0)
		tt.Frame()
		if !s.NavWorkbench.Form.Projects[0].Worktrees[1].Expanded {
			t.Fatal("re-clicking feat/session-nav did not expand the worktree")
		}
	}

	// Hovering a worktree reveals [Open workspace] to the left of rightmost [+ New session],
	// and clicking [Open workspace] opens the worktree without collapsing it.
	wtBox, ok := tt.Find("feat/session-nav")
	if !ok {
		t.Fatal("missing feat/session-nav row")
	}
	tt.Move(wtBox.X+wtBox.W/2, wtBox.Y+wtBox.H/2)
	openWTBox, okO := tt.Find(navWorkbenchCopy("zh-Hans", "OpenWorktreeAction") + " · feat/session-nav")
	newWTBox, okN := tt.Find(projectNavigationText("zh-Hans", "new") + " · feat/session-nav")
	if !okO || !okN || !(openWTBox.X < newWTBox.X) {
		t.Fatalf("worktree tail order wrong (want open < new): open=%v(%+v) new=%v(%+v)", okO, openWTBox, okN, newWTBox)
	}
	tt.ClickAt(openWTBox.X+openWTBox.W/2, openWTBox.Y+openWTBox.H/2)
	tt.Frame()
	if s.NavWorkbench.Form.SelectedID != "wb-wt-mila-nav" || !s.NavWorkbench.Form.Projects[0].Worktrees[1].Expanded {
		t.Fatalf("worktree tail open action failed or collapsed row: sel=%q exp=%v",
			s.NavWorkbench.Form.SelectedID, s.NavWorkbench.Form.Projects[0].Worktrees[1].Expanded)
	}
	tt.Move(0, 0)

	// Toggle "Always show runtime tags" on -> Agent/CLI appear continuously;
	// toggle "Show runtime tags" off -> suppressed completely.
	alwaysSw, ok := tt.AccessByRole(ui.RoleSwitch, navWorkbenchCopy("zh-Hans", "AlwaysShowRuntimeToggle"))
	if !ok {
		t.Fatal("missing AlwaysShowRuntimeToggle switch")
	}
	tt.ClickAt(alwaysSw.Bounds.X+alwaysSw.Bounds.W/2, alwaysSw.Bounds.Y+alwaysSw.Bounds.H/2)
	tt.Frame()
	if _, okA := tt.Find("运行类型：Agent"); !okA {
		t.Fatal("AlwaysShowRuntimeToggle did not pin Agent tag visible")
	}
	if _, okC := tt.Find("运行类型：CLI"); !okC {
		t.Fatal("AlwaysShowRuntimeToggle did not pin CLI tag visible")
	}
	showTagSw, ok := tt.AccessByRole(ui.RoleSwitch, navWorkbenchCopy("zh-Hans", "ShowRuntimeTagToggle"))
	if !ok {
		t.Fatal("missing ShowRuntimeTagToggle switch")
	}
	tt.ClickAt(showTagSw.Bounds.X+showTagSw.Bounds.W/2, showTagSw.Bounds.Y+showTagSw.Bounds.H/2)
	tt.Frame()
	if _, okA := tt.Find("运行类型：Agent"); okA {
		t.Fatal("ShowRuntimeTagToggle=false did not hide Agent tag")
	}
	if _, okC := tt.Find("运行类型：CLI"); okC {
		t.Fatal("ShowRuntimeTagToggle=false did not hide CLI tag")
	}
	// Restore ShowRuntimeTag=true, Always=false for subsequent action tests.
	tt.ClickAt(showTagSw.Bounds.X+showTagSw.Bounds.W/2, showTagSw.Bounds.Y+showTagSw.Bounds.H/2)
	tt.ClickAt(alwaysSw.Bounds.X+alwaysSw.Bounds.W/2, alwaysSw.Bounds.Y+alwaysSw.Bounds.H/2)
	tt.Frame()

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
	if _, ok := tt.Find("Worktree：feat/session-nav"); !ok {
		t.Fatal("flattened mode missing standalone worktree icon badge")
	}

	source := navWorkbenchSource(&s.NavWorkbench.Form)
	if !strings.Contains(source, "ShowWorktrees:       false") || !strings.Contains(source, "StatusDotSemantics:") {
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
		tt := ui.NewTesterWith(s.View, 1280, 1900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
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

		// Capture Shortcut A (1..9 jump spotlight) and Shortcut B (worktree perspective spotlight)
		// across Light, Dark, and OLED Pure Black.
		if jumpBtn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "ActSimulateJump")); ok {
			tt.ClickAt(jumpBtn.Bounds.X+jumpBtn.Bounds.W/2, jumpBtn.Bounds.Y+jumpBtn.Bounds.H/2)
			tt.Advance(200 * time.Millisecond)
			capture("jump-spotlight")
		}
		if wtPeekBtn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "ActSimulateWorktreePeek")); ok {
			tt.ClickAt(wtPeekBtn.Bounds.X+wtPeekBtn.Bounds.W/2, wtPeekBtn.Bounds.Y+wtPeekBtn.Bounds.H/2)
			tt.Advance(200 * time.Millisecond)
			capture("wt-spotlight")
			tt.ClickAt(wtPeekBtn.Bounds.X+wtPeekBtn.Bounds.W/2, wtPeekBtn.Bounds.Y+wtPeekBtn.Bounds.H/2)
			tt.Advance(200 * time.Millisecond)
		}

		if m.mode == theme.AppearanceDark {
			// Capture hovered CLI row (0 workers) vs Agent row (3 workers) to verify Slot 3 vertical alignment!
			if cliBox, ok := tt.Find(navWorkbenchCopy("zh-Hans", "SessCLI")); ok {
				tt.Move(cliBox.X+cliBox.W/2, cliBox.Y+cliBox.H/2)
				tt.Advance(200 * time.Millisecond)
				capture("hover-cli")
			}
			// Capture hovered worktree tail ([Open workspace] [+]) and hovered session ([Agent] reveal).
			if wtBox, ok := tt.Find("feat/session-nav"); ok {
				tt.Move(wtBox.X+wtBox.W/2, wtBox.Y+wtBox.H/2)
				tt.Advance(200 * time.Millisecond)
				capture("hover-wt")
			}
			if sBox, ok := tt.Find(navWorkbenchCopy("zh-Hans", "SessRouting")); ok {
				tt.Move(sBox.X+sBox.W/2, sBox.Y+sBox.H/2)
				tt.Advance(200 * time.Millisecond)
				capture("hover-session")
			}
			tt.Move(0, 0)
			// Capture 0% pure monochrome pill badges (status dots keep full semantic color).
			s.NavWorkbench.Form.BadgeTint = theme.TintPercent(0)
			tt.Frame()
			capture("monochrome")
			s.NavWorkbench.Form.BadgeTint = theme.TintPercent(60)
			tt.Frame()
			// Stress-test heavy concurrency (+ Batch create 3) under BOTH spotlight shortcuts!
			if batchBtn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "ActBatchThree")); ok {
				tt.ClickAt(batchBtn.Bounds.X+batchBtn.Bounds.W/2, batchBtn.Bounds.Y+batchBtn.Bounds.H/2)
				tt.Advance(300 * time.Millisecond)
				if jumpBtn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "ActSimulateJump")); ok {
					tt.ClickAt(jumpBtn.Bounds.X+jumpBtn.Bounds.W/2, jumpBtn.Bounds.Y+jumpBtn.Bounds.H/2)
					tt.Advance(200 * time.Millisecond)
					capture("batch-jump-spotlight")
				}
				if wtPeekBtn, ok := tt.AccessByRole(ui.RoleButton, navWorkbenchCopy("zh-Hans", "ActSimulateWorktreePeek")); ok {
					tt.ClickAt(wtPeekBtn.Bounds.X+wtPeekBtn.Bounds.W/2, wtPeekBtn.Bounds.Y+wtPeekBtn.Bounds.H/2)
					tt.Advance(200 * time.Millisecond)
					capture("batch-wt-spotlight")
					tt.ClickAt(wtPeekBtn.Bounds.X+wtPeekBtn.Bounds.W/2, wtPeekBtn.Bounds.Y+wtPeekBtn.Bounds.H/2)
					tt.Advance(200 * time.Millisecond)
				}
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

func TestProjectNavigationWorkbenchZhHansLocalizedGitCounts(t *testing.T) {
	var d navWorkbenchDemo
	d.init("zh-Hans")
	for id, meta := range d.SessionMeta {
		if gitVal := meta.Values["git"]; gitVal != "" {
			if strings.Contains(gitVal, "file") {
				t.Errorf("session %s has untranslated English git diff summary in zh-Hans: %q", id, gitVal)
			}
		}
		if act := meta.Values["activity"]; act != "" {
			if strings.Contains(act, "ago") {
				t.Errorf("session %s has untranslated English activity in zh-Hans: %q", id, act)
			}
		}
	}
	var hoverDemo sessionHoverCardsDemo
	hoverDemo.init()
	sample, _ := hoverDemo.ensureSample("zh-Hans")
	if gitVal := sample.values["git"]; !strings.Contains(gitVal, "4 个文件") || strings.Contains(gitVal, "files") {
		t.Fatalf("zh-Hans hover card git summary = %q, want localized 4 个文件", gitVal)
	}
	sampleEN, _ := hoverDemo.ensureSample("en")
	if gitVal := sampleEN.values["git"]; !strings.Contains(gitVal, "4 files") {
		t.Fatalf("en hover card git summary = %q, want 4 files", gitVal)
	}
}
