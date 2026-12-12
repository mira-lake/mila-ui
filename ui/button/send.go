package button

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
// dropping focus. Size defaults to Medium and Shape defaults to Round. Unlike
// Empty, Disabled uses native unavailable semantics and removes the control
// from the Tab order. Optional *Func fields override static fields reactively.
type SendButtonOptions struct {
	Status           SendStatus
	StatusFunc       func() SendStatus
	Empty            bool
	EmptyFunc        func() bool
	Disabled         bool
	DisabledFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	Size             Size
	Shape            SendShape
	Labels           SendButtonLabels
	LabelsFunc       func() SendButtonLabels
	OnSend, OnStop   func()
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
// A pointer press must keep the same available action until release. A held
// Enter or Space activates only on its initial key-down.
// Unsupported Status values use Idle.
//
// While Submitting, normal motion paints an arc and glow without layout work.
// ReduceMotion and the system preference keep the crossfade but remove the
// arrow lift, glyph scaling and blur, and show a static loader glyph instead of
// the arc.
func SendButton(o SendButtonOptions) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	reduced := mount.LiveReduced(o.ReduceMotion, o.ReduceMotionFunc)

	readStatus := func() SendStatus {
		if o.StatusFunc != nil {
			return normalizeSendStatus(o.StatusFunc())
		}
		return normalizeSendStatus(o.Status)
	}
	readEmpty := func() bool {
		if o.EmptyFunc != nil {
			return o.EmptyFunc()
		}
		return o.Empty
	}
	readDisabled := readers.False
	if o.DisabledFunc != nil {
		readDisabled = o.DisabledFunc
	} else if o.Disabled {
		readDisabled = readers.True
	}
	readLabels := func() SendButtonLabels {
		if o.LabelsFunc != nil {
			return o.LabelsFunc()
		}
		return o.Labels
	}

	readAction := func() sendAction {
		if readDisabled() {
			return sendNoAction
		}
		switch readStatus() {
		case SendIdle:
			if !readEmpty() && o.OnSend != nil {
				return sendStartAction
			}
		case SendStreaming:
			if o.OnStop != nil {
				return sendStopAction
			}
		}
		return sendNoAction
	}
	peekAction := func() sendAction { return ui.Untrack(readAction) }

	readActive := func() bool { return readAction() != sendNoAction }

	b := ui.ButtonBase()
	probe := attachDisabledProbe(b, true, readDisabled, nil)
	tokens = probe.Tokens()

	style := Style{
		Variant:          Primary,
		Size:             o.Size,
		IconOnly:         true,
		Disabled:         o.Disabled,
		DisabledFunc:     o.DisabledFunc,
		ReduceMotion:     o.ReduceMotion,
		ReduceMotionFunc: o.ReduceMotionFunc,
	}

	styleButtonInternal(b, style, styleInternalOpts{
		applySize:        true,
		skipBusyControl:  true,
		skipReleaseGuard: true,
		radiusAttr: func(tok *theme.Tokens) s.Attr {
			if o.Shape == SendRound {
				return s.Radius(o.Size.Height() / 2)
			}
			return s.Radius(buttonRadius(*tok, style))
		},
		overrideFace: func(tok *theme.Tokens, variant Variant, selected, _, red bool) (s.Attr, bool) {
			active := readActive()
			if active {
				return s.Attr{}, false
			}
			disBg, disInk, disEdge := resolveActionFace(*tok, style, true, false, false)
			disabledState := s.Disabled(
				s.Background(disBg),
				s.TextColor(disInk),
				s.BorderColor(disEdge),
				s.Scale(1),
			)
			bg, ink, edge := tok.Action.Primary, tok.Action.OnPrimary, tok.Action.Primary
			if readStatus() == SendIdle {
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
			), true
		},
	})

	labelMemo := ui.NewMemo(func() string {
		loc := i18n.ResolveLocaleIn(c)
		lbls := readLabels()
		switch readStatus() {
		case SendSubmitting:
			return sendButtonLabel(loc, lbls.Submitting, "Submitting")
		case SendStreaming:
			return sendButtonLabel(loc, lbls.Stop, "Stop")
		default:
			return sendButtonLabel(loc, lbls.Send, "Send")
		}
	})
	descMemo := ui.NewMemo(func() string {
		if readStatus() == SendIdle && readEmpty() {
			return sendButtonLabel(i18n.ResolveLocaleIn(c), readLabels().Empty, "Empty")
		}
		return ""
	})

	b.Label(labelMemo.Get).
		Tooltip(labelMemo.Get).
		Description(descMemo.Get).
		AccessDisabled(func() bool { return !readActive() }).
		Busy(func() bool { return readStatus() == SendSubmitting })

	sendButtonFace(c, b, tokens, o, readStatus, readActive, readDisabled, probe, reduced)

	// Guard against press-across-action-change, press-then-ancestor-disable, and
	// keyboard auto-repeat without touching b.Disabled.
	var pressedAction sendAction
	var hadFocusOnPress, rejectRelease bool
	ui.Watch(func() [2]int {
		d := 0
		if probe.Get() {
			d = 1
		}
		return [2]int{int(readAction()), d}
	}, func(next, _ [2]int) {
		if pressedAction != sendNoAction && (sendAction(next[0]) != pressedAction || next[1] != 0) {
			pressedAction = sendNoAction
		}
	})
	dispatchCurrentAction := func() {
		if probe.Peek() {
			return
		}
		switch peekAction() {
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
	b.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
			if !ev.Repeat {
				dispatchCurrentAction()
			}
			return true
		}
		return false
	})
	b.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerCancel {
			pressedAction = sendNoAction
			hadFocusOnPress = false
			rejectRelease = false
			return
		}
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			pressedAction = peekAction()
			hadFocusOnPress = ui.Untrack(b.Focused)
			rejectRelease = false
		case ui.PointerRelease:
			cur := peekAction()
			lostFocus := hadFocusOnPress && !ui.Untrack(b.Focused)
			rejectRelease = pressedAction == sendNoAction || pressedAction != cur || lostFocus || probe.Peek()
			pressedAction = sendNoAction
			hadFocusOnPress = false
		}
	})
	b.OnClick(func() {
		if rejectRelease {
			rejectRelease = false
			return
		}
		dispatchCurrentAction()
	})

	return b
}

