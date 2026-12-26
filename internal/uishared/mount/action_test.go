package mount

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSchedulerLiveDisabledAndAncestorDisabled(t *testing.T) {
	t.Run("enabled and independent host change", func(t *testing.T) {
		for _, changeHost := range []bool{false, true} {
			var actions, changes int
			ranSig := ui.NewSignal(0)
			built := false
			tt := newTester(t, func() {
				host := ui.Box().Style(s.Width(40), s.Height(40)).OnChange(func() { changes++ })
				sched := NewScheduler(host)
				sched.Schedule(func() {
					if !built {
						t.Error("action ran before the build finished")
					}
					actions++
					ranSig.Set(actions)
				})
				if changeHost {
					host.SetChanged()
				}
				built = true
			})
			tt.Frame()
			wantChanges := 0
			if changeHost {
				wantChanges = 1
			}
			if actions != 1 || changes != wantChanges || ranSig.Peek() != 1 {
				t.Fatalf("changeHost=%v: (actions=%d, changes=%d, sig=%d), want (1, %d, 1)",
					changeHost, actions, changes, ranSig.Peek(), wantChanges)
			}
		}
	})

	t.Run("disabled reader suppresses between Schedule and Post", func(t *testing.T) {
		disabled := ui.NewSignal(false)
		var sched *Scheduler
		ran := 0
		tt := newTester(t, func() {
			host := ui.Box().Style(s.Width(40), s.Height(40)).Disabled(disabled)
			sched = NewScheduler(host, SchedulerOptions{Disabled: disabled})
		})

		sched.Schedule(func() { ran++ })
		disabled.Set(true)
		tt.Frame()
		if ran != 0 {
			t.Fatalf("action ran after Disabled became true before Post: %d", ran)
		}
		if !sched.Disabled() {
			t.Fatal("Scheduler.Disabled() reported false while Disabled reader is true")
		}

		// Re-enabling allows subsequent actions.
		disabled.Set(false)
		sched.Schedule(func() { ran++ })
		tt.Frame()
		if ran != 1 {
			t.Fatalf("action did not run after re-enabling: %d", ran)
		}
	})

	t.Run("same-batch first action disables second action", func(t *testing.T) {
		disabled := ui.NewSignal(false)
		var sched *Scheduler
		var log []string
		tt := newTester(t, func() {
			host := ui.Box().Style(s.Width(40), s.Height(40)).Disabled(disabled)
			sched = NewScheduler(host, SchedulerOptions{Disabled: disabled})
		})

		sched.Schedule(func() {
			log = append(log, "first")
			disabled.Set(true)
		})
		sched.Schedule(func() {
			log = append(log, "second")
		})
		tt.Frame()
		if len(log) != 1 || log[0] != "first" {
			t.Fatalf("same-batch log = %v, want [first]", log)
		}
	})

	t.Run("offscreen host in scroll view drains without waiting for Draw", func(t *testing.T) {
		disabled := ui.NewSignal(false)
		var sched *Scheduler
		offscreenDraws := 0
		ran := 0
		tt := newTester(t, func() {
			ui.Column().Style(s.Width(80), s.Height(60), s.Overflow(s.Scroll)).Children(func() {
				// Push host well below the 60px viewport so paint culls it.
				ui.Box().Style(s.Width(80), s.Height(600), s.NoShrink(true))
				host := ui.Box().Style(s.Width(40), s.Height(40), s.NoShrink(true)).Draw(func(_ *ui.Painter, _ ui.Rect) {
					offscreenDraws++
				})
				sched = NewScheduler(host, SchedulerOptions{Disabled: disabled})
			})
		})
		if offscreenDraws != 0 {
			t.Fatalf("expected offscreen host to be culled from paint, got %d draws", offscreenDraws)
		}

		sched.Schedule(func() { ran++ })
		tt.Frame()
		if ran != 1 {
			t.Fatalf("offscreen scheduled action stalled: ran = %d, want 1", ran)
		}

		// Live Disabled reader still gates offscreen host.
		disabled.Set(true)
		sched.Schedule(func() { ran += 10 })
		tt.Frame()
		if ran != 1 {
			t.Fatalf("offscreen disabled action ran: ran = %d, want 1", ran)
		}
	})

	t.Run("passive probe observes inherited ancestor disable after paint", func(t *testing.T) {
		ancestorDisabled := ui.NewSignal(true)
		var sched *Scheduler
		ran := 0
		tt := newTester(t, func() {
			ui.Box().Style(s.Width(60), s.Height(60)).Disabled(ancestorDisabled).Children(func() {
				host := ui.Box().Style(s.Width(40), s.Height(40))
				sched = NewScheduler(host)
			})
		})
		if !sched.Disabled() {
			t.Fatal("probe did not observe inherited disabled ancestor after initial paint")
		}
		sched.Schedule(func() { ran++ })
		tt.Frame()
		if ran != 0 {
			t.Fatalf("action ran under disabled ancestor: %d", ran)
		}

		ancestorDisabled.Set(false)
		tt.Frame()
		if sched.Disabled() {
			t.Fatal("probe stayed disabled after ancestor re-enabled")
		}
		sched.Schedule(func() { ran++ })
		tt.Frame()
		if ran != 1 {
			t.Fatalf("action did not run after ancestor re-enabled: %d", ran)
		}
	})

	t.Run("explicit Disabled reader and ancestor disable compose without re-enable lag", func(t *testing.T) {
		ancestorDisabled := ui.NewSignal(true)
		hostDisabled := ui.NewSignal(false)
		var sched *Scheduler
		ran := 0
		tt := newTester(t, func() {
			ui.Box().Style(s.Width(60), s.Height(60)).Disabled(ancestorDisabled).Children(func() {
				host := ui.Box().Style(s.Width(40), s.Height(40)).Disabled(hostDisabled)
				sched = NewScheduler(host, SchedulerOptions{Disabled: hostDisabled})
			})
		})
		sched.Schedule(func() { ran++ })
		tt.Frame()
		if ran != 0 {
			t.Fatalf("action ran under disabled ancestor while hostDisabled=false: %d", ran)
		}

		ancestorDisabled.Set(false)
		tt.Frame()
		hostDisabled.Set(true)
		tt.Frame()
		hostDisabled.Set(false)
		sched.Schedule(func() { ran++ })
		tt.Frame()
		if ran != 1 {
			t.Fatalf("action lagged after hostDisabled flipped true -> false: %d", ran)
		}
	})

	t.Run("typed-nil Disabled reader is safe", func(t *testing.T) {
		var nilSig *ui.Signal[bool]
		ran := 0
		tt := newTester(t, func() {
			host := ui.Box().Style(s.Width(40), s.Height(40))
			sched := NewScheduler(host, SchedulerOptions{Disabled: nilSig})
			sched.Schedule(func() { ran++ })
		})
		tt.Frame()
		if ran != 1 {
			t.Fatalf("ran = %d, want 1", ran)
		}
	})
}

