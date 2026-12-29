package toggle

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	switchTrackHeight float32 = 24
	switchTrackRadius float32 = 12
	switchThumbSize   float32 = 20
	switchDragSlop    float32 = 4
)

var switchStaticRowStyle = s.Of(
	s.Direction(s.Horizontal),
	s.Align(s.Center),
	s.NoShrink(true),
)

// SwitchOptions styles a native immediate-setting switch. Label is its
// caller-localized accessible name and standalone tooltip. Text and icons are
// decoration, never the value. Nil or transparent OnColor and OffColor select
// the theme accent and inset surface, respectively; custom track colors draw
// opaque. Icons normally sit in the thumb; TrackIcon puts them beside it in the
// track. Busy blocks input and shows progress in the thumb without asserting
// success. Locked blocks input, marks the switch unavailable to assistive
// technology, removes it from Tab order, and draws the track in its disabled
// palette without showing progress or dimming surrounding row copy.
//
// Chain .Disabled(...) directly on the returned Element or an ancestor to
// disable the switch, and wrap in theme.WithReducedMotion or motion.Adopt to
// configure reduced motion.
type SwitchOptions struct {
	// Label supplies the caller-localized accessible name and standalone tooltip.
	Label prop.Text
	// OnColor returns an optional active track fill color (nil or transparent uses the theme accent in Light/Dark and Selection.ControlFill in OLED Pure Black).
	OnColor func() s.Color
	// OffColor returns an optional inactive track fill color (nil or transparent uses inset surface).
	OffColor func() s.Color
	// OnIcon returns an optional decorative SVG glyph displayed while the switch is on.
	OnIcon func() *ui.SVG
	// OffIcon returns an optional decorative SVG glyph displayed while the switch is off.
	OffIcon func() *ui.SVG
	// OnText supplies optional short decorative text rendered inside the track while on.
	OnText prop.Text
	// OffText supplies optional short decorative text rendered inside the track while off.
	OffText prop.Text
	// TrackIcon places OnIcon and OffIcon inside the track beside the thumb instead of inside the thumb.
	TrackIcon bool
	// Invalid marks the switch invalid for validation styling and assistive technology.
	Invalid prop.Bool
	// Busy blocks input and paints progress inside the thumb without asserting persistence.
	Busy prop.Bool
	// Locked blocks input and renders the disabled track palette without dimming surrounding row copy.
	Locked prop.Bool
}

type switchCore struct {
	gesture           *switchGesture
	el                ui.Element
	tokens            ui.Reader[*theme.Tokens]
	hasSignal         bool
	readOn            func() bool
	readInvalid       prop.Bool
	effectiveDisabled ui.Reader[bool]
	reduced           ui.Reader[bool]
	widthMemo         *ui.Memo[float32]
	pressedSig        *ui.Signal[bool]
	draggingSig       *ui.Signal[bool]
	dragPosSig        *ui.Signal[float32]
	trackEl           *ui.Element
	o                 SwitchOptions
}

// Switch edits caller-owned signal state through native click/Space, drag,
// focus, and switch accessibility. Pass a writable *ui.Signal[bool] to allow
// user edits, or nil for an unavailable non-focusable Off display. Observe
// changes with OnChange. OnClick is reserved for activation. Setting it
// replaces the native click and keyboard handlers while leaving drag enabled.
// A change expresses intent and does not confirm persistence. A held press
// is canceled if the bound value changes or the switch becomes unavailable.
func Switch(on *ui.Signal[bool], o SwitchOptions) ui.Element {
	core := buildSwitchCore(on, o, standaloneSwitch)
	core.el.Style(
		s.AlignSelf(s.Start),
		s.MinHeight(36),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.Dynamic(func() s.Attr { return s.Width(core.widthMemo.Get()) }),
	)
	core.el.Children(func() {
		mountSwitchFace(core, false)
	})
	return core.el
}

type switchMode uint8

const (
	standaloneSwitch switchMode = iota
	rowSwitch
)

