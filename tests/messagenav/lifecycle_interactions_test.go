package messagenav_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSecondaryButtonHijackBlocksRailAndDirectory(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Label: "First turn", Detail: "Opening context.", Meta: "Turn 1"},
		{ID: "t2", Label: "Second turn", Detail: "Middle context.", Meta: "Turn 2"},
		{ID: "t3", Label: "Third turn", Detail: "Closing context.", Meta: "Turn 3"},
	}

	t.Run("rail", func(t *testing.T) {
		var st messagenav.State
		var calls int
		var lastID string
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				messagenav.Rail(&st, entries, messagenav.Options{
					Label:      prop.Str("Turns"),
					ActiveID:   prop.Str("t1"),
					Height:     200,
					OnNavigate: func(id string) { calls++; lastID = id },
				})
			})
		}, testkit.WithSize(400, 300), testkit.WithReduceMotion(true))

		rowA, ok := h.Find("First turn")
		if !ok {
			t.Fatal("missing First turn tick")
		}
		rowB, ok := h.Find("Second turn")
		if !ok {
			t.Fatal("missing Second turn tick")
		}
		h.PressButton(rowA.Center(), 0, 1)
		h.PressButton(rowB.Center(), 1, 1)
		h.ReleaseButton(rowB.Center(), 0)
		h.ReleaseButton(rowB.Center(), 1)
		if calls != 0 {
			t.Fatalf("secondary-button hijack navigated rail: calls=%d lastID=%q", calls, lastID)
		}

		// Normal primary click and Enter still navigate cleanly.
		h.ClickAt(rowB.Center())
		if calls != 1 || lastID != "t2" {
			t.Fatalf("normal rail click after hijack failed: calls=%d lastID=%q", calls, lastID)
		}
		h.Key(0, ui.KeyEnter)
		if calls != 2 || lastID != "t2" {
			t.Fatalf("Enter on rail after hijack failed: calls=%d lastID=%q", calls, lastID)
		}
	})

	t.Run("directory", func(t *testing.T) {
		var st messagenav.State
		var calls int
		var lastID string
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(8)).Children(func() {
				messagenav.Directory(&st, entries, messagenav.DirectoryOptions{
					Options: messagenav.Options{
						Label:      prop.Str("Turns"),
						ActiveID:   prop.Str("t1"),
						Height:     240,
						OnNavigate: func(id string) { calls++; lastID = id },
					},
				})
			})
		}, testkit.WithSize(400, 320), testkit.WithReduceMotion(true))

		rowA, ok := h.Find("First turn")
		if !ok {
			t.Fatal("missing First turn row")
		}
		rowB, ok := h.Find("Second turn")
		if !ok {
			t.Fatal("missing Second turn row")
		}
		h.PressButton(rowA.Center(), 0, 1)
		h.PressButton(rowB.Center(), 1, 1)
		h.ReleaseButton(rowB.Center(), 0)
		h.ReleaseButton(rowB.Center(), 1)
		if calls != 0 {
			t.Fatalf("secondary-button hijack navigated directory: calls=%d lastID=%q", calls, lastID)
		}

		// Normal primary click and Enter still navigate cleanly.
		h.ClickAt(rowB.Center())
		if calls != 1 || lastID != "t2" {
			t.Fatalf("normal directory click after hijack failed: calls=%d lastID=%q", calls, lastID)
		}
		h.Key(0, ui.KeyEnter)
		if calls != 2 || lastID != "t2" {
			t.Fatalf("Enter on directory after hijack failed: calls=%d lastID=%q", calls, lastID)
		}
	})
}

