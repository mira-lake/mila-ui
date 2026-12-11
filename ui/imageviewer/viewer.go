package imageviewer

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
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
		(state.core.PaintedOpen() || hasLayout) && !inView
	now := c.Now()
	if state.core.NeedsPaintLayer(now, flightExitDuration) {
		// The dialog and its paint layers live at window scope. Suspend all
		// three together while the retained owner has no usable layout.
		if !overlay.WatchAnchorLayout(c, owner, owner, nil) || !hasLayout || owner.IsDisabled() {
			if state.core.SuspendPaint() {
				c.Invalidate() // A thumbnail outside this route can now show its image.
			}
			return ui.Element{}
		}
	}
	step := state.core.AdvancePaint(now, reduceMotion, hidden, flightExitDuration)
	switch step.Action {
	case imagecore.PaintNone:
		return ui.Element{}
	case imagecore.PaintExitFlight:
		overlay.Owner(c, "iv-paint-"+state.core.InstanceKey()).Children(func() {
			viewerFlightLayer(c, step.Generation)
		})
		return ui.Element{}
	}
	reduceMotion = step.ReduceMotion
	if step.NeedInvalidate {
		c.Invalidate() // Thumbnails may already have built in this frame.
	}

	w, h := c.Size()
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

	iw, ih := ui.ImageSize(item.Image)
	layout := state.core.ResolveStage(imagecore.StageInput{
		WindowW:     w,
		WindowH:     h,
		ImageW:      iw,
		ImageH:      ih,
		HasImage:    item.Image != nil,
		HasTitle:    item.Title != "",
		HasCaption:  item.Caption != "",
		HasMetadata: item.Metadata != "",
		Loading:     item.Loading,
		HasError:    item.Error != "",
		HideCaption: o.HideCaption,
	})
	tok := theme.TokensOf(c)
	media := mediaTokens(&tok)

	paintLayer := overlay.Owner(c, "iv-paint-"+state.core.InstanceKey())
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

	imgRect := renderViewerFlightLayer(c, paintLayer, state, item, layout, step.Generation, tok, media, chromeFade, reduceMotion)

	// Overlay 3 (top): Modal dialog shell for focus trap, Escape dismissal, stage gestures,
	// and crisp Mila-themed floating controls above both scrim and zoomed image.
	opening := viewerOpening{state: state, generation: step.Generation}
	open := state.core.IsOpen()
	panel := ui.DialogBase(c.Key("iv-modal-"+state.core.InstanceKey()), &open, func(back, p ui.Element) {
		// The native modal owns focus. Its chrome disappears with that scope;
		// only the inert scrim and image flight are retained for exit.
		chromeEnter := chromeFade
		chromeEnter.Exit = nil
		back.Background(ui.Transparent).Transition(chromeEnter)
		p.Size(layout.WindowW, layout.WindowH).MinWidth(0).Label(label)
		if item.Caption != "" {
			p.Description(item.Caption)
		}
	})
	if !open {
		state.Close()
		return panel
	}
	dismiss := opening.dismiss(c, panel)
	panel.OnShortcut(0, ui.KeyEscape, dismiss)
	bindViewerPanShortcuts(c, panel, opening, state, layout)

	// Build descendants after DialogBase returns so AutoFocus preserves the
	// opener recorded by MyGo for focus restoration on dismissal.
	return panel.Children(func() {
		bindViewerStageGestures(c, opening, state, layout, imgRect, hidden, dismiss)

		if !layout.HasImage {
			c.Key("viewer-empty")
			emptyMsg := item.Error
			if emptyMsg == "" && item.Loading {
				emptyMsg = i18n.Text(c, "imageViewerLoading", nil)
			}
			if emptyMsg == "" {
				emptyMsg = i18n.Text(c, "imageViewerUnavailable", nil)
			}
			card := ui.Column(c).
				Absolute().Left(layout.WindowW*0.5).Top(layout.WindowH*0.5).TranslatePercent(-50, -50).
				MaxWidth(layout.EmptyMaxW).
				Padding(16, 20).
				AlignItems(ui.Center).Gap(6)
			styleViewerFloating(card, &tok)
			card.Children(func() {
				ui.Icon(c, icons.Image()).Size(20, 20).TextColor(tok.Text.Muted)
				ui.Text(c, emptyMsg).FontSize(tok.Typography.Body).TextColor(tok.Text.Primary).LineHeight(1.5)
			})
		}

		toolbar := viewerToolbar{
			opening: opening, scale: layout.Scale, hasImage: layout.HasImage, reduceMotion: reduceMotion,
		}
		toolbar.build(c, panel, &tok, o, dismiss)

		// Quiet bottom caption / metadata pill when caller provides descriptive text.
		if layout.HasFooter {
			renderViewerFooter(c, layout, item, o.HideCaption, &tok)
		}
	})
}

