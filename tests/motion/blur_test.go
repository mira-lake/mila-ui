package motion_test

import (
	"bytes"
	"context"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func saveInspectPNG(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("MILA_MOTION_INSPECT_DIR")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestBlurOutUpKeyedUpdateBudgetAndScripts(t *testing.T) {
	cases := []struct {
		name string
		text string
		next string
		dir  ui.Direction
		mode motion.BlurOutUpMode
	}{
		{"english-staggered", "Calm motion, anchored in clarity", "Ready to ship", ui.LeftToRight, motion.BlurOutUpStaggered},
		{"cjk-staggered", "界面动效，克制而有呼吸感", "发布新版本", ui.LeftToRight, motion.BlurOutUpStaggered},
		{"cjk-grapheme", "思考与构建", "已完成验证", ui.LeftToRight, motion.BlurOutUpGrapheme},
		{"emoji-zwj", "Hello 👋🏽 世界", "Ship 🚀✨ 完成", ui.LeftToRight, motion.BlurOutUpStaggered},
		{"rtl-arabic", "جارٍ تحضير الإصدار", "اكتمل البناء بنجاح", ui.RightToLeft, motion.BlurOutUpStaggered},
		{"whole-label", "Whole block reveal", "Second headline", ui.LeftToRight, motion.BlurOutUpWhole},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			label := ui.NewSignal(tc.text)
			replay := ui.NewSignal(0)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Direction(tc.dir).Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
					s.Padding(24),
				).Children(func() {
					motion.BlurOutUp(label, motion.BlurOutUpOptions{
						Key:  func() any { return replay.Get() },
						Mode: tc.mode,
					}).Style(
						s.FontSize(20), s.FontWeight(600),
						s.TextColor(func() s.Color { return tok.Get().Text.Primary }),
					)
				})
			}, testkit.WithSize(420, 100), testkit.WithMode(theme.AppearanceDark))

			// Default RevealOnMount=false settles quietly on initial mount.
			if h.Animating() || h.FrameRequested() {
				t.Fatal("initial mount without RevealOnMount should not schedule frames")
			}
			if !h.HasText(tc.text) {
				t.Fatalf("missing initial text %q", tc.text)
			}

			// Changing text triggers blur-and-rise reveal in pure paint frames and settles cleanly.
			label.Set(tc.next)
			h.Frame()
			if !h.Animating() && !h.FrameRequested() {
				t.Fatal("changing text did not start BlurOutUp reveal")
			}

			var mid []byte
			h.AssertBudget("blur-out-up-paint-only", testkit.Budget{
				Made:     testkit.Zero,
				Measured: testkit.Zero,
			}, func() {
				h.Advance(100 * time.Millisecond)
				mid = slices.Clone(h.Image().Pix)
				if !h.HasText(tc.next) {
					t.Fatalf("missing updated text %q mid-reveal", tc.next)
				}
				if _, ghost := h.AccessNamed(tc.text); ghost {
					t.Fatalf("old text %q leaked into accessibility tree", tc.text)
				}
				h.SettleMotion(2 * time.Second)
			})

			settled := slices.Clone(h.Image().Pix)
			if bytes.Equal(mid, settled) {
				t.Fatal("BlurOutUp mid-frame matched settled frame; no visual animation observed")
			}

			// Incrementing Key replays the entrance even when text is unchanged.
			replay.Set(1)
			h.Frame()
			if !h.Animating() && !h.FrameRequested() {
				t.Fatal("incrementing Key did not replay BlurOutUp")
			}
			// Rapid interruption mid-flight settles cleanly.
			h.Advance(100 * time.Millisecond)
			replay.Set(2)
			h.Frame()
			h.SettleMotion(2 * time.Second)
			if h.Animating() || h.FrameRequested() {
				t.Fatal("interrupted BlurOutUp replay did not settle")
			}
		})
	}
}

