package toggle

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/choiceface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	switchTrackHeight float32 = 24
	switchTrackRadius float32 = 12
	switchThumbSize   float32 = 20
	switchDragSlop    float32 = 4
)

var (
	switchStaticRowStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.NoShrink(true),
	)
)

// SwitchOptions styles a native immediate-setting switch. Label (or LabelFunc)
// is its caller-localized accessible name and standalone tooltip. Text and
// icons are decoration, never the value. Fully transparent OnColor and OffColor
// select the theme accent and inset surface, respectively; custom track colors
// draw opaque. Icons normally sit in the thumb; TrackIcon puts them beside it
// in the track. Busy blocks input and shows progress in the thumb without
// asserting success. Optional *Func fields override their static counterparts
// reactively when non-nil; ValueFunc dynamically selects the bound bool reader.
type SwitchOptions struct {
	ValueFunc        func() ui.Reader[bool]
	Label            string
	LabelFunc        func() string
	OnColor          s.Color
	OnColorFunc      func() s.Color
	OffColor         s.Color
	OffColorFunc     func() s.Color
	OnIcon           *ui.SVG
	OnIconFunc       func() *ui.SVG
	OffIcon          *ui.SVG
	OffIconFunc      func() *ui.SVG
	OnText           string
	OnTextFunc       func() string
	OffText          string
	OffTextFunc      func() string
	TrackIcon        bool
	TrackIconFunc    func() bool
	Disabled         bool
	DisabledFunc     func() bool
	Invalid          bool
	InvalidFunc      func() bool
	Busy             bool
	BusyFunc         func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
}

type switchCore struct {
	root              ui.Element
	el                ui.Element
	probe             *paintutil.HostProbe
	tokens            ui.Reader[*theme.Tokens]
	readOn            func() bool
	readLabel         func() string
	labelDyn          bool
	readBusy          func() bool
	busyDyn           bool
	staticBusy        bool
	readInvalid       func() bool
	effectiveDisabled ui.Reader[bool]
	reduced           ui.Reader[bool]
	widthMemo         *ui.Memo[float32]
	pressedSig        *ui.Signal[bool]
	draggingSig       *ui.Signal[bool]
	dragPosSig        *ui.Signal[float32]
	trackEl           *ui.Element
	hoveredSig        *ui.Signal[bool]
	o                 SwitchOptions
	readOnColor       func() s.Color
	readOffColor      func() s.Color
	readOnIcon        func() *ui.SVG
	readOffIcon       func() *ui.SVG
	readOnText        func() string
	readOffText       func() string
	readTrackIcon     func() bool
}

// Switch edits caller-owned signal state through native click/Space, drag,
// focus, and switch accessibility. Pass a writable *ui.Signal[bool] to allow
// user edits, or a read-only ui.Reader[bool] (or nil) for a live-synced
// disabled display. Observe OnChange; do not invert the signal again in
// OnClick. An immediate value change is an intent, not a receipt of persistence.
func Switch(on ui.Reader[bool], o SwitchOptions) ui.Element {
	core := buildSwitchCore(on, o, true, true, nil, nil, false)
	core.root.Style(
		s.AlignSelf(s.Start),
		s.NoShrink(true),
	)
	core.el.Style(
		s.MinHeight(36),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.NoShrink(true),
		s.Dynamic(func() s.Attr { return s.Width(core.widthMemo.Get()) }),
	)
	core.el.Children(func() {
		mountSwitchFace(core, false)
	})
	return core.root
}

