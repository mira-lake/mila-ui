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
// SDKs; layout, padding, border and accessibility modifiers chain on the
// returned ui.Element.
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

	// Fallback latched when official SDK single-line shaping cannot reproduce
	// native ellipsis truncation at the current content width.
	fallbackActive bool
	fallbackW      float32
	fallbackText   string
	fallbackFont   ui.Font
	fallbackDir    ui.Direction
	fallbackAln    ui.Align
	fallbackSL     bool
	fallbackEll    string

	// Cached layout and precomputed ink extents (zero per-frame Lines() allocs).
	layoutReady    bool
	layout         *ui.TextLayout
	layoutAligned  bool
	layoutFallback bool
	layoutSizeW    float32
	layoutSizeH    float32
	hasBounds      bool
	minX, maxX     float32
	minY, maxY     float32

	layoutText string
	layoutFont ui.Font
	layoutW    float32
	layoutDir  ui.Direction
	layoutAln  ui.Align
	layoutSL   bool
	layoutEll  string
}

func (st *shimmerState) matchesFallbackParams(text string, font ui.Font, align ui.Align, dir ui.Direction, singleLine bool, ellipsis string) bool {
	return st.fallbackText == text &&
		st.fallbackFont == font &&
		st.fallbackDir == dir &&
		st.fallbackAln == align &&
		st.fallbackSL == singleLine &&
		st.fallbackEll == ellipsis
}

func (st *shimmerState) setFallback(width float32, text string, font ui.Font, align ui.Align, dir ui.Direction, singleLine bool, ellipsis string) {
	st.fallbackActive = true
	st.fallbackW = width
	st.fallbackText = text
	st.fallbackFont = font
	st.fallbackDir = dir
	st.fallbackAln = align
	st.fallbackSL = singleLine
	st.fallbackEll = ellipsis
}

func (st *shimmerState) ensureLayout(text string, font ui.Font, width float32, align ui.Align, dir ui.Direction, singleLine bool, ellipsis string) (*ui.TextLayout, bool, bool) {
	if st.layoutReady &&
		st.layoutText == text &&
		st.layoutFont == font &&
		st.layoutW == width &&
		st.layoutDir == dir &&
		st.layoutAln == align &&
		st.layoutSL == singleLine &&
		st.layoutEll == ellipsis {
		return st.layout, st.layoutAligned, st.layoutFallback
	}
	layout, aligned, fallback := shapeShimmerLayout(text, font, width, align, dir, singleLine, ellipsis)
	st.layoutReady = true
	st.layout = layout
	st.layoutAligned = aligned
	st.layoutFallback = fallback
	st.layoutText = text
	st.layoutFont = font
	st.layoutW = width
	st.layoutDir = dir
	st.layoutAln = align
	st.layoutSL = singleLine
	st.layoutEll = ellipsis
	st.layoutSizeW, st.layoutSizeH = 0, 0
	st.hasBounds = false
	st.minX, st.maxX, st.minY, st.maxY = 0, 0, 0, 0
	if layout != nil {
		st.layoutSizeW, st.layoutSizeH = layout.Size()
		lines := layout.Lines()
		if len(lines) > 0 {
			st.hasBounds = true
			st.minX = lines[0].Rect.X
			st.maxX = lines[0].Rect.X + lines[0].Rect.W
			st.minY = lines[0].Rect.Y
			st.maxY = lines[0].Rect.Y + lines[0].Rect.H
			for _, ln := range lines[1:] {
				if ln.Rect.X < st.minX {
					st.minX = ln.Rect.X
				}
				if end := ln.Rect.X + ln.Rect.W; end > st.maxX {
					st.maxX = end
				}
				if ln.Rect.Y < st.minY {
					st.minY = ln.Rect.Y
				}
				if end := ln.Rect.Y + ln.Rect.H; end > st.maxY {
					st.maxY = end
				}
			}
		}
	}
	return st.layout, st.layoutAligned, st.layoutFallback
}

