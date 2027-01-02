package scrollprogress_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/scrollprogress"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestScrollOverlaysForwardWheelAndPropagateAtBoundary(t *testing.T) {
	runWheel := func(t *testing.T, pt ui.Point, precise bool) float32 {
		t.Helper()
		scroll := ui.NewScrollState()
		h := testkit.New(t, func() {
			scrollprogress.Scroll(scroll, scrollprogress.ScrollOptions{
				HideScrollbar: true,
				Bar: scrollprogress.BarOptions{
					Position: scrollprogress.Top,
					Scrub:    true,
					Label:    prop.Str("Top scrub"),
				},
				ShowRing: true,
				Ring: scrollprogress.RingOptions{
					Label:   prop.Str("Back to top"),
					OnClick: func() {},
				},
				NoSpring: true,
			}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(1000), s.NoShrink(true))
			}).Style(s.Width(200), s.Height(200))
		}, testkit.WithSize(400, 230), testkit.WithMode(theme.AppearanceDark))
		h.SettleFrames(2)
		if pt.X < 0 {
			ring := h.MustAccessByRole(ui.RoleButton, "Back to top").Bounds
			pt = ui.Point{X: ring.X + ring.W/2, Y: ring.Y + ring.H/2}
		}
		h.MoveTo(pt)
		if precise {
			h.SendScroll(pt, ui.ScrollEvent{DY: 120, Precise: true})
			h.Frame()
		} else {
			h.Scroll(pt, 0, 120)
			h.Advance(500 * time.Millisecond)
		}
		return ui.Untrack(scroll.Y)
	}

	for _, precise := range []bool{false, true} {
		mode := "wheel"
		if precise {
			mode = "precise"
		}
		t.Run(mode, func(t *testing.T) {
			bodyY := runWheel(t, ui.Point{X: 40, Y: 100}, precise)
			barY := runWheel(t, ui.Point{X: 40, Y: 4}, precise)
			ringY := runWheel(t, ui.Point{X: -1, Y: -1}, precise)
			if bodyY < 100 {
				t.Fatalf("body scroll Y = %v, want >= 100", bodyY)
			}
			if math.Abs(float64(barY-bodyY)) > 1 {
				t.Fatalf("bar wheel Y = %v, want %v", barY, bodyY)
			}
			if math.Abs(float64(ringY-bodyY)) > 1 {
				t.Fatalf("ring wheel Y = %v, want %v", ringY, bodyY)
			}
		})
	}

	t.Run("nested-boundary-propagates-to-outer", func(t *testing.T) {
		outerScroll := ui.NewScrollState()
		innerScroll := ui.NewScrollState()
		var innerEl ui.Element
		h := testkit.New(t, func() {
			ui.ScrollView().TrackScroll(outerScroll).Style(s.Width(260), s.Height(220)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(900), s.NoShrink(true)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(60), s.NoShrink(true))
					innerEl = scrollprogress.Scroll(innerScroll, scrollprogress.ScrollOptions{
						HideScrollbar: true,
						Bar: scrollprogress.BarOptions{
							Position: scrollprogress.Top,
							Scrub:    true,
						},
						ShowRing: true,
						Ring: scrollprogress.RingOptions{
							Label:   prop.Str("Nested ring"),
							OnClick: func() {},
						},
						NoSpring: true,
					}, func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(400), s.NoShrink(true))
					}).Style(s.Width(200), s.Height(200), s.NoShrink(true))
				})
			})
		}, testkit.WithSize(300, 260), testkit.WithMode(theme.AppearanceDark))
		h.SettleFrames(2)

		// Scroll inner to bottom first; next downward scroll over Bar must pass to outer.
		innerScroll.ScrollTo(0, ui.Untrack(innerScroll.MaxY))
		h.SettleFrames(2)
		ib := innerEl.LayoutBounds()
		barPt := ui.Point{X: ib.X + 40, Y: ib.Y + 4}
		h.MoveTo(barPt)
		h.Scroll(barPt, 0, 40)
		h.Advance(500 * time.Millisecond)
		if ui.Untrack(outerScroll.Y) < 30 {
			t.Fatalf("outer scroll did not receive boundary scroll over Bar: outer.Y=%v", ui.Untrack(outerScroll.Y))
		}

		// Scroll outer back up over Ring when inner is at top (keep Ring inside visible outer viewport).
		innerScroll.ScrollTo(0, 0)
		h.SettleFrames(2)
		ring := h.MustAccessByRole(ui.RoleButton, "Nested ring").Bounds
		ringPt := ui.Point{X: ring.X + ring.W/2, Y: ring.Y + ring.H/2}
		beforeOuter := ui.Untrack(outerScroll.Y)
		h.MoveTo(ringPt)
		h.Scroll(ringPt, 0, -40)
		h.Advance(500 * time.Millisecond)
		if ui.Untrack(outerScroll.Y) >= beforeOuter {
			t.Fatalf("outer scroll did not receive upward boundary scroll over Ring: before=%v after=%v", beforeOuter, ui.Untrack(outerScroll.Y))
		}
	})

	t.Run("disabled-does-not-scroll", func(t *testing.T) {
		scroll := ui.NewScrollState()
		h := testkit.New(t, func() {
			scrollprogress.Scroll(scroll, scrollprogress.ScrollOptions{
				HideScrollbar: true,
				Bar:           scrollprogress.BarOptions{Scrub: true},
				ShowRing:      true,
				Ring:          scrollprogress.RingOptions{Label: prop.Str("Disabled ring"), OnClick: func() {}},
				NoSpring:      true,
			}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(1000), s.NoShrink(true))
			}).Style(s.Width(200), s.Height(200)).Disabled(true)
		}, testkit.WithSize(240, 240), testkit.WithMode(theme.AppearanceDark))
		h.SettleFrames(2)
		ring := h.MustAccessByRole(ui.RoleButton, "Disabled ring").Bounds
		ringPt := ui.Point{X: ring.X + ring.W/2, Y: ring.Y + ring.H/2}
		h.MoveTo(ringPt)
		h.Scroll(ringPt, 0, 120)
		h.Advance(500 * time.Millisecond)
		if y := ui.Untrack(scroll.Y); y != 0 {
			t.Fatalf("disabled Scroll moved on wheel over Ring: Y=%v", y)
		}
	})

	t.Run("independent-progress-source-not-mutated", func(t *testing.T) {
		vpScroll := ui.NewScrollState()
		otherScroll := ui.NewScrollState()
		h := testkit.New(t, func() {
			ui.Row().Style(s.Gap(10)).Children(func() {
				scrollprogress.Scroll(vpScroll, scrollprogress.ScrollOptions{
					HideScrollbar: true,
					Bar: scrollprogress.BarOptions{
						Scroll: otherScroll,
						Scrub:  true,
					},
					ShowRing: true,
					Ring: scrollprogress.RingOptions{
						Scroll:  otherScroll,
						Label:   prop.Str("Other ring"),
						OnClick: func() {},
					},
					NoSpring: true,
				}, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(1000), s.NoShrink(true))
				}).Style(s.Width(200), s.Height(200))
				ui.ScrollView().TrackScroll(otherScroll).Style(s.Width(100), s.Height(200)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(1000), s.NoShrink(true))
				})
			})
		}, testkit.WithSize(340, 240), testkit.WithMode(theme.AppearanceDark))
		h.SettleFrames(2)
		barPt := ui.Point{X: 40, Y: 4}
		h.MoveTo(barPt)
		h.Scroll(barPt, 0, 120)
		h.Advance(500 * time.Millisecond)
		if ui.Untrack(vpScroll.Y) < 100 {
			t.Fatalf("wrapped viewport did not scroll: vp.Y=%v", ui.Untrack(vpScroll.Y))
		}
		if ui.Untrack(otherScroll.Y) != 0 {
			t.Fatalf("independent otherScroll was mutated by wheel over wrapped Bar: other.Y=%v", ui.Untrack(otherScroll.Y))
		}
	})
}

