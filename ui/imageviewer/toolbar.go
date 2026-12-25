package imageviewer

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlaychrome"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (vc *viewerController) runForOpening(gen uint64, fn func()) {
	if !vc.alive || !vc.state.core.IsCurrent(gen) || !vc.ownerAvailableNow() {
		return
	}
	fn()
}

func (vc *viewerController) zoomForOpening(gen uint64, cmd imagecore.Command) {
	vc.runForOpening(gen, func() {
		if vc.state.hasLiveImage() && vc.state.core.ApplyCommand(cmd) {
			vc.state.bump()
		}
	})
}

func (vc *viewerController) dismissOpening(gen uint64) {
	vc.runForOpening(gen, func() {
		// The dialog remembers its original opener; the live occurrence may have
		// changed. Focus the live replacement trigger before closing so
		// DialogBase preserves it (and falls back to its original opener if
		// trigger is missing, hidden, or disabled).
		vc.wantModalOpen = false
		if trigger := vc.state.item.Trigger; trigger != nil {
			trigger.focusLive()
		}
		vc.state.Dismiss()
	})
}

func (vc *viewerController) allowViewerShortcuts() bool {
	c := vc.ctx()
	if c == nil || c.FocusTakesText() {
		return false
	}
	if vc.inlineActionsSlot.Valid() && ui.Untrack(vc.inlineActionsSlot.Element().FocusWithin) {
		return false
	}
	if vc.stackedActionsSlot.Valid() && ui.Untrack(vc.stackedActionsSlot.Element().FocusWithin) {
		return false
	}
	if vc.modalPanel.Valid() && !ui.Untrack(vc.modalPanel.FocusWithin) {
		return false
	}
	return true
}

func (vc *viewerController) bindModalKeys(panel ui.Element) {
	panel.OnKey(func(k ui.KeyEvent) bool {
		if !vc.alive {
			return false
		}
		gen := vc.flightGenSig.Peek()
		if k.Key == ui.KeyEscape && k.Mods == 0 {
			if !vc.ownerAvailableNow() {
				// Swallow Escape while disabled so DialogBase's layerEscape
				// cannot dismiss a disabled viewer.
				return true
			}
			vc.dismissOpening(gen)
			return true
		}
		if !vc.state.core.IsCurrent(gen) || !vc.ownerAvailableNow() || !vc.allowViewerShortcuts() {
			return false
		}
		// Zoom shortcuts.
		if vc.state.hasLiveImage() {
			switch {
			case k.Key == ui.KeyEqual && (k.Mods == 0 || k.Mods == ui.Shift):
				vc.zoomForOpening(gen, imagecore.CommandZoomIn)
				return true
			case k.Key == ui.KeyMinus && k.Mods == 0:
				vc.zoomForOpening(gen, imagecore.CommandZoomOut)
				return true
			case k.Key == ui.Key0 && k.Mods == 0:
				vc.zoomForOpening(gen, imagecore.CommandFit)
				return true
			case k.Key == ui.Key1 && k.Mods == 0:
				vc.zoomForOpening(gen, imagecore.CommandActualSize)
				return true
			}
		}
		// Pan shortcuts (Arrow and Shift+Arrow).
		if k.Mods == 0 || k.Mods == ui.Shift {
			var dir imagecore.PanDirection
			isArrow := true
			switch k.Key {
			case ui.KeyLeft:
				dir = imagecore.PanLeft
			case ui.KeyRight:
				dir = imagecore.PanRight
			case ui.KeyUp:
				dir = imagecore.PanUp
			case ui.KeyDown:
				dir = imagecore.PanDown
			default:
				isArrow = false
			}
			if isArrow && vc.state.hasLiveImage() {
				layout := vc.peekLayout()
				iw, ih := ui.ImageSize(vc.state.item.Image)
				dx, dy := imagecore.PanStepDelta(dir, k.Mods == ui.Shift)
				if vc.state.core.PanBy(dx, dy, iw, ih, layout, false) {
					vc.state.bump()
					return true
				}
			}
		}
		return false
	})

	// Observe competing pointer cancellation/secondary presses across modal
	// controls (clearing any active stage drag cleanly) and physical numpad
	// shortcuts when focus is on the stage, panel, or built-in toolbar controls.
	mount.ObserveInput(panel, func(ev ui.InputEvent) {
		if !vc.alive {
			return
		}
		if (ev.Kind == ui.InputPointerDown && ev.Button != 0) ||
			(ev.Kind == ui.InputPointerUp && ev.Canceled) {
			if vc.cancelStageDrag != nil {
				vc.cancelStageDrag()
			}
			return
		}
		if ev.Kind != ui.InputKeyDown || vc.winHidden.Peek() {
			return
		}
		key, dup := numpadCodeKey(ev.Code, ev.Key)
		if key == imagecore.NumpadNone {
			return
		}
		gen := vc.flightGenSig.Peek()
		if !vc.state.core.IsCurrent(gen) || !vc.state.hasLiveImage() || !vc.ownerAvailableNow() || !vc.allowViewerShortcuts() {
			return
		}
		cmd := imagecore.ResolveNumpadCommand(key, ev.Mods != 0, dup)
		if cmd != imagecore.CommandNone && vc.state.core.ApplyCommand(cmd) {
			vc.state.bump()
		}
	})
}

