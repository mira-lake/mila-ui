package messagenav

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/messagenavcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type railPointer struct {
	over    *ui.Signal[bool]
	y       *ui.Signal[float32]
	hovered entryRowKey
}

func newRailPointer() *railPointer {
	return &railPointer{
		over: ui.NewSignal(false).OwnedWrite(),
		y:    ui.NewSignal[float32](0).OwnedWrite(),
	}
}

func (p *railPointer) clear() {
	p.over.Set(false)
	p.hovered = entryRowKey{}
}

// Hover can arrive without a move. Seed the wave at the row center only
// on entry, preserving the last precise pointer position across rows.
func (p *railPointer) update(view *railViewport, key entryRowKey, k uint64, y float32, move bool) bool {
	idx, ok := view.rows.Peek().indexOfKey(k)
	if !ok {
		return false
	}
	if move || !p.over.Peek() {
		pitch := view.peekDims().pitch
		if !move {
			y = pitch / 2
		}
		p.y.Set(float32(idx)*pitch - ui.Untrack(view.scroll.Y) + y)
	}
	p.over.Set(true)
	p.hovered = key
	return true
}

func (p *railPointer) bindRow(b ui.Element, key entryRowKey, hover func(float32, bool), stepPreview func()) *ui.Signal[bool] {
	pressed := ui.NewSignal(false).OwnedWrite()
	b.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerMove:
			box := b.LayoutBounds()
			if ev.X >= 0 && ev.Y >= 0 && ev.X < box.W && ev.Y < box.H {
				hover(ev.Y, true)
			} else if p.hovered == key {
				p.clear()
				stepPreview()
			}
		case ui.PointerPress:
			pressed.Set(ev.Button == 0)
		case ui.PointerRelease, ui.PointerCancel:
			pressed.Set(false)
		}
	})
	b.OnHover(func(in bool) {
		if in {
			hover(0, false)
		} else if p.hovered == key {
			p.hovered = entryRowKey{}
			stepPreview()
		}
	})
	return pressed
}

func mountRailButton(entry Entry, view *railViewport, activeSel, pendingSel *ui.Selector[string]) ui.Element {
	b := ui.ButtonBase().
		TabStop(false).
		KeepFocus().
		Label(entry.Label).
		Description(entry.Meta+" · "+entry.Detail).
		Style(
			s.Width(s.Fill),
			s.Height(func() float32 {
				if d := view.dims.Get(); d != nil {
					return d.pitch
				}
				return 0
			}),
		)

	if pendingSel != nil && entry.ID != "" {
		b.Busy(func() bool {
			return pendingSel.Is(entry.ID)
		})
	}
	if activeSel != nil && entry.ID != "" {
		ui.Watch(func() bool {
			return activeSel.Is(entry.ID)
		}, func(cur, _ bool) {
			if !b.Valid() {
				return
			}
			if cur {
				b.Current(ui.CurrentLocation)
			} else {
				b.Current(ui.CurrentNone)
			}
		})
	}
	return b
}

// Shared inputs for all visible ticks. The only row-specific work on a
// pointer move is an indexed lookup and the tick's own wave response.
type railWave struct {
	activeID, pendingID             string
	active, cursor                  int
	pitch, y, scrollY               float32
	over, keyboard, reduced, paused bool
	palette                         railPalette
}

type tickDrive struct {
	m       messagenavcore.TickMetrics
	restInk s.Color
	pressed bool
	reduced bool
	paused  bool
}

var zeroRailWave railWave

func (w *railWave) drive(idx int, kind Kind, id string, pressed bool) tickDrive {
	if w == nil {
		w = &zeroRailWave
	}
	var ptrY float32
	if w.over && idx >= 0 {
		ptrY = w.y - (float32(idx)*w.pitch - w.scrollY)
	}
	current := w.activeID != "" && id == w.activeID
	pending := w.pendingID != "" && id == w.pendingID
	m := messagenavcore.ComputeTickMetrics(idx, w.active, w.cursor, messagenavcore.Kind(kind),
		current, pending, w.over, w.keyboard, w.reduced, ptrY, w.pitch)
	restInk, _ := w.palette.colors(m.RestTone, m.PeakTone)
	return tickDrive{m: m, restInk: restInk, pressed: pressed, reduced: w.reduced, paused: w.paused}
}

func canonicalFloat32Bits(v float32) uint32 {
	if math.IsNaN(float64(v)) {
		return 0x7fc00000
	}
	if v == 0 {
		return 0
	}
	return math.Float32bits(v)
}

func canonicalTickDrive(d tickDrive) tickDrive {
	d.m.BaseW = math.Float32frombits(canonicalFloat32Bits(d.m.BaseW))
	d.m.TargetW = math.Float32frombits(canonicalFloat32Bits(d.m.TargetW))
	d.m.BaseH = math.Float32frombits(canonicalFloat32Bits(d.m.BaseH))
	d.m.TargetH = math.Float32frombits(canonicalFloat32Bits(d.m.TargetH))
	d.m.Glow = math.Float32frombits(canonicalFloat32Bits(d.m.Glow))
	return d
}

