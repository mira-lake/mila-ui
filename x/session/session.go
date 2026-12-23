package session

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Tone is the host-supplied primary observation for a conversation.
// Unread and queue pause are independent of execution. Empty and unrecognized
// tones render as [Unknown].
type Tone string

const (
	// Idle means idle, round finished or interrupted.
	Idle Tone = "idle"
	// Running means the session is actively executing.
	Running Tone = "running"
	// Waiting means a question or approval needs attention; execution may continue.
	Waiting Tone = "waiting"
	// Interrupting means an interruption request is awaiting confirmation.
	//
	// Deprecated: Use Running until the interruption is confirmed. Both use the active visual phase.
	Interrupting Tone = "interrupting"
	// Agents means the main session is idle while known subtasks are running.
	Agents Tone = "agents"
	// Unread means idle with unread replies.
	Unread Tone = "unread"
	// Hibernated means idle and hibernated; the session can resume when opened.
	Hibernated Tone = "hibernated"
	// Offline means confirmed released or not started, not an unverified
	// connection loss. The original value is retained for existing consumers.
	Offline Tone = "offline"
	// Unknown means disconnected, reconnecting, or awaiting status confirmation.
	Unknown Tone = "unknown"
	// Error means a known execution error occurred.
	Error Tone = "error"
)

// DotSemantics selects which session marks [StatusDot] draws. Both modes
// keep the full observation in accessible labels and tooltips.
type DotSemantics uint8

const (
	// DotFull renders the full set of session glyphs and is the default.
	DotFull DotSemantics = iota
	// DotMinimal leaves resting rows blank. Display unread separately,
	// for example with [ProgramTag].
	DotMinimal
	// DotFocused names the same display mode as [DotMinimal].
	//
	// Deprecated: Use [DotMinimal].
	DotFocused = DotMinimal
)

// DotSaturation scales the chromatic strength of a [StatusDot]
// independently of pill badge tinting. The zero value is [DotStandard].
type DotSaturation uint8

const (
	// DotStandard uses standard full semantic theme colors.
	DotStandard DotSaturation = iota
	// DotSoft restrains semantic dot colors while keeping urgent error
	// and waiting states clearly legible.
	DotSoft
	// DotMonochrome renders neutral monochrome marks that convey state
	// strictly through shape, contrast, and motion.
	DotMonochrome
)

// StatusOptions describes presentation of a supplied observation.
// QueuePaused renders an orthogonal amber pause mark beside the primary status
// indicator without obscuring or shifting it. ReservePauseSlot reserves the
// wider 28-by-14 DIP slot even when QueuePaused is false so toggling QueuePaused
// produces zero horizontal shift across a vertical list. Semantics and
// Saturation tune dot visual density independently of pill badges while
// preserving exact accessible labels. Label optionally replaces the localized
// primary status wording while preserving unread and paused suffixes in the
// accessible name and tooltip. Neither motion nor viewing changes execution or
// acknowledges unread replies.
type StatusOptions struct {
	// Unread marks independent unread replies without changing execution tone.
	Unread prop.Bool
	// QueuePaused displays the orthogonal amber pause bars beside the primary status mark.
	QueuePaused prop.Bool
	// ReservePauseSlot reserves the wider 28-by-14 DIP slot even while QueuePaused is false.
	ReservePauseSlot bool
	// Semantics selects [DotFull] (default) or [DotMinimal].
	Semantics DotSemantics
	// Saturation scales chromatic strength ([DotStandard], [DotSoft], or [DotMonochrome]).
	Saturation DotSaturation
	// Label optionally replaces the localized primary status wording in the accessible name and tooltip.
	Label prop.Text
}

// HasUnread reports unread content from either the independent unread
// flag or the legacy [Unread] tone; it does not mark the session as read.
func HasUnread(tone Tone, unread bool) bool {
	return statuscore.Tone(tone).HasUnread(unread)
}

func effectiveTone(tone Tone, unread bool) Tone {
	return Tone(statuscore.Tone(tone).Effective(unread))
}

