package motion

import (
	"math"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

const (
	// ShimmerPeriodDefault is the default 1.8s cycle period for calm busy
	// status shimmer (for example "Thinking…" or "思考中…").
	ShimmerPeriodDefault = 1800 * time.Millisecond
	// ShimmerPeriodFast is the brisker 1.2s cycle period suited to compact
	// processing strips such as Recorder.
	ShimmerPeriodFast = 1200 * time.Millisecond

	shimmerMaxSpread         = float32(160)
	shimmerStepGPU           = float32(2)
	shimmerStepSoftware      = float32(4)
	shimmerMaxStripsGPU      = 64
	shimmerMaxStripsSoftware = 32
)

func shimmerSpread(opt, spanW float32) float32 {
	if !uimath.FinitePositive(opt) {
		return min(max(spanW*0.38, 22), 56)
	}
	ceiling := min(max(spanW*1.25, 56), shimmerMaxSpread)
	return min(opt, ceiling)
}

func shimmerStripStep(bandW float32, accelerated bool) float32 {
	step := shimmerStepSoftware
	maxStrips := shimmerMaxStripsSoftware
	if accelerated {
		step = shimmerStepGPU
		maxStrips = shimmerMaxStripsGPU
	}
	if bandW > step*float32(maxStrips) {
		step = float32(math.Ceil(float64(bandW) / float64(maxStrips)))
	}
	return step
}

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

type shimmerLayoutKey struct {
	text, ellipsis string
	font           ui.Font
	align          ui.Align
	dir            ui.Direction
	singleLine     bool
}

type shimmerState struct {
	active       bool
	started      time.Time
	lateDisabled bool
	inkText      string
	hasInk       bool

	// A fallback uses native text until the shaping inputs or available width change.
	fallbackActive bool
	layoutKey      shimmerLayoutKey
	layoutW        float32
	layoutReady    bool
	layout         *ui.TextLayout
	layoutAligned  bool
	layoutFallback bool
	layoutSizeW    float32
	hasBounds      bool
	minX, maxX     float32
	minY, maxY     float32
}

func hasShimmerInk(r rune) bool {
	switch r {
	case '\u200b', '\u200c', '\u200d', '\u2060', '\ufeff':
		return false
	}
	return !unicode.IsSpace(r)
}

func (key shimmerLayoutKey) plainLayout(width float32) *ui.TextLayout {
	if key.align != ui.Start || key.dir != ui.LeftToRight {
		return nil
	}
	if !key.singleLine {
		return ui.ShapeText(key.text, key.font, width)
	}
	if strings.ContainsAny(key.text, "\r\n") {
		return nil
	}
	// Check the natural width before wrapping a potentially long label.
	layout := ui.ShapeText(key.text, key.font, 0)
	if width > 0 {
		if w, _ := layout.Size(); w > width {
			return nil
		}
		// The available width positions bidi paragraphs even when they fit.
		layout = ui.ShapeText(key.text, key.font, width)
	}
	if len(layout.Lines()) != 1 {
		return nil
	}
	return layout
}

func (st *shimmerState) ensureLayout(key shimmerLayoutKey, width float32) (*ui.TextLayout, bool) {
	if st.layoutReady && st.layoutKey == key && st.layoutW == width {
		return st.layout, st.layoutFallback
	}
	layout := key.plainLayout(width)
	aligned, fallback := width > 0, false
	if layout == nil {
		layout, aligned, fallback = shapeShimmerLayout(key.text, key.font, width, key.align, key.dir, key.singleLine, key.ellipsis)
	}
	st.layoutKey, st.layoutW, st.layoutReady = key, width, true
	st.layout, st.layoutAligned, st.layoutFallback = layout, aligned, fallback
	st.layoutSizeW = 0
	st.hasBounds = false
	st.minX, st.maxX, st.minY, st.maxY = 0, 0, 0, 0
	if layout != nil {
		st.layoutSizeW, _ = layout.Size()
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
	return st.layout, st.layoutFallback
}

func (st *shimmerState) drawGeometry(r ui.Rect, align ui.Align, dir ui.Direction) (drawX, drawY, spanX, spanW, inkTop, inkBottom float32) {
	drawX = r.X
	if !st.layoutAligned {
		if st.layoutSizeW < r.W {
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
		} else if dir == ui.RightToLeft {
			drawX = r.X + r.W - st.layoutSizeW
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
	if !uimath.FinitePositive(fontSize) {
		fontSize = t.FontSize
	}
	if !uimath.FinitePositive(fontSize) {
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
	if text != st.inkText {
		st.inkText, st.hasInk = text, strings.ContainsFunc(text, hasShimmerInk)
	}
	key := shimmerLayoutKey{text: text, font: font, align: align, dir: dir, singleLine: singleLine, ellipsis: ellipsis}
	if st.layoutReady && st.layoutKey != key {
		st.layoutKey = shimmerLayoutKey{}
		st.layout = nil
		st.layoutReady, st.fallbackActive = false, false
	}

	disabledNow := host.IsDisabled()
	if disabledNow {
		st.lateDisabled = true
	}
	reduced := Reduced(c, o.ReduceMotion)
	buildFallback := shimmerNeedsBuildFallback(text, singleLine)
	canShimmer := o.Active && !reduced && !st.lateDisabled && !c.WindowHidden() && c.WindowActive() && st.hasInk && !buildFallback
	if !canShimmer && shimmerNeedsWidthProbe(singleLine) {
		st.layout = nil
		st.layoutReady, st.layoutFallback, st.fallbackActive = false, false, false
	}
	probing := canShimmer && shimmerNeedsWidthProbe(singleLine) && (!st.layoutReady || st.layoutFallback)
	paused := !canShimmer || st.fallbackActive || probing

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
			if st.lateDisabled && !disabledNow {
				watch := paintutil.BindDisabledWatch(c, leaf)
				leaf.Draw(func(_ *ui.Painter, _ ui.Rect) { watch.Sample(c, &st.lateDisabled) })
			} else if canShimmer {
				watch := paintutil.BindDisabledWatch(c, leaf)
				services := c.Services()
				leaf.Draw(func(p *ui.Painter, r ui.Rect) {
					disabled, _ := watch.Sample(c, &st.lateDisabled)
					if disabled || c.WindowHidden() || !paintutil.VisibleOverlap(r, p.Visible()) {
						return
					}
					if !st.layoutReady || r.W != st.layoutW {
						layout, fallback := st.ensureLayout(key, r.W)
						if fallback || layout == nil {
							st.fallbackActive = true
						} else {
							st.fallbackActive = false
							services.Invalidate()
						}
					}
				})
			}
			return
		}

		leaf.TextColor(ui.Transparent)
		watch := paintutil.BindDisabledWatch(c, leaf)
		services := c.Services()
		pace := PaceOf(c, CadenceAmbient)
		leaf.Draw(func(p *ui.Painter, r ui.Rect) {
			disabled, _ := watch.Sample(c, &st.lateDisabled)
			clip := p.Visible()
			if c.WindowHidden() || !paintutil.VisibleOverlap(r, clip) {
				return
			}
			prevLayout, prevAligned, prevSizeW := st.layout, st.layoutAligned, st.layoutSizeW
			if !st.layoutReady || st.layoutKey != key {
				prevLayout = nil
			}
			layout, fallback := st.ensureLayout(key, r.W)
			if fallback || layout == nil {
				if !disabled {
					st.fallbackActive = true
					services.Invalidate()
				}
				if prevLayout != nil {
					drawX := r.X
					if !prevAligned && dir == ui.RightToLeft && prevSizeW > r.W {
						drawX = r.X + r.W - prevSizeW
					}
					p.Clip(r, 0, func() {
						p.TextLayout(prevLayout, drawX, r.Y, base)
					})
				}
				return
			}
			drawX, drawY, spanX, spanW, inkTop, inkBottom := st.drawGeometry(r, align, dir)
			if disabled || !c.WindowActive() {
				p.TextLayout(layout, drawX, drawY, base)
				return
			}
			vis := intersectRect(r, clip)

			visInkLeft := max(vis.X, spanX)
			visInkRight := min(vis.X+vis.W, spanX+spanW)
			visInkTop := max(vis.Y, inkTop)
			visInkBottom := min(vis.Y+vis.H, inkBottom)

			if base == highlight || visInkRight <= visInkLeft || visInkBottom <= visInkTop {
				p.TextLayout(layout, drawX, drawY, base)
				return
			}

			elapsed := max(time.Duration(0), p.Now().Sub(started))
			phase := float32(elapsed%period) / float32(period)
			spread := shimmerSpread(spreadOpt, spanW)
			startEdge := -spread * 0.65
			endEdge := spanW + spread*1.20
			travel := startEdge + phase*(endEdge-startEdge)
			beamX := spanX + travel
			if dir == ui.RightToLeft {
				beamX = spanX + spanW - travel
			}

			// Include glyph overhang outside the text box and paint each strip
			// once to preserve anti-aliased edges.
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
				RequestFrame(p, pace)
				return
			}
			if bandStart > outerLeft {
				p.Clip(ui.Rect{X: outerLeft, Y: outerTop, W: bandStart - outerLeft, H: outerH}, 0, func() {
					p.TextLayout(layout, drawX, drawY, base)
				})
			}
			step := shimmerStripStep(bandEnd-bandStart, p.Accelerated())
			for bx := bandStart; bx < bandEnd; bx += step {
				bw := min(step, bandEnd-bx)
				if bw <= 0 {
					continue
				}
				cx := bx + bw*0.5
				dist := uimath.Abs32(cx - beamX)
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
			RequestFrame(p, pace)
		})
	})
	return host
}