func buildSwitchCore(
	on ui.Reader[bool],
	o SwitchOptions,
	allowDragEverywhere bool,
	withTooltip bool,
	overrideLabel func() string,
	overrideInvalid func() bool,
	fillRoot bool,
) *switchCore {
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })

	readLabel, labelDyn := readers.Option(o.Label, o.LabelFunc)
	if overrideLabel != nil {
		m := ui.NewMemo(overrideLabel)
		readLabel, labelDyn = m.Get, true
	}
	readOnColor, _ := readers.Option(o.OnColor, o.OnColorFunc)
	readOffColor, _ := readers.Option(o.OffColor, o.OffColorFunc)
	readOnIcon, _ := readers.Option(o.OnIcon, o.OnIconFunc)
	readOffIcon, _ := readers.Option(o.OffIcon, o.OffIconFunc)
	readOnText, _ := readers.Option(o.OnText, o.OnTextFunc)
	readOffText, _ := readers.Option(o.OffText, o.OffTextFunc)
	readTrackIcon, _ := readers.Option(o.TrackIcon, o.TrackIconFunc)
	readDisOpt, disOptDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readInvalid, invalidDyn := readers.Option(o.Invalid, o.InvalidFunc)
	if overrideInvalid != nil {
		m := ui.NewMemo(overrideInvalid)
		readInvalid, invalidDyn = m.Get, true
	}
	readBusy, busyDyn := readers.Option(o.Busy, o.BusyFunc)
	staticBusy := o.Busy && !busyDyn
	reduced := mount.Reduced(o.ReduceMotion, o.ReduceMotionFunc)

	var readSource func() ui.Reader[bool]
	sourceDyn := o.ValueFunc != nil
	if sourceDyn {
		m := ui.NewMemoFunc(o.ValueFunc, nil)
		readSource = m.Get
	} else {
		readSource = func() ui.Reader[bool] { return on }
	}

	readOn := func() bool {
		return readers.Flag(readSource())
	}

	sourceGen := uint64(0)
	if sourceDyn {
		var lastSig *ui.Signal[bool]
		hasLast := false
		readWritableSig := func() *ui.Signal[bool] {
			return writableBoolSignal(readSource())
		}
		ui.Watch(readWritableSig, func(next, _ *ui.Signal[bool]) {
			if !hasLast {
				hasLast = true
				lastSig = next
				return
			}
			if next != lastSig {
				lastSig = next
				sourceGen++
			}
		})
	}

	staticReadOnly := !sourceDyn && !readers.Writable(on)

	// Separate the returned outer container from the inner interactive switch so
	// internal Disabled bindings (DisabledFunc, ValueFunc read-only transitions,
	// or transient release guards) never overwrite caller-chained .Disabled(true).
	root := ui.Box().DimDisabled(false)
	if fillRoot {
		root.Style(s.Width(s.Fill), s.MinWidth(0))
	}
	probe := paintutil.ObserveHost(root)
	tokens := probe.Tokens()

	var e ui.Element
	root.Children(func() {
		switch {
		case staticBusy:
			e = ui.Row().BaseStyle(switchStaticRowStyle).Role(ui.RoleSwitch).Checked(readOn)
		case staticReadOnly:
			e = ui.Row().BaseStyle(switchStaticRowStyle).Focusable().Role(ui.RoleSwitch).Checked(readOn)
		default:
			if sig := writableBoolSignal(on); sig != nil && !sourceDyn {
				e = ui.SwitchBase(sig)
			} else {
				dummy := ui.NewSignal(false)
				e = ui.SwitchBase(dummy).Checked(readOn)
			}
		}
	})

	if labelDyn {
		e.Label(readLabel)
	} else if o.Label != "" {
		e.Label(o.Label)
	}

	if invalidDyn {
		e.Invalid(readInvalid)
	} else if o.Invalid {
		e.Invalid(true)
	}

	e.DimDisabled(false).Style(s.Radius(theme.RadiusPill))

	readExplicitDisabled := func() bool {
		return readDisOpt() || !readers.Writable(readSource())
	}

	// Configure native focus ring for standalone switches (SwitchRow overrides FocusRing(false)).
	ui.Watch(func() [2]any {
		return [2]any{tokens.Get(), readInvalid()}
	}, func(v [2]any, _ [2]any) {
		if !e.Valid() {
			return
		}
		tok := v[0].(*theme.Tokens)
		inv := v[1].(bool)
		ring := tok.Focus.Ring
		if inv {
			ring = tok.Focus.InvalidRing
		}
		e.FocusRingColor(ring).FocusRingOffset(tok.Focus.Offset)
	})
	e.FocusRing(true)

	// Internal Disabled lives exclusively on inner element e while caller-chained
	// .Disabled(...) lives on returned root and inherits cleanly via SDK.
	suppressClickSig := ui.NewSignal(false).OwnedWrite()
	switch {
	case staticReadOnly:
		e.Disabled(true).TabStop(false)
	case disOptDyn || sourceDyn:
		e.Disabled(func() bool {
			return readDisOpt() || !readers.Writable(readSource()) || suppressClickSig.Get()
		})
		if sourceDyn {
			roMemo := ui.NewMemo(func() bool { return !readers.Writable(readSource()) })
			ui.Watch(roMemo.Get, func(ro, _ bool) {
				if e.Valid() {
					e.TabStop(!ro && !ui.Untrack(readBusy))
				}
			})
		}
	case o.Disabled:
		e.Disabled(true)
	default:
		e.Disabled(suppressClickSig.Get)
	}

	// Busy accessibility, focus release, keyboard lock, and click-through shield.
	switch {
	case staticBusy:
		e.Busy(true).AccessDisabled(true)
	case busyDyn:
		e.Busy(readBusy).AccessDisabled(func() bool {
			return readBusy() || readDisOpt() || !readers.Writable(readSource())
		})
		hidden := c.WindowHidden()
		ui.Watch(func() bool {
			_ = hidden.Get()
			return readBusy()
		}, func(busy, _ bool) {
			if !e.Valid() {
				return
			}
			ro := !readers.Writable(ui.Untrack(readSource))
			e.TabStop(!busy && !ro)
			if busy {
				blurElement(e)
			}
		})
		e.OnFocus(func(in bool) {
			if in && ui.Untrack(readBusy) {
				blurElement(e)
			}
		})
		e.OnKey(func(ev ui.KeyEvent) bool {
			if !ui.Untrack(readBusy) {
				return false
			}
			return ev.Mods == 0 && (ev.Key == ui.KeySpace || ev.Key == ui.KeyEnter)
		})
	default:
		e.Busy(false)
	}

	var hoveredSig *ui.Signal[bool]
	if withTooltip {
		hoveredSig = ui.NewSignal(false).OwnedWrite()
	}

	e.Children(func() {
		mountBusyShield(readBusy, busyDyn, staticBusy)
		if hoveredSig != nil {
			ui.Box().
				Style(paintutil.UnderlayStyle).
				AccessHidden(true).
				DimDisabled(false).
				OnHover(func(in bool) { hoveredSig.Set(in) })
		}
	})

	if hoveredSig != nil {
		mountSwitchTooltip(c, e, readLabel, labelDyn, readBusy, tokens, hoveredSig)
	}

	effectiveDisabled := ui.NewMemo(func() bool {
		return readExplicitDisabled() || probe.Get()
	})

	widthMemo := ui.NewMemo(func() float32 {
		tok := tokens.Get()
		_ = c.Locale()
		font := ""
		if tok.Native != nil {
			font = tok.Native.Font
		}
		return switchWidth(c, font, tok.Typography.Caption, readOnText(), readOffText(), readTrackIcon(), readOnIcon(), readOffIcon())
	})

	pressedSig := ui.NewSignal(false).OwnedWrite()
	draggingSig := ui.NewSignal(false).OwnedWrite()
	dragPosSig := ui.NewSignal[float32](0).OwnedWrite()
	var trackEl ui.Element

	// Gesture, drag, secondary-button isolation, ValueFunc swap ticket,
	// and zero-frame ancestor/busy release protection.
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
		dragStartLocalX float32
		dragStartPos    float32
		pressSig        *ui.Signal[bool]
		pressSrcGen     uint64
		pressStartVal   bool
		releaseBlocked  bool
		handledByDrag   bool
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

	// Roll back visual pressed emphasis if the pointer leaves the switch without
	// dragging (for example, when a secondary button steals capture on a sibling).
	e.OnHover(func(in bool) {
		if !in && !draggingSig.Peek() && pressedSig.Peek() {
			pressedSig.Set(false)
		}
	})

	// Abort active drag or press reactively if writable signal identity, host
	// value, disabled, busy, or visibility changes mid-gesture. Only comparable
	// *ui.Signal[bool] pointers are stored so arbitrary value-type ui.Reader[bool]
	// implementations containing funcs or slices never panic on equality checks.
	type gestureGuardEnv struct {
		sig      *ui.Signal[bool]
		val      bool
		busy     bool
		disabled bool
		hidden   bool
		active   bool
		inView   bool
	}
	readers.WatchSnapshot(func() gestureGuardEnv {
		src := readSource()
		return gestureGuardEnv{
			sig:      writableBoolSignal(src),
			val:      readers.Flag(src),
			busy:     readBusy(),
			disabled: effectiveDisabled.Get(),
			hidden:   hidden.Get(),
			active:   active.Get(),
			inView:   inView.Get(),
		}
	}, func(next, _ gestureGuardEnv) {
		if !primaryDown {
			return
		}
		if next.busy || next.disabled || next.hidden || !next.active || !next.inView ||
			next.sig != pressSig || sourceGen != pressSrcGen || next.val != pressStartVal {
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
		releaseBlocked = false
		handledByDrag = false
		gestureAborted = false
		return false
	})

	e.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				// Non-primary button press steals SDK pressed capture without
				// authorizing a primary release on this control.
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
			releaseBlocked = false
			handledByDrag = false
			gestureAborted = false
			curSrc := ui.Untrack(readSource)
			curSig := writableBoolSignal(curSrc)
			if ui.Untrack(readBusy) || ui.Untrack(readExplicitDisabled) || probe.IsDisabledSync() || curSig == nil {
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
			pressSig = curSig
			pressSrcGen = sourceGen
			pressStartVal = curSig.Peek()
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
			if !primaryDown || !dragEligible || dragCanceled {
				return
			}
			curSig := writableBoolSignal(ui.Untrack(readSource))
			if ui.Untrack(readBusy) || ui.Untrack(readExplicitDisabled) || probe.IsDisabledSync() || !visibleForDrag() ||
				curSig != pressSig || sourceGen != pressSrcGen || curSig == nil || curSig.Peek() != pressStartVal {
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
			if ev.Button != 0 {
				return
			}
			wasPrimary := primaryDown
			wasDragging := draggingSig.Peek()
			wasCanceled := dragCanceled
			wasAborted := gestureAborted
			startSig := pressSig
			startGen := pressSrcGen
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

			curSig := writableBoolSignal(ui.Untrack(readSource))
			nowBusy := ui.Untrack(readBusy)
			nowDis := ui.Untrack(readExplicitDisabled) || probe.IsDisabledSync()

			// Block native click when release did not originate from a primary
			// press on this control, when an active gesture/drag was aborted
			// mid-press, or when state became busy/disabled or swapped mid-press.
			srcChanged := !wasPrimary || curSig == nil || curSig != startSig || sourceGen != startGen || curSig.Peek() != startVal
			if !wasPrimary || wasAborted || nowBusy || nowDis || srcChanged {
				releaseBlocked = true
				c.Post(func() {
					if alive {
						releaseBlocked = false
					}
				})
				// Transiently guard inner element e against native click/OnClick
				// without ever touching the caller-owned returned root.
				if wasPrimary && nowBusy && !nowDis {
					suppressClickSig.Set(true)
					c.Post(func() {
						if alive {
							suppressClickSig.Set(false)
						}
					})
				}
				return
			}

			if wasDragging {
				handledByDrag = true
				c.Post(func() {
					if alive {
						handledByDrag = false
					}
				})
				if !wasCanceled && visibleForDrag() {
					if curSig != nil && curSig.Peek() == startVal {
						wantOn := finalDragPos >= 0.5
						if wantOn != startVal {
							curSig.Set(wantOn)
							root.SetChanged()
						}
					}
				}
			}

		case ui.PointerCancel:
			primaryDown = false
			dragEligible = false
			dragCanceled = false
			gestureAborted = false
			releaseBlocked = false
			handledByDrag = false
			pressedSig.Set(false)
			if draggingSig.Peek() {
				draggingSig.Set(false)
			}
		}
	})

	if !staticBusy && !staticReadOnly {
		e.OnClick(func() {
			if handledByDrag {
				handledByDrag = false
				return
			}
			if releaseBlocked {
				releaseBlocked = false
				return
			}
			if ui.Untrack(readBusy) || ui.Untrack(readExplicitDisabled) || probe.IsDisabledSync() {
				return
			}
			sig := writableBoolSignal(ui.Untrack(readSource))
			if sig == nil {
				return
			}
			sig.Set(!sig.Peek())
			root.SetChanged()
		})
	}

	return &switchCore{
		root:              root,
		el:                e,
		probe:             probe,
		tokens:            tokens,
		readOn:            readOn,
		readLabel:         readLabel,
		labelDyn:          labelDyn,
		readBusy:          readBusy,
		busyDyn:           busyDyn,
		staticBusy:        staticBusy,
		readInvalid:       readInvalid,
		effectiveDisabled: effectiveDisabled,
		reduced:           reduced,
		widthMemo:         widthMemo,
		pressedSig:        pressedSig,
		draggingSig:       draggingSig,
		dragPosSig:        dragPosSig,
		trackEl:           &trackEl,
		hoveredSig:        hoveredSig,
		o:                 o,
		readOnColor:       readOnColor,
		readOffColor:      readOffColor,
		readOnIcon:        readOnIcon,
		readOffIcon:       readOffIcon,
		readOnText:        readOnText,
		readOffText:       readOffText,
		readTrackIcon:     readTrackIcon,
	}
}

