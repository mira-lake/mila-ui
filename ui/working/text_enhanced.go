//go:build mila_enhanced

package working

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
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

type workingWord struct {
	text            string
	font            ui.Font
	direction       ui.Direction
	naturalW        float32
	shapedWidth     float32
	frame           ui.TextMotionFrame
	layout          *ui.TextLayout
	order           []int
	count           int
	wordCount       int
	trailingDots    int
	wordW, wordH    float32
	lineRect        ui.Rect
	lineRTL         bool
	hasLine         bool
	wordBaseline    float32
	extraDots       bool
	dotsVisible     bool
	dotsFrame       ui.TextMotionFrame
	dotsLayout      *ui.TextLayout
	dotsW, dotsH    float32
	dotsBaseline    float32
	hasDotsBaseline bool
	exit            []ui.TextGlyphMotion
	dotsExit        []ui.TextGlyphMotion
	ink             ui.Color
}

func newWorkingWord(text string, font ui.Font, direction ui.Direction) *workingWord {
	w := &workingWord{text: text, font: font, direction: direction}
	w.frame.Glyphs = make([]ui.TextGlyphMotion, utf8.RuneCountInString(text))
	w.order = make([]int, len(w.frame.Glyphs))
	w.reshape(0)
	w.naturalW = w.wordW
	// Native grapheme boundaries keep combining marks and emoji sequences in
	// one pose. Shaping still sees the complete word, including ligatures/bidi.
	unit, ordinal, index := 0, 0, 0
	next := w.layout.NextBoundary(0)
	for _, r := range text {
		if unit >= next {
			ordinal++
			next = w.layout.NextBoundary(unit)
		}
		w.order[index] = ordinal
		w.frame.Glyphs[index].Opacity = 1
		unit += utf16.RuneLen(r)
		index++
	}
	if index > 0 {
		w.count = ordinal + 1
	}
	w.wordCount = w.count
	if strings.HasSuffix(text, "...") && w.count >= 3 {
		w.trailingDots = 3
		w.wordCount = w.count - 3
	}
	if text != "" && w.trailingDots == 0 && !strings.HasSuffix(text, "…") && !strings.ContainsRune(text, '\n') {
		dotDir := direction
		if w.hasLine {
			if w.lineRTL {
				dotDir = ui.RightToLeft
			} else {
				dotDir = ui.LeftToRight
			}
		}
		w.dotsFrame.Glyphs = make([]ui.TextGlyphMotion, 3)
		w.dotsLayout = ui.ShapeRichTextWith([]ui.Span{{Text: "...", Motion: &w.dotsFrame}}, font, ui.TextShape{
			MaxLines: 1, Direction: dotDir,
		})
		w.dotsW, w.dotsH = w.dotsLayout.Size()
		if lines := w.dotsLayout.Lines(); len(lines) > 0 {
			w.dotsBaseline = lines[0].Baseline
			w.hasDotsBaseline = true
		}
		w.extraDots = true
	}
	return w
}

func (w *workingWord) preferredWidth(withDots bool) float32 {
	if w.text == "" {
		return 0
	}
	pref := w.naturalW + 1
	if withDots && w.dotsLayout != nil {
		pref += workingDotLeadSpace + w.dotsW
	}
	return float32(math.Ceil(float64(pref)))
}

func (w *workingWord) reshape(width float32) {
	if width < 0 {
		width = 0
	}
	w.shapedWidth = width
	w.layout = ui.ShapeRichTextWith([]ui.Span{{Text: w.text, Motion: &w.frame}}, w.font, ui.TextShape{
		Width: width, MaxLines: 1, Ellipsis: "…", Direction: w.direction,
	})
	w.wordW, w.wordH = w.layout.Size()
	w.hasLine = false
	if lines := w.layout.Lines(); len(lines) > 0 {
		w.lineRect = lines[0].Rect
		w.lineRTL = lines[0].RTL
		w.wordBaseline = lines[0].Baseline
		w.hasLine = true
	}
	if width > 0 {
		w.updateExtraDotsFit(width)
	}
}

func (w *workingWord) updateExtraDotsFit(width float32) {
	if w.dotsLayout == nil {
		w.extraDots = false
		return
	}
	if w.hasLine {
		if w.lineRTL {
			w.extraDots = w.lineRect.X-workingDotLeadSpace-w.dotsW >= 0
		} else {
			w.extraDots = w.lineRect.X+w.lineRect.W+workingDotLeadSpace+w.dotsW+1 <= width
		}
		return
	}
	w.extraDots = w.wordW+workingDotLeadSpace+w.dotsW+1 <= width
}

