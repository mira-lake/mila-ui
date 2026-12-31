package motion_test

import (
	"bytes"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPanelRevealPushFourEdgesAndRetainedState(t *testing.T) {
	edges := []struct {
		name       string
		edge       motion.PanelRevealEdge
		horizontal bool
		beforeMain bool
	}{
		{"right", motion.PanelEdgeRight, true, false},
		{"left", motion.PanelEdgeLeft, true, true},
		{"top", motion.PanelEdgeTop, false, true},
		{"bottom", motion.PanelEdgeBottom, false, false},
	}

	for _, tc := range edges {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			draft := ui.NewSignal("")
			var mainEl, panelEl ui.Element
			mountCount := 0

			const panelSize = float32(200)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				buildMain := func() {
					mainEl = ui.Box().Style(
						s.Grow(1), s.MinWidth(0), s.MinHeight(0),
						s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
					).Children(func() {
						ui.Text("Workspace").Style(s.Padding(12))
					})
				}
				buildPanel := func() {
					motion.PanelReveal(open, motion.PanelRevealOptions{
						Mode: motion.PanelRevealPush,
						Edge: tc.edge,
						Size: panelSize,
					}, func() {
						mountCount++
						panelEl = ui.Column().Style(
							s.Width(s.Fill), s.Height(s.Fill),
							s.Background(func() s.Color { return tok.Get().Surface.Raised }),
							s.Padding(12), s.Gap(8),
						).Children(func() {
							ui.Text("Inspector").Style(s.FontWeight(600))
							ui.TextInput(draft).Style(s.Height(28), s.Width(s.Fill)).Label("panel-filter")
						})
					})
				}

				if tc.horizontal {
					ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(0), s.Align(s.Stretch)).Children(func() {
						if tc.beforeMain {
							buildPanel()
							buildMain()
						} else {
							buildMain()
							buildPanel()
						}
					})
				} else {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(0), s.Align(s.Stretch)).Children(func() {
						if tc.beforeMain {
							buildPanel()
							buildMain()
						} else {
							buildMain()
							buildPanel()
						}
					})
				}
			}, testkit.WithSize(640, 480), testkit.WithMode(theme.AppearanceDark))

			if h.Animating() || h.FrameRequested() {
				t.Fatal("initial closed mount should not schedule frames")
			}
			extentOf := func(el ui.Element) float32 {
				b := el.LayoutBounds()
				if tc.horizontal {
					return b.W
				}
				return b.H
			}
			expectedFull := float32(640)
			if !tc.horizontal {
				expectedFull = 480
			}
			if got := extentOf(mainEl); got != expectedFull {
				t.Fatalf("closed main extent=%v, want %v", got, expectedFull)
			}

			// Open: smoothly yields main workspace while keeping inner panel locked at panelSize.
			open.Set(true)
			h.Frame()
			if !h.Animating() && !h.FrameRequested() {
				t.Fatal("opening PanelReveal did not schedule animation frames")
			}
			h.Advance(48 * time.Millisecond)
			midMain := extentOf(mainEl)
			midPanel := extentOf(panelEl)
			if !(midMain < expectedFull && midMain > expectedFull-panelSize) {
				t.Fatalf("mid-open main extent=%v, expected strictly between %v and %v", midMain, expectedFull-panelSize, expectedFull)
			}
			if math.Abs(float64(midPanel-panelSize)) > 0.5 {
				t.Fatalf("inner panel reflowed mid-open: got %v, want locked %v", midPanel, panelSize)
			}
			midOpenPix := slices.Clone(h.Image().Pix)

			// Settle open.
			h.SettleMotion(time.Second)
			if got := extentOf(mainEl); math.Abs(float64(got-(expectedFull-panelSize))) > 0.5 {
				t.Fatalf("settled open main extent=%v, want %v", got, expectedFull-panelSize)
			}
			if bytes.Equal(midOpenPix, h.Image().Pix) {
				t.Fatal("mid-open frame matched settled frame")
			}

			// Type a draft inside the panel so we can verify retention & native undo across close/reopen.
			h.MustClick("panel-filter")
			h.Type("notes")
			if draft.Peek() != "notes" {
				t.Fatalf("draft=%q, want notes", draft.Peek())
			}

			// Close: drops focus and accessibility on frame 1 while gliding shut faster than open.
			open.Set(false)
			h.Frame()
			if !h.Animating() && !h.FrameRequested() {
				t.Fatal("closing PanelReveal did not schedule animation frames")
			}
			if _, ok := h.AccessNamed("panel-filter"); ok {
				t.Fatal("closing panel remained in accessibility tree on frame 1")
			}
			if h.Focused("panel-filter") {
				t.Fatal("closing panel kept keyboard focus on frame 1")
			}

			// Mid-close: main workspace is smoothly reclaiming space.
			h.Advance(48 * time.Millisecond)
			midCloseMain := extentOf(mainEl)
			if !(midCloseMain > expectedFull-panelSize && midCloseMain < expectedFull) {
				t.Fatalf("mid-close main extent=%v, want between %v and %v", midCloseMain, expectedFull-panelSize, expectedFull)
			}

			// Settle closed cleanly.
			h.SettleMotion(time.Second)
			if got := extentOf(mainEl); got != expectedFull {
				t.Fatalf("settled closed main extent=%v, want %v", got, expectedFull)
			}

			// Reopen: body was never remounted, draft and native Ctrl+Z undo survive intact.
			open.Set(true)
			h.Frame()
			h.SettleMotion(time.Second)
			if mountCount != 1 {
				t.Fatalf("retained panel body mounted %d times, want 1", mountCount)
			}
			if draft.Peek() != "notes" {
				t.Fatalf("draft lost across toggle: %q", draft.Peek())
			}
			h.MustClick("panel-filter")
			h.Key(ui.Ctrl, ui.KeyZ)
			if draft.Peek() != "" {
				t.Fatalf("native undo lost across toggle: %q", draft.Peek())
			}
		})
	}
}

