package button

import (
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	undoDrainBaseDuration  = 220 * time.Millisecond
	undoDrainExtraDuration = 100 * time.Millisecond
)

var undoTicketSequence atomic.Uint64

func allocateUndoTicket() uint64 {
	for {
		last := undoTicketSequence.Load()
		next := last + 1
		if next == 0 {
			panic("button: undo ticket sequence exhausted")
		}
		if undoTicketSequence.CompareAndSwap(last, next) {
			return next
		}
	}
}

// UndoButtonOptions configures a delayed action with a reversible waiting window.
// Duration defaults to 2.5 seconds; FeedbackDuration defaults to 600 milliseconds.
// OnCommit receives a process-unique attempt ticket after the deadline build has
// applied the host's availability. Report the result with
// UndoButtonState.Complete on the UI thread.
type UndoButtonOptions struct {
	Style                                            Style
	Icon                                             *ui.SVG
	Duration, FeedbackDuration                       time.Duration
	UndoLabel, BusyLabel, SuccessLabel, FailureLabel string
	OnCommit                                         func(ticket uint64)
}

// UndoButtonPhase describes a waiting window or a caller-reported action result.
type UndoButtonPhase int

const (
	// UndoIdle is ready to open a new waiting window.
	UndoIdle UndoButtonPhase = iota
	// UndoPending allows another activation or focused Escape to cancel.
	UndoPending
	// UndoCommitting waits for the host's receipt and blocks activation.
	UndoCommitting
	// UndoSucceeded displays a success receipt, never inferred from elapsed time.
	UndoSucceeded
	// UndoFailed displays a failed receipt; activation starts a fresh window.
	UndoFailed
)

// UndoButtonState retains one button's state with its original object and window.
// The zero value is ready. Do not copy an active state or share it between
// controls. Methods run on the UI thread; publish asynchronous receipts through
// Window.Update. Native removal resets feedback and invalidates outstanding
// tickets. Host work and authoritative object changes remain caller-owned.
type UndoButtonState struct {
	phase      UndoButtonPhase
	ticket     uint64
	start      time.Time
	duration   time.Duration
	feedbackAt time.Time
	settled    bool
	mount      *undoButtonMount
}

// Phase returns the current phase. A nil state is idle.
func (s *UndoButtonState) Phase() UndoButtonPhase {
	if s == nil {
		return UndoIdle
	}
	return s.phase
}

// Settled reports that success feedback has finished. The host may now collapse
// the original row, remove its object, or Reset a reusable standalone action.
// It stays true until reset; success alone never removes host content.
func (s *UndoButtonState) Settled() bool { return s != nil && s.settled }

// Complete accepts only the current committing ticket. A nil error shows
// success; an error shows retryable failure. Stale and duplicate receipts return
// false. This updates presentation only; the host owns the actual result and
// error details. Request a view update after calling outside an input action.
func (s *UndoButtonState) Complete(ticket uint64, err error) bool {
	if s == nil || s.phase != UndoCommitting || ticket == 0 || s.ticket != ticket {
		return false
	}
	s.phase = UndoSucceeded
	if err != nil {
		s.phase = UndoFailed
	}
	return true
}

// Reset immediately returns to idle and invalidates previous attempt tickets.
// It does not cancel host I/O or reverse an already submitted action.
func (s *UndoButtonState) Reset() {
	if s == nil {
		return
	}
	s.ticket = 0
	s.phase, s.start, s.feedbackAt, s.settled = UndoIdle, time.Time{}, time.Time{}, false
}

type undoButtonMount struct {
	state          *UndoButtonState
	phase          UndoButtonPhase
	deadlineQueued bool
	drain          hold.RetractTracker
	drainColor     ui.Color
}

// Close detaches the mounted button and invalidates its outstanding ticket.
// Call it on the UI thread when retiring the action. The state can be mounted again.
func (s *UndoButtonState) Close() {
	if s == nil || s.mount == nil {
		return
	}
	s.Reset()
	s.mount.state = nil
	s.mount = nil
}