func mountSwitchFace(core *switchCore, paintTrackFocusRing bool) {
	onReader := readers.Pair[bool]{
		Read:   core.readOn,
		Sample: func() bool { return ui.Untrack(core.readOn) },
	}
	busyReader := readers.Pair[bool]{
		Read:   core.readBusy,
		Sample: func() bool { return ui.Untrack(core.readBusy) },
	}
	displayOn := ui.NewMemo(func() bool {
		if core.draggingSig.Get() && !core.effectiveDisabled.Get() && !core.readBusy() {
			return core.dragPosSig.Get() >= 0.5
		}
		return core.readOn()
	})
	hasTrackContent := ui.NewMemo(func() bool {
		on := displayOn.Get()
		text, glyph := core.readOffText(), core.readOffIcon()
		if on {
			text, glyph = core.readOnText(), core.readOnIcon()
		}
		return text != "" || (core.readTrackIcon() && glyph != nil)
	})
	hasThumbIcon := ui.NewMemo(func() bool {
		if core.readBusy() || core.readTrackIcon() {
			return false
		}
		if displayOn.Get() {
			return core.readOnIcon() != nil
		}
		return core.readOffIcon() != nil
	})
	currentGlyph := ui.NewMemo(func() *ui.SVG {
		if displayOn.Get() {
			return core.readOnIcon()
		}
		return core.readOffIcon()
	})
	currentText := ui.NewMemo(func() string {
		if displayOn.Get() {
			return core.readOnText()
		}
		return core.readOffText()
	})

	var (
		lastPos float32
		isRTL   bool
	)
	ui.DynamicOn(core.widthMemo.Get, func(width float32) {
		track := choiceface.SwitchTrack(core.el, choiceface.SwitchTrackOptions{
			Width:              width,
			Height:             switchTrackHeight,
			ThumbSize:          switchThumbSize,
			OnReader:           onReader,
			PressedReader:      core.pressedSig,
			DraggingReader:     core.draggingSig,
			DragPosReader:      core.dragPosSig,
			BusyReader:         busyReader,
			DisabledReader:     core.effectiveDisabled,
			ReduceMotionReader: core.reduced,
			Colors: func(pos float32, disabled bool) choiceface.SwitchColors {
				lastPos = pos
				tok := core.tokens.Get()
				return computeSwitchColors(
					tok,
					tok.Native,
					pos,
					disabled,
					core.readInvalid(),
					core.readOnColor(),
					core.readOffColor(),
				)
			},
			TrackContent: func(ink ui.Reader[s.Color]) {
				ui.Show(hasTrackContent, func() {
					ui.Row().Style(
						s.Position(s.Absolute),
						s.Top(0),
						s.Height(switchTrackHeight),
						s.Gap(4),
						s.Align(s.Center),
						s.Dynamic(func() s.Attr {
							if displayOn.Get() {
								return s.InsetStart(6)
							}
							return s.InsetStart(26)
						}),
					).AccessHidden(true).Children(func() {
						showIcon := ui.NewMemo(func() bool {
							return core.readTrackIcon() && currentGlyph.Get() != nil
						})
						ui.Show(showIcon, func() {
							ui.DynamicOn(currentGlyph.Get, func(g *ui.SVG) {
								if g == nil {
									return
								}
								ui.Icon(g).Style(
									s.Width(14),
									s.Height(14),
									s.Dynamic(func() s.Attr { return s.TextColor(ink.Get()) }),
								).AccessHidden(true)
							})
						})
						showText := ui.NewMemo(func() bool { return currentText.Get() != "" })
						ui.Show(showText, func() {
							ui.Text(currentText.Get).Style(
								s.SingleLine(true),
								s.Dynamic(func() s.Attr {
									return s.Of(
										s.FontSize(core.tokens.Get().Typography.Caption),
										s.TextColor(ink.Get()),
									)
								}),
							).AccessHidden(true)
						})
					})
				})
			},
			ThumbContent: func(ink ui.Reader[s.Color]) {
				showBusy := ui.NewMemo(core.readBusy)
				ui.Show(showBusy, func() {
					ui.Show(core.reduced.Get, func() {
						ui.Icon(icons.LoaderCircle()).Style(
							s.Width(14),
							s.Height(14),
							s.Dynamic(func() s.Attr { return s.TextColor(ink.Get()) }),
						).AccessHidden(true)
					})
					notReduced := ui.NewMemo(func() bool { return !core.reduced.Get() })
					ui.Show(notReduced, func() {
						busyArc(ink, core.effectiveDisabled, core.reduced)
					})
				})
				ui.Show(hasThumbIcon, func() {
					ui.DynamicOn(currentGlyph.Get, func(g *ui.SVG) {
						if g == nil {
							return
						}
						ui.Icon(g).Style(
							s.Width(14),
							s.Height(14),
							s.Dynamic(func() s.Attr { return s.TextColor(ink.Get()) }),
						).AccessHidden(true)
					})
				})
			},
		})
		*core.trackEl = track

		c := ui.Current()
		isRTL = ui.Untrack(func() bool { return mount.Direction(c, track) == ui.RightToLeft })
		ui.Watch(func() ui.Direction { return mount.Direction(c, track) }, func(next, _ ui.Direction) {
			isRTL = next == ui.RightToLeft
		})

		// Resolve symbolic colors and theme tokens against the live painter theme
		// on the very first frame after a dynamic ui.Themed subtree update, before
		// hostProbe's coalesced Post commits tokens.
		track.DrawOver(func(p *ui.Painter, r ui.Rect) {
			pt := p.Theme()
			if pt == nil || r.W <= 0 || r.H <= 0 || paintutil.MatchesNativeTheme(pt, core.tokens.Peek()) {
				return
			}
			liveTok := theme.TokensPtrFor(pt)
			dis := p.Disabled() || core.effectiveDisabled.Peek()
			inv := ui.Untrack(core.readInvalid)
			cols := computeSwitchColors(
				liveTok,
				pt,
				lastPos,
				dis,
				inv,
				ui.Untrack(core.readOnColor),
				ui.Untrack(core.readOffColor),
			)
			if cols.Track.A != 0 {
				p.Fill(r, cols.Track, switchTrackRadius)
			}
			if cols.Edge.A != 0 {
				p.Border(r, cols.Edge, theme.BorderWidthBase, switchTrackRadius)
			}
			inset := (switchTrackHeight - switchThumbSize) / 2
			travel := max(float32(0), r.W-switchThumbSize-2*inset)
			thumbStart := inset + lastPos*travel
			thumbX := r.X + thumbStart
			if isRTL {
				thumbX = r.X + r.W - thumbStart - switchThumbSize
			}
			thumbRect := ui.Rect{
				X: thumbX,
				Y: r.Y + inset,
				W: switchThumbSize,
				H: switchThumbSize,
			}
			if cols.Thumb.A != 0 {
				p.Fill(thumbRect, cols.Thumb, switchThumbSize/2)
			}
			if paintTrackFocusRing && !p.Disabled() && !dis && !ui.Untrack(core.readBusy) && core.el.Valid() && ui.Untrack(core.el.FocusVisible) {
				liveTok.PaintFocusRing(p, r, switchTrackRadius, inv)
			}
		})

		if paintTrackFocusRing {
			var ringBox ui.Element
			track.Children(func() {
				ringBox = ui.Box().
					Style(paintutil.CanvasStyle).
					PassThrough(true).
					IgnoreInput(true).
					AccessHidden(true).
					DimDisabled(false).
					Draw(func(p *ui.Painter, r ui.Rect) {
						if p.Disabled() || !ui.Untrack(core.el.FocusVisible) || ui.Untrack(core.readBusy) || core.effectiveDisabled.Peek() {
							return
						}
						tok := core.tokens.Peek()
						if pt := p.Theme(); pt != nil && !paintutil.MatchesNativeTheme(pt, tok) {
							tok = theme.TokensPtrFor(pt)
						}
						tok.PaintFocusRing(p, r, switchTrackRadius, ui.Untrack(core.readInvalid))
					})
			})
			ringInit := false
			ui.Watch(func() [4]any {
				return [4]any{
					core.el.FocusVisible(),
					core.effectiveDisabled.Get(),
					core.readBusy(),
					[2]any{core.readInvalid(), core.tokens.Get()},
				}
			}, func(_ [4]any, _ [4]any) {
				if ringInit && ringBox.Valid() {
					ringBox.Repaint()
				}
				ringInit = true
			})
		}
	})
}

