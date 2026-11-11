package mila

import (
	"net/url"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/icons"
)

// BreadcrumbItem is a host-provided location with a stable, nonempty, unique ID. Children
// turn an ancestor into a menu of destinations instead of a link to URL. The
// final item is always the noninteractive current page, regardless of its URL.
// IDs in a destination menu must be unique throughout that menu.
type BreadcrumbItem struct {
	ID, Label, URL string
	Icon           *ui.SVG
	Disabled       bool
	Children       []BreadcrumbItem
}

// BreadcrumbOptions configures a path, not browsing history. Separator defaults
// to a directional chevron; nonempty text (for example "/" or "·") replaces it.
// MaxItems >= 3 folds middle ancestors into one menu when the path exceeds that
// count, preserving its first item and final MaxItems-2 items. Zero shows all.
// Label names the navigation landmark; an empty label uses a localized default.
type BreadcrumbOptions struct {
	Label, Separator string
	MaxItems         int
	Disabled         bool
}

type breadcrumbKey struct {
	ID   string
	Fold bool
}

type breadcrumbPopup struct {
	key  breadcrumbKey
	item BreadcrumbItem
	open bool
}

// Breadcrumb renders native links, current-page text and optional native menus.
// Keys identify the original path across rerenders. Paths wrap within the host;
// each separator stays with the following location. Returned elements and parts
// are build-scoped. Only the open menu ID is retained locally, never host data.
func Breadcrumb(c *ui.Context, items []BreadcrumbItem, o BreadcrumbOptions) ui.Element {
	label := o.Label
	if label == "" {
		label = componentText(c, "breadcrumbLabel", nil)
	}
	root := ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).
		Gap(SpaceInline).Role(ui.RoleNavigation).Label(label).Disabled(o.Disabled)
	openID := ui.Local(root, "open-menu", func() breadcrumbKey { return breadcrumbKey{} })
	previous := *openID
	popups := make([]breadcrumbPopup, 0, len(items))
	parts := make([]ui.MenuParts, 0, len(items))
	root.Children(func() {
		for i := 0; i < len(items); i++ {
			item := items[i]
			fold := i == 1 && o.MaxItems >= 3 && len(items) > o.MaxItems
			if fold {
				end := len(items) - o.MaxItems + 2
				item = BreadcrumbItem{ID: "folded", Label: componentText(c, "breadcrumbMore", nil), Children: items[1:end]}
				i = end - 1
			}
			// The role prefix keeps the synthetic fold key separate from host IDs.
			key := breadcrumbKey{item.ID, fold}
			c.Key(key)
			ui.Row(c).MinWidth(0).MaxWidthPercent(100).AlignItems(ui.Center).Gap(SpaceInline).Children(func() {
				if i > 0 {
					breadcrumbSeparator(c, o.Separator)
				}
				switch {
				case i == len(items)-1:
					breadcrumbText(c, item, true)
				case len(item.Children) > 0:
					popups = append(popups, breadcrumbPopup{key: key, item: item, open: previous == key && !item.Disabled && !o.Disabled})
					p := &popups[len(popups)-1]
					parts = append(parts, breadcrumbTrigger(c, &p.open, item, fold))
					menu := parts[len(parts)-1]
					if menu.Trigger.IsDisabled() {
						p.open = false
					}

				case item.URL != "":
					navigationLink(c, item.Label, item.URL, LinkOptions{Icon: item.Icon, Disabled: item.Disabled}, true).MinWidth(0).FontSize(FontBody)
				default:
					breadcrumbText(c, item, false)
				}
			})
		}
		active := -1
		for i := range popups {
			if popups[i].open {
				if active < 0 || popups[i].key != previous {
					active = i
				}
			}
		}
		*openID = breadcrumbKey{}
		if active >= 0 {
			p := &popups[active]
			*openID = p.key
			if previous != (breadcrumbKey{}) && previous != p.key {
				parts[active].Trigger.Focus()
				c.After(time.Nanosecond)
			}
			breadcrumbMenu(c, parts[active], p.item, o.Disabled)
			if !p.open {
				*openID = breadcrumbKey{}
			}
		}
	})
	return root
}

