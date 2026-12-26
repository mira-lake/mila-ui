package motion

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/prop"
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
// ReduceMotion, disabled ancestors, or hidden/inactive windows.
type TextSwapOptions struct {
	// Direction selects upward (default) or downward travel.
	Direction TextSwapDirection
	// Duration overrides the handoff duration (default 220ms).
	Duration time.Duration
	// Shift overrides the vertical travel distance in DIPs (default 7).
	Shift float32
	// Color optionally supplies the current label color so outgoing layers
	// preserve their prior semantic tone during a status change. Nil or zero
	// inherits surrounding color.
	Color func() s.Color
	// AccessHidden marks the visual swap layers hidden from assistive
	// technology when an enclosing control already owns the accessible label.
	AccessHidden bool
	// Build optionally constructs each visual text layer (incoming with
	// ghost=false, outgoing with ghost=true). When nil, a default single-line
	// ui.Text is rendered with Color applied when set. The color argument is a
	// snapshot. When configured, the incoming root tracks Color in place.
	// Let descendants inherit it. The outgoing layer keeps its previous ink.
	Build func(text string, color s.Color, ghost bool) ui.Element
}

// TextSwapStepOptions configures an owner-scoped TextSwapController created by
// NewTextSwap for composite controls that gate when a label transition may fire
// or cancel.
type TextSwapStepOptions struct {
	// Direction selects upward (default) or downward travel.
	Direction TextSwapDirection
	// Duration overrides the handoff duration (default 220ms).
	Duration time.Duration
	// Shift overrides the vertical travel distance in DIPs (default 7).
	Shift float32
	// Color optionally supplies the current label color stored for the outgoing ghost.
	Color func() s.Color
	// Visible optionally reports whether the logical label slot is currently
	// shown. When nil, visibility follows text != "". Hiding the slot cancels
	// any in-flight swap immediately. Host/route visibility is tracked
	// independently via owner.InView.
	Visible prop.Bool
	// Suppress optionally reports whether updates should advance the tracked
	// baseline without starting a new swap.
	Suppress prop.Bool
	// AllowEnterFromHidden optionally allows a subtle directional fade-in when
	// Visible transitions from false to true with non-empty text (nil means false).
	AllowEnterFromHidden prop.Bool
	// Cancel optionally terminates any in-flight swap and updates the baseline
	// immediately while true.
	Cancel prop.Bool
}

type textSwapPose struct {
	y, alpha float32
}

type textSwapSnap struct {
	rolling   bool
	oldText   string
	oldColor  s.Color
	enterFrom textSwapPose
	exitFrom  textSwapPose
	shift     float32
}

func (sn textSwapSnap) enterPose(progress float32) textSwapPose {
	p := uimath.Clamp01(progress)
	enter := sn.enterFrom
	if enter.alpha == 0 {
		// A ghost that already faded out enters from the configured side.
		enter.y = sn.shift
	}
	enter.y *= 1 - easeOutCubic(p)
	enter.alpha += (1 - enter.alpha) * easeOutCubic(p/.82)
	return enter
}

func (sn textSwapSnap) exitPose(progress float32) textSwapPose {
	p := uimath.Clamp01(progress)
	exitT := easeOutCubic(p / .68)
	return textSwapPose{
		y:     sn.exitFrom.y + (-sn.shift-sn.exitFrom.y)*exitT,
		alpha: sn.exitFrom.alpha * (1 - exitT),
	}
}

func swapDuration(d time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return textSwapDefaultDuration
}

func swapShift(shift float32) float32 {
	if uimath.FinitePositive(shift) {
		return shift
	}
	return textSwapDefaultShift
}

// TextSwapController retains owner-scoped directional text-swap state and
// drives pure paint-time pose and opacity updates without view rebuilds or
// layout on animation frames. Create it inside a mounted view via NewTextSwap;
// it cleans up automatically when its owning component unmounts and requires no
// Close call.
type TextSwapController struct {
	c           *ui.Context
	alive       bool
	direction   TextSwapDirection
	shift       float32
	progress    *ui.Animated
	textSig     *ui.Signal[string]
	colorSig    *ui.Signal[s.Color]
	rollingSig  *ui.Signal[bool]
	ghostGen    *ui.Signal[uint64]
	disableTick *ui.Signal[int]

	disabledProbes int

	lastText    string
	oldText     string
	lastColor   s.Color
	oldColor    s.Color
	lastVisible bool
	rolling     bool
	snap        textSwapSnap
}

