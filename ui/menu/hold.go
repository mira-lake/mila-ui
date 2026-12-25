package menu

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func holdPalette(tok *theme.Tokens) menucore.HoldPalette {
	return menucore.HoldPalette{
		EntryVisualPalette:         entryVisualPalette(tok),
		StatusDangerSurfacePressed: toRGBA8(tok.Status.Danger.SurfacePressed),
		FocusRing:                  toRGBA8(tok.Focus.Ring),
		ActionInlineHover:          toRGBA8(tok.Action.InlineHover),
		BorderHairline:             toRGBA8(tok.Border.Hairline),
		SelectionSurfacePressed:    toRGBA8(tok.Selection.SurfacePressed),
		StatusInfoFill:             toRGBA8(tok.Status.Info.Fill),
		StatusDangerFill:           toRGBA8(tok.Status.Danger.Fill),
	}
}

type holdItemSpec struct {
	duration  time.Duration
	danger    bool
	disabled  bool
	reason    string
	highlight *MenuHighlight
}

type menuHoldEnv struct {
	active    bool
	duration  time.Duration
	disabled  bool
	hidden    bool
	inView    bool
	spaceDown bool
	enterDown bool
}

type menuHoldBinding struct {
	start       time.Time
	startRev    *ui.Signal[uint64]
	c           *ui.Context
	item        ui.Element
	panel       ui.Element
	activeFn    func() bool
	durationFn  func() time.Duration
	disabledSrc ui.Reader[bool]
	inViewSrc   ui.Reader[bool]
	hiddenSrc   ui.Reader[bool]
	anchorAvail func() bool
	onConfirm   func()
	duration    time.Duration
	key         ui.Key
	pointer     bool
	pointerDown bool
	blocked     bool
	interrupted bool
	effDis      ui.Reader[bool]
	syncProbe   ui.Element
	unmounted   bool
	seenInView  bool
	env         menuHoldEnv
	cancelTimer func()
	attempt     uint64
}

func (h *menuHoldBinding) readStart() time.Time {
	_ = h.startRev.Get()
	return h.start
}

func (h *menuHoldBinding) setStart(at time.Time) {
	if h.start == at {
		return
	}
	h.start = at
	h.startRev.Set(h.startRev.Peek() + 1)
}

func (h *menuHoldBinding) stopTimer() {
	if h.cancelTimer != nil {
		h.cancelTimer()
		h.cancelTimer = nil
	}
}

func (h *menuHoldBinding) cancelHold() {
	h.attempt++
	h.stopTimer()
	h.duration = 0
	if !h.start.IsZero() {
		h.setStart(time.Time{})
	}
}

func (h *menuHoldBinding) interrupt() {
	h.cancelHold()
	h.blocked = true
	h.interrupted = true
	h.rearmIfReleased()
}

// cancelForCompetingPress aborts an in-flight pointer or keyboard hold when a
// competing pointer press (such as a secondary/middle button press on a sibling
// or outside the panel) steals capture or interrupts the gesture, resetting
// pointerDown so subsequent full Enter/Space holds remain usable.
func (h *menuHoldBinding) cancelForCompetingPress() {
	if h.unmounted {
		return
	}
	wasPointer := h.pointerDown || h.pointer
	wasActive := !h.start.IsZero()
	h.pointerDown = false
	if !wasActive && !wasPointer {
		return
	}
	h.cancelHold()
	if !h.pointer && h.key != ui.KeyUnknown {
		// Keyboard hold interrupted by a competing pointer press: keep blocked
		// until the held key is released, then rearm automatically.
		h.blocked = true
		h.interrupted = true
		h.rearmIfReleased()
		return
	}
	h.pointer = false
	h.key = ui.KeyUnknown
	h.blocked = false
	h.interrupted = false
}

func (h *menuHoldBinding) rearmIfReleased() {
	if !h.blocked {
		return
	}
	keyHeld := h.key != ui.KeyUnknown && ((h.key == ui.KeySpace && h.env.spaceDown) || (h.key == ui.KeyEnter && h.env.enterDown))
	if !h.pointerDown && !keyHeld {
		h.blocked = h.interrupted && (h.env.spaceDown || h.env.enterDown)
		if !h.blocked {
			h.interrupted = false
			h.key = ui.KeyUnknown
		}
	}
}

func (h *menuHoldBinding) isDisabledNow() bool {
	if h.disabledSrc != nil && h.disabledSrc.Peek() {
		return true
	}
	if h.syncProbe.Valid() && h.item.Valid() {
		return paintutil.DisabledNow(h.item, h.syncProbe)
	}
	if h.effDis != nil {
		return h.effDis.Peek()
	}
	return false
}