func TestScheduleActionDeferredUnmountAndSignalSafe(t *testing.T) {
	t.Run("runs after mount and allows signal writes", func(t *testing.T) {
		ran := ui.NewSignal(0)
		built := false
		_ = newTester(t, func() {
			ScheduleAction(func() {
				if !built {
					t.Error("ScheduleAction ran synchronously before view finished")
				}
				ran.Set(ran.Peek() + 1)
			})
			built = true
		})
		if got := ran.Peek(); got != 1 {
			t.Fatalf("ran = %d, want 1", got)
		}
	})

	t.Run("mount-owned action canceled when owner disposes before Post drains", func(t *testing.T) {
		mounted := ui.NewSignal(false)
		ran := 0
		tt := newTester(t, func() {
			ui.Show(mounted, func() {
				ScheduleAction(func() { ran++ })
			})
		})

		// Mount schedules the action under Show's owner; immediate unmount disposes
		// that owner before Frame drains Context.Post.
		mounted.Set(true)
		mounted.Set(false)
		tt.Frame()
		if ran != 0 {
			t.Fatalf("unmounted owner's ScheduleAction still ran: %d", ran)
		}

		// Positive control: keeping the owner mounted lets Post deliver the action.
		mounted.Set(true)
		tt.Frame()
		if ran != 1 {
			t.Fatalf("mounted owner's ScheduleAction did not run: %d, want 1", ran)
		}
	})

	t.Run("event-triggered actions via mount-created Scheduler respect unmount", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		ran := 0
		var sched *Scheduler
		tt := newTester(t, func() {
			ui.Column().Children(func() {
				ui.Show(mounted, func() {
					host := ui.Box().Style(s.Width(60), s.Height(30))
					sched = NewScheduler(host)
					ui.Button("Queue").OnClick(func() {
						sched.Schedule(func() { ran++ })
					})
					ui.Button("QueueAndUnmount").OnClick(func() {
						sched.Schedule(func() { ran += 10 })
						mounted.Set(false)
					})
				})
			})
		})

		// Positive control: event-triggered action runs while mounted.
		if err := tt.Click("Queue"); err != nil {
			t.Fatal(err)
		}
		if ran != 1 {
			t.Fatalf("mounted event-triggered action ran = %d, want 1", ran)
		}

		// Event schedules and unmounts in the same click before Post drains.
		if err := tt.Click("QueueAndUnmount"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if ran != 1 {
			t.Fatalf("unmounted event-triggered action still ran: %d, want 1", ran)
		}
	})
}

func TestScheduleNilAction(t *testing.T) {
	cancel := ScheduleAction(nil)
	cancel()

	siblingID := func(schedule bool) uint64 {
		var id uint64
		_ = newTester(t, func() {
			host := ui.Box().OnChange(func() { t.Error("unexpected host change") })
			host.Children(func() {
				if schedule {
					ScheduleAction(nil)
				}
				id = ui.Box().Key("sibling").ID()
				ui.Box().Key("action")
			})
		})
		return id
	}
	want := siblingID(false)
	if got := siblingID(true); got != want {
		t.Fatalf("sibling ID with nil action = %d, want %d", got, want)
	}
}

func TestSchedulerRetainsAncestorBlock(t *testing.T) {
	live := ui.NewSignal(true)
	var sc *Scheduler
	tt := newTester(t, func() {
		ui.Column().Disabled(true).Children(func() {
			sc = NewScheduler(ui.Box().Disabled(live), SchedulerOptions{Disabled: live})
		})
	})
	tt.Frame()
	live.Set(false)
	sc.Schedule(func() { t.Error("action ran under disabled parent") })
	tt.Frame()
}
