package table_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestValueBarEntranceSharedHostUnmountDoesNotFreezeSurvivor(t *testing.T) {
	showFirst := ui.NewSignal(true)
	var r1, r2 ui.Reader[float32]
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			host := ui.Box().Style(s.Size(80, 26))
			ui.Show(showFirst.Get, func() {
				r1 = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
					Duration: 600 * time.Millisecond,
					Stagger:  -1,
				})
			})
			r2 = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
				Duration: 600 * time.Millisecond,
				Stagger:  -1,
			})
			ui.Text(func() string {
				return fmt.Sprintf("r2=%.2f", r2.Get())
			})
		})
	}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceLight))

	h.Advance(100 * time.Millisecond)
	mid := r2.Peek()
	if r1.Peek() != mid {
		t.Fatalf("shared host readers diverged before unmount: r1=%v r2=%v", r1.Peek(), mid)
	}
	if !(mid > 0 && mid < 1) {
		t.Fatalf("expected mid-entrance progress in (0, 1), got %v", mid)
	}

	// Unmount the first caller scope while the second caller and host remain mounted.
	showFirst.Set(false)
	h.Frame()

	h.Advance(100 * time.Millisecond)
	afterStep := r2.Peek()
	if !(afterStep > mid) {
		t.Fatalf("surviving reader froze after first caller unmounted: mid=%v after=%v", mid, afterStep)
	}

	h.Advance(time.Second)
	h.SettleFrames(2)
	if r2.Peek() != 1 || !h.HasText("r2=1.00") {
		t.Fatalf("surviving reader did not finish entrance: peek=%v texts=%v", r2.Peek(), h.Texts())
	}
	if tableFrameActive(h) || h.Timers() != 0 {
		t.Fatalf("settled survivor left active work: active=%v timers=%d", tableFrameActive(h), h.Timers())
	}
}

func TestValueBarEntranceSharedHostSurvivorReactsAfterHandoff(t *testing.T) {
	for _, cause := range []string{"inactive-window", "reduced-motion", "disabled"} {
		t.Run(cause, func(t *testing.T) {
			showFirst := ui.NewSignal(true)
			reduced := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			var r2 ui.Reader[float32]
			h := testkit.New(t, func() {
				theme.WithReducedMotion(reduced, func() {
					ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
						host := ui.Box().Style(s.Size(80, 26))
						ui.Show(showFirst.Get, func() {
							_ = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
								Duration: 2 * time.Second,
								Stagger:  -1,
							})
						})
						r2 = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
							Duration: 2 * time.Second,
							Stagger:  -1,
						})
						ui.Text(func() string {
							return fmt.Sprintf("prog=%.2f", r2.Get())
						})
					})
				})
			}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceLight))

			h.Advance(100 * time.Millisecond)
			mid := r2.Peek()
			if !(mid > 0 && mid < 1) {
				t.Fatalf("expected mid-entrance progress, got %v", mid)
			}

			showFirst.Set(false)
			h.Frame()

			switch cause {
			case "inactive-window":
				h.SetWindowActive(false)
			case "reduced-motion":
				reduced.Set(true)
			case "disabled":
				disabled.Set(true)
			}
			h.SettleFrames(2)
			if r2.Peek() != 1 || !h.HasText("prog=1.00") {
				t.Fatalf("%s after handoff did not snap survivor to 1: peek=%v texts=%v", cause, r2.Peek(), h.Texts())
			}
			if tableFrameActive(h) || h.Timers() != 0 {
				t.Fatalf("%s after handoff left active work: active=%v timers=%d", cause, tableFrameActive(h), h.Timers())
			}
		})
	}
}

func TestValueBarEntranceSharedHostStaggerUnmountCompletes(t *testing.T) {
	showFirst := ui.NewSignal(true)
	var r2 ui.Reader[float32]
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			host := ui.Box().Style(s.Size(80, 26))
			ui.Show(showFirst.Get, func() {
				_ = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
					RowIndex: 2,
					Duration: 400 * time.Millisecond,
					Stagger:  200 * time.Millisecond,
				})
			})
			r2 = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
				RowIndex: 2,
				Duration: 400 * time.Millisecond,
				Stagger:  200 * time.Millisecond,
			})
		})
	}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceLight))

	h.Advance(100 * time.Millisecond)
	if r2.Peek() != 0 {
		t.Fatalf("expected stagger wait at 100ms, got %v", r2.Peek())
	}

	// Unmount first caller while still waiting on stagger timer.
	showFirst.Set(false)
	h.Frame()

	h.Advance(time.Second)
	h.SettleFrames(2)
	if r2.Peek() != 1 {
		t.Fatalf("staggered survivor did not complete after first caller unmounted: got %v", r2.Peek())
	}
	if tableFrameActive(h) || h.Timers() != 0 {
		t.Fatalf("staggered survivor left active work: active=%v timers=%d", tableFrameActive(h), h.Timers())
	}
}

