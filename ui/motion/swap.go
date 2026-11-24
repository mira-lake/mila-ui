package motion

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
)

const (
	textSwapDefaultDuration = 220 * time.Millisecond
	textSwapDefaultShift    = float32(7)
	textSwapFadeInOnlyShift = float32(5)
)

// TextSwapDirection selects the vertical travel direction for TextSwap.
type TextSwapDirection uint8

const (
	// TextSwapUp drifts outgoing text upward while incoming text rises from below.
	TextSwapUp TextSwapDirection = iota
	// TextSwapDown drifts outgoing text downward while incoming text descends from above.
	TextSwapDown
)

// TextSwapOptions configures stable-width directional short-label handoffs for
// TextSwap and RenderTextSwap. Its zero value is safe: 220ms duration, 7 DIP
// upward travel, single accessible label, and immediate settling under
// ReduceMotion, disabled ancestors, or hidden windows.
type TextSwapOptions struct {
	// Direction selects upward (default) or downward travel.
	Direction TextSwapDirection
	// Duration overrides the handoff duration (default 220ms).
	Duration time.Duration
	// Shift overrides the vertical travel distance in DIPs (default 7).
	Shift float32
	// Color supplies the current label color so outgoing layers preserve their
	// prior semantic tone during a status change. Zero inherits surrounding color.
	Color ui.Color
	// ReduceMotion suppresses animated swapping for this instance, converging
	// with the system ReduceMotion preference.
	ReduceMotion bool
	// AccessHidden marks the visual swap layers hidden from assistive
	// technology when an enclosing control already owns the accessible label.
	AccessHidden bool
	// Build optionally constructs each visual text layer (incoming with
	// ghost=false, outgoing with ghost=true). When nil, a default single-line
	// ui.Text is rendered with Color applied when non-zero.
	Build func(text string, color ui.Color, ghost bool) ui.Element
}

// TextSwapStepOptions configures one owner-scoped TextSwapState.Step update for
// composite controls (such as card.ToolCall) that gate when a label transition
// may fire or cancel.
type TextSwapStepOptions struct {
	// Direction selects upward (default) or downward travel.
	Direction TextSwapDirection
	// Duration overrides the handoff duration (default 220ms).
	Duration time.Duration
	// Shift overrides the vertical travel distance in DIPs (default 7).
	Shift float32
	// Color supplies the current label color stored for the outgoing ghost.
	Color ui.Color
	// Visible reports whether the label slot is currently shown. Hiding the
	// slot cancels any in-flight swap immediately.
	Visible bool
	// Suppress updates the tracked baseline without starting a new swap.
	Suppress bool
	// AllowEnterFromHidden allows a subtle directional fade-in when Visible
	// transitions from false to true with non-empty text.
	AllowEnterFromHidden bool
	// Cancel immediately terminates any in-flight swap and updates the baseline.
	Cancel bool
	// ReduceMotion suppresses animated swapping for this instance, converging
	// with the system ReduceMotion preference.
	ReduceMotion bool
}

// TextSwapFrame is an immutable per-frame pose returned by TextSwapState.Step
// and consumed by RenderTextSwap.
type TextSwapFrame struct {
	rolling   bool
	progress  float32
	oldText   string
	oldColor  ui.Color
	shift     float32
	direction TextSwapDirection
	fadeInNew bool
}

// Active reports whether a directional text swap is currently animating.
func (f TextSwapFrame) Active() bool { return f.rolling }

// TextSwapState retains the previous label and in-flight animation flag for
// owner-scoped swaps stepped through TextSwapState.Step. Store it via ui.Local
// on the stable parent element that survives child branch changes; it holds no
// external resources and requires no Close call.
type TextSwapState struct {
	initialized  bool
	lastText     string
	lastColor    ui.Color
	lastVisible  bool
	oldText      string
	oldColor     ui.Color
	fadeInOnly   bool
	rolling      bool
	lateDisabled bool
}

func swapDuration(d time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return textSwapDefaultDuration
}

func swapShift(s float32) float32 {
	if finitePositive(s) {
		return s
	}
	return textSwapDefaultShift
}

// Step advances an owner-scoped text swap on owner under channel key and
// returns the current frame pose for RenderTextSwap. Rapid text updates
// mid-flight smoothly transition from the previously displayed label to the
// latest one without overlapping ghosts or layout shifts.
func (st *TextSwapState) Step(c *ui.Context, owner ui.Element, key string, text string, o TextSwapStepOptions) TextSwapFrame {
	if !st.initialized {
		st.initialized = true
		st.lastText = text
		st.lastColor = o.Color
		st.lastVisible = o.Visible
		owner.Jump(key, 1)
		return TextSwapFrame{}
	}
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	unavailable := o.Cancel || !o.Visible || reduced || c.WindowHidden() || !c.WindowActive() || owner.IsDisabled() || st.lateDisabled
	if unavailable {
		st.lastText = text
		st.lastColor = o.Color
		st.lastVisible = o.Visible
		st.rolling = false
		st.fadeInOnly = false
		owner.Jump(key, 1)
		return TextSwapFrame{}
	}
	changed := false
	if !o.Suppress {
		if st.lastVisible && text != st.lastText && st.lastText != "" && text != "" {
			st.oldText = st.lastText
			st.oldColor = st.lastColor
			st.fadeInOnly = false
			changed = true
		} else if !st.lastVisible && o.AllowEnterFromHidden && text != "" {
			st.oldText = ""
			st.oldColor = o.Color
			st.fadeInOnly = true
			changed = true
		}
	}
	st.lastText = text
	st.lastColor = o.Color
	st.lastVisible = o.Visible
	if changed {
		st.rolling = true
		owner.Jump(key, 0)
	}
	if !st.rolling {
		return TextSwapFrame{}
	}
	progress := owner.AnimateTo(key, 1, ui.Animation{Duration: swapDuration(o.Duration), Ease: ui.Linear})
	if progress >= 1 && owner.Settled(key) {
		st.rolling = false
		st.fadeInOnly = false
		return TextSwapFrame{}
	}
	return TextSwapFrame{
		rolling:   true,
		progress:  progress,
		oldText:   st.oldText,
		oldColor:  st.oldColor,
		shift:     swapShift(o.Shift),
		direction: o.Direction,
		fadeInNew: st.fadeInOnly,
	}
}

