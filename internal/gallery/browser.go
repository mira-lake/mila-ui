package gallery

import (
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/surface"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

type browserState struct {
	OriginalSizeOpen, RestoreOriginalSizeFocus               bool
	DocumentSourceRef, DocumentSourceFile, DocumentSourceURL string
	CatalogBuilt, DetailBuilt                                bool
	detailBody                                               ui.Handle
	detailRetained                                           bool
	detailRetainedPage                                       int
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
	CatalogScroll, InfoScroll                                ui.ScrollState
	InfoOpen                                                 bool
	NavigationOpen                                           bool
	AppearanceDrawerOpen                                     bool
	AppearanceDrawerScroll                                   ui.ScrollState
	PreviewCount                                             int
	Images                                                   map[int]ui.ImageSource
	ImageDark                                                bool
	History                                                  []string
	HistoryAt                                                int
	Navigate                                                 func(string, bool)
	Go                                                       func(int)
	Module, lastRenderedModule                               string
	Documents                                                map[int]*documentState
	ModuleDocuments                                          map[string]*documentState
	HasDocOverride                                           bool
	DocOverridePage                                          int
	ModuleStageOnly, ModuleStageHidden                       bool
	CatalogPreviewHidden                                     bool
	deferringCode                                            bool
	deferredCode                                             []deferredCodeEntry
	copyEpoch                                                uint64
	captureExampleCode                                       func(string)
	navNodes                                                 []sidebar.SidebarNode
	navLocale, navQuery, navPinnedTarget                     string
	VisitedCatalogCards                                      map[int]bool
	InteractedCatalogCards                                   map[int]bool
	CatalogCardHandles                                       map[int]*catalogCardHandles
	CatalogRowHeights                                        map[catalogRowKey]float32
	catalogFilterBar                                         ui.Handle
	catalogFilterHeight                                      float32
	catalogLastViewportH                                     float32
	catalogPlan                                              catalogLayoutPlan
	CatalogMountedRows                                       []catalogMountedRow
	CatalogLayoutColumns                                     int
	CatalogLayoutWidth                                       float32
	CatalogLayoutLocale                                      string
	CatalogLayoutQuery, CatalogLayoutCategory                string
	CatalogLayoutFont                                        string
	CatalogTitleOverflow                                     map[int]bool
	CatalogTitleLayout                                       catalogTitleLayout
	CatalogFilterReady                                       bool
	CatalogFilterQuery, CatalogFilterCategory                string
	CatalogFilter                                            catalogProjection
	catalogFilterLocale                                      string
	unscopedFilter                                           *catalogProjection
	LastFrameVisiblePreviews                                 int
	LastFrameHiddenPreviews                                  int
	searchHelpDismissed                                      bool
	focusDocumentPending                                     bool
	Palette                                                  commandpalette.State
	paletteMounted                                           bool
	paletteItems                                             []commandpalette.Item
	paletteLocale                                            string
	paletteMode                                              uitheme.AppearanceMode
	paletteHighContrast                                      bool
	paletteOpenFn                                            func()
}

type catalogRowKey struct {
	subKey string
	row    int
}

type catalogMountedRow struct {
	key     catalogRowKey
	entries []CatalogEntry
}

// catalogCardHandles keeps geometry and preview focus under one card owner.
// Close releases both bindings with CatalogCardHandles.
type catalogCardHandles struct {
	card, preview ui.Handle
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

var browserLanguageOptions = []string{"简体中文", "English"}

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

func (s *State) leaveCurrentView() {
	s.Recorders.stopMicrophones()
	s.closeImageViewers()
	if s.workbench != nil {
		s.workbench.Leave()
	}
	s.Browser.copyEpoch++
	s.Browser.OriginalSizeOpen = false
	s.Browser.RestoreOriginalSizeFocus = false
}

// BrowserLocation is a stable fragment; page indices retain their CLI meaning.
func (s *State) BrowserLocation() string {
	if s.Mode == "showcase" {
		return "#" + workbenchShowcasePath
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
		path += "/" + catalogEntry(s.Page).Code
	}
	if len(v) > 0 {
		path += "?" + v.Encode()
	}
	return "#" + path
}

// RestoreBrowserLocation opens an explicit location and reveals its destination.
func (s *State) RestoreBrowserLocation(fragment string) {
	s.restoreBrowserLocation(fragment, false)
}

// RestoreBrowserHistory restores a visited route and synchronizes sidebar positioning.
func (s *State) RestoreBrowserHistory(fragment string) {
	s.restoreBrowserLocation(fragment, true)
}

func (s *State) restoreBrowserLocation(fragment string, fromHistory bool) {
	u, err := url.Parse(strings.TrimPrefix(fragment, "#"))
	if err != nil {
		return
	}
	if u.Path == workbenchShowcasePath {
		if !fromHistory {
			s.workbenchReturnLoc = ""
		} else if s.Mode != "showcase" {
			s.workbenchReturnLoc = s.BrowserLocation()
		}
		s.leaveCurrentView()
		s.Mode = "showcase"
		s.Browser.InfoOpen = false
		s.Browser.NavigationOpen = false
		s.Browser.AppearanceDrawerOpen = false
		s.Browser.Palette.Open = false
		return
	}
	page := -1
	modTarget := ""
	if n, found := strings.CutPrefix(u.Path, "components/"); found {
		if m, isMod := strings.CutPrefix(n, "module/"); isMod {
			modKey, ok := lookupBrowserModule(m)
			if !ok {
				return
			}
			modTarget = modKey
		} else {
			entry, ok := catalogLocator(n)
			if !ok {
				return
			}
			page = entry.Index
		}
	} else if u.Path != "" && u.Path != "components" {
		return
	}
	s.leaveCurrentView()
	s.workbenchReturnLoc = ""
	s.Mode = "catalog"
	s.Browser.CatalogActiveTarget = ""
	if modTarget != "" {
		if s.Browser.Module != modTarget {
			s.Browser.InfoScroll.Y = 0
		}
		s.Mode = "module"
		s.Browser.Module = modTarget
	} else if page >= 0 {
		if page != s.Page {
			s.Browser.InfoScroll.Y = 0
		}
		s.Mode = ""
		s.Page = page
	}
	s.Query = u.Query().Get("q")
	s.Category = ""
	for _, group := range append(append([]string(nil), browserGroups...), catalogCategories...) {
		if u.Query().Get("group") == group {
			s.Category = group
		}
	}
	s.Browser.navRevealEpoch++
	s.syncNavigationForRoute()
	s.Browser.InfoOpen = false
	s.Browser.NavigationOpen = false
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
		// including native -page launches.
		entry := catalogEntry(s.Page)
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
		open := group == browserGroup(s.Page)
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

func (s *State) browserNavigate(page int, group string) {
	s.navigateBrowser(page, group, false)
}

func (s *State) browserNavigateReference(target CatalogEntry) {
	entries, _ := s.cachedCatalogProjection().groupSubsections(navigationGroup(target))
	excluded := !slices.ContainsFunc(entries, func(e CatalogEntry) bool { return e.Index == target.Index })
	s.navigateBrowser(target.Index, "~", excluded)
}

func (s *State) navigateBrowser(page int, group string, clearFilters bool) {
	s.leaveCurrentView()
	s.browserRemember(true)
	// Journal the origin before revealing a destination outside its filters.
	if clearFilters {
		s.Query, s.Category = "", ""
	}
	s.Mode = "catalog"
	s.Browser.CatalogActiveTarget = ""
	if page >= 0 {
		if page != s.Page {
			s.Browser.InfoScroll.Y = 0
		}
		s.Page = page
		s.Mode = ""
		s.Browser.searchHelpDismissed = true
	}
	if group != "~" {
		s.Category = group
		s.Browser.CatalogScroll.Y = 0
	}
	s.Browser.navRevealEpoch++
	s.syncNavigationForRoute()
	s.Browser.InfoOpen = false
	s.Browser.NavigationOpen = false
	s.browserRemember(false)
}

func (s *State) browserNavigateModule(modKey string) {
	if len(browserModuleEntries(modKey)) == 0 {
		return
	}
	s.leaveCurrentView()
	s.browserRemember(true)
	if s.Mode != "module" || s.Browser.Module != modKey {
		s.Browser.InfoScroll.Y = 0
	}
	s.Browser.Module = modKey
	s.Mode = "module"
	s.Browser.searchHelpDismissed = true
	if !s.browserQueryIncludesTarget(modKey) {
		s.Query = ""
	}
	s.Browser.CatalogActiveTarget = ""
	s.Browser.navRevealEpoch++
	s.syncNavigationForRoute()
	s.Browser.InfoOpen = false
	s.Browser.NavigationOpen = false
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
	s.RestoreBrowserHistory(b.History[i])
	if s.Mode == "showcase" && i > 0 && b.History[i-1] != "#"+workbenchShowcasePath {
		s.workbenchReturnLoc = b.History[i-1]
	}
}

func (s *State) browserView(c *ui.Context) {
	if s.Browser.OriginalSizeOpen && s.Mode == "" {
		switch catalogEntry(s.Page).ID {
		case composerAttachmentsID:
			s.composerOriginalSize(c)
			return
		case composerConversationID:
			s.composerConversationOriginalSize(c)
			return
		case shellLayoutID:
			s.shellLayoutOriginalSize(c, shellPlatformWindows)
			return
		case shellLayoutMacID:
			s.shellLayoutOriginalSize(c, shellPlatformMac)
			return
		case shellLayoutWebID:
			s.shellLayoutOriginalSize(c, shellPlatformWeb)
			return
		case quotaPoolWorkbenchID:
			s.quotaPoolWorkbenchOriginalSize(c)
			return
		}
	}
	w, h := c.Size()
	// Anchor navigation to the far left and contents to the far right so the
	// center viewport breathes across desktop and ultrawide screens.
	const navigationWidth = 264
	const contentsWidth = 216
	narrow := w < browserNarrowWidth
	wide := w >= 1200
	b := &s.Browser
	// Hidden preserves native editor state but still runs Children. Delay an
	// unseen surface; retain a hidden detail only when its page owns native
	// editable state that the user has interacted with.
	b.CatalogBuilt = b.CatalogBuilt || s.Mode == "catalog"
	detailEntry := catalogEntry(s.Page)
	if b.detailRetained && b.detailRetainedPage != s.Page {
		b.detailRetained = false
	}
	if b.DetailBuilt && moduleRetainsNativeState(detailEntry) && b.detailBody.FocusWithin(c) {
		b.detailRetained = true
		b.detailRetainedPage = s.Page
	}
	if s.Mode == "" {
		b.DetailBuilt = true
	} else {
		retainDetail := b.DetailBuilt && (s.detailRetainsInFlight(detailEntry) ||
			(moduleRetainsNativeState(detailEntry) && b.detailRetained && b.detailRetainedPage == s.Page))
		if b.DetailBuilt && !retainDetail {
			s.pauseDetailPlayback(detailEntry, c.Now())
		}
		b.DetailBuilt = retainDetail
		if !retainDetail {
			b.detailRetained = false
		}
	}
	if b.lastRenderedModule != "" && (s.Mode != "module" || b.lastRenderedModule != b.Module) {
		for _, entry := range browserModuleEntries(b.lastRenderedModule) {
			s.pauseModulePlayback(entry, c.Now())
		}
		b.lastRenderedModule = ""
	}
	if s.Mode == "module" {
		b.lastRenderedModule = b.Module
	}
	var docDetail documentDetail
	var docReading []documentReadingSection
	var docIsReading bool
	var docOutline, outline []documentOutlineItem
	var modSections []moduleOverviewSection
	if s.Mode == "" || b.DetailBuilt {
		docDetail, docReading, docIsReading = s.activeDocumentContent()
		docOutline = documentOutline(docDetail, docReading, docIsReading)
	}
	if s.Mode == "module" {
		modSections = s.moduleSections(b.Module)
		outline = moduleOutline(modSections)
	} else {
		outline = docOutline
	}
	hasContents := (s.Mode == "" || s.Mode == "module") && len(outline) > 1
	if s.Category == "全部分类" {
		s.Category = ""
	}
	toolbarHeight := browserToolbarHeight
	toolbarPad, toolbarGap := float32(24), float32(12)
	if narrow {
		toolbarPad, toolbarGap = 8, 3
	} else if w < 1080 {
		toolbarPad, toolbarGap = 16, 8
	}
	if !narrow {
		b.NavigationOpen = false
	}
	if wide || !hasContents {
		b.InfoOpen = false
	}
	if b.Go == nil && len(b.History) == 0 {
		b.History = []string{s.BrowserLocation()}
	}
	tok := uitheme.TokensOf(c)
	ui.Column(c).Fill().Background(tok.Surface.Canvas).Children(func() {
		ui.Column(c).FillWidth().Height(toolbarHeight).Justify(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
			ui.Row(c).FillWidth().Height(36).Padding(0, toolbarPad).Gap(toolbarGap).AlignItems(ui.Center).Children(func() {
				zoomActive := math.Abs(float64(c.Zoom()-1)) > 0.001
				if w >= 350 && !(w < 380 && zoomActive) {
					wordmark := ui.Text(c, "mila-ui").FontSize(18).FontWeight(600).TextColor(tok.Brand.Primary).SingleLine().Shrink(0)
					if narrow {
						wordmark.FontSize(16)
					}
				}
				if narrow {
					c.Key("browser-home")
					button.IconButton(c, galleryText(c.Locale(), "shellDirectory"), icons.Menu(), button.Style{Variant: button.Quiet, Size: button.Small}).OnClick(func() { b.NavigationOpen = true })
				} else {
					action(c, "browser-home", galleryText(c.Locale(), "shellLibrary"), button.Style{Variant: button.Quiet}, func() { s.browserNavigate(-1, "~") })
					c.Key("browser-workbench")
					if w < 1080 {
						button.IconButton(c, galleryText(c.Locale(), "shellWorkbench"), icons.Layers(), button.Style{Variant: button.Neutral, Size: button.Small}).
							Shrink(0).Tooltip(galleryText(c.Locale(), "shellWorkbenchTooltip")).OnClick(s.openWorkbenchShowcase)
					} else {
						button.Button(c, galleryText(c.Locale(), "shellWorkbench"), button.Options{
							Icon:  icons.Layers(),
							Style: button.Style{Variant: button.Neutral, Size: button.Small},
						}).Shrink(0).Tooltip(galleryText(c.Locale(), "shellWorkbenchTooltip")).OnClick(s.openWorkbenchShowcase)
					}
				}
				if !narrow {
					searchMin := float32(328)
					if w < 1080 {
						searchMin = 240
					}
					s.browserSearch(c).MinWidth(searchMin).Shrink(1)
				}
				ui.Box(c).Grow(1)
				if !narrow && w >= 1020 && s.PreviewVersion != "" {
					ui.Text(c, strings.Replace(s.PreviewVersion, "build-", "build ", 1)).FontSize(12).TextColor(tok.Text.Tertiary).SingleLine().Shrink(0)
				}
				s.zoomIndicatorBadge(c)
				s.appearanceSettingsButton(c)
				if w >= 296 {
					c.Key("gallery-language")
					language := "简体中文"
					if strings.HasPrefix(c.Locale(), "en") {
						language = "English"
					}
					languagePicker := ui.Select(c, &language, browserLanguageOptions).
						Width(96).MinWidth(0).Height(28).Padding(0, 10).Gap(4).Shrink(0)
					if narrow {
						languagePicker.Width(80).Padding(0, 3).Gap(2)
						if language == "English" {
							languagePicker.Width(73)
						}
					}
					languagePicker.
						Label(galleryText(c.Locale(), "shellLanguage")).Disabled(s.setLocale == nil).OnChange(func() {
						tag := "zh-Hans"
						if language == "English" {
							tag = "en"
						}
						if s.setLocale != nil {
							s.setLocale(tag)
						}
					})
				}
				s.appearanceSegments(c, w)
			})
		})
		ui.Row(c).FillWidth().Height(max(float32(0), h-toolbarHeight)).AlignItems(ui.Stretch).Children(func() {
			if !narrow {
				s.browserSidebar(c, 12).Width(navigationWidth).HeightPercent(100).BorderWidth(0, 1, 0, 0).BorderColor(tok.Border.Hairline)
			}
			available := w
			if !narrow {
				available -= navigationWidth
			}
			if hasContents && wide {
				available -= contentsWidth
			}
			ui.Column(c).Width(available).MinWidth(0).MinHeight(0).Children(func() {
				if s.Mode == "catalog" {
					s.browserCatalogToolbar(c, available)
				}
				catOuter, catContent, catPad := browserCatalogLayout(available)
				c.Key("browser-catalog")
				catalogScroll := ui.Scroll(c).Hidden(s.Mode != "catalog").FillWidth().Grow(1).MinHeight(0).AlignItems(ui.Center)
				if s.Mode == "catalog" {
					catalogScroll.TrackScroll(&b.CatalogScroll)
				}
				catalogScroll.Children(func() {
					ui.Column(c).Width(catOuter).Padding(catalogScrollTopPad, catPad, 48, catPad).Gap(24).Children(func() {
						if b.CatalogBuilt {
							s.browserCatalog(c, catContent, max(float32(0), h-toolbarHeight))
						}
					})
				})
				c.Key("browser-detail")
				ui.Column(c).Hidden(s.Mode != "").FillWidth().Grow(1).MinHeight(0).Children(func() {
					if !b.DetailBuilt {
						return
					}
					entry := catalogEntry(s.Page)
					siblings, siblingIdx := siblingModuleEntries(entry)
					detailOuter, _, detailPad := browserDocumentLayout(available, entry.Measure)
					ui.Row(c).Width(detailOuter).MinHeight(44).Shrink(0).AlignSelf(ui.Center).Padding(8, detailPad, 2, detailPad).Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
						c.Key("browser-return")
						button.Button(c, galleryText(c.Locale(), "shellBack"), button.Options{Icon: icons.ArrowLeft(), Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Margin(0, 0, 0, -8).Padding(0, 8).OnClick(func() { s.browserNavigate(-1, "~") })
						if len(siblings) > 1 {
							modKey := browserModuleKey(navigationGroup(entry), entry.NavigationModule)
							c.Key("browser-module-all")
							button.Button(c, galleryText(c.Locale(), "moduleViewAll", map[string]any{"count": len(siblings)}), button.Options{
								Icon:  icons.LayoutGrid(),
								Style: button.Style{Variant: button.Quiet, Size: button.Small},
							}).OnClick(func() { s.Query = ""; s.browserNavigateModule(modKey) })
						} else if entry.Legacy {
							ui.Text(c, entry.Code).Font(uitheme.TokensOf(c).Typography.MonoFont).FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Tertiary).Selectable()
							ui.Text(c, galleryText(c.Locale(), "legacyMark")).FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Tertiary)
						}
						ui.Box(c).Grow(1)
						if len(siblings) > 1 && siblingIdx >= 0 {
							ui.Row(c.Key("sibling-pager")).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
								c.Key("sibling-prev")
								prevBtn := button.IconButton(c, galleryText(c.Locale(), "siblingPrev"), icons.ChevronLeft(), button.Style{Variant: button.Quiet, Size: button.Small}).Disabled(siblingIdx == 0)
								if siblingIdx > 0 {
									prevEntry := siblings[siblingIdx-1]
									prevBtn.Tooltip(sidebarName(c.Locale(), prevEntry)).OnClick(func() { s.browserNavigateReference(prevEntry) })
								}
								ui.Text(c, strconv.Itoa(siblingIdx+1)+" / "+strconv.Itoa(len(siblings))).Font(uitheme.TokensOf(c).Typography.MonoFont).FontSize(11).TextColor(tok.Text.Tertiary)
								c.Key("sibling-next")
								nextBtn := button.IconButton(c, galleryText(c.Locale(), "siblingNext"), icons.ChevronRight(), button.Style{Variant: button.Quiet, Size: button.Small}).Disabled(siblingIdx >= len(siblings)-1)
								if siblingIdx+1 < len(siblings) {
									nextEntry := siblings[siblingIdx+1]
									nextBtn.Tooltip(sidebarName(c.Locale(), nextEntry)).OnClick(func() { s.browserNavigateReference(nextEntry) })
								}
							})
						}
						if hasContents && !wide {
							action(c, "browser-info-open", galleryText(c.Locale(), "shellContents"), button.Style{Size: button.Small}, func() { b.InfoOpen = true })
						}
					})
					s.browserDocument(c, available, docDetail, docReading, docIsReading, docOutline)
				})
				if s.Mode == "module" {
					c.Key("browser-module")
					modOuter, _, modPad := browserModuleLayout(available)
					ui.Column(c).FillWidth().Grow(1).MinHeight(0).Children(func() {
						ui.Row(c).Width(modOuter).Height(44).Shrink(0).AlignSelf(ui.Center).Padding(0, modPad).Gap(12).AlignItems(ui.Center).Children(func() {
							c.Key("browser-module-return")
							button.Button(c, galleryText(c.Locale(), "shellBack"), button.Options{Icon: icons.ArrowLeft(), Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Margin(0, 0, 0, -8).Padding(0, 8).OnClick(func() { s.browserNavigate(-1, "~") })
							ui.Box(c).Grow(1)
							if hasContents && !wide {
								action(c, "browser-info-open", galleryText(c.Locale(), "shellContents"), button.Style{Size: button.Small}, func() { b.InfoOpen = true })
							}
						})
						s.browserModuleDocument(c, b.Module, available, modSections)
					})
				}
			})
			if hasContents && wide {
				c.Key("browser-info")
				ui.Scroll(c).Width(contentsWidth).HeightPercent(100).Padding(32, 16).Gap(2).TrackScroll(&b.InfoScroll).Children(func() {
					ui.Text(c, galleryText(c.Locale(), "shellContents")).FontSize(uitheme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(tok.Text.Tertiary).Margin(0, 0, 10, 12)
					s.browserContents(c, outline)
				})
			}
		})
		if narrow {
			c.Key("browser-navigation-surface")
			surface.Surface(c, &b.NavigationOpen, surface.Options{Label: galleryText(c.Locale(), "shellDirectory"), Drawer: true}, func() {
				surface.PanelHeader(c, surface.PanelHeaderOptions{Title: galleryText(c.Locale(), "shellDirectory"), Narrow: true, Close: func() { b.NavigationOpen = false }})
			}, func() {
				s.browserSearch(c)
				// Surface header, body padding, field, gap and panel borders.
				navigationHeight := max(float32(0), h-44-40-button.Medium.Height()-uitheme.SpaceControl-2)
				s.browserSidebar(c, 0).FillWidth().Height(navigationHeight)
			}, nil, nil)
		}
		if hasContents && !wide {
			c.Key("browser-info-surface")
			surface.Surface(c, &b.InfoOpen, surface.Options{Label: galleryText(c.Locale(), "shellContents"), Drawer: true}, func() {
				surface.PanelHeader(c, surface.PanelHeaderOptions{Title: galleryText(c.Locale(), "shellContents"), Narrow: narrow, Close: func() { b.InfoOpen = false }})
			}, func() { s.browserContents(c, outline) }, nil, &b.InfoScroll)
		}
		s.browserAppearanceDrawer(c, w)
		s.browserPalette(c)
	})
}

func (s *State) browserSearch(c *ui.Context) ui.Element {
	c.Key("catalog-search")
	changed := func() {
		s.Browser.searchHelpDismissed = false
		s.leaveCurrentView()
		s.Mode = "catalog"
		s.Browser.CatalogScroll.Y = 0
		s.Browser.CatalogActiveTarget = ""
		s.browserRemember(true)
	}
	// Keep ordinary editor Escape semantics so the surrounding drawer can
	// dismiss without clearing its query. The separate native button clears it.
	services := c.Services()
	help := galleryText(c.Locale(), "shellSearchHelp")
	frame := input.StyleInput(c, ui.Row(c)).Grow(1).MaxWidth(420).Padding(0, 8, 0, 12).AlignItems(ui.Center)
	frame.Children(func() {
		var editor ui.Element
		ui.Box(c.Key("editor-slot")).Grow(1).MinWidth(0).Height(button.Medium.Height() - 2).AlignItems(ui.Center).Children(func() {
			c.Key("editor")
			editor = input.Input(c, &s.Query, input.Options{
				Appearance:  input.InputBorderless,
				Size:        button.Medium,
				Label:       galleryText(c.Locale(), "shellSearchLabel"),
				Placeholder: galleryText(c.Locale(), "shellSearchPlaceholder"),
			}).Height(button.Medium.Height() - 2).Description(help).OnPaste(func(text string) bool {
				// The native editor may receive the clipboard after the result list was built.
				if text != "" {
					services.Invalidate()
				}
				return false
			}).OnChange(changed).OnSubmit(func() {
				if entry, ok := submittedCatalogEntry(s.Query); ok {
					s.Category = ""
					s.Browser.focusDocumentPending = true
					s.browserNavigate(entry.Index, "~")
				} else if modKey, ok := lookupBrowserModule(s.Query); ok {
					s.Category = ""
					s.Browser.focusDocumentPending = true
					s.browserNavigateModule(modKey)
				}
			})
		})
		if !s.Browser.searchHelpDismissed {
			editor.Tooltip(help)
		} else if !editor.Focused() && !editor.Hovered() {
			s.Browser.searchHelpDismissed = false
		}
		if s.Query != "" {
			c.Key("clear")
			button.IconButton(c, galleryText(c.Locale(), "shellClearSearch"), icons.X(), button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: true}).
				Size(28, 28).Padding(0).BorderWidth(0).KeepFocus().OnClick(func() {
				s.Query = ""
				editor.Focus()
				changed()
			})
		}
	})
	if frame.FocusWithin() {
		frame.BorderColor(uitheme.TokensOf(c).Focus.Ring)
	}
	return frame
}