func TestValueBarEntranceStaticSharedHostUnmountKeepsDisabledTracking(t *testing.T) {
	showFirst := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	var r1, r2 ui.Reader[float32]
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
			host := ui.Box().Style(s.Size(80, 26))
			ui.Show(showFirst.Get, func() {
				r1 = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
					Duration: 2 * time.Second,
					Stagger:  -1,
					Static:   true,
				})
			})
			r2 = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
				Duration: 2 * time.Second,
				Stagger:  -1,
				Static:   true,
			})
		})
	}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceLight))

	if tableFrameActive(h) || h.Timers() != 0 {
		t.Fatalf("static shared host scheduled frames or timers: active=%v timers=%d", tableFrameActive(h), h.Timers())
	}
	h.Advance(100 * time.Millisecond)
	h.Frame()
	mid := r2.Peek()
	if r1.Peek() != mid || !(mid > 0 && mid < 1) {
		t.Fatalf("expected synchronized static mid progress in (0, 1), got r1=%v r2=%v", r1.Peek(), mid)
	}

	// Unmount first caller while second caller survives, then mount a third caller
	// on the same host and verify it still shares the surviving static clock, and
	// that disabling the host ancestor snaps both to 1.
	showFirst.Set(false)
	h.Frame()
	if p := r2.Peek(); !(p > 0 && p < 1) {
		t.Fatalf("expected surviving static progress still in (0, 1) before disable, got %v", p)
	}

	disabled.Set(true)
	h.Frame()
	if p := r2.Peek(); p != 1 {
		t.Fatalf("surviving static reader missed Disabled(true) after first caller unmounted: got %v, want 1", p)
	}
	if tableFrameActive(h) || h.Timers() != 0 {
		t.Fatalf("static shared host left frames or timers after disable: active=%v timers=%d", tableFrameActive(h), h.Timers())
	}
}

func TestValueBarEntranceStaticSharedHostKeepsClockSyncedAcrossLateJoin(t *testing.T) {
	showFirst := ui.NewSignal(true)
	showThird := ui.NewSignal(false)
	var r2, r3 ui.Reader[float32]
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			host := ui.Box().Style(s.Size(80, 26))
			ui.Show(showFirst.Get, func() {
				_ = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
					Duration: 2 * time.Second,
					Stagger:  -1,
					Static:   true,
				})
			})
			r2 = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
				Duration: 2 * time.Second,
				Stagger:  -1,
				Static:   true,
			})
			ui.Show(showThird.Get, func() {
				r3 = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
					Duration: 2 * time.Second,
					Stagger:  -1,
					Static:   true,
				})
			})
		})
	}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceLight))

	h.Advance(300 * time.Millisecond)
	h.Frame()
	showFirst.Set(false)
	h.Frame()
	showThird.Set(true)
	h.Frame()
	if r2.Peek() != r3.Peek() || !(r2.Peek() > 0 && r2.Peek() < 1) {
		t.Fatalf("late static caller diverged from surviving host reader after first caller unmounted: r2=%v r3=%v", r2.Peek(), r3.Peek())
	}
}

