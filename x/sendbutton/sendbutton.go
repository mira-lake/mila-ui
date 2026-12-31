package sendbutton

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Status describes the host-owned phase of an agent request.
type Status int

const (
	// Idle shows the send arrow and calls OnSend when active.
	Idle Status = iota
	// Submitting shows progress and accepts no activation.
	Submitting
	// Streaming shows the stop mark and calls OnStop when active.
	Streaming
)

// Shape selects the outline of a send button in every state.
type Shape int

const (
	// Round is a circle.
	Round Shape = iota
	// Square uses the theme's control corner radius.
	Square
)

// Labels overrides the localized accessible names and empty hint.
// Nil or empty names use the library catalog. Send, Stop and Submitting name
// each state; Empty explains an idle button whose draft has no content.
type Labels struct {
	// Send overrides the accessible name and tooltip while Idle.
	Send prop.Text
	// Stop overrides the accessible name and tooltip while Streaming.
	Stop prop.Text
	// Submitting overrides the accessible name and tooltip while Submitting.
	Submitting prop.Text
	// Empty overrides the accessible description for an idle button whose draft is empty.
	Empty prop.Text
	// SendTooltip replaces the Idle tooltip without changing the button name.
	// Nil or empty uses the Send label.
	SendTooltip prop.Text
}

// Options configures the fixed-footprint send and stop control.
// Status and Empty are host-owned. Empty only makes Idle inactive; Streaming
// always offers Stop. A nil OnSend or OnStop leaves that state inactive without
// dropping focus. Size defaults to [theme.ControlMedium] and Shape defaults to
// [Round]. Disable the control using native Element.Disabled on the returned
// element or an ancestor container, and configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type Options struct {
	// Status supplies the current host-owned request phase. Nil defaults to [Idle].
	Status func() Status
	// Empty reports whether the host draft has no content, disabling only the Idle send action.
	Empty prop.Bool
	// SendRevision changes once per dispatch, including sends from an external
	// editor. When supplied it alone triggers the send animation. Its initial
	// value is silent. Nil plays the animation on this button's OnSend.
	SendRevision func() uint64
	// Size selects the square button footprint. Zero defaults to [theme.ControlMedium].
	Size theme.ControlSize
	// Shape selects the button corner outline ([Round] or [Square]). Zero defaults to [Round].
	Shape Shape
	// Labels overrides localized accessible names, tooltips, and the empty-draft description.
	Labels Labels
	// CaptureTarget optionally snapshots the action's destination on pointer
	// press. Returning a predicate vetoes the click if it is false on release.
	// Enter and Space capture and check immediately on initial key-down.
	CaptureTarget func() func() bool
	// OnSend runs when an active Idle button is activated. Nil leaves Idle inactive.
	OnSend func()
	// OnStop runs when an active Streaming button is activated. Nil leaves Streaming inactive.
	OnStop func()
}

const sendButtonTransition = 150 * time.Millisecond

func normalizeStatus(st Status) Status {
	switch st {
	case Idle, Submitting, Streaming:
		return st
	default:
		return Idle
	}
}

type sendAction uint8

const (
	sendNoAction sendAction = iota
	sendStartAction
	sendStopAction
)

