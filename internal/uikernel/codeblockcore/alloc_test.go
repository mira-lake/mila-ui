package codeblockcore

import (
	"image/color"
	"strings"
	"testing"
	"time"
)

var (
	allocSinkRGBA   color.RGBA
	allocSinkBool   bool
	allocSinkInt    int
	allocSinkF32    float32
	allocSinkF64    float64
	allocSinkStr    string
	allocSinkStyle  Style
	allocSinkStep   PulseStep
	allocSinkStrips [2][2]float32
	allocSinkSyntax SyntaxColors
	allocSinkFace   Face
)

func TestSteadyStateZeroAllocations(t *testing.T) {
	t.Run("SyntaxAndColorResolution", func(t *testing.T) {
		base := SyntaxColors{
			Background:       rgb(0x1a, 0x1b, 0x26),
			Text:             rgb(0xc0, 0xca, 0xf5),
			LineNumber:       rgb(0x56, 0x5f, 0x89),
			ActiveLineNumber: rgb(0xc0, 0xca, 0xf5),
			ActiveLine:       color.RGBA{0xff, 0xff, 0xff, 12},
			Cursor:           rgb(0x7a, 0xa2, 0xf7),
		}
		allocs := testing.AllocsPerRun(100, func() {
			styles := BuiltInStyles()
			s := ResolveStyleForPreset("", "midnight-slate")
			dark := ResolveDark(false, "", color.RGBA{0, 0, 0, 0xcc}, whiteInk)
			var face Face
			face.Danger, face.Warning, face.Success = rgb(0xc0, 0x30, 0x30), rgb(0xb0, 0x80, 0x20), rgb(0x20, 0x90, 0x40)
			ok := ApplyNamedFace(&face, s, dark)
			ApplyHighContrastFace(&face)
			syn := base
			ResolveSyntaxColors(&syn, s, dark, false, face.Text, face.TextMuted, face.Focus)
			hunk := DeriveDiffHunkInk(rgb(0x60, 0x90, 0xff), syn.ActiveLine, syn.Background, syn.Text)
			gutter := GutterNumberInk(syn.LineNumber, syn.Text, syn.Background)

			allocSinkStyle = styles[0]
			allocSinkBool = ok && dark
			allocSinkFace = face
			allocSinkSyntax = syn
			allocSinkRGBA = Composite(hunk, gutter)
		})
		if allocs != 0 {
			t.Fatalf("syntax/color hot path allocs = %v, want 0", allocs)
		}
	})

	t.Run("HighlightsAndLocatePulse", func(t *testing.T) {
		syn := SyntaxColors{
			Background:       rgb(0x0d, 0x11, 0x17),
			Text:             rgb(0xe6, 0xed, 0xf3),
			LineNumber:       rgb(0x8b, 0x94, 0x9e),
			ActiveLineNumber: rgb(0xe6, 0xed, 0xf3),
			ActiveLine:       color.RGBA{0xff, 0xff, 0xff, 12},
			Cursor:           rgb(0x2f, 0x81, 0xf7),
		}
		ResolveSyntaxColors(&syn, "github", true, false, rgb(0xe6, 0xed, 0xf3), rgb(0x7d, 0x85, 0x90), rgb(0x2f, 0x81, 0xf7))

		var cache HighlightCache
		cache.SyncPalette(&syn)
		shade := color.RGBA{0x2f, 0x81, 0xf7, 72}
		pulseBase := rgb(0x2f, 0x81, 0xf7)
		// Warm the lazy locate pulse table once.
		_ = cache.ResolveStaticWash(shade)
		_ = cache.ResolvePulseColor(pulseBase, 72, syn.Background, 0.8)

		t0 := time.Date(2026, 6, 1, 9, 0, 0, 0, time.UTC)
		timing := PulseTiming{
			Hold:        320 * time.Millisecond,
			Fade:        900 * time.Millisecond,
			ReducedHold: 900 * time.Millisecond,
			ReducedFade: 320 * time.Millisecond,
		}
		var pulse LocatePulse
		stepIdx := 0
		allocs := testing.AllocsPerRun(100, func() {
			stepIdx++
			if !pulse.Active() {
				pulse.Trigger(10)
			}
			now := t0.Add(time.Duration(stepIdx%10) * 100 * time.Millisecond)
			step := pulse.Advance(now, 100, false, false, timing)
			cache.SyncPalette(&syn)
			sw := cache.ResolveStaticWash(shade)
			base := syn.Background
			if stepIdx%2 == 0 {
				// Alternate base to verify locatePulseTable rebuilds in place with 0 allocs.
				base = sw
			}
			pc := cache.ResolvePulseColor(pulseBase, 72, base, step.Strength)
			zf, zl, ok := ClampLineRange(5, 20, 100)
			in := RangeContainsLine(5, 20, 10)
			fv, lv, vok := ClampVisibleLines(0, 40, 100)
			strips, sc := GutterClipStrips(0, 0, 240, 40, 10, 12, 200, 36)

			allocSinkStep = step
			allocSinkRGBA = pc
			allocSinkInt = zf + zl + fv + lv + sc
			allocSinkBool = ok && in && vok
			allocSinkStrips = strips
		})
		if allocs != 0 {
			t.Fatalf("highlight/pulse hot path allocs = %v, want 0", allocs)
		}
	})

	t.Run("SourceIndexAndLayout", func(t *testing.T) {
		src := strings.Repeat("const v = 1;\r\n", 128)
		breaks, meta := ScanSource(nil, src, 0)
		allocs := testing.AllocsPerRun(100, func() {
			kind := ClassifySourceUpdate(true, src, src, 0)
			pref := RestoredPrefix(src, src)
			var m SourceMeta
			breaks, m = ScanSource(breaks, src, 0)
			add, ok := AppendLFInfo(true, true, "tail\n")
			raw := RawOffset(len(src), breaks, 100)
			view := ViewOffset(len(src), breaks, raw)
			trail := HasTrailingEmptyLine(src, m.Lines)
			h, lim, auto := ViewportHeight(0, 320, 13, 1.5, m.Lines, true, 400)
			fh := ExpandHeightForFind(h, lim)
			idx := ClampLineIndex(50, m.Lines)
			uy := UpperThirdScrollY(300, 2000, 240)
			ey := EndScrollY(2000, 240)
			end := AtEnd(true, 2000, 240, 1760)
			lbl := CompactToolLabel("Wrap", false, "sample.go")
			suf := CompactToolSuffix(false, "sample.go")

			allocSinkInt = int(kind) + add + raw + view + idx + meta.Lines
			allocSinkBool = ok && trail && auto && end
			allocSinkF32 = fh
			allocSinkF64 = uy + ey
			allocSinkStr = pref + lbl + suf
		})
		if allocs != 0 {
			t.Fatalf("source/layout hot path allocs = %v, want 0", allocs)
		}
	})
}

