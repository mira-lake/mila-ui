package colorpicker

import (
	"fmt"
	"math"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	panelExpandSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.04},
	}
	panelTransition = &ui.Transition{
		Animation:    panelExpandSpring,
		Opacity:      true,
		Pose:         true,
		ExitDuration: overlay.ExitDuration,
		ExitEase:     ui.EaseIn,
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
// Optional *Func fields override their static counterparts reactively when non-nil.
type Options struct {
	Label            string
	LabelFunc        func() string
	Background       s.Color
	BackgroundFunc   func() s.Color
	ShowContrast     bool
	ShowContrastFunc func() bool
	Swatches         []s.Color
	SwatchesFunc     func() []s.Color
	MaxSwatches      int
	MaxSwatchesFunc  func() int
	Disabled         bool
	DisabledFunc     func() bool
	ReadOnly         bool
	ReadOnlyFunc     func() bool
	ReduceMotion     bool
	ReduceMotionFunc func() bool
	StateFunc        func() *State
	ColorFunc        func() *ui.Signal[s.Color]
	OnChange         func(s.Color)
	OnChangeFunc     func() func(s.Color)
	OnSwatchesChange func([]s.Color)
	OnOpenChange     func(bool)
	OnOpenChangeFunc func() func(bool)
	OnFormatChange   func(Format)
}

// ColorPicker builds a 44-DIP RoleColorWell trigger for a floating spectrum,
// channel slider, multi-format CSS editor, WCAG contrast readout, and saved
// swatches. The panel anchors below or above the trigger with a 6-DIP gap.
// Retain state and color on the window/object model so label, value, working
// hue, and active draft survive appearance, locale, and viewport width changes.
// OnChange reports interactive changes to the 8-bit sRGB value after writing
// them to color. Swapping StateFunc or ColorFunc discards the previous
// binding's draft and active input capture cleanly.
// Passing nil state or color normalizes safely without panicking.
func ColorPicker(state *State, color *ui.Signal[s.Color], o Options) ui.Element {
	c := ui.Current()

	fallbackState := &State{}
	fallbackColor := ui.NewSignal(spectrumBlack)

	readRawState, _, _ := readers.Initial(state, o.StateFunc)
	readRawColor, _, _ := readers.Initial(color, o.ColorFunc)
	readLabel, _, _ := readers.InitialString(o.Label, o.LabelFunc)
	readBackground, _, _ := readers.Initial(o.Background, o.BackgroundFunc)
	readShowContrast, _, _ := readers.InitialBool(o.ShowContrast, o.ShowContrastFunc)
	readSwatches, _ := swatchesOpt(o.Swatches, o.SwatchesFunc)
	readMaxSwatches, _, _ := readers.Initial(o.MaxSwatches, o.MaxSwatchesFunc)
	readOptDisabled, optDisabledDyn, optDisabledInit := readers.InitialBool(o.Disabled, o.DisabledFunc)
	readReadOnly, _, _ := readers.InitialBool(o.ReadOnly, o.ReadOnlyFunc)
	readReduceLocal, reduceDyn, reduceInit := readers.InitialBool(o.ReduceMotion, o.ReduceMotionFunc)
	readOnChange := readers.Replacement(o.OnChange, o.OnChangeFunc)
	readOnOpenChange := readers.Replacement(o.OnOpenChange, o.OnOpenChangeFunc)

	activeState := func() *State {
		st := readRawState()
		if st == nil {
			return fallbackState
		}
		st.ensureSignals()
		return st
	}
	activeColor := func() *ui.Signal[s.Color] {
		sig := readRawColor()
		if sig == nil {
			return fallbackColor
		}
		return sig
	}
	hasColorBinding := func() bool {
		return readRawColor() != nil
	}

	var reduced ui.Reader[bool]
	if reduceDyn {
		reduced = motion.Reduced(readReduceLocal)
	} else {
		reduced = motion.Reduced(reduceInit)
	}

	ownDisabled := func() bool {
		return readOptDisabled() || !hasColorBinding()
	}
	ownDisabledDyn := optDisabledDyn || o.ColorFunc != nil
	ownDisabledInit := optDisabledInit || (o.ColorFunc == nil && color == nil)

	alive := true
	retired := false
	popOpen := ui.NewSignal(false)
	bodyKeySig := ui.NewSignal[uint64](1).OwnedWrite()

	probe := paintutil.NewHostProbe(true, ownDisabled, nil)
	tokens := probe.Tokens()

	// Bind initial state synchronously using the mounted theme so Frame 1
	// reflects the resolved color, working HSV, draft, and open state.
	initRawSt := ui.Untrack(readRawState)
	initRawCol := ui.Untrack(readRawColor)
	initSt := ui.Untrack(activeState)
	initCol := ui.Untrack(activeColor)
	initSt.bindResolved(initCol, nativeTheme(tokens.Peek()))

	syncDisabled := readers.Pair[bool]{
		Read:   func() bool { return ownDisabled() || probe.Get() },
		Sample: func() bool { return ui.Untrack(ownDisabled) || probe.Peek() },
	}

	resolvedLabel := func() string {
		if l := readLabel(); l != "" {
			return l
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerLabel", nil)
	}

	trigger := ui.ButtonBase().
		BaseStyle(pickerTriggerBase).
		Role(ui.RoleColorWell).
		Label(resolvedLabel).
		Value(func() string {
			st := activeState()
			col := activeColor().Get()
			fmtKind := st.Format()
			return formatResolvedColor(nativeTheme(tokens.Get()), col, fmtKind)
		}).
		HasPopup(ui.PopupDialog).
		Expanded(popOpen).
		DimDisabled(false)

	if ownDisabledDyn {
		trigger.Disabled(ownDisabled)
	} else if ownDisabledInit {
		trigger.Disabled(true)
	}

	overlay.BindAnchorLifecycle(trigger)
	probe.Attach(trigger)
	dirReader := mount.WatchDirection(c, trigger)

	// Configure focus ring reactively on theme changes.
	tokens.Peek().ConfigureFocusRing(trigger, false)
	ui.Watch(tokens.Get, func(next, _ *theme.Tokens) {
		if trigger.Valid() && next != nil {
			next.ConfigureFocusRing(trigger, false)
		}
	})

	trigger.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		shadowAttr := s.Shadow(s.BoxShadow{})
		if tok.Mode == theme.AppearanceLight {
			shadowAttr = tok.Shadow.Subtle.Attr()
		}
		return s.Of(
			s.Radius(tok.Radius.Panel),
			s.Background(tok.Action.Secondary),
			s.BorderWidth(1),
			s.BorderColor(tok.Border.Control),
			shadowAttr,
			s.Hover(s.Background(tok.Action.SecondaryHover)),
			s.Pressed(s.Background(tok.Action.SecondaryPressed)),
			s.Disabled(
				s.Background(tok.Disabled.Surface),
				s.BorderColor(tok.Disabled.Border),
				s.Shadow(s.BoxShadow{}),
			),
		)
	}))

	// Leading color well + label/hex metadata inside trigger.
	trigger.Children(func() {
		well := ui.Box().Style(
			s.Width(32),
			s.Height(32),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				return s.Radius(tokens.Get().Radius.Control)
			}),
		).AccessHidden(true)
		type wellPaintKey struct {
			tok  *theme.Tokens
			rgba colorcore.RGBA8
		}
		readers.WatchSnapshot(func() wellPaintKey {
			tok := tokens.Get()
			return wellPaintKey{
				tok:  tok,
				rgba: toCoreRGBAResolved(nativeTheme(tok), activeColor().Get()),
			}
		}, func(_, _ wellPaintKey) {
			if well.Valid() {
				well.Repaint()
			}
		})
		well.Draw(func(p *ui.Painter, r ui.Rect) {
			tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
			cur := ui.Untrack(activeColor).Peek()
			paintColorWell(p, r, tok.Radius.Control, cur, tok.Mode, tok.Border.Subtle)
		})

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
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Label),
						s.TextColor(tok.Text.Primary),
						s.Disabled(s.TextColor(tok.Disabled.Text)),
					)
				}),
			).DimDisabled(false)
			ui.Text(func() string {
				return formatResolvedColor(nativeTheme(tokens.Get()), activeColor().Get(), FormatHex)
			}).Style(
				s.FontFeatures("tnum"),
				s.LineHeight(1.2),
				s.SingleLine(true),
				s.MinWidth(0),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Caption-0.5),
						s.TextColor(tok.Text.Muted),
						s.Disabled(s.TextColor(tok.Disabled.Text)),
					)
				}),
			).DimDisabled(false)
		})
	})

	winHidden := c.WindowHidden()
	winSize := c.Size()
	trigInView := trigger.InView(ui.InViewOptions{})
	seenInView := false

	// Track active panel element so unmount/retirement clears Exit immediately.
	var activePanel ui.Element
	var bodyOwnerBox ui.Element
	clearPanelExit := func() {
		if activePanel.Valid() {
			activePanel.Style(s.Exit(), ui.Animate(nil))
		}
	}

	var curRawState = initRawSt
	var curRawColor = initRawCol
	var curState = initSt
	var curColorSig = initCol
	var triggerSessionGen uint64 = 1
	var swappedDuringEscape bool
	var activePreedit *overlay.PreeditTracker
	reportedOpen := initSt.open
	var lastPopSet bool

	// Ensure window-level key tracking is armed so in-flight Escape keydowns
	// across a synchronous binding swap never apply to the replacement binding.
	ui.Watch(func() bool {
		return c.KeyDown(ui.KeyEscape)
	}, func(down, _ bool) {
		if !down {
			swappedDuringEscape = false
		}
	})

	setPopOpen := func(want bool) {
		lastPopSet = want
		if popOpen.Peek() == want {
			return
		}
		popOpen.Set(want)
	}

	setPickerOpen := func(next bool, isRetire bool) {
		st := ui.Untrack(activeState)
		colSig := ui.Untrack(activeColor)
		if isRetire {
			retired = true
			clearPanelExit()
			if bodyOwnerBox.Valid() {
				bodyOwnerBox.Disabled(true)
			}
			st.clearInteraction()
			bodyKeySig.Set(bodyKeySig.Peek() + 1)
		}
		if st.open != next {
			st.open = next
			st.bump()
		}
		if !next {
			if !isRetire {
				if bodyOwnerBox.Valid() {
					bodyOwnerBox.Disabled(true)
				}
				st.clearInteraction()
				bodyKeySig.Set(bodyKeySig.Peek() + 1)
			}
			if !isRetire && !syncDisabled.Peek() && !ui.Untrack(readReadOnly) && !st.invalid && st.manualDraft {
				st.normalizeDraftResolved(colSig.Peek(), nativeTheme(tokens.Peek()))
				st.bump()
			}
			if st.gamutClamped {
				st.gamutClamped = false
				st.bump()
			}
		}
		wantPop := st.open && !isRetire && !ui.Untrack(ownDisabled) && !probe.IsDisabledSync() && !winHidden.Peek() && (!seenInView || trigInView.Peek())
		setPopOpen(wantPop)
		if reportedOpen != st.open {
			reportedOpen = st.open
			if fn := ui.Untrack(readOnOpenChange); fn != nil {
				fn(st.open)
				// Reconcile if OnOpenChange synchronously changed st.open.
				if st.open != reportedOpen {
					reportedOpen = st.open
					wantNow := st.open && !isRetire && !ui.Untrack(ownDisabled) && !probe.IsDisabledSync() && !winHidden.Peek() && (!seenInView || trigInView.Peek())
					setPopOpen(wantNow)
				}
			}
		}
	}

	probe.IsOpen = func() bool {
		return ui.Untrack(activeState).open
	}
	probe.Close = func() {
		if alive && ui.Untrack(activeState).open {
			setPickerOpen(false, true)
		}
	}

	trigGuard := mount.GuardPress(trigger, probe, func() uint64 { return triggerSessionGen }, func() bool {
		return ui.Untrack(ownDisabled) || winHidden.Peek()
	})
	trigger.OnClick(func() {
		if !alive || !trigGuard.AllowClick() || winHidden.Peek() {
			return
		}
		retired = false
		st := ui.Untrack(activeState)
		setPickerOpen(!st.open, false)
	})

	type syncSnap struct {
		rawSt     *State
		rawCol    *ui.Signal[s.Color]
		st        *State
		colSig    *ui.Signal[s.Color]
		col       s.Color
		resolved  colorcore.RGBA8
		stOpen    bool
		stFmt     Format
		stRev     uint64
		ownDis    bool
		probeDis  bool
		winHidden bool
		inView    bool
	}
	readers.WatchSnapshot(func() syncSnap {
		rawSt := readRawState()
		rawCol := readRawColor()
		st := activeState()
		colSig := activeColor()
		col := colSig.Get()
		tok := tokens.Get()
		st.ensureSignals()
		rev := st.rev.Get()
		return syncSnap{
			rawSt:     rawSt,
			rawCol:    rawCol,
			st:        st,
			colSig:    colSig,
			col:       col,
			resolved:  toCoreRGBAResolved(nativeTheme(tok), col),
			stOpen:    st.open,
			stFmt:     st.format,
			stRev:     rev,
			ownDis:    ownDisabled(),
			probeDis:  probe.Get(),
			winHidden: winHidden.Get(),
			inView:    trigInView.Get(),
		}
	}, func(next, prev syncSnap) {
		if !alive {
			return
		}
		if next.inView {
			seenInView = true
		}
		if next.rawSt != curRawState || next.rawCol != curRawColor {
			triggerSessionGen++
			curRawState = next.rawSt
			curRawColor = next.rawCol
		}
		native := nativeTheme(tokens.Peek())
		stateSwapped := next.st != curState
		colorSwapped := next.colSig != curColorSig
		if stateSwapped || colorSwapped {
			if ui.Untrack(func() bool { return c.KeyDown(ui.KeyEscape) }) {
				swappedDuringEscape = true
				c.Post(func() {
					if alive {
						swappedDuringEscape = false
					}
				})
			}
			if bodyOwnerBox.Valid() {
				bodyOwnerBox.Disabled(true)
			}
			curState = next.st
			curColorSig = next.colSig
			rebound := curState.bindResolved(curColorSig, native)
			if stateSwapped || rebound {
				curState.bump()
				bodyKeySig.Set(bodyKeySig.Peek() + 1)
			}
		} else {
			if curState.syncResolved(next.col, native, next.col != prev.col) {
				curState.bump()
			}
		}

		leftView := !next.inView && prev.inView
		if (next.ownDis || probe.IsDisabledSync() || next.winHidden || leftView) && curState.open {
			setPickerOpen(false, true)
			return
		}

		if curState.open {
			retired = false
			if next.probeDis || probe.Peek() {
				probe.Repaint()
			}
		}

		if !curState.open && reportedOpen {
			// Direct host close via st.SetOpen(false).
			if bodyOwnerBox.Valid() {
				bodyOwnerBox.Disabled(true)
			}
			curState.clearInteraction()
			bodyKeySig.Set(bodyKeySig.Peek() + 1)
			if !syncDisabled.Peek() && !ui.Untrack(readReadOnly) && !curState.invalid && curState.manualDraft {
				curState.normalizeDraftResolved(curColorSig.Peek(), native)
				curState.bump()
			}
			if curState.gamutClamped {
				curState.gamutClamped = false
				curState.bump()
			}
		}

		wantPop := curState.open && !next.ownDis && !probe.IsDisabledSync() && !next.winHidden && (!seenInView || next.inView)
		setPopOpen(wantPop)
		if reportedOpen != curState.open {
			reportedOpen = curState.open
			if fn := ui.Untrack(readOnOpenChange); fn != nil {
				fn(curState.open)
				if curState.open != reportedOpen {
					reportedOpen = curState.open
					wantNow := curState.open && !next.ownDis && !probe.IsDisabledSync() && !next.winHidden && (!seenInView || next.inView)
					setPopOpen(wantNow)
				}
			}
		}
	})

	// Detect native PopoverBase outside-press dismissal (popOpen flipping true -> false).
	ui.Watch(popOpen.Get, func(cur, prev bool) {
		if !alive || !prev || cur || cur == lastPopSet {
			return
		}
		lastPopSet = cur
		st := ui.Untrack(activeState)
		if st.open {
			setPickerOpen(false, false)
		}
	})

	checkAvailable := func() bool {
		ui.Flush()
		if !alive || retired || !trigger.Valid() || syncDisabled.Peek() || winHidden.Peek() || (seenInView && !trigInView.Peek()) {
			return false
		}
		if probe.IsDisabledSync() {
			setPickerOpen(false, true)
			return false
		}
		return true
	}

	canAct := func() bool {
		return checkAvailable()
	}
	canEdit := func() bool {
		return !ui.Untrack(readReadOnly) && checkAvailable()
	}

	anchorLayout := overlay.WatchAnchorLayoutWith(ui.NewSignal(trigger), syncDisabled)

	const edgeMargin float32 = 12
	const anchorGap float32 = 6
	const idealPanelH float32 = 376

	ui.PopoverBase(trigger, popOpen, func(panel ui.Element) {
		activePanel = panel
		ui.OnCleanup(func() {
			if activePanel == panel {
				activePanel = ui.Element{}
			}
		})

		panel.Direction(dirReader.Peek())
		ui.Watch(dirReader.Get, func(next, _ ui.Direction) {
			if panel.Valid() {
				panel.Direction(next)
			}
		})

		panel.Label(resolvedLabel)
		panel.MaterialFunc(func() ui.Material {
			return tokens.Get().FloatingMaterial()
		})

		geomMemo := ui.NewMemo(func() [2]float32 {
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
			return [2]float32{pw, maxH}
		})

		panel.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			g := geomMemo.Get()
			edge := tok.Border.Floating
			if tok.HighContrast {
				edge = tok.Border.Control
			}
			base := s.Of(
				tok.FloatingStyle(),
				s.BorderColor(edge),
				s.Direction(s.Vertical),
				s.Width(g[0]),
				s.MaxHeight(g[1]),
				s.MinWidth(0),
				s.Overflow(s.Clip),
			)
			if !reduced.Get() && alive && !retired {
				return s.Of(
					base,
					ui.Animate(panelTransition),
					s.Enter(s.Opacity(0), s.Scale(0.94)),
					s.Exit(s.Opacity(0), s.Scale(0.96)),
				)
			}
			return base
		}))

		// Intercept Escape at the overlay level for two-step draft reset -> close.
		panel.OverlayShortcut(0, ui.KeyEscape, func() {
			if swappedDuringEscape {
				return
			}
			if activePreedit != nil && activePreedit.Marked() {
				return
			}
			if !canAct() {
				return
			}
			st := ui.Untrack(activeState)
			col := ui.Untrack(activeColor).Peek()
			if escapeDraftResolved(st, col, nativeTheme(tokens.Peek())) {
				setPickerOpen(false, false)
				if trigger.Valid() {
					trigger.Focus(ui.FocusOptions{PreventScroll: true})
				}
			}
		})

		ui.ScrollView().Style(
			s.Width(s.Fill),
			s.MinHeight(0),
			s.Dynamic(func() s.Attr {
				maxH := geomMemo.Get()[1]
				return s.MaxHeight(max(float32(44), maxH-2))
			}),
		).Children(func() {
			ui.DynamicOn(bodyKeySig.Get, func(_ uint64) {
				st := ui.Untrack(activeState)
				colSig := ui.Untrack(activeColor)
				bGen := st.bindGen

				ownerBox := ui.Column().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Padding(10),
					s.Gap(10),
				)
				bodyOwnerBox = ownerBox
				ui.OnCleanup(func() {
					if bodyOwnerBox == ownerBox {
						bodyOwnerBox = ui.Element{}
					}
				})

				ownerBox.Children(func() {
					spectrumCanvas(c, st, colSig, bGen, tokens, dirReader, syncDisabled.Get, readReadOnly, reduced, readOnChange, canEdit)

					ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
						channelSlider(c, hueChannel, st, colSig, bGen, tokens, dirReader, syncDisabled.Get, readReadOnly, reduced, readOnChange, canEdit)
						channelSlider(c, opacityChannel, st, colSig, bGen, tokens, dirReader, syncDisabled.Get, readReadOnly, reduced, readOnChange, canEdit)
					})

					preedit := formatAndInputSection(
						c, st, colSig, bGen, tokens,
						syncDisabled.Get, readReadOnly, reduced,
						readOnChange, o.OnFormatChange, probe,
						canAct, canEdit,
						func() {
							setPickerOpen(false, false)
							if trigger.Valid() {
								trigger.Focus(ui.FocusOptions{PreventScroll: true})
							}
						},
					)
					activePreedit = preedit
					ui.OnCleanup(func() {
						if activePreedit == preedit {
							activePreedit = nil
						}
					})

					contrastSection(c, colSig, readBackground, readShowContrast, tokens)

					swatchesStrip(
						c, st, colSig, bGen, tokens, dirReader,
						readSwatches, readMaxSwatches,
						syncDisabled.Get, readReadOnly, reduced,
						readOnChange, o.OnSwatchesChange,
						probe, canEdit,
					)
				})
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: anchorGap, EdgeMargin: edgeMargin})

	// Sentinel owned child registered AFTER PopoverBase so on unmount its
	// OnCleanup runs BEFORE PopoverBase's popLayer, stripping panel s.Exit()
	// immediately and removing the painted popup on the unmount frame with zero ghost.
	mountedSentinel := ui.NewSignal(true)
	ui.Show(mountedSentinel, func() {
		ui.OnCleanup(func() {
			alive = false
			retired = true
			clearPanelExit()
			if st := ui.Untrack(activeState); st != nil {
				st.clearInteraction()
			}
		})
	})

	return trigger
}

