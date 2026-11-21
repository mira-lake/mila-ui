package imageviewer

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures a single-image Viewer mount. All callbacks build
// synchronously during the active frame and must not retain Elements.
type Options struct {
	Label        string
	Actions      func()
	HideCaption  bool
	ReduceMotion bool
	Appearance   *theme.Appearance
}

// ThumbnailOptions configures a clickable single-image Thumbnail trigger.
type ThumbnailOptions struct {
	Width        float32
	Height       float32
	Radius       float32
	Fit          ui.Fit
	Label        string
	Disabled     bool
	ReduceMotion bool
	OnOpen       func(Request)
}

const flightExitDuration = 210 * time.Millisecond

type viewerPaintKey struct{ state *State }
type viewerModalKey struct{ state *State }

type flightMatchKey struct {
	Origin Origin
}

// Thumbnail renders an accessible single-image trigger card that binds a live
// ui.Handle for continuous open/close flight and opens state on activation.
// Key before calling when rendering multiple independent triggers.
func Thumbnail(c *ui.Context, state *State, item Item, o ThumbnailOptions) ui.Element {
	w, h := o.Width, o.Height
	if w <= 0 {
		w = 240
	}
	if h <= 0 {
		h = 156
	}
	radius := o.Radius
	if radius <= 0 {
		radius = theme.RadiusPanel
	}
	label := o.Label
	if label == "" {
		if item.Title != "" {
			label = i18n.Text(c, "imageViewerOpenNamed", map[string]any{"title": item.Title})
		} else {
			label = i18n.Text(c, "imageViewerOpen", nil)
		}
	}

	t := c.Theme()
	btn := ui.ButtonBase(c).
		Size(w, h).
		Padding(0).
		Radius(radius).
		Clip().
		Center().
		Label(label)
	if item.Caption != "" {
		btn.Description(item.Caption)
	} else if item.Metadata != "" {
		btn.Description(item.Metadata)
	}

	trigger := item.Trigger
	if trigger == nil {
		trigger = handlepool.Local(c, btn, "viewer-trigger")
	}
	btn.Bind(trigger)

	disabled := o.Disabled || state == nil || item.Image == nil
	if disabled {
		btn.Disabled(true)
	} else {
		btn.Cursor(ui.CursorZoomIn)
	}

	border := t.Border
	bg := t.Surface
	hovered := !disabled && btn.Hovered()
	pressed := !disabled && btn.Pressed()
	if pressed {
		border = t.Accent.Alpha(0.55)
		bg = t.SurfacePressed
	} else if hovered {
		border = t.TextMuted.Alpha(0.45)
		bg = t.SurfaceHover
	}
	btn.Background(bg).Border(1, border)
	if !o.ReduceMotion && !c.Preferences().ReduceMotion {
		btn.Transition(ui.ElementTransition{Colors: true, Duration: 140 * time.Millisecond})
	}

	isLifted := state != nil && state.open && state.item.Image != nil &&
		(state.item.Trigger == trigger || (item.Origin != (Origin{}) && state.item.Origin == item.Origin))

	btn.Children(func() {
		if item.Image != nil {
			img := ui.Image(c, item.Image).Fill().Fit(o.Fit)
			if isLifted {
				img.Opacity(0)
			}
		} else {
			ui.Text(c, i18n.Text(c, "imageViewerUnavailable", nil)).
				FontSize(theme.FontCaption).
				TextColor(t.TextMuted)
		}
		if !disabled && !isLifted {
			badgeAlpha := float32(0.72)
			if hovered || pressed {
				badgeAlpha = 0.92
			}
			badgeBg := ui.RGBA(12, 14, 18, badgeAlpha)
			if !t.Dark {
				badgeBg = ui.RGBA(20, 24, 30, badgeAlpha*0.88)
			}
			ui.Box(c).
				Absolute().Right(8).Bottom(8).
				Size(26, 26).Radius(8).Center().
				Background(badgeBg).
				Border(1, ui.RGBA(255, 255, 255, 0.14)).
				IgnoreInput(true).
				AccessHidden(true).
				Children(func() {
					ui.Icon(c, icons.Must("zoom-in")).Size(14, 14).TextColor(ui.RGB(246, 247, 249))
				})
		}
	})

	if !disabled {
		openItem := item
		openItem.Trigger = trigger
		btn.OnClick(func() {
			req := state.Open(openItem)
			if o.OnOpen != nil {
				o.OnOpen(req)
			}
		})
	}
	return btn
}