func buildSwitchCore(on *ui.Signal[bool], o SwitchOptions, mode switchMode) *switchCore {
	c := ui.Current()
	alive := true
	standalone := mode == standaloneSwitch
	labelProp, invalidProp := o.Label, o.Invalid

	reduced := motion.Reduced()
	readOn := readers.False
	if on != nil {
		readOn = on.Get
	}

	var (
		e                 ui.Element
		elSentinel        ui.Element
		effectiveDisabled ui.Reader[bool]
		gesture           *switchGesture
	)

	isDisabledSync := func() bool {
		if on == nil {
			return true
		}
		// Flush reactive Disabled bindings before probing so host-chained
		// OnPointer handlers that disable during release take effect first.
		ui.Flush()
		return paintutil.DisabledNow(e, elSentinel)
	}

	hasInert := o.Busy != nil || o.Locked != nil
	var readInert prop.Bool
	if hasInert {
		readInert = func() bool {
			return prop.ReadBool(o.Busy) || prop.ReadBool(o.Locked)
		}
	}

	if on == nil {
		e = ui.Row().BaseStyle(switchStaticRowStyle).Role(ui.RoleSwitch).Checked(false).AccessDisabled(true)
		effectiveDisabled = choiceinput.Static(true)
	} else {
		gesture = &switchGesture{}
		unavailable := readers.Pair[bool]{
			Read: func() bool {
				return (effectiveDisabled != nil && effectiveDisabled.Get()) || prop.ReadBool(readInert)
			},
			Sample: func() bool {
				if gesture.consumeSuppressedClick() {
					return true
				}
				return readers.PeekBool(readInert) || isDisabledSync()
			},
		}
		e = choiceinput.Switch(on, unavailable)
		effectiveDisabled = paintutil.EffectiveDisabled(e)
		elSentinel = paintutil.DisabledProbe(e)
	}

	tokens := paintutil.ObserveTheme(e)
	mount.BindLabel(e, labelProp)
	if invalidProp != nil {
		e.Invalid(invalidProp)
	}
	e.DimDisabled(false).Style(s.Radius(theme.RadiusPill))

	if standalone && on != nil {
		paintutil.BindFocusRing(e, tokens, invalidProp)
	}

	// Busy and Locked accessibility, focus release, keyboard lock, and click-through shield.
	if o.Busy != nil {
		e.Busy(o.Busy)
	} else {
		e.Busy(false)
	}
	if hasInert && on != nil {
		e.AccessDisabled(readInert)
		if ui.Untrack(readInert) {
			e.TabStop(false)
		}
		const (
			enabled = iota
			inert
			inertFocused
		)
		readers.WatchInt(func() int {
			focused := e.Focused()
			if !readInert() {
				return enabled
			}
			if focused {
				return inertFocused
			}
			return inert
		}, func(state, _ int) {
			if e.Valid() {
				e.TabStop(state == enabled)
				if state == inertFocused {
					mount.Blur(e)
				}
			}
		})
	}

	e.Children(func() {
		mountInertShield(readInert)
	})

	var hoveredSig *ui.Signal[bool]
	if (standalone && labelProp != nil) || on != nil {
		hoveredSig = ui.NewSignal(false).OwnedWrite()
		paintutil.HoverLayer(e, 0, hoveredSig.Set, nil)
	}
	if standalone && labelProp != nil {
		overlay.LabelTip{
			Text:    labelProp,
			Dynamic: true,
			Blocked: func() bool { return prop.ReadBool(readInert) || labelProp() == "" },
			Style:   paintutil.LabelTipStyle(tokens),
		}.Mount(e, hoveredSig)
	}

	var onTextCache, offTextCache textmeasure.Single
	widthMemo := ui.NewMemo(func() float32 {
		tok := tokens.Get()
		_ = c.Locale()
		font := ""
		if tok.Native != nil {
			font = tok.Native.Font
		}
		width := func(cache *textmeasure.Single, text prop.Text, icon func() *ui.SVG) float32 {
			w := measureTextIn(c, cache, prop.ReadText(text), font, tok.Typography.Caption)
			if o.TrackIcon && readIconProp(icon) != nil {
				if w > 0 {
					w += 4
				}
				w += 14
			}
			return w
		}
		content := max(width(&onTextCache, o.OnText, o.OnIcon), width(&offTextCache, o.OffText, o.OffIcon))
		return max(float32(44), 36+content)
	})

	pressedSig := ui.NewSignal(false).OwnedWrite()
	draggingSig := ui.NewSignal(false).OwnedWrite()
	dragPosSig := ui.NewSignal[float32](0).OwnedWrite()
	var trackEl ui.Element

	ui.OnCleanup(func() {
		alive = false
		elSentinel = ui.Element{}
		trackEl = ui.Element{}
	})

	if on != nil {
		gesture.c = c
		gesture.e = e
		gesture.on = on
		gesture.inert = readInert
		gesture.gate = overlay.TrackAvailability(e, effectiveDisabled, nil)
		gesture.isDisabledSync = isDisabledSync
		gesture.widthMemo = widthMemo
		gesture.hoveredSig = hoveredSig
		gesture.pressedSig = pressedSig
		gesture.draggingSig = draggingSig
		gesture.dragPosSig = dragPosSig
		gesture.trackEl = &trackEl
		gesture.allowDragEverywhere = standalone
		gesture.alive = &alive
		gesture.bind()
	}

	return &switchCore{
		gesture:           gesture,
		el:                e,
		tokens:            tokens,
		hasSignal:         on != nil,
		readOn:            readOn,
		readInvalid:       invalidProp,
		effectiveDisabled: effectiveDisabled,
		reduced:           reduced,
		widthMemo:         widthMemo,
		pressedSig:        pressedSig,
		draggingSig:       draggingSig,
		dragPosSig:        dragPosSig,
		trackEl:           &trackEl,
		o:                 o,
	}
}

