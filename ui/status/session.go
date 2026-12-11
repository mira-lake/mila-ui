package status

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SessionTone is the host-supplied primary observation for a conversation.
// Unread and queue pause are independent of execution. Empty and unrecognized
// tones render as SessionUnknown.
type SessionTone string

const (
	// SessionIdle means idle, round finished or interrupted.
	SessionIdle SessionTone = "idle"
	// SessionRunning means the session is actively executing.
	SessionRunning SessionTone = "running"
	// SessionWaiting means a question or approval needs attention; execution may continue.
	SessionWaiting SessionTone = "waiting"
	// SessionInterrupting means an interruption request is awaiting confirmation.
	//
	// Deprecated: Use SessionRunning until the interruption is confirmed. Both use the active visual phase.
	SessionInterrupting SessionTone = "interrupting"
	// SessionAgents means the main session is idle while known subtasks are running.
	SessionAgents SessionTone = "agents"
	// SessionUnread means idle with unread replies.
	SessionUnread SessionTone = "unread"
	// SessionHibernated means idle and hibernated; the session can resume when opened.
	SessionHibernated SessionTone = "hibernated"
	// SessionOffline means confirmed released or not started, not an unverified
	// connection loss. The original value is retained for existing consumers.
	SessionOffline SessionTone = "offline"
	// SessionUnknown means disconnected, reconnecting, or awaiting status confirmation.
	SessionUnknown SessionTone = "unknown"
	// SessionError means a known execution error occurred.
	SessionError SessionTone = "error"
)

// SessionDotSemantics controls how many session tones keep distinct visual
// emphasis on a [SessionStatusDot]. The zero value is [SessionDotFull], which
// preserves the full visual vocabulary. [SessionDotFocused]
// keeps active, attention, and reconnecting states visually distinct while
// quieting resting idle and hibernated rows to a uniform faint dot; accessible
// labels and tooltips always report the exact observation.
type SessionDotSemantics uint8

const (
	// SessionDotFull renders the full set of session glyphs.
	SessionDotFull SessionDotSemantics = iota
	// SessionDotFocused emphasizes active, attention, unread, error, and
	// reconnecting signals while quieting idle and hibernated states.
	SessionDotFocused
)

// SessionDotSaturation scales the chromatic strength of a [SessionStatusDot]
// independently of pill badge tinting. The zero value is [SessionDotStandard].
type SessionDotSaturation uint8

const (
	// SessionDotStandard uses standard full semantic theme colors.
	SessionDotStandard SessionDotSaturation = iota
	// SessionDotSoft restrains semantic dot colors while keeping urgent error
	// and waiting states clearly legible.
	SessionDotSoft
	// SessionDotMonochrome renders neutral monochrome marks that convey state
	// strictly through shape, contrast, and motion.
	SessionDotMonochrome
)

// SessionStatusOptions describes presentation of a supplied observation.
// QueuePaused renders an orthogonal amber pause mark beside the primary status
// indicator without obscuring or shifting it. ReservePauseSlot reserves the
// wider 28-by-14 DIP slot even when QueuePaused is false so toggling QueuePaused
// produces zero horizontal shift across a vertical list. Semantics and
// Saturation tune dot visual density independently of pill badges while
// preserving exact accessible labels. Label optionally replaces the localized
// primary status wording while preserving unread and paused suffixes in the
// accessible name and tooltip. Neither motion nor viewing changes execution or
// acknowledges unread replies.
// Reactive *Func overrides take precedence over their static counterparts.
type SessionStatusOptions struct {
	Tone                 SessionTone
	ToneFunc             func() SessionTone
	Unread               bool
	UnreadFunc           func() bool
	QueuePaused          bool
	QueuePausedFunc      func() bool
	ReservePauseSlot     bool
	ReservePauseSlotFunc func() bool
	Semantics            SessionDotSemantics
	SemanticsFunc        func() SessionDotSemantics
	Saturation           SessionDotSaturation
	SaturationFunc       func() SessionDotSaturation
	Label                string
	LabelFunc            func() string
	ReduceMotion         bool
	ReduceMotionFunc     func() bool
}

