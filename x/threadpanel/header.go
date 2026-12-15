package threadpanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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
// and accessibility metadata. Configure reduced motion via
// theme.WithReducedMotion or motion.Adopt.
type PanelHeaderOptions struct {
	// CollapseKey optionally overrides the collapse button key (defaults to "panel-collapse").
	CollapseKey string
	// CollapseLabel optionally overrides the collapse button label and tooltip.
	CollapseLabel prop.Text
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
func PanelHeader[A ui.StringValue, V ui.ListValue[PanelTab]](activeID A, tabs V, o PanelHeaderOptions) ui.Element {
	readActive, _, _ := readers.String(activeID)
	readTabs, dynTabs, initTabs := readers.LiveList[PanelTab](tabs)
	return panelHeader(readActive, readTabs, dynTabs, initTabs, o)
}

func panelHeader(readActive func() string, readTabs func() []PanelTab, dynTabs bool, initTabs []PanelTab, o PanelHeaderOptions) ui.Element {
	c := ui.Current()
	edge := theme.Color(func(t *theme.Tokens) s.Color { return seamColor(*t) })

	mountTab := func(tab PanelTab) {
		key := tab.Key
		if key == "" {
			key = tab.ID
		}
		tabID := tab.ID
		btn := button.ExpandingIconButton(tab.Label, tab.Icon, button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			Selected: func() bool { return tabID == readActive() },
		}).Key(threadPanelSafeKey("tab-", key)).Style(s.AlignSelf(s.Center), s.NoShrink(true))
		if o.OnSelect != nil {
			onSelect := o.OnSelect
			bindPanelClick(btn, func() {
				onSelect(tabID)
			})
		}
	}

	return ui.Row().Style(
		s.Width(s.Fill),
		s.Height(panelHeaderHeight),
		s.NoShrink(true),
		s.Padding(0, theme.SpaceTight),
		s.Align(s.Center),
		s.Gap(theme.SpaceHairline),
		s.BorderColor(edge),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
	).Children(func() {
		ui.Row().Key("panel-tabs").Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Overflow(s.ClipX),
			s.Align(s.Center),
			s.Gap(theme.SpaceHairline),
		).Children(func() {
			if dynTabs {
				ui.For(readTabs, func(tab PanelTab) string {
					key := tab.Key
					if key == "" {
						key = tab.ID
					}
					return threadPanelSafeKey("tab-", key)
				}, mountTab)
				return
			}
			for _, tab := range initTabs {
				mountTab(tab)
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
			collapseLabel := propTextOrI18n(c, o.CollapseLabel, "threadPanelCollapse")
			bindPanelClick(button.IconButton(collapseLabel, icons.PanelRight(), button.Style{
				Variant: button.Quiet,
				Size:    button.Compact,
			}).Key(threadPanelSafeKey("hdr-", collapseKey)).Tooltip(collapseLabel), o.OnCollapse)
		}
	})
}