type switchGesturePhase uint8

const (
	gestureIdle switchGesturePhase = iota
	gestureObserved
	gesturePressed
	gestureDragging
	gestureAborted
)

// A label and its root share the same pointer press. Space can overlap
// that press, so it keeps its own snapshot of the same revisions.
type switchPress struct {
	value, available          bool
	valueGen, availabilityGen uint64
}

type switchGesture struct {
	c                   *ui.Context
	e                   ui.Element
	on                  *ui.Signal[bool]
	inert               prop.Bool
	isDisabledSync      func() bool
	widthMemo           *ui.Memo[float32]
	hoveredSig          *ui.Signal[bool]
	pressedSig          *ui.Signal[bool]
	draggingSig         *ui.Signal[bool]
	dragPosSig          *ui.Signal[float32]
	trackEl             *ui.Element
	allowDragEverywhere bool
	alive               *bool
	gate                *overlay.AvailabilityGate

	phase             switchGesturePhase
	dragEligible      bool
	selfPressEvent    bool
	suppressNextClick bool
	suppressGen       uint64

	valueGen, availabilityGen uint64
	pointer, space            switchPress

	dragStartWindowX float32
	dragStartWindowY float32
	dragStartPos     float32
	dragStartWidth   float32
	dragStartDir     ui.Direction
	pressStartBounds ui.Rect
	dragInvXX        float32
	dragInvXY        float32
	dragInvYX        float32
	dragInvYY        float32

	spaceHeld    func() bool
	spaceStarted bool
	spaceGen     uint64
}

