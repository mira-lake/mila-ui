package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func showExpandingTooltip(b ui.Element, labelWidth float32, selected bool) bool {
	expanded := !b.IsDisabled() && (selected || b.Hovered() || b.Focused())
	return !expanded || labelWidth > 200
}

// ExpandingIconButton is a native action which reveals its visible label on
// hover, focus, or when Style.Selected is true (smoothly collapsing back to
// icon-only when deselected). It executes on the first activation, including
// touch, and keeps a meaningful accessible name while collapsed. Set c.Key first.
// Text is capped at 200 DIPs; the tooltip retains the complete label.
func ExpandingIconButton(c *ui.Context, label string, icon *ui.SVG, style Style) ui.Element {
	style.IconOnly = true
	b := StyleButton(c, ui.ButtonBase(c), style).AlignSelf(ui.Start).Label(label)
	fontSize := buttonFontSize(theme.TokensOf(c), style)
	labelWidth := buttonLabelWidth(c, label, fontSize)
	// Suppress the duplicate tooltip while the label is visibly expanded; keep
	// it when collapsed, disabled, or truncated beyond the 200-DIP cap.
	if showExpandingTooltip(b, labelWidth, style.Selected) {
		b.Tooltip(label)
	}
	expandingButtonContent(c, b, label, labelWidth, style, func() {
		ui.Icon(c, icon).Size(style.Size.IconSize(), style.Size.IconSize()).AccessHidden(true)
	})
	return b
}

func buttonLabelWidth(c *ui.Context, label string, fontSize float32) float32 {
	w, _ := c.MeasureText(0, ui.Span{Text: label, Font: c.Theme().Font, Size: fontSize, Weight: 500})
	return w
}

func expandingButtonContent(c *ui.Context, b ui.Element, label string, labelWidth float32, style Style, icon func()) {
	target := float32(0)
	if !b.IsDisabled() && (style.Selected || b.Hovered() || b.Focused()) {
		target = 1
	}
	amount := target
	if !motion.Reduced(c, style.ReduceMotion) {
		amount = b.AnimateTo("mila-expand-label", target, ui.Animation{Duration: theme.DurationNormal})
	}
	// The fixed leading slot keeps the glyph still while the trailing label
	// grows. Start anchoring also preserves this relationship in RTL layouts.
	textWidth := min(labelWidth, 200)
	extra := textWidth + c.Theme().Space(3)
	b.Width(style.Size.Height() + extra*amount).Padding(0).Gap(0).Children(func() {
		ui.Box(c).Size(style.Size.Height(), style.Size.Height()).Shrink(0).Center().AccessHidden(true).Children(icon)
		ui.Row(c).Width(extra * amount).Shrink(0).ClipX().Opacity(amount).AlignItems(ui.Center).AccessHidden(true).Children(func() {
			ui.Text(c, label).Width(textWidth).Shrink(0).SingleLine().Ellipsis("…")
		})
	})
}