// Close invalidates presentation receipts when the native owner is removed.
func (m *undoButtonMount) Close() error {
	if m.state != nil && m.state.mount == m {
		m.state.Close()
	}
	m.state = nil
	m.deadlineQueued = false
	return nil
}

// UndoButton renders a native action whose full face fills from bottom to top
// during its undo window. Set c.Key first and retain state per object/window.
// A click, Enter or Space starts the window; another activation cancels it.
// Focused Escape also cancels. Hiding, leaving the viewport, window hiding,
// disabling or changing Duration cancels a pending window. Hover and blur do
// not pause it. Nil state or OnCommit disables the control.
//
// It shares Style and reserves the largest label width across phases.
// Icon defaults to Timer; pending uses Undo2 and success uses Check. Reduced
// motion retains the essential timed fill without feathered crest or press
// movement. Use only OnCommit for the action, never the returned element's
// OnClick or Clicked. The returned element supports this build's layout/focus
// configuration.
func UndoButton(c *ui.Context, state *UndoButtonState, label string, o UndoButtonOptions) ui.Element {
	b := motionButtonBase(c, o.Style.Busy || state.Phase() == UndoCommitting).Role(ui.RoleButton)
	m := ui.Local(b, "mila-undo", func() undoButtonMount { return undoButtonMount{} })
	if m.state != state {
		_ = m.Close()
		m.state = state
		m.drain.Clear()
		if state != nil {
			state.Reset()
			state.mount = m
		}
	}
	style := o.Style
	style.Disabled = style.Disabled || state == nil || o.OnCommit == nil
	duration := o.Duration
	if duration <= 0 {
		duration = 2500 * time.Millisecond
	}
	feedback := o.FeedbackDuration
	if feedback <= 0 {
		feedback = 600 * time.Millisecond
	}
	style.Busy = style.Busy || state.Phase() == UndoCommitting
	style.Disabled = style.Disabled || state.Phase() == UndoSucceeded
	styleMotionButton(c, b, style).AlignSelf(ui.Start)
	availability := watchButton(c, b)
	if state != nil {
		if state.phase == UndoPending && (m.deadlineQueued || style.Busy || b.IsDisabled() || availability.disabled || !b.InView() || c.WindowHidden() || state.duration != duration) {
			state.Reset()
			m.drain.Clear()
		}
		if !style.Busy && b.Clicked() {
			switch state.phase {
			case UndoIdle, UndoFailed:
				state.Reset()
				m.deadlineQueued = false
				availability.disabled = false
				state.ticket = allocateUndoTicket()
				state.phase, state.start, state.duration = UndoPending, c.Now(), duration
			case UndoPending:
				state.Reset()
			}
		}
		if state.phase == UndoPending {
			if b.Shortcut(0, ui.KeyEscape) {
				state.Reset()
			} else if remaining := state.duration - c.Now().Sub(state.start); remaining > 0 {
				c.After(remaining)
			} else {
				ticket := state.ticket
				// Offer a ticket once. If the completed tree suppresses the
				// action even its painter may be skipped. Reconcile on the
				// following build so re-enabling cannot replay it.
				m.deadlineQueued = true
				c.After(0)
				onButtonDeadline(c, b, func() {
					if state.phase == UndoPending && state.ticket == ticket {
						state.phase = UndoCommitting
						o.OnCommit(ticket)
					}
				})
			}
		}
		if state.phase == UndoSucceeded && !state.settled && b.InView() && !c.WindowHidden() {
			if state.feedbackAt.IsZero() {
				state.feedbackAt = c.Now().Add(feedback)
			}
			if remaining := state.feedbackAt.Sub(c.Now()); remaining > 0 {
				c.After(remaining)
			} else {
				state.settled = true
			}
		}
	}
	phase := state.Phase()
	labels := undoButtonLabels(c, label, o, phase)
	shown := labels[phase]
	icon := o.Icon
	if icon == nil {
		icon = icons.Timer()
	}
	switch phase {
	case UndoPending:
		icon = icons.Undo2()
	case UndoSucceeded:
		icon = icons.Check()
	case UndoFailed:
		icon = icons.TriangleAlert()
	}
	b.Label(shown).Tooltip(shown)
	tok := theme.TokensOf(c)
	if phase == UndoPending {
		// Keep the whole reservoir legible after the pointer leaves an
		// otherwise transparent icon action. No extra outline or layout slot.
		if style.IconOnly && style.Variant != Primary && !b.Pressed() {
			if tok.Mode == theme.AppearanceBlack {
				b.Background(tok.Surface.Canvas)
				if !b.Hovered() {
					b.Border(theme.BorderWidthBase, tok.Border.Subtle)
				}
			} else {
				b.Background(tok.Action.GhostPressed)
			}
		}
		b.Description(i18n.Text(c, "undoHint", map[string]any{"seconds": duration.Seconds()}))
	} else if phase == UndoSucceeded {
		// Keep activation blocked (Disabled) while clearing the disabled face
		// so the restrained success wash, hairline border and semantic ink
		// paint cleanly on both icon-only and text UndoButtons.
		b.DimDisabled(false).
			Background(ui.Transparent).
			Border(theme.BorderWidthBase, ui.Transparent).
			TextColor(tok.Status.Success.Text)
	}
	if m.phase != phase {
		c.Announce(shown)
		m.phase = phase
	}
	if !style.IconOnly {
		width := float32(0)
		padding, gap := sizeSpacing(style.Size, c.Theme())
		fontSize := buttonFontSize(tok, style)
		for _, text := range labels {
			width = max(width, buttonLabelWidth(c, text, fontSize))
		}
		b.MinWidth(width + style.Size.IconSize() + gap + 2*padding + 2)
	}
	RenderContent(c, b, shown, Options{Style: style, Icon: icon, Progress: true})
	reduced := motion.Reduced(c, style.ReduceMotion)
	switch phase {
	case UndoPending:
		m.drain.TrackActive(state.start, state.duration)
		m.drainColor = undoFillColor(tok, style, phase, b.Pressed())
		undoButtonFill(c, b, state, style, availability)
	case UndoCommitting, UndoSucceeded:
		m.drain.Clear()
		undoButtonFill(c, b, state, style, availability)
	case UndoIdle:
		allow := !reduced && !style.Busy && !b.IsDisabled() && b.InView() && !c.WindowHidden() && c.WindowActive()
		if m.drain.Sync(c.Now(), allow, false, undoDrainBaseDuration, undoDrainExtraDuration) {
			undoButtonDrain(c, b, m, style, availability)
		}
	default:
		m.drain.Clear()
	}
	return b
}