func (g *switchGesture) bind() {
	g.spaceHeld = func() bool { return g.c.KeyDown(ui.KeySpace) }
	ui.Untrack(g.c.KeysDown)

	// Capture the bound value and its change generation at InputPointerDown,
	// before focus shifts (which can commit edits on blur) or host-chained
	// OnPointer press handlers run.
	var released bool
	dragOffset := ui.NewSignal(ui.Point{}).OwnedWrite()
	observe := func(ev ui.InputEvent) {
		if !*g.alive || ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			g.selfPressEvent = true
			g.c.Post(func() {
				if *g.alive {
					g.selfPressEvent = false
				}
			})
			g.clearSuppressedClick()
			g.pointer = g.snapshot()
			g.phase = gestureObserved
		case ui.InputPointerUp:
			released = !ev.Canceled
			// LabelledBy forwards clicks without root pointer events.
			if g.phase == gestureObserved {
				g.reset()
				if ev.Canceled || !g.validPress(g.pointer) {
					g.suppressClickOnce()
				}
			}
		}
	}
	mount.ObserveRelease(g.e, observe)

	// Track focused Space presses independently from pointer state so host value
	// or availability changes while Space is held cancel activation on release.
	const (
		unfocused = iota
		focused
		holdingSpace
	)
	readers.WatchInt(func() int {
		if !g.e.Focused() {
			return unfocused
		}
		if g.spaceHeld() {
			return holdingSpace
		}
		return focused
	}, func(now, prev int) {
		if now == unfocused || prev == unfocused {
			// Acquiring focus while Space is already held is not a press.
			g.spaceStarted = false
			return
		}
		if now == holdingSpace {
			g.spaceGen++
			g.spaceStarted = true
			g.space = g.snapshot()
			return
		}
		if prev == holdingSpace {
			gen := g.spaceGen
			g.c.Post(func() {
				if *g.alive && g.spaceGen == gen && g.spaceStarted && !ui.Untrack(g.spaceHeld) {
					g.spaceStarted = false
				}
			})
		}
	})

	// Detect cross-control capture theft (for example, pressing a middle or
	// secondary button on a sibling while dragging this switch) without touching
	// the returned root element's OnPressOutside slot.
	if pressWatch, ok := paintutil.PassiveLeaf(g.e, paintutil.CanvasStyle); ok {
		// Touch and KeepFocus drags can retain capture without focus.
		// Follow the pointer so a missing release still signals lost input.
		pressWatch.Style(s.Dynamic(func() s.Attr {
			p := dragOffset.Get()
			return s.Translate(p.X, p.Y)
		})).HitTest(func(_, _ float32, _ ui.Rect) bool { return g.phase == gestureDragging && !ui.Untrack(g.e.Focused) })
		mount.ObserveInput(pressWatch, observe)
		pressWatch.OnPressOutside(func() {
			if !*g.alive {
				return
			}
			if g.selfPressEvent {
				g.selfPressEvent = false
				return
			}
			if g.phase != gestureIdle || g.draggingSig.Peek() || g.pressedSig.Peek() {
				g.reset()
			}
		})
	}

	// Roll back visual pressed emphasis if the pointer leaves the switch without
	// dragging (for example, when a secondary button steals capture on a sibling),
	// without occupying the returned root element's single-slot OnHover handler.
	if g.hoveredSig != nil {
		ui.Watch(g.hoveredSig.Get, func(in, _ bool) {
			if !in && !g.draggingSig.Peek() && g.pressedSig.Peek() {
				g.pressedSig.Set(false)
			}
		})
	}

	// Abort active press or drag reactively if host value, inert/disabled state,
	// visibility, direction, or track width changes mid-gesture.
	type state struct {
		value, available bool
		dir              ui.Direction
		width            float32
	}
	var prev, next state
	readers.Watch(func() bool {
		a := g.gate.Get()
		next = state{
			value:     g.on.Get(),
			available: a.InView && !a.Hidden && !a.Inactive && !a.Disabled && !prop.ReadBool(g.inert),
			dir:       mount.Direction(g.c, g.e),
			width:     g.widthMemo.Get(),
		}
		return prev == next
	}, func() {
		if next.value != prev.value {
			g.valueGen++
		}
		if next.available != prev.available {
			g.availabilityGen++
		}
		prev = next
		if g.phase == gesturePressed || g.phase == gestureDragging {
			if !next.available || next.value != g.pointer.value || next.dir != g.dragStartDir || next.width != g.dragStartWidth {
				g.abort()
			}
		}
	})

	g.e.OnKey(func(ev ui.KeyEvent) bool {
		if readers.PeekBool(g.inert) {
			return ev.Mods == 0 && (ev.Key == ui.KeySpace || ev.Key == ui.KeyEnter)
		}
		if g.phase == gestureIdle && ev.Mods == 0 && (ev.Key == ui.KeySpace || ev.Key == ui.KeyEnter) {
			g.clearSuppressedClick()
		}
		return false
	})

	var rejectRelease func() bool
	g.e.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			released = false
			g.onPointerPress(ev)
		case ui.PointerMove:
			g.onPointerMove(ev)
			if g.phase == gestureDragging && !ui.Untrack(g.e.Focused) {
				r := g.e.LayoutBounds()
				dragOffset.Set(ui.Point{X: ev.X - r.W/2, Y: ev.Y - r.H/2})
			}
		case ui.PointerRelease:
			rejected := ev.Button == 0 && rejectRelease()
			g.onPointerRelease(ev, rejected || (!released && !ui.Untrack(g.e.Focused)))
		case ui.PointerCancel:
			g.onPointerCancel()
		}
	})
	// Pointer handlers run newest first. Validate capture before committing a drag.
	rejectRelease = mount.GuardSelfRelease(g.e)
}