func TestPanelRevealPersistentOverlayFourEdgesPaintBudgetAndPassThrough(t *testing.T) {
	edges := []struct {
		name string
		edge motion.PanelRevealEdge
	}{
		{"right", motion.PanelEdgeRight},
		{"left", motion.PanelEdgeLeft},
		{"top", motion.PanelEdgeTop},
		{"bottom", motion.PanelEdgeBottom},
	}

	for _, tc := range edges {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			mainClicks := 0
			panelClicks := 0
			var mainEl ui.Element

			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Box().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
				).Children(func() {
					mainEl = ui.Box().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Align(s.Center), s.Justify(s.Center),
					).Children(func() {
						ui.Button("Main Action").OnClick(func() { mainClicks++ })
					})
					motion.PanelReveal(open, motion.PanelRevealOptions{
						Mode: motion.PanelRevealOverlay,
						Edge: tc.edge,
						Size: 160,
					}, func() {
						ui.Column().Style(
							s.Width(s.Fill), s.Height(s.Fill),
							s.Background(func() s.Color { return tok.Get().Surface.Raised }),
							s.Padding(12),
						).Children(func() {
							ui.Button("Panel Action").OnClick(func() { panelClicks++ })
						})
					})
				})
			}, testkit.WithSize(640, 480), testkit.WithMode(theme.AppearanceLight))

			beforeMain := mainEl.LayoutBounds()

			open.Set(true)
			h.Frame()
			if !h.Animating() && !h.FrameRequested() {
				t.Fatal("overlay PanelReveal did not animate on open")
			}

			// Overlay animation frames must run purely at paint time (Made == 0, Measured == 0).
			h.AssertBudget("overlay-panel-paint-only", testkit.Budget{
				Made:     testkit.Zero,
				Measured: testkit.Zero,
			}, func() {
				h.Advance(64 * time.Millisecond)
				h.Advance(64 * time.Millisecond)
			})

			h.SettleMotion(time.Second)
			if got := mainEl.LayoutBounds(); got != beforeMain {
				t.Fatalf("overlay panel changed main workspace bounds: %+v -> %+v", beforeMain, got)
			}

			// Main workspace button outside overlay panel remains clickable while panel stays open.
			h.MustClick("Main Action")
			if mainClicks != 1 {
				t.Fatalf("mainClicks=%d, want 1", mainClicks)
			}
			h.MustClick("Panel Action")
			if panelClicks != 1 {
				t.Fatalf("panelClicks=%d, want 1", panelClicks)
			}

			// Closing immediately drops panel accessibility and settles cleanly.
			open.Set(false)
			h.Frame()
			if _, ok := h.AccessNamed("Panel Action"); ok {
				t.Fatal("closing overlay panel remained accessible on frame 1")
			}
			h.SettleMotion(time.Second)
			if h.Animating() || h.FrameRequested() {
				t.Fatal("closing overlay panel did not settle")
			}
		})
	}
}

