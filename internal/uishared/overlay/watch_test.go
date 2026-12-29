package overlay

import (
	"runtime"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

//go:noinline
func armCleanupDrain() <-chan struct{} {
	drained := make(chan struct{})
	sentinel := new(int)
	runtime.AddCleanup(sentinel, func(ch chan struct{}) { close(ch) }, drained)
	return drained
}

// waitForGC pumps GC cycles and waits for the cleanup scheduler to drain until cond holds or timeout.
func waitForGC(cond func() bool) bool {
	if cond() {
		return true
	}
	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for {
		drained := armCleanupDrain()
		runtime.GC()
		runtime.Gosched()
		if cond() {
			return true
		}
		select {
		case <-drained:
			if cond() {
				return true
			}
			runtime.Gosched()
		case <-tick.C:
			if cond() {
				return true
			}
		case <-deadline.C:
			return cond()
		}
	}
}

func TestAnchorProbePreservesDescendantInput(t *testing.T) {
	ui.TakeTurn(t)
	var presses, releases [2]int
	tt := ui.NewTester(func() {
		anchor := ui.Box().Style(s.Width(80), s.Height(40))
		anchor.Children(func() {
			ui.Box().Style(s.Width(80), s.Height(40)).ObserveInput(func(ev ui.InputEvent) {
				switch ev.Kind {
				case ui.InputPointerDown:
					presses[ev.Button]++
				case ui.InputPointerUp:
					releases[ev.Button]++
				}
			})
		})
		WatchAnchorWith(anchor, WatchAnchorOptions{Open: ui.NewSignal(true)})
	}, 160, 100)
	defer tt.Close()
	tt.Frame()
	p := ui.Point{X: 20, Y: 20}
	tt.ClickAt(p)
	tt.RightClickAt(p)
	want := [2]int{1, 1}
	if presses != want || releases != want {
		t.Fatalf("nested input saw presses %v and releases %v, want %v each", presses, releases, want)
	}
	internaltest.AssertClean(t, tt)
}

func TestWatchAnchorRetiresWhenUnavailable(t *testing.T) {
	for _, cause := range []string{"direct", "ancestor", "late-action", "hidden", "initially-hidden", "window"} {
		t.Run(cause, func(t *testing.T) {
			ui.TakeTurn(t)
			open := ui.NewSignal(true)
			unavailable := ui.NewSignal(cause == "initially-hidden")
			discards := 0
			var guard func() bool
			callerDrawCalls := 0

			tt := ui.NewTester(func() {
				route := ui.Column()
				if cause == "hidden" || cause == "initially-hidden" {
					route.Hidden(unavailable)
				}
				if cause == "ancestor" || cause == "late-action" {
					route.Disabled(unavailable)
				}
				route.Children(func() {
					anchor := ui.Box().Style(s.Width(40), s.Height(20)).Draw(func(_ *ui.Painter, _ ui.Rect) {
						callerDrawCalls++
					})
					if cause == "direct" {
						anchor.Disabled(unavailable)
					}
					var disReader ui.Reader[bool]
					if cause == "late-action" {
						disReader = unavailable
					}
					guard = WatchAnchorWith(anchor, WatchAnchorOptions{
						Open:     open,
						Disabled: disReader,
						Discard: func() {
							discards++
							if open.Peek() {
								t.Error("discard callback saw an open overlay")
							}
						},
					})
				})
			}, 160, 100)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			if cause == "initially-hidden" {
				// One frame settles the initial-mount check loop.
				tt.Frame()
			} else {
				if !open.Peek() || discards != 0 {
					t.Fatalf("visible anchor retired during mount: open=%t, discards=%d", open.Peek(), discards)
				}
				if callerDrawCalls == 0 {
					t.Fatal("WatchAnchor clobbered caller's Draw on anchor")
				}
			}

			switch cause {
			case "window":
				tt.SetWindowHidden(true)
				tt.Frame()
			case "initially-hidden":
				// Already retired above.
			case "late-action":
				// Synchronous guard check before any frame runs blocks the stale action.
				unavailable.Set(true)
				if guard() || guard() {
					t.Error("action guard admitted an action after synchronous disable")
				}
				if open.Peek() || discards != 1 {
					t.Fatalf("synchronous guard retirement: open=%t discards=%d, want false and 1", open.Peek(), discards)
				}
				// Settle the disabled route repaint and probe sync before asserting idle frame state.
				tt.Frame()
				tt.Frame()
			default:
				unavailable.Set(true)
				tt.Frame()
				tt.Frame()
			}

			if open.Peek() || discards != 1 {
				t.Fatalf("unavailable anchor: open=%t, discards=%d, want false and one discard", open.Peek(), discards)
			}
			if tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("anchor retirement left pending work: frameReq=%t timers=%d", tt.FrameRequested(), tt.Timers())
			}
			tt.Advance(time.Second)
			if discards != 1 || tt.FrameRequested() {
				t.Fatalf("anchor retirement caused idle work: discards=%d frameReq=%t", discards, tt.FrameRequested())
			}

			// Restoring availability allows reopening cleanly.
			unavailable.Set(false)
			if cause == "window" {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			tt.Frame()
			open.Set(true)
			tt.Frame()
			tt.Frame()
			if !open.Peek() || discards != 1 {
				t.Fatalf("reopened anchor: open=%t, discards=%d", open.Peek(), discards)
			}
		})
	}
}

func TestWatchAnchorOptionalArgumentsAndInvalidAnchor(t *testing.T) {
	t.Run("nil open inside Show", func(t *testing.T) {
		ui.TakeTurn(t)
		open := ui.NewSignal(true)
		hidden := ui.NewSignal(false)

		tt := ui.NewTester(func() {
			ui.Box().Hidden(hidden).Children(func() {
				anchor := ui.Box().Style(s.Width(40), s.Height(20))
				ui.Show(open, func() {
					WatchAnchor(anchor, nil, func() { open.Set(false) })
				})
			})
		}, 160, 100)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		if !open.Peek() {
			t.Fatal("initial visible anchor retired")
		}
		hidden.Set(true)
		tt.Frame()
		if open.Peek() {
			t.Fatal("hidden anchor left overlay open")
		}
		// One frame settles the unmounted ui.Show subtree.
		tt.Frame()
		if open.Peek() || tt.FrameRequested() {
			t.Fatalf("hidden anchor: open=%t, frameReq=%t", open.Peek(), tt.FrameRequested())
		}
	})

	t.Run("no discard callback on disabled anchor", func(t *testing.T) {
		ui.TakeTurn(t)
		open := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			anchor := ui.Box().Style(s.Width(40), s.Height(20)).Disabled(true)
			WatchAnchor(anchor, open, nil)
		}, 160, 100)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})
		tt.Frame()
		if open.Peek() {
			t.Fatal("disabled anchor left the overlay open")
		}
	})

	t.Run("invalid anchor retires without owned writes", func(t *testing.T) {
		ui.TakeTurn(t)
		open := ui.NewSignal(true)
		discards := 0
		tt := ui.NewTester(func() {
			guard := WatchAnchor(ui.Element{}, open, func() { discards++ })
			if guard() {
				t.Error("invalid anchor guard returned true")
			}
		}, 80, 80)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})
		if open.Peek() || discards != 1 {
			t.Fatalf("invalid anchor: open=%t discards=%d", open.Peek(), discards)
		}
	})
}

