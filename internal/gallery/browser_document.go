package gallery

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	uibutton "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"

	// Section renderers and navigation share this one ordered source.
	"github.com/mira-lake/mila-ui/ui/link"
	uimarkdown "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type documentStage struct {
	ID              string
	Title           string
	Preview         func(*ui.Context, float32) // mandatory visual stage; receives available content width
	Settings        func(*ui.Context)          // optional interactive controls below stage
	Feedback        func(*ui.Context)          // optional live status/receipt below settings
	Inset           float32                    // optional custom inset matching existing documentExampleOptions.Inset
	OriginalSizeKey string                     // optional full-window preview launcher key
	HeadingInBody   bool
	DirectStage     bool
}

type documentDetail struct {
	Stages    []documentStage
	Code      string        // single page-level Go usage example; empty string for zero-code pages
	BuildCode func() string // optional lazy Go snippet builder; used on expand/copy/export only
}

func (d documentDetail) hasCode() bool {
	return d.BuildCode != nil || d.Code != ""
}

func (d documentDetail) resolveCode() string {
	if d.BuildCode != nil {
		return d.BuildCode()
	}
	return d.Code
}

type documentReadingSection struct {
	ID, Title     string
	HeadingInBody bool
	Body          func(*ui.Context, float32)
}

type documentOutlineItem struct {
	ID, Title string
}

type moduleOverviewSection struct {
	ID, Title string
	Body      func(*ui.Context, float32)
}

type documentState struct {
	Scroll                   ui.ScrollState
	Headings                 map[string]*ui.Handle
	CodeCollapsed            map[string]*bool
	copyID                   string
	copyTarget               string
	copyResultKey            string
	copyAttempt              uint64
	goCode                   exampleCodeCache[documentCodeInputs]
	agentGuideReader         *uimarkdown.State
	agentGuideCode           string
	agentGuideSlug           string
	agentGuideMarkdown       string
	Pending                  string
	Active                   string
	LastY, Width             float32
	lastPhoneFramed          bool
	moduleHeader             ui.Handle
	moduleSections           []moduleSectionState
	moduleLocale, moduleFont string
}

type moduleSectionState struct {
	box, body                 ui.Handle
	height                    float32
	mounted, active, retained bool
}

type deferredCodeEntry struct {
	ID, Label, Code string
}

type documentCodeInputs struct {
	id, locale, flags string
	indicator         statusIndicatorCodeKey
}

// documentCodeRevision samples the live settings used by the lazy snippets.
// Text editing, clocks and animations do not change their generated source.
func (s *State) documentCodeRevision(entry CatalogEntry, stages []documentStage) (documentCodeInputs, bool) {
	key := documentCodeInputs{id: entry.ID, locale: s.locale}
	var flags strings.Builder
	switch entry.sourceFile {
	case "status_indicator.go":
		d := &s.StatusIndicator
		key.indicator = statusIndicatorCodeKey{state: d.State, reduceMotion: d.ReduceMotion}
	case "button_family.go":
		if entry.ID != "button-loading" {
			return key, false
		}
		for _, stage := range stages {
			d := s.ButtonFamily.Examples[stage.ID]
			var mask byte
			if d != nil {
				mask = documentCodeFlags(d.Disabled, d.Reduced)
			}
			flags.WriteByte(mask)
		}
	case "input_family.go":
		for _, stage := range stages {
			d := s.InputFamily.Examples[stage.ID]
			var mask byte
			if d != nil {
				mask = documentCodeFlags(d.Disabled, d.ReadOnly, d.Invalid, d.Reduced)
			}
			flags.WriteByte(mask)
		}
	default:
		return key, false
	}
	key.flags = flags.String()
	return key, true
}

func documentCodeFlags(values ...bool) byte {
	var flags byte
	for i, value := range values {
		if value {
			flags |= 1 << i
		}
	}
	return flags
}

// documentStageProbe is a test-only hook for automated preview centering verification.
var documentStageProbe func(id string, r ui.Rect)

// documentCatalogEntry breaks the static init cycle between catalogEntries and document stages.
var documentCatalogEntry func(int) CatalogEntry

func init() { documentCatalogEntry = catalogEntry }

type documentExampleOptions struct {
	ID, Label, Code             string
	Preview, Settings, Feedback func()
	Inset                       float32
}

const (
	browserDocWideMeasure    float32 = 1120
	browserModuleMaxMeasure  float32 = 1040
	browserCatalogMaxMeasure float32 = 1360
)

func browserDocumentLayout(available float32, measure MeasureKind) (outerWidth, contentWidth, pad float32) {
	pad = 40
	if available < 720 {
		pad = 20
	} else if available < 1040 {
		pad = 32
	}
	maxContent := exampleMeasure
	if measure == MeasureWide {
		maxContent = browserDocWideMeasure
	}
	outerWidth = min(available, maxContent+2*pad)
	contentWidth = max(float32(0), outerWidth-2*pad)
	return outerWidth, contentWidth, pad
}

func browserModuleLayout(available float32) (outerWidth, contentWidth, pad float32) {
	pad = 40
	if available < 720 {
		pad = 20
	} else if available < 1040 {
		pad = 32
	}
	outerWidth = min(available, browserModuleMaxMeasure+2*pad)
	contentWidth = max(float32(0), outerWidth-2*pad)
	return outerWidth, contentWidth, pad
}

func browserCatalogLayout(available float32) (outerWidth, contentWidth, pad float32) {
	pad = 36
	if available < 720 {
		pad = 20
	}
	outerWidth = min(available, browserCatalogMaxMeasure+2*pad)
	contentWidth = max(float32(0), outerWidth-2*pad)
	return outerWidth, contentWidth, pad
}

func (s *State) activeDocPage() int {
	if s.Browser.HasDocOverride {
		return s.Browser.DocOverridePage
	}
	return s.Page
}

func (s *State) withDocPage(page int, fn func()) {
	prevHas, prevPage := s.Browser.HasDocOverride, s.Browser.DocOverridePage
	s.Browser.HasDocOverride, s.Browser.DocOverridePage = true, page
	defer func() {
		s.Browser.HasDocOverride, s.Browser.DocOverridePage = prevHas, prevPage
	}()
	fn()
}

func (s *State) withModuleStage(page int, fn func()) {
	prevStage := s.Browser.ModuleStageOnly
	s.Browser.ModuleStageOnly = true
	defer func() { s.Browser.ModuleStageOnly = prevStage }()
	s.withDocPage(page, fn)
}

func (s *State) documentStageActive() bool {
	if s.Browser.ModuleStageOnly {
		return s.Mode == "module" && !s.Browser.ModuleStageHidden
	}
	return s.Mode == ""
}

