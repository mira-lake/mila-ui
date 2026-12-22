package sendbutton

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/spinnerpaint"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sendLayerTargets(st Status) (arrow, submit, stop float32) {
	switch st {
	case Submitting:
		return 0, 1, 0
	case Streaming:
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
	size theme.ControlSize,
	readStatus func() Status,
	readActive func() bool,
	effDis ui.Reader[bool],
	reduced ui.Reader[bool],
	revision func() uint64,
) {
	glyphSize := sendGlyphSize(size)
	anim := ui.Animation{Duration: sendButtonTransition, NonMotion: true}
	initA, initSub, initStop := sendLayerTargets(readers.UntrackValue(readStatus))

	arrowAnim := ui.NewAnimated(initA, anim)
	submitAnim := ui.NewAnimated(initSub, anim)
	stopAnim := ui.NewAnimated(initStop, anim)

	showArrow := ui.NewSignal(initA > 0).OwnedWrite()
	showSubmit := ui.NewSignal(initSub > 0).OwnedWrite()
	showStop := ui.NewSignal(initStop > 0).OwnedWrite()

	winHidden := c.WindowHidden()
	inView := b.InView(ui.InViewOptions{})
	flight := bindSendMotion(c, b, revision, func() bool {
		return readStatus() == Idle && readActive()
	}, func() bool {
		return !winHidden.Get() && c.WindowActive().Get() && inView.Get() && !effDis.Get() && !reduced.Get()
	})

	readers.WatchInt(func() int {
		v := int(readStatus()) << 1
		if winHidden.Get() || !inView.Get() || effDis.Get() {
			v |= 1
		}
		return v
	}, func(next, _ int) {
		a, sub, st := sendLayerTargets(Status(next >> 1))
		if next&1 != 0 {
			arrowAnim.Jump(a)
			submitAnim.Jump(sub)
			stopAnim.Jump(st)
		} else {
			arrowAnim.Set(a)
			submitAnim.Set(sub)
			stopAnim.Set(st)
		}
	})

	// Mirror Settled() into mount visibility signals via a scalar watch so
	// settled zero layers unmount cleanly without reading Settled() inside Draw.
	readers.WatchInt(func() int {
		st := readStatus()
		mask := 0
		if st == Idle || !arrowAnim.Settled() || arrowAnim.Peek() > 0.01 {
			mask |= 1
		}
		if st == Submitting || !submitAnim.Settled() || submitAnim.Peek() > 0.01 {
			mask |= 2
		}
		if st == Streaming || !stopAnim.Settled() || stopAnim.Peek() > 0.01 {
			mask |= 4
		}
		if winHidden.Get() {
			mask |= 8
		}
		return mask
	}, func(next, _ int) {
		showArrow.Set(next&1 != 0)
		showSubmit.Set(next&2 != 0)
		showStop.Set(next&4 != 0)
	})

	inkColor := func(tok *theme.Tokens, native *ui.Theme, dis bool) (ink, track s.Color) {
		if native == nil {
			native = tok.Native
		}
		if dis || (!ui.Untrack(readActive) && readers.UntrackValue(readStatus) == Idle) {
			return paintutil.Color(native, tok.Disabled.Icon), paintutil.Color(native, tok.Disabled.Border)
		}
		onPrimary := paintutil.Color(native, tok.Action.OnPrimary)
		primary := paintutil.Color(native, tok.Action.Primary)
		return onPrimary, primary.Mix(onPrimary, 0.30)
	}
	readInk := func() s.Color {
		tok := tokens.Get()
		if effDis.Get() || (!readActive() && readStatus() == Idle) {
			return tok.Disabled.Icon
		}
		return tok.Action.OnPrimary
	}

	layerBase := s.Of(
		s.Position(s.Absolute),
		s.Insets(0),
		s.Width(glyphSize),
		s.Height(glyphSize),
		s.Align(s.Center),
		s.Justify(s.Center),
	)

	b.Children(func() {
		box := ui.Box().Style(s.Width(glyphSize), s.Height(glyphSize), s.NoShrink(true)).AccessHidden(true)
		flight.paint(box, func(p *ui.Painter) s.Color {
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			ink, _ := inkColor(tok, p.Theme(), p.Disabled())
			return ink
		})
		box.Children(func() {
			ui.Box().Style(layerBase, ui.LiveOpacity(func() float32 { return flight.reveal() })).Children(func() {
				ui.Show(showArrow, func() {
					sendArrowLayer(layerBase, glyphSize, arrowAnim, reduced, readInk, flight)
				})
				ui.Show(showSubmit, func() {
					sendSubmittingLayer(c, tokens, layerBase, glyphSize, submitAnim, reduced, readInk, inkColor, flight)
				})
				ui.Show(showStop, func() {
					sendStopLayer(layerBase, sendStopSize(size), stopAnim, reduced, readInk)
				})
			})
		})
	})
}

