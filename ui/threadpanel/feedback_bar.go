package threadpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PanelFeedbackBarOptions configures a compact 26-DIP top-seamed feedback strip
// docked at the bottom of an inspector panel (such as ChangesPanel or
// FilesPanel).
type PanelFeedbackBarOptions struct {
	DismissLabel string
	OnDismiss    func()
	ReduceMotion bool
}

// PanelFeedbackBar renders a 26-DIP subtle-surface status strip with a
// theme-aware top seam divider, single-line RoleStatus text, and an optional
// mini dismiss button. Returns a zero-height hidden placeholder when message is
// empty.
func PanelFeedbackBar(c *ui.Context, message string, o PanelFeedbackBarOptions) ui.Element {
	if message == "" {
		return ui.Box(c).Size(0, 0).Hidden(true).AccessHidden(true)
	}
	tok := theme.TokensOf(c)
	var actions func()
	if o.OnDismiss != nil {
		actions = func() {
			dismissLabel := o.DismissLabel
			if dismissLabel == "" {
				dismissLabel = "Dismiss"
			}
			button.IconButton(c.Key("dismiss"), dismissLabel, icons.X(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Mini,
				ReduceMotion: o.ReduceMotion,
			}).OnClick(o.OnDismiss)
		}
	}
	return surface.Banner(c, surface.BannerOptions{
		Tone:       surface.BannerNeutral,
		HideIcon:   true,
		Borderless: true,
		Message:    message,
		Actions:    actions,
		Role:       ui.RoleStatus,
	}).FillWidth().Height(26).Shrink(0).Justify(ui.SpaceBetween).
		Padding(0, theme.SpaceTight).Background(tok.Surface.Subtle).
		BorderWidth(theme.BorderWidthBase, 0, 0, 0).BorderColor(seamdivider.SeamColor(tok))
}