func computeSwitchColors(
	tok *theme.Tokens,
	pt *ui.Theme,
	pos float32,
	disabled, invalid bool,
	rawOn, rawOff s.Color,
) choiceface.SwitchColors {
	if disabled {
		return choiceface.SwitchColors{
			Track:           tok.Disabled.Surface,
			Thumb:           tok.Disabled.Icon,
			Edge:            tok.Disabled.Border,
			ContentInk:      tok.Disabled.Text,
			ThumbContentInk: tok.Disabled.Surface,
		}
	}
	onColor := resolveColorWithTheme(pt, tok, rawOn)
	offColor := resolveColorWithTheme(pt, tok, rawOff)
	active, onInk := tok.Action.Primary, tok.Action.OnPrimary
	onThumb := onInk
	inactive, offInk, offThumb := tok.Surface.Inset, tok.Text.Primary, tok.Border.Control
	if tok.Traits.FlatRestingSurfaces {
		if onColor.A == 0 {
			active, onInk, onThumb = tok.Text.Primary, tok.Surface.Canvas, tok.Surface.Canvas
		}
		if offColor.A == 0 {
			inactive, offThumb = tok.Surface.Canvas, tok.Text.Muted
		}
	}
	if onColor.A != 0 || active.A != 255 {
		if onColor.A != 0 {
			active = onColor
		}
		active, onInk = checkbox.StateColorsFor(tok, active)
		onThumb = switchOnThumbColor(*tok, active, onInk)
	}
	if offColor.A != 0 {
		inactive, offInk = checkbox.StateColorsFor(tok, offColor)
		offThumb = switchOnThumbColor(*tok, inactive, offInk)
	}
	trackColor := inactive.Mix(active, pos)
	backdrop := theme.Composite(trackColor, tok.Surface.Canvas)
	ink, thumb := switchInks(backdrop, offInk, offThumb, onInk, onThumb, pos)
	edge := tok.Border.Control.Alpha(1 - pos)
	if offColor.A != 0 {
		edge = s.Transparent
	}
	if invalid {
		edge = tok.Status.Danger.Mark
	}
	thumbRim := tok.Border.Control
	if tok.Traits.StrokeElevation {
		thumbRim = tok.Text.Primary
	}
	var glow s.Color
	var thumbShadow theme.ShadowSpec
	if !tok.Traits.SuppressShadows {
		thumbShadow = tok.Shadow.Subtle
		if invalid {
			glow = tok.Status.Danger.Mark
		} else {
			glow = tok.Border.Strong.Mix(active, pos)
		}
	}
	return choiceface.SwitchColors{
		Track:           trackColor,
		Thumb:           thumb,
		Edge:            edge,
		ContentInk:      ink,
		ThumbContentInk: backdrop,
		ThumbRim:        thumbRim,
		ThumbShadow:     thumbShadow,
		PressGlow:       glow,
	}
}

