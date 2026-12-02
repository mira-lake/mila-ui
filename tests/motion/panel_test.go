package motion_test

import (
	"bytes"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func countEffectLayers(t *testing.T, rt reflect.Value) int {
	t.Helper()
	if !rt.IsValid() || rt.Kind() != reflect.Pointer || rt.IsNil() {
		t.Fatal("missing MyGo runtime pointer for effectLayer inspection")
	}
	states := rt.Elem().FieldByName("states")
	if !states.IsValid() || states.Kind() != reflect.Map {
		t.Fatalf("unexpected MyGo runtime states field: %v", states.Kind())
	}
	count := 0
	iter := states.MapRange()
	for iter.Next() {
		st := iter.Value()
		if st.Kind() == reflect.Pointer && !st.IsNil() {
			layer := st.Elem().FieldByName("effectLayer")
			if layer.IsValid() && layer.Kind() == reflect.Pointer && !layer.IsNil() {
				count++
			}
		}
	}
	return count
}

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
			open := false
			draft := ""
			var mainH, panelH, inputH ui.Handle
			var mainBounds, panelBounds ui.Rect
			var localID *int

			const panelSize = float32(200)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				buildMain := func() {
					ui.Box(c.Key("main")).Grow(1).MinWidth(0).MinHeight(0).
						Background(c.Theme().Background).Bind(&mainH).Children(func() {
						ui.Text(c, "Workspace").Padding(12)
					})
				}
				buildPanel := func() {
					c.Key("panel")
					motion.PanelReveal(c, open, motion.PanelRevealOptions{
						Mode: motion.PanelRevealPush,
						Edge: tc.edge,
						Size: panelSize,
					}, func() {
						box := ui.Column(c).Fill().Background(c.Theme().Surface).Padding(12).Gap(8).Bind(&panelH)
						localID = ui.Local(box, "panel-id", func() int { return 42 })
						box.Children(func() {
							ui.Text(c, "Inspector").FontWeight(600)
							ui.TextInput(c, &draft).Height(28).FillWidth().Label("panel-filter")
						})
						// Bind input handle through a label lookup on the frame.
						_ = inputH
					})
				}

				if tc.horizontal {
					ui.Row(c).Fill().Gap(0).AlignItems(ui.Stretch).Children(func() {
						if tc.beforeMain {
							buildPanel()
							buildMain()
						} else {
							buildMain()
							buildPanel()
						}
					})
				} else {
					ui.Column(c).Fill().Gap(0).AlignItems(ui.Stretch).Children(func() {
						if tc.beforeMain {
							buildPanel()
							buildMain()
						} else {
							buildMain()
							buildPanel()
						}
					})
				}
				mainBounds = mainH.Bounds(c)
				panelBounds = panelH.Bounds(c)
			}, 640, 480)

			if tt.FramePending() {
				t.Fatal("initial closed mount should not schedule frames")
			}
			tt.Frame()
			closedMainExtent := mainBounds.W
			if !tc.horizontal {
				closedMainExtent = mainBounds.H
			}
			expectedFull := float32(640)
			if !tc.horizontal {
				expectedFull = 480
			}
			if closedMainExtent != expectedFull {
				t.Fatalf("closed main extent=%v, want %v", closedMainExtent, expectedFull)
			}
			origLocal := localID

			// Open: smoothly yields main workspace while keeping inner panel locked at panelSize.
			open = true
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("opening PanelReveal did not schedule animation frames")
			}
			tt.Advance(60 * time.Millisecond)
			tt.Frame()
			midMain := mainBounds.W
			midPanel := panelBounds.W
			if !tc.horizontal {
				midMain = mainBounds.H
				midPanel = panelBounds.H
			}
			if !(midMain < expectedFull && midMain > expectedFull-panelSize) {
				t.Fatalf("mid-open main extent=%v, expected strictly between %v and %v", midMain, expectedFull-panelSize, expectedFull)
			}
			if math.Abs(float64(midPanel-panelSize)) > 0.5 {
				t.Fatalf("inner panel reflowed mid-open: got %v, want locked %v", midPanel, panelSize)
			}
			midOpenPix := slices.Clone(tt.Image().Pix)

			// Settle open.
			tt.Advance(260 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("open PanelReveal did not settle to zero pending frames")
			}
			tt.Frame()
			openMain := mainBounds.W
			if !tc.horizontal {
				openMain = mainBounds.H
			}
			if math.Abs(float64(openMain-(expectedFull-panelSize))) > 0.5 {
				t.Fatalf("settled open main extent=%v, want %v", openMain, expectedFull-panelSize)
			}
			if bytes.Equal(midOpenPix, tt.Image().Pix) {
				t.Fatal("mid-open frame matched settled frame")
			}

			// Type a draft inside the panel so we can verify retention & native undo across close/reopen.
			if err := tt.Click("panel-filter"); err != nil {
				t.Fatalf("click panel-filter: %v", err)
			}
			tt.Type("notes")
			if draft != "notes" {
				t.Fatalf("draft=%q, want notes", draft)
			}

			// Close: drops focus and accessibility on frame 1 while gliding shut faster than open.
			open = false
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("closing PanelReveal did not schedule animation frames")
			}
			if _, ok := tt.Access("panel-filter"); ok {
				t.Fatal("closing panel remained in accessibility tree on frame 1")
			}
			if tt.Focused("panel-filter") {
				t.Fatal("closing panel kept keyboard focus on frame 1")
			}

			// After 60ms of 150ms close, main workspace is smoothly reclaiming space.
			tt.Advance(60 * time.Millisecond)
			tt.Frame()
			midCloseMain := mainBounds.W
			if !tc.horizontal {
				midCloseMain = mainBounds.H
			}
			if !(midCloseMain > expectedFull-panelSize && midCloseMain < expectedFull) {
				t.Fatalf("mid-close main extent=%v, want between %v and %v", midCloseMain, expectedFull-panelSize, expectedFull)
			}

			// By 180ms total close (>150ms), closing has settled completely with zero pending frames.
			tt.Advance(130 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("close PanelReveal did not settle within close window")
			}
			tt.Frame()
			reclaimedMain := mainBounds.W
			if !tc.horizontal {
				reclaimedMain = mainBounds.H
			}
			if reclaimedMain != expectedFull {
				t.Fatalf("settled closed main extent=%v, want %v", reclaimedMain, expectedFull)
			}

			// Reopen: local state, draft and native Ctrl+Z undo survive intact.
			open = true
			tt.Frame()
			tt.Advance(300 * time.Millisecond)
			if localID != origLocal {
				t.Fatal("panel local identity was replaced across close/reopen")
			}
			if draft != "notes" {
				t.Fatalf("draft lost across toggle: %q", draft)
			}
			if err := tt.Click("panel-filter"); err != nil {
				t.Fatalf("re-click panel-filter: %v", err)
			}
			tt.Key(ui.Ctrl, ui.KeyZ)
			if draft != "" {
				t.Fatalf("native undo lost across toggle: %q", draft)
			}
		})
	}
}