func TestPanelRevealUnmountOnCloseAndAutoSize(t *testing.T) {
	t.Run("unmount-on-close", func(t *testing.T) {
		open := ui.NewSignal(true)
		mounts := 0
		unmounts := 0

		h := testkit.New(t, func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Height(s.Fill))
				motion.PanelReveal(open, motion.PanelRevealOptions{
					Mode:           motion.PanelRevealPush,
					Edge:           motion.PanelEdgeRight,
					Size:           180,
					UnmountOnClose: true,
				}, func() {
					mounts++
					ui.OnCleanup(func() { unmounts++ })
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
				})
			})
		}, testkit.WithSize(500, 300), testkit.WithMode(theme.AppearanceDark))

		if mounts != 1 || unmounts != 0 {
			t.Fatalf("initial mounts=%d unmounts=%d, want 1/0", mounts, unmounts)
		}
		open.Set(false)
		h.Frame()
		h.SettleMotion(time.Second)
		if unmounts != 1 {
			t.Fatalf("UnmountOnClose did not unmount body on settle: unmounts=%d", unmounts)
		}
		open.Set(true)
		h.Frame()
		h.SettleMotion(time.Second)
		if mounts != 2 {
			t.Fatalf("reopening UnmountOnClose did not remount fresh body: mounts=%d", mounts)
		}
	})

	t.Run("auto-size-push-dynamic-resize-and-edge-axis-switch", func(t *testing.T) {
		open := ui.NewSignal(false)
		edge := ui.NewSignal(motion.PanelEdgeRight)
		bodyW := ui.NewSignal(float32(140))
		bodyH := ui.NewSignal(float32(90))
		var panelEl ui.Element

		h := testkit.New(t, func() {
			horiz := ui.NewMemo(func() bool {
				e := edge.Get()
				return e == motion.PanelEdgeLeft || e == motion.PanelEdgeRight
			})
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Direction(func() s.Axis {
					if horiz.Get() {
						return s.Horizontal
					}
					return s.Vertical
				}),
			).Children(func() {
				ui.Box().Style(
					s.Grow(1),
					s.Width(func() s.Length {
						if horiz.Get() {
							return 0
						}
						return s.Fill
					}),
					s.Height(func() s.Length {
						if horiz.Get() {
							return s.Fill
						}
						return 0
					}),
				)
				ui.DynamicOn(edge.Get, func(curEdge motion.PanelRevealEdge) {
					motion.PanelReveal(open, motion.PanelRevealOptions{
						Mode: motion.PanelRevealPush,
						Edge: curEdge,
					}, func() {
						panelEl = ui.Box().Style(
							s.Width(func() s.Length {
								if horiz.Get() {
									return s.Px(bodyW.Get())
								}
								return s.Fill
							}),
							s.Height(func() s.Length {
								if horiz.Get() {
									return s.Fill
								}
								return s.Px(bodyH.Get())
							}),
						)
					})
				})
			})
		}, testkit.WithSize(500, 320), testkit.WithMode(theme.AppearanceLight))

		// Cold first open without Size settles in-flow to measure 140 DIP cleanly.
		open.Set(true)
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatal("cold auto-size open should snap cleanly on first measurement")
		}
		if got := panelEl.LayoutBounds().W; math.Abs(float64(got-140)) > 0.5 {
			t.Fatalf("cold auto-size open width=%v, want 140", got)
		}

		// While settled open, dynamic body growth updates layout freely (not frozen at 140).
		bodyW.Set(210)
		h.Frame()
		if got := panelEl.LayoutBounds().W; math.Abs(float64(got-210)) > 0.5 {
			t.Fatalf("auto-size panel did not resize dynamically while open: width=%v, want 210", got)
		}

		// Subsequent close animates smoothly using the updated 210 DIP width.
		open.Set(false)
		h.Frame()
		if !h.Animating() && !h.FrameRequested() {
			t.Fatal("auto-size panel did not animate close after dynamic resize")
		}
		h.SettleMotion(time.Second)

		// Reopen animates smoothly and lands at 210 DIP.
		open.Set(true)
		h.Frame()
		if !h.Animating() && !h.FrameRequested() {
			t.Fatal("auto-size panel did not animate reopen using cached width")
		}
		h.SettleMotion(time.Second)
		if got := panelEl.LayoutBounds().W; math.Abs(float64(got-210)) > 0.5 {
			t.Fatalf("auto-size reopen settled width=%v, want 210", got)
		}

		// Close and switch to PanelEdgeTop: must NOT reuse horizontal width (210) as height (90).
		open.Set(false)
		h.Frame()
		h.SettleMotion(time.Second)
		edge.Set(motion.PanelEdgeTop)
		open.Set(true)
		h.Frame()
		if got := panelEl.LayoutBounds().H; math.Abs(float64(got-90)) > 0.5 {
			t.Fatalf("top-edge auto-size height=%v, want natural 90 (not previous horizontal 210)", got)
		}
		// Immediately closing right after cold vertical measurement animates smoothly.
		open.Set(false)
		h.Frame()
		if !h.Animating() && !h.FrameRequested() {
			t.Fatal("immediate close after cold vertical auto-size measurement did not animate")
		}
		h.SettleMotion(time.Second)
	})
}

func TestPanelRevealNaturalExtentCanShrinkToZero(t *testing.T) {
	for _, axis := range []string{"width", "height"} {
		t.Run(axis, func(t *testing.T) {
			open := ui.NewSignal(true)
			extent := ui.NewSignal(float32(180))
			edge := motion.PanelEdgeLeft
			if axis == "height" {
				edge = motion.PanelEdgeTop
			}

			h := testkit.New(t, func() {
				var parent ui.Element
				if axis == "width" {
					parent = ui.Row()
				} else {
					parent = ui.Column()
				}
				parent.Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Box().Style(s.Grow(1)).Children(func() {
						ui.Text("neighbor").Style(s.Position(s.Absolute), s.Right(0), s.Bottom(0))
					})
					motion.PanelReveal(open, motion.PanelRevealOptions{Edge: edge}, func() {
						if axis == "width" {
							ui.Box().Style(s.Width(extent), s.Height(s.Fill))
						} else {
							ui.Box().Style(s.Height(extent), s.Width(s.Fill))
						}
					}).Style(s.Overflow(s.Clip))
				})
			}, testkit.WithSize(360, 320), testkit.WithMode(theme.AppearanceDark))

			position := func() float32 {
				t.Helper()
				b := h.MustFind("neighbor")
				if axis == "width" {
					return 360 - b.X - b.W
				}
				return 320 - b.Y - b.H
			}
			if got := position(); got != 180 {
				t.Fatalf("initial neighbor at %v, want 180", got)
			}
			extent.Set(0)
			h.Frame()
			for _, next := range []bool{false, true} {
				open.Set(next)
				h.Frame()
				for range 6 {
					h.Advance(48 * time.Millisecond)
					if got := position(); got != 0 {
						t.Fatalf("open=%v with zero content moved neighbor to %v", next, got)
					}
				}
			}
			extent.Set(90)
			h.Frame()
			if got := position(); got != 90 {
				t.Fatalf("resized neighbor at %v, want 90", got)
			}
			for _, next := range []bool{false, true} {
				open.Set(next)
				h.Frame()
				h.Advance(32 * time.Millisecond)
				if got := position(); got <= 0 || got >= 90 {
					t.Fatalf("open=%v with resized content: mid-animation neighbor at %v", next, got)
				}
				h.SettleMotion(time.Second)
			}
			if got := position(); got != 90 {
				t.Fatalf("reopened neighbor at %v, want 90", got)
			}
		})
	}
}

