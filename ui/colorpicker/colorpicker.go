package colorpicker

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	panelExpandSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.04},
	}
	panelExitAnim = ui.Animation{
		Duration: overlay.ExitDuration,
		Ease:     ui.EaseIn,
	}
	pickerTriggerBase = s.Of(
		s.Direction(s.Horizontal),
		s.Height(44),
		s.MinWidth(184),
		s.Shrink(1),
		s.Padding(5, 12, 5, 5),
		s.Gap(10),
		s.Align(s.Center),
	)
)

// Options configures one ColorPicker trigger and floating panel.
// Color values, contrast backgrounds, and saved swatches remain owned by the
// host; ColorPicker never persists preferences or fabricates contrast grades.
// Floating surfaces inherit the current appearance.
// Chain Element.Disabled on the returned element to disable the picker.
type Options struct {
	// Label sets the accessible name and visible caption of the color well trigger and popup.
	Label prop.Text
	// Background returns the opaque backdrop color used to compute live WCAG contrast.
	// When Background returns a set color (s.Color.IsSet()), the contrast section is shown
	// automatically even if ShowContrast is false.
	Background func() s.Color
	// ShowContrast forces the live WCAG contrast section to remain visible inside the popup
	// even when Background is unset or non-opaque, displaying an unknown-background reading.
	ShowContrast bool
	// Swatches returns the host-owned saved swatch palette displayed in the popup swatch strip.
	Swatches func() []s.Color
	// MaxSwatches caps the number of saved swatches when positive; zero uses the built-in limit.
	MaxSwatches int
	// ReadOnly allows inspecting and copying the color while blocking spectrum, slider, text, and swatch edits.
	ReadOnly prop.Bool
	// OnChange receives each interactively committed 8-bit sRGB color after updating the bound signal.
	OnChange func(s.Color)
	// OnSwatchesChange receives the updated swatch slice when the user adds, removes, or reorders swatches.
	OnSwatchesChange func([]s.Color)
	// OnOpenChange reports interactive or lifecycle transitions of the popup open state.
	OnOpenChange func(bool)
	// OnFormatChange reports interactive changes to the active CSS display Format.
	OnFormatChange func(Format)
}

type panelGeom struct {
	width     float32
	maxHeight float32
}

type pickerSyncSnap struct {
	tokenStamp     uint64
	rawColor       s.Color
	resolved       colorcore.RGBA8
	rev            uint64
	offscreenCheck uint64
	format         Format
	open           bool
	disabled       bool
	hidden         bool
	inView         bool
	laidOut        bool
}

type pickerLifecycle struct {
	st           *State
	colSig       *ui.Signal[s.Color]
	hasColor     bool
	opts         Options
	trigger      ui.Element
	disProbe     ui.Element
	tokens       ui.Reader[*theme.Tokens]
	effDisabled  ui.Reader[bool]
	readReadOnly func() bool
	reduced      ui.Reader[bool]
	winHidden    ui.Reader[bool]
	winActive    ui.Reader[bool]
	trigInView   ui.Reader[bool]
	laidOutSig   *ui.Signal[bool]

	popOpen      *ui.Signal[bool]
	exiting      *ui.Signal[bool]
	panelGen     *ui.Signal[uint64]
	bodyGen      uint64
	panelOpacity *ui.Animated
	panelScale   *ui.Animated
	exitOpacity  *ui.Animated
	exitScale    *ui.Animated
	panelScroll  *ui.ScrollState

	activePanel         ui.Element
	lastPanelBounds     ui.Rect
	lastScrollY         float32
	exitRect            ui.Rect
	exitScrollY         float32
	activePreedit       *overlay.PreeditTracker
	cancelDrags         []func()
	alive               bool
	retired             bool
	reportedOpen        bool
	lastPopSet          bool
	mountedDuringEscape bool
	reconciling         bool
}

func (p *pickerLifecycle) isDisabledNow() bool {
	return !p.hasColor || paintutil.DisabledNow(p.trigger, p.disProbe)
}

func (p *pickerLifecycle) offscreenNow() bool {
	return p.laidOutSig.Peek() && !p.trigInView.Peek()
}

func (p *pickerLifecycle) canShowNow() bool {
	return p.alive && p.trigger.Valid() && !p.isDisabledNow() && !p.winHidden.Peek() && !p.offscreenNow()
}

