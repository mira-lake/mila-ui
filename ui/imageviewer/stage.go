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
			l := vc.layoutSig.Get()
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
	).IgnoreInput(true)
	styleViewerFloating(pill, vc.tokens)

	footerSnap := ui.NewMemo(func() struct {
		title, metadata, sub string
		isError              bool
	} {
		item := vc.itemSig.Get()
		layout := vc.layoutSig.Get()
		opt := vc.currentOpts()
		if vc.optsDyn {
			opt = vc.readOpts()
		}
		title, caption, metadata := item.Title, item.Caption, item.Metadata
		if opt.HideCaption {
			title, caption, metadata = "", "", ""
		}
		sub := caption
		isError := false
		if layout.HasImage && item.Error != "" {
			sub = item.Error
			isError = true
		} else if item.Loading && layout.HasImage {
			loading := i18n.TextFor(i18n.ResolveLocaleIn(vc.c), "imageViewerLoading", nil)
			if sub != "" {
				sub += " · " + loading
			} else {
				sub = loading
			}
		}
		return struct {
			title, metadata, sub string
			isError              bool
		}{title: title, metadata: metadata, sub: sub, isError: isError}
	})

	hasTopLine := ui.NewMemo(func() bool {
		f := footerSnap.Get()
		return f.title != "" || f.metadata != ""
	})
	hasTitle := ui.NewMemo(func() bool { return footerSnap.Get().title != "" })
	hasMetadata := ui.NewMemo(func() bool { return footerSnap.Get().metadata != "" })
	hasSub := ui.NewMemo(func() bool { return footerSnap.Get().sub != "" })

	pill.Children(func() {
		ui.Show(hasTopLine, func() {
			ui.Row().Style(
				s.MaxWidth(s.Percent(100)),
				s.MinWidth(0),
				s.Gap(8),
				s.Align(s.Center),
			).Children(func() {
				ui.Show(hasTitle, func() {
					ui.Text(func() string { return footerSnap.Get().title }).Style(
						s.FontSize(func() float32 { return vc.tokens.Get().Typography.Caption }),
						s.FontWeight(s.Semibold),
						s.TextColor(func() s.Color { return vc.tokens.Get().Text.Primary }),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.MinWidth(0),
					)
				})
				ui.Show(hasMetadata, func() {
					ui.Text(func() string { return footerSnap.Get().metadata }).Style(
						s.NoShrink(true),
						s.FontSize(func() float32 { return vc.tokens.Get().Typography.Caption }),
						s.FontFeatures("tnum"),
						s.TextColor(func() s.Color { return vc.tokens.Get().Text.Muted }),
						s.SingleLine(true),
					)
				})
			})
		})
		ui.Show(hasSub, func() {
			ui.Text(func() string { return footerSnap.Get().sub }).Style(
				s.FontSize(func() float32 { return vc.tokens.Get().Typography.Caption }),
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
	stage := ui.Box().Key("stage-surface").Style(
		paintutil.CanvasStyle,
		s.Cursor(func() s.CursorShape {
			_ = vc.stateRev.Get()
			l := vc.layoutSig.Get()
			if !l.CanPan {
				return 0
			}
			if vc.state.core.DragActive() {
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
			vc.state.bump()
		}
		dragOwned = false
		dragGen = 0
	}

	vc.cancelStageDrag = cancelDrag
	ui.OnCleanup(func() {
		cancelDrag()
		vc.cancelStageDrag = nil
	})

	// Cancel any active drag gesture cleanly if the window hides, owner disables,
	// or the active opening generation changes.
	type dragGuardKey struct {
		hidden, disabled bool
		gen              uint64
	}
	readers.WatchSnapshot(func() dragGuardKey {
		return dragGuardKey{
			hidden:   vc.winHidden.Get(),
			disabled: vc.ownerProbe.Get(),
			gen:      vc.flightGenSig.Get(),
		}
	}, func(next, prev dragGuardKey) {
		if next.hidden || next.disabled || (prev.gen != 0 && next.gen != prev.gen) {
			cancelDrag()
		}
	})

	stagePoint := func(ev ui.PointerEvent) (float32, float32) {
		if lx, ly, ok := stage.WindowToLocal(ev.Window.X, ev.Window.Y); ok {
			return lx, ly
		}
		return ev.X, ev.Y
	}

	stage.OnPointer(func(ev ui.PointerEvent) {
		if !vc.alive || vc.winHidden.Peek() {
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
			iw, ih := ui.ImageSize(vc.state.item.Image)
			imgRect := vc.currentImageRect()
			onImage := vc.state.item.Image != nil && imagecore.ValidImageSize(iw, ih) && imgRect.Contains(lx, ly)
			switch vc.state.core.PointerDown(lx, ly, ev.Clicks, onImage) {
			case imagecore.PointerDownToggleZoom:
				dragOwned = false
				dragGen = 0
				if vc.state.core.TogglePointZoom(lx, ly, iw, ih, vc.layoutSig.Peek()) {
					vc.state.bump()
				}
			case imagecore.PointerDownDrag:
				dragOwned = true
				dragGen = curGen
				vc.state.bump()
			default:
				dragOwned = false
				dragGen = 0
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
			iw, ih := ui.ImageSize(vc.state.item.Image)
			if vc.state.core.PointerMove(lx, ly, iw, ih, vc.layoutSig.Peek()) {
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
			if !vc.state.core.IsCurrent(curGen) {
				return
			}
			if vc.state.core.PointerUp(lx, ly, false) {
				vc.state.bump()
				if vc.state.core.BackdropTap() && vc.ownerAvailableNow() {
					vc.dismissOpening(curGen)
				}
			}

		case ui.PointerCancel:
			cancelDrag()
		}
	})

	stage.OnScroll(func(ev ui.ScrollEvent) bool {
		if !vc.alive || vc.winHidden.Peek() || vc.state.item.Image == nil {
			return false
		}
		curGen := vc.flightGenSig.Peek()
		if !vc.state.core.IsCurrent(curGen) || !vc.ownerAvailableNow() {
			return false
		}
		iw, ih := ui.ImageSize(vc.state.item.Image)
		if vc.state.core.HandleScroll(
			ev.X, ev.Y, ev.DX, ev.DY,
			ev.Mods&(ui.Ctrl|ui.Super) != 0, ev.Precise,
			iw, ih, vc.layoutSig.Peek(),
		) {
			vc.state.bump()
			return true
		}
		return false
	})

	stage.OnPinch(func(p ui.Pinch) {
		if !vc.alive || vc.winHidden.Peek() || vc.state.item.Image == nil || !(p.Scale > 0) {
			return
		}
		curGen := vc.flightGenSig.Peek()
		if !vc.state.core.IsCurrent(curGen) || !vc.ownerAvailableNow() {
			return
		}
		iw, ih := ui.ImageSize(vc.state.item.Image)
		if !imagecore.ValidImageSize(iw, ih) {
			return
		}
		if vc.state.core.ZoomAround(p.X, p.Y, p.Scale, true, iw, ih, vc.layoutSig.Peek()) {
			vc.state.bump()
		}
	})
}