func TestScrollSameEdgeScrubKeepsNativeScrollbarDraggable(t *testing.T) {
	for _, tc := range []struct {
		name string
		dir  ui.Direction
		pos  scrollprogress.Position
	}{
		{"ltr-right", ui.LeftToRight, scrollprogress.Right},
		{"rtl-left", ui.RightToLeft, scrollprogress.Left},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scroll := ui.NewScrollState()
			var seeks []float32
			var scrollEl ui.Element
			h := testkit.New(t, func() {
				scrollEl = scrollprogress.Scroll(scroll, scrollprogress.ScrollOptions{
					HideScrollbar: false,
					Bar: scrollprogress.BarOptions{
						Position: tc.pos,
						Scrub:    true,
						OnSeek:   func(f float32) { seeks = append(seeks, f) },
					},
					NoSpring: true,
				}, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(1000), s.NoShrink(true))
				}).Style(s.Width(200), s.Height(200))
			}, testkit.WithSize(240, 240), testkit.WithAlwaysShowScrollbars(), testkit.WithMode(theme.AppearanceDark))
			h.SetDirection(tc.dir)
			scroll.ScrollTo(0, 200)
			h.SettleFrames(2)

			sb := scrollEl.LayoutBounds()
			// Native scrollbar is inset by the 10 DIP scrub strip so its thumb sits
			// inside the edge (sb.X+186 in LTR, sb.X+14 in RTL) and can be dragged
			// without triggering Bar scrub jumps.
			thumbX := sb.X + 186
			barX := sb.X + 196
			if tc.dir == ui.RightToLeft {
				thumbX = sb.X + 14
				barX = sb.X + 4
			}
			// Hover & press native thumb at Y=55 (thumb spans ~40..80 at Y=200/800).
			thumbStart := ui.Point{X: thumbX, Y: 55}
			h.MoveTo(thumbStart)
			h.PressButton(thumbStart, 0, 1)
			h.Frame()
			if len(seeks) != 0 {
				t.Fatalf("pressing inset native scrollbar triggered Bar scrub: seeks=%v", seeks)
			}
			if math.Abs(float64(ui.Untrack(scroll.Y)-200)) > 0.5 {
				t.Fatalf("pressing native thumb jumped scroll Y to %v, want 200", ui.Untrack(scroll.Y))
			}
			h.MoveTo(ui.Point{X: thumbX, Y: 75})
			h.Frame()
			h.ReleaseButton(ui.Point{X: thumbX, Y: 75}, 0)
			h.Frame()
			if len(seeks) != 0 {
				t.Fatalf("dragging native scrollbar triggered Bar scrub: seeks=%v", seeks)
			}
			if y := ui.Untrack(scroll.Y); y < 270 || y > 330 {
				t.Fatalf("dragging native thumb 20 DIP gave Y=%v, want ~300", y)
			}

			// Scrub strip at the outer edge still works independently.
			h.PressButton(ui.Point{X: barX, Y: 100}, 0, 1)
			h.Frame()
			h.ReleaseButton(ui.Point{X: barX, Y: 100}, 0)
			h.Frame()
			if len(seeks) == 0 || math.Abs(float64(seeks[len(seeks)-1]-0.5)) > 0.02 {
				t.Fatalf("outer scrub strip failed: seeks=%v", seeks)
			}
		})
	}
}

