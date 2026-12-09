package status

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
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
type SessionStatusOptions struct {
	Tone             SessionTone
	Unread           bool
	QueuePaused      bool
	ReservePauseSlot bool
	Semantics        SessionDotSemantics
	Saturation       SessionDotSaturation
	Label            string
	ReduceMotion     bool
}

// SessionHasUnread reports unread content from either the independent unread
// flag or the legacy SessionUnread tone; it does not mark the session as read.
func SessionHasUnread(tone SessionTone, unread bool) bool { return unread || tone == SessionUnread }

func sessionEffectiveTone(tone SessionTone, unread bool) SessionTone {
	if tone == SessionIdle && unread {
		return SessionUnread
	}
	switch tone {
	case SessionIdle, SessionRunning, SessionWaiting, SessionInterrupting, SessionAgents, SessionUnread, SessionHibernated, SessionOffline, SessionError:
		return tone
	default:
		return SessionUnknown
	}
}

// SessionStatusText returns the localized meaning of a primary session tone.
// Waiting can coexist with execution; Agents requires known running subtasks.
func SessionStatusText(c *ui.Context, tone SessionTone) string {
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
	return i18n.Text(c, key, nil)
}

// SessionProgramTag identifies the actual program, independently of its status.
// Green means unread replies; only a host-confirmed read clears unread.
func SessionProgramTag(c *ui.Context, program string, unread bool) ui.Element {
	tok := theme.TokensOf(c)
	tone := tok.Status.Neutral
	label := program
	if unread {
		tone = tok.TintTone(tok.Accent.Green, theme.Tint{})
		label = i18n.Text(c, "sessionProgramUnread", map[string]any{"program": program})
	}
	return ui.Row(c).MinHeight(18).MinWidth(0).MaxWidth(80).Padding(0, theme.SpaceMicro).Radius(tok.Radius.Control).
		AlignItems(ui.Center).Justify(ui.Center).Background(tone.Surface).Role(ui.RoleGroup).Label(label).Tooltip(label).
		Children(func() {
			ui.Text(c, program).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tone.Text).SingleLine().Ellipsis("…").AccessHidden(true)
		})
}

const sessionPulsePeriod = 2200 * time.Millisecond

// SessionStatusDot presents the primary conversation status in a
// stable 12-by-14 DIP slot (or 28-by-14 DIP when QueuePaused or
// ReservePauseSlot is set, keeping the center mark horizontally locked while
// amber pause bars appear beside it). Running and unknown
// motion are paint-only. Marks schedule no animation in inactive or hidden
// windows, offscreen, while disabled, or under reduced motion. Hibernated uses
// a dashed circle, confirmed released/not-started uses a complete hollow circle,
// and unknown/reconnecting uses a neutral spinning arc (static when paused).
func SessionStatusDot(c *ui.Context, o SessionStatusOptions) ui.Element {
	tone := sessionEffectiveTone(o.Tone, o.Unread)
	label := o.Label
	if label == "" {
		label = SessionStatusText(c, tone)
	}
	// The default SessionUnread text already names unread replies.
	if SessionHasUnread(o.Tone, o.Unread) && (o.Label != "" || tone != SessionUnread) {
		label = i18n.Text(c, "sessionWithUnread", map[string]any{"status": label})
	}
	if o.QueuePaused {
		label = i18n.Text(c, "sessionWithQueuePaused", map[string]any{"status": label})
	}
	tok := theme.TokensOf(c)
	if tone == SessionInterrupting {
		tone = SessionRunning
	}
	color, pauseColor := sessionDotColors(tok, tone, o.Saturation)
	focusedQuiet := o.Semantics == SessionDotFocused && (tone == SessionIdle || tone == SessionHibernated || tone == SessionOffline)
	rtl := c.Direction() == ui.RightToLeft
	reduced := motion.Reduced(c, o.ReduceMotion)
	slotW := float32(12)
	if o.QueuePaused || o.ReservePauseSlot {
		slotW = 28
	}
	dot := ui.Box(c).Size(slotW, 14).Shrink(0).Role(ui.RoleStatus).Label(label).Tooltip(label)
	moving := !reduced && !focusedQuiet && !dot.IsDisabled() && (tone == SessionRunning || tone == SessionUnknown)
	var watch paintutil.DisabledWatch
	var pace motion.FramePace
	if moving {
		watch = paintutil.BindDisabledWatch(c, dot)
		pace = motion.PaceOf(c, motion.CadenceAmbient)
	}
	subtle, control, primary := tok.Border.Subtle, tok.Border.Control, tok.Text.Primary
	if tok.Mode != theme.AppearanceLight {
		subtle, control = tok.Text.Tertiary, tok.Text.Secondary
	}
	dot.Draw(func(p *ui.Painter, r ui.Rect) {
		cx := r.X + r.W/2
		cy := r.Y + r.H/2
		if o.QueuePaused {
			const barW, barH, barRadius float32 = 1.6, 8, 0.8
			barY := cy - barH/2
			bar1X, bar2X := r.X+2.0, r.X+5.6
			if rtl {
				bar1X, bar2X = r.X+r.W-7.2, r.X+r.W-3.6
			}
			p.Fill(ui.Rect{X: bar1X, Y: barY, W: barW, H: barH}, pauseColor, barRadius)
			p.Fill(ui.Rect{X: bar2X, Y: barY, W: barW, H: barH}, pauseColor, barRadius)
		}
		if focusedQuiet {
			quietBox := ui.Rect{X: cx - 2.5, Y: cy - 2.5, W: 5, H: 5}
			if tone == SessionOffline {
				p.Stroke(quietBox, subtle, 2.5, 1)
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
			p.Stroke(box, color, 3.5, 1)
			return
		}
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
			animate = paintutil.PaintActive(c, animRect, p.Visible()) && !watch.Disabled(c)
		}
		if tone == SessionUnknown {
			head := -math.Pi / 4
			if animate {
				head = spinnerpaint.ArcHead(p.Now(), false)
				motion.RequestFrame(p, pace)
			}
			spinnerpaint.PaintArc(p, ui.Rect{X: cx - 5, Y: cy - 5, W: 10, H: 10}, color, ui.Color{}, head)
			return
		}
		ink := color
		if o.Saturation == SessionDotMonochrome {
			if !animate {
				paintMonochromeSessionDot(p, control, primary, tone, cx, cy, box, color)
				return
			}
			ink = primary
		}
		if animate {
			paintSessionPulse(p, box, animRect, ink, pace)
			return
		}
		p.Fill(box, ink, 3.5)
	})
	return dot
}