func undoButtonLabels(c *ui.Context, label string, o UndoButtonOptions, phase UndoButtonPhase) [5]string {
	labels := [5]string{label, o.UndoLabel, o.BusyLabel, o.SuccessLabel, o.FailureLabel}
	keys := [5]string{"", "undoAction", "undoBusy", "undoSuccess", "undoFailure"}
	for i := 1; i < len(labels); i++ {
		// Text buttons reserve every phase's width; square targets need only
		// the current accessible name and tooltip.
		if labels[i] != "" || (o.Style.IconOnly && UndoButtonPhase(i) != phase) {
			continue
		}
		var args map[string]any
		if i == 1 {
			args = map[string]any{"action": label}
		}
		labels[i] = i18n.Text(c, keys[i], args)
	}
	return labels
}

func undoFillColor(tok theme.Tokens, style Style, phase UndoButtonPhase, pressed bool) ui.Color {
	color := tok.Selection.SurfacePressed
	if tok.Mode == theme.AppearanceBlack {
		color = tok.Border.Hairline
	}
	switch {
	case phase == UndoSucceeded:
		color = tok.Status.Success.Surface
		if tok.Mode == theme.AppearanceBlack {
			color = tok.Status.Success.SurfaceHover
		}
	case style.Variant == Primary:
		color = tok.Action.PrimaryPressed
		if pressed {
			color = tok.Action.PrimaryHover
		}
	case style.Variant == Danger:
		color = tok.Action.DangerSurfacePressed
	}
	return color
}