func mountSwitchTooltip(
	c *ui.Context,
	anchor ui.Element,
	readLabel func() string,
	labelDyn bool,
	readBusy func() bool,
	tokens ui.Reader[*theme.Tokens],
	hovered ui.Reader[bool],
) {
	open := ui.NewSignal(false).OwnedWrite()
	dismissed := ui.NewSignal(false).OwnedWrite()
	dwell := overlay.NewHoverDwell()
	inView := anchor.InView(ui.InViewOptions{})
	hidden := c.WindowHidden()

	type tipEnv struct {
		label    string
		busy     bool
		hov      bool
		focusVis bool
		inView   bool
		hidden   bool
		dismiss  bool
	}
	readers.WatchSnapshot(func() tipEnv {
		return tipEnv{
			label:    readLabel(),
			busy:     readBusy(),
			hov:      hovered.Get(),
			focusVis: anchor.FocusVisible(),
			inView:   inView.Get(),
			hidden:   hidden.Get(),
			dismiss:  dismissed.Get(),
		}
	}, func(next, _ tipEnv) {
		if next.label == "" || next.busy || next.hidden || !next.inView {
			dwell.Reset()
			open.Set(false)
			if !next.hov && !next.focusVis {
				dismissed.Set(false)
			}
			return
		}
		if !next.hov && !next.focusVis {
			dwell.Reset()
			dismissed.Set(false)
			open.Set(false)
			return
		}
		if next.dismiss {
			dwell.Reset()
			open.Set(false)
			return
		}
		if next.focusVis {
			dwell.Reset()
			open.Set(true)
			return
		}
		if next.hov {
			if open.Peek() {
				return
			}
			delay := overlay.HoverDelay(overlay.HoldConfirmDuration, 0)
			if delay <= 0 {
				open.Set(true)
				return
			}
			dwell.Start(delay, func() {
				if hovered.Peek() && !dismissed.Peek() && !hidden.Peek() && inView.Peek() &&
					!ui.Untrack(readBusy) && ui.Untrack(readLabel) != "" {
					open.Set(true)
				}
			})
		}
	})

	anchor.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress {
			dwell.Reset()
			dismissed.Set(true)
			open.Set(false)
		}
	})
	anchor.OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyEscape && k.Mods == 0 && open.Peek() {
			dwell.Reset()
			dismissed.Set(true)
			open.Set(false)
			return true
		}
		if (k.Key == ui.KeySpace || k.Key == ui.KeyEnter) && k.Mods == 0 {
			dwell.Reset()
			dismissed.Set(true)
			open.Set(false)
		}
		return false
	})

	ui.Show(open, func() {
		ui.AttachTo(anchor, ui.Placement{
			Side:   ui.SideTop,
			Align:  s.Center,
			Offset: 6,
		}, func(tip ui.Element) {
			tip.Role(ui.RoleTooltip).IgnoreInput(true).Style(
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						paintutil.InverseFloatingStyle(*tok),
						s.MaxWidth(320),
						s.PaddingY(5),
						s.PaddingX(8),
						s.Radius(tok.Radius.Control),
						s.FontSize(tok.Typography.Label),
					)
				}),
			)
			if labelDyn {
				tip.Label(readLabel)
			} else {
				tip.Label(ui.Untrack(readLabel))
			}
			tip.OverlayShortcut(0, ui.KeyEscape, func() {
				dwell.Reset()
				dismissed.Set(true)
				open.Set(false)
			})
			if labelDyn {
				ui.Text(readLabel)
			} else {
				ui.Text(ui.Untrack(readLabel))
			}
		})
	})
}

