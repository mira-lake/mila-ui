package gallery

import (
	"strings"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/icons"
)

// Section renderers and navigation share this one ordered source.
type documentSection struct {
	ID, Title string
	Body      func(*ui.Context, float32)
}

type documentState struct {
	Scroll       ui.ScrollState
	Headings     map[string]*ui.Handle
	CodeOpen     map[string]*bool
	CopiedID     string
	Pending      string
	Active       string
	LastY, Width float32
}

type documentExampleOptions struct {
	ID, Label, Code             string
	Preview, Settings, Feedback func()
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

func (s *State) documentStateFor(page int) *documentState {
	if s.Browser.Documents == nil {
		s.Browser.Documents = make(map[int]*documentState)
	}
	if s.Browser.Documents[page] == nil {
		s.Browser.Documents[page] = &documentState{Headings: make(map[string]*ui.Handle), CodeOpen: make(map[string]*bool)}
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
		s.Browser.ModuleDocuments[modKey] = &documentState{Headings: make(map[string]*ui.Handle), CodeOpen: make(map[string]*bool)}
	}
	return s.Browser.ModuleDocuments[modKey]
}

func (d *documentState) heading(id string) *ui.Handle {
	if d.Headings[id] == nil {
		d.Headings[id] = &ui.Handle{}
	}
	return d.Headings[id]
}

func (d *documentState) expanded(id string) *bool {
	if d.CodeOpen[id] == nil {
		d.CodeOpen[id] = new(bool)
	}
	return d.CodeOpen[id]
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
			s.documentCode(c, "usage", galleryText(c.Locale(), "documentSections03"), browserUsage[entry.Doc])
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
	sections := make([]documentSection, 0, len(entries)+2)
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
				s.withDocPage(e.Index, func() {
					all := s.entrySections(e)
					var specimens []documentSection
					for _, sec := range all {
						if sec.ID != "contract" && sec.ID != "api" {
							specimens = append(specimens, sec)
						}
					}
					if len(specimens) == 1 && (specimens[0].ID == "usage" || specimens[0].ID == "example") {
						c.Key(specimens[0].ID)
						specimens[0].Body(c, width)
						return
					}
					for _, sec := range specimens {
						c.Key(sec.ID)
						ui.Column(c).FillWidth().Gap(12).Children(func() {
							ui.Text(c, sec.Title).FontSize(15).FontWeight(600)
							sec.Body(c, width)
						})
					}
				})
			},
		})
	}
	// Deduplicate shared family contract and API notes at the bottom of the module page.
	first := entries[0]
	for _, sec := range s.entrySections(first) {
		if sec.ID == "contract" || sec.ID == "api" {
			shared := sec
			sections = append(sections, documentSection{
				ID:    "shared-" + shared.ID,
				Title: shared.Title,
				Body: func(c *ui.Context, width float32) {
					s.withDocPage(first.Index, func() {
						shared.Body(c, width)
					})
				},
			})
		}
	}
	return sections
}

func (s *State) trackDocumentScroll(c *ui.Context, d *documentState, width float32, sections []documentSection) {
	if len(sections) == 0 {
		return
	}
	// Read committed geometry, then schedule one settling frame after scrolling
	// or resizing. No paint callback mutates state or keeps the UI spinning.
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
	if d.LastY != d.Scroll.Y || d.Width != width {
		d.LastY, d.Width = d.Scroll.Y, width
		c.After(0)
	}
}

func (s *State) browserDocument(c *ui.Context, width float32, sections []documentSection) {
	d := s.documentState()
	c.Key("document-scroll")
	pad := float32(24)
	if width < 720 {
		pad = 20
	}
	ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).Padding(24, pad).Gap(32).TrackScroll(&d.Scroll).Children(func() {
		entry := catalogEntry(s.Page)
		if !entry.Legacy {
			ui.Column(c).FillWidth().Gap(8).Children(func() {
				ui.Text(c, entry.Code).Font("monospace").FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted).Selectable()
				ui.Text(c, displayName(c.Locale(), entry)).FontSize(mila.FontTitle).FontWeight(600)
				ui.Text(c, catalogText(c.Locale(), entry, "purpose")).FontSize(mila.FontBody).TextColor(mila.Colors(s.Dark).Secondary)
			})
		}
		for _, section := range sections {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(14).Children(func() {
				c.Key("heading")
				heading := ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600).Role(ui.RoleHeading).Bind(d.heading(section.ID))
				if d.Pending == section.ID {
					heading.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollStart})
					d.Pending = ""
				}
				section.Body(c, max(float32(0), width-2*pad))
			})
		}
		s.documentLink(c, catalogEntry(s.Page))
	})
	s.trackDocumentScroll(c, d, width, sections)
}