// SessionHasUnread reports unread content from either the independent unread
// flag or the legacy SessionUnread tone; it does not mark the session as read.
func SessionHasUnread(tone SessionTone, unread bool) bool {
	return statuscore.Tone(tone).HasUnread(unread)
}

func sessionEffectiveTone(tone SessionTone, unread bool) SessionTone {
	return SessionTone(statuscore.Tone(tone).Effective(unread))
}

// SessionStatusText returns the localized meaning of a primary session tone
// using the active window's locale (or the library default outside a window).
// Waiting can coexist with execution; Agents requires known running subtasks.
func SessionStatusText(tone SessionTone) string {
	return SessionStatusTextIn(currentContextOrNil(), tone)
}

// SessionStatusTextIn returns the localized meaning of a primary session tone
// using c's locale (or the library default when c is nil).
func SessionStatusTextIn(c *ui.Context, tone SessionTone) string {
	key := "sessionUnknown"
	switch sessionEffectiveTone(tone, false) {
	case SessionIdle:
		key = "sessionIdle"
	case SessionRunning:
		key = "sessionRunning"
	case SessionWaiting:
		key = "sessionWaiting"
	case SessionInterrupting:
		key = "sessionInterrupting"
	case SessionAgents:
		key = "sessionAgents"
	case SessionUnread:
		key = "sessionUnread"
	case SessionHibernated:
		key = "sessionHibernated"
	case SessionOffline:
		key = "sessionReleased"
	case SessionError:
		key = "sessionError"
	}
	return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
}

// SessionProgramTag identifies the actual program, independently of its status.
// Green means unread replies; only a host-confirmed read clears unread.
func SessionProgramTag[S ui.StringValue, B ui.BoolValue](program S, unread B) ui.Element {
	c := ui.Current()
	readProg, progDyn, initProg := stringSource(program)
	readUnread, unreadDyn, initUnread := boolSource(unread)

	curProg := func() string {
		if progDyn {
			return readProg()
		}
		return initProg
	}
	curUnread := func() bool {
		if unreadDyn {
			return readUnread()
		}
		return initUnread
	}

	labelMemo := ui.NewMemo(func() string {
		p := curProg()
		if curUnread() {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "sessionProgramUnread", map[string]any{"program": p})
		}
		return p
	})

	row := ui.Row().Style(
		s.MinHeight(18),
		s.MinWidth(0),
		s.MaxWidth(80),
		s.Padding(0, theme.SpaceMicro),
		s.Align(s.Center),
		s.Justify(s.Center),
	).Role(ui.RoleGroup).Label(labelMemo).Tooltip(labelMemo)

	probe := attachHostProbe(row, false, nil, nil)
	tokens := probe.Tokens()

	toneFor := func(tok *theme.Tokens) theme.Tone {
		if curUnread() {
			return tok.TintTone(tok.Accent.Green, theme.Tint{})
		}
		return tok.Status.Neutral
	}

	row.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		tone := toneFor(tok)
		return s.Of(s.Radius(tok.Radius.Control), s.Background(tone.Surface))
	}))

	row.Children(func() {
		txtStyle := s.Of(
			s.FontWeight(s.Medium),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				tone := toneFor(tok)
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tone.Text))
			}),
		)
		if progDyn {
			ui.Text(curProg).Style(txtStyle).AccessHidden(true)
		} else {
			ui.Text(initProg).Style(txtStyle).AccessHidden(true)
		}
	})
	return row
}

const sessionPulsePeriod = 2200 * time.Millisecond

func optSessionTone(static SessionTone, fn func() SessionTone) (read func() SessionTone, dynamic bool, initial SessionTone) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() SessionTone { return static }, false, static
}

func optSessionSemantics(static SessionDotSemantics, fn func() SessionDotSemantics) (read func() SessionDotSemantics, dynamic bool, initial SessionDotSemantics) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() SessionDotSemantics { return static }, false, static
}

func optSessionSaturation(static SessionDotSaturation, fn func() SessionDotSaturation) (read func() SessionDotSaturation, dynamic bool, initial SessionDotSaturation) {
	if fn != nil {
		m := ui.NewMemo(fn)
		return m.Get, true, m.Peek()
	}
	return func() SessionDotSaturation { return static }, false, static
}

