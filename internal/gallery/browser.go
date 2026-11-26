package gallery

import (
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
	Expanded                                                 map[string]*bool
	SearchExpanded                                           map[string]*bool
	SearchDisclosureQuery                                    string
	NavigationSelected                                       string
	CatalogScroll, InfoScroll                                ui.ScrollState
	InfoOpen                                                 bool
	NavigationOpen                                           bool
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
	captureExampleCode                                       func(string)
	navNodes                                                 []sidebar.SidebarNode
	navLocale, navQuery                                      string
	VisitedCatalogCards                                      map[int]bool
	InteractedCatalogCards                                   map[int]bool
	CatalogCardHandles                                       map[int]*catalogCardHandles
	CatalogRowHeights                                        map[catalogRowKey]float32
	catalogFilterBar                                         ui.Handle
	catalogFilterHeight                                      float32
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
	LastFrameVisiblePreviews                                 int
	LastFrameHiddenPreviews                                  int
	PhonePreview                                             bool
	Palette                                                  commandpalette.State
	paletteMounted                                           bool
	paletteItems                                             []commandpalette.Item
	paletteLocale                                            string
	paletteMode                                              uitheme.AppearanceMode
	paletteHighContrast                                      bool
	palettePhonePreview                                      bool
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

// BrowserLocation is a stable fragment; page indices retain their CLI meaning.
func (s *State) BrowserLocation() string {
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
	s.restoreBrowserLocation(fragment, true)
}

// RestoreBrowserHistory restores a visited route with the current disclosure state.
func (s *State) RestoreBrowserHistory(fragment string) {
	s.restoreBrowserLocation(fragment, false)
}

func (s *State) restoreBrowserLocation(fragment string, reveal bool) {
	u, err := url.Parse(strings.TrimPrefix(fragment, "#"))
	if err != nil {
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
	s.Recorders.stopMicrophones()
	s.closeImageViewers()
	s.Browser.OriginalSizeOpen = false
	s.Browser.RestoreOriginalSizeFocus = false
	s.Mode = "catalog"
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
	if reveal {
		if modTarget != "" {
			s.revealBrowserModule(modTarget)
		} else if page >= 0 {
			s.expandGroup(browserGroup(page))
		}
	}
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

func (s *State) expandGroup(group string) {
	*s.browserGroupOpen(group) = true
	entry := catalogEntry(s.Page)
	if group != pendingGroup && group == navigationGroup(entry) && entry.NavigationModule != "" {
		*s.browserModuleOpen(group, entry.NavigationModule) = true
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
	s.Recorders.stopMicrophones()
	s.closeImageViewers()
	s.browserRemember(true)
	// Journal the origin before revealing a destination outside its filters.
	if clearFilters {
		s.Query, s.Category = "", ""
	}
	s.Mode = "catalog"
	if page >= 0 {
		if page != s.Page {
			s.Browser.InfoScroll.Y = 0
		}
		s.Page = page
		s.Mode = ""
		s.expandGroup(browserGroup(page))
	}
	if group != "~" {
		s.Category = group
		s.Browser.CatalogScroll.Y = 0
	}
	s.Browser.InfoOpen = false
	s.Browser.NavigationOpen = false
	s.browserRemember(false)
}

func (s *State) browserNavigateModule(modKey string, reveal bool) {
	if len(browserModuleEntries(modKey)) == 0 {
		return
	}
	s.Recorders.stopMicrophones()
	s.closeImageViewers()
	s.browserRemember(true)
	if s.Mode != "module" || s.Browser.Module != modKey {
		s.Browser.InfoScroll.Y = 0
	}
	s.Browser.Module = modKey
	s.Mode = "module"
	if reveal {
		s.revealBrowserModule(modKey)
	}
	s.Browser.InfoOpen = false
	s.Browser.NavigationOpen = false
	s.browserRemember(false)
}

func (s *State) revealBrowserModule(modKey string) {
	group, module := splitBrowserModuleKey(modKey)
	*s.browserGroupOpen(group) = true
	*s.browserModuleOpen(group, module) = true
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
			s.shellLayoutOriginalSize(c)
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
	// unseen surface; after its first visit keep its subtree alive while hidden.
	b.CatalogBuilt = b.CatalogBuilt || s.Mode == "catalog"
	b.DetailBuilt = b.DetailBuilt || s.Mode == ""
	if b.lastRenderedModule != "" && (s.Mode != "module" || b.lastRenderedModule != b.Module) {
		for _, entry := range browserModuleEntries(b.lastRenderedModule) {
			s.pauseModulePlayback(entry, c.Now())
		}
		b.lastRenderedModule = ""
	}
	if s.Mode == "module" {
		b.lastRenderedModule = b.Module
	}
	hasContents := s.Mode == "" || s.Mode == "module"
	var docSections, sections []documentSection
	if s.Mode == "" || b.DetailBuilt {
		docSections = s.documentSections()
	}
	if s.Mode == "module" {
		sections = s.moduleSections(b.Module)
	} else {
		sections = docSections
	}
	if s.Category == "全部分类" {
		s.Category = ""
	}
	toolbarHeight := browserToolbarHeight
	toolbarPad, toolbarGap := float32(24), float32(12)
	if narrow {
		toolbarPad, toolbarGap = 8, 3
	}
	if !narrow {
		b.NavigationOpen = false
	}
	if wide {
		b.InfoOpen = false
	}
	if b.Go == nil && len(b.History) == 0 {
		b.History = []string{s.BrowserLocation()}
	}
	ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
		ui.Column(c).FillWidth().Height(toolbarHeight).Justify(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.35)).Children(func() {
			ui.Row(c).FillWidth().Height(36).Padding(0, toolbarPad).Gap(toolbarGap).AlignItems(ui.Center).Children(func() {
				wordmark := ui.Text(c, "mila-ui").FontSize(18).FontWeight(600).TextColor(uitheme.PaletteFor(c.Theme()).Brand).SingleLine().Shrink(0)
				if narrow {
					wordmark.FontSize(16)
				}
				if narrow {
					c.Key("browser-home")
					button.IconButton(c, galleryText(c.Locale(), "shellDirectory"), icons.Menu(), button.Style{Variant: button.Quiet, Size: button.Small}).OnClick(func() { b.NavigationOpen = true })
				} else {
					action(c, "browser-home", galleryText(c.Locale(), "shellLibrary"), button.Style{Variant: button.Quiet}, func() { s.browserNavigate(-1, "~") })
				}
				if !narrow {
					s.browserSearch(c).MinWidth(328)
				}
				ui.Box(c).Grow(1)
				if !narrow && s.PreviewVersion != "" {
					ui.Text(c, strings.Replace(s.PreviewVersion, "build-", "build ", 1)).FontSize(12).TextColor(c.Theme().TextMuted)
				}
				c.Key("gallery-language")
				language := "简体中文"
				if strings.HasPrefix(c.Locale(), "en") {
					language = "English"
				}
				languagePicker := ui.Select(c, &language, []string{"简体中文", "English"}).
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
				s.appearanceSegments(c, w)
			})
		})
		ui.Row(c).FillWidth().Height(max(float32(0), h-toolbarHeight)).AlignItems(ui.Stretch).Children(func() {
			if !narrow {
				s.browserSidebar(c, 12).Width(navigationWidth).HeightPercent(100).BorderWidth(0, 1, 0, 0).BorderColor(c.Theme().Border.Alpha(.25))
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
					ui.Column(c).Width(catOuter).Padding(24, catPad, 48, catPad).Gap(24).Children(func() {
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
							}).OnClick(func() { s.browserNavigateModule(modKey, true) })
						} else if entry.Legacy {
							ui.Text(c, entry.Code).Font("monospace").FontSize(uitheme.FontCaption).TextColor(c.Theme().TextMuted).Selectable()
							ui.Text(c, galleryText(c.Locale(), "legacyMark")).FontSize(uitheme.FontCaption).TextColor(c.Theme().TextMuted)
						}
						ui.Box(c).Grow(1)
						if !narrow {
							s.browserPhonePreviewToggle(c)
						}
						if len(siblings) > 1 && siblingIdx >= 0 {
							ui.Row(c.Key("sibling-pager")).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
								c.Key("sibling-prev")
								prevBtn := button.IconButton(c, galleryText(c.Locale(), "siblingPrev"), icons.ChevronLeft(), button.Style{Variant: button.Quiet, Size: button.Small}).Disabled(siblingIdx == 0)
								if siblingIdx > 0 {
									prevEntry := siblings[siblingIdx-1]
									prevBtn.Tooltip(sidebarName(c.Locale(), prevEntry)).OnClick(func() { s.browserNavigate(prevEntry.Index, "~") })
								}
								ui.Text(c, strconv.Itoa(siblingIdx+1)+" / "+strconv.Itoa(len(siblings))).Font("monospace").FontSize(11).TextColor(c.Theme().TextMuted)
								c.Key("sibling-next")
								nextBtn := button.IconButton(c, galleryText(c.Locale(), "siblingNext"), icons.ChevronRight(), button.Style{Variant: button.Quiet, Size: button.Small}).Disabled(siblingIdx >= len(siblings)-1)
								if siblingIdx+1 < len(siblings) {
									nextEntry := siblings[siblingIdx+1]
									nextBtn.Tooltip(sidebarName(c.Locale(), nextEntry)).OnClick(func() { s.browserNavigate(nextEntry.Index, "~") })
								}
							})
						}
						if !wide {
							action(c, "browser-info-open", galleryText(c.Locale(), "shellContents"), button.Style{Size: button.Small}, func() { b.InfoOpen = true })
						}
					})
					s.browserDocument(c, available, docSections)
				})
				if s.Mode == "module" {
					c.Key("browser-module")
					modOuter, _, modPad := browserModuleLayout(available)
					ui.Column(c).FillWidth().Grow(1).MinHeight(0).Children(func() {
						ui.Row(c).Width(modOuter).Height(44).Shrink(0).AlignSelf(ui.Center).Padding(0, modPad).Gap(12).AlignItems(ui.Center).Children(func() {
							c.Key("browser-module-return")
							button.Button(c, galleryText(c.Locale(), "shellBack"), button.Options{Icon: icons.ArrowLeft(), Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Margin(0, 0, 0, -8).Padding(0, 8).OnClick(func() { s.browserNavigate(-1, "~") })
							ui.Box(c).Grow(1)
							if !wide {
								action(c, "browser-info-open", galleryText(c.Locale(), "shellContents"), button.Style{Size: button.Small}, func() { b.InfoOpen = true })
							}
						})
						s.browserModuleDocument(c, b.Module, available, sections)
					})
				}
			})
			if hasContents && wide {
				c.Key("browser-info")
				ui.Scroll(c).Width(contentsWidth).HeightPercent(100).Padding(32, 16).Gap(2).TrackScroll(&b.InfoScroll).Children(func() {
					ui.Text(c, galleryText(c.Locale(), "shellContents")).FontSize(uitheme.FontCaption).FontWeight(600).TextColor(c.Theme().TextMuted).Margin(0, 0, 10, 12)
					s.browserContents(c, sections)
				})
			}
		})
		if narrow {
			c.Key("browser-navigation-surface")
			surface.Surface(c, &b.NavigationOpen, surface.Options{Label: galleryText(c.Locale(), "shellDirectory"), Drawer: true, Appearance: s.Appearance}, func() {
				surface.PanelHeader(c, surface.PanelHeaderOptions{Title: galleryText(c.Locale(), "shellDirectory"), Narrow: true, Close: func() { b.NavigationOpen = false }})
			}, func() {
				s.browserSearch(c)
				// Surface header, body padding, field, gap and panel borders.
				navigationHeight := max(float32(0), h-44-40-button.Medium.Height()-uitheme.SpaceControl-2)
				s.browserSidebar(c, 0).FillWidth().Height(navigationHeight)
			}, nil, nil)
		}
		if !wide {
			c.Key("browser-info-surface")
			surface.Surface(c, &b.InfoOpen, surface.Options{Label: galleryText(c.Locale(), "shellContents"), Drawer: true, Appearance: s.Appearance}, func() {
				surface.PanelHeader(c, surface.PanelHeaderOptions{Title: galleryText(c.Locale(), "shellContents"), Narrow: narrow, Close: func() { b.InfoOpen = false }})
			}, func() { s.browserContents(c, sections) }, nil, &b.InfoScroll)
		}
		s.browserPalette(c)
	})
}

