package imageviewer

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func fittedScale(imageWidth, imageHeight, stageWidth, stageHeight float32) float32 {
	if imageWidth > 0 && imageHeight > 0 {
		scale := min(float32(1), stageWidth/imageWidth, stageHeight/imageHeight)
		if uimath.FinitePositive(scale) {
			return scale
		}
	}
	return 1
}

func renderViewerFooter(c *ui.Context, w float32, item Item, title, caption, metadata string, hasImage bool, tok *theme.Tokens) {
	padX, padY := viewerChromePadding(w)
	c.Key("viewer-footer")
	pill := ui.Column(c).
		Absolute().Bottom(padY).Left(w*0.5).TranslatePercent(-50, 0).
		MaxWidth(min(float32(640), max(float32(180), w-2*padX))).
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
		if hasImage && item.Error != "" {
			sub = item.Error
		} else if item.Loading && hasImage {
			if sub != "" {
				sub += " · " + i18n.Text(c, "imageViewerLoading", nil)
			} else {
				sub = i18n.Text(c, "imageViewerLoading", nil)
			}
		}
		if sub != "" {
			col := tok.Text.Muted
			if hasImage && item.Error != "" {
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

type stageViewport struct {
	state                           *State
	width, height, centerX, centerY float32
}

func (v stageViewport) zoomAround(px, py, next float32, relative bool) {
	// An Apply can replace the source before the next input-driven build.
	// Resolve the scale and bounds together against the current source.
	width, height := ui.ImageSize(v.state.item.Image)
	if width <= 0 || height <= 0 {
		return
	}
	cur := v.state.currentScale(fittedScale(width, height, v.width, v.height))
	if relative {
		next *= cur
	}
	if !uimath.FinitePositive(next) {
		return
	}
	next = clampZoom(next, cur)
	if next == cur {
		return
	}
	// Direct wheel and pinch inputs track the device without easing.
	v.state.setScale(cur, next, px-v.centerX, py-v.centerY, relative)
	nw, nh := width*next, height*next
	v.state.panX = clampPanAxis(v.state.panX, nw, v.width)
	v.state.panY = clampPanAxis(v.state.panY, nh, v.height)
}

func (v stageViewport) liveTargetSpan() (float32, float32, bool) {
	width, height := ui.ImageSize(v.state.item.Image)
	if width <= 0 || height <= 0 {
		return 0, 0, false
	}
	cur := v.state.currentScale(fittedScale(width, height, v.width, v.height))
	tw, th := width*cur, height*cur
	return tw, th, tw > v.width+0.5 || th > v.height+0.5
}

func (v stageViewport) togglePointZoom(px, py float32) {
	width, height := ui.ImageSize(v.state.item.Image)
	if width <= 0 || height <= 0 {
		return
	}
	fit := fittedScale(width, height, v.width, v.height)
	if math.Abs(float64(v.state.currentScale(fit)-fit)) > 0.01 || math.Abs(float64(v.state.panX)) > 1 || math.Abs(float64(v.state.panY)) > 1 {
		v.state.Fit()
		return
	}
	v.zoomAround(px, py, max(float32(1), fit*2), false)
}
