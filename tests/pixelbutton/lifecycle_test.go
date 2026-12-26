package pixelbutton_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/pixelbutton"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestAttachedFieldsCleanupOnBranchUnmount(t *testing.T) {
	t.Run("SummaryFieldContainer", func(t *testing.T) {
		attached := ui.NewSignal(true)
		deadReads := 0
		activeReads := 0
		branch := 0

		tt := testkit.New(t, func() {
			host := ui.Box().Style(s.Width(120), s.Height(32))
			ui.Show(attached, func() {
				branch++
				myBranch := branch
				pixelbutton.SummaryField(host, func() bool {
					if myBranch < branch || !attached.Peek() {
						deadReads++
					} else {
						activeReads++
					}
					return true
				})
			})
		}, testkit.WithSize(180, 80))

		// Mount and unmount several times; each unmounted branch must stop completely.
		for range 3 {
			tt.Advance(120 * time.Millisecond)
			attached.Set(false)
			tt.Frame()
			deadBefore := deadReads
			tt.Advance(500 * time.Millisecond)
			if deadReads != deadBefore {
				t.Fatalf("unmounted SummaryField branch still polled running reader: %d extra calls", deadReads-deadBefore)
			}
			if testkit.MotionPending(tt) {
				t.Fatalf("unmounted SummaryField left pending motion: frame=%t anim=%t timers=%d",
					tt.FrameRequested(), tt.Animating(), tt.Timers())
			}
			attached.Set(true)
			tt.Frame()
		}
		if activeReads == 0 {
			t.Fatal("active SummaryField never read running state")
		}
	})

	t.Run("RetryFieldContainer", func(t *testing.T) {
		retrying := ui.NewSignal(true)
		tt := testkit.New(t, func() {
			host := ui.Box().Style(s.Width(120), s.Height(32), s.Background(s.RGB(20, 20, 20)))
			ui.Show(retrying, func() {
				pixelbutton.RetryField(host)
			})
		}, testkit.WithSize(180, 80), testkit.WithMode(theme.AppearanceDark))

		if !testkit.MotionPending(tt) {
			t.Fatal("mounted RetryField did not animate")
		}
		retrying.Set(false)
		tt.Frame()
		if testkit.MotionPending(tt) {
			t.Fatalf("unmounted RetryField kept requesting frames: frame=%t anim=%t timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
		settled := bytes.Clone(tt.Image().Pix)
		tt.Advance(400 * time.Millisecond)
		if !bytes.Equal(settled, tt.Image().Pix) || testkit.MotionPending(tt) {
			t.Fatal("unmounted RetryField continued painting after branch unmount")
		}
	})

	t.Run("LeafTextDirectDrawLifecycle", func(t *testing.T) {
		branchA := ui.NewSignal(true)
		branchB := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			txt := ui.Text("Status").Style(s.Padding(6))
			ui.Show(branchA, func() {
				pixelbutton.RetryField(txt)
			})
			ui.Show(branchB, func() {
				pixelbutton.RetryField(txt)
			})
		}, testkit.WithSize(160, 60), testkit.WithMode(theme.AppearanceDark))

		if !testkit.MotionPending(tt) {
			t.Fatal("leaf RetryField A did not animate")
		}
		// Attach B before unmounting A: unmounting A must NOT clobber B.
		branchB.Set(true)
		tt.Frame()
		branchA.Set(false)
		tt.Frame()
		if !testkit.MotionPending(tt) {
			t.Fatal("unmounting superseded leaf RetryField A cleared active RetryField B")
		}
		// Now unmount B: leaf target must stop animating cleanly.
		branchB.Set(false)
		tt.Frame()
		if testkit.MotionPending(tt) {
			t.Fatalf("unmounting last leaf RetryField left motion pending: frame=%t anim=%t timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
	})
}

func TestHoverRecoversAfterStillness(t *testing.T) {
	checkHoverAnimates := func(t *testing.T, tt *testkit.Harness, pt ui.Point, label string) {
		t.Helper()
		// Nudge pointer inside target without leaving it.
		tt.MoveTo(ui.Point{X: pt.X + 2, Y: pt.Y})
		tt.Advance(40 * time.Millisecond)
		before := bytes.Clone(tt.Image().Pix)
		tt.Advance(300 * time.Millisecond)
		if bytes.Equal(before, tt.Image().Pix) {
			t.Fatalf("%s: hover animation did not resume while pointer remained inside", label)
		}
	}

	t.Run("ReducedMotionAndWindowActiveAndDisabled", func(t *testing.T) {
		reduced := ui.NewSignal(false)
		disabled := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			theme.WithReducedMotion(reduced, func() {
				ui.Column().Style(s.Padding(14)).Children(func() {
					pixelbutton.Button("Compact", pixelbutton.Options{
						Style: button.Style{Size: button.Small},
					}).Style(s.MinWidth(140)).Disabled(disabled)
				})
			})
		}, testkit.WithSize(220, 90), testkit.WithMode(theme.AppearanceDark))

		r := tt.MustAccessByRole(ui.RoleButton, "Compact").Bounds
		center := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
		tt.MoveTo(center)
		tt.Advance(60 * time.Millisecond)

		// 1. Reduced motion on -> off.
		reduced.Set(true)
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		reduced.Set(false)
		tt.Frame()
		checkHoverAnimates(t, tt, center, "reduced motion")

		// 2. Window inactive -> active.
		tt.SetWindowActive(false)
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		tt.SetWindowActive(true)
		tt.Frame()
		checkHoverAnimates(t, tt, center, "window active")

		// 3. Disabled -> enabled while pointer stays inside.
		disabled.Set(true)
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		disabled.Set(false)
		tt.Frame()
		checkHoverAnimates(t, tt, center, "disabled")

		// 4. Leaving while disabled must not falsely resume hover on re-enable.
		disabled.Set(true)
		tt.Frame()
		tt.MoveTo(ui.Point{X: 2, Y: 2})
		tt.Frame()
		disabled.Set(false)
		tt.Frame()
		tt.Advance(1200 * time.Millisecond)
		if testkit.MotionPending(tt) {
			t.Fatalf("hover falsely resumed after pointer left while disabled: frame=%t anim=%t timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
	})

	t.Run("SummaryFieldRunningCycle", func(t *testing.T) {
		running := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(14)).Children(func() {
				box := ui.Box().Style(s.Width(140), s.Height(32)).Label("Target")
				pixelbutton.SummaryField(box, running)
			})
		}, testkit.WithSize(220, 90), testkit.WithMode(theme.AppearanceDark))

		r := tt.MustFind("Target")
		center := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
		tt.MoveTo(center)
		tt.Advance(60 * time.Millisecond)

		running.Set(true)
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		running.Set(false)
		tt.Frame()
		checkHoverAnimates(t, tt, center, "SummaryField running")
	})
}