func (s *State) browserSearch(c *ui.Context) ui.Element {
	c.Key("catalog-search")
	changed := func() {
		s.Recorders.stopMicrophones()
		s.Mode = "catalog"
		s.Browser.CatalogScroll.Y = 0
		s.browserRemember(true)
	}
	// Keep ordinary editor Escape semantics so the surrounding drawer can
	// dismiss without clearing its query. The separate native button clears it.
	services := c.Services()
	frame := input.StyleInput(c, ui.Row(c)).Grow(1).MaxWidth(420).Padding(0, 8, 0, 12).AlignItems(ui.Center)
	frame.Children(func() {
		c.Key("editor")
		editor := ui.TextInputBase(c, &s.Query).Grow(1).MinWidth(0).Height(button.Medium.Height() - 2).
			FontSize(uitheme.FontBody).FocusRing(false).Label(galleryText(c.Locale(), "shellSearchLabel")).
			Tooltip(galleryText(c.Locale(), "shellSearchHelp")).
			Placeholder(galleryText(c.Locale(), "shellSearchPlaceholder")).OnPaste(func(text string) bool {
			// The native editor may receive the clipboard after the result list was built.
			if text != "" {
				services.Invalidate()
			}
			return false
		}).OnChange(changed).OnSubmit(func() {
			if entry, ok := submittedCatalogEntry(s.Query); ok {
				s.Category = ""
				s.browserNavigate(entry.Index, "~")
			} else if modKey, ok := lookupBrowserModule(s.Query); ok {
				s.Category = ""
				s.browserNavigateModule(modKey, true)
			}
		})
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
		frame.BorderColor(c.Theme().Focus)
	}
	return frame
}

func (s *State) browserCatalogToolbar(c *ui.Context, available float32) {
	total := s.cachedCatalogProjection().total
	title := navigationText(c.Locale(), s.Category)
	if title == "" {
		title = galleryText(c.Locale(), "shellComponents")
	}
	catOuter, _, catPad := browserCatalogLayout(available)
	ui.Row(c).Width(catOuter).AlignSelf(ui.Center).Padding(20, catPad, 0, catPad).Gap(12).Wrap().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
		ui.Row(c).Shrink(0).MaxWidthPercent(100).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Text(c, title).FontSize(28).FontWeight(600)
			ui.Text(c, galleryText(c.Locale(), "exampleCount", map[string]any{"count": total})).FontSize(12).TextColor(c.Theme().TextMuted)
		})
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			s.browserPaletteButton(c)
			ui.Text(c, galleryText(c.Locale(), "shellCategory")).FontSize(uitheme.FontCaption).TextColor(c.Theme().TextMuted)
			identities := append([]string{""}, browserGroups...)
			options := make([]string, len(identities))
			label := ""
			for i, group := range identities {
				options[i] = navigationText(c.Locale(), group)
				if group == "" {
					options[i] = galleryText(c.Locale(), "shellAll")
				}
				if s.Category == group {
					label = options[i]
				}
			}
			c.Key("browser-category")
			ui.Select(c, &label, options).Label(galleryText(c.Locale(), "shellCategory")).Width(160).OnChange(func() {
				for i, option := range options {
					if label == option {
						s.browserNavigate(-1, identities[i])
						return
					}
				}
			})
		})
	})
}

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