func (p *pickerLifecycle) canAnimate() bool {
	return !p.reduced.Peek() && p.alive && !p.retired && p.winActive.Peek() && !p.winHidden.Peek()
}

func (p *pickerLifecycle) registerDragCancel(fn func()) {
	if fn != nil {
		p.cancelDrags = append(p.cancelDrags, fn)
	}
}

func (p *pickerLifecycle) cancelActiveDrags() {
	for _, fn := range p.cancelDrags {
		fn()
	}
}

func (p *pickerLifecycle) setPopOpen(want bool) {
	p.lastPopSet = want
	if p.popOpen.Peek() != want {
		p.popOpen.Set(want)
	}
}

func (p *pickerLifecycle) abortExit() {
	paintutil.Snap(p.exitOpacity, 1)
	paintutil.Snap(p.exitScale, 1)
	if p.exiting.Peek() {
		p.exiting.Set(false)
	}
}

func (p *pickerLifecycle) checkAvailable() bool {
	ui.Flush()
	if !p.alive || p.retired || !p.trigger.Valid() || !p.hasColor || p.winHidden.Peek() || p.offscreenNow() {
		return false
	}
	if p.isDisabledNow() {
		p.closePicker(true, false, false)
		return false
	}
	return true
}

func (p *pickerLifecycle) openPicker() {
	if !p.canShowNow() {
		p.closePicker(true, false, false)
		return
	}
	p.retired = false
	if !p.st.open {
		p.st.open = true
		p.st.bump()
	}
	p.abortExit()
	p.setPopOpen(true)

	if p.reportedOpen != p.st.open {
		p.reportedOpen = p.st.open
		if p.opts.OnOpenChange != nil {
			p.opts.OnOpenChange(true)
			if p.alive && !p.st.open {
				p.closePicker(false, false, false)
			}
		}
	}
}

func (p *pickerLifecycle) closePicker(isRetire, fromOutside, returnFocus bool) {
	if p.reconciling {
		return
	}
	p.reconciling = true
	defer func() { p.reconciling = false }()

	p.cancelActiveDrags()
	p.bodyGen++

	if isRetire {
		p.retired = true
		p.abortExit()
		p.st.closeState()
		p.setPopOpen(false)
		if p.reportedOpen {
			p.reportedOpen = false
			if p.opts.OnOpenChange != nil {
				p.opts.OnOpenChange(false)
				// Reject synchronous reopen during forced unavailability close so
				// OnOpenChange(false) cannot re-enter in a loop.
				if p.alive && p.st.open {
					p.st.closeState()
				}
			}
		}
		return
	}

	hadFocusInside := p.activePanel.Valid() && ui.Untrack(p.activePanel.FocusWithin)
	rect := p.lastPanelBounds
	if p.activePanel.Valid() {
		if b := p.activePanel.Bounds(); finiteRect32(b) && b.W > 0 && b.H > 0 {
			rect = b
		}
	}
	scrollY := p.lastScrollY
	if p.activePanel.Valid() {
		scrollY = ui.Untrack(p.panelScroll.Y)
	}

	if !p.isDisabledNow() && !ui.Untrack(p.readReadOnly) && !p.st.invalid && p.st.manualDraft {
		p.st.normalizeDraftResolved(p.colSig.Peek(), nativeTheme(p.tokens.Peek()))
		p.st.bump()
	}
	p.st.closeState()

	if p.reportedOpen != p.st.open {
		p.reportedOpen = p.st.open
		if p.opts.OnOpenChange != nil {
			p.opts.OnOpenChange(false)
			if !p.alive {
				return
			}
			if p.st.open {
				if !p.canShowNow() {
					p.retired = true
					p.abortExit()
					p.st.closeState()
					p.setPopOpen(false)
					return
				}
				// Host synchronously reopened while available: keep popup mounted
				// with fresh controls so prior gestures cannot carry across close.
				p.reportedOpen = true
				p.retired = false
				p.abortExit()
				p.setPopOpen(true)
				p.panelGen.Set(p.panelGen.Peek() + 1)
				paintutil.Snap(p.panelOpacity, 1)
				paintutil.Snap(p.panelScale, 1)
				return
			}
		}
	}

	p.setPopOpen(false)
	if !fromOutside && (returnFocus || hadFocusInside) && p.trigger.Valid() && !p.isDisabledNow() {
		p.trigger.Focus(ui.FocusOptions{PreventScroll: true})
	}

	if finiteRect32(rect) && rect.W > 0 && rect.H > 0 && p.canAnimate() {
		p.exitRect = rect
		p.exitScrollY = scrollY
		p.exitOpacity.Jump(1)
		p.exitScale.Jump(1)
		p.exitOpacity.Animate(0, panelExitAnim)
		p.exitScale.Animate(0.96, panelExitAnim)
		if ui.Untrack(p.exitOpacity.Settled) && ui.Untrack(p.exitScale.Settled) {
			p.abortExit()
		} else {
			p.exiting.Set(true)
		}
	} else {
		p.abortExit()
	}
}

