package pixelbutton

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Motion selects the shape of the brief pixel response to input.
type Motion uint8

const (
	// Ripple spreads a circular wave from the input origin.
	Ripple Motion = iota
	// Thread traces a fine horizontal line through the input origin.
	Thread
	// Diamond unfolds a diamond along the grid axes.
	Diamond
	// Stars lights scattered bright cells near the input origin.
	Stars
)

// Options selects content for a pixel-field action. Style.Busy is
// the host-owned running state; the field paints it without changing content,
// size or position.
type Options struct {
	// SummaryGlyph gathers three lines in the leading icon slot while busy.
	SummaryGlyph bool
	// Motion selects the pixel-field response pattern (default Ripple).
	Motion Motion
	// Style configures the button's visual variant, size, selection, and busy state.
	Style button.Style
	// Icon returns an optional decorative leading SVG glyph.
	Icon func() *ui.SVG
	// EndIcon returns an optional decorative trailing SVG glyph.
	EndIcon func() *ui.SVG
}

func pixelFaceStyle(o button.Style) buttonface.Style {
	return buttonface.Style{
		Variant:   buttonface.Variant(o.Variant),
		Size:      o.Size,
		IconOnly:  o.IconOnly,
		Pill:      o.Pill,
		Selected:  o.Selected,
		Busy:      o.Busy,
		NoTabStop: o.NoTabStop,
	}
}

// Button builds a native action with a quiet pixel-field face. At rest it
// keeps a faint cell texture; pointer proximity, presses and Busy animate paint
// only. Busy blocks activation and never claims progress or success. Reduced
// motion keeps a static texture and outline.
func Button[S ui.StringValue](label S, o Options) ui.Element {
	return mountPixelButton(buttonface.Label(label), o)
}

func mountPixelButton(label buttonface.TextLabel, o Options) ui.Element {
	face := pixelFaceStyle(o.Style)
	reduced := motion.Reduced()

	b := ui.ButtonBase()
	buttonface.StyleButton(b, face, buttonface.StyleOpts{
		Reduced:   reduced,
		ApplySize: true,
		TabStop:   prop.True,
	})
	buttonface.BindTextLabel(b, label)
	avail := overlay.TrackAvailability(b, buttonface.ObserveDisabled(b), nil)

	if o.SummaryGlyph && o.Style.Busy != nil {
		b.Children(func() {
			// Always reserve the fixed leading icon slot so Busy toggles paint
			// the summary glyph in place without changing button width or
			// rebuilding children.
			sz := face.Size.IconSize()
			slot := ui.Box().Style(
				s.Width(sz), s.Height(sz), s.NoShrink(true),
				s.Align(s.Center), s.Justify(s.Center),
			).AccessHidden(true)
			slot.Children(func() {
				if o.Icon != nil {
					iconFn, busyFn := o.Icon, o.Style.Busy
					ui.Icon(iconFn).Style(s.Width(sz), s.Height(sz)).AccessHidden(true).
						Hidden(func() bool { return busyFn() || iconFn() == nil })
				}
				summaryGlyph(face, reduced, o.Style.Busy, avail)
			})
			if !o.Style.IconOnly {
				if label.Live {
					ui.Text(label.Read).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
				} else {
					ui.Text(label.Initial).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
				}
				buttonface.RenderTrailing(o.EndIcon, o.Style.Size)
			}
		})
	} else {
		buttonface.RenderContent(b, label, buttonface.ContentOptions{
			Style:   face,
			Icon:    o.Icon,
			EndIcon: o.EndIcon,
		}, nil, nil)
	}

	if o.Style.IconOnly {
		buttonface.BindTextTooltip(b, label)
	}

	canvas, _ := paintutil.PassiveLeaf(b, paintutil.UnderlayStyle)
	mountPixelField(b, canvas, true, avail, nil, face, o.Style.Busy, reduced, o.SummaryGlyph, o.Motion, true)

	// A reduced-motion Busy state keeps the family's static outline, since the
	// field itself no longer moves.
	if o.Style.Busy != nil {
		busyFn := o.Style.Busy
		buttonface.AttachProgress(b, func() bool {
			return busyFn() && reduced.Get()
		}, face, nil, nil)
	}
	return b
}