func TestBlurOutUpRevealOnMountAndHiddenRoute(t *testing.T) {
	for _, mode := range []motion.BlurOutUpMode{motion.BlurOutUpWhole, motion.BlurOutUpStaggered} {
		t.Run("mount-"+modeName(mode), func(t *testing.T) {
			shown := ui.NewSignal(false)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
					s.Padding(24),
				).Hidden(func() bool { return !shown.Get() }).Children(func() {
					motion.BlurOutUp("文本动效示例", motion.BlurOutUpOptions{
						Mode:          mode,
						RevealOnMount: true,
					}).Style(
						s.FontSize(22), s.FontWeight(600),
						s.TextColor(func() s.Color { return tok.Get().Text.Primary }),
					)
				})
			}, testkit.WithSize(420, 100), testkit.WithMode(theme.AppearanceDark))

			// Inside Hidden(true), RevealOnMount must not schedule frames.
			if h.Animating() || h.FrameRequested() {
				t.Fatal("hidden route with RevealOnMount scheduled animation frames")
			}
			h.Advance(200 * time.Millisecond)
			if h.Animating() || h.FrameRequested() {
				t.Fatal("hidden route continued scheduling frames")
			}

			// Revealing the route plays the entrance once and settles cleanly.
			shown.Set(true)
			h.Frame()
			if !h.Animating() && !h.FrameRequested() {
				t.Fatal("unhiding RevealOnMount BlurOutUp did not start reveal")
			}
			h.Advance(100 * time.Millisecond)
			mid := slices.Clone(h.Image().Pix)
			h.SettleMotion(2 * time.Second)
			if h.Animating() || h.FrameRequested() {
				t.Fatal("RevealOnMount BlurOutUp did not settle")
			}
			if bytes.Equal(mid, h.Image().Pix) {
				t.Fatal("RevealOnMount did not animate between mid-frame and settled")
			}
		})
	}
}

func TestBlurOutUpPendingMountSettlesWhenRevealedInInactiveWindow(t *testing.T) {
	for _, mode := range []motion.BlurOutUpMode{motion.BlurOutUpWhole, motion.BlurOutUpStaggered} {
		t.Run(modeName(mode), func(t *testing.T) {
			shown := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Background(s.RGB(0, 0, 0)),
				).Children(func() {
					ui.Box().Hidden(func() bool { return !shown.Get() }).Children(func() {
						motion.BlurOutUp("Ready", motion.BlurOutUpOptions{
							Mode:          mode,
							RevealOnMount: true,
						}).Style(s.TextColor(s.RGB(255, 255, 255)))
					})
				})
			}, testkit.WithSize(120, 40), testkit.WithMode(theme.AppearanceDark))

			empty := bytes.Clone(h.Image().Pix)
			h.SetWindowActive(false)
			shown.Set(true)
			h.Frame()
			rest := bytes.Clone(h.Image().Pix)
			if bytes.Equal(empty, rest) || h.Animating() || h.FrameRequested() {
				t.Fatal("pending reveal did not show the resting label in the inactive window")
			}
			h.SetWindowActive(true)
			h.Frame()
			if !bytes.Equal(rest, h.Image().Pix) || h.Animating() || h.FrameRequested() {
				t.Fatal("restoring window activation replayed the settled reveal")
			}
		})
	}
}

