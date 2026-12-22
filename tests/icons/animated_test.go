package icons_test

import (
	"bytes"
	"image"
	"slices"
	"sync"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func TestAnimatedCatalogAndLookup(t *testing.T) {
	names := icons.AnimatedNames()
	if len(names) < 8 {
		t.Fatalf("expected at least 8 animated semantic icons, got %d (%v)", len(names), names)
	}
	for i := 1; i < len(names); i++ {
		if names[i-1] >= names[i] {
			t.Fatalf("AnimatedNames not strictly sorted: %q, %q", names[i-1], names[i])
		}
	}
	first := names[0]
	names[0] = "mutated"
	if got := icons.AnimatedNames()[0]; got != first {
		t.Fatalf("mutating AnimatedNames affected next call: got %q, want %q", got, first)
	}

	for _, name := range icons.AnimatedNames() {
		anim, ok := icons.AnimatedByName(name)
		if !ok || anim == nil {
			t.Fatalf("AnimatedByName(%q) returned (%v, %v)", name, anim, ok)
		}
		if anim.Name() != name {
			t.Fatalf("anim.Name() = %q, want %q", anim.Name(), name)
		}
		if anim.LoopPeriod() <= 0 {
			t.Fatalf("anim %q has non-positive LoopPeriod %v", name, anim.LoopPeriod())
		}
		if d := anim.HoverDuration(); d < 300*time.Millisecond || d > 450*time.Millisecond {
			t.Fatalf("anim %q HoverDuration = %v, want within [300ms, 450ms]", name, d)
		}
		svg, ok := icons.ByName(name)
		if !ok || svg == nil {
			t.Fatalf("animated icon %q missing matching static Lucide SVG", name)
		}
		bySVG, ok := icons.AnimatedFor(svg)
		if !ok || bySVG != anim {
			t.Fatalf("AnimatedFor(%q) = (%p, %v), want (%p, true)", name, bySVG, ok, anim)
		}
	}

	// Unknown names, nil, and icons without recipes must cleanly report false.
	if anim, ok := icons.AnimatedByName("no-such-icon"); ok || anim != nil {
		t.Fatalf("AnimatedByName(unknown) = (%v, %v), want (nil, false)", anim, ok)
	}
	if anim, ok := icons.AnimatedFor(nil); ok || anim != nil {
		t.Fatalf("AnimatedFor(nil) = (%v, %v), want (nil, false)", anim, ok)
	}
	if anim, ok := icons.AnimatedFor(icons.Box()); ok || anim != nil {
		t.Fatalf("AnimatedFor(Box) = (%v, %v), want (nil, false)", anim, ok)
	}
	custom := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path d="M4 4h16v16H4z"/></svg>`))
	if anim, ok := icons.AnimatedFor(custom); ok || anim != nil {
		t.Fatalf("AnimatedFor(custom SVG) = (%v, %v), want (nil, false)", anim, ok)
	}

	// Warm AnimatedFor lookup must allocate zero heap memory.
	term := icons.Terminal()
	if allocs := testing.AllocsPerRun(100, func() { icons.AnimatedFor(term) }); allocs != 0 {
		t.Errorf("warm AnimatedFor allocated %g times per call, want 0", allocs)
	}
}

func renderIconImage(t *testing.T, size int, draw func(p *ui.Painter, r ui.Rect)) *image.RGBA {
	t.Helper()
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(float32(size)), s.Height(float32(size)), s.Background(s.RGB(18, 20, 24))).Draw(draw)
	}, testkit.WithSize(float32(size), float32(size)), testkit.WithoutTheme())
	img := testkit.CloneRGBA(h.Image())
	h.Close()
	return img
}

func pixelDiffStats(a, b *image.RGBA) (changed int, maxDelta int, meanDelta float64) {
	if a.Bounds() != b.Bounds() {
		return -1, 255, 255
	}
	var sum int64
	pixels := len(a.Pix) / 4
	for i := 0; i < len(a.Pix); i += 4 {
		d := max(
			absInt(int(a.Pix[i])-int(b.Pix[i])),
			absInt(int(a.Pix[i+1])-int(b.Pix[i+1])),
			absInt(int(a.Pix[i+2])-int(b.Pix[i+2])),
		)
		if d > 0 {
			changed++
		}
		if d > maxDelta {
			maxDelta = d
		}
		sum += int64(d)
	}
	if pixels > 0 {
		meanDelta = float64(sum) / float64(pixels)
	}
	return changed, maxDelta, meanDelta
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestAnimatedRestParityMotionAndSettleAt14DIP(t *testing.T) {
	ink := s.RGB(235, 240, 248)
	for _, name := range icons.AnimatedNames() {
		t.Run(name, func(t *testing.T) {
			anim, ok := icons.AnimatedByName(name)
			if !ok {
				t.Fatalf("missing recipe %q", name)
			}
			svg := icons.Must(name)

			// 1. At phase 0 (rest), Paint must align tightly with the static Lucide SVG at 14 DIP.
			staticImg := renderIconImage(t, 14, func(p *ui.Painter, r ui.Rect) {
				p.Icon(svg, r, ink)
			})
			restImg := renderIconImage(t, 14, func(p *ui.Painter, r ui.Rect) {
				anim.Paint(p, r, ink, 0, false)
			})
			_, maxDelta, meanDelta := pixelDiffStats(staticImg, restImg)
			if meanDelta > 12.0 || maxDelta > 48 {
				t.Errorf("%s at 14 DIP rest differs too much from static SVG: mean=%.2f maxDelta=%d", name, meanDelta, maxDelta)
			}

			// 2. Mid-cycle frames must visibly animate (differ from rest).
			anyMoved := false
			for _, phase := range []float32{0.25, 0.45, 0.50} {
				midImg := renderIconImage(t, 14, func(p *ui.Painter, r ui.Rect) {
					anim.Paint(p, r, ink, phase, false)
				})
				diffPx, diffMax, _ := pixelDiffStats(restImg, midImg)
				if diffPx >= 4 && diffMax >= 25 {
					anyMoved = true
					break
				}
			}
			if !anyMoved {
				t.Errorf("%s showed no visible motion across mid-cycle phases at 14 DIP", name)
			}

			// 3. Hover curve must visibly animate at mid-pulse.
			hoverMid := renderIconImage(t, 14, func(p *ui.Painter, r ui.Rect) {
				anim.Paint(p, r, ink, 0.45, true)
			})
			if diffPx, _, _ := pixelDiffStats(restImg, hoverMid); diffPx == 0 {
				t.Errorf("%s hover frame at phase 0.45 was identical to rest", name)
			}

			// 4. PaintSettle must start seamlessly at fromPhase (progress=0) and
			// land identically on rest (progress=1).
			fromPhase := float32(0.25)
			if anim.SettleDuration(fromPhase) <= 0 {
				t.Errorf("%s SettleDuration(0.25) <= 0", name)
			}
			if anim.SettleDuration(0) != 0 {
				t.Errorf("%s SettleDuration(0) = %v, want 0", name, anim.SettleDuration(0))
			}
			fromImg := renderIconImage(t, 14, func(p *ui.Painter, r ui.Rect) {
				anim.Paint(p, r, ink, fromPhase, false)
			})
			settleStart := renderIconImage(t, 14, func(p *ui.Painter, r ui.Rect) {
				anim.PaintSettle(p, r, ink, fromPhase, 0)
			})
			if !bytes.Equal(fromImg.Pix, settleStart.Pix) {
				t.Errorf("%s PaintSettle(progress=0) did not match Paint(fromPhase) seamlessly", name)
			}
			settleEnd := renderIconImage(t, 14, func(p *ui.Painter, r ui.Rect) {
				anim.PaintSettle(p, r, ink, fromPhase, 1)
			})
			if !bytes.Equal(restImg.Pix, settleEnd.Pix) {
				t.Errorf("%s PaintSettle(progress=1) did not return identically to rest", name)
			}
		})
	}
}

func TestAnimatedConcurrentLookupSafe(t *testing.T) {
	names := icons.AnimatedNames()
	svgs := make([]*ui.SVG, len(names))
	for i, name := range names {
		svgs[i] = icons.Must(name)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i, name := range names {
				a1, ok1 := icons.AnimatedByName(name)
				a2, ok2 := icons.AnimatedFor(svgs[i])
				if !ok1 || !ok2 || a1 != a2 {
					t.Errorf("concurrent lookup mismatch for %q", name)
				}
			}
		}()
	}
	wg.Wait()
	if !slices.Contains(names, "layers") || !slices.Contains(names, "terminal") {
		t.Fatalf("missing core animated recipes in %v", names)
	}
}

func TestSpinSettleVelocityContinuityAndRestBoundaries(t *testing.T) {
	ink := s.RGB(0x2B, 0x6C, 0xB0)
	for _, name := range []string{"rotate-cw", "refresh-cw"} {
		t.Run(name, func(t *testing.T) {
			anim, ok := icons.AnimatedByName(name)
			if !ok {
				t.Fatalf("missing spin recipe %q", name)
			}
			period := anim.LoopPeriod()
			if period <= 0 {
				t.Fatalf("%s invalid loop period %v", name, period)
			}

			// Genuine rest phases skip settle; 0.02 and 0.98 must NOT skip settle.
			for _, restPhase := range []float32{0, 1, 0.0001, 0.9999} {
				if dur := anim.SettleDuration(restPhase); dur != 0 {
					t.Errorf("%s SettleDuration(%v) = %v, want 0", name, restPhase, dur)
				}
			}
			for _, fromPhase := range []float32{0.02, 0.42, 0.75, 0.98} {
				dur := anim.SettleDuration(fromPhase)
				if dur <= 0 {
					t.Fatalf("%s SettleDuration(%v) = %v, want > 0", name, fromPhase, dur)
				}
				fromImg := renderIconImage(t, 48, func(p *ui.Painter, r ui.Rect) {
					anim.Paint(p, r, ink, fromPhase, false)
				})
				settleStart := renderIconImage(t, 48, func(p *ui.Painter, r ui.Rect) {
					anim.PaintSettle(p, r, ink, fromPhase, 0)
				})
				if !bytes.Equal(fromImg.Pix, settleStart.Pix) {
					t.Errorf("%s fromPhase=%v: PaintSettle(0) != Paint(fromPhase)", name, fromPhase)
				}
				restImg := renderIconImage(t, 48, func(p *ui.Painter, r ui.Rect) {
					anim.Paint(p, r, ink, 0, false)
				})
				settleEnd := renderIconImage(t, 48, func(p *ui.Painter, r ui.Rect) {
					anim.PaintSettle(p, r, ink, fromPhase, 1)
				})
				if !bytes.Equal(restImg.Pix, settleEnd.Pix) {
					t.Errorf("%s fromPhase=%v: PaintSettle(1) != Paint(0)", name, fromPhase)
				}

				// Velocity continuity at t=0.
				dt := min(12*time.Millisecond, dur/3)
				if dt > 0 {
					runNext := renderIconImage(t, 48, func(p *ui.Painter, r ui.Rect) {
						anim.Paint(p, r, ink, fromPhase+float32(dt)/float32(period), false)
					})
					settleNext := renderIconImage(t, 48, func(p *ui.Painter, r ui.Rect) {
						anim.PaintSettle(p, r, ink, fromPhase, float32(dt)/float32(dur))
					})
					_, _, meanDelta := pixelDiffStats(runNext, settleNext)
					if meanDelta > 4.0 {
						t.Errorf("%s fromPhase=%v: initial settle velocity diverged from loop (12ms step meanDelta=%.2f > 4.0)", name, fromPhase, meanDelta)
					}
				}
			}
		})
	}
}

func TestTranslucentTerminalCaret(t *testing.T) {
	anim, _ := icons.AnimatedByName("terminal")
	render := func(alpha float32) int {
		img := renderIconImage(t, 48, func(p *ui.Painter, r ui.Rect) {
			anim.Paint(p, r, s.RGB(255, 255, 255).Alpha(alpha), .25, false)
		})
		return int(img.RGBAAt(32, 38).R) - 18
	}
	full, half := render(1), render(.5)
	if full < 20 || absInt(2*half-full) > 3 {
		t.Fatalf("caret intensities = %d and %d", full, half)
	}
}

func TestToolIconMotionBoundaries(t *testing.T) {
	ink := s.RGB(235, 240, 248)
	for _, name := range []string{"terminal", "search", "file-text", "file-pen-line", "layers", "plug", "globe"} {
		t.Run(name, func(t *testing.T) {
			anim, ok := icons.AnimatedByName(name)
			if !ok {
				t.Fatalf("missing recipe %q", name)
			}
			frame := func(phase float32, hover bool) []byte {
				return renderIconImage(t, 14, func(p *ui.Painter, r ui.Rect) {
					anim.Paint(p, r, ink, phase, hover)
				}).Pix
			}
			rest := frame(0, false)
			for _, phase := range []float32{.42, .7, .99} {
				if !bytes.Equal(rest, frame(phase, false)) || anim.SettleDuration(phase) != 0 {
					t.Errorf("running phase %g should be at rest without settling", phase)
				}
			}
			if bytes.Equal(rest, frame(.65, true)) {
				t.Error("hover ended early during the action")
			}
			for _, hover := range []bool{false, true} {
				if !bytes.Equal(rest, frame(1, hover)) || !bytes.Equal(rest, frame(0, hover)) {
					t.Errorf("hover=%t: motion endpoints differ from rest", hover)
				}
			}
			for _, phase := range []float32{.09, .18, .31, .63, .89} {
				start := frame(phase, false)
				settle := func(progress float32) []byte {
					return renderIconImage(t, 14, func(p *ui.Painter, r ui.Rect) {
						anim.PaintSettle(p, r, ink, phase, progress)
					}).Pix
				}
				if !bytes.Equal(start, settle(0)) || !bytes.Equal(rest, settle(1)) {
					t.Errorf("settle from phase %g did not match its endpoints", phase)
				}
			}
		})
	}
}