func drawUndoReservoir(p *ui.Painter, bounds ui.Rect, radius, fraction float32, color ui.Color, feathered bool) {
	if fraction <= 0 || bounds.W <= 0 || bounds.H <= 0 || color.A == 0 {
		return
	}
	f := min(max(fraction, 0), 1)
	p.Clip(bounds, radius, func() {
		if f >= 1 {
			p.Fill(bounds, color, 0)
			return
		}
		if feathered {
			// Render the entire liquid body and its 4-stop C1 smoothstep
			// meniscus as ONE continuous translated gradient op. Both GPU and
			// CPU renderers clamp t >= stops[3].At to color, eliminating both
			// the 1px Porter-Duff seam on opaque OLED/Primary fills and
			// unnecessary extra scene.Stops growth while keeping 28-36 DIP
			// slow-rising motion completely stair-free.
			feather := min(max(bounds.H*0.24, 5), 9)
			totalH := bounds.H + feather
			dy := totalH * (1 - f)
			pStop := feather / totalH
			var stops [4]ui.GradientStop
			stops[0] = ui.GradientStop{At: 0, Color: paintutil.TransparentOf(color)}
			for i := 1; i <= 2; i++ {
				u := float32(i) / 3
				stops[i] = ui.GradientStop{At: u * pStop, Color: theme.ScaleAlpha(color, hold.Smoothstep(u))}
			}
			stops[3] = ui.GradientStop{At: pStop, Color: color}
			p.Transform(ui.Translation(0, dy), 0, 0, func() {
				p.FillGradient(
					ui.Rect{X: bounds.X, Y: bounds.Y - feather, W: bounds.W, H: totalH},
					ui.LinearGradient{Angle: 180, Stops: stops[:]},
					0,
				)
			})
			return
		}
		// Reduced motion keeps a crisp flat subpixel-translated edge with no
		// feathered meniscus.
		dy := bounds.H * (1 - f)
		p.Transform(ui.Translation(0, dy), 0, 0, func() {
			p.Fill(bounds, color, 0)
		})
	})
}

func undoButtonFill(c *ui.Context, b ui.Element, s *UndoButtonState, style Style, availability *buttonAvailability) {
	tok := theme.TokensOf(c)
	color := undoFillColor(tok, style, s.phase, b.Pressed())
	// MyGo draws Element.Border before Draw. In OLED Black the opaque reservoir
	// and success fills would otherwise paint over the border, so re-stroke the
	// active OLED boundary after the fill. In Light/Dark, UndoSucceeded also
	// frames its restrained translucent wash with the semantic success border.
	strokeBorder := ui.Transparent
	if tok.Mode == theme.AppearanceBlack {
		strokeBorder = undoOLEDActiveBorder(tok, style, s.phase, b.Hovered() && !b.IsDisabled(), b.Pressed() && !b.IsDisabled())
	} else if s.phase == UndoSucceeded {
		strokeBorder = tok.Status.Success.Border
	}
	start, duration, phase := s.start, s.duration, s.phase
	radius, reduced := buttonRadius(tok, style), motion.Reduced(c, style.ReduceMotion)
	var pace motion.FramePace
	if phase == UndoPending {
		pace = motion.PaceOf(c, motion.CadenceInteractive)
	}
	b.Draw(func(p *ui.Painter, bounds ui.Rect) {
		if !paintutil.VisibleOverlap(bounds, p.Visible()) {
			return
		}
		fraction := float32(1)
		if phase == UndoPending {
			if availability.disabledAtPaint(c) {
				return
			}
			fraction = min(max(float32(p.Now().Sub(start))/float32(duration), 0), 1)
		}
		drawUndoReservoir(p, bounds, radius, fraction, color, !reduced)
		if strokeBorder.A > 0 {
			p.Stroke(bounds, strokeBorder, radius, theme.BorderWidthBase)
		}
		if phase == UndoPending && fraction < 1 && !c.WindowHidden() && c.WindowActive() {
			motion.RequestFrame(p, pace)
		}
	})
}