func TestStateFuncNilUnmountsWithoutStaticFallback(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Round: 1, Label: "First turn", Detail: "Opening context.", Meta: "Turn 1"},
		{ID: "t2", Round: 2, Label: "Second turn", Detail: "Middle context.", Meta: "Turn 2"},
	}

	t.Run("rail", func(t *testing.T) {
		var staticA messagenav.State
		stateSig := ui.NewSignal(&staticA)
		var calls int
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				ui.DynamicOn(stateSig.Get, func(st *messagenav.State) {
					messagenav.Rail(st, entries, messagenav.Options{
						Label:      prop.Str("Turns"),
						ActiveID:   prop.Str("t1"),
						Height:     200,
						OnNavigate: func(string) { calls++ },
					})
				})
			})
		}, testkit.WithSize(480, 300), testkit.WithReduceMotion(true))

		row, ok := h.Find("Second turn")
		if !ok {
			t.Fatal("initial rail tick missing")
		}
		h.MoveTo(row.Center())
		h.Advance(220 * time.Millisecond)
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
			t.Fatal("expected hover preview before nil transition")
		}

		// A -> nil must unmount rail and preview immediately (no fallback to staticA).
		stateSig.Set(nil)
		h.Frame()
		if _, ok := h.Find("Second turn"); ok {
			t.Fatal("rail remained mounted after StateFunc returned nil")
		}
		if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
			t.Fatal("rail preview tooltip remained after StateFunc returned nil")
		}
		if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
			t.Fatalf("nil rail left active work: anim=%v req=%v timers=%d", h.Animating(), h.FrameRequested(), h.Timers())
		}

		// nil -> A remounts cleanly with single callback delivery.
		stateSig.Set(&staticA)
		h.Frame()
		row2, ok := h.Find("Second turn")
		if !ok {
			t.Fatal("remounted rail tick missing")
		}
		h.ClickAt(row2.Center())
		if calls != 1 {
			t.Fatalf("remounted rail callback count = %d, want 1", calls)
		}
	})

	t.Run("directory", func(t *testing.T) {
		var staticA messagenav.State
		stateSig := ui.NewSignal(&staticA)
		var calls int
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(8)).Children(func() {
				ui.DynamicOn(stateSig.Get, func(st *messagenav.State) {
					messagenav.Directory(st, entries, messagenav.DirectoryOptions{
						Options: messagenav.Options{
							Label:      prop.Str("Turns"),
							ActiveID:   prop.Str("t1"),
							Height:     240,
							OnNavigate: func(string) { calls++ },
						},
						Search: true,
					})
				})
			})
		}, testkit.WithSize(400, 320), testkit.WithReduceMotion(true))

		if _, ok := h.Find("Second turn"); !ok {
			t.Fatal("initial directory row missing")
		}
		stateSig.Set(nil)
		h.Frame()
		if _, ok := h.Find("Second turn"); ok {
			t.Fatal("directory remained mounted after StateFunc returned nil")
		}

		stateSig.Set(&staticA)
		h.Frame()
		row2, ok := h.Find("Second turn")
		if !ok {
			t.Fatal("remounted directory row missing")
		}
		h.ClickAt(row2.Center())
		if calls != 1 {
			t.Fatalf("remounted directory callback count = %d, want 1", calls)
		}
	})

	t.Run("navigator", func(t *testing.T) {
		var staticA messagenav.NavigatorState
		staticA.SetOpen(true)
		stateSig := ui.NewSignal(&staticA)
		var calls int
		h := testkit.New(t, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				ui.DynamicOn(stateSig.Get, func(st *messagenav.NavigatorState) {
					messagenav.Navigator(st, entries, messagenav.NavigatorOptions{
						Options: messagenav.Options{
							Label:      prop.Str("Turns"),
							ActiveID:   prop.Str("t1"),
							Height:     200,
							OnNavigate: func(string) { calls++ },
						},
					})
				})
			})
		}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		if _, ok := h.AccessByRole(ui.RolePopup, "Turns"); !ok {
			t.Fatal("initial navigator popup missing")
		}
		stateSig.Set(nil)
		h.Frame()
		if _, ok := h.AccessByRole(ui.RolePopup, "Turns"); ok {
			t.Fatal("navigator popup remained mounted after StateFunc returned nil")
		}
		if _, ok := h.AccessByRole(ui.RoleButton, "Open navigation"); ok {
			t.Fatal("navigator trigger remained mounted after StateFunc returned nil")
		}

		staticA.SetOpen(true)
		stateSig.Set(&staticA)
		h.Frame()
		pop, ok := h.AccessByRole(ui.RolePopup, "Turns")
		if !ok {
			t.Fatal("remounted navigator popup missing")
		}
		row2, ok := h.Find("Second turn")
		if !ok || !pop.Bounds.Contains(row2.Center()) {
			t.Fatalf("remounted navigator directory entry missing inside popup: ok=%v row=%+v pop=%+v", ok, row2, pop.Bounds)
		}
		h.ClickAt(row2.Center())
		if calls != 1 {
			t.Fatalf("remounted navigator callback count = %d, want 1", calls)
		}
	})
}