func (w *workingWord) dotOrigin(r ui.Rect) (x, y float32) {
	if w.hasLine {
		if w.lineRTL {
			x = r.X + w.lineRect.X - workingDotLeadSpace - w.dotsW
		} else {
			x = r.X + w.lineRect.X + w.lineRect.W + workingDotLeadSpace
		}
	} else {
		x = r.X + w.wordW + workingDotLeadSpace
		if w.direction == ui.RightToLeft {
			x = r.X + r.W - w.wordW - w.dotsW - workingDotLeadSpace
		}
	}
	if w.hasLine && w.hasDotsBaseline {
		wordY := r.Y + (r.H-w.wordH)/2
		return x, wordY + w.wordBaseline - w.dotsBaseline
	}
	return x, r.Y + (r.H-w.dotsH)/2
}

type workingStatusMotion struct {
	current, previous          *workingWord
	last, changed              time.Time
	phase                      float64
	moving, entering, showDots bool
	fade                       workingAfterglow
}

func workingStatusText(c *ui.Context, text string, ink ui.Color, active, thinking, animate, transition, hasMetrics bool, clock *workingBarClock) ui.Element {
	tok := theme.TokensOf(c)
	ambientPace := motion.PaceOf(c, motion.CadenceAmbient)
	enterPace := motion.PaceOf(c, motion.CadenceInteractive)
	frame := &ui.TextMotionFrame{}
	root := ui.RichText(c, ui.Span{Text: text, Motion: frame})
	m := ui.Local(root, "status-motion", func() workingStatusMotion { return workingStatusMotion{} })
	font := ui.Font{Family: tok.Typography.UIFont, Size: tok.Typography.Body, Weight: 500, Lang: c.Locale()}
	direction := c.Direction()
	sameStyle := m.current != nil && m.current.font == font && m.current.direction == direction
	if !transition {
		m.previous, m.entering = nil, false
	}
	if !sameStyle || m.current.text != text {
		m.entering = transition && text != "" && sameStyle && m.current.text != ""
		if !m.entering {
			m.previous = nil
			m.changed = c.Now()
		} else if m.previous == nil {
			// If an exit is already visible, it keeps its original deadline.
			// The latest incoming label takes the next turn in that slot.
			m.changed = c.Now()
			m.previous = m.current
			m.previous.exit = append(m.previous.exit[:0], m.previous.frame.Glyphs...)
			if m.previous.dotsVisible && len(m.previous.dotsFrame.Glyphs) > 0 {
				m.previous.dotsExit = append(m.previous.dotsExit[:0], m.previous.dotsFrame.Glyphs...)
			} else {
				m.previous.dotsExit = m.previous.dotsExit[:0]
			}
		}
		m.current = newWorkingWord(text, font, direction)
		m.showDots = active
	}
	m.current.ink = ink
	*frame = m.current.frame
	if hasMetrics {
		if pref := m.current.preferredWidth(active || m.showDots); pref > 0 {
			root.Width(pref)
		}
	} else {
		root.Grow(1)
	}
	return root.TextColor(ink).ClipX().Draw(func(p *ui.Painter, r ui.Rect) {
		if !workingPaintVisible(c, p, r) {
			m.previous, m.entering = nil, false
			m.moving, m.fade = false, workingAfterglow{}
			frame.Active = false
			return
		}
		frame.Active = m.paint(p, r, active, thinking, animate && workingPaintEnabled(root), clock)
		if frame.Active {
			pace := ambientPace
			if m.entering || m.previous != nil {
				pace = enterPace
			}
			frame.FrameRate = pace.EffectiveFPS(p.Accelerated())
			motion.RequestFrame(p, pace)
		}
	})
}