func TestBarScrubCancelsOnDirectionOrBoundsChange(t *testing.T) {
	t.Run("direction-flip-mid-scrub", func(t *testing.T) {
		scroll := ui.NewScrollState()
		var seeks []float32
		h := testkit.New(t, func() {
			scrollprogress.Scroll(scroll, scrollprogress.ScrollOptions{
				HideScrollbar: true,
				Bar: scrollprogress.BarOptions{
					Position: scrollprogress.Top,
					Scrub:    true,
					OnSeek:   func(f float32) { seeks = append(seeks, f) },
				},
				NoSpring: true,
			}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(1000), s.NoShrink(true))
			}).Style(s.Width(200), s.Height(200))
		}, testkit.WithSize(200, 200), testkit.WithMode(theme.AppearanceDark))
		h.SettleFrames(2)

		pt := ui.Point{X: 40, Y: 4}
		h.PressButton(pt, 0, 1)
		h.Frame()
		if len(seeks) != 1 || math.Abs(float64(seeks[0]-0.2)) > 0.01 {
			t.Fatalf("initial LTR press seeks = %v, want [0.2]", seeks)
		}

		// Flip direction while pressed and release in place: must NOT emit a second seek.
		h.SetDirection(ui.RightToLeft)
		h.Frame()
		h.ReleaseButton(pt, 0)
		h.Frame()
		if len(seeks) != 1 {
			t.Fatalf("release after RTL flip emitted extra seek: seeks=%v", seeks)
		}

		// Fresh press in RTL interprets (40,4) as 0.8.
		h.PressButton(pt, 0, 1)
		h.Frame()
		h.ReleaseButton(pt, 0)
		h.Frame()
		if len(seeks) != 2 || math.Abs(float64(seeks[1]-0.8)) > 0.01 {
			t.Fatalf("fresh RTL press seeks = %v, want [0.2 0.8]", seeks)
		}
	})

	t.Run("width-change-mid-scrub", func(t *testing.T) {
		widthSig := ui.NewSignal(float32(200))
		progress := ui.NewSignal(float32(0))
		var seeks []float32
		h := testkit.New(t, func() {
			ui.Box().Style(
				s.Width(widthSig.Get),
				s.Height(100),
			).Children(func() {
				scrollprogress.Bar(scrollprogress.BarOptions{
					Progress: progress.Get,
					Scrub:    true,
					OnSeek:   func(f float32) { seeks = append(seeks, f); progress.Set(f) },
					NoSpring: true,
				})
			})
		}, testkit.WithSize(420, 120), testkit.WithMode(theme.AppearanceDark))
		h.SettleFrames(2)

		pt := ui.Point{X: 40, Y: 4}
		h.PressButton(pt, 0, 1)
		h.Frame()
		if len(seeks) != 1 || math.Abs(float64(seeks[0]-0.2)) > 0.01 {
			t.Fatalf("initial press seeks = %v, want [0.2]", seeks)
		}

		widthSig.Set(400)
		h.Frame()
		h.ReleaseButton(pt, 0)
		h.Frame()
		if len(seeks) != 1 {
			t.Fatalf("release after width resize emitted extra seek: seeks=%v", seeks)
		}
	})
}