func renderViewerFlightLayer(
	c *ui.Context,
	paintLayer ui.Element,
	state *State,
	item Item,
	layout imagecore.StageLayout,
	generation uint64,
	tok theme.Tokens,
	media *theme.Tokens,
	chromeFade ui.ElementTransition,
	reduceMotion bool,
) imagecore.Rect {
	matteBorder := media.Border.Subtle
	if media.HighContrast {
		matteBorder = media.Border.Control
	}
	shownW, shownH := layout.TargetW, layout.TargetH
	shownScale := layout.Scale
	shownPanX, shownPanY := state.core.Pan()

	// Overlay 2 (middle): A flight belongs to one opening. Replacing the
	// opening drops its whole layer, while a close retains the layer for exit.
	var flightLayer ui.Element
	paintLayer.Children(func() {
		flightLayer = viewerFlightLayer(c, generation)
	})
	if layout.HasImage {
		var trigRect imagecore.Rect
		if item.Trigger != nil {
			trigRect = toCoreRect(item.Trigger.Bounds(c))
		}
		panX, panY := state.core.Pan()

		flightLayer.Children(func() {
			c.Key("image")
			flight := ui.Box(c).Absolute().IgnoreInput(true).AccessHidden(true)

			if reduceMotion || state.core.Immediate() {
				shownScale = flight.Jump("width", layout.TargetW) / layout.ImageW
				shownPanX = flight.Jump("px", panX)
				shownPanY = flight.Jump("py", panY)
			} else {
				zoomAnim := ui.Animation{Duration: theme.DurationNormal, Ease: ui.EaseOut}
				shownScale = flight.AnimateTo("width", layout.TargetW, zoomAnim) / layout.ImageW
				shownPanX = flight.AnimateTo("px", panX, zoomAnim)
				shownPanY = flight.AnimateTo("py", panY, zoomAnim)
			}
			shownW = layout.ImageW * shownScale
			shownH = layout.ImageH * shownScale

			radius := theme.OuterRadius(tok.Radius.Panel, 2)
			if layout.ImageOverflows(shownW, shownH) {
				radius = tok.Radius.Small
			}
			flight.Left(layout.CenterX-layout.FitW*0.5).Top(layout.CenterY-layout.FitH*0.5).Size(layout.FitW, layout.FitH).Radius(radius).
				Background(media.Surface.Base).
				Border(1, matteBorder)
			media.Shadow.Modal.Apply(flight)
			// Transform the fitted box so zoom frames do not relayout its image and shadow.
			flight.Translate(shownPanX, shownPanY).Scale(shownScale/layout.FitScale, shownScale/layout.FitScale)

			var flightTrans ui.ElementTransition
			if reduceMotion {
				flightTrans = chromeFade
			} else if motionDelta := layout.FlightMotion(shownW, shownH, shownPanX, shownPanY, trigRect); motionDelta.HasTrigger {
				openSpring := ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0}}
				flightTrans = ui.ElementTransition{
					Colors:       true,
					Animation:    &openSpring,
					ExitDuration: flightExitDuration,
					ExitEase:     ui.EaseOut,
					Enter: &ui.Motion{
						X:       motionDelta.EnterX,
						Y:       motionDelta.EnterY,
						Scale:   motionDelta.EnterScale,
						Opacity: 0.92,
					},
					Exit: &ui.Motion{
						X:       motionDelta.ExitX,
						Y:       motionDelta.ExitY,
						Scale:   motionDelta.ExitScale,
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
	state.core.ClearImmediate()

	return layout.ImageRect(shownW, shownH, shownPanX, shownPanY)
}

func styleViewerFloating(panel ui.Element, tok *theme.Tokens) ui.Element {
	tok.ApplyFloating(panel)
	if tok.HighContrast && !tok.Traits.StrokeElevation {
		panel.BorderColor(tok.Border.Control)
	}
	return panel
}

func viewerFlightLayer(c *ui.Context, generation uint64) ui.Element {
	return ui.Box(c.Key("iv-flight-" + strconv.FormatUint(generation, 16))).Absolute().Fill().PassThrough()
}
