package threadpanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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
func PanelFeedbackBar(message string, o PanelFeedbackBarOptions) ui.Element {
	if message == "" {
		return ui.Box().Style(s.Width(0), s.Height(0)).Hidden(true).AccessHidden(true)
	}
	edge := theme.Color(func(t *theme.Tokens) s.Color { return seamdivider.SeamColor(*t) })
	var actions func()
	if o.OnDismiss != nil {
		actions = func() {
			dismissLabel := o.DismissLabel
			if dismissLabel == "" {
				dismissLabel = "Dismiss"
			}
			mountDismiss := func() {
				onPanelClick(button.IconButton(dismissLabel, icons.X(), button.Style{
					Variant: button.Quiet,
					Size:    button.Mini,
				}).Key("dismiss"), o.OnDismiss)
			}
			if o.ReduceMotion {
				theme.WithReducedMotion(mount.Reduced(o.ReduceMotion, nil), mountDismiss)
			} else {
				mountDismiss()
			}
		}
	}
	return surface.Banner(surface.BannerOptions{
		Tone:       func() surface.BannerTone { return surface.BannerNeutral },
		HideIcon:   true,
		Borderless: true,
		Message:    prop.Str(message),
		Actions:    actions,
		Role:       ui.RoleStatus,
	}).Style(s.Width(s.Fill)).Style(s.Height(26)).Style(s.NoShrink(true)).Style(s.Justify(s.SpaceBetween)).Style(s.Padding(0, theme.SpaceTight)).Style(s.Background(theme.Color(func(t *theme.Tokens) s.Color { return t.Surface.Subtle }))).Style(s.BorderWidth(theme.BorderWidthBase, 0, 0, 0)).Style(s.BorderColor(edge))
}