func (s *State) stageActive(c *ui.Context) bool {
	return s.documentStageActive() && !c.WindowHidden()
}

func (s *State) previewStageActive(c *ui.Context) bool {
	if c.WindowHidden() {
		return false
	}
	if s.Browser.ModuleStageOnly {
		return s.Mode == "module" && !s.Browser.ModuleStageHidden
	}
	return s.Mode == "catalog" && !s.Browser.CatalogPreviewHidden
}

// stageClock removes time spent outside a replay's visible stage.
type stageClock struct {
	pausedAt time.Time
	offset   time.Duration
}

func (clock *stageClock) now(now time.Time, active bool) time.Time {
	if !active {
		if clock.pausedAt.IsZero() {
			clock.pausedAt = now
		}
		now = clock.pausedAt
	} else if !clock.pausedAt.IsZero() {
		clock.offset += now.Sub(clock.pausedAt)
		clock.pausedAt = time.Time{}
	}
	return now.Add(-clock.offset)
}

func (s *State) documentStateFor(page int) *documentState {
	if s.Browser.Documents == nil {
		s.Browser.Documents = make(map[int]*documentState)
	}
	if s.Browser.Documents[page] == nil {
		s.Browser.Documents[page] = &documentState{Headings: make(map[string]*ui.Handle), CodeCollapsed: make(map[string]*bool)}
	}
	return s.Browser.Documents[page]
}

func (s *State) documentState() *documentState {
	return s.documentStateFor(s.activeDocPage())
}

func (s *State) moduleDocumentState(modKey string) *documentState {
	if s.Browser.ModuleDocuments == nil {
		s.Browser.ModuleDocuments = make(map[string]*documentState)
	}
	if s.Browser.ModuleDocuments[modKey] == nil {
		s.Browser.ModuleDocuments[modKey] = &documentState{Headings: make(map[string]*ui.Handle), CodeCollapsed: make(map[string]*bool)}
	}
	return s.Browser.ModuleDocuments[modKey]
}

func (d *documentState) heading(id string) *ui.Handle {
	if d.Headings[id] == nil {
		d.Headings[id] = &ui.Handle{}
	}
	return d.Headings[id]
}

func (d *documentState) collapsed(id string) *bool {
	if d.CodeCollapsed[id] == nil {
		collapsed := true
		d.CodeCollapsed[id] = &collapsed
	}
	return d.CodeCollapsed[id]
}

func (s *State) entryContent(entry CatalogEntry) (detail documentDetail, reading []documentReadingSection, isReading bool) {
	if entry.readingSections != nil {
		return documentDetail{}, entry.readingSections(s), true
	}
	if entry.sections != nil {
		return entry.sections(s), nil, false
	}
	page := entry.Index
	return documentDetail{
		Stages: []documentStage{{
			ID:          "example",
			Title:       galleryText(s.locale, "documentSections01"),
			DirectStage: true,
			Preview: func(c *ui.Context, width float32) {
				_, height := c.Size()
				prev := s.Page
				s.Page = page
				defer func() { s.Page = prev }()
				ui.Column(c).FillWidth().Height(max(float32(360), min(float32(680), height-160))).Children(func() {
					s.componentBody(c, componentViewportWidth(page, width, 16), 16, width < 720)
				})
			},
		}},
		Code: browserUsage[entry.Topic],
	}, nil, false
}

func (s *State) activeDocumentContent() (documentDetail, []documentReadingSection, bool) {
	return s.entryContent(catalogEntry(s.Page))
}

func (s *State) documentDetail() documentDetail {
	detail, _, _ := s.activeDocumentContent()
	return detail
}

func documentOutline(detail documentDetail, reading []documentReadingSection, isReading bool) []documentOutlineItem {
	if isReading {
		items := make([]documentOutlineItem, len(reading))
		for i, sec := range reading {
			items[i] = documentOutlineItem{ID: sec.ID, Title: sec.Title}
		}
		return items
	}
	items := make([]documentOutlineItem, len(detail.Stages))
	for i, stage := range detail.Stages {
		items[i] = documentOutlineItem{ID: stage.ID, Title: stage.Title}
	}
	return items
}

func moduleOutline(sections []moduleOverviewSection) []documentOutlineItem {
	items := make([]documentOutlineItem, len(sections))
	for i, sec := range sections {
		items[i] = documentOutlineItem{ID: sec.ID, Title: sec.Title}
	}
	return items
}

func (s *State) moduleSections(modKey string) []moduleOverviewSection {
	entries := browserModuleEntries(modKey)
	if len(entries) == 0 {
		return nil
	}
	sections := make([]moduleOverviewSection, 0, len(entries))
	for _, entry := range entries {
		e := entry
		tocTitle := sidebarLabel(s.locale, e)
		if badge := sidebarBadge(e); badge != "" {
			tocTitle = badge + " · " + tocTitle
		}
		sections = append(sections, moduleOverviewSection{
			ID:    e.ID,
			Title: tocTitle,
			Body: func(c *ui.Context, width float32) {
				stageInset := float32(24)
				if width < 720 {
					stageInset = 12
				}
				stage := ui.Column(c).FillWidth().Padding(28, stageInset).Gap(20).AlignItems(ui.Center).Justify(ui.Center)
				if width >= 600 {
					stage.MinHeight(120)
				}
				stage.Children(func() {
					s.withModuleStage(e.Index, func() {
						if e.Legacy && navigationGroup(e) != pendingGroup {
							s.browserPreview(c, e)
							return
						}
						innerWidth := max(float32(0), width-2*stageInset)
						detail, reading, isReading := s.entryContent(e)
						if isReading {
							for _, sec := range reading {
								c.Key(sec.ID)
								sec.Body(c, innerWidth)
							}
							return
						}
						for _, st := range detail.Stages {
							c.Key(st.ID)
							if st.DirectStage {
								st.Preview(c, innerWidth)
							} else {
								ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Children(func() {
									st.Preview(c, innerWidth)
								})
							}
						}
					})
				})
			},
		})
	}
	return sections
}

func (s *State) trackDocumentScroll(c *ui.Context, d *documentState, width float32, phoneFramed bool, outline []documentOutlineItem) {
	if len(outline) == 0 {
		return
	}
	// Read committed geometry, then schedule one settling frame after scrolling,
	// resizing, or toggling phone framing. No paint callback mutates state.
	viewport := d.Scroll.Bounds(c)
	active := outline[0].ID
	for _, item := range outline {
		r := d.heading(item.ID).Bounds(c)
		if r.H > 0 && r.Y <= viewport.Y+40 {
			active = item.ID
		}
	}
	if d.Scroll.MaxY > 0 && d.Scroll.Y >= d.Scroll.MaxY-1 {
		active = outline[len(outline)-1].ID
	}
	d.Active = active
	if d.LastY != d.Scroll.Y || d.Width != width || d.lastPhoneFramed != phoneFramed {
		d.LastY, d.Width, d.lastPhoneFramed = d.Scroll.Y, width, phoneFramed
		c.After(0)
	}
}