func (g *switchGesture) snapshot() switchPress {
	return switchPress{
		value:           g.on.Peek(),
		valueGen:        g.valueGen,
		availabilityGen: g.availabilityGen,
		available:       g.gate.Peek().CanAct() && !readers.PeekBool(g.inert),
	}
}

func (g *switchGesture) validPress(p switchPress) bool {
	return p.available && !g.isDisabledSync() && p == g.snapshot()
}

func (g *switchGesture) visibleForDrag() bool {
	lb := g.e.LayoutBounds()
	return lb.W > 0 && lb.H > 0
}

func (g *switchGesture) trackBounds() ui.Rect {
	if g.trackEl.Valid() {
		if b := g.trackEl.Bounds(); b.W > 0 && b.H > 0 {
			return b
		}
	}
	return g.e.Bounds()
}

func (g *switchGesture) layoutChanged() bool {
	if g.widthMemo.Peek() != g.dragStartWidth {
		return true
	}
	if mount.PeekDirection(g.c, g.e) != g.dragStartDir {
		return true
	}
	return rectShifted(g.pressStartBounds, g.trackBounds())
}

func rectShifted(a, b ui.Rect) bool {
	const eps float32 = 0.5
	return abs32(a.X-b.X) > eps || abs32(a.Y-b.Y) > eps || abs32(a.W-b.W) > eps || abs32(a.H-b.H) > eps
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func (g *switchGesture) pointerNearTrack(wx, wy float32) bool {
	if !g.trackEl.Valid() {
		return false
	}
	lb := g.trackEl.LayoutBounds()
	if lb.W <= 0 || lb.H <= 0 {
		return false
	}
	lx, ly, ok := g.trackEl.WindowToLocal(wx, wy)
	if !ok {
		return false
	}
	const apronX, apronY float32 = 6, 8
	return lx >= -apronX && lx <= lb.W+apronX && ly >= -apronY && ly <= lb.H+apronY
}

func (g *switchGesture) clearVisualPress() {
	if g.draggingSig.Peek() {
		g.draggingSig.Set(false)
	}
	if g.pressedSig.Peek() {
		g.pressedSig.Set(false)
	}
}

func (g *switchGesture) abort() {
	if g.phase == gesturePressed || g.phase == gestureDragging {
		g.phase = gestureAborted
	}
	g.dragEligible = false
	g.clearVisualPress()
}

func (g *switchGesture) reset() {
	g.phase = gestureIdle
	g.dragEligible = false
	g.clearVisualPress()
}

func (g *switchGesture) clearSuppressedClick() {
	g.suppressGen++
	g.suppressNextClick = false
}

func (g *switchGesture) suppressClickOnce() {
	g.suppressGen++
	gen := g.suppressGen
	g.suppressNextClick = true
	g.c.Post(func() {
		if *g.alive && g.suppressGen == gen {
			g.suppressNextClick = false
		}
	})
}

func sampleLocalBasis(el ui.Element, wx, wy float32) (xx, xy, yx, yy float32, ok bool) {
	const step float32 = 16
	lx0, ly0, ok0 := el.WindowToLocal(wx, wy)
	lxX, lyX, okX := el.WindowToLocal(wx+step, wy)
	lxY, lyY, okY := el.WindowToLocal(wx, wy+step)
	if !ok0 || !okX || !okY {
		return 0, 0, 0, 0, false
	}
	return (lxX - lx0) / step, (lxY - lx0) / step, (lyX - ly0) / step, (lyY - ly0) / step, true
}

func (g *switchGesture) basisChanged(wx, wy float32) bool {
	xx, xy, yx, yy, ok := sampleLocalBasis(g.e, wx, wy)
	if !ok {
		return true
	}
	const eps float32 = 1e-3
	return abs32(xx-g.dragInvXX) > eps ||
		abs32(xy-g.dragInvXY) > eps ||
		abs32(yx-g.dragInvYX) > eps ||
		abs32(yy-g.dragInvYY) > eps
}

func (g *switchGesture) consumeSuppressedClick() bool {
	if g.spaceStarted && g.spaceHeld != nil && !ui.Untrack(g.spaceHeld) {
		aborted := !g.validPress(g.space)
		g.spaceStarted = false
		if g.phase == gestureIdle {
			g.clearSuppressedClick()
		}
		return aborted
	}
	if !g.suppressNextClick {
		return false
	}
	g.suppressNextClick = false
	return true
}

func (g *switchGesture) onPointerPress(ev ui.PointerEvent) {
	if ev.Button != 0 {
		g.reset()
		return
	}
	if g.phase != gestureObserved {
		g.clearSuppressedClick()
		g.pointer = g.snapshot()
	}
	if !g.validPress(g.pointer) {
		g.phase = gestureAborted
		g.clearVisualPress()
		return
	}

	g.phase = gesturePressed
	g.dragStartWindowX = ev.Window.X
	g.dragStartWindowY = ev.Window.Y
	g.dragStartWidth = g.widthMemo.Peek()
	g.dragStartDir = mount.PeekDirection(g.c, g.e)
	g.pressStartBounds = g.trackBounds()
	xx, xy, yx, yy, ok := sampleLocalBasis(g.e, ev.Window.X, ev.Window.Y)
	g.dragInvXX, g.dragInvXY, g.dragInvYX, g.dragInvYY = xx, xy, yx, yy
	g.pressedSig.Set(true)

	if ok && g.visibleForDrag() && (g.allowDragEverywhere || g.pointerNearTrack(ev.Window.X, ev.Window.Y)) {
		g.dragEligible = true
		if g.pointer.value {
			g.dragStartPos = 1
		} else {
			g.dragStartPos = 0
		}
		g.dragPosSig.Set(g.dragStartPos)
	} else {
		g.dragEligible = false
	}
}

func (g *switchGesture) onPointerMove(ev ui.PointerEvent) {
	g.selfPressEvent = false
	if g.phase != gesturePressed && g.phase != gestureDragging {
		return
	}
	if !g.validPress(g.pointer) || g.layoutChanged() || (g.dragEligible && !g.visibleForDrag()) {
		g.abort()
		return
	}
	if !g.dragEligible {
		return
	}
	localDX := g.dragInvXX*(ev.Window.X-g.dragStartWindowX) + g.dragInvXY*(ev.Window.Y-g.dragStartWindowY)
	if g.phase != gestureDragging {
		if localDX < switchDragSlop && localDX > -switchDragSlop {
			return
		}
		g.phase = gestureDragging
		g.draggingSig.Set(true)
	}
	travel := max(float32(1), g.dragStartWidth-switchThumbSize-4)
	dir := float32(1)
	if g.dragStartDir == ui.RightToLeft {
		dir = -1
	}
	p := g.dragStartPos + dir*localDX/travel
	g.dragPosSig.Set(max(float32(0), min(float32(1), p)))
}

func (g *switchGesture) onPointerRelease(ev ui.PointerEvent, rejected bool) {
	g.selfPressEvent = false
	if ev.Button != 0 {
		return
	}
	prevPhase := g.phase
	press := g.pointer
	finalDragPos := g.dragPosSig.Peek()
	activePress := prevPhase == gesturePressed || prevPhase == gestureDragging
	layoutMoved := activePress && (g.layoutChanged() || g.basisChanged(ev.Window.X, ev.Window.Y))

	g.reset()

	if rejected || !activePress || layoutMoved || !g.validPress(press) {
		g.suppressClickOnce()
		return
	}

	if prevPhase == gestureDragging {
		g.suppressClickOnce()
		wantOn := finalDragPos >= 0.5
		if g.visibleForDrag() && wantOn != press.value {
			g.on.Set(wantOn)
			g.e.SetChanged()
		}
	}
}

func (g *switchGesture) onPointerCancel() {
	g.reset()
	g.clearSuppressedClick()
}