func sendButtonLabel(locale, override, key string) string {
	if override != "" {
		return override
	}
	return i18n.TextFor(locale, "sendButton"+key, nil)
}

func sendLayerTargets(st SendStatus) (arrow, submit, stop float32) {
	switch st {
	case SendSubmitting:
		return 0, 1, 0
	case SendStreaming:
		return 0, 0, 1
	default:
		return 1, 0, 0
	}
}

// sendButtonFace keeps three glyph layers mounted only while they can be seen.
// Each layer fades as the phase changes; settled zero layers unmount so an idle
// submitting arc cannot keep scheduling repaints.
func sendButtonFace(
	c *ui.Context,
	b ui.Element,
	tokens ui.Reader[*theme.Tokens],
	o SendButtonOptions,
	readStatus func() SendStatus,
	readActive func() bool,
	readDisabled func() bool,
	probe *disabledProbe,
	reduced ui.Reader[bool],
) {
	size := sendGlyphSize(o.Size)
	anim := ui.Animation{Duration: sendButtonTransition, NonMotion: true}
	initA, initSub, initStop := sendLayerTargets(ui.Untrack(readStatus))

	arrowAnim := ui.NewAnimated(initA, anim)
	submitAnim := ui.NewAnimated(initSub, anim)
	stopAnim := ui.NewAnimated(initStop, anim)

	showArrow := ui.NewSignal(initA > 0).OwnedWrite()
	showSubmit := ui.NewSignal(initSub > 0).OwnedWrite()
	showStop := ui.NewSignal(initStop > 0).OwnedWrite()

	winHidden := c.WindowHidden()
	inView := b.InView(ui.InViewOptions{})

	type sendAnimSnap struct {
		status SendStatus
		jump   bool
	}
	readers.WatchSnapshot(func() sendAnimSnap {
		dis := readDisabled() || probe.Get()
		return sendAnimSnap{
			status: readStatus(),
			jump:   winHidden.Get() || !inView.Get() || dis,
		}
	}, func(next, _ sendAnimSnap) {
		a, sub, st := sendLayerTargets(next.status)
		if next.jump {
			arrowAnim.Jump(a)
			submitAnim.Jump(sub)
			stopAnim.Jump(st)
		} else {
			arrowAnim.Set(a)
			submitAnim.Set(sub)
			stopAnim.Set(st)
		}
	})

	// Mirror Settled() into mount visibility signals via ui.Watch so settled
	// zero layers unmount cleanly without reading Settled() inside Draw.
	ui.Watch(func() [4]bool {
		st := readStatus()
		return [4]bool{
			st == SendIdle || !arrowAnim.Settled() || arrowAnim.Peek() > 0.01,
			st == SendSubmitting || !submitAnim.Settled() || submitAnim.Peek() > 0.01,
			st == SendStreaming || !stopAnim.Settled() || stopAnim.Peek() > 0.01,
			winHidden.Get(),
		}
	}, func(next, _ [4]bool) {
		showArrow.Set(next[0])
		showSubmit.Set(next[1])
		showStop.Set(next[2])
	})

	inkColor := func(tok *theme.Tokens, native *ui.Theme, dis bool) (ink, track s.Color) {
		if native == nil {
			native = tok.Native
		}
		if dis || (!ui.Untrack(readActive) && ui.Untrack(readStatus) == SendIdle) {
			return paintutil.Color(native, tok.Disabled.Icon), paintutil.Color(native, tok.Disabled.Border)
		}
		onPrimary := paintutil.Color(native, tok.Action.OnPrimary)
		primary := paintutil.Color(native, tok.Action.Primary)
		return onPrimary, primary.Mix(onPrimary, 0.30)
	}
	readInk := func() s.Color {
		tok := tokens.Get()
		dis := readDisabled() || probe.Get()
		if dis || (!readActive() && readStatus() == SendIdle) {
			return tok.Disabled.Icon
		}
		return tok.Action.OnPrimary
	}

	layerBase := s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.Width(size),
		s.Height(size),
		s.Align(s.Center),
		s.Justify(s.Center),
	)

	b.Children(func() {
		ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).AccessHidden(true).Children(func() {
			ui.Show(showArrow, func() {
				ui.Box().Style(
					layerBase,
					ui.LiveOpacity(arrowAnim),
					ui.LivePose(func() s.Transform {
						if reduced.Get() {
							return s.Transform{}
						}
						v := arrowAnim.Get()
						return s.Transform{
							Y:     -4 * (1 - v),
							Scale: 0.9 + 0.1*v,
						}
					}),
					s.Dynamic(func() s.Attr {
						if reduced.Get() {
							return s.Blur(0)
						}
						return s.Blur(2 * (1 - arrowAnim.Get()))
					}),
				).Children(func() {
					ui.Icon(icons.ArrowUp()).Style(
						s.Width(size),
						s.Height(size),
						s.TextColor(readInk),
					).AccessHidden(true)
				})
			})

			ui.Show(showSubmit, func() {
				ui.Box().Style(
					layerBase,
					ui.LiveOpacity(submitAnim),
					s.Dynamic(func() s.Attr {
						if reduced.Get() {
							return s.Blur(0)
						}
						return s.Blur(2 * (1 - submitAnim.Get()))
					}),
				).Children(func() {
					ui.Show(reduced.Get, func() {
						ui.Icon(icons.LoaderCircle()).Style(
							s.Width(size),
							s.Height(size),
							s.TextColor(readInk),
						).AccessHidden(true)
					}, func() {
						sendArc(c, tokens, size, inkColor)
					})
				})
			})

			ui.Show(showStop, func() {
				side := sendStopSize(o.Size)
				ui.Box().Style(
					layerBase,
					ui.LiveOpacity(stopAnim),
					ui.LivePose(func() s.Transform {
						if reduced.Get() {
							return s.Transform{}
						}
						v := stopAnim.Get()
						return s.Transform{Scale: 0.5 + 0.5*v}
					}),
					s.Dynamic(func() s.Attr {
						if reduced.Get() {
							return s.Blur(0)
						}
						return s.Blur(2 * (1 - stopAnim.Get()))
					}),
				).Children(func() {
					ui.Box().Style(
						s.Width(side),
						s.Height(side),
						s.Radius(side*.22),
						s.Background(readInk),
					)
				})
			})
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
func sendArc(c *ui.Context, tokens ui.Reader[*theme.Tokens], diameter float32, colors func(*theme.Tokens, *ui.Theme, bool) (s.Color, s.Color)) {
	arc := ui.Box().Style(s.Width(diameter), s.Height(diameter), s.NoShrink(true)).AccessHidden(true)
	pace := motion.PaceOf(motion.CadenceAmbient)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	paintutil.RepaintOnWindowState(arc)
	arc.Draw(func(p *ui.Painter, r ui.Rect) {
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		dis := p.Disabled()
		ink, trackColor := colors(tok, p.Theme(), dis)
		head := -math.Pi / 2
		if !winHidden.Peek() && winActive.Peek() && !dis {
			head = spinnerpaint.ArcHead(p.Now(), false)
			motion.RequestFrame(p, pace.Peek())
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