// Active reports reactively whether a directional text swap is currently
// animating.
func (ctrl *TextSwapController) Active() ui.Reader[bool] {
	if ctrl == nil {
		return ui.NewSignal(false)
	}
	return ctrl.rollingSig
}

// WatchDisabled attaches a non-clobbering paint-time disabled observer inside
// probe when the controller's owner lives outside the rendered TextSwap
// subtree. Calling Draw on probe before or after WatchDisabled stays intact.
func (ctrl *TextSwapController) WatchDisabled(probe ui.Element) {
	if ctrl == nil || !probe.Valid() {
		return
	}
	disabled := false
	ui.OnCleanup(func() {
		if disabled {
			ctrl.disabledProbes--
		}
	})
	mountDisabledProbe(probe, func(d bool) {
		if !ctrl.alive {
			return
		}
		if d != disabled {
			disabled = d
			if d {
				ctrl.disabledProbes++
			} else {
				ctrl.disabledProbes--
			}
		}
		if d && ctrl.rolling {
			ctrl.postDisableInterrupt()
		}
	})
}

func (ctrl *TextSwapController) postDisableInterrupt() {
	ctrl.c.Post(func() {
		if !ctrl.alive {
			return
		}
		ctrl.disableTick.Set(ctrl.disableTick.Peek() + 1)
	})
}

func (ctrl *TextSwapController) finish() {
	ctrl.rolling = false
	ctrl.oldText = ""
}

func (ctrl *TextSwapController) computeShift(oldText string) float32 {
	sh := ctrl.shift
	if oldText == "" {
		sh = min(sh, textSwapFadeInOnlyShift)
	}
	if ctrl.direction == TextSwapDown {
		sh = -sh
	}
	return sh
}

func (ctrl *TextSwapController) commitSnap(bumpGhost bool) {
	ctrl.snap = textSwapSnap{
		rolling:   ctrl.rolling,
		oldText:   ctrl.oldText,
		oldColor:  ctrl.oldColor,
		enterFrom: ctrl.snap.enterFrom,
		exitFrom:  ctrl.snap.exitFrom,
		shift:     ctrl.computeShift(ctrl.oldText),
	}
	if ctrl.textSig.Peek() != ctrl.lastText {
		ctrl.textSig.Set(ctrl.lastText)
	}
	if ctrl.colorSig.Peek() != ctrl.lastColor {
		ctrl.colorSig.Set(ctrl.lastColor)
	}
	if ctrl.rollingSig.Peek() != ctrl.rolling {
		ctrl.rollingSig.Set(ctrl.rolling)
	}
	if bumpGhost {
		ctrl.ghostGen.Set(ctrl.ghostGen.Peek() + 1)
	}
}

// NewTextSwap creates an owner-scoped TextSwapController tracking text and the
// gating options in o. It gates automatically on owner's committed visibility
// (owner.InView), window liveness, ReduceMotion, and renderer disabled state while
// keeping logical slot visibility and AllowEnterFromHidden independent from
// host visibility. Rapid interruptions preserve the maximum measured render
// width across the active handoff chain until final settlement while painting
// at most one outgoing ghost. Use WatchDisabled for a separate owner subtree
// or Cancel for synchronous gating before the next paint.
func NewTextSwap[S ui.StringValue](owner ui.Element, text S, o TextSwapStepOptions) *TextSwapController {
	readText, _, initText := readers.String(text)
	return newTextSwap(owner, readText, initText, o)
}