var catalogRowSpacerKeys = func() [64]string {
	var keys [64]string
	for i := range keys {
		keys[i] = "row-spacer-" + strconv.Itoa(i)
	}
	return keys
}()

func catalogRowSpacerKey(row int) string {
	if row >= 0 && row < len(catalogRowSpacerKeys) {
		return catalogRowSpacerKeys[row]
	}
	return "row-spacer-" + strconv.Itoa(row)
}

func (b *browserState) cardHandles(page int) *catalogCardHandles {
	if b.CatalogCardHandles == nil {
		b.CatalogCardHandles = make(map[int]*catalogCardHandles, 64)
	}
	h := b.CatalogCardHandles[page]
	if h == nil {
		h = &catalogCardHandles{}
		b.CatalogCardHandles[page] = h
	}
	return h
}

type catalogLayoutPlan struct {
	groups      []catalogLayoutGroup
	subsections []catalogLayoutSubsection
	rows        []catalogLayoutRow
	height      float32
}

type catalogLayoutGroup struct {
	name             string
	entryCount       int
	firstSub, endSub int
}

type catalogLayoutSubsection struct {
	catalogSubsection
	top, bottom      float32
	firstRow, endRow int
	mergedSingles    bool
	sourceKeys       []string
}

type catalogLayoutRow struct {
	entries                    []CatalogEntry
	top, height, previewHeight float32
}