// SummaryField paints the compaction button's pixel texture on an existing
// control. Running folds the cells while the host retains its own input,
// content, and accessibility. On container targets it mounts an internal
// passive child canvas without clobbering host Draw/OnHover callbacks or
// intercepting clicks meant for clickable ancestors. On leaf ui.Text targets
// (which cannot host children), it falls back to target.Draw directly while
// keeping text content intact. Scoped reduced motion keeps the texture still.
func SummaryField[B ui.BoolValue](target ui.Element, running B) {
	read, live, initial := readers.Bool(running)
	var busy prop.Bool
	if live {
		busy = read
	} else if initial {
		busy = prop.True
	}
	mountSummaryField(target, busy, motion.Reduced())
}

func mountSummaryField(target ui.Element, busy prop.Bool, reduced ui.Reader[bool]) {
	if !target.Valid() {
		return
	}
	canvas, attachedChild := paintutil.PassiveLeaf(target, paintutil.UnderlayStyle)
	var leafDis bool
	var effDis ui.Reader[bool]
	var onDis func(bool)
	if attachedChild {
		ui.OnCleanup(func() {
			if canvas.Valid() {
				canvas.Remove()
			}
		})
		effDis = buttonface.ObserveDisabled(target)
	} else {
		canvas = target
		effDis = readers.Pair[bool]{
			Read:   func() bool { return leafDis },
			Sample: func() bool { return leafDis },
		}
		onDis = func(d bool) { leafDis = d }
	}
	avail := overlay.TrackAvailability(target, effDis, nil)
	m := mountPixelField(target, canvas, attachedChild, avail, onDis, buttonface.Style{}, busy, reduced, true, Ripple, false)
	if m != nil && m.hoverProbe.Valid() {
		ui.OnCleanup(func() {
			if m.hoverProbe.Valid() {
				m.hoverProbe.Remove()
			}
		})
		// Attachment mode: observe pointer presses passively without
		// setting flagClickable on target so clickable parent rows still
		// receive their native OnClick.
		mount.ObserveInput(m.hoverProbe, func(ev ui.InputEvent) {
			if !m.alive || m.f == nil || m.isStillNow() || readers.PeekBool(m.busy) {
				return
			}
			if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
				m.f.px, m.f.py = ev.X, ev.Y
				m.f.addRipple(m.c.Now(), ev.X, ev.Y, 1)
				m.repaint()
			}
		})
	}
}

type pixelWatchEnv struct {
	tokStamp uint64
	busy     bool
	dis      bool
	still    bool
	canAnim  bool
}

type pixelMount struct {
	c             *ui.Context
	paintTarget   ui.Element
	hoverProbe    ui.Element
	attachedChild bool
	avail         *overlay.AvailabilityGate
	onDis         func(bool)
	style         buttonface.Style
	busy          prop.Bool
	reduced       ui.Reader[bool]
	tokens        ui.Reader[*theme.Tokens]
	pace          ui.Reader[motion.FramePace]
	f             *pixelField
	alive         bool
	curEnv        pixelWatchEnv
	nextEnv       pixelWatchEnv
	hasPrev       bool
}

func (m *pixelMount) repaint() {
	if m.alive && m.paintTarget.Valid() {
		m.paintTarget.Repaint()
	}
}

func (m *pixelMount) isStillNow() bool {
	return m.reduced.Peek() || !m.avail.Peek().CanAnimate()
}