func TestWatchAnchorOwnerReplacement(t *testing.T) {
	type owner struct {
		open     *ui.Signal[bool]
		discards int
	}
	for _, visibility := range []string{"visible", "hidden"} {
		t.Run(visibility, func(t *testing.T) {
			ui.TakeTurn(t)
			old := &owner{open: ui.NewSignal(true)}
			next := &owner{open: ui.NewSignal(true)}
			current := ui.NewSignal(old)
			hidden := ui.NewSignal(false)
			installed := false

			tt := ui.NewTester(func() {
				ui.Column().Hidden(hidden).Children(func() {
					anchor := ui.Box().Style(s.Width(40), s.Height(20))
					b := mount.Bind[*owner](nil, nil)
					readers.WatchSnapshot(current.Get, func(next, _ *owner) {
						b.Set(next, func(previous *owner) {
							previous.open.Set(false)
						})
					})
					ui.DynamicOn(current.Get, func(o *owner) {
						guard := WatchAnchor(anchor, o.open, func() { o.discards++ })
						if o == next && guard != nil {
							installed = true
						}
					})
				})
			}, 160, 100)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			if visibility == "hidden" {
				hidden.Set(true)
			}
			current.Set(next)
			tt.Frame()
			tt.Frame()
			wantDiscards := 0
			if visibility == "hidden" {
				wantDiscards = 1
			}
			if old.open.Peek() || old.discards != 0 || !installed ||
				next.open.Peek() != (visibility == "visible") ||
				next.discards != wantDiscards || tt.FrameRequested() {
				t.Fatalf("old=(open=%t discards=%d) next=(open=%t discards=%d) installed=%t frameReq=%t",
					old.open.Peek(), old.discards, next.open.Peek(), next.discards, installed, tt.FrameRequested())
			}
		})
	}
}

func TestWatchAnchorLayoutStableBoundsRecoveryAndTypedNil(t *testing.T) {
	ui.TakeTurn(t)
	mounted := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	sourceSig := ui.NewSignal(ui.Element{})
	var layout *AnchorLayout
	var winCtx *ui.Context
	var nilSrc *ui.Signal[ui.Element]

	tt := ui.NewTester(func() {
		winCtx = ui.Current()
		// Typed-nil reader must never panic.
		nilLayout := WatchAnchorLayoutWith(nilSrc, nil)
		if nilLayout.Ready().Peek() || nilLayout.Bounds().Peek() != (ui.Rect{}) {
			t.Error("typed-nil WatchAnchorLayoutWith unexpectedly ready")
		}

		ui.Column().Style(s.Padding(10)).Children(func() {
			ui.Show(mounted, func() {
				el := ui.Box().Key("source").Style(s.Width(60), s.Height(24)).Disabled(disabled)
				ui.Watch(func() bool { return mounted.Get() }, func(on, _ bool) {
					if on {
						sourceSig.Set(el)
					}
				})
				ui.OnCleanup(func() {
					if sourceSig.Peek() == el {
						sourceSig.Set(ui.Element{})
					}
				})
			})
			layout = WatchAnchorLayoutWith(sourceSig, nil)
		})
	}, 200, 100)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	tt.Frame()
	if !layout.Ready().Peek() {
		t.Fatal("initial source was unavailable")
	}
	wantBounds := ui.Rect{X: 10, Y: 10, W: 60, H: 24}
	if got := layout.Bounds().Peek(); got != wantBounds {
		t.Fatalf("initial bounds = %v, want %v", got, wantBounds)
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("settled WatchAnchorLayout left pending work: frameReq=%t timers=%d",
			tt.FrameRequested(), tt.Timers())
	}

	// Disabling source turns Ready false; re-enabling restores Ready true.
	disabled.Set(true)
	tt.Frame()
	tt.Frame()
	if layout.Ready().Peek() {
		t.Fatal("disabled source stayed ready")
	}
	disabled.Set(false)
	tt.Frame()
	tt.Frame()
	if !layout.Ready().Peek() {
		t.Fatal("re-enabled source did not recover ready")
	}

	// Disappearing and reappearing source updates Ready and cleans up probes.
	mounted.Set(false)
	tt.Frame()
	tt.Frame()
	if layout.Ready().Peek() {
		t.Fatal("watch stayed ready after source disappeared")
	}
	if got := probeCountFor(winCtx); got != 0 {
		t.Fatalf("probeCountFor(winCtx) after source unmount = %d, want 0", got)
	}
	// Closed windows from earlier tests must not be pinned by global probe tables.
	if !waitForGC(func() bool { return probeWindowCount() == 0 }) {
		t.Fatalf("probeWindowCount after GC = %d, want 0 (closed window pinned)", probeWindowCount())
	}

	mounted.Set(true)
	tt.Frame()
	tt.Frame()
	if !layout.Ready().Peek() || tt.FrameRequested() {
		t.Fatalf("restored source: ready=%t frameReq=%t", layout.Ready().Peek(), tt.FrameRequested())
	}
}