func stylePhonePreviewFrame(c *ui.Context, frame ui.Element) ui.Element {
	tok := theme.TokensOf(c)
	return frame.Width(browserPhonePreviewWidth).MaxWidthPercent(100).
		Background(tok.Surface.Canvas).Border(browserPhonePreviewBorder, tok.Border.Base).Radius(tok.Radius.Panel).Clip()
}

func renderPhonePreviewHeader(c *ui.Context, key string) {
	tok := theme.TokensOf(c)
	ui.Row(c.Key(key)).FillWidth().Padding(6, 12).BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Subtle).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		ui.Text(c, browserPhonePreviewDimension).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Micro).TextColor(tok.Text.Tertiary)
		ui.Text(c, galleryText(c.Locale(), "shellPhonePreview")).FontSize(theme.TokensOf(c).Typography.Micro).TextColor(tok.Text.Tertiary)
	})
}

func documentBreadcrumbButton(c *ui.Context, label string, onClick func()) {
	tok := theme.TokensOf(c)
	b := uibutton.StyleButton(c, ui.Button(c, label), uibutton.Style{
		Variant:      uibutton.Quiet,
		Size:         uibutton.Small,
		ReduceMotion: true,
	}).Height(22).Padding(0, 4).Margin(0, -4).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).TextColor(tok.Text.Tertiary).OnClick(onClick)
	if b.Hovered() {
		b.TextColor(tok.Text.Primary)
	}
}

func (s *State) documentBreadcrumb(c *ui.Context, entry CatalogEntry) {
	group := navigationGroup(entry)
	module := entry.NavigationModule
	tok := theme.TokensOf(c)
	ui.Row(c.Key("document-breadcrumb")).FillWidth().AlignItems(ui.Center).Gap(6).Wrap().Children(func() {
		if group != "" && group != pendingGroup {
			c.Key("crumb-group")
			documentBreadcrumbButton(c, navigationText(c.Locale(), group)+" /", func() {
				s.browserNavigate(-1, group)
			})
		}
		if module != "" && group != pendingGroup {
			modKey := browserModuleKey(group, module)
			c.Key("crumb-module")
			documentBreadcrumbButton(c, navigationText(c.Locale(), module)+" /", func() {
				s.browserNavigateModule(modKey)
			})
		}
		ui.Text(c, entry.Code).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Secondary).Selectable()
	})
}

func (s *State) browserDocument(c *ui.Context, width float32, detail documentDetail, reading []documentReadingSection, isReading bool, outline []documentOutlineItem) {
	d := s.documentState()
	tok := theme.TokensOf(c)
	entry := catalogEntry(s.Page)
	outerWidth, contentWidth, pad := browserDocumentLayout(width, entry.Measure)
	phone := s.phonePreviewActive(width)
	frameSections := phone && entry.customPhoneFrame
	c.Key("document-scroll")
	ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).AlignItems(ui.Center).TrackScroll(&d.Scroll).Children(func() {
		if isReading {
			s.Browser.deferringCode = true
			s.Browser.deferredCode = s.Browser.deferredCode[:0]
			defer func() {
				s.Browser.deferringCode = false
				clear(s.Browser.deferredCode)
				s.Browser.deferredCode = s.Browser.deferredCode[:0]
			}()
		}
		docCol := ui.Column(c.Key("entry:"+entry.ID)).Bind(&s.Browser.detailBody).Width(outerWidth).Padding(20, pad, 72, pad).Gap(36)
		docCol.Children(func() {
			if !entry.Legacy {
				titleSize := float32(32)
				if width < 720 {
					titleSize = 26
				}
				ui.Column(c).FillWidth().Gap(10).Children(func() {
					s.documentBreadcrumb(c, entry)
					ui.Text(c, displayName(c.Locale(), entry)).FontSize(titleSize).FontWeight(600)
				})
			}
			// Keep identical keyed ancestry above sections so ui.Local state survives toggling 390px phone preview.
			stage := ui.Column(c.Key("document-sections-stage")).FillWidth().AlignItems(ui.Center)
			stage.Children(func() {
				frame := ui.Column(c.Key("document-sections-frame")).MinWidth(0)
				if frameSections {
					stylePhonePreviewFrame(c, frame)
				} else {
					frame.FillWidth()
				}
				frame.Children(func() {
					if frameSections {
						renderPhonePreviewHeader(c, "document-phone-header")
					}
					body := ui.Column(c.Key("document-sections-body")).FillWidth().MinWidth(0).Gap(36)
					if frameSections {
						body.Padding(browserPhonePreviewBodyPad)
					}
					body.Children(func() {
						sectionWidth := contentWidth
						if frameSections {
							sectionWidth = min(sectionWidth, browserPhonePreviewInnerWidth)
						} else if phone {
							sectionWidth = min(sectionWidth, browserPhonePreviewWidth)
						}
						if isReading {
							for _, section := range reading {
								c.Key(section.ID)
								container := ui.Column(c).FillWidth().Gap(16)
								container.Children(func() {
									heading := container
									if !section.HeadingInBody {
										heading = ui.Text(c.Key("heading"), section.Title).FontSize(16).FontWeight(600).TextColor(tok.Text.Secondary).Role(ui.RoleHeading)
									}
									heading.Bind(d.heading(section.ID))
									if d.Pending == section.ID {
										heading.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollStart})
										d.Pending = ""
									}
									if documentStageProbe != nil {
										secBox := ui.Column(c.Key("sec-probe")).FillWidth()
										h := ui.Local(secBox, "sec-h", func() ui.Handle { return ui.Handle{} })
										secBox.Bind(h)
										secBox.Children(func() { section.Body(c, sectionWidth) })
										if r := h.Bounds(c); r.W > 0 && r.H > 0 {
											documentStageProbe("section:"+section.ID, r)
										}
									} else {
										section.Body(c, sectionWidth)
									}
								})
							}
							return
						}
						for _, st := range detail.Stages {
							c.Key(st.ID)
							container := ui.Column(c).FillWidth().Gap(16)
							container.Children(func() {
								heading := container
								if !st.HeadingInBody {
									heading = ui.Text(c.Key("heading"), st.Title).FontSize(16).FontWeight(600).TextColor(tok.Text.Secondary).Role(ui.RoleHeading)
								}
								heading.Bind(d.heading(st.ID))
								if d.Pending == st.ID {
									heading.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollStart})
									d.Pending = ""
								}
								if documentStageProbe != nil {
									secBox := ui.Column(c.Key("sec-probe")).FillWidth()
									h := ui.Local(secBox, "sec-h", func() ui.Handle { return ui.Handle{} })
									secBox.Bind(h)
									secBox.Children(func() { s.renderDocumentStage(c, st, sectionWidth) })
									if r := h.Bounds(c); r.W > 0 && r.H > 0 {
										documentStageProbe("section:"+st.ID, r)
									}
								} else {
									s.renderDocumentStage(c, st, sectionWidth)
								}
							})
						}
					})
				})
			})
			if isReading {
				s.renderReadingFooter(c, entry)
			} else {
				s.renderDocumentFooter(c, entry, detail)
			}
		})
	})
	s.trackDocumentScroll(c, d, width, frameSections, outline)
}

