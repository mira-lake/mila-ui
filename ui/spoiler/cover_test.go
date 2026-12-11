package spoiler

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPixelEmitCullsToVisibleViewport(t *testing.T) {
	// paintPixel delegates directly to emitPixel, so counting emitted cells here
	// verifies the actual clipping loop rather than a parallel helper.
	clip := ui.Rect{X: 0, Y: 0, W: 260, H: 120}

	for _, rtl := range []bool{false, true} {
		f := coverFrame{
			variant:   Pixel,
			ink:       s.RGB(20, 20, 20),
			secondary: s.RGB(90, 90, 90),
			rtl:       rtl,
			hovered:   true,
		}
		counts := make([]int, 0, 3)
		for _, height := range []float32{420, 2000, 9000} {
			full := ui.Rect{X: 0, Y: 0, W: 1400, H: height}
			lines := coverLines(full)
			origin, _ := f.wave(full)
			cells := 0
			hovers := 0
			f.emitPixel(full, clip, lines, origin, 0, 1.25,
				func(band ui.Rect, _ s.Color) { hovers++ },
				func(cell ui.Rect, _ s.Color) {
					cells++
					if cell.X+cell.W <= clip.X || cell.X >= clip.X+clip.W ||
						cell.Y+cell.H <= clip.Y || cell.Y >= clip.Y+clip.H {
						t.Fatalf("rtl=%t height=%v: emitted offscreen cell %+v outside %+v", rtl, height, cell, clip)
					}
				},
			)
			if cells < 100 || cells > 1500 {
				t.Fatalf("rtl=%t height=%v: visible cell count = %d, want in [100, 1500]", rtl, height, cells)
			}
			if hovers == 0 || hovers > 8 {
				t.Fatalf("rtl=%t height=%v: hover band count = %d, want in [1, 8]", rtl, height, hovers)
			}
			counts = append(counts, cells)
		}
		if counts[0] != counts[1] || counts[1] != counts[2] {
			t.Fatalf("rtl=%t: visible cell count grew with document height: %v", rtl, counts)
		}

		// Clipped completely offscreen emits zero cells and zero hover bands.
		full := ui.Rect{X: 0, Y: 0, W: 1400, H: 9000}
		origin, _ := f.wave(full)
		offscreen := 0
		f.emitPixel(full, ui.Rect{X: 2000, Y: 0, W: 260, H: 120}, coverLines(full), origin, 0, 1.25,
			func(ui.Rect, s.Color) { offscreen++ },
			func(ui.Rect, s.Color) { offscreen++ },
		)
		if offscreen != 0 {
			t.Fatalf("rtl=%t: offscreen emit count = %d, want 0", rtl, offscreen)
		}
	}
}

