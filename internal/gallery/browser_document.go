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

type documentSection struct {
	ID, Title     string
	HeadingInBody bool
	Body          func(*ui.Context, float32)
	Reuse         []documentReuse
}

type documentState struct {
	Scroll                   ui.ScrollState
	Headings                 map[string]*ui.Handle
	CodeCollapsed            map[string]*bool
	copyID                   string
	copyCode                 string
	copyResultKey            string
	copyAttempt              uint64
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

// documentStageProbe is a test-only hook for automated preview centering verification.
var documentStageProbe func(id string, r ui.Rect)

type documentExampleOptions struct {
	ID, Label, Code             string
	Preview, Settings, Feedback func()
	Inset                       float32
}

type documentReuse struct {
	Code, DescriptionKey string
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

func (s *State) entrySections(entry CatalogEntry) []documentSection {
	if entry.sections != nil {
		return entry.sections(s)
	}
	page := entry.Index
	// Retained examples keep their original body and its local scrolling.
	// Only the surrounding document and usage placement change here.
	return []documentSection{
		{ID: "example", Title: galleryText(s.locale, "documentSections01"), Body: func(c *ui.Context, width float32) {
			_, height := c.Size()
			prev := s.Page
			s.Page = page
			defer func() { s.Page = prev }()
			ui.Column(c).FillWidth().Height(max(float32(360), min(float32(680), height-160))).Children(func() {
				s.componentBody(c, componentViewportWidth(page, width, 16), 16, width < 720)
			})
		}},
		{ID: "usage", Title: galleryText(s.locale, "documentSections02"), Body: func(c *ui.Context, width float32) {
			s.documentCode(c, "usage", galleryText(c.Locale(), "documentSections03"), browserUsage[entry.Topic])
		}},
	}
}

func (s *State) documentSections() []documentSection {
	return s.entrySections(catalogEntry(s.Page))
}

func (s *State) moduleSections(modKey string) []documentSection {
	entries := browserModuleEntries(modKey)
	if len(entries) == 0 {
		return nil
	}
	sections := make([]documentSection, 0, len(entries))
	for _, entry := range entries {
		e := entry
		tocTitle := sidebarLabel(s.locale, e)
		if badge := sidebarBadge(e); badge != "" {
			tocTitle = badge + " · " + tocTitle
		}
		sections = append(sections, documentSection{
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
						for _, sec := range s.entrySections(e) {
							if sec.ID == "contract" || sec.ID == "api" || (stepperIndex(e.ID) >= 0 && sec.ID == "updates") {
								continue
							}
							c.Key(sec.ID)
							sec.Body(c, max(float32(0), width-2*stageInset))
						}
					})
				})
			},
		})
	}
	return sections
}

func (s *State) trackDocumentScroll(c *ui.Context, d *documentState, width float32, phoneFramed bool, sections []documentSection) {
	if len(sections) == 0 {
		return
	}
	// Read committed geometry, then schedule one settling frame after scrolling,
	// resizing, or toggling phone framing. No paint callback mutates state.
	viewport := d.Scroll.Bounds(c)
	active := sections[0].ID
	for _, section := range sections {
		r := d.heading(section.ID).Bounds(c)
		if r.H > 0 && r.Y <= viewport.Y+40 {
			active = section.ID
		}
	}
	if d.Scroll.MaxY > 0 && d.Scroll.Y >= d.Scroll.MaxY-1 {
		active = sections[len(sections)-1].ID
	}
	d.Active = active
	if d.LastY != d.Scroll.Y || d.Width != width || d.lastPhoneFramed != phoneFramed {
		d.LastY, d.Width, d.lastPhoneFramed = d.Scroll.Y, width, phoneFramed
		c.After(0)
	}
}

func stylePhonePreviewFrame(c *ui.Context, frame ui.Element) ui.Element {
	return frame.Width(browserPhonePreviewWidth).MaxWidthPercent(100).
		Background(c.Theme().Background).Border(browserPhonePreviewBorder, c.Theme().Border).Radius(theme.RadiusPanel).Clip()
}