func switchOnThumbColor(tok theme.Tokens, track, fallbackInk s.Color) s.Color {
	white := tok.Status.Neutral.OnFill
	if theme.ContrastRatio(white, track) >= theme.ContrastNonText {
		return white
	}
	return fallbackInk
}

func switchInks(backdrop, offInk, offThumb, onInk, onThumb s.Color, pos float32) (ink, thumb s.Color) {
	switch pos {
	case 0:
		return offInk, paintutil.FitInk(offThumb, backdrop, theme.ContrastNonText, offInk)
	case 1:
		return onInk, paintutil.FitInk(onThumb, backdrop, theme.ContrastNonText, onInk)
	default:
		return theme.ContrastInk(backdrop, offInk, onInk), paintutil.FitAnimatedInk(backdrop, offThumb, onThumb, theme.ContrastNonText)
	}
}

func switchWidth(c *ui.Context, font string, captionSize float32, onText, offText string, trackIcon bool, onIcon, offIcon *ui.SVG) float32 {
	textWidth := float32(0)
	for _, label := range [2]string{onText, offText} {
		if label == "" {
			continue
		}
		w := measureTextIn(c, label, font, captionSize)
		textWidth = max(textWidth, w)
	}
	contentWidth := textWidth
	if trackIcon && (onIcon != nil || offIcon != nil) {
		contentWidth += 14
		if textWidth > 0 {
			contentWidth += 4
		}
	}
	return max(float32(44), 24+contentWidth+12)
}
