package threadpanel

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tabscore"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
// accessible names. When even the minimum slots do not fit, the tabs
// scroll horizontally while trailing controls stay in place.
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
			textW := buttonface.MeasureLabelWidth(c, tok, tab.Label, fontSize)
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
		viewport := ui.Box().Key("panel-tabs").Style(
			s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Overflow(s.ScrollX),
		).Role(ui.RoleScroll).Scrollbars(false)
		tabsSize := viewport.Size()
		tabsWidth := ui.NewMemo(func() float32 { return tabsSize.Get().Width })
		var tabsRow ui.Element
		viewport.Children(func() {
			tabsRow = ui.Row().Style(
				s.Align(s.Center), s.Gap(theme.SpaceHairline), s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					n := float32(len(readTabs()))
					return s.Width(max(tabsWidth.Get(), n*(button.Compact.Height()+theme.SpaceHairline)-theme.SpaceHairline))
				}),
			)
		})
		viewport.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !tabsRow.Valid() {
				return
			}
			left, right, w, inset := tabscore.OverflowFadeGeometry(tabscore.Rect(r), tabscore.Rect(tabsRow.LayoutBounds()), true)
			if !left && !right {
				return
			}
			fill := paintutil.Color(p.Theme(), paintutil.PaintTokens(tokens.Peek(), p.Theme()).Surface.Canvas)
			fade := func(x, angle float32) {
				box := ui.Rect{X: x, Y: r.Y + inset, W: w, H: r.H - 2*inset}
				gradient := ui.LinearGradient{From: fill, To: paintutil.TransparentOf(fill), Angle: angle}
				p.FillGradient(box, gradient, 0)
			}
			if left {
				fade(r.X, 90)
			}
			if right {
				fade(r.X+r.W-w, 270)
			}
		})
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
		// A keyed tab can move without losing focus or changing the total
		// label width. Check its new bounds once layout has caught up.
		var focused ui.Element
		readers.Watch(func() bool {
			_ = tabsWidth.Get()
			_ = requiredLabeledWidth.Get()
			_ = readTabs()
			return false
		}, func() {
			target := focused
			if !target.Valid() {
				return
			}
			mount.AfterFirstLayout(func() {
				if !viewport.Valid() || !target.Valid() || !ui.Untrack(target.Focused) {
					return
				}
				view, tab := viewport.LayoutBounds(), target.LayoutBounds()
				if view.W > 0 && tab.W > 0 && (tab.X < view.X || tab.X+tab.W > view.X+view.W) {
					target.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
				}
			})
		})
		mountTab := func(tab PanelTab, label func() string) {
			key := tab.Key
			if key == "" {
				key = tab.ID
			}
			tabID := tab.ID
			btn := button.Button(label, button.Options{
				Style: button.Style{
					Variant:  button.Quiet,
					Size:     button.Compact,
					Selected: func() bool { return tabID != "" && tabID == readActive() },
				},
				Content: func() {
					if tab.Icon == nil {
						ui.Text(label).Style(s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
						return
					}
					ui.Icon(tab.Icon).Style(s.Width(iconSz), s.Height(iconSz), s.NoShrink(true)).AccessHidden(true)
					ui.Show(func() bool { return showLabels.Get() && label() != "" }, func() {
						ui.Text(label).Style(s.SingleLine(true), s.NoShrink(true))
					})
				},
			}).Key(threadPanelSafeKey("tab-", key)).Style(s.AlignSelf(s.Center)).Tooltip(func() string {
				if !showLabels.Get() {
					return label()
				}
				return ""
			})
			if tab.Icon == nil {
				btn.Style(s.MinWidth(btnH), s.Shrink(1))
			} else {
				btn.Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
					if !showLabels.Get() || label() == "" {
						return s.Of(s.Width(btnH), s.Height(btnH), s.Padding(0), s.Gap(0), s.Justify(s.Center))
					}
					pad, gap := buttonface.SizeSpacing(button.Compact, tokens.Get())
					return s.Of(s.Width(s.Auto), s.Height(btnH), s.Padding(0, pad), s.Gap(gap), s.Justify(s.Center))
				}))
			}
			btn.OnFocus(func(in bool) {
				if in {
					focused = btn
				} else if focused == btn {
					focused = ui.Element{}
				}
			})
			if o.OnSelect != nil {
				onSelect := o.OnSelect
				bindPanelClick(btn, func() {
					onSelect(tabID)
				})
			}
		}

		tabsRow.Children(func() {
			if list.Live != nil {
				// Keep each button mounted while its localized label changes.
				type tabSet struct {
					rows   []PanelTab
					labels map[string]string
				}
				tabs := ui.NewMemo(func() *tabSet {
					src := list.Live()
					set := &tabSet{rows: make([]PanelTab, len(src)), labels: make(map[string]string, len(src))}
					for i, tab := range src {
						set.labels[tab.ID] = tab.Label
						tab.Label = ""
						set.rows[i] = tab
					}
					return set
				})
				ui.For(func() []PanelTab { return tabs.Get().rows }, func(tab PanelTab) string {
					if tab.Key != "" {
						return tab.Key
					}
					return tab.ID
				}, func(tab PanelTab) { mountTab(tab, func() string { return tabs.Get().labels[tab.ID] }) })
				return
			}
			for _, tab := range list.Static {
				mountTab(tab, prop.Str(tab.Label))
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
