package dropzone

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestViewUnmountAndCloseReleasePreparedBatchAndBudget(t *testing.T) {
	ui.TakeTurn(t)
	for _, mode := range []string{"unmount", "close-window", "unmount-with-standalone-behind"} {
		t.Run(mode, func(t *testing.T) {
			st := NewState()
			t.Cleanup(func() {
				st.Close()
				st.FlushAsync()
			})

			dir := t.TempDir()
			onePath := filepath.Join(dir, "one.txt")
			twoPath := filepath.Join(dir, "two.txt")
			if err := os.WriteFile(onePath, []byte("one"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(twoPath, []byte("two"), 0o600); err != nil {
				t.Fatal(err)
			}

			show := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				ui.Show(show.Get, func() {
					View(st, Options{Label: prop.Str("Attachments")})
				})
			}, 520, 420)
			closed := false
			t.Cleanup(func() {
				if !closed {
					tt.Close()
				}
			})
			tt.SetLocale("en")
			tt.Frame()

			// Saturate both background worker slots so the view drop stays queued until released.
			prepareWorkerSem <- struct{}{}
			prepareWorkerSem <- struct{}{}
			released := false
			releaseWorkers := func() {
				if !released {
					released = true
					<-prepareWorkerSem
					<-prepareWorkerSem
				}
			}
			defer releaseWorkers()

			box, ok := tt.Find("Attachments")
			if !ok || !tt.DropFiles(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}, onePath) {
				t.Fatal("drop target did not accept file drop")
			}
			if mode == "unmount-with-standalone-behind" {
				if !st.EnqueuePaths(nil, []string{twoPath}, BatchOptions{}) {
					t.Fatal("standalone batch was not admitted")
				}
			}
			releaseWorkers()

			// Wait for background workers to complete without painting a frame, then
			// trigger the automatic post-style drain so the view batch sits ready & waiting.
			st.asyncMu.Lock()
			cond := st.condLocked()
			for st.asyncInFlight > 0 {
				cond.Wait()
			}
			st.asyncMu.Unlock()
			st.drainAsyncAuto()

			if mode == "close-window" {
				closed = true
				tt.Close()
			} else {
				show.Set(false)
				ui.Flush()
				if mode == "unmount" {
					st.asyncMu.Lock()
					immRemaining := len(st.asyncBatches)
					st.asyncMu.Unlock()
					if immRemaining != 0 {
						t.Fatalf("unmount did not discard view batch immediately on cleanup: remaining=%d", immRemaining)
					}
					lease := admitPreparation(maxPreparationBytes)
					if lease == nil {
						t.Fatal("unmount did not release global preparation budget immediately on cleanup")
					}
					lease.Release()
				}
				for range 100 {
					tt.Frame()
				}
			}

			if mode == "unmount-with-standalone-behind" {
				// Standalone batch behind the unmounted view batch must still drain cleanly.
				st.FlushAsync()
				if items := st.Summaries(); len(items) != 1 || items[0].Name != "two.txt" {
					t.Fatalf("standalone batch behind unmounted view lost: %+v", items)
				}
			} else if st.Len() != 0 {
				t.Fatalf("%s: expected 0 committed items, got %d", mode, st.Len())
			}

			st.asyncMu.Lock()
			remaining := len(st.asyncBatches)
			st.asyncMu.Unlock()
			if remaining != 0 || st.PendingAsync() {
				t.Fatalf("%s: leaked queued batch after teardown: remaining=%d pending=%t", mode, remaining, st.PendingAsync())
			}

			lease := admitPreparation(maxPreparationBytes)
			if lease == nil {
				t.Fatalf("%s: global preparation budget remained leaked after teardown", mode)
			}
			lease.Release()
		})
	}
}

