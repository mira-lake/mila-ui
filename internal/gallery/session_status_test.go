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
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/SessionStatus-01")
	tt := newGalleryTester(t, s.View, 1280, 1100)
	mustClick(t, tt, sessionStatusCopy("zh-Hans", "Unread"))
	if s.SessionStatuses.Form.Unread.Peek() || s.SessionStatuses.Module.initialized {
		t.Fatal("unread toggle did not stay within its original demonstration")
	}
	mustClick(t, tt, sessionStatusCopy("zh-Hans", "QueuePaused"))
	if !s.SessionStatuses.Form.QueuePaused.Peek() || s.SessionStatuses.Module.initialized {
		t.Fatal("queue paused toggle did not stay within its original demonstration")
	}
	mustClick(t, tt, sessionStatusCopy("zh-Hans", "State"))
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if s.SessionStatuses.Form.Tone.Peek() != string(status.SessionWaiting) {
		t.Fatal("the native selector did not update the observed tone")
	}
	mustClick(t, tt, sessionStatusCopy("zh-Hans", "Reduced"))
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("the reduced-motion standard kept requesting frames")
	}
	source := sessionStatusSource(&s.SessionStatuses.Form)
	if !strings.Contains(source, `"waiting"`) ||
		!strings.Contains(source, "Unread: prop.False, QueuePaused: prop.True, ReservePauseSlot: true") ||
		!strings.Contains(source, "theme.WithReducedMotion(ui.NewSignal(true), func() {") {
		t.Fatalf("usage did not match the demonstrated status: %s", source)
	}
	if allocations := testing.AllocsPerRun(20, func() { sessionStatusSource(&s.SessionStatuses.Form) }); allocations != 0 {
		t.Fatal("unchanged source regenerated on pointer or paint frames")
	}
	s.RestoreBrowserLocation("#components/module/session-status")
	tt.Frame()
	if !s.SessionStatuses.Module.Unread.Peek() || s.SessionStatuses.Module.QueuePaused.Peek() || s.SessionStatuses.Module.Reduced.Peek() || s.SessionStatuses.Module.Tone.Peek() != string(status.SessionRunning) {
		t.Fatal("the module inherited the retained detail's settings")
	}
	s.RestoreBrowserLocation("#components")
	tt.Frame()
	s.RestoreBrowserLocation("#components/SessionStatus-01")
	tt.Frame()
	if s.SessionStatuses.Form.Tone.Peek() != string(status.SessionWaiting) || !s.SessionStatuses.Form.QueuePaused.Peek() || !s.SessionStatuses.Form.Reduced.Peek() || s.SessionStatuses.Form.Unread.Peek() {
		t.Fatal("navigation lost the detail's original settings")
	}
	d := &s.SessionStatuses.Form
	d.Tone.Set(string(status.SessionRunning))
	d.QueuePaused.Set(false)
	d.Reduced.Set(false)
	tt.Frame()
	assertRunning := func() {
		t.Helper()
		frames := tt.Stats().Frames
		tt.Advance(400 * time.Millisecond)
		if tt.Stats().Frames <= frames+1 || !galleryPending(tt) {
			t.Fatal("running status did not animate while visible")
		}
	}
	assertRunning()
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("the hidden state standard kept its breathing animation alive")
	}
	s.RestoreBrowserLocation("#components/SessionStatus-01")
	tt.Frame()
	assertRunning()
}