// SessionStatusDot presents the primary conversation status in a
// stable 12-by-14 DIP slot (or 28-by-14 DIP when QueuePaused or
// ReservePauseSlot is set, keeping the center mark horizontally locked while
// amber pause bars appear beside it). Running and unknown
// motion are paint-only. Marks schedule no animation in inactive or hidden
// windows, offscreen, while disabled, or under reduced motion. Hibernated uses
// a dashed circle, confirmed released/not-started uses a complete hollow circle,
// and unknown/reconnecting uses a neutral spinning arc (static when paused).
func SessionStatusDot(o SessionStatusOptions) ui.Element {
	c := ui.Current()
	readTone, toneDyn, initTone := optSessionTone(o.Tone, o.ToneFunc)
	readUnread, unreadDyn, initUnread := optBool(o.Unread, o.UnreadFunc)
	readPaused, pausedDyn, initPaused := optBool(o.QueuePaused, o.QueuePausedFunc)
	readReserve, reserveDyn, initReserve := optBool(o.ReservePauseSlot, o.ReservePauseSlotFunc)
	readSem, semDyn, initSem := optSessionSemantics(o.Semantics, o.SemanticsFunc)
	readSat, satDyn, initSat := optSessionSaturation(o.Saturation, o.SaturationFunc)
	readLabel, labelDyn, initLabel := optString(o.Label, o.LabelFunc)
	reduced := combineReduce(o.ReduceMotion, o.ReduceMotionFunc)
	pace := motion.PaceOf(motion.CadenceAmbient)

	curTone := func() SessionTone {
		if toneDyn {
			return readTone()
		}
		return initTone
	}
	curUnread := func() bool {
		if unreadDyn {
			return readUnread()
		}
		return initUnread
	}
	curPaused := func() bool {
		if pausedDyn {
			return readPaused()
		}
		return initPaused
	}
	curReserve := func() bool {
		if reserveDyn {
			return readReserve()
		}
		return initReserve
	}
	curSem := func() SessionDotSemantics {
		if semDyn {
			return readSem()
		}
		return initSem
	}
	curSat := func() SessionDotSaturation {
		if satDyn {
			return readSat()
		}
		return initSat
	}
	curLabel := func() string {
		if labelDyn {
			return readLabel()
		}
		return initLabel
	}

	labelMemo := ui.NewMemo(func() string {
		rawTone := curTone()
		unread := curUnread()
		paused := curPaused()
		effTone := sessionEffectiveTone(rawTone, unread)
		custom := curLabel()
		label := custom
		if label == "" {
			label = SessionStatusTextIn(c, effTone)
		}
		// The default SessionUnread text already names unread replies.
		if SessionHasUnread(rawTone, unread) && (custom != "" || effTone != SessionUnread) {
			label = i18n.TextFor(i18n.ResolveLocaleIn(c), "sessionWithUnread", map[string]any{"status": label})
		}
		if paused {
			label = i18n.TextFor(i18n.ResolveLocaleIn(c), "sessionWithQueuePaused", map[string]any{"status": label})
		}
		return label
	})

	dot := ui.Box().Style(s.NoShrink(true)).Role(ui.RoleStatus).Label(labelMemo).Tooltip(labelMemo)
	if pausedDyn || reserveDyn {
		dot.Style(s.Dynamic(func() s.Attr {
			w := float32(12)
			if curPaused() || curReserve() {
				w = 28
			}
			return s.Of(s.Width(w), s.Height(14))
		}))
	} else {
		w := float32(12)
		if initPaused || initReserve {
			w = 28
		}
		dot.Style(s.Width(w), s.Height(14))
	}

	probe := attachHostProbe(dot, false, nil, nil)
	tokens := probe.Tokens()
	rtlReader := watchElementRTL(c, dot)

	var canvas ui.Element
	dot.Children(func() {
		canvas = ui.Box().Style(fullCanvasStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)
	})
	paintutil.RepaintOnWindowState(canvas)

	initEff := false
	ui.Effect(func() {
		_ = curTone()
		_ = curUnread()
		_ = curPaused()
		_ = curSem()
		_ = curSat()
		_ = tokens.Get()
		_ = reduced.Get()
		_ = pace.Get()
		_ = rtlReader.Get()
		if initEff && canvas.Valid() {
			canvas.Repaint()
		}
		initEff = true
	})

	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		rawTone := ui.Untrack(curTone)
		unread := ui.Untrack(curUnread)
		paused := ui.Untrack(curPaused)
		sem := ui.Untrack(curSem)
		sat := ui.Untrack(curSat)
		rtl := rtlReader.Peek()
		tok := *resolvePaintTokens(tokens.Peek(), p.Theme())

		effTone := sessionEffectiveTone(rawTone, unread)
		st := statuscore.Tone(effTone).Dot(sem == SessionDotFocused, statuscore.Saturation(sat))
		tone := SessionTone(st.Tone)
		color, pauseColor := sessionDotColors(tok, st)

		subtle, control, primary := tok.Border.Subtle, tok.Border.Control, tok.Text.Primary
		if tok.Mode != theme.AppearanceLight {
			subtle, control = tok.Text.Tertiary, tok.Text.Secondary
		}

		cx := r.X + r.W/2
		cy := r.Y + r.H/2
		if paused {
			const barW, barH, barRadius float32 = 1.6, 8, 0.8
			barY := cy - barH/2
			bar1X, bar2X := r.X+2.0, r.X+5.6
			if rtl {
				bar1X, bar2X = r.X+r.W-7.2, r.X+r.W-3.6
			}
			p.Fill(ui.Rect{X: bar1X, Y: barY, W: barW, H: barH}, pauseColor, barRadius)
			p.Fill(ui.Rect{X: bar2X, Y: barY, W: barW, H: barH}, pauseColor, barRadius)
		}
		if st.Quiet {
			quietBox := ui.Rect{X: cx - 2.5, Y: cy - 2.5, W: 5, H: 5}
			if tone == SessionOffline {
				p.Border(quietBox, subtle, 1, 2.5)
				return
			}
			p.Fill(quietBox, subtle, 2.5)
			return
		}
		box := ui.Rect{X: cx - 3.5, Y: cy - 3.5, W: 7, H: 7}
		if tone == SessionHibernated {
			p.StrokeDashed(box, color, 3.5, 1)
			return
		}
		if tone == SessionOffline {
			p.Border(box, color, 1, 3.5)
			return
		}
		isReduced := reduced.Peek() || p.ReduceMotion()
		moving := !isReduced && !st.Quiet && !p.Disabled() && (tone == SessionRunning || tone == SessionUnknown)
		var animRect ui.Rect
		animate := false
		if moving {
			size := float32(11)
			if tone == SessionUnknown {
				size = 10
			}
			animRect = ui.Rect{X: cx - size/2, Y: cy - size/2, W: size, H: size}
			if !paintutil.VisibleOverlap(animRect, p.Visible()) {
				return
			}
			animate = paintutil.PaintActive(c, animRect, p.Visible())
		}
		curPace := pace.Peek()
		if tone == SessionUnknown {
			head := -math.Pi / 4
			if animate {
				head = spinnerpaint.ArcHead(p.Now(), false)
				motion.RequestFrame(p, curPace)
			}
			spinnerpaint.PaintArc(p, ui.Rect{X: cx - 5, Y: cy - 5, W: 10, H: 10}, color, s.Color{}, head)
			return
		}
		ink := color
		if st.Monochrome {
			if !animate {
				paintMonochromeSessionDot(p, control, primary, tone, cx, cy, box, color)
				return
			}
			ink = primary
		}
		if animate {
			paintSessionPulse(p, box, animRect, ink, curPace)
			return
		}
		p.Fill(box, ink, 3.5)
	})
	return dot
}

