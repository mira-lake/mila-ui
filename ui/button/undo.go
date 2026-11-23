package button

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// UndoButtonOptions configures a delayed action with a reversible waiting window.
// Duration defaults to 2.5 seconds; FeedbackDuration defaults to 600 milliseconds.
// OnCommit receives an attempt ticket once the window expires. Like HoldButton's
// OnConfirm, it runs during construction: enqueue work and collection mutations
// in the host. Report the result with UndoButtonState.Complete on the UI thread.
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
	if s == nil || s.phase != UndoCommitting || s.ticket != ticket {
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
	s.ticket++
	s.phase, s.start, s.feedbackAt, s.settled = UndoIdle, time.Time{}, time.Time{}, false
}

type undoButtonMount struct {
	state *UndoButtonState
	phase UndoButtonPhase
	path  ui.Path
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
// motion retains the essential timed fill without ripples or press movement.
// Use only OnCommit for the action, never the returned element's OnClick or
// Clicked. The returned element supports this build's layout/focus configuration.
func UndoButton(c *ui.Context, state *UndoButtonState, label string, o UndoButtonOptions) ui.Element {
	b := ui.ButtonBase(c).Role(ui.RoleButton)
	m := ui.Local(b, "mila-undo", func() undoButtonMount { return undoButtonMount{} })
	if m.state != state {
		_ = m.Close()
		m.state = state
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
	StyleButton(c, b, style).AlignSelf(ui.Start)
	if state != nil {
		if state.phase == UndoPending && (b.IsDisabled() || !b.InView() || c.WindowHidden() || state.duration != duration) {
			state.Reset()
		}
		if b.Clicked() {
			switch state.phase {
			case UndoIdle, UndoFailed:
				state.Reset()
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
				state.phase = UndoCommitting
				o.OnCommit(state.ticket)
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
	style.Busy = o.Style.Busy || phase == UndoCommitting
	style.Disabled = o.Style.Disabled || state == nil || o.OnCommit == nil || phase == UndoSucceeded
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
	// A synchronous receipt may already have replaced the committing phase.
	b.Disabled(style.Disabled || style.Busy).Busy(style.Busy).Label(shown).Tooltip(shown)
	tok := theme.TokensFor(c.Theme())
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
		padding, gap := style.Size.spacing(c.Theme())
		for _, text := range labels {
			width = max(width, buttonLabelWidth(c, text))
		}
		b.MinWidth(width + style.Size.IconSize() + gap + 2*padding + 2)
	}
	RenderContent(c, b, shown, Options{Style: style, Icon: icon, Progress: true})
	if phase == UndoPending || phase == UndoCommitting || phase == UndoSucceeded {
		undoButtonFill(c, b, state, m, style)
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

func undoButtonFill(c *ui.Context, b ui.Element, s *UndoButtonState, m *undoButtonMount, style Style) {
	tok := theme.TokensFor(c.Theme())
	color := tok.Selection.SurfacePressed
	if tok.Mode == theme.AppearanceBlack {
		color = tok.Border.Hairline
	}
	switch {
	case s.phase == UndoSucceeded:
		color = tok.Status.Success.Surface
		if tok.Mode == theme.AppearanceBlack {
			color = tok.Status.Success.SurfaceHover
		}
	case style.Variant == Primary:
		color = tok.Action.PrimaryPressed
		if b.Pressed() {
			color = tok.Action.PrimaryHover
		}
	case style.Variant == Danger:
		color = tok.Action.DangerSurfacePressed
	}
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
	radius, reduced := c.Theme().Radius, style.ReduceMotion || c.Preferences().ReduceMotion
	b.Draw(func(p *ui.Painter, bounds ui.Rect) {
		fraction := float32(1)
		if phase == UndoPending {
			fraction = min(max(float32(p.Now().Sub(start))/float32(duration), 0), 1)
		}
		p.Clip(bounds, radius, func() {
			y := bounds.Y + bounds.H*(1-fraction)
			if reduced || fraction == 1 {
				p.Fill(ui.Rect{X: bounds.X, Y: y, W: bounds.W, H: bounds.H * fraction}, color, 0)
				return
			}
			// A sub-DIP ripple tapers to zero at both ends, leaving the rising
			// level as the primary cue. The retained path reuses its storage.
			amplitude := .7 * math.Sin(float64(fraction)*math.Pi)
			clock := p.Now().Sub(start).Seconds() * 2.8
			path := m.path.Reset().MoveTo(bounds.X, bounds.Y+bounds.H)
			const steps = 24
			for i := 0; i <= steps; i++ {
				x := float32(i) / steps
				path.LineTo(bounds.X+bounds.W*x, y+float32(amplitude*math.Sin(float64(x)*2*math.Pi+clock)))
			}
			path.LineTo(bounds.X+bounds.W, bounds.Y+bounds.H).Close()
			p.FillPath(path, color)
		})
		if strokeBorder.A > 0 {
			p.Stroke(bounds, strokeBorder, radius, theme.BorderWidthBase)
		}
		if phase == UndoPending && fraction < 1 {
			p.AnimationFrameRate(30)
		}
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
