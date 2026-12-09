package sidebar

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const navRailDefaultWidth float32 = 44

// NavRailItem describes one primary icon destination rendered inside a [NavRail].
// Callers provide stable non-empty IDs and click callbacks.
type NavRailItem struct {
	ID       string
	Label    string
	Tooltip  string
	Icon     *ui.SVG
	Disabled bool
	OnClick  func()
}

// NavRailOptions configures [NavRail], a fixed-width vertical icon navigation
// rail aligned with desktop sidebar header and footer chrome.
type NavRailOptions struct {
	// Label names the navigation rail landmark for assistive technology.
	// Empty values default to "Navigation Rail".
	Label string
	// ActiveID identifies the currently selected primary destination in items.
	ActiveID string
	// Width sets the rail width in DIPs. Values <= 0 default to 44 DIP.
	Width float32
	// HeaderHeight sets the height of the optional TopHeader slot in DIPs.
	// Values <= 0 default to 36 DIP.
	HeaderHeight float32
	// FooterHeight sets the height of the optional Footer band in DIPs.
	// Values <= 0 default to 36 DIP. Pure custom Footer content uses a fixed
	// FooterHeight band; when FooterItems are supplied, FooterHeight acts as a
	// minimum height so multiple stacked footer icons never clip.
	FooterHeight float32
	// Background optionally paints the rail surface background. Zero alpha
	// leaves the rail transparent so the enclosing pane fill shows through.
	Background ui.Color
	// Disabled disables all primary destination buttons in the rail.
	Disabled bool
	// ReduceMotion suppresses hover and selection transitions on rail buttons.
	ReduceMotion bool
	// TopHeader optionally renders content centered inside a fixed HeaderHeight
	// top band with a theme-aware bottom seam border (for example a sidebar
	// toggle in web chrome).
	TopHeader func(*ui.Context)
	// Middle optionally renders a flexible Grow(1) middle region between the
	// primary destination items and Lower/Footer (for example a quota rail).
	// When nil, an empty flexible spacer keeps Lower and Footer bottom-aligned.
	Middle func(*ui.Context)
	// LowerItems optionally declares bottom-aligned utility icon destinations
	// directly above the bottom footer divider, styled identically to primary
	// items with ActiveID selection and rail-level Disabled propagation.
	LowerItems []NavRailItem
	// Lower optionally renders custom utility actions directly above the bottom
	// footer divider (rendered after LowerItems when both are supplied).
	Lower func(*ui.Context)
	// FooterItems optionally declares bottom utility icon destinations centered
	// inside the divider-separated FooterHeight band.
	FooterItems []NavRailItem
	// Footer optionally renders custom bottom utility actions centered inside
	// the FooterHeight band (rendered after FooterItems when both are supplied).
	Footer func(*ui.Context)
}

// NavRail renders a vertical icon navigation rail with optional top header,
// primary destination icon buttons, flexible middle slot, lower utility slot,
// and divider-separated bottom footer band.
func NavRail(c *ui.Context, items []NavRailItem, o NavRailOptions) ui.Element {
	tok := theme.TokensOf(c)
	width := o.Width
	if width <= 0 {
		width = navRailDefaultWidth
	}
	headerH := o.HeaderHeight
	if headerH <= 0 {
		headerH = sidebarChromeDefaultHeight
	}
	footerH := o.FooterHeight
	if footerH <= 0 {
		footerH = sidebarChromeDefaultHeight
	}
	label := o.Label
	if label == "" {
		label = "Navigation Rail"
	}

	seam := sidebarSeamColor(tok)
	hairline := tok.Mode != theme.AppearanceLight

	rail := ui.Column(c).Width(width).FillHeight().MinWidth(0).MinHeight(0).Shrink(0).
		AlignItems(ui.Center).Role(ui.RoleNavigation).Label(label).Disabled(o.Disabled)
	if o.Background.A > 0 {
		rail.Background(o.Background)
	}
	railDisabled := o.Disabled || rail.IsDisabled()

	rail.Children(func() {
		if o.TopHeader != nil {
			c.Key("top-header")
			ui.Box(c).FillWidth().Height(headerH).Shrink(0).Center().
				BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seam).
				Children(func() {
					o.TopHeader(c)
				})
		}

		if len(items) > 0 {
			c.Key("items")
			ui.Column(c).FillWidth().Shrink(0).
				Padding(theme.SpaceMicro, 0, theme.SpaceMicro, 0).
				Gap(theme.SpaceMicro).AlignItems(ui.Center).
				Children(func() {
					renderNavRailItems(c, items, o.ActiveID, railDisabled, o.ReduceMotion)
				})
		}

		c.Key("middle")
		mid := ui.Box(c).FillWidth().Grow(1).MinHeight(0)
		if o.Middle != nil {
			mid.Children(func() {
				o.Middle(c)
			})
		}

		if len(o.LowerItems) > 0 || o.Lower != nil {
			c.Key("lower")
			ui.Column(c).FillWidth().Shrink(0).
				Padding(0, 0, theme.SpaceTight, 0).
				Gap(theme.SpaceMicro).AlignItems(ui.Center).
				Children(func() {
					if len(o.LowerItems) > 0 {
						renderNavRailItems(c, o.LowerItems, o.ActiveID, railDisabled, o.ReduceMotion)
					}
					if o.Lower != nil {
						o.Lower(c)
					}
				})
		}

		if len(o.FooterItems) > 0 || o.Footer != nil {
			c.Key("footer")
			ui.Column(c).FillWidth().Shrink(0).Children(func() {
				c.Key("divider")
				divider.Divider(c, divider.Options{
					Hairline:   hairline,
					Decorative: true,
				})
				c.Key("band")
				if len(o.FooterItems) > 0 {
					ui.Column(c).FillWidth().MinHeight(footerH).Shrink(0).
						Gap(theme.SpaceMicro).Center().Children(func() {
						renderNavRailItems(c, o.FooterItems, o.ActiveID, railDisabled, o.ReduceMotion)
						if o.Footer != nil {
							o.Footer(c)
						}
					})
				} else {
					ui.Box(c).FillWidth().Height(footerH).Shrink(0).Center().Children(func() {
						o.Footer(c)
					})
				}
			})
		}
	})

	return rail
}

func renderNavRailItems(c *ui.Context, items []NavRailItem, activeID string, railDisabled, reduceMotion bool) {
	for i := range items {
		it := items[i]
		key := "item-id-" + it.ID
		if it.ID == "" {
			key = "item-anon-" + strconv.Itoa(i)
		}
		c.Key(key)
		itemDisabled := railDisabled || it.Disabled
		selected := activeID != "" && it.ID == activeID
		btn := button.IconButton(c, it.Label, it.Icon, button.Style{
			Variant:      button.Quiet,
			Size:         button.Small,
			Selected:     selected,
			Disabled:     itemDisabled,
			ReduceMotion: reduceMotion,
		})
		tip := it.Tooltip
		if tip == "" {
			tip = it.Label
		}
		if tip != "" {
			btn.Tooltip(tip)
		}
		if it.OnClick != nil && !itemDisabled {
			btn.OnClick(it.OnClick)
		}
	}
}
