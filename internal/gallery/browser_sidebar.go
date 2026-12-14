package gallery

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

func (s *State) browserRouteTarget() string {
	b := &s.Browser
	if s.Mode == "module" && b.Module != "" {
		return b.Module
	}
	if s.Mode == "" {
		return catalogEntry(s.Page).ID
	}
	if s.Mode == "catalog" && slices.Contains(browserGroups, s.Category) {
		return s.Category
	}
	return "catalog-overview"
}

func (s *State) browserDisplayTarget() string {
	if s.Mode == "catalog" && s.Browser.CatalogActiveTarget != "" {
		return s.Browser.CatalogActiveTarget
	}
	return s.browserRouteTarget()
}

// browserNavigationAncestors returns the branch keys that must be open so
// target is visible in the sidebar tree without expanding child variant lists
// for module destinations.
func browserNavigationAncestors(target string) (group, module string) {
	if target == "" || target == "catalog-overview" {
		return "", ""
	}
	if slices.Contains(browserGroups, target) {
		return target, ""
	}
	// Check exact entry IDs before module keys so a component ID like "button"
	// never collides with a module slug.
	if entry, ok := LookupCatalogID(target); ok {
		g := navigationGroup(entry)
		if g != pendingGroup && entry.NavigationModule != "" {
			return g, browserModuleKey(g, entry.NavigationModule)
		}
		return g, ""
	}
	if len(browserModuleEntries(target)) > 0 {
		g, _ := splitBrowserModuleKey(target)
		return g, ""
	}
	return "", ""
}

func (s *State) markAutoExpanded(key string) {
	b := &s.Browser
	if b.AutoExpanded == nil {
		b.AutoExpanded = make(map[string]bool)
	}
	b.AutoExpanded[key] = true
}

func (s *State) searchBranchOpen(key string) *bool {
	b := &s.Browser
	if b.SearchExpanded == nil {
		b.SearchExpanded = make(map[string]*bool)
	}
	if b.SearchExpanded[key] == nil {
		open := true
		b.SearchExpanded[key] = &open
	}
	return b.SearchExpanded[key]
}

func (s *State) resetSearchDisclosureIfNeeded() {
	b := &s.Browser
	if b.SearchDisclosureQuery != s.Query {
		b.SearchDisclosureQuery = s.Query
		b.SearchExpanded = nil
		b.navNodes = nil
	}
}

func (s *State) openBranchPtr(key string, searchMode bool) *bool {
	if searchMode {
		return s.searchBranchOpen(key)
	}
	if slices.Contains(browserGroups, key) {
		return s.browserGroupOpen(key)
	}
	group, module := splitBrowserModuleKey(key)
	if group != "" && module != "" {
		return s.browserModuleOpen(group, module)
	}
	return nil
}

// syncNavigationTarget expands the ancestor branches needed to reveal target
// and folds earlier auto-expanded branches in normal browsing while preserving
// user-opened branches.
func (s *State) syncNavigationTarget(target string, searchMode bool) {
	b := &s.Browser
	wantGroup, wantModule := browserNavigationAncestors(target)

	// In normal browsing, fold earlier auto-expanded branches when leaving them.
	// In search mode, matching branches stay open so search hits remain visible.
	if !searchMode {
		for key := range b.AutoExpanded {
			if key == wantGroup || key == wantModule {
				continue
			}
			if ptr := b.Expanded[key]; ptr != nil {
				*ptr = false
			}
			delete(b.AutoExpanded, key)
		}
	}

	openNeeded := func(key string) {
		if key == "" {
			return
		}
		ptr := s.openBranchPtr(key, searchMode)
		if ptr == nil {
			return
		}
		if !*ptr {
			*ptr = true
			if !searchMode {
				s.markAutoExpanded(key)
			}
		}
	}
	openNeeded(wantGroup)
	openNeeded(wantModule)

	b.navSyncTarget = target
	b.navSyncSearch = searchMode
	b.navSyncReady = true
}