func TestWindowScopedWatchAnchorAndLayoutRetireWhenShowRemovesAnchor(t *testing.T) {
	t.Run("AnchorSlot observer outlives Show without manual guard", func(t *testing.T) {
		ui.TakeTurn(t)
		mounted := ui.NewSignal(true)
		open := ui.NewSignal(true)
		discards := 0
		slot := NewAnchorSlot()
		var layout *AnchorLayout

		tt := ui.NewTester(func() {
			// Window-scoped observers mounted BEFORE Show (outliving the Show branch).
			WatchAnchorWith(ui.Element{}, WatchAnchorOptions{
				Source:  slot,
				Open:    open,
				Discard: func() { discards++ },
			})
			layout = WatchAnchorLayoutWith(slot, nil)

			ui.Column().Style(s.Padding(8)).Children(func() {
				ui.Show(mounted, func() {
					btn := ui.Button("Anchor").Style(s.Width(64), s.Height(24))
					slot.Bind(btn)
				})
			})
		}, 200, 100)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		tt.Frame()
		if !open.Peek() || discards != 0 || !layout.Ready().Peek() || layout.Bounds().Peek().W != 64 {
			t.Fatalf("mounted state: open=%v discards=%d ready=%v bounds=%v",
				open.Peek(), discards, layout.Ready().Peek(), layout.Bounds().Peek())
		}

		// Removing the anchor via Show must fire discard and clear Ready/Bounds
		// automatically with NO manual guard() call and NO open mutation.
		mounted.Set(false)
		tt.Frame()
		if open.Peek() || discards != 1 || layout.Ready().Peek() || layout.Bounds().Peek() != (ui.Rect{}) {
			t.Fatalf("after Show unmount: open=%v discards=%d ready=%v bounds=%v",
				open.Peek(), discards, layout.Ready().Peek(), layout.Bounds().Peek())
		}
		if tt.FrameRequested() || tt.Timers() != 0 {
			t.Fatalf("after unmount left pending work: frameReq=%v timers=%d", tt.FrameRequested(), tt.Timers())
		}
	})

	t.Run("fixed element with BindAnchorLifecycle retires without manual guard", func(t *testing.T) {
		ui.TakeTurn(t)
		mounted, nested := ui.NewSignal(true), ui.NewSignal(true)
		open := ui.NewSignal(true)
		discards := 0
		var fixedAnchor ui.Element
		var layout *AnchorLayout

		tt := ui.NewTester(func() {
			ui.Column().Style(s.Padding(6)).Children(func() {
				ui.Show(mounted, func() {
					fixedAnchor = BindAnchorLifecycle(ui.Button("Fixed").Style(s.Width(50), s.Height(22)))
					ui.Show(nested, func() { BindAnchorLifecycle(fixedAnchor) })
				})
			})
			// Window-scoped observers watching the fixed ui.Element directly.
			WatchAnchor(fixedAnchor, open, func() { discards++ })
			layout = WatchAnchorLayout(fixedAnchor)
		}, 200, 100)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		tt.Frame()
		if !open.Peek() || discards != 0 || !layout.Ready().Peek() {
			t.Fatalf("initial fixed state: open=%v discards=%d ready=%v", open.Peek(), discards, layout.Ready().Peek())
		}

		nested.Set(false)
		tt.Frame()
		if !open.Peek() || discards != 0 || !layout.Ready().Peek() {
			t.Fatal("nested cleanup retired the live anchor")
		}
		mounted.Set(false)
		tt.Frame()
		if open.Peek() || discards != 1 || layout.Ready().Peek() || layout.Bounds().Peek() != (ui.Rect{}) {
			t.Fatalf("after fixed anchor Show unmount: open=%v discards=%d ready=%v bounds=%v",
				open.Peek(), discards, layout.Ready().Peek(), layout.Bounds().Peek())
		}
	})
}