func paintSessionPulse(p *ui.Painter, box, halo ui.Rect, color s.Color, pace motion.FramePace) {
	wave := paintutil.CosinePulse(p.Now(), sessionPulsePeriod)
	p.Fill(halo, color.Alpha(.05+.13*wave), 5.5)
	p.Fill(box, color.Alpha(.72+.28*wave), 3.5)
	motion.RequestFrame(p, pace)
}

// paintMonochromeSessionDot distinguishes every non-hollow/non-arc tone through
// shape, contrast, and motion so monochrome and reduced-motion states remain
// visually separable without color cues.
func paintMonochromeSessionDot(p *ui.Painter, control, primary s.Color, tone SessionTone, cx, cy float32, box ui.Rect, color s.Color) {
	switch tone {
	case SessionError:
		p.Fill(box, primary, 1.5)
	case SessionWaiting:
		ring := ui.Rect{X: cx - 4, Y: cy - 4, W: 8, H: 8}
		p.Border(ring, primary, 2, 4)
	case SessionAgents:
		p.Fill(ui.Rect{X: cx - 4.25, Y: cy - 1.75, W: 3.5, H: 3.5}, color, 1.75)
		p.Fill(ui.Rect{X: cx + 0.75, Y: cy - 1.75, W: 3.5, H: 3.5}, color, 1.75)
	case SessionUnread:
		p.Fill(box, primary, 3.5)
	case SessionIdle:
		p.Fill(ui.Rect{X: cx - 2.5, Y: cy - 2.5, W: 5, H: 5}, control, 2.5)
	case SessionRunning:
		// Under monochrome + reduced motion, draw a crisp outer halo ring around
		// the active core so Running stays distinct from Unread.
		p.Border(ui.Rect{X: cx - 4.5, Y: cy - 4.5, W: 9, H: 9}, control, 1, 4.5)
		p.Fill(ui.Rect{X: cx - 2.5, Y: cy - 2.5, W: 5, H: 5}, primary, 2.5)
	default:
		p.Fill(box, color, 3.5)
	}
}

