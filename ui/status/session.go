package status

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SessionTone is the host-supplied primary observation for a conversation.
// Unread is independent of execution. Empty and unrecognized tones are unknown.
type SessionTone string

const (
	SessionIdle         SessionTone = "idle"
	SessionRunning      SessionTone = "running"
	SessionWaiting      SessionTone = "waiting"
	SessionInterrupting SessionTone = "interrupting"
	SessionAgents       SessionTone = "agents"
	SessionUnread       SessionTone = "unread"
	// SessionOffline means confirmed released or not started, not an unverified
	// connection loss. The original value is retained for existing consumers.
	SessionOffline SessionTone = "offline"
	SessionUnknown SessionTone = "unknown"
	SessionError   SessionTone = "error"
)

// SessionStatusOptions describes presentation of a supplied observation.
// Label optionally replaces the localized status wording. Unread remains
// part of the accessible name and tooltip. Neither motion nor viewing changes
// execution or acknowledges unread replies.
type SessionStatusOptions struct {
	Tone         SessionTone
	Unread       bool
	Label        string
	ReduceMotion bool
}

// SessionHasUnread reports unread content from either the independent unread
// flag or the legacy SessionUnread tone; it does not mark the session as read.
func SessionHasUnread(tone SessionTone, unread bool) bool { return unread || tone == SessionUnread }

func sessionEffectiveTone(tone SessionTone, unread bool) SessionTone {
	if tone == SessionIdle && unread {
		return SessionUnread
	}
	switch tone {
	case SessionIdle, SessionRunning, SessionWaiting, SessionInterrupting, SessionAgents, SessionUnread, SessionOffline, SessionError:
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
	tok := theme.TokensFor(c.Theme())
	tone := tok.Status.Neutral
	label := program
	if unread {
		tone = tok.Accent.Green
		label = i18n.Text(c, "sessionProgramUnread", map[string]any{"program": program})
	}
	return ui.Row(c).Height(18).MinWidth(0).MaxWidth(80).Padding(0, theme.SpaceMicro).Radius(4).
		AlignItems(ui.Center).Justify(ui.Center).Background(tone.Surface).Role(ui.RoleGroup).Label(label).Tooltip(label).
		Children(func() {
			ui.Text(c, program).FontSize(theme.FontCaption).FontWeight(500).TextColor(tone.Text).SingleLine().Ellipsis("…").AccessHidden(true)
		})
}

// SessionStatusDot presents the shared nine-tone conversation standard in a
// stable 12-by-14 DIP slot. Blue and interrupt-pending amber breathe only while
// painted; hidden, offscreen and reduced-motion marks schedule no animation.
// An amber ring/core also identifies interrupt-pending without motion. Unknown
// is dashed; only confirmed released/not-started is a complete hollow circle.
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
	tok := theme.TokensFor(c.Theme())
	color := tok.Status.Neutral.Mark
	switch tone {
	case SessionIdle:
		color = tok.Border.Control
	case SessionRunning:
		color = tok.Status.Info.Mark
	case SessionWaiting, SessionInterrupting:
		color = tok.Status.Warning.Mark
	case SessionAgents:
		color = tok.Accent.Purple.Mark
	case SessionUnread:
		color = tok.Accent.Green.Mark
	case SessionError:
		color = tok.Status.Danger.Mark
	}
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	dot := ui.Box(c).Size(12, 14).Shrink(0).Role(ui.RoleStatus).Label(label).Tooltip(label)
	dot.Draw(func(p *ui.Painter, r ui.Rect) {
		box := ui.Rect{X: r.X + (r.W-7)/2, Y: r.Y + (r.H-7)/2, W: 7, H: 7}
		if tone == SessionUnknown {
			p.StrokeDashed(box, color, 3.5, 1)
			return
		}
		if tone == SessionOffline {
			p.Stroke(box, color, 3.5, 1)
			return
		}
		ink := color
		if !reduced && (tone == SessionRunning || tone == SessionInterrupting) {
			halo := ui.Rect{X: box.X - 2, Y: box.Y - 2, W: 11, H: 11}
			clip := p.Visible()
			// MyGo can call Draw just beyond the clip. Schedule only when
			// some of the animated ink intersects the visible area.
			if clip.W <= 0 || clip.H <= 0 ||
				halo.X >= clip.X+clip.W || halo.X+halo.W <= clip.X ||
				halo.Y >= clip.Y+clip.H || halo.Y+halo.H <= clip.Y {
				return
			}
			const period = 2200 * time.Millisecond
			phase := float64(p.Now().UnixNano()%int64(period)) / float64(period)
			wave := float32((1 - math.Cos(phase*2*math.Pi)) / 2)
			ink = color.Alpha(.72 + .28*wave)
			p.Fill(halo, color.Alpha(.05+.13*wave), 5.5)
			p.AnimationFrameRate(30)
		}
		if tone == SessionInterrupting {
			p.Stroke(box, ink, 3.5, 1)
			p.Fill(ui.Rect{X: box.X + 2, Y: box.Y + 2, W: 3, H: 3}, ink, 1.5)
			return
		}
		p.Fill(box, ink, 3.5)
	})
	return dot
}

// SessionUnreadColor returns the theme-resolved unread indicator dot color.
func SessionUnreadColor(t *ui.Theme) ui.Color { return theme.TokensFor(t).Accent.Green.Mark }