func (s *State) renderDocumentDetail(c *ui.Context, detail documentDetail, width float32) {
	for _, st := range detail.Stages {
		c.Key(st.ID)
		ui.Column(c).FillWidth().Gap(14).Children(func() {
			if !st.HeadingInBody {
				ui.Text(c, st.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
			}
			s.renderDocumentStage(c, st, width)
		})
	}
}

func (s *State) browserModuleDocument(c *ui.Context, modKey string, width float32, sections []moduleOverviewSection) {
	entries := browserModuleEntries(modKey)
	if len(entries) == 0 {
		return
	}
	group, module := splitBrowserModuleKey(modKey)
	d := s.moduleDocumentState(modKey)
	c.Key("module-scroll:" + modKey)
	outerWidth, contentWidth, pad := browserModuleLayout(width)
	tok := theme.TokensOf(c)

	const topPad, gap, overscan = float32(24), float32(44), float32(200)
	if len(d.moduleSections) != len(sections) {
		d.moduleSections = make([]moduleSectionState, len(sections))
	}
	stableLayout := width == d.Width && c.Locale() == d.moduleLocale && c.Theme().Font == d.moduleFont
	d.moduleLocale, d.moduleFont = c.Locale(), c.Theme().Font
	headerHeight := d.moduleHeader.Bounds(c).H
	if headerHeight <= 0 {
		headerHeight = 56
	}
	start := topPad + headerHeight + gap
	viewport := d.Scroll.Bounds(c)
	viewportHeight := viewport.H
	if viewportHeight <= 0 {
		_, h := c.Size()
		viewportHeight = max(1, h-browserToolbarHeight-44)
	}
	scrollY := d.Scroll.Y
	pending := d.Pending
	heightsChanged := false
	for i := range d.moduleSections {
		slot := &d.moduleSections[i]
		height := slot.height
		if !stableLayout {
			height = 0
		} else if slot.mounted {
			if measured := slot.box.Bounds(c).H; measured > 0 {
				height = measured
			}
		}
		if height <= 0 {
			height = estimatedModuleSectionHeight(entries[i])
		}
		heightsChanged = heightsChanged || height != slot.height
		slot.height = height
	}
	// Bring a contents target into the window before building. Its native
	// ScrollIntoView below aligns the heading using the committed layout.
	if pending != "" {
		y := start
		for i, section := range sections {
			if section.ID == pending {
				scrollY = y
				break
			}
			y += d.moduleSections[i].height + gap
		}
	}
	end := start
	for i := range d.moduleSections {
		end += d.moduleSections[i].height + gap
	}
	scrollY = min(scrollY, max(0, end-gap+44-viewportHeight))
	if pending != "" {
		// MyGo can rebuild while closing the contents drawer before it
		// commits ScrollIntoView. Keep the target in the incoming viewport.
		d.Scroll.Y = scrollY
	}
	windowTop, windowBottom := scrollY-overscan, scrollY+viewportHeight+overscan

	ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).AlignItems(ui.Center).TrackScroll(&d.Scroll).Children(func() {
		ui.Column(c).Width(outerWidth).Padding(topPad, pad, 64, pad).Gap(gap).Children(func() {
			modTitleSize := float32(30)
			if width < 720 {
				modTitleSize = 24
			}
			ui.Column(c.Key("module-header")).Bind(&d.moduleHeader).FillWidth().Gap(8).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
					documentBreadcrumbButton(c, navigationText(c.Locale(), group)+" /", func() {
						s.browserNavigate(-1, group)
					})
				})
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Wrap().Children(func() {
					ui.Text(c, navigationText(c.Locale(), module)).FontSize(modTitleSize).FontWeight(600)
					ui.Row(c).Padding(3, 10).Radius(theme.RadiusPill).Background(tok.Surface.Base).Border(theme.BorderWidthBase, tok.Border.Subtle).Children(func() {
						ui.Text(c, galleryText(c.Locale(), "moduleFormCount", map[string]any{"count": len(entries)})).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).TextColor(tok.Text.Tertiary)
					})
				})
			})

			y := start
			active := sections[0].ID
			for i, section := range sections {
				entry, slot := entries[i], &d.moduleSections[i]
				sectionTop := y
				y += slot.height + gap
				if sectionTop <= scrollY+40 || section.ID == d.Pending {
					active = section.ID
				}
				slot.retained = slot.retained || (moduleRetainsNativeState(entry) && slot.body.FocusWithin(c))
				visible := section.ID == pending || (sectionTop <= windowBottom && sectionTop+slot.height >= windowTop)
				inViewport := section.ID == pending || (sectionTop <= scrollY+viewportHeight && sectionTop+slot.height >= scrollY)
				wasActive := slot.active
				if wasActive && !inViewport {
					s.pauseModulePlayback(entry, c.Now())
				}
				slot.mounted, slot.active = visible, inViewport
				if !wasActive && inViewport {
					s.resumeModulePlayback(c, entry)
				}

				body := func() {
					ui.Column(c.Key("module-body")).Bind(&slot.body).Hidden(!visible).FillWidth().Children(func() {
						previous := s.Browser.ModuleStageHidden
						s.Browser.ModuleStageHidden = !inViewport
						defer func() { s.Browser.ModuleStageHidden = previous }()
						section.Body(c, contentWidth)
					})
				}
				container := ui.Column(c.Key(section.ID)).FillWidth().Gap(14).Bind(&slot.box)
				if i > 0 {
					container.Padding(28, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline)
				}
				if !visible {
					container.Height(slot.height).Shrink(0)
					if slot.retained {
						container.Children(body)
					}
					continue
				}
				container.Children(func() {
					row := ui.Row(c.Key("module-heading")).FillWidth().AlignItems(ui.Center).Gap(10).Wrap()
					if d.Pending == section.ID {
						row.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollStart})
						d.Pending = ""
					}
					row.Children(func() {
						c.Key("heading")
						name := displayName(c.Locale(), entry)
						uibutton.StyleButton(c, ui.Button(c, name).Tooltip(name), uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Small, ReduceMotion: true}).
							MinWidth(0).Justify(ui.Start).Padding(0, 6).Margin(0, 0, 0, -6).Height(28).
							FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600).TextColor(tok.Text.Primary).
							OnClick(func() { s.browserNavigateReference(entry) })
						if entry.Code != "" {
							ui.Row(c).Padding(2, 8).Radius(tok.Radius.Panel).Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline).Children(func() {
								ui.Text(c, entry.Code).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(11).TextColor(tok.Text.Tertiary).Selectable()
							})
						}
						ui.Box(c).Grow(1)
						c.Key("open-single")
						uibutton.Button(c, galleryText(c.Locale(), "moduleOpenForm"), uibutton.Options{
							EndIcon: icons.ArrowRight(),
							Style:   uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Small},
						}).TextColor(tok.Text.Secondary).OnClick(func() { s.browserNavigateReference(entry) })
					})
					body()
				})
			}
			if pending == "" && d.Scroll.MaxY > 0 && d.Scroll.Y >= d.Scroll.MaxY-1 {
				active = sections[len(sections)-1].ID
			}
			d.Active = active
		})
	})
	if heightsChanged || d.LastY != d.Scroll.Y || !stableLayout {
		d.LastY, d.Width = d.Scroll.Y, width
		c.After(0)
	}
}

