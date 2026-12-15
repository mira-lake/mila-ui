package imageviewer

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	flightExitDuration = 210 * time.Millisecond
	scrimEnterDuration = 220 * time.Millisecond
	scrimExitDuration  = 190 * time.Millisecond
	openFlightDuration = 300 * time.Millisecond
)

type flightHandle struct {
	gen           uint64
	scrimOpacity  *ui.Animated
	flightX       *ui.Animated
	flightY       *ui.Animated
	flightScale   *ui.Animated
	flightOpacity *ui.Animated
	widthAnim     *ui.Animated
	panXAnim      *ui.Animated
	panYAnim      *ui.Animated
	fitWSig       *ui.Signal[float32]
	fitHSig       *ui.Signal[float32]
	centerXSig    *ui.Signal[float32]
	centerYSig    *ui.Signal[float32]
	imgWSig       *ui.Signal[float32]
	imgHSig       *ui.Signal[float32]
	hasImageSig   *ui.Signal[bool]
	imageSrcSig   *ui.Signal[ui.ImageSource]
	layout        imagecore.StageLayout
	item          Item
	exitStarted   bool
	openedFlight  bool
	openPosted    bool
	alive         bool
}

func (f *flightHandle) currentShown() (shownW, shownH, panX, panY float32) {
	if f == nil {
		return 0, 0, 0, 0
	}
	shownW = f.widthAnim.Peek()
	imgW := f.imgWSig.Peek()
	imgH := f.imgHSig.Peek()
	if imagecore.ValidImageSize(imgW, imgH) && shownW > 0 {
		shownH = shownW * (imgH / imgW)
	}
	return shownW, shownH, f.panXAnim.Peek(), f.panYAnim.Peek()
}

func (f *flightHandle) currentImageRect() imagecore.Rect {
	if f == nil || !f.hasImageSig.Peek() {
		return imagecore.Rect{}
	}
	w, h, px, py := f.currentShown()
	return f.layout.ImageRect(w, h, px, py)
}

func (f *flightHandle) jumpAll() {
	if f == nil || !f.alive {
		return
	}
	f.scrimOpacity.Jump(f.scrimOpacity.Target())
	f.flightX.Jump(f.flightX.Target())
	f.flightY.Jump(f.flightY.Target())
	f.flightScale.Jump(f.flightScale.Target())
	f.flightOpacity.Jump(f.flightOpacity.Target())
	f.widthAnim.Jump(f.widthAnim.Target())
	f.panXAnim.Jump(f.panXAnim.Target())
	f.panYAnim.Jump(f.panYAnim.Target())
}

func (f *flightHandle) updateOpen(layout imagecore.StageLayout, item Item, panX, panY float32, immediate, reduceMotion bool) {
	if f == nil || !f.alive {
		return
	}
	f.layout = layout
	f.item = item
	f.fitWSig.Set(layout.FitW)
	f.fitHSig.Set(layout.FitH)
	f.centerXSig.Set(layout.CenterX)
	f.centerYSig.Set(layout.CenterY)
	f.imgWSig.Set(layout.ImageW)
	f.imgHSig.Set(layout.ImageH)
	f.hasImageSig.Set(layout.HasImage)
	f.imageSrcSig.Set(item.Image)

	if reduceMotion {
		f.scrimOpacity.Jump(1)
		f.flightX.Jump(0)
		f.flightY.Jump(0)
		f.flightScale.Jump(1)
		f.flightOpacity.Jump(1)
	}
	if !layout.HasImage {
		f.widthAnim.Jump(0)
		f.panXAnim.Jump(0)
		f.panYAnim.Jump(0)
		return
	}
	if reduceMotion || immediate {
		f.widthAnim.Jump(layout.TargetW)
		f.panXAnim.Jump(panX)
		f.panYAnim.Jump(panY)
		return
	}
	zoomAnim := ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut}
	if f.widthAnim.Target() != layout.TargetW {
		f.widthAnim.Animate(layout.TargetW, zoomAnim)
	}
	if f.panXAnim.Target() != panX {
		f.panXAnim.Animate(panX, zoomAnim)
	}
	if f.panYAnim.Target() != panY {
		f.panYAnim.Animate(panY, zoomAnim)
	}
}

