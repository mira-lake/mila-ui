package button

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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
// Nil or empty values use the library catalog. Send, Stop and Submitting name
// each state; Empty explains an idle button whose draft has no content.
type SendButtonLabels struct {
	Send, Stop, Submitting, Empty prop.Text
}

// SendButtonOptions configures the fixed-footprint send and stop control.
// Status and Empty are host-owned. Empty only makes Idle inactive; Streaming
// always offers Stop. A nil OnSend or OnStop leaves that state inactive without
// dropping focus. Size defaults to Medium and Shape defaults to Round. Disable
// the control using native Element.Disabled on the returned element or an
// ancestor container, and configure reduced motion via theme.WithReducedMotion
// or motion.Adopt.
type SendButtonOptions struct {
	Status         func() SendStatus
	Empty          prop.Bool
	Size           Size
	Shape          SendShape
	Labels         SendButtonLabels
	OnSend, OnStop func()
}

const sendButtonTransition = 150 * time.Millisecond

func normalizeSendStatus(st SendStatus) SendStatus {
	switch st {
	case SendIdle, SendSubmitting, SendStreaming:
		return st
	default:
		return SendIdle
	}
}

type sendAction uint8

const (
	sendNoAction sendAction = iota
	sendStartAction
	sendStopAction
)

// SendButton renders one action whose glyph changes with the request phase:
// an arrow while Idle, progress while Submitting, and a stop mark while
// Streaming. All glyphs share one target and one internal box, so the face and
// the surrounding layout never move.
//
// An empty Idle button stays focusable and readable but is unavailable to
// assistive technology and activation, so focus survives stopping a request
// when the draft is empty. The accessible name follows the visible state.
// A held Enter or Space activates only on its initial key-down.
// Unsupported Status values use Idle.
//
// While Submitting, normal motion paints an arc and glow without layout work.
// Scoped or system reduced motion keeps the crossfade while removing arrow
// lift, glyph scaling, and blur, and shows a static loader glyph instead of
// the arc.
func SendButton(o SendButtonOptions) ui.Element {
	c := ui.Current()
	reduced := motion.Reduced()

	readStatus := func() SendStatus {
		if o.Status == nil {
			return SendIdle
		}
		return normalizeSendStatus(o.Status())
	}

	b := ui.ButtonBase()
	tokens := paintutil.ObserveTheme(b)
	effDis := buttonface.ObserveDisabled(b)

	readAction := func() sendAction {
		if effDis.Get() {
			return sendNoAction
		}
		switch readStatus() {
		case SendIdle:
			if !prop.ReadBool(o.Empty) && o.OnSend != nil {
				return sendStartAction
			}
		case SendStreaming:
			if o.OnStop != nil {
				return sendStopAction
			}
		}
		return sendNoAction
	}
	peekAction := func() sendAction {
		if effDis.Peek() {
			return sendNoAction
		}
		switch readers.UntrackValue(readStatus) {
		case SendIdle:
			if !readers.PeekBool(o.Empty) && o.OnSend != nil {
				return sendStartAction
			}
		case SendStreaming:
			if o.OnStop != nil {
				return sendStopAction
			}
		}
		return sendNoAction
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
			if o.Shape == SendRound {
				return s.Radius(o.Size.Height() / 2)
			}
			return s.Radius(buttonface.Radius(tok, style))
		},
		OverrideFace: func(tok *theme.Tokens, _ buttonface.Variant, _, _, _ bool) (s.Attr, bool) {
			if readActive() {
				return s.Attr{}, false
			}
			return sendInactiveFaceAttr(tok, readStatus() == SendIdle), true
		},
	})

	labelMemo := ui.NewMemo(func() string {
		loc := i18n.ResolveLocaleIn(c)
		switch readStatus() {
		case SendSubmitting:
			return sendButtonLabel(loc, prop.ReadText(o.Labels.Submitting), "Submitting")
		case SendStreaming:
			return sendButtonLabel(loc, prop.ReadText(o.Labels.Stop), "Stop")
		default:
			return sendButtonLabel(loc, prop.ReadText(o.Labels.Send), "Send")
		}
	})
	descMemo := ui.NewMemo(func() string {
		if readStatus() == SendIdle && prop.ReadBool(o.Empty) {
			return sendButtonLabel(i18n.ResolveLocaleIn(c), prop.ReadText(o.Labels.Empty), "Empty")
		}
		return ""
	})

	b.Label(labelMemo.Get).
		Tooltip(labelMemo.Get).
		Description(descMemo.Get).
		AccessDisabled(func() bool { return !readActive() }).
		Busy(func() bool { return readStatus() == SendSubmitting })

	sendButtonFace(c, b, tokens, o.Size, readStatus, readActive, effDis, reduced)

	dispatchAction := func(act sendAction) {
		switch act {
		case sendStartAction:
			if o.OnSend != nil {
				o.OnSend()
			}
		case sendStopAction:
			if o.OnStop != nil {
				o.OnStop()
			}
		}
	}
	var (
		pointerActive  bool
		pressedFocused bool
		armedAction    sendAction
	)
	readers.WatchInt(func() int { return int(readAction()) }, func(_, _ int) {
		armedAction = sendNoAction
	})
	b.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pointerActive = true
				pressedFocused = ui.Untrack(b.Focused)
				armedAction = peekAction()
			} else {
				pointerActive = true
				pressedFocused = false
				armedAction = sendNoAction
			}
		case ui.PointerCancel:
			pointerActive = false
			pressedFocused = false
			armedAction = sendNoAction
		}
	})
	b.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
			if !ev.Repeat {
				dispatchAction(peekAction())
			}
			return true
		}
		return false
	})
	b.OnClick(func() {
		act := peekAction()
		if pointerActive {
			focusedOK := !pressedFocused || ui.Untrack(b.Focused)
			pointerActive = false
			pressedFocused = false
			if !focusedOK || act == sendNoAction || act != armedAction {
				armedAction = sendNoAction
				return
			}
		}
		armedAction = sendNoAction
		dispatchAction(act)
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