func estimatedModuleSectionHeight(entry CatalogEntry) float32 {
	switch entry.Topic {
	case "code-editor", "diff-viewer", "markdown-reader":
		return 440
	}
	return max(180, catalogPreviewHeight(entry)+100)
}

func moduleRetainsNativeState(entry CatalogEntry) bool {
	switch entry.Topic {
	case "code-editor", "diff-viewer", "markdown-reader",
		"inline-edit", "code-block", "file-tree",
		"input", "textarea", "picker", "tabs":
		return true
	}
	return false
}

func (s *State) detailRetainsInFlight(entry CatalogEntry) bool {
	if isUndoButton(entry.ID) {
		if d := s.ButtonFamily.Examples[entry.ID]; d != nil && (d.UndoTicket != 0 || d.Undo.Phase() != uibutton.UndoIdle) {
			return true
		}
	}
	return false
}

func (s *State) pauseDetailPlayback(entry CatalogEntry, now time.Time) {
	switch entry.ID {
	case "tool-call":
		s.toolCall.overviewClock.now(now, false)
	case "tool-call-story":
		s.toolCall.story.clock.now(now, false)
		s.toolCall.story.lastTick = time.Time{}
	case "tool-call-question-story":
		s.toolCall.questionStory.clock.now(now, false)
		s.toolCall.questionStory.lastTick = time.Time{}
	case "tool-call-groups":
		s.toolCall.group.clock.now(now, false)
	case "tool-call-effects":
		s.toolCall.effects.clock.now(now, false)
	case composerToolbarID:
		s.Composers.ToolbarForm.pauseCompaction(now)
	case composerConversationID:
		s.Composers.ConversationForm.toolbar.pauseCompaction(now)
		s.Composers.ConversationForm.tray.advanceTurnClock(now, false)
	case composerOrchestrationID:
		s.Composers.OrchestrationForm.composerTopTray.advanceTurnClock(now, false)
	}
	if i := inlineEditIndex(entry.ID); i >= 0 {
		if d := s.InlineEdits.Forms[i]; d != nil && d.Pending != nil {
			d.Pending.Clock.now(now, false)
		}
	}
	if i := markdownReaderIndex(entry.ID); i >= 0 {
		if d := s.MarkdownReaders.Forms[i]; d != nil && d.Running && d.PausedAt.IsZero() {
			d.PausedAt = now
		}
	}
}

func (s *State) pauseModulePlayback(entry CatalogEntry, now time.Time) {
	if d := s.toolCallModule; d != nil {
		switch entry.ID {
		case "tool-call":
			d.overviewClock.now(now, false)
		case "tool-call-story":
			d.story.clock.now(now, false)
			d.story.lastTick = time.Time{}
		case "tool-call-question-story":
			d.questionStory.clock.now(now, false)
			d.questionStory.lastTick = time.Time{}
		case "tool-call-groups":
			d.group.clock.now(now, false)
		case "tool-call-effects":
			d.effects.clock.now(now, false)
		}
	}
	if i := inlineEditIndex(entry.ID); i >= 0 {
		if d := s.InlineEdits.Modules[i]; d != nil && d.Pending != nil {
			d.Pending.Clock.now(now, false)
		}
	}
	if i := markdownReaderIndex(entry.ID); i >= 0 {
		if d := s.MarkdownReaders.Modules[i]; d != nil && d.Running && d.PausedAt.IsZero() {
			d.PausedAt = now
		}
	}
	switch entry.ID {
	case composerToolbarID:
		s.Composers.ToolbarModule.pauseCompaction(now)
	case composerConversationID:
		s.Composers.ConversationModule.toolbar.pauseCompaction(now)
		s.Composers.ConversationModule.tray.advanceTurnClock(now, false)
	case composerOrchestrationID:
		s.Composers.OrchestrationModule.composerTopTray.advanceTurnClock(now, false)
	}
}

func (s *State) resumeModulePlayback(c *ui.Context, entry CatalogEntry) {
	if s.closed || !c.WindowActive() || c.WindowHidden() || s.Browser.OriginalSizeOpen {
		return
	}
	var tray *composerTopTray
	switch entry.ID {
	case composerConversationID:
		tray = &s.Composers.ConversationModule.tray
	case composerOrchestrationID:
		tray = &s.Composers.OrchestrationModule.composerTopTray
	default:
		return
	}
	if wait := tray.advanceTurnClock(c.Now(), true); wait > 0 {
		c.After(wait)
	}
}

func (s *State) moduleSectionActive(modKey, entryID string) bool {
	if s.Mode != "module" || s.Browser.OriginalSizeOpen || s.Browser.Module != modKey {
		return false
	}
	d := s.Browser.ModuleDocuments[modKey]
	if d == nil {
		return false
	}
	entries := browserModuleEntries(modKey)
	if len(entries) != len(d.moduleSections) {
		return false
	}
	for i, entry := range entries {
		if entry.ID == entryID {
			return d.moduleSections[i].active
		}
	}
	return false
}