func (vc *viewerController) mountToolbar(gen uint64) {
	c := vc.ctx()
	var overflow imagecore.ToolbarOverflow
	var zoomOutSlot, zoomInSlot, fitSlot, actualSlot, closeSlot handlepool.Slot
	overflowTick := ui.NewSignal[uint64](0).OwnedWrite()
	overflowPostPending := false
	tbAlive := true
	ui.OnCleanup(func() {
		tbAlive = false
		zoomOutSlot.Release()
		zoomInSlot.Release()
		fitSlot.Release()
		actualSlot.Release()
		closeSlot.Release()
	})

	metrics := readers.MemoFunc(func() *imagecore.ToolbarMetrics {
		return new(imagecore.ComputeToolbarMetrics(vc.winSize.Get().Width))
	}, func(a, b *imagecore.ToolbarMetrics) bool { return *a == *b })

	hasActions := vc.opts.Actions != nil
	stacked := ui.NewMemo(func() bool {
		if !hasActions {
			return false
		}
		w := vc.winSize.Get().Width
		_ = overflowTick.Get()
		return overflow.ResolveStacked(w, true)
	})

	bar := ui.Column().Key("iv-tb-"+vc.state.core.InstanceKey()+"-"+strconv.FormatUint(gen, 16)).Style(
		s.Position(s.Absolute),
		s.Dynamic(func() s.Attr {
			m := metrics.Get()
			return s.Of(
				s.Top(m.PadY),
				s.InsetEnd(m.PadX),
				s.MaxWidth(m.MaxBarW),
				s.Padding(4, m.BarPadX),
			)
		}),
		s.MinWidth(0),
		s.Gap(4),
		s.Align(s.End),
	)
	paintutil.FloatingSurface(bar, vc.tokens)

	const (
		availCanZoomOut uint8 = 1 << iota
		availCanZoomIn
		availFitSelected
		availActualSelected
		availHasImage
	)
	availBits := ui.NewMemo(func() uint8 {
		_ = vc.toolbarRev.Get()
		l := vc.peekLayout()
		a := vc.state.core.ToolbarAvailability(l.HasImage, l.Scale)
		var bits uint8
		if a.CanZoomOut {
			bits |= availCanZoomOut
		}
		if a.CanZoomIn {
			bits |= availCanZoomIn
		}
		if a.FitSelected {
			bits |= availFitSelected
		}
		if a.ActualSelected {
			bits |= availActualSelected
		}
		if l.HasImage {
			bits |= availHasImage
		}
		return bits
	})

	// Hand focus off on the shared availability path before Disabled locks out
	// a focused toolbar button so keyboard keys, numpad, KeepFocus stage
	// gestures, and State commands all preserve focus.
	slotFocused := func(slot *handlepool.Slot) bool {
		el := slot.Element()
		return el.Valid() && ui.Untrack(el.Focused)
	}
	var focusHandoffSeq uint64
	hasPrevAvail := false
	var prevAvail, nextAvail uint8
	readers.Watch(func() bool {
		nextAvail = availBits.Get()
		return hasPrevAvail && nextAvail == prevAvail
	}, func() {
		hadPrev := hasPrevAvail
		prevAvail = nextAvail
		hasPrevAvail = true
		if !hadPrev || !tbAlive || !vc.alive || !vc.state.core.IsCurrent(gen) || !vc.ownerAvailableNow() {
			return
		}
		hasImg := nextAvail&availHasImage != 0
		var fallback *handlepool.Slot
		losingFocus := false
		switch {
		case slotFocused(&zoomOutSlot) && nextAvail&availCanZoomOut == 0:
			losingFocus = true
			if nextAvail&availCanZoomIn != 0 {
				fallback = &zoomInSlot
			}
		case slotFocused(&zoomInSlot) && nextAvail&availCanZoomIn == 0:
			losingFocus = true
			if nextAvail&availCanZoomOut != 0 {
				fallback = &zoomOutSlot
			}
		case slotFocused(&fitSlot) && (!hasImg || nextAvail&availFitSelected != 0):
			losingFocus = true
			if hasImg && nextAvail&availActualSelected == 0 {
				fallback = &actualSlot
			}
		case slotFocused(&actualSlot) && (!hasImg || nextAvail&availActualSelected != 0):
			losingFocus = true
			if hasImg && nextAvail&availFitSelected == 0 {
				fallback = &fitSlot
			}
		}
		if !losingFocus {
			return
		}
		if fallback != nil && fallback.Focus(ui.FocusOptions{PreventScroll: true}) {
			return
		}
		closeSlot.Focus(ui.FocusOptions{PreventScroll: true})
		if fallback == nil {
			return
		}
		focusHandoffSeq++
		seq := focusHandoffSeq
		c.Post(func() {
			if !tbAlive || !vc.alive || focusHandoffSeq != seq || !vc.state.core.IsCurrent(gen) || !vc.ownerAvailableNow() {
				return
			}
			if vc.modalPanel.Valid() && ui.Untrack(vc.modalPanel.FocusWithin) && !slotFocused(&closeSlot) {
				return
			}
			if !fallback.Focus(ui.FocusOptions{PreventScroll: true}) {
				closeSlot.Focus(ui.FocusOptions{PreventScroll: true})
			}
		})
	})

	zoomOut := func() { vc.zoomForOpening(gen, imagecore.CommandZoomOut) }
	zoomIn := func() { vc.zoomForOpening(gen, imagecore.CommandZoomIn) }
	fit := func() { vc.zoomForOpening(gen, imagecore.CommandFit) }
	actualSize := func() { vc.zoomForOpening(gen, imagecore.CommandActualSize) }
	dismiss := func() { vc.dismissOpening(gen) }

	inlineActions := ui.NewMemo(func() bool { return hasActions && !stacked.Get() })

	bar.Children(func() {
		row := ui.Row().Key("toolbar-primary").Style(
			s.MaxWidth(s.Percent(100)),
			s.MinWidth(0),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				m := metrics.Get()
				if !hasActions || stacked.Get() {
					return s.Of(s.Gap(m.BarGap), s.Wrap(true), s.Justify(s.End))
				}
				return s.Of(s.Gap(m.BarGap), s.Wrap(false), s.Justify(s.Start))
			}),
		)
		row.Children(func() {
			zoomOutSlot.Bind(vc.toolbarIconButton(
				c, icons.ZoomOut(), "imageViewerZoomOut",
				func() bool { return availBits.Get()&availCanZoomOut == 0 },
				zoomOut,
			).Key("zoom-out"))

			ui.Box().Style(
				s.MinWidth(func() float32 { return metrics.Get().PercentMinW }),
				s.Height(28),
				s.NoShrink(true),
				s.Padding(0, 4),
				s.Align(s.Center),
				s.Justify(s.Center),
			).Children(func() {
				ui.Text(func() string {
					_ = vc.toolbarRev.Get()
					l := vc.peekLayout()
					return vc.state.core.ScalePercent(l.HasImage, l.Scale)
				}).Style(
					paintutil.CaptionSize(vc.tokens),
					s.FontWeight(s.Medium),
					s.FontFeatures("tnum"),
					paintutil.PrimaryText(vc.tokens),
					s.SingleLine(true),
				)
			})

			zoomInSlot.Bind(vc.toolbarIconButton(
				c, icons.ZoomIn(), "imageViewerZoomIn",
				func() bool { return availBits.Get()&availCanZoomIn == 0 },
				zoomIn,
			).Key("zoom-in"))

			vc.toolbarDivider(metrics)

			vc.toolbarModeButton(
				c, &fitSlot, "zoom-fit", "imageViewerFit", "imageViewerFitHint",
				func() bool { return availBits.Get()&availFitSelected != 0 },
				func() bool { b := availBits.Get(); return b&availHasImage == 0 || b&availFitSelected != 0 },
				fit,
			)

			vc.toolbarModeButton(
				c, &actualSlot, "zoom-actual", "imageViewerActual", "imageViewerActualHint",
				func() bool { return availBits.Get()&availActualSelected != 0 },
				func() bool { b := availBits.Get(); return b&availHasImage == 0 || b&availActualSelected != 0 },
				actualSize,
			)

			if hasActions {
				ui.Show(inlineActions.Get, func() {
					vc.toolbarDivider(metrics)
					actionsRow := ui.Row().Key("caller-actions").Style(
						s.MinWidth(0),
						s.NoShrink(true),
						s.Gap(func() float32 { return metrics.Get().BarGap }),
						s.Align(s.Center),
					)
					vc.inlineActionsSlot.Bind(actionsRow)
					actionsRow.Children(vc.opts.Actions)
				})
			}

			vc.toolbarDivider(metrics)

			suppressCloseTip := ui.NewSignal(true).OwnedWrite()
			closeLabel := i18n.Live(c, "imageViewerClose")
			closeBtn := overlaychrome.CloseButton(c, "imageViewerClose", dismiss).
				Key("viewer-close").
				Style(s.NoShrink(true)).
				AutoFocus(ui.FocusOptions{PreventScroll: true}).
				Tooltip(func() string {
					if suppressCloseTip.Get() {
						return ""
					}
					return closeLabel()
				}).
				OnHover(func(in bool) {
					if in && suppressCloseTip.Peek() {
						suppressCloseTip.Set(false)
					}
				}).
				OnFocus(func(focused bool) {
					if !focused && suppressCloseTip.Peek() {
						suppressCloseTip.Set(false)
					}
				})
			closeSlot.Bind(closeBtn)
			if vc.modalPanel.Valid() && !ui.Untrack(vc.modalPanel.FocusWithin) {
				closeBtn.Focus(ui.FocusOptions{PreventScroll: true})
			}
		})

		if hasActions {
			ui.Show(stacked.Get, func() {
				divider.Divider(divider.Options{Hairline: true, Decorative: true})
				stackedRow := ui.Row().Key("caller-actions-stacked").Style(
					s.MaxWidth(s.Percent(100)),
					s.MinWidth(0),
					s.Gap(func() float32 { return metrics.Get().BarGap }),
					s.Align(s.Center),
					s.Wrap(true),
					s.Justify(s.End),
				)
				vc.stackedActionsSlot.Bind(stackedRow)
				stackedRow.Children(vc.opts.Actions)
			})
		}
	})

	// Passive geometry probe checks committed toolbar clearance (for wrapped or
	// stacked bars) and LTR/RTL single-row overflow without scheduling extra
	// frames when the standard single-row bar fits within default clearance.
	clearancePostPending := false
	bar.DrawOver(func(_ *ui.Painter, br ui.Rect) {
		if !tbAlive {
			return
		}
		if br.H > 0 {
			needed := float32(0)
			if clearance := float32(int(br.Y + br.H + 14.5)); clearance > 64 {
				needed = clearance
			}
			if needed != vc.toolbarClearanceSig.Peek() && !clearancePostPending {
				clearancePostPending = true
				if cx := vc.ctx(); cx != nil {
					cx.Post(func() {
						clearancePostPending = false
						if tbAlive && vc.alive && vc.state.core.IsCurrent(gen) {
							vc.toolbarClearanceSig.Set(needed)
						}
					})
				}
			}
		}
		if !hasActions || !inlineActions.Peek() {
			return
		}
		cr := closeSlot.Bounds()
		ar := vc.inlineActionsSlot.Bounds()
		if br.W <= 0 || cr.W <= 0 || ar.W <= 0 {
			return
		}
		w := vc.winSize.Peek().Width
		m := imagecore.ComputeToolbarMetrics(w)
		rtl := vc.dirSig.Peek() == ui.RightToLeft
		if overflow.RecordOverflow(w, toCoreRect(br), toCoreRect(cr), toCoreRect(ar), m.MaxBarW, rtl) && !overflowPostPending {
			overflowPostPending = true
			if cx := vc.ctx(); cx != nil {
				cx.Post(func() {
					overflowPostPending = false
					if tbAlive {
						overflowTick.Set(overflowTick.Peek() + 1)
					}
				})
			}
		}
	})
}

