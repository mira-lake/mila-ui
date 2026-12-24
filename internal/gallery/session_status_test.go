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
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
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
	clickNodeCenter(t, tt, ui.RolePopUpButton, sessionStatusCopy("zh-Hans", "State"))
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if s.SessionStatuses.Form.Tone.Peek() != string(session.Waiting) {
		t.Fatal("the native selector did not update the observed tone")
	}
	mustClick(t, tt, sessionStatusCopy("zh-Hans", "Reduced"))
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("the reduced-motion standard kept requesting frames")
	}
	if detail := s.sessionStatusDetail(); detail.BuildCode != nil || detail.resolveCode() != compiledExample("SessionStatus-01") {
		t.Fatalf("SessionStatus-01 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	s.RestoreBrowserLocation("#components/module/session-status")
	tt.Frame()
	if !s.SessionStatuses.Module.Unread.Peek() || s.SessionStatuses.Module.QueuePaused.Peek() || s.SessionStatuses.Module.Reduced.Peek() || s.SessionStatuses.Module.Tone.Peek() != string(session.Running) {
		t.Fatal("the module inherited the retained detail's settings")
	}
	s.RestoreBrowserLocation("#components")
	tt.Frame()
	s.RestoreBrowserLocation("#components/SessionStatus-01")
	tt.Frame()
	if s.SessionStatuses.Form.Tone.Peek() != string(session.Waiting) || !s.SessionStatuses.Form.QueuePaused.Peek() || !s.SessionStatuses.Form.Reduced.Peek() || s.SessionStatuses.Form.Unread.Peek() {
		t.Fatal("navigation lost the detail's original settings")
	}
	d := &s.SessionStatuses.Form
	d.Tone.Set(string(session.Running))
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
	if s.SessionRuntimeBadges.Form.Kind.Peek() != string(session.RuntimeShell) {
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
	if detail := s.sessionRuntimeBadgesDetail(); detail.BuildCode != nil || detail.resolveCode() != compiledExample("SessionStatus-02") {
		t.Fatalf("SessionStatus-02 expected static compiled example, dynamic=%v", detail.BuildCode != nil)
	}
	s.RestoreBrowserLocation("#components/module/session-status")
	tt.Frame()
	if s.SessionRuntimeBadges.Module.Kind.Peek() != string(session.RuntimeAgent) || !s.SessionRuntimeBadges.Module.Worktree.Peek() {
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
	badges.Kind.Set(string(session.RuntimeShell))
	badges.Profile.Set("pwsh")
	badges.WorkerCount.Set("120")
	badges.Worktree.Set(false)
	marker.QueuePaused.Set(true)
	marker.Tone.Set(string(session.Idle))
	tt.Frame()
	if !tt.HasText("pwsh") || !tt.HasText("99+") || tt.HasText("Agent") || !strings.Contains(strings.Join(tt.Texts(), "\n"), sessionStatusCopy("en", "QueuePausedShort")) {
		t.Fatalf("session update did not reach the row: %v", tt.Texts())
	}
	badges.WorkerCount.Set("0")
	tt.Frame()
	if tt.HasText("99+") {
		t.Fatal("empty worker count still visible")
	}
}

func TestSessionStatusCompactRowAndMonochromeLegend(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			t.Cleanup(s.Close)
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/SessionStatus-01")
			tt := newGalleryTester(t, s.View, 1280, 1600, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.SetLocale(locale)
			tt.Frame()

			for _, field := range []struct {
				role  ui.AccessRole
				label string
			}{
				{ui.RolePopUpButton, sessionStatusCopy(locale, "State")},
				{ui.RoleRadioGroup, navSettingsCopy(locale, "DotSemanticsTitle")},
				{ui.RoleRadioGroup, navSettingsCopy(locale, "DotSaturationTitle")},
			} {
				caption, visible := tt.Find(field.label)
				control, found := tt.AccessByRole(field.role, field.label)
				if !visible || !found || caption.H <= 0 || caption.Y+caption.H > control.Bounds.Y {
					t.Errorf("expected %q caption above control, got %v and %v", field.label, caption, control.Bounds)
				}
				if _, duplicate := tt.AccessByRole(ui.RoleText, field.label); duplicate {
					t.Errorf("caption %q repeats the control name as separate accessible text", field.label)
				}
			}

			title, okT := tt.Find(sessionStatusCopy(locale, "Sample"))
			tag, okP := tt.AccessByRole(ui.RoleGroup, i18n.TextFor(locale, "sessionProgramUnread", map[string]any{"program": "Codex"}))
			if !okT || !okP {
				t.Fatalf("missing sample row elements: title=%v tag=%v", okT, okP)
			}
			var sampleDot ui.AccessInfo
			var foundDot bool
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleStatus && !a.Offscreen && a.Bounds.Y >= tag.Bounds.Y-16 && a.Bounds.Y <= tag.Bounds.Y+tag.Bounds.H+16 {
					sampleDot = a
					foundDot = true
					break
				}
			}
			if !foundDot {
				t.Fatal("missing sample row status dot")
			}
			rowSpan := (sampleDot.Bounds.X + sampleDot.Bounds.W) - tag.Bounds.X
			if rowSpan > 421 || rowSpan < 260 {
				t.Fatalf("sample row span = %.1f DIP, want compact [260, 421] (tag=%.1f dot=%.1f..%.1f)",
					rowSpan, tag.Bounds.X, sampleDot.Bounds.X, sampleDot.Bounds.X+sampleDot.Bounds.W)
			}
			if title.X+title.W >= sampleDot.Bounds.X {
				t.Fatalf("sample title overlaps status dot: title=%.1f..%.1f dot=%.1f", title.X, title.X+title.W, sampleDot.Bounds.X)
			}
			if title.H > 26 {
				t.Fatalf("sample title wrapped unexpectedly at desktop width: h=%.1f", title.H)
			}

			// Standard saturation retains colored legend descriptions.
			if !tt.HasText(sessionStatusCopy(locale, string(session.Running))) || !tt.HasText(sessionStatusCopy(locale, string(session.Error))) {
				t.Fatal("standard saturation missing default colored legend entries")
			}

			ring := sessionStatusCopy(locale, string(session.Hibernated))
			for _, sat := range []struct{ key, id string }{
				{"DotSatSoft", "soft"},
				{"DotSatStandard", "standard"},
			} {
				mustClick(t, tt, navWorkbenchCopy(locale, sat.key))
				if got := s.SessionStatuses.Form.Saturation.Peek(); got != sat.id {
					t.Fatalf("saturation = %q, want %q", got, sat.id)
				}
				blank := sessionStatusCopy(locale, "Minimalidle")
				mustClick(t, tt, navWorkbenchCopy(locale, "DotSemMinimal"))
				if tt.HasExactText(ring) || !tt.HasExactText(blank) || tt.HasExactText(sessionStatusCopy(locale, string(session.Offline))) {
					t.Fatalf("%s: minimal mode must group resting states", sat.id)
				}
				mustClick(t, tt, navWorkbenchCopy(locale, "DotSemFull"))
				if !tt.HasExactText(ring) || tt.HasExactText(blank) || !tt.HasExactText(sessionStatusCopy(locale, string(session.Offline))) {
					t.Fatalf("%s: full mode must restore distinct hibernated and released marks", sat.id)
				}
			}

			// Monochrome saturation switches legend entries to state-first text without color prefixes.
			mustClick(t, tt, navWorkbenchCopy(locale, "DotSatMono"))
			tt.Frame()
			if s.SessionStatuses.Form.Saturation.Peek() != "mono" {
				t.Fatalf("saturation = %q, want mono", s.SessionStatuses.Form.Saturation.Peek())
			}
			for _, tone := range []session.Tone{session.Running, session.Waiting, session.Agents, session.Unread, session.Idle, session.Error} {
				if colored := sessionStatusCopy(locale, string(tone)); tt.HasText(colored) {
					t.Fatalf("monochrome legend still shows colored entry %q for tone %s", colored, tone)
				}
			}
			for _, tone := range sessionStatusTones {
				want := i18n.SessionStatusTextFor(locale, string(tone))
				if label := sessionStatusLegendText(locale, tone, session.DotFull, session.DotMonochrome); !strings.HasPrefix(label, want+" · ") || !tt.HasExactText(label) {
					t.Fatalf("monochrome legend missing state text %q for tone %s", want, tone)
				}
			}

			mustClick(t, tt, navWorkbenchCopy(locale, "DotSemMinimal"))
			for _, tone := range []session.Tone{session.Running, session.Waiting, session.Error, session.Unknown, session.Idle} {
				if !tt.HasExactText(sessionStatusCopy(locale, "Minimal"+string(tone))) {
					t.Fatalf("minimal legend missing %s", tone)
				}
			}
			if after, ok := tt.Find(sessionStatusCopy(locale, "Sample")); !ok || after != title {
				t.Fatalf("sample title moved in minimal mode: %v -> %v", title, after)
			}
			mustClick(t, tt, navWorkbenchCopy(locale, "DotSemFull"))
			// Live locale switch while in monochrome updates legend text reactively.
			other := "zh-Hans"
			if locale == "zh-Hans" {
				other = "en"
			}
			tt.SetLocale(other)
			tt.Frame()
			if !tt.HasExactText(sessionStatusLegendText(other, session.Error, session.DotFull, session.DotMonochrome)) {
				t.Fatalf("monochrome legend did not update on locale switch to %s", other)
			}
			tt.SetLocale(locale)
			tt.Frame()

			// Switching back to Standard restores the colored legend.
			mustClick(t, tt, navWorkbenchCopy(locale, "DotSatStandard"))
			tt.Frame()
			if !tt.HasText(sessionStatusCopy(locale, string(session.Error))) {
				t.Fatal("returning to standard saturation did not restore colored legend")
			}

			// Narrow 390 DIP layout keeps the sample row inside the viewport.
			tt.Resize(390, 1200)
			tt.Frame()
			narrowDot, ok := tt.AccessByRole(ui.RoleStatus, sampleDot.Name)
			if !ok || narrowDot.Offscreen || narrowDot.Bounds.Y >= 450 || narrowDot.Bounds.X < 0 || narrowDot.Bounds.W <= 0 || narrowDot.Bounds.X+narrowDot.Bounds.W > 390 {
				t.Fatalf("missing or clipped sample dot: %+v", narrowDot)
			}
		})
	}
}
