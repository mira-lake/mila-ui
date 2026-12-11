package working

import (
	"math"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	workingWordEnter    = 260 * time.Millisecond
	workingWordExit     = 64 * time.Millisecond
	workingWordReveal   = 64 * time.Millisecond
	workingHandoffInk   = float32(.20)
	workingWordStagger  = 100 * time.Millisecond
	workingDotLeadSpace = float32(3)
	// Fixed physical wave timings (in milliseconds) keep single-character hop
	// and per-glyph travel speed identical across Working, Thinking, and
	// varying label lengths; each new wave waits for the shared breathing
	// clock to restart (2.2s Working / 2.85s Thinking).
	workingWordStartMs   = 170.0
	workingLetterStepMs  = 90.0
	workingWordMaxSpanMs = 720.0
	workingHopDurMs      = 500.0
	workingDotLeadMs     = 160.0
	workingDotGapMs      = 160.0
	workingDotDurMs      = 360.0
)

type letterPose struct {
	Opacity, OffsetY, Blur float32
}

type wordStyle struct {
	family, language string
	size             float32
	rtl              bool
}

func (f wordStyle) attrs() s.Attr {
	return s.Of(s.Font(f.family), s.FontSize(f.size), s.FontWeight(500), s.SingleLine(true), s.Ellipsis("…"))
}

type shapedLine struct {
	width, height, x, baseline float32
	rtl, truncated             bool
	draw                       func(*ui.Painter, float32, float32, s.Color, []letterPose)
}

// Shape the whole line in the window's text system. A private line header
// selects consecutive glyphs from the original visual order, preserving the
// font fallback, ligatures, kerning, mark offsets and bidirectional runs.
// Neither the shared layout nor its glyphs are changed.
func shapeLine(c *ui.Context, text string, font wordStyle, width float32, order []int) shapedLine {
	attrs := font.attrs()
	layout := c.ShapeText(text, attrs, width)
	if font.rtl {
		params := layout.Params
		params.RTL = true
		layout = c.TextSystem().Layout(params)
	}
	if len(layout.Lines) == 0 {
		return shapedLine{}
	}
	line := layout.Lines[0]
	// A right-to-left container aligns even a Latin paragraph to the
	// right. ShapeText otherwise starts it at the paragraph's own edge.
	var inset float32
	if font.rtl && !line.RTL && width > 0 {
		inset = width - line.Width
	}
	result := shapedLine{width: line.Width, height: layout.Height, x: line.X + inset, baseline: line.Baseline, rtl: line.RTL, truncated: layout.Truncated}
	part := *layout
	part.Lines = slices.Clone(layout.Lines[:1])
	// Ellipsis glyphs can point just past the last visible cluster.
	ordinal := func(i int) int {
		return order[min(max(line.Glyphs[i].Cluster, 0), len(order)-1)]
	}
	result.draw = func(p *ui.Painter, x, y float32, ink s.Color, poses []letterPose) {
		x += inset
		for start := 0; start < len(line.Glyphs) && len(poses) > 0; {
			pose := poses[ordinal(start)]
			end := start + 1
			for end < len(line.Glyphs) && poses[ordinal(end)] == pose {
				end++
			}
			part.Lines[0].Glyphs = line.Glyphs[start:end]
			if pose.Opacity > 0 {
				paint := func(dx, dy, weight float32) {
					color := ink.Alpha(pose.Opacity * weight)
					if dx == 0 && dy == 0 {
						p.Text(&part, x, y, color)
						return
					}
					p.Transform(ui.Translation(dx, dy), func() { p.Text(&part, x, y, color) })
				}
				if pose.Blur > 0 {
					// A small separable softening kernel only during handoff.
					for j, wy := range [...]float32{.25, .5, .25} {
						for i, wx := range [...]float32{.25, .5, .25} {
							paint(float32(i-1)*pose.Blur, pose.OffsetY+float32(j-1)*pose.Blur, wx*wy)
						}
					}
				} else {
					paint(0, pose.OffsetY, 1)
				}
			}
			start = end
		}
	}
	return result
}