func TestWatchAnchorAndLayoutLeafAnchorFailClosedAndSameEventDisable(t *testing.T) {
	t.Run("disabled leaf anchor fails closed without Disabled reader", func(t *testing.T) {
		ui.TakeTurn(t)
		disabled := ui.NewSignal(true)
		openNoReader := ui.NewSignal(true)
		openWithReader := ui.NewSignal(true)
		discardsNoReader, discardsWithReader := 0, 0
		var guardNoReader, guardWithReader func() bool
		var layoutNoReader, layoutWithReader *AnchorLayout

		tt := ui.NewTester(func() {
			ui.Column().Disabled(disabled).Children(func() {
				leaf := ui.Text("Leaf")
				guardNoReader = WatchAnchor(leaf, openNoReader, func() { discardsNoReader++ })
				guardWithReader = WatchAnchorWith(leaf, WatchAnchorOptions{
					Open:     openWithReader,
					Disabled: disabled,
					Discard:  func() { discardsWithReader++ },
				})
				layoutNoReader = WatchAnchorLayout(leaf)
				layoutWithReader = WatchAnchorLayoutWith(ui.NewSignal(leaf), disabled)
			})
		}, 160, 80)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		tt.Frame()
		if openNoReader.Peek() || discardsNoReader != 1 || guardNoReader() || layoutNoReader.Ready().Peek() {
			t.Fatalf("leaf without Disabled reader must fail closed: open=%v discards=%d ready=%v",
				openNoReader.Peek(), discardsNoReader, layoutNoReader.Ready().Peek())
		}
		if openWithReader.Peek() || discardsWithReader != 1 || guardWithReader() || layoutWithReader.Ready().Peek() {
			t.Fatalf("disabled leaf with Disabled reader stayed open: open=%v discards=%d ready=%v",
				openWithReader.Peek(), discardsWithReader, layoutWithReader.Ready().Peek())
		}

		// Enabling allows leaf with Disabled reader to reopen cleanly while leaf without reader stays fail-closed.
		disabled.Set(false)
		tt.Frame()
		openNoReader.Set(true)
		openWithReader.Set(true)
		tt.Frame()
		if openNoReader.Peek() || layoutNoReader.Ready().Peek() {
			t.Fatalf("enabled leaf without Disabled reader must still fail closed: open=%v ready=%v",
				openNoReader.Peek(), layoutNoReader.Ready().Peek())
		}
		if !openWithReader.Peek() || !guardWithReader() || !layoutWithReader.Ready().Peek() {
			t.Fatalf("enabled leaf with Disabled reader failed to open: open=%v ready=%v",
				openWithReader.Peek(), layoutWithReader.Ready().Peek())
		}
	})

	t.Run("same-event ancestor disable blocks guard synchronously", func(t *testing.T) {
		ui.TakeTurn(t)
		ancestorDisabled := ui.NewSignal(false)
		open := ui.NewSignal(true)
		discards := 0
		var guard func() bool

		tt := ui.NewTester(func() {
			ui.Column().Disabled(ancestorDisabled).Children(func() {
				anchor := ui.Button("Target").Style(s.Width(60), s.Height(24))
				guard = WatchAnchorWith(anchor, WatchAnchorOptions{
					Open:     open,
					Disabled: ancestorDisabled,
					Discard:  func() { discards++ },
				})
			})
		}, 160, 80)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		if !guard() || !open.Peek() {
			t.Fatal("enabled anchor guard rejected")
		}
		// Disable ancestor and immediately invoke guard BEFORE any paint frame runs.
		ancestorDisabled.Set(true)
		if guard() || open.Peek() || discards != 1 {
			t.Fatalf("same-event ancestor disable did not block guard synchronously: open=%v discards=%d",
				open.Peek(), discards)
		}
	})

	t.Run("switching reactive Source between offscreen anchors restarts first-frame check", func(t *testing.T) {
		ui.TakeTurn(t)
		source := ui.NewSignal(ui.Element{})
		open := ui.NewSignal(false)
		discards := 0
		var offA, offB ui.Element

		tt := ui.NewTester(func() {
			ui.Column().Style(s.Width(160), s.Height(80), s.Overflow(s.Clip)).Children(func() {
				ui.Box().Style(s.Height(240))
				offA = ui.Button("OffA").Style(s.Width(60), s.Height(24))
				offB = ui.Button("OffB").Style(s.Width(60), s.Height(24))
			})
			WatchAnchorWith(ui.Element{}, WatchAnchorOptions{
				Source:  source,
				Open:    open,
				Discard: func() { discards++ },
			})
		}, 160, 80)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		source.Set(offA)
		open.Set(true)
		// Switch to another off-screen anchor before the first-frame check settles,
		// causing Watch's apply callback to re-run while checkLoop is active.
		source.Set(offB)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if open.Peek() || discards != 1 {
			t.Fatalf("overlay stayed open after switching Source between off-screen anchors: open=%v discards=%d",
				open.Peek(), discards)
		}
	})
}

func TestGlobalWinTablesReleaseUnclosedWindowOnGC(t *testing.T) {
	ui.TakeTurn(t)
	// Build a window with active subscriptions (probes, keyHubs, lifecycles,
	// submenus) and drop the reference WITHOUT unmounting anything or calling
	// Close(). Global weak-valued winTables must not pin *ui.Context.
	func() {
		open := ui.NewSignal(true)
		text := ui.NewSignal("")
		tt := ui.NewTester(func() {
			hub := NewInputHub()
			scope := ui.Column().Style(s.Width(160), s.Height(60))
			scope.Children(func() {
				var in *ui.TextInputElement
				hub.Wrap(func() {
					in = ui.TextInputBase(text)
					in.AutoFocus().Style(s.Width(120), s.Height(24))
				})
				anchor := BindAnchorLifecycle(ui.Button("Anchor").Style(s.Width(60), s.Height(24)))
				_ = SubmenuSourceFor[string](anchor)
				WatchAnchor(anchor, open, func() {})
				WatchAnchorLayout(anchor)
				tr := TrackPreedit(in, hub)
				tr.OnShortcut(scope, 0, ui.KeyEscape, func() {})
			})
		}, 180, 80)
		internaltest.AssertClean(t, tt)
		if winTableCount() == 0 {
			t.Fatal("expected active winTables entry while window is reachable")
		}
		// Intentionally omit tt.Close() and unmount to verify GC fallback directly.
		_ = tt
	}()

	if !waitForGC(func() bool { return winTableCount() == 0 }) {
		t.Fatalf("winTableCount after dropping unclosed window and GC = %d, want 0 (strong reference cycle)", winTableCount())
	}
}