// Keep the animation tracks and repaint subscriptions local to the virtual row.
func mountRailTick(b ui.Element, tokens ui.Reader[*theme.Tokens], rtlReader ui.Reader[bool], dims ui.Reader[*railDimensions], read func() tickDrive) {
	initial := canonicalTickDrive(readers.UntrackValue(read))
	initM, initRest := initial.m, initial.restInk
	waveW := ui.NewAnimated(initM.BaseW, waveRest)
	waveH := ui.NewAnimated(initM.BaseH, thickRest)
	waveA := ui.NewAnimated(initM.Glow, alphaRest)
	waveHue := ui.NewAnimatedColor(initRest, inkAnim)

	lastMetrics := initM
	rowAlive := true
	ui.OnCleanup(func() { rowAlive = false })

	readers.WatchAny(func() any {
		return canonicalTickDrive(read())
	}, func(nextRaw, _ any) {
		if !rowAlive {
			return
		}
		next := nextRaw.(tickDrive)
		lastMetrics = next.m
		if next.reduced || next.paused {
			waveW.Jump(next.m.BaseW)
			waveH.Jump(next.m.BaseH)
			waveA.Jump(next.m.Glow)
			waveHue.Jump(next.restInk)
			if b.Valid() {
				b.Repaint()
			}
			return
		}
		wAnim, hAnim, aAnim := waveRest, thickRest, alphaRest
		if next.m.ActiveWave {
			wAnim, hAnim, aAnim = waveFollow, thickFollow, alphaFollow
		}
		targetW := next.m.TargetW
		if next.pressed {
			targetW *= .92
			wAnim = pressAnim
		}
		waveW.Animate(targetW, wAnim)
		waveH.Animate(next.m.TargetH, hAnim)
		waveA.Animate(next.m.Glow, aAnim)
		waveHue.Animate(next.restInk, inkAnim)
	})

	// Repaint the tick row whenever its pure-paint animation tracks or direction change.
	paintutil.RepaintOn(func() any {
		return struct {
			w   uint32
			h   uint32
			a   uint32
			hue s.Color
			rtl bool
		}{
			w:   canonicalFloat32Bits(waveW.Get()),
			h:   canonicalFloat32Bits(waveH.Get()),
			a:   canonicalFloat32Bits(waveA.Get()),
			hue: waveHue.Get(),
			rtl: rtlReader.Get(),
		}
	}, b)

	b.Draw(func(p *ui.Painter, r ui.Rect) {
		tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
		pal := makeRailPalette(tok)
		m := lastMetrics
		restInk, peakInk := pal.colors(m.RestTone, m.PeakTone)
		w := waveW.Peek()
		h := waveH.Peek()
		mix := waveA.Peek()
		base := waveHue.Peek()
		if ui.Untrack(waveHue.Settled) {
			base = restInk
		}
		base = paintutil.Color(p.Theme(), base)
		peakInk = paintutil.Color(p.Theme(), peakInk)
		ink := base.Mix(peakInk, min(1, max(0, mix)))
		var inset float32
		if d := dims.Peek(); d != nil {
			inset = d.inset
		}
		rtl := rtlReader.Peek()
		x, dy, drawW, drawH := messagenavcore.TickDrawRect(r.X, r.Y, r.W, r.H, m.BaseW, w, h, inset, rtl)
		p.Fill(ui.Rect{X: x, Y: dy, W: drawW, H: drawH}, ink, drawH/2)
	})
}

func quietTickColor(tok *theme.Tokens) s.Color {
	return tok.Border.Control
}

type railPalette struct {
	quiet       s.Color
	primary     s.Color
	neighbor    s.Color
	farNeighbor s.Color
	chapter     s.Color
	chapterNear s.Color
	chapterMid  s.Color
	chapterFar  s.Color
	chapterPeak s.Color
	pending     s.Color
}

func makeRailPalette(tok *theme.Tokens) railPalette {
	quietInk := quietTickColor(tok)
	chapterInk := tok.Action.InlineText
	return railPalette{
		quiet:       quietInk,
		primary:     tok.Text.Primary,
		neighbor:    quietInk.Mix(tok.Text.Primary, .36),
		farNeighbor: quietInk.Mix(tok.Text.Primary, .16),
		chapter:     chapterInk,
		chapterNear: quietInk.Mix(chapterInk, .88),
		chapterMid:  quietInk.Mix(chapterInk, .78),
		chapterFar:  quietInk.Mix(chapterInk, .72),
		chapterPeak: tok.Action.InlineHover,
		pending:     tok.Selection.Mark,
	}
}

func (p *railPalette) colors(rest messagenavcore.TickRestTone, peak messagenavcore.TickPeakTone) (restInk, peakInk s.Color) {
	switch rest {
	case messagenavcore.TickTonePrimary:
		restInk = p.primary
	case messagenavcore.TickToneNeighbor:
		restInk = p.neighbor
	case messagenavcore.TickToneFarNeighbor:
		restInk = p.farNeighbor
	case messagenavcore.TickToneChapter:
		restInk = p.chapter
	case messagenavcore.TickToneChapterNear:
		restInk = p.chapterNear
	case messagenavcore.TickToneChapterMid:
		restInk = p.chapterMid
	case messagenavcore.TickToneChapterFar:
		restInk = p.chapterFar
	case messagenavcore.TickTonePending:
		restInk = p.pending
	default:
		restInk = p.quiet
	}
	if peak == messagenavcore.TickPeakChapter {
		peakInk = p.chapterPeak
	} else {
		peakInk = p.primary
	}
	return restInk, peakInk
}