func (f *flightHandle) startOpenFlight(reduceMotion, keepScrim bool) {
	if f == nil || !f.alive || f.openedFlight {
		return
	}
	f.openedFlight = true
	if reduceMotion {
		f.scrimOpacity.Jump(1)
		f.flightX.Jump(0)
		f.flightY.Jump(0)
		f.flightScale.Jump(1)
		f.flightOpacity.Jump(1)
		return
	}
	if keepScrim {
		f.scrimOpacity.Jump(1)
	} else {
		f.scrimOpacity.Jump(0)
		f.scrimOpacity.Animate(1, ui.Animation{Duration: scrimEnterDuration, Ease: ui.EaseOut, NonMotion: true})
	}
	if !f.layout.HasImage {
		f.flightX.Jump(0)
		f.flightY.Jump(0)
		f.flightScale.Jump(1)
		f.flightOpacity.Jump(1)
		return
	}
	var trigRect imagecore.Rect
	if f.item.Trigger != nil {
		trigRect = toCoreRect(f.item.Trigger.Bounds())
	}
	shownW, shownH, shownPanX, shownPanY := f.currentShown()
	if delta := f.layout.FlightMotion(shownW, shownH, shownPanX, shownPanY, trigRect); delta.HasTrigger {
		openSpring := ui.Animation{Spring: ui.SpringOptions{Duration: openFlightDuration, Bounce: 0}}
		f.flightX.Jump(delta.EnterX)
		f.flightY.Jump(delta.EnterY)
		f.flightScale.Jump(delta.EnterScale)
		f.flightOpacity.Jump(0.92)
		f.flightX.Animate(0, openSpring)
		f.flightY.Animate(0, openSpring)
		f.flightScale.Animate(1, openSpring)
		f.flightOpacity.Animate(1, ui.Animation{Duration: openFlightDuration, Ease: ui.EaseOut, NonMotion: true})
		return
	}
	openSpring := ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSlow, Bounce: 0}}
	f.flightX.Jump(0)
	f.flightY.Jump(0)
	f.flightScale.Jump(0.94)
	f.flightOpacity.Jump(0)
	f.flightScale.Animate(1, openSpring)
	f.flightOpacity.Animate(1, ui.Animation{Duration: theme.DurationSlow, Ease: ui.EaseOut, NonMotion: true})
}

func (f *flightHandle) plannedExitDuration() time.Duration {
	if f == nil || !f.alive || !f.layout.HasImage {
		return scrimExitDuration
	}
	var trigRect imagecore.Rect
	if f.item.Trigger != nil {
		trigRect = toCoreRect(f.item.Trigger.Bounds())
	}
	shownW, shownH, shownPanX, shownPanY := f.currentShown()
	if delta := f.layout.FlightMotion(shownW, shownH, shownPanX, shownPanY, trigRect); delta.HasTrigger {
		return flightExitDuration
	}
	return max(scrimExitDuration, theme.DurationNormal)
}

func (f *flightHandle) startExit() time.Duration {
	if f == nil || !f.alive {
		return scrimExitDuration
	}
	if f.exitStarted {
		return f.plannedExitDuration()
	}
	f.exitStarted = true
	f.scrimOpacity.Animate(0, ui.Animation{Duration: scrimExitDuration, Ease: ui.EaseOut, NonMotion: true})
	if !f.layout.HasImage {
		f.flightOpacity.Jump(0)
		return scrimExitDuration
	}
	var trigRect imagecore.Rect
	if f.item.Trigger != nil {
		trigRect = toCoreRect(f.item.Trigger.Bounds())
	}
	shownW, shownH, shownPanX, shownPanY := f.currentShown()
	if delta := f.layout.FlightMotion(shownW, shownH, shownPanX, shownPanY, trigRect); delta.HasTrigger {
		exitAnim := ui.Animation{Duration: flightExitDuration, Ease: ui.EaseOut}
		exitFade := ui.Animation{Duration: flightExitDuration, Ease: ui.EaseOut, NonMotion: true}
		f.flightX.Animate(delta.ExitX, exitAnim)
		f.flightY.Animate(delta.ExitY, exitAnim)
		f.flightScale.Animate(delta.ExitScale, exitAnim)
		f.flightOpacity.Animate(0, exitFade)
		return flightExitDuration
	}
	exitAnim := ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut}
	exitFade := ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut, NonMotion: true}
	f.flightScale.Animate(0.95, exitAnim)
	f.flightOpacity.Animate(0, exitFade)
	return max(scrimExitDuration, theme.DurationNormal)
}