func BenchmarkResolveSyntaxColors(b *testing.B) {
	base := SyntaxColors{
		Background:       rgb(0x1a, 0x1b, 0x26),
		Text:             rgb(0xc0, 0xca, 0xf5),
		LineNumber:       rgb(0x56, 0x5f, 0x89),
		ActiveLineNumber: rgb(0xc0, 0xca, 0xf5),
		ActiveLine:       color.RGBA{0xff, 0xff, 0xff, 12},
		Cursor:           rgb(0x7a, 0xa2, 0xf7),
	}
	b.ReportAllocs()
	for b.Loop() {
		syn := base
		ResolveSyntaxColors(&syn, "tokyo-night", true, false, rgb(0xc0, 0xca, 0xf5), rgb(0xa9, 0xb1, 0xd6), rgb(0x7a, 0xa2, 0xf7))
		allocSinkSyntax = syn
	}
}

func BenchmarkHighlightCacheSteadyPulse(b *testing.B) {
	syn := SyntaxColors{
		Background:       rgb(0x0d, 0x11, 0x17),
		Text:             rgb(0xe6, 0xed, 0xf3),
		LineNumber:       rgb(0x8b, 0x94, 0x9e),
		ActiveLineNumber: rgb(0xe6, 0xed, 0xf3),
		ActiveLine:       color.RGBA{0xff, 0xff, 0xff, 12},
	}
	ResolveSyntaxColors(&syn, "github", true, false, rgb(0xe6, 0xed, 0xf3), rgb(0x7d, 0x85, 0x90), rgb(0x2f, 0x81, 0xf7))
	var cache HighlightCache
	cache.SyncPalette(&syn)
	shade := color.RGBA{0x2f, 0x81, 0xf7, 72}
	pulseBase := rgb(0x2f, 0x81, 0xf7)
	_ = cache.ResolveStaticWash(shade)
	_ = cache.ResolvePulseColor(pulseBase, 72, syn.Background, 0.75)

	b.ReportAllocs()
	for b.Loop() {
		cache.SyncPalette(&syn)
		allocSinkRGBA = cache.ResolvePulseColor(pulseBase, 72, syn.Background, 0.5)
	}
}

func BenchmarkOffsetMapping(b *testing.B) {
	src := strings.Repeat("const value = 42;\r\n", 1024)
	breaks, _ := ScanSource(nil, src, 0)
	b.ReportAllocs()
	for b.Loop() {
		v := ViewOffset(len(src), breaks, 12345)
		allocSinkInt = RawOffset(len(src), breaks, v)
	}
}