func (s *State) browserModuleDocument(c *ui.Context, modKey string, width float32, sections []documentSection) {
	entries := browserModuleEntries(modKey)
	if len(entries) == 0 {
		return
	}
	group, module := splitBrowserModuleKey(modKey)
	d := s.moduleDocumentState(modKey)
	c.Key("module-scroll:" + modKey)
	pad := float32(24)
	if width < 720 {
		pad = 20
	}
	contentWidth := max(float32(0), width-2*pad)
	p := mila.Colors(s.Dark)

	ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).Padding(24, pad, 36).Gap(28).TrackScroll(&d.Scroll).Children(func() {
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			ui.Text(c, navigationText(c.Locale(), group)).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Wrap().Children(func() {
				ui.Text(c, navigationText(c.Locale(), module)).FontSize(mila.FontTitle).FontWeight(600)
				ui.Row(c).Padding(3, 10).Radius(999).Background(p.Brand.Alpha(.12)).Border(1, p.Brand.Alpha(.28)).Children(func() {
					ui.Text(c, galleryText(c.Locale(), "moduleFormCount", map[string]any{"count": len(entries)})).FontSize(mila.FontCaption).FontWeight(500).TextColor(p.Brand)
				})
			})
			ui.Text(c, galleryText(c.Locale(), "moduleSummary")).FontSize(mila.FontBody).TextColor(p.Secondary).LineHeight(1.6)
		})

		for i, section := range sections {
			c.Key(section.ID)
			if i < len(entries) {
				entry := entries[i]
				ui.Column(c).FillWidth().Gap(14).Padding(22, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border.Alpha(.4)).Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Wrap().Children(func() {
						c.Key("heading")
						heading := ui.Text(c, displayName(c.Locale(), entry)).FontSize(mila.FontSection).FontWeight(600).Role(ui.RoleHeading).Bind(d.heading(section.ID))
						if d.Pending == section.ID {
							heading.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollStart})
							d.Pending = ""
						}
						if entry.Code != "" {
							ui.Row(c).Padding(2, 8).Radius(6).Background(p.Inset).Border(1, c.Theme().Border.Alpha(.45)).Children(func() {
								ui.Text(c, entry.Code).Font("monospace").FontSize(11).TextColor(c.Theme().TextMuted).Selectable()
							})
						}
						ui.Box(c).Grow(1)
						c.Key("open-single")
						mila.Button(c, galleryText(c.Locale(), "moduleOpenForm"), mila.ButtonOptions{
							EndIcon: icons.ArrowRight(),
							Style:   mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small},
						}).OnClick(func() { s.browserNavigate(entry.Index, "~") })
					})
					if purpose := catalogText(c.Locale(), entry, "purpose"); purpose != "" {
						ui.Text(c, purpose).FontSize(mila.FontBody).TextColor(p.Secondary).LineHeight(1.6)
					}
					section.Body(c, contentWidth)
				})
			} else {
				ui.Column(c).FillWidth().Gap(14).Padding(22, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border.Alpha(.4)).Children(func() {
					c.Key("heading")
					heading := ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600).Role(ui.RoleHeading).Bind(d.heading(section.ID))
					if d.Pending == section.ID {
						heading.ScrollIntoView(ui.ScrollIntoViewOptions{Block: ui.ScrollStart})
						d.Pending = ""
					}
					section.Body(c, contentWidth)
				})
			}
		}
		s.documentLink(c, entries[0])
	})
	s.trackDocumentScroll(c, d, width, sections)
}

func (s *State) activeContentsState() *documentState {
	if s.Mode == "module" {
		return s.moduleDocumentState(s.Browser.Module)
	}
	return s.documentState()
}

func (s *State) browserContents(c *ui.Context, sections []documentSection) {
	d := s.activeContentsState()
	for _, section := range sections {
		c.Key(section.ID)
		current := section.ID == d.Active
		button := mila.StyleButton(c, ui.Button(c, section.Title), mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small, ReduceMotion: true}).
			Label(galleryText(c.Locale(), "browserContents01", map[string]any{"section": section.Title})).FillWidth().MinWidth(0).Justify(ui.Start).Height(36).Padding(8, 12).Selected(current)
		if current {
			color := c.Theme().Accent
			if s.Dark {
				color = c.Theme().Focus
			}
			button.Background(c.Theme().Accent.Alpha(.12)).TextColor(color)
		}
		button.OnClick(func() {
			d.Pending = section.ID
			s.Browser.InfoOpen = false
		})
	}
}