// StatusText returns the localized meaning of a primary session tone
// using the active window's locale (or the library default outside a window).
// Waiting can coexist with execution; Agents requires known running subtasks.
func StatusText(tone Tone) string {
	return statusTextIn(mount.CurrentOrNil(), tone)
}

func statusTextIn(c *ui.Context, tone Tone) string {
	return i18n.SessionStatusTextIn(c, string(effectiveTone(tone, false)))
}

// ProgramTag identifies the actual program, independently of its status.
// Green means unread replies; only a host-confirmed read clears unread.
func ProgramTag[S ui.StringValue, B ui.BoolValue](program S, unread B) ui.Element {
	readProg, progDyn, initProg := readers.MemoString(program)
	readUnread, _, _ := readers.MemoBool(unread)
	return mountProgramTag(readProg, progDyn, initProg, readUnread)
}

func mountProgramTag(readProg func() string, progDyn bool, initProg string, readUnread func() bool) ui.Element {
	c := ui.Current()

	labelMemo := ui.NewMemo(func() string {
		p := readProg()
		if readUnread() {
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

	tokens := paintutil.ObserveTheme(row)

	toneFor := func(tok *theme.Tokens) theme.Tone {
		if readUnread() {
			return tok.TintTone(tok.Accent.Green, theme.Tint{})
		}
		return tok.Status.Neutral
	}

	row.Style(
		paintutil.ControlRadius(tokens),
		s.Background(func() s.Color { return toneFor(tokens.Get()).Surface }),
	)

	row.Children(func() {
		txtStyle := s.Of(
			s.FontWeight(s.Medium),
			s.SingleLine(true),
			s.Ellipsis("…"),
			paintutil.CaptionSize(tokens),
			s.TextColor(func() s.Color { return toneFor(tokens.Get()).Text }),
		)
		if progDyn {
			ui.Text(readProg).Style(txtStyle).AccessHidden(true)
		} else {
			ui.Text(initProg).Style(txtStyle).AccessHidden(true)
		}
	})
	return row
}

const sessionPulsePeriod = 2200 * time.Millisecond

// StatusDot presents the primary conversation status in a
// stable 12-by-14 DIP slot (or 28-by-14 DIP when QueuePaused or
// ReservePauseSlot is set, keeping the center mark horizontally locked while
// amber pause bars appear beside it). A nil tone getter defaults to
// [Unknown]. Running and unknown motion are paint-only. Marks schedule
// no animation in inactive or hidden windows, offscreen, while disabled, or
// under reduced motion. In full mode, hibernation uses a dashed circle, confirmed
// released/not-started uses a complete hollow circle, and unknown/reconnecting
// uses a neutral spinning arc (static when paused).
func StatusDot(tone func() Tone, o StatusOptions) ui.Element {
	c := ui.Current()
	readTone := tone
	if readTone == nil {
		readTone = func() Tone { return Unknown }
	}
	reduced := motion.Reduced()
	pace := motion.PaceOf(motion.CadenceAmbient)

	labelMemo := ui.NewMemo(func() string {
		rawTone := readTone()
		unread := prop.ReadBool(o.Unread)
		paused := prop.ReadBool(o.QueuePaused)
		effTone := effectiveTone(rawTone, unread)
		custom := prop.ReadText(o.Label)
		label := custom
		if label == "" {
			label = statusTextIn(c, effTone)
		}
		// The default Unread text already names unread replies.
		if HasUnread(rawTone, unread) && (custom != "" || effTone != Unread) {
			label = i18n.TextFor(i18n.ResolveLocaleIn(c), "sessionWithUnread", map[string]any{"status": label})
		}
		if paused {
			label = i18n.TextFor(i18n.ResolveLocaleIn(c), "sessionWithQueuePaused", map[string]any{"status": label})
		}
		return label
	})

	dot := ui.Box().Style(s.NoShrink(true)).Role(ui.RoleStatus).Label(labelMemo).Tooltip(labelMemo)
	if o.ReservePauseSlot {
		dot.Style(s.Width(28), s.Height(14))
	} else if o.QueuePaused != nil {
		dot.Style(
			s.Height(14),
			s.Width(func() float32 {
				if o.QueuePaused() {
					return 28
				}
				return 12
			}),
		)
	} else {
		dot.Style(s.Width(12), s.Height(14))
	}

	tokens := paintutil.ObserveTheme(dot)
	rtlReader := mount.WatchRTL(c, dot)

	var canvas ui.Element
	dot.Children(func() {
		canvas = ui.Box().Style(paintutil.CanvasStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)
	})
	paintutil.RepaintOnWindowState(canvas)

	initEff := false
	ui.Effect(func() {
		_ = readTone()
		_ = prop.ReadBool(o.Unread)
		_ = prop.ReadBool(o.QueuePaused)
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
		rawTone := readers.UntrackValue(readTone)
		unread := readers.PeekBool(o.Unread)
		paused := readers.PeekBool(o.QueuePaused)
		rtl := rtlReader.Peek()
		tok := *paintutil.PainterTokens(p.Theme(), tokens.Peek())

		effTone := effectiveTone(rawTone, unread)
		st := statuscore.Tone(effTone).Dot(statuscore.Saturation(o.Saturation))
		resolvedTone := Tone(st.Tone)
		color, pauseColor := dotColors(tok, st)

		control, primary := tok.Border.Control, tok.Text.Primary
		if tok.Mode != theme.AppearanceLight {
			control = tok.Text.Secondary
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
		if o.Semantics == DotMinimal {
			if st.Tone.MinimalBlank() {
				return
			}
			switch resolvedTone {
			case Running, Agents:
				resolvedTone, color = Running, tok.Text.Secondary
			case Waiting, Error:
				if st.Monochrome {
					color = primary
				}
				paintAttention(p, resolvedTone, cx, cy, color)
				return
			}
		}
		box := ui.Rect{X: cx - 3.5, Y: cy - 3.5, W: 7, H: 7}
		if resolvedTone == Hibernated {
			p.StrokeDashed(box, color, 3.5, 1)
			return
		}
		if resolvedTone == Offline {
			p.Border(box, color, 1, 3.5)
			return
		}
		isReduced := reduced.Peek() || p.ReduceMotion()
		moving := !isReduced && !p.Disabled() && (resolvedTone == Running || resolvedTone == Unknown)
		var animRect ui.Rect
		animate := false
		if moving {
			size := float32(11)
			if resolvedTone == Unknown {
				size = 10
			}
			animRect = ui.Rect{X: cx - size/2, Y: cy - size/2, W: size, H: size}
			if !paintutil.VisibleOverlap(animRect, p.Visible()) {
				return
			}
			animate = paintutil.PaintActive(c, animRect, p.Visible())
		}
		curPace := pace.Peek()
		if resolvedTone == Unknown {
			head := -math.Pi / 4
			if animate {
				head = spinnerpaint.ArcHead(p.Now(), false)
				motion.RequestFrame(p, curPace)
			}
			spinnerpaint.PaintArc(p, ui.Rect{X: cx - 5, Y: cy - 5, W: 10, H: 10}, color, s.Color{}, head)
			return
		}
		ink := color
		if st.Monochrome && o.Semantics != DotMinimal {
			if !animate {
				paintMonochromeDot(p, control, primary, resolvedTone, cx, cy, box, color)
				return
			}
			ink = primary
		}
		if animate {
			paintPulse(p, box, animRect, ink, curPace)
			return
		}
		p.Fill(box, ink, 3.5)
	})
	return dot
}

func paintPulse(p *ui.Painter, box, halo ui.Rect, color s.Color, pace motion.FramePace) {
	wave := paintutil.CosinePulse(p.Now(), sessionPulsePeriod)
	p.Fill(halo, color.Alpha(.05+.13*wave), 5.5)
	p.Fill(box, color.Alpha(.72+.28*wave), 3.5)
	motion.RequestFrame(p, pace)
}

func paintAttention(p *ui.Painter, tone Tone, cx, cy float32, ink s.Color) {
	if tone == Waiting {
		p.Border(ui.Rect{X: cx - 4, Y: cy - 4, W: 8, H: 8}, ink, 2, 4)
	} else {
		p.Fill(ui.Rect{X: cx - 3.5, Y: cy - 3.5, W: 7, H: 7}, ink, 1.5)
	}
}

// paintMonochromeDot distinguishes every non-hollow/non-arc tone through
// shape, contrast, and motion so monochrome and reduced-motion states remain
// visually separable without color cues.
func paintMonochromeDot(p *ui.Painter, control, primary s.Color, tone Tone, cx, cy float32, box ui.Rect, color s.Color) {
	switch tone {
	case Error, Waiting:
		paintAttention(p, tone, cx, cy, primary)
	case Agents:
		p.Fill(ui.Rect{X: cx - 4.25, Y: cy - 1.75, W: 3.5, H: 3.5}, color, 1.75)
		p.Fill(ui.Rect{X: cx + 0.75, Y: cy - 1.75, W: 3.5, H: 3.5}, color, 1.75)
	case Unread:
		p.Fill(box, primary, 3.5)
	case Idle:
		p.Fill(ui.Rect{X: cx - 2.5, Y: cy - 2.5, W: 5, H: 5}, control, 2.5)
	case Running:
		// Under monochrome + reduced motion, draw a crisp outer halo ring around
		// the active core so Running stays distinct from Unread.
		p.Border(ui.Rect{X: cx - 4.5, Y: cy - 4.5, W: 9, H: 9}, control, 1, 4.5)
		p.Fill(ui.Rect{X: cx - 2.5, Y: cy - 2.5, W: 5, H: 5}, primary, 2.5)
	default:
		p.Fill(box, color, 3.5)
	}
}

func dotColors(tok theme.Tokens, st statuscore.Dot) (dotColor, pauseColor s.Color) {
	base := tok.Status.Neutral.Mark
	switch Tone(st.Tone) {
	case Idle:
		base = tok.Border.Control
	case Running:
		base = tok.Status.Info.Mark
	case Waiting:
		base = tok.Status.Warning.Mark
	case Agents:
		base = tok.Accent.Purple.Mark
	case Unread:
		base = tok.Accent.Green.Mark
	case Error:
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

func resolveTokens(tok *theme.Tokens) *theme.Tokens {
	if tok != nil {
		return tok
	}
	if mount.CurrentOrNil() != nil {
		return theme.TokensOf().Peek()
	}
	return theme.TokensPtrFor(nil)
}

// UnreadColor returns the unread indicator dot color from resolved theme tokens.
// When tok is nil, it samples a non-reactive fallback snapshot of the active
// window's scoped tokens (or default Light tokens outside a window); pass
// tokens.Get() from [theme.TokensOf] inside reactive closures to track theme changes.
func UnreadColor(tok *theme.Tokens) s.Color {
	return resolveTokens(tok).Accent.Green.Mark
}

// UnreadInk returns the unread indicator ink from resolved theme tokens, tuned
// to the supplied dot saturation mode so leading unread accents match
// [StatusDot]. When tok is nil, it samples a non-reactive fallback snapshot of
// the active window's scoped tokens (or default Light tokens outside a window);
// pass tokens.Get() from [theme.TokensOf] inside reactive closures to track theme changes.
func UnreadInk(tok *theme.Tokens, sat DotSaturation) s.Color {
	resolved := resolveTokens(tok)
	st := statuscore.Unread.Dot(statuscore.Saturation(sat))
	if st.Monochrome {
		return resolved.Text.Primary
	}
	if st.MarkMix < 1 {
		return resolved.Status.Neutral.Mark.Mix(resolved.Accent.Green.Mark, st.MarkMix)
	}
	return resolved.Accent.Green.Mark
}