func (m *workingStatusMotion) paint(p *ui.Painter, r ui.Rect, active, thinking, animate bool, clock *workingBarClock) bool {
	if r.W > 0 {
		if uimath.Abs32(r.W-m.current.shapedWidth) > .5 {
			m.current.reshape(r.W)
		}
		if m.previous != nil && uimath.Abs32(r.W-m.previous.shapedWidth) > .5 {
			m.previous.reshape(r.W)
		}
	}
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
		m.showDots = false
	}
	period := workingWavePeriod
	hopHeight, restDim := float32(1.75), float32(.18)
	if thinking {
		period = thinkingWavePeriod
		hopHeight, restDim = 1.30, .15
	}
	moving := active && animate
	if clock != nil {
		m.phase = clock.step(now, period, moving, animate)
		if moving {
			m.showDots = true
		}
	} else if moving {
		if !m.moving && m.fade == (workingAfterglow{}) {
			m.phase = 0
		} else if m.moving && dt > 0 && dt <= 250*time.Millisecond {
			m.phase = math.Mod(m.phase+float64(dt)/float64(period), 1)
		}
		m.showDots = true
	}
	m.last, m.moving = now, moving
	glow := m.fade.Step(now, moving, animate)
	if glow == 0 {
		m.showDots = false
	}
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
	cycleMs := m.phase * periodMs
	letterStepMs := min(workingLetterStepMs, workingWordMaxSpanMs/float64(max(wordCount-1, 1)))
	dotStartMs := workingWordStartMs
	if wordCount > 0 {
		dotStartMs = workingWordStartMs + float64(wordCount-1)*letterStepMs + workingDotLeadMs
	}
	enterStep := min(20*time.Millisecond, workingWordStagger/time.Duration(max(m.current.count-1, 1)))
	for i := range m.current.frame.Glyphs {
		ordinal := m.current.order[i]
		var pose ui.TextGlyphMotion
		if m.current.trailingDots > 0 && ordinal >= wordCount {
			pose = workingDotPose(cycleMs, dotStartMs, periodMs, ordinal-wordCount, glow, thinking, false)
		} else {
			lift := workingPulse(cycleMs, workingWordStartMs+float64(ordinal)*letterStepMs, periodMs, workingHopDurMs)
			pose = ui.TextGlyphMotion{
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
		m.current.frame.Glyphs[i] = pose
	}
	m.current.dotsVisible = false
	paintCurrentDots := false
	if m.current.extraDots && m.showDots && glow > 0 {
		for d := range 3 {
			pose := workingDotPose(cycleMs, dotStartMs, periodMs, d, glow, thinking, true)
			pose.Opacity *= enterInk
			m.current.dotsFrame.Glyphs[d] = pose
			if pose.Opacity > 0 {
				paintCurrentDots = true
			}
		}
		m.current.dotsVisible = paintCurrentDots
	}
	paintPrevious := false
	paintPreviousDots := false
	if m.previous != nil {
		if elapsed >= workingWordExit {
			m.previous = nil
		} else {
			paintPrevious = true
			t := min(max(float32(elapsed)/float32(workingWordExit), 0), 1)
			opacity := workingHandoffInk + (1-workingHandoffInk)*(1-workingSmoothstep(t))
			blur := float32(math.Floor(float64(1.5*t)*4)) / 4
			for i := range m.previous.frame.Glyphs {
				start := m.previous.exit[i]
				m.previous.frame.Glyphs[i] = ui.TextGlyphMotion{Opacity: start.Opacity * opacity, OffsetY: start.OffsetY - 3*t, Blur: max(start.Blur, blur)}
			}
			if m.previous.dotsLayout != nil && len(m.previous.dotsExit) == len(m.previous.dotsFrame.Glyphs) && len(m.previous.dotsExit) > 0 {
				for d := range m.previous.dotsFrame.Glyphs {
					start := m.previous.dotsExit[d]
					m.previous.dotsFrame.Glyphs[d] = ui.TextGlyphMotion{Opacity: start.Opacity * opacity, OffsetY: start.OffsetY - 3*t, Blur: max(start.Blur, blur)}
					if m.previous.dotsFrame.Glyphs[d].Opacity > 0 {
						paintPreviousDots = true
					}
				}
			}
		}
	}
	if r.W > 0 && (paintCurrentDots || paintPrevious) {
		p.Clip(ui.Rect{X: r.X, Y: r.Y - 12, W: r.W, H: r.H + 24}, 0, func() {
			if paintCurrentDots {
				dotX, dotY := m.current.dotOrigin(r)
				p.TextLayout(m.current.dotsLayout, dotX, dotY, m.current.ink)
			}
			if paintPrevious {
				p.TextLayout(m.previous.layout, r.X, r.Y+(r.H-m.previous.wordH)/2, m.previous.ink)
				if paintPreviousDots {
					dotX, dotY := m.previous.dotOrigin(r)
					p.TextLayout(m.previous.dotsLayout, dotX, dotY, m.previous.ink)
				}
			}
		})
	}
	return len(m.current.frame.Glyphs) > 0 && (moving || glow > 0 || m.entering || m.previous != nil)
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

func workingDotPose(cycleMs, dotStartMs, periodMs float64, dot int, glow float32, thinking, decorative bool) ui.TextGlyphMotion {
	if glow <= 0 {
		if decorative {
			return ui.TextGlyphMotion{}
		}
		return ui.TextGlyphMotion{Opacity: 1}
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
		return ui.TextGlyphMotion{Opacity: op * glow}
	}
	return ui.TextGlyphMotion{Opacity: 1 - (1-op)*glow}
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