func isSingleItemCatalogModule(sub catalogSubsection) bool {
	return sub.module != "" && len(browserModuleEntries(sub.key)) == 1
}

func (b *browserState) planCatalog(projection catalogProjection, columns int, top float32) *catalogLayoutPlan {
	plan := &b.catalogPlan
	clear(plan.subsections)
	clear(plan.rows)
	plan.groups, plan.subsections, plan.rows = plan.groups[:0], plan.subsections[:0], plan.rows[:0]
	y := top
	for _, name := range projection.groups {
		entries, subsections := projection.groupSubsections(name)
		group := catalogLayoutGroup{name: name, entryCount: len(entries), firstSub: len(plan.subsections)}
		if len(entries) > 0 {
			y += 44 // Group heading and its gap.
			plannedIdx := 0
			for i := 0; i < len(subsections); {
				if plannedIdx > 0 {
					y += 20
				}
				plannedIdx++
				var sub catalogSubsection
				var mergedSingles bool
				var sourceKeys []string
				if isSingleItemCatalogModule(subsections[i]) {
					// Coalesce consecutive single-item families into one shared responsive grid.
					end := i + 1
					for end < len(subsections) && isSingleItemCatalogModule(subsections[end]) {
						end++
					}
					mergedEntries := make([]CatalogEntry, 0, end-i)
					sourceKeys = make([]string, 0, end-i)
					for j := i; j < end; j++ {
						mergedEntries = append(mergedEntries, subsections[j].entries...)
						sourceKeys = append(sourceKeys, subsections[j].key)
					}
					sub = catalogSubsection{
						key:     name + "\x00singles\x00" + subsections[i].key,
						entries: mergedEntries,
					}
					mergedSingles = true
					i = end
				} else {
					sub = subsections[i]
					i++
				}
				section := catalogLayoutSubsection{
					catalogSubsection: sub,
					top:               y,
					firstRow:          len(plan.rows),
					mergedSingles:     mergedSingles,
					sourceKeys:        sourceKeys,
				}
				if sub.module != "" {
					y += 40 // Module heading and its gap.
				}
				for start, row := 0, 0; start < len(sub.entries); start, row = start+columns, row+1 {
					if row > 0 {
						y += 16
					}
					entries := sub.entries[start:min(start+columns, len(sub.entries))]
					preview := catalogRowPreviewHeight(entries)
					height := b.CatalogRowHeights[catalogRowKey{subKey: sub.key, row: row}]
					if height <= 0 {
						height = preview + 144
						if mergedSingles {
							height += 24
						}
					}
					plan.rows = append(plan.rows, catalogLayoutRow{entries, y, height, preview})
					y += height
				}
				section.bottom, section.endRow = y, len(plan.rows)
				plan.subsections = append(plan.subsections, section)
			}
			y += 24 // The next group's gap, or the last group's bottom padding.
		}
		group.endSub = len(plan.subsections)
		plan.groups = append(plan.groups, group)
	}
	plan.height = y
	return plan
}

func (s *State) catalogTitleOverflows(c *ui.Context, page int, name string, cardWidth float32) bool {
	b := &s.Browser
	layout := catalogTitleLayout{width: cardWidth, locale: c.Locale(), font: c.Theme().Font}
	if b.CatalogTitleOverflow == nil {
		b.CatalogTitleOverflow = make(map[int]bool, 128)
	} else if b.CatalogTitleLayout != layout {
		// Retain only this layout, including fractional widths at the tooltip boundary.
		clear(b.CatalogTitleOverflow)
	}
	b.CatalogTitleLayout = layout
	if overflow, ok := b.CatalogTitleOverflow[page]; ok {
		return overflow
	}
	textWidth, _ := c.MeasureText(0, ui.Span{Text: name, Font: c.Theme().Font, Size: 16, Weight: 600})
	overflow := textWidth > cardWidth-32
	b.CatalogTitleOverflow[page] = overflow
	return overflow
}

