package imageviewer

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/imagecore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderViewerFooter(c *ui.Context, layout imagecore.StageLayout, item Item, hideCaption bool, tok *theme.Tokens) {
	title, caption, metadata := item.Title, item.Caption, item.Metadata
	if hideCaption {
		title, caption, metadata = "", "", ""
	}
	c.Key("viewer-footer")
	pill := ui.Column(c).
		Absolute().Bottom(layout.FooterPadY).Left(layout.WindowW*0.5).TranslatePercent(-50, 0).
		MaxWidth(layout.FooterMaxW).
		MinWidth(0).
		Padding(6, 12).Gap(2).
		AlignItems(ui.Center).
		IgnoreInput(true)
	styleViewerFloating(pill, tok)
	pill.Children(func() {
		if title != "" || metadata != "" {
			ui.Row(c).MaxWidthPercent(100).MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
				if title != "" {
					ui.Text(c, title).
						FontSize(tok.Typography.Caption).
						FontWeight(600).
						TextColor(tok.Text.Primary).
						SingleLine().Ellipsis("…").MinWidth(0)
				}
				if metadata != "" {
					ui.Text(c, metadata).
						Shrink(0).
						FontSize(tok.Typography.Caption).
						FontFeatures("tnum").
						TextColor(tok.Text.Muted).
						SingleLine()
				}
			})
		}
		sub := caption
		if layout.HasImage && item.Error != "" {
			sub = item.Error
		} else if item.Loading && layout.HasImage {
			if sub != "" {
				sub += " · " + i18n.Text(c, "imageViewerLoading", nil)
			} else {
				sub = i18n.Text(c, "imageViewerLoading", nil)
			}
		}
		if sub != "" {
			col := tok.Text.Muted
			if layout.HasImage && item.Error != "" {
				col = tok.Status.Danger.Text
			}
			ui.Text(c, sub).
				FontSize(tok.Typography.Caption).
				TextColor(col).
				MaxWidthPercent(100).
				SingleLine().Ellipsis("…").MinWidth(0)
		}
	})
}

func bindViewerPanShortcuts(c *ui.Context, panel ui.Element, opening viewerOpening, state *State, layout imagecore.StageLayout) {
	if !layout.CanPan {
		return
	}
	panBy := func(dir imagecore.PanDirection, fast bool) func() {
		dx, dy := imagecore.PanStepDelta(dir, fast)
		return opening.action(c, panel, func() {
			if state.item.Image == nil {
				return
			}
			iw, ih := ui.ImageSize(state.item.Image)
			state.core.PanBy(dx, dy, iw, ih, layout, false)
		})
	}
	for _, mod := range []ui.Modifiers{0, ui.Shift} {
		fast := mod == ui.Shift
		panel.OnShortcut(mod, ui.KeyLeft, panBy(imagecore.PanLeft, fast))
		panel.OnShortcut(mod, ui.KeyRight, panBy(imagecore.PanRight, fast))
		panel.OnShortcut(mod, ui.KeyUp, panBy(imagecore.PanUp, fast))
		panel.OnShortcut(mod, ui.KeyDown, panBy(imagecore.PanDown, fast))
	}
}

func bindViewerStageGestures(
	c *ui.Context,
	opening viewerOpening,
	state *State,
	layout imagecore.StageLayout,
	imgRect imagecore.Rect,
	hidden bool,
	dismiss func(),
) {
	c.Key("stage-surface")
	stage := ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).KeepFocus()
	if state.core.BackdropTap() {
		stage.OnClick(dismiss)
	}
	if state.core.DragActive() && layout.CanPan {
		stage.Cursor(ui.CursorGrabbing)
	} else if layout.CanPan {
		stage.Cursor(ui.CursorGrab)
	}

	stage.HandleInput(func(ev ui.InputEvent) bool {
		if hidden || c.WindowHidden() || !opening.current() {
			return false
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button != 0 {
				return false
			}
			iw, ih := ui.ImageSize(state.item.Image)
			onImage := state.item.Image != nil && imagecore.ValidImageSize(iw, ih) && imgRect.Contains(ev.X, ev.Y)
			switch state.core.PointerDown(ev.X, ev.Y, ev.Clicks, onImage) {
			case imagecore.PointerDownToggleZoom:
				state.core.TogglePointZoom(ev.X, ev.Y, iw, ih, layout)
				return true
			case imagecore.PointerDownDrag:
				return true
			case imagecore.PointerDownNone:
				return false
			}

		case ui.InputPointerMove:
			iw, ih := ui.ImageSize(state.item.Image)
			return state.core.PointerMove(ev.X, ev.Y, iw, ih, layout)

		case ui.InputPointerUp:
			if ev.Button != 0 {
				return false
			}
			return state.core.PointerUp(ev.X, ev.Y, ev.Canceled)

		case ui.InputZoom:
			iw, ih := ui.ImageSize(state.item.Image)
			if state.item.Image == nil || !imagecore.ValidImageSize(iw, ih) || !(ev.Scale > 0) {
				return false
			}
			state.core.ZoomAround(ev.X, ev.Y, ev.Scale, true, iw, ih, layout)
			return true

		case ui.InputScroll:
			if state.item.Image == nil {
				return false
			}
			iw, ih := ui.ImageSize(state.item.Image)
			return state.core.HandleScroll(
				ev.X, ev.Y, ev.DX, ev.DY,
				ev.Mods&(ui.Ctrl|ui.Super) != 0, ev.Precise,
				iw, ih, layout,
			)
		}
		return false
	})
}
