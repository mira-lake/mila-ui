package imageviewer

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
		vc.state.Close()
	})
}

func (vc *viewerController) allowViewerShortcuts() bool {
	if vc.c.FocusTakesText() {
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
			if isArrow && vc.state.item.Image != nil {
				layout := vc.layoutSig.Peek()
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
	panel.ObserveInput(func(ev ui.InputEvent) {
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
	var overflow imagecore.ToolbarOverflow
	var closeSlot handlepool.Slot
	overflowTick := ui.NewSignal[uint64](0).OwnedWrite()
	overflowPostPending := false
	tbAlive := true
	ui.OnCleanup(func() { tbAlive = false })

	metrics := ui.NewMemoFunc(func() *imagecore.ToolbarMetrics {
		return new(imagecore.ComputeToolbarMetrics(vc.winSize.Get().Width))
	}, func(a, b *imagecore.ToolbarMetrics) bool { return *a == *b })

	hasActions := ui.NewMemo(func() bool {
		return vc.opts.Get().opts.Actions != nil
	})

	if vc.optsDyn {
		ui.Watch(vc.optsVerSig.Get, func(_, _ uint64) {
			if !tbAlive {
				return
			}
			overflow = imagecore.ToolbarOverflow{}
			overflowTick.Set(overflowTick.Peek() + 1)
		})
	}

	stacked := ui.NewMemo(func() bool {
		w := vc.winSize.Get().Width
		ha := hasActions.Get()
		_ = overflowTick.Get()
		return overflow.ResolveStacked(w, ha)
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
	styleViewerFloating(bar, vc.tokens)

	avail := ui.NewMemoFunc(func() *imagecore.ToolbarAvailability {
		_ = vc.stateRev.Get()
		l := vc.layoutSig.Get()
		return new(vc.state.core.ToolbarAvailability(l.HasImage, l.Scale))
	}, func(a, b *imagecore.ToolbarAvailability) bool { return *a == *b })

	zoomOut := func() { vc.zoomForOpening(gen, imagecore.CommandZoomOut) }
	zoomIn := func() { vc.zoomForOpening(gen, imagecore.CommandZoomIn) }
	fit := func() { vc.zoomForOpening(gen, imagecore.CommandFit) }
	actualSize := func() { vc.zoomForOpening(gen, imagecore.CommandActualSize) }
	dismiss := func() { vc.dismissOpening(gen) }

	inlineActions := ui.NewMemo(func() bool { return hasActions.Get() && !stacked.Get() })

	mountActions := func() {
		if vc.optsDyn {
			ui.DynamicOn(vc.optsVerSig.Get, func(_ uint64) {
				if fn := vc.currentOpts().Actions; fn != nil {
					fn()
				}
			})
			return
		}
		if fn := vc.currentOpts().Actions; fn != nil {
			fn()
		}
	}

	bar.Children(func() {
		row := ui.Row().Key("toolbar-primary").Style(
			s.MaxWidth(s.Percent(100)),
			s.MinWidth(0),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				m := metrics.Get()
				if !hasActions.Get() || stacked.Get() {
					return s.Of(s.Gap(m.BarGap), s.Wrap(true), s.Justify(s.End))
				}
				return s.Of(s.Gap(m.BarGap), s.Wrap(false), s.Justify(s.Start))
			}),
		)
		row.Children(func() {
			vc.toolbarIconButton(
				icons.ZoomOut(), "imageViewerZoomOut",
				func() bool { return !avail.Get().CanZoomOut },
			).Key("zoom-out").OnClick(zoomOut)

			ui.Box().Style(
				s.MinWidth(func() float32 { return metrics.Get().PercentMinW }),
				s.Height(28),
				s.NoShrink(true),
				s.Padding(0, 4),
				s.Align(s.Center),
				s.Justify(s.Center),
			).Children(func() {
				ui.Text(func() string {
					_ = vc.stateRev.Get()
					l := vc.layoutSig.Get()
					return vc.state.core.ScalePercent(l.HasImage, l.Scale)
				}).Style(
					paintutil.CaptionSize(vc.tokens),
					s.FontWeight(s.Medium),
					s.FontFeatures("tnum"),
					paintutil.PrimaryText(vc.tokens),
					s.SingleLine(true),
				)
			})

			vc.toolbarIconButton(
				icons.ZoomIn(), "imageViewerZoomIn",
				func() bool { return !avail.Get().CanZoomIn },
			).Key("zoom-in").OnClick(zoomIn)

			vc.toolbarDivider(metrics)

			vc.toolbarModeButton(
				"imageViewerFit", "imageViewerFitHint",
				func() bool { return avail.Get().FitSelected },
				func() bool { return !vc.layoutSig.Get().HasImage || avail.Get().FitSelected },
			).Key("zoom-fit").OnClick(fit)

			vc.toolbarModeButton(
				"imageViewerActual", "imageViewerActualHint",
				func() bool { return avail.Get().ActualSelected },
				func() bool { return !vc.layoutSig.Get().HasImage || avail.Get().ActualSelected },
			).Key("zoom-actual").OnClick(actualSize)

			ui.Show(inlineActions, func() {
				vc.toolbarDivider(metrics)
				actionsRow := ui.Row().Key("caller-actions").Style(
					s.MinWidth(0),
					s.NoShrink(true),
					s.Gap(func() float32 { return metrics.Get().BarGap }),
					s.Align(s.Center),
				)
				vc.inlineActionsSlot.Bind(actionsRow)
				actionsRow.Children(mountActions)
			})

			vc.toolbarDivider(metrics)

			suppressCloseTip := ui.NewSignal(true).OwnedWrite()
			closeBtn := vc.toolbarIconButton(
				icons.X(), "imageViewerClose",
				nil,
			).Key("viewer-close").AutoFocus(ui.FocusOptions{PreventScroll: true}).Tooltip(func() string {
				if suppressCloseTip.Get() {
					return ""
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(vc.c), "imageViewerClose", nil)
			}).OnHover(func(in bool) {
				if in && suppressCloseTip.Peek() {
					suppressCloseTip.Set(false)
				}
			}).OnFocus(func(focused bool) {
				if !focused && suppressCloseTip.Peek() {
					suppressCloseTip.Set(false)
				}
			}).OnClick(dismiss)
			closeSlot.Bind(closeBtn)
			if vc.modalPanel.Valid() && !ui.Untrack(vc.modalPanel.FocusWithin) {
				closeBtn.Focus(ui.FocusOptions{PreventScroll: true})
			}
		})

		ui.Show(stacked, func() {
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
			stackedRow.Children(mountActions)
		})
	})

	// Passive overflow probe on bar checks committed LTR/RTL single-row bounds
	// and stacks caller actions onto a second row when they would collide.
	bar.DrawOver(func(_ *ui.Painter, br ui.Rect) {
		if !tbAlive || !inlineActions.Peek() {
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
			vc.c.Post(func() {
				overflowPostPending = false
				if tbAlive {
					overflowTick.Set(overflowTick.Peek() + 1)
				}
			})
		}
	})
}

func (vc *viewerController) toolbarIconButton(icon *ui.SVG, labelKey string, disabledFn func() bool) ui.Element {
	st := button.Style{
		Variant:          button.Quiet,
		Size:             button.Small,
		ReduceMotionFunc: vc.effectiveReducedSig.Get,
		DisabledFunc:     disabledFn,
	}
	return button.IconButton(func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(vc.c), labelKey, nil)
	}, icon, st).Style(s.NoShrink(true))
}

func (vc *viewerController) toolbarModeButton(textKey, labelKey string, selectedFn, disabledFn func() bool) ui.Element {
	return button.Button(func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(vc.c), textKey, nil)
	}, button.Options{
		Style: button.Style{
			VariantFunc: func() button.Variant {
				if selectedFn() {
					return button.Neutral
				}
				return button.Quiet
			},
			Size:             button.Small,
			ReduceMotionFunc: vc.effectiveReducedSig.Get,
			DisabledFunc:     disabledFn,
		},
	}).Style(s.NoShrink(true)).Label(func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(vc.c), labelKey, nil)
	})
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