func (s *State) activeContentsState() *documentState {
	if s.Mode == "module" {
		return s.moduleDocumentState(s.Browser.Module)
	}
	return s.documentState()
}

func (s *State) browserContents(c *ui.Context, outline []documentOutlineItem) {
	d := s.activeContentsState()
	tok := theme.TokensOf(c)
	black := tok.Mode == theme.AppearanceBlack
	for _, section := range outline {
		c.Key(section.ID)
		current := section.ID == d.Active
		button := uibutton.StyleButton(c, ui.Button(c, section.Title), uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Small, ReduceMotion: true}).
			Label(galleryText(c.Locale(), "browserContents01", map[string]any{"section": section.Title})).FillWidth().MinWidth(0).Justify(ui.Start).Height(36).Padding(8, 12)
		if black {
			button.AccessSelected(current)
			if current {
				rtl := c.Direction() == ui.RightToLeft
				mark := tok.Text.Tertiary
				button.Background(tok.Surface.Canvas).TextColor(tok.Text.Primary).Draw(func(p *ui.Painter, r ui.Rect) {
					x := r.X + 4
					if rtl {
						x = r.X + r.W - 6
					}
					p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-16)/2, W: 2, H: 16}, mark, 0)
				})
			}
		} else {
			button.Selected(current)
			if current {
				button.Background(tok.Selection.Surface).TextColor(tok.Action.InlineText)
			}
		}
		button.OnClick(func() {
			d.Pending = section.ID
			s.Browser.InfoOpen = false
		})
	}
}

func documentCodeButton(c *ui.Context, icon *ui.SVG, label string, positive bool) ui.Element {
	tok := theme.TokensOf(c)
	b := uibutton.StyleButton(c, ui.Button(c, ""), uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Small, ReduceMotion: true}).
		Height(26).Padding(0, 9).Gap(5).Radius(tok.Radius.Control)
	fg := tok.Text.Secondary
	edge := tok.Border.Subtle
	bg := tok.Surface.Base.Alpha(.55)
	if positive {
		fg = tok.Status.Success.Text
		edge = tok.Status.Success.Border
		bg = tok.Status.Success.Surface
	}
	if !b.IsDisabled() {
		if b.Pressed() {
			bg = tok.Surface.Pressed
			fg = tok.Text.Primary
		} else if b.Hovered() {
			bg = tok.Surface.Hover
			if !positive {
				fg = tok.Text.Primary
			}
		}
	}
	b.Background(bg).TextColor(fg).Border(theme.BorderWidthBase, edge).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500)
	b.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(13, 13).AccessHidden(true)
		}
		ui.Text(c, label).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).SingleLine()
	})
	return b
}

type documentFooterRowSpec struct {
	ID             string
	Title          string
	Subtitle       string
	ExampleLabel   string
	CopyLabelKey   string
	ExpandLabelKey string
	CollapseKey    string
	CopyTarget     string
	CopyPayload    func() string
	ExpandedBody   func(*ui.Context)
	Trailing       func(*ui.Context)
}

func (s *State) renderDocumentFooterRow(c *ui.Context, spec documentFooterRowSpec) {
	d := s.documentState()
	tok := theme.TokensOf(c)
	collapsed := d.collapsed(spec.ID)
	copyKey := spec.CopyLabelKey
	if spec.CopyPayload != nil && d.copyID == spec.ID && d.copyResultKey != "" {
		currentTarget := spec.CopyTarget
		if currentTarget == "" {
			currentTarget = spec.CopyPayload()
		}
		if d.copyTarget == currentTarget {
			copyKey = d.copyResultKey
		}
	}
	ui.Column(c.Key("footer-row:" + spec.ID)).FillWidth().MinWidth(0).Gap(12).Children(func() {
		ui.Row(c.Key("header:" + spec.ID)).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, spec.Title).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Tertiary)
			if spec.Subtitle != "" {
				ui.Text(c, "·").FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
				ui.Text(c, spec.Subtitle).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
			}
			ui.Box(c).Grow(1)
			if spec.Trailing != nil {
				spec.Trailing(c)
				return
			}
			if spec.CopyPayload != nil {
				copyIcon := icons.Copy()
				switch copyKey {
				case "documentCodeCopied":
					copyIcon = icons.Check()
				case "documentCodeCopyFailed":
					copyIcon = icons.TriangleAlert()
				}
				copyText := galleryText(c.Locale(), copyKey)
				c.Key("copy")
				documentCodeButton(c, copyIcon, copyText, copyKey == "documentCodeCopied").
					Label(galleryText(c.Locale(), "codeAction", map[string]any{"action": copyText, "example": spec.ExampleLabel})).
					OnClick(func() {
						payload := spec.CopyPayload()
						target := spec.CopyTarget
						if target == "" {
							target = payload
						}
						d.copyAttempt++
						s.Browser.copyEpoch++
						attempt, epoch := d.copyAttempt, s.Browser.copyEpoch
						d.copyID, d.copyTarget, d.copyResultKey = spec.ID, target, ""
						c.WriteClipboardThen(payload, func(err error) {
							if d.copyAttempt != attempt || s.Browser.copyEpoch != epoch {
								return
							}
							if err != nil {
								d.copyResultKey = "documentCodeCopyFailed"
							} else {
								d.copyResultKey = "documentCodeCopied"
							}
						})
					})
			}
			if spec.ExpandedBody != nil {
				toggleKey := spec.CollapseKey
				toggleIcon := icons.ChevronUp()
				if *collapsed {
					toggleKey = spec.ExpandLabelKey
					toggleIcon = icons.ChevronDown()
				}
				toggleText := galleryText(c.Locale(), toggleKey)
				c.Key("toggle")
				documentCodeButton(c, toggleIcon, toggleText, false).
					Expanded(!*collapsed).
					Label(galleryText(c.Locale(), "codeAction", map[string]any{"action": toggleText, "example": spec.ExampleLabel})).
					OnClick(func() { *collapsed = !*collapsed })
			}
		})
		if spec.ExpandedBody != nil && !*collapsed {
			spec.ExpandedBody(c)
		}
	})
}