type textSwapStateKey struct{}
type textSwapHandleKey struct{}

// TextSwap renders a clipped 1-column grid that smoothly hands off short
// single-line labels while preserving a stable max(old, new) width throughout
// the transition. Outgoing ghost layers are pass-through and hidden from
// assistive technology so only the current label remains accessible (or all
// layers stay hidden when AccessHidden is set). Reduced motion, disabled
// ancestors, hidden or inactive windows, and offscreen instances swap
// immediately with zero pending frames.
func TextSwap(c *ui.Context, text string, o TextSwapOptions) ui.Element {
	wrap := ui.Grid(c).Columns(1).Clip().MinWidth(0)
	if o.AccessHidden {
		wrap.AccessHidden(true)
	}
	st := ui.Local(wrap, textSwapStateKey{}, func() TextSwapState { return TextSwapState{} })
	disabledNow := wrap.IsDisabled()
	if disabledNow {
		st.lateDisabled = true
	}
	inView := wrap.InView()
	// On frame 1 st.initialized is false so Step initializes quietly; on frame 2+
	// !inView suppresses transitions for offscreen or hidden-route instances.
	cancel := st.initialized && !inView
	frame := st.Step(c, wrap, "text-swap", text, TextSwapStepOptions{
		Direction:    o.Direction,
		Duration:     o.Duration,
		Shift:        o.Shift,
		Color:        o.Color,
		Visible:      text != "",
		Cancel:       cancel,
		ReduceMotion: o.ReduceMotion,
	})
	if frame.rolling || (st.lateDisabled && !disabledNow) {
		ref := handlepool.Local(c, wrap, textSwapHandleKey{})
		wrap.Bind(ref)
		services := c.Services()
		wrap.Draw(func(_ *ui.Painter, _ ui.Rect) {
			if target := c.Resolve(*ref); target.Valid() {
				if d := target.IsDisabled(); d != st.lateDisabled {
					st.lateDisabled = d
					if d {
						st.rolling = false
					}
					services.Invalidate()
				}
			}
		})
	}
	return populateTextSwap(c, wrap, frame, text, o)
}

// RenderTextSwap renders an owner-scoped TextSwapFrame produced by
// TextSwapState.Step inside a clipped 1-column grid with stable max(old, new)
// width and pass-through, accessibility-hidden outgoing layers.
func RenderTextSwap(c *ui.Context, frame TextSwapFrame, text string, o TextSwapOptions) ui.Element {
	wrap := ui.Grid(c).Columns(1).Clip().MinWidth(0)
	if o.AccessHidden {
		wrap.AccessHidden(true)
	}
	return populateTextSwap(c, wrap, frame, text, o)
}

func populateTextSwap(c *ui.Context, wrap ui.Element, frame TextSwapFrame, current string, o TextSwapOptions) ui.Element {
	build := o.Build
	if build == nil {
		build = func(label string, ink ui.Color, _ bool) ui.Element {
			el := ui.Text(c, label).MinWidth(0).SingleLine().Ellipsis("…")
			if ink.A != 0 {
				el.TextColor(ink)
			}
			return el
		}
	}
	return wrap.Children(func() {
		incoming := build(current, o.Color, false)
		incoming.ColumnStart(1).RowStart(1)
		if o.AccessHidden {
			incoming.AccessHidden(true)
		}
		if !frame.rolling {
			return
		}
		enterT := easeOutCubic(frame.progress)
		enterAlpha := easeOutCubic(clamp01(frame.progress / .82))
		shift := frame.shift
		if frame.fadeInNew {
			shift = min(shift, textSwapFadeInOnlyShift)
		}
		sign := float32(1)
		if frame.direction == TextSwapDown {
			sign = -1
		}
		enterY := sign * shift * (1 - enterT)
		incoming.Translate(0, enterY).Opacity(enterAlpha)

		exitT := easeOutCubic(clamp01(frame.progress / .68))
		exitY := -sign * shift * exitT
		exitAlpha := 1 - exitT
		// Keep the outgoing layer mounted through the entire roll (even once
		// exitAlpha hits 0 in the second half) so the 1-column Grid keeps a
		// stable max(old, new) width and clickable target geometry until settle.
		if frame.oldText != "" {
			outgoing := build(frame.oldText, frame.oldColor, true)
			outgoing.ColumnStart(1).RowStart(1).PassThrough().AccessHidden(true).
				Translate(0, exitY).Opacity(exitAlpha)
		}
	})
}