func TestRailWaveAndTimersStopOnUnavailableStates(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Label: "First turn", Detail: "Opening context.", Meta: "Turn 1"},
		{ID: "t2", Label: "Second turn", Detail: "Middle context.", Meta: "Turn 2"},
		{ID: "t3", Label: "Third turn", Detail: "Closing context.", Meta: "Turn 3"},
	}

	type modeCase struct {
		name string
	}
	for _, tc := range []modeCase{
		{name: "window_hidden"},
		{name: "window_inactive"},
		{name: "ancestor_disabled"},
		{name: "out_of_view"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st messagenav.State
			disSig := ui.NewSignal(false)
			scrollSt := ui.NewScrollState()
			// Keep the native scrollbar flash timer out of the component idle check.
			h := testkit.New(t, func() {
				if tc.name == "out_of_view" {
					ui.ScrollView().TrackScroll(scrollSt).Style(s.Width(480), s.Height(260)).Children(func() {
						ui.Column().Style(s.Padding(16)).Children(func() {
							messagenav.Rail(&st, entries, messagenav.Options{
								Label:    prop.Str("Turns"),
								ActiveID: prop.Str("t1"),
								Height:   180,
							})
							ui.Box().Style(s.Height(900))
						})
					})
					return
				}
				ui.Column().Disabled(disSig).Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
					messagenav.Rail(&st, entries, messagenav.Options{
						Label:    prop.Str("Turns"),
						ActiveID: prop.Str("t1"),
						Height:   180,
					})
				})
			},
				testkit.WithPreferences(ui.Preferences{AlwaysShowScrollbars: true}), testkit.WithSize(480, 300), testkit.WithMode(theme.AppearanceLight))

			setUnavailable := func(unavail bool) {
				switch tc.name {
				case "window_hidden":
					h.SetWindowHidden(unavail)
				case "window_inactive":
					h.SetWindowActive(!unavail)
				case "ancestor_disabled":
					disSig.Set(unavail)
					h.Frame()
				case "out_of_view":
					if unavail {
						scrollSt.ScrollTo(0, 600)
					} else {
						scrollSt.ScrollTo(0, 0)
					}
					h.Frame()
				}
				h.Frame()
			}

			assertStopped := func(phase string) {
				t.Helper()
				if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
					t.Fatalf("%s (%s): preview tooltip still open", tc.name, phase)
				}
				if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
					t.Fatalf("%s (%s): active work remained: anim=%v req=%v timers=%d",
						tc.name, phase, h.Animating(), h.FrameRequested(), h.Timers())
				}
			}

			// Phase 1: interrupt mid-wave and mid-cold-hover dwell (30ms < dwell delay).
			row, ok := h.Find("Second turn")
			if !ok {
				t.Fatal("target tick missing")
			}
			pt := row.Center()
			h.MoveTo(pt)
			h.Advance(30 * time.Millisecond)
			setUnavailable(true)
			assertStopped("first-frame-after-dwell-interrupt")

			h.Advance(250 * time.Millisecond)
			assertStopped("past-dwell-delay")

			h.Advance(2 * time.Second)
			assertStopped("long-window-after-dwell-interrupt")

			// Phase 2: restore availability, open preview, enter leave grace, then interrupt.
			setUnavailable(false)
			h.MoveTo(ui.Point{X: 420, Y: 250})
			h.Advance(200 * time.Millisecond)
			row, ok = h.Find("Second turn")
			if !ok {
				t.Fatal("target tick missing after restore")
			}
			h.MoveTo(row.Center())
			h.Advance(220 * time.Millisecond)
			if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
				t.Fatal("preview did not reopen after restoring availability")
			}
			h.MoveTo(ui.Point{X: 420, Y: 250})
			h.Advance(40 * time.Millisecond)
			if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
				t.Fatal("preview should still be active during leave grace")
			}

			setUnavailable(true)
			assertStopped("first-frame-after-grace-interrupt")

			h.Advance(250 * time.Millisecond)
			assertStopped("past-grace-and-fade")

			h.Advance(2 * time.Second)
			assertStopped("long-window-after-grace-interrupt")
		})
	}
}