func sendArrowLayer(layerBase s.Attr, glyphSize float32, anim *ui.Animated, reduced ui.Reader[bool], readInk func() s.Color, flight *sendMotion) {
	ui.Box().Style(
		layerBase,
		ui.LiveOpacity(anim),
		ui.LivePose(func() s.Transform {
			if reduced.Get() {
				return s.Transform{}
			}
			v := anim.Get()
			return s.Transform{
				Y:     flight.offset.Get() + 2*(1-v) + 2*(1-flight.reveal()),
				Scale: 0.9 + 0.1*v,
			}
		}),
		s.Dynamic(func() s.Attr {
			if reduced.Get() {
				return s.Blur(0)
			}
			return s.Blur(2 * (1 - anim.Get()))
		}),
	).Children(func() {
		ui.Icon(icons.ArrowUp()).Style(
			s.Width(glyphSize),
			s.Height(glyphSize),
			s.TextColor(readInk),
		).AccessHidden(true)
	})
}

func sendSubmittingLayer(
	c *ui.Context,
	tokens ui.Reader[*theme.Tokens],
	layerBase s.Attr,
	glyphSize float32,
	anim *ui.Animated,
	reduced ui.Reader[bool],
	readInk func() s.Color,
	inkColor func(*theme.Tokens, *ui.Theme, bool) (s.Color, s.Color),
	flight *sendMotion,
) {
	ui.Box().Style(
		layerBase,
		ui.LiveOpacity(anim),
		s.Dynamic(func() s.Attr {
			if reduced.Get() {
				return s.Blur(0)
			}
			return s.Blur(2 * (1 - anim.Get()))
		}),
	).Children(func() {
		ui.Show(reduced.Get, func() {
			ui.Icon(icons.LoaderCircle()).Style(
				s.Width(glyphSize),
				s.Height(glyphSize),
				s.TextColor(readInk),
			).AccessHidden(true)
		}, func() {
			sendArc(c, tokens, glyphSize, inkColor, flight)
		})
	})
}

func sendStopLayer(layerBase s.Attr, side float32, anim *ui.Animated, reduced ui.Reader[bool], readInk func() s.Color) {
	ui.Box().Style(
		layerBase,
		ui.LiveOpacity(anim),
		ui.LivePose(func() s.Transform {
			if reduced.Get() {
				return s.Transform{}
			}
			v := anim.Get()
			return s.Transform{Scale: 0.84 + 0.16*v}
		}),
		s.Dynamic(func() s.Attr {
			if reduced.Get() {
				return s.Blur(0)
			}
			return s.Blur(2 * (1 - anim.Get()))
		}),
	).Children(func() {
		ui.Box().Style(
			s.Width(side),
			s.Height(side),
			s.Radius(side*.22),
			s.Background(readInk),
		)
	})
}

func sendGlyphSize(size theme.ControlSize) float32 {
	switch size {
	case theme.ControlMini:
		return theme.IconMicro
	case theme.ControlCompact:
		return 14
	case theme.ControlSmall:
		return 16
	case theme.ControlLarge:
		return 24
	default:
		return 20
	}
}

// sendArc owns the submitting arc's visibility and frame pacing.
func sendArc(c *ui.Context, tokens ui.Reader[*theme.Tokens], diameter float32, colors func(*theme.Tokens, *ui.Theme, bool) (s.Color, s.Color), flight *sendMotion) {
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
			head = flight.arcHead(p.Now())
			motion.RequestFrame(p, pace.Peek())
		}
		spinnerpaint.PaintArcWithInsetTrack(p, r, ink, trackColor, head)
	})
}

func sendStopSize(size theme.ControlSize) float32 {
	switch size {
	case theme.ControlMini:
		return 8
	case theme.ControlCompact:
		return 9
	case theme.ControlSmall:
		return 11
	case theme.ControlLarge:
		return 18
	default:
		return 15
	}
}