func TestViewBatchNotStuckWhenTransientCallerScopeUnmounts(t *testing.T) {
	ui.TakeTurn(t)
	for _, trigger := range []string{"auto-drain", "flush-async"} {
		t.Run(trigger, func(t *testing.T) {
			st := NewState()
			t.Cleanup(func() {
				st.Close()
				st.FlushAsync()
			})

			dir := t.TempDir()
			onePath := filepath.Join(dir, "one.txt")
			if err := os.WriteFile(onePath, []byte("one"), 0o600); err != nil {
				t.Fatal(err)
			}

			probe := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					View(st, Options{Label: prop.Str("Attachments")})
					ui.Show(probe.Get, func() {
						if trigger == "auto-drain" {
							st.drainAsyncAuto()
						} else {
							st.FlushAsync()
						}
					})
				})
			}, 520, 420)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			prepareWorkerSem <- struct{}{}
			prepareWorkerSem <- struct{}{}
			var releaseOnce sync.Once
			releaseWorkers := func() {
				releaseOnce.Do(func() {
					<-prepareWorkerSem
					<-prepareWorkerSem
				})
			}
			defer releaseWorkers()

			box, ok := tt.Find("Attachments")
			if !ok || !tt.DropFiles(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}, onePath) {
				t.Fatal("drop target did not accept file drop")
			}
			releaseWorkers()

			// Wait for worker completion, then trigger drain inside a transient Show scope
			// that unmounts before the next frame.
			st.asyncMu.Lock()
			cond := st.condLocked()
			for st.asyncInFlight > 0 {
				cond.Wait()
			}
			st.asyncMu.Unlock()

			probe.Set(true)
			ui.Flush()
			probe.Set(false)
			ui.Flush()

			for range 10 {
				tt.Frame()
			}

			if items := st.Summaries(); len(items) != 1 || items[0].Name != "one.txt" || st.PendingAsync() {
				t.Fatalf("%s: visible view batch stuck after transient caller scope unmounted: items=%+v pending=%t", trigger, items, st.PendingAsync())
			}
			lease := admitPreparation(maxPreparationBytes)
			if lease == nil {
				t.Fatalf("%s: global preparation budget remained held after delivery", trigger)
			}
			lease.Release()
		})
	}
}

func TestReactiveFlushExplicitDrainRechecksAfterFirstOnChange(t *testing.T) {
	ui.TakeTurn(t)
	type testCase struct {
		caller string // "show", "watch"
		method string // "flush", "drain"
		mode   string // "unmount", "ancestor-disabled", "normal"
	}
	var cases []testCase
	for _, caller := range []string{"show", "watch"} {
		for _, method := range []string{"flush", "drain"} {
			for _, mode := range []string{"unmount", "ancestor-disabled", "normal"} {
				cases = append(cases, testCase{caller: caller, method: method, mode: mode})
			}
		}
	}

	for _, tc := range cases {
		t.Run(tc.caller+"/"+tc.method+"/"+tc.mode, func(t *testing.T) {
			st := NewState()
			t.Cleanup(func() {
				st.Close()
				st.FlushAsync()
			})

			dir := t.TempDir()
			onePath := filepath.Join(dir, "one.txt")
			twoPath := filepath.Join(dir, "two.txt")
			if err := os.WriteFile(onePath, []byte("one"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(twoPath, []byte("two"), 0o600); err != nil {
				t.Fatal(err)
			}

			show := ui.NewSignal(true)
			dis := ui.NewSignal(false)
			probe := ui.NewSignal(false)
			nonEmptyChanges := 0
			acted := false

			runExplicit := func() {
				if tc.method == "flush" {
					st.FlushAsync()
				} else {
					st.DrainAsync()
				}
			}

			tt := ui.NewTester(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(s.Fill)).Disabled(dis).Children(func() {
						ui.Show(show.Get, func() {
							View(st, Options{
								Label:    prop.Str("Attachments"),
								MaxFiles: func() int { return 20 },
								OnChange: func(items []ItemSummary) {
									if len(items) == 0 {
										return
									}
									nonEmptyChanges++
									if acted {
										return
									}
									acted = true
									switch tc.mode {
									case "unmount":
										show.Set(false)
									case "ancestor-disabled":
										dis.Set(true)
									}
								},
							})
						})
					})
					if tc.caller == "show" {
						ui.Show(probe.Get, func() {
							runExplicit()
						})
					} else {
						ui.Watch(probe.Get, func(on, prev bool) {
							if on && !prev {
								runExplicit()
							}
						})
					}
				})
			}, 520, 420)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			prepareWorkerSem <- struct{}{}
			prepareWorkerSem <- struct{}{}
			var releaseOnce sync.Once
			releaseWorkers := func() {
				releaseOnce.Do(func() {
					<-prepareWorkerSem
					<-prepareWorkerSem
				})
			}
			defer releaseWorkers()

			box, ok := tt.Find("Attachments")
			if !ok {
				t.Fatal("missing dropzone")
			}
			pt := ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}
			if !tt.DropFiles(pt, onePath) || !tt.DropFiles(pt, twoPath) {
				t.Fatal("drop target refused file drops")
			}
			releaseWorkers()

			st.asyncMu.Lock()
			cond := st.condLocked()
			for st.asyncInFlight > 0 {
				cond.Wait()
			}
			st.asyncMu.Unlock()

			probe.Set(true)
			ui.Flush()
			if tc.mode != "normal" && st.Len() > 1 {
				t.Fatalf("second batch committed before reactive flush settled: len=%d items=%+v", st.Len(), st.Summaries())
			}
			probe.Set(false)
			ui.Flush()

			for range 100 {
				tt.Frame()
			}

			items := st.Summaries()
			if tc.mode == "normal" {
				if len(items) != 2 || items[0].Name != "one.txt" || items[1].Name != "two.txt" {
					t.Fatalf("normal control mismatch: items=%+v", items)
				}
			} else {
				if len(items) != 1 || items[0].Name != "one.txt" || nonEmptyChanges != 1 {
					t.Fatalf("retired view committed second batch: items=%+v changes=%d", items, nonEmptyChanges)
				}
			}

			st.asyncMu.Lock()
			remaining := len(st.asyncBatches)
			st.asyncMu.Unlock()
			if remaining != 0 || st.PendingAsync() {
				t.Fatalf("leaked queued batch: remaining=%d pending=%t", remaining, st.PendingAsync())
			}
			lease := admitPreparation(maxPreparationBytes)
			if lease == nil {
				t.Fatal("global preparation budget remained held")
			}
			lease.Release()
		})
	}
}