type workingWord struct {
	text                      string
	font                      wordStyle
	shapedWidth               float32
	line, dots                shapedLine
	order                     []int
	poses, exit               []letterPose
	dotPoses, dotExit         [3]letterPose
	wordCount                 int
	trailingDots, dotsVisible bool
	ink                       s.Color
}

func extraDots(text string) bool {
	return text != "" && !strings.HasSuffix(text, "...") && !strings.HasSuffix(text, "…") && !strings.ContainsAny(text, "\r\n")
}

func newWorkingWord(c *ui.Context, text string, font wordStyle) *workingWord {
	w := &workingWord{text: text, font: font}
	layout := c.ShapeText(text, font.attrs(), 0)
	w.order = make([]int, len(layout.Runes))
	for i := 0; i < len(w.order); {
		end := layout.NextBoundary(i)
		for ; i < end; i++ {
			w.order[i] = w.wordCount
		}
		w.wordCount++
	}
	w.poses = make([]letterPose, w.wordCount)
	if strings.HasSuffix(text, "...") && w.wordCount >= 3 {
		w.trailingDots = true
		w.wordCount -= 3
	}
	return w
}

func (w *workingWord) reshape(c *ui.Context, width float32) {
	if width <= 0 || w.shapedWidth == width {
		return
	}
	w.shapedWidth = width
	w.line = shapeLine(c, w.text, w.font, width, w.order)
	if w.dots.draw == nil && extraDots(w.text) {
		f := w.font
		f.rtl = w.line.rtl
		w.dots = shapeLine(c, "...", f, 0, []int{0, 1, 2})
	}
}

func (w *workingWord) dotsFit() bool {
	if w.dots.draw == nil || w.line.truncated {
		return false
	}
	if w.line.rtl {
		return w.line.x >= workingDotLeadSpace+w.dots.width
	}
	if w.font.rtl {
		return w.line.width+workingDotLeadSpace+w.dots.width+1 <= w.shapedWidth
	}
	return w.line.x+w.line.width+workingDotLeadSpace+w.dots.width+1 <= w.shapedWidth
}

func (w *workingWord) paint(p *ui.Painter, r ui.Rect) {
	x0, y := r.X, r.Y+(r.H-w.line.height)/2
	dots := w.dotsVisible && w.dotsFit()
	// In a right-aligned Latin status, align the word and dots as a unit.
	if dots && w.font.rtl && !w.line.rtl {
		x0 -= workingDotLeadSpace + w.dots.width
	}
	if w.line.draw != nil {
		w.line.draw(p, x0, y, w.ink, w.poses)
	}
	if dots {
		x := x0 + w.line.x + w.line.width + workingDotLeadSpace
		if w.line.rtl {
			x = x0 + w.line.x - workingDotLeadSpace - w.dots.width
		}
		w.dots.draw(p, x, y+w.line.baseline-w.dots.baseline, w.ink, w.dotPoses[:])
	}
}

type workingStatusMotion struct {
	current, previous *workingWord
	last, changed     time.Time
	entering          bool
	fade              workingAfterglow
}

func (m *workingStatusMotion) pause() {
	m.current, m.previous, m.entering = nil, nil, false
	m.fade = workingAfterglow{}
}

