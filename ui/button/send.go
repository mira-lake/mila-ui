package button

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SendStatus describes the host-owned phase of an agent request.
type SendStatus int

const (
	// SendIdle shows the send arrow and calls OnSend when active.
	SendIdle SendStatus = iota
	// SendSubmitting shows progress and accepts no activation.
	SendSubmitting
	// SendStreaming shows the stop mark and calls OnStop when active.
	SendStreaming
)

// SendShape selects the outline of a send button in every state.
type SendShape int

const (
	// SendRound is a circle.
	SendRound SendShape = iota
	// SendSquare uses the theme's control corner radius.
	SendSquare
)

// SendButtonLabels overrides the localized accessible names and empty hint.
// Empty values use the library catalog. Send, Stop and Submitting name each
// state; Empty explains an idle button whose draft has no content.
type SendButtonLabels struct {
	Send, Stop, Submitting, Empty string
}

// SendButtonOptions configures the fixed-footprint send and stop control.
// Status and Empty are host-owned. Empty only makes Idle inactive; Streaming
// always offers Stop. A nil OnSend or OnStop leaves that state inactive without
// dropping focus. OnSend and OnStop run during construction: schedule work
// rather than blocking, and do not retain the returned build-scoped Element.
// Size defaults to Medium and Shape defaults to Round. Unlike Empty, Disabled
// uses native unavailable semantics and removes the control from the Tab order.
type SendButtonOptions struct {
	Status          SendStatus
	Empty, Disabled bool
	ReduceMotion    bool
	Size            Size
	Shape           SendShape
	Labels          SendButtonLabels
	OnSend, OnStop  func()
}

const sendButtonTransition = 150 * time.Millisecond

// SendButton renders one action whose glyph changes with the request phase:
// an arrow while Idle, progress while Submitting, and a stop mark while
// Streaming. All glyphs share one target and one internal box, so the face and
// the surrounding layout never move. Set c.Key before construction and retain
// the original host state across builds.
//
// An empty Idle button stays focusable and readable but is unavailable to
// assistive technology and activation, so focus survives stopping a request
// when the draft is empty. The accessible name follows the visible state.
// A pointer press must keep the same available action until release. A held
// Enter or Space activates only on its initial key-down.
// Unsupported Status values use Idle.
//
// While Submitting, normal motion paints an arc and glow without rebuilding
// the view. ReduceMotion and the system preference keep the crossfade but
// remove the arrow lift, glyph scaling and blur, and show a static loader glyph
// instead of the arc. Press feedback follows Style.
func SendButton(c *ui.Context, o SendButtonOptions) ui.Element {
	switch o.Status {
	case SendIdle, SendSubmitting, SendStreaming:
	default:
		o.Status = SendIdle
	}
	idle := o.Status == SendIdle
	submitting := o.Status == SendSubmitting
	streaming := o.Status == SendStreaming
	sendable := idle && !o.Empty && o.OnSend != nil
	stoppable := streaming && o.OnStop != nil
	active := !o.Disabled && (sendable || stoppable)

	sendLabel := sendButtonLabel(c, o.Labels.Send, "Send")
	stopLabel := sendButtonLabel(c, o.Labels.Stop, "Stop")
	submittingLabel := sendButtonLabel(c, o.Labels.Submitting, "Submitting")
	emptyLabel := sendButtonLabel(c, o.Labels.Empty, "Empty")
	label := sendLabel
	switch {
	case submitting:
		label = submittingLabel
	case streaming:
		label = stopLabel
	}

	reduceMotion := motion.Reduced(c, o.ReduceMotion)
	style := Style{
		Variant:      Primary,
		Size:         o.Size,
		IconOnly:     true,
		Disabled:     o.Disabled,
		ReduceMotion: o.ReduceMotion || !active,
	}
	b := StyleButton(c, ui.ButtonBase(c), style).Label(label).Tooltip(label)
	tok := theme.TokensOf(c)
	radius := buttonRadius(tok, style)
	if o.Shape == SendRound {
		radius = o.Size.Height() / 2
	}
	b.Radius(radius)
	if idle && o.Empty {
		b.Description(emptyLabel)
	}
	if !b.IsDisabled() && !active {
		// AccessDisabled leaves focus and pointer delivery in place for the view
		// to reject. The fixed face removes hover/press feedback from this state.
		b.AccessDisabled(true)
		b.Scale(1, 1)
		if idle {
			b.Background(tok.Disabled.Surface).TextColor(tok.Disabled.Icon).BorderColor(tok.Disabled.Border)
		} else {
			b.Background(tok.Action.Primary).TextColor(tok.Action.OnPrimary).BorderColor(tok.Action.Primary)
		}
	}
	if submitting {
		b.Busy(true)
	}

	sendButtonFace(c, b, tok, o, active, reduceMotion)
	action := sendNoAction
	if !b.IsDisabled() {
		switch {
		case sendable:
			action = sendStartAction
		case stoppable:
			action = sendStopAction
		}
	}
	activation := ui.Local(b, sendActivationKey{}, func() sendActivation { return sendActivation{} })
	b.HandleInput(activation.handleInput)
	if activation.clicked(b, action) {
		switch action {
		case sendStartAction:
			o.OnSend()
		case sendStopAction:
			o.OnStop()
		}
	}
	return b
}

type sendAction uint8

const (
	sendNoAction sendAction = iota
	sendStartAction
	sendStopAction
)

type sendActivationKey struct{}

type sendActivation struct {
	rendered, pressed sendAction
	rejectRelease     bool
}