func TestReactiveFlushRepeatedAndDualWatchExplicitDrain(t *testing.T) {
	ui.TakeTurn(t)
	type testCase struct {
		caller string // "show-repeat", "watch-repeat", "dual-watch"
		method string // "flush", "drain"
		mode   string // "unmount", "ancestor-disabled", "normal"
	}
	var cases []testCase
	for _, caller := range []string{"show-repeat", "watch-repeat", "dual-watch"} {
		for _, method := range []string{"flush", "drain"} {
			for _, mode := range []string{"unmount", "ancestor-disabled", "normal"} {
				cases = append(cases, testCase{caller: caller, method: method, mode: mode})
			}
		}
	}

	for _, tc := range cases {
		t.Run(tc.caller+"/"+tc.method+"/"+tc.mode, func(t *testing.T) {
			st := NewState()
			t.Cleanup(func() {
				st.Close()
				st.FlushAsync()
			})

			dir := t.TempDir()
			onePath := filepath.Join(dir, "one.txt")
			twoPath := filepath.Join(dir, "two.txt")
			if err := os.WriteFile(onePath, []byte("one"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(twoPath, []byte("two"), 0o600); err != nil {
				t.Fatal(err)
			}

			show := ui.NewSignal(true)
			dis := ui.NewSignal(false)
			probe := ui.NewSignal(false)
			nonEmptyChanges := 0
			acted := false

			runOnce := func() bool {
				if tc.method == "flush" {
					return st.FlushAsync()
				}
				return st.DrainAsync()
			}
			runRepeat := func() {
				if runOnce() {
					runOnce()
				}
			}

			tt := ui.NewTester(func() {
				if tc.caller == "dual-watch" {
					ui.Watch(probe.Get, func(on, prev bool) {
						if on && !prev {
							runOnce()
						}
					})
				}
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(s.Fill)).Disabled(dis).Children(func() {
						ui.Show(show.Get, func() {
							View(st, Options{
								Label:    prop.Str("Attachments"),
								MaxFiles: func() int { return 20 },
								OnChange: func(items []ItemSummary) {
									if len(items) == 0 {
										return
									}
									nonEmptyChanges++
									if acted {
										return
									}
									acted = true
									switch tc.mode {
									case "unmount":
										show.Set(false)
									case "ancestor-disabled":
										dis.Set(true)
									}
								},
							})
						})
					})
					switch tc.caller {
					case "show-repeat":
						ui.Show(probe.Get, func() {
							runRepeat()
						})
					case "watch-repeat":
						ui.Watch(probe.Get, func(on, prev bool) {
							if on && !prev {
								runRepeat()
							}
						})
					case "dual-watch":
						ui.Watch(probe.Get, func(on, prev bool) {
							if on && !prev {
								runOnce()
							}
						})
					}
				})
			}, 520, 420)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			prepareWorkerSem <- struct{}{}
			prepareWorkerSem <- struct{}{}
			var releaseOnce sync.Once
			releaseWorkers := func() {
				releaseOnce.Do(func() {
					<-prepareWorkerSem
					<-prepareWorkerSem
				})
			}
			defer releaseWorkers()

			box, ok := tt.Find("Attachments")
			if !ok {
				t.Fatal("missing dropzone")
			}
			pt := ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}
			if !tt.DropFiles(pt, onePath) || !tt.DropFiles(pt, twoPath) {
				t.Fatal("drop target refused file drops")
			}
			releaseWorkers()

			st.asyncMu.Lock()
			cond := st.condLocked()
			for st.asyncInFlight > 0 {
				cond.Wait()
			}
			st.asyncMu.Unlock()

			probe.Set(true)
			ui.Flush()
			if tc.mode != "normal" && st.Len() > 1 {
				t.Fatalf("second batch committed during same reactive flush: len=%d items=%+v", st.Len(), st.Summaries())
			}
			probe.Set(false)
			ui.Flush()

			for range 100 {
				tt.Frame()
			}

			items := st.Summaries()
			if tc.mode == "normal" {
				if len(items) != 2 || items[0].Name != "one.txt" || items[1].Name != "two.txt" {
					t.Fatalf("normal control mismatch: items=%+v", items)
				}
			} else {
				if len(items) != 1 || items[0].Name != "one.txt" || nonEmptyChanges != 1 {
					t.Fatalf("retired view committed second batch: items=%+v changes=%d", items, nonEmptyChanges)
				}
			}

			st.asyncMu.Lock()
			remaining := len(st.asyncBatches)
			st.asyncMu.Unlock()
			if remaining != 0 || st.PendingAsync() {
				t.Fatalf("leaked queued batch: remaining=%d pending=%t", remaining, st.PendingAsync())
			}
			lease := admitPreparation(maxPreparationBytes)
			if lease == nil {
				t.Fatal("global preparation budget remained held")
			}
			lease.Release()
		})
	}
}