func mountPixelField(
	b, paintTarget ui.Element,
	attachedChild bool,
	avail *overlay.AvailabilityGate,
	onDis func(bool),
	style buttonface.Style,
	busy prop.Bool,
	reduced ui.Reader[bool],
	summary bool,
	motionKind Motion,
	activeInput bool,
) *pixelMount {
	if !b.Valid() || !paintTarget.Valid() {
		return nil
	}
	m := &pixelMount{
		c:             ui.Current(),
		paintTarget:   paintTarget,
		attachedChild: attachedChild,
		avail:         avail,
		onDis:         onDis,
		style:         style,
		busy:          busy,
		reduced:       reduced,
		tokens:        theme.TokensOf(),
		pace:          motion.PaceOf(motion.CadenceAmbient),
		f:             &pixelField{summary: summary, motion: motionKind},
		alive:         true,
	}
	m.f.scheduleSleep = func(delay time.Duration) {
		if m.f == nil {
			return
		}
		m.f.cancelSleepTimer()
		if !m.alive || delay <= 0 {
			return
		}
		m.f.sleepAt = m.c.Now().Add(delay)
		m.f.cancelSleep = m.c.After(delay, func() {
			if m.f == nil {
				return
			}
			m.f.cancelSleep = nil
			m.f.sleepAt = time.Time{}
			if !m.alive || m.f.still || !m.f.busy || !m.avail.Peek().CanAnimate() {
				return
			}
			m.repaint()
		})
	}
	ui.OnCleanup(func() {
		m.alive = false
		if m.f != nil {
			m.f.cancelSleepTimer()
			m.f = nil
		}
		m.busy = nil
		m.onDis = nil
		if !m.attachedChild && m.paintTarget.Valid() {
			m.paintTarget.Repaint()
		}
	})
	paintutil.RepaintOnWindowState(paintTarget)

	if attachedChild {
		m.hoverProbe = paintutil.HoverLayer(b, 0, func(over bool) {
			if !m.alive || m.f == nil {
				return
			}
			m.f.pointerOver = over
			if !over || m.isStillNow() || readers.PeekBool(m.busy) {
				m.f.hovering = false
				return
			}
			wasOver := m.f.hovering
			m.f.hovering = true
			if !wasOver {
				m.f.addRipple(m.c.Now(), m.f.px, m.f.py, .55)
				m.repaint()
			}
		}, func(x, y float32) {
			if !m.alive || m.f == nil {
				return
			}
			m.f.px, m.f.py = x, y
			if !m.isStillNow() && !readers.PeekBool(m.busy) {
				if m.f.pointerOver && !m.f.hovering {
					m.f.hovering = true
				}
				if m.f.hovering {
					m.repaint()
				}
			}
		})
	}
	if activeInput {
		b.OnPointer(func(ev ui.PointerEvent) {
			if !m.alive || m.f == nil {
				return
			}
			if m.isStillNow() || readers.PeekBool(m.busy) {
				m.f.pointerPressed = false
				return
			}
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 {
					m.f.px, m.f.py = ev.X, ev.Y
					if !m.f.pointerPressed {
						m.f.addRipple(m.c.Now(), ev.X, ev.Y, 1)
						m.repaint()
					}
					m.f.pointerPressed = true
				}
			case ui.PointerRelease, ui.PointerCancel:
				if ev.Kind == ui.PointerCancel || ev.Button == 0 {
					m.f.pointerPressed = false
				}
			}
		})
		b.OnKey(func(ev ui.KeyEvent) bool {
			if m.alive && m.f != nil && !ev.Repeat && ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
				if !m.isStillNow() && !readers.PeekBool(m.busy) && !m.f.pointerPressed {
					m.f.addRipple(m.c.Now(), m.f.w/2, m.f.h/2, 1)
					m.repaint()
				}
			}
			return false
		})
	}

	readers.Watch(func() bool {
		a := m.avail.Get()
		canAnim := a.CanAnimate()
		m.nextEnv = pixelWatchEnv{
			tokStamp: paintutil.TokenStamp(m.tokens.Get()),
			busy:     prop.ReadBool(m.busy),
			dis:      a.Disabled,
			still:    m.reduced.Get() || !canAnim,
			canAnim:  canAnim,
		}
		return m.hasPrev && m.nextEnv == m.curEnv
	}, func() {
		next, prev := m.nextEnv, m.curEnv
		m.curEnv = next
		if !m.alive || m.f == nil {
			return
		}
		m.f.syncState(m.c.Now(), next.busy, next.still)
		if !next.canAnim || !next.busy || next.still {
			m.f.cancelSleepTimer()
		}
		if m.hasPrev && next.canAnim {
			otherChanged := next.tokStamp != prev.tokStamp || next.busy != prev.busy ||
				next.canAnim != prev.canAnim || (next.still != prev.still && next.dis == prev.dis)
			// Entering disabled already paints p.Disabled() in the current frame;
			// skip queueing a redundant post-layout repaint after cancel.
			if otherChanged || !next.dis {
				m.repaint()
			}
		}
		m.hasPrev = true
	})

	paintTarget.Draw(func(p *ui.Painter, r ui.Rect) {
		if !m.alive || m.f == nil {
			return
		}
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			m.f.cancelSleepTimer()
			return
		}
		tok := paintutil.PaintTokens(m.tokens.Peek(), p.Theme())
		baseCol, litCol := pixelFieldInk(tok, m.style)
		m.f.base = paintutil.Color(p.Theme(), baseCol)
		m.f.lit = paintutil.Color(p.Theme(), litCol)
		m.f.radius = buttonface.Radius(tok, m.style)
		dis := p.Disabled()
		if m.onDis != nil {
			m.onDis(dis)
		}
		still := dis || m.reduced.Peek() || !m.avail.Peek().CanAnimate()
		m.f.syncState(p.Now(), readers.PeekBool(m.busy), still)
		m.f.paint(p, r, dis, m.pace.Peek().Cap(24))
	})
	return m
}

