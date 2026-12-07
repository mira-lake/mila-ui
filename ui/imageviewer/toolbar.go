package imageviewer

import (
	"fmt"
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type viewerOpening struct {
	state      *State
	generation uint64
}

func (o viewerOpening) current() bool {
	return o.state.open && o.state.req.Generation == o.generation
}

// Actions run after the host has finished building and may have opened another image.
func (o viewerOpening) action(fn func()) func() {
	return func() {
		if o.current() {
			fn()
		}
	}
}

func (o viewerOpening) dismiss(c *ui.Context) func() {
	return o.action(func() {
		// The dialog remembers its original opener; the live occurrence may
		// have changed. Actions run after all triggers have been built, so
		// focusing this pass's element never leaves a request on a missing one.
		if trigger := o.state.item.Trigger; trigger != nil {
			control := c.Resolve(*trigger)
			if control.Valid() && !control.IsDisabled() {
				control.Focus()
			}
		}
		o.state.Close()
	})
}

type viewerToolbar struct {
	opening                viewerOpening
	scale                  float32
	hasImage, reduceMotion bool
}

func viewerChromePadding(w float32) (x, y float32) {
	if w < 520 {
		return 10, 8
	}
	return 16, 12
}

func (t viewerToolbar) build(c *ui.Context, panel ui.Element, tok *theme.Tokens, o Options, dismiss func()) {
	w, _ := c.Size()
	padX, padY := viewerChromePadding(w)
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
	// Native press and focus state belong to the opening that built the controls.
	c.Key("iv-tb-" + t.opening.state.stateID() + "-" + strconv.FormatUint(t.opening.generation, 16))
	bar := ui.Column(c).
		Absolute().Top(padY).Right(padX).
		MaxWidth(maxBarW).
		MinWidth(0).
		Padding(4, barPadX).Gap(4).
		AlignItems(ui.End)
	styleViewerFloating(bar, tok)

	barState := ui.Local(bar, "toolbar-layout", func() viewerToolbarState { return viewerToolbarState{} })
	closeRef := handlepool.Local(c, bar, "close-handle")
	actionsRef := handlepool.Local(c, bar, "actions-handle")
	if o.Actions == nil || w > barState.stackedAtW+24 {
		barState.stacked = false
	}
	stacked := o.Actions != nil && (narrowBar || barState.stacked)
	bar.Children(func() {
		row := ui.Row(c.Key("toolbar-primary")).MaxWidthPercent(100).MinWidth(0).Gap(barGap).AlignItems(ui.Center)
		if o.Actions == nil || stacked {
			row.Wrap().Justify(ui.End)
		}
		row.Children(func() {
			t.zoomControls(c, panel, tok, pctMinW, divMargin)
			if o.Actions != nil && !stacked {
				toolbarDivider(c, divMargin, tok.Border.Hairline)
				ui.Row(c.Key("caller-actions")).Bind(actionsRef).MinWidth(0).Shrink(0).Gap(barGap).AlignItems(ui.Center).Children(o.Actions)
			}
			toolbarDivider(c, divMargin, tok.Border.Hairline)
			t.iconButton(c.Key("viewer-close"), "x", "imageViewerClose", false).
				Bind(closeRef).AutoFocus().OnClick(dismiss)
		})
		if stacked {
			divider.Divider(c, divider.Options{Hairline: true, Decorative: true})
			ui.Row(c.Key("caller-actions")).MaxWidthPercent(100).MinWidth(0).Gap(barGap).AlignItems(ui.Center).Wrap().Justify(ui.End).Children(o.Actions)
		}
	})

	if o.Actions != nil && !stacked {
		services := c.Services()
		blackBar := tok.Mode == theme.AppearanceBlack
		barRadius := tok.Radius.Panel
		var barSpec theme.CornerBracketSpec
		if blackBar {
			barSpec = tok.OLEDCornerSpec(true, theme.CornerBracketRest)
		}
		bar.DrawOver(func(p *ui.Painter, br ui.Rect) {
			if blackBar {
				theme.PaintCornerBrackets(p, br, barRadius, barSpec)
			}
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
}

func (t viewerToolbar) zoomControls(c *ui.Context, panel ui.Element, tok *theme.Tokens, pctMinW, divMargin float32) {
	state := t.opening.state
	scale, hasImage := t.scale, t.hasImage
	zoomOut := t.opening.action(state.ZoomOut)
	zoomIn := t.opening.action(state.ZoomIn)
	fit := t.opening.action(state.Fit)
	actualSize := t.opening.action(state.ActualSize)
	if hasImage {
		panel.OnShortcut(0, ui.KeyEqual, zoomIn)
		panel.OnShortcut(ui.Shift, ui.KeyEqual, zoomIn)
		panel.OnShortcut(0, ui.KeyMinus, zoomOut)
		panel.OnShortcut(0, ui.Key0, fit)
		panel.OnShortcut(0, ui.Key1, actualSize)
		bindViewerNumpad(c, panel, t.opening)
	}

	zoomOutScale := clampZoom(scale/zoomStepFactor, scale)
	zoomInScale := clampZoom(scale*zoomStepFactor, scale)
	canZoomOut := hasImage && zoomOutScale < scale
	canZoomIn := hasImage && zoomInScale > scale
	atFit := state.mode == zoomFit && math.Abs(float64(state.panX)) < 0.5 && math.Abs(float64(state.panY)) < 0.5
	// Fit can also display 100%. Choosing 1:1 keeps that scale when the window resizes.
	atActual := hasImage && state.mode == zoomCustom && scale == 1

	t.iconButton(c.Key("zoom-out"), "zoom-out", "imageViewerZoomOut", !canZoomOut).OnClick(zoomOut)

	pctText := "—"
	if hasImage {
		pctText = fmt.Sprintf("%.0f%%", scale*100)
	}
	ui.Box(c).MinWidth(pctMinW).Height(28).Shrink(0).Padding(0, 4).Center().Children(func() {
		ui.Text(c, pctText).
			FontSize(tok.Typography.Caption).
			FontWeight(500).
			FontFeatures("tnum").
			TextColor(tok.Text.Primary).
			SingleLine()
	})

	t.iconButton(c.Key("zoom-in"), "zoom-in", "imageViewerZoomIn", !canZoomIn).OnClick(zoomIn)
	toolbarDivider(c, divMargin, tok.Border.Hairline)
	t.modeButton(c.Key("zoom-fit"), "imageViewerFit", "imageViewerFitHint", hasImage && atFit).OnClick(fit)
	t.modeButton(c.Key("zoom-actual"), "imageViewerActual", "imageViewerActualHint", atActual).OnClick(actualSize)
}

func (t viewerToolbar) iconButton(c *ui.Context, icon, label string, disabled bool) ui.Element {
	return button.IconButton(c, i18n.Text(c, label, nil), icons.Must(icon), button.Style{
		Variant: button.Quiet, Size: button.Small, ReduceMotion: t.reduceMotion,
		Disabled: disabled,
	}).Shrink(0)
}

func (t viewerToolbar) modeButton(c *ui.Context, text, label string, selected bool) ui.Element {
	variant := button.Quiet
	if selected {
		variant = button.Neutral
	}
	return button.Button(c, i18n.Text(c, text, nil), button.Options{
		Style: button.Style{
			Variant: variant, Size: button.Small, ReduceMotion: t.reduceMotion,
			Disabled: !t.hasImage || selected,
		},
	}).Shrink(0).Label(i18n.Text(c, label, nil))
}

type viewerToolbarState struct {
	stacked    bool
	stackedAtW float32
}

func toolbarDivider(c *ui.Context, margin float32, border ui.Color) {
	ui.Box(c).Size(1, 16).Shrink(0).Margin(0, margin).Background(border).AccessHidden(true)
}

func bindViewerNumpad(c *ui.Context, panel ui.Element, opening viewerOpening) {
	if c.WindowHidden() {
		return
	}
	services := c.Services()
	panel.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind != ui.InputKeyDown || ev.Mods != 0 || !opening.current() {
			return
		}
		// Some platforms also deliver the keypad's logical shortcut.
		switch ev.Code {
		case ui.CodeNumpadAdd:
			if ev.Key == ui.KeyEqual {
				return
			}
			opening.state.ZoomIn()
		case ui.CodeNumpadSubtract:
			if ev.Key == ui.KeyMinus {
				return
			}
			opening.state.ZoomOut()
		case ui.CodeNumpad0:
			if ev.Key == ui.Key0 {
				return
			}
			opening.state.Fit()
		case ui.CodeNumpad1:
			if ev.Key == ui.Key1 {
				return
			}
			opening.state.ActualSize()
		default:
			return
		}
		services.Invalidate()
	})
}