func TestBarScrubIgnoresSecondaryButtonInterleave(t *testing.T) {
	progress := ui.NewSignal(float32(0))
	var seeks []float32
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(200), s.Height(100)).Children(func() {
			scrollprogress.Bar(scrollprogress.BarOptions{
				Progress: progress.Get,
				Scrub:    true,
				OnSeek:   func(f float32) { seeks = append(seeks, f); progress.Set(f) },
				NoSpring: true,
			})
		})
	}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceDark))
	h.SettleFrames(2)

	h.PressButton(ui.Point{X: 40, Y: 4}, 0, 1)
	h.Frame()
	if len(seeks) != 1 || math.Abs(float64(seeks[0]-0.2)) > 0.01 {
		t.Fatalf("initial primary press seeks = %v, want [0.2]", seeks)
	}

	// Secondary button press steals capture; moves under secondary button must not seek.
	h.PressButton(ui.Point{X: 40, Y: 4}, 1, 1)
	h.Frame()
	h.MoveTo(ui.Point{X: 90, Y: 4})
	h.Frame()
	h.ReleaseButton(ui.Point{X: 90, Y: 4}, 1)
	h.Frame()
	h.MoveTo(ui.Point{X: 120, Y: 4})
	h.Frame()
	h.ReleaseButton(ui.Point{X: 120, Y: 4}, 0)
	h.Frame()
	if len(seeks) != 1 {
		t.Fatalf("secondary button interleave caused extra seeks: %v", seeks)
	}
}

func TestBarVirtualDocSwitchDynamicOnCancelsScrub(t *testing.T) {
	docID := ui.NewSignal("doc-a")
	docs := map[string]*ui.Signal[float32]{
		"doc-a": ui.NewSignal(float32(0.3)),
		"doc-b": ui.NewSignal(float32(0.6)),
	}
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(200), s.Height(100)).Children(func() {
			ui.DynamicOn(docID.Get, func(id string) {
				sig := docs[id]
				scrollprogress.Bar(scrollprogress.BarOptions{
					Progress: sig.Get,
					Scrub:    true,
					OnSeek:   func(f float32) { sig.Set(f) },
					NoSpring: true,
				})
			})
		})
	}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceDark))
	h.SettleFrames(2)

	h.PressButton(ui.Point{X: 40, Y: 4}, 0, 1)
	h.Frame()
	docID.Set("doc-b")
	h.Frame()
	h.ReleaseButton(ui.Point{X: 160, Y: 4}, 0)
	h.Frame()

	if math.Abs(float64(docs["doc-a"].Peek()-0.2)) > 0.01 {
		t.Fatalf("doc-a = %v, want 0.2", docs["doc-a"].Peek())
	}
	if math.Abs(float64(docs["doc-b"].Peek()-0.6)) > 0.01 {
		t.Fatalf("doc-b = %v, want 0.6 (stale release wrote doc-b)", docs["doc-b"].Peek())
	}
}

