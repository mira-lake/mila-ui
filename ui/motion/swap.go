package motion

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
)

const (
	textSwapDefaultDuration = 220 * time.Millisecond
	textSwapDefaultShift    = float32(7)
	textSwapFadeInOnlyShift = float32(5)
	textSwapMaxReservations = 4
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
	// ghost=false, outgoing or invisible width reservations with ghost=true).
	// When nil, a default single-line ui.Text is rendered with Color applied
	// when non-zero.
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
	// Visible reports whether the logical label slot is currently shown. Hiding
	// the slot cancels any in-flight swap immediately. Host/route visibility is
	// tracked independently via owner.InView().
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
	rolling    bool
	enter      textSwapPose
	exit       textSwapPose
	oldText    string
	oldColor   ui.Color
	reserve    []string
	state      *TextSwapState
	ownerWatch paintutil.DisabledWatch
}

type textSwapPose struct {
	y, alpha float32
}

// Active reports whether a directional text swap is currently animating.
func (f TextSwapFrame) Active() bool { return f.rolling }

// TextSwapState retains the previous label and in-flight animation state for
// owner-scoped swaps stepped through TextSwapState.Step. Store it via ui.Local
// on the stable parent element that survives child branch changes; it holds no
// external resources and requires no Close call.
type TextSwapState struct {
	lastText     string
	oldText      string
	lastColor    ui.Color
	oldColor     ui.Color
	reserve      []string
	enterFrom    textSwapPose
	exitFrom     textSwapPose
	lastEnter    textSwapPose
	lastExit     textSwapPose
	initialized  bool
	lastVisible  bool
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
	if uimath.FinitePositive(s) {
		return s
	}
	return textSwapDefaultShift
}

func (st *TextSwapState) retainWidthReservation(label string) {
	if label == "" || slices.Contains(st.reserve, label) {
		return
	}
	if len(st.reserve) < textSwapMaxReservations {
		st.reserve = append(slices.Clip(st.reserve), label)
		return
	}
	// Keep the widest byte-length candidates when a caller rapidly cycles more
	// than textSwapMaxReservations distinct labels within a single 220ms window.
	shortest := 0
	for i := 1; i < len(st.reserve); i++ {
		if len(st.reserve[i]) < len(st.reserve[shortest]) {
			shortest = i
		}
	}
	if len(label) > len(st.reserve[shortest]) {
		st.reserve = slices.Clone(st.reserve)
		st.reserve[shortest] = label
	}
}

func (st *TextSwapState) finish() {
	st.rolling = false
	st.oldText = ""
	st.reserve = nil
}

type textSwapStateKey struct{}