// handleInput remembers the action presented at pointer-down and consumes
// auto-repeat. ButtonBase still owns hit testing, focus and click delivery.
func (s *sendActivation) handleInput(ev ui.InputEvent) bool {
	if ev.Kind == ui.InputKeyDown {
		return ev.Repeat && ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace)
	}
	if ev.Button == 0 {
		switch ev.Kind {
		case ui.InputPointerDown:
			s.pressed = s.rendered
			s.rejectRelease = false
		case ui.InputPointerUp:
			s.rejectRelease = !ev.Canceled && (s.pressed == sendNoAction || s.pressed != s.rendered)
			s.pressed = sendNoAction
		}
	}
	return false
}

func (s *sendActivation) clicked(b ui.Element, action sendAction) bool {
	if s.pressed != action {
		s.pressed = sendNoAction
	}
	clicked := b.Clicked()
	if s.rejectRelease {
		// MyGo can defer a release for pending pointer motion.
		if _, held := b.PressedButton(); !held {
			clicked = false
			s.rejectRelease = false
		}
	}
	sameAction := action == s.rendered
	s.rendered = action
	return clicked && sameAction
}

func sendButtonLabel(c *ui.Context, override, key string) string {
	if override != "" {
		return override
	}
	return i18n.Text(c, "sendButton"+key, nil)
}

// sendButtonFace keeps three glyph layers alive only while they can be seen.
// Each layer fades as the phase changes; a settled zero layer is omitted so an
// idle spinner cannot keep scheduling repaints.
func sendButtonFace(c *ui.Context, b ui.Element, tok theme.Tokens, o SendButtonOptions, active, reduced bool) {
	ink, track := tok.Action.OnPrimary, tok.Action.Primary.Mix(tok.Action.OnPrimary, 0.30)
	if b.IsDisabled() || !active && o.Status == SendIdle {
		ink, track = tok.Disabled.Icon, tok.Disabled.Border
	}
	size := sendGlyphSize(o.Size)
	anim := ui.Animation{Duration: sendButtonTransition, NonMotion: true}
	arrowTarget, submitTarget, stopTarget := float32(0), float32(0), float32(0)
	switch o.Status {
	case SendIdle:
		arrowTarget = 1
	case SendSubmitting:
		submitTarget = 1
	case SendStreaming:
		stopTarget = 1
	}
	arrow := b.AnimateTo("mila-send-arrow", arrowTarget, anim)
	submit := b.AnimateTo("mila-send-submit", submitTarget, anim)
	stop := b.AnimateTo("mila-send-stop", stopTarget, anim)
	arrowPose, stopPose := arrow, stop
	if reduced {
		// The fade still communicates the change; only the transform and blur
		// are suppressed, including on the outgoing glyph.
		arrowPose, stopPose = 1, 1
	}
	stopScale := .5 + .5*stopPose
	arrowScale := .9 + .1*arrowPose
	arrowLift := -4 * (1 - arrowPose)
	blur := float32(0)
	if !reduced {
		blur = 2
	}

	b.Children(func() {
		c.Key("send-glyph")
		ui.Box(c).Size(size, size).Shrink(0).AccessHidden(true).Children(func() {
			if arrow > .01 || arrowTarget > 0 {
				c.Key("arrow")
				ui.Box(c).Absolute().Top(0).Start(0).Size(size, size).Center().
					Opacity(arrow).Blur(blur*(1-arrowPose)).
					Translate(0, arrowLift).Scale(arrowScale, arrowScale).
					Children(func() {
						ui.Icon(c, icons.ArrowUp()).Size(size, size).TextColor(ink).AccessHidden(true)
					})
			}
			if submit > .01 || submitTarget > 0 {
				c.Key("progress")
				ui.Box(c).Absolute().Top(0).Start(0).Size(size, size).Center().Opacity(submit).
					Blur(blur * (1 - submit)).Children(func() {
					if reduced {
						ui.Icon(c, icons.LoaderCircle()).Size(size, size).
							TextColor(ink).AccessHidden(true)
					} else {
						sendArc(c, size, ink, track)
					}
				})
			}
			if stop > .01 || stopTarget > 0 {
				c.Key("stop")
				ui.Box(c).Absolute().Top(0).Start(0).Size(size, size).Center().
					Opacity(stop).Blur(blur*(1-stopPose)).
					Scale(stopScale, stopScale).Children(func() {
					side := sendStopSize(o.Size)
					ui.Box(c).Size(side, side).Radius(side * .22).Background(ink)
				})
			}
		})
	})
}

func sendGlyphSize(size Size) float32 {
	switch size {
	case Mini:
		return theme.IconMicro
	case Compact:
		return 14
	case Small:
		return 16
	case Large:
		return 24
	default:
		return 20
	}
}

// sendArc owns the submitting arc's visibility and frame pacing.
func sendArc(c *ui.Context, diameter float32, ink, trackColor ui.Color) {
	arc := ui.Box(c).Size(diameter, diameter).Shrink(0).AccessHidden(true)
	availability := watchButton(c, arc)
	pace := motion.PaceOf(c, motion.CadenceAmbient)
	arc.Draw(func(p *ui.Painter, r ui.Rect) {
		// MyGo allows an extra paint margin around element bounds.
		// The arc has no ink outside its box that needs a frame.
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		head := -math.Pi / 2
		if !c.WindowHidden() && c.WindowActive() && !availability.disabledAtPaint(c) {
			head = spinnerpaint.ArcHead(p.Now(), false)
			motion.RequestFrame(p, pace)
		}
		spinnerpaint.PaintArcWithInsetTrack(p, r, ink, trackColor, head)
	})
}

func sendStopSize(size Size) float32 {
	switch size {
	case Mini:
		return 8
	case Compact:
		return 9
	case Small:
		return 11
	case Large:
		return 18
	default:
		return 15
	}
}
