package gallery

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	uibutton "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/link"
	uimarkdown "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type documentStage struct {
	ID              string
	Title           string
	Preview         func(float32) // mandatory visual stage; receives available content width
	SettingsTitle   string        // optional custom controls heading; defaults to documentExample01
	Settings        func()        // optional interactive controls below stage
	Feedback        func()        // optional live status/receipt below settings
	Inset           float32       // optional custom inset matching existing documentExampleOptions.Inset
	OriginalSizeKey string        // optional full-window preview launcher key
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
	Body          func(float32)
}

type documentOutlineItem struct {
	ID, Title string
}

type moduleOverviewSection struct {
	ID, Title string
	Body      func(float32)
}

type headingLabels struct{ title, settings string }

type documentState struct {
	contentWidth        *ui.Memo[float32]
	labels              *ui.Signal[map[string]headingLabels]
	Scroll              *ui.ScrollState
	viewport            ui.Element
	selected            *ui.Signal[string]
	jumpSerial, receipt *ui.Signal[uint64]
	Headings            map[string]*ui.Element
	CodeCollapsed       map[string]*bool
	copyID              string
	copyTarget          string
	copyResultKey       string
	copyAttempt         uint64

	agentGuideReader   *uimarkdown.State
	agentGuideCode     string
	agentGuideSlug     string
	agentGuideMarkdown string
	Pending            string
	JumpTarget         string
	JumpScrollY        float32
	Active             string
	LastY, Width       float32

	moduleSections []moduleSectionState
	moduleMetrics  moduleMetrics
}

type moduleSectionState struct {
	view                      *ui.Signal[moduleSlot]
	height                    float32
	mounted, active, retained bool
}

type deferredCodeEntry struct {
	ID, Label, Code string
}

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

func (s *State) stageActive() bool {
	c := ui.Current()
	return s.documentStageActive() && !c.WindowHidden().Peek()
}

