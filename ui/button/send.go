package button

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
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
// ReduceMotion and the system preference keep the crossfade but remove the
// arrow lift, glyph scaling and blur. Press feedback follows ButtonStyle.
func SendButton(c *ui.Context, o SendButtonOptions) ui.Element {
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

	reduceMotion := o.ReduceMotion || c.Preferences().ReduceMotion
	style := ButtonStyle{
		Variant:      Primary,
		Size:         o.Size,
		IconOnly:     true,
		Disabled:     o.Disabled,
		ReduceMotion: o.ReduceMotion || !active,
	}
	b := StyleButton(c, ui.ButtonBase(c), style).Label(label).Tooltip(label)
	radius := c.Theme().Radius
	if o.Shape == SendRound {
		radius = o.Size.Height() / 2
	}
	b.Radius(radius)
	if idle && o.Empty {
		b.Description(emptyLabel)
	}
	if !o.Disabled && !active {
		// AccessDisabled leaves focus and pointer delivery in place for the view
		// to reject. The fixed face removes hover/press feedback from this state.
		b.AccessDisabled(true)
		b.Scale(1, 1)
		if idle {
			t := c.Theme()
			b.Background(t.SurfacePressed).TextColor(t.TextMuted).Border(1, ui.Transparent)
		} else {
			t := c.Theme()
			b.Background(t.Accent).TextColor(t.AccentText).Border(1, t.Accent)
		}
	}
	if submitting {
		b.Busy(true)
	}

	sendButtonFace(c, b, o, active, reduceMotion)
	if b.Clicked() && !o.Disabled {
		switch {
		case sendable:
			o.OnSend()
		case stoppable:
			o.OnStop()
		}
	}
	return b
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
func sendButtonFace(c *ui.Context, b ui.Element, o SendButtonOptions, active, reduced bool) {
	t := c.Theme()
	ink := t.AccentText
	if !active && o.Status == SendIdle && !o.Disabled {
		ink = t.TextMuted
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
		// become immediate, matching the reduced-motion contract.
		arrowPose, stopPose = arrowTarget, stopTarget
	}
	stopScale := .5 + .5*stopPose
	arrowScale := .9 + .1*arrowPose
	arrowLift := -4 * (1 - arrowPose)
	blur := float32(0)
	if !reduced {
		blur = 2
	}

	c.Key("send-glyph")
	b.Children(func() {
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
						ui.Icon(c, icons.LoaderCircle()).Size(sendProgressSize(o.Size), sendProgressSize(o.Size)).
							TextColor(ink).AccessHidden(true)
					} else {
						ui.Spinner(c).Size(sendProgressSize(o.Size), sendProgressSize(o.Size)).
							TextColor(ink).AccessHidden(true)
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
	case Small:
		return 16
	case Large:
		return 24
	default:
		return 20
	}
}

func sendProgressSize(size Size) float32 {
	switch size {
	case Small:
		return 14
	case Large:
		return 22
	default:
		return 18
	}
}

func sendStopSize(size Size) float32 {
	switch size {
	case Small:
		return 11
	case Large:
		return 18
	default:
		return 15
	}
}