// browserQueryIncludesTarget reports whether target is present in the sidebar
// projection for query. An empty query or overview target is always compatible.
func (s *State) browserQueryIncludesTarget(target string) bool {
	if strings.TrimSpace(s.Query) == "" || target == "" || target == "catalog-overview" {
		return true
	}
	projection := s.catalogProjectionFor("")
	if slices.Contains(browserGroups, target) {
		entries, _ := projection.groupSubsections(target)
		return len(entries) > 0
	}
	if entry, ok := LookupCatalogID(target); ok {
		entries, _ := projection.groupSubsections(navigationGroup(entry))
		return slices.ContainsFunc(entries, func(e CatalogEntry) bool { return e.Index == entry.Index })
	}
	if len(browserModuleEntries(target)) > 0 {
		group, _ := splitBrowserModuleKey(target)
		_, subs := projection.groupSubsections(group)
		return slices.ContainsFunc(subs, func(sub catalogSubsection) bool { return sub.key == target })
	}
	return true
}

func (s *State) syncNavigationForRoute() {
	b := &s.Browser
	s.resetSearchDisclosureIfNeeded()
	searchMode := strings.TrimSpace(s.Query) != ""
	if s.Mode == "catalog" && b.CatalogScroll.Y() > 8 && len(b.catalogPlan.groups) > 0 &&
		b.CatalogLayoutQuery == s.Query && b.CatalogLayoutCategory == s.Category {
		viewportH := b.catalogLastViewportH
		if viewportH <= 0 {
			viewportH = 600
		}
		b.CatalogActiveTarget = s.catalogScrollTarget(&b.catalogPlan, viewportH)
	}
	target := s.browserDisplayTarget()
	if !b.navSyncReady && !searchMode && target == "catalog-overview" && len(b.Expanded) == 0 {
		b.navSyncTarget = target
		b.navSyncSearch = false
		b.navSyncReady = true
		return
	}
	s.syncNavigationTarget(target, searchMode)
}

// Both presentations use the same grouped index and original selection.
func (s *State) browserSidebar(horizontalInset float32) ui.Element {
	b := &s.Browser
	w := s.window
	var st sidebar.State
	type navSnap struct {
		nodes       []sidebar.SidebarNode
		selected    string
		locale      string
		revealEpoch uint64
	}
	snap := ui.NewMemo(func() *navSnap {
		w.route.Get()
		s.currentFilter()
		b.catalogTarget.Get()
		b.navRevision.Get()
		nodes, selected, locale := s.navigationTreeNodes()
		return &navSnap{nodes: nodes, selected: selected, locale: locale, revealEpoch: b.navRevealEpoch}
	})
	ui.Watch(func() uint64 { return snap.Get().revealEpoch }, func(next, prev uint64) {
		if next != prev {
			st.RevealSelected()
		}
	})
	opts := s.navigationTreeOptions(horizontalInset,
		func() string { return galleryText(snap.Get().locale, "shellBrowse") },
		func() string { return snap.Get().selected },
	)
	return sidebar.Sidebar(&st, func() []sidebar.SidebarNode { return snap.Get().nodes }, opts).
		Key("component-sidebar").Style(style.Background(uitheme.Color(navigationBackground)))
}