func TestBlurOutUpMotionGuardsAndLateDisable(t *testing.T) {
	for _, mode := range []motion.BlurOutUpMode{motion.BlurOutUpWhole, motion.BlurOutUpStaggered} {
		for _, tc := range []struct {
			name                                       string
			optReduce, sysReduce, disable, hide, inact bool
		}{
			{"instance-reduce", true, false, false, false, false},
			{"system-reduce", false, true, false, false, false},
			{"disabled-ancestor", false, false, true, false, false},
			{"window-hidden", false, false, false, true, false},
			{"window-inactive", false, false, false, false, true},
		} {
			t.Run(modeName(mode)+"/"+tc.name, func(t *testing.T) {
				label := ui.NewSignal("Initial copy")
				optReduce := ui.NewSignal(tc.optReduce)
				disabled := ui.NewSignal(tc.disable)
				h := testkit.New(t, func() {
					tok := theme.TokensOf()
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
						s.Padding(20),
					).Disabled(disabled).Children(func() {
						theme.WithReducedMotion(optReduce, func() {
							motion.BlurOutUp(label, motion.BlurOutUpOptions{
								Mode: mode,
							}).Style(
								s.FontSize(18),
								s.TextColor(func() s.Color { return tok.Get().Text.Primary }),
							)
						})
					})
				}, testkit.WithSize(360, 90), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(tc.sysReduce))

				if tc.hide {
					h.SetWindowHidden(true)
				}
				if tc.inact {
					h.SetWindowActive(false)
				}
				label.Set("Updated copy")
				h.Frame()
				if h.Animating() || h.FrameRequested() {
					t.Fatalf("%s: updating text under guard scheduled frames", tc.name)
				}

				// Restoring motion without a new text/Key change must not replay.
				optReduce.Set(false)
				disabled.Set(false)
				if tc.sysReduce {
					h.SetReduceMotion(false)
				}
				if tc.hide {
					h.SetWindowHidden(false)
				}
				if tc.inact {
					h.SetWindowActive(true)
				}
				h.Frame()
				if h.Animating() || h.FrameRequested() {
					t.Fatalf("%s: restoring motion replayed a stale BlurOutUp", tc.name)
				}
			})
		}

		t.Run(modeName(mode)+"/midflight-reduce-and-late-disable", func(t *testing.T) {
			label := ui.NewSignal("First")
			optReduce := ui.NewSignal(false)
			lateDisabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				col := ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
					s.Padding(20),
				)
				col.Children(func() {
					theme.WithReducedMotion(optReduce, func() {
						motion.BlurOutUp(label, motion.BlurOutUpOptions{
							Mode: mode,
						}).Style(
							s.FontSize(18),
							s.TextColor(func() s.Color { return tok.Get().Text.Primary }),
						)
					})
				})
				col.Disabled(lateDisabled)
			}, testkit.WithSize(360, 90), testkit.WithMode(theme.AppearanceDark))

			// Trigger mid-flight instance ReduceMotion convergence.
			label.Set("Second")
			h.Frame()
			h.Advance(60 * time.Millisecond)
			if !h.Animating() && !h.FrameRequested() {
				t.Fatal("expected active BlurOutUp before mid-flight ReduceMotion")
			}
			optReduce.Set(true)
			h.Frame()
			if h.Animating() || h.FrameRequested() {
				t.Fatal("mid-flight ReduceMotion did not settle BlurOutUp immediately")
			}

			// Re-enable and verify late parent Disabled after Children settles.
			optReduce.Set(false)
			label.Set("Third")
			h.Frame()
			h.Advance(50 * time.Millisecond)
			lateDisabled.Set(true)
			h.Frame()
			h.Frame()
			if h.Animating() || h.FrameRequested() {
				t.Fatal("late parent Disabled after Children did not settle BlurOutUp")
			}
		})
	}
}

func TestBlurOutUpNonFiniteAndEmptyOptions(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	label := ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			motion.BlurOutUp(label, motion.BlurOutUpOptions{
				Duration: -time.Second,
				Stagger:  -time.Millisecond,
				Distance: nan,
				Blur:     inf,
			}).Style(s.FontSize(16))
		})
	}, testkit.WithSize(260, 80), testkit.WithMode(theme.AppearanceDark))

	if h.Animating() || h.FrameRequested() {
		t.Fatal("empty BlurOutUp should not schedule frames")
	}
	label.Set("Safe fallback")
	h.Frame()
	if !h.Animating() && !h.FrameRequested() {
		t.Fatal("BlurOutUp with sanitized non-finite options did not animate")
	}
	h.SettleMotion(2 * time.Second)
	if h.Animating() || h.FrameRequested() {
		t.Fatal("sanitized BlurOutUp did not settle")
	}
}