func TestNavigatorCallbackReopenPreservesPanelAndFocus(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Round: 1, Label: "First turn", Detail: "First source text.", Meta: "Turn 1"},
		{ID: "t2", Round: 2, Label: "Second turn", Detail: "Second source text.", Meta: "Turn 2"},
	}

	t.Run("on_navigate_reopen_same_state", func(t *testing.T) {
		for _, flushMid := range []bool{false, true} {
			name := "same_batch"
			if flushMid {
				name = "close_flush_reopen"
			}
			t.Run(name, func(t *testing.T) {
				var st messagenav.NavigatorState
				st.SetOpen(true)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16)).Children(func() {
						messagenav.Navigator(&st, entries, messagenav.NavigatorOptions{
							Options: messagenav.Options{
								Label:    prop.Str("Turns"),
								ActiveID: prop.Str("t1"),
								Height:   220,
								OnNavigate: func(string) {
									st.SetOpen(false)
									if flushMid {
										ui.Flush()
									}
									st.SetOpen(true)
								},
							},
						})
					})
				}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				pop, ok := h.AccessByRole(ui.RolePopup, "Turns")
				if !ok {
					t.Fatal("navigator popup missing")
				}
				row, ok := h.Find("Second turn")
				if !ok || !pop.Bounds.Contains(row.Center()) {
					t.Fatalf("directory entry missing inside popup: ok=%v row=%+v pop=%+v", ok, row, pop.Bounds)
				}
				h.ClickAt(row.Center())
				h.Frame()

				if !st.Open() {
					t.Fatal("NavigatorState.Open became false after callback reopened panel")
				}
				if _, ok := h.AccessByRole(ui.RolePopup, "Turns"); !ok {
					t.Fatal("panel popup dismissed despite callback reopen")
				}
				if h.Focused("Open navigation") {
					t.Fatal("dismiss stole focus back to trigger while reopened panel is open")
				}
			})
		}
	})

	t.Run("on_latest_reopen_same_state", func(t *testing.T) {
		for _, flushMid := range []bool{false, true} {
			name := "same_batch"
			if flushMid {
				name = "close_flush_reopen"
			}
			t.Run(name, func(t *testing.T) {
				var st messagenav.NavigatorState
				st.SetOpen(true)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16)).Children(func() {
						messagenav.Navigator(&st, entries, messagenav.NavigatorOptions{
							Options: messagenav.Options{
								Label:    prop.Str("Turns"),
								ActiveID: prop.Str("t1"),
								Height:   220,
							},
							OnLatest: func() {
								st.SetOpen(false)
								if flushMid {
									ui.Flush()
								}
								st.SetOpen(true)
							},
						})
					})
				}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				btn, ok := h.AccessByRole(ui.RoleButton, "Return to latest")
				if !ok {
					t.Fatal("Return to latest button missing")
				}
				h.ClickAt(btn.Bounds.Center())
				h.Frame()

				if !st.Open() {
					t.Fatal("NavigatorState.Open became false after OnLatest reopened panel")
				}
				if _, ok := h.AccessByRole(ui.RolePopup, "Turns"); !ok {
					t.Fatal("panel popup dismissed despite OnLatest reopen")
				}
				if h.Focused("Open navigation") {
					t.Fatal("dismiss stole focus back to trigger while reopened panel is open")
				}
			})
		}
	})

	t.Run("on_navigate_and_latest_swap_state", func(t *testing.T) {
		for _, trigger := range []string{"navigate", "latest"} {
			t.Run(trigger, func(t *testing.T) {
				var stateA, stateB messagenav.NavigatorState
				stateA.SetOpen(true)
				stateSig := ui.NewSignal(&stateA)
				swapToB := func() {
					stateB.SetOpen(true)
					stateSig.Set(&stateB)
				}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16)).Children(func() {
						ui.DynamicOn(stateSig.Get, func(st *messagenav.NavigatorState) {
							messagenav.Navigator(st, entries, messagenav.NavigatorOptions{
								Options: messagenav.Options{
									Label:      prop.Str("Turns"),
									ActiveID:   prop.Str("t1"),
									Height:     220,
									OnNavigate: func(string) { swapToB() },
								},
								OnLatest: swapToB,
							})
						})
					})
				}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
				h.SetLocale("en")

				if trigger == "navigate" {
					pop, ok := h.AccessByRole(ui.RolePopup, "Turns")
					if !ok {
						t.Fatal("navigator popup missing")
					}
					row, ok := h.Find("Second turn")
					if !ok || !pop.Bounds.Contains(row.Center()) {
						t.Fatalf("directory entry missing inside popup: ok=%v row=%+v pop=%+v", ok, row, pop.Bounds)
					}
					h.ClickAt(row.Center())
				} else {
					btn, ok := h.AccessByRole(ui.RoleButton, "Return to latest")
					if !ok {
						t.Fatal("Return to latest button missing")
					}
					h.ClickAt(btn.Bounds.Center())
				}
				h.Frame()

				if !stateB.Open() {
					t.Fatalf("%s: new state B was closed after swap", trigger)
				}
				if _, ok := h.AccessByRole(ui.RolePopup, "Turns"); !ok {
					t.Fatalf("%s: swapped state B popup missing", trigger)
				}
				if h.Focused("Open navigation") {
					t.Fatalf("%s: old state dismiss stole focus to trigger on state B", trigger)
				}
			})
		}
	})
}

