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
	over      *ui.Signal[bool]
	y         *ui.Signal[float32]
	hovered   entryRowKey
	pressedBy uint64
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
func (p *railPointer) update(view *railViewport, key entryRowKey, y float32, move bool) bool {
	idx, ok := view.rows.Peek().byID[key.id]
	if !ok {
		return false
	}
	if move || !p.over.Peek() {
		pitch := view.dims.Peek().pitch
		if !move {
			y = pitch / 2
		}
		p.y.Set(float32(idx)*pitch - ui.Untrack(view.scroll.Y) + y)
	}
	p.over.Set(true)
	p.hovered = key
	return true
}

func (p *railPointer) bindRow(b ui.Element, key entryRowKey, hover func(entryRowKey, float32, bool), stepPreview func()) *ui.Signal[bool] {
	pressed := ui.NewSignal(false).OwnedWrite()
	// A virtual row can disappear without a release or cancel. Its replacement
	// can have the same entry key but owns a different press.
	owner := b.ID()
	release := func() {
		if p.pressedBy == owner {
			p.pressedBy = 0
		}
	}
	ui.OnCleanup(release)
	b.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerMove:
			hover(key, ev.Y, true)
		case ui.PointerPress:
			if ev.Button == 0 {
				p.pressedBy = owner
			}
			pressed.Set(ev.Button == 0)
		case ui.PointerRelease, ui.PointerCancel:
			if ev.Kind == ui.PointerCancel || ev.Button == 0 {
				release()
			}
			pressed.Set(false)
		}
	})
	b.OnHover(func(in bool) {
		if in {
			hover(key, 0, false)
		} else if p.hovered == key {
			p.hovered = entryRowKey{}
			stepPreview()
		}
	})
	return pressed
}

func mountRailButton(entryID string, view *railViewport, readActiveID func() string, activeDyn bool, readPendingID func() string) ui.Element {
	b := ui.ButtonBase().
		TabStop(false).
		KeepFocus().
		Label(func() string {
			_, e := view.rows.Get().lookup(entryID)
			return e.Label
		}).
		Description(func() string {
			_, e := view.rows.Get().lookup(entryID)
			return e.Meta + " · " + e.Detail
		}).
		Busy(func() bool {
			pid := readPendingID()
			return pid != "" && entryID == pid
		}).
		Style(
			s.Width(s.Fill),
			s.Dynamic(func() s.Attr {
				return s.Height(view.dims.Get().pitch)
			}),
		)

	// Bind CurrentLocation reactively when ActiveIDFunc is supplied;
	// otherwise apply statically to avoid static-effect watches.
	if activeDyn {
		ui.Watch(func() bool {
			aid := readActiveID()
			return aid != "" && entryID == aid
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
	} else if aid := ui.Untrack(readActiveID); aid != "" && entryID == aid {
		b.Current(ui.CurrentLocation)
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

func (w railWave) drive(idx int, kind Kind, id string, pressed bool) tickDrive {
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

// Keep the animation tracks and repaint subscriptions local to the virtual row.
func mountRailTick(b ui.Element, tokens ui.Reader[*theme.Tokens], rtlReader ui.Reader[bool], dims ui.Reader[railDimensions], read func() tickDrive) {
	initial := ui.Untrack(read)
	initM, initRest := initial.m, initial.restInk
	waveW := ui.NewAnimated(initM.BaseW, waveRest)
	waveH := ui.NewAnimated(initM.BaseH, thickRest)
	waveA := ui.NewAnimated(initM.Glow, alphaRest)
	waveHue := ui.NewAnimatedColor(initRest, inkAnim)

	lastMetrics := initM
	rowAlive := true
	ui.OnCleanup(func() { rowAlive = false })

	firstDrive := true
	readers.WatchSnapshot(read, func(next, _ tickDrive) {
		if !rowAlive {
			return
		}
		lastMetrics = next.m
		if firstDrive || next.reduced || next.paused {
			waveW.Jump(next.m.BaseW)
			waveH.Jump(next.m.BaseH)
			waveA.Jump(next.m.Glow)
			waveHue.Jump(next.restInk)
			if !firstDrive {
				b.Repaint()
			}
			firstDrive = false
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
	type tickPaintKey struct {
		w   uint32
		h   uint32
		a   uint32
		col s.Color
		rtl bool
	}
	firstPaint := true
	readers.WatchSnapshot(func() tickPaintKey {
		return tickPaintKey{
			w:   math.Float32bits(waveW.Get()),
			h:   math.Float32bits(waveH.Get()),
			a:   math.Float32bits(waveA.Get()),
			col: waveHue.Get(),
			rtl: rtlReader.Get(),
		}
	}, func(_, _ tickPaintKey) {
		if !rowAlive {
			return
		}
		if firstPaint {
			firstPaint = false
			return
		}
		if b.Valid() {
			b.Repaint()
		}
	})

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
		inset := dims.Peek().inset
		rtl := rtlReader.Peek()
		x, dy, drawW, drawH := messagenavcore.TickDrawRect(r.X, r.Y, r.W, r.H, m.BaseW, w, h, inset, rtl)
		p.Fill(ui.Rect{X: x, Y: dy, W: drawW, H: drawH}, ink, drawH/2)
	})
}

func quietTickColor(tok *theme.Tokens) s.Color {
	if tok.HighContrast {
		return tok.Border.Control
	}
	if tok.Traits.StrokeElevation {
		return tok.Border.Subtle.Mix(tok.Border.Control, .50)
	}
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
