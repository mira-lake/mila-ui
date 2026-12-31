package gallery

import (
	"net/url"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/surface"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

type browserState struct {
	navigation, info, original, dismissHelp                  *ui.Signal[bool]
	navRevision                                              *ui.Signal[uint64]
	catalogTarget                                            *ui.Signal[string]
	catalogViewport                                          ui.Element
	documentStageProbe                                       func(string, ui.Element)
	catalogMountProbe                                        func(string)
	catalogLayoutRevision                                    uint64
	OriginalSizeOpen, RestoreOriginalSizeFocus               bool
	DocumentSourceRef, DocumentSourceFile, DocumentSourceURL string
	CatalogBuilt, DetailBuilt                                bool
	detailBody                                               ui.Element
	detailRetained                                           bool
	detailRetainedCode                                       string
	Expanded                                                 map[string]*bool
	SearchExpanded                                           map[string]*bool
	AutoExpanded                                             map[string]bool
	SearchDisclosureQuery                                    string
	NavigationSelected                                       string
	CatalogActiveTarget                                      string
	navSyncTarget                                            string
	navSyncSearch                                            bool
	navSyncReady                                             bool
	navRevealEpoch                                           uint64
	CatalogScroll, InfoScroll                                *ui.ScrollState
	InfoOpen                                                 bool
	NavigationOpen                                           bool
	AppearanceDrawerOpen                                     bool
	AppearanceDrawerScroll                                   *ui.ScrollState
	Images                                                   map[string]ui.ImageSource
	ImageDark                                                bool
	History                                                  []string
	HistoryAt                                                int
	Navigate                                                 func(string, bool)
	Go                                                       func(int)
	Module, lastRenderedModule                               string
	Documents                                                map[string]*documentState
	ModuleDocuments                                          map[string]*documentState
	HasDocOverride                                           bool
	DocOverrideCode                                          string
	ModuleStageOnly, ModuleStageHidden                       bool
	deferringCode                                            bool
	deferredCode                                             []deferredCodeEntry
	copyEpoch                                                uint64
	captureExampleCode                                       func(string)
	navNodes                                                 []sidebar.SidebarNode
	navLocale, navQuery, navPinnedTarget                     string
	VisitedCatalogCards                                      map[string]bool
	InteractedCatalogCards                                   map[string]bool
	CatalogCardHandles                                       map[string]*catalogCardHandles
	CatalogRowHeights                                        map[catalogRowKey]float32
	catalogLastViewportH                                     float32
	catalogPlan                                              catalogLayoutPlan
	catalogPlanKey                                           catalogPlanCacheKey
	catalogTileScratch                                       []catalogTile
	CatalogMountedRows                                       []catalogMountedRow
	CatalogLayoutWidth                                       float32
	CatalogLayoutLocale                                      string
	CatalogLayoutQuery, CatalogLayoutCategory                string
	CatalogLayoutFont                                        string
	CatalogTitleOverflow                                     map[string]bool
	CatalogTitleLayout                                       catalogTitleLayout
	CatalogFilterReady                                       bool
	CatalogFilterQuery, CatalogFilterCategory                string
	CatalogFilter                                            catalogProjection
	catalogFilterLocale                                      string
	unscopedFilter                                           *catalogProjection
	LastFrameVisiblePreviews                                 int
	LastFrameHiddenPreviews                                  int

	focusDocumentPending bool
	componentsMenu       *ui.Signal[bool]
	homeScroll           *ui.ScrollState
	forAIDoc             *documentState
	forAIGuideQuery      *ui.Signal[string]
	forAIPromptTab       *ui.Signal[string]
	homeCodeEditor       *codeEditorDemo
	Palette              commandpalette.State
	paletteItems         []commandpalette.Item
	paletteLocale        string
	paletteMode          uitheme.AppearanceMode
	paletteHighContrast  bool
	paletteRoute         galleryRoute
	paletteQuery         string
	paletteScope         string
}

type catalogRowKey struct {
	subKey string
	row    int
}

type catalogPlanCacheKey struct {
	valid        bool
	layoutRev    uint64
	measurements uint64
	columns      int
	base         float32
}

type catalogMountedRow struct {
	key     catalogRowKey
	entries []CatalogEntry
}

// catalogCardHandles keeps geometry and preview focus under one card owner.
// Close releases both bindings with CatalogCardHandles.
type catalogCardHandles struct {
	card, preview ui.Element
}

type catalogTitleLayout struct {
	width        float32
	locale, font string
}

var browserModuleKeys = func() map[[2]string]string {
	keys := make(map[[2]string]string)
	for group, modules := range navigationModules {
		for _, module := range modules {
			keys[[2]string{group, module}] = group + "/" + module
		}
	}
	return keys
}()

const (
	browserToolbarHeight float32 = 56
	browserNarrowWidth   float32 = 900
	catalogPreviewInset  float32 = 16
)

func browserModuleKey(group, module string) string {
	if key, ok := browserModuleKeys[[2]string{group, module}]; ok {
		return key
	}
	return group + "/" + module
}

// Startup navigation and example export can run before a window is bound.
func (b *browserState) init() {
	if b.CatalogScroll != nil {
		return
	}
	b.CatalogScroll = ui.NewScrollState()
	b.InfoScroll = ui.NewScrollState()
	b.AppearanceDrawerScroll = ui.NewScrollState()
	b.homeScroll = ui.NewScrollState()
	b.forAIDoc = newDocumentState()

	b.Palette = *commandpalette.NewState()
	b.navigation = ui.NewSignal(b.NavigationOpen)
	b.info = ui.NewSignal(b.InfoOpen)
	b.original = ui.NewSignal(b.OriginalSizeOpen)
	b.dismissHelp = ui.NewSignal(false)
	b.componentsMenu = ui.NewSignal(false)
	b.forAIGuideQuery = ui.NewSignal("")
	b.forAIPromptTab = ui.NewSignal("new-ui")
	b.navRevision = ui.NewSignal(uint64(0))
	b.catalogTarget = ui.NewSignal("")
}

func (s *State) publishBrowserRoute() {
	b := &s.Browser
	s.syncNavigationForRoute()
	b.info.Set(false)
	b.navigation.Set(false)
	s.routeChanged()
	b.original.Set(false)
	b.catalogTarget.Set(b.CatalogActiveTarget)
	b.navRevision.Update(func(n uint64) uint64 { return n + 1 })
}

func (s *State) leaveCurrentView() {
	s.Browser.init()
	s.Recorders.stopMicrophones()
	s.closeImageViewers()
	if s.Browser.Palette.Open != nil && s.Browser.Palette.Open.Peek() {
		s.Browser.Palette.Open.Set(false)
	}
	if s.Browser.AppearanceDrawerOpen {
		s.Browser.AppearanceDrawerOpen = false
		s.drawerChanged()
	}
	s.Browser.copyEpoch++
	s.Browser.OriginalSizeOpen = false
	s.Browser.RestoreOriginalSizeFocus = false
	s.Browser.componentsMenu.Set(false)
}

// BrowserLocation returns the canonical fragment route for the current view.
func (s *State) BrowserLocation() string {
	switch s.Mode {
	case "home":
		return "#"
	case "ai":
		return "#ai"
	}
	v := url.Values{}
	if s.Query != "" {
		v.Set("q", s.Query)
	}
	if s.Category != "" && s.Category != "全部分类" && s.Category != "全部组件" {
		v.Set("group", s.Category)
	}
	path := "components"
	if s.Mode == "module" && s.Browser.Module != "" {
		path += "/module/" + browserModuleSlug(s.Browser.Module)
	} else if s.Mode == "" {
		path += "/" + catalogEntry(s.Code).Code
	}
	if len(v) > 0 {
		path += "?" + v.Encode()
	}
	return "#" + path
}

// RestoreBrowserLocation opens an explicit location and reveals its destination.
func (s *State) RestoreBrowserLocation(fragment string) {
	u, err := url.Parse(strings.TrimPrefix(fragment, "#"))
	if err != nil {
		return
	}
	switch u.Path {
	case "", "home":
		s.leaveCurrentView()
		s.Mode = "home"
		s.Query, s.Category = "", ""
		s.Browser.CatalogActiveTarget = ""
		s.publishBrowserRoute()
		return
	case "ai":
		s.leaveCurrentView()
		s.Mode = "ai"
		s.Query, s.Category = "", ""
		s.Browser.CatalogActiveTarget = ""
		s.publishBrowserRoute()
		return
	}
	code := ""
	modTarget := ""
	if n, found := strings.CutPrefix(u.Path, "components/"); found {
		// The former approval module contained only the command review.
		if strings.EqualFold(n, "module/request-review") {
			n = "Approval-01"
		}
		if strings.EqualFold(n, "Todo-01") {
			n = "StatusEntry-01"
		}
		if m, isMod := strings.CutPrefix(n, "module/"); isMod {
			modKey, ok := lookupBrowserModule(m)
			if !ok {
				return
			}
			modTarget = modKey
		} else {
			entry, ok := LookupCatalogCode(n)
			if !ok {
				return
			}
			code = entry.Code
		}
	} else if u.Path != "components" {
		return
	}
	s.leaveCurrentView()
	s.Mode = "catalog"
	s.Browser.CatalogActiveTarget = ""
	if modTarget != "" {
		if s.Browser.Module != modTarget {
			s.Browser.InfoScroll.ScrollTo(0, 0)
		}
		s.Mode = "module"
		s.Browser.Module = modTarget
	} else if code != "" {
		if code != s.activeCode() {
			s.Browser.InfoScroll.ScrollTo(0, 0)
		}
		s.Mode = ""
		s.Code = code
	}
	params := u.Query()
	s.Query = params.Get("q")
	s.Category = ""
	groupParam := params.Get("group")
	for _, group := range append(append([]string(nil), browserGroups...), catalogCategories...) {
		if groupParam == group {
			s.Category = group
		}
	}
	for _, p := range catalogPartitions {
		if groupParam == p.name {
			s.Category = p.name
		}
	}
	s.Browser.navRevealEpoch++
	s.publishBrowserRoute()
}

// ConfigureBrowserNavigation connects only the showcase route to the platform.
func (s *State) ConfigureBrowserNavigation(navigate func(string, bool), goHistory func(int)) {
	s.Browser.Navigate = navigate
	s.Browser.Go = goHistory
	if goHistory != nil {
		s.Browser.History = nil
		s.Browser.HistoryAt = 0
	}
}

func (s *State) browserModuleOpen(group, module string) *bool {
	key := browserModuleKey(group, module)
	if s.Browser.Expanded == nil {
		s.Browser.Expanded = make(map[string]*bool)
	}
	if s.Browser.Expanded[key] == nil {
		// Overview modules start closed. Explicit detail views reveal their form,
		// including native -code launches.
		entry := catalogEntry(s.Code)
		open := s.Mode == "" && group == navigationGroup(entry) && module == entry.NavigationModule
		s.Browser.Expanded[key] = &open
		if open {
			s.markAutoExpanded(key)
		}
	}
	return s.Browser.Expanded[key]
}

func (s *State) browserGroupOpen(group string) *bool {
	if s.Browser.Expanded == nil {
		s.Browser.Expanded = make(map[string]*bool)
	}
	if s.Browser.Expanded[group] == nil {
		open := group == browserGroup(s.Code)
		switch s.Mode {
		case "catalog":
			open = group == browserGroups[0]
		case "module":
			activeGroup, _ := splitBrowserModuleKey(s.Browser.Module)
			open = group == activeGroup
		}
		s.Browser.Expanded[group] = &open
		if open {
			s.markAutoExpanded(group)
		}
	}
	return s.Browser.Expanded[group]
}

func (s *State) navigateHome() {
	s.Browser.init()
	if s.Mode == "home" {
		s.Browser.componentsMenu.Set(false)
		s.Browser.navigation.Set(false)
		s.Browser.homeScroll.ScrollTo(0, 0)
		return
	}
	s.leaveCurrentView()
	s.browserRemember(true)
	s.Mode = "home"
	s.Query, s.Category = "", ""
	s.Browser.CatalogActiveTarget = ""
	s.Browser.homeScroll.ScrollTo(0, 0)
	s.publishBrowserRoute()
	s.browserRemember(false)
}

func (s *State) navigateForAI() {
	s.Browser.init()
	if s.Mode == "ai" {
		s.Browser.componentsMenu.Set(false)
		s.Browser.navigation.Set(false)
		if s.Browser.forAIDoc != nil {
			s.Browser.forAIDoc.Scroll.ScrollTo(0, 0)
		}
		return
	}
	s.leaveCurrentView()
	s.browserRemember(true)
	s.Mode = "ai"
	s.Query, s.Category = "", ""
	s.Browser.CatalogActiveTarget = ""
	if s.Browser.forAIDoc != nil {
		s.Browser.forAIDoc.Scroll.ScrollTo(0, 0)
	}
	s.publishBrowserRoute()
	s.browserRemember(false)
}

func (s *State) openChannel(id string) {
	switch id {
	case "home":
		s.navigateHome()
	case "catalog":
		s.Browser.componentsMenu.Set(false)
		s.browserNavigate("", "~")
	case "design":
		s.Browser.componentsMenu.Set(false)
		s.browserNavigateModule(browserModuleKey("视觉与动效", "设计基础"))
	case "ai":
		s.navigateForAI()
	}
}

func browserRouteIsComponents(mode string) bool {
	return mode == "catalog" || mode == "module" || mode == ""
}

func browserIsDesignFoundations(r galleryRoute) bool {
	if r.mode == "module" {
		return r.module == browserModuleKey("视觉与动效", "设计基础")
	}
	if r.mode == "" {
		e, ok := LookupCatalogCode(r.code)
		return ok && e.NavigationModule == "设计基础"
	}
	return false
}

func (s *State) browserNavigate(code, group string) {
	s.navigateBrowser(code, group, false)
}

func (s *State) browserNavigateReference(target CatalogEntry) {
	entries, _ := s.cachedCatalogProjection().groupSubsections(navigationGroup(target))
	excluded := !catalogEntriesContain(entries, target.Code)
	s.navigateBrowser(target.Code, "~", excluded)
}

func (s *State) navigateBrowser(code, group string, clearFilters bool) {
	s.leaveCurrentView()
	s.browserRemember(true)
	// Journal the origin before revealing a destination outside its filters.
	if clearFilters {
		s.Query, s.Category = "", ""
	}
	s.Mode = "catalog"
	s.Browser.CatalogActiveTarget = ""
	if code != "" {
		canonical := catalogEntry(code).Code
		if canonical != s.activeCode() {
			s.Browser.InfoScroll.ScrollTo(0, 0)
		}
		s.Code = canonical
		s.Mode = ""
		s.Browser.dismissHelp.Set(true)
	}
	if group != "~" {
		s.Category = group
		s.Browser.CatalogScroll.ScrollTo(0, 0)
	}
	s.Browser.navRevealEpoch++
	s.publishBrowserRoute()
	s.browserRemember(false)
}

func (s *State) showAllVariants(key string)       { s.navigateModule(key, true) }
func (s *State) browserNavigateModule(key string) { s.navigateModule(key, false) }
func (s *State) navigateModule(modKey string, clearQuery bool) {
	if len(browserModuleEntries(modKey)) == 0 {
		return
	}
	s.leaveCurrentView()
	s.browserRemember(true)
	if s.Mode != "module" || s.Browser.Module != modKey {
		s.Browser.InfoScroll.ScrollTo(0, 0)
	}
	s.Browser.Module = modKey
	s.Mode = "module"
	s.Browser.dismissHelp.Set(true)
	if clearQuery || !s.browserQueryIncludesTarget(modKey) {
		s.Query = ""
	}
	s.Browser.CatalogActiveTarget = ""
	s.Browser.navRevealEpoch++
	s.publishBrowserRoute()
	s.browserRemember(false)
}

func (s *State) browserRemember(replace bool) {
	b := &s.Browser
	loc := s.BrowserLocation()
	// A platform-owned history is the navigation authority. Keeping an unused
	// second journal here retains every visited query for the window lifetime.
	if b.Go != nil {
		if b.Navigate != nil {
			b.Navigate(loc, replace)
		}
		return
	}
	if len(b.History) == 0 {
		b.History = []string{loc}
		b.HistoryAt = 0
	} else if replace {
		b.History[b.HistoryAt] = loc
	} else if b.History[b.HistoryAt] != loc {
		clear(b.History[b.HistoryAt+1:])
		b.History = append(b.History[:b.HistoryAt+1], loc)
		b.HistoryAt++
	}
	if b.Navigate != nil {
		b.Navigate(loc, replace)
	}
}

// BrowserBack and BrowserForward use the platform's history when connected.
func (s *State) BrowserBack()    { s.browserGo(-1) }
func (s *State) BrowserForward() { s.browserGo(1) }
func (s *State) browserGo(delta int) {
	b := &s.Browser
	if b.Go != nil {
		b.Go(delta)
		return
	}
	i := b.HistoryAt + delta
	if i < 0 || i >= len(b.History) {
		return
	}
	b.HistoryAt = i
	s.RestoreBrowserLocation(b.History[i])
}

func (s *State) browserView() {
	b, w := &s.Browser, s.window
	b.init()
	if s.Category == "全部分类" {
		s.Category = ""
		w.ctx.Post(func() {
			if s.window == w && !s.closed && w.category.Peek() == "全部分类" {
				s.routeChanged()
			}
		})
	}
	if b.Go == nil && len(b.History) == 0 {
		b.History = []string{s.BrowserLocation()}
	}
	ui.Watch(b.navigation.Get, func(v, _ bool) { b.NavigationOpen = v })
	ui.Watch(b.info.Get, func(v, _ bool) { b.InfoOpen = v })
	// Restoring a route writes the model first. A different value from
	// the native editor must update the route just once.
	ui.Watch(w.query.Get, func(query, _ string) {
		if !s.closed && s.window == w && query != s.Query {
			s.searchCatalog(query)
		}
	})
	s.browserShell()
}

const (
	navigationWidth float32 = 264
	contentsWidth   float32 = 216
)

// Each surface has a separate lifetime. The catalog retains edited cards,
// and the detail may stay hidden while a native editor or operation needs it.
func (s *State) browserShell() {
	w, b := s.window, &s.Browser
	size := w.ctx.Size()
	narrow := ui.NewMemo(func() bool { return size.Get().Width < browserNarrowWidth })
	wide := ui.NewMemo(func() bool { return size.Get().Width >= 1200 })
	ui.Watch(narrow.Get, func(v, _ bool) {
		if !v {
			b.navigation.Set(false)
		}
	})
	ui.Watch(wide.Get, func(v, _ bool) {
		if v {
			b.info.Set(false)
		}
	})
	tok := uitheme.TokensOf()
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(func() style.Color { return tok.Get().Surface.Canvas })).Children(func() {
		s.browserToolbar()
		ui.Row().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Align(style.Stretch)).Children(func() {
			ui.Show(narrow, func() {
				surface.Surface(b.navigation, surface.Options{Label: browserLabel("shellDirectory"), Drawer: true}, func() {
					surface.PanelHeader(surface.PanelHeaderOptions{Title: browserLabel("shellDirectory"), Narrow: true, OnClose: setFlag(b.navigation, false)})
				}, func() {
					s.browserDrawerChannels()
					s.browserSearch()
					s.browserSidebar(0).Style(style.Width(style.Fill), style.Height(func() float32 { return max(120, size.Get().Height-44-40-96-uitheme.SpaceControl) }))
				}, nil, nil)
			}, func() {
				hideSidebar := func() bool {
					return b.original.Get() || !browserRouteIsComponents(w.route.Get().mode)
				}
				ui.Column().Key("component-sidebar-rail").Hidden(hideSidebar).Style(
					style.Width(navigationWidth), style.Height(style.Fill), style.NoShrink(true),
					style.Background(uitheme.Color(navigationBackground)),
					style.BorderWidth(0, 1, 0, 0), paintutil.BorderHairline(tok),
				).Children(func() {
					ui.Column().Style(style.Width(style.Fill), style.Padding(12, 12, 8, 12), style.BorderWidth(0, 0, 1, 0), paintutil.BorderHairline(tok)).Children(func() {
						s.browserSearch()
					})
					s.browserSidebar(12).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0))
				})
			})
			ui.Show(func() bool { return w.route.Get().mode == "home" }, s.homeSurface)
			ui.Show(func() bool { return w.route.Get().mode == "ai" }, s.forAISurface)
			ui.Show(func() bool { return w.route.Get().mode == "catalog" || b.CatalogBuilt }, func() {
				b.CatalogBuilt = true
				s.catalogSurface()
			})
			// The same editor backs both presentations. Release its old
			// owner before mounting the other, in either direction.
			ui.Show(b.original, s.browserOriginalSize, s.browserDetailSurface)
			ui.DynamicOn(func() string {
				r := *w.route.Get()
				if r.mode == "module" {
					return r.module
				}
				return ""
			}, func(key string) {
				if key == "" {
					return
				}
				b.lastRenderedModule = key
				sections := s.moduleSections(key)
				d := s.moduleDocumentState(key)
				var viewport ui.Element
				ui.OnCleanup(func() {
					if d.viewport != viewport {
						return
					}
					if !s.closed && s.Mode != "showcase" {
						for _, e := range browserModuleEntries(key) {
							s.pauseModulePlayback(e, w.ctx.Now())
						}
					}
					if b.lastRenderedModule == key {
						b.lastRenderedModule = ""
					}
				})
				outline := moduleOutline(sections)
				s.documentSurface(outline, true, func(width ui.Reader[float32]) {
					s.moduleToolbar(width, len(outline) > 1)
					s.browserModuleDocument(key, width, sections)
					viewport = d.viewport
				})
			})
		})
		s.browserAppearanceDrawer(size.Peek().Width)
		s.browserPalette()
	})
}

