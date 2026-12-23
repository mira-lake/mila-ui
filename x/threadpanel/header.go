package threadpanel

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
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

// PanelHeader renders a 36-DIP inspector header bar with fixed-slot switchable
// tabs: each tab keeps its icon position and hit target across selection and
// hover so only visual appearance changes. When available width fits every tab
// with its label, all labels are shown simultaneously; in narrower panes, tabs
// with icons render as fixed icon-only buttons with localized tooltips and
// accessible names.
func PanelHeader[A ui.StringValue, V ui.ListValue[PanelTab]](activeID A, tabs V, o PanelHeaderOptions) ui.Element {
	readActive, _, _ := readers.String(activeID)
	return panelHeader(readActive, readers.ListOf[PanelTab](tabs), o)
}

func measurePanelHeaderTabsWidth(c *ui.Context, tok *theme.Tokens, tabs []PanelTab) float32 {
	if len(tabs) == 0 {
		return 0
	}
	pad, gap := buttonface.SizeSpacing(button.Compact, tok)
	fontSize := buttonface.FontSize(tok, buttonface.Style{Size: button.Compact})
	iconSz := button.Compact.IconSize()
	btnH := button.Compact.Height()
	var total float32
	for i, tab := range tabs {
		if i > 0 {
			total += theme.SpaceHairline
		}
		var w float32
		if tab.Icon != nil && tab.Label == "" {
			w = btnH
		} else {
			textW := float32(math.Ceil(float64(buttonface.MeasureLabelWidth(c, tok, tab.Label, fontSize))))
			w = 2*pad + 2*theme.BorderWidthBase + textW
			if tab.Icon != nil {
				w += iconSz + gap
			}
		}
		total += max(btnH, w)
	}
	return total
}

func panelHeader(readActive func() string, list readers.List[PanelTab], o PanelHeaderOptions) ui.Element {
	c := ui.Current()
	tokens := theme.TokensOf()
	edge := theme.Color(func(t *theme.Tokens) s.Color { return seamColor(*t) })
	readTabs := list.Getter()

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
		tabsRow := ui.Row().Key("panel-tabs").Style(
			s.Grow(1),
			s.Shrink(1),
			s.MinWidth(0),
			s.Overflow(s.ClipX),
			s.Align(s.Center),
			s.Gap(theme.SpaceHairline),
		)
		tabsSize := tabsRow.Size()
		tabsWidth := ui.NewMemo(func() float32 { return tabsSize.Get().Width })
		requiredLabeledWidth := ui.NewMemo(func() float32 {
			_ = c.Locale()
			_ = c.Zoom()
			return measurePanelHeaderTabsWidth(c, tokens.Get(), readTabs())
		})
		showLabels := ui.NewMemo(func() bool {
			avail := tabsWidth.Get()
			req := requiredLabeledWidth.Get()
			return isFinitePositive(avail) && req > 0 && req <= avail
		})

		iconSz := button.Compact.IconSize()
		btnH := button.Compact.Height()
		mountTab := func(tab PanelTab) {
			key := tab.Key
			if key == "" {
				key = tab.ID
			}
			tabID := tab.ID
			var btn ui.Element
			if tab.Icon == nil {
				btn = button.Button(tab.Label, button.Options{
					Style: button.Style{
						Variant:  button.Quiet,
						Size:     button.Compact,
						Selected: func() bool { return tabID != "" && tabID == readActive() },
					},
					Content: func() {
						ui.Text(tab.Label).Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
					},
				}).Key(threadPanelSafeKey("tab-", key)).Style(
					s.AlignSelf(s.Center),
					s.MinWidth(btnH),
					s.Shrink(1),
				).Tooltip(func() string {
					if tab.Label != "" && !showLabels.Get() {
						return tab.Label
					}
					return ""
				})
			} else {
				btn = button.Button(tab.Label, button.Options{
					Style: button.Style{
						Variant:  button.Quiet,
						Size:     button.Compact,
						Selected: func() bool { return tabID != "" && tabID == readActive() },
					},
					Content: func() {
						ui.Icon(tab.Icon).Style(s.Width(iconSz), s.Height(iconSz), s.NoShrink(true)).AccessHidden(true)
						if tab.Label != "" {
							ui.Show(showLabels.Get, func() {
								ui.Text(tab.Label).Style(s.SingleLine(true), s.NoShrink(true))
							})
						}
					},
				}).Key(threadPanelSafeKey("tab-", key)).Style(
					s.AlignSelf(s.Center),
					s.NoShrink(true),
					s.Dynamic(func() s.Attr {
						show := showLabels.Get()
						if !show || tab.Label == "" {
							return s.Of(s.Width(btnH), s.Height(btnH), s.Padding(0), s.Gap(0), s.Justify(s.Center))
						}
						tok := tokens.Get()
						pad, gap := buttonface.SizeSpacing(button.Compact, tok)
						return s.Of(s.Width(s.Auto), s.Height(btnH), s.Padding(0, pad), s.Gap(gap), s.Justify(s.Center))
					}),
				).Tooltip(func() string {
					if tab.Label != "" && !showLabels.Get() {
						return tab.Label
					}
					return ""
				})
			}
			if o.OnSelect != nil {
				onSelect := o.OnSelect
				bindPanelClick(btn, func() {
					onSelect(tabID)
				})
			}
		}

		tabsRow.Children(func() {
			if list.Live != nil {
				ui.For(list.Live, func(tab PanelTab) string {
					key := tab.Key
					if key == "" {
						key = tab.ID
					}
					return threadPanelSafeKey("tab-", key)
				}, mountTab)
				return
			}
			for _, tab := range list.Static {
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
			}).Key(threadPanelSafeKey("hdr-", collapseKey)).Style(s.NoShrink(true)).Tooltip(collapseLabel), o.OnCollapse)
		}
	})
}