func TestRowHoverSharesOnlyWhileMountedInOneWindow(t *testing.T) {
	ui.TakeTurn(t)
	mounted, first := ui.NewSignal(true), ui.NewSignal(true)
	var a, b, other ui.Reader[bool]
	before := winTableCount()
	tt := ui.NewTester(func() {
		ui.Show(mounted.Get, func() {
			hover := ui.NewSignal(false)
			row := ui.Row().Style(s.Width(100), s.Height(30)).OnHover(hover.Set)
			ShareRowHover(row, hover)
			row.Children(func() {
				ui.Show(first.Get, func() { a = RowHover(row) })
				b = RowHover(row)
			})
		})
	}, 120, 80)
	defer tt.Close()
	tt.Frame()
	peer := ui.NewTester(func() {
		row := ui.Row()
		ShareRowHover(row, ui.NewSignal(false))
		other = RowHover(row)
	}, 120, 80)
	defer peer.Close()
	peer.Frame()
	if a == nil || b != a || other == nil || other == a {
		t.Fatal("each row must share one hover signal only within its window")
	}
	first.Set(false)
	tt.Frame()
	tt.MoveTo(ui.Point{X: 10, Y: 10})
	if !b.Peek() || other.Peek() {
		t.Fatal("hover did not stay with the mounted row")
	}
	a = nil
	first.Set(true)
	tt.Frame()
	if a != b || !a.Peek() {
		t.Fatal("replacing one control disconnected its sibling")
	}
	previous := b
	mounted.Set(false)
	tt.Frame()
	if got := winTableCount(); got != before+1 {
		t.Fatalf("after the row unmounted, got %d window entries, want %d", got, before+1)
	}
	tt.MoveTo(ui.Point{X: 110, Y: 70})
	mounted.Set(true)
	tt.Frame()
	if a == nil || a != b || a == previous || a.Peek() {
		t.Fatal("a fresh row registration inherited stale hover")
	}
}

func TestDisabledAnchorPaintSkipsLayoutPosts(t *testing.T) {
	ui.TakeTurn(t)
	var probe *anchorProbe
	tt := ui.NewTester(func() {
		anchor := ui.Box().Style(s.Size(60, 20)).Disabled(true)
		probe = ensureAnchorProbe(ui.Current(), anchor)
		WatchAnchorLayout(anchor)
	}, 160, 70)
	defer tt.Close()
	tt.Frame()
	if !probe.disabled {
		t.Fatal("probe did not paint disabled")
	}
	if allocs := testing.AllocsPerRun(16, func() { probe.notify(true) }); allocs != 0 {
		t.Fatalf("unchanged disabled paint allocated %.0f times per notification", allocs)
	}
}

func TestWatchAnchorAndLayoutRecomputeZeroAllocs(t *testing.T) {
	ui.TakeTurn(t)
	source := ui.NewSignal(ui.Element{})
	open := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	var anchor ui.Element
	var guard func() bool
	var layout *AnchorLayout

	tt := ui.NewTester(func() {
		anchor = BindAnchorLifecycle(ui.Button("Anchor").Style(s.Width(60), s.Height(24)))
		guard = WatchAnchorWith(ui.Element{}, WatchAnchorOptions{
			Source:   source,
			Open:     open,
			Disabled: disabled,
		})
		layout = WatchAnchorLayoutWith(source, disabled)
	}, 160, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	source.Set(anchor)
	open.Set(true)
	tt.Frame()
	if !guard() || !layout.Ready().Peek() {
		t.Fatalf("anchor watch/layout did not become ready: guard=%v ready=%v", guard(), layout.Ready().Peek())
	}

	if allocs := testing.AllocsPerRun(50, func() {
		source.Notify()
		tt.Frame()
	}); allocs != 0 {
		t.Fatalf("WatchAnchorWith + WatchAnchorLayoutWith recompute allocated %.0f times per frame, want 0", allocs)
	}
}

func TestLayoutTracksTranslationAndEmptyAxes(t *testing.T) {
	ui.TakeTurn(t)
	pad := ui.NewSignal(float32(5))
	var el ui.Element
	var layout *AnchorLayout
	var empty []*AnchorLayout
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Dynamic(func() s.Attr { return s.Padding(pad.Get()) })).Children(func() {
			el = ui.Box().Style(s.Size(40, 24))
			layout = WatchAnchorLayoutWith(ui.NewSignal(el), ui.NewSignal(false))
			for _, size := range [][2]float32{{40, 0}, {0, 20}, {0, 0}} {
				box := ui.Box().Style(s.Width(size[0]), s.Height(size[1]))
				empty = append(empty, WatchAnchorLayout(box))
			}
		})
	}, 300, 180)
	defer tt.Close()
	if !layout.Ready().Peek() || !el.InView(ui.InViewOptions{}).Peek() {
		t.Fatal("first-frame consumer missed visibility after layout became ready")
	}
	tt.Frame()
	before := el.Bounds()
	pad.Set(30)
	tt.Frame()
	tt.Frame()
	if el.Bounds() == before || layout.Bounds().Peek() != el.Bounds() {
		t.Errorf("bounds=%v actual=%v", layout.Bounds().Peek(), el.Bounds())
	}
	for i, l := range empty {
		if l.Ready().Peek() || l.Bounds().Peek() != (ui.Rect{}) {
			t.Errorf("empty %d ready=%v bounds=%v", i, l.Ready().Peek(), l.Bounds().Peek())
		}
	}
}