// catalogPreviewHeight groups small controls by their existing navigation module.
// Everything else keeps the full preview viewport, including captured consumers.
func catalogPreviewHeight(e CatalogEntry) float32 {
	if e.Code == sidebarIconTreeCode {
		return sidebarFormHeight(sidebarIconTreeFormIndex, true) + 2*catalogPreviewInset
	}
	if e.ID == composerAttachmentsID {
		// Composer-04 previews attachment chips inside the bottom toolbar.
		return 248
	}
	if e.ID == composerToolbarID {
		// Composer-05 previews the compact execution picker and pinned actions.
		return 236
	}
	if e.ID == modelSelectorSessionID || e.ID == modelSelectorBasicID || e.ID == modelSelectorCodexID {
		return 184
	}
	if e.LivePreview {
		if e.ID == editableTextIDs[0] {
			// Editable Names stacks two full fields and their actions.
			return 184
		}
		switch e.NavigationModule {
		case "按钮":
			return 88
		case "设计基础", "输入框", "开关", "复选框", "分段选择", "徽标", "标签", "链接", "快捷键":
			return 112
		}
	}
	return 184
}

func catalogRowPreviewHeight(entries []CatalogEntry) float32 {
	var height float32
	for _, e := range entries {
		height = max(height, catalogPreviewHeight(e))
	}
	return height
}

func (s *State) renderCatalogCard(c *ui.Context, e CatalogEntry, cardWidth, previewHeight float32) {
	s.renderCatalogCardWithTag(c, e, cardWidth, previewHeight, false)
}

func (s *State) renderCatalogCardWithTag(c *ui.Context, e CatalogEntry, cardWidth, previewHeight float32, showFamilyTag bool) {
	b := &s.Browser
	if b.VisitedCatalogCards == nil {
		b.VisitedCatalogCards = make(map[int]bool, 64)
	}
	b.LastFrameVisiblePreviews++
	b.VisitedCatalogCards[e.Index] = true
	hdl := b.cardHandles(e.Index)
	c.Key(e.Index)
	ui.Column(c).Bind(&hdl.card).Width(cardWidth).Radius(uitheme.RadiusPanel).Border(1, c.Theme().Border.Alpha(.35)).Background(browserPreviewSurface(c.Theme(), browserCatalogSurface)).Clip().Children(func() {
		c.Key("preview")
		ui.Column(c).Bind(&hdl.preview).FillWidth().Height(previewHeight).Clip().Padding(catalogPreviewInset).Center().Children(func() { s.browserPreview(c, e) })
		ui.Column(c).FillWidth().Grow(1).Padding(0, 16, 12, 16).Gap(4).Children(func() {
			if showFamilyTag && e.NavigationModule != "" {
				tok := uitheme.TokensFor(c.Theme())
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					pill := ui.Row(c).Padding(2, 7).Radius(uitheme.RadiusSmall).AlignItems(ui.Center).
						Background(tok.Surface.Inset).Border(uitheme.BorderWidthBase, tok.Border.Subtle)
					if tok.Mode == uitheme.AppearanceBlack {
						pill.Background(tok.Surface.Canvas)
					}
					pill.Children(func() {
						ui.Text(c, navigationText(c.Locale(), e.NavigationModule)).FontSize(11).FontWeight(500).TextColor(tok.Text.Secondary).SingleLine()
					})
				})
			}
			c.Key("open")
			name := sidebarLabel(c.Locale(), e)
			title := button.StyleButton(c, ui.Button(c, name), button.Style{Variant: button.Quiet, Size: button.Small}).FillWidth().MinWidth(0).Justify(ui.Start).Padding(0).Height(26).FontSize(16).FontWeight(600).TextColor(c.Theme().Text).OnClick(func() { s.browserNavigate(e.Index, "~") })
			if s.catalogTitleOverflows(c, e.Index, name, cardWidth) {
				title.Tooltip(name)
			}
			if !strings.HasPrefix(c.Locale(), "en") {
				ui.Text(c, e.EnglishName).Width(cardWidth - 34).FontSize(12).TextColor(uitheme.PaletteFor(c.Theme()).Secondary).Selectable()
			}
			ui.Text(c, catalogSummary(c.Locale(), e)).Width(cardWidth - 34).FontSize(13).LineHeight(1.4).TextColor(uitheme.PaletteFor(c.Theme()).Secondary)
			ui.Box(c).Grow(1)
			ui.Row(c).FillWidth().Margin(4, 0, 0, 0).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, e.Code).Font("monospace").FontSize(11).TextColor(uitheme.PaletteFor(c.Theme()).Secondary).Selectable()
				ui.Box(c).Grow(1)
				c.Key("example")
				button.Button(c, galleryText(c.Locale(), "shellOpen"), button.Options{EndIcon: icons.ArrowRight(), Style: button.Style{Variant: button.Quiet, Size: button.Small}}).FontSize(12).Height(26).Padding(0, 6).OnClick(func() { s.browserNavigate(e.Index, "~") })
			})
		})
	})
	if hdl.preview.FocusWithin(c) {
		if b.InteractedCatalogCards == nil {
			b.InteractedCatalogCards = make(map[int]bool, 16)
		}
		b.InteractedCatalogCards[e.Index] = true
	}
}

func (s *State) cachedCatalogProjection() catalogProjection {
	category := s.Category
	if category == "全部组件" || category == "全部分类" {
		category = ""
	}
	if strings.TrimSpace(s.Query) == "" && (category == "" || slices.Contains(browserGroups, category)) {
		return browserCatalogProjection("", category)
	}
	b := &s.Browser
	if !b.CatalogFilterReady || b.CatalogFilterQuery != s.Query || b.CatalogFilterCategory != category {
		b.CatalogFilter = browserCatalogProjection(s.Query, category)
		b.CatalogFilterReady = true
		b.CatalogFilterQuery = s.Query
		b.CatalogFilterCategory = category
	}
	return b.CatalogFilter
}

