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

func TestSessionStatusStandardRegistrationAndOwnership(t *testing.T) {
	entry, ok := LookupCatalogCode("SessionStatus-01")
	if !ok || entry.Index != 251 || entry.Legacy || entry.NavigationGroup != "AI 协同与编排" || entry.NavigationModule != "会话状态" || len(sessionStatusTones) != 9 {
		t.Fatal("the session status standard is not discoverable")
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/SessionStatus-01")
	tt := ui.NewTester(s.View, 1280, 1100)
	mustClick(t, tt, sessionStatusCopy("zh-Hans", "Unread"))
	if s.SessionStatuses.Form.Unread || s.SessionStatuses.Module.initialized {
		t.Fatal("unread toggle did not stay within its original demonstration")
	}
	mustClick(t, tt, sessionStatusCopy("zh-Hans", "QueuePaused"))
	if !s.SessionStatuses.Form.QueuePaused || s.SessionStatuses.Module.QueuePaused {
		t.Fatal("queue paused toggle did not stay within its original demonstration")
	}
	mustClick(t, tt, sessionStatusCopy("zh-Hans", "State"))
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if s.SessionStatuses.Form.Tone != string(status.SessionWaiting) {
		t.Fatal("the native selector did not update the observed tone")
	}
	mustClick(t, tt, sessionStatusCopy("zh-Hans", "Reduced"))
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("the reduced-motion standard kept requesting frames")
	}
	source := sessionStatusSource(&s.SessionStatuses.Form)
	if !strings.Contains(source, `"waiting"`) || !strings.Contains(source, "Unread: false, QueuePaused: true, ReservePauseSlot: true, ReduceMotion: true") {
		t.Fatalf("usage did not match the demonstrated status: %s", source)
	}
	if allocations := testing.AllocsPerRun(20, func() { sessionStatusSource(&s.SessionStatuses.Form) }); allocations != 0 {
		t.Fatal("unchanged source regenerated on pointer or paint frames")
	}
	s.RestoreBrowserLocation("#components/module/session-status")
	tt.Frame()
	if !s.SessionStatuses.Module.Unread || s.SessionStatuses.Module.QueuePaused || s.SessionStatuses.Module.Reduced || s.SessionStatuses.Module.Tone != string(status.SessionRunning) {
		t.Fatal("the module inherited the retained detail's settings")
	}
	s.RestoreBrowserLocation("#components")
	tt.Frame()
	s.RestoreBrowserLocation("#components/SessionStatus-01")
	tt.Frame()
	if s.SessionStatuses.Form.Tone != string(status.SessionWaiting) || !s.SessionStatuses.Form.QueuePaused || !s.SessionStatuses.Form.Reduced || s.SessionStatuses.Form.Unread {
		t.Fatal("navigation lost the detail's original settings")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("the hidden state standard kept its breathing animation alive")
	}
}

