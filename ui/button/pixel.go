package button

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PixelMotion selects the shape of the brief pixel response to input.
type PixelMotion uint8

const (
	// PixelRipple spreads a circular wave from the input origin.
	PixelRipple PixelMotion = iota
	// PixelThread traces a fine horizontal line through the input origin.
	PixelThread
	// PixelDiamond unfolds a diamond along the grid axes.
	PixelDiamond
	// PixelStars lights scattered bright cells near the input origin.
	PixelStars
)

// PixelButtonOptions selects content for a pixel-field action. Style.Busy is
// the host-owned running state; the field paints it without changing content,
// size or position.
type PixelButtonOptions struct {
	// SummaryGlyph gathers three lines in the leading icon slot while busy.
	SummaryGlyph bool
	Motion       PixelMotion
	Style        Style
	Icon         *ui.SVG
	IconFunc     func() *ui.SVG
	EndIcon      *ui.SVG
	EndIconFunc  func() *ui.SVG
}

// PixelButton builds a native action with a quiet pixel-field face. At rest it
// keeps a faint cell texture; pointer proximity, presses and Busy animate paint
// only. Busy blocks activation and never claims progress or success. Reduced
// motion keeps a static texture and outline.
func PixelButton[S ui.StringValue](label S, o PixelButtonOptions) ui.Element {
	return mountPixelButton(buttonLabel(label), o)
}

func mountPixelButton(label textLabel, o PixelButtonOptions) ui.Element {
	sr := resolveStyleReaders(o.Style)
	readLabel, labelDyn, initLabel := label.read, label.live, label.initial

	b := motionButtonBase(ui.RoleButton, sr.busyStatic)
	styleButtonInternal(b, o.Style, styleInternalOpts{applySize: true})
	bindTextLabel(b, readLabel, labelDyn, initLabel)

	if o.SummaryGlyph {
		b.Children(func() {
			if sr.busyStatic {
				summaryGlyph(o.Style, sr)
			} else if sr.busyDyn {
				hasIcon := o.Icon != nil || o.IconFunc != nil || o.Style.IconOnly
				ui.Show(sr.busy, func() {
					summaryGlyph(o.Style, sr)
				}, func() {
					if hasIcon {
						buttonIcon(Options{Style: o.Style, Icon: o.Icon, IconFunc: o.IconFunc})
					}
				})
			} else if o.Icon != nil || o.IconFunc != nil || o.Style.IconOnly {
				buttonIcon(Options{Style: o.Style, Icon: o.Icon, IconFunc: o.IconFunc})
			}
			if !o.Style.IconOnly {
				if labelDyn {
					ui.Text(readLabel).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
				} else {
					ui.Text(initLabel).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
				}
				if o.EndIconFunc != nil {
					endFn := o.EndIconFunc
					sz := o.Style.Size.IconSize()
					ui.Icon(endFn).Style(s.Width(sz), s.Height(sz), s.NoShrink(true)).AccessHidden(true).
						Hidden(func() bool { return endFn() == nil })
				} else if o.EndIcon != nil {
					sz := o.Style.Size.IconSize()
					ui.Icon(o.EndIcon).Style(s.Width(sz), s.Height(sz), s.NoShrink(true)).AccessHidden(true)
				}
			}
		})
	} else {
		renderContentInternal(b, readLabel, labelDyn, initLabel, Options{
			Style:       o.Style,
			Icon:        o.Icon,
			IconFunc:    o.IconFunc,
			EndIcon:     o.EndIcon,
			EndIconFunc: o.EndIconFunc,
		}, nil)
	}

	if o.Style.IconOnly {
		bindTextTooltip(b, readLabel, labelDyn, initLabel)
	}

	mountPixelField(b, o.Style, sr, o.SummaryGlyph, o.Motion, true)

	// A reduced-motion Busy state keeps the family's static outline, since the
	// field itself no longer moves.
	if sr.busyStatic || sr.busyDyn {
		reducedBusy := o.Style
		reducedBusy.Busy = false
		reducedBusy.BusyFunc = func() bool {
			return sr.busy() && sr.reduced.Get()
		}
		attachButtonProgress(b, reducedBusy, nil)
	}
	return b
}

// SummaryField paints the compaction button's pixel texture on an existing
// control. Running folds the cells while the host retains its own input,
// content, and accessibility. On container targets it mounts an internal
// passive child canvas without clobbering host Draw/OnHover callbacks or
// intercepting clicks meant for clickable ancestors. On leaf ui.Text targets
// (which cannot host children), it falls back to target.Draw directly while
// keeping text content intact. Reduced motion keeps the texture still.
func SummaryField[B ui.BoolValue](target ui.Element, running B) {
	SummaryFieldWithMotion(target, running, false)
}

type fieldFlag struct {
	value bool
	read  func() bool
}

func pixelFlag[V ui.BoolValue](v V) fieldFlag {
	read, live, value := readers.Bool(v)
	if live {
		return fieldFlag{read: read}
	}
	return fieldFlag{value: value}
}

// SummaryFieldWithMotion paints the same field as SummaryField and also honors
// an instance-level reduced-motion preference.
func SummaryFieldWithMotion[B, R ui.BoolValue](target ui.Element, running B, reduceMotion R) {
	if target.Valid() {
		mountSummaryFieldWithMotion(target, pixelFlag(running), pixelFlag(reduceMotion))
	}
}

func mountSummaryFieldWithMotion(target ui.Element, running, reduced fieldFlag) {
	style := Style{
		Busy: running.value, BusyFunc: running.read,
		ReduceMotion: reduced.value, ReduceMotionFunc: reduced.read,
	}
	sr := resolveStyleReaders(style)
	mountPixelField(target, style, sr, true, PixelRipple, false)
}