func paintSessionPulse(p *ui.Painter, box, halo ui.Rect, color ui.Color, pace motion.FramePace) {
	wave := paintutil.CosinePulse(p.Now(), sessionPulsePeriod)
	p.Fill(halo, color.Alpha(.05+.13*wave), 5.5)
	p.Fill(box, color.Alpha(.72+.28*wave), 3.5)
	motion.RequestFrame(p, pace)
}

// paintMonochromeSessionDot distinguishes every non-hollow/non-arc tone through
// shape, contrast, and motion so monochrome and reduced-motion states remain
// visually separable without color cues.
func paintMonochromeSessionDot(p *ui.Painter, control, primary ui.Color, tone SessionTone, cx, cy float32, box ui.Rect, color ui.Color) {
	switch tone {
	case SessionError:
		p.Fill(box, primary, 1.5)
	case SessionWaiting:
		ring := ui.Rect{X: cx - 4, Y: cy - 4, W: 8, H: 8}
		p.Stroke(ring, primary, 4, 2)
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
		p.Stroke(ui.Rect{X: cx - 4.5, Y: cy - 4.5, W: 9, H: 9}, control, 4.5, 1)
		p.Fill(ui.Rect{X: cx - 2.5, Y: cy - 2.5, W: 5, H: 5}, primary, 2.5)
	default:
		p.Fill(box, color, 3.5)
	}
}

func sessionDotColors(tok theme.Tokens, tone SessionTone, sat SessionDotSaturation) (dotColor, pauseColor ui.Color) {
	base := tok.Status.Neutral.Mark
	urgent := false
	chromatic := false
	switch tone {
	case SessionIdle:
		base = tok.Border.Control
	case SessionRunning:
		base = tok.Status.Info.Mark
		chromatic = true
	case SessionWaiting:
		base = tok.Status.Warning.Mark
		chromatic = true
		urgent = true
	case SessionAgents:
		base = tok.Accent.Purple.Mark
		chromatic = true
	case SessionUnread:
		base = tok.Accent.Green.Mark
		chromatic = true
	case SessionError:
		base = tok.Status.Danger.Mark
		chromatic = true
		urgent = true
	}
	if !chromatic && tok.Mode != theme.AppearanceLight {
		base = tok.Text.Tertiary
	}
	pause := tok.Status.Warning.Mark
	switch sat {
	case SessionDotSoft:
		if chromatic {
			mix := float32(0.50)
			if urgent {
				mix = 0.72
			}
			base = tok.Status.Neutral.Mark.Mix(base, mix)
		}
		pause = tok.Status.Neutral.Mark.Mix(pause, 0.65)
	case SessionDotMonochrome:
		if chromatic {
			base = tok.Text.Secondary
		}
		pause = tok.Text.Secondary
	}
	return base, pause
}

// SessionUnreadColorForTokens returns the unread indicator dot color from
// resolved theme tokens.
func SessionUnreadColorForTokens(tok theme.Tokens) ui.Color { return tok.Accent.Green.Mark }

// SessionUnreadColor returns the theme-resolved unread indicator dot color.
func SessionUnreadColor(t *ui.Theme) ui.Color {
	return SessionUnreadColorForTokens(theme.TokensFor(t))
}

// SessionUnreadInkForTokens returns the unread indicator ink from resolved
// theme tokens, tuned to the supplied dot saturation mode so leading unread
// accents match [SessionStatusDot].
func SessionUnreadInkForTokens(tok theme.Tokens, sat SessionDotSaturation) ui.Color {
	switch sat {
	case SessionDotSoft:
		return tok.Status.Neutral.Mark.Mix(tok.Accent.Green.Mark, 0.50)
	case SessionDotMonochrome:
		return tok.Text.Primary
	default:
		return tok.Accent.Green.Mark
	}
}

// SessionUnreadInk returns the unread indicator ink tuned to the supplied dot
// saturation mode so leading unread accents match [SessionStatusDot].
func SessionUnreadInk(t *ui.Theme, sat SessionDotSaturation) ui.Color {
	return SessionUnreadInkForTokens(theme.TokensFor(t), sat)
}