func TestPanelRevealExplicitSizeDoesNotOverwriteNaturalMeasurement(t *testing.T) {
	open := ui.NewSignal(true)
	size := ui.NewSignal(float32(0))

	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.DynamicOn(size.Get, func(sz float32) {
				motion.PanelReveal(
					open,
					motion.PanelRevealOptions{Size: sz},
					func() {
						ui.Box().Style(s.Width(180), s.Height(s.Fill))
					},
				)
			})
			ui.Text("neighbor")
		})
	}, testkit.WithSize(500, 80), testkit.WithMode(theme.AppearanceDark))

	if got := h.MustFind("neighbor").X; got != 180 {
		t.Fatalf("initial natural X=%v, want 180", got)
	}
	size.Set(240)
	h.Frame()
	if got := h.MustFind("neighbor").X; got != 240 {
		t.Fatalf("explicit size X=%v, want 240", got)
	}

	// Switching back to natural measurement and closing animates cleanly from 180.
	size.Set(0)
	h.Frame()
	if got := h.MustFind("neighbor").X; got != 180 {
		t.Fatalf("restored natural X=%v, want 180", got)
	}
	open.Set(false)
	h.Frame()
	if !h.Animating() && !h.FrameRequested() {
		t.Fatal("closing back to natural measurement did not animate")
	}
	if got := h.MustFind("neighbor").X; got >= 180 || got <= 0 {
		t.Fatalf("closing from natural 180 after 16ms: neighbor X=%v, want strictly in (0, 180)", got)
	}
}

