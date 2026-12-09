package imageviewer

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures a single-image Viewer mount. All callbacks build
// synchronously during the active frame and must not retain Elements. A host
// action that targets one opening should capture State.Request when built and
// compare it with the current request in its activation callback.
type Options struct {
	Label        string
	Actions      func()
	HideCaption  bool
	ReduceMotion bool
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

// Media backing and the over-image badge use dark roles in light windows.
var (
	darkMediaTokens         = theme.TokensFor(theme.Theme(true))
	darkMediaContrastTokens = theme.NewAppearance(theme.AppearanceOptions{
		Mode: theme.AppearanceDark, HighContrast: true,
	}).Tokens()
)

func mediaTokens(window *theme.Tokens) *theme.Tokens {
	if window.Mode != theme.AppearanceLight {
		return window
	}
	if window.HighContrast {
		return &darkMediaContrastTokens
	}
	return &darkMediaTokens
}

// Viewer mounts the modal single-image zoom stage while state is open. Place it
// once per window scope (or per owner container with a stable Key). Once
// closed and settled, Viewer builds nothing and requests zero frames. Passing a
// nil state returns an empty element.
func Viewer(c *ui.Context, state *State, o Options) ui.Element {
	if state == nil {
		return ui.Element{}
	}
	owner := ui.Box(c).Absolute().Left(0).Top(0).Size(1, 1).IgnoreInput(true).AccessHidden(true)
	hidden := c.WindowHidden()
	inView := owner.InView()
	hasLayout := owner.LayoutBounds().W > 0
	reduceMotion := motion.Reduced(c, o.ReduceMotion) || owner.IsDisabled() || hidden ||
		(state.paintedOpen || hasLayout) && !inView
	now := c.Now()
	if state.open || state.paintedOpen || now.Before(state.paintUntil) {
		// The dialog and its paint layers live at window scope. Suspend all
		// three together while the retained owner has no usable layout.
		if !overlay.WatchAnchorLayout(c, owner, owner, nil) || !hasLayout || owner.IsDisabled() {
			state.resetGesture()
			if state.paintedOpen {
				state.paintedOpen = false
				c.Invalidate() // A thumbnail outside this route can now show its image.
			}
			state.paintUntil = time.Time{}
			return ui.Element{}
		}
	}
	if !state.open {
		if state.paintedOpen {
			state.paintedOpen = false
			state.paintUntil = now.Add(flightExitDuration)
		}
		if reduceMotion {
			state.paintUntil = time.Time{}
		}
		if now.Before(state.paintUntil) {
			overlay.Owner(c, "iv-paint-"+state.stateID()).Children(func() {
				viewerFlightLayer(c, state.paintedGeneration)
			})
		}
		return ui.Element{}
	}
	// Returning to the same open image does not start another opening flight.
	reduceMotion = reduceMotion || (!state.paintedOpen && state.paintedGeneration == state.req.Generation)
	if !state.paintedOpen {
		state.paintedOpen = true
		c.Invalidate() // Thumbnails may already have built in this frame.
	}
	state.paintedGeneration = state.req.Generation
	if hidden {
		state.resetGesture()
	}

	w, h := c.Size()
	if w <= 0 {
		w = 1
	}
	if h <= 0 {
		h = 1
	}
	item := state.item
	label := o.Label
	if label == "" {
		label = item.Title
	}
	if label == "" {
		label = i18n.Text(c, "imageViewerLabel", nil)
	}

	chromeFade := ui.ElementTransition{
		Duration:     220 * time.Millisecond,
		ExitDuration: 190 * time.Millisecond,
		Ease:         ui.EaseOut,
		ExitEase:     ui.EaseOut,
		Enter:        &ui.Motion{Opacity: 0},
		Exit:         &ui.Motion{Opacity: 0},
	}

	if reduceMotion {
		// MyGo uses a negative transition duration for an instant change.
		chromeFade = ui.ElementTransition{Duration: -1, ExitDuration: -1}
	}

	layout := computeViewerStageLayout(state, item, w, h, o.HideCaption)
	tok := theme.TokensOf(c)
	media := mediaTokens(&tok)

	paintLayer := overlay.Owner(c, "iv-paint-"+state.stateID())
	// Overlay 1 (bottom): Calm stage scrim (fades independently of image flight).
	paintLayer.Children(func() {
		c.Key("viewer-scrim")
		ui.Box(c).
			Absolute().Left(0).Top(0).Right(0).Bottom(0).
			Background(media.Surface.Scrim).
			IgnoreInput(true).
			AccessHidden(true).
			Transition(chromeFade)
	})

	imgRect := renderViewerFlightLayer(c, paintLayer, state, item, layout, tok, media, chromeFade, reduceMotion)

	// Overlay 3 (top): Modal dialog shell for focus trap, Escape dismissal, stage gestures,
	// and crisp Mila-themed floating controls above both scrim and zoomed image.
	opening := viewerOpening{state: state, generation: state.req.Generation}
	dismiss := opening.dismiss(c)
	panel := ui.DialogBase(c.Key("iv-modal-"+state.stateID()), &state.open, func(back, p ui.Element) {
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
	bindViewerPanShortcuts(panel, opening, state, layout)

	// Build descendants after DialogBase returns so AutoFocus preserves the
	// opener recorded by MyGo for focus restoration on dismissal.
	return panel.Children(func() {
		bindViewerStageGestures(c, opening, state, layout, imgRect, hidden, dismiss)

		if !layout.hasImage {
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
				Padding(16, 20).
				AlignItems(ui.Center).Gap(6)
			styleViewerFloating(card, &tok)
			card.Children(func() {
				ui.Icon(c, icons.Image()).Size(20, 20).TextColor(tok.Text.Muted)
				ui.Text(c, emptyMsg).FontSize(tok.Typography.Body).TextColor(tok.Text.Primary).LineHeight(1.5)
			})
		}

		toolbar := viewerToolbar{
			opening: opening, scale: layout.scale, hasImage: layout.hasImage, reduceMotion: reduceMotion,
		}
		toolbar.build(c, panel, &tok, o, dismiss)

		// Quiet bottom caption / metadata pill when caller provides descriptive text.
		if layout.hasFooter {
			renderViewerFooter(c, w, item, layout.title, layout.caption, layout.metadata, layout.hasImage, &tok)
		}

	})
}

type viewerStageLayout struct {
	title, caption, metadata string
	iw, ih                   float32
	hasImage, hasFooter      bool
	stageW, stageH           float32
	stageCX, stageCY         float32
	fit, scale               float32
	targetW, targetH         float32
	canPan                   bool
	viewport                 stageViewport
}

func computeViewerStageLayout(state *State, item Item, w, h float32, hideCaption bool) viewerStageLayout {
	title, caption, metadata := item.Title, item.Caption, item.Metadata
	if hideCaption {
		title, caption, metadata = "", "", ""
	}
	iw, ih := ui.ImageSize(item.Image)
	hasImage := item.Image != nil && iw > 0 && ih > 0
	hasFooter := title != "" || caption != "" || metadata != "" || (hasImage && (item.Loading || item.Error != ""))
	sidePad := float32(24)
	if w < 560 {
		sidePad = 12
	}
	_, chromePadY := viewerChromePadding(w)
	topPad := float32(64)
	bottomPad := float32(24)
	if hasFooter {
		hasTopLine := title != "" || metadata != ""
		hasSubLine := caption != "" || (hasImage && (item.Loading || item.Error != ""))
		footerH := float32(32)
		if hasTopLine && hasSubLine {
			footerH = 56
		}
		bottomPad = chromePadY + footerH + 16
	}
	stageX := sidePad
	stageY := topPad
	stageW := max(float32(1), w-2*sidePad)
	stageH := max(float32(1), h-topPad-bottomPad)
	stageCX := stageX + stageW*0.5
	stageCY := stageY + stageH*0.5

	fit := fittedScale(iw, ih, stageW, stageH)
	state.lastFitScale = 0
	if hasImage {
		state.lastFitScale = fit
		for _, action := range state.pending {
			state.zoom(action)
		}
		state.pending = nil
	}

	scale := state.currentScale(fit)
	state.lastEffective = scale

	targetW := iw * scale
	targetH := ih * scale
	state.panX = clampPanAxis(state.panX, targetW, stageW)
	state.panY = clampPanAxis(state.panY, targetH, stageH)

	canPan := hasImage && (targetW > stageW+0.5 || targetH > stageH+0.5)
	return viewerStageLayout{
		title:     title,
		caption:   caption,
		metadata:  metadata,
		iw:        iw,
		ih:        ih,
		hasImage:  hasImage,
		hasFooter: hasFooter,
		stageW:    stageW,
		stageH:    stageH,
		stageCX:   stageCX,
		stageCY:   stageCY,
		fit:       fit,
		scale:     scale,
		targetW:   targetW,
		targetH:   targetH,
		canPan:    canPan,
		viewport:  stageViewport{state: state, width: stageW, height: stageH, centerX: stageCX, centerY: stageCY},
	}
}

func renderViewerFlightLayer(
	c *ui.Context,
	paintLayer ui.Element,
	state *State,
	item Item,
	layout viewerStageLayout,
	tok theme.Tokens,
	media *theme.Tokens,
	chromeFade ui.ElementTransition,
	reduceMotion bool,
) ui.Rect {
	matteBorder := media.Border.Subtle
	if media.HighContrast {
		matteBorder = media.Border.Control
	}
	shownW, shownH := layout.targetW, layout.targetH
	shownScale := layout.scale
	shownPanX, shownPanY := state.panX, state.panY

	// Overlay 2 (middle): A flight belongs to one opening. Replacing the
	// opening drops its whole layer, while a close retains the layer for exit.
	var flightLayer ui.Element
	paintLayer.Children(func() {
		flightLayer = viewerFlightLayer(c, state.paintedGeneration)
	})
	if layout.hasImage {
		var trigRect ui.Rect
		if item.Trigger != nil {
			trigRect = item.Trigger.Bounds(c)
		}
		hasTrigger := trigRect.W > 0 && trigRect.H > 0

		flightLayer.Children(func() {
			c.Key("image")
			flight := ui.Box(c).Absolute().IgnoreInput(true).AccessHidden(true)

			if reduceMotion || state.immediate {
				shownScale = flight.Jump("width", layout.targetW) / layout.iw
				shownPanX = flight.Jump("px", state.panX)
				shownPanY = flight.Jump("py", state.panY)
			} else {
				zoomAnim := ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut}
				shownScale = flight.AnimateTo("width", layout.targetW, zoomAnim) / layout.iw
				shownPanX = flight.AnimateTo("px", state.panX, zoomAnim)
				shownPanY = flight.AnimateTo("py", state.panY, zoomAnim)
			}
			shownW = layout.iw * shownScale
			shownH = layout.ih * shownScale

			imgX := layout.stageCX + shownPanX - shownW*0.5
			imgY := layout.stageCY + shownPanY - shownH*0.5
			imgCX := imgX + shownW*0.5
			imgCY := imgY + shownH*0.5

			radius := theme.OuterRadius(tok.Radius.Panel, 2)
			if shownW > layout.stageW || shownH > layout.stageH {
				radius = tok.Radius.Small
			}
			fitW := layout.iw * layout.fit
			fitH := layout.ih * layout.fit
			flight.Left(layout.stageCX-fitW*0.5).Top(layout.stageCY-fitH*0.5).Size(fitW, fitH).Radius(radius).
				Background(media.Surface.Base).
				Border(1, matteBorder)
			media.Shadow.Modal.Apply(flight)
			// Transform the fitted box so zoom frames do not relayout its image and shadow.
			flight.Translate(shownPanX, shownPanY).Scale(shownScale/layout.fit, shownScale/layout.fit)

			var flightTrans ui.ElementTransition
			if reduceMotion {
				flightTrans = chromeFade
			} else if hasTrigger {
				tcx := trigRect.X + trigRect.W*0.5
				tcy := trigRect.Y + trigRect.H*0.5
				fitX := layout.stageCX - fitW*0.5
				fitY := layout.stageCY - fitH*0.5
				fitCX := fitX + fitW*0.5
				fitCY := fitY + fitH*0.5
				enterScale := max(float32(0.04), min(float32(4), min(trigRect.W/fitW, trigRect.H/fitH)))
				exitScale := max(float32(0.04), min(float32(4), min(trigRect.W/shownW, trigRect.H/shownH)))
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
				openSpring := ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSlow, Bounce: 0}}
				flightTrans = ui.ElementTransition{
					Colors:       true,
					Animation:    &openSpring,
					ExitDuration: theme.DurationNormal,
					ExitEase:     ui.EaseOut,
					Enter:        &ui.Motion{Scale: 0.94, Opacity: 0},
					Exit:         &ui.Motion{Scale: 0.95, Opacity: 0},
				}
			}
			flight.Transition(flightTrans)
			flight.Children(func() {
				// Round the image primitive itself. A transformed ancestor Clip
				// rasterizes and uploads a viewport-sized coverage mask each frame.
				ui.Image(c, item.Image).Fill().Fit(ui.Contain).Radius(theme.NestedRadius(radius, theme.BorderWidthBase))
			})
		})
	}
	state.immediate = false

	return ui.Rect{
		X: layout.stageCX + shownPanX - shownW*0.5,
		Y: layout.stageCY + shownPanY - shownH*0.5,
		W: shownW,
		H: shownH,
	}
}