func renderPhonePreviewHeader(c *ui.Context, key string) {
	ui.Row(c.Key(key)).FillWidth().Padding(6, 12).BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border.Alpha(.6)).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		ui.Text(c, browserPhonePreviewDimension).Font("monospace").FontSize(theme.FontMicro).TextColor(c.Theme().TextMuted)
		ui.Text(c, galleryText(c.Locale(), "shellPhonePreview")).FontSize(theme.FontMicro).TextColor(c.Theme().TextMuted)
	})
}

func documentBreadcrumbButton(c *ui.Context, label string, onClick func()) {
	b := uibutton.StyleButton(c, ui.Button(c, label), uibutton.Style{
		Variant:      uibutton.Quiet,
		Size:         uibutton.Small,
		ReduceMotion: true,
	}).Height(22).Padding(0, 4).Margin(0, -4).FontSize(theme.FontCaption).FontWeight(500).TextColor(c.Theme().TextMuted).OnClick(onClick)
	if b.Hovered() {
		b.TextColor(c.Theme().Text)
	}
}

func (s *State) documentBreadcrumb(c *ui.Context, entry CatalogEntry) {
	group := navigationGroup(entry)
	module := entry.NavigationModule
	p := theme.PaletteFor(c.Theme())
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
				s.browserNavigateModule(modKey, true)
			})
		}
		ui.Text(c, entry.Code).Font("monospace").FontSize(theme.FontCaption).TextColor(p.Secondary).Selectable()
	})
}

func (s *State) browserDocument(c *ui.Context, width float32, sections []documentSection) {
	d := s.documentState()
	entry := catalogEntry(s.Page)
	outerWidth, contentWidth, pad := browserDocumentLayout(width, entry.Measure)
	phone := s.phonePreviewActive(width)
	frameSections := phone && entry.customPhoneFrame
	c.Key("document-scroll")
	ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).AlignItems(ui.Center).TrackScroll(&d.Scroll).Children(func() {
		s.Browser.deferringCode = true
		s.Browser.deferredCode = s.Browser.deferredCode[:0]
		defer func() {
			s.Browser.deferringCode = false
			clear(s.Browser.deferredCode)
			s.Browser.deferredCode = s.Browser.deferredCode[:0]
		}()
		docCol := ui.Column(c).Width(outerWidth).Padding(20, pad, 72, pad).Gap(36)
		docCol.Children(func() {
			if !entry.Legacy {
				titleSize := float32(32)
				if width < 720 {
					titleSize = 26
				}
				ui.Column(c).FillWidth().Gap(10).Children(func() {
					s.documentBreadcrumb(c, entry)
					ui.Text(c, displayName(c.Locale(), entry)).FontSize(titleSize).FontWeight(600)
					ui.Text(c, catalogText(c.Locale(), entry, "purpose")).FontSize(15).LineHeight(1.6).TextColor(theme.PaletteFor(c.Theme()).Secondary).MaxWidth(680)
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
						for _, section := range sections {
							c.Key(section.ID)
							container := ui.Column(c).FillWidth().Gap(16)
							container.Children(func() {
								heading := container
								if !section.HeadingInBody {
									heading = ui.Text(c.Key("heading"), section.Title).FontSize(16).FontWeight(600).TextColor(theme.PaletteFor(c.Theme()).Secondary).Role(ui.RoleHeading)
								}
								heading.Bind(d.heading(section.ID))
								if d.Pending == section.ID {
									heading.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollStart})
									d.Pending = ""
								}
								sectionWidth := contentWidth
								if frameSections {
									sectionWidth = min(sectionWidth, browserPhonePreviewInnerWidth)
								} else if phone {
									sectionWidth = min(sectionWidth, browserPhonePreviewWidth)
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
								if len(section.Reuse) > 0 {
									s.documentReuse(c, section.Reuse)
								}
							})
						}
					})
				})
			})
			if len(s.Browser.deferredCode) > 0 {
				c.Key("document-code-footer")
				ui.Column(c).FillWidth().Padding(24, 0, 0, 0).Gap(14).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border.Alpha(.28)).Children(func() {
					multi := len(s.Browser.deferredCode) > 1
					for _, item := range s.Browser.deferredCode {
						subtitle := ""
						if multi {
							subtitle = item.Label
						}
						s.renderDocumentCode(c, item.ID, item.Label, subtitle, item.Code)
					}
				})
			}
			s.relatedControls(c, entry)
			s.documentLink(c, entry)
		})
	})
	s.trackDocumentScroll(c, d, width, frameSections, sections)
}