func mountPixelField(b ui.Element, style Style, sr styleReaders, summary bool, motionKind PixelMotion, activeInput bool) {
	if !b.Valid() {
		return
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	pace := motion.PaceOf(motion.CadenceAmbient)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	inView := b.InView(ui.InViewOptions{})
	alive := true

	canvas, attachedChild := paintutil.PassiveLeaf(b, paintutil.UnderlayStyle)
	paintTarget := canvas
	if !attachedChild {
		paintTarget = b
	}
	paintutil.RepaintOnWindowState(paintTarget)

	repaint := func() {
		if alive && paintTarget.Valid() {
			paintTarget.Repaint()
		}
	}

	f := &pixelField{
		summary: summary,
		motion:  motionKind,
	}
	f.scheduleSleep = func(delay time.Duration) {
		f.cancelSleepTimer()
		if !alive || delay <= 0 {
			return
		}
		target := c.Now().Add(delay)
		f.sleepAt = target
		f.cancelSleep = c.After(delay, func() {
			f.cancelSleep = nil
			f.sleepAt = time.Time{}
			if !alive || f.still || !f.busy || !inView.Peek() || winHidden.Peek() || !winActive.Peek() {
				return
			}
			repaint()
		})
	}
	ui.OnCleanup(func() {
		alive = false
		f.cancelSleepTimer()
	})

	isStillNow := func() bool {
		return sr.reduced.Peek() || ui.Untrack(sr.disabled) || winHidden.Peek() || !winActive.Peek()
	}

	// Track pointer hover and movement via an internal background probe on
	// container targets so host OnHover / OnPointerMove slots remain untouched.
	if attachedChild {
		hoverProbe := attachHoverProbe(b, func(over bool) {
			if isStillNow() || ui.Untrack(sr.busy) {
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
			if !isStillNow() && !ui.Untrack(sr.busy) && f.hovering {
				repaint()
			}
		})
		if !activeInput && hoverProbe.Valid() {
			// Attachment mode: observe pointer presses passively without
			// setting flagClickable on target so clickable parent rows still
			// receive their native OnClick.
			hoverProbe.ObserveInput(func(ev ui.InputEvent) {
				if !alive || isStillNow() || ui.Untrack(sr.busy) {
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

	if activeInput {
		b.OnPointer(func(ev ui.PointerEvent) {
			if isStillNow() || ui.Untrack(sr.busy) {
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
				if !isStillNow() && !ui.Untrack(sr.busy) && !f.pointerPressed {
					f.addRipple(c.Now(), f.w/2, f.h/2, 1)
					repaint()
				}
			}
			return false
		})
	}

	type pixelWatchSnap struct {
		tok       *theme.Tokens
		busy      bool
		still     bool
		variant   Variant
		inView    bool
		winActive bool
		winHidden bool
	}
	initWatch := false
	readers.WatchSnapshot(func() pixelWatchSnap {
		tok := tokens.Get()
		wh := winHidden.Get()
		wa := winActive.Get()
		iv := inView.Get()
		still := sr.reduced.Get() || sr.disabled() || wh || !wa
		return pixelWatchSnap{
			tok:       tok,
			busy:      sr.busy(),
			still:     still,
			variant:   sr.variant(),
			inView:    iv,
			winActive: wa,
			winHidden: wh,
		}
	}, func(next, prev pixelWatchSnap) {
		f.syncState(c.Now(), next.busy, next.still)
		if !next.inView || !next.busy || next.still {
			f.cancelSleepTimer()
		}
		if initWatch && next.inView {
			repaint()
		}
		initWatch = true
	})

	paintTarget.Draw(func(p *ui.Painter, r ui.Rect) {
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			f.cancelSleepTimer()
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		effStyle := style
		effStyle.Variant = readers.UntrackValue(sr.variant)
		baseCol, litCol := pixelFieldInk(*tok, effStyle)
		f.base = paintutil.Color(p.Theme(), baseCol)
		f.lit = paintutil.Color(p.Theme(), litCol)
		f.radius = buttonRadius(*tok, effStyle)
		dis := p.Disabled() || ui.Untrack(sr.disabled)
		still := dis || sr.reduced.Peek() || winHidden.Peek() || !winActive.Peek()
		f.syncState(p.Now(), ui.Untrack(sr.busy), still)
		f.paint(p, r, dis, pace.Peek().Cap(24))
	})
}

// pixelFieldInk keeps the rest texture an ink tint, while light neutral faces
// use the accent for lit cells so activity reads as light rather than specks.
func pixelFieldInk(tok theme.Tokens, style Style) (base, lit s.Color) {
	switch style.Variant {
	case Primary:
		return tok.Action.OnPrimary, tok.Action.OnPrimary
	case Danger:
		return tok.Action.DangerText, tok.Action.DangerText
	default:
		if tok.Mode != theme.AppearanceLight {
			return tok.Text.Primary, tok.Text.Primary
		}
		return tok.Text.Primary, tok.Action.InlineText
	}
}

func summaryGlyph(style Style, sr styleReaders) {
	c := ui.Current()
	tokens := theme.TokensOf()
	pace := motion.PaceOf(motion.CadenceAmbient)
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	size := style.Size.IconSize()

	glyph := ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).AccessHidden(true)
	paintutil.RepaintOnWindowState(glyph)
	glyph.Draw(func(p *ui.Painter, r ui.Rect) {
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		effStyle := style
		effStyle.Variant = readers.UntrackValue(sr.variant)
		ink, lit := pixelFieldInk(*tok, effStyle)
		moving := !sr.reduced.Peek() && !ui.Untrack(sr.disabled) && !p.Disabled() && !winHidden.Peek() && winActive.Peek()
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