func TestScrollImpreciseWheelConsecutiveAndReversal(t *testing.T) {
	newHarness := func(t *testing.T) (*testkit.Harness, *ui.ScrollState) {
		t.Helper()
		scroll := ui.NewScrollState()
		h := testkit.New(t, func() {
			scrollprogress.Scroll(scroll, scrollprogress.ScrollOptions{
				HideScrollbar: true,
				Bar: scrollprogress.BarOptions{
					Position: scrollprogress.Top,
					Scrub:    true,
					Label:    prop.Str("Top scrub"),
				},
				ShowRing: true,
				Ring: scrollprogress.RingOptions{
					Label:   prop.Str("Back to top"),
					OnClick: func() {},
				},
				NoSpring: true,
			}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(1000), s.NoShrink(true))
			}).Style(s.Width(200), s.Height(200))
		}, testkit.WithSize(400, 230), testkit.WithMode(theme.AppearanceDark))
		h.SettleFrames(2)
		return h, scroll
	}

	t.Run("consecutive-imprecise-notches-accumulate", func(t *testing.T) {
		for _, target := range []string{"bar", "ring"} {
			t.Run(target, func(t *testing.T) {
				h, scroll := newHarness(t)
				pt := ui.Point{X: 40, Y: 4}
				if target == "ring" {
					rb := h.MustAccessByRole(ui.RoleButton, "Back to top").Bounds
					pt = ui.Point{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}
				}
				h.MoveTo(pt)
				h.SendScroll(pt, ui.ScrollEvent{DY: 120, Precise: false})
				h.SendScroll(pt, ui.ScrollEvent{DY: 120, Precise: false})
				h.Advance(500 * time.Millisecond)
				if y := ui.Untrack(scroll.Y); math.Abs(float64(y-240)) > 1 {
					t.Fatalf("%s consecutive imprecise wheel Y = %v, want 240", target, y)
				}
			})
		}
	})

	t.Run("mid-glide-reversal-turns-from-current", func(t *testing.T) {
		h, scroll := newHarness(t)
		scroll.ScrollTo(0, 100)
		h.SettleFrames(2)

		pt := ui.Point{X: 40, Y: 4}
		h.MoveTo(pt)
		h.SendScroll(pt, ui.ScrollEvent{DY: 120, Precise: false})
		h.SendScroll(pt, ui.ScrollEvent{DY: 120, Precise: false})
		h.Advance(16 * time.Millisecond)
		midY := ui.Untrack(scroll.Y)
		h.SendScroll(pt, ui.ScrollEvent{DY: -60, Precise: false})
		h.Advance(500 * time.Millisecond)
		finalY := ui.Untrack(scroll.Y)
		wantY := max(float32(0), midY-60)
		if math.Abs(float64(finalY-wantY)) > 5 {
			t.Fatalf("mid-glide reversal Y = %v (midY=%v), want ~%v (not forward accumulation)", finalY, midY, wantY)
		}
	})

	t.Run("nested-boundary-imprecise-propagates", func(t *testing.T) {
		outerScroll := ui.NewScrollState()
		innerScroll := ui.NewScrollState()
		var innerEl ui.Element
		h := testkit.New(t, func() {
			ui.ScrollView().TrackScroll(outerScroll).Style(s.Width(260), s.Height(220)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(900), s.NoShrink(true)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(60), s.NoShrink(true))
					innerEl = scrollprogress.Scroll(innerScroll, scrollprogress.ScrollOptions{
						HideScrollbar: true,
						Bar:           scrollprogress.BarOptions{Position: scrollprogress.Top, Scrub: true},
						NoSpring:      true,
					}, func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(400), s.NoShrink(true))
					}).Style(s.Width(200), s.Height(200), s.NoShrink(true))
				})
			})
		}, testkit.WithSize(300, 260), testkit.WithMode(theme.AppearanceDark))
		h.SettleFrames(2)

		innerScroll.ScrollTo(0, ui.Untrack(innerScroll.MaxY))
		h.SettleFrames(2)
		ib := innerEl.LayoutBounds()
		barPt := ui.Point{X: ib.X + 40, Y: ib.Y + 4}
		h.MoveTo(barPt)
		h.SendScroll(barPt, ui.ScrollEvent{DY: 60, Precise: false})
		h.Advance(500 * time.Millisecond)
		if ui.Untrack(outerScroll.Y) < 40 {
			t.Fatalf("imprecise boundary scroll did not propagate to outer: outer.Y=%v", ui.Untrack(outerScroll.Y))
		}
	})
}