func TestPanelRevealPersistentOverlayFourEdgesAndPassThrough(t *testing.T) {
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
			open := false
			mainClicks := 0
			panelClicks := 0
			var mainH ui.Handle
			var mainBounds ui.Rect

			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Box(c).Fill().Background(c.Theme().Background).Children(func() {
					ui.Box(c.Key("main")).Fill().Bind(&mainH).Center().Children(func() {
						ui.Button(c, "Main Action").OnClick(func() { mainClicks++ })
					})
					c.Key("overlay-panel")
					motion.PanelReveal(c, open, motion.PanelRevealOptions{
						Mode: motion.PanelRevealOverlay,
						Edge: tc.edge,
						Size: 160,
					}, func() {
						ui.Column(c).Fill().Background(c.Theme().Surface).Padding(12).Children(func() {
							ui.Button(c, "Panel Action").OnClick(func() { panelClicks++ })
						})
					})
				})
				mainBounds = mainH.Bounds(c)
			}, 640, 480)

			tt.Frame()
			beforeMain := mainBounds

			open = true
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("overlay PanelReveal did not animate on open")
			}
			tt.Advance(300 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("overlay PanelReveal did not settle")
			}
			tt.Frame()
			if mainBounds != beforeMain {
				t.Fatalf("overlay panel changed main workspace bounds: %+v -> %+v", beforeMain, mainBounds)
			}

			// Main workspace button outside overlay panel remains clickable while panel stays open.
			if err := tt.Click("Main Action"); err != nil {
				t.Fatalf("click Main Action while overlay open: %v", err)
			}
			if mainClicks != 1 {
				t.Fatalf("mainClicks=%d, want 1", mainClicks)
			}
			if err := tt.Click("Panel Action"); err != nil {
				t.Fatalf("click Panel Action while overlay open: %v", err)
			}
			if panelClicks != 1 {
				t.Fatalf("panelClicks=%d, want 1", panelClicks)
			}

			// Closing immediately drops panel accessibility and passes hits through.
			open = false
			tt.Frame()
			if _, ok := tt.Access("Panel Action"); ok {
				t.Fatal("closing overlay panel remained accessible on frame 1")
			}
			tt.Advance(220 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("closing overlay panel did not settle")
			}
		})
	}
}

