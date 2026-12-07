package breadcrumb

import (
	"net/url"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	menupkg "github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Item is a host-provided location with a stable, nonempty, unique ID. Children
// turn an ancestor into a menu of destinations instead of a link to URL. The
// final item is always the noninteractive current page, regardless of its URL.
// IDs in a destination menu must be unique throughout that menu.
type Item struct {
	ID, Label, URL string
	Icon           *ui.SVG
	Disabled       bool
	Children       []Item
}

// Options configures a path, not browsing history. Separator defaults
// to a directional chevron; nonempty text (for example "/" or "·") replaces it.
// MaxItems >= 3 folds middle ancestors into one menu when the path exceeds that
// count, preserving its first item and final MaxItems-2 items. Zero shows all.
// Label names the navigation landmark; an empty label uses a localized default.
type Options struct {
	Label, Separator string
	MaxItems         int
	Disabled         bool
}

type breadcrumbKey struct {
	ID   string
	Fold bool
}

func (k breadcrumbKey) keyString() string {
	if k.Fold {
		return "bc:fold:" + k.ID
	}
	return "bc:item:" + k.ID
}

type breadcrumbPopup struct {
	key  breadcrumbKey
	item Item
	open bool
}

// Breadcrumb renders native links, current-page text and optional native menus.
// Keys identify the original path across rerenders. Paths wrap within the host;
// each separator stays with the following location. Returned elements and parts
// are build-scoped. Only the open menu ID is retained locally, never host data.
func Breadcrumb(c *ui.Context, items []Item, o Options) ui.Element {
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "breadcrumbLabel", nil)
	}
	root := ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).
		Gap(theme.SpaceMicro).Role(ui.RoleNavigation).Label(label).Disabled(o.Disabled)
	openID := ui.Local(root, "open-menu", func() breadcrumbKey { return breadcrumbKey{} })
	if c.WindowHidden() {
		*openID = breadcrumbKey{}
	}
	previous := *openID
	var popups []breadcrumbPopup
	var parts []ui.MenuParts
	root.Children(func() {
		for i := 0; i < len(items); i++ {
			item := items[i]
			fold := i == 1 && o.MaxItems >= 3 && len(items) > o.MaxItems
			if fold {
				end := len(items) - o.MaxItems + 2
				item = Item{ID: "folded", Label: i18n.Text(c, "breadcrumbMore", nil), Children: items[1:end]}
				i = end - 1
			}
			// The role prefix keeps the synthetic fold key separate from host IDs.
			key := breadcrumbKey{item.ID, fold}
			c.Key(key.keyString())
			row := ui.Row(c).MinWidth(0).MaxWidthPercent(100).AlignItems(ui.Center)
			row.Children(func() {
				if i > 0 {
					breadcrumbSeparator(c, o.Separator)
				}
				switch {
				case i == len(items)-1:
					breadcrumbText(c, item, true)
				case len(item.Children) > 0:
					if popups == nil {
						capacity := len(items)
						if o.MaxItems >= 3 {
							capacity = min(capacity, o.MaxItems)
						}
						// Bound scratch by visible positions, while keeping open
						// pointers stable until all native menus finish this build.
						popups = make([]breadcrumbPopup, 0, capacity)
						parts = make([]ui.MenuParts, 0, capacity)
					}
					disabled := row.IsDisabled() || item.Disabled
					popups = append(popups, breadcrumbPopup{key: key, item: item, open: previous == key && !disabled})
					p := &popups[len(popups)-1]
					// An invalidated popup must not return focus to a disabled
					// trigger or a replacement link at the same location.
					c.Key(disabled)
					parts = append(parts, breadcrumbTrigger(c, &p.open, item, fold))
					menu := parts[len(parts)-1]
					if menu.Trigger.IsDisabled() {
						p.open = false
					}

				case item.URL != "":
					breadcrumbLink(c, item)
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
		if active >= 0 && !c.WindowHidden() {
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

func breadcrumbTrigger(c *ui.Context, open *bool, item Item, fold bool) ui.MenuParts {
	if fold {
		parts := button.MenuButton(c, open, item.Label, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: item.Disabled, IconOnly: true, ReduceMotion: true}, Icon: icons.Ellipsis()})
		parts.Trigger.MinWidth(0).MaxWidthPercent(100).ClipX()
		breadcrumbFace(c, parts.Trigger, *open)
		return parts
	}
	parts := ui.MenuBase(c, open)
	// Keep the insets inside the clipped content so they cannot impose a
	// minimum width on a trigger in a narrow host.
	button.StyleButton(c, parts.Trigger, button.Style{Variant: button.Quiet, Size: button.Small, Disabled: item.Disabled, ReduceMotion: true}).
		Label(item.Label).Tooltip(item.Label).Padding(0).MinWidth(0).MaxWidthPercent(100).Shrink(1).ClipX()
	breadcrumbFace(c, parts.Trigger, *open)
	parts.Trigger.Children(func() {
		inset := theme.SpaceInline
		if item.Icon != nil {
			ui.Icon(c, item.Icon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).MarginStart(theme.SpaceInline).AccessHidden(true)
			inset = 0
		}
		ui.Text(c, item.Label).MinWidth(0).SingleLine().Ellipsis("…").Shrink(1).MarginStart(inset)
		ui.Icon(c, icons.ChevronDown()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).MarginEnd(theme.SpaceInline).AccessHidden(true)
	})
	return parts
}

func breadcrumbFace(c *ui.Context, e ui.Element, open bool) {
	tok := theme.TokensOf(c)
	color, background := tok.Text.Muted, ui.Transparent
	if !e.IsDisabled() {
		e.Cursor(ui.CursorPointer)
		switch {
		case e.Pressed():
			color, background = tok.Text.Primary, tok.Surface.Pressed
		case open || e.Hovered() || e.FocusVisible():
			color, background = tok.Text.Primary, tok.Surface.Hover
		}
	} else {
		e.Cursor(ui.CursorDefault)
	}
	e.Background(background).TextColor(color).FontSize(tok.Typography.Body).FontWeight(400).Radius(tok.Radius.Control)
}

func breadcrumbLink(c *ui.Context, item Item) {
	// A native row with the link role retains Enter activation and Space scrolling.
	// Own its face here: the SDK Link unconditionally adds a hover underline.
	router, services := c.Router(), c.Services()
	e := ui.Row(c).Role(ui.RoleLink).Label(item.Label).Focusable().
		Disabled(item.Disabled).MinWidth(0).MaxWidthPercent(100).
		MinHeight(button.Small.Height()).Padding(0, theme.SpaceInline).
		Gap(theme.SpaceInline).AlignItems(ui.Center).ClipX().
		OnClick(func() { breadcrumbOpenURL(router, services, item.URL) })
	breadcrumbFace(c, e, false)
	// Center the whole content block, including wrapped text. Font metrics must
	// not turn vertical padding into a taller target than native menu triggers.
	e.Children(func() {
		if item.Icon != nil {
			ui.Icon(c, item.Icon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
		}
		ui.Text(c, item.Label).MinWidth(0)
	})
}

func breadcrumbText(c *ui.Context, item Item, current bool) {
	tok := theme.TokensOf(c)
	row := ui.Row(c).MinWidth(0).MinHeight(button.Small.Height()).Padding(0, theme.SpaceInline).
		Gap(theme.SpaceInline).AlignItems(ui.Center).ClipX().Role(ui.RoleGroup).Label(item.Label)
	color, weight := tok.Text.Muted, 400
	if current {
		row.Current(ui.CurrentPage)
		color, weight = tok.Text.Primary, 500
	}
	row.Children(func() {
		if item.Icon != nil {
			ui.Icon(c, item.Icon).Size(theme.IconSmall, theme.IconSmall).TextColor(color).AccessHidden(true).Shrink(0)
		}
		ui.Text(c, item.Label).MinWidth(0).FontSize(tok.Typography.Body).FontWeight(weight).TextColor(color)
	})
}

func breadcrumbSeparator(c *ui.Context, text string) {
	tok := theme.TokensOf(c)
	// Put the spacing inside the decoration's width so it can give up
	// space along with the glyph before it pushes a control out of the row.
	slot := ui.Row(c).MinWidth(0).Shrink(1).ClipX().AccessHidden(true)
	slot.Children(func() {
		if text != "" {
			ui.Text(c, text).TextColor(tok.Text.Muted).Shrink(0).MarginEnd(theme.SpaceMicro)
			return
		}
		icon := icons.ChevronRight()
		if c.Direction() == ui.RightToLeft {
			icon = icons.ChevronLeft()
		}
		ui.Icon(c, icon).Size(theme.IconSmall, theme.IconSmall).TextColor(tok.Text.Muted).Shrink(0).MarginEnd(theme.SpaceMicro)
	})
}

func breadcrumbMenu(c *ui.Context, parts ui.MenuParts, item Item, disabled bool) {
	// Native menu entries own activation and dismissal; only destination dispatch
	// bridges to the same Router/URL services used by native Link. No Context or
	// Element is captured by the callback.
	router, services := c.Router(), c.Services()
	entries, children := destinationEntries(item.Children, disabled)
	if children != nil {
		slot := overlay.SubmenuSourceFor[menupkg.MenuGroup](parts.Trigger)
		previous := *slot
		*slot = children
		defer func() { *slot = previous }()
	}
	groups := []menupkg.MenuGroup{{ID: "destinations", Items: entries}}
	menupkg.BuildPopup(c, parts, groups, menupkg.Options{Label: item.Label, Width: 240, OnAction: func(id string) {
		if target, ok := breadcrumbDestination(item.Children, id); ok && target != "" {
			breadcrumbOpenURL(router, services, target)
		}
	}}, true)
}

func breadcrumbOpenURL(router *ui.Router, services ui.Services, target string) {
	u, err := url.Parse(target)
	if router != nil && err == nil && u.Scheme == "" && u.Host == "" && u.Opaque == "" {
		router.Push(target)
	} else {
		services.OpenURL(target)
	}
}

// A nonempty group marks an expandable row. Its items come from the native
// submenu callback only while that panel is open.
var destinationSubmenu = []menupkg.MenuGroup{{ID: "destinations"}}

func destinationEntries(items []Item, disabled bool) ([]menupkg.Entry, overlay.SubmenuSource[menupkg.MenuGroup]) {
	entries := make([]menupkg.Entry, len(items))
	nested := false
	for i, item := range items {
		entries[i] = menupkg.Entry{ID: item.ID, Label: item.Label, Icon: item.Icon, Disabled: disabled || item.Disabled || (item.URL == "" && len(item.Children) == 0)}
		if len(item.Children) > 0 {
			entries[i].Children = destinationSubmenu
			nested = true
		}
	}
	if !nested {
		return entries, nil
	}
	return entries, func(_, row int) ([]menupkg.MenuGroup, overlay.SubmenuSource[menupkg.MenuGroup]) {
		parent := items[row]
		entries, children := destinationEntries(parent.Children, disabled || parent.Disabled)
		return []menupkg.MenuGroup{{ID: "destinations", Items: entries}}, children
	}
}

func breadcrumbDestination(items []Item, id string) (string, bool) {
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