func TestBlurOutUpOffscreenScrollAndMidFlightScrollOut(t *testing.T) {
	for _, mode := range []motion.BlurOutUpMode{motion.BlurOutUpWhole, motion.BlurOutUpStaggered} {
		t.Run(modeName(mode), func(t *testing.T) {
			label := ui.NewSignal("Top headline")
			var sc ui.Element
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				sc = ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Scroll)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
						motion.BlurOutUp(label, motion.BlurOutUpOptions{
							Mode: mode,
						}).Style(
							s.FontSize(18),
							s.TextColor(func() s.Color { return tok.Get().Text.Primary }),
						)
						ui.Box().Style(s.Width(s.Fill), s.Height(420))
					})
				})
			}, testkit.WithSize(320, 90), testkit.WithMode(theme.AppearanceDark))

			// Scroll offscreen and let layout settle.
			sc.ScrollTo(0, 260)
			h.Frame()
			h.Advance(100 * time.Millisecond)
			if h.Animating() || h.FrameRequested() {
				t.Fatal("settled scrolled-out BlurOutUp unexpectedly pending")
			}

			// Updating text while scrolled out must not schedule frames.
			label.Set("Updated while offscreen")
			h.Frame()
			if h.Animating() || h.FrameRequested() {
				t.Fatal("scrolled-out BlurOutUp update scheduled animation frames")
			}

			// Scrolling back into view must stay settled (no stale replay).
			sc.ScrollTo(0, 0)
			h.Frame()
			if h.Animating() || h.FrameRequested() {
				t.Fatal("scrolling BlurOutUp back into view replayed suppressed offscreen update")
			}

			// Mid-flight scroll-out must cancel animation immediately.
			label.Set("Mid-flight headline")
			h.Frame()
			h.Advance(50 * time.Millisecond)
			if !h.Animating() && !h.FrameRequested() {
				t.Fatal("visible BlurOutUp did not stay active mid-flight")
			}
			sc.ScrollTo(0, 260)
			h.Frame()
			if h.Animating() {
				t.Fatal("mid-flight scroll-out did not cancel BlurOutUp")
			}
			h.Frame()
			if h.FrameRequested() {
				t.Fatal("mid-flight scroll-out left frames requested")
			}
			sc.ScrollTo(0, 0)
			h.Frame()
			if h.Animating() || h.FrameRequested() {
				t.Fatal("returning after mid-flight scroll-out resumed stale BlurOutUp")
			}
		})
	}
}

func TestBlurOutUpHiddenRouteUpdatesAndMidFlightHide(t *testing.T) {
	for _, mode := range []motion.BlurOutUpMode{motion.BlurOutUpWhole, motion.BlurOutUpStaggered} {
		t.Run(modeName(mode), func(t *testing.T) {
			shown := ui.NewSignal(true)
			label := ui.NewSignal("Initial headline")
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
					s.Padding(20),
				).Hidden(func() bool { return !shown.Get() }).Children(func() {
					motion.BlurOutUp(label, motion.BlurOutUpOptions{
						Mode: mode,
					}).Style(
						s.FontSize(18),
						s.TextColor(func() s.Color { return tok.Get().Text.Primary }),
					)
				})
			}, testkit.WithSize(360, 90), testkit.WithMode(theme.AppearanceDark))

			if h.Animating() || h.FrameRequested() {
				t.Fatal("initial visible BlurOutUp without RevealOnMount should be settled")
			}

			// Hide route, update text, wait 30ms, then unhide: must NOT replay.
			shown.Set(false)
			h.Frame()
			label.Set("Hidden update")
			h.Frame()
			h.Advance(30 * time.Millisecond)
			if h.Animating() || h.FrameRequested() {
				t.Fatal("hidden route BlurOutUp update scheduled frames")
			}
			shown.Set(true)
			h.Frame()
			if h.Animating() || h.FrameRequested() {
				t.Fatal("showing route replayed BlurOutUp update made while hidden")
			}

			// Mid-flight hide/show must converge immediately and not resume stale pose.
			label.Set("Active reveal")
			h.Frame()
			h.Advance(50 * time.Millisecond)
			if !h.Animating() && !h.FrameRequested() {
				t.Fatal("expected active BlurOutUp before mid-flight hide")
			}
			shown.Set(false)
			h.Frame()
			h.Advance(30 * time.Millisecond)
			if h.Animating() || h.FrameRequested() {
				t.Fatal("mid-flight Hidden(true) kept BlurOutUp pending")
			}
			shown.Set(true)
			h.Frame()
			if h.Animating() || h.FrameRequested() {
				t.Fatal("unhiding after mid-flight hide resumed stale BlurOutUp")
			}
		})
	}
}