func bindViewerPanShortcuts(panel ui.Element, opening viewerOpening, state *State, layout viewerStageLayout) {
	if !layout.canPan {
		return
	}
	panBy := func(dx, dy float32) func() {
		return opening.action(func() {
			tw, th, panable := layout.viewport.liveTargetSpan()
			if panable {
				state.panX = clampPanAxis(state.panX+dx, tw, layout.stageW)
				state.panY = clampPanAxis(state.panY+dy, th, layout.stageH)
				state.immediate = false
			}
		})
	}
	for _, mod := range []ui.Modifiers{0, ui.Shift} {
		step := float32(48)
		if mod == ui.Shift {
			step = 144
		}
		panel.OnShortcut(mod, ui.KeyLeft, panBy(step, 0))
		panel.OnShortcut(mod, ui.KeyRight, panBy(-step, 0))
		panel.OnShortcut(mod, ui.KeyUp, panBy(0, step))
		panel.OnShortcut(mod, ui.KeyDown, panBy(0, -step))
	}
}

func bindViewerStageGestures(
	c *ui.Context,
	opening viewerOpening,
	state *State,
	layout viewerStageLayout,
	imgRect ui.Rect,
	hidden bool,
	dismiss func(),
) {
	c.Key("stage-surface")
	stage := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).KeepFocus()
	if state.backdropTap {
		stage.OnClick(dismiss)
	}
	if state.drag.active && layout.canPan {
		stage.Cursor(ui.CursorGrabbing)
	} else if layout.canPan {
		stage.Cursor(ui.CursorGrab)
	}

	stage.HandleInput(func(ev ui.InputEvent) bool {
		if hidden || !opening.current() {
			return false
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button != 0 {
				return false
			}
			state.backdropTap = false
			onImage := layout.hasImage && imgRect.Contains(ev.X, ev.Y)
			if ev.Clicks >= 2 && onImage {
				state.drag = stageDrag{}
				layout.viewport.togglePointZoom(ev.X, ev.Y)
				return true
			}
			state.drag = stageDrag{
				active: true, onImage: onImage,
				startX: ev.X, startY: ev.Y, lastX: ev.X, lastY: ev.Y,
			}
			return true

		case ui.InputPointerMove:
			drag := &state.drag
			if !drag.active {
				return false
			}
			dx, dy := ev.X-drag.startX, ev.Y-drag.startY
			if dx*dx+dy*dy > 16 {
				drag.moved = true
			}
			if tw, th, panable := layout.viewport.liveTargetSpan(); panable {
				// Another input can zoom or move the image while the button
				// is held. Apply only this move to the live viewport.
				state.panX = clampPanAxis(state.panX+(ev.X-drag.lastX), tw, layout.stageW)
				state.panY = clampPanAxis(state.panY+(ev.Y-drag.lastY), th, layout.stageH)
				state.immediate = true
			}
			drag.lastX, drag.lastY = ev.X, ev.Y
			return true

		case ui.InputPointerUp:
			if ev.Button != 0 || !state.drag.active {
				return false
			}
			state.backdropTap = !ev.Canceled && !state.drag.moved && !state.drag.onImage
			state.drag = stageDrag{}
			return true

		case ui.InputZoom:
			if !layout.hasImage || ev.Scale <= 0 {
				return false
			}
			layout.viewport.zoomAround(ev.X, ev.Y, ev.Scale, true)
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
				layout.viewport.zoomAround(ev.X, ev.Y, factor, true)
				return true
			}
			if tw, th, panable := layout.viewport.liveTargetSpan(); panable {
				state.panX = clampPanAxis(state.panX-ev.DX, tw, layout.stageW)
				state.panY = clampPanAxis(state.panY-ev.DY, th, layout.stageH)
				state.immediate = true
			}
			return true

		}
		return false
	})
}

func styleViewerFloating(panel ui.Element, tok *theme.Tokens) ui.Element {
	tok.ApplyFloating(panel)
	if tok.HighContrast && tok.Mode != theme.AppearanceBlack {
		panel.BorderColor(tok.Border.Control)
	}
	return panel
}

func viewerFlightLayer(c *ui.Context, generation uint64) ui.Element {
	return ui.Box(c.Key("iv-flight-" + strconv.FormatUint(generation, 16))).Absolute().Fill().PassThrough()
}