func TestPanelRevealControllerEnvelopesReversalAndGuards(t *testing.T) {
	t.Run("envelopes-and-continuous-reversal", func(t *testing.T) {
		open := ui.NewSignal(false)
		var ctrl *motion.PanelRevealController
		h := testkit.New(t, func() {
			host := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
			ctrl = motion.NewPanelReveal(host, open, motion.PanelRevealStepOptions{
				Edge: motion.PanelEdgeRight,
			})
			host.Children(func() {
				layer := ui.Box().Style(s.Width(180), s.Height(180)).
					Hidden(func() bool { return !ctrl.Frame().Get().Visible })
				ctrl.ApplyContent(layer)
			})
		}, testkit.WithSize(400, 300), testkit.WithMode(theme.AppearanceDark))

		f := ctrl.Frame().Peek()
		if f.Visible || f.Active || f.Blur != 0 || f.Progress != 0 {
			t.Fatalf("unexpected initial closed frame: %+v", f)
		}

		// Start opening.
		open.Set(true)
		h.Frame()
		f = ctrl.Frame().Peek()
		if !f.Active || !f.Visible || f.Closing {
			t.Fatalf("frame-1 open state wrong: %+v", f)
		}
		h.Advance(16 * time.Millisecond)
		f = ctrl.Frame().Peek()
		if !(f.Progress > 0 && f.Progress < 0.72) {
			t.Fatalf("expected early open progress, got %+v", f)
		}
		if f.Blur <= 0 {
			t.Fatalf("expected subtle blur early in open, got %+v", f)
		}
		dx, dy := f.SlidePercent()
		if dx <= 0 || dy != 0 {
			t.Fatalf("right edge SlidePercent=(%v,%v), want dx>0 dy=0", dx, dy)
		}

		// Mid-flight reversal: blur and opacity stay continuous immediately at reversal.
		blurBefore := f.Blur
		opacityBefore := f.Opacity
		open.Set(false)
		// Check pose right at the reversal clock (before advancing 16ms).
		fRev := ctrl.Frame().Peek()
		if !fRev.Active || !fRev.Closing {
			t.Fatalf("expected active closing on reversal: %+v", fRev)
		}
		if math.Abs(float64(fRev.Blur-blurBefore)) > 0.05 || math.Abs(float64(fRev.Opacity-opacityBefore)) > 0.05 {
			t.Fatalf("reversal jumped blur/opacity: before=(%v,%v) after=(%v,%v)",
				blurBefore, opacityBefore, fRev.Blur, fRev.Opacity)
		}

		// Finish closing, then open fully and confirm blur clears before open settle.
		h.SettleMotion(time.Second)
		f = ctrl.Frame().Peek()
		if f.Active || f.Visible || f.Blur != 0 {
			t.Fatalf("reversal close did not settle: %+v", f)
		}

		open.Set(true)
		h.Frame()
		h.Advance(110 * time.Millisecond)
		f = ctrl.Frame().Peek()
		if f.Progress < 0.72 {
			t.Fatalf("expected progress >= 0.72 past midpoint, got %v", f.Progress)
		}
		if f.Blur != 0 {
			t.Fatalf("blur lingered past clear threshold: %+v", f)
		}
		h.SettleMotion(time.Second)
		f = ctrl.Frame().Peek()
		if f.Active || !f.Open || f.Blur != 0 || f.Opacity != 1 {
			t.Fatalf("open did not settle cleanly: %+v", f)
		}
		if sdx, sdy := f.SlidePercent(); sdx != 0 || sdy != 0 {
			t.Fatalf("settled open SlidePercent=(%v,%v), want (0,0)", sdx, sdy)
		}
	})

	t.Run("guards-and-offwindow-resume", func(t *testing.T) {
		for _, tc := range []struct {
			name                            string
			optReduce, sysReduce, hide, ina bool
		}{
			{"instance-reduce", true, false, false, false},
			{"system-reduce", false, true, false, false},
			{"window-hidden", false, false, true, false},
			{"window-inactive", false, false, false, true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				open := ui.NewSignal(false)
				h := testkit.New(t, func() {
					theme.WithReducedMotion(ui.NewSignal(tc.optReduce), func() {
						ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
							ui.Box().Style(s.Grow(1), s.Height(s.Fill))
							motion.PanelReveal(open, motion.PanelRevealOptions{
								Mode: motion.PanelRevealPush,
								Edge: motion.PanelEdgeRight,
								Size: 180,
								Blur: float32(math.NaN()),
							}, func() {
								ui.Text("Guard Panel")
							})
						})
					}).Style(s.Size(s.Fill))
				}, testkit.WithSize(500, 300), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(tc.sysReduce))

				if tc.hide {
					h.SetWindowHidden(true)
				}
				if tc.ina {
					h.SetWindowActive(false)
				}
				open.Set(true)
				h.Frame()
				if h.Animating() || h.FrameRequested() {
					t.Fatalf("%s: PanelReveal scheduled frames under guard", tc.name)
				}
				if !h.HasText("Guard Panel") {
					t.Fatalf("%s: panel body missing", tc.name)
				}
				// Returning from hidden/inactive after an off-window toggle must NOT replay stale motion.
				if tc.hide || tc.ina {
					open.Set(false)
					if tc.hide {
						h.SetWindowHidden(false)
					}
					if tc.ina {
						h.SetWindowActive(true)
					}
					h.Frame()
					if h.Animating() || h.FrameRequested() {
						t.Fatalf("%s: stale off-window toggle replayed on resume", tc.name)
					}
				}
			})
		}
	})

	t.Run("hidden-ancestor-route", func(t *testing.T) {
		open := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(true).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Box().Style(s.Grow(1), s.Height(s.Fill))
					motion.PanelReveal(open, motion.PanelRevealOptions{
						Mode: motion.PanelRevealPush,
						Edge: motion.PanelEdgeRight,
						Size: 200,
					}, func() {
						ui.Text("Hidden Route Panel")
					})
				})
			})
		}, testkit.WithSize(500, 300), testkit.WithMode(theme.AppearanceDark))

		open.Set(true)
		h.Frame()
		h.Advance(32 * time.Millisecond)
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatal("PanelReveal inside Hidden(true) ancestor kept animating")
		}
	})

	t.Run("push-late-disabled-reenable-while-closed", func(t *testing.T) {
		open := ui.NewSignal(true)
		lateDisabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			wrap := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
			wrap.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(0)).Children(func() {
					ui.Box().Style(s.Grow(1), s.Height(s.Fill))
					motion.PanelReveal(open, motion.PanelRevealOptions{
						Mode: motion.PanelRevealPush,
						Edge: motion.PanelEdgeRight,
						Size: 200,
					}, func() {
						ui.Column().Style(
							s.Width(s.Fill), s.Height(s.Fill),
							s.Background(func() s.Color { return tok.Get().Surface.Raised }),
							s.Padding(12),
						).Children(func() {
							ui.Text("Push Disabled Panel")
						})
					})
				})
			})
			wrap.Disabled(lateDisabled)
		}, testkit.WithSize(600, 320), testkit.WithMode(theme.AppearanceDark))

		// Begin closing, then apply late Disabled(true) mid-close so it snaps shut.
		open.Set(false)
		h.Frame()
		if !h.Animating() && !h.FrameRequested() {
			t.Fatal("expected push close to be animating before late Disabled")
		}
		lateDisabled.Set(true)
		h.Frame()
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatal("late Disabled(true) mid-close did not settle push panel")
		}

		// Re-enable while the panel remains closed; next open must animate.
		lateDisabled.Set(false)
		h.Frame()
		h.Frame()
		open.Set(true)
		h.Frame()
		if !h.Animating() && !h.FrameRequested() {
			t.Fatal("push panel did not recover animated open after re-enabling while closed")
		}
		h.SettleMotion(time.Second)
	})

	t.Run("oneshot-snap-and-disable-blur-on-reversal", func(t *testing.T) {
		open := ui.NewSignal(false)
		var ctrl, noBlurCtrl *motion.PanelRevealController

		h := testkit.New(t, func() {
			host := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
			ctrl = motion.NewPanelReveal(
				host,
				open,
				motion.PanelRevealStepOptions{
					Edge: motion.PanelEdgeRight,
				},
			)
			noBlurCtrl = motion.NewPanelReveal(
				host,
				open,
				motion.PanelRevealStepOptions{
					Edge:        motion.PanelEdgeRight,
					DisableBlur: true,
				},
			)
		}, testkit.WithSize(400, 300), testkit.WithMode(theme.AppearanceDark))

		// 1. One-shot Snap must not suppress a toggle on the next frame.
		ctrl.Snap()
		noBlurCtrl.Snap()
		h.Frame()
		open.Set(true)
		h.Frame()
		if !ctrl.Frame().Peek().Active || (!h.Animating() && !h.FrameRequested()) {
			t.Fatalf("one-shot Snap poisoned next toggle: frame=%+v", ctrl.Frame().Peek())
		}

		// 2. Mid-open with active blur on ctrl and zero blur on noBlurCtrl -> reverse.
		h.Advance(16 * time.Millisecond)
		if ctrl.Frame().Peek().Blur <= 0 {
			t.Fatalf("expected active blur before reversal: %+v", ctrl.Frame().Peek())
		}
		if b := noBlurCtrl.Frame().Peek().Blur; b != 0 {
			t.Fatalf("DisableBlur=true leaked blur=%v during open", b)
		}
		open.Set(false)
		if b := noBlurCtrl.Frame().Peek().Blur; b != 0 {
			t.Fatalf("DisableBlur=true on reversal leaked blur=%v", b)
		}
		for _, step := range []time.Duration{16 * time.Millisecond, 32 * time.Millisecond, 48 * time.Millisecond} {
			h.Advance(step)
			if b := noBlurCtrl.Frame().Peek().Blur; b != 0 {
				t.Fatalf("DisableBlur=true leaked blur=%v after %v", b, step)
			}
		}
		h.SettleMotion(time.Second)
	})

	t.Run("blur-layer-used-midflight-and-idle-at-rest", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			mode motion.PanelRevealMode
		}{
			{"push", motion.PanelRevealPush},
			{"overlay", motion.PanelRevealOverlay},
		} {
			t.Run(tc.name, func(t *testing.T) {
				open := ui.NewSignal(false)
				reduce := ui.NewSignal(false)
				h := testkit.New(t, func() {
					tok := theme.TokensOf()
					panelBody := func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(36, 42, 54)), s.Padding(12)).Children(func() {
							ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(52, 62, 78)), s.Radius(8), s.Padding(10), s.Gap(6)).Children(func() {
								ui.Box().Style(s.Width(120), s.Height(28), s.Background(s.RGB(88, 128, 224)), s.Radius(4))
								ui.Text("Composite Inspector").Style(s.FontWeight(600))
							})
						})
					}
					theme.WithReducedMotion(reduce, func() {
						if tc.mode == motion.PanelRevealOverlay {
							ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(func() s.Color { return tok.Get().Surface.Canvas })).Children(func() {
								ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
								motion.PanelReveal(open, motion.PanelRevealOptions{
									Mode: tc.mode,
									Edge: motion.PanelEdgeRight,
									Size: 200,
								}, panelBody)
							})
						} else {
							ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(0), s.Background(func() s.Color { return tok.Get().Surface.Canvas })).Children(func() {
								ui.Box().Style(s.Grow(1), s.Height(s.Fill))
								motion.PanelReveal(open, motion.PanelRevealOptions{
									Mode: tc.mode,
									Edge: motion.PanelEdgeRight,
									Size: 200,
								}, panelBody)
							})
						}
					}).Style(s.Size(s.Fill))
				}, testkit.WithSize(600, 360), testkit.WithMode(theme.AppearanceDark))

				// Initial closed: zero blur layers drawn.
				if got := h.Stats().Layers; got != 0 {
					t.Fatalf("initial closed rendered %d layers, want 0", got)
				}

				// Mid-open: blur allocates and paints an offscreen layer.
				layersBefore := h.Stats().Layers
				open.Set(true)
				h.Frame()
				h.Advance(16 * time.Millisecond)
				if got := h.Stats().Layers - layersBefore; got == 0 {
					t.Fatal("mid-open blurred panel did not render a blur layer")
				}

				// Settled open: subsequent frames render zero blur layers.
				h.SettleMotion(time.Second)
				settledBefore := h.Stats().Layers
				h.Frame()
				if got := h.Stats().Layers - settledBefore; got != 0 {
					t.Fatalf("settled open rendered %d extra blur layers, want 0", got)
				}

				// Mid-blur snap to closed settles immediately with zero blur layers on subsequent frames.
				open.Set(false)
				h.Frame()
				reduce.Set(true)
				h.Frame()
				if h.Animating() || h.FrameRequested() {
					t.Fatal("mid-blur snap to closed left pending frames")
				}
				closedBefore := h.Stats().Layers
				h.Frame()
				if got := h.Stats().Layers - closedBefore; got != 0 {
					t.Fatalf("settled closed rendered %d extra blur layers, want 0", got)
				}
			})
		}
	})
}

