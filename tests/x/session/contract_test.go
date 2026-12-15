package session_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
)

func TestZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	mounted := ui.NewSignal(true)
	tone := ui.NewSignal(session.Idle)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(360), s.Padding(16), s.Gap(12)).Children(func() {
			ui.Show(mounted, func() {
				session.StatusDot(tone.Get, session.StatusOptions{}).Key("session-dot-idle")
			})
		})
	}, testkit.WithSize(420, 160))

	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	tone.Set(session.Unread)
	h.Frame()
	testkit.Settle(t, h, 120)
	testkit.AssertZeroIdleRepaints(t, h, 100)

	testkit.AssertCleanUnmount(t, h, mounted)
}

func TestPulsingReducedAndActiveCleanUnmount(t *testing.T) {
	t.Run("reduced-motion-zero-idle", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(16), s.Gap(12)).Children(func() {
				ui.Show(mounted, func() {
					session.StatusDot(func() session.Tone { return session.Running }, session.StatusOptions{}).Key("dot-running-reduced")
				})
			})
		}, testkit.WithSize(320, 140), testkit.WithReduceMotion(true))

		testkit.Settle(t, h, 120)
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)
	})

	t.Run("active-pulsing-unmount-stops-timers", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(16), s.Gap(12)).Children(func() {
				ui.Show(mounted, func() {
					session.StatusDot(func() session.Tone { return session.Running }, session.StatusOptions{}).Key("dot-running-active")
				})
			})
		}, testkit.WithSize(320, 140))

		h.SettleFrames(10)
		testkit.AssertCleanUnmount(t, h, mounted)
	})
}

func TestStaticNilTypedNilAndConstantClosures(t *testing.T) {
	var (
		nilStrSig  *ui.Signal[string]
		nilBoolSig *ui.Signal[bool]
		nilIntFn   func() int
	)
	reduced := ui.NewSignal(true)

	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8), s.Gap(4)).Children(func() {
				session.ProgramTag(nilStrSig, nilBoolSig)
				session.WorkerBadge(nilIntFn, session.WorkerBadgeOptions{})
				session.RunningBadge(nilIntFn, session.RunningBadgeOptions{})
				session.ShellBadge(nilIntFn, session.ShellBadgeOptions{})
				session.RuntimeTag(nil, session.RuntimeOptions{})
				session.StatusDot(nil, session.StatusOptions{})

				session.StatusDot(func() session.Tone { return session.Running }, session.StatusOptions{
					Unread: prop.True,
				})
				session.RuntimeTag(func() session.RuntimeKind { return session.RuntimeAgent }, session.RuntimeOptions{
					Profile: prop.Str("local"),
				})
				session.WorktreeBadge(func() string { return "feat" }, session.WorktreeOptions{
					Label: prop.Str("Worktree"),
				})
				session.RunningBadge(func() int { return 1 }, session.RunningBadgeOptions{})
				session.ShellBadge(func() int { return 3 }, session.ShellBadgeOptions{})
				session.WorkerBadge(func() int { return 4 }, session.WorkerBadgeOptions{
					Tone: func() session.WorkerBadgeTone { return session.WorkerActive },
				})
			})
		})
	}, testkit.WithSize(400, 320))
	h.Frame()
}

func TestSubtreeRTLPurePaintAndZeroIdleFrames(t *testing.T) {
	reduceSig := ui.NewSignal(false)
	disSig := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Column().
			Direction(ui.RightToLeft).
			Disabled(disSig).
			Style(s.Width(s.Fill), s.Padding(12), s.Gap(8)).
			Children(func() {
				theme.WithReducedMotion(reduceSig, func() {
					session.StatusDot(func() session.Tone { return session.Running }, session.StatusOptions{
						Unread:      prop.True,
						QueuePaused: prop.True,
					})
				})
			})
	}, testkit.WithSize(240, 120))
	tt := h.Tester

	tt.Frame()
	before := tt.Stats()
	tt.Advance(48 * time.Millisecond)
	after := tt.Stats()
	if after.Made != before.Made || after.Measured != before.Measured {
		t.Fatalf("pure-paint running dot mutated elements/layout: Made=%d Measured=%d", after.Made-before.Made, after.Measured-before.Measured)
	}

	reduceSig.Set(true)
	tt.Advance(120 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("ReduceMotion left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}

	reduceSig.Set(false)
	disSig.Set(true)
	tt.Advance(120 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("Disabled ancestor left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}

	disSig.Set(false)
	tt.Frame()
	tt.SetWindowHidden(true)
	tt.Advance(120 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("WindowHidden left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}

	tt.SetWindowHidden(false)
	tt.SetWindowActive(false)
	tt.Advance(120 * time.Millisecond)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("inactive window left idle work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
}

func TestQueriesOutsideWindowAndLocalizedInsideWindow(t *testing.T) {
	outText := session.StatusText(session.Running)
	if outText == "" {
		t.Fatal("StatusText outside window returned empty")
	}
	if col := session.UnreadColor(nil); !col.IsSet() {
		t.Fatalf("UnreadColor(nil) outside window returned unset color: %+v", col)
	}
	if ink := session.UnreadInk(nil, session.DotStandard); !ink.IsSet() {
		t.Fatalf("UnreadInk(nil, DotStandard) outside window returned unset color: %+v", ink)
	}

	var winText string
	var winUnreadColor s.Color
	h := testkit.New(t, func() {
		ui.Button("ReadLocale").OnClick(func() {
			winText = session.StatusText(session.Running)
			winUnreadColor = session.UnreadColor(nil)
		})
	}, testkit.WithSize(200, 120), testkit.WithMode(theme.AppearanceDark))
	h.Tester.SetLocale("en")
	if err := h.Tester.Click("ReadLocale"); err != nil {
		t.Fatal(err)
	}
	if winText == "" || winText == outText {
		t.Fatalf("en StatusText = %q (outside=%q)", winText, outText)
	}
	if want := h.Tokens().Peek().Accent.Green.Mark; winUnreadColor != want {
		t.Fatalf("UnreadColor(nil) inside dark window = %v, want %v", winUnreadColor, want)
	}
}