func workingStatusText(host ui.Element, state ui.Reader[barState], clock *workingBarClock, tokens ui.Reader[*theme.Tokens]) ui.Reader[float32] {
	c := ui.Current()
	text := func() string { return state.Get().status }
	type statusState struct {
		barState
		font wordStyle
	}
	// Use one font for measurement and painting, including the frame before
	// a queued subtree palette update is applied.
	font := ui.NewMemo(func() wordStyle {
		typography := tokens.Get().Typography
		var rtl bool
		// Follow the window and resolve any local override in the row's scope.
		_ = c.Direction()
		host.Children(func() { rtl = ui.Untrack(c.Direction) == ui.RightToLeft })
		return wordStyle{typography.UIFont, c.Locale(), typography.Body, rtl}
	})
	snap := ui.NewMemo(func() statusState {
		return statusState{state.Get(), font.Get()}
	})
	preferred := ui.NewMemo(func() float32 {
		b := snap.Get()
		if b.status == "" {
			return 0
		}
		attr := b.font.attrs()
		w := c.ShapeText(b.status, attr, 0).Width + 1
		if b.active && extraDots(b.status) {
			w += workingDotLeadSpace + c.ShapeText("...", attr, 0).Width
		}
		return float32(math.Ceil(float64(w)))
	})
	// Keep a single native label for layout, truncation, tooltip and access.
	leaf := ui.Text(text).Role(ui.RoleStatus).Tooltip(text).Style(s.TextColor(s.Transparent), s.MinWidth(0), s.Shrink(1), s.Overflow(s.ClipX), s.Dynamic(func() s.Attr {
		b := snap.Get()
		if b.hasMetrics {
			return s.Of(b.font.attrs(), s.Width(preferred.Get()))
		}
		return s.Of(b.font.attrs(), s.Grow(1))
	}))
	var m workingStatusMotion
	bindPaint(leaf, snap, m.pause, func(p *ui.Painter, r ui.Rect, t *theme.Tokens, b statusState, allowed bool) paintRate {
		animate := allowed && !b.reduced && b.animate
		now := p.Now()
		sameStyle := m.current != nil && m.current.font == b.font
		if !animate || !sameStyle || b.status == "" {
			m.previous, m.entering = nil, false
		}
		if !sameStyle || m.current.text != b.status {
			m.entering = animate && b.status != "" && sameStyle && m.current.text != ""
			if m.previous == nil {
				m.changed = now
				if m.entering {
					m.previous = m.current
					m.previous.exit = slices.Clone(m.previous.poses)
					m.previous.dotExit = m.previous.dotPoses
				}
			}
			m.current = newWorkingWord(c, b.status, b.font)
		}
		m.current.ink = b.statusInk(t)
		m.current.reshape(c, r.W)
		if m.previous != nil {
			m.previous.reshape(c, r.W)
		}
		return m.paint(p, r, b.active, b.thinking, animate, clock)
	})
	return preferred
}

func (m *workingStatusMotion) paint(p *ui.Painter, r ui.Rect, active, thinking, animate bool, clock *workingBarClock) paintRate {
	now := p.Now()
	dt := now.Sub(m.last)
	stale := dt > 250*time.Millisecond
	// A fresh host change can follow a long visible wait. Skip old/hidden
	// animation time without suppressing the transition requested this frame.
	if !animate || stale && (now.Sub(m.changed) > 250*time.Millisecond || now.Before(m.changed)) {
		m.previous, m.entering = nil, false
	}
	if !animate || stale {
		m.fade = workingAfterglow{}
	}
	period := workingRipplePeriod
	hopHeight, restDim := float32(1.75), float32(.18)
	if thinking {
		period = thinkingRipplePeriod
		hopHeight, restDim = 1.30, .15
	}
	moving := active && animate
	phase := clock.step(now, period, moving, animate)
	m.last = now
	glow := m.fade.Step(now, moving, animate)
	elapsed := now.Sub(m.changed)
	if m.entering && elapsed >= workingWordEnter+workingWordStagger {
		m.entering = false
	}
	enterInk := float32(1)
	if m.entering {
		// Hand the slot over at low ink without a blank frame or two words
		// painted together. Only the spring staggers by grapheme.
		enterInk = 0
		if elapsed >= workingWordExit {
			t := workingSmoothstep(float32(elapsed-workingWordExit) / float32(workingWordReveal))
			enterInk = workingHandoffInk + (1-workingHandoffInk)*t
		}
	}
	wordCount := m.current.wordCount
	periodMs := float64(period) / float64(time.Millisecond)
	cycleMs := phase * periodMs
	letterStepMs := min(workingLetterStepMs, workingWordMaxSpanMs/float64(max(wordCount-1, 1)))
	dotStartMs := workingWordStartMs
	if wordCount > 0 {
		dotStartMs = workingWordStartMs + float64(wordCount-1)*letterStepMs + workingDotLeadMs
	}
	enterStep := min(20*time.Millisecond, workingWordStagger/time.Duration(max(len(m.current.poses)-1, 1)))
	for i := range m.current.poses {
		ordinal := i
		var pose letterPose
		if m.current.trailingDots && ordinal >= wordCount {
			pose = workingDotPose(cycleMs, dotStartMs, periodMs, ordinal-wordCount, glow, thinking, false)
		} else {
			lift := workingPulse(cycleMs, workingWordStartMs+float64(ordinal)*letterStepMs, periodMs, workingHopDurMs)
			pose = letterPose{
				Opacity: 1 - restDim*(1-lift)*glow,
				OffsetY: -hopHeight * lift * glow,
			}
		}
		if m.entering {
			t := min(max(float32(elapsed-time.Duration(ordinal)*enterStep)/float32(workingWordEnter), 0), 1)
			offY, blur := workingPopInPose(t)
			pose.Opacity *= enterInk
			pose.OffsetY += offY
			pose.Blur = max(pose.Blur, blur)
		}
		m.current.poses[i] = pose
	}
	m.current.dotsVisible = m.current.dotsFit() && glow > 0 && enterInk > 0
	if m.current.dotsVisible {
		for d := range 3 {
			pose := workingDotPose(cycleMs, dotStartMs, periodMs, d, glow, thinking, true)
			pose.Opacity *= enterInk
			m.current.dotPoses[d] = pose
		}
	}
	if elapsed >= workingWordExit {
		m.previous = nil
	}
	visible := m.current
	if prev := m.previous; prev != nil {
		visible = prev
		t := min(max(float32(elapsed)/float32(workingWordExit), 0), 1)
		opacity := workingHandoffInk + (1-workingHandoffInk)*(1-workingSmoothstep(t))
		blur := float32(math.Floor(float64(1.5*t)*4)) / 4
		fade := func(start letterPose) letterPose {
			return letterPose{Opacity: start.Opacity * opacity, OffsetY: start.OffsetY - 3*t, Blur: max(start.Blur, blur)}
		}
		for i, start := range prev.exit {
			prev.poses[i] = fade(start)
		}
		for i, start := range prev.dotExit {
			prev.dotPoses[i] = fade(start)
		}
	}
	p.Clip(ui.Rect{X: r.X, Y: r.Y - 12, W: r.W, H: r.H + 24}, 0, func() { visible.paint(p, r) })
	if m.entering || m.previous != nil {
		return interactive
	}
	if len(m.current.poses) > 0 {
		return glowRate(moving, glow)
	}
	return quiet
}

