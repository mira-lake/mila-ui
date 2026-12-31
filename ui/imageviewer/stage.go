package imageviewer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

func (vc *viewerController) mountViewerFooter() {
	pill := ui.Column().Key("viewer-footer").Style(
		s.Position(s.Absolute),
		s.Dynamic(func() s.Attr {
			l := vc.currentGeomLayout()
			return s.Of(
				s.Bottom(l.FooterPadY),
				s.Left(l.WindowW*0.5),
				s.MaxWidth(l.FooterMaxW),
			)
		}),
		s.Pose(s.Transform{XPercent: -50}),
		s.MinWidth(0),
		s.Padding(6, 12),
		s.Gap(2),
		s.Align(s.Center),
	).KeepFocus().OnPointer(func(ui.PointerEvent) {})
	paintutil.FloatingSurface(pill, vc.tokens)

	type footerInfo struct {
		title, metadata, sub string
		isError              bool
	}
	footerSnap := readers.MemoFunc(func() *footerInfo {
		item := vc.currentItem()
		layout := vc.currentGeomLayout()
		title, caption, metadata := item.Title, item.Caption, item.Metadata
		if vc.opts.HideCaption {
			title, caption, metadata = "", "", ""
		}
		sub := caption
		isError := false
		if layout.HasImage && item.Error != "" {
			sub = item.Error
			isError = true
		} else if item.Loading && layout.HasImage {
			loading := i18n.TextFor(i18n.ResolveLocaleIn(vc.ctx()), "imageViewerLoading", nil)
			if sub != "" {
				sub += " · " + loading
			} else {
				sub = loading
			}
		}
		return &footerInfo{title: title, metadata: metadata, sub: sub, isError: isError}
	}, func(a, b *footerInfo) bool { return *a == *b })

	pill.Children(func() {
		ui.Show(func() bool {
			f := footerSnap.Get()
			return f.title != "" || f.metadata != ""
		}, func() {
			ui.Row().Style(
				s.MaxWidth(s.Percent(100)),
				s.MinWidth(0),
				s.Gap(8),
				s.Align(s.Center),
			).Children(func() {
				ui.Show(func() bool { return footerSnap.Get().title != "" }, func() {
					ui.Text(func() string { return footerSnap.Get().title }).Style(
						paintutil.CaptionSize(vc.tokens),
						s.FontWeight(s.Semibold),
						paintutil.PrimaryText(vc.tokens),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.MinWidth(0),
					)
				})
				ui.Show(func() bool { return footerSnap.Get().metadata != "" }, func() {
					ui.Text(func() string { return footerSnap.Get().metadata }).Style(
						s.NoShrink(true),
						paintutil.CaptionSize(vc.tokens),
						s.FontFeatures("tnum"),
						paintutil.MutedText(vc.tokens),
						s.SingleLine(true),
					)
				})
			})
		})
		ui.Show(func() bool { return footerSnap.Get().sub != "" }, func() {
			ui.Text(func() string { return footerSnap.Get().sub }).Style(
				paintutil.CaptionSize(vc.tokens),
				s.TextColor(func() s.Color {
					tok := vc.tokens.Get()
					if footerSnap.Get().isError {
						return tok.Status.Danger.Text
					}
					return tok.Text.Muted
				}),
				s.MaxWidth(s.Percent(100)),
				s.SingleLine(true),
				s.Ellipsis("…"),
				s.MinWidth(0),
			)
		})
	})
}