func TestPanelRevealStaticConstantAndNonClobberingWatchDisabled(t *testing.T) {
	t.Run("static-constant-push-overlay-and-snap", func(t *testing.T) {
		type panelFlag bool
		for _, mode := range []motion.PanelRevealMode{motion.PanelRevealPush, motion.PanelRevealOverlay} {
			for _, openConst := range []bool{true, false} {
				var ctrl *motion.PanelRevealController
				h := testkit.New(t, func() {
					host := ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(0))
					ctrl = motion.NewPanelReveal(host, panelFlag(openConst), motion.PanelRevealStepOptions{})
					host.Children(func() {
						ui.Box().Style(s.Grow(1), s.Height(s.Fill))
						motion.PanelReveal(openConst, motion.PanelRevealOptions{
							Mode: mode,
							Edge: motion.PanelEdgeRight,
							Size: 160,
						}, func() {
							ui.Text("StaticPanel")
						})
					})
				}, testkit.WithSize(400, 200), testkit.WithMode(theme.AppearanceDark))

				if h.Animating() || h.FrameRequested() {
					t.Fatalf("static PanelReveal(mode=%v, open=%v) scheduled frames", mode, openConst)
				}
				if got := ctrl.Frame().Peek().Open; got != openConst {
					t.Fatalf("static NewPanelReveal Open=%v, want %v", got, openConst)
				}
				// Snap on a static controller must not nil-deref.
				ctrl.Snap()
				h.Frame()
				if h.Animating() || h.FrameRequested() {
					t.Fatal("Snap on static controller scheduled frames")
				}
				h.Close()
			}
		}
	})

	t.Run("watch-disabled-preserves-caller-draw-both-orders", func(t *testing.T) {
		marker := s.RGB(20, 220, 80)
		for _, drawFirst := range []bool{true, false} {
			name := "watch-then-draw"
			if drawFirst {
				name = "draw-then-watch"
			}
			t.Run(name, func(t *testing.T) {
				open := ui.NewSignal(false)
				disabled := ui.NewSignal(false)
				var host ui.Element
				var ctrl *motion.PanelRevealController
				h := testkit.New(t, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(0, 0, 0)), s.Padding(12)).Disabled(disabled).Children(func() {
						host = ui.Box().Style(s.Width(180), s.Height(100))
						drawFn := func(p *ui.Painter, r ui.Rect) {
							p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 8, H: 8}, marker, 0)
						}
						if drawFirst {
							host.Draw(drawFn)
						}
						ctrl = motion.NewPanelReveal(host, open, motion.PanelRevealStepOptions{Edge: motion.PanelEdgeRight})
						ctrl.WatchDisabled(host)
						if !drawFirst {
							host.Draw(drawFn)
						}
					})
				}, testkit.WithSize(240, 140), testkit.WithoutTheme())

				b := host.Bounds()
				if px := h.Image().RGBAAt(int(b.X+2), int(b.Y+2)); px.G < 180 {
					t.Fatalf("%s: host Draw was clobbered: pixel=%v", name, px)
				}
				open.Set(true)
				h.Frame()
				h.Advance(32 * time.Millisecond)
				if !ctrl.Frame().Peek().Active {
					t.Fatalf("%s: expected active panel reveal before disabling", name)
				}
				disabled.Set(true)
				h.Frame()
				h.Frame()
				if ctrl.Frame().Peek().Active || h.Animating() || h.FrameRequested() {
					t.Fatalf("%s: WatchDisabled did not settle active reveal on disable", name)
				}
				h.Close()
			})
		}
	})
}