func (vc *viewerController) toolbarIconButton(c *ui.Context, icon *ui.SVG, labelKey string, disabledFn func() bool, onClick func()) ui.Element {
	btn := button.IconButton(i18n.Live(c, labelKey), icon, button.Style{
		Variant: button.Quiet,
		Size:    button.Small,
	}).Style(s.NoShrink(true))
	if disabledFn != nil {
		btn.Disabled(disabledFn)
	}
	if onClick != nil {
		mount.BindGuardedClick(btn, nil, onClick)
	}
	return btn
}

func (vc *viewerController) toolbarModeButton(c *ui.Context, slot *handlepool.Slot, key, textKey, labelKey string, selectedFn, disabledFn func() bool, onClick func()) {
	btn := button.Button(i18n.Live(c, textKey), button.Options{
		Style: button.Style{
			Variant: button.Quiet,
			Size:    button.Small,
		},
	}).Key(key).Style(
		s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			if !selectedFn() {
				return s.Attr{}
			}
			tok := vc.tokens.Get()
			return s.Disabled(
				s.Background(tok.Disabled.Surface),
				s.BorderColor(tok.Disabled.Border),
				s.TextColor(tok.Disabled.Text),
			)
		}),
	).Label(i18n.Live(c, labelKey))
	if slot != nil {
		slot.Bind(btn)
	}
	if disabledFn != nil {
		btn.Disabled(disabledFn)
	}
	if onClick != nil {
		mount.BindGuardedClick(btn, nil, onClick)
	}
}

func (vc *viewerController) toolbarDivider(metrics ui.Reader[*imagecore.ToolbarMetrics]) {
	ui.Box().Style(
		s.Width(theme.BorderWidthBase),
		s.Height(16),
		s.NoShrink(true),
		s.Dynamic(func() s.Attr {
			return s.Margin(0, metrics.Get().DividerMargin)
		}),
		s.Background(func() s.Color { return vc.tokens.Get().Border.Hairline }),
	).AccessHidden(true)
}

func numpadCodeKey(code ui.KeyCode, key ui.Key) (imagecore.NumpadKey, bool) {
	switch code {
	case ui.CodeNumpadAdd:
		return imagecore.NumpadAdd, key == ui.KeyEqual
	case ui.CodeNumpadSubtract:
		return imagecore.NumpadSubtract, key == ui.KeyMinus
	case ui.CodeNumpad0:
		return imagecore.Numpad0, key == ui.Key0
	case ui.CodeNumpad1:
		return imagecore.Numpad1, key == ui.Key1
	default:
		return imagecore.NumpadNone, false
	}
}
