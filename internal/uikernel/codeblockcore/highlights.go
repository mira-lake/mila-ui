package codeblockcore

import (
	"image/color"
	"math"
	"sort"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// PulseTiming supplies the standard and reduced-motion phase durations for
// transient line-arrival emphasis. Callers pass UI theme/component durations so
// the kernel holds no wall-clock timing constants.
type PulseTiming struct {
	Hold        time.Duration
	Fade        time.Duration
	ReducedHold time.Duration
	ReducedFade time.Duration
}

// PulseStep reports one evaluated locate-pulse frame.
type PulseStep struct {
	// Line is the 0-based active line index, or -1 when inactive.
	Line int
	// Strength is the pulse opacity multiplier in [0, 1].
	Strength float32
	// WakeAfter is positive during the hold phase, telling the host when to
	// wake for fade onset.
	WakeAfter time.Duration
	// NeedsFrame is true during the fade phase when continuous frames are needed.
	NeedsFrame bool
}

// LocatePulse tracks transient line-arrival emphasis triggered by ScrollTo.
type LocatePulse struct {
	line    int
	active  bool
	pending bool
	started time.Time
}

// Active reports whether a locate pulse is currently armed or running.
func (p *LocatePulse) Active() bool { return p.active }

// Trigger arms a fresh locate pulse on the 0-based line index.
func (p *LocatePulse) Trigger(lineIdx int) {
	if lineIdx < 0 {
		lineIdx = 0
	}
	p.line = lineIdx
	p.active = true
	p.pending = true
	p.started = time.Time{}
}

// Clear stops any active locate pulse.
func (p *LocatePulse) Clear() {
	p.active = false
	p.pending = false
	p.started = time.Time{}
}

// Shift adjusts an active pulse line after leading lines are prepended and
// clears the pulse if it falls outside [0, lineCount).
func (p *LocatePulse) Shift(delta, lineCount int) {
	if !p.active {
		return
	}
	if delta > 0 && p.line >= 0 {
		if p.line > math.MaxInt-delta {
			p.Clear()
			return
		}
		p.line += delta
	}
	if lineCount <= 0 || p.line < 0 || p.line >= lineCount {
		p.Clear()
	}
}

// Advance evaluates the locate pulse at now under the supplied durations and
// reduced-motion policy. Non-monotonic clocks clamp elapsed time to zero.
func (p *LocatePulse) Advance(now time.Time, lineCount int, hidden, reduced bool, timing PulseTiming) PulseStep {
	if !p.active {
		return PulseStep{Line: -1}
	}
	if hidden || lineCount <= 0 || p.line < 0 || p.line >= lineCount {
		p.Clear()
		return PulseStep{Line: -1}
	}
	if p.pending {
		p.pending = false
		p.started = now
	}
	elapsed := now.Sub(p.started)
	if elapsed < 0 {
		elapsed = 0
	}
	hold := max(time.Duration(0), timing.Hold)
	fade := max(time.Duration(0), timing.Fade)
	peak := float32(1.0)
	if reduced {
		hold = max(time.Duration(0), timing.ReducedHold)
		fade = max(time.Duration(0), timing.ReducedFade)
		peak = 0.65
	}
	if elapsed < hold {
		return PulseStep{Line: p.line, Strength: peak, WakeAfter: hold - elapsed}
	}
	afterHold := elapsed - hold
	if fade <= 0 || afterHold >= fade {
		p.Clear()
		return PulseStep{Line: -1}
	}
	u := float32(afterHold) / float32(fade)
	rem := max(float32(0), min(float32(1), 1-u))
	strength := peak * rem * rem
	if reduced {
		strength = peak * rem
	}
	return PulseStep{Line: p.line, Strength: strength, NeedsFrame: true}
}

// UseGutterMarks reports whether static line highlights should paint gutter
// marks instead of row washes (flat resting Mila surfaces without explicit
// light/dark overrides or custom themes).
func UseGutterMarks(hasHighlights, hasCustomTheme bool, style Style, mode ColorMode, flatResting bool) bool {
	return hasHighlights && !hasCustomTheme && style == styleMila &&
		mode != colorDark && mode != colorLight && flatResting
}

// ClampLineRange converts a 1-based inclusive range into a 0-based inclusive
// range clamped to [0, lineCount-1]. Invalid or out-of-bounds ranges return ok=false.
func ClampLineRange(first, last, lineCount int) (zeroFirst, zeroLast int, ok bool) {
	if lineCount <= 0 || first <= 0 || last < first || first > lineCount {
		return 0, 0, false
	}
	return first - 1, min(last, lineCount) - 1, true
}

type lineSpanList [][2]int

func (s lineSpanList) Len() int { return len(s) }
func (s lineSpanList) Less(i, j int) bool {
	return s[i][0] < s[j][0] || (s[i][0] == s[j][0] && s[i][1] < s[j][1])
}
func (s lineSpanList) Swap(i, j int) { s[i], s[j] = s[j], s[i] }

// MergeLineSpans sorts 0-based inclusive line spans in place and coalesces
// overlapping or adjacent intervals into canonical disjoint spans.
func MergeLineSpans(spans [][2]int) [][2]int {
	if len(spans) <= 1 {
		return spans
	}
	canonical := true
	for i := 1; i < len(spans); i++ {
		if spans[i][0] <= spans[i-1][1]+1 {
			canonical = false
			break
		}
	}
	if canonical {
		return spans
	}
	sort.Sort(lineSpanList(spans))
	out := spans[:1]
	for _, sp := range spans[1:] {
		last := &out[len(out)-1]
		if sp[0] <= last[1]+1 {
			if sp[1] > last[1] {
				last[1] = sp[1]
			}
			continue
		}
		out = append(out, sp)
	}
	return out
}

// SpanListContains reports whether 0-based lineIdx falls inside any span in the
// sorted disjoint slice merged, using binary search.
func SpanListContains(merged [][2]int, lineIdx int) bool {
	if lineIdx < 0 || len(merged) == 0 {
		return false
	}
	lo, hi := 0, len(merged)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if merged[mid][1] < lineIdx {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo < len(merged) && merged[lo][0] <= lineIdx
}

// ClampVisibleLines clamps a visible line interval to [0, lineCount-1].
func ClampVisibleLines(firstVis, lastVis, lineCount int) (first, last int, ok bool) {
	if lineCount <= 0 {
		return 0, -1, false
	}
	if firstVis < 0 {
		firstVis = 0
	}
	if lastVis >= lineCount {
		lastVis = lineCount - 1
	}
	if firstVis > lastVis {
		return firstVis, lastVis, false
	}
	return firstVis, lastVis, true
}

// GutterClipStrips splits the vertical gutter height [0, viewH] around an
// overlapping floating panel rectangle in view-local coordinates, returning up
// to two disjoint [top, bottom] strips without allocation.
func GutterClipStrips(viewX, viewY, viewH, clipW, panelX, panelY, panelW, panelH float32) (strips [2][2]float32, count int) {
	if !kernelbase.IsFinite32(viewX) || !kernelbase.IsFinite32(viewY) || !kernelbase.IsFinite32(viewH) || !kernelbase.IsFinite32(clipW) || viewH <= 0 || clipW <= 0 {
		return strips, 0
	}
	panelOverlap := kernelbase.IsFinite32(panelX) && kernelbase.IsFinite32(panelY) && kernelbase.IsFinite32(panelW) && kernelbase.IsFinite32(panelH) &&
		panelW > 0 && panelH > 0 && panelX < viewX+clipW && panelX+panelW > viewX
	if !panelOverlap {
		strips[0] = [2]float32{0, viewH}
		return strips, 1
	}
	panelTop := max(float32(0), min(viewH, panelY-viewY))
	panelBottom := max(float32(0), min(viewH, panelY+panelH-viewY))
	if panelBottom < panelTop {
		strips[0] = [2]float32{0, viewH}
		return strips, 1
	}
	if panelTop > 0 {
		strips[count] = [2]float32{0, panelTop}
		count++
	}
	if panelBottom < viewH {
		strips[count] = [2]float32{panelBottom, viewH}
		count++
	}
	return strips, count
}

type locatePulseTable struct {
	cap    color.RGBA
	colors [256]color.RGBA
}

func (t *locatePulseTable) rebuild(syntax *SyntaxColors, wash, base color.RGBA) {
	t.cap = color.RGBA{R: wash.R, G: wash.G, B: wash.B, A: 0}
	t.colors = [256]color.RGBA{}
	var lastReadable color.RGBA
	for alpha := 1; alpha <= int(wash.A); alpha++ {
		washAtAlpha := color.RGBA{R: wash.R, G: wash.G, B: wash.B, A: uint8(alpha)}
		bg := Composite(washAtAlpha, base)
		if washReadable(syntax, bg) {
			t.cap = washAtAlpha
			lastReadable = bg
		}
		// Match capWash's downward search for every quantized alpha.
		t.colors[alpha] = lastReadable
	}
}

// HighlightCache memoizes contrast-capped static highlight washes and the
// quantized locate-pulse lookup table so steady-state frames and pulse updates
// perform zero heap allocations. A HighlightCache is owned by a single serial
// caller and should not be copied after first use; if a value copy occurs, its
// pulse table detaches on write so the original cache is never corrupted.
type HighlightCache struct {
	palette        SyntaxColors
	paletteValid   bool
	wash           color.RGBA
	backdrop       color.RGBA
	locateWash     color.RGBA
	locateBackdrop color.RGBA
	locateValid    bool
	locateOwner    *HighlightCache
	locatePulse    *locatePulseTable
}

// SyncPalette invalidates cached washes when the evaluated contrast palette changes.
func (c *HighlightCache) SyncPalette(syntax *SyntaxColors) {
	if syntax == nil {
		return
	}
	if c.locateOwner != c {
		c.locatePulse = nil
		c.locateValid = false
		c.locateOwner = c
	}
	if !c.paletteValid || c.palette != *syntax {
		c.palette = *syntax
		c.paletteValid = true
		c.wash = color.RGBA{}
		c.backdrop = color.RGBA{}
		c.locateValid = false
	}
}

// ResolveStaticWash returns the opaque contrast-capped static highlight fill for
// shade over the synced palette background, using the resolved opaque color so
// overlapping static ranges cannot accumulate opacity.
func (c *HighlightCache) ResolveStaticWash(shade color.RGBA) color.RGBA {
	if c.wash != shade {
		c.wash = shade
		c.backdrop = paintedWash(&c.palette, shade, c.palette.Background)
	}
	return c.backdrop
}

// ResolvePulseColor returns the contrast-capped locate-pulse fill over base for
// the given wash color and pulse strength. The pulse is evaluated on the static
// face when their ranges overlap.
func (c *HighlightCache) ResolvePulseColor(pulseBase color.RGBA, pulseWashAlpha uint8, base color.RGBA, strength float32) color.RGBA {
	if math.IsNaN(float64(strength)) || strength <= 0 {
		return color.RGBA{}
	}
	if c.locateOwner != c {
		c.locatePulse = nil
		c.locateValid = false
		c.locateOwner = c
	}
	wash := color.RGBA{R: pulseBase.R, G: pulseBase.G, B: pulseBase.B, A: pulseWashAlpha}
	if !c.locateValid || c.locatePulse == nil || c.locateWash != wash || c.locateBackdrop != base {
		c.locateWash, c.locateBackdrop = wash, base
		if c.locatePulse == nil {
			c.locatePulse = &locatePulseTable{}
		}
		c.locatePulse.rebuild(&c.palette, wash, base)
		c.locateValid = true
	}
	return c.locatePulse.colors[scaleAlphaRGBA(c.locatePulse.cap, strength).A]
}

// Use the resolved opaque color so overlapping static ranges cannot accumulate
// opacity. The pulse is evaluated on the static face when their ranges overlap.
func paintedWash(syntax *SyntaxColors, wash, base color.RGBA) color.RGBA {
	wash = capWash(syntax, wash, base)
	if wash.A == 0 {
		return color.RGBA{}
	}
	return Composite(wash, base)
}

func capWash(syntax *SyntaxColors, wash, base color.RGBA) color.RGBA {
	for wash.A > 0 {
		if washReadable(syntax, Composite(wash, base)) {
			return wash
		}
		wash.A--
	}
	return wash
}

func washReadable(syntax *SyntaxColors, bg color.RGBA) bool {
	over := syntax.ActiveLine
	return paletteReadable(syntax, bg) && (over.A == 0 || paletteReadable(syntax, Composite(over, bg)))
}

func paletteReadable(syntax *SyntaxColors, bg color.RGBA) bool {
	if contrastRatio(syntax.LineNumber, bg) < contrastNormalText ||
		contrastRatio(syntax.ActiveLineNumber, bg) < contrastNormalText ||
		contrastRatio(syntax.Text, bg) < contrastNormalText {
		return false
	}
	for _, tokenColor := range syntax.Tokens {
		if tokenColor.A != 0 && contrastRatio(tokenColor, bg) < contrastNormalText {
			return false
		}
	}
	return true
}