func TestPanelRevealUnmountOnCloseAndAutoSize(t *testing.T) {
	t.Run("unmount-on-close", func(t *testing.T) {
		open := true
		builds := 0
		var localID *int
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Row(c).Fill().Children(func() {
				ui.Box(c).Grow(1).FillHeight()
				c.Key("panel")
				motion.PanelReveal(c, open, motion.PanelRevealOptions{
					Mode:           motion.PanelRevealPush,
					Edge:           motion.PanelEdgeRight,
					Size:           180,
					UnmountOnClose: true,
				}, func() {
					builds++
					b := ui.Box(c).Fill()
					localID = ui.Local(b, "id", func() int { return builds })
				})
			})
		}, 500, 300)

		firstID := localID
		open = false
		tt.Frame()
		tt.Advance(220 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("UnmountOnClose did not settle")
		}
		settledBuilds := builds
		tt.Frame()
		if builds != settledBuilds {
			t.Fatalf("body kept building after settled UnmountOnClose: %d -> %d", settledBuilds, builds)
		}
		open = true
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		if localID == firstID {
			t.Fatal("UnmountOnClose did not drop and recreate body local state")
		}
	})

	t.Run("auto-size-push-dynamic-resize-and-edge-axis-switch", func(t *testing.T) {
		open := false
		edge := motion.PanelEdgeRight
		bodyW := float32(140)
		bodyH := float32(90)
		var panelH ui.Handle
		var bounds ui.Rect
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			horizontal := edge == motion.PanelEdgeLeft || edge == motion.PanelEdgeRight
			buildPanel := func() {
				c.Key("auto")
				motion.PanelReveal(c, open, motion.PanelRevealOptions{
					Mode: motion.PanelRevealPush,
					Edge: edge,
				}, func() {
					b := ui.Box(c).Bind(&panelH)
					if horizontal {
						b.Width(bodyW).FillHeight()
					} else {
						b.FillWidth().Height(bodyH)
					}
				})
			}
			if horizontal {
				ui.Row(c).Fill().Children(func() {
					ui.Box(c.Key("main")).Grow(1).FillHeight()
					buildPanel()
				})
			} else {
				ui.Column(c).Fill().Children(func() {
					buildPanel()
					ui.Box(c.Key("main")).Grow(1).FillWidth()
				})
			}
			bounds = panelH.Bounds(c)
		}, 500, 320)

		// Cold first open without Size settles in-flow to measure 140 DIP cleanly.
		open = true
		tt.Frame()
		if tt.FramePending() {
			t.Fatal("cold auto-size open should snap cleanly on first measurement")
		}
		tt.Frame()
		if math.Abs(float64(bounds.W-140)) > 0.5 {
			t.Fatalf("cold auto-size open width=%v, want 140", bounds.W)
		}

		// While settled open, dynamic body growth updates layout freely (not frozen at 140).
		bodyW = 210
		tt.Frame()
		tt.Frame()
		if math.Abs(float64(bounds.W-210)) > 0.5 {
			t.Fatalf("auto-size panel did not resize dynamically while open: width=%v, want 210", bounds.W)
		}

		// Subsequent close animates smoothly using the updated 210 DIP width.
		open = false
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("auto-size panel did not animate close after dynamic resize")
		}
		tt.Advance(220 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("auto-size close did not settle")
		}

		// Reopen animates smoothly and lands at 210 DIP.
		open = true
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("auto-size panel did not animate reopen using cached width")
		}
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if tt.FramePending() || math.Abs(float64(bounds.W-210)) > 0.5 {
			t.Fatalf("auto-size reopen settled width=%v pending=%v, want 210 false", bounds.W, tt.FramePending())
		}

		// Close and switch to PanelEdgeTop: must NOT reuse horizontal width (210) as height (90).
		open = false
		tt.Frame()
		tt.Advance(220 * time.Millisecond)
		edge = motion.PanelEdgeTop
		open = true
		tt.Frame()
		tt.Frame()
		if math.Abs(float64(bounds.H-90)) > 0.5 {
			t.Fatalf("top-edge auto-size height=%v, want natural 90 (not previous horizontal 210)", bounds.H)
		}
		// Immediately closing right after cold vertical measurement animates smoothly (one-shot Snap must not poison next toggle).
		open = false
		tt.Frame()
		if !tt.FramePending() {
			t.Fatal("immediate close after cold vertical auto-size measurement did not animate")
		}
		tt.Advance(220 * time.Millisecond)
		if tt.FramePending() {
			t.Fatal("vertical auto-size close did not settle")
		}
	})
}