func undoButtonDrain(c *ui.Context, b ui.Element, m *undoButtonMount, style Style, availability *buttonAvailability) {
	tok := theme.TokensOf(c)
	radius := buttonRadius(tok, style)
	pace := motion.PaceOf(c, motion.CadenceInteractive)
	drainStart, drainDur, drainFrom := m.drain.RetractTiming()
	baseColor := m.drainColor
	hovered := b.Hovered() && !b.IsDisabled()
	pressed := b.Pressed() && !b.IsDisabled()
	// When an IconOnly Quiet undo button cancels while unhovered (e.g. Escape
	// or moving pointer away right after clicking), fade its reservoir well
	// out alongside the draining liquid instead of snapping the well off on
	// frame 0.
	fadeWellBg := ui.Transparent
	fadeWellBorder := ui.Transparent
	if style.IconOnly && style.Variant != Primary && !hovered && !pressed {
		if tok.Mode == theme.AppearanceBlack {
			fadeWellBorder = tok.Border.Subtle
		} else {
			fadeWellBg = tok.Action.GhostPressed
		}
	}
	strokeBorder := ui.Transparent
	if tok.Mode == theme.AppearanceBlack && (hovered || pressed || (style.Variant != Quiet && !style.IconOnly)) {
		strokeBorder = undoOLEDActiveBorder(tok, style, UndoIdle, hovered, pressed)
	}
	b.Draw(func(p *ui.Painter, bounds ui.Rect) {
		if !paintutil.PaintActive(c, bounds, p.Visible()) || availability.disabledAtPaint(c) {
			return
		}
		t := min(max(float32(p.Now().Sub(drainStart))/float32(drainDur), 0), 1)
		if t >= 1 {
			return
		}
		fraction, fillFade, wellFade := hold.RetractSample(drainFrom, t)
		if fadeWellBg.A > 0 {
			if well := theme.ScaleAlpha(fadeWellBg, wellFade); well.A > 0 {
				p.Clip(bounds, radius, func() {
					p.Fill(bounds, well, 0)
				})
			}
		}
		drawUndoReservoir(p, bounds, radius, fraction, theme.ScaleAlpha(baseColor, fillFade), true)
		if strokeBorder.A > 0 {
			p.Stroke(bounds, strokeBorder, radius, theme.BorderWidthBase)
		} else if fadeWellBorder.A > 0 {
			if wb := theme.ScaleAlpha(fadeWellBorder, wellFade); wb.A > 0 {
				p.Stroke(bounds, wb, radius, theme.BorderWidthBase)
			}
		}
		motion.RequestFrame(p, pace)
	})
}

func undoOLEDActiveBorder(tok theme.Tokens, style Style, phase UndoButtonPhase, hovered, pressed bool) ui.Color {
	if phase == UndoSucceeded {
		return tok.Status.Success.Border
	}
	switch {
	case style.Variant == Primary:
		return ui.Transparent
	case style.Variant == Danger:
		return tok.Action.DangerBorder
	case style.IconOnly || style.Variant == Quiet:
		if pressed {
			return tok.Action.GhostBorderPressed
		}
		if hovered {
			return tok.Action.GhostBorderHover
		}
		return tok.Border.Subtle
	default:
		if pressed {
			return tok.Action.SecondaryBorderPressed
		}
		if hovered {
			return tok.Action.SecondaryBorderHover
		}
		return tok.Action.SecondaryBorder
	}
}