func (s *State) documentSurface(outline []documentOutlineItem, module bool, body func(ui.Reader[float32])) {
	w, b := s.window, &s.Browser
	size := w.ctx.Size()
	mode, key := "", "browser-detail"
	if module {
		mode, key = "module", "browser-module"
	}
	hidden := func() bool { return w.route.Get().mode != mode }
	wide := func() bool { return size.Get().Width >= 1200 }
	available := ui.NewMemo(func() float32 {
		width := size.Get().Width
		if width >= browserNarrowWidth {
			width -= navigationWidth
		}
		if len(outline) > 1 && wide() {
			width -= contentsWidth
		}
		return max(0, width)
	})
	d := s.activeContentsState()
	measure := catalogEntry(s.Code).Measure
	content := ui.NewMemo(func() float32 {
		if module {
			_, width, _ := browserModuleLayout(available.Get())
			return width
		}
		_, width, _ := browserDocumentLayout(available.Get(), measure)
		return width
	})
	d.contentWidth = content
	ui.OnCleanup(func() {
		if d.contentWidth == content {
			d.contentWidth = nil
		}
	})
	s.bindHeadingLabels(d, *w.route.Peek())
	// History can mount a fresh editor behind the open palette. Keep its
	// initial focus request from displacing the modal's search field.
	ui.Column().Key(key).Hidden(hidden).IgnoreInput(b.Palette.Open).Style(style.Width(available.Get), style.MinWidth(0), style.MinHeight(0)).Children(func() { body(available) })
	if len(outline) < 2 {
		return
	}
	tok := uitheme.TokensOf()
	contents := func() { s.browserContents(d, outline) }
	if !module && catalogEntry(s.Code).key == "tool-call" {
		entry := catalogEntry(s.Code)
		route := s.toolCall.overviewRoute()
		contents = func() {
			ui.DynamicOn(route.Get, func(string) {
				s.browserContents(d, documentOutline(entry.sections(s), nil, false))
			})
		}
	}
	ui.Show(func() bool { return !hidden() }, func() {
		ui.Show(wide, func() {
			ui.ScrollView().Key(key+"-info").TrackScroll(b.InfoScroll).Style(style.Width(contentsWidth), style.Height(style.Fill), style.Padding(32, 16), style.Gap(2)).Children(func() {
				ui.Text(browserLabel("shellContents")).Style(paintutil.Caption(tok), style.FontWeight(600), style.Margin(0, 0, 10, 12))
				contents()
			})
		}, func() {
			surface.Surface(b.info, surface.Options{Label: browserLabel("shellContents"), Drawer: true}, func() {
				ui.DynamicOn(func() bool { return size.Get().Width < browserNarrowWidth }, func(narrow bool) {
					surface.PanelHeader(surface.PanelHeaderOptions{Title: browserLabel("shellContents"), Narrow: narrow, OnClose: setFlag(b.info, false)})
				})
			}, contents, nil, b.InfoScroll)
		})
	})
}