func TestRailEmptyEntryIDPreviewLifecycle(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "", Label: "Root anchor", Detail: "Empty identifier entry.", Meta: "Turn 0"},
		{ID: "t2", Label: "Second turn", Detail: "Middle context.", Meta: "Turn 2"},
	}
	var st messagenav.State
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Background(s.Palette.Background)).Children(func() {
			messagenav.Rail(&st, entries, messagenav.Options{
				Label:    prop.Str("Turns"),
				ActiveID: prop.Str("t2"),
				Height:   200,
			})
		})
	}, testkit.WithSize(480, 300), testkit.WithMode(theme.AppearanceLight))

	row, ok := h.Find("Root anchor")
	if !ok {
		t.Fatal("empty-ID tick missing")
	}
	pt := row.Center()

	// 1. Cold hover opens preview for empty-ID entry.
	h.MoveTo(pt)
	h.Advance(220 * time.Millisecond)
	tip, ok := h.AccessByRole(ui.RoleTooltip, "")
	if !ok || !strings.Contains(strings.Join(h.Texts(), "\n"), "Empty identifier entry.") {
		t.Fatalf("empty-ID cold hover did not open preview tooltip: ok=%v tip=%+v texts=%v", ok, tip, h.Texts())
	}

	// 2. Slipping off the rail keeps preview open during 80ms leave grace,
	//    and returning across the edge keeps it open.
	h.MoveTo(ui.Point{X: 420, Y: 250})
	h.Advance(45 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("empty-ID preview dropped before 80ms leave grace expired")
	}
	h.MoveTo(pt)
	h.Advance(150 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("empty-ID preview did not stay open after cross-edge return")
	}

	// 3. Escape dismisses and suppresses re-opening while still hovering the same empty-ID entry.
	h.Key(0, ui.KeyEscape)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("Escape did not close empty-ID preview")
	}
	h.Advance(300 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("empty-ID preview reopened while still hovered after Escape")
	}

	// 4. Leaving the rail clears suppression; re-entering opens preview again.
	h.MoveTo(ui.Point{X: 420, Y: 250})
	h.Advance(250 * time.Millisecond)
	h.MoveTo(pt)
	h.Advance(220 * time.Millisecond)
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); !ok {
		t.Fatal("empty-ID preview did not reopen after leaving rail and re-entering")
	}
}

func TestMessageNavDisabledContracts(t *testing.T) {
	entries := []messagenav.Entry{
		{ID: "t1", Round: 1, Label: "First turn", Detail: "Opening context.", Meta: "Turn 1"},
		{ID: "t2", Round: 2, Label: "Second turn", Detail: "Middle context.", Meta: "Turn 2"},
	}

	t.Run("rail", func(t *testing.T) {
		var st messagenav.State
		var fires int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return messagenav.Rail(&st, entries, messagenav.Options{
					Label:      prop.Str("Turns"),
					ActiveID:   prop.Str("t1"),
					Height:     200,
					OnNavigate: func(string) { fires++ },
				})
			},
			Trigger: func(h *testkit.Harness) {
				if row, ok := h.Find("Second turn"); ok {
					h.ClickAt(row.Center())
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("directory", func(t *testing.T) {
		var st messagenav.State
		var fires int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return messagenav.Directory(&st, entries, messagenav.DirectoryOptions{
					Options: messagenav.Options{
						Label:      prop.Str("Turns"),
						ActiveID:   prop.Str("t1"),
						Height:     240,
						OnNavigate: func(string) { fires++ },
					},
				})
			},
			Trigger: func(h *testkit.Harness) {
				if row, ok := h.Find("Second turn"); ok {
					h.ClickAt(row.Center())
				}
			},
			Fires: func() int { return fires },
		})
	})

	t.Run("navigator", func(t *testing.T) {
		var st messagenav.NavigatorState
		var fires int
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return messagenav.Navigator(&st, entries, messagenav.NavigatorOptions{
					Options: messagenav.Options{
						Label:      prop.Str("Turns"),
						ActiveID:   prop.Str("t1"),
						Height:     200,
						OnNavigate: func(string) { fires++ },
					},
				})
			},
			Trigger: func(h *testkit.Harness) {
				if row, ok := h.Find("Second turn"); ok {
					h.ClickAt(row.Center())
				}
			},
			Fires: func() int { return fires },
		})
	})
}