// Viewer mounts the modal single-image zoom stage while state is open. Place it
// once per window scope (or per owner container with a stable Key). Once
// closed and settled, Viewer builds nothing and requests zero frames.
func Viewer(c *ui.Context, state *State, o Options) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	now := c.Now()
	if !state.open {
		if state.paintedOpen {
			state.paintedOpen = false
			state.paintUntil = now.Add(flightExitDuration)
		}
		if now.Before(state.paintUntil) {
			overlay.Owner(c, viewerPaintKey{state})
		}
		return ui.Element{}
	}
	state.paintedOpen = true

	w, h := c.Size()
	if w <= 0 {
		w = 1
	}
	if h <= 0 {
		h = 1
	}
	item := state.item
	reduceMotion := o.ReduceMotion || c.Preferences().ReduceMotion

	label := o.Label
	if label == "" {
		label = item.Title
	}
	if label == "" {
		label = i18n.Text(c, "imageViewerLabel", nil)
	}

	fadeDur := 220 * time.Millisecond
	exitDur := 190 * time.Millisecond
	if reduceMotion {
		fadeDur = 140 * time.Millisecond
		exitDur = 120 * time.Millisecond
	}
	chromeFade := ui.ElementTransition{
		Duration:     fadeDur,
		ExitDuration: exitDur,
		Ease:         ui.EaseOut,
		ExitEase:     ui.EaseOut,
		Enter:        &ui.Motion{Opacity: 0},
		Exit:         &ui.Motion{Opacity: 0},
	}

	hasFooter := (!o.HideCaption && (item.Title != "" || item.Caption != "" || item.Metadata != "")) || item.Loading || item.Error != ""
	sidePad := float32(24)
	if w < 560 {
		sidePad = 12
	}
	topPad := float32(64)
	bottomPad := float32(24)
	if hasFooter {
		bottomPad = 60
	}
	stageX := sidePad
	stageY := topPad
	stageW := max(float32(1), w-2*sidePad)
	stageH := max(float32(1), h-topPad-bottomPad)
	stageCX := stageX + stageW*0.5
	stageCY := stageY + stageH*0.5

	iw, ih := ui.ImageSize(item.Image)
	hasImage := item.Image != nil && iw > 0 && ih > 0

	fit := fittedScale(iw, ih, stageW, stageH)
	state.lastFitScale = fit

	if state.pending != actionNone {
		cur := state.currentScale(fit)
		switch state.pending {
		case actionStepIn:
			state.setScaleCentered(clampZoom(cur*zoomStepFactor, cur))
		case actionStepOut:
			state.setScaleCentered(clampZoom(cur/zoomStepFactor, cur))
		case actionSetActual:
			state.setScaleCentered(1)
		}
	}

	scale := state.currentScale(fit)
	// Resolution replacement may legitimately carry a scale below the manual
	// floor (or above its ceiling). Keep that allowance separate from input.
	if state.mode == zoomCustom && finitePositive(state.resolutionScale) {
		lo := min(minManualScale, fit, state.resolutionScale)
		hi := max(maxManualScale, fit, state.resolutionScale)
		scale = max(lo, min(hi, scale))
	} else {
		scale = clampScale(scale, fit)
	}
	if state.mode == zoomCustom {
		state.scale = scale
	}
	state.lastEffective = scale

	targetW := max(float32(1), iw*scale)
	targetH := max(float32(1), ih*scale)
	state.panX = clampPanAxis(state.panX, targetW, stageW)
	state.panY = clampPanAxis(state.panY, targetH, stageH)

	zoomOutScale := clampZoom(scale/zoomStepFactor, scale)
	zoomInScale := clampZoom(scale*zoomStepFactor, scale)
	canZoomOut := hasImage && zoomOutScale < scale
	canZoomIn := hasImage && zoomInScale > scale
	canPan := hasImage && (targetW > stageW+0.5 || targetH > stageH+0.5)
	atFit := state.mode == zoomFit && math.Abs(float64(state.panX)) < 0.5 && math.Abs(float64(state.panY)) < 0.5
	// Fit can also display 100%. Choosing 1:1 keeps that scale when the window resizes.
	atActual := hasImage && state.mode == zoomCustom && scale == 1

	zoomAround := func(px, py, next float32, relative bool) {
		// An Apply can replace the source before the next input-driven build.
		// Resolve the scale and bounds together against the current source.
		width, height := ui.ImageSize(state.item.Image)
		if width <= 0 || height <= 0 {
			return
		}
		cur := state.currentScale(fittedScale(width, height, stageW, stageH))
		if relative {
			next *= cur
		}
		if !finitePositive(next) {
			return
		}
		next = clampZoom(next, cur)
		if cur > 0 {
			relX := px - (stageCX + state.panX)
			relY := py - (stageCY + state.panY)
			ratio := next / cur
			state.panX += relX * (1 - ratio)
			state.panY += relY * (1 - ratio)
		}
		nw, nh := width*next, height*next
		state.panX = clampPanAxis(state.panX, nw, stageW)
		state.panY = clampPanAxis(state.panY, nh, stageH)
		state.mode = zoomCustom
		state.scale = next
		// Direct wheel and pinch inputs track the device without easing.
		state.immediate = relative
	}

	liveTargetSpan := func() (float32, float32, bool) {
		width, height := ui.ImageSize(state.item.Image)
		if width <= 0 || height <= 0 {
			return 0, 0, false
		}
		liveFit := fittedScale(width, height, stageW, stageH)
		cur := state.currentScale(liveFit)
		if state.mode == zoomCustom && finitePositive(state.resolutionScale) {
			lo := min(minManualScale, liveFit, state.resolutionScale)
			hi := max(maxManualScale, liveFit, state.resolutionScale)
			cur = max(lo, min(hi, cur))
		} else {
			cur = clampScale(cur, liveFit)
		}
		tw, th := width*cur, height*cur
		return tw, th, tw > stageW+0.5 || th > stageH+0.5
	}

	togglePointZoom := func(px, py float32) {
		if !hasImage {
			return
		}
		if math.Abs(float64(scale-fit)) > 0.01 || math.Abs(float64(state.panX)) > 1 || math.Abs(float64(state.panY)) > 1 {
			state.resetViewport(false)
			return
		}
		goal := max(float32(1), fit*2)
		if goal <= fit*1.15 {
			goal = min(maxManualScale, fit*2)
		}
		zoomAround(px, py, goal, false)
	}

	t := c.Theme()
	scrimColor := ui.RGBA(14, 16, 20, 0.78)
	switch theme.ModeOf(t) {
	case theme.AppearanceBlack:
		scrimColor = ui.RGBA(0, 0, 0, .90)
	case theme.AppearanceDark:
		scrimColor = ui.RGBA(8, 9, 12, 0.86)
	}
	canvasMatte := t.Surface.Mix(t.SurfaceHover, 0.35)

	paintLayer := overlay.Owner(c, viewerPaintKey{state})

	// Overlay 1 (bottom): Calm stage scrim (fades independently of image flight).
	paintLayer.Children(func() {
		c.Key("viewer-scrim")
		ui.Box(c).
			Absolute().Left(0).Top(0).Right(0).Bottom(0).
			Background(scrimColor).
			IgnoreInput(true).
			AccessHidden(true).
			Transition(chromeFade)
	})

	// Resolve current rendered image box for both Overlay 2 painting and Overlay 3 hit-testing.
	shownW, shownH := targetW, targetH
	shownScale := scale
	shownPanX, shownPanY := state.panX, state.panY

	// Overlay 2 (middle): Occurrence-keyed flying image stage above scrim and below floating chrome.
	if hasImage {
		var trigRect ui.Rect
		if item.Trigger != nil {
			trigRect = item.Trigger.Bounds(c)
		}
		hasTrigger := trigRect.W > 0 && trigRect.H > 0

		paintLayer.Children(func() {
			c.Key(flightMatchKey{Origin: item.Origin})
			flight := ui.Box(c).Absolute().IgnoreInput(true).AccessHidden(true)

			if reduceMotion || state.immediate {
				shownScale = flight.Jump("width", targetW) / iw
				shownPanX = flight.Jump("px", state.panX)
				shownPanY = flight.Jump("py", state.panY)
			} else {
				zoomAnim := ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut}
				shownScale = flight.AnimateTo("width", targetW, zoomAnim) / iw
				shownPanX = flight.AnimateTo("px", state.panX, zoomAnim)
				shownPanY = flight.AnimateTo("py", state.panY, zoomAnim)
			}
			shownW = iw * shownScale
			shownH = ih * shownScale

			imgX := stageCX + shownPanX - shownW*0.5
			imgY := stageCY + shownPanY - shownH*0.5
			imgCX := imgX + shownW*0.5
			imgCY := imgY + shownH*0.5

			radius := float32(8)
			if shownW > stageW || shownH > stageH {
				radius = 3
			}
			fitW := max(float32(1), iw*fit)
			fitH := max(float32(1), ih*fit)
			flight.Left(stageCX-fitW*0.5).Top(stageCY-fitH*0.5).Size(fitW, fitH).Radius(radius).
				Background(canvasMatte).
				Border(1, ui.RGBA(255, 255, 255, 0.08)).
				Shadow(0, 18, 48, 0, ui.RGBA(0, 0, 0, 0.38))
			// Transform the fitted box so zoom frames do not relayout its image and shadow.
			flight.Translate(shownPanX, shownPanY).Scale(shownScale/fit, shownScale/fit)

			var flightTrans ui.ElementTransition
			if reduceMotion {
				flightTrans = chromeFade
				// Fade only: default transition properties also animate the fitted
				// box size, which would defeat resolution-preserving transforms.
				flightTrans.Colors = true
			} else if hasTrigger {
				tcx := trigRect.X + trigRect.W*0.5
				tcy := trigRect.Y + trigRect.H*0.5
				fitX := stageCX - fitW*0.5
				fitY := stageCY - fitH*0.5
				fitCX := fitX + fitW*0.5
				fitCY := fitY + fitH*0.5
				enterScale := max(float32(0.04), min(float32(4), min(trigRect.W/fitW, trigRect.H/fitH)))
				exitScale := max(float32(0.04), min(float32(4), min(trigRect.W/max(1, shownW), trigRect.H/max(1, shownH))))
				openSpring := ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0}}
				flightTrans = ui.ElementTransition{
					Colors:       true,
					Animation:    &openSpring,
					ExitDuration: flightExitDuration,
					ExitEase:     ui.EaseOut,
					Enter: &ui.Motion{
						X:       tcx - fitCX,
						Y:       tcy - fitCY,
						Scale:   enterScale,
						Opacity: 0.92,
					},
					Exit: &ui.Motion{
						X:       tcx - imgCX,
						Y:       tcy - imgCY,
						Scale:   exitScale,
						Opacity: 0,
					},
				}
			} else {
				openSpring := ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0}}
				flightTrans = ui.ElementTransition{
					Colors:       true,
					Animation:    &openSpring,
					ExitDuration: 180 * time.Millisecond,
					ExitEase:     ui.EaseOut,
					Enter:        &ui.Motion{Scale: 0.94, Opacity: 0},
					Exit:         &ui.Motion{Scale: 0.95, Opacity: 0},
				}
			}
			flight.Transition(flightTrans)
			flight.Children(func() {
				// Round the image primitive itself. A transformed ancestor Clip
				// rasterizes and uploads a viewport-sized coverage mask each frame.
				ui.Image(c, item.Image).Fill().Fit(ui.Contain).Radius(max(0, radius-1))
			})
		})
	}
	state.immediate = false

	imgRect := ui.Rect{
		X: stageCX + shownPanX - shownW*0.5,
		Y: stageCY + shownPanY - shownH*0.5,
		W: shownW,
		H: shownH,
	}

	// Overlay 3 (top): Modal dialog shell for focus trap, Escape dismissal, stage gestures,
	// and crisp Mila-themed floating controls above both scrim and zoomed image.
	generation := state.req.Generation
	dismiss := func() {
		if !state.open || state.req.Generation != generation {
			return
		}
		// The dialog remembers its original opener; the live occurrence may
		// have changed. Actions run after all triggers have been built, so
		// focusing this pass's element never leaves a request on a missing one.
		if trigger := state.item.Trigger; trigger != nil {
			control := c.Resolve(*trigger)
			if control.Valid() && !control.IsDisabled() {
				control.Focus()
			}
		}
		state.Close()
	}
	panel := ui.DialogBase(c.Key(viewerModalKey{state}), &state.open, func(back, p ui.Element) {
		// The native modal owns focus. Its chrome disappears with that scope;
		// only the inert scrim and image flight are retained for exit.
		chromeEnter := chromeFade
		chromeEnter.Exit = nil
		back.Background(ui.Transparent).Transition(chromeEnter)
		p.Size(w, h).MinWidth(0).Label(label)
		if item.Caption != "" {
			p.Description(item.Caption)
		}
	})
	if !state.open {
		state.Close()
		return panel
	}
	panel.OnShortcut(0, ui.KeyEscape, dismiss)

	if hasImage {
		if panel.Shortcut(0, ui.KeyEqual) || panel.Shortcut(ui.Shift, ui.KeyEqual) {
			zoomAround(stageCX, stageCY, zoomInScale, false)
		}
		if panel.Shortcut(0, ui.KeyMinus) {
			zoomAround(stageCX, stageCY, zoomOutScale, false)
		}
		if panel.Shortcut(0, ui.Key0) {
			state.resetViewport(false)
		}
		if panel.Shortcut(0, ui.Key1) {
			zoomAround(stageCX, stageCY, 1, false)
		}
		panStep := float32(48)
		for _, mod := range []ui.Modifiers{0, ui.Shift} {
			step := panStep
			if mod == ui.Shift {
				step = 144
			}
			if canPan && panel.Shortcut(mod, ui.KeyLeft) {
				state.panX = clampPanAxis(state.panX+step, targetW, stageW)
				state.immediate = false
			}
			if canPan && panel.Shortcut(mod, ui.KeyRight) {
				state.panX = clampPanAxis(state.panX-step, targetW, stageW)
				state.immediate = false
			}
			if canPan && panel.Shortcut(mod, ui.KeyUp) {
				state.panY = clampPanAxis(state.panY+step, targetH, stageH)
				state.immediate = false
			}
			if canPan && panel.Shortcut(mod, ui.KeyDown) {
				state.panY = clampPanAxis(state.panY-step, targetH, stageH)
				state.immediate = false
			}
		}
	}

	// Build descendants after DialogBase returns so AutoFocus preserves the
	// opener recorded by MyGo for focus restoration on dismissal.
	return panel.Children(func() {
		c.Key("stage-surface")
		stage := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).KeepFocus()
		if state.backdropTap {
			stage.OnClick(dismiss)
		}
		if state.dragActive && canPan {
			stage.Cursor(ui.CursorGrabbing)
		} else if canPan {
			stage.Cursor(ui.CursorGrab)
		}

		stage.HandleInput(func(ev ui.InputEvent) bool {
			if !state.open || state.req.Generation != generation {
				return false
			}
			switch ev.Kind {
			case ui.InputPointerDown:
				if ev.Button != 0 {
					return false
				}
				state.backdropTap = false
				onImage := hasImage && imgRect.Contains(ev.X, ev.Y)
				if ev.Clicks >= 2 && onImage {
					state.dragActive = false
					state.dragMoved = true
					togglePointZoom(ev.X, ev.Y)
					return true
				}
				state.dragActive = true
				state.dragMoved = false
				state.dragOnImage = onImage
				state.dragStartX = ev.X
				state.dragStartY = ev.Y
				state.dragOriginPanX = state.panX
				state.dragOriginPanY = state.panY
				return true

			case ui.InputPointerMove:
				if !state.dragActive {
					return false
				}
				dx := ev.X - state.dragStartX
				dy := ev.Y - state.dragStartY
				if dx*dx+dy*dy > 16 {
					state.dragMoved = true
				}
				if tw, th, panable := liveTargetSpan(); panable {
					state.panX = clampPanAxis(state.dragOriginPanX+dx, tw, stageW)
					state.panY = clampPanAxis(state.dragOriginPanY+dy, th, stageH)
					state.immediate = true
				}
				return true

			case ui.InputPointerUp:
				if ev.Button != 0 || !state.dragActive {
					return false
				}
				moved := state.dragMoved
				onImage := state.dragOnImage
				state.dragActive = false
				state.dragMoved = false
				state.backdropTap = !ev.Canceled && !moved && !onImage
				return true

			case ui.InputZoom:
				if !hasImage || ev.Scale <= 0 {
					return false
				}
				zoomAround(ev.X, ev.Y, ev.Scale, true)
				return true

			case ui.InputScroll:
				if width, height := ui.ImageSize(state.item.Image); width <= 0 || height <= 0 {
					return false
				}
				if ev.Mods&(ui.Ctrl|ui.Super) != 0 || !ev.Precise {
					if ev.DY == 0 {
						return true
					}
					factor := float32(math.Pow(1.0022, float64(-ev.DY)))
					if !ev.Precise {
						if ev.DY < 0 {
							factor = 1.2
						} else {
							factor = 1 / 1.2
						}
					}
					zoomAround(ev.X, ev.Y, factor, true)
					return true
				}
				if tw, th, panable := liveTargetSpan(); panable {
					state.panX = clampPanAxis(state.panX-ev.DX, tw, stageW)
					state.panY = clampPanAxis(state.panY-ev.DY, th, stageH)
					state.immediate = true
				}
				return true

			case ui.InputKeyDown:
				if !hasImage {
					return false
				}
				switch ev.Code {
				case ui.CodeNumpadAdd:
					zoomAround(stageCX, stageCY, zoomInScale, false)
					return true
				case ui.CodeNumpadSubtract:
					zoomAround(stageCX, stageCY, zoomOutScale, false)
					return true
				case ui.CodeNumpad0:
					state.resetViewport(false)
					return true
				case ui.CodeNumpad1:
					zoomAround(stageCX, stageCY, 1, false)
					return true
				}
			}
			return false
		})

		if !hasImage {
			c.Key("viewer-empty")
			emptyMsg := item.Error
			if emptyMsg == "" && item.Loading {
				emptyMsg = i18n.Text(c, "imageViewerLoading", nil)
			}
			if emptyMsg == "" {
				emptyMsg = i18n.Text(c, "imageViewerUnavailable", nil)
			}
			card := ui.Column(c).
				Absolute().Left(w*0.5).Top(h*0.5).TranslatePercent(-50, -50).
				MaxWidth(min(float32(360), max(float32(160), w-32))).
				Padding(16, 20).Radius(theme.RadiusPanel).
				Border(1, t.Border).
				AlignItems(ui.Center).Gap(6)
			surface.StyleFloating(c, card, []*theme.Appearance{o.Appearance})
			card.Children(func() {
				ui.Icon(c, icons.Must("image")).Size(20, 20).TextColor(t.TextMuted)
				ui.Text(c, emptyMsg).FontSize(theme.FontBody).TextColor(t.Text).LineHeight(1.5)
			})
		}

		// Top-right quiet floating toolbar capsule.
		padX := float32(16)
		padY := float32(12)
		if w < 520 {
			padX, padY = 10, 8
		}
		narrowBar := w <= 420
		barPadX := float32(6)
		barGap := float32(2)
		pctMinW := float32(46)
		divMargin := float32(3)
		if narrowBar {
			barPadX = 4
			barGap = 1
			pctMinW = 40
			divMargin = 1
		}
		maxBarW := max(float32(120), w-2*padX)
		c.Key("viewer-toolbar")
		bar := ui.Column(c).
			Absolute().Top(padY).Right(padX).
			MaxWidth(maxBarW).
			MinWidth(0).
			Padding(4, barPadX).Gap(4).
			Radius(10).
			Border(1, t.Border).
			AlignItems(ui.End)
		surface.StyleFloating(c, bar, []*theme.Appearance{o.Appearance})

		barState := ui.Local(bar, "toolbar-layout", func() viewerToolbarState { return viewerToolbarState{} })
		closeRef := handlepool.Local(c, bar, "close-handle")
		actionsRef := handlepool.Local(c, bar, "actions-handle")
		stacked := false
		if o.Actions != nil {
			if narrowBar {
				stacked = true
			} else {
				if barState.stacked && w > barState.stackedAtW+24 {
					barState.stacked = false
				}
				stacked = barState.stacked
			}
		} else {
			barState.stacked = false
		}

		buildPrimary := func() {
			c.Key("zoom-out")
			button.StyleButton(c, ui.Button(c, ""), button.ButtonStyle{
				Variant:  button.Quiet,
				Size:     button.Small,
				IconOnly: true,
				Disabled: !canZoomOut,
			}).
				Shrink(0).
				Label(i18n.Text(c, "imageViewerZoomOut", nil)).
				Children(func() { ui.Icon(c, icons.Must("zoom-out")).Size(15, 15) }).
				OnClick(func() { zoomAround(stageCX, stageCY, zoomOutScale, false) })

			pctText := "—"
			if hasImage {
				pctText = fmt.Sprintf("%.0f%%", scale*100)
			}
			ui.Box(c).MinWidth(pctMinW).Height(28).Shrink(0).Padding(0, 4).Center().Children(func() {
				ui.Text(c, pctText).
					FontSize(theme.FontCaption).
					FontWeight(500).
					FontFeatures("tnum").
					TextColor(t.Text).
					SingleLine()
			})

			c.Key("zoom-in")
			button.StyleButton(c, ui.Button(c, ""), button.ButtonStyle{
				Variant:  button.Quiet,
				Size:     button.Small,
				IconOnly: true,
				Disabled: !canZoomIn,
			}).
				Shrink(0).
				Label(i18n.Text(c, "imageViewerZoomIn", nil)).
				Children(func() { ui.Icon(c, icons.Must("zoom-in")).Size(15, 15) }).
				OnClick(func() { zoomAround(stageCX, stageCY, zoomInScale, false) })

			toolbarDivider(c, divMargin)

			c.Key("zoom-fit")
			fitVariant := button.Quiet
			if atFit && hasImage {
				fitVariant = button.Neutral
			}
			button.StyleButton(c, ui.Button(c, i18n.Text(c, "imageViewerFit", nil)), button.ButtonStyle{
				Variant:  fitVariant,
				Size:     button.Small,
				Disabled: !hasImage || atFit,
			}).
				Shrink(0).
				Label(i18n.Text(c, "imageViewerFitHint", nil)).
				OnClick(func() { state.resetViewport(false) })

			c.Key("zoom-actual")
			actualVariant := button.Quiet
			if atActual {
				actualVariant = button.Neutral
			}
			button.StyleButton(c, ui.Button(c, i18n.Text(c, "imageViewerActual", nil)), button.ButtonStyle{
				Variant:  actualVariant,
				Size:     button.Small,
				Disabled: !hasImage || atActual,
			}).
				Shrink(0).
				Label(i18n.Text(c, "imageViewerActualHint", nil)).
				OnClick(func() { zoomAround(stageCX, stageCY, 1, false) })
		}

		buildClose := func() {
			toolbarDivider(c, divMargin)

			c.Key("viewer-close")
			button.StyleButton(c, ui.Button(c, ""), button.ButtonStyle{
				Variant:  button.Quiet,
				Size:     button.Small,
				IconOnly: true,
			}).
				Bind(closeRef).
				Shrink(0).
				AutoFocus().
				Label(i18n.Text(c, "imageViewerClose", nil)).
				Children(func() { ui.Icon(c, icons.Must("x")).Size(15, 15) }).
				OnClick(dismiss)
		}

		bar.Children(func() {
			if o.Actions == nil {
				c.Key("toolbar-primary")
				ui.Row(c).MaxWidthPercent(100).MinWidth(0).Gap(barGap).AlignItems(ui.Center).Wrap().Justify(ui.End).Children(func() {
					buildPrimary()
					buildClose()
				})
				return
			}
			if !stacked {
				c.Key("toolbar-primary")
				ui.Row(c).MaxWidthPercent(100).MinWidth(0).Gap(barGap).AlignItems(ui.Center).Children(func() {
					buildPrimary()
					toolbarDivider(c, divMargin)
					c.Key("caller-actions")
					ui.Row(c).Bind(actionsRef).MinWidth(0).Shrink(0).Gap(barGap).AlignItems(ui.Center).Children(o.Actions)
					buildClose()
				})
				return
			}
			c.Key("toolbar-primary")
			ui.Row(c).MaxWidthPercent(100).MinWidth(0).Gap(barGap).AlignItems(ui.Center).Wrap().Justify(ui.End).Children(func() {
				buildPrimary()
				buildClose()
			})
			ui.Box(c).FillWidth().Height(1).Shrink(0).Background(t.Border.Alpha(0.65)).AccessHidden(true)
			c.Key("caller-actions")
			ui.Row(c).MaxWidthPercent(100).MinWidth(0).Gap(barGap).AlignItems(ui.Center).Wrap().Justify(ui.End).Children(o.Actions)
		})

		if o.Actions != nil && !stacked {
			services := c.Services()
			bar.DrawOver(func(_ *ui.Painter, br ui.Rect) {
				closeBox := closeRef.Bounds(c)
				actionsBox := actionsRef.Bounds(c)
				overflows := closeBox.X+closeBox.W > br.X+br.W+0.5 ||
					actionsBox.X+actionsBox.W > closeBox.X-1 ||
					br.W > maxBarW+0.5
				if overflows && !barState.stacked {
					barState.stacked = true
					barState.stackedAtW = w
					services.Invalidate()
				}
			})
		}

		// Quiet bottom caption / metadata pill when caller provides descriptive text.
		if hasFooter {
			c.Key("viewer-footer")
			pill := ui.Column(c).
				Absolute().Bottom(padY).Left(w*0.5).TranslatePercent(-50, 0).
				MaxWidth(min(float32(640), max(float32(180), w-2*padX))).
				MinWidth(0).
				Padding(6, 12).Gap(2).
				Radius(10).
				Border(1, t.Border).
				AlignItems(ui.Center).
				IgnoreInput(true)
			surface.StyleFloating(c, pill, []*theme.Appearance{o.Appearance})
			pill.Children(func() {
				if item.Title != "" || item.Metadata != "" {
					ui.Row(c).MaxWidthPercent(100).MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
						if item.Title != "" {
							ui.Text(c, item.Title).
								FontSize(theme.FontCaption).
								FontWeight(600).
								TextColor(t.Text).
								SingleLine().Ellipsis("…").MinWidth(0)
						}
						if item.Metadata != "" {
							ui.Text(c, item.Metadata).
								Shrink(0).
								FontSize(theme.FontCaption).
								FontFeatures("tnum").
								TextColor(t.TextMuted).
								SingleLine()
						}
					})
				}
				sub := item.Caption
				if item.Error != "" {
					sub = item.Error
				} else if item.Loading && hasImage {
					if sub != "" {
						sub += " · " + i18n.Text(c, "imageViewerLoading", nil)
					} else {
						sub = i18n.Text(c, "imageViewerLoading", nil)
					}
				}
				if sub != "" {
					col := t.TextMuted
					if item.Error != "" {
						col = t.Danger
					}
					ui.Text(c, sub).
						FontSize(theme.FontCaption).
						TextColor(col).
						MaxWidthPercent(100).
						SingleLine().Ellipsis("…").MinWidth(0)
				}
			})
		}
	})
}

func fittedScale(imageWidth, imageHeight, stageWidth, stageHeight float32) float32 {
	if imageWidth > 0 && imageHeight > 0 {
		scale := min(float32(1), stageWidth/imageWidth, stageHeight/imageHeight)
		if finitePositive(scale) {
			return scale
		}
	}
	return 1
}

type viewerToolbarState struct {
	stacked    bool
	stackedAtW float32
}

func toolbarDivider(c *ui.Context, margin float32) {
	ui.Box(c).Size(1, 16).Shrink(0).Margin(0, margin).Background(c.Theme().Border).AccessHidden(true)
}