func TestScrollWheelMotionPolicy(t *testing.T) {
	scroll := ui.NewScrollState()
	policy := ui.NewSignal(motion.Policy{ReduceMotion: true})

	h := testkit.New(t, func() {
		motion.Adopt(policy)
		scrollprogress.Scroll(scroll, scrollprogress.ScrollOptions{
			HideScrollbar: true,
			Bar: scrollprogress.BarOptions{
				Position: scrollprogress.Top,
				Scrub:    true,
				Label:    prop.Str("Reading progress"),
			},
			NoSpring: true,
		}, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(1000), s.NoShrink(true))
		}).Style(s.Width(200), s.Height(200))
	}, testkit.WithSize(400, 240))
	h.SetLocale("en")
	h.SettleFrames(2)
	pt := ui.Point{X: 40, Y: 4}
	h.MoveTo(pt)
	h.SendScroll(pt, ui.ScrollEvent{DY: 120, Precise: false})
	h.Advance(30 * time.Millisecond)

	scrolling := ui.Untrack(scroll.Scrolling)
	y := ui.Untrack(scroll.Y)

	if scrolling || y < 119 {
		t.Fatalf("bar wheel forwarding started smooth scroll despite motion.Adopt(ReduceMotion:true): scrolling=%t y=%g", scrolling, y)
	}
	policy.Set(motion.Policy{})
	h.Frame()
	h.SendScroll(pt, ui.ScrollEvent{DY: 120})
	h.Advance(30 * time.Millisecond)
	if !ui.Untrack(scroll.Scrolling) {
		t.Fatal("expected smooth scrolling after restoring motion")
	}
}

