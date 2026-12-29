package threadpanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/seamdivider"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PanelFeedbackBarOptions configures a compact 26-DIP top-seamed feedback strip
// docked at the bottom of an inspector panel. Configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type PanelFeedbackBarOptions struct {
	// DismissLabel optionally overrides the dismiss button accessible label.
	DismissLabel prop.Text
	// OnDismiss fires when the trailing dismiss button is activated.
	OnDismiss func()
}

// PanelFeedbackBar renders a 26-DIP subtle-surface status strip with a
// theme-aware top seam divider, single-line RoleStatus text, and an optional
// mini dismiss button. It hides cleanly to zero layout footprint whenever
// message is empty and reappears when message becomes non-empty.
func PanelFeedbackBar[V ui.StringValue](message V, o PanelFeedbackBarOptions) ui.Element {
	readMsg, dyn, initMsg := readers.String(message)
	return panelFeedbackBar(readMsg, dyn, initMsg, o)
}

func panelFeedbackBar(readMsg func() string, dyn bool, initMsg string, o PanelFeedbackBarOptions) ui.Element {
	if !dyn && initMsg == "" {
		return ui.Box().Style(s.Width(0), s.Height(0)).Hidden(true).AccessHidden(true)
	}
	edge := theme.Color(func(t *theme.Tokens) s.Color { return seamdivider.SeamColor(*t) })
	var actions func()
	if o.OnDismiss != nil {
		dismissLabel := propTextOrI18n(ui.Current(), o.DismissLabel, "threadPanelFilesCloseTab")
		onDismiss := o.OnDismiss
		actions = func() {
			btn := button.IconButton(dismissLabel, icons.X(), button.Style{
				Variant: button.Quiet,
				Size:    button.Mini,
			}).Key("dismiss")
			if !dyn {
				bindPanelClick(btn, onDismiss)
				return
			}
			bindGuardedPanelAction(btn, func() bool { return readMsg() == "" }, readMsg, onDismiss)
		}
	}
	el := surface.Banner(surface.BannerOptions{
		Tone:       func() surface.BannerTone { return surface.BannerNeutral },
		HideIcon:   true,
		Borderless: true,
		Message:    readMsg,
		Actions:    actions,
		Role:       ui.RoleStatus,
	}).Style(
		s.Width(s.Fill),
		s.Height(26),
		s.NoShrink(true),
		s.Justify(s.SpaceBetween),
		s.Padding(0, theme.SpaceTight),
		s.Background(theme.Color(func(t *theme.Tokens) s.Color { return t.Surface.Subtle })),
		s.BorderWidth(theme.BorderWidthBase, 0, 0, 0),
		s.BorderColor(edge),
	)
	if dyn {
		empty := ui.NewMemo(func() bool { return readMsg() == "" })
		el.Hidden(empty).AccessHidden(empty)
	}
	return el
}
