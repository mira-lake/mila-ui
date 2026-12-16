package colorpicker

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
// Chain Element.Disabled on the returned element to disable the picker.
type Options struct {
	// Label sets the accessible name and visible caption of the color well trigger and popup.
	Label prop.Text
	// Background returns the opaque backdrop color used to compute live WCAG contrast when ShowContrast is true.
	Background func() s.Color
	// ShowContrast displays the live WCAG contrast ratio and grade section inside the picker popup.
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

	alive := true
	retired := false
	popOpen := ui.NewSignal(false)
	panelGen := ui.NewSignal[uint64](1).OwnedWrite()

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
	isDisabledNow := func() bool {
		return !hasColor || paintutil.DisabledNow(trigger, disProbe)
	}

	// Bind initial state synchronously using the mounted theme so Frame 1
	// reflects the resolved color, working HSV, draft, and open state.
	st.mountColor(colSig, nativeTheme(tokens.Peek()))

	// Configure focus ring reactively on theme changes.
	tokens.Peek().ConfigureFocusRing(trigger, false)
	ui.Watch(func() uint64 { return paintutil.TokenStamp(tokens.Get()) }, func(_, _ uint64) {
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
				paintutil.TokenStamp(tok),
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
	seenInView := false

	// Track active panel element so unmount/retirement clears Exit immediately.
	var activePanel ui.Element
	var bodyOwnerBox ui.Element
	clearPanelExit := func() {
		if activePanel.Valid() {
			activePanel.Style(s.Exit(), ui.Animate(nil))
		}
	}

	var activePreedit *overlay.PreeditTracker
	reportedOpen := st.open
	var lastPopSet bool
	mountedDuringEscape := ui.Untrack(func() bool { return c.KeyDown(ui.KeyEscape) })
	if mountedDuringEscape {
		c.Post(func() {
			if alive {
				mountedDuringEscape = false
			}
		})
	}

	setPopOpen := func(want bool) {
		lastPopSet = want
		if popOpen.Peek() == want {
			return
		}
		popOpen.Set(want)
	}

	setPickerOpen := func(next bool, isRetire bool) {
		if isRetire {
			retired = true
			clearPanelExit()
			if bodyOwnerBox.Valid() {
				bodyOwnerBox.Disabled(true)
			}
			panelGen.Set(panelGen.Peek() + 1)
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
				panelGen.Set(panelGen.Peek() + 1)
			}
			if !isRetire && !isDisabledNow() && !ui.Untrack(readReadOnly) && !st.invalid && st.manualDraft {
				st.normalizeDraftResolved(colSig.Peek(), nativeTheme(tokens.Peek()))
				st.bump()
			}
			if st.gamutClamped {
				st.gamutClamped = false
				st.bump()
			}
		}
		wantPop := st.open && !isRetire && !isDisabledNow() && !winHidden.Peek() && (!seenInView || trigInView.Peek())
		setPopOpen(wantPop)
		if reportedOpen != st.open {
			reportedOpen = st.open
			if o.OnOpenChange != nil {
				o.OnOpenChange(st.open)
				// Reconcile if OnOpenChange synchronously changed st.open.
				if st.open != reportedOpen {
					reportedOpen = st.open
					wantNow := st.open && !isRetire && !isDisabledNow() && !winHidden.Peek() && (!seenInView || trigInView.Peek())
					setPopOpen(wantNow)
				}
			}
		}
	}

	mount.BindRootGuardedClick(trigger, func() bool {
		return alive && hasColor && !isDisabledNow() && !winHidden.Peek()
	}, func() {
		retired = false
		setPickerOpen(!st.open, false)
	})

	prevRawColor := colSig.Peek()
	prevInView := false
	ui.Watch(func() [4]uint64 {
		tok := tokens.Get()
		col := colSig.Get()
		rev := st.rev.Get()
		var flags uint64
		if st.open {
			flags |= 1 << 0
		}
		if isDisabled() {
			flags |= 1 << 1
		}
		if winHidden.Get() {
			flags |= 1 << 2
		}
		if trigInView.Get() {
			flags |= 1 << 3
		}
		flags |= uint64(st.format) << 4
		return [4]uint64{
			paintutil.TokenStamp(tok),
			packRGBA8(toCoreRGBAResolved(nativeTheme(tok), col)),
			rev,
			flags,
		}
	}, func(next, _ [4]uint64) {
		if !alive {
			return
		}
		inView := (next[3] & (1 << 3)) != 0
		dis := (next[3] & (1 << 1)) != 0
		hidden := (next[3] & (1 << 2)) != 0
		if inView {
			seenInView = true
		}
		leftView := !inView && prevInView
		prevInView = inView

		curRaw := colSig.Peek()
		rawChanged := curRaw != prevRawColor
		prevRawColor = curRaw
		native := nativeTheme(tokens.Peek())
		if st.syncResolved(curRaw, native, rawChanged) {
			st.bump()
		}

		disNow := !hasColor || paintutil.DisabledNow(trigger, disProbe)
		if (disNow || hidden || leftView) && st.open {
			setPickerOpen(false, true)
			return
		}
		if st.open {
			retired = false
			if dis && trigger.Valid() {
				trigger.Repaint()
			}
		}
		if !st.open && reportedOpen {
			// Direct host close via st.SetOpen(false) or st.Dismiss().
			if bodyOwnerBox.Valid() {
				bodyOwnerBox.Disabled(true)
			}
			panelGen.Set(panelGen.Peek() + 1)
			if !disNow && !ui.Untrack(readReadOnly) && !st.invalid && st.manualDraft {
				st.normalizeDraftResolved(colSig.Peek(), native)
				st.bump()
			}
			if st.gamutClamped {
				st.gamutClamped = false
				st.bump()
			}
		}

		wantPop := st.open && !disNow && !hidden && (!seenInView || inView)
		setPopOpen(wantPop)
		if reportedOpen != st.open {
			reportedOpen = st.open
			if o.OnOpenChange != nil {
				o.OnOpenChange(st.open)
				if st.open != reportedOpen {
					reportedOpen = st.open
					wantNow := st.open && !disNow && !hidden && (!seenInView || inView)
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
		if st.open {
			setPickerOpen(false, false)
		}
	})

	checkAvailable := func() bool {
		ui.Flush()
		if !alive || retired || !trigger.Valid() || !hasColor || winHidden.Peek() || (seenInView && !trigInView.Peek()) {
			return false
		}
		if paintutil.DisabledNow(trigger, disProbe) {
			setPickerOpen(false, true)
			return false
		}
		return true
	}

	canAct := func() bool {
		return checkAvailable()
	}

	anchorLayout := overlay.WatchAnchorLayoutWith(ui.NewSignal(trigger), effDisabled)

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
		paintutil.FloatingSurface(panel, tokens)

		geomMemo := ui.NewMemoFunc(func() *[2]float32 {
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
			return &[2]float32{pw, maxH}
		}, func(a, b *[2]float32) bool { return *a == *b })

		panel.Style(
			s.Direction(s.Vertical),
			s.MinWidth(0),
			s.Overflow(s.Clip),
			s.BorderColor(func() s.Color {
				return tokens.Get().Border.Floating
			}),
			s.Dynamic(func() s.Attr {
				g := geomMemo.Get()
				base := s.Of(s.Width(g[0]), s.MaxHeight(g[1]))
				if !reduced.Get() && alive && !retired && winActive.Get() && !winHidden.Get() {
					return s.Of(
						base,
						ui.Animate(panelTransition),
						s.Enter(s.Opacity(0), s.Scale(0.94)),
						s.Exit(s.Opacity(0), s.Scale(0.96)),
					)
				}
				return s.Of(base, ui.Animate(nil))
			}),
		)

		// Intercept Escape at the overlay level for two-step draft reset -> close.
		panel.OverlayShortcut(0, ui.KeyEscape, func() {
			if mountedDuringEscape {
				return
			}
			if activePreedit != nil && activePreedit.Marked() {
				return
			}
			if !canAct() {
				return
			}
			if escapeDraftResolved(st, colSig.Peek(), nativeTheme(tokens.Peek())) {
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
			ui.DynamicOn(panelGen.Get, func(gen uint64) {
				bodyAct := func() bool {
					return panelGen.Peek() == gen && checkAvailable()
				}
				bodyEdit := func() bool {
					return !ui.Untrack(readReadOnly) && bodyAct()
				}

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
					spectrumCanvas(c, st, colSig, tokens, dirReader, isDisabled, readReadOnly, reduced, o.OnChange, bodyEdit)

					ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6)).Children(func() {
						channelSlider(c, hueChannel, st, colSig, tokens, dirReader, isDisabled, readReadOnly, reduced, o.OnChange, bodyEdit)
						channelSlider(c, opacityChannel, st, colSig, tokens, dirReader, isDisabled, readReadOnly, reduced, o.OnChange, bodyEdit)
					})

					preedit := formatAndInputSection(
						c, st, colSig, tokens,
						isDisabled, readReadOnly,
						o.OnChange, o.OnFormatChange,
						bodyAct, bodyEdit,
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

					contrastSection(c, colSig, o.Background, o.ShowContrast, tokens)

					swatchesStrip(
						c, st, colSig, tokens, dirReader,
						readSwatches, o.MaxSwatches,
						isDisabled, readReadOnly, reduced,
						o.OnChange, o.OnSwatchesChange,
						bodyEdit,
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
			activePanel = ui.Element{}
			bodyOwnerBox = ui.Element{}
			trigger = ui.Element{}
			disProbe = ui.Element{}
		})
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