func (s *State) navigationTreeNodes() ([]sidebar.SidebarNode, string, string) {
	b := &s.Browser
	locale := s.currentLocale()
	if locale == "" {
		locale = galleryCatalog.Source()
	}
	s.resetSearchDisclosureIfNeeded()
	hasQuery := strings.TrimSpace(s.Query) != ""

	routeTarget := s.browserRouteTarget()
	displayTarget := s.browserDisplayTarget()
	pinnedTarget := ""
	if hasQuery && (s.Mode == "" || s.Mode == "module") && !s.browserQueryIncludesTarget(routeTarget) {
		pinnedTarget = routeTarget
	}

	if b.navNodes == nil || b.navLocale != locale || b.navQuery != s.Query || b.navPinnedTarget != pinnedTarget || (!hasQuery && b.Expanded == nil) {
		projection := s.catalogProjectionFor("")
		// Initialize the saved group defaults only in normal browsing so
		// cold-starting a filtered URL never pollutes normal disclosure state.
		if !hasQuery {
			for _, group := range browserGroups {
				s.browserGroupOpen(group)
			}
		}
		nodes := make([]sidebar.SidebarNode, 0, 1+len(catalogPartitions)+len(browserGroups))
		nodes = append(nodes, sidebar.SidebarNode{ID: "catalog-overview", Label: galleryText(locale, "shellAll"), Icon: icons.LayoutGrid()})
		var pinnedEntry CatalogEntry
		var pinnedGroup, pinnedModKey, pinnedModName string
		hasPinnedEntry := false
		if pinnedTarget != "" {
			if e, ok := LookupCatalogID(pinnedTarget); ok {
				pinnedEntry, hasPinnedEntry = e, true
				pinnedGroup = navigationGroup(e)
				if pinnedGroup != pendingGroup && e.NavigationModule != "" {
					pinnedModName = e.NavigationModule
					pinnedModKey = browserModuleKey(pinnedGroup, pinnedModName)
				}
			} else if len(browserModuleEntries(pinnedTarget)) > 0 {
				pinnedModKey = pinnedTarget
				pinnedGroup, pinnedModName = splitBrowserModuleKey(pinnedTarget)
			}
		}
		groups := projection.groups
		if pinnedGroup != "" && !slices.Contains(groups, pinnedGroup) {
			groups = append(slices.Clone(groups), pinnedGroup)
		}
		lastPartition := ""
		for _, group := range groups {
			entries, subsections := projection.groupSubsections(group)
			pinHere := pinnedGroup != "" && group == pinnedGroup
			if len(entries) == 0 && !pinHere {
				continue
			}
			if !hasQuery {
				if part, ok := catalogPartitionForGroup(group); ok && part.id != lastPartition {
					lastPartition = part.id
					nodes = append(nodes, sidebar.SidebarNode{
						ID:      part.id,
						Label:   navigationText(locale, part.name),
						Heading: true,
					})
				}
			}
			var groupOpen *bool
			if hasQuery {
				groupOpen = s.searchBranchOpen(group)
			} else {
				groupOpen = s.browserGroupOpen(group)
			}
			g := sidebar.SidebarNode{
				ID:         group,
				Label:      navigationText(locale, group),
				Section:    true,
				Selectable: true,
				Open:       groupOpen,
				Children:   []sidebar.SidebarNode{},
			}
			if group == pendingGroup {
				g.Children = make([]sidebar.SidebarNode, 0, len(entries)+1)
				hasEntry := false
				for _, e := range entries {
					if hasPinnedEntry && e.ID == pinnedEntry.ID {
						hasEntry = true
					}
					g.Children = append(g.Children, sidebar.SidebarNode{ID: e.ID, Label: sidebarLabel(locale, e), Badge: sidebarBadge(e)})
				}
				if pinHere && hasPinnedEntry && !hasEntry {
					g.Children = append(g.Children, sidebar.SidebarNode{ID: pinnedEntry.ID, Label: sidebarLabel(locale, pinnedEntry), Badge: sidebarBadge(pinnedEntry)})
				}
			} else {
				hasPinnedMod := false
				for _, sub := range subsections {
					module := sub.module
					modKey := sub.key
					var modOpen *bool
					if hasQuery {
						modOpen = s.searchBranchOpen(modKey)
					} else {
						modOpen = s.browserModuleOpen(group, module)
					}
					child := sidebar.SidebarNode{
						ID:         modKey,
						Label:      navigationText(locale, module),
						Icon:       browserModuleIcon(module),
						Selectable: true,
						Open:       modOpen,
						Children:   make([]sidebar.SidebarNode, 0, len(sub.entries)+1),
					}
					hasEntry := false
					for _, e := range sub.entries {
						if hasPinnedEntry && e.ID == pinnedEntry.ID {
							hasEntry = true
						}
						child.Children = append(child.Children, sidebar.SidebarNode{ID: e.ID, Label: sidebarLabel(locale, e), Badge: sidebarBadge(e)})
					}
					if pinHere && modKey == pinnedModKey {
						hasPinnedMod = true
						if hasPinnedEntry && !hasEntry {
							child.Children = append(child.Children, sidebar.SidebarNode{ID: pinnedEntry.ID, Label: sidebarLabel(locale, pinnedEntry), Badge: sidebarBadge(pinnedEntry)})
						}
					}
					g.Children = append(g.Children, child)
				}
				if pinHere && pinnedModKey != "" && !hasPinnedMod {
					child := sidebar.SidebarNode{
						ID:         pinnedModKey,
						Label:      navigationText(locale, pinnedModName),
						Icon:       browserModuleIcon(pinnedModName),
						Selectable: true,
						Open:       s.searchBranchOpen(pinnedModKey),
						Children:   []sidebar.SidebarNode{},
					}
					if hasPinnedEntry {
						child.Children = append(child.Children, sidebar.SidebarNode{ID: pinnedEntry.ID, Label: sidebarLabel(locale, pinnedEntry), Badge: sidebarBadge(pinnedEntry)})
					}
					g.Children = append(g.Children, child)
				}
			}
			nodes = append(nodes, g)
		}
		b.navNodes = nodes
		b.navLocale = locale
		b.navQuery = s.Query
		b.navPinnedTarget = pinnedTarget
	}

	if !b.navSyncReady {
		if displayTarget != "catalog-overview" {
			s.syncNavigationTarget(displayTarget, hasQuery)
		} else {
			b.navSyncTarget = displayTarget
			b.navSyncSearch = hasQuery
			b.navSyncReady = true
		}
	} else if displayTarget != b.navSyncTarget {
		s.syncNavigationTarget(displayTarget, hasQuery)
	} else if b.navSyncSearch != hasQuery {
		// Switching search mode without changing destination preserves saved disclosure.
		b.navSyncSearch = hasQuery
	}

	b.NavigationSelected = displayTarget
	return b.navNodes, displayTarget, locale
}

