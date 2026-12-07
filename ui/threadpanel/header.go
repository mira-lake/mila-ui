package threadpanel

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const panelHeaderHeight float32 = 36

// PanelTab describes one switchable panel entry in PanelHeader.
type PanelTab struct {
	// ID uniquely identifies the panel tab and is emitted to OnSelect.
	ID string
	// Key optionally overrides the MyGo element key (defaults to ID).
	Key string
	// Label is the localized visible and accessible tab name.
	Label string
	// Icon is the decorative SVG icon rendered inside the tab button.
	Icon *ui.SVG
}

// PanelHeaderOptions configures PanelHeader interaction, trailing controls,
// accessibility metadata, and motion reduction.
type PanelHeaderOptions struct {
	// ReduceMotion additionally disables tab-expansion transitions.
	ReduceMotion bool
	// CollapseKey optionally overrides the collapse button key (defaults to "panel-collapse").
	CollapseKey string
	// CollapseLabel optionally overrides the collapse button label/tooltip.
	CollapseLabel string
	// OnSelect fires with the selected PanelTab.ID when a tab is activated.
	OnSelect func(id string)
	// OnCollapse optionally renders a trailing PanelRight collapse icon button.
	OnCollapse func()
	// Trailing optionally renders custom controls before the collapse button.
	Trailing func(*ui.Context)
}

// PanelHeader renders a 36-DIP inspector header bar whose switchable tabs all
// use button.ExpandingIconButton: the active tab stays smoothly expanded to
// show icon + label, while inactive tabs collapse smoothly to icon-only and
// reveal their label on hover or focus.
func PanelHeader(c *ui.Context, activeID string, tabs []PanelTab, o PanelHeaderOptions) ui.Element {
	tok := theme.TokensOf(c)
	reduced := motion.Reduced(c, o.ReduceMotion)

	return ui.Row(c).FillWidth().Height(panelHeaderHeight).Shrink(0).
		Padding(0, theme.SpaceTight).AlignItems(ui.Center).Gap(theme.SpaceHairline).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seamColor(tok)).Children(func() {
		ui.Row(c.Key("panel-tabs")).Grow(1).MinWidth(0).ClipX().AlignItems(ui.Center).Gap(theme.SpaceHairline).Children(func() {
			for _, tab := range tabs {
				key := tab.Key
				if key == "" {
					key = tab.ID
				}
				tabID := tab.ID
				c.Key(threadPanelSafeKey("tab-", key))
				btn := button.ExpandingIconButton(c, tab.Label, tab.Icon, button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					Selected:     tabID == activeID,
					ReduceMotion: reduced,
				}).AlignSelf(ui.Center).Shrink(0)
				if o.OnSelect != nil {
					onSelect := o.OnSelect
					btn.OnClick(func() {
						onSelect(tabID)
					})
				}
			}
		})

		if o.Trailing != nil {
			o.Trailing(c)
		}

		if o.OnCollapse != nil {
			collapseKey := o.CollapseKey
			if collapseKey == "" {
				collapseKey = "panel-collapse"
			}
			collapseLabel := o.CollapseLabel
			if collapseLabel == "" {
				collapseLabel = panelText(c, "threadPanelCollapse", nil)
			}
			c.Key(threadPanelSafeKey("hdr-", collapseKey))
			button.IconButton(c, collapseLabel, icons.PanelRight(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				ReduceMotion: reduced,
			}).Tooltip(collapseLabel).OnClick(o.OnCollapse)
		}
	})
}