func formatAndInputSection(
	c *ui.Context,
	st *State,
	colorSig *ui.Signal[s.Color],
	bindGen uint64,
	tokens ui.Reader[*theme.Tokens],
	readDisabled func() bool,
	readReadOnly func() bool,
	reduced ui.Reader[bool],
	readOnChange func() func(s.Color),
	onFormatChange func(Format),
	probe *paintutil.HostProbe,
	canAct func() bool,
	canEdit func() bool,
	onEscapeClose func(),
) *overlay.PreeditTracker {
	editableFn := func() bool { return !readDisabled() && !readReadOnly() }
	var preedit *overlay.PreeditTracker

	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4)).Children(func() {
		var ed *ui.TextInputElement

		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
			fmtNameFn := func() string {
				return st.Format().String()
			}
			fmtBtn := button.Button(fmtNameFn, button.Options{
				Style: button.Style{
					Size:             button.Compact,
					Variant:          button.Neutral,
					DisabledFunc:     readDisabled,
					ReduceMotionFunc: reduced.Get,
				},
				EndIcon: icons.Repeat(),
			}).Style(s.MinWidth(68), s.Justify(s.SpaceBetween)).
				Label(func() string {
					return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerFormatLabel", nil)
				}).
				Description(fmtNameFn)

			fmtGuard := mount.GuardPress(fmtBtn, probe, nil, func() bool { return ui.Untrack(readDisabled) })
			fmtBtn.OnClick(func() {
				if !fmtGuard.AllowClick() || !canAct() || st.bindGen != bindGen {
					return
				}
				next := st.format.normalized().Next()
				st.format = next
				st.lastFormat = next
				st.normalizeDraftTextResolved(colorSig.Peek(), nativeTheme(tokens.Peek()))
				st.bump()
				if onFormatChange != nil {
					onFormatChange(next)
				}
			})

			hub := overlay.NewInputHub()
			hub.Wrap(func() {
				ed = input.Input(st.draftSig, input.Options{
					Size: theme.ControlSmall,
					LabelFunc: func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerInputLabel", nil)
					},
					ReadOnlyFunc: readReadOnly,
					DisabledFunc: readDisabled,
					InvalidFunc:  st.Invalid,
					MaxLength:    64,
				})
				ed.Element.Style(
					s.FontFeatures("tnum"),
					s.Padding(0, 7),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						fs := tok.Typography.Caption
						if st.Format() == FormatOKLCH {
							fs = 11.5
						}
						return s.FontSize(fs)
					}),
				)
			}).Style(s.Grow(1), s.MinWidth(0))

			preedit = bindDraftKeys(ed, hub, st, colorSig, bindGen, tokens, canAct, onEscapeClose)

			// Normalize valid manual draft on blur without clearing gamutClamped.
			ui.Watch(ed.Element.Focused, func(focused, prev bool) {
				if prev && !focused && ui.Untrack(editableFn) && st.bindGen == bindGen && !st.invalid && st.manualDraft {
					st.normalizeDraftTextResolved(colorSig.Peek(), nativeTheme(tokens.Peek()))
					st.bump()
				}
			})

			ed.OnChange(func() {
				if !ui.Untrack(editableFn) || !canEdit() || st.bindGen != bindGen {
					return
				}
				raw := st.draftSig.Peek()
				st.draft = raw
				st.manualDraft = true
				parsed, err := colorcore.Parse(raw)
				if err != nil {
					st.invalid = true
					st.gamutClamped = false
					st.bump()
					return
				}
				st.invalid = false
				st.gamutClamped = parsed.Clamped

				native := nativeTheme(tokens.Peek())
				prevRGBA := toCoreRGBAResolved(native, colorSig.Peek())
				prevAchromatic := prevRGBA.R == prevRGBA.G && prevRGBA.G == prevRGBA.B
				nextAchromatic := parsed.RGBA.R == parsed.RGBA.G && parsed.RGBA.G == parsed.RGBA.B
				if parsed.HasHue && !(prevAchromatic && nextAchromatic && parsed.ExplicitHue == 0) {
					nextHSV := clampWorkingHSV(parsed.HSV)
					if parsed.RGBA.R == 0 && parsed.RGBA.G == 0 && parsed.RGBA.B == 0 &&
						prevRGBA.R == 0 && prevRGBA.G == 0 && prevRGBA.B == 0 && nextHSV.S == 0 {
						nextHSV.S = st.hsv.S
					}
					st.hsv = nextHSV
				} else {
					st.hsv = colorcore.FromRGBA8WithFallback(parsed.RGBA, st.hsv.H, st.hsv.S)
				}
				st.adoptColorResolved(colorSig, fromCoreRGBA(parsed.RGBA), native, ui.Untrack(readOnChange))
			})

			ed.OnSubmit(func() {
				if !ui.Untrack(editableFn) || !canEdit() || st.bindGen != bindGen {
					return
				}
				if !st.invalid {
					st.normalizeDraftTextResolved(colorSig.Peek(), nativeTheme(tokens.Peek()))
					st.bump()
					n := utf8.RuneCountInString(st.draft)
					ui.Flush()
					ed.SetTextSelection(n, n)
				}
			})
		})

		invalidMemo := ui.NewMemo(st.Invalid)
		clampedOnlyMemo := ui.NewMemo(func() bool {
			return !st.Invalid() && st.Clamped()
		})

		ui.Show(invalidMemo, func() {
			errNode := ui.Text(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerInvalid", nil)
			}).Style(
				s.LineHeight(1.35),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Caption-0.5),
						s.TextColor(tok.Status.Danger.Text),
					)
				}),
			)
			if ed != nil && ed.Valid() {
				ed.Element.ErrorMessage(errNode)
			}
		})

		ui.Show(clampedOnlyMemo, func() {
			noteNode := ui.Text(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerGamutClamped", nil)
			}).Style(
				s.LineHeight(1.35),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Caption-0.5),
						s.TextColor(tok.Text.Muted),
					)
				}),
			)
			if ed != nil && ed.Valid() {
				ed.Element.DescribedBy(noteNode)
			}
		})
	})
	return preedit
}