// pixelFieldInk keeps the rest texture an ink tint, while light neutral faces
// use the accent for lit cells so activity reads as light rather than specks.
func pixelFieldInk(tok *theme.Tokens, style buttonface.Style) (base, lit s.Color) {
	switch style.Variant {
	case buttonface.Primary:
		return tok.Action.OnPrimary, tok.Action.OnPrimary
	case buttonface.Danger:
		return tok.Action.DangerText, tok.Action.DangerText
	default:
		if tok.Mode != theme.AppearanceLight {
			return tok.Text.Primary, tok.Text.Primary
		}
		return tok.Text.Primary, tok.Action.InlineText
	}
}

func summaryGlyph(style buttonface.Style, reduced ui.Reader[bool], busy prop.Bool, avail *overlay.AvailabilityGate) {
	tokens := theme.TokensOf()
	pace := motion.PaceOf(motion.CadenceAmbient)

	glyph := ui.Box().Style(paintutil.CanvasStyle).PassThrough(true).IgnoreInput(true).AccessHidden(true)
	var curStamp, nextStamp uint64
	ready := false
	readers.Watch(func() bool {
		flags := uint64(0)
		if reduced.Get() {
			flags |= 1
		}
		if prop.ReadBool(busy) {
			flags |= 2
		}
		if avail.Get().CanAnimate() {
			flags |= 4
		}
		nextStamp = paintutil.TokenStamp(tokens.Get())*8 + flags
		return ready && nextStamp == curStamp
	}, func() {
		curStamp = nextStamp
		if !ready {
			ready = true
			return
		}
		if glyph.Valid() {
			glyph.Repaint()
		}
	})
	glyph.Draw(func(p *ui.Painter, r ui.Rect) {
		if !readers.PeekBool(busy) || !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		ink, lit := pixelFieldInk(tok, style)
		moving := !reduced.Peek() && !p.Disabled() && avail.Peek().CanAnimate()
		const beat = 700 * time.Millisecond
		phase := 3 * paintutil.CyclePhase(p.Now(), 3*beat)
		unit := r.W / 16
		for row, width := range [...]float32{8, 6, 7} {
			gap := float32(2)
			if moving && int(phase) == row {
				gap *= 1 - float32(math.Pow(math.Sin(math.Pi*(phase-float64(row))), 2))
			}
			y := r.Y + float32(3+4*row)*unit
			x := r.X + 2*unit
			p.Fill(ui.Rect{X: x, Y: y, W: width * unit, H: 2 * unit}, ink, unit/2)
			p.Fill(ui.Rect{X: x + (width+gap)*unit, Y: y, W: 2 * unit, H: 2 * unit}, lit, unit/2)
		}
		if moving {
			motion.RequestFrame(p, pace.Peek().Cap(24))
		}
	})
}