func TestGuardRequiresVerifiedSource(t *testing.T) {
	ui.TakeTurn(t)
	open := ui.NewSignal(false)
	var hidden, visible, disabled, leaf ui.Element
	var guard func() bool
	var src *ui.Signal[ui.Element]
	var c *ui.Context
	discards := 0
	tt := ui.NewTester(func() {
		c = ui.Current()
		ui.Column().Children(func() {
			hidden = ui.Box().Style(s.Size(40, 20)).Hidden(true)
			visible = ui.Box().Style(s.Size(40, 20))
			disabled = ui.Box().Style(s.Size(40, 20)).Disabled(true)
			leaf = ui.Text("leaf")
			_ = leaf.InView(ui.InViewOptions{})
			src = ui.NewSignal(hidden)
			guard = WatchAnchorWith(ui.Element{}, WatchAnchorOptions{Source: src, Open: open, Discard: func() { discards++ }})
			if WatchAnchor(disabled, nil, nil)() {
				t.Error("accepted unpainted disabled anchor")
			}
		})
	}, 300, 180)
	defer tt.Close()
	tt.Frame()
	open.Set(true)
	if guard() {
		t.Error("accepted hidden anchor")
	}
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if open.Peek() || discards != 1 {
		t.Fatalf("open=%v discards=%d", open.Peek(), discards)
	}
	src.Set(disabled)
	tt.Frame()
	tt.Frame()
	c.Post(func() { src.Set(visible); open.Set(true) })
	tt.Frame()
	tt.Frame()
	if !guard() {
		t.Error("new source inherited disabled state")
	}
	open.Set(true)
	tt.Frame()
	c.Post(func() {
		src.Set(leaf)
		if guard() {
			t.Error("new source inherited old probe")
		}
	})
	tt.Frame()
	tt.Frame()
	if open.Peek() {
		t.Error("unverified leaf stayed open")
	}
}

func TestGuardBlocksInactiveWindow(t *testing.T) {
	ui.TakeTurn(t)
	var guard func() bool
	tt := ui.NewTester(func() { guard = WatchAnchor(ui.Box().Style(s.Size(40)), nil, nil) }, 100, 100)
	defer tt.Close()
	tt.Frame()
	if !guard() {
		t.Fatal("visible anchor unavailable")
	}
	tt.SetWindowActive(false)
	if guard() {
		t.Error("inactive action")
	}
}

type countedDisabled struct{ reads int }

func (r *countedDisabled) Get() bool  { r.reads++; return false }
func (r *countedDisabled) Peek() bool { return false }

func TestClosedAnchorsSkipExplicitChecks(t *testing.T) {
	ui.TakeTurn(t)
	disabled := &countedDisabled{}
	tt := ui.NewTester(func() {
		for range 100 {
			WatchAnchorWith(ui.Box(), WatchAnchorOptions{Open: ui.NewSignal(false), Disabled: disabled})
		}
	}, 100, 100)
	defer tt.Close()
	if disabled.reads != 0 {
		t.Errorf("closed checks=%d", disabled.reads)
	}
}

func TestAvailabilityBeforeLayoutAndWhileIgnored(t *testing.T) {
	ui.TakeTurn(t)
	ignored := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	var visible, offscreen *AvailabilityGate
	var guard func() bool
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ui.Column().IgnoreInput(ignored).Disabled(disabled).Children(func() {
			el := ui.Box().Style(s.Size(40))
			visible = TrackAvailability(el, nil, ignored)
			offscreen = TrackAvailability(ui.Box().Style(s.Size(40)).Hidden(true), nil, ignored)
			guard = WatchAnchorWith(el, WatchAnchorOptions{Open: open, IgnoreInput: ignored})
			if visible.Peek().CanAct() || !visible.Peek().CanAnimate() {
				t.Error("incorrect pre-layout gate")
			}
		})
	}, 120, 120)
	defer tt.Close()
	tt.Frame()
	if !visible.Peek().CanAct() || !guard() || offscreen.Peek().CanAct() || offscreen.Peek().CanAnimate() {
		t.Fatal("incorrect post-layout gate")
	}
	ignored.Set(true)
	if guard() || open.Peek() || visible.Peek().CanAct() || visible.Peek().CanAnimate() {
		t.Fatal("ignored ancestor accepted")
	}
	ignored.Set(false)
	disabled.Set(true)
	tt.Frame()
	if visible.Peek().CanAct() {
		t.Fatal("disabled ancestor accepted")
	}
	disabled.Set(false)
	tt.Frame()
	if !visible.Peek().CanAct() {
		t.Fatal("did not recover")
	}
	tt.SetWindowActive(false)
	if visible.Peek().CanAct() || visible.Peek().CanAnimate() {
		t.Fatal("inactive window accepted")
	}
}

func TestGuardDuringSlotPublication(t *testing.T) {
	ui.TakeTurn(t)
	slot := NewAnchorSlot()
	open := ui.NewSignal(true)
	var guard func() bool
	discarded := 0
	tt := ui.NewTester(func() {
		guard = WatchAnchorWith(ui.Element{}, WatchAnchorOptions{Open: open, Source: slot, Discard: func() { discarded++ }})
		slot.Bind(ui.Box().Style(s.Size(40)))
		if guard() || !open.Peek() || discarded != 0 {
			t.Error("pending slot acted or retired")
		}
	}, 100, 100)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if !guard() || discarded != 0 {
		t.Fatal("published slot unavailable")
	}
}