func TestPanelRevealPushReanimatesAfterDisabledCloseAndReenable(t *testing.T) {
	open := ui.NewSignal(true)
	disabled := ui.NewSignal(false)
	var panelEl ui.Element

	h := testkit.New(t, func() {
		ui.Row().Disabled(disabled.Get).Style(s.Width(600), s.Height(240)).Children(func() {
			ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill))
			panelEl = motion.PanelReveal(open, motion.PanelRevealOptions{
				Edge: motion.PanelEdgeRight,
				Size: 200,
			}, func() {
				ui.Text("Inspector")
			})
		})
	}, testkit.WithSize(600, 240))

	// Disable while settled open, close while disabled, then re-enable while closed.
	disabled.Set(true)
	h.Frame()
	open.Set(false)
	h.Frame()
	disabled.Set(false)
	h.Frame()
	h.Frame()

	// Reopening after re-enable should animate from closed instead of snapping.
	open.Set(true)
	h.Frame()
	w := panelEl.Bounds().W
	if !h.MotionPending() || w >= 199 {
		t.Fatalf("expected animated reopen after re-enable, got width=%.1f motionPending=%v", w, h.MotionPending())
	}
	h.Settle(time.Second)
	if got := panelEl.Bounds().W; math.Abs(float64(got-200)) > 1 {
		t.Fatalf("settled width = %.1f, want 200", got)
	}
}

func TestWatchDisabledRemovesProbeOnUnmount(t *testing.T) {
	shown := ui.NewSignal(true)
	open := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	var host ui.Element

	h := testkit.New(t, func() {
		host = ui.Box().Disabled(disabled.Get).Style(s.Size(120, 40))
		ui.Show(shown, func() {
			ctrl := motion.NewPanelReveal(host, open, motion.PanelRevealStepOptions{})
			ctrl.WatchDisabled(host)
		})
	}, testkit.WithSize(160, 80))

	for range 20 {
		shown.Set(false)
		h.Frame()
		shown.Set(true)
		h.Frame()
	}
	shown.Set(false)
	h.Frame()

	before := h.Stats().Painted
	disabled.Set(true)
	h.Frame()
	if delta := h.Stats().Painted - before; delta > 4 {
		t.Fatalf("leaked disabled probe children on host: repaint painted %d nodes (want <= 4)", delta)
	}
}

func TestAsyncPanelReveal(t *testing.T) {
	var src *ui.AsyncSource[bool]
	var ctrl *motion.PanelRevealController
	h := testkit.New(t, func() {
		open, supply := ui.NewAsyncSource[bool]()
		src = supply
		ctrl = motion.NewPanelReveal(ui.Box().Style(s.Size(40)), open, motion.PanelRevealStepOptions{})
		motion.PanelReveal(open.Get, motion.PanelRevealOptions{Size: 100, UnmountOnClose: true}, func() { ui.Text("Inspector") })
	})
	if h.HasText("Inspector") {
		t.Fatal("pending panel opened early")
	}
	src.Resolve(true)
	h.Frame()
	if f := ctrl.Frame().Peek(); f.Active || !f.Open || f.Progress != 1 || !h.HasText("Inspector") {
		t.Fatalf("first open lost: %+v", f)
	}
}

