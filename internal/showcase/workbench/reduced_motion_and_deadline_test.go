package workbench

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/meter"
)

func TestWorkbenchLiveReducedMotionToggleUnpinsControls(t *testing.T) {
	s := New()
	t.Cleanup(s.Close)

	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.View(Host{})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	// 1. Workspace shell mounted with ReduceMotion=true: toggling live to false
	// must unpin botChevron so collapsing animates instead of jumping immediately.
	botBtn, ok := tt.Find("Bot")
	if !ok {
		t.Fatal("missing Bot section header")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: false})
	tt.Frame()
	tt.ClickAt(botBtn.Center())
	if !workbenchPending(tt) {
		t.Fatal("expected Bot chevron animation after switching ReduceMotion from true to false")
	}
	// Switching back to ReduceMotion=true must jump/settle active motion.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Frame()

	// 2. Settings shell mounted while ReduceMotion=true: Replay is blocked while
	// reduced, starts playing once ReduceMotion toggles live to false, and stops
	// immediately when toggled back to true.
	s.openSettings()
	s.settings.activePage = settingsPageInterface
	s.workspaceChanged()
	tt.Frame()
	tt.Frame()

	replay, ok := tt.AccessByRole(ui.RoleButton, "Replay")
	if !ok {
		t.Fatal("missing Settings Interface Replay button")
	}
	tt.ClickAt(replay.Bounds.Center())
	tt.Frame()
	if s.settings.iface.sidebarDemo.run.Peek() != nil {
		t.Fatal("sidebar micro-demo should stay stopped while ReduceMotion is true")
	}

	tt.SetPreferences(ui.Preferences{ReduceMotion: false})
	tt.Frame()
	tt.ClickAt(replay.Bounds.Center())
	tt.Frame()
	if s.settings.iface.sidebarDemo.run.Peek() == nil {
		t.Fatal("sidebar micro-demo remained pinned to mount-time ReduceMotion=true after live toggle to false")
	}

	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if s.settings.iface.sidebarDemo.run.Peek() != nil {
		t.Fatal("sidebar micro-demo should stop immediately when ReduceMotion toggles live back to true")
	}
}

func TestSessionDeadlineReturnsEarliestActiveDeadline(t *testing.T) {
	base := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	earlier := base.Add(2 * time.Second)
	later := base.Add(5 * time.Second)

	makeState := func(hasScript bool, turnDue time.Time, phase meter.ContextCompactionPhase, compactReqID string, compactDue time.Time) *sessionViewState {
		st := &sessionViewState{
			compactReqID: compactReqID,
			compactDue:   compactDue,
		}
		st.working.turn = ui.NewSignal(&sessionTurn{due: turnDue})
		if hasScript {
			st.script = &replyScript{}
		}
		st.compaction = ui.NewSignal(&meter.ContextCompaction{Phase: phase})
		return st
	}

	// Both active: compactDue earlier than turn.due -> must return compactDue (not skip it).
	st := makeState(true, later, meter.ContextCompactionRunning, "req-1", earlier)
	if got := st.sessionDeadline(); !got.Equal(earlier) {
		t.Fatalf("both active (compact earlier): got %v, want %v", got, earlier)
	}

	// Both active: turn.due earlier than compactDue -> must return turn.due.
	st = makeState(true, earlier, meter.ContextCompactionRunning, "req-1", later)
	if got := st.sessionDeadline(); !got.Equal(earlier) {
		t.Fatalf("both active (turn earlier): got %v, want %v", got, earlier)
	}

	// Script active with zero turn.due, compaction running -> must return compactDue.
	st = makeState(true, time.Time{}, meter.ContextCompactionRunning, "req-1", earlier)
	if got := st.sessionDeadline(); !got.Equal(earlier) {
		t.Fatalf("script zero due + compaction running: got %v, want %v", got, earlier)
	}

	// Script active, compaction idle with stale compactDue -> must return turn.due.
	st = makeState(true, later, meter.ContextCompactionIdle, "req-1", earlier)
	if got := st.sessionDeadline(); !got.Equal(later) {
		t.Fatalf("compaction idle: got %v, want %v", got, later)
	}

	// Only compaction running -> returns compactDue.
	st = makeState(false, later, meter.ContextCompactionRunning, "req-1", earlier)
	if got := st.sessionDeadline(); !got.Equal(earlier) {
		t.Fatalf("compaction only: got %v, want %v", got, earlier)
	}

	// Nothing active -> zero time.
	st = makeState(false, later, meter.ContextCompactionIdle, "", earlier)
	if got := st.sessionDeadline(); !got.IsZero() {
		t.Fatalf("nothing active: got %v, want zero", got)
	}
}