func (s *State) renderHiddenCatalogPreview(c *ui.Context, e CatalogEntry) {
	if index := reorderListIndex(e.ID); index >= 0 {
		s.ReorderLists.Previews[index].State.Cancel()
	}
	s.Browser.LastFrameHiddenPreviews++
	hdl := s.Browser.cardHandles(e.Index)
	c.Key(e.Index)
	ui.Column(c).Bind(&hdl.card).Hidden(true).Children(func() {
		prevHidden := s.Browser.CatalogPreviewHidden
		s.Browser.CatalogPreviewHidden = true
		defer func() { s.Browser.CatalogPreviewHidden = prevHidden }()
		c.Key("preview")
		ui.Column(c).Bind(&hdl.preview).Children(func() { s.browserPreview(c, e) })
	})
}

func (s *State) browserCatalog(c *ui.Context, width, fallbackHeight float32) {
	b := &s.Browser
	b.LastFrameVisiblePreviews = 0
	b.LastFrameHiddenPreviews = 0
	if s.Mode != "catalog" {
		if len(b.InteractedCatalogCards) == 0 {
			return
		}
		prepareCatalogNavigation()
		for _, group := range browserGroups {
			s.renderHiddenCatalogGroup(c, group)
		}
		return
	}
	projection := s.cachedCatalogProjection()
	total := projection.total
	hasFilterBar := s.Query != "" || s.Category != ""
	if hasFilterBar {
		ui.Row(c.Key("catalog-filter-bar")).Bind(&b.catalogFilterBar).FillWidth().Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
			if s.Query != "" {
				ui.Text(c, galleryText(c.Locale(), "searchQuery", map[string]any{"query": s.Query})).FontSize(14).TextColor(uitheme.PaletteFor(c.Theme()).Secondary)
			}
			action(c, "browser-reset", galleryText(c.Locale(), "shellClear"), button.Style{Variant: button.Quiet, Size: button.Small}, func() { s.Query = ""; s.browserNavigate(-1, "") })
		})
	}
	if total == 0 {
		ui.Text(c, galleryText(c.Locale(), "shellNoResults")).FontSize(18)
		ui.Text(c, galleryText(c.Locale(), "shellNoResultsHelp")).FontSize(14).TextColor(c.Theme().TextMuted)
	}
	columns := max(1, int((width+16)/316))
	cardWidth := (width - float32(columns-1)*16) / float32(columns)
	locale := c.Locale()
	// A row number identifies members only within one filter projection. Discard
	// its pending committed measurements before a new projection can consume them.
	layoutChanged := b.CatalogRowHeights == nil || b.CatalogLayoutColumns != columns || b.CatalogLayoutWidth != width || b.CatalogLayoutLocale != locale || b.CatalogLayoutQuery != s.Query || b.CatalogLayoutCategory != s.Category || b.CatalogLayoutFont != c.Theme().Font
	if layoutChanged {
		b.CatalogRowHeights = make(map[catalogRowKey]float32, 180)
		b.CatalogLayoutColumns = columns
		b.CatalogLayoutWidth = width
		b.CatalogLayoutLocale = locale
		b.CatalogLayoutQuery = s.Query
		b.CatalogLayoutCategory = s.Category
		b.CatalogLayoutFont = c.Theme().Font
	} else {
		for _, mounted := range b.CatalogMountedRows {
			maxH := float32(0)
			for _, e := range mounted.entries {
				if hdl := b.CatalogCardHandles[e.Index]; hdl != nil {
					if h := hdl.card.Bounds(c).H; h > maxH {
						maxH = h
					}
				}
			}
			if maxH > 0 {
				b.CatalogRowHeights[mounted.key] = maxH
			}
		}
	}
	clear(b.CatalogMountedRows)
	b.CatalogMountedRows = b.CatalogMountedRows[:0]

	baseY := float32(24)
	if hasFilterBar {
		height := b.catalogFilterBar.Bounds(c).H
		if height <= 0 {
			height = 28
		}
		if layoutChanged || height != b.catalogFilterHeight {
			b.catalogFilterHeight = height
			if total > 0 {
				c.After(0)
			}
		}
		baseY += b.catalogFilterHeight + 24
	}
	plan := b.planCatalog(projection, columns, baseY)
	viewportH := b.CatalogScroll.Bounds(c).H
	if viewportH <= 0 {
		viewportH = max(float32(360), fallbackHeight)
	}
	maxScroll := max(float32(0), plan.height-viewportH)
	effectiveY := b.CatalogScroll.Y
	if effectiveY < 0 {
		effectiveY = 0
	} else if effectiveY > maxScroll {
		effectiveY = maxScroll
	}
	const overscan = float32(480)
	winTop := effectiveY - overscan
	winBottom := effectiveY + viewportH + overscan

	for _, layoutGroup := range plan.groups {
		group := layoutGroup.name
		if layoutGroup.entryCount == 0 {
			s.renderHiddenCatalogGroup(c, group)
			continue
		}
		subsections := plan.subsections[layoutGroup.firstSub:layoutGroup.endSub]
		c.Key(group)
		ui.Column(c).FillWidth().Gap(20).Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, navigationText(c.Locale(), group)).FontSize(18).FontWeight(600)
				ui.Text(c, strconv.Itoa(layoutGroup.entryCount)).FontSize(12).TextColor(c.Theme().TextMuted)
			})
			for _, sub := range subsections {
				modKey := sub.key
				retentionEntries := sub.entries
				if len(b.InteractedCatalogCards) > 0 {
					if sub.mergedSingles {
						retentionEntries = sub.entries
					} else if modKey == pendingGroup {
						retentionEntries = catalogSearch.byGroup[pendingGroup]
					} else {
						retentionEntries = browserModuleEntries(modKey)
					}
				}
				subVisible := sub.bottom >= winTop && sub.top <= winBottom

				c.Key(modKey)
				if !subVisible {
					subTotalHeight := sub.bottom - sub.top
					hasRetained := false
					if len(b.VisitedCatalogCards) > 0 {
						for _, e := range retentionEntries {
							if s.retainsHiddenCatalogPreview(e) {
								hasRetained = true
								break
							}
						}
					}
					if !hasRetained {
						ui.Box(c).Size(width, subTotalHeight)
					} else {
						ui.Column(c).Size(width, subTotalHeight).Children(func() {
							c.Key("cards")
							ui.Row(c).Hidden(true).Children(func() {
								for _, e := range retentionEntries {
									if s.retainsHiddenCatalogPreview(e) {
										s.renderHiddenCatalogPreview(c, e)
									}
								}
							})
						})
					}
					continue
				}
				ui.Column(c).FillWidth().Gap(12).Children(func() {
					if sub.module != "" {
						totalInMod := len(browserModuleEntries(modKey))
						ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
							ui.Text(c, navigationText(c.Locale(), sub.module)+" · "+strconv.Itoa(len(sub.entries))).FontSize(14).FontWeight(600).TextColor(uitheme.PaletteFor(c.Theme()).Secondary)
							ui.Box(c).Grow(1)
							if totalInMod > 1 {
								c.Key("open-module")
								button.Button(c, galleryText(c.Locale(), "moduleViewAll", map[string]any{"count": totalInMod}), button.Options{
									EndIcon: icons.ArrowRight(),
									Style:   button.Style{Variant: button.Quiet, Size: button.Small},
								}).OnClick(func() { s.browserNavigateModule(modKey, true) })
							}
						})
					}
					c.Key("cards")
					ui.Row(c).FillWidth().Wrap().Gap(16).AlignItems(ui.Stretch).Children(func() {

						for r, row := range plan.rows[sub.firstRow:sub.endRow] {
							rowEntries := row.entries
							if row.top+row.height >= winTop && row.top <= winBottom {
								b.CatalogMountedRows = append(b.CatalogMountedRows, catalogMountedRow{
									key:     catalogRowKey{subKey: modKey, row: r},
									entries: rowEntries,
								})
								for _, e := range rowEntries {
									s.renderCatalogCardWithTag(c, e, cardWidth, row.previewHeight, sub.mergedSingles)
								}
							} else {
								c.Key(catalogRowSpacerKey(r))
								ui.Box(c).Size(width, row.height)
								if len(b.VisitedCatalogCards) > 0 {
									for _, e := range rowEntries {
										if s.retainsHiddenCatalogPreview(e) {
											s.renderHiddenCatalogPreview(c, e)
										}
									}
								}
							}
						}
						s.renderExcludedCatalogPreviews(c, retentionEntries, sub.entries)
					})
				})
			}
			if len(b.InteractedCatalogCards) > 0 {
				for _, sub := range catalogSearch.byGroupSubsections[group] {
					visibleMatch := slices.ContainsFunc(subsections, func(visible catalogLayoutSubsection) bool {
						return visible.key == sub.key || slices.Contains(visible.sourceKeys, sub.key)
					})
					if !visibleMatch {
						s.renderHiddenCatalogSubsection(c, sub)
					}
				}
			}
		})
	}
}