func TestBlurOutUpSameTextReplayPreservesSelection(t *testing.T) {
	for _, mode := range []motion.BlurOutUpMode{motion.BlurOutUpWhole, motion.BlurOutUpStaggered} {
		t.Run(modeName(mode), func(t *testing.T) {
			replay := ui.NewSignal(0)
			h := testkit.New(t, func() {
				tok := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
					s.Padding(20),
				).Children(func() {
					motion.BlurOutUp("Selectable headline", motion.BlurOutUpOptions{
						Key:  func() any { return replay.Get() },
						Mode: mode,
					}).Style(
						s.FontSize(18),
						s.TextColor(func() s.Color { return tok.Get().Text.Primary }),
					).Selectable()
				})
			}, testkit.WithSize(360, 90), testkit.WithMode(theme.AppearanceDark))

			h.MustClick("Selectable headline")
			h.Key(ui.Cmd, ui.KeyA)
			h.Key(ui.Cmd, ui.KeyC)
			if got := h.Clipboard(); got != "Selectable headline" {
				t.Fatalf("initial copy = %q, want %q", got, "Selectable headline")
			}

			// Clear clipboard, trigger same-text replay, wait for settlement, and copy again without reselecting.
			h.SetClipboard("")
			replay.Set(1)
			h.Frame()
			if !h.Animating() && !h.FrameRequested() {
				t.Fatal("same-text replay did not start BlurOutUp animation")
			}
			h.SettleMotion(2 * time.Second)
			if h.Animating() || h.FrameRequested() {
				t.Fatal("same-text replay did not settle")
			}
			h.Key(ui.Cmd, ui.KeyC)
			if got := h.Clipboard(); got != "Selectable headline" {
				t.Fatalf("copy after same-text replay = %q, want %q (selection lost)", got, "Selectable headline")
			}
		})
	}
}

func TestBlurOutUpNonReflexiveNaNKeySettles(t *testing.T) {
	type nanBox struct{ v float64 }
	keys := []struct {
		name string
		key  any
	}{
		{"float64-nan", math.NaN()},
		{"float32-nan", float32(math.NaN())},
		{"struct-nan", nanBox{math.NaN()}},
	}
	for _, mode := range []motion.BlurOutUpMode{motion.BlurOutUpWhole, motion.BlurOutUpStaggered} {
		for _, kc := range keys {
			t.Run(modeName(mode)+"/"+kc.name, func(t *testing.T) {
				tick := ui.NewSignal(0)
				h := testkit.New(t, func() {
					tok := theme.TokensOf()
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
						s.Padding(16),
					).Children(func() {
						motion.BlurOutUp("Stable headline", motion.BlurOutUpOptions{
							Key: func() any {
								_ = tick.Get()
								return kc.key
							},
							Mode: mode,
						}).Style(
							s.FontSize(18),
							s.TextColor(func() s.Color { return tok.Get().Text.Primary }),
						)
					})
				}, testkit.WithSize(320, 80), testkit.WithMode(theme.AppearanceDark))

				if h.Animating() || h.FrameRequested() {
					t.Fatal("initial NaN key scheduled frames without RevealOnMount")
				}
				for i := 1; i <= 5; i++ {
					tick.Set(i)
					h.Frame()
					if h.Animating() || h.FrameRequested() {
						t.Fatal("repeated NaN key evaluation restarted BlurOutUp")
					}
				}
				h.Advance(time.Second)
				if h.Animating() || h.FrameRequested() {
					t.Fatal("NaN key remained pending after 1s")
				}
			})
		}
	}
}

func modeName(m motion.BlurOutUpMode) string {
	switch m {
	case motion.BlurOutUpWhole:
		return "whole"
	case motion.BlurOutUpGrapheme:
		return "grapheme"
	default:
		return "staggered"
	}
}