func (s *State) documentCode(c *ui.Context, id, label, snippet string) {
	if snippet == "" {
		return
	}
	fullSnippet := snippet
	d := s.documentState()
	open := d.expanded(id)
	// Only the first seven lines and whether another exists are needed here.
	lines := strings.SplitN(snippet, "\n", 8)
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
		ui.Text(c, "Go").FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
		ui.Box(c).Grow(1)
		copyKey := "documentCodeCopy"
		if d.CopiedID == id {
			copyKey = "documentCodeCopied"
		}
		copyText := galleryText(c.Locale(), copyKey)
		c.Key("copy")
		documentTextButton(c, copyText, ui.End).Label(galleryText(c.Locale(), "codeAction", map[string]any{"action": copyText, "example": label})).OnClick(func() {
			c.Services().WriteClipboard(fullSnippet)
			d.CopiedID = id
		})
		if len(lines) > 7 {
			text := galleryText(c.Locale(), "documentCode01")
			if *open {
				text = galleryText(c.Locale(), "documentCode02")
			}
			c.Key("toggle")
			documentTextButton(c, text, ui.End).Label(galleryText(c.Locale(), "codeAction", map[string]any{"action": text, "example": label})).OnClick(func() { *open = !*open })
		}
	})
	if !*open && len(lines) > 7 {
		snippet = strings.Join(lines[:7], "\n") + "\n// …"
	}
	ui.ScrollHorizontal(c).FillWidth().Padding(16).Background(mila.Colors(s.Dark).Inset).Radius(c.Theme().Radius).Children(func() {
		ui.Text(c, snippet).Font("monospace").FontSize(12).LineHeight(1.5).Selectable()
	})
}

// documentExampleInset is the shared content edge of related example regions.
// Nested code keeps its own reading padding inside that aligned surface.
const documentExampleInset = mila.SpaceSection

// documentTextButton aligns a bare text action with its reading-flow anchor.
// Ordinary button padding stays with the public button; this frame-owned form
// retains the native small height and a minimum pointer target width.
func documentTextButton(c *ui.Context, label string, align ui.Align) ui.Element {
	return mila.Button(c, label, mila.ButtonOptions{Style: mila.ButtonStyle{Variant: mila.Quiet, Size: mila.Small}}).
		Padding(0).BorderWidth(0).MinWidth(mila.Large.Height()).AlignSelf(ui.Start).Justify(align)
}

// The same frame owns preview, optional settings and usage for new examples.
func (s *State) documentExample(c *ui.Context, o documentExampleOptions) {
	c.Key(o.ID)
	ui.Column(c).FillWidth().Gap(0).Border(1, c.Theme().Border.Alpha(.5)).Radius(mila.RadiusPanel).Children(func() {
		stage := ui.Hex("#fcfbf9")
		if c.Theme().Dark {
			stage = ui.Hex("#161615")
		}
		r := max(float32(0), mila.RadiusPanel-1)
		c.Key("preview")
		ui.Column(c).FillWidth().Padding(24, documentExampleInset).Background(stage).Radius(r, r, 0, 0).Children(o.Preview)
		if o.Settings != nil {
			c.Key("settings")
			ui.Column(c).FillWidth().Padding(16, documentExampleInset).Gap(12).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border.Alpha(.5)).Children(func() {
				ui.Text(c, galleryText(c.Locale(), "documentExample01")).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
				o.Settings()
			})
		}
		if o.Feedback != nil {
			c.Key("feedback")
			ui.Column(c).FillWidth().Padding(12, documentExampleInset).Gap(8).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border.Alpha(.5)).Children(func() {
				ui.Text(c, galleryText(c.Locale(), "documentExample02")).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted)
				o.Feedback()
			})
		}
		c.Key("code")
		ui.Column(c).FillWidth().Padding(12, documentExampleInset, 16).Gap(8).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border.Alpha(.5)).Children(func() {
			s.documentCode(c, o.ID, o.Label, o.Code)
		})
	})
}

// Keep only the current version/document target. Locale and pointer frames do
// not rebuild this invariant URL; navigation/version changes invalidate it.
func (s *State) documentTarget(entry CatalogEntry) string {
	ref := s.PreviewCommit
	if ref == "" {
		ref = "main"
	}
	b := &s.Browser
	if b.DocumentSourceURL == "" || b.DocumentSourceRef != ref || b.DocumentSourceDoc != entry.Doc {
		b.DocumentSourceRef, b.DocumentSourceDoc = ref, entry.Doc
		b.DocumentSourceURL = "https://github.com/mira-lake/mila-ui/blob/" + ref + "/" + entry.Doc
	}
	return b.DocumentSourceURL
}

func (s *State) documentLink(c *ui.Context, entry CatalogEntry) {
	c.Key("document-source")
	mila.Link(c, galleryText(c.Locale(), "documentLink01"), s.documentTarget(entry),
		mila.LinkOptions{Underline: true, External: true})
}
