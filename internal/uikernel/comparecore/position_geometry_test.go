package comparecore_test

import (
	"math"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/comparecore"
)

func TestFormatPercent(t *testing.T) {
	for i := 0; i <= 100; i++ {
		want := strconv.Itoa(i) + "%"
		if got := comparecore.FormatPercent(float64(i)); got != want {
			t.Fatalf("FormatPercent(%d) = %q, want %q", i, got, want)
		}
	}
	cases := []struct {
		in   float64
		want string
	}{
		{math.NaN(), "0%"},
		{math.Inf(-1), "0%"},
		{-10.5, "0%"},
		{0.4, "0%"},
		{0.5, "1%"},
		{49.49, "49%"},
		{49.5, "50%"},
		{99.6, "100%"},
		{100.1, "100%"},
		{math.Inf(1), "100%"},
	}
	for _, tc := range cases {
		if got := comparecore.FormatPercent(tc.in); got != tc.want {
			t.Fatalf("FormatPercent(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestComputeDualViewport(t *testing.T) {
	// Fully showing After (shown <= 0 or NaN): Before is invisible, After is unclipped.
	for _, shown := range []float32{0, -0.5, float32(math.NaN()), float32(math.Inf(-1))} {
		for _, rtl := range []bool{false, true} {
			lay := comparecore.ComputeDualViewport(shown, rtl)
			if !lay.Before.Invisible || lay.Before.Clipped {
				t.Fatalf("shown=%v rtl=%v before = %+v, want invisible unclipped", shown, rtl, lay.Before)
			}
			if lay.After.Invisible || lay.After.Clipped {
				t.Fatalf("shown=%v rtl=%v after = %+v, want visible unclipped", shown, rtl, lay.After)
			}
		}
	}

	// Fully showing Before (shown >= 1): After is invisible, Before is unclipped.
	for _, shown := range []float32{1, 1.5} {
		for _, rtl := range []bool{false, true} {
			lay := comparecore.ComputeDualViewport(shown, rtl)
			if lay.Before.Invisible || lay.Before.Clipped {
				t.Fatalf("shown=%v rtl=%v before = %+v, want visible unclipped", shown, rtl, lay.Before)
			}
			if !lay.After.Invisible || lay.After.Clipped {
				t.Fatalf("shown=%v rtl=%v after = %+v, want invisible unclipped", shown, rtl, lay.After)
			}
		}
	}

	// Mid-split LTR: Before clips Right (100-pct), After clips Left (pct).
	ltr := comparecore.ComputeDualViewport(0.35, false)
	if ltr.Before.Invisible || !ltr.Before.Clipped || ltr.After.Invisible || !ltr.After.Clipped {
		t.Fatalf("LTR mid-split flags = %+v", ltr)
	}
	if math.Abs(float64(ltr.Before.Insets.Right-65)) > 1e-4 || ltr.Before.Insets.Left != 0 {
		t.Fatalf("LTR before insets = %+v, want Right=65", ltr.Before.Insets)
	}
	if math.Abs(float64(ltr.After.Insets.Left-35)) > 1e-4 || ltr.After.Insets.Right != 0 {
		t.Fatalf("LTR after insets = %+v, want Left=35", ltr.After.Insets)
	}

	// Mid-split RTL mirrors Left <-> Right exactly.
	rtl := comparecore.ComputeDualViewport(0.35, true)
	if rtl.Before.Insets.Left != ltr.Before.Insets.Right || rtl.Before.Insets.Right != 0 {
		t.Fatalf("RTL before insets = %+v, want Left=%v", rtl.Before.Insets, ltr.Before.Insets.Right)
	}
	if rtl.After.Insets.Right != ltr.After.Insets.Left || rtl.After.Insets.Left != 0 {
		t.Fatalf("RTL after insets = %+v, want Right=%v", rtl.After.Insets, ltr.After.Insets.Left)
	}
}

func TestLabelVisibility(t *testing.T) {
	// Pre-layout fallback when width or badge width is non-positive or non-finite.
	if v := comparecore.LabelVisibility(0, 0, 50, true, false); v != 0 {
		t.Fatalf("pre-layout leading at 0 = %v, want 0", v)
	}
	if v := comparecore.LabelVisibility(0.5, 0, 50, true, false); v != 1 {
		t.Fatalf("pre-layout leading at 0.5 = %v, want 1", v)
	}
	if v := comparecore.LabelVisibility(1, 400, 0, false, false); v != 0 {
		t.Fatalf("pre-layout trailing at 1 = %v, want 0", v)
	}
	if v := comparecore.LabelVisibility(0.5, float32(math.NaN()), 50, false, false); v != 1 {
		t.Fatalf("non-finite width trailing at 0.5 = %v, want 1", v)
	}
	if mid := comparecore.LabelVisibility(0.15, 0, 50, true, false); mid <= 0 || mid >= 1 {
		t.Fatalf("pre-layout ramp midpoint = %v, want strictly in (0, 1)", mid)
	}

	// Laid-out LTR & RTL clearance: occupied = 12 + 60 + 14 = 86; fade band = 28 -> full at 114.
	if v := comparecore.LabelVisibility(0.2, 400, 60, true, false); v != 0 {
		t.Fatalf("leading crowded (divX=80 < 86) = %v, want 0", v)
	}
	if v := comparecore.LabelVisibility(0.25, 400, 60, true, false); v <= 0 || v >= 1 {
		t.Fatalf("leading mid-fade (divX=100 in (86,114)) = %v, want in (0,1)", v)
	}
	if v := comparecore.LabelVisibility(0.5, 400, 60, true, false); v != 1 {
		t.Fatalf("leading spacious (divX=200 >= 114) = %v, want 1", v)
	}
	// RTL symmetry: leading badge on right has identical clearance as LTR leading on left.
	for _, s := range []float32{0.05, 0.25, 0.5, 0.75, 0.95} {
		for _, leading := range []bool{true, false} {
			a := comparecore.LabelVisibility(s, 400, 60, leading, false)
			b := comparecore.LabelVisibility(s, 400, 60, leading, true)
			if math.Abs(float64(a-b)) > 1e-4 {
				t.Fatalf("LTR/RTL mismatch at shown=%v leading=%v: ltr=%v rtl=%v", s, leading, a, b)
			}
		}
	}
}

func TestComputeDividerLayoutModesFocusAndBounds(t *testing.T) {
	bounds := comparecore.Rect{X: 10, Y: 20, W: 400, H: 200}

	// Invalid / non-positive / overflowing bounds return empty layout.
	for _, bad := range []comparecore.Rect{
		{X: 0, Y: 0, W: 0, H: 100},
		{X: 0, Y: 0, W: 100, H: -1},
		{X: float32(math.NaN()), Y: 0, W: 100, H: 100},
		{X: math.MaxFloat32, Y: 0, W: math.MaxFloat32, H: 100},
	} {
		lay := comparecore.ComputeDividerLayout(comparecore.DividerLayoutInput{
			Bounds:  bad,
			Shown:   0.5,
			Focused: true,
		})
		if lay.Line.Visible || lay.Handle.Visible || lay.Peek.Visible || lay.FrameFocus.Visible {
			t.Fatalf("invalid bounds %+v produced visible layout %+v", bad, lay)
		}
	}

	// EdgePeek at center: line + handle visible, peek hidden, focus ring + high-contrast halo on handle.
	mid := comparecore.ComputeDividerLayout(comparecore.DividerLayoutInput{
		Bounds:       bounds,
		Shown:        0.5,
		Radius:       12,
		Edge:         comparecore.EdgePeek,
		Hover:        1,
		Press:        0.5,
		Focused:      true,
		HighContrast: true,
		FocusWidth:   0, // tests fallback to defaultFocusWidthDIP
		FocusOffset:  float32(math.NaN()),
		FocusHasHalo: true,
	})
	if !mid.Line.Visible || !mid.Handle.Visible || mid.Peek.Visible || mid.FrameFocus.Visible {
		t.Fatalf("EdgePeek mid visibility mismatch: %+v", mid)
	}
	if !mid.Handle.Focus.Visible || !mid.Handle.Focus.HasHalo {
		t.Fatalf("expected high-contrast handle focus halo, got %+v", mid.Handle.Focus)
	}
	if mid.Handle.Chevrons[0][1].X >= mid.Handle.Chevrons[0][0].X || mid.Handle.Chevrons[1][1].X <= mid.Handle.Chevrons[1][0].X {
		t.Fatalf("chevrons should point outward: %+v", mid.Handle.Chevrons)
	}

	// EdgePeek near edge (crossfade zone): line, handle, and peek tab all visible.
	cross := comparecore.ComputeDividerLayout(comparecore.DividerLayoutInput{
		Bounds:       bounds,
		Shown:        0.015,
		Edge:         comparecore.EdgePeek,
		Hover:        0.5,
		Focused:      true,
		HighContrast: true,
		FocusWidth:   2,
		FocusOffset:  2,
		FocusHasHalo: true,
	})
	if !cross.Line.Visible || !cross.Handle.Visible || !cross.Peek.Visible {
		t.Fatalf("expected crossfade near edge to show line, handle, and peek: %+v", cross)
	}
	// Focus switches exclusively between handle (edgeT < 0.5) and peek (edgeT >= 0.5).
	if cross.Handle.Focus.Visible == cross.Peek.Focus.Visible {
		t.Fatalf("expected focus ring on exactly one of handle or peek: handle=%v peek=%v", cross.Handle.Focus.Visible, cross.Peek.Focus.Visible)
	}

	// EdgePeek docked at left (shown=0 LTR) vs right (shown=0 RTL).
	leftPeek := comparecore.ComputeDividerLayout(comparecore.DividerLayoutInput{
		Bounds:  bounds,
		Shown:   0,
		RTL:     false,
		Edge:    comparecore.EdgePeek,
		Focused: true,
	})
	rightPeek := comparecore.ComputeDividerLayout(comparecore.DividerLayoutInput{
		Bounds:  bounds,
		Shown:   0,
		RTL:     true,
		Edge:    comparecore.EdgePeek,
		Focused: true,
	})
	if leftPeek.Line.Visible || leftPeek.Handle.Visible || !leftPeek.Peek.Visible || !leftPeek.Peek.Focus.Visible {
		t.Fatalf("left EdgePeek dock mismatch: %+v", leftPeek)
	}
	if leftPeek.Peek.Box.X != bounds.X+2 {
		t.Fatalf("left EdgePeek X = %v, want %v", leftPeek.Peek.Box.X, bounds.X+2)
	}
	if rightPeek.Peek.Box.X <= bounds.X+bounds.W/2 {
		t.Fatalf("RTL shown=0 EdgePeek should dock on right edge, got X=%v", rightPeek.Peek.Box.X)
	}

	// EdgeHide at edge: line & handle hidden; when focused, inset frame focus ring shows.
	hideEdge := comparecore.ComputeDividerLayout(comparecore.DividerLayoutInput{
		Bounds:       bounds,
		Shown:        1,
		Radius:       12,
		Edge:         comparecore.EdgeHide,
		Focused:      true,
		HighContrast: true,
		FocusWidth:   2,
		FocusHasHalo: true,
	})
	if hideEdge.Line.Visible || hideEdge.Handle.Visible || hideEdge.Peek.Visible || !hideEdge.FrameFocus.Visible || !hideEdge.FrameFocus.HasHalo {
		t.Fatalf("EdgeHide focused at edge mismatch: %+v", hideEdge)
	}
	if hideEdge.FrameFocus.Ring.X <= bounds.X || hideEdge.FrameFocus.Ring.W >= bounds.W {
		t.Fatalf("frame focus ring should be inset inside bounds: ring=%+v bounds=%+v", hideEdge.FrameFocus.Ring, bounds)
	}

	// EdgeHide mid-split: line and handle visible with focus ring.
	hideMid := comparecore.ComputeDividerLayout(comparecore.DividerLayoutInput{
		Bounds:  bounds,
		Shown:   0.5,
		Edge:    comparecore.EdgeHide,
		Focused: true,
	})
	if !hideMid.Line.Visible || !hideMid.Handle.Visible || hideMid.Peek.Visible || hideMid.FrameFocus.Visible || !hideMid.Handle.Focus.Visible {
		t.Fatalf("EdgeHide mid mismatch: %+v", hideMid)
	}

	// Very small container clamps handle height to >= 16 and hides frame focus if inset exceeds bounds.
	tiny := comparecore.ComputeDividerLayout(comparecore.DividerLayoutInput{
		Bounds:  comparecore.Rect{X: 0, Y: 0, W: 3, H: 3},
		Shown:   0.5,
		Edge:    comparecore.EdgePeek,
		Focused: true,
	})
	if !tiny.Handle.Visible || tiny.Handle.Box.H < 16 {
		t.Fatalf("tiny bounds handle should clamp height >= 16: %+v", tiny.Handle)
	}
	tinyHide := comparecore.ComputeDividerLayout(comparecore.DividerLayoutInput{
		Bounds:     comparecore.Rect{X: 0, Y: 0, W: 2, H: 2},
		Shown:      1,
		Edge:       comparecore.EdgeHide,
		Focused:    true,
		FocusWidth: 4,
	})
	if tinyHide.FrameFocus.Visible {
		t.Fatalf("frame focus ring should hide when inset collapses rect: %+v", tinyHide.FrameFocus)
	}
}

func TestComputeWipeSweepLine(t *testing.T) {
	r := comparecore.Rect{X: 0, Y: 0, W: 400, H: 200}

	// At rest (0 or 1) or invalid bounds, sweep line is hidden.
	if l := comparecore.ComputeWipeSweepLine(r, 0, false); l.Visible {
		t.Fatalf("sweep line at 0 should be hidden: %+v", l)
	}
	if l := comparecore.ComputeWipeSweepLine(r, 1, false); l.Visible {
		t.Fatalf("sweep line at 1 should be hidden: %+v", l)
	}
	if l := comparecore.ComputeWipeSweepLine(comparecore.Rect{W: 0, H: 200}, 0.5, false); l.Visible {
		t.Fatalf("sweep line on zero width should be hidden: %+v", l)
	}

	// Mid-flight at 0.5 has full alpha = 1.
	mid := comparecore.ComputeWipeSweepLine(r, 0.5, false)
	if !mid.Visible || mid.Alpha != 1 {
		t.Fatalf("mid-flight sweep line = %+v, want Visible=true Alpha=1", mid)
	}

	// Fade-in near 0 and fade-out near 1 are symmetric.
	nearStart := comparecore.ComputeWipeSweepLine(r, 0.02, false)
	nearEnd := comparecore.ComputeWipeSweepLine(r, 0.98, false)
	if !nearStart.Visible || !nearEnd.Visible {
		t.Fatalf("near-edge sweep lines should be visible: start=%+v end=%+v", nearStart, nearEnd)
	}
	if nearStart.Alpha <= 0 || nearStart.Alpha >= 1 {
		t.Fatalf("nearStart alpha = %v, want in (0,1)", nearStart.Alpha)
	}
	if math.Abs(float64(nearStart.Alpha-nearEnd.Alpha)) > 1e-4 {
		t.Fatalf("sweep fade asymmetry: start=%v end=%v", nearStart.Alpha, nearEnd.Alpha)
	}

	// RTL mirrors horizontal coordinate across container width.
	ltr := comparecore.ComputeWipeSweepLine(r, 0.25, false)
	rtl := comparecore.ComputeWipeSweepLine(r, 0.25, true)
	ltrCenter := ltr.CoreRect.X + ltr.CoreRect.W*0.5
	rtlCenter := rtl.CoreRect.X + rtl.CoreRect.W*0.5
	if math.Abs(float64((ltrCenter+rtlCenter)-r.W)) > 1e-3 {
		t.Fatalf("RTL sweep line not mirrored: ltrCenter=%v rtlCenter=%v width=%v", ltrCenter, rtlCenter, r.W)
	}
}

func TestTruncateCornerLabel(t *testing.T) {
	if got := comparecore.TruncateCornerLabel("Before"); got != "Before" {
		t.Fatalf("short label modified: %q", got)
	}
	longASCII := strings.Repeat("a", 18000)
	truncASCII := comparecore.TruncateCornerLabel(longASCII)
	if !strings.HasSuffix(truncASCII, "…") || len(truncASCII) > 200 || !utf8.ValidString(truncASCII) {
		t.Fatalf("long ASCII truncation unexpected: len=%d suffix=%v valid=%v",
			len(truncASCII), strings.HasSuffix(truncASCII, "…"), utf8.ValidString(truncASCII))
	}

	// Combining mark attached to the 96th base rune stays intact.
	withMark := strings.Repeat("a", 95) + "e\u0301" + "tail"
	truncMark := comparecore.TruncateCornerLabel(withMark)
	if !strings.HasPrefix(truncMark, strings.Repeat("a", 95)+"e\u0301") || !strings.HasSuffix(truncMark, "…") {
		t.Fatalf("combining mark split: %q", truncMark)
	}

	// Dangling ZWJ at boundary is trimmed before ellipsis.
	withZWJ := strings.Repeat("x", 95) + "👩\u200D🚀extra"
	truncZWJ := comparecore.TruncateCornerLabel(withZWJ)
	if strings.Contains(truncZWJ, "\u200D…") || !utf8.ValidString(truncZWJ) {
		t.Fatalf("dangling ZWJ left before ellipsis: %q", truncZWJ)
	}

	// Pathological combining-mark stream terminates in bounded bytes.
	bomb := "a" + strings.Repeat("\u0301", 18000)
	truncBomb := comparecore.TruncateCornerLabel(bomb)
	if len(truncBomb) > 600 || !utf8.ValidString(truncBomb) {
		t.Fatalf("combining mark bomb not bounded: len=%d valid=%v", len(truncBomb), utf8.ValidString(truncBomb))
	}
}