func (h *menuHoldBinding) isActiveNow() bool {
	if h.activeFn != nil {
		return h.activeFn()
	}
	return h.panel.Focused()
}

func (h *menuHoldBinding) isAnchorAvailNow() bool {
	return h.anchorAvail == nil || h.anchorAvail()
}

func (h *menuHoldBinding) readDurationNow() time.Duration {
	if h.durationFn != nil {
		return h.durationFn()
	}
	return 0
}

func (h *menuHoldBinding) currentDuration() time.Duration {
	if h.start.IsZero() {
		return 0
	}
	return h.duration
}

func (h *menuHoldBinding) begin(at time.Time, dur time.Duration, key ui.Key) {
	if dur <= 0 || h.unmounted {
		return
	}
	h.stopTimer()
	h.attempt++
	myAttempt := h.attempt
	h.duration = dur
	h.key = key
	h.pointer = key == ui.KeyUnknown
	h.interrupted = false
	h.setStart(at)
	h.cancelTimer = h.c.After(dur, func() {
		h.cancelTimer = nil
		if h.unmounted || myAttempt != h.attempt || h.start.IsZero() {
			return
		}
		if h.isDisabledNow() || !h.isActiveNow() || !h.isAnchorAvailNow() || h.hiddenSrc.Peek() || (h.seenInView && !h.inViewSrc.Peek()) || h.readDurationNow() != dur {
			h.interrupt()
			return
		}
		h.duration = 0
		h.setStart(time.Time{})
		h.blocked = true
		h.interrupted = false
		h.rearmIfReleased()
		if h.onConfirm != nil {
			h.onConfirm()
		}
	})
}

type menuHoldPanelHub struct {
	entries []*menuHoldBinding
}

func (hub *menuHoldPanelHub) add(h *menuHoldBinding) {
	hub.entries = append(hub.entries, h)
}

func (hub *menuHoldPanelHub) remove(h *menuHoldBinding) {
	n := 0
	for _, e := range hub.entries {
		if e != h {
			hub.entries[n] = e
			n++
		}
	}
	clear(hub.entries[n:])
	hub.entries = hub.entries[:n]
}

func (hub *menuHoldPanelHub) onPressOutside() {
	for _, h := range hub.entries {
		if !h.unmounted {
			h.cancelForCompetingPress()
		}
	}
}

func (hub *menuHoldPanelHub) onKey(ev ui.KeyEvent) bool {
	if len(hub.entries) == 0 {
		return false
	}
	if ev.Mods != 0 || (ev.Key != ui.KeySpace && ev.Key != ui.KeyEnter) {
		return false
	}
	for _, h := range hub.entries {
		if h.unmounted || !h.isActiveNow() {
			continue
		}
		if h.isDisabledNow() || !h.isAnchorAvailNow() || h.hiddenSrc.Peek() || (h.seenInView && !h.inViewSrc.Peek()) {
			return true
		}
		if ev.Repeat {
			return true
		}
		if !h.blocked && h.start.IsZero() {
			if dur := h.readDurationNow(); dur > 0 {
				h.begin(h.c.Now(), dur, ev.Key)
			}
		}
		return true
	}
	return false
}

func (hub *menuHoldPanelHub) onObserve(ev ui.InputEvent) {
	if len(hub.entries) == 0 {
		return
	}
	switch ev.Kind {
	case ui.InputPointerDown:
		// ObserveInput fires in the capture phase before OnPointer on the newly
		// pressed element. Any competing pointer press (secondary/middle button
		// anywhere in the panel, or a fresh primary press while another hold was
		// active or had lost capture) cancels the prior attempt and resets
		// pointerDown so capture steals can never leave a dangling timer or
		// permanently block keyboard confirmation.
		for _, h := range hub.entries {
			if h.unmounted {
				continue
			}
			if ev.Button != 0 || h.pointerDown || !h.start.IsZero() {
				h.cancelForCompetingPress()
			}
		}
	case ui.InputKeyUp:
		for _, h := range hub.entries {
			if h.unmounted {
				continue
			}
			if !h.pointer && h.key != ui.KeyUnknown && ev.Key == h.key {
				h.cancelHold()
				h.rearmIfReleased()
			}
		}
	}
}