func (s *State) renderAgentGuideRow(c *ui.Context, entry CatalogEntry) {
	d := s.documentState()
	tok := theme.TokensOf(c)
	title := galleryText(c.Locale(), "documentAgentGuideTitle")
	exampleLabel := entry.Code + " · " + title
	targetKey := entry.Code + "\x00" + entry.Guide
	s.renderDocumentFooterRow(c, documentFooterRowSpec{
		ID:             "agent-guide",
		Title:          title,
		ExampleLabel:   exampleLabel,
		CopyLabelKey:   "documentAgentGuideCopy",
		ExpandLabelKey: "documentAgentGuideExpand",
		CollapseKey:    "documentAgentGuideCollapse",
		CopyTarget:     targetKey,
		CopyPayload: func() string {
			return formatAgentGuidePayload(entry)
		},
		ExpandedBody: func(c *ui.Context) {
			if d.agentGuideReader == nil {
				d.agentGuideReader = &uimarkdown.State{}
			}
			if d.agentGuideCode != entry.Code || d.agentGuideSlug != entry.Guide || d.agentGuideMarkdown == "" {
				d.agentGuideCode = entry.Code
				d.agentGuideSlug = entry.Guide
				d.agentGuideMarkdown = formatAgentGuidePayload(entry)
			}
			box := ui.Column(c.Key("agent-guide-body")).FillWidth().MinWidth(0).
				Padding(16, 18).Background(tok.Surface.Inset).Radius(tok.Radius.Control).Clip()
			box.Children(func() {
				uimarkdown.MarkdownReader(c, d.agentGuideReader, d.agentGuideMarkdown, uimarkdown.MarkdownReaderOptions{
					Style:      s.codeStyle,
					HideHeader: true,
				})
			})
		},
	})
}

func (s *State) renderDocumentFooter(c *ui.Context, entry CatalogEntry, detail documentDetail) {
	if s.Browser.captureExampleCode != nil {
		if code := detail.resolveCode(); code != "" {
			s.Browser.captureExampleCode(code)
		}
		return
	}
	d := s.documentState()
	resolveCode := func() string {
		if detail.BuildCode == nil {
			return detail.Code
		}
		if key, ok := s.documentCodeRevision(entry, detail.Stages); ok {
			return d.goCode.get(key, detail.BuildCode)
		}
		return detail.BuildCode()
	}
	tok := theme.TokensOf(c)
	ui.Column(c.Key("document-footer")).FillWidth().Padding(20, 0, 0, 0).Gap(14).
		BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline).Children(func() {
		s.renderAgentGuideRow(c, entry)
		ui.Box(c).FillWidth().Height(1).Background(tok.Border.Hairline).AccessHidden(true)
		exampleLabel := entry.Code + " · Go"
		if detail.hasCode() {
			s.renderDocumentFooterRow(c, documentFooterRowSpec{
				ID:             "go-code",
				Title:          "Go",
				ExampleLabel:   exampleLabel,
				CopyLabelKey:   "documentCodeCopy",
				ExpandLabelKey: "documentCode01",
				CollapseKey:    "documentCode02",
				CopyPayload:    resolveCode,
				ExpandedBody: func(c *ui.Context) {
					code := resolveCode()
					ui.Column(c.Key("go-code-body")).FillWidth().MinWidth(0).Gap(12).Children(func() {
						s.renderSyntaxSnippet(c, "go-code", code)
						s.documentLink(c, entry)
					})
				},
			})
		} else {
			s.renderDocumentFooterRow(c, documentFooterRowSpec{
				ID:           "go-code",
				Title:        "Go",
				ExampleLabel: exampleLabel,
				Trailing: func(c *ui.Context) {
					s.documentLink(c, entry)
				},
			})
		}
	})
}

func (s *State) renderReadingFooter(c *ui.Context, entry CatalogEntry) {
	tok := theme.TokensOf(c)
	ui.Column(c.Key("document-footer")).FillWidth().Padding(20, 0, 0, 0).Gap(14).
		BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline).Children(func() {
		s.renderAgentGuideRow(c, entry)
		if len(s.Browser.deferredCode) > 0 {
			ui.Box(c).FillWidth().Height(1).Background(tok.Border.Hairline).AccessHidden(true)
			multi := len(s.Browser.deferredCode) > 1
			for _, item := range s.Browser.deferredCode {
				subtitle := ""
				if multi {
					subtitle = item.Label
				}
				s.renderDocumentCode(c, item.ID, item.Label, subtitle, item.Code)
			}
		}
		ui.Box(c).FillWidth().Height(1).Background(tok.Border.Hairline).AccessHidden(true)
		s.documentLink(c, entry)
	})
}

func (s *State) renderSyntaxSnippet(c *ui.Context, id, snippet string) {
	tok := theme.TokensOf(c)
	box := ui.Column(c.Key("syntax:" + id)).FillWidth().MinWidth(0).Background(tok.Surface.Inset).Radius(tok.Radius.Control).Clip()
	syntax := *ui.Local(box, "usage-syntax", func() *usageSyntax {
		x := &usageSyntax{}
		x.Reader.Native.CodeBlock = func(c *ui.Context, b *markdown.CodeBlockView) { b.Body(c) }
		return x
	})
	syntax.set(snippet)
	box.Children(func() {
		uimarkdown.MarkdownReader(c, &syntax.Reader, syntax.Markdown, uimarkdown.MarkdownReaderOptions{Style: s.codeStyle, HideHeader: true})
	})
}

func (s *State) documentCode(c *ui.Context, id, label, snippet string) {
	s.renderDocumentCode(c, id, label, "", snippet)
}

func (s *State) renderDocumentCode(c *ui.Context, id, label, subtitle, snippet string) {
	if snippet == "" {
		return
	}
	if s.Browser.captureExampleCode != nil {
		s.Browser.captureExampleCode(snippet)
		return
	}
	s.renderDocumentFooterRow(c, documentFooterRowSpec{
		ID:             id,
		Title:          "Go",
		Subtitle:       subtitle,
		ExampleLabel:   label,
		CopyLabelKey:   "documentCodeCopy",
		ExpandLabelKey: "documentCode01",
		CollapseKey:    "documentCode02",
		CopyTarget:     snippet,
		CopyPayload:    func() string { return snippet },
		ExpandedBody: func(c *ui.Context) {
			s.renderSyntaxSnippet(c, id, snippet)
		},
	})
}

// documentExampleInset is the shared content edge of related example regions.
// Nested code keeps its own reading padding inside that aligned surface.
const documentExampleInset = theme.SpaceSection

// documentTextButton aligns a bare text action with its reading-flow anchor.
// Ordinary button padding stays with the public button; this frame-owned form
// retains the native small height and a minimum pointer target width.
func documentTextButton(c *ui.Context, label string, align ui.Align) ui.Element {
	return uibutton.Button(c, label, uibutton.Options{Style: uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Small}}).
		Padding(0).BorderWidth(0).MinWidth(uibutton.Large.Height()).AlignSelf(ui.Start).Justify(align)
}