func TestBlurOutUpStaggeredPhasesCustomStaggerAndCallerDraw(t *testing.T) {
	peakLuma := func(h *testkit.Harness, x0, y0, x1, y1 int) uint8 {
		img := h.Image()
		b := img.Bounds()
		x0, y0 = max(x0, b.Min.X), max(y0, b.Min.Y)
		x1, y1 = min(x1, b.Max.X), min(y1, b.Max.Y)
		var peak uint8
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				c := img.RGBAAt(x, y)
				peak = max(peak, c.R, c.G, c.B)
			}
		}
		return peak
	}

	t.Run("distant-graphemes-different-phase", func(t *testing.T) {
		replay := ui.NewSignal(0)
		h := testkit.New(t, func() {
			ui.Column().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Align(s.Start),
				s.Background(s.RGB(0, 0, 0)),
				s.Padding(20),
			).Children(func() {
				motion.BlurOutUp("M       M", motion.BlurOutUpOptions{
					Key:      func() any { return replay.Get() },
					Mode:     motion.BlurOutUpGrapheme,
					Duration: 500 * time.Millisecond,
					Stagger:  160 * time.Millisecond,
					Blur:     0.01,
					Distance: 0.01,
				}).Style(
					s.FontSize(28), s.FontWeight(700),
					s.TextColor(s.RGB(255, 255, 255)),
				)
			})
		}, testkit.WithSize(360, 100), testkit.WithoutTheme())

		box := h.MustFind("M       M")
		replay.Set(1)
		h.Frame()
		h.Advance(60 * time.Millisecond)

		// At 60ms, the first grapheme is well underway while the second grapheme
		// (delayed by 160ms) has not started yet.
		leftX0, leftX1 := int(box.X), int(box.X+box.W*0.35)
		rightX0, rightX1 := int(box.X+box.W*0.65), int(box.X+box.W+4)
		topY, botY := int(box.Y-4), int(box.Y+box.H+16)
		leftPeak := peakLuma(h, leftX0, topY, leftX1, botY)
		rightPeak := peakLuma(h, rightX0, topY, rightX1, botY)
		if leftPeak < 60 {
			t.Fatalf("expected leading grapheme visible at 60ms, peak=%d (box=%+v)", leftPeak, box)
		}
		if rightPeak != 0 {
			t.Fatalf("expected delayed trailing grapheme still unrevealed at 60ms, peak=%d (box=%+v)", rightPeak, box)
		}

		// After settling, both graphemes reach bright white ink.
		h.SettleMotion(2 * time.Second)
		if got := peakLuma(h, rightX0, topY, rightX1, botY); got < 200 {
			t.Fatalf("expected settled trailing grapheme bright, peak=%d (box=%+v)", got, box)
		}
	})

	t.Run("non-default-stagger-changes-phase", func(t *testing.T) {
		renderRightWordAt := func(stagger time.Duration) (midPeak, settledPeak uint8) {
			replay := ui.NewSignal(0)
			h := testkit.New(t, func() {
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Align(s.Start),
					s.Background(s.RGB(0, 0, 0)),
					s.Padding(20),
				).Children(func() {
					motion.BlurOutUp("First Second Third Fourth", motion.BlurOutUpOptions{
						Key:      func() any { return replay.Get() },
						Mode:     motion.BlurOutUpStaggered,
						Duration: 500 * time.Millisecond,
						Stagger:  stagger,
						Blur:     0.01,
						Distance: 0.01,
					}).Style(
						s.FontSize(22), s.FontWeight(700),
						s.TextColor(s.RGB(255, 255, 255)),
					)
				})
			}, testkit.WithSize(420, 100), testkit.WithoutTheme())
			defer h.Close()

			box := h.MustFind("First Second Third Fourth")
			replay.Set(1)
			h.Frame()
			h.Advance(110 * time.Millisecond)
			x0, x1 := int(box.X+box.W*0.75), int(box.X+box.W+4)
			y0, y1 := int(box.Y-4), int(box.Y+box.H+16)
			midPeak = peakLuma(h, x0, y0, x1, y1)
			h.SettleMotion(2 * time.Second)
			settledPeak = peakLuma(h, x0, y0, x1, y1)
			return midPeak, settledPeak
		}

		// Default 28ms stagger starts the 4th word at 84ms (visible at 110ms),
		// while 80ms stagger delays it to 240ms (still invisible at 110ms).
		fastPeak, fastSettled := renderRightWordAt(28 * time.Millisecond)
		slowPeak, slowSettled := renderRightWordAt(80 * time.Millisecond)
		if fastSettled < 200 || slowSettled < 200 {
			t.Fatalf("expected settled 4th word bright: fast=%d slow=%d", fastSettled, slowSettled)
		}
		if fastPeak < 40 {
			t.Fatalf("expected 4th word visible at 110ms with 28ms stagger, peak=%d", fastPeak)
		}
		if slowPeak != 0 {
			t.Fatalf("expected 4th word still hidden at 110ms with 80ms stagger, peak=%d", slowPeak)
		}
	})

	t.Run("caller-draw-coexists-with-disabled-probe", func(t *testing.T) {
		label := ui.NewSignal("Initial")
		disabled := ui.NewSignal(false)
		marker := s.RGB(20, 220, 80)
		var el ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Background(s.RGB(0, 0, 0)),
				s.Padding(12),
			).Disabled(disabled).Children(func() {
				el = motion.BlurOutUp(label, motion.BlurOutUpOptions{
					Mode: motion.BlurOutUpStaggered,
				}).Style(s.FontSize(18), s.TextColor(s.RGB(255, 255, 255))).Draw(func(p *ui.Painter, r ui.Rect) {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 8, H: 8}, marker, 0)
				})
			})
		}, testkit.WithSize(240, 80), testkit.WithoutTheme())

		b := el.Bounds()
		if px := h.Image().RGBAAt(int(b.X+2), int(b.Y+2)); px.G < 180 {
			t.Fatalf("caller Draw on BlurOutUp was clobbered: pixel=%v", px)
		}
		label.Set("Updated copy")
		h.Frame()
		h.Advance(40 * time.Millisecond)
		if !h.Animating() && !h.FrameRequested() {
			t.Fatal("expected BlurOutUp animating before disabling")
		}
		disabled.Set(true)
		h.Frame()
		h.Frame()
		if h.Animating() || h.FrameRequested() {
			t.Fatal("caller Draw clobbered BlurOutUp disabled probe")
		}
	})
}

