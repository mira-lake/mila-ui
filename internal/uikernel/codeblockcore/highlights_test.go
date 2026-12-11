package codeblockcore

import (
	"image/color"
	"math"
	"testing"
	"time"
)

func TestLocatePulseLifecycleAndEdgeCases(t *testing.T) {
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	timing := PulseTiming{
		Hold:        320 * time.Millisecond,
		Fade:        900 * time.Millisecond,
		ReducedHold: 900 * time.Millisecond,
		ReducedFade: 320 * time.Millisecond,
	}

	// Idle pulse.
	var p LocatePulse
	if p.Active() {
		t.Fatal("zero LocatePulse should not be active")
	}
	if step := p.Advance(t0, 10, false, false, timing); step != (PulseStep{Line: -1}) {
		t.Fatalf("idle Advance = %+v", step)
	}
	// Shift on inactive is a no-op.
	p.Shift(5, 10)
	if p.Active() {
		t.Fatal("Shift activated idle pulse")
	}

	// Negative Trigger clamps to 0.
	p.Trigger(-5)
	if !p.Active() {
		t.Fatal("Trigger should activate pulse")
	}
	step := p.Advance(t0, 10, false, false, timing)
	if step.Line != 0 || step.Strength != 1.0 || step.WakeAfter != timing.Hold || step.NeedsFrame {
		t.Fatalf("initial hold step = %+v", step)
	}

	// Non-monotonic backward clock clamps elapsed to 0.
	step = p.Advance(t0.Add(-5*time.Second), 10, false, false, timing)
	if step.Line != 0 || step.Strength != 1.0 || step.WakeAfter != timing.Hold || step.NeedsFrame {
		t.Fatalf("backward clock step = %+v", step)
	}

	// Mid hold.
	step = p.Advance(t0.Add(100*time.Millisecond), 10, false, false, timing)
	if step.Strength != 1.0 || step.WakeAfter != 220*time.Millisecond || step.NeedsFrame {
		t.Fatalf("mid hold step = %+v", step)
	}

	// Fade phase (quadratic easing: rem*rem).
	step = p.Advance(t0.Add(timing.Hold+timing.Fade/2), 10, false, false, timing)
	if step.Line != 0 || !step.NeedsFrame || step.WakeAfter != 0 || math.Abs(float64(step.Strength)-0.25) > 1e-5 {
		t.Fatalf("mid standard fade = %+v, want strength ~0.25", step)
	}

	// Settled after Hold + Fade.
	step = p.Advance(t0.Add(timing.Hold+timing.Fade), 10, false, false, timing)
	if step != (PulseStep{Line: -1}) || p.Active() {
		t.Fatalf("settled step = %+v, active=%t", step, p.Active())
	}

	// Reduced-motion hold and linear fade (peak 0.65).
	p.Trigger(4)
	step = p.Advance(t0, 10, false, true, timing)
	if step.Line != 4 || step.Strength != 0.65 || step.WakeAfter != timing.ReducedHold {
		t.Fatalf("reduced hold = %+v", step)
	}
	step = p.Advance(t0.Add(timing.ReducedHold+timing.ReducedFade/2), 10, false, true, timing)
	if !step.NeedsFrame || math.Abs(float64(step.Strength)-0.325) > 1e-5 {
		t.Fatalf("reduced mid fade = %+v, want ~0.325", step)
	}

	// Shift positive, out-of-bounds, and overflow guards.
	p.Shift(3, 10)
	if step := p.Advance(t0, 10, false, true, timing); step.Line != 7 {
		t.Fatalf("shifted line = %d, want 7", step.Line)
	}
	p.Shift(math.MaxInt, 10)
	if p.Active() {
		t.Fatal("overflowing Shift did not clear pulse")
	}
	p.Trigger(8)
	p.Shift(0, 5)
	if p.Active() {
		t.Fatal("Shift with shrunken lineCount did not clear pulse")
	}

	// Hidden clears pulse immediately.
	p.Trigger(2)
	if step := p.Advance(t0, 10, true, false, timing); step != (PulseStep{Line: -1}) || p.Active() {
		t.Fatalf("hidden Advance = %+v, active=%t", step, p.Active())
	}

	// Zero / negative fade finishes immediately after hold.
	p.Trigger(1)
	if step := p.Advance(t0, 10, false, false, PulseTiming{Hold: -10, Fade: -10}); step != (PulseStep{Line: -1}) || p.Active() {
		t.Fatalf("negative timing Advance = %+v, active=%t", step, p.Active())
	}
	// Overflowing Hold + Fade does not wrap int64.
	p.Trigger(1)
	step = p.Advance(t0, 10, false, false, PulseTiming{Hold: math.MaxInt64, Fade: math.MaxInt64})
	if step.Line != 1 || step.Strength != 1.0 || step.WakeAfter != math.MaxInt64 {
		t.Fatalf("max int64 timing Advance = %+v", step)
	}
}