func (s *State) renderDocumentStage(c *ui.Context, st documentStage, width float32) {
	if s.Browser.ModuleStageOnly {
		c.Key(st.ID)
		if st.DirectStage {
			st.Preview(c, width)
		} else {
			ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Children(func() { st.Preview(c, width) })
		}
		return
	}
	if st.DirectStage {
		c.Key(st.ID)
		ui.Column(c).FillWidth().Gap(20).Children(func() {
			if st.OriginalSizeKey != "" && s.ComponentsOnly && s.Mode == "" {
				s.originalSizeAction(c, st.OriginalSizeKey)
			}
			st.Preview(c, width)
			s.renderStageControls(c, st.Settings, st.Feedback)
		})
		return
	}
	inset := st.Inset
	if inset <= 0 {
		inset = documentExampleInset
	}
	c.Key(st.ID)
	ui.Column(c).FillWidth().Gap(20).Children(func() {
		if st.OriginalSizeKey != "" && s.ComponentsOnly && s.Mode == "" {
			s.originalSizeAction(c, st.OriginalSizeKey)
		}
		c.Key("preview")
		w, _ := c.Size()
		phone := s.phonePreviewActive(w) && !documentCatalogEntry(s.activeDocPage()).customPhoneFrame
		stageBox := ui.Column(c).FillWidth().AlignItems(ui.Center).Justify(ui.Center)
		if documentStageProbe != nil {
			h := ui.Local(stageBox, "stage-probe", func() ui.Handle { return ui.Handle{} })
			stageBox.Bind(h)
			if r := h.Bounds(c); r.W > 0 && r.H > 0 {
				documentStageProbe(st.ID, r)
			}
		}
		if phone {
			stageBox.Padding(24, inset)
		} else if w >= 600 {
			stageBox.Padding(36, inset).MinHeight(180)
		} else {
			stageBox.Padding(20, inset)
		}
		stageBox.Children(func() {
			// Keep identical keyed ancestry above st.Preview in both modes so ui.Local specimen state survives toggling.
			frame := ui.Column(c.Key("preview-frame")).MinWidth(0)
			if phone {
				stylePhonePreviewFrame(c, frame)
			} else {
				frame.FillWidth().AlignItems(ui.Center)
			}
			frame.Children(func() {
				if phone {
					renderPhonePreviewHeader(c, "phone-header")
				}
				body := ui.Column(c.Key("preview-body")).FillWidth().MinWidth(0)
				if phone {
					body.Padding(browserPhonePreviewBodyPad)
				} else {
					body.AlignItems(ui.Center)
				}
				body.Children(func() { st.Preview(c, width) })
			})
		})
		s.renderStageControls(c, st.Settings, st.Feedback)
	})
}

func (s *State) renderStageControls(c *ui.Context, settingsFn, feedbackFn func(*ui.Context)) {
	tok := theme.TokensOf(c)
	if settingsFn != nil {
		c.Key("settings")
		ui.Column(c).FillWidth().Padding(16, 0, 0, 0).Gap(12).BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline).Children(func() {
			ui.Text(c, galleryText(c.Locale(), "documentExample01")).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
			settingsFn(c)
		})
	}
	if feedbackFn != nil {
		c.Key("feedback")
		ui.Column(c).FillWidth().Padding(12, 0, 0, 0).Gap(8).BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline).Children(func() {
			ui.Text(c, galleryText(c.Locale(), "documentExample02")).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
			feedbackFn(c)
		})
	}
}

// documentExample renders an interactive specimen inside reading-page sections
// (DesignFoundation-01..04). Ordinary component pages use typed documentStage.
func (s *State) documentExample(c *ui.Context, o documentExampleOptions) {
	var settingsFn, feedbackFn func(*ui.Context)
	if o.Settings != nil {
		settingsFn = func(*ui.Context) { o.Settings() }
	}
	if o.Feedback != nil {
		feedbackFn = func(*ui.Context) { o.Feedback() }
	}
	s.renderDocumentStage(c, documentStage{
		ID:       o.ID,
		Title:    o.Label,
		Inset:    o.Inset,
		Preview:  func(*ui.Context, float32) { o.Preview() },
		Settings: settingsFn,
		Feedback: feedbackFn,
	}, 0)
	if s.Browser.ModuleStageOnly || o.Code == "" {
		return
	}
	if s.Browser.deferringCode {
		s.Browser.deferredCode = append(s.Browser.deferredCode, deferredCodeEntry{ID: o.ID, Label: o.Label, Code: o.Code})
		return
	}
	tok := theme.TokensOf(c)
	bottomPad := float32(16)
	if *s.documentState().collapsed(o.ID) {
		bottomPad = 12
	}
	c.Key("code")
	ui.Column(c).FillWidth().Padding(12, 0, bottomPad, 0).Gap(10).BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline).Children(func() {
		s.documentCode(c, o.ID, o.Label, o.Code)
	})
}

func (s *State) sourceRef() string {
	if s.PreviewCommit != "" {
		return s.PreviewCommit
	}
	return "main"
}

// Reuse the current source link across redraws and locale changes.
func (s *State) documentTarget(entry CatalogEntry) string {
	ref := s.sourceRef()
	b := &s.Browser
	if b.DocumentSourceURL == "" || b.DocumentSourceRef != ref || b.DocumentSourceFile != entry.sourceFile {
		b.DocumentSourceRef, b.DocumentSourceFile = ref, entry.sourceFile
		b.DocumentSourceURL = repositoryURL + "/blob/" + ref + "/internal/gallery/" + entry.sourceFile
	}
	return b.DocumentSourceURL
}

func (s *State) documentLink(c *ui.Context, entry CatalogEntry) {
	c.Key("document-source")
	link.Link(c, galleryText(c.Locale(), "documentLink01"), s.documentTarget(entry),
		link.Options{Underline: true, External: true})
}

// browserStageSurface resolves the semantic stage backing across light, dark,
// and OLED black appearances.
func browserStageSurface(tok theme.Tokens) ui.Color {
	switch tok.Mode {
	case theme.AppearanceBlack:
		return tok.Surface.Canvas
	case theme.AppearanceDark:
		return tok.Surface.Subtle
	default:
		return tok.Surface.Raised
	}
}

// One current snippet wrapper per mounted code section. The original remains the
// source of the existing full-copy action; native selection copies rendered code.
type usageSyntax struct {
	Reader           uimarkdown.State
	Source, Markdown string
	Ready            bool
}

func (s *usageSyntax) set(source string) {
	if s.Ready && s.Source == source {
		return
	}
	longest, run := 0, 0
	for _, r := range source {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	fence := strings.Repeat("`", max(3, longest+1))
	newline := ""
	if !strings.HasSuffix(source, "\n") {
		newline = "\n"
	}
	s.Source, s.Markdown, s.Ready = source, fence+"go\n"+source+newline+fence+"\n", true
}