func (st *shimmerState) drawGeometry(r ui.Rect, align ui.Align, dir ui.Direction) (drawX, drawY, spanX, spanW, inkTop, inkBottom float32) {
	drawX = r.X
	if !st.layoutAligned && st.layoutSizeW < r.W {
		switch align {
		case ui.Center:
			drawX = r.X + (r.W-st.layoutSizeW)/2
		case ui.End:
			if dir == ui.RightToLeft {
				drawX = r.X
			} else {
				drawX = r.X + r.W - st.layoutSizeW
			}
		default:
			if dir == ui.RightToLeft {
				drawX = r.X + r.W - st.layoutSizeW
			}
		}
	}
	drawY = r.Y
	if !st.hasBounds {
		return drawX, drawY, r.X, max(r.W, 1), r.Y, r.Y + r.H
	}
	spanLeft := max(r.X, drawX+st.minX)
	spanRight := min(r.X+r.W, drawX+st.maxX)
	inkTop = max(r.Y, drawY+st.minY)
	inkBottom = min(r.Y+r.H, drawY+st.maxY)
	if spanRight <= spanLeft {
		return drawX, drawY, r.X, max(r.W, 1), r.Y, r.Y + r.H
	}
	if inkBottom <= inkTop {
		inkTop, inkBottom = r.Y, r.Y+r.H
	}
	return drawX, drawY, spanLeft, spanRight - spanLeft, inkTop, inkBottom
}