func TestSingleBatchExplicitDrainAvoidsFlushProbeWrite(t *testing.T) {
	ui.TakeTurn(t)
	for _, method := range []string{"flush", "drain"} {
		t.Run(method, func(t *testing.T) {
			st := NewState()
			t.Cleanup(func() {
				st.Close()
				st.FlushAsync()
			})

			dir := t.TempDir()
			onePath := filepath.Join(dir, "one.txt")
			if err := os.WriteFile(onePath, []byte("one"), 0o600); err != nil {
				t.Fatal(err)
			}

			tt := ui.NewTester(func() {
				View(st, Options{Label: prop.Str("Attachments")})
			}, 520, 420)
			defer tt.Close()
			tt.SetLocale("en")
			tt.Frame()

			prepareWorkerSem <- struct{}{}
			prepareWorkerSem <- struct{}{}
			var releaseOnce sync.Once
			releaseWorkers := func() {
				releaseOnce.Do(func() {
					<-prepareWorkerSem
					<-prepareWorkerSem
				})
			}
			defer releaseWorkers()

			box, ok := tt.Find("Attachments")
			if !ok || !tt.DropFiles(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}, onePath) {
				t.Fatal("drop target refused file drop")
			}

			st.asyncMu.Lock()
			if len(st.asyncBatches) != 1 || st.asyncBatches[0].view == nil {
				st.asyncMu.Unlock()
				t.Fatalf("expected 1 view batch queued, got %d", len(st.asyncBatches))
			}
			view := st.asyncBatches[0].view
			st.asyncMu.Unlock()

			releaseWorkers()
			st.asyncMu.Lock()
			cond := st.condLocked()
			for st.asyncInFlight > 0 {
				cond.Wait()
			}
			st.asyncMu.Unlock()

			before := view.flushProbe.Peek()
			var okDrain bool
			if method == "flush" {
				okDrain = st.FlushAsync()
			} else {
				okDrain = st.DrainAsync()
			}
			after := view.flushProbe.Peek()

			if !okDrain || st.Len() != 1 || st.PendingAsync() {
				t.Fatalf("%s: single-batch sync drain failed: ok=%t len=%d pending=%t", method, okDrain, st.Len(), st.PendingAsync())
			}
			if before != 0 || after != 0 {
				t.Fatalf("%s: single-batch explicit drain wrote flushProbe: before=%d after=%d", method, before, after)
			}
		})
	}
}
