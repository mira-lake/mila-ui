package compare

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	labelInsetDIP     float32 = 12
	labelClearanceDIP float32 = 14
	labelFadeBandDIP  float32 = 28
)

// renderDualViewport mounts both full-size aligned viewports inside root.
// Both callbacks always execute so host subtrees retain scroll and local state
// across transitions; a fully occluded layer becomes Invisible (zero paint,
// pointer, focus and assistive exposure) while preserving its layout room.
// Complementary ClipInsetPercent resolves against the current frame's laid-out
// width in both painting and hit-testing, preventing lag during resizes.
func renderDualViewport(c *ui.Context, shown float32, rtl, ignoreContentInput bool, before, after func()) {
	hideBefore := shown <= 0
	hideAfter := shown >= 1

	c.Key("after")
	afterLayer := ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).MinWidth(0).MinHeight(0)
	if hideAfter {
		afterLayer.Invisible()
	} else {
		if ignoreContentInput {
			afterLayer.IgnoreInput(true)
		}
		if !hideBefore {
			clipTrailing(afterLayer, shown, rtl)
		}
	}
	afterLayer.Children(func() {
		if after != nil {
			after()
		}
	})

	c.Key("before")
	beforeLayer := ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).MinWidth(0).MinHeight(0)
	if hideBefore {
		beforeLayer.Invisible()
	} else {
		if ignoreContentInput {
			beforeLayer.IgnoreInput(true)
		}
		if !hideAfter {
			clipLeading(beforeLayer, shown, rtl)
		}
	}
	beforeLayer.Children(func() {
		if before != nil {
			before()
		}
	})
}

func clipLeading(layer ui.Element, shown float32, rtl bool) {
	pct := shown * 100
	if rtl {
		layer.ClipInsetPercent(0, 0, 0, max(0, 100-pct), 0)
		return
	}
	layer.ClipInsetPercent(0, max(0, 100-pct), 0, 0, 0)
}

func clipTrailing(layer ui.Element, shown float32, rtl bool) {
	pct := shown * 100
	if rtl {
		layer.ClipInsetPercent(0, pct, 0, 0, 0)
		return
	}
	layer.ClipInsetPercent(0, 0, 0, pct, 0)
}

func renderCornerLabels(c *ui.Context, root ui.Element, shown, radius float32, rtl bool, beforeLabel, afterLabel string, tok *theme.Tokens) {
	if beforeLabel == "" && afterLabel == "" {
		return
	}
	w := root.LayoutBounds().W
	divX := dividerXFor(shown, w, rtl)
	pillRadius := tok.Radius.Control
	if radius > 0 {
		pillRadius = max(tok.Radius.Small, theme.NestedRadius(radius, labelInsetDIP))
	}

	c.Key("labels")
	ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).ZIndex(1).IgnoreInput(true).AccessHidden(true).Children(func() {
		if beforeLabel != "" {
			c.Key("before-label")
			pill := cornerLabelPill(c, pillRadius, tok, beforeLabel)
			if rtl {
				pill.Top(labelInsetDIP).Right(labelInsetDIP)
			} else {
				pill.Top(labelInsetDIP).Left(labelInsetDIP)
			}
			vis := labelVisibility(shown, w, divX, pill.LayoutBounds().W, true, rtl)
			pill.Opacity(vis)
		}
		if afterLabel != "" {
			c.Key("after-label")
			pill := cornerLabelPill(c, pillRadius, tok, afterLabel)
			if rtl {
				pill.Top(labelInsetDIP).Left(labelInsetDIP)
			} else {
				pill.Top(labelInsetDIP).Right(labelInsetDIP)
			}
			vis := labelVisibility(shown, w, divX, pill.LayoutBounds().W, false, rtl)
			pill.Opacity(vis)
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

func labelVisibility(shown, width, divX, badgeW float32, leading, rtl bool) float32 {
	// Before the first layout pass, fall back to a normalized visibility ramp
	// so hidden-side badges do not flash on initial mount at 0 or 1.
	if width <= 0 || badgeW <= 0 {
		if leading {
			return smoothstep(0.08, 0.22, shown)
		}
		return smoothstep(0.08, 0.22, 1-shown)
	}
	occupied := labelInsetDIP + badgeW + labelClearanceDIP
	var available float32
	if leading != rtl {
		available = divX
	} else {
		available = width - divX
	}
	return smoothstep(occupied, occupied+labelFadeBandDIP, available)
}
