package mount

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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

func TestSchedulerSingularTransformDisabledAndEnabled(t *testing.T) {
	t.Run("singular skew and disabled suppresses actions", func(t *testing.T) {
		var sc *Scheduler
		ran := 0
		tt := newTester(t, func() {
			host := ui.Box().Style(s.Width(40), s.Height(40), s.Skew(45, 45)).Disabled(true)
			sc = NewScheduler(host)
		})
		tt.Frame()
		if !sc.Disabled() {
			t.Fatal("Scheduler.Disabled() returned false on disabled host with singular skew")
		}
		sc.Schedule(func() { ran++ })
		tt.Frame()
		if ran != 0 {
			t.Fatalf("Scheduler ran %d action(s) on disabled singular host", ran)
		}
	})

	t.Run("singular disabled ancestor suppresses actions", func(t *testing.T) {
		var sc *Scheduler
		var host ui.Element
		ran := 0
		tt := newTester(t, func() {
			ui.Column().Style(s.Skew(45, 45)).Disabled(true).Children(func() {
				host = ui.Box().Style(s.Width(40), s.Height(40))
				sc = NewScheduler(host)
			})
		})
		tt.Frame()
		if _, _, ok := host.WindowToLocal(0, 0); ok {
			t.Fatal("expected singular ancestor to make host WindowToLocal fail")
		}
		if !sc.Disabled() {
			t.Fatal("Scheduler.Disabled() returned false under disabled singular ancestor")
		}
		sc.Schedule(func() { ran++ })
		tt.Frame()
		if ran != 0 {
			t.Fatalf("Scheduler ran %d action(s) under disabled singular ancestor", ran)
		}
	})

	t.Run("enabled host with singular transform remains enabled", func(t *testing.T) {
		var sc *Scheduler
		ran := 0
		tt := newTester(t, func() {
			host := ui.Box().Style(s.Width(40), s.Height(40), s.Skew(45, 45))
			sc = NewScheduler(host)
		})
		tt.Frame()
		if sc.Disabled() {
			t.Fatal("Scheduler.Disabled() false-positived on enabled singular host")
		}
		sc.Schedule(func() { ran++ })
		tt.Frame()
		if ran != 1 {
			t.Fatalf("Scheduler ran %d action(s) on enabled singular host, want 1", ran)
		}
	})

	t.Run("singular skew disables and re-enables synchronously before layout", func(t *testing.T) {
		for _, onParent := range []bool{false, true} {
			name := "self"
			if onParent {
				name = "ancestor"
			}
			t.Run(name, func(t *testing.T) {
				disabled := ui.NewSignal(false)
				var sc *Scheduler
				var obsSync func() bool
				ran := 0
				tt := newTester(t, func() {
					col := ui.Column().Disabled(disabled)
					if onParent {
						col.Style(s.Skew(45, 45))
					}
					col.Children(func() {
						host := ui.Box().Style(s.Width(40), s.Height(40))
						if !onParent {
							host.Style(s.Skew(45, 45))
						}
						sc = NewScheduler(host)
						_, obsSync = ObserveHostDisabled(host)
					})
				})
				tt.Frame()

				// Toggle disabled true and immediately check/schedule before any layout frame.
				disabled.Set(true)
				if !sc.Disabled() || !obsSync() {
					t.Fatalf("immediate disable before layout: sc=%v obs=%v, want (true, true)", sc.Disabled(), obsSync())
				}
				sc.Schedule(func() { ran++ })
				tt.Frame()
				tt.Frame()
				if ran != 0 {
					t.Fatalf("disabled singular host ran %d scheduled action(s) before layout", ran)
				}

				// Toggle disabled false and immediately check/schedule before any layout frame.
				disabled.Set(false)
				if sc.Disabled() || obsSync() {
					t.Fatalf("immediate re-enable before layout: sc=%v obs=%v, want (false, false)", sc.Disabled(), obsSync())
				}
				sc.Schedule(func() { ran++ })
				tt.Frame()
				tt.Frame()
				if ran != 1 {
					t.Fatalf("re-enabled singular host ran %d scheduled action(s), want 1", ran)
				}
			})
		}
	})

	t.Run("hidden ancestor with singular skew reports disabled synchronously", func(t *testing.T) {
		disabled := ui.NewSignal(false)
		var sc *Scheduler
		var obsSync func() bool
		tt := newTester(t, func() {
			ui.Column().Hidden(true).Disabled(disabled).Style(s.Skew(45, 45)).Children(func() {
				host := ui.Box().Style(s.Width(40), s.Height(40))
				sc = NewScheduler(host)
				_, obsSync = ObserveHostDisabled(host)
			})
		})
		tt.Frame()
		if sc.Disabled() || obsSync() {
			t.Fatalf("hidden+singular enabled reported disabled: sc=%v obs=%v", sc.Disabled(), obsSync())
		}
		disabled.Set(true)
		if !sc.Disabled() || !obsSync() {
			t.Fatalf("hidden+singular disabled before layout: sc=%v obs=%v, want (true, true)", sc.Disabled(), obsSync())
		}
		tt.Frame()
		tt.Frame()
		if !sc.Disabled() || !obsSync() {
			t.Fatalf("hidden+singular disabled after frames: sc=%v obs=%v, want (true, true)", sc.Disabled(), obsSync())
		}
	})

	t.Run("direct Remove notifies ObserveHostDisabled Get subscribers", func(t *testing.T) {
		var host ui.Element
		var reader ui.Reader[bool]
		observed := false
		tt := newTester(t, func() {
			host = ui.Box().Style(s.Width(40), s.Height(40))
			reader, _ = ObserveHostDisabled(host)
			ui.Watch(reader.Get, func(dis, _ bool) { observed = dis })
		})
		tt.Frame()
		if observed || reader.Peek() {
			t.Fatalf("mounted enabled host reported disabled: observed=%v peek=%v", observed, reader.Peek())
		}
		host.Remove()
		tt.Frame()
		tt.Frame()
		if !observed || !reader.Peek() {
			t.Fatalf("direct Remove did not publish disabled to subscriber: observed=%v peek=%v", observed, reader.Peek())
		}
	})

	t.Run("large translation with scale and singular skew stays accurate synchronously and after layout", func(t *testing.T) {
		cases := []struct {
			name  string
			d     float32
			scale float32
		}{
			{name: "d1e8_skew", d: 1e8, scale: 0},
			{name: "d32768_scale0.001_skew", d: 32768, scale: 0.001},
			{name: "d262144_scale0.01_skew", d: 262144, scale: 0.01},
			{name: "d1e6_scale0.02_skew", d: 1e6, scale: 0.02},
		}
		for _, tc := range cases {
			for _, onParent := range []bool{true, false} {
				place := "parent"
				if !onParent {
					place = "self"
				}
				t.Run(tc.name+"/"+place, func(t *testing.T) {
					disabled := ui.NewSignal(false)
					var host, probe ui.Element
					var sc *Scheduler
					var obsSync func() bool
					ran := 0
					singular := s.Skew(45, 45)
					if tc.scale > 0 {
						singular = s.Of(s.Scale(tc.scale), s.Skew(45, 45))
					}
					tt := newTester(t, func() {
						ui.Box().Style(s.Translate(tc.d, tc.d)).Children(func() {
							col := ui.Column().Disabled(disabled)
							if onParent {
								col.Style(singular)
							}
							col.Children(func() {
								host = ui.Box().Style(s.Width(40), s.Height(40))
								if !onParent {
									host.Style(singular)
								}
								probe = paintutil.DisabledProbe(host)
								sc = NewScheduler(host)
								_, obsSync = ObserveHostDisabled(host)
							})
						})
					})
					tt.Frame()

					// Disable synchronously before layout.
					disabled.Set(true)
					if !sc.Disabled() || !obsSync() || !DisabledSync(host, probe) {
						t.Fatalf("immediate disable: sc=%v obs=%v sync=%v, want all true",
							sc.Disabled(), obsSync(), DisabledSync(host, probe))
					}
					sc.Schedule(func() { ran++ })
					tt.Frame()
					tt.Frame()
					if ran != 0 {
						t.Fatalf("disabled host ran %d action(s), want 0", ran)
					}
					if !sc.Disabled() || !obsSync() || !DisabledSync(host, probe) {
						t.Fatalf("after 2 frames disabled: sc=%v obs=%v sync=%v, want all true",
							sc.Disabled(), obsSync(), DisabledSync(host, probe))
					}

					// Re-enable synchronously before layout.
					disabled.Set(false)
					if sc.Disabled() || obsSync() || DisabledSync(host, probe) {
						t.Fatalf("immediate re-enable: sc=%v obs=%v sync=%v, want all false",
							sc.Disabled(), obsSync(), DisabledSync(host, probe))
					}
					sc.Schedule(func() { ran++ })
					tt.Frame()
					tt.Frame()
					if ran != 1 {
						t.Fatalf("re-enabled host ran %d action(s), want 1", ran)
					}
					if sc.Disabled() || obsSync() || DisabledSync(host, probe) {
						t.Fatalf("after 2 frames re-enabled: sc=%v obs=%v sync=%v, want all false",
							sc.Disabled(), obsSync(), DisabledSync(host, probe))
					}
				})
			}
		}
	})
}