func newTextSwap(owner ui.Element, readText func() string, initText string, o TextSwapStepOptions) *TextSwapController {
	c := ui.Current()
	readColor := func() s.Color {
		if o.Color != nil {
			return o.Color()
		}
		return s.Color{}
	}
	readVisible := func(cur string) bool {
		if o.Visible != nil {
			return o.Visible()
		}
		return cur != ""
	}
	readSuppress := func() bool { return prop.ReadBool(o.Suppress) }
	readAllowEnter := func() bool { return prop.ReadBool(o.AllowEnterFromHidden) }
	readCancel := func() bool { return prop.ReadBool(o.Cancel) }

	reduced := Reduced()
	dur := swapDuration(o.Duration)
	sh := swapShift(o.Shift)
	anim := ui.Animation{Duration: dur, Ease: ui.Linear}

	var inView ui.Reader[bool]
	if owner.Valid() {
		inView = owner.InView(ui.InViewOptions{})
	} else {
		inView = ui.NewSignal(true)
	}

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	var initColor s.Color
	var initVis bool
	readers.Untrack(func() { initColor, initVis = readColor(), readVisible(initText) })

	ctrl := &TextSwapController{
		c:           c,
		alive:       true,
		direction:   o.Direction,
		shift:       sh,
		progress:    ui.NewAnimated(1, anim),
		textSig:     ui.NewSignal(initText).OwnedWrite(),
		colorSig:    ui.NewSignal(initColor).OwnedWrite(),
		rollingSig:  ui.NewSignal(false).OwnedWrite(),
		ghostGen:    ui.NewSignal[uint64](0).OwnedWrite(),
		disableTick: ui.NewSignal(0).OwnedWrite(),
		lastText:    initText,
		lastColor:   initColor,
		lastVisible: initVis,
	}
	ctrl.snap = textSwapSnap{
		shift: ctrl.computeShift(""),
	}

	ui.OnCleanup(func() {
		ctrl.alive = false
		ctrl.progress.Stop()
		ctrl.finish()
		ctrl.snap = textSwapSnap{}
		ctrl.rollingSig.Set(false)
	})

	type textSwapWatchSnap struct {
		text                                       string
		color                                      s.Color
		visible, suppress, allowEnter, unavailable bool
		disTick                                    int
	}
	readers.WatchAny(func() any {
		txt := readText()
		return textSwapWatchSnap{
			text: txt, color: readColor(), visible: readVisible(txt), suppress: readSuppress(), allowEnter: readAllowEnter(),
			unavailable: readCancel() || reduced.Get() || !inView.Get() || winHidden.Get() || !winActive.Get(),
			disTick:     ctrl.disableTick.Get(),
		}
	}, func(nextRaw, _ any) {
		if !ctrl.alive {
			return
		}
		next := nextRaw.(textSwapWatchSnap)
		curText, curColor := next.text, next.color
		vis, sup, allowEnter := next.visible, next.suppress, next.allowEnter
		unavailable := next.unavailable || !vis || ctrl.disabledProbes > 0
		textOrColorChanged := curText != ctrl.lastText || curColor != ctrl.lastColor

		if unavailable {
			wasRolling := ctrl.rolling
			ctrl.lastText = curText
			ctrl.lastColor = curColor
			ctrl.lastVisible = vis
			ctrl.finish()
			if ctrl.progress.Peek() != 1 || !ui.Untrack(ctrl.progress.Settled) {
				ctrl.progress.Jump(1)
			}
			if wasRolling || textOrColorChanged {
				ctrl.commitSnap(wasRolling)
			}
			return
		}

		started := false
		if !sup {
			if ctrl.lastVisible && curText != ctrl.lastText && ctrl.lastText != "" && curText != "" {
				nextEnter := textSwapPose{}
				nextExit := textSwapPose{alpha: 1}
				if ctrl.rolling {
					curP := ctrl.progress.Peek()
					curEnter := ctrl.snap.enterPose(curP)
					curExit := ctrl.snap.exitPose(curP)
					nextExit = curEnter
					if curText == ctrl.oldText && curExit.alpha > 0 {
						nextEnter = curExit
					}
				}
				ctrl.snap.enterFrom = nextEnter
				ctrl.snap.exitFrom = nextExit
				ctrl.oldText = ctrl.lastText
				ctrl.oldColor = ctrl.lastColor
				started = true
			} else if !ctrl.lastVisible && allowEnter && curText != "" {
				ctrl.oldText = ""
				ctrl.oldColor = curColor
				ctrl.snap.enterFrom = textSwapPose{}
				ctrl.snap.exitFrom = textSwapPose{}
				started = true
			}
		}

		ctrl.lastText = curText
		ctrl.lastColor = curColor
		ctrl.lastVisible = vis

		if started {
			ctrl.rolling = true
			ctrl.progress.Jump(0)
			ctrl.progress.Animate(1, anim)
			if ui.Untrack(ctrl.progress.Settled) {
				ctrl.finish()
			}
			ctrl.commitSnap(true)
			return
		}

		if textOrColorChanged {
			ctrl.commitSnap(false)
		}
	})

	ui.Watch(ctrl.progress.Settled, func(settled, _ bool) {
		if !ctrl.alive || !settled || !ctrl.rolling {
			return
		}
		ctrl.finish()
		ctrl.commitSnap(true)
	})

	return ctrl
}

