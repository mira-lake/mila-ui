package motion

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

const (
	// ShimmerPeriodDefault is the default 1.8s cycle period for calm busy
	// status shimmer (for example "Thinking…" or "思考中…").
	ShimmerPeriodDefault = 1800 * time.Millisecond
	// ShimmerPeriodFast is the brisker 1.2s cycle period suited to compact
	// processing strips such as Recorder.
	ShimmerPeriodFast = 1200 * time.Millisecond
)

// TextShimmerOptions configures a calm highlight sweep across busy status
// text. Its zero value is safe and renders statically in the theme's muted
// text color until Active is true. Set typography and color fields here so
// layout measurement and painted shimmer match on both official and enhanced
// SDKs; layout and accessibility modifiers chain on the returned ui.Element.
type TextShimmerOptions struct {
	// Active enables the traveling highlight sweep. When false, text renders
	// statically in BaseColor with zero scheduled animation frames.
	Active bool
	// Period sets one full sweep cycle duration (defaults to ShimmerPeriodDefault).
	Period time.Duration
	// Started optionally anchors the sweep phase clock. When zero, the clock
	// anchors when Active becomes true on this mounted instance.
	Started time.Time
	// BaseColor sets the resting ink (defaults to c.Theme().TextMuted).
	BaseColor ui.Color
	// HighlightColor sets the peak sheen ink (defaults to c.Theme().Text).
	HighlightColor ui.Color
	// Font overrides the font family (defaults to c.Theme().Font).
	Font string
	// FontSize overrides the font size in DIPs (defaults to c.Theme().FontSize).
	FontSize float32
	// FontWeight overrides the font weight 100..900 (0 uses regular weight).
	FontWeight int
	// TextAlign aligns shaped lines inside the element bounds.
	TextAlign ui.Align
	// SingleLine constrains text to one line with overflow clipping/ellipsis.
	SingleLine bool
	// Ellipsis sets the single-line truncation marker (defaults to "…" when
	// SingleLine is true).
	Ellipsis string
	// Spread optionally sets the half-width of the highlight beam in DIPs.
	// When zero or non-positive, Spread adapts cleanly to the measured text width.
	Spread float32
	// ReduceMotion suppresses the highlight sweep for this instance,
	// converging with the system ReduceMotion preference.
	ReduceMotion bool
}

type shimmerStateKey struct{}
type shimmerHandleKey struct{}

type shimmerState struct {
	active       bool
	started      time.Time
	lateDisabled bool

	layout        *ui.TextLayout
	layoutAligned bool
	layoutText    string
	layoutFont    ui.Font
	layoutW       float32
	layoutDir     ui.Direction
	layoutAln     ui.Align
	layoutSL      bool
	layoutEll     string
}

func (st *shimmerState) ensureLayout(text string, font ui.Font, width float32, align ui.Align, dir ui.Direction, singleLine bool, ellipsis string) (*ui.TextLayout, bool) {
	if st.layout != nil &&
		st.layoutText == text &&
		st.layoutFont == font &&
		abs32(st.layoutW-width) <= 0.5 &&
		st.layoutDir == dir &&
		st.layoutAln == align &&
		st.layoutSL == singleLine &&
		st.layoutEll == ellipsis {
		return st.layout, st.layoutAligned
	}
	st.layout, st.layoutAligned = shapeShimmerLayout(text, font, width, align, dir, singleLine, ellipsis)
	st.layoutText = text
	st.layoutFont = font
	st.layoutW = width
	st.layoutDir = dir
	st.layoutAln = align
	st.layoutSL = singleLine
	st.layoutEll = ellipsis
	return st.layout, st.layoutAligned
}

func shimmerDrawOrigin(layout *ui.TextLayout, alignedInBox bool, r ui.Rect, align ui.Align, dir ui.Direction, singleLine bool) (drawX, drawY, spanX, spanW float32) {
	lw, lh := layout.Size()
	drawX = r.X
	if !alignedInBox && lw < r.W {
		switch align {
		case ui.Center:
			drawX = r.X + (r.W-lw)/2
		case ui.End:
			if dir == ui.RightToLeft {
				drawX = r.X
			} else {
				drawX = r.X + r.W - lw
			}
		default:
			if dir == ui.RightToLeft {
				drawX = r.X + r.W - lw
			}
		}
	}
	drawY = r.Y
	if singleLine {
		drawY = r.Y + (r.H-lh)/2
	}
	lines := layout.Lines()
	if len(lines) == 0 {
		return drawX, drawY, r.X, max(r.W, 1)
	}
	minX := lines[0].Rect.X
	maxX := lines[0].Rect.X + lines[0].Rect.W
	for _, ln := range lines[1:] {
		if ln.Rect.X < minX {
			minX = ln.Rect.X
		}
		if end := ln.Rect.X + ln.Rect.W; end > maxX {
			maxX = end
		}
	}
	spanLeft := max(r.X, drawX+minX)
	spanRight := min(r.X+r.W, drawX+maxX)
	if spanRight <= spanLeft {
		return drawX, drawY, r.X, max(r.W, 1)
	}
	return drawX, drawY, spanLeft, spanRight - spanLeft
}

