package status_test

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestRunningPaintAvailability(t *testing.T) {
	for _, kind := range []string{"symbol", "indicator"} {
		t.Run(kind, func(t *testing.T) {
			pausedSig := ui.NewSignal("")
			leftSig := ui.NewSignal[float32](0)
			topSig := ui.NewSignal[float32](0)

			const clipW, clipH = 160, 64
			paints := 0
			tt := testkit.New(t, func() {
				tokens := theme.TokensOf()
				running := func() status.State { return status.StatusRunning }
				build := func() ui.Element {
					if kind == "indicator" {
						return status.StatusIndicator(running, status.StatusIndicatorOptions{Label: prop.Str("Job")})
					}
					marker := ui.Box().Style(s.Size(22, 22), s.Align(s.Center), s.Justify(s.Center)).
						Disabled(func() bool { return pausedSig.Get() == "explicit" })
					status.Symbol(marker, running, status.SymbolOptions{
						Glyph: func() *ui.SVG { return status.StatusRunning.Glyph() },
						Color: func() s.Color { return status.StatusRunning.ColorForTokens(*tokens.Get()) },
						Size:  17,
					})
					return marker
				}
				ui.Box().Style(s.Size(s.Fill)).DrawOver(func(_ *ui.Painter, _ ui.Rect) {
					paints++
				}).Children(func() {
					scroll := ui.Box().Style(s.Size(clipW, clipH), s.Overflow(s.ScrollBoth)).Scrollbars(false).
						Disabled(func() bool { return pausedSig.Get() == "ancestor" || pausedSig.Get() == "late ancestor" })
					scroll.Children(func() {
						el := build().Style(
							s.Position(s.Absolute),
							s.Dynamic(func() s.Attr {
								return s.Of(s.Left(leftSig.Get()), s.Top(topSig.Get()))
							}),
						)
						el.Disabled(func() bool {
							p := pausedSig.Get()
							return p == "chained" || (p == "explicit" && kind == "indicator")
						})
					})
				})
			}, testkit.WithSize(clipW+20, clipH+24))

			for _, reason := range []string{"inactive", "hidden", "past right", "past bottom", "explicit", "ancestor", "chained", "late ancestor"} {
				pausedSig.Set(reason)
				switch reason {
				case "inactive":
					tt.SetWindowActive(false)
				case "hidden":
					tt.SetWindowHidden(true)
				case "past right":
					leftSig.Set(clipW + 2)
				case "past bottom":
					topSig.Set(clipH + 2)
				}
				tt.Frame()
				// Drain one ambient pacer tick (~33ms) before verifying steady idle.
				tt.Advance(50 * time.Millisecond)
				before := paints
				tt.Advance(250 * time.Millisecond)
				if paints != before || tt.FrameRequested() || tt.Timers() != 0 {
					t.Fatalf("%s: %d further paints, frameReq=%t timers=%d", reason, paints-before, tt.FrameRequested(), tt.Timers())
				}

				pausedSig.Set("")
				leftSig.Set(0)
				topSig.Set(0)
				tt.SetWindowActive(true)
				tt.SetWindowHidden(false)
				tt.Frame()
				before = paints
				tt.Advance(250 * time.Millisecond)
				if paints == before {
					t.Fatalf("%s: visible indicator did not resume", reason)
				}
			}
		})
	}
}

func TestDisabledCompletionSkipsReveal(t *testing.T) {
	for _, placement := range []string{"direct", "late marker", "late ancestor"} {
		t.Run(placement, func(t *testing.T) {
			stateSig := ui.NewSignal(status.StatusPending)
			disSig := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				tokens := theme.TokensOf()
				parent := ui.Row()
				parent.Children(func() {
					marker := ui.Box().Style(s.Size(24, 24), s.Align(s.Center), s.Justify(s.Center))
					if placement == "direct" {
						marker.Disabled(disSig)
					}
					status.Symbol(marker, stateSig.Get, status.SymbolOptions{
						Glyph: func() *ui.SVG { return stateSig.Get().Glyph() },
						Color: func() s.Color { return stateSig.Get().ColorForTokens(*tokens.Get()) },
						Size:  16,
					})
					if placement == "late marker" {
						marker.Disabled(disSig)
					}
				})
				if placement == "late ancestor" {
					parent.Disabled(disSig)
				}
			}, testkit.WithSize(64, 48))

			disSig.Set(true)
			stateSig.Set(status.StatusDone)
			tt.Frame()
			if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
				t.Fatalf("%s: disabled completion requested a reveal", placement)
			}

			disSig.Set(false)
			tt.Frame()
			if tt.FrameRequested() || tt.Animating() || tt.Timers() != 0 {
				t.Fatalf("%s: enabling a completed marker replayed its reveal", placement)
			}
			completed := bytes.Clone(tt.Image().Pix)

			stateSig.Set(status.StatusPending)
			tt.Frame()
			stateSig.Set(status.StatusDone)
			tt.Frame()
			const interval = time.Second / 60
			checkCompletionTimer(t, tt, interval)
			first := bytes.Clone(tt.Image().Pix)
			deadline := tt.Now().Add(interval)
			// A 16 ms tester frame falls just before the first paced repaint.
			tt.AssertBudget("waiting for completion paint", testkit.Budget{Painted: testkit.Zero}, tt.Frame)
			remaining := deadline.Sub(tt.Now())
			checkCompletionTimer(t, tt, remaining)
			tt.Advance(remaining)
			if bytes.Equal(first, tt.Image().Pix) {
				t.Fatalf("%s: enabled completion did not advance at its deadline", placement)
			}
			tt.Advance(250 * time.Millisecond)
			checkCompletionTimer(t, tt, 0)
			if !bytes.Equal(completed, tt.Image().Pix) {
				t.Fatalf("%s: enabled completion did not settle on the completed glyph", placement)
			}
		})
	}
}