func (vc *viewerController) mountStageGestures() {
	dragActiveSig := ui.NewSignal(false).OwnedWrite()

	stage := ui.Box().Key("stage-surface").Style(
		paintutil.CanvasStyle,
		s.Cursor(func() s.CursorShape {
			if !vc.canPanSig.Get() {
				return 0
			}
			if dragActiveSig.Get() {
				return s.CursorGrabbing
			}
			return s.CursorGrab
		}),
	).KeepFocus()

	dragOwned := false
	dragGen := uint64(0)
	cancelDrag := func() {
		if dragOwned && vc.state.core.DragActive() {
			vc.state.core.PointerUp(0, 0, true)
		}
		dragOwned = false
		dragGen = 0
		dragActiveSig.Set(false)
	}

	vc.cancelStageDrag = cancelDrag
	ui.OnCleanup(func() {
		cancelDrag()
		vc.cancelStageDrag = nil
		stage = ui.Element{}
	})

	// Cancel any active drag/scroll gesture cleanly if the window hides/blurs,
	// modal focus leaves the viewer, owner disables, or the opening changes.
	type dragGuard struct {
		generation   uint64
		hidden       bool
		disabled     bool
		inactive     bool
		panelBlurred bool
	}
	var prevGuard, nextGuard dragGuard
	hasGuard := false
	readers.Watch(func() bool {
		a := vc.availability.Get()
		nextGuard = dragGuard{
			generation:   vc.flightGenSig.Get(),
			hidden:       a.Hidden,
			disabled:     a.Disabled,
			inactive:     a.Inactive,
			panelBlurred: vc.modalPanel.Valid() && !vc.modalPanel.FocusWithin(),
		}
		return hasGuard && nextGuard == prevGuard
	}, func() {
		if hasGuard {
			blurEdge := nextGuard.panelBlurred && !prevGuard.panelBlurred
			if nextGuard.hidden || nextGuard.disabled || nextGuard.inactive || blurEdge ||
				(prevGuard.generation != 0 && nextGuard.generation != prevGuard.generation) {
				cancelDrag()
				vc.state.core.ResetScrollGesture()
			}
		}
		prevGuard = nextGuard
		hasGuard = true
	})

	stagePoint := func(ev ui.PointerEvent) (float32, float32) {
		if lx, ly, ok := stage.WindowToLocal(ev.Window.X, ev.Window.Y); ok {
			return lx, ly
		}
		return ev.X, ev.Y
	}

	stage.OnPointer(func(ev ui.PointerEvent) {
		if !vc.alive || vc.availability.Peek().Hidden {
			cancelDrag()
			return
		}
		curGen := vc.flightGenSig.Peek()
		lx, ly := stagePoint(ev)
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				cancelDrag()
				return
			}
			if !vc.state.core.IsCurrent(curGen) || !vc.ownerAvailableNow() {
				cancelDrag()
				return
			}
			liveImg := vc.state.hasLiveImage()
			iw, ih := ui.ImageSize(vc.state.item.Image)
			imgRect := vc.currentImageRect()
			onImage := liveImg && imgRect.Contains(lx, ly)
			switch vc.state.core.PointerDown(lx, ly, ev.Clicks, onImage) {
			case imagecore.PointerDownToggleZoom:
				dragOwned = false
				dragGen = 0
				dragActiveSig.Set(false)
				reconciled := vc.state.reconcileLiveImageSize()
				layout := vc.peekLayout()
				ax, ay := vc.toInnerPoint(lx, ly)
				adopted := vc.adoptVisibleViewport(iw, ih, layout)
				changed := vc.state.core.TogglePointZoom(ax, ay, iw, ih, layout)
				if reconciled || adopted || changed {
					vc.state.bump()
				}
			case imagecore.PointerDownDrag:
				dragOwned = true
				dragGen = curGen
				dragActiveSig.Set(true)
				// Pressing directly on an already-overflowing image while a
				// zoom/pan animation is running catches it under the pointer.
				if onImage && vc.activeFlight != nil && vc.activeFlight.isViewportAnimating() {
					layout := vc.peekLayout()
					shownW, shownH, _, _ := vc.activeFlight.currentShown()
					if layout.ImageOverflows(shownW, shownH) && vc.adoptVisibleViewport(iw, ih, layout) {
						vc.state.bump()
					}
				}
			default:
				dragOwned = false
				dragGen = 0
				dragActiveSig.Set(false)
			}

		case ui.PointerMove:
			if !dragOwned || dragGen != curGen || !vc.state.core.IsCurrent(curGen) {
				cancelDrag()
				return
			}
			if !vc.ownerAvailableNow() {
				cancelDrag()
				return
			}
			reconciled := vc.state.reconcileLiveImageSize()
			iw, ih := ui.ImageSize(vc.state.item.Image)
			layout := vc.peekLayout()
			adopted := false
			if vc.activeFlight != nil && vc.activeFlight.isViewportAnimating() {
				shownW, shownH, panX, panY := vc.activeFlight.currentShown()
				dx, dy, panEligible := vc.state.core.DragMoveDelta(lx, ly)
				if !panEligible || !layout.CanPanDelta(shownW, shownH, panX, panY, dx, dy) {
					vc.state.core.TrackDragWithoutPan(lx, ly)
					if reconciled {
						vc.state.bump()
					}
					return
				}
				adopted = vc.adoptVisibleViewport(iw, ih, layout)
			}
			changed := vc.state.core.PointerMove(lx, ly, iw, ih, layout)
			if reconciled || adopted || changed {
				vc.state.bump()
			}

		case ui.PointerRelease:
			if ev.Button != 0 {
				cancelDrag()
				return
			}
			if !dragOwned || dragGen != curGen {
				cancelDrag()
				return
			}
			dragOwned = false
			dragGen = 0
			dragActiveSig.Set(false)
			if !vc.state.core.IsCurrent(curGen) {
				return
			}
			layout := vc.peekLayout()
			outsideStage := lx < 0 || ly < 0 || lx >= layout.WindowW || ly >= layout.WindowH
			releaseOnImage := vc.state.hasLiveImage() && vc.currentImageRect().Contains(lx, ly)
			if vc.state.core.PointerUp(lx, ly, outsideStage || releaseOnImage) {
				if vc.state.core.BackdropTap() && vc.ownerAvailableNow() {
					vc.dismissOpening(curGen)
				}
			}

		case ui.PointerCancel:
			cancelDrag()
		}
	})

	stage.OnScroll(func(ev ui.ScrollEvent) bool {
		if !vc.alive || vc.availability.Peek().Hidden || !vc.state.hasLiveImage() {
			return false
		}
		curGen := vc.flightGenSig.Peek()
		if !vc.state.core.IsCurrent(curGen) || !vc.ownerAvailableNow() {
			return false
		}
		reconciled := vc.state.reconcileLiveImageSize()
		iw, ih := ui.ImageSize(vc.state.item.Image)
		layout := vc.peekLayout()
		zoomMod := ev.Mods&(ui.Ctrl|ui.Super) != 0
		phase := toCoreScrollPhase(ev.Phase)
		// Run gesture intent classification once before any animation adoption
		// so suppressed momentum or modifier-released events never freeze a
		// newly started zoom animation.
		if vc.state.core.ObserveScrollGesture(zoomMod, ev.Precise, ev.Momentum, phase, ev.DX, ev.DY) {
			if reconciled {
				vc.state.bump()
			}
			return true
		}
		isZoomScroll := zoomMod || !ev.Precise
		if isZoomScroll {
			if ev.DY == 0 {
				if reconciled {
					vc.state.bump()
				}
				return true
			}
		} else if ev.DX == 0 && ev.DY == 0 {
			if reconciled {
				vc.state.bump()
			}
			return true
		}
		adopted := false
		if vc.activeFlight != nil && vc.activeFlight.isViewportAnimating() {
			if isZoomScroll {
				adopted = vc.adoptVisibleViewport(iw, ih, layout)
			} else {
				shownW, shownH, panX, panY := vc.activeFlight.currentShown()
				if ev.Momentum || !layout.CanPanDelta(shownW, shownH, panX, panY, -ev.DX, -ev.DY) {
					if reconciled {
						vc.state.bump()
					}
					return true
				}
				adopted = vc.adoptVisibleViewport(iw, ih, layout)
			}
		}
		ax, ay := ev.X, ev.Y
		if isZoomScroll {
			ax, ay = vc.toInnerPoint(ev.X, ev.Y)
		}
		consumed, changed := vc.state.core.ApplyScroll(
			ax, ay, ev.DX, ev.DY,
			zoomMod, ev.Precise,
			iw, ih, layout,
		)
		if isZoomScroll && changed {
			vc.markSVGZoomGesture()
		}
		if reconciled || adopted || changed {
			vc.state.bump()
		}
		return consumed
	})

	stage.OnPinch(func(p ui.Pinch) {
		if !vc.alive || vc.availability.Peek().Hidden || !vc.state.hasLiveImage() || !(p.Scale > 0) {
			return
		}
		curGen := vc.flightGenSig.Peek()
		if !vc.state.core.IsCurrent(curGen) || !vc.ownerAvailableNow() {
			return
		}
		reconciled := vc.state.reconcileLiveImageSize()
		iw, ih := ui.ImageSize(vc.state.item.Image)
		layout := vc.peekLayout()
		adopted := false
		if p.Scale != 1 {
			adopted = vc.adoptVisibleViewport(iw, ih, layout)
		}
		ax, ay := vc.toInnerPoint(p.X, p.Y)
		changed := vc.state.core.ZoomAround(ax, ay, p.Scale, true, iw, ih, layout)
		if changed {
			vc.markSVGZoomGesture()
		}
		if reconciled || adopted || changed {
			vc.state.bump()
		}
	})
}

func toCoreScrollPhase(phase ui.ScrollPhase) imagecore.ScrollPhase {
	switch phase {
	case ui.ScrollBegan:
		return imagecore.ScrollBegan
	case ui.ScrollMoved:
		return imagecore.ScrollMoved
	case ui.ScrollEnded:
		return imagecore.ScrollEnded
	case ui.ScrollCanceled:
		return imagecore.ScrollCanceled
	default:
		return imagecore.ScrollNoPhase
	}
}