func TestSummaryGlyphBusyKeepsWidthStable(t *testing.T) {
	busy := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Padding(12), s.Align(s.Center)).Children(func() {
			pixelbutton.Button("Run", pixelbutton.Options{
				SummaryGlyph: true,
				Style:        button.Style{Size: button.Small, Busy: busy.Get},
			})
			ui.Text("After")
		})
	}, testkit.WithSize(240, 80))

	idleBtn := tt.MustAccessByRole(ui.RoleButton, "Run").Bounds
	idleAfter := tt.MustFind("After")

	busy.Set(true)
	tt.Frame()
	busyBtn := tt.MustAccessByRole(ui.RoleButton, "Run").Bounds
	busyAfter := tt.MustFind("After")

	if busyBtn.W != idleBtn.W || busyAfter.X != idleAfter.X {
		t.Fatalf("SummaryGlyph shifted layout on Busy: idleBtn=%v busyBtn=%v idleAfterX=%v busyAfterX=%v",
			idleBtn.W, busyBtn.W, idleAfter.X, busyAfter.X)
	}

	busy.Set(false)
	tt.Frame()
	restBtn := tt.MustAccessByRole(ui.RoleButton, "Run").Bounds
	restAfter := tt.MustFind("After")
	if restBtn.W != idleBtn.W || restAfter.X != idleAfter.X {
		t.Fatalf("SummaryGlyph did not preserve layout after Busy: idle=%v rest=%v", idleBtn.W, restBtn.W)
	}
}

func TestSummaryFieldInvalidTargetSkipsReaderAndWindowContext(t *testing.T) {
	calls := 0
	running := func() bool {
		calls++
		return true
	}

	// Zero element outside any active window context must be a safe no-op.
	pixelbutton.SummaryField(ui.Element{}, running)
	if calls != 0 {
		t.Fatalf("SummaryField on zero element outside window invoked running %d times, want 0", calls)
	}

	// Zero element and unmounted element inside a window must also skip running.
	mounted := ui.NewSignal(true)
	var host ui.Element
	tt := testkit.New(t, func() {
		pixelbutton.SummaryField(ui.Element{}, running)
		ui.Show(mounted, func() {
			host = ui.Box().Style(s.Width(60), s.Height(24))
		})
	}, testkit.WithSize(120, 60))

	if calls != 0 {
		t.Fatalf("SummaryField on zero element inside window invoked running %d times, want 0", calls)
	}
	mounted.Set(false)
	tt.Frame()
	if host.Valid() {
		t.Fatal("expected unmounted host element to be invalid")
	}
	pixelbutton.SummaryField(host, running)
	if calls != 0 {
		t.Fatalf("SummaryField on unmounted element invoked running %d times, want 0", calls)
	}
}

func TestPointerHoldPlusKeyActivationMatchesNativeButton(t *testing.T) {
	run := func(native bool) int {
		clicks := 0
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				if native {
					ui.Button("Act").OnClick(func() { clicks++ })
				} else {
					pixelbutton.Button("Act", pixelbutton.Options{}).OnClick(func() { clicks++ })
				}
			})
		}, testkit.WithSize(160, 80))
		r := tt.MustAccessByRole(ui.RoleButton, "Act").Bounds
		pt := r.Center()
		tt.Press(pt, 0)
		tt.Key(0, ui.KeySpace)
		tt.Release(pt)
		return clicks
	}
	nativeClicks := run(true)
	pixelClicks := run(false)
	if pixelClicks != nativeClicks {
		t.Fatalf("pixelbutton clicks=%d diverged from native ui.Button clicks=%d", pixelClicks, nativeClicks)
	}
}