func TestHighlightPaletteWashAndCache(t *testing.T) {
	defaults := SyntaxColors{
		Background:       rgb(0x16, 0x17, 0x1a),
		Text:             rgb(0xe6, 0xed, 0xf3),
		LineNumber:       rgb(0x9a, 0xa4, 0xb0),
		ActiveLineNumber: rgb(0xe6, 0xed, 0xf3),
		ActiveLine:       color.RGBA{0xff, 0xff, 0xff, 12},
	}
	defaults.Tokens[TokenKeyword] = rgb(0xff, 0x7b, 0x72)
	defaults.Tokens[TokenString] = rgb(0xa5, 0xd6, 0xff)

	custom := SyntaxColors{
		Background: color.RGBA{0x10, 0x12, 0x18, 0x80},
	}
	custom.Tokens[TokenKeyword] = rgb(0xff, 0xaa, 0x88)
	resolved := ResolveHighlightPalette(custom, defaults, rgb(0x00, 0x00, 0x00))
	if resolved.Background != Composite(custom.Background, rgb(0, 0, 0)) {
		t.Fatalf("resolved bg = %v", resolved.Background)
	}
	if resolved.Text != defaults.Text || resolved.LineNumber != defaults.LineNumber ||
		resolved.ActiveLineNumber != defaults.ActiveLineNumber || resolved.ActiveLine != defaults.ActiveLine {
		t.Fatal("zero fields did not inherit defaults")
	}
	if resolved.Tokens[TokenKeyword] != custom.Tokens[TokenKeyword] || resolved.Tokens[TokenString] != defaults.Tokens[TokenString] {
		t.Fatal("token inheritance mismatch")
	}

	// Zero custom background inherits defaults.Background before compositing on host.
	resolvedZeroBg := ResolveHighlightPalette(SyntaxColors{}, defaults, rgb(0xff, 0xff, 0xff))
	if resolvedZeroBg.Background != defaults.Background {
		t.Fatalf("zero custom bg = %v, want %v", resolvedZeroBg.Background, defaults.Background)
	}

	var cache HighlightCache
	cache.SyncPalette(nil) // nil safe
	cache.SyncPalette(&defaults)

	wash := color.RGBA{0x3b, 0x82, 0xf6, 120}
	gotWash := cache.ResolveStaticWash(wash)
	if gotWash.A != 255 || !washReadable(&defaults, gotWash) {
		t.Fatalf("ResolveStaticWash = %v (readable=%t)", gotWash, washReadable(&defaults, gotWash))
	}
	// Cached repeat returns identical value.
	if again := cache.ResolveStaticWash(wash); again != gotWash {
		t.Fatalf("cached ResolveStaticWash = %v, want %v", again, gotWash)
	}
	// Transparent wash returns transparent.
	if got := cache.ResolveStaticWash(color.RGBA{}); got != (color.RGBA{}) {
		t.Fatalf("transparent wash = %v", got)
	}

	// Locate pulse table matches downward capWash at every alpha and reuses buffer.
	pulseBase := rgb(0x3b, 0x82, 0xf6)
	fullPulse := cache.ResolvePulseColor(pulseBase, 120, defaults.Background, 1.0)
	if fullPulse != gotWash {
		t.Fatalf("ResolvePulseColor(1.0) = %v, want exact match with ResolveStaticWash %v", fullPulse, gotWash)
	}
	ptr := cache.locatePulse
	halfPulse := cache.ResolvePulseColor(pulseBase, 120, gotWash, 0.5)
	if cache.locatePulse != ptr {
		t.Fatal("ResolvePulseColor reallocated locatePulseTable on base change")
	}
	if halfPulse.A != 0 && !washReadable(&defaults, halfPulse) {
		t.Fatalf("halfPulse %v failed readability", halfPulse)
	}
	// Non-positive and NaN strengths return transparent.
	for _, s := range []float32{0, -0.5, float32(math.NaN())} {
		if got := cache.ResolvePulseColor(pulseBase, 120, defaults.Background, s); got != (color.RGBA{}) {
			t.Fatalf("ResolvePulseColor(%v) = %v, want zero", s, got)
		}
	}

	// Palette change invalidates cached wash.
	bright := defaults
	bright.Background = rgb(0xff, 0xff, 0xff)
	bright.Text = rgb(0x10, 0x10, 0x10)
	bright.LineNumber = rgb(0x40, 0x40, 0x40)
	bright.ActiveLineNumber = rgb(0x10, 0x10, 0x10)
	bright.Tokens[TokenKeyword] = rgb(0xa0, 0x10, 0x10)
	bright.Tokens[TokenString] = rgb(0x0a, 0x30, 0x69)
	cache.SyncPalette(&bright)
	if cache.locateValid {
		t.Fatal("SyncPalette did not invalidate locate cache")
	}
	if got := cache.ResolveStaticWash(wash); got == gotWash {
		t.Fatal("SyncPalette returned stale static wash")
	}
}