// Render mounts a clipped 1-column grid bound to ctrl that preserves a stable
// maximum measured width throughout each swap, keeps the incoming layer stably
// mounted across color changes and settlement, and keeps outgoing ghost layers
// input-inert, unselectable, and hidden from assistive technology.
// Render uses Build, AccessHidden and Color (as fallback for the step color).
// Direction, Duration and Shift come from NewTextSwap.
func (ctrl *TextSwapController) Render(o TextSwapOptions) ui.Element {
	wrap := textSwapWrapper(o.AccessHidden)
	if ctrl == nil {
		return wrap
	}
	return populateTextSwap(wrap, ctrl, o)
}

// TextSwap renders a clipped 1-column grid that smoothly hands off short
// single-line labels while preserving a stable maximum measured width
// throughout the transition (including across rapid mid-flight interruptions).
// Outgoing ghost layers are input-inert, unselectable, and hidden from
// assistive technology so only the current label remains accessible and
// selectable (or all layers stay hidden when AccessHidden is set). Reduced
// motion, disabled ancestors, hidden or inactive windows, and offscreen
// instances swap immediately with zero pending frames.
func TextSwap[S ui.StringValue](text S, o TextSwapOptions) ui.Element {
	read, _, initial := readers.String(text)
	return mountTextSwap(read, initial, o)
}

func textSwapWrapper(hidden bool) ui.Element {
	wrap := ui.Box().Style(
		s.Columns(s.Repeat(1, s.Fr(1))),
		s.Overflow(s.Clip),
		s.MinWidth(0),
	)
	if hidden {
		wrap.AccessHidden(true)
	}
	return wrap
}

func mountTextSwap(read func() string, initial string, o TextSwapOptions) ui.Element {
	wrap := textSwapWrapper(o.AccessHidden)
	ctrl := newTextSwap(wrap, read, initial, TextSwapStepOptions{
		Direction: o.Direction,
		Duration:  o.Duration,
		Shift:     o.Shift,
		Color:     o.Color,
	})
	return populateTextSwap(wrap, ctrl, o)
}

// RenderTextSwap renders an owner-scoped TextSwapController created by
// NewTextSwap inside a clipped 1-column grid with stable maximum measured width
// and input-inert, unselectable, accessibility-hidden outgoing layers.
// RenderTextSwap uses the same options and precedence as TextSwapController.Render.
func RenderTextSwap(ctrl *TextSwapController, o TextSwapOptions) ui.Element {
	return ctrl.Render(o)
}