func sessionDotColors(tok theme.Tokens, st statuscore.Dot) (dotColor, pauseColor s.Color) {
	base := tok.Status.Neutral.Mark
	switch SessionTone(st.Tone) {
	case SessionIdle:
		base = tok.Border.Control
	case SessionRunning:
		base = tok.Status.Info.Mark
	case SessionWaiting:
		base = tok.Status.Warning.Mark
	case SessionAgents:
		base = tok.Accent.Purple.Mark
	case SessionUnread:
		base = tok.Accent.Green.Mark
	case SessionError:
		base = tok.Status.Danger.Mark
	}
	if !st.Chromatic && tok.Mode != theme.AppearanceLight {
		base = tok.Text.Tertiary
	}
	pause := tok.Status.Warning.Mark
	if st.Monochrome {
		if st.Chromatic {
			base = tok.Text.Secondary
		}
		pause = tok.Text.Secondary
	} else {
		if st.MarkMix < 1 {
			base = tok.Status.Neutral.Mark.Mix(base, st.MarkMix)
		}
		if st.PauseMix < 1 {
			pause = tok.Status.Neutral.Mark.Mix(pause, st.PauseMix)
		}
	}
	return base, pause
}

// SessionUnreadColorForTokens returns the unread indicator dot color from
// resolved theme tokens.
func SessionUnreadColorForTokens(tok theme.Tokens) s.Color { return tok.Accent.Green.Mark }

// SessionUnreadColor returns the theme-resolved unread indicator dot color.
func SessionUnreadColor(t *ui.Theme) s.Color {
	return SessionUnreadColorForTokens(*theme.TokensPtrFor(t))
}

// SessionUnreadInkForTokens returns the unread indicator ink from resolved
// theme tokens, tuned to the supplied dot saturation mode so leading unread
// accents match [SessionStatusDot].
func SessionUnreadInkForTokens(tok theme.Tokens, sat SessionDotSaturation) s.Color {
	st := statuscore.Unread.Dot(false, statuscore.Saturation(sat))
	if st.Monochrome {
		return tok.Text.Primary
	}
	if st.MarkMix < 1 {
		return tok.Status.Neutral.Mark.Mix(tok.Accent.Green.Mark, st.MarkMix)
	}
	return tok.Accent.Green.Mark
}

// SessionUnreadInk returns the unread indicator ink tuned to the supplied dot
// saturation mode so leading unread accents match [SessionStatusDot].
func SessionUnreadInk(t *ui.Theme, sat SessionDotSaturation) s.Color {
	return SessionUnreadInkForTokens(*theme.TokensPtrFor(t), sat)
}
