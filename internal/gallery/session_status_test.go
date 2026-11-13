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
)

func TestSessionStatusStandardRegistrationAndOwnership(t *testing.T) {
	entry, ok := LookupCatalogCode("SessionStatus-01")
	if !ok || entry.Index != 251 || entry.Legacy || entry.NavigationGroup != "视觉标准" || entry.NavigationModule != "会话状态" || len(sessionStatusTones) != 9 {
		t.Fatal("the nine-tone standard is not discoverable")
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
	if !strings.Contains(source, `"waiting"`) || !strings.Contains(source, "Unread: false, ReduceMotion: true") {
		t.Fatal("usage did not match the demonstrated status")
	}
	if allocations := testing.AllocsPerRun(20, func() { sessionStatusSource(&s.SessionStatuses.Form) }); allocations != 0 {
		t.Fatal("unchanged source regenerated on pointer or paint frames")
	}
	s.RestoreBrowserLocation("#components/module/session-status")
	tt.Frame()
	if !s.SessionStatuses.Module.Unread || s.SessionStatuses.Module.Reduced || s.SessionStatuses.Module.Tone != string(status.SessionRunning) {
		t.Fatal("the module inherited the retained detail's settings")
	}
	s.RestoreBrowserLocation("#components")
	tt.Frame()
	s.RestoreBrowserLocation("#components/SessionStatus-01")
	tt.Frame()
	if s.SessionStatuses.Form.Tone != string(status.SessionWaiting) || !s.SessionStatuses.Form.Reduced || s.SessionStatuses.Form.Unread {
		t.Fatal("navigation lost the detail's original settings")
	}
	s.RestoreBrowserLocation("#components/Button-01")
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("the hidden state standard kept its breathing animation alive")
	}
}

func TestSessionStatusStandardLayouts(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []int{390, 1280} {
			for _, route := range []string{"SessionStatus-01", "module/session-status", "SessionSidebar-01"} {
				s := New()
				s.ComponentsOnly, s.Dark = true, dark
				s.RestoreBrowserLocation("#components/" + route)
				tt := ui.NewTesterWith(s.View, width, 1100, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.Advance(time.Second)
				if route != "SessionSidebar-01" && !tt.HasText(sessionStatusCopy("zh-Hans", "Sample")) {
					t.Fatal("the actual standard preview is missing")
				}
				if dir := os.Getenv("MILA_SESSION_STATUS_EVIDENCE"); dir != "" {
					name := fmt.Sprintf("status-%d-dark%t-%s.png", width, dark, strings.ReplaceAll(route, "/", "-"))
					f, err := os.Create(filepath.Join(dir, name))
					if err != nil {
						t.Fatal(err)
					}
					err, closeErr := png.Encode(f, tt.Image()), f.Close()
					if err != nil || closeErr != nil {
						t.Fatalf("capture failed: %v %v", err, closeErr)
					}
				}
				s.Close()
			}
		}
	}
}