func TestTransparentRunningSymbolKeepsItsSpace(t *testing.T) {
	mountedSig := ui.NewSignal(false)
	visibleSig := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		tokens := theme.TokensOf()
		ui.Row().Children(func() {
			marker := ui.Box().Style(s.Align(s.Center), s.Justify(s.Center))
			marker.Children(func() {
				ui.Show(mountedSig, func() {
					inner := ui.Box().Style(s.Align(s.Center), s.Justify(s.Center))
					status.Symbol(inner, func() status.State { return status.StatusRunning }, status.SymbolOptions{
						Glyph: func() *ui.SVG { return status.StatusRunning.Glyph() },
						Color: func() s.Color {
							if !visibleSig.Get() {
								return s.Transparent
							}
							return status.StatusRunning.ColorForTokens(*tokens.Get())
						},
						Size: 17,
					})
				})
				ui.Show(func() bool { return !mountedSig.Get() }, func() {
					ui.Box().Style(s.Size(17, 17))
				})
			})
			ui.Box().Style(s.Size(6, 6), s.Background(s.RGB(255, 255, 255)))
		})
	}, testkit.WithSize(64, 40))

	blank := bytes.Clone(tt.Image().Pix)
	mountedSig.Set(true)
	tt.Frame()
	if !bytes.Equal(blank, tt.Image().Pix) || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("transparent symbol changed the painted row or requested a frame (req=%t timers=%d)", tt.FrameRequested(), tt.Timers())
	}
	visibleSig.Set(true)
	tt.Frame()
	if bytes.Equal(blank, tt.Image().Pix) || (!tt.FrameRequested() && tt.Timers() == 0) {
		t.Fatal("running symbol did not resume with visible ink")
	}
}

func TestRunningSymbolFadesTrackAndArcTogether(t *testing.T) {
	refSig := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		tokens := theme.TokensOf()
		marker := ui.Box().Style(s.Size(28, 28), s.Align(s.Center), s.Justify(s.Center))
		const alpha = 64
		marker.Children(func() {
			ui.DynamicOn(refSig.Get, func(ref bool) {
				if ref {
					spinner.Spinner(spinner.Options{
						Color: func() s.Color { return status.StatusRunning.ColorForTokens(*tokens.Get()) },
					}).Style(s.Size(18, 18), s.Opacity(float32(alpha)/255))
					return
				}
				inner := ui.Box().Style(s.Align(s.Center), s.Justify(s.Center))
				status.Symbol(inner, func() status.State { return status.StatusRunning }, status.SymbolOptions{
					Glyph: func() *ui.SVG { return status.StatusRunning.Glyph() },
					Color: func() s.Color {
						return theme.WithAlpha8(status.StatusRunning.ColorForTokens(*tokens.Get()), alpha)
					},
					Size: 18,
				})
			})
		})
	}, testkit.WithSize(60, 40))
	tt.SetWindowActive(false)
	tt.Frame()
	first := bytes.Clone(tt.Image().Pix)
	refSig.Set(true)
	tt.Frame()
	if !bytes.Equal(first, tt.Image().Pix) {
		t.Fatal("translucent ink did not fade the complete running symbol")
	}
}

func TestStaticMarkersHaveNoWindowMotionSubscriptions(t *testing.T) {
	tt := testkit.New(t, func() {
		ui.Column().Children(func() {
			status.StatusIndicator(nil, status.StatusIndicatorOptions{})
			status.TaskMarker(nil, status.TaskMarkerOptions{})
		})
	}, testkit.WithSize(260, 160))
	if n := motion.ActiveScopeCount(); n != 0 {
		t.Fatalf("nil-state markers opened %d motion scopes", n)
	}
	tt.AssertBudget("nil-state markers ignore window activation", testkit.Budget{
		Made: testkit.Zero, Measured: testkit.Zero, Bindings: testkit.Zero,
	}, func() {
		tt.SetWindowActive(false)
		tt.SetWindowActive(true)
	})
}