func contrastSection(
	c *ui.Context,
	colorSig *ui.Signal[s.Color],
	readBackground func() s.Color,
	readShowContrast func() bool,
	tokens ui.Reader[*theme.Tokens],
) {
	visibleMemo := ui.NewMemo(func() bool {
		return readShowContrast() || readBackground().IsSet()
	})

	ui.Show(visibleMemo, func() {
		readingMemo := ui.NewMemo(func() ContrastReading {
			bg := readBackground()
			if !bg.IsSet() {
				return ContrastReading{}
			}
			tok := tokens.Get()
			fg := colorSig.Get()
			if tok != nil && tok.Native != nil {
				bg = paintutil.Color(tok.Native, bg)
				fg = paintutil.Color(tok.Native, fg)
			}
			return Contrast(fg, bg)
		})

		knownMemo := ui.NewMemo(func() bool {
			return readingMemo.Get().Grade != ContrastUnknown && readBackground().IsSet()
		})

		ui.Row().
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.MinHeight(24),
				s.Gap(8),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
			).
			Role(ui.RoleGroup).
			Label(func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerContrastLabel", nil)
			}).
			Children(func() {
				ui.Row().Style(s.MinWidth(0), s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Show(knownMemo, func() {
						swatch := ui.Box().Style(
							s.Width(14),
							s.Height(14),
							s.NoShrink(true),
							s.Dynamic(func() s.Attr {
								return s.Radius(tokens.Get().Radius.Control)
							}),
						).AccessHidden(true)
						type contrastSwatchKey struct {
							tok  *theme.Tokens
							bg   colorcore.RGBA8
							comp colorcore.RGBA8
						}
						readers.WatchSnapshot(func() contrastSwatchKey {
							tok := tokens.Get()
							return contrastSwatchKey{
								tok:  tok,
								bg:   toCoreRGBAResolved(nativeTheme(tok), readBackground()),
								comp: toCoreRGBA(readingMemo.Get().Composited),
							}
						}, func(_, _ contrastSwatchKey) {
							if swatch.Valid() {
								swatch.Repaint()
							}
						})
						swatch.Draw(func(p *ui.Painter, r ui.Rect) {
							tok := paintutil.PaintTokens(tokens.Peek(), p.Theme())
							bg := paintutil.Color(p.Theme(), ui.Untrack(readBackground)).SRGB()
							comp := paintutil.Color(p.Theme(), readingMemo.Peek().Composited).SRGB()
							wellRadius := tok.Radius.Control
							p.Clip(r, wellRadius, func() {
								p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W / 2, H: r.H}, bg, 0)
								p.Fill(ui.Rect{X: r.X + r.W/2, Y: r.Y, W: r.W / 2, H: r.H}, comp, 0)
							})
							p.Border(r, paintutil.Color(p.Theme(), tok.Border.Subtle), 1, wellRadius)
						})
					})
					ui.Text(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerContrastLabel", nil)
					}).Style(
						s.SingleLine(true),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
						}),
					)
				})

				ui.Show(knownMemo, func() {
					ui.Row().Style(s.NoShrink(true), s.Gap(6), s.Align(s.Center)).Children(func() {
						ui.Text(func() string {
							r := readingMemo.Get()
							displayRatio := math.Floor(r.Ratio*100+1e-9) / 100
							return fmt.Sprintf("%.2f:1", displayRatio)
						}).Style(
							s.FontWeight(s.Semibold),
							s.FontFeatures("tnum"),
							s.SingleLine(true),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Primary))
							}),
						)
						ui.Row().Style(
							s.MinHeight(20),
							s.Padding(0, 6),
							s.Align(s.Center),
							s.BorderWidth(1),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								_, tone := contrastBadge(c, readingMemo.Get().Grade, tok)
								return s.Of(
									s.Radius(tok.Radius.Small),
									s.Background(tone.Surface),
									s.BorderColor(tone.Border),
								)
							}),
						).Children(func() {
							ui.Text(func() string {
								tok := tokens.Get()
								gradeText, _ := contrastBadge(c, readingMemo.Get().Grade, tok)
								return gradeText
							}).Style(
								s.FontWeight(s.Semibold),
								s.SingleLine(true),
								s.Dynamic(func() s.Attr {
									tok := tokens.Get()
									_, tone := contrastBadge(c, readingMemo.Get().Grade, tok)
									return s.Of(s.FontSize(tok.Typography.Micro), s.TextColor(tone.Text))
								}),
							)
						})
					})
				})

				unknownMemo := ui.NewMemo(func() bool { return !knownMemo.Get() })
				ui.Show(unknownMemo, func() {
					ui.Text(func() string {
						return i18n.TextFor(i18n.ResolveLocaleIn(c), "colorPickerContrastUnknown", nil)
					}).Style(
						s.SingleLine(true),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
						}),
					)
				})
			})
	})
}

func contrastBadge(c *ui.Context, grade ContrastGrade, tok *theme.Tokens) (string, theme.Tone) {
	loc := i18n.ResolveLocaleIn(c)
	switch grade {
	case ContrastAAA:
		return i18n.TextFor(loc, "colorPickerGradeAAA", nil), tok.Status.Success
	case ContrastAA:
		return i18n.TextFor(loc, "colorPickerGradeAA", nil), tok.Status.Success
	case ContrastAALarge:
		return i18n.TextFor(loc, "colorPickerGradeAALarge", nil), tok.Status.Warning
	default:
		return i18n.TextFor(loc, "colorPickerGradeFail", nil), tok.Status.Danger
	}
}