func TestBlurOutUpWholeFirstLabel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ready := make(chan struct{})
		h := testkit.New(t, func() {
			label := ui.NewAsync(func() int { return 1 }, func(ctx context.Context, _ int) (string, error) {
				select {
				case <-ready:
					return "Ready", nil
				case <-ctx.Done():
					return "", ctx.Err()
				}
			})
			o := motion.BlurOutUpOptions{Mode: motion.BlurOutUpWhole}
			motion.BlurOutUp((*ui.Signal[string])(nil), o)
			motion.BlurOutUp(label, o)
		})
		synctest.Wait()
		h.Frame()
		close(ready)
		synctest.Wait()
		h.Frame()
		if !h.HasText("Ready") {
			t.Fatal("first label missing")
		}
	})
}

func TestBlurOutUpLongGraphemes(t *testing.T) {
	label := strings.Repeat("界e\u0301👩‍💻", 40)
	text := ui.NewSignal("Ready")
	h := testkit.New(t, func() { motion.BlurOutUp(text, motion.BlurOutUpOptions{Mode: motion.BlurOutUpGrapheme}) })
	text.Set(label)
	h.Frame()
	h.Advance(140 * time.Millisecond)
	if !h.Animating() || !h.HasText(label) {
		t.Error("reveal lost text")
	}
	h.SettleMotion(time.Second)
	if !h.HasText(label) {
		t.Error("settled text differs")
	}
}