// Step advances an owner-scoped text swap on owner under channel key and
// returns the current frame pose for RenderTextSwap. It gates automatically on
// owner's committed visibility (owner.InView()), window liveness, ReduceMotion,
// and disabled ancestors (including late Disabled(true) applied after Children)
// while keeping logical slot Visible and AllowEnterFromHidden independent from
// host visibility. Rapid interruptions preserve the maximum occupied width
// across the active handoff chain until final settlement while painting at most
// one outgoing ghost.
func (st *TextSwapState) Step(c *ui.Context, owner ui.Element, key string, text string, o TextSwapStepOptions) TextSwapFrame {
	inView := owner.InView()
	disabledNow := owner.IsDisabled()
	if disabledNow {
		st.lateDisabled = true
	}
	if !st.initialized {
		st.initialized = true
		st.lastText = text
		st.lastColor = o.Color
		st.lastVisible = o.Visible
		return TextSwapFrame{}
	}

	reduced := Reduced(c, o.ReduceMotion)
	ownerHidden := !inView
	unavailable := o.Cancel || !o.Visible || ownerHidden || reduced || c.WindowHidden() || !c.WindowActive() || disabledNow || st.lateDisabled

	if unavailable {
		st.lastText = text
		st.lastColor = o.Color
		st.lastVisible = o.Visible
		st.finish()
		if !owner.Settled(key) {
			owner.Jump(key, 1)
		}
		if st.lateDisabled && !disabledNow {
			return TextSwapFrame{
				state:      st,
				ownerWatch: paintutil.BindDisabledWatch(c, owner),
			}
		}
		return TextSwapFrame{}
	}

	changed := false
	if !o.Suppress {
		if st.lastVisible && text != st.lastText && st.lastText != "" && text != "" {
			st.enterFrom = textSwapPose{}
			st.exitFrom = textSwapPose{alpha: 1}
			if st.rolling {
				st.exitFrom = st.lastEnter
				if text == st.oldText && st.lastExit.alpha > 0 {
					st.enterFrom = st.lastExit
				}
				st.retainWidthReservation(st.oldText)
			}
			st.oldText = st.lastText
			st.oldColor = st.lastColor
			changed = true
		} else if !st.lastVisible && o.AllowEnterFromHidden && text != "" {
			st.oldText = ""
			st.oldColor = o.Color
			st.reserve = nil
			st.enterFrom = textSwapPose{}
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
		st.finish()
		return TextSwapFrame{}
	}
	shift := swapShift(o.Shift)
	if st.oldText == "" {
		shift = min(shift, textSwapFadeInOnlyShift)
	}
	if o.Direction == TextSwapDown {
		shift = -shift
	}
	enter := st.enterFrom
	if enter.alpha == 0 {
		// A ghost that already faded out enters from the configured side.
		enter.y = shift
	}
	enter.y *= 1 - easeOutCubic(progress)
	enter.alpha += (1 - enter.alpha) * easeOutCubic(progress/.82)
	exitT := easeOutCubic(progress / .68)
	st.lastEnter = enter
	st.lastExit = textSwapPose{
		y:     st.exitFrom.y + (-shift-st.exitFrom.y)*exitT,
		alpha: st.exitFrom.alpha * (1 - exitT),
	}
	return TextSwapFrame{
		rolling:    true,
		enter:      st.lastEnter,
		exit:       st.lastExit,
		oldText:    st.oldText,
		oldColor:   st.oldColor,
		reserve:    st.reserve,
		state:      st,
		ownerWatch: paintutil.BindDisabledWatch(c, owner),
	}
}

// TextSwap renders a clipped 1-column grid that smoothly hands off short
// single-line labels while preserving a stable max(old, new) width throughout
// the transition (including across rapid mid-flight interruptions). Outgoing
// ghost layers are input-inert, unselectable and hidden from assistive
// technology so only the current label remains accessible and selectable (or
// all layers stay hidden when AccessHidden is set). Reduced motion, disabled
// ancestors, hidden or inactive windows, and offscreen instances swap
// immediately with zero pending frames.
func TextSwap(c *ui.Context, text string, o TextSwapOptions) ui.Element {
	wrap := ui.Grid(c).Columns(1).Clip().MinWidth(0)
	if o.AccessHidden {
		wrap.AccessHidden(true)
	}
	st := ui.Local(wrap, textSwapStateKey{}, func() TextSwapState { return TextSwapState{} })
	frame := st.Step(c, wrap, "text-swap", text, TextSwapStepOptions{
		Direction:    o.Direction,
		Duration:     o.Duration,
		Shift:        o.Shift,
		Color:        o.Color,
		Visible:      text != "",
		ReduceMotion: o.ReduceMotion,
	})
	return populateTextSwap(c, wrap, frame, text, o)
}

// RenderTextSwap renders an owner-scoped TextSwapFrame produced by
// TextSwapState.Step inside a clipped 1-column grid with stable max(old, new)
// width and input-inert, unselectable, accessibility-hidden outgoing layers.
func RenderTextSwap(c *ui.Context, frame TextSwapFrame, text string, o TextSwapOptions) ui.Element {
	wrap := ui.Grid(c).Columns(1).Clip().MinWidth(0)
	if o.AccessHidden {
		wrap.AccessHidden(true)
	}
	return populateTextSwap(c, wrap, frame, text, o)
}

func populateTextSwap(c *ui.Context, wrap ui.Element, frame TextSwapFrame, current string, o TextSwapOptions) ui.Element {
	if st := frame.state; st != nil {
		owner := frame.ownerWatch
		watch := paintutil.BindDisabledWatch(c, wrap)
		wrap.Draw(func(_ *ui.Painter, _ ui.Rect) {
			if disabled, changed := watch.Sample(c, &st.lateDisabled, owner); changed && disabled {
				st.finish()
			}
		})
	}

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
		incoming.Translate(0, frame.enter.y).Opacity(frame.enter.alpha)
		// Keep the outgoing layer mounted through the entire roll (even once
		// exitAlpha hits 0 in the second half) so the 1-column Grid keeps a
		// stable max(old, new) width and clickable target geometry until settle.
		if frame.oldText != "" {
			outgoing := build(frame.oldText, frame.oldColor, true)
			outgoing.ColumnStart(1).RowStart(1).PassThrough().IgnoreInput(true).Unselectable().AccessHidden(true).
				Translate(0, frame.exit.y).Opacity(frame.exit.alpha)
		}
		// Hold invisible noninteractive width reservations for earlier labels
		// displaced mid-flight so interrupted handoff chains never collapse
		// sibling geometry while still painting at most one outgoing ghost.
		for _, rtext := range frame.reserve {
			if rtext == "" || rtext == current || rtext == frame.oldText {
				continue
			}
			res := build(rtext, ui.Color{}, true)
			res.ColumnStart(1).RowStart(1).Invisible().PassThrough().IgnoreInput(true).Unselectable().AccessHidden(true)
		}
	})
}