func TestHighlightRangesPolicyAndGutterStrips(t *testing.T) {
	if !UseGutterMarks(true, false, "mila", "", true) {
		t.Fatal("expected gutter marks on OLED Mila auto")
	}
	if UseGutterMarks(false, false, "mila", "", true) ||
		UseGutterMarks(true, true, "mila", "", true) ||
		UseGutterMarks(true, false, "classic", "", true) ||
		UseGutterMarks(true, false, "mila", "dark", true) ||
		UseGutterMarks(true, false, "mila", "light", true) ||
		UseGutterMarks(true, false, "mila", "", false) {
		t.Fatal("UseGutterMarks unexpectedly returned true")
	}

	// ClampLineRange & RangeContainsLine.
	for _, tc := range []struct {
		first, last, lines int
		zf, zl             int
		ok                 bool
	}{
		{1, 1, 5, 0, 0, true},
		{2, 99, 5, 1, 4, true},
		{0, 2, 5, 0, 0, false},
		{3, 2, 5, 0, 0, false},
		{6, 7, 5, 0, 0, false},
		{1, 2, 0, 0, 0, false},
		{1, math.MaxInt, 5, 0, 4, true},
	} {
		zf, zl, ok := ClampLineRange(tc.first, tc.last, tc.lines)
		if zf != tc.zf || zl != tc.zl || ok != tc.ok {
			t.Errorf("ClampLineRange(%d,%d,%d) = (%d,%d,%t), want (%d,%d,%t)",
				tc.first, tc.last, tc.lines, zf, zl, ok, tc.zf, tc.zl, tc.ok)
		}
	}
	if !RangeContainsLine(2, 4, 1) || !RangeContainsLine(2, 4, 3) || RangeContainsLine(2, 4, 0) ||
		RangeContainsLine(2, 4, 4) || RangeContainsLine(2, 4, -1) || RangeContainsLine(4, 2, 2) ||
		RangeContainsLine(1, math.MaxInt, math.MaxInt) {
		t.Fatal("RangeContainsLine mismatch")
	}
	if !RangeContainsLine(1, math.MaxInt, math.MaxInt-1) {
		t.Fatal("RangeContainsLine failed near MaxInt")
	}

	// ClampVisibleLines.
	if f, l, ok := ClampVisibleLines(-3, 20, 5); !ok || f != 0 || l != 4 {
		t.Fatalf("ClampVisibleLines(-3,20,5) = (%d,%d,%t)", f, l, ok)
	}
	if _, _, ok := ClampVisibleLines(5, 8, 5); ok {
		t.Fatal("ClampVisibleLines out of bounds returned ok")
	}
	if _, _, ok := ClampVisibleLines(0, 0, 0); ok {
		t.Fatal("ClampVisibleLines empty returned ok")
	}

	// GutterClipStrips.
	strips, n := GutterClipStrips(10, 20, 100, 40, 200, 20, 100, 30)
	if n != 1 || strips[0] != [2]float32{0, 100} {
		t.Fatalf("no-overlap strips = %v (%d)", strips, n)
	}
	strips, n = GutterClipStrips(10, 20, 100, 40, 20, 40, 80, 30)
	if n != 2 || strips[0] != [2]float32{0, 20} || strips[1] != [2]float32{50, 100} {
		t.Fatalf("mid-overlap strips = %v (%d)", strips, n)
	}
	strips, n = GutterClipStrips(10, 20, 100, 40, 20, 20, 80, 100)
	if n != 0 {
		t.Fatalf("full-cover strips = %v (%d), want 0", strips, n)
	}
	strips, n = GutterClipStrips(10, 20, 100, 40, 20, 20, 80, 40)
	if n != 1 || strips[0] != [2]float32{40, 100} {
		t.Fatalf("top-overlap strips = %v (%d)", strips, n)
	}
	strips, n = GutterClipStrips(10, 20, 100, 40, 20, 80, 80, 40)
	if n != 1 || strips[0] != [2]float32{0, 60} {
		t.Fatalf("bottom-overlap strips = %v (%d)", strips, n)
	}
	if _, n = GutterClipStrips(float32(math.NaN()), 0, 100, 40, 0, 0, 0, 0); n != 0 {
		t.Fatalf("NaN viewX returned %d strips", n)
	}
	if _, n = GutterClipStrips(0, 0, 0, 40, 0, 0, 0, 0); n != 0 {
		t.Fatalf("zero viewH returned %d strips", n)
	}
}