func (vc *viewerController) mountFlightLayer(gen uint64) {
	layout := vc.peekLayout()
	item := vc.peekItem()
	panX, panY := vc.state.core.Pan()
	reduceMotion := vc.effectiveReducedSig.Peek()
	mountingExit := imagecore.PaintAction(vc.paintActionSig.Peek()) == imagecore.PaintExitFlight
	keepScrim := vc.scrimVisible && !mountingExit

	initScrim := float32(1)
	initFX, initFY, initFScale, initFOpacity := float32(0), float32(0), float32(1), float32(1)
	if !reduceMotion && !mountingExit {
		if !keepScrim {
			initScrim = 0
		}
		if layout.HasImage {
			var trigRect imagecore.Rect
			if item.Trigger != nil {
				trigRect = toCoreRect(item.Trigger.Bounds())
			}
			if delta := layout.FlightMotion(layout.TargetW, layout.TargetH, panX, panY, trigRect); delta.HasTrigger {
				initFX, initFY, initFScale, initFOpacity = delta.EnterX, delta.EnterY, delta.EnterScale, 0.92
			} else {
				initFScale, initFOpacity = 0.94, 0
			}
		}
	}
	if !mountingExit {
		vc.scrimVisible = true
	}

	zoomAnim := ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut}
	fh := &flightHandle{
		gen:           gen,
		scrimOpacity:  ui.NewAnimated(initScrim, ui.Animation{Duration: scrimEnterDuration, Ease: ui.EaseOut, NonMotion: true}),
		flightX:       ui.NewAnimated(initFX, ui.Animation{Spring: ui.SpringOptions{Duration: openFlightDuration, Bounce: 0}}),
		flightY:       ui.NewAnimated(initFY, ui.Animation{Spring: ui.SpringOptions{Duration: openFlightDuration, Bounce: 0}}),
		flightScale:   ui.NewAnimated(initFScale, ui.Animation{Spring: ui.SpringOptions{Duration: openFlightDuration, Bounce: 0}}),
		flightOpacity: ui.NewAnimated(initFOpacity, ui.Animation{Duration: openFlightDuration, Ease: ui.EaseOut, NonMotion: true}),
		widthAnim:     ui.NewAnimated(layout.TargetW, zoomAnim),
		panXAnim:      ui.NewAnimated(panX, zoomAnim),
		panYAnim:      ui.NewAnimated(panY, zoomAnim),
		fitWSig:       ui.NewSignal(layout.FitW).OwnedWrite(),
		fitHSig:       ui.NewSignal(layout.FitH).OwnedWrite(),
		centerXSig:    ui.NewSignal(layout.CenterX).OwnedWrite(),
		centerYSig:    ui.NewSignal(layout.CenterY).OwnedWrite(),
		imgWSig:       ui.NewSignal(layout.ImageW).OwnedWrite(),
		imgHSig:       ui.NewSignal(layout.ImageH).OwnedWrite(),
		hasImageSig:   ui.NewSignal(layout.HasImage).OwnedWrite(),
		imageSrcSig:   ui.NewSignal(item.Image).OwnedWrite(),
		layout:        layout,
		item:          item,
		alive:         true,
	}
	vc.activeFlight = fh
	ui.OnCleanup(func() {
		fh.alive = false
		fh.item = Item{}
		fh.imageSrcSig.Set(nil)
		if vc.activeFlight == fh {
			vc.activeFlight = nil
		}
	})

	// Scrim layer (fades independently of image flight).
	ui.Box().Key("viewer-scrim").
		Style(
			paintutil.CanvasStyle,
			s.Background(func() s.Color { return mediaTokens(vc.tokens.Get()).Surface.Scrim }),
			ui.LiveOpacity(fh.scrimOpacity),
		).
		IgnoreInput(true).
		AccessHidden(true)

	// Image flight container (keyed per generation so replacements drop prior pixels immediately).
	flightContainer := ui.Box().Key("iv-flight-" + strconv.FormatUint(gen, 16)).
		Style(paintutil.CanvasStyle).
		PassThrough(true).
		IgnoreInput(true).
		AccessHidden(true)

	// Start open flight only once the layer actually paints (so a layer muted by
	// an initially-hidden ancestor never spawns idle animations), posting the
	// actual Animated writes outside Draw.
	if reduceMotion {
		fh.startOpenFlight(true, keepScrim)
	} else if !mountingExit {
		flightContainer.Draw(func(_ *ui.Painter, _ ui.Rect) {
			if fh.alive && !fh.openedFlight && !fh.openPosted && !fh.exitStarted {
				fh.openPosted = true
				if cx := vc.ctx(); cx != nil {
					cx.Post(func() {
						if !vc.alive || !fh.alive || vc.activeFlight != fh || fh.openedFlight || fh.exitStarted {
							return
						}
						fh.startOpenFlight(vc.effectiveReducedSig.Peek() || !vc.ownerAvailableNow(), keepScrim)
					})
				}
			}
		})
	}

	overflows := ui.NewMemo(func() bool {
		if !fh.hasImageSig.Get() {
			return false
		}
		w := fh.widthAnim.Get()
		iw := fh.imgWSig.Get()
		ih := fh.imgHSig.Get()
		h := float32(0)
		if imagecore.ValidImageSize(iw, ih) && w > 0 {
			h = w * (ih / iw)
		}
		return vc.currentLayout().ImageOverflows(w, h)
	})

	flightContainer.Children(func() {
		ui.Show(fh.hasImageSig, func() {
			outer := ui.Box().Key("image-flight").
				Style(
					s.Position(s.Absolute),
					s.Dynamic(func() s.Attr {
						fw := fh.fitWSig.Get()
						fhH := fh.fitHSig.Get()
						cx := fh.centerXSig.Get()
						cy := fh.centerYSig.Get()
						return s.Of(
							s.Left(cx-fw*0.5),
							s.Top(cy-fhH*0.5),
							s.Width(fw),
							s.Height(fhH),
						)
					}),
					ui.LivePose(ui.AnimatedPose{
						X:     fh.flightX,
						Y:     fh.flightY,
						Scale: fh.flightScale,
					}),
					ui.LiveOpacity(fh.flightOpacity),
				).
				IgnoreInput(true).
				AccessHidden(true)

			outer.Children(func() {
				matte := ui.Box().Key("image").
					Style(
						s.Size(s.Fill),
						s.Dynamic(func() s.Attr {
							tok := vc.tokens.Get()
							media := mediaTokens(tok)
							matteBorder := media.Border.Subtle
							if media.HighContrast {
								matteBorder = media.Border.Control
							}
							radius := theme.OuterRadius(tok.Radius.Panel, 2)
							if overflows.Get() {
								radius = tok.Radius.Small
							}
							return s.Of(
								s.Radius(radius),
								s.Background(media.Surface.Base),
								s.BorderWidth(theme.BorderWidthBase),
								s.BorderColor(matteBorder),
								media.Shadow.Modal.Attr(),
							)
						}),
						ui.LivePose(func() s.Transform {
							w := fh.widthAnim.Get()
							fw := fh.fitWSig.Get()
							sc := float32(1)
							if fw > 0 {
								sc = w / fw
							}
							return s.Transform{
								X:     fh.panXAnim.Get(),
								Y:     fh.panYAnim.Get(),
								Scale: sc,
							}
						}),
					).
					IgnoreInput(true).
					AccessHidden(true)

				matte.Children(func() {
					// Round the image primitive itself so zoom frames never
					// allocate a viewport-sized ancestor coverage mask.
					ui.Image(fh.imageSrcSig).Fit(ui.Contain).Style(
						s.Size(s.Fill),
						s.Radius(func() float32 {
							tok := vc.tokens.Get()
							radius := theme.OuterRadius(tok.Radius.Panel, 2)
							if overflows.Get() {
								radius = tok.Radius.Small
							}
							return theme.NestedRadius(radius, theme.BorderWidthBase)
						}),
					)
				})
			})
		})
	})

	if mountingExit {
		dur := fh.startExit()
		if cx := vc.ctx(); cx != nil {
			now := cx.Now()
			if vc.exitGen != gen || vc.exitDeadline.IsZero() {
				vc.exitGen = gen
				vc.exitDur = dur
				vc.exitDeadline = now.Add(dur)
			}
			if vc.exitCancel == nil {
				vc.scheduleExitTimer(vc.exitDeadline.Sub(now))
			}
		}
	}
}