// bindHoldMenuItem attaches continuous hold-to-confirm input, damped retract
// tracking, and pure-paint progress washes onto a native menu item without
// clobbering the item's Draw slot or scheduling idle frames.
func bindHoldMenuItem(
	c *ui.Context,
	item, panel ui.Element,
	hub *menuHoldPanelHub,
	spec ui.Reader[*holdItemSpec],
	pressed ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
	reduced ui.Reader[bool],
	anchorAvail func() bool,
	onConfirm func(),
) {
	item.KeepOpen()

	item.Description(func() string {
		sp := spec.Get()
		hint := i18n.TextFor(i18n.ResolveLocaleIn(c), "holdHint", map[string]any{"seconds": sp.duration.Seconds()})
		if sp.reason != "" {
			return sp.reason + "\n" + hint
		}
		return hint
	})

	disabledReader := readers.Func[bool](func() bool { return spec.Get().disabled })
	winActive := c.WindowActive()
	winHidden := c.WindowHidden()
	inView := item.InView(ui.InViewOptions{})
	pace := motion.PaceOf(motion.CadenceInteractive)

	var retract hold.RetractTracker
	var capturedPressed bool
	var firedSinceStart bool
	var paintLayer ui.Element

	item.Children(func() {
		paintLayer = ui.Box().
			Style(paintutil.CanvasStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})

	startRev := ui.NewSignal[uint64](0).OwnedWrite()
	binding := &menuHoldBinding{
		startRev: startRev,
		c:        c,
		item:     item,
		panel:    panel,
		activeFn: func() bool {
			return item.Focused() && panel.FocusWithin() && winActive.Get()
		},
		durationFn: func() time.Duration {
			return spec.Get().duration
		},
		disabledSrc: disabledReader,
		inViewSrc:   inView,
		hiddenSrc:   winHidden,
		anchorAvail: anchorAvail,
		onConfirm: func() {
			firedSinceStart = true
			retract.Clear()
			if paintLayer.Valid() {
				paintLayer.Repaint()
			}
			if onConfirm != nil {
				onConfirm()
			}
		},
	}

	ui.OnCleanup(func() {
		binding.unmounted = true
		binding.cancelHold()
		if hub != nil {
			hub.remove(binding)
		}
		binding.c = nil
		binding.item = ui.Element{}
		binding.panel = ui.Element{}
		binding.syncProbe = ui.Element{}
		binding.onConfirm = nil
		binding.anchorAvail = nil
	})
	binding.effDis = paintutil.EffectiveDisabled(item)
	binding.syncProbe = paintutil.DisabledProbe(item)

	var nextEnv, prevEnv menuHoldEnv
	haveEnv := false
	readers.Watch(func() bool {
		keys := c.KeysDown()
		var spaceDown, enterDown bool
		for _, k := range keys {
			if k == ui.KeySpace {
				spaceDown = true
			} else if k == ui.KeyEnter {
				enterDown = true
			}
		}
		nextEnv = menuHoldEnv{
			active:    binding.activeFn(),
			duration:  binding.durationFn(),
			disabled:  disabledReader.Get() || binding.effDis.Get(),
			hidden:    winHidden.Get(),
			inView:    inView.Get(),
			spaceDown: spaceDown,
			enterDown: enterDown,
		}
		return haveEnv && nextEnv == prevEnv
	}, func() {
		next := nextEnv
		prevEnv = nextEnv
		haveEnv = true
		binding.env = next
		if next.inView {
			binding.seenInView = true
		}
		if !binding.start.IsZero() {
			keyHeld := binding.key != ui.KeyUnknown && ((binding.key == ui.KeySpace && next.spaceDown) || (binding.key == ui.KeyEnter && next.enterDown))
			if !binding.pointer && !keyHeld {
				binding.cancelHold()
				binding.rearmIfReleased()
				return
			}
			if next.disabled || binding.isDisabledNow() || !binding.isAnchorAvailNow() || (binding.seenInView && !next.inView) || !next.active || next.hidden || next.duration <= 0 || next.duration != binding.duration {
				binding.interrupt()
				return
			}
			return
		}
		binding.rearmIfReleased()
	})

	if hub != nil {
		hub.add(binding)
	}

	item.OnPointer(func(ev ui.PointerEvent) {
		if binding.unmounted {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				binding.cancelForCompetingPress()
				return
			}
			binding.pointerDown = true
			if !binding.isDisabledNow() && !ui.Untrack(item.Focused) {
				item.Focus()
			}
			if !binding.blocked && !binding.isDisabledNow() && binding.isActiveNow() && binding.isAnchorAvailNow() && binding.start.IsZero() && !winHidden.Peek() && (!binding.seenInView || inView.Peek()) {
				if dur := binding.readDurationNow(); dur > 0 {
					binding.begin(c.Now(), dur, ui.KeyUnknown)
				}
			}
		case ui.PointerMove:
			if binding.pointerDown && binding.pointer && !binding.start.IsZero() {
				if r := item.LayoutBounds(); r.W > 0 && r.H > 0 && (ev.X < 0 || ev.Y < 0 || ev.X > r.W || ev.Y > r.H) {
					binding.interrupt()
				}
			}
		case ui.PointerRelease, ui.PointerCancel:
			if ev.Kind == ui.PointerCancel || ev.Button == 0 {
				binding.pointerDown = false
				if binding.pointer && !binding.start.IsZero() {
					binding.cancelHold()
				}
				binding.rearmIfReleased()
			}
		}
	})

	type holdWatchState struct {
		start    time.Time
		reduced  bool
		disabled bool
		inView   bool
		hidden   bool
		active   bool
		pressed  bool
	}

	var nextHold, prevHold holdWatchState
	haveHoldSnap := false
	readers.Watch(func() bool {
		nextHold = holdWatchState{
			start:    binding.readStart(),
			reduced:  reduced.Get(),
			disabled: disabledReader.Get(),
			inView:   inView.Get(),
			hidden:   winHidden.Get(),
			active:   winActive.Get(),
			pressed:  pressed.Get(),
		}
		return haveHoldSnap && nextHold == prevHold
	}, func() {
		next := nextHold
		prevHold = nextHold
		haveHoldSnap = true
		if !next.start.IsZero() {
			firedSinceStart = false
			retract.TrackActive(next.start, binding.currentDuration())
			capturedPressed = next.pressed && !next.disabled
		} else {
			allow := !next.reduced && !next.disabled && next.inView && !next.hidden && next.active
			retract.Sync(c.Now(), allow, firedSinceStart, hold.DefaultRetractBase, hold.DefaultRetractExtra)
			firedSinceStart = false
		}
		if paintLayer.Valid() {
			paintLayer.Repaint()
		}
	})

	readers.WatchUint64(func() uint64 {
		return paintutil.TokenStamp(tokens.Get())
	}, func(_, _ uint64) {
		if paintLayer.Valid() {
			if !binding.start.IsZero() {
				paintLayer.Repaint()
			} else if rs, _, _ := retract.RetractTiming(); !rs.IsZero() {
				paintLayer.Repaint()
			}
		}
	})

	paintLayer.Draw(func(p *ui.Painter, bounds ui.Rect) {
		if bounds.W <= 0 || bounds.H <= 0 {
			return
		}
		start := binding.start
		dur := binding.currentDuration()
		sp := spec.Peek()
		if p.Disabled() || sp.disabled || winHidden.Peek() || !winActive.Peek() {
			retract.Clear()
			return
		}
		isReduced := reduced.Peek() || p.ReduceMotion()
		if start.IsZero() {
			rs, rd, rf := retract.RetractTiming()
			if rs.IsZero() || rd <= 0 || isReduced {
				retract.Clear()
				return
			}
			t := min(max(float32(p.Now().Sub(rs))/float32(rd), 0), 1)
			if t >= 1 {
				retract.Clear()
				return
			}
			tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
			colors := resolveHoldPaintColors(p.Theme(), tok, sp, capturedPressed)
			fraction, fillFade, edgeFade := hold.RetractSample(rf, t)
			hold.PaintFill(
				p, bounds, tok.Radius.Control, fraction,
				theme.ScaleAlpha(fromRGBA8(colors.Fill), fillFade),
				theme.ScaleAlpha(fromRGBA8(colors.Edge), edgeFade),
				theme.ScaleAlpha(fromRGBA8(colors.EdgeBack), edgeFade),
				true,
				true,
			)
			motion.RequestFrame(p, pace.Peek())
			return
		}
		if dur <= 0 {
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		colors := resolveHoldPaintColors(p.Theme(), tok, sp, capturedPressed)
		fraction := min(max(float32(p.Now().Sub(start))/float32(dur), 0), 1)
		hold.PaintFill(p, bounds, tok.Radius.Control, fraction, fromRGBA8(colors.Fill), fromRGBA8(colors.Edge), fromRGBA8(colors.EdgeBack), fraction < 1, !isReduced)
		if fraction < 1 {
			motion.RequestFrame(p, pace.Peek())
		}
	})
}

func resolveHoldPaintColors(pt *ui.Theme, tok *theme.Tokens, sp *holdItemSpec, pressed bool) menucore.HoldColors {
	hSpec := menucore.HoldColorSpec{
		Danger:  sp.danger,
		Pressed: pressed,
	}
	if sp.highlight != nil {
		hSpec.HasHighlight = true
		hSpec.HighlightBg = toRGBA8(resolveColorWithTheme(pt, tok, sp.highlight.Background))
		hSpec.HighlightText = toRGBA8(resolveColorWithTheme(pt, tok, sp.highlight.Text))
	}
	pal := holdPalette(tok)
	return menucore.ResolveHoldColors(
		&pal,
		hSpec,
		func(seed colorcore.RGBA8) colorcore.RGBA8 {
			return toRGBA8(tok.ToneFromSeed(fromRGBA8(seed)).FillPressed)
		},
	)
}
