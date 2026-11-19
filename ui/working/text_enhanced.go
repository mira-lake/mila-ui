//go:build mila_enhanced

package working

import (
	"math"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	workingWavePeriod  = 1600 * time.Millisecond
	workingWordEnter   = 280 * time.Millisecond
	workingWordExit    = 150 * time.Millisecond
	workingWordStagger = 100 * time.Millisecond
)

type workingWord struct {
	text      string
	font      ui.Font
	direction ui.Direction
	frame     ui.TextMotionFrame
	layout    *ui.TextLayout
	order     []int
	count     int
	exit      []ui.TextGlyphMotion
	ink       ui.Color
}

func newWorkingWord(text string, font ui.Font, direction ui.Direction) *workingWord {
	w := &workingWord{text: text, font: font, direction: direction}
	w.frame.Glyphs = make([]ui.TextGlyphMotion, utf8.RuneCountInString(text))
	w.order = make([]int, len(w.frame.Glyphs))
	w.layout = ui.ShapeRichTextWith([]ui.Span{{Text: text, Motion: &w.frame}}, font, ui.TextShape{
		Width: workingStatusWidth, MaxLines: 1, Ellipsis: "…", Direction: direction,
	})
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
	return w
}

type workingStatusMotion struct {
	current, previous *workingWord
	last, changed     time.Time
	phase             float64
	moving, entering  bool
	fade              workingAfterglow
}

func workingStatusText(c *ui.Context, text string, ink ui.Color, active, animate bool) ui.Element {
	frame := &ui.TextMotionFrame{}
	root := ui.RichText(c, ui.Span{Text: text, Motion: frame})
	m := ui.Local(root, "status-motion", func() workingStatusMotion { return workingStatusMotion{} })
	font := ui.Font{Family: c.Theme().Font, Size: theme.FontBody, Weight: 500, Lang: c.Locale()}
	direction := c.Direction()
	sameStyle := m.current != nil && m.current.font == font && m.current.direction == direction
	if !sameStyle || m.current.text != text {
		m.previous = nil
		m.entering = animate && text != "" && sameStyle
		if m.entering {
			m.previous = m.current
			m.previous.exit = append(m.previous.exit[:0], m.previous.frame.Glyphs...)
		}
		m.current = newWorkingWord(text, font, direction)
		m.changed = c.Now()
	}
	m.current.ink = ink
	*frame = m.current.frame
	return root.TextColor(ink).ClipX().Draw(func(p *ui.Painter, r ui.Rect) {
		if !workingPaintVisible(p, r) {
			m.previous, m.entering = nil, false
			m.moving, m.fade = false, workingAfterglow{}
			frame.Active = false
			return
		}
		frame.Active = m.paint(p, r, active, animate)
	})
}

func (m *workingStatusMotion) paint(p *ui.Painter, r ui.Rect, active, animate bool) bool {
	now := p.Now()
	dt := now.Sub(m.last)
	// A fresh host change can follow a long visible wait. Skip old/hidden
	// animation time without suppressing the transition requested this frame.
	if !animate || dt > 250*time.Millisecond && m.changed != now {
		m.previous, m.entering = nil, false
	}
	if !animate || dt > 250*time.Millisecond {
		m.fade = workingAfterglow{}
	}
	moving := active && animate
	if moving && m.moving && dt > 0 && dt <= 250*time.Millisecond {
		m.phase = math.Mod(m.phase+float64(dt)/float64(workingWavePeriod), 1)
	}
	m.last, m.moving = now, moving
	glow := m.fade.Step(now, moving, animate)
	elapsed := now.Sub(m.changed)
	if m.entering && elapsed >= workingWordEnter+workingWordStagger {
		m.entering = false
	}
	// Short CJK labels need a little more separation to read as a wave.
	waveStep := min(.18, max(.07, .56/float64(max(m.current.count-1, 1))))
	for i := range m.current.frame.Glyphs {
		ordinal := m.current.order[i]
		wave := .5 - .5*math.Cos(2*math.Pi*(m.phase-float64(ordinal)*waveStep/1.6))
		pose := ui.TextGlyphMotion{Opacity: 1 - .4*float32(wave)*glow}
		if m.entering {
			step := min(18*time.Millisecond, workingWordStagger/time.Duration(max(m.current.count-1, 1)))
			t := min(max(float32(elapsed-time.Duration(ordinal)*step)/float32(workingWordEnter), 0), 1)
			// A quick ease-out brings the letters into focus; small fixed steps
			// bound the transient blur atlas instead of caching every radius.
			remaining := (1 - t) * (1 - t) * (1 - t)
			pose.Opacity *= 1 - remaining
			pose.OffsetY = 4 * remaining
			pose.Blur = float32(math.Floor(float64(2*remaining)*4)) / 4
		}
		m.current.frame.Glyphs[i] = pose
	}
	if m.previous != nil {
		if elapsed >= workingWordExit {
			m.previous = nil
		} else {
			t := min(max(float32(elapsed)/float32(workingWordExit), 0), 1)
			for i := range m.previous.frame.Glyphs {
				start := m.previous.exit[i]
				m.previous.frame.Glyphs[i] = ui.TextGlyphMotion{Opacity: start.Opacity * (1 - t), OffsetY: start.OffsetY - 3*t, Blur: max(start.Blur, float32(math.Floor(float64(1.5*t)*4))/4)}
			}
			_, h := m.previous.layout.Size()
			p.TextLayout(m.previous.layout, r.X, r.Y+(r.H-h)/2, m.previous.ink)
		}
	}
	return len(m.current.frame.Glyphs) > 0 && (moving || glow > 0 || m.entering || m.previous != nil)
}
