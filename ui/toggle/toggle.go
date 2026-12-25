package toggle

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceinput"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
// OnChange; do not invert the signal again in OnClick. An immediate value
// change is an intent, not a receipt of persistence.
func Switch(on *ui.Signal[bool], o SwitchOptions) ui.Element {
	core := buildSwitchCore(on, o, true, true, nil, nil)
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

func buildSwitchCore(
	on *ui.Signal[bool],
	o SwitchOptions,
	allowDragEverywhere bool,
	withTooltip bool,
	overrideLabel prop.Text,
	overrideInvalid prop.Bool,
) *switchCore {
	c := ui.Current()
	alive := true

	labelProp := o.Label
	if overrideLabel != nil {
		labelProp = overrideLabel
	}
	invalidProp := o.Invalid
	if overrideInvalid != nil {
		invalidProp = overrideInvalid
	}

	reduced := motion.Reduced()
	readOn := readers.False
	if on != nil {
		readOn = on.Get
	}

	var (
		e                 ui.Element
		elSentinel        ui.Element
		effectiveDisabled ui.Reader[bool]
		handledByDrag     bool
		releaseBlocked    bool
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
		unavailable := readers.Pair[bool]{
			Read: func() bool {
				return (effectiveDisabled != nil && effectiveDisabled.Get()) || prop.ReadBool(readInert)
			},
			Sample: func() bool {
				if handledByDrag {
					handledByDrag = false
					return true
				}
				if releaseBlocked {
					releaseBlocked = false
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

	if on != nil {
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
		hidden := c.WindowHidden()
		readers.WatchBool(func() bool {
			_ = hidden.Get()
			return readInert()
		}, func(inert, _ bool) {
			if !e.Valid() {
				return
			}
			e.TabStop(!inert)
			if inert {
				mount.Blur(e)
			}
		})
		ui.Watch(e.Focused, func(in, _ bool) {
			if in && e.Valid() && readers.PeekBool(readInert) {
				mount.Blur(e)
			}
		})
	}

	e.Children(func() {
		mountInertShield(readInert)
	})

	var hoveredSig *ui.Signal[bool]
	if (withTooltip && labelProp != nil) || on != nil {
		hoveredSig = ui.NewSignal(false).OwnedWrite()
		paintutil.HoverLayer(e, 0, hoveredSig.Set, nil)
	}
	if withTooltip && labelProp != nil {
		overlay.LabelTip{
			Text:    labelProp,
			Dynamic: true,
			Blocked: func() bool { return prop.ReadBool(readInert) || labelProp() == "" },
			Style:   paintutil.LabelTipStyle(tokens),
		}.Mount(e, hoveredSig)
	}

	widthMemo := ui.NewMemo(func() float32 {
		tok := tokens.Get()
		_ = c.Locale()
		font := ""
		if tok.Native != nil {
			font = tok.Native.Font
		}
		return switchWidth(
			c,
			font,
			tok.Typography.Caption,
			prop.ReadText(o.OnText),
			prop.ReadText(o.OffText),
			o.TrackIcon,
			readIconProp(o.OnIcon),
			readIconProp(o.OffIcon),
		)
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
		bindSwitchGesture(
			c,
			e,
			on,
			readInert,
			effectiveDisabled,
			isDisabledSync,
			widthMemo,
			hoveredSig,
			pressedSig,
			draggingSig,
			dragPosSig,
			&trackEl,
			allowDragEverywhere,
			&alive,
			&handledByDrag,
			&releaseBlocked,
		)
	}

	return &switchCore{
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

var switchPressWatchStyle = s.Of(
	s.Position(s.Absolute),
	s.Size(0),
)

func bindSwitchGesture(
	c *ui.Context,
	e ui.Element,
	on *ui.Signal[bool],
	busyProp prop.Bool,
	effectiveDisabled ui.Reader[bool],
	isDisabledSync func() bool,
	widthMemo *ui.Memo[float32],
	hoveredSig *ui.Signal[bool],
	pressedSig *ui.Signal[bool],
	draggingSig *ui.Signal[bool],
	dragPosSig *ui.Signal[float32],
	trackEl *ui.Element,
	allowDragEverywhere bool,
	alive *bool,
	handledByDrag *bool,
	releaseBlocked *bool,
) {
	inView := e.InView(ui.InViewOptions{})
	hidden := c.WindowHidden()
	active := c.WindowActive()
	visibleForDrag := func() bool {
		if hidden.Peek() || !active.Peek() || !inView.Peek() {
			return false
		}
		lb := e.LayoutBounds()
		return lb.W > 0 && lb.H > 0
	}

	var (
		primaryDown     bool
		dragEligible    bool
		dragCanceled    bool
		gestureAborted  bool
		selfPressEvent  bool
		dragStartLocalX float32
		dragStartPos    float32
		pressStartVal   bool
	)

	abortDrag := func() {
		if primaryDown {
			gestureAborted = true
		}
		dragEligible = false
		dragCanceled = true
		if draggingSig.Peek() {
			draggingSig.Set(false)
		}
	}

	// Detect cross-control capture theft (for example, pressing a middle or
	// secondary button on a sibling while dragging this switch) without touching
	// the returned root element's OnPressOutside slot.
	if pressWatch, ok := paintutil.PassiveLeaf(e, switchPressWatchStyle); ok {
		pressWatch.OnPressOutside(func() {
			if !*alive {
				return
			}
			if selfPressEvent {
				selfPressEvent = false
				return
			}
			if primaryDown || draggingSig.Peek() || pressedSig.Peek() {
				primaryDown = false
				dragEligible = false
				dragCanceled = true
				gestureAborted = false
				if draggingSig.Peek() {
					draggingSig.Set(false)
				}
				if pressedSig.Peek() {
					pressedSig.Set(false)
				}
			}
		})
	}

	// Roll back visual pressed emphasis if the pointer leaves the switch without
	// dragging (for example, when a secondary button steals capture on a sibling),
	// without occupying the returned root element's single-slot OnHover handler.
	if hoveredSig != nil {
		ui.Watch(hoveredSig.Get, func(in, _ bool) {
			if !in && !draggingSig.Peek() && pressedSig.Peek() {
				pressedSig.Set(false)
			}
		})
	}

	// Abort active drag or press reactively if host value, disabled, busy, or
	// visibility changes mid-gesture.
	readers.WatchInt(func() int {
		bits := 0
		if on.Get() {
			bits |= 1 << 0
		}
		if prop.ReadBool(busyProp) {
			bits |= 1 << 1
		}
		if effectiveDisabled.Get() {
			bits |= 1 << 2
		}
		if hidden.Get() {
			bits |= 1 << 3
		}
		if active.Get() {
			bits |= 1 << 4
		}
		if inView.Get() {
			bits |= 1 << 5
		}
		return bits
	}, func(next, _ int) {
		if !primaryDown {
			return
		}
		val := next&(1<<0) != 0
		busy := next&(1<<1) != 0
		dis := next&(1<<2) != 0
		hid := next&(1<<3) != 0
		act := next&(1<<4) != 0
		iv := next&(1<<5) != 0
		if busy || dis || hid || !act || !iv || val != pressStartVal {
			abortDrag()
		}
	})

	pointerNearTrack := func(wx, wy float32) bool {
		if !trackEl.Valid() {
			return false
		}
		lb := trackEl.LayoutBounds()
		if lb.W <= 0 || lb.H <= 0 {
			return false
		}
		lx, ly, ok := trackEl.WindowToLocal(wx, wy)
		if !ok {
			return false
		}
		const apronX, apronY float32 = 6, 8
		return lx >= -apronX && lx <= lb.W+apronX && ly >= -apronY && ly <= lb.H+apronY
	}

	e.OnKey(func(ev ui.KeyEvent) bool {
		if readers.PeekBool(busyProp) {
			return ev.Mods == 0 && (ev.Key == ui.KeySpace || ev.Key == ui.KeyEnter)
		}
		*releaseBlocked = false
		*handledByDrag = false
		gestureAborted = false
		return false
	})

	e.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			selfPressEvent = true
			c.Post(func() {
				if *alive {
					selfPressEvent = false
				}
			})
			if ev.Button != 0 {
				primaryDown = false
				gestureAborted = false
				dragEligible = false
				dragCanceled = true
				if draggingSig.Peek() {
					draggingSig.Set(false)
				}
				pressedSig.Set(false)
				return
			}
			*releaseBlocked = false
			*handledByDrag = false
			gestureAborted = false
			if readers.PeekBool(busyProp) || isDisabledSync() {
				primaryDown = false
				dragEligible = false
				dragCanceled = true
				if draggingSig.Peek() {
					draggingSig.Set(false)
				}
				pressedSig.Set(false)
				return
			}
			primaryDown = true
			pressStartVal = on.Peek()
			pressedSig.Set(true)

			lx, _, ok := e.WindowToLocal(ev.Window.X, ev.Window.Y)
			if ok && visibleForDrag() && (allowDragEverywhere || pointerNearTrack(ev.Window.X, ev.Window.Y)) {
				dragEligible = true
				dragCanceled = false
				dragStartLocalX = lx
				if pressStartVal {
					dragStartPos = 1
				} else {
					dragStartPos = 0
				}
				dragPosSig.Set(dragStartPos)
			} else {
				dragEligible = false
				dragCanceled = true
			}

		case ui.PointerMove:
			selfPressEvent = false
			if !primaryDown || !dragEligible || dragCanceled {
				return
			}
			if readers.PeekBool(busyProp) || isDisabledSync() || !visibleForDrag() || on.Peek() != pressStartVal {
				abortDrag()
				return
			}
			lx, _, ok := e.WindowToLocal(ev.Window.X, ev.Window.Y)
			if !ok {
				abortDrag()
				return
			}
			dx := lx - dragStartLocalX
			if !draggingSig.Peek() {
				if dx < switchDragSlop && dx > -switchDragSlop {
					return
				}
				draggingSig.Set(true)
			}
			travel := max(float32(1), widthMemo.Peek()-switchThumbSize-4)
			dir := float32(1)
			if mount.Direction(c, e) == ui.RightToLeft {
				dir = -1
			}
			p := dragStartPos + dir*dx/travel
			dragPosSig.Set(max(float32(0), min(float32(1), p)))

		case ui.PointerRelease:
			selfPressEvent = false
			if ev.Button != 0 {
				return
			}
			wasPrimary := primaryDown
			wasDragging := draggingSig.Peek()
			wasCanceled := dragCanceled
			wasAborted := gestureAborted
			startVal := pressStartVal
			finalDragPos := dragPosSig.Peek()

			primaryDown = false
			dragEligible = false
			dragCanceled = false
			gestureAborted = false
			pressedSig.Set(false)
			if wasDragging {
				draggingSig.Set(false)
			}

			nowBusy := readers.PeekBool(busyProp)
			nowDis := isDisabledSync()

			if !wasPrimary || wasAborted || nowBusy || nowDis || on.Peek() != startVal {
				*releaseBlocked = true
				c.Post(func() {
					if *alive {
						*releaseBlocked = false
					}
				})
				return
			}

			if wasDragging {
				*handledByDrag = true
				c.Post(func() {
					if *alive {
						*handledByDrag = false
					}
				})
				if !wasCanceled && visibleForDrag() && on.Peek() == startVal {
					wantOn := finalDragPos >= 0.5
					if wantOn != startVal {
						on.Set(wantOn)
						e.SetChanged()
					}
				}
			}

		case ui.PointerCancel:
			primaryDown = false
			dragEligible = false
			dragCanceled = false
			gestureAborted = false
			*releaseBlocked = false
			*handledByDrag = false
			pressedSig.Set(false)
			if draggingSig.Peek() {
				draggingSig.Set(false)
			}
		}
	})
}