func browserModuleIcon(module string) *ui.SVG {
	switch module {
	case "文件投放区":
		return icons.Upload()
	case "拖拽排序列表":
		return icons.ArrowUpDown()
	case "录音":
		return icons.Mic()
	case "会话状态":
		return icons.CircleDot()
	case "发送按钮":
		return icons.ArrowUp()
	case "后台任务":
		return icons.Activity()
	case "AI 输入框":
		return icons.MessageSquare()
	case "模型选择器":
		return icons.SlidersHorizontal()
	case "订阅水池":
		return icons.Droplets()
	case "设计基础":
		return icons.Palette()
	case "状态定义", "工作状态":
		return icons.Workflow()
	case "读数标准", "上下文":
		return icons.Gauge()
	case "上下文窗口":
		return icons.CircleDot()
	case "会话信息面板", "信息面板", "可折叠面板":
		return icons.PanelsTopLeft()
	case "用量条":
		return icons.ChartNoAxesCombined()
	case "分段选择器":
		return icons.PanelsTopLeft()
	case "可调分栏":
		return icons.Columns2()
	case "多选卡片":
		return icons.SquareCheck()
	case "单选卡片":
		return icons.CircleDot()
	case "外观设置":
		return icons.Palette()
	case "信息列表", "列表与时间线":
		return icons.List()
	case "计时器", "事件时间", "相对时间":
		return icons.Timer()
	case "环形仪表":
		return icons.CircleDot()
	case "活动地形":
		return icons.Boxes()
	case "活动热力图":
		return icons.Grid3x3()
	case "文件树":
		return icons.FolderTree()
	case "路径选择器":
		return icons.FolderSearch()
	case "按钮":
		return icons.MousePointerClick()
	case "切换按钮组":
		return icons.Bold()
	case "设置原语":
		return icons.SlidersHorizontal()
	case "快捷键":
		return icons.Command()
	case "可撤销操作":
		return icons.Undo2()
	case "流式回复":
		return icons.MessageSquare()
	case "条件筛选器":
		return icons.ListFilter()
	case "输入框":
		return icons.TextCursorInput()
	case "多行输入框":
		return icons.AlignLeft()
	case "组合输入框":
		return icons.Group()
	case "验证码输入":
		return icons.KeyRound()
	case "数字输入":
		return icons.Hash()
	case "复选框":
		return icons.SquareCheck()
	case "开关":
		return icons.ToggleLeft()
	case "选择器":
		return icons.ListFilter()
	case "滑块":
		return icons.SlidersHorizontal()
	case "图标选择器":
		return icons.Shapes()
	case "颜色选择器":
		return icons.SwatchBook()
	case "选择控件":
		return icons.CircleDot()
	case "菜单":
		return icons.Menu()
	case "菜单栏":
		return icons.PanelTop()
	case "分隔线":
		return icons.SeparatorHorizontal()
	case "工具栏":
		return icons.LayoutPanelTop()
	case "链接":
		return icons.Link()
	case "面包屑":
		return icons.ChevronsRight()
	case "标签页":
		return icons.PanelsTopLeft()
	case "步骤条":
		return icons.ListOrdered()
	case "页面过渡":
		return icons.ArrowLeftRight()
	case "文本动效":
		return icons.Type()
	case "浮动面板":
		return icons.Must("square-pen")
	case "侧边栏":
		return icons.PanelLeft()
	case "导航":
		return icons.Compass()
	case "排版":
		return icons.Type()
	case "标签":
		return icons.Tag()
	case "通知提醒":
		return icons.Bell()
	case "通知中心":
		return icons.Inbox()
	case "徽标":
		return icons.Badge()
	case "描述列表":
		return icons.List()
	case "表格":
		return icons.Table2()
	case "分页":
		return icons.ChevronsLeftRightEllipsis()
	case "多选操作条":
		return icons.ListChecks()
	case "数据展示":
		return icons.Table()
	case "加载圈":
		return icons.LoaderCircle()
	case "进度环":
		return icons.CircleDot()
	case "骨架屏":
		return icons.RectangleEllipsis()
	case "状态与反馈", "状态指示器":
		return icons.Activity()
	case "搜索结果":
		return icons.Search()
	case "命令面板":
		return icons.Command()
	case "抽屉", "对话框", "悬浮卡片":
		return icons.Layers()
	case "帮助气泡":
		return icons.CircleHelp()
	case "图片查看器":
		return icons.Image()
	case "布局与容器":
		return icons.LayoutTemplate()
	case "Markdown 阅读器", "文章目录", "轮次与章节":
		return icons.BookOpen()
	case "代码展示":
		return icons.FileCode()
	case "差异对比", "正文差异", "AI 行内编辑", "变更统计":
		return icons.FileDiff()
	case "文本批注":
		return icons.MessageSquare()
	case "代码编辑器":
		return icons.Code()
	case "终端":
		return icons.Terminal()
	case "日历", "日期选择", "日期范围", "日期与时间", "日期时间滚轮":
		return icons.Calendar()
	case "饼环图":
		return icons.ChartPie()
	case "柱状图":
		return icons.ChartColumn()
	case "面积图":
		return icons.ChartArea()
	case "折线图":
		return icons.ChartLine()
	case "迷你趋势图":
		return icons.ChartSpline()
	case "数据图表":
		return icons.ChartColumn()
	case "复选组合":
		return icons.ListChecks()
	case "设置开关":
		return icons.ToggleRight()
	case "快捷键设置":
		return icons.SlidersVertical()
	case "会话动作菜单", "项目与会话导航":
		return icons.Folder()
	case "工作状态条":
		return icons.Activity()
	case "活动指示器":
		return icons.Circle()
	case "长文本折叠":
		return icons.ChevronDown()
	case "遮盖文本":
		return icons.EyeOff()
	case "工具调用":
		return icons.Terminal()
	case "派工卡片":
		return icons.GitBranch()
	case "消息与过程", "消息气泡":
		return icons.MessageSquare()
	case "会话输入区":
		return icons.Send()
	case "问答与审批":
		return icons.ShieldCheck()
	case "AI 任务清单", "任务与计划", "任务清单":
		return icons.ListTodo()
	case "文件与 Git":
		return icons.GitBranch()
	case "模型与资源管理":
		return icons.Cpu()
	case "上下文与用量":
		return icons.Gauge()
	case "工作台外壳", "默认工作台布局":
		return icons.AppWindow()
	case "工作台":
		return icons.PanelsLeftBottom()
	case "设置页面":
		return icons.Settings()
	case "资源管理页面":
		return icons.Boxes()
	default:
		return nil
	}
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

// browserCatalogSurface is the quiet directory backing, independent of the
// component surfaces and input borders used by the real previews.
func browserCatalogSurface(dark bool) ui.Color {
	if dark {
		return ui.Hex("#222220")
	}
	return ui.Hex("#f4f3ee")
}