func TestSessionRuntimeBadgesRegistrationAndOwnership(t *testing.T) {
	entry, ok := LookupCatalogCode("SessionStatus-02")
	if !ok || entry.Index != 793 || entry.Legacy || entry.NavigationGroup != "AI 协同与编排" || entry.NavigationModule != "会话状态" {
		t.Fatalf("SessionStatus-02 is not discoverable: ok=%v entry=%+v", ok, entry)
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/SessionStatus-02")
	tt := ui.NewTester(s.View, 1280, 1100)
	if !tt.HasText("Agent") || !tt.HasText("CLI") || !tt.HasText("Exec") || !tt.HasText("zsh") || !tt.HasText("pwsh") {
		t.Fatal("SessionStatus-02 is missing universal English runtime tags")
	}
	for _, key := range []string{"KindLabel", "WorkerToneLabel", "WorkerCountLabel"} {
		label := sessionRuntimeCopy("zh-Hans", key)
		if !tt.HasText(label) {
			t.Fatalf("SessionStatus-02 missing visible dropdown label %q", label)
		}
	}
	mustClick(t, tt, sessionRuntimeCopy("zh-Hans", "WorktreeToggle"))
	if s.SessionRuntimeBadges.Form.Worktree || s.SessionRuntimeBadges.Module.initialized {
		t.Fatal("worktree toggle leaked out of SessionStatus-02 form state")
	}
	kindTrigger, ok := tt.AccessByRole(ui.RolePopUpButton, sessionRuntimeCopy("zh-Hans", "KindLabel"))
	if !ok {
		t.Fatal("missing runtime kind popup button")
	}
	tt.ClickAt(kindTrigger.Bounds.X+kindTrigger.Bounds.W/2, kindTrigger.Bounds.Y+kindTrigger.Bounds.H/2)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if s.SessionRuntimeBadges.Form.Kind != string(status.RuntimeShell) {
		t.Fatalf("runtime selector = %q, want shell", s.SessionRuntimeBadges.Form.Kind)
	}
	if !tt.HasText(sessionRuntimeCopy("zh-Hans", "ProfileLabel")) {
		t.Fatal("SessionStatus-02 missing visible shell profile dropdown label after selecting Shell")
	}
	tt.SetLocale("en")
	tt.Frame()
	for _, key := range []string{"KindLabel", "ProfileLabel", "WorkerToneLabel", "WorkerCountLabel"} {
		label := sessionRuntimeCopy("en", key)
		if !tt.HasText(label) {
			t.Fatalf("SessionStatus-02 missing visible English dropdown label %q", label)
		}
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	source := sessionRuntimeSource(&s.SessionRuntimeBadges.Form)
	if !strings.Contains(source, `status.RuntimeShell`) || !strings.Contains(source, `Profile: "zsh"`) {
		t.Fatalf("unexpected generated runtime source: %s", source)
	}
	if allocations := testing.AllocsPerRun(20, func() { sessionRuntimeSource(&s.SessionRuntimeBadges.Form) }); allocations != 0 {
		t.Fatal("unchanged runtime source regenerated on pointer or paint frames")
	}
	s.RestoreBrowserLocation("#components/module/session-status")
	tt.Frame()
	if s.SessionRuntimeBadges.Module.Kind != string(status.RuntimeAgent) || !s.SessionRuntimeBadges.Module.Worktree {
		t.Fatal("the module inherited the retained detail's runtime badge settings")
	}
}

func TestSessionStatusStandardLayouts(t *testing.T) {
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
			for _, route := range []string{"SessionStatus-01", "SessionStatus-02", "module/session-status"} {
				s := New()
				s.ComponentsOnly = true
				s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: appearance.mode}))
				s.RestoreBrowserLocation("#components/" + route)
				tt := ui.NewTesterWith(s.View, width, 1100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.Advance(time.Second)
				wantText := sessionStatusCopy("zh-Hans", "Sample")
				if route == "SessionStatus-02" {
					wantText = sessionRuntimeCopy("zh-Hans", "Sample")
				}
				if !tt.HasText(wantText) {
					t.Fatalf("route %s (%s, %d): missing preview text %q", route, appearance.name, width, wantText)
				}
				if dir := os.Getenv("MILA_SESSION_STATUS_EVIDENCE"); dir != "" {
					tall := ui.NewTesterWith(s.View, width, 1500, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
					tall.Advance(time.Second)
					name := fmt.Sprintf("status-%d-%s-%s.png", width, appearance.name, strings.ReplaceAll(route, "/", "-"))
					f, err := os.Create(filepath.Join(dir, name))
					if err != nil {
						t.Fatal(err)
					}
					err, closeErr := png.Encode(f, tall.Image()), f.Close()
					if err != nil || closeErr != nil {
						t.Fatalf("capture failed: %v %v", err, closeErr)
					}
					if route == "SessionStatus-01" && width == 1280 {
						s.SessionStatuses.Form.QueuePaused = true
						tall.Frame()
						pName := fmt.Sprintf("status-%d-%s-SessionStatus-01-paused.png", width, appearance.name)
						pf, err := os.Create(filepath.Join(dir, pName))
						if err != nil {
							t.Fatal(err)
						}
						err, closeErr := png.Encode(pf, tall.Image()), pf.Close()
						if err != nil || closeErr != nil {
							t.Fatalf("paused capture failed: %v %v", err, closeErr)
						}
					}
				}
				s.Close()
			}
		}
	}
}
