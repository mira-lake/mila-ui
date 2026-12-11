package compare

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/comparecore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// renderDualViewport mounts both full-size aligned viewports inside root.
// Both callbacks always execute so host subtrees retain scroll and local state
// across transitions; a fully occluded layer becomes Invisible (zero paint,
// pointer, focus and assistive exposure) while preserving its layout room.
// Complementary ClipInsetPercent resolves against the current frame's laid-out
// width in both painting and hit-testing, preventing lag during resizes.
func renderDualViewport(c *ui.Context, shown float32, rtl, ignoreContentInput bool, before, after func()) {
	layout := comparecore.ComputeDualViewport(shown, rtl)
	renderViewportLayer(c, "after", layout.After, ignoreContentInput, after)
	renderViewportLayer(c, "before", layout.Before, ignoreContentInput, before)
}

func renderViewportLayer(c *ui.Context, key string, layer comparecore.ViewportLayer, ignoreContentInput bool, body func()) {
	c.Key(key)
	box := ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).MinWidth(0).MinHeight(0)
	if layer.Invisible {
		box.Invisible()
	} else {
		if ignoreContentInput {
			box.IgnoreInput(true)
		}
		if layer.Clipped {
			in := layer.Insets
			box.ClipInsetPercent(in.Top, in.Right, in.Bottom, in.Left, 0)
		}
	}
	box.Children(func() {
		if body != nil {
			body()
		}
	})
}

func renderCornerLabels(c *ui.Context, root ui.Element, shown, radius float32, rtl bool, beforeLabel, afterLabel string, tok *theme.Tokens) {
	if beforeLabel == "" && afterLabel == "" {
		return
	}
	w := root.LayoutBounds().W
	pillRadius := tok.Radius.Control
	if radius > 0 {
		pillRadius = max(tok.Radius.Small, theme.NestedRadius(radius, comparecore.LabelInsetDIP))
	}

	c.Key("labels")
	ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).ZIndex(1).IgnoreInput(true).AccessHidden(true).Children(func() {
		if beforeLabel != "" {
			c.Key("before-label")
			pill := cornerLabelPill(c, pillRadius, tok, beforeLabel)
			if rtl {
				pill.Top(comparecore.LabelInsetDIP).Right(comparecore.LabelInsetDIP)
			} else {
				pill.Top(comparecore.LabelInsetDIP).Left(comparecore.LabelInsetDIP)
			}
			pill.Opacity(comparecore.LabelVisibility(shown, w, pill.LayoutBounds().W, true, rtl))
		}
		if afterLabel != "" {
			c.Key("after-label")
			pill := cornerLabelPill(c, pillRadius, tok, afterLabel)
			if rtl {
				pill.Top(comparecore.LabelInsetDIP).Left(comparecore.LabelInsetDIP)
			} else {
				pill.Top(comparecore.LabelInsetDIP).Right(comparecore.LabelInsetDIP)
			}
			pill.Opacity(comparecore.LabelVisibility(shown, w, pill.LayoutBounds().W, false, rtl))
		}
	})
}

func cornerLabelPill(c *ui.Context, radius float32, tok *theme.Tokens, text string) ui.Element {
	border := tok.Border.Floating
	if tok.HighContrast {
		border = tok.Border.Strong
	}
	return ui.Box(c).Absolute().
		Padding(4, 10).
		Radius(radius).
		Background(tok.Surface.Overlay).
		Border(theme.BorderWidthBase, border).
		Children(func() {
			ui.Text(c, text).
				FontSize(tok.Typography.Caption).
				FontWeight(500).
				TextColor(tok.Text.Primary).
				SingleLine()
		})
}