func TestGuardReopensInSameBatch(t *testing.T) {
	ui.TakeTurn(t)
	open := ui.NewSignal(true)
	blocked := ui.NewSignal(false)
	var c *ui.Context
	var next ui.Element
	var src *ui.Signal[ui.Element]
	var guard func() bool
	discarded := 0
	tt := ui.NewTester(func() {
		c = ui.Current()
		ui.Column().Children(func() {
			src = ui.NewSignal(ui.Box().Style(s.Size(30)))
			next = ui.Box().Style(s.Size(30))
			guard = WatchAnchorWith(ui.Element{}, WatchAnchorOptions{Open: open, Source: src, Disabled: blocked, Discard: func() {
				discarded++
				if guard() {
					t.Error("action during retirement")
				}
			}})
		})
	}, 120, 120)
	defer tt.Close()
	if !guard() {
		t.Fatal("initial anchor unavailable")
	}
	c.Post(func() {
		blocked.Set(true)
		if guard() || open.Peek() {
			t.Error("disabled source remained open")
		}
		blocked.Set(false)
		src.Set(next)
		open.Set(true)
	})
	tt.Frame()
	tt.Frame()
	if !guard() || discarded != 1 {
		t.Fatalf("reopened guard unavailable, discards=%d", discarded)
	}
	blocked.Set(true)
	tt.Frame()
	if open.Peek() || discarded != 2 {
		t.Fatalf("second retirement, open=%v discards=%d", open.Peek(), discarded)
	}
}

func TestLayoutRequiresPaintedAnchor(t *testing.T) {
	ui.TakeTurn(t)
	var layout *AnchorLayout
	tt := ui.NewTester(func() {
		ui.Column().Disabled(true).Style(s.Opacity(0)).Children(func() {
			layout = WatchAnchorLayout(ui.Box().Style(s.Size(40, 20)))
		})
	}, 120, 60)
	defer tt.Close()
	tt.Frame()
	if layout.Ready().Peek() || layout.Bounds().Peek() != (ui.Rect{}) {
		t.Fatal("unverified anchor published bounds")
	}
}

func TestWatchAnchorLayoutRebindVerifiesDisabledSynchronously(t *testing.T) {
	ui.TakeTurn(t)
	source := ui.NewSignal(ui.Element{})
	toggleDis := ui.NewSignal(false)
	var enabledEl, disabledEl, transparentDisabledEl, singularEl ui.Element
	var layout *AnchorLayout
	var c *ui.Context

	tt := ui.NewTester(func() {
		c = ui.Current()
		ui.Column().Style(s.Padding(8), s.Gap(4)).Children(func() {
			enabledEl = ui.Box().Style(s.Size(60, 24)).Disabled(toggleDis)
			ui.Column().Disabled(true).Children(func() {
				disabledEl = ui.Box().Style(s.Size(60, 24))
			})
			ui.Column().Disabled(true).Style(s.Opacity(0)).Children(func() {
				transparentDisabledEl = ui.Box().Style(s.Size(60, 24))
			})
			ui.Column().Style(s.Skew(45, 45)).Children(func() {
				singularEl = ui.Box().Style(s.Size(60, 24))
			})
		})
		layout = WatchAnchorLayoutWith(source, nil)
	}, 200, 180)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	// Rebinding to an already-laid-out disabled anchor must stay unready immediately.
	source.Set(disabledEl)
	ui.Flush()
	if layout.Ready().Peek() || layout.Bounds().Peek() != (ui.Rect{}) {
		t.Fatalf("disabled anchor published bounds before paint: ready=%v bounds=%v",
			layout.Ready().Peek(), layout.Bounds().Peek())
	}

	// Rebinding to an already-laid-out transparent disabled anchor stays unready across frames.
	source.Set(transparentDisabledEl)
	ui.Flush()
	tt.Frame()
	if layout.Ready().Peek() || layout.Bounds().Peek() != (ui.Rect{}) {
		t.Fatalf("transparent disabled anchor published bounds: ready=%v bounds=%v",
			layout.Ready().Peek(), layout.Bounds().Peek())
	}

	// Rebinding to an already-laid-out enabled anchor verifies synchronously without waiting a paint frame.
	source.Set(enabledEl)
	ui.Flush()
	want := enabledEl.Bounds()
	if !layout.Ready().Peek() || layout.Bounds().Peek() != want {
		t.Fatalf("enabled anchor waited for paint before publishing ready: ready=%v bounds=%v want=%v",
			layout.Ready().Peek(), layout.Bounds().Peek(), want)
	}
	// Disabling and re-enabling the rebound anchor updates Ready cleanly.
	toggleDis.Set(true)
	tt.Frame()
	if layout.Ready().Peek() || layout.Bounds().Peek() != (ui.Rect{}) {
		t.Fatalf("rebound anchor stayed ready after disable: ready=%v bounds=%v",
			layout.Ready().Peek(), layout.Bounds().Peek())
	}
	toggleDis.Set(false)
	tt.Frame()
	if !layout.Ready().Peek() || layout.Bounds().Peek() != want {
		t.Fatalf("rebound anchor did not recover after re-enable: ready=%v bounds=%v",
			layout.Ready().Peek(), layout.Bounds().Peek())
	}

	// Under a singular ancestor transform WindowToLocal cannot probe disabled state; fail closed.
	source.Set(singularEl)
	ui.Flush()
	if layout.Ready().Peek() || layout.Bounds().Peek() != (ui.Rect{}) {
		t.Fatalf("singular-ancestor anchor published bounds without paint verification: ready=%v bounds=%v",
			layout.Ready().Peek(), layout.Bounds().Peek())
	}

	// Clearing source releases all probes cleanly.
	source.Set(ui.Element{})
	ui.Flush()
	if layout.Ready().Peek() || probeCountFor(c) != 0 {
		t.Fatalf("cleared source left ready=%v probes=%d", layout.Ready().Peek(), probeCountFor(c))
	}
}