func TestPanelRevealNaturalExtentCanShrinkToZero(t *testing.T) {
	for _, axis := range []string{"width", "height"} {
		t.Run(axis, func(t *testing.T) {
			open := true
			extent := float32(180)
			tt := ui.NewTester(func(c *ui.Context) {
				var parent ui.Element
				edge := motion.PanelEdgeLeft
				if axis == "width" {
					parent = ui.Row(c)
				} else {
					parent = ui.Column(c)
					edge = motion.PanelEdgeTop
				}
				parent.Fill().Children(func() {
					ui.Box(c).Grow(1).Children(func() {
						ui.Text(c, "neighbor").Absolute().Right(0).Bottom(0)
					})
					motion.PanelReveal(c, open, motion.PanelRevealOptions{Edge: edge}, func() {
						if axis == "width" {
							ui.Box(c).Width(extent).FillHeight()
						} else {
							ui.Box(c).Height(extent).FillWidth()
						}
					}).Clip()
				})
			}, 360, 320)
			position := func() float32 {
				t.Helper()
				b, ok := tt.Find("neighbor")
				if !ok {
					t.Fatal("missing neighbor")
				}
				if axis == "width" {
					return 360 - b.X - b.W
				}
				return 320 - b.Y - b.H
			}
			if got := position(); got != 180 {
				t.Fatalf("initial neighbor at %v, want 180", got)
			}
			extent = 0
			tt.Frame()
			for _, next := range []bool{false, true} {
				open = next
				tt.Frame()
				for range 6 {
					tt.Advance(50 * time.Millisecond)
					if got := position(); got != 0 {
						t.Fatalf("open=%v with zero content moved neighbor to %v", open, got)
					}
				}
			}
			extent = 90
			tt.Frame()
			if got := position(); got != 90 {
				t.Fatalf("resized neighbor at %v, want 90", got)
			}
			for _, next := range []bool{false, true} {
				open = next
				tt.Frame()
				tt.Advance(50 * time.Millisecond)
				if got := position(); got <= 0 || got >= 90 {
					t.Fatalf("open=%v with resized content: mid-animation neighbor at %v", open, got)
				}
				tt.Advance(250 * time.Millisecond)
			}
			if got := position(); got != 90 {
				t.Fatalf("reopened neighbor at %v, want 90", got)
			}
		})
	}
}

func TestPanelRevealMeasuresOnlyCommittedNaturalLayouts(t *testing.T) {
	open, closeNextPass := true, false
	size, zoom := float32(0), float32(1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Children(func() {
			motion.PanelReveal(c, open, motion.PanelRevealOptions{Size: size}, func() {
				ui.Box(c).Width(180).FillHeight()
			})
			ui.Text(c, "neighbor")
		})
		if closeNextPass {
			open, closeNextPass = false, false
			zoom = 1.1
		}
		c.SetZoom(zoom)
	}, 500, 80)
	tt.Frame() // commit and sample the natural width
	size = 240
	tt.Frame()
	// The first pass requests a natural layout but the second closes the
	// panel before layout. The committed 240 DIP box was explicitly sized.
	size, closeNextPass = 0, true
	tt.Frame()
	r, ok := tt.Find("neighbor")
	if !ok || math.Abs(float64(r.X/zoom-180)) > .01 || !tt.FramePending() {
		t.Fatalf("close started at %v DIP, want the last natural 180, pending=%v", r.X/zoom, tt.FramePending())
	}
}