// ColorPicker builds a 44-DIP RoleColorWell trigger for a floating spectrum,
// channel slider, multi-format CSS editor, WCAG contrast readout, and saved
// swatches. The panel anchors below or above the trigger with a 6-DIP gap.
// Retain state and color on the window/object model so label, value, working
// hue, and active draft survive appearance, locale, and viewport width changes.
// OnChange reports interactive changes to the 8-bit sRGB value after writing
// them to color. Passing nil state or color normalizes safely without panicking.
func ColorPicker(state *State, color *ui.Signal[s.Color], o Options) ui.Element {
	c := ui.Current()
	hasColor := color != nil
	if state == nil {
		state = &State{}
	}
	if color == nil {
		color = ui.NewSignal(spectrumBlack)
	}
	st := state
	colSig := color
	st.ensureSignals()

	readReadOnly := func() bool { return prop.ReadBool(o.ReadOnly) }
	readSwatches := memoizeSwatches(o.Swatches)
	reduced := motion.Reduced()

	popOpen := ui.NewSignal(false)
	exiting := ui.NewSignal(false).OwnedWrite()
	panelGen := ui.NewSignal[uint64](1).OwnedWrite()
	laidOutSig := ui.NewSignal(false).OwnedWrite()
	offscreenCheckGen := ui.NewSignal[uint64](0).OwnedWrite()

	resolvedLabel := func() string {
		if l := prop.ReadText(o.Label); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerLabel", nil)
	}

	trigger := ui.ButtonBase().
		BaseStyle(pickerTriggerBase).
		Role(ui.RoleColorWell).
		Label(resolvedLabel).
		HasPopup(ui.PopupDialog).
		Expanded(popOpen).
		DimDisabled(false)

	overlay.BindAnchorLifecycle(trigger)
	tokens := paintutil.ObserveTheme(trigger)
	tokenStamp := ui.NewMemo(func() uint64 { return paintutil.TokenStamp(tokens.Get()) })
	effDisabled := paintutil.EffectiveDisabled(trigger)
	disProbe := paintutil.DisabledProbe(trigger)
	dirReader := mount.WatchDirection(c, trigger)

	trigger.Value(func() string {
		col := colSig.Get()
		fmtKind := st.Format()
		return formatResolvedColor(nativeTheme(tokens.Get()), col, fmtKind)
	})

	isDisabled := func() bool {
		return !hasColor || effDisabled.Get()
	}

	// Bind initial state synchronously using the mounted theme so Frame 1
	// reflects the resolved color, working HSV, draft, and open state.
	st.mountColor(colSig, nativeTheme(tokens.Peek()))

	// Configure focus ring reactively on theme changes.
	tokens.Peek().ConfigureFocusRing(trigger, false)
	ui.Watch(tokenStamp.Get, func(_, _ uint64) {
		if trigger.Valid() {
			if tok := tokens.Peek(); tok != nil {
				tok.ConfigureFocusRing(trigger, false)
			}
		}
	})

	trigger.Style(s.Dynamic(func() s.Attr {
		return triggerFaceAttr(tokens.Get(), hasColor)
	}))

	// Leading color well + label/hex metadata inside trigger.
	trigger.Children(func() {
		well := ui.Box().Style(
			s.Width(32),
			s.Height(32),
			s.NoShrink(true),
			paintutil.ControlRadius(tokens),
		).AccessHidden(true)
		ui.Watch(func() [2]uint64 {
			tok := tokens.Get()
			return [2]uint64{
				tokenStamp.Get(),
				packRGBA8(toCoreRGBAResolved(nativeTheme(tok), colSig.Get())),
			}
		}, func(_, _ [2]uint64) {
			if well.Valid() {
				well.Repaint()
			}
		})
		well.Draw(func(p *ui.Painter, r ui.Rect) {
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			paintColorWell(p, r, tok.Radius.Control, colSig.Peek(), isDarkCanvas(tok), tok.Border.Subtle)
		})
		ui.OnCleanup(func() { well = ui.Element{} })

		ui.Column().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Gap(1),
			s.Align(s.Start),
		).AccessHidden(true).DimDisabled(false).Children(func() {
			ui.Text(resolvedLabel).Style(
				s.FontWeight(s.Semibold),
				s.LineHeight(1.2),
				s.SingleLine(true),
				s.MinWidth(0),
				paintutil.LabelSize(tokens),
				s.TextColor(func() s.Color {
					tok := tokens.Get()
					if isDisabled() {
						return tok.Disabled.Text
					}
					return tok.Text.Primary
				}),
			).DimDisabled(false)
			ui.Text(func() string {
				return formatResolvedColor(nativeTheme(tokens.Get()), colSig.Get(), FormatHex)
			}).Style(
				s.FontFeatures("tnum"),
				s.LineHeight(1.2),
				s.SingleLine(true),
				s.MinWidth(0),
				s.FontSize(func() float32 { return tokens.Get().Typography.Caption - 0.5 }),
				s.TextColor(func() s.Color {
					tok := tokens.Get()
					if isDisabled() {
						return tok.Disabled.Text
					}
					return tok.Text.Muted
				}),
			).DimDisabled(false)
		})
	})

	if !hasColor {
		mount.BindLockout(trigger, prop.True, nil, prop.True)
	}

	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	winSize := c.Size()
	trigInView := trigger.InView(ui.InViewOptions{})

	ctrl := &pickerLifecycle{
		st:           st,
		colSig:       colSig,
		hasColor:     hasColor,
		opts:         o,
		trigger:      trigger,
		disProbe:     disProbe,
		tokens:       tokens,
		effDisabled:  effDisabled,
		readReadOnly: readReadOnly,
		reduced:      reduced,
		winHidden:    winHidden,
		winActive:    winActive,
		trigInView:   trigInView,
		laidOutSig:   laidOutSig,
		popOpen:      popOpen,
		exiting:      exiting,
		panelGen:     panelGen,
		panelOpacity: ui.NewAnimated(1, panelExpandSpring),
		panelScale:   ui.NewAnimated(1, panelExpandSpring),
		exitOpacity:  ui.NewAnimated(1, panelExitAnim),
		exitScale:    ui.NewAnimated(1, panelExitAnim),
		panelScroll:  ui.NewScrollState(),
		alive:        true,
		reportedOpen: st.open,
	}

	ctrl.mountedDuringEscape = ui.Untrack(func() bool { return c.KeyDown(ui.KeyEscape) })
	if ctrl.mountedDuringEscape {
		c.Post(func() {
			if ctrl.alive {
				ctrl.mountedDuringEscape = false
			}
		})
	}

	// Mark layout complete inside the same post-frame batch as InView so the
	// main Watch always evaluates after both InView and layout have settled.
	ui.AfterFrame(func() {
		if !ctrl.alive {
			return
		}
		if !laidOutSig.Peek() {
			laidOutSig.Set(true)
		}
		if ctrl.activePanel.Valid() {
			if b := ctrl.activePanel.Bounds(); finiteRect32(b) && b.W > 0 && b.H > 0 {
				ctrl.lastPanelBounds = b
			}
			ctrl.lastScrollY = ui.Untrack(ctrl.panelScroll.Y)
		}
		if ctrl.exiting.Peek() && (!ctrl.canAnimate() || ctrl.isDisabledNow() || ctrl.offscreenNow()) {
			ctrl.abortExit()
		}
		if st.open && !popOpen.Peek() {
			offscreenCheckGen.Set(offscreenCheckGen.Peek() + 1)
		}
	})

	// Tear down the exiting overlay once an ordinary exit animation finishes.
	ui.Watch(func() [3]bool {
		ex := exiting.Get()
		if !ex {
			return [3]bool{}
		}
		return [3]bool{
			true,
			ctrl.exitOpacity.Settled() && ctrl.exitScale.Settled(),
			!reduced.Get() && winActive.Get() && !winHidden.Get(),
		}
	}, func(next, _ [3]bool) {
		if !ctrl.alive || !next[0] {
			return
		}
		if next[1] || !next[2] {
			ctrl.abortExit()
		}
	})

	mount.BindRootGuardedClick(trigger, func() bool {
		return ctrl.alive && hasColor && !ctrl.isDisabledNow() && !winHidden.Peek() && !ctrl.offscreenNow()
	}, func() {
		if st.open {
			ctrl.closePicker(false, false, false)
		} else {
			ctrl.openPicker()
		}
	})

	prevRawColor := colSig.Peek()
	prevInView := false
	prevLaidOut := false
	prevOffscreenCheck := uint64(0)
	ui.Watch(func() pickerSyncSnap {
		tok := tokens.Get()
		col := colSig.Get()
		return pickerSyncSnap{
			tokenStamp:     tokenStamp.Get(),
			rawColor:       col,
			resolved:       toCoreRGBAResolved(nativeTheme(tok), col),
			rev:            st.rev.Get(),
			offscreenCheck: offscreenCheckGen.Get(),
			format:         st.format,
			open:           st.open,
			disabled:       isDisabled(),
			hidden:         winHidden.Get(),
			inView:         trigInView.Get(),
			laidOut:        laidOutSig.Get(),
		}
	}, func(next, _ pickerSyncSnap) {
		if !ctrl.alive {
			return
		}
		rawChanged := next.rawColor != prevRawColor
		prevRawColor = next.rawColor
		leftView := !next.inView && prevInView
		justLaidOutOffscreen := next.laidOut && !prevLaidOut && !next.inView
		checkedOffscreen := next.offscreenCheck != prevOffscreenCheck && next.laidOut && !next.inView
		prevInView = next.inView
		prevLaidOut = next.laidOut
		prevOffscreenCheck = next.offscreenCheck

		native := nativeTheme(tokens.Peek())
		if st.syncResolved(next.rawColor, native, rawChanged) {
			st.bump()
		}

		disNow := ctrl.isDisabledNow()
		offscreen := next.laidOut && !next.inView
		if disNow || next.hidden || leftView || justLaidOutOffscreen || checkedOffscreen {
			if st.open || ctrl.reportedOpen || ctrl.exiting.Peek() || popOpen.Peek() {
				ctrl.closePicker(true, false, false)
			}
			return
		}
		if offscreen {
			// Anchor is currently offscreen (for instance inside a route being
			// unhidden in this same tick). Keep the layer closed until layout
			// commits; request a frame so AfterFrame can verify visibility and
			// retire st.open if the anchor remains offscreen.
			if ctrl.exiting.Peek() || popOpen.Peek() {
				ctrl.abortExit()
				ctrl.setPopOpen(false)
			}
			if st.open && trigger.Valid() {
				trigger.Repaint()
			}
			return
		}

		if st.open {
			if next.disabled && trigger.Valid() {
				trigger.Repaint()
			}
			if !popOpen.Peek() || ctrl.exiting.Peek() || !ctrl.reportedOpen {
				ctrl.openPicker()
			}
			return
		}

		if ctrl.reportedOpen || popOpen.Peek() {
			ctrl.closePicker(false, false, false)
		}
	})

	// Detect native PopoverBase outside-press dismissal (popOpen flipping true -> false).
	ui.Watch(popOpen.Get, func(cur, prev bool) {
		if !ctrl.alive || !prev || cur || cur == ctrl.lastPopSet {
			return
		}
		ctrl.lastPopSet = cur
		if st.open {
			ctrl.closePicker(false, true, false)
		}
	})

	anchorLayout := overlay.WatchAnchorLayoutWith(ui.NewSignal(trigger), effDisabled)

	const edgeMargin float32 = 12
	const anchorGap float32 = 6
	const idealPanelH float32 = 376

	renderPanelBody := func(bodyAct, bodyEdit func() bool, interactive bool) {
		var regCancel func(func())
		var escCancel, escClose func()
		if interactive {
			regCancel = func(fn func()) { ctrl.registerDragCancel(fn) }
			escCancel = func() { ctrl.cancelActiveDrags() }
			escClose = func() { ctrl.closePicker(false, false, true) }
		}

		ownerBox := ui.Column().DimDisabled(false).Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Padding(10),
			s.Gap(10),
		)
		if interactive {
			ui.OnCleanup(func() {
				ctrl.cancelDrags = nil
			})
		}

		ownerBox.Children(func() {
			spectrumCanvas(c, st, colSig, tokens, tokenStamp, dirReader, isDisabled, readReadOnly, reduced, o.OnChange, bodyEdit, regCancel)

			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
				channelSlider(c, hueChannel, st, colSig, tokens, tokenStamp, dirReader, isDisabled, readReadOnly, reduced, o.OnChange, bodyEdit, regCancel)
				channelSlider(c, opacityChannel, st, colSig, tokens, tokenStamp, dirReader, isDisabled, readReadOnly, reduced, o.OnChange, bodyEdit, regCancel)
			})

			preedit := formatAndInputSection(
				c, st, colSig, tokens,
				isDisabled, readReadOnly,
				o.OnChange, o.OnFormatChange,
				bodyAct, bodyEdit,
				escCancel, escClose,
			)
			if interactive {
				ctrl.activePreedit = preedit
				ui.OnCleanup(func() {
					if ctrl.activePreedit == preedit {
						ctrl.activePreedit = nil
					}
				})
			}

			contrastSection(c, colSig, o.Background, o.ShowContrast, tokens)

			swatchesStrip(
				c, st, colSig, tokens, tokenStamp, dirReader,
				readSwatches, o.MaxSwatches,
				isDisabled, readReadOnly, reduced,
				o.OnChange, o.OnSwatchesChange,
				bodyEdit, regCancel,
			)
		})
	}

	ui.PopoverBase(trigger, popOpen, func(panel ui.Element) {
		ctrl.activePanel = panel
		if laidOutSig.Peek() && ctrl.canAnimate() {
			ctrl.panelOpacity.Jump(0)
			ctrl.panelScale.Jump(0.94)
			ctrl.panelOpacity.Animate(1, panelExpandSpring)
			ctrl.panelScale.Animate(1, panelExpandSpring)
		} else {
			paintutil.Snap(ctrl.panelOpacity, 1)
			paintutil.Snap(ctrl.panelScale, 1)
		}

		ui.OnCleanup(func() {
			if ctrl.activePanel == panel {
				ctrl.activePanel = ui.Element{}
			}
		})

		panel.Direction(dirReader.Peek())
		ui.Watch(dirReader.Get, func(next, _ ui.Direction) {
			if panel.Valid() {
				panel.Direction(next)
			}
		})

		panel.Label(resolvedLabel)
		paintutil.FloatingSurface(panel, tokens)

		geomMemo := ui.NewMemo(func() panelGeom {
			sz := winSize.Get()
			w, h := sz.Width, sz.Height
			pw := min(float32(292), max(float32(216), w-2*edgeMargin))
			tb := anchorLayout.Bounds().Get()
			if tb.W == 0 && tb.H == 0 && trigger.Valid() {
				tb = trigger.Bounds()
			}
			downRoom := (h - edgeMargin) - (tb.Y + tb.H + anchorGap)
			upRoom := tb.Y - edgeMargin - anchorGap
			maxH := max(float32(88), h-2*edgeMargin)
			if tb.H > 0 {
				if downRoom < idealPanelH && upRoom > downRoom {
					maxH = max(float32(88), upRoom)
				} else {
					maxH = max(float32(88), downRoom)
				}
			}
			return panelGeom{width: pw, maxHeight: maxH}
		})

		panel.Style(
			s.Direction(s.Vertical),
			s.MinWidth(0),
			s.Overflow(s.Clip),
			s.BorderColor(func() s.Color {
				return tokens.Get().Border.Floating
			}),
			ui.LiveOpacity(ctrl.panelOpacity),
			ui.LivePose(ui.AnimatedPose{Scale: ctrl.panelScale}),
			s.Dynamic(func() s.Attr {
				g := geomMemo.Get()
				return s.Of(s.Width(g.width), s.MaxHeight(g.maxHeight))
			}),
		)

		// Intercept Escape at the overlay level for two-step draft reset -> close.
		panel.OverlayShortcut(0, ui.KeyEscape, func() {
			if ctrl.mountedDuringEscape || c.ShortcutRepeated() {
				return
			}
			if ctrl.activePreedit != nil && ctrl.activePreedit.Marked() {
				return
			}
			if !ctrl.checkAvailable() {
				return
			}
			ctrl.cancelActiveDrags()
			if escapeDraftResolved(st, colSig.Peek(), nativeTheme(tokens.Peek())) {
				ctrl.closePicker(false, false, true)
			}
		})

		ui.ScrollView().TrackScroll(ctrl.panelScroll).Style(
			s.Width(s.Fill),
			s.MinHeight(0),
			s.Dynamic(func() s.Attr {
				maxH := geomMemo.Get().maxHeight
				return s.MaxHeight(max(float32(44), maxH-2))
			}),
		).Children(func() {
			ui.DynamicOn(panelGen.Get, func(uint64) {
				gen := ctrl.bodyGen
				ctrl.cancelDrags = ctrl.cancelDrags[:0]
				bodyAct := func() bool {
					return ctrl.bodyGen == gen && ctrl.checkAvailable()
				}
				bodyEdit := func() bool {
					return !ui.Untrack(readReadOnly) && bodyAct()
				}
				renderPanelBody(bodyAct, bodyEdit, true)
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: anchorGap, EdgeMargin: edgeMargin})

	// Inert pass-through fade-out layer used only during ordinary close so
	// pointer clicks reach controls beneath immediately while content remains
	// intact and owner unmount/disable tears it down on the same frame.
	neverAct := func() bool { return false }
	ui.Show(exiting, func() {
		overlay.Owner(nil, func(_ ui.Element) {
			r := ctrl.exitRect
			dir := dirReader.Peek()
			startX := r.X
			if dir == ui.RightToLeft {
				startX = max(0, winSize.Peek().Width-r.X-r.W)
			}
			exitPanel := ui.Box().
				IgnoreInput(true).
				PassThrough(true).
				AccessHidden(true).
				Direction(dir)
			paintutil.FloatingSurface(exitPanel, tokens)
			exitPanel.Style(
				s.Position(s.Absolute),
				s.InsetStart(startX),
				s.Top(r.Y),
				s.Width(r.W),
				s.Height(r.H),
				s.Direction(s.Vertical),
				s.MinWidth(0),
				s.Overflow(s.Clip),
				s.BorderColor(func() s.Color {
					return tokens.Get().Border.Floating
				}),
				ui.LiveOpacity(ctrl.exitOpacity),
				ui.LivePose(ui.AnimatedPose{Scale: ctrl.exitScale}),
			)
			exitPanel.Children(func() {
				exitScroll := ui.NewScrollState()
				if ctrl.exitScrollY > 0 {
					exitScroll.ScrollTo(0, ctrl.exitScrollY)
				}
				ui.ScrollView().TrackScroll(exitScroll).Style(
					s.Width(s.Fill),
					s.MinHeight(0),
					s.Height(max(float32(44), r.H-2)),
				).Children(func() {
					renderPanelBody(neverAct, neverAct, false)
				})
			})
		})
	})

	// Register unmount cleanup AFTER PopoverBase and exiting Overlay so LIFO
	// cleanup stops any open or exiting layer immediately with zero residual
	// animation frames.
	ui.OnCleanup(func() {
		ctrl.alive = false
		ctrl.retired = true
		ctrl.cancelActiveDrags()
		ctrl.abortExit()
		paintutil.Snap(ctrl.panelOpacity, 1)
		paintutil.Snap(ctrl.panelScale, 1)
		ctrl.activePanel = ui.Element{}
		ctrl.activePreedit = nil
		ctrl.trigger = ui.Element{}
		ctrl.disProbe = ui.Element{}
	})

	return trigger
}

func triggerFaceAttr(tok *theme.Tokens, hasColor bool) s.Attr {
	if !hasColor {
		return s.Of(
			s.Radius(tok.Radius.Panel),
			s.Background(tok.Disabled.Surface),
			s.BorderWidth(1),
			s.BorderColor(tok.Disabled.Border),
			s.Shadow(s.BoxShadow{}),
			s.Cursor(s.CursorDefault),
		)
	}
	return s.Of(
		s.Radius(tok.Radius.Panel),
		s.Background(tok.Action.Secondary),
		s.BorderWidth(1),
		s.BorderColor(tok.Border.Control),
		tok.Shadow.LightSubtle.Attr(),
		s.Hover(s.Background(tok.Action.SecondaryHover)),
		s.Pressed(s.Background(tok.Action.SecondaryPressed)),
		s.Disabled(
			s.Background(tok.Disabled.Surface),
			s.BorderColor(tok.Disabled.Border),
			s.Shadow(s.BoxShadow{}),
		),
	)
}
