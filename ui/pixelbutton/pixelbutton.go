package pixelbutton

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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

	if o.SummaryGlyph {
		b.Children(func() {
			hasIcon := o.Icon != nil || o.Style.IconOnly
			if o.Style.Busy != nil {
				ui.Show(o.Style.Busy, func() {
					summaryGlyph(face, reduced)
				}, func() {
					if hasIcon {
						buttonface.Icon(buttonface.ContentOptions{Style: face, Icon: o.Icon})
					}
				})
			} else if hasIcon {
				buttonface.Icon(buttonface.ContentOptions{Style: face, Icon: o.Icon})
			}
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

	mountPixelField(b, face, o.Style.Busy, reduced, o.SummaryGlyph, o.Motion, true)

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
	if !target.Valid() {
		return
	}
	read, live, initial := readers.Bool(running)
	var busy prop.Bool
	if live {
		busy = read
	} else if initial {
		busy = prop.True
	}
	mountPixelField(target, buttonface.Style{}, busy, motion.Reduced(), true, Ripple, false)
}

func mountPixelField(b ui.Element, style buttonface.Style, busy prop.Bool, reduced ui.Reader[bool], summary bool, motionKind Motion, activeInput bool) {
	if !b.Valid() {
		return
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	pace := motion.PaceOf(motion.CadenceAmbient)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	inView := b.InView(ui.InViewOptions{})
	alive := mount.Alive()

	canvas, attachedChild := paintutil.PassiveLeaf(b, paintutil.UnderlayStyle)
	paintTarget := canvas
	if !attachedChild {
		paintTarget = b
	}
	paintutil.RepaintOnWindowState(paintTarget)

	var effDis ui.Reader[bool]
	if attachedChild {
		effDis = buttonface.ObserveDisabled(b)
	}

	repaint := func() {
		if *alive && paintTarget.Valid() {
			paintTarget.Repaint()
		}
	}

	f := &pixelField{
		summary: summary,
		motion:  motionKind,
	}
	bindPixelSleep(c, f, alive, inView, winHidden, winActive, repaint)

	isStillNow := func() bool {
		dis := effDis != nil && effDis.Peek()
		return reduced.Peek() || dis || winHidden.Peek() || !winActive.Peek()
	}

	attachPixelFieldInput(c, b, f, alive, attachedChild, activeInput, busy, isStillNow, repaint)

	type pixelWatchEnv struct {
		tokStamp uint64
		busy     bool
		dis      bool
		still    bool
		inView   bool
		active   bool
		hidden   bool
	}
	readers.WatchAny(func() any {
		wh := winHidden.Get()
		wa := winActive.Get()
		iv := inView.Get()
		dis := effDis != nil && effDis.Get()
		return pixelWatchEnv{
			tokStamp: paintutil.TokenStamp(tokens.Get()),
			busy:     prop.ReadBool(busy),
			dis:      dis,
			still:    reduced.Get() || dis || wh || !wa,
			inView:   iv,
			active:   wa,
			hidden:   wh,
		}
	}, func(nextRaw, prevRaw any) {
		next := nextRaw.(pixelWatchEnv)
		prev, hasPrev := prevRaw.(pixelWatchEnv)
		f.syncState(c.Now(), next.busy, next.still)
		if !next.inView || !next.busy || next.still {
			f.cancelSleepTimer()
		}
		if hasPrev && next.inView {
			otherChanged := next.tokStamp != prev.tokStamp || next.busy != prev.busy ||
				next.inView != prev.inView || next.active != prev.active || next.hidden != prev.hidden ||
				(next.still != prev.still && next.dis == prev.dis)
			// Entering disabled already paints p.Disabled() in the current frame;
			// skip queueing a redundant post-layout repaint after cancel.
			if otherChanged || !next.dis {
				repaint()
			}
		}
	})

	paintTarget.Draw(func(p *ui.Painter, r ui.Rect) {
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			f.cancelSleepTimer()
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		baseCol, litCol := pixelFieldInk(tok, style)
		f.base = paintutil.Color(p.Theme(), baseCol)
		f.lit = paintutil.Color(p.Theme(), litCol)
		f.radius = buttonface.Radius(tok, style)
		dis := p.Disabled()
		still := dis || reduced.Peek() || winHidden.Peek() || !winActive.Peek()
		f.syncState(p.Now(), readers.PeekBool(busy), still)
		f.paint(p, r, dis, pace.Peek().Cap(24))
	})
}

func bindPixelSleep(
	c *ui.Context,
	f *pixelField,
	alive *bool,
	inView, winHidden, winActive ui.Reader[bool],
	repaint func(),
) {
	f.scheduleSleep = func(delay time.Duration) {
		f.cancelSleepTimer()
		if !*alive || delay <= 0 {
			return
		}
		f.sleepAt = c.Now().Add(delay)
		f.cancelSleep = c.After(delay, func() {
			f.cancelSleep = nil
			f.sleepAt = time.Time{}
			if !*alive || f.still || !f.busy || !inView.Peek() || winHidden.Peek() || !winActive.Peek() {
				return
			}
			repaint()
		})
	}
	ui.OnCleanup(func() {
		f.cancelSleepTimer()
	})
}

func attachPixelFieldInput(
	c *ui.Context,
	b ui.Element,
	f *pixelField,
	alive *bool,
	attachedChild, activeInput bool,
	busy prop.Bool,
	isStillNow func() bool,
	repaint func(),
) {
	if attachedChild {
		hoverProbe := paintutil.HoverLayer(b, 0, func(over bool) {
			if isStillNow() || readers.PeekBool(busy) {
				f.hovering = false
				return
			}
			wasOver := f.hovering
			f.hovering = over
			if over && !wasOver {
				f.addRipple(c.Now(), f.px, f.py, .55)
				repaint()
			}
		}, func(x, y float32) {
			f.px, f.py = x, y
			if !isStillNow() && !readers.PeekBool(busy) && f.hovering {
				repaint()
			}
		})
		if !activeInput && hoverProbe.Valid() {
			// Attachment mode: observe pointer presses passively without
			// setting flagClickable on target so clickable parent rows still
			// receive their native OnClick.
			mount.ObserveInput(hoverProbe, func(ev ui.InputEvent) {
				if !*alive || isStillNow() || readers.PeekBool(busy) {
					return
				}
				if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
					f.px, f.py = ev.X, ev.Y
					f.addRipple(c.Now(), ev.X, ev.Y, 1)
					repaint()
				}
			})
		}
	}

	if !activeInput {
		return
	}
	b.OnPointer(func(ev ui.PointerEvent) {
		if isStillNow() || readers.PeekBool(busy) {
			f.pointerPressed = false
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				f.px, f.py = ev.X, ev.Y
				if !f.pointerPressed {
					f.addRipple(c.Now(), ev.X, ev.Y, 1)
					repaint()
				}
				f.pointerPressed = true
			}
		case ui.PointerRelease, ui.PointerCancel:
			if ev.Kind == ui.PointerCancel || ev.Button == 0 {
				f.pointerPressed = false
			}
		}
	})

	b.OnKey(func(ev ui.KeyEvent) bool {
		if !ev.Repeat && ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
			if !isStillNow() && !readers.PeekBool(busy) && !f.pointerPressed {
				f.addRipple(c.Now(), f.w/2, f.h/2, 1)
				repaint()
			}
		}
		return false
	})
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

func summaryGlyph(style buttonface.Style, reduced ui.Reader[bool]) {
	c := ui.Current()
	tokens := theme.TokensOf()
	pace := motion.PaceOf(motion.CadenceAmbient)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	size := style.Size.IconSize()

	glyph := ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).AccessHidden(true)
	paintutil.RepaintOnWindowState(glyph)
	type summaryGlyphEnv struct {
		tokStamp uint64
		reduced  bool
	}
	paintutil.RepaintOn(func() any {
		return summaryGlyphEnv{
			tokStamp: paintutil.TokenStamp(tokens.Get()),
			reduced:  reduced.Get(),
		}
	}, glyph)
	glyph.Draw(func(p *ui.Painter, r ui.Rect) {
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		ink, lit := pixelFieldInk(tok, style)
		moving := !reduced.Peek() && !p.Disabled() && !winHidden.Peek() && winActive.Peek()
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