func breadcrumbTrigger(c *ui.Context, open *bool, item BreadcrumbItem, fold bool) ui.MenuParts {
	if fold {
		return MenuButton(c, open, item.Label, ButtonOptions{Style: ButtonStyle{Variant: Quiet, Size: Small, Disabled: item.Disabled, IconOnly: true, ReduceMotion: true}, Icon: icons.Ellipsis()})
	}
	parts := ui.MenuBase(c, open)
	StyleButton(c, parts.Trigger, ButtonStyle{Variant: Quiet, Size: Small, Disabled: item.Disabled, ReduceMotion: true}).
		Label(item.Label).Tooltip(item.Label).Padding(0, SpaceMicro).MinWidth(0).MaxWidthPercent(100).Shrink(1)
	parts.Trigger.Children(func() {
		if item.Icon != nil {
			ui.Icon(c, item.Icon).Size(IconSmall, IconSmall).Shrink(0).AccessHidden(true)
		}
		ui.Text(c, item.Label).MinWidth(0).SingleLine().Ellipsis("…").Shrink(1)
		ui.Icon(c, icons.ChevronDown()).Size(IconSmall, IconSmall).Shrink(0).AccessHidden(true)
	})
	return parts
}

func breadcrumbText(c *ui.Context, item BreadcrumbItem, current bool) {
	row := ui.Row(c).MinWidth(0).Gap(SpaceInline).AlignItems(ui.Center).Role(ui.RoleGroup).Label(item.Label)
	color, weight := c.Theme().TextMuted, 400
	if current {
		row.Current(ui.CurrentPage)
		color, weight = c.Theme().Text, 500
	}
	row.Children(func() {
		if item.Icon != nil {
			ui.Icon(c, item.Icon).Size(IconSmall, IconSmall).TextColor(color).AccessHidden(true).Shrink(0)
		}
		ui.Text(c, item.Label).MinWidth(0).FontSize(FontBody).FontWeight(weight).TextColor(color)
	})
}

func breadcrumbSeparator(c *ui.Context, text string) {
	if text != "" {
		ui.Text(c, text).TextColor(c.Theme().TextMuted).AccessHidden(true).Shrink(0)
		return
	}
	icon := icons.ChevronRight()
	if c.Direction() == ui.RightToLeft {
		icon = icons.ChevronLeft()
	}
	ui.Icon(c, icon).Size(IconSmall, IconSmall).TextColor(c.Theme().TextMuted).AccessHidden(true).Shrink(0)
}

func breadcrumbMenu(c *ui.Context, parts ui.MenuParts, item BreadcrumbItem, disabled bool) {
	// Native menu entries own activation and dismissal; only destination dispatch
	// bridges to the same Router/URL services used by native Link. No Context or
	// Element is captured by the callback.
	router, services := c.Router(), c.Services()
	groups := []MenuGroup{{ID: "destinations", Items: breadcrumbEntries(item.Children, disabled)}}
	buildMenuPopup(c, parts, groups, MenuOptions{Label: item.Label, Width: 240, OnAction: func(id string) {
		if target, ok := breadcrumbDestination(item.Children, id); ok && target != "" {
			u, err := url.Parse(target)
			if router != nil && err == nil && u.Scheme == "" && u.Host == "" && u.Opaque == "" {
				router.Push(target)
			} else {
				services.OpenURL(target)
			}
		}
	}}, true)
}

func breadcrumbEntries(items []BreadcrumbItem, disabled bool) []MenuEntry {
	entries := make([]MenuEntry, len(items))
	for i, item := range items {
		entries[i] = MenuEntry{ID: item.ID, Label: item.Label, Icon: item.Icon, Disabled: disabled || item.Disabled || (item.URL == "" && len(item.Children) == 0)}
		if len(item.Children) > 0 {
			entries[i].Children = []MenuGroup{{ID: "destinations", Items: breadcrumbEntries(item.Children, disabled || item.Disabled)}}
		}
	}
	return entries
}

func breadcrumbDestination(items []BreadcrumbItem, id string) (string, bool) {
	for _, item := range items {
		if item.Disabled {
			continue
		}
		if len(item.Children) > 0 {
			if target, ok := breadcrumbDestination(item.Children, id); ok {
				return target, true
			}
		} else if item.ID == id {
			return item.URL, true
		}
	}
	return "", false
}