func (s *State) browserModuleDocument(c *ui.Context, modKey string, width float32, sections []documentSection) {
	entries := browserModuleEntries(modKey)
	if len(entries) == 0 {
		return
	}
	group, module := splitBrowserModuleKey(modKey)
	d := s.moduleDocumentState(modKey)
	c.Key("module-scroll:" + modKey)
	outerWidth, contentWidth, pad := browserModuleLayout(width)
	p := theme.PaletteFor(c.Theme())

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
					ui.Row(c).Padding(3, 10).Radius(999).Background(c.Theme().Surface).Border(1, c.Theme().Border.Alpha(.6)).Children(func() {
						ui.Text(c, galleryText(c.Locale(), "moduleFormCount", map[string]any{"count": len(entries)})).FontSize(theme.FontCaption).FontWeight(500).TextColor(c.Theme().TextMuted)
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
					container.Padding(28, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border.Alpha(.22))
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
							FontSize(theme.FontSection).FontWeight(600).TextColor(c.Theme().Text).
							OnClick(func() { s.browserNavigate(entry.Index, "~") })
						if entry.Code != "" {
							ui.Row(c).Padding(2, 8).Radius(6).Background(p.Inset).Border(1, c.Theme().Border.Alpha(.45)).Children(func() {
								ui.Text(c, entry.Code).Font("monospace").FontSize(11).TextColor(c.Theme().TextMuted).Selectable()
							})
						}
						ui.Box(c).Grow(1)
						c.Key("open-single")
						uibutton.Button(c, galleryText(c.Locale(), "moduleOpenForm"), uibutton.Options{
							EndIcon: icons.ArrowRight(),
							Style:   uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Small},
						}).TextColor(p.Secondary).OnClick(func() { s.browserNavigate(entry.Index, "~") })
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

func (s *State) browserContents(c *ui.Context, sections []documentSection) {
	d := s.activeContentsState()
	black := theme.ModeOf(c.Theme()) == theme.AppearanceBlack
	for _, section := range sections {
		c.Key(section.ID)
		current := section.ID == d.Active
		button := uibutton.StyleButton(c, ui.Button(c, section.Title), uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Small, ReduceMotion: true}).
			Label(galleryText(c.Locale(), "browserContents01", map[string]any{"section": section.Title})).FillWidth().MinWidth(0).Justify(ui.Start).Height(36).Padding(8, 12)
		if black {
			button.AccessSelected(current)
			if current {
				t := c.Theme()
				rtl := c.Direction() == ui.RightToLeft
				button.Background(t.Background).TextColor(t.Text).Draw(func(p *ui.Painter, r ui.Rect) {
					x := r.X + 4
					if rtl {
						x = r.X + r.W - 6
					}
					p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-16)/2, W: 2, H: 16}, t.TextMuted, 0)
				})
			}
		} else {
			button.Selected(current)
			if current {
				color := c.Theme().Accent
				if s.Dark {
					color = c.Theme().Focus
				}
				button.Background(c.Theme().Accent.Alpha(.12)).TextColor(color)
			}
		}
		button.OnClick(func() {
			d.Pending = section.ID
			s.Browser.InfoOpen = false
		})
	}
}