func TestValueBarEntranceSharedHostFullUnmountZeroLeakAndCleanRemount(t *testing.T) {
	showFirst := ui.NewSignal(true)
	showSecond := ui.NewSignal(true)
	showThird := ui.NewSignal(false)
	var r2, r3 ui.Reader[float32]
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			host := ui.Box().Style(s.Size(80, 26))
			ui.Show(showFirst.Get, func() {
				_ = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
					Duration: 800 * time.Millisecond,
					Stagger:  -1,
				})
			})
			ui.Show(showSecond.Get, func() {
				r2 = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
					Duration: 800 * time.Millisecond,
					Stagger:  -1,
				})
			})
			ui.Show(showThird.Get, func() {
				r3 = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
					Duration: 800 * time.Millisecond,
					Stagger:  -1,
				})
			})
		})
	}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceLight))

	h.Advance(100 * time.Millisecond)
	mid := r2.Peek()
	if !(mid > 0 && mid < 1) {
		t.Fatalf("expected mid-entrance progress, got %v", mid)
	}

	// Unmount caller 1, verify caller 2 still advances, then unmount caller 2 mid-flight.
	showFirst.Set(false)
	h.Advance(100 * time.Millisecond)
	if after := r2.Peek(); !(after > mid && after < 1) {
		t.Fatalf("expected survivor to keep advancing mid-flight: mid=%v after=%v", mid, after)
	}

	showSecond.Set(false)
	h.SettleFrames(2)
	if tableFrameActive(h) || h.Timers() != 0 {
		t.Fatalf("after all callers unmounted: active=%v timers=%d", tableFrameActive(h), h.Timers())
	}
	beforeFrames := h.Stats().Frames
	h.Advance(2 * time.Second)
	if h.Stats().Frames != beforeFrames || tableFrameActive(h) || h.Timers() != 0 {
		t.Fatalf("idle repaints after all callers unmounted: extraFrames=%d active=%v timers=%d",
			h.Stats().Frames-beforeFrames, tableFrameActive(h), h.Timers())
	}

	// Mounting a fresh caller on the same surviving host after all previous
	// callers unmounted proves the shared cache entry was removed cleanly.
	showThird.Set(true)
	h.Frame()
	if p := r3.Peek(); !(p >= 0 && p < 1) {
		t.Fatalf("fresh mount after full cleanup reused stale settled entry: got progress=%v, want in [0, 1)", p)
	}
	h.Advance(time.Second)
	h.SettleFrames(2)
	if r3.Peek() != 1 || tableFrameActive(h) || h.Timers() != 0 {
		t.Fatalf("remounted caller did not settle cleanly: progress=%v active=%v timers=%d",
			r3.Peek(), tableFrameActive(h), h.Timers())
	}
}

func TestValueBarEntranceSharedHostReverseUnmountAndInsideTable(t *testing.T) {
	t.Run("second-unmounts-first", func(t *testing.T) {
		showFirst := ui.NewSignal(true)
		showSecond := ui.NewSignal(true)
		var r1 ui.Reader[float32]
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Children(func() {
				host := ui.Box().Style(s.Size(80, 26))
				ui.Show(showFirst.Get, func() {
					r1 = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
						Duration: 600 * time.Millisecond,
						Stagger:  -1,
					})
				})
				ui.Show(showSecond.Get, func() {
					_ = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
						Duration: 600 * time.Millisecond,
						Stagger:  -1,
					})
				})
			})
		}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceLight))

		h.Advance(100 * time.Millisecond)
		mid := r1.Peek()
		if !(mid > 0 && mid < 1) {
			t.Fatalf("expected mid-entrance progress, got %v", mid)
		}
		showSecond.Set(false)
		h.Advance(time.Second)
		h.SettleFrames(2)
		if r1.Peek() != 1 || tableFrameActive(h) || h.Timers() != 0 {
			t.Fatalf("first caller did not finish cleanly after second unmounted: progress=%v active=%v timers=%d",
				r1.Peek(), tableFrameActive(h), h.Timers())
		}
		showFirst.Set(false)
		h.SettleFrames(2)
		if tableFrameActive(h) || h.Timers() != 0 {
			t.Fatalf("full unmount left active work: active=%v timers=%d", tableFrameActive(h), h.Timers())
		}
	})

	t.Run("inside-table-shared-clock", func(t *testing.T) {
		showFirst := ui.NewSignal(true)
		var r2 ui.Reader[float32]
		h := testkit.New(t, func() {
			table.Table([]string{"r0"}, func(r string) string { return r }, []ui.TableColumn{{Title: "Metric", Width: 200}}, func(_ string, _ int) {
				host := ui.Box().Style(s.Size(60, 24))
				ui.Show(showFirst.Get, func() {
					_ = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
						Duration: 600 * time.Millisecond,
						Stagger:  -1,
					})
				})
				r2 = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
					Duration: 600 * time.Millisecond,
					Stagger:  -1,
				})
			}, table.Options{}).Style(s.Height(120))
		}, testkit.WithSize(320, 160), testkit.WithMode(theme.AppearanceLight))

		h.Advance(100 * time.Millisecond)
		mid := r2.Peek()
		if !(mid > 0 && mid < 1) {
			t.Fatalf("expected mid-entrance progress inside table, got %v", mid)
		}
		showFirst.Set(false)
		h.Advance(time.Second)
		h.SettleFrames(2)
		if r2.Peek() != 1 || tableFrameActive(h) || h.Timers() != 0 {
			t.Fatalf("table cell survivor did not finish entrance: progress=%v active=%v timers=%d",
				r2.Peek(), tableFrameActive(h), h.Timers())
		}
	})
}