func TestScrollForwardNonFiniteWheelDeltaIgnored(t *testing.T) {
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		scrollprogress.Scroll(scroll, scrollprogress.ScrollOptions{
			HideScrollbar: true,
			Bar: scrollprogress.BarOptions{
				Position: scrollprogress.Top,
				Scrub:    true,
				Label:    prop.Str("Top scrub"),
			},
			ShowRing: true,
			Ring: scrollprogress.RingOptions{
				Label:   prop.Str("Back to top"),
				OnClick: func() {},
			},
			NoSpring: true,
		}, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(1000), s.NoShrink(true))
		}).Style(s.Width(200), s.Height(200))
	}, testkit.WithSize(400, 230), testkit.WithMode(theme.AppearanceDark))
	h.SettleFrames(2)

	ringBounds := h.MustAccessByRole(ui.RoleButton, "Back to top").Bounds
	targets := []ui.Point{
		{X: 40, Y: 4},
		{X: ringBounds.X + ringBounds.W/2, Y: ringBounds.Y + ringBounds.H/2},
	}
	badEvents := []ui.ScrollEvent{
		{DY: float32(math.NaN()), Precise: true},
		{DY: float32(math.NaN()), Precise: false},
		{DX: float32(math.NaN()), DY: 40, Precise: true},
		{DY: float32(math.Inf(1)), Precise: true},
		{DY: float32(math.Inf(-1)), Precise: true},
		{DY: float32(math.NaN()), Mods: ui.Shift, Precise: true},
	}
	for _, pt := range targets {
		h.MoveTo(pt)
		for _, ev := range badEvents {
			h.SendScroll(pt, ev)
			h.Frame()
			if y := ui.Untrack(scroll.Y); y != 0 || math.IsNaN(float64(y)) || math.IsInf(float64(y), 0) {
				t.Fatalf("non-finite scroll event %+v mutated scroll Y to %v", ev, y)
			}
		}
	}

	// Normal wheel scrolling still works after rejecting non-finite events.
	h.MoveTo(targets[0])
	h.SendScroll(targets[0], ui.ScrollEvent{DY: 120, Precise: true})
	h.Frame()
	if y := ui.Untrack(scroll.Y); y < 100 {
		t.Fatalf("normal wheel scroll after non-finite rejection moved to Y=%v, want >= 100", y)
	}

	t.Run("nested-non-finite-consumed-not-propagated", func(t *testing.T) {
		outerScroll := ui.NewScrollState()
		innerScroll := ui.NewScrollState()
		var innerEl ui.Element
		nh := testkit.New(t, func() {
			ui.ScrollView().TrackScroll(outerScroll).Style(s.Width(260), s.Height(220)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(900), s.NoShrink(true)).Children(func() {
					innerEl = scrollprogress.Scroll(innerScroll, scrollprogress.ScrollOptions{
						HideScrollbar: true,
						Bar: scrollprogress.BarOptions{
							Position: scrollprogress.Top,
							Scrub:    true,
						},
						NoSpring: true,
					}, func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(400), s.NoShrink(true))
					}).Style(s.Width(200), s.Height(200), s.NoShrink(true))
				})
			})
		}, testkit.WithSize(260, 220), testkit.WithMode(theme.AppearanceDark))
		nh.SettleFrames(2)

		ib := innerEl.LayoutBounds()
		barPt := ui.Point{X: ib.X + 40, Y: ib.Y + 4}
		nh.MoveTo(barPt)
		for _, ev := range []ui.ScrollEvent{
			{DY: float32(math.Inf(1)), Precise: true},
			{DY: float32(math.Inf(-1)), Precise: true},
			{DY: float32(math.NaN()), Precise: true},
			{DX: float32(math.NaN()), DY: 20, Precise: true},
		} {
			nh.SendScroll(barPt, ev)
			nh.Advance(100 * time.Millisecond)
			if inY, outY := ui.Untrack(innerScroll.Y), ui.Untrack(outerScroll.Y); inY != 0 || outY != 0 {
				t.Fatalf("non-finite scroll %+v leaked to scroll container: innerY=%v outerY=%v", ev, inY, outY)
			}
		}

		// Finite wheel at inner boundary still propagates to outer ScrollView.
		innerScroll.ScrollTo(0, ui.Untrack(innerScroll.MaxY))
		nh.SettleFrames(2)
		nh.MoveTo(barPt)
		nh.SendScroll(barPt, ui.ScrollEvent{DY: 40, Precise: true})
		nh.Frame()
		if outY := ui.Untrack(outerScroll.Y); outY < 30 {
			t.Fatalf("finite boundary scroll did not propagate after rejecting non-finite wheel: outerY=%v", outY)
		}
	})
}

func TestBarScrubRejectsNonFinitePointerCoordinates(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		name := "ltr"
		if dir == ui.RightToLeft {
			name = "rtl"
		}
		t.Run(name, func(t *testing.T) {
			var seeks []float32
			h := testkit.New(t, func() {
				ui.Box().Direction(dir).Style(s.Width(200), s.Height(60)).Children(func() {
					scrollprogress.Bar(scrollprogress.BarOptions{
						Position: scrollprogress.Top,
						Scrub:    true,
						Progress: func() float32 { return 0.5 },
						NoSpring: true,
						OnSeek: func(f float32) {
							seeks = append(seeks, f)
						},
					})
				})
			}, testkit.WithSize(200, 60), testkit.WithMode(theme.AppearanceDark))
			h.SettleFrames(2)

			barBounds := h.MustAccessByRole(ui.RoleProgress, "").Bounds
			mid := ui.Point{X: barBounds.X + barBounds.W/2, Y: barBounds.Y + barBounds.H/2}
			h.Press(mid, 0)
			h.Frame()
			if len(seeks) != 1 || math.Abs(float64(seeks[0]-0.5)) > 0.05 {
				t.Fatalf("initial scrub press seeks = %v, want ~[0.5]", seeks)
			}

			for _, bad := range []ui.Point{
				{X: float32(math.NaN()), Y: mid.Y},
				{X: float32(math.Inf(1)), Y: mid.Y},
				{X: float32(math.Inf(-1)), Y: mid.Y},
				{X: mid.X, Y: float32(math.NaN())},
			} {
				h.MoveTo(bad)
				h.Frame()
			}
			h.Release(ui.Point{X: float32(math.NaN()), Y: mid.Y})
			h.Frame()
			if len(seeks) != 1 {
				t.Fatalf("non-finite pointer coordinates triggered scrub seek: seeks=%v", seeks)
			}
		})
	}
}