func TestAsyncBlurOutUpReveal(t *testing.T) {
	for _, which := range []string{"key", "unchanged key", "text"} {
		t.Run(which, func(t *testing.T) {
			var src *ui.AsyncSource[string]
			h := testkit.New(t, func() {
				input, supply := ui.NewAsyncSource[string]()
				src = supply
				opts := motion.BlurOutUpOptions{RevealOnMount: true}
				if which != "text" {
					opts.Key = func() any { return input.Get() }
					motion.BlurOutUp("Ready", opts)
				} else {
					motion.BlurOutUp(input, opts)
				}
			})
			h.Frame()
			if which == "unchanged key" {
				src.Resolve("")
			} else {
				src.Resolve("Ready")
			}
			h.Frame()
			if !h.Animating() {
				t.Fatal("first reveal did not start")
			}
			h.SettleMotion(time.Second)
			if !h.HasText("Ready") {
				t.Fatal("missing revealed text")
			}
		})
	}
}

func TestAsyncBlurAvailabilityAtReadiness(t *testing.T) {
	for _, reducedAtMount := range []bool{true, false} {
		reduced := ui.NewSignal(reducedAtMount)
		var src *ui.AsyncSource[string]
		h := testkit.New(t, func() {
			input, supply := ui.NewAsyncSource[string]()
			src = supply
			theme.WithReducedMotion(reduced, func() {
				motion.BlurOutUp(input, motion.BlurOutUpOptions{RevealOnMount: true})
			})
		})
		reduced.Set(!reducedAtMount)
		h.Frame()
		src.Resolve("Ready")
		h.Frame()
		if h.Animating() != reducedAtMount {
			t.Fatalf("reduced at mount = %t, animating = %t", reducedAtMount, h.Animating())
		}
		h.SettleMotion(time.Second)
		if !h.HasText("Ready") {
			t.Fatal("missing first label")
		}
	}
}

func TestCopyWithPendingKey(t *testing.T) {
	var src *ui.AsyncSource[int]

	h := testkit.New(t, func() {
		key, supply := ui.NewAsyncSource[int]()
		src = supply

		ui.Column().Selectable().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Padding(16),
			s.Gap(8),
		).Children(func() {
			motion.TextSwap("Header", motion.TextSwapOptions{})

			motion.BlurOutUp(
				"Summary",
				motion.BlurOutUpOptions{
					Key: func() any { return key.Get() },
				},
			)
		})
	}, testkit.WithSize(320, 120))

	h.MustClick("Header")
	h.Command("selectAll")

	check := func(stage string) {
		h.Command("copy")
		if got := h.Clipboard(); got != "Header\nSummary" {
			t.Errorf("%s copy=%q", stage, got)
		}
	}

	check("pending")
	h.SetClipboard("")

	src.Resolve(1)
	h.Frame()

	if !h.HasText("Summary") {
		t.Fatal("missing resolved title")
	}
	check("resolved")
}

func TestBlurPendingKeyShowsRestingTextWithoutMotion(t *testing.T) {
	for _, mode := range []motion.BlurOutUpMode{motion.BlurOutUpWhole, motion.BlurOutUpStaggered} {
		for _, guard := range []string{"reduced", "disabled", "inactive"} {
			t.Run(modeName(mode)+"/"+guard, func(t *testing.T) {
				var src *ui.AsyncSource[int]
				h := testkit.New(t, func() {
					key, supply := ui.NewAsyncSource[int]()
					src = supply
					ui.Column().Disabled(guard == "disabled").Children(func() {
						motion.BlurOutUp("Summary", motion.BlurOutUpOptions{
							Mode: mode, RevealOnMount: true, Key: func() any { return key.Get() },
						})
					})
				}, testkit.WithSize(280, 90), testkit.WithReduceMotion(guard == "reduced"))
				if guard == "inactive" {
					h.SetWindowActive(false)
				}
				h.SettleFrames(3)
				pending := bytes.Clone(h.Image().Pix)
				src.Resolve(1)
				h.SettleFrames(3)
				if !bytes.Equal(pending, h.Image().Pix) || h.Animating() || !h.HasText("Summary") {
					t.Fatal("resolving the replay key changed the resting title")
				}
			})
		}
	}
}