func TestAsyncPanelSuppressionAtReadiness(t *testing.T) {
	for _, reducedAtMount := range []bool{true, false} {
		name := "resume on close"
		if reducedAtMount {
			name = "resume before open"
		}
		t.Run(name, func(t *testing.T) {
			reduced := ui.NewSignal(reducedAtMount)
			closePanel := ui.NewSignal(false)
			var src *ui.AsyncSource[bool]
			var ctrl *motion.PanelRevealController
			h := testkit.New(t, func() {
				open, supply := ui.NewAsyncSource[bool]()
				src = supply
				theme.WithReducedMotion(ui.NewMemo(func() bool { return !closePanel.Get() && reduced.Get() }), func() {
					ctrl = motion.NewPanelReveal(ui.Box().Style(s.Size(40)), func() bool { return open.Get() && !closePanel.Get() }, motion.PanelRevealStepOptions{})
				})
			})
			reduced.Set(!reducedAtMount)
			h.Frame()
			src.Resolve(true)
			h.Frame()
			if f := ctrl.Frame().Peek(); f.Active || !f.Open || f.Progress != 1 {
				t.Fatalf("first sample did not settle: %+v", f)
			}
			closePanel.Set(true)
			h.Frame()
			if f := ctrl.Frame().Peek(); f.Active != reducedAtMount || f.Open {
				t.Fatalf("unexpected close after first sample: %+v", f)
			}
		})
	}
}

func TestPanelFrameFirstReadDuringCleanup(t *testing.T) {
	shown := ui.NewSignal(true)
	cleaned := false
	h := testkit.New(t, func() {
		ui.Show(shown, func() {
			frame := motion.NewPanelReveal(ui.Box(), true, motion.PanelRevealStepOptions{}).Frame()
			ui.OnCleanup(func() {
				if f := frame.Peek(); f.Active || f != frame.Get() {
					t.Errorf("unstable cleanup frame: %+v", f)
				}
				cleaned = true
			})
		})
	})
	shown.Set(false)
	h.Frame()
	if !cleaned {
		t.Fatal("cleanup did not run")
	}
}

func TestPanelSnapThenReopenInClick(t *testing.T) {
	open := ui.NewSignal(true)
	var ctrl *motion.PanelRevealController
	h := testkit.New(t, func() {
		ctrl = motion.NewPanelReveal(ui.Box().Style(s.Size(40)), open, motion.PanelRevealStepOptions{})
		ui.Button("Switch").OnClick(func() {
			open.Set(false)
			ctrl.Snap()
			open.Set(true)
		})
	})
	h.MustClick("Switch")
	testkit.Settle(t, h, 90)
	if f := ctrl.Frame().Peek(); !f.Open || f.Progress != 1 {
		t.Fatalf("lost reopen: %+v", f)
	}
}

func TestPanelSnapObserverClosesPanel(t *testing.T) {
	open := ui.NewSignal(false)
	var ctrl *motion.PanelRevealController
	h := testkit.New(t, func() {
		ctrl = motion.NewPanelReveal(ui.Box().Style(s.Size(40)), open, motion.PanelRevealStepOptions{})
		closeOnce := true
		ui.Watch(ctrl.Frame().Get, func(next, _ motion.PanelRevealFrame) {
			if closeOnce && next.Progress == 1 {
				closeOnce = false
				open.Set(false)
			}
		})
	})
	open.Set(true)
	h.Frame()
	h.Advance(32 * time.Millisecond)
	if !ctrl.Frame().Peek().Active {
		t.Fatal("expected opening motion")
	}
	ctrl.Snap()
	h.Advance(32 * time.Millisecond)
	if f := ctrl.Frame().Peek(); !f.Active || f.Open || f.Progress <= 0 || f.Progress >= 1 {
		t.Errorf("observer close did not animate: %+v", f)
	}
	testkit.Settle(t, h, 90)
	if f := ctrl.Frame().Peek(); open.Peek() || f.Open || f.Progress != 0 {
		t.Fatalf("lost observer close: %+v", f)
	}
	open.Set(true)
	h.Advance(32 * time.Millisecond)
	if f := ctrl.Frame().Peek(); !f.Active || !f.Open || f.Progress <= 0 || f.Progress >= 1 {
		t.Errorf("reopen did not animate: %+v", f)
	}
}

func TestPanelSnapObserverUnmountsPanel(t *testing.T) {
	shown, open := ui.NewSignal(true), ui.NewSignal(true)
	var ctrl *motion.PanelRevealController
	var host ui.Element
	h := testkit.New(t, func() {
		ui.Show(shown, func() {
			host = ui.Box().Style(s.Size(40))
			ctrl = motion.NewPanelReveal(host, open, motion.PanelRevealStepOptions{})
			ui.Watch(ctrl.Frame().Get, func(next, _ motion.PanelRevealFrame) {
				if !next.Visible {
					shown.Set(false)
				}
			})
		})
	})
	open.Set(false)
	h.Advance(32 * time.Millisecond)
	if !ctrl.Frame().Peek().Active {
		t.Fatal("expected closing motion")
	}
	ctrl.Snap()
	if host.Valid() || shown.Peek() {
		t.Fatal("settled observer did not unmount panel")
	}
	testkit.Settle(t, h, 90)
}

func TestPanelOverlayBlankAreaBlocksCoveredAction(t *testing.T) {
	var panel ui.Element
	open := ui.NewSignal(true)
	clicks := 0
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill, s.Fill)).Children(func() {
			ui.Button("Behind").Style(s.Size(s.Fill, s.Fill)).OnClick(func() { clicks++ })
			motion.PanelReveal(open, motion.PanelRevealOptions{Mode: motion.PanelRevealOverlay, Edge: motion.PanelEdgeLeft, Size: 160}, func() {
				panel = ui.Column().Style(s.Size(s.Fill, s.Fill))
			})
		})
	}, testkit.WithSize(400, 200), testkit.WithReduceMotion(true))
	h.ClickAt(panel.Bounds().Center())
	if clicks != 0 {
		t.Fatal("click inside blank panel reached the covered action")
	}
	h.MustClick("Behind")
	if clicks != 1 {
		t.Fatal("uncovered action was blocked")
	}
}
