package motion

import (
	"math"
	"strings"
	"time"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/prop"
)

const (
	// ShimmerPeriodDefault is the default 1.8s cycle period for calm busy
	// status shimmer.
	ShimmerPeriodDefault = 1800 * time.Millisecond
	// ShimmerPeriodFast is the brisker 1.2s cycle period suited to compact
	// processing strips.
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
// text color until Active returns true. Set typography and color fields here
// so layout measurement and painted shimmer match; layout, padding, border,
// and accessibility modifiers chain on the returned ui.Element.
type TextShimmerOptions struct {
	// Active enables the traveling highlight sweep while true (nil means false).
	// When false, text renders statically in BaseColor with zero scheduled frames.
	Active prop.Bool
	// Period sets one full sweep cycle duration (defaults to ShimmerPeriodDefault).
	Period time.Duration
	// Started optionally anchors the sweep phase clock. When zero, the clock
	// anchors when Active becomes true on this mounted instance.
	Started time.Time
	// BaseColor optionally supplies the resting ink (nil or zero defaults to the
	// active theme's TextMuted).
	BaseColor func() s.Color
	// HighlightColor optionally supplies the peak sheen ink (nil or zero defaults
	// to the active theme's Text).
	HighlightColor func() s.Color
	// Font overrides the font family (defaults to the active theme's Font).
	Font string
	// FontSize overrides the font size in DIPs (defaults to the active theme's FontSize).
	FontSize float32
	// FontWeight overrides the font weight (0 uses regular weight).
	FontWeight s.Weight
	// TextAlign aligns shaped lines inside the element bounds.
	TextAlign s.Alignment
	// SingleLine constrains text to one line with overflow clipping/ellipsis.
	SingleLine bool
	// Ellipsis optionally sets the single-line truncation marker (nil or empty
	// defaults to "…" when SingleLine is true).
	Ellipsis prop.Text
	// Spread optionally sets the half-width of the highlight beam in DIPs.
	// When zero or non-positive, Spread adapts cleanly to the measured text width.
	Spread float32
}

type shimmerLayoutKey struct {
	text       string
	ellipsis   string
	fontFamily string
	fontSize   float32
	fontWeight s.Weight
	lang       string
	align      s.Alignment
	dir        ui.Direction
	singleLine bool
	scale      float32
	hasSys     bool
	textGen    uint64
}

type shimmerCache struct {
	key            shimmerLayoutKey
	width          float32
	ready          bool
	aligned        bool
	fallback       bool
	fallbackLayout *ui.TextLayout
	sizeW          float32
	hasBounds      bool
	minX, maxX     float32
	minY, maxY     float32
	paint          func(p *ui.Painter, x, y float32, c s.Color)
}

func hasShimmerInk(r rune) bool {
	switch r {
	case '\u200b', '\u200c', '\u200d', '\u2060', '\ufeff':
		return false
	}
	return !unicode.IsSpace(r)
}

func shimmerFontAttr(key shimmerLayoutKey, includeSingleLine bool) s.Attr {
	attrs := make([]s.Attr, 0, 5)
	if key.fontFamily != "" {
		attrs = append(attrs, s.Font(key.fontFamily))
	}
	if key.fontSize > 0 {
		attrs = append(attrs, s.FontSize(key.fontSize))
	}
	if key.fontWeight > 0 {
		attrs = append(attrs, s.FontWeight(key.fontWeight))
	}
	if includeSingleLine && key.singleLine {
		attrs = append(attrs, s.SingleLine(true))
		if key.ellipsis != "" {
			attrs = append(attrs, s.Ellipsis(key.ellipsis))
		}
	}
	return s.Of(attrs...)
}

func (sc *shimmerCache) ensureLayout(p *ui.Painter, key shimmerLayoutKey, width float32) (fallback bool) {
	if sc.ready && sc.key == key && sc.width == width {
		return sc.fallback
	}

	baseAttr := shimmerFontAttr(key, false)
	var (
		paintFn   func(p *ui.Painter, x, y float32, c s.Color)
		sizeW     float32
		hasBounds bool
		minX      float32
		maxX      float32
		minY      float32
		maxY      float32
		aligned   bool
	)

	recordLayout := func(layoutW float32, lines []struct{ x, y, w, h float32 }) {
		sizeW = layoutW
		if len(lines) == 0 {
			return
		}
		hasBounds = true
		minX = lines[0].x
		maxX = lines[0].x + lines[0].w
		minY = lines[0].y
		maxY = lines[0].y + lines[0].h
		for _, ln := range lines[1:] {
			if ln.x < minX {
				minX = ln.x
			}
			if end := ln.x + ln.w; end > maxX {
				maxX = end
			}
			if ln.y < minY {
				minY = ln.y
			}
			if end := ln.y + ln.h; end > maxY {
				maxY = end
			}
		}
	}

	needNativeFallback := false
	if key.singleLine {
		if key.dir == ui.RightToLeft {
			// Check whether RTL single-line text fits on one line without truncation.
			// When it overflows or contains hard line breaks, delegate to native
			// ui.Text so RTL ellipsis placement stays pixel-identical.
			if strings.ContainsAny(key.text, "\r\n") {
				needNativeFallback = true
			} else {
				unwrapped := p.ShapeText(key.text, baseAttr, 0)
				if width > 0 && unwrapped.Width > width+0.01 || len(unwrapped.Lines) > 1 {
					needNativeFallback = true
				} else {
					layout := ui.ShapeRichTextWith([]ui.Span{{Text: key.text}}, baseAttr, ui.TextShape{
						Width: width,
						Align: key.align,
						RTL:   true,
					})
					if len(layout.Lines) > 1 {
						needNativeFallback = true
					} else {
						aligned = width > 0
						boxes := make([]struct{ x, y, w, h float32 }, len(layout.Lines))
						for i, ln := range layout.Lines {
							boxes[i] = struct{ x, y, w, h float32 }{ln.X, ln.Y, ln.Width, ln.Height}
						}
						recordLayout(layout.Width, boxes)
						paintFn = func(pt *ui.Painter, x, y float32, c s.Color) { pt.Text(layout, x, y, c) }
					}
				}
			}
		} else {
			slAttr := shimmerFontAttr(key, true)
			layout := p.ShapeText(key.text, slAttr, width)
			aligned = false
			boxes := make([]struct{ x, y, w, h float32 }, len(layout.Lines))
			for i, ln := range layout.Lines {
				boxes[i] = struct{ x, y, w, h float32 }{ln.X, ln.Y, ln.Width, ln.Height}
			}
			recordLayout(layout.Width, boxes)
			paintFn = func(pt *ui.Painter, x, y float32, c s.Color) { pt.Text(layout, x, y, c) }
		}
	} else if key.align == s.Start && key.dir == ui.LeftToRight {
		layout := p.ShapeText(key.text, baseAttr, width)
		aligned = width > 0
		boxes := make([]struct{ x, y, w, h float32 }, len(layout.Lines))
		for i, ln := range layout.Lines {
			boxes[i] = struct{ x, y, w, h float32 }{ln.X, ln.Y, ln.Width, ln.Height}
		}
		recordLayout(layout.Width, boxes)
		paintFn = func(pt *ui.Painter, x, y float32, c s.Color) { pt.Text(layout, x, y, c) }
	} else {
		layout := ui.ShapeRichTextWith([]ui.Span{{Text: key.text}}, baseAttr, ui.TextShape{
			Width: width,
			Align: key.align,
			RTL:   key.dir == ui.RightToLeft,
		})
		aligned = width > 0
		boxes := make([]struct{ x, y, w, h float32 }, len(layout.Lines))
		for i, ln := range layout.Lines {
			boxes[i] = struct{ x, y, w, h float32 }{ln.X, ln.Y, ln.Width, ln.Height}
		}
		recordLayout(layout.Width, boxes)
		paintFn = func(pt *ui.Painter, x, y float32, c s.Color) { pt.Text(layout, x, y, c) }
	}

	var fallbackLayout *ui.TextLayout
	if needNativeFallback {
		fallbackLayout = p.ShapeText(key.text, shimmerFontAttr(key, true), width)
	}
	sc.key, sc.width, sc.ready = key, width, true
	sc.aligned, sc.fallback = aligned, needNativeFallback
	sc.fallbackLayout = fallbackLayout
	sc.sizeW = sizeW
	sc.hasBounds = hasBounds
	sc.minX, sc.maxX, sc.minY, sc.maxY = minX, maxX, minY, maxY
	sc.paint = paintFn
	return needNativeFallback
}

func (sc *shimmerCache) drawGeometry(r ui.Rect, align s.Alignment, dir ui.Direction) (drawX, drawY, spanX, spanW, inkTop, inkBottom float32) {
	drawX = r.X
	if !sc.aligned {
		if sc.sizeW < r.W {
			switch align {
			case s.Center:
				drawX = r.X + (r.W-sc.sizeW)/2
			case s.End:
				if dir == ui.RightToLeft {
					drawX = r.X
				} else {
					drawX = r.X + r.W - sc.sizeW
				}
			default:
				if dir == ui.RightToLeft {
					drawX = r.X + r.W - sc.sizeW
				}
			}
		} else if dir == ui.RightToLeft {
			drawX = r.X + r.W - sc.sizeW
		}
	}
	drawY = r.Y
	if !sc.hasBounds {
		return drawX, drawY, r.X, max(r.W, 1), r.Y, r.Y + r.H
	}
	spanLeft := max(r.X, drawX+sc.minX)
	spanRight := min(r.X+r.W, drawX+sc.maxX)
	inkTop = max(r.Y, drawY+sc.minY)
	inkBottom = min(r.Y+r.H, drawY+sc.maxY)
	if spanRight <= spanLeft {
		return drawX, drawY, r.X, max(r.W, 1), r.Y, r.Y + r.H
	}
	if inkBottom <= inkTop {
		inkTop, inkBottom = r.Y, r.Y+r.H
	}
	return drawX, drawY, spanLeft, spanRight - spanLeft, inkTop, inkBottom
}

func resolveShimmerColors(t *ui.Theme, baseOpt, hiOpt s.Color) (base, hi s.Color) {
	base = baseOpt
	if base.A == 0 && t != nil {
		base = t.TextMuted
		if base.A == 0 {
			base = t.Text
		}
	}
	hi = hiOpt
	if hi.A == 0 && t != nil {
		hi = t.Text
	}
	if t != nil {
		base = t.Resolve(base)
		hi = t.Resolve(hi)
	}
	return base, hi
}

func resolveShimmerFont(t *ui.Theme, famOpt string, sizeOpt float32) (fam string, size float32) {
	fam = famOpt
	if fam == "" && t != nil {
		fam = t.Font
	}
	size = sizeOpt
	if !uimath.FinitePositive(size) && t != nil {
		size = t.FontSize
	}
	if !uimath.FinitePositive(size) {
		size = 14
	}
	return fam, size
}

// TextShimmer renders native text with a restrained, smooth raised-cosine
// highlight sweep while Active is true. The sheen glides across individual
// strokes on both short CJK phrases and longer English labels, supports RTL
// sweep direction, keeps a single plain accessible text node, paints without
// view rebuilds or layout, and pauses automatically with zero pending frames
// under ReduceMotion, inactive or hidden windows, disabled ancestors, or
// offscreen clipping.
func TextShimmer[S ui.StringValue](text S, o TextShimmerOptions) ui.Element {
	c := ui.Current()
	readText, _, _ := readers.String(text)
	return mountTextShimmer(c, o, readText, func() ui.Element { return ui.Text(text) })
}

func mountTextShimmer(c *ui.Context, o TextShimmerOptions, readText func() string, textLeaf func() ui.Element) ui.Element {
	period := o.Period
	if period <= 0 {
		period = ShimmerPeriodDefault
	}
	align := o.TextAlign
	if align == 0 {
		align = s.Start
	}
	singleLine := o.SingleLine
	spreadOpt := o.Spread

	reduced := Reduced()
	pace := PaceOf(CadenceAmbient)
	var mountedDir ui.Direction
	readers.Untrack(func() { mountedDir = c.Direction() })

	readEllipsis := func() string {
		if !singleLine {
			return ""
		}
		return prop.TextOr(o.Ellipsis, "…")
	}
	readActive := func() bool { return prop.ReadBool(o.Active) }
	readBaseOpt := func() s.Color {
		if o.BaseColor != nil {
			return o.BaseColor()
		}
		return s.Color{}
	}
	readHiOpt := func() s.Color {
		if o.HighlightColor != nil {
			return o.HighlightColor()
		}
		return s.Color{}
	}

	type shimmerSnapshot struct {
		text     string
		ellipsis string
		hasInk   bool
		active   bool
		reduced  bool
		baseOpt  s.Color
		hiOpt    s.Color
		lang     string
	}

	var lastSnap *shimmerSnapshot
	snap := ui.NewMemoFunc(func() *shimmerSnapshot {
		txt := readText()
		st := &shimmerSnapshot{
			text:     txt,
			ellipsis: readEllipsis(),
			hasInk:   strings.ContainsFunc(txt, hasShimmerInk),
			active:   readActive(),
			reduced:  reduced.Get(),
			baseOpt:  readBaseOpt(),
			hiOpt:    readHiOpt(),
			lang:     c.Locale(),
		}
		lastSnap = st
		return st
	}, func(a, b *shimmerSnapshot) bool { return *a == *b })

	fallbackSig := ui.NewSignal(false).OwnedWrite()
	useCustomPaint := func() bool {
		st := snap.Get()
		return st.active && !st.reduced && st.hasInk && !fallbackSig.Get()
	}

	alive := true

	var (
		cache    shimmerCache
		started  time.Time
		wasOn    bool
		leaf     ui.Element
		dirRow   ui.Element
		dirProbe ui.Element
	)
	ui.OnCleanup(func() {
		alive = false
		cache = shimmerCache{}
	})

	// Isolate the text leaf inside a wrapper box so external Padding/Border/
	// Width modifiers chained on the returned element automatically inset the
	// leaf to the exact content rect shared by both static and active paint.
	host := ui.Box().Style(s.MinWidth(0))
	host.Children(func() {
		// Measure the element's own resolved direction from an out-of-flow 2x1
		// horizontal row whose 1x1 child sits at x+0 in LTR and x+1 in RTL,
		// keeping nested Direction overrides intact across window direction updates.
		dirRow = ui.Row().Style(
			s.Position(s.Absolute), s.Top(0), s.InsetStart(0),
			s.Width(2), s.Height(1),
		).PassThrough(true).IgnoreInput(true).AccessHidden(true)
		dirRow.Children(func() {
			dirProbe = ui.Box().Style(s.Width(1), s.Height(1)).PassThrough(true).IgnoreInput(true).AccessHidden(true)
		})

		leafAttrs := []s.Attr{
			s.MinWidth(0),
			s.TextColor(func() s.Color {
				if useCustomPaint() {
					return s.Transparent
				}
				if base := snap.Get().baseOpt; base.IsSet() {
					return base
				}
				return s.Palette.TextMuted
			}),
		}
		if o.Font != "" {
			leafAttrs = append(leafAttrs, s.Font(o.Font))
		}
		if uimath.FinitePositive(o.FontSize) {
			leafAttrs = append(leafAttrs, s.FontSize(o.FontSize))
		}
		if o.FontWeight > 0 {
			leafAttrs = append(leafAttrs, s.FontWeight(o.FontWeight))
		}
		if o.TextAlign != 0 {
			leafAttrs = append(leafAttrs, s.TextAlign(o.TextAlign))
		}
		if singleLine {
			leafAttrs = append(leafAttrs, s.SingleLine(true))
			if o.Ellipsis != nil {
				leafAttrs = append(leafAttrs, s.Ellipsis(readEllipsis))
			} else {
				leafAttrs = append(leafAttrs, s.Ellipsis("…"))
			}
		}

		leaf = textLeaf().Style(leafAttrs...)
		timer := paintutil.NewRepaintTimer(leaf)

		leaf.Draw(func(p *ui.Painter, r ui.Rect) {
			moving := false
			defer func() {
				if !moving {
					timer.Cancel()
				}
			}()

			st := lastSnap
			if alive {
				st = snap.Peek()
				lastSnap = st
			}
			custom := st != nil && st.active && !st.reduced && st.hasInk
			disabled := p.Disabled()
			clip := p.Visible()
			if !custom {
				wasOn = false
				return
			}
			if c.WindowHidden().Peek() || !paintutil.VisibleOverlap(r, clip) {
				return
			}

			if !dirRow.Valid() || !dirProbe.Valid() {
				return
			}
			dir := mountedDir
			if rb, pb := dirRow.LayoutBounds(), dirProbe.LayoutBounds(); rb.W > 0 && pb.W > 0 {
				if pb.X > rb.X+0.5 {
					dir = ui.RightToLeft
				} else {
					dir = ui.LeftToRight
				}
			}

			t := p.Theme()
			base, hi := resolveShimmerColors(t, st.baseOpt, st.hiOpt)
			fam, sz := resolveShimmerFont(t, o.Font, o.FontSize)

			var (
				hasSys  bool
				textGen uint64
			)
			if sys := c.TextSystem(); sys != nil {
				hasSys = true
				textGen = sys.Generation()
			}
			key := shimmerLayoutKey{
				text:       st.text,
				ellipsis:   st.ellipsis,
				fontFamily: fam,
				fontSize:   sz,
				fontWeight: o.FontWeight,
				lang:       st.lang,
				align:      align,
				dir:        dir,
				singleLine: singleLine,
				scale:      p.Scale(),
				hasSys:     hasSys,
				textGen:    textGen,
			}

			fallback := cache.ensureLayout(p, key, r.W)
			if fallback != fallbackSig.Peek() && alive {
				nextFB := fallback
				c.Post(func() {
					if alive {
						fallbackSig.Set(nextFB)
					}
				})
			}
			if fallback {
				if !fallbackSig.Peek() && cache.fallbackLayout != nil {
					// On the single transition frame into native fallback, paint
					// static ellipsized text so the leaf never flashes blank.
					p.Clip(r, 0, func() {
						p.Text(cache.fallbackLayout, r.X, r.Y, base)
					})
				}
				return
			}
			if fallbackSig.Peek() {
				// Native leaf is still painting while transitioning out of fallback.
				return
			}
			if cache.paint == nil {
				return
			}

			drawX, drawY, spanX, spanW, inkTop, inkBottom := cache.drawGeometry(r, align, dir)
			if disabled || p.ReduceMotion() || !c.WindowActive().Peek() {
				cache.paint(p, drawX, drawY, base)
				return
			}

			vis := intersectRect(r, clip)
			visInkLeft := max(vis.X, spanX)
			visInkRight := min(vis.X+vis.W, spanX+spanW)
			visInkTop := max(vis.Y, inkTop)
			visInkBottom := min(vis.Y+vis.H, inkBottom)

			if base == hi || visInkRight <= visInkLeft || visInkBottom <= visInkTop {
				cache.paint(p, drawX, drawY, base)
				return
			}

			moving = true
			if alive {
				timer.Request(p, BoundedFrameDelay(pace.Peek().EffectiveFPS(p.Accelerated()), 0))
			}
			anchor := o.Started
			if anchor.IsZero() {
				if !wasOn || started.IsZero() {
					started = p.Now()
				}
				anchor = started
			}
			wasOn = true

			elapsed := max(time.Duration(0), p.Now().Sub(anchor))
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
			outerLeft := min(r.X, drawX+cache.minX) - overhang
			outerRight := max(r.X+r.W, drawX+cache.maxX) + overhang
			outerTop := min(r.Y, drawY+cache.minY) - overhang
			outerH := max(r.Y+r.H, drawY+cache.maxY) + overhang - outerTop
			bandStart := float32(math.Floor(float64(max(visInkLeft-overhang, beamX-spread))))
			bandEnd := float32(math.Ceil(float64(min(visInkRight+overhang, beamX+spread))))
			bandStart = max(outerLeft, bandStart)
			bandEnd = min(outerRight, bandEnd)
			if bandEnd <= bandStart {
				cache.paint(p, drawX, drawY, base)
				return
			}
			if bandStart > outerLeft {
				p.Clip(ui.Rect{X: outerLeft, Y: outerTop, W: bandStart - outerLeft, H: outerH}, 0, func() {
					cache.paint(p, drawX, drawY, base)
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
						ink = base.Mix(hi, w)
					}
				}
				p.Clip(ui.Rect{X: bx, Y: outerTop, W: bw, H: outerH}, 0, func() {
					cache.paint(p, drawX, drawY, ink)
				})
			}
			if bandEnd < outerRight {
				p.Clip(ui.Rect{X: bandEnd, Y: outerTop, W: outerRight - bandEnd, H: outerH}, 0, func() {
					cache.paint(p, drawX, drawY, base)
				})
			}
		})
	})

	ui.Effect(func() {
		_ = snap.Get()
		_ = pace.Get()
		_ = fallbackSig.Get()
		_ = c.Theme()
		_ = c.Locale()
		_ = c.Direction()
		leaf.Repaint()
	})

	return host
}