func populateTextSwap(wrap ui.Element, ctrl *TextSwapController, o TextSwapOptions) ui.Element {
	renderAlive := true
	ui.OnCleanup(func() {
		renderAlive = false
	})
	ctrl.WatchDisabled(wrap)
	readFallbackColor := func() s.Color {
		if o.Color != nil {
			return o.Color()
		}
		return s.Color{}
	}
	readIncomingColor := func() s.Color {
		if c := ctrl.colorSig.Get(); c.IsSet() {
			return c
		}
		return readFallbackColor()
	}

	// Retain the maximum measured render width across the active swap chain
	// until settlement so rapid mid-flight interruptions never shift siblings
	// regardless of label count or byte-length vs glyph-width ordering.
	reservedWidthSig := ui.NewSignal[float32](0).OwnedWrite()
	wrapSize := wrap.Size()
	var (
		lastSettledW float32
		maxRollingW  float32
	)
	// Keep the reservation in the grid's intrinsic width so the parent
	// can still shrink the wrapper while a handoff is running.
	wrap.Children(func() {
		ui.Box().Style(s.Width(reservedWidthSig), s.Height(0), s.ColumnStart(1), s.RowStart(1)).IgnoreInput(true).AccessHidden(true)
	})
	readers.WatchUint64(func() uint64 {
		var bits uint64
		if ctrl.rollingSig.Get() {
			bits = 1
		}
		gen := ctrl.ghostGen.Get() & ((1 << 31) - 1)
		wBits := uint64(math.Float32bits(wrapSize.Get().Width))
		return (wBits << 32) | (gen << 1) | bits
	}, func(packed, _ uint64) {
		if !renderAlive || !ctrl.alive {
			return
		}
		rolling := packed&1 != 0
		width := math.Float32frombits(uint32(packed >> 32))
		if !rolling {
			maxRollingW = 0
			if reservedWidthSig.Peek() != 0 {
				reservedWidthSig.Set(0)
			}
			if width > 0 {
				lastSettledW = width
			}
			return
		}
		nextMax := max(maxRollingW, lastSettledW, width)
		if nextMax > maxRollingW {
			maxRollingW = nextMax
			if reservedWidthSig.Peek() != maxRollingW {
				reservedWidthSig.Set(maxRollingW)
			}
		}
	})

	var previousInk s.Color
	if o.Color != nil {
		type labelInk struct {
			label string
			color s.Color
		}
		readers.WatchAny(func() any { return labelInk{ctrl.textSig.Get(), readIncomingColor()} }, func(next, prev any) {
			if old, ok := prev.(labelInk); ok && old.label != next.(labelInk).label {
				previousInk = old.color
			}
		})
	}
	enterPose := ui.LivePose(func() s.Transform {
		if !ctrl.rollingSig.Get() {
			return s.Transform{}
		}
		return s.Transform{Y: ctrl.snap.enterPose(ctrl.progress.Get()).y}
	})
	enterOpacity := ui.LiveOpacity(func() float32 {
		if !ctrl.rollingSig.Get() {
			return 1
		}
		return ctrl.snap.enterPose(ctrl.progress.Get()).alpha
	})

	wrap.Children(func() {
		if o.Build == nil {
			incoming := ui.Text(ctrl.textSig).Style(
				s.MinWidth(0),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.TextColor(readIncomingColor),
				s.ColumnStart(1),
				s.RowStart(1),
				enterPose,
				enterOpacity,
			)
			if o.AccessHidden {
				incoming.AccessHidden(true)
			}
		} else {
			inSlot := ui.Box().Style(
				s.MinWidth(0),
				s.TextColor(readIncomingColor),
				s.ColumnStart(1),
				s.RowStart(1),
				enterPose,
				enterOpacity,
			)
			if o.AccessHidden {
				inSlot.AccessHidden(true)
			}
			inSlot.Children(func() {
				ui.DynamicOn(ctrl.textSig.Get, func(txt string) {
					var curColor s.Color
					readers.Untrack(func() { curColor = readIncomingColor() })
					el := o.Build(txt, curColor, false)
					if o.Color != nil || curColor.IsSet() {
						el.Style(s.TextColor(readIncomingColor))
					}
					if o.AccessHidden {
						el.AccessHidden(true)
					}
				})
			})
		}

		// Dynamically mount/unmount only the outgoing ghost while rolling so
		// the incoming layer stays stably mounted across start, color updates,
		// and settlement.
		ui.DynamicOn(ctrl.ghostGen.Get, func(_ uint64) {
			sn := ctrl.snap
			if !sn.rolling || sn.oldText == "" {
				return
			}
			if !sn.oldColor.IsSet() {
				sn.oldColor = previousInk
			}
			var outgoing ui.Element
			if o.Build != nil {
				outgoing = o.Build(sn.oldText, sn.oldColor, true)
			} else {
				attrs := []s.Attr{s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")}
				if sn.oldColor.IsSet() {
					attrs = append(attrs, s.TextColor(sn.oldColor))
				}
				outgoing = ui.Text(sn.oldText).Style(attrs...)
			}
			outgoing.Style(
				s.ColumnStart(1),
				s.RowStart(1),
				ui.LivePose(func() s.Transform {
					return s.Transform{Y: sn.exitPose(ctrl.progress.Get()).y}
				}),
				ui.LiveOpacity(func() float32 {
					return sn.exitPose(ctrl.progress.Get()).alpha
				}),
			).PassThrough(true).IgnoreInput(true).Unselectable().AccessHidden(true)
		})
	})

	return wrap
}