func (s *State) previewStageActive() bool {
	c := ui.Current()
	if c.WindowHidden().Peek() {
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

func newDocumentState() *documentState {
	return &documentState{Scroll: ui.NewScrollState(), Headings: make(map[string]*ui.Element), CodeCollapsed: make(map[string]*bool), selected: ui.NewSignal(""), jumpSerial: ui.NewSignal(uint64(0)), receipt: ui.NewSignal(uint64(0))}
}

func (d *documentState) headingText(id, fallback string) string {
	if d.labels != nil {
		if label, ok := d.labels.Get()[id]; ok {
			return label.title
		}
	}
	return fallback
}

func (d *documentState) jump(id string) {
	d.Pending, d.JumpTarget, d.JumpScrollY = id, id, -1
	d.jumpSerial.Update(func(n uint64) uint64 { return n + 1 })
}

func (d *documentState) selectHeading(id string) {
	d.Active = id
	d.selected.Set(id)
}

func (s *State) documentStateFor(page int) *documentState {
	if s.Browser.Documents == nil {
		s.Browser.Documents = make(map[int]*documentState)
	}
	if s.Browser.Documents[page] == nil {
		s.Browser.Documents[page] = newDocumentState()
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
		s.Browser.ModuleDocuments[modKey] = newDocumentState()
	}
	return s.Browser.ModuleDocuments[modKey]
}

func (d *documentState) heading(id string) *ui.Element {
	if d.Headings[id] == nil {
		d.Headings[id] = &ui.Element{}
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
			Preview: func(width float32) {
				c := ui.Current()
				size := c.Size()
				prev := s.Page
				s.Page = page
				defer func() { s.Page = prev }()
				ui.Column().Style(style.Width(style.Fill), style.Height(func() float32 { return max(360, min(680, size.Get().Height-160)) })).Children(func() {
					s.componentBody(componentViewportWidth(page, width, 16), 16, width < 720)
				})
			},
		}},
		Code: browserUsage()[entry.Topic],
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
			Body: func(width float32) {
				stageInset := float32(24)
				if width < 720 {
					stageInset = 12
				}
				stage := ui.Column().Style(style.Width(style.Fill), style.Gap(20), style.Align(style.Center), style.Justify(style.Center))
				size := stage.Size()
				stage.Style(style.Dynamic(func() style.Attr {
					w := size.Get().Width
					if w <= 0 {
						w = width
					}
					inset := float32(24)
					if w < 720 {
						inset = 12
					}
					if w >= 600 {
						return style.Of(style.Padding(28, inset), style.MinHeight(120))
					}
					return style.Padding(28, inset)
				}))
				stage.Children(func() {
					s.withModuleStage(e.Index, func() {
						if e.Legacy && navigationGroup(e) != pendingGroup {
							s.browserPreview(e)
							return
						}
						innerWidth := max(float32(0), width-2*stageInset)
						detail, reading, isReading := s.entryContent(e)
						if isReading {
							for _, sec := range reading {
								sec.Body(innerWidth)
							}
							return
						}
						for _, st := range detail.Stages {
							if st.DirectStage {
								st.Preview(innerWidth)
							} else {
								ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(func() {
									st.Preview(innerWidth)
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

func estimatedModuleSectionHeight(entry CatalogEntry) float32 {
	switch entry.Topic {
	case "code-editor", "diff-viewer", "markdown-reader", "markdown-editor":
		return 440
	}
	return max(180, catalogPreviewHeight(entry)+100)
}

func moduleRetainsNativeState(entry CatalogEntry) bool {
	switch entry.Topic {
	case "code-editor", "diff-viewer", "markdown-reader", "markdown-editor",
		"inline-edit", "code-block", "file-tree",
		"input", "textarea", "env-editor", "picker", "tabs":
		return true
	}
	return false
}

func (s *State) detailRetainsInFlight(entry CatalogEntry) bool {
	if isUndoButton(entry.ID) {
		if d := s.ButtonFamily.Examples[entry.ID]; d != nil && (d.Undo.Phase() != uibutton.UndoIdle || d.UndoTicket != 0) {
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
			if pending := d.Pending.Peek(); pending != nil {
				pending.Clock.now(now, false)
			}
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
			if pending := d.Pending.Peek(); pending != nil {
				pending.Clock.now(now, false)
			}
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

// Previews that need a numeric width use the same live measure as the
// surrounding document. Standalone previews have only their supplied width.
func (s *State) previewWidth(initial float32) func() float32 {
	if content := s.activeContentsState().contentWidth; content != nil {
		return content.Get
	}
	return func() float32 { return initial }
}

func (s *State) activeContentsState() *documentState {
	if s.Mode == "module" {
		return s.moduleDocumentState(s.Browser.Module)
	}
	return s.documentState()
}

type documentFooterRowSpec struct {
	TitleKey       string
	ID             string
	Title          string
	Subtitle       string
	ExampleLabel   string
	CopyLabelKey   string
	ExpandLabelKey string
	CollapseKey    string
	CopyTarget     string
	CopyPayload    func() string
	ExpandedBody   func()
	Trailing       func()
}

func (s *State) renderAgentGuideRow(entry CatalogEntry) {
	d := s.documentState()
	targetKey := entry.Code + "\x00" + entry.Guide
	s.renderDocumentFooterRow(documentFooterRowSpec{
		ID:             "agent-guide",
		TitleKey:       "documentAgentGuideTitle",
		ExampleLabel:   entry.Code,
		CopyLabelKey:   "documentAgentGuideCopy",
		ExpandLabelKey: "documentAgentGuideExpand",
		CollapseKey:    "documentAgentGuideCollapse",
		CopyTarget:     targetKey,
		CopyPayload: func() string {
			return formatAgentGuidePayload(entry)
		},
		ExpandedBody: func() {
			tok := theme.TokensOf()
			if d.agentGuideReader == nil {
				d.agentGuideReader = &uimarkdown.State{}
			}
			if d.agentGuideCode != entry.Code || d.agentGuideSlug != entry.Guide || d.agentGuideMarkdown == "" {
				d.agentGuideCode = entry.Code
				d.agentGuideSlug = entry.Guide
				d.agentGuideMarkdown = formatAgentGuidePayload(entry)
			}
			box := ui.Column().Key("agent-guide-body").Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(16, 18), style.Background(func() style.Color { return tok.Get().Surface.Inset }), style.Radius(func() float32 { return tok.Get().Radius.Control }), style.Overflow(style.Clip))
			box.Children(func() {
				uimarkdown.MarkdownReader(d.agentGuideReader, d.agentGuideMarkdown, s.snippetOptions())
			})
		},
	})
}

func (s *State) renderDocumentFooter(entry CatalogEntry, detail documentDetail) {
	// A lazy memo belongs to this mount. Resolve only when the code is
	// requested, or when an expanded snippet or copy receipt needs it.
	locale := ui.Current().Locale
	language := ui.Untrack(locale)
	source := ui.NewMemo(func() string {
		if s.window != nil && locale() != language && entry.sections != nil {
			return entry.sections(s).resolveCode()
		}
		return detail.resolveCode()
	})
	if capture := s.Browser.captureExampleCode; capture != nil {
		// Capture the same computed value as the copy action, once per mount.
		if code := source.Peek(); code != "" {
			capture(code)
		}
		return
	}
	tok := theme.TokensOf()
	ui.Column().Key("document-footer").Style(style.Width(style.Fill), style.Padding(20, 0, 0, 0), style.Gap(14), style.BorderColor(func() style.Color { return tok.Get().Border.Hairline }), style.BorderWidth(1, 0, 0, 0)).Children(func() {
		s.renderAgentGuideRow(entry)
		ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(func() style.Color { return tok.Get().Border.Hairline })).AccessHidden(true)
		exampleLabel := entry.Code + " · Go"
		if detail.hasCode() {
			s.renderDocumentFooterRow(documentFooterRowSpec{
				ID:             "go-code",
				Title:          "Go",
				ExampleLabel:   exampleLabel,
				CopyLabelKey:   "documentCodeCopy",
				ExpandLabelKey: "documentCode01",
				CollapseKey:    "documentCode02",
				CopyPayload:    source.Get,
				ExpandedBody: func() {
					ui.Column().Key("go-code-body").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Children(func() {
						s.renderSyntaxSnippet("go-code", source.Get)
						s.documentLink(entry)
					})
				},
			})
		} else {
			s.renderDocumentFooterRow(documentFooterRowSpec{
				ID:           "go-code",
				Title:        "Go",
				ExampleLabel: exampleLabel,
				Trailing: func() {
					s.documentLink(entry)
				},
			})
		}
	})
}

func (s *State) renderReadingFooter(entry CatalogEntry) {
	tok := theme.TokensOf()
	ui.Column().Key("document-footer").Style(style.Width(style.Fill), style.Padding(20, 0, 0, 0), style.Gap(14), style.BorderColor(func() style.Color { return tok.Get().Border.Hairline }), style.BorderWidth(1, 0, 0, 0)).Children(func() {
		s.renderAgentGuideRow(entry)
		if len(s.Browser.deferredCode) > 0 {
			ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(func() style.Color { return tok.Get().Border.Hairline })).AccessHidden(true)
			multi := len(s.Browser.deferredCode) > 1
			for _, item := range s.Browser.deferredCode {
				subtitle := ""
				if multi {
					subtitle = item.Label
				}
				s.renderDocumentCode(item.ID, item.Label, subtitle, item.Code)
			}
		}
		ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(func() style.Color { return tok.Get().Border.Hairline })).AccessHidden(true)
		s.documentLink(entry)
	})
}

func (s *State) renderSyntaxSnippet(id string, snippet func() string) {
	tok := theme.TokensOf()
	box := ui.Column().Key("syntax:"+id).Style(style.Width(style.Fill), style.MinWidth(0), style.Background(func() style.Color { return tok.Get().Surface.Inset }), style.Radius(func() float32 { return tok.Get().Radius.Control }), style.Overflow(style.Clip))
	syntax := &usageSyntax{}
	syntax.Reader.Native.CodeBlock = func(b *markdown.CodeBlockView) { b.Body() }
	box.Children(func() {
		uimarkdown.MarkdownReader(&syntax.Reader, func() string { syntax.set(snippet()); return syntax.Markdown }, s.snippetOptions())
	})
}

func (s *State) snippetOptions() uimarkdown.MarkdownReaderOptions {
	opts := uimarkdown.MarkdownReaderOptions{Style: s.codeStyle, HideHeader: true}
	if w := s.window; w != nil {
		opts.StyleFunc = func() codeblock.CodeStyle { return w.settings.Get().CodeStyle }
	}
	return opts
}

func (s *State) documentCode(id, label, snippet string) {
	s.renderDocumentCode(id, label, "", snippet)
}

func (s *State) renderDocumentCode(id, label, subtitle, snippet string) {
	if snippet == "" {
		return
	}
	if s.Browser.captureExampleCode != nil {
		s.Browser.captureExampleCode(snippet)
		return
	}
	s.renderDocumentFooterRow(documentFooterRowSpec{
		ID:             id,
		Title:          "Go",
		Subtitle:       subtitle,
		ExampleLabel:   label,
		CopyLabelKey:   "documentCodeCopy",
		ExpandLabelKey: "documentCode01",
		CollapseKey:    "documentCode02",
		CopyTarget:     snippet,
		CopyPayload:    func() string { return snippet },
		ExpandedBody: func() {
			s.renderSyntaxSnippet(id, func() string { return snippet })
		},
	})
}

// documentExampleInset is the shared content edge of related example regions.
// Nested code keeps its own reading padding inside that aligned surface.
const documentExampleInset = theme.SpaceSection

// documentTextButton aligns a bare text action with its reading-flow anchor.
// Ordinary button padding stays with the public button; this frame-owned form
// retains the native small height and a minimum pointer target width.
func documentTextButton(label string, align style.Alignment) ui.Element {
	return uibutton.Button(label, uibutton.Options{Style: uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Small}}).
		Style(style.Padding(0), style.BorderWidth(0), style.MinWidth(uibutton.Large.Height()), style.AlignSelf(style.Start), style.Justify(align))
}

func (s *State) renderStageControls(id, settingsTitle string, settingsFn, feedbackFn func()) {
	tok := theme.TokensOf()
	if settingsFn != nil {
		d := s.documentState()
		fallback := browserLabel("documentExample01")
		title := func() string {
			if d.labels != nil {
				if v, ok := d.labels.Get()[id]; ok && v.settings != "" {
					return v.settings
				}
			}
			if settingsTitle != "" {
				return settingsTitle
			}
			return fallback()
		}
		ui.Column().Key("settings").Style(style.Width(style.Fill), style.Padding(16, 0, 0, 0), style.Gap(12), style.BorderColor(func() style.Color { return tok.Get().Border.Hairline }), style.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Text(title).Style(style.FontSize(func() float32 { return tok.Get().Typography.Caption }), style.TextColor(func() style.Color { return tok.Get().Text.Tertiary }))
			settingsFn()
		})
	}
	if feedbackFn != nil {
		ui.Column().Key("feedback").Style(style.Width(style.Fill), style.Padding(12, 0, 0, 0), style.Gap(8), style.BorderColor(func() style.Color { return tok.Get().Border.Hairline }), style.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Text(browserLabel("documentExample02")).Style(style.FontSize(func() float32 { return tok.Get().Typography.Caption }), style.TextColor(func() style.Color { return tok.Get().Text.Tertiary }))
			feedbackFn()
		})
	}
}

// documentExample renders an interactive specimen inside reading-page sections
// (DesignFoundation-01..04). Ordinary component pages use typed documentStage.
func (s *State) documentExample(o documentExampleOptions) {
	s.renderDocumentStage(documentStage{
		ID:       o.ID,
		Title:    o.Label,
		Inset:    o.Inset,
		Preview:  func(float32) { o.Preview() },
		Settings: o.Settings,
		Feedback: o.Feedback,
	}, 0)
	if s.Browser.ModuleStageOnly || o.Code == "" {
		return
	}
	if s.Browser.deferringCode {
		s.Browser.deferredCode = append(s.Browser.deferredCode, deferredCodeEntry{ID: o.ID, Label: o.Label, Code: o.Code})
		return
	}
	tok := theme.TokensOf()
	bottomPad := float32(16)
	if *s.documentState().collapsed(o.ID) {
		bottomPad = 12
	}

	ui.Column().Style(style.Width(style.Fill), style.Padding(12, 0, bottomPad, 0), style.Gap(10), style.BorderColor(func() style.Color { return tok.Get().Border.Hairline }), style.BorderWidth(1, 0, 0, 0)).Children(func() {
		s.documentCode(o.ID, o.Label, o.Code)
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

func (s *State) documentLink(entry CatalogEntry) {
	link.Link(browserLabel("documentLink01"), s.documentTarget(entry),
		link.Options{Underline: true, External: true}).Key("document-source")
}

// browserStageSurface resolves the semantic stage backing across light, dark,
// and OLED black appearances.
func browserStageSurface(tok theme.Tokens) style.Color {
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