func TestValueBarEntranceDynamicKeySwitchWhileHiddenAnimatesOnReveal(t *testing.T) {
	hidden := ui.NewSignal(false)
	key := ui.NewSignal("v1")
	var progress ui.Reader[float32]
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Hidden(hidden).Children(func() {
			host := ui.Box().Style(s.Size(80, 26))
			progress = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
				EntranceKey: key.Get,
				Duration:    2 * time.Second,
				Stagger:     -1,
			})
		})
	}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceLight))

	h.Advance(150 * time.Millisecond)
	if p := progress.Peek(); !(p > 0 && p < 1) || !tableFrameActive(h) {
		t.Fatalf("v1 visible entrance: progress=%v active=%v", p, tableFrameActive(h))
	}

	hidden.Set(true)
	h.SettleFrames(2)
	if progress.Peek() != 1 || tableFrameActive(h) || h.Timers() != 0 {
		t.Fatalf("v1 hidden settle: progress=%v active=%v timers=%d", progress.Peek(), tableFrameActive(h), h.Timers())
	}

	key.Set("v2")
	h.SettleFrames(2)
	if progress.Peek() != 0 || tableFrameActive(h) || h.Timers() != 0 {
		t.Fatalf("v2 while hidden: progress=%v (want 0) active=%v timers=%d", progress.Peek(), tableFrameActive(h), h.Timers())
	}

	hidden.Set(false)
	h.SettleFrames(2)
	h.Advance(150 * time.Millisecond)
	if p := progress.Peek(); !(p > 0 && p < 1) || !tableFrameActive(h) {
		t.Fatalf("v2 after reveal did not animate: progress=%v active=%v", p, tableFrameActive(h))
	}

	h.Advance(3 * time.Second)
	h.SettleFrames(2)
	if progress.Peek() != 1 || tableFrameActive(h) || h.Timers() != 0 {
		t.Fatalf("v2 final settle: progress=%v active=%v timers=%d", progress.Peek(), tableFrameActive(h), h.Timers())
	}
}

func TestValueBarEntranceStaticSharedHostHandoffReactsToLocalReducedMotion(t *testing.T) {
	showFirst := ui.NewSignal(true)
	local := ui.NewSignal(false)
	var r1, r2 ui.Reader[float32]
	var observed float32
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			host := ui.Box().Style(s.Size(80, 26))
			ui.Show(showFirst.Get, func() {
				r1 = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
					Duration: 2 * time.Second,
					Stagger:  -1,
					Static:   true,
				})
			})
			theme.WithReducedMotion(local, func() {
				r2 = table.ValueBarEntranceProgress(host, table.ValueBarEntranceOptions{
					Duration: 2 * time.Second,
					Stagger:  -1,
					Static:   true,
				})
				ui.Effect(func() {
					observed = r2.Get()
				})
			})
		})
	}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceLight))

	if tableFrameActive(h) || h.Timers() != 0 {
		t.Fatalf("static shared host scheduled frames or timers: active=%v timers=%d", tableFrameActive(h), h.Timers())
	}
	h.Advance(150 * time.Millisecond)
	h.Frame()
	if r1.Peek() != r2.Peek() || !(r2.Peek() > 0 && r2.Peek() < 1) {
		t.Fatalf("expected synchronized static mid progress in (0, 1), got r1=%v r2=%v", r1.Peek(), r2.Peek())
	}

	showFirst.Set(false)
	h.SettleFrames(2)

	local.Set(true)
	h.SettleFrames(2)
	if observed != 1 || r2.Peek() != 1 {
		t.Fatalf("surviving static Effect missed local reduced-motion change after handoff: observed=%v peek=%v", observed, r2.Peek())
	}
	if tableFrameActive(h) || h.Timers() != 0 {
		t.Fatalf("static shared host left active work: active=%v timers=%d", tableFrameActive(h), h.Timers())
	}
}
