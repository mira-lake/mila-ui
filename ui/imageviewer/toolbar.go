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
		if !vc.state.hasLiveImage() {
			return
		}
		reconciled := vc.state.reconcileLiveImageSize()
		if vc.state.core.ApplyCommand(cmd) || reconciled {
			vc.state.bump()
		}
	})
}

func (vc *viewerController) dismissOpening(gen uint64) {
	vc.runForOpening(gen, func() { vc.returnFocusAndDismiss(gen, false) })
}

func (vc *viewerController) dismissOpeningEscape(gen uint64) {
	vc.runForOpening(gen, func() { vc.returnFocusAndDismiss(gen, true) })
}

func (vc *viewerController) returnFocusAndDismiss(gen uint64, fromEscape bool) {
	// The dialog remembers its original opener; unless the opening opted into
	// preserving a prior focused control, focus the live trigger before closing
	// so DialogBase preserves it (and falls back to its original opener if the
	// trigger is missing, hidden, or disabled). Otherwise let DialogBase restore
	// focus to the control that held it before opening.
	vc.wantModalOpen = false
	f := vc.state.focus
	if f == nil {
		f = vc.focus
	}
	var restoredEl ui.Element
	if f != nil && f.returnToTrigger && f.trigger != nil {
		el := f.trigger.element()
		if el.Valid() && f.trigger.focusLive() && ui.Untrack(el.FocusWithin) {
			restoredEl = el
		}
	}
	if !restoredEl.Valid() && f != nil && f.openerEl.Valid() {
		restoredEl = f.openerEl
	}
	if !restoredEl.Valid() && vc.openerEl.Valid() {
		restoredEl = vc.openerEl
	}
	// Returning focus can synchronously open a different image.
	if vc.state.core.IsCurrent(gen) {
		vc.state.Dismiss()
	}
	if fromEscape && !vc.state.IsOpen() {
		vc.armEscapeHold(restoredEl)
	}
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

func (vc *viewerController) armEscapeHold(target ui.Element) {
	if vc.state != nil {
		vc.state.escape.Take()
	}
	c := vc.ctx()
	if vc.alive && c != nil && ui.Untrack(func() bool { return c.KeyDown(ui.KeyEscape) }) {
		vc.escapeHoldTarget = target
		vc.escapeHoldGen.Set(vc.escapeHoldGen.Peek() + 1)
	}
}

func (vc *viewerController) bindModalKeys(panel ui.Element) {
	panel.OnKey(func(k ui.KeyEvent) bool {
		if !vc.alive {
			return false
		}
		gen := vc.flightGenSig.Peek()
		if k.Key == ui.KeyEscape && k.Mods == 0 {
			if k.Repeat || !vc.ownerAvailableNow() || !vc.state.core.IsCurrent(gen) {
				return true
			}
			// A focused child popover takes Escape first. A tooltip leaves
			// focus in the viewer and should not cost another press.
			if !ui.Untrack(panel.FocusWithin) {
				return false
			}
			vc.dismissOpeningEscape(gen)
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
				reconciled := vc.state.reconcileLiveImageSize()
				layout := vc.peekLayout()
				iw, ih := ui.ImageSize(vc.state.item.Image)
				dx, dy := imagecore.PanStepDelta(dir, k.Mods == ui.Shift)
				if vc.state.core.PanBy(dx, dy, iw, ih, layout, false) || reconciled {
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
		if ev.Kind != ui.InputKeyDown || vc.availability.Peek().Hidden {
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
		if cmd != imagecore.CommandNone {
			reconciled := vc.state.reconcileLiveImageSize()
			if vc.state.core.ApplyCommand(cmd) || reconciled {
				vc.state.bump()
			}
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

	// Hand focus off on the shared availability path before Disabled locks out
	// a focused toolbar button so keyboard keys, numpad, KeepFocus stage
	// gestures, and State commands all preserve focus.
	slotFocused := func(slot *handlepool.Slot) bool {
		el := slot.Element()
		return el.Valid() && ui.Untrack(el.Focused)
	}
	var focusHandoffSeq uint64
	hasPrevAvail := false
	var prevAvail, nextAvail toolbarAvail
	readers.Watch(func() bool {
		nextAvail = vc.toolbarAvailSig.Get()
		return hasPrevAvail && nextAvail == prevAvail
	}, func() {
		hadPrev := hasPrevAvail
		prevAvail = nextAvail
		hasPrevAvail = true
		if !hadPrev || !tbAlive || !vc.alive || !vc.state.core.IsCurrent(gen) || !vc.ownerAvailableNow() {
			return
		}
		hasImg := nextAvail.hasImage()
		var fallback *handlepool.Slot
		losingFocus := false
		switch {
		case slotFocused(&zoomOutSlot) && !nextAvail.canZoomOut():
			losingFocus = true
			if nextAvail.canZoomIn() {
				fallback = &zoomInSlot
			}
		case slotFocused(&zoomInSlot) && !nextAvail.canZoomIn():
			losingFocus = true
			if nextAvail.canZoomOut() {
				fallback = &zoomOutSlot
			}
		case slotFocused(&fitSlot) && (!hasImg || nextAvail.fitSelected()):
			losingFocus = true
			if hasImg && !nextAvail.actualSelected() {
				fallback = &actualSlot
			}
		case slotFocused(&actualSlot) && (!hasImg || nextAvail.actualSelected()):
			losingFocus = true
			if hasImg && !nextAvail.fitSelected() {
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

	// Preserve focus inside the modal panel when inline <-> stacked reflow
	// unmounts the focused caller actions branch without stealing external
	// focus or overriding a host blur.
	watchActionsReflow := func(branch ui.Element) {
		focused := ui.Untrack(branch.FocusWithin)
		ui.Effect(func() { focused = branch.FocusWithin() })
		branch.OnFocusLeave(func() { focused = false })
		active, hidden := c.WindowActive(), c.WindowHidden()
		ui.OnCleanup(func() {
			if !focused || !tbAlive || !vc.alive || !vc.wantModalOpen || !vc.state.core.IsCurrent(gen) || !vc.ownerAvailableNow() {
				return
			}
			if !active.Peek() || hidden.Peek() || c.FocusInOverlay() || ui.Untrack(c.Root().FocusWithin) {
				return
			}
			closeSlot.Focus(ui.FocusOptions{PreventScroll: true})
		})
	}

	var row ui.Element
	bar.Children(func() {
		// Shield the stage under the scale and gaps. KeepFocus applies to
		// descendants too, so the controls must sit beside the shield.
		ui.Box().Style(s.Position(s.Absolute), s.Insets(0)).
			KeepFocus().OnPointer(func(ui.PointerEvent) {}).AccessHidden(true)
		row = ui.Row().Key("toolbar-primary").Style(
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
				func() bool { return !vc.toolbarAvailSig.Get().canZoomOut() },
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
					_ = vc.toolbarScaleRev.Get()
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
				func() bool { return !vc.toolbarAvailSig.Get().canZoomIn() },
				zoomIn,
			).Key("zoom-in"))

			vc.toolbarDivider(metrics)

			vc.toolbarModeButton(
				c, &fitSlot, "zoom-fit", "imageViewerFit", "imageViewerFitHint",
				func() bool { return vc.toolbarAvailSig.Get().fitSelected() },
				func() bool { a := vc.toolbarAvailSig.Get(); return !a.hasImage() || a.fitSelected() },
				fit,
			)

			vc.toolbarModeButton(
				c, &actualSlot, "zoom-actual", "imageViewerActual", "imageViewerActualHint",
				func() bool { return vc.toolbarAvailSig.Get().actualSelected() },
				func() bool { a := vc.toolbarAvailSig.Get(); return !a.hasImage() || a.actualSelected() },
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
					watchActionsReflow(actionsRow)
					actionsRow.Children(vc.opts.Actions)
				})
			}

			vc.toolbarDivider(metrics)

			suppressCloseTip := ui.NewSignal(true).OwnedWrite()
			closeLabel := i18n.Live(c, "imageViewerClose")
			closeBtn := overlaychrome.CloseButton(c, "imageViewerClose", dismiss).
				Key("viewer-close").
				OnKey(mount.RepeatActivation).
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
			mount.IgnoreInheritedRepeat(closeBtn)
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
				watchActionsReflow(stackedRow)
				stackedRow.Children(vc.opts.Actions)
			})
		}
	})

	// Passive geometry probe checks committed toolbar clearance (for wrapped or
	// stacked bars) and LTR/RTL single-row overflow without scheduling extra
	// frames when the standard single-row bar fits within default clearance.
	clearancePostPending := false
	var stackedWidth, stackedHeight, measuredAt float32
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
		if !hasActions || overflowPostPending {
			return
		}
		w := vc.winSize.Peek().Width
		if inlineActions.Peek() {
			measuredAt = 0
			cr := closeSlot.Bounds()
			ar := vc.inlineActionsSlot.Bounds()
			if br.W <= 0 || cr.W <= 0 || ar.W <= 0 {
				return
			}
			m := imagecore.ComputeToolbarMetrics(w)
			rtl := vc.dirSig.Peek() == ui.RightToLeft
			if !overflow.RecordOverflow(w, toCoreRect(br), toCoreRect(cr), toCoreRect(ar), m.MaxBarW, rtl) {
				return
			}
		} else {
			// Retry inline layout only when the stacked content shrinks at a
			// stable window width. Resizing still uses the width hysteresis.
			if !row.Valid() {
				return
			}
			ar := vc.stackedActionsSlot.Bounds()
			width := ar.W + row.Bounds().W
			shrank := measuredAt == w && (width < stackedWidth-0.5 || br.H < stackedHeight-0.5)
			measuredAt, stackedWidth, stackedHeight = w, width, br.H
			if !shrank {
				return
			}
			overflow = imagecore.ToolbarOverflow{}
		}
		overflowPostPending = true
		if cx := vc.ctx(); cx != nil {
			cx.Post(func() {
				overflowPostPending = false
				if tbAlive {
					overflowTick.Set(overflowTick.Peek() + 1)
				}
			})
		}
	})
}

func (vc *viewerController) toolbarIconButton(c *ui.Context, icon *ui.SVG, labelKey string, disabledFn func() bool, onClick func()) ui.Element {
	btn := button.IconButton(i18n.Live(c, labelKey), icon, button.Style{
		Variant: button.Quiet,
		Size:    button.Small,
	}).Style(s.NoShrink(true))
	mount.IgnoreInheritedRepeat(btn)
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
	}).Key(key).OnKey(mount.RepeatActivation).Style(
		s.NoShrink(true),
		s.FocusVisible(s.ZIndex(1)),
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
	mount.IgnoreInheritedRepeat(btn)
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
