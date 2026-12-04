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
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestProjectNavigationRowElementsRegistrationAndConservation(t *testing.T) {
	entry, ok := LookupCatalogCode("ProjectNavigation-02")
	if !ok || entry.Index != 794 || entry.Legacy || entry.NavigationGroup != "AI 协同与编排" || entry.NavigationModule != "项目与会话导航" {
		t.Fatalf("ProjectNavigation-02 not discoverable: ok=%v entry=%+v", ok, entry)
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-02")
	tt := ui.NewTester(s.View, 1280, 1200)

	// Collapsed by default: trailing order is left-to-right [active shells] -> [purple workers] -> [blue running].
	shellInfo, okS := tt.AccessByRole(ui.RoleGroup, "1 个活跃终端")
	workerInfo, okW := tt.AccessByRole(ui.RoleGroup, "3 个活跃后台子任务")
	runInfo, okR := tt.AccessByRole(ui.RoleGroup, "1 个运行中会话")
	if !okS || !okW || !okR {
		t.Fatalf("collapsed worktree missing count badges: shell=%v worker=%v run=%v", okS, okW, okR)
	}
	if !(shellInfo.Bounds.X < workerInfo.Bounds.X && workerInfo.Bounds.X < runInfo.Bounds.X) {
		t.Fatalf("collapsed badge order wrong (want shell < worker < running): shell=%.1f worker=%.1f run=%.1f",
			shellInfo.Bounds.X, workerInfo.Bounds.X, runInfo.Bounds.X)
	}
	gapSW := workerInfo.Bounds.X - (shellInfo.Bounds.X + shellInfo.Bounds.W)
	gapWR := runInfo.Bounds.X - (workerInfo.Bounds.X + workerInfo.Bounds.W)
	if diff := gapSW - gapWR; diff < -0.5 || diff > 0.5 {
		t.Fatalf("collapsed badge spacing uneven: shell->worker=%.1f worker->run=%.1f", gapSW, gapWR)
	}
	if diff := workerInfo.Bounds.W - runInfo.Bounds.W; diff < -0.5 || diff > 0.5 {
		t.Fatalf("single-digit badge widths mismatched: worker=%.1f run=%.1f", workerInfo.Bounds.W, runInfo.Bounds.W)
	}
	collapsedShellX := shellInfo.Bounds.X

	// Expand via switch: running count unfolds off the worktree row onto child rows while active shell stays fixed in Slot 3.
	sw, ok := tt.AccessByRole(ui.RoleSwitch, navRowsCopy("zh-Hans", "ExpandedToggle"))
	if !ok {
		t.Fatal("missing ExpandedToggle switch")
	}
	tt.ClickAt(sw.Bounds.X+sw.Bounds.W/2, sw.Bounds.Y+sw.Bounds.H/2)
	tt.Frame()
	if !s.NavRows.Form.Expanded || s.NavRows.Module.initialized {
		t.Fatal("expand toggle leaked out of ProjectNavigation-02 form state")
	}
	expandedShellInfo, okES := tt.AccessByRole(ui.RoleGroup, "1 个活跃终端")
	if !okES {
		t.Fatal("expanded worktree missing active shell badge")
	}
	if dx := expandedShellInfo.Bounds.X - collapsedShellX; dx < -0.5 || dx > 0.5 {
		t.Fatalf("active shell badge jumped horizontally on expand: collapsed=%.1f expanded=%.1f", collapsedShellX, expandedShellInfo.Bounds.X)
	}
	agentTag, okA := tt.AccessByRole(ui.RoleGroup, "运行类型：Agent")
	cliTag, okC := tt.AccessByRole(ui.RoleGroup, "运行类型：CLI")
	if !okA || !okC {
		t.Fatalf("expanded session rows missing runtime tags: agent=%v cli=%v", okA, okC)
	}
	agentRight := agentTag.Bounds.X + agentTag.Bounds.W
	cliRight := cliTag.Bounds.X + cliTag.Bounds.W
	shellRight := expandedShellInfo.Bounds.X + expandedShellInfo.Bounds.W
	if d := agentRight - cliRight; d < -1 || d > 1 {
		t.Fatalf("Agent and CLI trailing edges misaligned: agentRight=%.1f cliRight=%.1f", agentRight, cliRight)
	}
	if d := shellRight - agentRight; d < -1 || d > 1 {
		t.Fatalf("Shell badge and Agent tag trailing edges misaligned: shellRight=%.1f agentRight=%.1f", shellRight, agentRight)
	}
	if allocations := testing.AllocsPerRun(20, func() { navRowsSource(&s.NavRows.Form) }); allocations != 0 {
		t.Fatal("unchanged row-elements source regenerated on steady frames")
	}
}

func TestProjectNavigationHoverCardsRegistrationAndOwnership(t *testing.T) {
	entry, ok := LookupCatalogCode("ProjectNavigation-03")
	if !ok || entry.Index != 795 || entry.Legacy || entry.NavigationGroup != "AI 协同与编排" || entry.NavigationModule != "项目与会话导航" {
		t.Fatalf("ProjectNavigation-03 not discoverable: ok=%v entry=%+v", ok, entry)
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-03")
	tt := ui.NewTester(s.View, 1280, 1200)

	// Hover clean Session trigger for 380ms slow dwell -> opens interactive SessionHoverCard.
	sessTrigger, ok := tt.AccessByRole(ui.RoleButton, navHoverCopy("zh-Hans", "TriggerSession"))
	if !ok {
		t.Fatal("missing Session hover trigger button")
	}
	tt.Move(sessTrigger.Bounds.X+sessTrigger.Bounds.W/2, sessTrigger.Bounds.Y+sessTrigger.Bounds.H/2)
	tt.Advance(hovercard.SlowOpenDelay + 30*time.Millisecond)
	if s.SessionHoverCards.Form.Scope.ActiveID() != "session-routing" {
		t.Fatalf("active hover card = %q, want session-routing", s.SessionHoverCards.Form.Scope.ActiveID())
	}

	// Click sole interactive action inside the floating RoleDialog -> records feedback and closes card.
	dialog, ok := tt.AccessByRole(ui.RoleDialog, navHoverCopy("zh-Hans", "SessionRoutingTitle"))
	if !ok || dialog.Bounds.W <= 0 || dialog.Bounds.H <= 0 {
		t.Fatalf("missing floating interactive SessionHoverCard RoleDialog: ok=%v bounds=%+v", ok, dialog.Bounds)
	}
	tt.Move(dialog.Bounds.X+dialog.Bounds.W/2, dialog.Bounds.Y+dialog.Bounds.H-28)
	tt.Frame()
	tt.ClickAt(dialog.Bounds.X+dialog.Bounds.W/2, dialog.Bounds.Y+dialog.Bounds.H-28)
	tt.Frame()
	if s.SessionHoverCards.Form.OpenCount != 1 || s.SessionHoverCards.Form.Scope.IsOpen() {
		t.Fatalf("in-card family action failed: openCount=%d isOpen=%v",
			s.SessionHoverCards.Form.OpenCount, s.SessionHoverCards.Form.Scope.IsOpen())
	}

	// Warm-handoff segmented control displays a visible row label alongside sibling settings rows.
	if !tt.HasText(navHoverCopy("zh-Hans", "WarmLabel")) {
		t.Fatal("ProjectNavigation-03 missing visible WarmLabel for warm-handoff segmented control")
	}

	// Toggle master switch off suppresses hover without affecting Module state.
	sw, ok := tt.AccessByRole(ui.RoleSwitch, navHoverCopy("zh-Hans", "EnableSlowHover"))
	if !ok {
		t.Fatal("missing EnableSlowHover switch")
	}
	tt.ClickAt(sw.Bounds.X+sw.Bounds.W/2, sw.Bounds.Y+sw.Bounds.H/2)
	tt.Frame()
	if s.SessionHoverCards.Form.Enabled || s.SessionHoverCards.Module.initialized {
		t.Fatal("slow hover switch leaked out of ProjectNavigation-03 detail state")
	}

	source := sessionHoverSource(&s.SessionHoverCards.Form)
	if !strings.Contains(source, "Disabled: true") || !strings.Contains(source, "hovercard.SlowOpenDelay") ||
		!strings.Contains(source, `orderedFields([]string{"node", "worktree", "git", "queue"})`) {
		t.Fatalf("unexpected generated hover source: %s", source)
	}
	if len(s.SessionHoverCards.Form.Fields) != 8 || s.SessionHoverCards.Form.Fields[6].id != "context" || s.SessionHoverCards.Form.Fields[7].id != "plan" {
		t.Fatalf("unexpected default hover field pool: %+v", s.SessionHoverCards.Form.Fields)
	}
	if allocations := testing.AllocsPerRun(20, func() { sessionHoverSource(&s.SessionHoverCards.Form) }); allocations != 0 {
		t.Fatal("unchanged hover card source regenerated on steady frames")
	}

	s.RestoreBrowserLocation("#components/module/projects-sessions")
	tt.Frame()
	if !s.SessionHoverCards.Module.Enabled {
		t.Fatal("module inherited detail's disabled hover setting")
	}
}

func TestProjectNavigationHoverCardsLayoutsAndEvidence(t *testing.T) {
	modes := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{"light", theme.AppearanceLight},
		{"dark", theme.AppearanceDark},
		{"black", theme.AppearanceBlack},
	}
	for _, appearance := range modes {
		for _, route := range []string{"ProjectNavigation-02", "ProjectNavigation-03"} {
			s := New()
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: appearance.mode}))
			s.RestoreBrowserLocation("#components/" + route)
			tt := ui.NewTesterWith(s.View, 1280, 1400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Advance(time.Second)

			if route == "ProjectNavigation-03" {
				sessTrigger, ok := tt.AccessByRole(ui.RoleButton, navHoverCopy("zh-Hans", "TriggerSession"))
				if !ok {
					t.Fatalf("%s: missing Session trigger button", appearance.name)
				}
				tt.Move(sessTrigger.Bounds.X+sessTrigger.Bounds.W/2, sessTrigger.Bounds.Y+sessTrigger.Bounds.H/2)
				tt.Advance(hovercard.SlowOpenDelay + 30*time.Millisecond)
				if s.SessionHoverCards.Form.Scope.ActiveID() != "session-routing" {
					t.Fatalf("%s: session card did not open", appearance.name)
				}
				wtTrigger, ok := tt.AccessByRole(ui.RoleButton, navHoverCopy("zh-Hans", "TriggerWorktree"))
				if !ok {
					t.Fatalf("%s: missing Worktree trigger button", appearance.name)
				}
				tt.Move(wtTrigger.Bounds.X+wtTrigger.Bounds.W/2, wtTrigger.Bounds.Y+wtTrigger.Bounds.H/2)
				tt.Advance(hovercard.SlowWarmDelay + 30*time.Millisecond)
				if s.SessionHoverCards.Form.Scope.ActiveID() != "wt-session-nav" {
					t.Fatalf("%s: worktree card did not open on warm handoff", appearance.name)
				}
			}

			if dir := os.Getenv("MILA_NAV_HOVER_EVIDENCE"); dir != "" {
				name := fmt.Sprintf("split-%s-%s.png", appearance.name, route)
				f, err := os.Create(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				err, closeErr := png.Encode(f, tt.Image()), f.Close()
				if err != nil || closeErr != nil {
					t.Fatalf("capture %s failed: %v %v", name, err, closeErr)
				}
				if route == "ProjectNavigation-02" {
					sw, ok := tt.AccessByRole(ui.RoleSwitch, navRowsCopy("zh-Hans", "ExpandedToggle"))
					if !ok {
						t.Fatalf("%s: missing ExpandedToggle switch", appearance.name)
					}
					tt.ClickAt(sw.Bounds.X+sw.Bounds.W/2, sw.Bounds.Y+sw.Bounds.H/2)
					tt.Advance(200 * time.Millisecond)
					expName := fmt.Sprintf("split-%s-%s-expanded.png", appearance.name, route)
					ef, err := os.Create(filepath.Join(dir, expName))
					if err != nil {
						t.Fatal(err)
					}
					err, closeErr = png.Encode(ef, tt.Image()), ef.Close()
					if err != nil || closeErr != nil {
						t.Fatalf("capture %s failed: %v %v", expName, err, closeErr)
					}
				}
			}
			s.Close()
		}
	}
}
