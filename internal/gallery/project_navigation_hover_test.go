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

func TestProjectNavigationHoverCardsRegistrationAndOwnership(t *testing.T) {
	entry, ok := LookupCatalogCode("ProjectNavigation-02")
	if !ok || entry.Index != 794 || entry.Legacy || entry.NavigationGroup != "AI 组件" || entry.NavigationModule != "项目与会话导航" {
		t.Fatalf("ProjectNavigation-02 not discoverable: ok=%v entry=%+v", ok, entry)
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/ProjectNavigation-02")
	tt := ui.NewTester(s.View, 1280, 1200)
	if !tt.HasText(navHoverCopy("zh-Hans", "SessionRoutingTitle")) || !tt.HasText("feat/session-nav") {
		t.Fatal("ProjectNavigation-02 preview rows missing")
	}

	// Hover a session row for 380ms slow dwell -> opens interactive SessionHoverCard beside the pane.
	rowBounds, ok := tt.Find(navHoverCopy("zh-Hans", "SessionRoutingTitle"))
	if !ok {
		t.Fatal("missing routing session row")
	}
	tt.Move(rowBounds.X+rowBounds.W/2, rowBounds.Y+rowBounds.H/2)
	tt.Advance(hovercard.SlowOpenDelay + 30*time.Millisecond)
	if s.SessionHoverCards.Form.Scope.ActiveID() != "session-routing" {
		t.Fatalf("active hover card = %q, want session-routing", s.SessionHoverCards.Form.Scope.ActiveID())
	}

	// Click the sole interactive action inside the open floating RoleDialog -> records feedback and closes card.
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

	// Toggle master switch off suppresses hover without affecting Module state.
	sw, ok := tt.AccessByRole(ui.RoleSwitch, navHoverCopy("zh-Hans", "EnableSlowHover"))
	if !ok {
		t.Fatal("missing EnableSlowHover switch")
	}
	tt.ClickAt(sw.Bounds.X+sw.Bounds.W/2, sw.Bounds.Y+sw.Bounds.H/2)
	tt.Frame()
	if s.SessionHoverCards.Form.Enabled || s.SessionHoverCards.Module.initialized {
		t.Fatal("slow hover switch leaked out of ProjectNavigation-02 detail state")
	}

	source := sessionHoverSource(&s.SessionHoverCards.Form)
	if !strings.Contains(source, "Disabled: true") || !strings.Contains(source, "hovercard.SlowOpenDelay") {
		t.Fatalf("unexpected generated hover source: %s", source)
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
		for _, width := range []int{390, 1280} {
			s := New()
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: appearance.mode}))
			s.RestoreBrowserLocation("#components/ProjectNavigation-02")
			tt := ui.NewTesterWith(s.View, width, 1500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Advance(time.Second)
			if !tt.HasText(navHoverCopy("zh-Hans", "SessionRoutingTitle")) {
				t.Fatalf("%s/%d: missing ProjectNavigation-02 preview", appearance.name, width)
			}
			if dir := os.Getenv("MILA_NAV_HOVER_EVIDENCE"); dir != "" {
				save := func(name string) {
					f, err := os.Create(filepath.Join(dir, name))
					if err != nil {
						t.Fatal(err)
					}
					err, closeErr := png.Encode(f, tt.Image()), f.Close()
					if err != nil || closeErr != nil {
						t.Fatalf("capture %s failed: %v %v", name, err, closeErr)
					}
				}
				save(fmt.Sprintf("navhover-%d-%s-rest.png", width, appearance.name))
				if width == 1280 {
					row, ok := tt.Find(navHoverCopy("zh-Hans", "SessionRoutingTitle"))
					if !ok {
						t.Fatalf("%s/1280: missing session trigger row", appearance.name)
					}
					tt.Move(row.X+row.W/2, row.Y+row.H/2)
					tt.Advance(hovercard.SlowOpenDelay + 30*time.Millisecond)
					if s.SessionHoverCards.Form.Scope.ActiveID() != "session-routing" {
						t.Fatalf("%s/1280: session card did not open", appearance.name)
					}
					save(fmt.Sprintf("navhover-%d-%s-session-open.png", width, appearance.name))

					wt, ok := tt.Find("feat/session-nav")
					if !ok {
						t.Fatalf("%s/1280: missing worktree trigger row", appearance.name)
					}
					tt.Move(wt.X+wt.W/2, wt.Y+wt.H/2)
					tt.Advance(hovercard.SlowWarmDelay + 30*time.Millisecond)
					if s.SessionHoverCards.Form.Scope.ActiveID() != "wt-session-nav" {
						t.Fatalf("%s/1280: worktree card did not open on warm handoff", appearance.name)
					}
					save(fmt.Sprintf("navhover-%d-%s-worktree-open.png", width, appearance.name))
				}
			} else if width == 1280 {
				row, ok := tt.Find(navHoverCopy("zh-Hans", "SessionRoutingTitle"))
				if !ok {
					t.Fatalf("%s/1280: missing session trigger row", appearance.name)
				}
				tt.Move(row.X+row.W/2, row.Y+row.H/2)
				tt.Advance(hovercard.SlowOpenDelay + 30*time.Millisecond)
				if s.SessionHoverCards.Form.Scope.ActiveID() != "session-routing" {
					t.Fatalf("%s/1280: session card did not open", appearance.name)
				}
				wt, ok := tt.Find("feat/session-nav")
				if !ok {
					t.Fatalf("%s/1280: missing worktree trigger row", appearance.name)
				}
				tt.Move(wt.X+wt.W/2, wt.Y+wt.H/2)
				tt.Advance(hovercard.SlowWarmDelay + 30*time.Millisecond)
				if s.SessionHoverCards.Form.Scope.ActiveID() != "wt-session-nav" {
					t.Fatalf("%s/1280: worktree card did not open on warm handoff", appearance.name)
				}
			}
			s.Close()
		}
	}
}
