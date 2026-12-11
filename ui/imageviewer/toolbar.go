package imageviewer

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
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
	return o.state.core.IsCurrent(o.generation)
}

// Actions run after the host has finished building and may have opened another
// image, disabled the viewer panel, or hidden the window.
func (o viewerOpening) action(c *ui.Context, panel ui.Element, fn func()) func() {
	return func() {
		if o.current() && !c.WindowHidden() && panel.Valid() && !panel.IsDisabled() {
			fn()
		}
	}
}

func (o viewerOpening) zoomAction(c *ui.Context, panel ui.Element, cmd imagecore.Command) func() {
	return o.action(c, panel, func() {
		if o.state.hasLiveImage() {
			o.state.core.ApplyCommand(cmd)
		}
	})
}

func (o viewerOpening) dismiss(c *ui.Context, panel ui.Element) func() {
	return o.action(c, panel, func() {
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

func (t viewerToolbar) build(c *ui.Context, panel ui.Element, tok *theme.Tokens, o Options, dismiss func()) {
	w, _ := c.Size()
	m := imagecore.ComputeToolbarMetrics(w)
	// Native press and focus state belong to the opening that built the controls.
	c.Key("iv-tb-" + t.opening.state.core.InstanceKey() + "-" + strconv.FormatUint(t.opening.generation, 16))
	bar := ui.Column(c).
		Absolute().Top(m.PadY).End(m.PadX).
		MaxWidth(m.MaxBarW).
		MinWidth(0).
		Padding(4, m.BarPadX).Gap(4).
		AlignItems(ui.End)
	styleViewerFloating(bar, tok)

	barState := ui.Local(bar, "toolbar-layout", func() imagecore.ToolbarOverflow { return imagecore.ToolbarOverflow{} })
	closeRef := handlepool.Local(c, bar, "close-handle")
	actionsRef := handlepool.Local(c, bar, "actions-handle")
	stacked := barState.ResolveStacked(w, o.Actions != nil)

	bar.Children(func() {
		row := ui.Row(c.Key("toolbar-primary")).MaxWidthPercent(100).MinWidth(0).Gap(m.BarGap).AlignItems(ui.Center)
		if o.Actions == nil || stacked {
			row.Wrap().Justify(ui.End)
		}
		row.Children(func() {
			t.zoomControls(c, panel, tok, m.PercentMinW, m.DividerMargin)
			if o.Actions != nil && !stacked {
				toolbarDivider(c, m.DividerMargin, tok.Border.Hairline)
				ui.Row(c.Key("caller-actions")).Bind(actionsRef).MinWidth(0).Shrink(0).Gap(m.BarGap).AlignItems(ui.Center).Children(o.Actions)
			}
			toolbarDivider(c, m.DividerMargin, tok.Border.Hairline)
			t.iconButton(c.Key("viewer-close"), icons.X(), "imageViewerClose", false).
				Bind(closeRef).AutoFocus().OnClick(dismiss)
		})
		if stacked {
			divider.Divider(c, divider.Options{Hairline: true, Decorative: true})
			ui.Row(c.Key("caller-actions")).MaxWidthPercent(100).MinWidth(0).Gap(m.BarGap).AlignItems(ui.Center).Wrap().Justify(ui.End).Children(o.Actions)
		}
	})

	if o.Actions != nil && !stacked {
		rtl := c.Direction() == ui.RightToLeft
		services := c.Services()
		bar.DrawOver(func(_ *ui.Painter, br ui.Rect) {
			if barState.RecordOverflow(w, toCoreRect(br), toCoreRect(closeRef.Bounds(c)), toCoreRect(actionsRef.Bounds(c)), m.MaxBarW, rtl) {
				services.Invalidate()
			}
		})
	}
}

func (t viewerToolbar) zoomControls(c *ui.Context, panel ui.Element, tok *theme.Tokens, pctMinW, divMargin float32) {
	zoomOut := t.opening.zoomAction(c, panel, imagecore.CommandZoomOut)
	zoomIn := t.opening.zoomAction(c, panel, imagecore.CommandZoomIn)
	fit := t.opening.zoomAction(c, panel, imagecore.CommandFit)
	actualSize := t.opening.zoomAction(c, panel, imagecore.CommandActualSize)
	if t.hasImage {
		panel.OnShortcut(0, ui.KeyEqual, zoomIn)
		panel.OnShortcut(ui.Shift, ui.KeyEqual, zoomIn)
		panel.OnShortcut(0, ui.KeyMinus, zoomOut)
		panel.OnShortcut(0, ui.Key0, fit)
		panel.OnShortcut(0, ui.Key1, actualSize)
		bindViewerNumpad(c, panel, t.opening)
	}

	avail := t.opening.state.core.ToolbarAvailability(t.hasImage, t.scale)
	t.iconButton(c.Key("zoom-out"), icons.ZoomOut(), "imageViewerZoomOut", !avail.CanZoomOut).OnClick(zoomOut)

	pctText := t.opening.state.core.ScalePercent(t.hasImage, t.scale)
	ui.Box(c).MinWidth(pctMinW).Height(28).Shrink(0).Padding(0, 4).Center().Children(func() {
		ui.Text(c, pctText).
			FontSize(tok.Typography.Caption).
			FontWeight(500).
			FontFeatures("tnum").
			TextColor(tok.Text.Primary).
			SingleLine()
	})

	t.iconButton(c.Key("zoom-in"), icons.ZoomIn(), "imageViewerZoomIn", !avail.CanZoomIn).OnClick(zoomIn)
	toolbarDivider(c, divMargin, tok.Border.Hairline)
	t.modeButton(c.Key("zoom-fit"), "imageViewerFit", "imageViewerFitHint", avail.FitSelected).OnClick(fit)
	t.modeButton(c.Key("zoom-actual"), "imageViewerActual", "imageViewerActualHint", avail.ActualSelected).OnClick(actualSize)
}

func (t viewerToolbar) iconButton(c *ui.Context, icon *ui.SVG, label string, disabled bool) ui.Element {
	return button.IconButton(c, i18n.Text(c, label, nil), icon, button.Style{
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

func toolbarDivider(c *ui.Context, margin float32, border ui.Color) {
	ui.Box(c).Size(1, 16).Shrink(0).Margin(0, margin).Background(border).AccessHidden(true)
}

func bindViewerNumpad(c *ui.Context, panel ui.Element, opening viewerOpening) {
	if c.WindowHidden() {
		return
	}
	services := c.Services()
	panel.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind != ui.InputKeyDown || c.WindowHidden() || !opening.current() || !opening.state.hasLiveImage() {
			return
		}
		key, dup := numpadCodeKey(ev.Code, ev.Key)
		cmd := imagecore.ResolveNumpadCommand(key, ev.Mods != 0, dup)
		if cmd != imagecore.CommandNone && opening.state.core.ApplyCommand(cmd) {
			services.Invalidate()
		}
	})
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