func TestSessionRuntimeBadgesRegistrationAndOwnership(t *testing.T) {
	entry, ok := LookupCatalogCode("SessionStatus-02")
	if !ok || entry.Index != 793 || entry.Legacy || entry.NavigationGroup != "AI 协同与编排" || entry.NavigationModule != "会话状态" {
		t.Fatalf("SessionStatus-02 is not discoverable: ok=%v entry=%+v", ok, entry)
	}
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/SessionStatus-02")
	tt := newGalleryTester(t, s.View, 1280, 1100)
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
	if s.SessionRuntimeBadges.Form.Worktree.Peek() || s.SessionRuntimeBadges.Module.initialized {
		t.Fatal("worktree toggle leaked out of SessionStatus-02 form state")
	}
	kindTrigger, ok := tt.AccessByRole(ui.RolePopUpButton, sessionRuntimeCopy("zh-Hans", "KindLabel"))
	if !ok {
		t.Fatal("missing runtime kind popup button")
	}
	tt.ClickAt(ui.Point{X: kindTrigger.Bounds.X + kindTrigger.Bounds.W/2, Y: kindTrigger.Bounds.Y + kindTrigger.Bounds.H/2})
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if s.SessionRuntimeBadges.Form.Kind.Peek() != string(status.RuntimeShell) {
		t.Fatalf("runtime selector = %q, want shell", s.SessionRuntimeBadges.Form.Kind.Peek())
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
	if !strings.Contains(source, `status.RuntimeShell`) || !strings.Contains(source, `Profile: prop.Str("zsh")`) {
		t.Fatalf("unexpected generated runtime source: %s", source)
	}
	if allocations := testing.AllocsPerRun(20, func() { sessionRuntimeSource(&s.SessionRuntimeBadges.Form) }); allocations != 0 {
		t.Fatal("unchanged runtime source regenerated on pointer or paint frames")
	}
	s.RestoreBrowserLocation("#components/module/session-status")
	tt.Frame()
	if s.SessionRuntimeBadges.Module.Kind.Peek() != string(status.RuntimeAgent) || !s.SessionRuntimeBadges.Module.Worktree.Peek() {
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
				tt := newGalleryTester(t, s.View, float32(width), 1100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.Advance(time.Second)
				wantText := sessionStatusCopy("zh-Hans", "Sample")
				if route == "SessionStatus-02" {
					wantText = sessionRuntimeCopy("zh-Hans", "Sample")
				}
				if !tt.HasText(wantText) {
					t.Fatalf("route %s (%s, %d): missing preview text %q", route, appearance.name, width, wantText)
				}
				if dir := os.Getenv("MILA_SESSION_STATUS_EVIDENCE"); dir != "" {
					tall := tt
					tall.Resize(float32(width), 1500)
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
						s.SessionStatuses.Form.QueuePaused.Set(true)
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
				tt.Close()
				s.Close()
			}
		}
	}
}

func TestSessionDemoLiveBindings(t *testing.T) {
	var marker sessionStatusDemo
	var badges sessionRuntimeBadgesDemo
	tt := newGalleryTester(t, func() {
		ui.Column().Children(func() {
			renderSessionStatus(&marker)
			renderSessionRuntimeBadges(&badges)
		})
	}, 720, 280, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	if !tt.HasText("Agent") {
		t.Fatal("missing agent tag")
	}
	badges.Kind.Set(string(status.RuntimeShell))
	badges.Profile.Set("pwsh")
	badges.WorkerCount.Set("120")
	badges.Worktree.Set(false)
	marker.QueuePaused.Set(true)
	marker.Tone.Set(string(status.SessionIdle))
	tt.Frame()
	if !tt.HasText("pwsh") || !tt.HasText("99+") || tt.HasText("Agent") || !strings.Contains(strings.Join(tt.Texts(), "\n"), sessionStatusCopy("en", "QueuePausedShort")) {
		t.Fatalf("session update did not reach the row: %v", tt.Texts())
	}
	if source := sessionRuntimeSource(&badges); strings.Contains(source, "SessionWorktreeBadge") || !strings.Contains(source, "SessionWorkerBadge(120,") {
		t.Fatalf("runtime source did not follow the row: %s", source)
	}
	badges.WorkerCount.Set("0")
	tt.Frame()
	if tt.HasText("99+") {
		t.Fatal("empty worker count still visible")
	}
}
