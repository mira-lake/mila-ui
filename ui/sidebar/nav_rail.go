package sidebar

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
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
	ActiveID     string
	ActiveIDFunc func() string
	DisabledFunc func() bool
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
	Background s.Color
	// Disabled disables all primary destination buttons in the rail.
	Disabled bool
	// ReduceMotion suppresses hover and selection transitions on rail buttons.
	ReduceMotion bool
	// TopHeader optionally renders content centered inside a fixed HeaderHeight
	// top band with a theme-aware bottom seam border (for example a sidebar
	// toggle in web chrome).
	TopHeader func()
	// Middle optionally renders a flexible Grow(1) middle region between the
	// primary destination items and Lower/Footer (for example a quota rail).
	// When nil, an empty flexible spacer keeps Lower and Footer bottom-aligned.
	Middle func()
	// LowerItems optionally declares bottom-aligned utility icon destinations
	// directly above the bottom footer divider, styled identically to primary
	// items with ActiveID selection and rail-level Disabled propagation.
	LowerItems []NavRailItem
	// Lower optionally renders custom utility actions directly above the bottom
	// footer divider (rendered after LowerItems when both are supplied).
	Lower func()
	// FooterItems optionally declares bottom utility icon destinations centered
	// inside the divider-separated FooterHeight band.
	FooterItems []NavRailItem
	// Footer optionally renders custom bottom utility actions centered inside
	// the FooterHeight band (rendered after FooterItems when both are supplied).
	Footer func()
}

// NavRail renders a vertical icon navigation rail with optional top header,
// primary destination icon buttons, flexible middle slot, lower utility slot,
// and divider-separated bottom footer band.
func NavRail(items []NavRailItem, o NavRailOptions) ui.Element {

	tok := theme.TokensOf()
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

	seam := func() s.Color { return sidebarSeamColor(*tok.Get()) }

	rail := ui.Column().Style(s.Width(width), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.NoShrink(true), s.Align(s.Center)).Role(ui.RoleNavigation).Label(label)
	if o.Background.IsSet() {
		rail.Style(s.Background(o.Background))
	}

	rail.Children(func() {
		if o.TopHeader != nil {

			ui.Box().Style(s.Width(s.Fill), s.Height(headerH), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.BorderColor(seam), s.BorderWidth(0, 0, theme.BorderWidthBase, 0)).
				Children(func() {
					o.TopHeader()
				})
		}

		if len(items) > 0 {

			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(theme.SpaceMicro, 0, theme.SpaceMicro, 0), s.Gap(theme.SpaceMicro), s.Align(s.Center)).
				Children(func() {
					renderNavRailItems(items, o)
				})
		}

		mid := ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		if o.Middle != nil {
			mid.Children(func() {
				o.Middle()
			})
		}

		if len(o.LowerItems) > 0 || o.Lower != nil {

			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 0, theme.SpaceTight, 0), s.Gap(theme.SpaceMicro), s.Align(s.Center)).
				Children(func() {
					if len(o.LowerItems) > 0 {
						renderNavRailItems(o.LowerItems, o)
					}
					if o.Lower != nil {
						o.Lower()
					}
				})
		}

		if len(o.FooterItems) > 0 || o.Footer != nil {

			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {

				railDivider(tok, true)

				if len(o.FooterItems) > 0 {
					ui.Column().Style(s.Width(s.Fill), s.MinHeight(footerH), s.NoShrink(true), s.Gap(theme.SpaceMicro), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						renderNavRailItems(o.FooterItems, o)
						if o.Footer != nil {
							o.Footer()
						}
					})
				} else {
					ui.Box().Style(s.Width(s.Fill), s.Height(footerH), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						o.Footer()
					})
				}
			})
		}
	})

	return rail
}

func renderNavRailItems(items []NavRailItem, o NavRailOptions) {
	mountItems := func() {
		for i := range items {
			it := items[i]
			key := "item-id-" + it.ID
			if it.ID == "" {
				key = "item-anon-" + strconv.Itoa(i)
			}

			itemDisabled := func() bool { return it.Disabled || readers.Resolve(o.Disabled, o.DisabledFunc) }
			selected := func() bool {
				activeID := o.ActiveID
				if o.ActiveIDFunc != nil {
					activeID = o.ActiveIDFunc()
				}
				return activeID != "" && it.ID == activeID
			}
			btn := button.IconButton(it.Label, it.Icon, button.Style{
				Variant:  button.Quiet,
				Size:     button.Small,
				Selected: selected,
			}).Disabled(itemDisabled).Key(key)
			tip := it.Tooltip
			if tip == "" {
				tip = it.Label
			}
			if tip != "" {
				btn.Tooltip(tip)
			}
			if it.OnClick != nil {
				guardClick(btn, func() {
					if !itemDisabled() {
						it.OnClick()
					}
				})
			}
		}
	}
	if o.ReduceMotion {
		theme.WithReducedMotion(mount.Reduced(o.ReduceMotion, nil), mountItems).Style(s.Gap(theme.SpaceMicro), s.Align(s.Center))
	} else {
		mountItems()
	}
}