func documentCodeButton(c *ui.Context, icon *ui.SVG, label string, positive bool) ui.Element {
	t := c.Theme()
	p := theme.PaletteFor(t)
	b := uibutton.StyleButton(c, ui.Button(c, ""), uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Small, ReduceMotion: true}).
		Height(26).Padding(0, 9).Gap(5).Radius(t.Radius)
	fg := p.Secondary
	edge := t.Border.Alpha(.55)
	bg := t.Surface.Alpha(.55)
	if positive {
		fg = t.Success
		edge = t.Success.Alpha(.38)
		bg = t.Success.Alpha(.09)
	}
	if !b.IsDisabled() {
		if b.Pressed() {
			bg = t.SurfacePressed
			fg = t.Text
		} else if b.Hovered() {
			bg = t.SurfaceHover
			if !positive {
				fg = t.Text
			}
		}
	}
	b.Background(bg).TextColor(fg).Border(1, edge).FontSize(theme.FontCaption).FontWeight(500)
	b.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(13, 13).AccessHidden(true)
		}
		ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(500).SingleLine()
	})
	return b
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
	d := s.documentState()
	collapsed := d.collapsed(id)
	copyKey := "documentCodeCopy"
	if d.copyID == id && d.copyCode == snippet && d.copyResultKey != "" {
		copyKey = d.copyResultKey
	}
	ui.Row(c.Key("code:" + id)).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, "Go").FontSize(theme.FontCaption).FontWeight(500).TextColor(c.Theme().TextMuted)
		if subtitle != "" {
			ui.Text(c, "·").FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
			ui.Text(c, subtitle).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
		}
		ui.Box(c).Grow(1)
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
			Label(galleryText(c.Locale(), "codeAction", map[string]any{"action": copyText, "example": label})).
			OnClick(func() {
				d.copyAttempt++
				attempt := d.copyAttempt
				d.copyID, d.copyCode, d.copyResultKey = id, snippet, ""
				c.WriteClipboardThen(snippet, func(err error) {
					if d.copyAttempt != attempt {
						return
					}
					if err != nil {
						d.copyResultKey = "documentCodeCopyFailed"
					} else {
						d.copyResultKey = "documentCodeCopied"
					}
				})
			})
		toggleKey := "documentCode02"
		toggleIcon := icons.ChevronUp()
		if *collapsed {
			toggleKey = "documentCode01"
			toggleIcon = icons.ChevronDown()
		}
		toggleText := galleryText(c.Locale(), toggleKey)
		c.Key("toggle")
		documentCodeButton(c, toggleIcon, toggleText, false).
			Label(galleryText(c.Locale(), "codeAction", map[string]any{"action": toggleText, "example": label})).
			OnClick(func() { *collapsed = !*collapsed })
	})
	if !*collapsed {
		box := ui.Column(c.Key("syntax:" + id)).FillWidth().MinWidth(0).Background(theme.PaletteFor(c.Theme()).Inset).Radius(c.Theme().Radius).Clip()
		syntax := *ui.Local(box, "usage-syntax", func() *usageSyntax {
			x := &usageSyntax{}
			x.Reader.Native.CodeBlock = func(c *ui.Context, b *markdown.CodeBlockView) { b.Body(c) }
			return x
		})
		syntax.set(snippet)
		box.Children(func() {
			uimarkdown.MarkdownReader(c, &syntax.Reader, syntax.Markdown, uimarkdown.MarkdownReaderOptions{HideHeader: true})
		})
	}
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

// The same frame owns preview, optional settings and usage for new examples.
// Detail previews render frameless and centered directly on the open canvas;
// code snippets defer to the bottom of the document so the component leads.
func (s *State) documentExample(c *ui.Context, o documentExampleOptions) {
	if s.Browser.ModuleStageOnly {
		c.Key(o.ID)
		ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Children(o.Preview)
		return
	}
	inset := o.Inset
	if inset <= 0 {
		inset = documentExampleInset
	}
	c.Key(o.ID)
	ui.Column(c).FillWidth().Gap(20).Children(func() {
		c.Key("preview")
		w, _ := c.Size()
		phone := s.phonePreviewActive(w)
		stageBox := ui.Column(c).FillWidth().AlignItems(ui.Center).Justify(ui.Center)
		if documentStageProbe != nil {
			h := ui.Local(stageBox, "stage-probe", func() ui.Handle { return ui.Handle{} })
			stageBox.Bind(h)
			if r := h.Bounds(c); r.W > 0 && r.H > 0 {
				documentStageProbe(o.ID, r)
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
			// Keep identical keyed ancestry above o.Preview in both modes so ui.Local specimen state survives toggling.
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
				body.Children(o.Preview)
			})
		})
		if o.Settings != nil {
			c.Key("settings")
			ui.Column(c).FillWidth().Padding(16, 0, 0, 0).Gap(12).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border.Alpha(.28)).Children(func() {
				ui.Text(c, galleryText(c.Locale(), "documentExample01")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				o.Settings()
			})
		}
		if o.Feedback != nil {
			c.Key("feedback")
			ui.Column(c).FillWidth().Padding(12, 0, 0, 0).Gap(8).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border.Alpha(.22)).Children(func() {
				ui.Text(c, galleryText(c.Locale(), "documentExample02")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				o.Feedback()
			})
		}
		if o.Code == "" {
			return
		}
		if s.Browser.deferringCode {
			s.Browser.deferredCode = append(s.Browser.deferredCode, deferredCodeEntry{ID: o.ID, Label: o.Label, Code: o.Code})
			return
		}
		bottomPad := float32(16)
		if *s.documentState().collapsed(o.ID) {
			bottomPad = 12
		}
		c.Key("code")
		ui.Column(c).FillWidth().Padding(12, 0, bottomPad, 0).Gap(10).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border.Alpha(.28)).Children(func() {
			s.documentCode(c, o.ID, o.Label, o.Code)
		})
	})
}