func (s *State) navigationTreeOptions(horizontalInset float32, label, selectedID prop.Text) sidebar.Options {
	b := &s.Browser
	return sidebar.Options{
		Label:                    label,
		SelectedID:               selectedID,
		SelectOnFocus:            true,
		SeparateBranchDisclosure: true,
		RevealSelected:           true,
		ContentPadding:           [4]float32{16, horizontalInset, 16, horizontalInset},
		Scroll:                   s.NavScroll,
		OnToggle: func(id string, _ bool) {
			if strings.TrimSpace(s.Query) == "" {
				delete(b.AutoExpanded, id)
			}
		},
		OnSelect: func(id string) {
			routeTarget := s.browserRouteTarget()
			b.NavigationSelected = id
			defer func() {
				b.catalogTarget.Set(b.CatalogActiveTarget)
				b.navRevision.Update(func(n uint64) uint64 { return n + 1 })
			}()
			searchMode := strings.TrimSpace(s.Query) != ""
			switch {
			case slices.Contains(browserGroups, id):
				open := s.openBranchPtr(id, searchMode)
				wasAuto := !searchMode && b.AutoExpanded[id]
				if !searchMode {
					delete(b.AutoExpanded, id)
				}
				if id == routeTarget {
					*open = !*open
				} else {
					wantOpen := !*open
					if !searchMode && b.CatalogActiveTarget != "" && wasAuto && *open && s.Mode == "catalog" && s.Category != id {
						wantOpen = true
					}
					drawerOpen := b.navigation.Peek()
					s.browserNavigate(-1, id)
					*open = wantOpen
					if !searchMode {
						delete(b.AutoExpanded, id)
					}
					b.navigation.Set(drawerOpen)
				}
			case id == "catalog-overview":
				if routeTarget == "catalog-overview" {
					b.CatalogScroll.ScrollTo(0, 0)
					b.CatalogActiveTarget = ""
					b.navigation.Set(false)
					b.navRevealEpoch++
					s.syncNavigationTarget("catalog-overview", searchMode)
				} else {
					s.browserNavigate(-1, "")
				}
			case id == routeTarget:
				b.navigation.Set(false)
			default:
				if entry, ok := LookupCatalogID(id); ok {
					s.browserNavigate(entry.Index, "~")
				} else if modKey, ok := lookupBrowserModule(id); ok {
					s.browserNavigateModule(modKey)
				}
			}
		},
	}
}

func navigationBackground(tok *uitheme.Tokens) style.Color {
	switch tok.Mode {
	case uitheme.AppearanceBlack:
		return tok.Surface.Canvas
	case uitheme.AppearanceDark:
		return tok.Surface.Inset
	default:
		return tok.Surface.Subtle
	}
}
