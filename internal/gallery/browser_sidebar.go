package gallery

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

// Both presentations use the same grouped index and original selection.
func (s *State) browserSidebar(c *ui.Context, horizontalInset float32) ui.Element {
	b := &s.Browser
	locale := c.Locale()
	if locale == "" {
		locale = galleryCatalog.Source()
	}
	if b.SearchDisclosureQuery != s.Query {
		b.SearchDisclosureQuery = s.Query
		b.SearchExpanded = nil
		b.navNodes = nil
	}
	target := "catalog-overview"
	if s.Mode == "module" && b.Module != "" {
		target = b.Module
	} else if s.Mode == "" {
		target = catalogEntry(s.Page).ID
	} else if s.Mode == "catalog" && slices.Contains(browserGroups, s.Category) {
		target = s.Category
	}
	b.NavigationSelected = target

	if b.navNodes == nil || b.navLocale != locale || b.navQuery != s.Query || (strings.TrimSpace(s.Query) == "" && b.Expanded == nil) {
		hasQuery := strings.TrimSpace(s.Query) != ""
		var projection catalogProjection
		if s.Category == "" {
			projection = s.cachedCatalogProjection()
		} else {
			projection = browserCatalogProjection(s.Query, "")
		}
		// Initialize the saved group defaults even when the first drawer view is filtered.
		for _, group := range browserGroups {
			s.browserGroupOpen(group)
		}
		searchOpen := func(key string) *bool {
			if b.SearchExpanded == nil {
				b.SearchExpanded = make(map[string]*bool)
			}
			if b.SearchExpanded[key] == nil {
				open := true
				b.SearchExpanded[key] = &open
			}
			return b.SearchExpanded[key]
		}
		nodes := make([]sidebar.SidebarNode, 0, 1+len(browserGroups))
		nodes = append(nodes, sidebar.SidebarNode{ID: "catalog-overview", Label: galleryText(locale, "shellAll"), Icon: icons.LayoutGrid()})
		for _, group := range projection.groups {
			entries, subsections := projection.groupSubsections(group)
			if len(entries) == 0 {
				continue
			}
			g := sidebar.SidebarNode{
				ID:         group,
				Label:      navigationText(locale, group),
				Section:    true,
				Selectable: true,
				Open:       s.browserGroupOpen(group),
				Children:   []sidebar.SidebarNode{},
			}
			if hasQuery {
				g.Open = searchOpen(group)
			}
			if group == pendingGroup {
				g.Children = make([]sidebar.SidebarNode, 0, len(entries))
				for _, e := range entries {
					g.Children = append(g.Children, sidebar.SidebarNode{ID: e.ID, Label: sidebarLabel(locale, e), Badge: sidebarBadge(e)})
				}
			} else {
				for _, sub := range subsections {
					module := sub.module
					modKey := sub.key
					child := sidebar.SidebarNode{
						ID:         modKey,
						Label:      navigationText(locale, module),
						Icon:       browserModuleIcon(module),
						Selectable: true,
						Open:       s.browserModuleOpen(group, module),
						Children:   make([]sidebar.SidebarNode, 0, len(sub.entries)),
					}
					if hasQuery {
						child.Open = searchOpen(modKey)
					}
					for _, e := range sub.entries {
						child.Children = append(child.Children, sidebar.SidebarNode{ID: e.ID, Label: sidebarLabel(locale, e), Badge: sidebarBadge(e)})
					}
					g.Children = append(g.Children, child)
				}
			}
			nodes = append(nodes, g)
		}
		b.navNodes = nodes
		b.navLocale = locale
		b.navQuery = s.Query
	}
	c.Key("component-sidebar")
	return sidebar.Sidebar(c, b.navNodes, sidebar.Options{
		Label:                    galleryText(c.Locale(), "shellBrowse"),
		SelectedID:               target,
		SelectOnFocus:            true,
		SeparateBranchDisclosure: true,
		ContentPadding:           [4]float32{16, horizontalInset, 16, horizontalInset},
		Scroll:                   &s.NavScroll,
		OnSelect: func(id string) {
			b.NavigationSelected = id
			switch {
			case slices.Contains(browserGroups, id):
				open := b.SearchExpanded[id]
				if open == nil {
					open = s.browserGroupOpen(id)
				}
				*open = !*open
				if id != target {
					// Keep the tree available to choose a module in this group.
					drawerOpen := b.NavigationOpen
					s.browserNavigate(-1, id)
					b.NavigationOpen = drawerOpen
				}
			case id == target:
				b.NavigationOpen = false
			case id == "catalog-overview":
				s.browserNavigate(-1, "")
			default:
				if entry, ok := LookupCatalogID(id); ok {
					s.browserNavigate(entry.Index, "~")
				} else if modKey, ok := lookupBrowserModule(id); ok {
					s.browserNavigateModule(modKey, false)
				}
			}
		},
	}).Background(navigationBackground(c.Theme()))
}

func navigationBackground(t *ui.Theme) ui.Color {
	if uitheme.ModeOf(t) == uitheme.AppearanceBlack {
		return t.Background
	}
	if t.Dark {
		return ui.Hex("#1a1a18")
	}
	return ui.Hex("#f2f1ec")
}