// TextShimmer renders native text with a restrained, smooth raised-cosine
// highlight sweep while Active is true. The sheen glides across individual
// strokes on both short CJK phrases and longer English labels, supports RTL
// sweep direction, keeps a single plain accessible text node, paints without
// view rebuilds, and pauses automatically with zero pending frames under
// ReduceMotion, inactive or hidden windows, disabled ancestors, or offscreen
// clipping. On official SDK builds where bounded single-line ellipsis cannot be
// matched in custom painting, TextShimmer retains native static text so
// truncation stays identical across Active and ReduceMotion toggles.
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

	font := ui.Font{Family: fontFamily, Size: fontSize, Weight: o.FontWeight, Lang: c.Locale()}
	dir := c.Direction()
	align := o.TextAlign
	singleLine := o.SingleLine
	spreadOpt := o.Spread

	// Isolate the text leaf inside a wrapper box so external Padding/Border/
	// Width modifiers chained on the returned element automatically inset the
	// leaf to the exact content rect shared by both static and active paint.
	host := ui.Box(c).MinWidth(0)
	st := ui.Local(host, shimmerStateKey{}, func() shimmerState { return shimmerState{} })
	if st.fallbackActive && !st.matchesFallbackParams(text, font, align, dir, singleLine, ellipsis) {
		st.fallbackActive = false
	}

	disabledNow := host.IsDisabled()
	if disabledNow {
		st.lateDisabled = true
	}
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	buildFallback := shimmerNeedsBuildFallback(text, singleLine)
	paused := !o.Active || reduced || disabledNow || st.lateDisabled || c.WindowHidden() || !c.WindowActive() || text == "" || buildFallback || st.fallbackActive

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

	host.Children(func() {
		leaf := ui.Text(c, text).MinWidth(0).Font(fontFamily).FontSize(fontSize)
		if o.FontWeight > 0 {
			leaf.FontWeight(o.FontWeight)
		}
		if align != 0 {
			leaf.TextAlign(align)
		}
		if singleLine {
			leaf.SingleLine()
			if ellipsis != "" {
				leaf.Ellipsis(ellipsis)
			}
		}

		if paused {
			leaf.TextColor(base)
			needLateWatch := st.lateDisabled && !disabledNow
			needWidthWatch := st.fallbackActive && o.Active && !reduced && !disabledNow && !st.lateDisabled && !c.WindowHidden() && c.WindowActive() && !buildFallback && text != ""
			if needLateWatch || needWidthWatch {
				ref := handlepool.Local(c, leaf, shimmerHandleKey{})
				leaf.Bind(ref)
				services := c.Services()
				leaf.Draw(func(_ *ui.Painter, r ui.Rect) {
					if needLateWatch {
						if target := c.Resolve(*ref); target.Valid() {
							if d := target.IsDisabled(); d != st.lateDisabled {
								st.lateDisabled = d
								services.Invalidate()
								return
							}
						}
					}
					if needWidthWatch && r.W != st.fallbackW {
						st.fallbackActive = false
						services.Invalidate()
					}
				})
			}
			return
		}

		leaf.TextColor(ui.Transparent)
		ref := handlepool.Local(c, leaf, shimmerHandleKey{})
		leaf.Bind(ref)
		services := c.Services()
		leaf.Draw(func(p *ui.Painter, r ui.Rect) {
			if target := c.Resolve(*ref); target.Valid() {
				if d := target.IsDisabled(); d != st.lateDisabled {
					st.lateDisabled = d
					services.Invalidate()
					if d {
						if rectVisible(p, r) {
							layout, _, fallback := st.ensureLayout(text, font, r.W, align, dir, singleLine, ellipsis)
							if !fallback && layout != nil {
								drawX, drawY, _, _, _, _ := st.drawGeometry(r, align, dir)
								p.TextLayout(layout, drawX, drawY, base)
							}
						}
						return
					}
				}
			}
			vis := intersectRect(r, p.Visible())
			if vis.W <= 0 || vis.H <= 0 {
				return
			}
			layout, _, fallback := st.ensureLayout(text, font, r.W, align, dir, singleLine, ellipsis)
			if fallback || layout == nil {
				st.setFallback(r.W, text, font, align, dir, singleLine, ellipsis)
				services.Invalidate()
				return
			}
			drawX, drawY, spanX, spanW, inkTop, inkBottom := st.drawGeometry(r, align, dir)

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

			// Intersect the highlight beam with the painter-visible text bounds so
			// offscreen text and calm inter-sweep gaps emit zero highlight strips.
			// Partition horizontally into non-overlapping base and beam regions
			// so every glyph pixel is painted exactly once (no double-blended
			// anti-aliased edge thickening under the sheen).
			visInkLeft := max(vis.X, spanX)
			visInkRight := min(vis.X+vis.W, spanX+spanW)
			visInkTop := max(vis.Y, inkTop)
			visInkBottom := min(vis.Y+vis.H, inkBottom)

			if base == highlight || visInkRight <= visInkLeft || visInkBottom <= visInkTop {
				p.TextLayout(layout, drawX, drawY, base)
				p.AnimationFrameRate(30)
				return
			}
			// Preserve negative glyph side-bearings and vertical overhangs outside
			// r (matching native ui.Text, which relies on enclosing clips rather
			// than clipping its own ink box) while partitioning horizontally into
			// non-overlapping base and beam regions so every pixel paints once.
			const overhang = float32(4)
			outerLeft := min(r.X, drawX+st.minX) - overhang
			outerRight := max(r.X+r.W, drawX+st.maxX) + overhang
			outerTop := min(r.Y, drawY+st.minY) - overhang
			outerH := max(r.Y+r.H, drawY+st.maxY) + overhang - outerTop
			bandStart := float32(math.Floor(float64(max(visInkLeft-overhang, beamX-spread))))
			bandEnd := float32(math.Ceil(float64(min(visInkRight+overhang, beamX+spread))))
			bandStart = max(outerLeft, bandStart)
			bandEnd = min(outerRight, bandEnd)
			if bandEnd <= bandStart {
				p.TextLayout(layout, drawX, drawY, base)
				p.AnimationFrameRate(30)
				return
			}
			if bandStart > outerLeft {
				p.Clip(ui.Rect{X: outerLeft, Y: outerTop, W: bandStart - outerLeft, H: outerH}, 0, func() {
					p.TextLayout(layout, drawX, drawY, base)
				})
			}
			const step = float32(2)
			for bx := bandStart; bx < bandEnd; bx += step {
				bw := min(step, bandEnd-bx)
				if bw <= 0 {
					continue
				}
				cx := bx + bw*0.5
				dist := abs32(cx - beamX)
				ink := base
				if dist < spread {
					w := float32(0.5 * (1 + math.Cos(math.Pi*float64(dist)/float64(spread))))
					if w >= 0.02 {
						ink = base.Mix(highlight, w)
					}
				}
				p.Clip(ui.Rect{X: bx, Y: outerTop, W: bw, H: outerH}, 0, func() {
					p.TextLayout(layout, drawX, drawY, ink)
				})
			}
			if bandEnd < outerRight {
				p.Clip(ui.Rect{X: bandEnd, Y: outerTop, W: outerRight - bandEnd, H: outerH}, 0, func() {
					p.TextLayout(layout, drawX, drawY, base)
				})
			}
			p.AnimationFrameRate(30)
		})
	})
	return host
}