func (s *State) documentReuse(c *ui.Context, references []documentReuse) {
	c.Key("reuse")
	ui.Column(c).FillWidth().MinWidth(0).Padding(12, 0, 0, 0).Gap(6).
		BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border.Alpha(.28)).Children(func() {
		ui.Text(c, galleryText(c.Locale(), "documentReuseTitle")).FontSize(theme.FontCaption).
			TextColor(c.Theme().TextMuted).Role(ui.RoleHeading)
		for _, reference := range references {
			target, ok := LookupCatalogCode(reference.Code)
			if !ok {
				continue
			}
			ui.Column(c.Key(target.Code)).FillWidth().MinWidth(0).Children(func() {
				label := sidebarLabel(c.Locale(), target) + " · " + target.Code
				documentTextButton(c.Key("open"), label, ui.Start).Role(ui.RoleLink).
					TextColor(theme.TokensFor(c.Theme()).Action.InlineText).OnClick(func() { s.browserNavigateReference(target) })
				if reference.DescriptionKey != "" {
					ui.Text(c, galleryText(c.Locale(), reference.DescriptionKey)).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
				}
			})
		}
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

func browserPreviewSurface(t *ui.Theme, standard func(bool) ui.Color) ui.Color {
	if theme.ModeOf(t) == theme.AppearanceBlack {
		return theme.PaletteFor(t).Inset
	}
	return standard(t.Dark)
}

func browserStageColor(dark bool) ui.Color {
	if dark {
		return ui.Hex("#222220")
	}
	return ui.Hex("#fcfbf9")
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

// A few contextual links reuse canonical registrations and ordinary navigation;
// they belong to the detail explanation, never the module's variant stage.
func (s *State) relatedControls(c *ui.Context, entry CatalogEntry) {
	var codes []string
	switch {
	case entry.Code == "Button-16" || entry.Code == "Button-17":
		codes = []string{"ReversibleAction-01"}
	case strings.HasPrefix(entry.Code, "Toolbar-"):
		codes = []string{"SelectionToolbar-01"}
	case entry.Code == "SelectionToolbar-01":
		codes = []string{"Toolbar-01"}
	case strings.HasPrefix(entry.Code, "StatusIndicator-") || strings.HasPrefix(entry.Code, "ActivityIndicator-") || strings.HasPrefix(entry.Code, "SessionStatus-") || strings.HasPrefix(entry.Code, "Working-"):
		codes = []string{"StatusIndicator-01", "ActivityIndicator-01", "SessionStatus-01", "Working-02"}
	}
	for _, code := range codes {
		if code == entry.Code {
			continue
		}
		target, ok := LookupCatalogCode(code)
		if !ok {
			continue
		}
		key := "related" + strings.Split(code, "-")[0]
		color := c.Theme().Accent
		if c.Theme().Dark {
			color = c.Theme().Focus
		}
		c.Key("related:" + code)
		ui.Row(c).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			uibutton.StyleButton(c, ui.Button(c, code+" · "+sidebarLabel(c.Locale(), target)), uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Small}).TextColor(color).OnClick(func() { s.browserNavigate(target.Index, "~") })
			ui.Text(c, galleryText(c.Locale(), key)).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
		})
	}
}