func workingSmoothstep(t float32) float32 {
	t = min(max(t, 0), 1)
	return t * t * (3 - 2*t)
}

func workingPulse(cycleMs, startMs, periodMs, durationMs float64) float32 {
	if !(periodMs > 0) {
		return 0
	}
	delta := math.Mod(cycleMs-startMs+periodMs, periodMs)
	if !(delta > 0 && delta < durationMs) {
		return 0
	}
	u := delta / durationMs
	if u < .38 {
		return float32(math.Sin(u / .38 * math.Pi / 2))
	}
	return float32(.5 * (1 + math.Cos((u-.38)/.62*math.Pi)))
}

func workingDotPose(cycleMs, dotStartMs, periodMs float64, dot int, glow float32, thinking, decorative bool) letterPose {
	if glow <= 0 {
		if decorative {
			return letterPose{}
		}
		return letterPose{Opacity: 1}
	}
	pulse := workingPulse(cycleMs, dotStartMs+float64(dot)*workingDotGapMs, periodMs, workingDotDurMs)
	// Keep all three dots quietly anchored in muted gray and highlight one dot
	// to crisp primary ink at a time as the status wave glides out of the word.
	rest, span := float32(.28), float32(.72)
	if thinking {
		rest, span = .26, .66
	}
	op := rest + span*pulse
	if decorative {
		return letterPose{Opacity: op * glow}
	}
	return letterPose{Opacity: 1 - (1-op)*glow}
}

func workingPopInPose(t float32) (offsetY, blur float32) {
	if t <= 0 {
		return 4.5, 1.25
	}
	if t >= 1 {
		return 0, 0
	}
	offsetY = float32(4.5 * math.Pow(float64(1-t), 1.6) * math.Cos(1.45*math.Pi*float64(t)))
	if t < .45 {
		b := 1 - t/.45
		blur = float32(math.Floor(float64(1.25*b*b)*4)) / 4
	}
	return offsetY, blur
}