// TextShimmer renders native text with a restrained, smooth raised-cosine
// highlight sweep while Active is true. The sheen glides across individual
// strokes on both short CJK phrases and longer English labels, supports RTL
// sweep direction, keeps a single plain accessible text node, paints without
// view rebuilds, and pauses automatically with zero pending frames under
// ReduceMotion, inactive or hidden windows, disabled ancestors, or offscreen
// clipping.
func TextShimmer(c *ui.Context, text string, o TextShimmerOptions) ui.Element {
	t := c.Theme()
	period := o.Period
	if period <= 0 {
		period = ShimmerPeriodDefault
	}
	base := o.BaseColor
	if base.A == 0 {
		base = t.TextMuted
		if base.A == 0 {
			base = t.Text
		}
	}
	highlight := o.HighlightColor
	if highlight.A == 0 {
		highlight = t.Text
	}
	fontFamily := o.Font
	if fontFamily == "" {
		fontFamily = t.Font
	}
	fontSize := o.FontSize
	if !finitePositive(fontSize) {
		fontSize = t.FontSize
	}
	if !finitePositive(fontSize) {
		fontSize = 14
	}
	ellipsis := o.Ellipsis
	if o.SingleLine && ellipsis == "" {
		ellipsis = "…"
	}

	el := ui.Text(c, text).Font(fontFamily).FontSize(fontSize)
	if o.FontWeight > 0 {
		el.FontWeight(o.FontWeight)
	}
	if o.TextAlign != 0 {
		el.TextAlign(o.TextAlign)
	}
	if o.SingleLine {
		el.SingleLine()
		if ellipsis != "" {
			el.Ellipsis(ellipsis)
		}
	}

	st := ui.Local(el, shimmerStateKey{}, func() shimmerState { return shimmerState{} })
	disabledNow := el.IsDisabled()
	if disabledNow {
		st.lateDisabled = true
	}
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	paused := !o.Active || reduced || disabledNow || st.lateDisabled || c.WindowHidden() || !c.WindowActive() || text == ""

	started := o.Started
	if !paused {
		if started.IsZero() {
			if !st.active || st.started.IsZero() {
				st.started = c.Now()
			}
			started = st.started
		}
		st.active = true
	} else {
		st.active = false
	}

	if paused {
		el.TextColor(base)
		if st.lateDisabled && !disabledNow {
			ref := handlepool.Local(c, el, shimmerHandleKey{})
			el.Bind(ref)
			services := c.Services()
			el.Draw(func(_ *ui.Painter, _ ui.Rect) {
				if target := c.Resolve(*ref); target.Valid() {
					if d := target.IsDisabled(); d != st.lateDisabled {
						st.lateDisabled = d
						services.Invalidate()
					}
				}
			})
		}
		return el
	}

	font := ui.Font{Family: fontFamily, Size: fontSize, Weight: o.FontWeight, Lang: c.Locale()}
	dir := c.Direction()
	align := o.TextAlign
	singleLine := o.SingleLine
	spreadOpt := o.Spread

	el.TextColor(ui.Transparent)
	ref := handlepool.Local(c, el, shimmerHandleKey{})
	el.Bind(ref)
	services := c.Services()
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if target := c.Resolve(*ref); target.Valid() {
			if d := target.IsDisabled(); d != st.lateDisabled {
				st.lateDisabled = d
				services.Invalidate()
				if d {
					if rectVisible(p, r) {
						layout, alignedInBox := st.ensureLayout(text, font, r.W, align, dir, singleLine, ellipsis)
						drawX, drawY, _, _ := shimmerDrawOrigin(layout, alignedInBox, r, align, dir, singleLine)
						p.Clip(r, 0, func() { p.TextLayout(layout, drawX, drawY, base) })
					}
					return
				}
			}
		}
		if !rectVisible(p, r) {
			return
		}
		layout, alignedInBox := st.ensureLayout(text, font, r.W, align, dir, singleLine, ellipsis)
		drawX, drawY, spanX, spanW := shimmerDrawOrigin(layout, alignedInBox, r, align, dir, singleLine)

		elapsed := max(time.Duration(0), p.Now().Sub(started))
		phase := float32(elapsed%period) / float32(period)
		spread := spreadOpt
		if !finitePositive(spread) {
			spread = min(max(spanW*0.38, 22), 56)
		}
		startEdge := -spread * 0.65
		endEdge := spanW + spread*1.20
		travel := startEdge + phase*(endEdge-startEdge)
		beamX := spanX + travel
		if dir == ui.RightToLeft {
			beamX = spanX + spanW - travel
		}

		p.Clip(r, 0, func() {
			p.TextLayout(layout, drawX, drawY, base)
			const step = float32(2)
			bandStart := float32(math.Floor(float64(max(r.X, beamX-spread))))
			bandEnd := min(r.X+r.W, beamX+spread)
			for bx := bandStart; bx < bandEnd; bx += step {
				bw := min(step, bandEnd-bx)
				if bw <= 0 {
					continue
				}
				cx := bx + bw*0.5
				dist := abs32(cx - beamX)
				if dist >= spread {
					continue
				}
				w := float32(0.5 * (1 + math.Cos(math.Pi*float64(dist)/float64(spread))))
				if w < 0.02 {
					continue
				}
				ink := base.Mix(highlight, w)
				p.Clip(ui.Rect{X: bx, Y: r.Y, W: bw, H: r.H}, 0, func() {
					p.TextLayout(layout, drawX, drawY, ink)
				})
			}
		})
		p.AnimationFrameRate(30)
	})
	return el
}