// Button renders one action whose glyph changes with the request phase:
// an arrow while Idle, progress while Submitting, and a stop mark while
// Streaming. All glyphs share one target and one internal box, so the face and
// the surrounding layout never move.
//
// An empty Idle button stays focusable and readable but is unavailable to
// assistive technology and activation, so focus survives stopping a request
// when the draft is empty. The accessible name follows the visible state.
// Only the first successful click in a series activates the button.
// Holding Enter or Space activates once. A fresh press can immediately
// activate the new action.
// Unsupported Status values use Idle.
//
// Dispatch lifts the arrow into a short arc without delaying OnSend or
// predicting the host's next phase. Reduced motion keeps the crossfade and
// shows a static loader while Submitting.
func Button(o Options) ui.Element {
	c := ui.Current()
	reduced := motion.Reduced()

	readStatus := func() Status {
		if o.Status == nil {
			return Idle
		}
		return normalizeStatus(o.Status())
	}

	b := ui.ButtonBase()
	tokens := paintutil.ObserveTheme(b)
	effDis := buttonface.ObserveDisabled(b)

	readAction := func() sendAction {
		if effDis.Get() {
			return sendNoAction
		}
		switch readStatus() {
		case Idle:
			if !prop.ReadBool(o.Empty) && o.OnSend != nil {
				return sendStartAction
			}
		case Streaming:
			if o.OnStop != nil {
				return sendStopAction
			}
		}
		return sendNoAction
	}
	gate := overlay.TrackAvailability(b, effDis, nil)
	probe := paintutil.DisabledProbe(b)
	peekAction := func() sendAction {
		if !gate.Peek().CanAct() || mount.DisabledSync(b, probe) {
			return sendNoAction
		}
		return readers.UntrackValue(readAction)
	}
	readActive := func() bool { return readAction() != sendNoAction }

	style := buttonface.Style{
		Variant:  buttonface.Primary,
		Size:     o.Size,
		IconOnly: true,
	}

	buttonface.StyleButton(b, style, buttonface.StyleOpts{
		Tokens:          tokens,
		Reduced:         reduced,
		ApplySize:       true,
		SkipBusyControl: true,
		RadiusAttr: func(tok *theme.Tokens) s.Attr {
			if o.Shape == Round {
				return s.Radius(o.Size.Height() / 2)
			}
			return s.Radius(buttonface.Radius(tok, style))
		},
		OverrideFace: func(tok *theme.Tokens, _ buttonface.Variant, _, _, _ bool) (s.Attr, bool) {
			if readActive() {
				return s.Attr{}, false
			}
			return sendInactiveFaceAttr(tok, readStatus() == Idle), true
		},
	})

	labelMemo := ui.NewMemo(func() string {
		loc := i18n.ResolveLocaleIn(c)
		switch readStatus() {
		case Submitting:
			return sendButtonLabel(loc, prop.ReadText(o.Labels.Submitting), "Submitting")
		case Streaming:
			return sendButtonLabel(loc, prop.ReadText(o.Labels.Stop), "Stop")
		default:
			return sendButtonLabel(loc, prop.ReadText(o.Labels.Send), "Send")
		}
	})
	descMemo := ui.NewMemo(func() string {
		if readStatus() == Idle && prop.ReadBool(o.Empty) {
			return sendButtonLabel(i18n.ResolveLocaleIn(c), prop.ReadText(o.Labels.Empty), "Empty")
		}
		return ""
	})

	b.Label(labelMemo.Get).
		Tooltip(func() string {
			if o.Labels.SendTooltip != nil && readStatus() == Idle {
				if tip := o.Labels.SendTooltip(); tip != "" {
					return tip
				}
			}
			return labelMemo.Get()
		}).
		Description(descMemo.Get).
		AccessDisabled(func() bool { return !readActive() }).
		Busy(func() bool { return readStatus() == Submitting })

	// A shared editor can dispatch without activating the button. Use exactly
	// one event source so a pointer send through that editor never plays twice.
	revision := o.SendRevision
	var local *ui.Signal[uint64]
	if revision == nil {
		local = ui.NewSignal(uint64(0))
		revision = local.Get
	}
	sendButtonFace(c, b, tokens, o.Size, readStatus, readActive, gate, reduced, revision)

	dispatchAction := func(act sendAction) {
		switch act {
		case sendStartAction:
			if o.OnSend != nil {
				if local != nil {
					local.Set(local.Peek() + 1)
				}
				o.OnSend()
			}
		case sendStopAction:
			if o.OnStop != nil {
				o.OnStop()
			}
		}
	}
	var generation uint64
	readers.WatchInt(func() int {
		if !gate.Get().CanAct() {
			return int(sendNoAction)
		}
		return int(readAction())
	}, func(_, _ int) { generation++ })

	capture := func(keyboard bool) func() bool {
		armed, at := peekAction(), generation
		if armed == sendNoAction {
			return readers.False
		}
		var current func() bool
		if o.CaptureTarget != nil {
			current = o.CaptureTarget()
		}
		// Capture and validation can each queue a change of action. Settle
		// pending destination changes before reading the captured target.
		stable := func() bool {
			ui.Flush()
			return generation == at && peekAction() == armed && (!keyboard || ui.Untrack(b.Focused))
		}
		return func() bool {
			return stable() && (current == nil || current() && stable())
		}
	}
	// BindClick observes Space as well as pointer presses. OnKey owns Space,
	// so only take a second snapshot for an overlapping pointer press.
	var pointerDown, seriesActed bool
	mount.ObserveRelease(b, func(ev ui.InputEvent) {
		pointerDown = ev.Kind == ui.InputPointerDown && ev.Button == 0
		if pointerDown && ev.Clicks <= 1 {
			seriesActed = false
		}
	})
	button.BindClick(b, func() func() bool {
		pointer := pointerDown
		pointerDown = false
		if pointer && seriesActed || !pointer && c.KeyDown(ui.KeySpace) {
			return readers.False
		}
		return capture(false)
	}, func() {
		if act := peekAction(); act != sendNoAction {
			seriesActed = true
			dispatchAction(act)
		}
	})
	b.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || (ev.Key != ui.KeyEnter && ev.Key != ui.KeySpace) {
			return false
		}
		// Earlier handlers may have queued a disable, focus change, or unmount.
		at := generation
		if !ev.Repeat && mount.FocusedEnabled(b, effDis) && at == generation {
			if valid := capture(true); valid() {
				dispatchAction(peekAction())
			}
		}
		return true
	})
	return b
}

func sendInactiveFaceAttr(tok *theme.Tokens, idle bool) s.Attr {
	dis := buttonface.ResolveActionFace(tok, buttonface.Primary, true, false, true, false, false)
	disabledState := s.Disabled(
		s.Background(dis.Background),
		s.TextColor(dis.Ink),
		s.BorderColor(dis.Border),
		s.Scale(1),
	)
	bg, ink, edge := tok.Action.Primary, tok.Action.OnPrimary, tok.Action.Primary
	if idle {
		bg, ink, edge = tok.Disabled.Surface, tok.Disabled.Icon, tok.Disabled.Border
	}
	return s.Of(
		s.Background(bg),
		s.TextColor(ink),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(edge),
		s.Hover(s.Background(bg), s.BorderColor(edge)),
		s.Pressed(s.Background(bg), s.BorderColor(edge), s.Scale(1)),
		disabledState,
	)
}

func sendButtonLabel(locale, override, key string) string {
	if override != "" {
		return override
	}
	return i18n.TextFor(locale, "sendButton"+key, nil)
}