func TestAnchorRemovalRetiresWithoutInput(t *testing.T) {
	ui.TakeTurn(t)
	var el ui.Element
	var c *ui.Context
	open := ui.NewSignal(true)
	calls := 0
	tt := ui.NewTester(func() {
		c = ui.Current()
		el = ui.Box().Style(s.Size(40, 20))
		WatchAnchor(el, open, func() { calls++ })
	}, 140, 80)
	defer tt.Close()
	el.Remove()
	tt.Frame()
	tt.Frame()
	if open.Peek() || calls != 1 || probeCountFor(c) != 0 {
		t.Fatalf("open=%v discard=%d probes=%d", open.Peek(), calls, probeCountFor(c))
	}
}

func TestAnchorReopensWhileUnhiding(t *testing.T) {
	ui.TakeTurn(t)
	hidden, open := ui.NewSignal(false), ui.NewSignal(false)
	var guard func() bool
	tt := ui.NewTester(func() {
		guard = WatchAnchor(ui.Box().Style(s.Size(40, 20)).Hidden(hidden), open, nil)
	}, 140, 80)
	defer tt.Close()
	hidden.Set(true)
	tt.Frame()
	hidden.Set(false)
	open.Set(true)
	tt.Frame()
	tt.Frame()
	if !guard() {
		t.Error("reopen was discarded before layout")
	}
}

func TestWatchAnchorDiscardReopensDisabledAnchor(t *testing.T) {
	ui.TakeTurn(t)
	open, blocked := ui.NewSignal(true), ui.NewSignal(false)
	calls := 0
	var guard func() bool
	tt := ui.NewTester(func() {
		guard = WatchAnchorWith(ui.Box().Style(s.Size(32)), WatchAnchorOptions{Open: open, Disabled: blocked, Discard: func() {
			calls++
			if calls < 4 {
				open.Set(true)
			}
		}})
	}, 120, 120)
	defer tt.Close()
	for want := 1; want <= 2; want++ {
		blocked.Set(true)
		tt.Frame()
		if calls != want || open.Peek() || guard() {
			t.Fatalf("disabled anchor: discards=%d want %d open=%v", calls, want, open.Peek())
		}
		blocked.Set(false)
		open.Set(true)
		tt.Frame()
		if !guard() {
			t.Fatal("recovered anchor unavailable")
		}
	}
}

func TestWatchAnchorCleanupPreservesReplacement(t *testing.T) {
	ui.TakeTurn(t)
	shown, open := ui.NewSignal(true), ui.NewSignal(true)
	source := ui.NewSignal(ui.Element{})
	var replacement ui.Element
	var c *ui.Context
	calls := 0
	tt := ui.NewTester(func() {
		c = ui.Current()
		ui.Column().Children(func() {
			replacement = ui.Box().Style(s.Size(32))
			ui.Show(shown.Get, func() {
				source.Set(ui.Box().Style(s.Size(32)))
				WatchAnchorWith(ui.Element{}, WatchAnchorOptions{Source: source, Open: open, Discard: func() { calls++ }})
			})
		})
	}, 120, 120)
	defer tt.Close()
	c.Post(func() { shown.Set(false); source.Set(replacement) })
	tt.Frame()
	if !open.Peek() || calls != 0 {
		t.Fatalf("replacement open=%v discards=%d", open.Peek(), calls)
	}
}

func TestWatchAnchorSlotUnmountsWithWatch(t *testing.T) {
	ui.TakeTurn(t)
	shown, open := ui.NewSignal(true), ui.NewSignal(true)
	slot := NewAnchorSlot()
	calls := 0
	tt := ui.NewTester(func() {
		ui.Show(shown, func() {
			WatchAnchorWith(ui.Element{}, WatchAnchorOptions{Source: slot, Open: open, Discard: func() { calls++ }})
			slot.Bind(ui.Box().Style(s.Size(32)))
		})
	}, 120, 120)
	defer tt.Close()
	tt.Frame()
	if !slot.Peek().Valid() || !open.Peek() {
		t.Fatal("anchor did not open")
	}
	shown.Set(false)
	tt.Frame()
	if open.Peek() || calls != 1 {
		t.Fatalf("unmounted slot open=%v discards=%d", open.Peek(), calls)
	}
}

func TestWatchAnchorDiscardFlush(t *testing.T) {
	for _, removed := range []bool{false, true} {
		name := "disabled"
		if removed {
			name = "removed"
		}
		t.Run(name, func(t *testing.T) {
			ui.TakeTurn(t)
			open, blocked := ui.NewSignal(true), ui.NewSignal(false)
			calls := 0
			var c *ui.Context
			var el ui.Element
			var guard func() bool
			tt := ui.NewTester(func() {
				c = ui.Current()
				el = ui.Box().Style(s.Size(32))
				guard = WatchAnchorWith(el, WatchAnchorOptions{Open: open, Disabled: blocked, Discard: func() {
					calls++
					if calls < 4 {
						open.Set(true)
						ui.Flush()
					}
				}})
			}, 120, 120)
			defer tt.Close()
			if !guard() {
				t.Fatal("anchor unavailable")
			}
			if removed {
				el.Remove()
				guard()
				if open.Peek() {
					t.Error("removed anchor reopened before the next frame")
				}
			} else {
				c.Post(func() { blocked.Set(true); guard() })
			}
			tt.Frame()
			tt.Frame()
			if open.Peek() || calls != 1 {
				t.Fatalf("unavailable anchor open=%v discards=%d", open.Peek(), calls)
			}
		})
	}
}