func TestPanelRevealStepEnvelopesReversalAndGuards(t *testing.T) {
	t.Run("envelopes-and-continuous-reversal", func(t *testing.T) {
		open := false
		var frame motion.PanelRevealFrame
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			host := ui.Box(c.Key("host")).Fill()
			st := ui.Local(host, "reveal", func() motion.PanelRevealState { return motion.PanelRevealState{} })
			frame = st.Step(c, host, "ch", open, motion.PanelRevealStepOptions{
				Edge: motion.PanelEdgeRight,
			})
			host.Children(func() {
				if frame.Visible {
					layer := ui.Box(c.Key("layer")).Size(180, 180)
					frame.ApplyContent(layer)
				}
			})
		}, 400, 300)

		if frame.Visible || frame.Active || frame.Blur != 0 || frame.Progress != 0 {
			t.Fatalf("unexpected initial closed frame: %+v", frame)
		}

		// Start opening.
		open = true
		tt.Frame()
		if !frame.Active || !frame.Visible || frame.Closing {
			t.Fatalf("frame-0 open state wrong: %+v", frame)
		}
		tt.Advance(30 * time.Millisecond)
		if !(frame.Progress > 0 && frame.Progress < 0.72) {
			t.Fatalf("expected early open progress, got %+v", frame)
		}
		if frame.Blur <= 0 {
			t.Fatalf("expected subtle blur early in open, got %+v", frame)
		}
		dx, dy := frame.SlidePercent()
		if dx <= 0 || dy != 0 {
			t.Fatalf("right edge SlidePercent=(%v,%v), want dx>0 dy=0", dx, dy)
		}

		// Mid-flight reversal: blur and opacity stay continuous on the reversal frame.
		blurBefore := frame.Blur
		opacityBefore := frame.Opacity
		open = false
		tt.Frame()
		if !frame.Active || !frame.Closing {
			t.Fatalf("expected active closing on reversal: %+v", frame)
		}
		if math.Abs(float64(frame.Blur-blurBefore)) > 0.05 || math.Abs(float64(frame.Opacity-opacityBefore)) > 0.05 {
			t.Fatalf("reversal jumped blur/opacity: before=(%v,%v) after=(%v,%v)",
				blurBefore, opacityBefore, frame.Blur, frame.Opacity)
		}

		// Finish closing, then open fully and confirm blur clears before open settle.
		tt.Advance(220 * time.Millisecond)
		if frame.Active || frame.Visible || frame.Blur != 0 {
			t.Fatalf("reversal close did not settle: %+v", frame)
		}

		open = true
		tt.Frame()
		tt.Advance(140 * time.Millisecond) // past 72% progress on 220ms cubic-bezier(.22,1,.36,1)
		if frame.Progress < 0.72 {
			t.Fatalf("expected progress >= 0.72 at 140ms, got %v", frame.Progress)
		}
		if frame.Blur != 0 {
			t.Fatalf("blur lingered past clear threshold: %+v", frame)
		}
		tt.Advance(150 * time.Millisecond)
		if frame.Active || !frame.Open || frame.Blur != 0 || frame.Opacity != 1 {
			t.Fatalf("open did not settle cleanly: %+v", frame)
		}
		if sdx, sdy := frame.SlidePercent(); sdx != 0 || sdy != 0 {
			t.Fatalf("settled open SlidePercent=(%v,%v), want (0,0)", sdx, sdy)
		}
	})

	t.Run("guards-and-offwindow-resume-and-midblur-flush", func(t *testing.T) {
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
				open := false
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.SetTheme(theme.Theme(true))
					ui.Row(c).Fill().Children(func() {
						ui.Box(c).Grow(1).FillHeight()
						c.Key("p")
						motion.PanelReveal(c, open, motion.PanelRevealOptions{
							Mode:         motion.PanelRevealPush,
							Edge:         motion.PanelEdgeRight,
							Size:         180,
							ReduceMotion: tc.optReduce,
							Blur:         float32(math.NaN()),
						}, func() {
							ui.Text(c, "Guard Panel")
						})
					})
				}, 500, 300, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: tc.sysReduce}})

				if tc.hide {
					tt.SetWindowHidden(true)
				}
				if tc.ina {
					tt.SetWindowActive(false)
				}
				open = true
				tt.Frame()
				if tt.FramePending() {
					t.Fatalf("%s: PanelReveal scheduled frames under guard", tc.name)
				}
				if !tt.HasText("Guard Panel") {
					t.Fatalf("%s: panel body missing", tc.name)
				}
				// Returning from hidden/inactive after an off-window toggle must NOT replay stale motion.
				if tc.hide || tc.ina {
					open = false
					if tc.hide {
						tt.SetWindowHidden(false)
					}
					if tc.ina {
						tt.SetWindowActive(true)
					}
					tt.Frame()
					if tt.FramePending() {
						t.Fatalf("%s: stale off-window toggle replayed on resume", tc.name)
					}
				}
			})
		}

		// Late Disabled(true) applied after Children settles in-flight motion and recovers cleanly;
		// mid-blur snap to closed flushes the offscreen effect layer in one pass with zero pending frames.
		t.Run("late-disabled-and-midblur-snap-flush", func(t *testing.T) {
			open := false
			lateDisabled := false
			reduce := false
			var frame motion.PanelRevealFrame
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				wrapper := ui.Box(c.Key("wrap")).Fill()
				wrapper.Children(func() {
					host := ui.Box(c.Key("host")).Fill()
					st := ui.Local(host, "reveal", func() motion.PanelRevealState { return motion.PanelRevealState{} })
					frame = st.Step(c, host, "ch", open, motion.PanelRevealStepOptions{
						Edge:         motion.PanelEdgeRight,
						ReduceMotion: reduce,
					})
					host.Children(func() {
						if frame.NeedsDisabledWatch() {
							probe := ui.Box(c.Key("probe")).Absolute().Top(0).Left(0).Size(1, 1).PassThrough().IgnoreInput(true).AccessHidden(true)
							st.WatchDisabled(c, probe)
						}
						layer := ui.Box(c.Key("layer")).Absolute().Top(0).Right(0)
						switch {
						case !frame.Visible && frame.NeedsLayerFlush():
							layer.Size(1, 1).PassThrough().IgnoreInput(true).Disabled(true).DimDisabled(false).AccessHidden(true).
								Draw(func(_ *ui.Painter, _ ui.Rect) { frame.MarkLayerFlushed() })
						case !frame.Visible:
							layer.Size(180, 180).Hidden(true)
						default:
							layer.Size(180, 180)
							frame.ApplyContent(layer)
						}
					})
				})
				wrapper.Disabled(lateDisabled)
			}, 400, 300)

			// Mid-blur snap to closed triggers layer flush and clears it in the same paint pass.
			open = true
			tt.Frame()
			tt.Advance(25 * time.Millisecond)
			if !frame.Active || frame.Blur <= 0 {
				t.Fatalf("expected active blur before snap: %+v", frame)
			}
			open = false
			reduce = true
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("mid-blur snap left pending animation frames")
			}
			// After that frame painted, MarkLayerFlushed ran so the next build needs no flush.
			tt.Frame()
			if frame.NeedsLayerFlush() {
				t.Fatal("retained effect layer was not flushed on close snap")
			}

			// Late ancestor Disabled(true) cancels in-flight reveal and re-enabling restores animation.
			reduce = false
			tt.Frame()
			open = true
			tt.Frame()
			tt.Advance(25 * time.Millisecond)
			if !frame.Active {
				t.Fatal("panel did not animate after re-enabling motion")
			}
			lateDisabled = true
			tt.Frame()
			tt.Frame()
			if frame.Active || tt.FramePending() {
				t.Fatalf("late Disabled(true) did not settle reveal: active=%v pending=%v", frame.Active, tt.FramePending())
			}
			lateDisabled = false
			tt.Frame()
			tt.Frame()
			open = false
			tt.Frame()
			if !frame.Active {
				t.Fatal("panel did not recover animated closing after late Disabled(false)")
			}
		})

		// Hidden ancestor route snaps push open once the non-zero box is committed offscreen.
		t.Run("hidden-ancestor-route", func(t *testing.T) {
			open := false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Box(c).Fill().Hidden(true).Children(func() {
					ui.Row(c).Fill().Children(func() {
						ui.Box(c).Grow(1).FillHeight()
						c.Key("hidden-panel")
						motion.PanelReveal(c, open, motion.PanelRevealOptions{
							Mode: motion.PanelRevealPush,
							Edge: motion.PanelEdgeRight,
							Size: 200,
						}, func() {
							ui.Text(c, "Hidden Route Panel")
						})
					})
				})
			}, 500, 300)

			open = true
			tt.Frame()
			tt.Advance(32 * time.Millisecond)
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("PanelReveal inside Hidden(true) ancestor kept animating")
			}
		})

		// Push panel snapped shut by late Disabled(true) mid-close must observe
		// re-enabling while closed so the next open animates smoothly.
		t.Run("push-late-disabled-reenable-while-closed", func(t *testing.T) {
			open := true
			lateDisabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				wrap := ui.Box(c.Key("wrap")).Fill()
				wrap.Children(func() {
					ui.Row(c).Fill().Gap(0).Children(func() {
						ui.Box(c.Key("main")).Grow(1).FillHeight()
						c.Key("push-panel")
						motion.PanelReveal(c, open, motion.PanelRevealOptions{
							Mode: motion.PanelRevealPush,
							Edge: motion.PanelEdgeRight,
							Size: 200,
						}, func() {
							ui.Column(c).Fill().Background(c.Theme().Surface).Padding(12).Children(func() {
								ui.Text(c, "Push Disabled Panel")
							})
						})
					})
				})
				wrap.Disabled(lateDisabled)
			}, 600, 320)

			// Begin closing, then apply late Disabled(true) mid-close so it snaps shut.
			open = false
			tt.Frame()
			tt.Advance(25 * time.Millisecond)
			if !tt.FramePending() {
				t.Fatal("expected push close to be animating before late Disabled")
			}
			lateDisabled = true
			tt.Frame()
			tt.Frame()
			if tt.FramePending() {
				t.Fatal("late Disabled(true) mid-close did not settle push panel")
			}

			// Re-enable while the panel remains closed; next open must animate.
			lateDisabled = false
			tt.Frame()
			tt.Frame()
			open = true
			tt.Frame()
			if !tt.FramePending() {
				t.Fatal("push panel did not recover animated open after re-enabling while closed")
			}
			tt.Advance(300 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("recovered push open did not settle")
			}
		})

		// One-shot Snap settles the current build without marking the host as
		// off-window suppressed on the next toggle; DisableBlur=true on a
		// reversal frame suppresses blur immediately; stale Frame flush tokens
		// cannot clear a newer cycle's pending flush.
		t.Run("oneshot-snap-disable-blur-reversal-and-stale-flush-gen", func(t *testing.T) {
			open := false
			snap := false
			disableBlur := false
			reduce := false
			var frame motion.PanelRevealFrame
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				host := ui.Box(c.Key("host")).Fill()
				st := ui.Local(host, "reveal", func() motion.PanelRevealState { return motion.PanelRevealState{} })
				frame = st.Step(c, host, "ch", open, motion.PanelRevealStepOptions{
					Edge:         motion.PanelEdgeRight,
					Snap:         snap,
					DisableBlur:  disableBlur,
					ReduceMotion: reduce,
				})
			}, 400, 300)

			// 1. One-shot Snap on frame N must not suppress toggle on frame N+1.
			snap = true
			tt.Frame()
			snap = false
			open = true
			tt.Frame()
			if !frame.Active || !tt.FramePending() {
				t.Fatalf("one-shot Snap poisoned next toggle: active=%v pending=%v", frame.Active, tt.FramePending())
			}

			// 2. Mid-open with active blur -> reverse AND set DisableBlur=true on the same clock.
			tt.Advance(25 * time.Millisecond)
			if frame.Blur <= 0 {
				t.Fatalf("expected active blur before reversal: %+v", frame)
			}
			open = false
			disableBlur = true
			tt.Frame()
			if frame.Blur != 0 {
				t.Fatalf("DisableBlur=true on reversal leaked blur=%v", frame.Blur)
			}
			for _, step := range []time.Duration{20 * time.Millisecond, 40 * time.Millisecond, 60 * time.Millisecond} {
				tt.Advance(step)
				if frame.Blur != 0 {
					t.Fatalf("DisableBlur=true leaked blur=%v after %v", frame.Blur, step)
				}
			}
			tt.Advance(120 * time.Millisecond)

			// 3. Stale Frame.MarkLayerFlushed from cycle 1 must not clear cycle 2's flush.
			disableBlur = false
			open = true
			tt.Frame()
			tt.Advance(25 * time.Millisecond)
			if frame.Blur <= 0 {
				t.Fatalf("cycle 1 expected blur: %+v", frame)
			}
			open = false
			reduce = true
			tt.Frame()
			staleFrame := frame
			if !staleFrame.NeedsLayerFlush() {
				t.Fatal("cycle 1 mid-blur snap did not request layer flush")
			}

			// Start cycle 2 without calling staleFrame.MarkLayerFlushed.
			reduce = false
			tt.Frame()
			open = true
			tt.Frame()
			tt.Advance(25 * time.Millisecond)
			open = false
			reduce = true
			tt.Frame()
			currentFrame := frame
			if !currentFrame.NeedsLayerFlush() {
				t.Fatal("cycle 2 mid-blur snap did not request layer flush")
			}
			staleFrame.MarkLayerFlushed()
			if !currentFrame.NeedsLayerFlush() {
				t.Fatal("stale frame from cycle 1 cleared cycle 2's layer flush flag")
			}
			currentFrame.MarkLayerFlushed()
			currentFrame.MarkLayerFlushed()
			if currentFrame.NeedsLayerFlush() {
				t.Fatal("current frame MarkLayerFlushed did not clear cycle 2's flush flag")
			}
		})

		// Real composite panel content allocates MyGo's effectLayer during blur/fade
		// and releases it on settled open, normal close, and mid-blur snap close.
		t.Run("real-effect-layer-allocation-and-release", func(t *testing.T) {
			for _, tc := range []struct {
				name string
				mode motion.PanelRevealMode
			}{
				{"push", motion.PanelRevealPush},
				{"overlay", motion.PanelRevealOverlay},
			} {
				t.Run(tc.name, func(t *testing.T) {
					open := false
					reduce := false
					hidden := false
					restoring, firstCloseLayers := false, -1
					var rtVal reflect.Value
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(true))
						rtVal = reflect.ValueOf(c).Elem().FieldByName("rt")
						afterPanel := func(*ui.Painter, ui.Rect) {
							if restoring && firstCloseLayers < 0 {
								firstCloseLayers = countEffectLayers(t, rtVal)
							}
						}
						panelBody := func() {
							// Overlapping background + card + text forces real offscreen group/blur canvas allocation.
							ui.Box(c).Fill().Background(ui.RGB(36, 42, 54)).Padding(12).Children(func() {
								ui.Column(c).Fill().Background(ui.RGB(52, 62, 78)).Radius(8).Padding(10).Gap(6).Children(func() {
									ui.Box(c).Size(120, 28).Background(ui.RGB(88, 128, 224)).Radius(4)
									ui.Text(c, "Composite Inspector").FontWeight(600)
								})
							})
						}
						if tc.mode == motion.PanelRevealOverlay {
							ui.Box(c).Fill().Hidden(hidden).DrawOver(afterPanel).Background(c.Theme().Background).Children(func() {
								ui.Box(c.Key("main")).Fill()
								c.Key("panel")
								motion.PanelReveal(c, open, motion.PanelRevealOptions{
									Mode:         tc.mode,
									Edge:         motion.PanelEdgeRight,
									Size:         200,
									ReduceMotion: reduce,
								}, panelBody)
							})
						} else {
							ui.Row(c).Fill().Hidden(hidden).DrawOver(afterPanel).Gap(0).Background(c.Theme().Background).Children(func() {
								ui.Box(c.Key("main")).Grow(1).FillHeight()
								c.Key("panel")
								motion.PanelReveal(c, open, motion.PanelRevealOptions{
									Mode:         tc.mode,
									Edge:         motion.PanelEdgeRight,
									Size:         200,
									ReduceMotion: reduce,
								}, panelBody)
							})
						}
					}, 600, 360)

					if got := countEffectLayers(t, rtVal); got != 0 {
						t.Fatalf("initial closed effect layers=%d, want 0", got)
					}

					// Open mid-flight allocates an offscreen effectLayer.
					open = true
					tt.Frame()
					tt.Advance(25 * time.Millisecond)
					if got := countEffectLayers(t, rtVal); got == 0 {
						t.Fatal("mid-open blurred panel did not allocate a MyGo effectLayer")
					}
					// Settled open drops it.
					tt.Advance(260 * time.Millisecond)
					if tt.FramePending() {
						t.Fatal("open did not settle")
					}
					if got := countEffectLayers(t, rtVal); got != 0 {
						t.Fatalf("settled open retained %d effect layers, want 0", got)
					}

					// Normal close allocates during exit fade/blur and releases on settle.
					open = false
					tt.Frame()
					tt.Advance(25 * time.Millisecond)
					if got := countEffectLayers(t, rtVal); got == 0 {
						t.Fatal("mid-close panel did not allocate a MyGo effectLayer")
					}
					tt.Advance(180 * time.Millisecond)
					if tt.FramePending() {
						t.Fatal("normal close did not settle")
					}
					if got := countEffectLayers(t, rtVal); got != 0 {
						t.Fatalf("normal settled close retained %d effect layers, want 0", got)
					}

					// Mid-blur snap to closed flushes and releases MyGo's effectLayer immediately.
					open = true
					tt.Frame()
					tt.Advance(25 * time.Millisecond)
					if got := countEffectLayers(t, rtVal); got == 0 {
						t.Fatal("second mid-open did not allocate a MyGo effectLayer")
					}
					open = false
					reduce = true
					tt.Frame()
					if tt.FramePending() {
						t.Fatal("mid-blur snap to closed left pending frames")
					}
					if got := countEffectLayers(t, rtVal); got != 0 {
						t.Fatalf("mid-blur snap to closed leaked %d MyGo effect layers, want 0", got)
					}

					reduce = false
					tt.Frame()
					open = true
					tt.Frame()
					tt.Advance(32 * time.Millisecond)
					if got := countEffectLayers(t, rtVal); got != 1 {
						t.Fatalf("mid-open retained %d layers before hiding, want 1", got)
					}
					// The build settles open, but the hidden route skips its paint.
					hidden, reduce = true, true
					tt.Frame()
					open = false
					tt.Frame()
					tt.Frame()
					if got := countEffectLayers(t, rtVal); got != 1 {
						t.Fatalf("hidden route retained %d layers before paint, want 1", got)
					}
					hidden, restoring = false, true
					tt.Frame()
					if firstCloseLayers != 0 {
						t.Fatalf("first visible closed frame retained %d layers", firstCloseLayers)
					}
					tt.Frame()
					if got := countEffectLayers(t, rtVal); got != 0 || tt.FramePending() {
						t.Fatalf("repeated close: layers=%d pending=%v", got, tt.FramePending())
					}
				})
			}
		})
	})
}