func TestVeilAndFrostEmitCullToVisibleViewportAndPreservePhase(t *testing.T) {
	// Fixed scrolled viewport near the middle of a growing document.
	clip := ui.Rect{X: 0, Y: 400, W: 240, H: 120}

	for _, rtl := range []bool{false, true} {
		f := coverFrame{
			variant:   Veil,
			ink:       s.RGB(20, 20, 20),
			secondary: s.RGB(90, 90, 90),
			surface:   s.RGB(220, 220, 220),
			rtl:       rtl,
		}

		var veilCounts, frostCounts []int
		for _, height := range []float32{800, 4000, 20000} {
			full := ui.Rect{X: 0, Y: 0, W: 240, H: height}
			lines := coverLines(full)
			origin, far := f.wave(full)

			veils := 0
			f.emitVeil(full, clip, lines, origin, far, 0.25, 1.7, func(d veilBandDraw) {
				veils++
				if d.band.Y+d.band.H+veilBandMargin <= clip.Y || d.band.Y-veilBandMargin >= clip.Y+clip.H {
					t.Fatalf("rtl=%t height=%v: emitted offscreen veil band %d (%+v)", rtl, height, d.line, d.band)
				}
			})
			frosts := 0
			f.emitFrost(full, clip, lines, origin, far, 0.25, 1.7, func(d frostBandDraw) {
				frosts++
				if d.band.Y+d.band.H+frostBlurMargin <= clip.Y || d.band.Y-frostBlurMargin >= clip.Y+clip.H {
					t.Fatalf("rtl=%t height=%v: emitted offscreen frost band %d (%+v)", rtl, height, d.line, d.band)
				}
			})
			if veils == 0 || veils > 8 {
				t.Fatalf("rtl=%t height=%v: veil band count = %d, want in [1, 8]", rtl, height, veils)
			}
			if frosts < veils || frosts > 12 {
				t.Fatalf("rtl=%t height=%v: frost band count = %d, want in [%d, 12]", rtl, height, frosts, veils)
			}
			veilCounts = append(veilCounts, veils)
			frostCounts = append(frostCounts, frosts)
		}
		if veilCounts[0] != veilCounts[1] || veilCounts[1] != veilCounts[2] {
			t.Fatalf("rtl=%t: veil band count grew with document height: %v", rtl, veilCounts)
		}
		if frostCounts[0] != frostCounts[1] || frostCounts[1] != frostCounts[2] {
			t.Fatalf("rtl=%t: frost band count grew with document height: %v", rtl, frostCounts)
		}

		// Verify original line indices keep identical band geometry, wave fade,
		// and frost blob noise phase compared against an unclipped full pass.
		doc := ui.Rect{X: 0, Y: 0, W: 240, H: 1200}
		lines := coverLines(doc)
		origin, far := f.wave(doc)
		fullVeil := map[int]veilBandDraw{}
		f.emitVeil(doc, doc, lines, origin, far, 0.3, 2.1, func(d veilBandDraw) {
			fullVeil[d.line] = d
		})
		f.emitVeil(doc, clip, lines, origin, far, 0.3, 2.1, func(d veilBandDraw) {
			if want, ok := fullVeil[d.line]; !ok || d != want {
				t.Fatalf("rtl=%t: clipped veil band %d = %+v, want %+v", rtl, d.line, d, want)
			}
		})

		fullFrost := map[int]frostBandDraw{}
		f.emitFrost(doc, doc, lines, origin, far, 0.3, 2.1, func(d frostBandDraw) {
			fullFrost[d.line] = d
		})
		f.emitFrost(doc, clip, lines, origin, far, 0.3, 2.1, func(d frostBandDraw) {
			if want, ok := fullFrost[d.line]; !ok || d != want {
				t.Fatalf("rtl=%t: clipped frost band %d = %+v, want %+v", rtl, d.line, d, want)
			}
		})

		// Disjoint clip emits zero bands.
		offscreen := 0
		disjoint := ui.Rect{X: 0, Y: 5000, W: 240, H: 120}
		f.emitVeil(doc, disjoint, lines, origin, far, 0, 0, func(veilBandDraw) { offscreen++ })
		f.emitFrost(doc, disjoint, lines, origin, far, 0, 0, func(frostBandDraw) { offscreen++ })
		if offscreen != 0 {
			t.Fatalf("rtl=%t: offscreen veil/frost emit count = %d, want 0", rtl, offscreen)
		}
	}
}

func TestCoverMathGuardsNonFiniteInputs(t *testing.T) {
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	f := coverFrame{
		variant:     Grain,
		origin:      ui.Point{X: nan, Y: inf},
		pointer:     ui.Point{X: inf, Y: nan},
		fromPointer: true,
	}
	origin, far := f.wave(ui.Rect{X: 10, Y: 20, W: 200, H: 28})
	if !finite32(origin.X) || !finite32(origin.Y) || !finite32(far) || far < 1 {
		t.Fatalf("wave returned non-finite geometry: origin=%+v far=%v", origin, far)
	}
	if got := coverLines(ui.Rect{W: 100, H: nan}); got != 1 {
		t.Fatalf("coverLines(NaN) = %d, want 1", got)
	}
	if got := textFocusProgress(Veil, nan); got != 0 {
		t.Fatalf("textFocusProgress(NaN) = %v, want 0", got)
	}
	if got := normalizeVariant(Variant(99)); got != Grain {
		t.Fatalf("normalizeVariant(99) = %v, want Grain", got)
	}
}

func TestSameNativeThemeHandlesBuildAdjustmentsAndInactiveDimming(t *testing.T) {
	light := ui.LightTheme()
	dark := ui.DarkTheme()
	tokLight := nativeTokensFor(light, ui.Preferences{})
	if !sameNativeTheme(tokLight.Native, light, true) {
		t.Fatal("TokensPtrFor(light).Native should match light theme when active")
	}
	if sameNativeTheme(tokLight.Native, dark, true) {
		t.Fatal("light tokens should diverge from dark theme")
	}
	dimmedLight := *light
	dimmedLight.Accent = light.InactiveAccent
	dimmedLight.AccentHover = light.InactiveAccent
	dimmedLight.AccentPressed = light.InactiveAccent
	if !sameNativeTheme(tokLight.Native, &dimmedLight, false) {
		t.Fatal("inactive dimmed light theme should still match light tokens")
	}
	if sameNativeTheme(tokLight.Native, dark, false) {
		t.Fatal("light tokens should still diverge from dark theme when window is inactive")
	}
}
