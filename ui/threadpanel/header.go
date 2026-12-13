package threadpanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"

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
	// ActiveFunc overrides the initial active tab ID.
	ActiveFunc func() string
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
	Trailing func()
}

// PanelHeader renders a 36-DIP inspector header bar whose switchable tabs all
// use button.ExpandingIconButton: the active tab stays smoothly expanded to
// show icon + label, while inactive tabs collapse smoothly to icon-only and
// reveal their label on hover or focus.
func PanelHeader(activeID string, tabs []PanelTab, o PanelHeaderOptions) ui.Element {
	edge := theme.Color(func(t *theme.Tokens) s.Color { return seamColor(*t) })

	return ui.Row().Style(s.Width(s.Fill), s.Height(panelHeaderHeight), s.NoShrink(true), s.Padding(0, theme.SpaceTight), s.Align(s.Center), s.Gap(theme.SpaceHairline), s.BorderColor(edge), s.BorderWidth(0, 0, theme.BorderWidthBase, 0)).Children(func() {
		buildHeader := func() {
			ui.Row().Key("panel-tabs").Style(s.Grow(1), s.MinWidth(0), s.Overflow(s.ClipX), s.Align(s.Center), s.Gap(theme.SpaceHairline)).Children(func() {
				for _, tab := range tabs {
					key := tab.Key
					if key == "" {
						key = tab.ID
					}
					tabID := tab.ID
					btn := button.ExpandingIconButton(tab.Label, tab.Icon, button.Style{
						Variant: button.Quiet,
						Size:    button.Compact,
						Selected: func() bool {
							if o.ActiveFunc != nil {
								return tabID == o.ActiveFunc()
							}
							return tabID == activeID
						},
					}).Key(threadPanelSafeKey("tab-", key)).Style(s.AlignSelf(s.Center)).Style(s.NoShrink(true))
					if o.OnSelect != nil {
						onSelect := o.OnSelect
						onPanelClick(btn, func() {
							onSelect(tabID)
						})
					}
				}
			})

			if o.Trailing != nil {
				o.Trailing()
			}

			if o.OnCollapse != nil {
				collapseKey := o.CollapseKey
				if collapseKey == "" {
					collapseKey = "panel-collapse"
				}
				collapseLabel := o.CollapseLabel
				if collapseLabel == "" {
					collapseLabel = panelText("threadPanelCollapse", nil)
				}
				onPanelClick(button.IconButton(collapseLabel, icons.PanelRight(), button.Style{
					Variant: button.Quiet,
					Size:    button.Compact,
				}).Key(threadPanelSafeKey("hdr-", collapseKey)).Tooltip(collapseLabel), o.OnCollapse)
			}
		}
		if o.ReduceMotion {
			theme.WithReducedMotion(mount.Reduced(o.ReduceMotion, nil), buildHeader).Style(s.Direction(s.Horizontal), s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceHairline))
		} else {
			buildHeader()
		}
	})
}
