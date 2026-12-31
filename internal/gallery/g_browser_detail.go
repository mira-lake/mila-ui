package gallery

import (
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (s *State) browserDetailSurface() {
	w, b := s.window, &s.Browser
	// Keep an editor on its own page across visibility changes. Distinct
	// forms must not inherit keyboard focus by matching child positions.
	ui.For(func() []string {
		r := *w.route.Get()
		if r.code == "" {
			return nil
		}
		// A deep link can arrive before the web window has a size.
		// Give previews a usable initial width without dropping an
		// existing editor when its window is temporarily hidden.
		if !b.DetailBuilt && w.ctx.Size().Get().Width == 0 {
			return nil
		}
		if r.mode == "" || b.DetailBuilt && (b.detailRetained && b.detailRetainedCode == r.code || s.detailRetainsInFlight(catalogEntry(r.code))) {
			return []string{catalogEntry(r.code).Code}
		}
		return nil
	}, stringKey, func(code string) {
		entry := catalogEntry(code)
		b.DetailBuilt, b.detailRetained = true, false
		b.detailRetainedCode = entry.Code
		detail, reading, isReading := s.entryContent(entry)
		outline := documentOutline(detail, reading, isReading)
		s.documentSurface(outline, false, func(width ui.Reader[float32]) {
			s.detailToolbar(width, entry, len(outline) > 1)
			s.browserDocument(width, detail, reading, isReading, outline)
		})
		body := b.detailBody
		ui.OnCleanup(func() {
			if b.detailRetainedCode == entry.Code && b.detailBody != body {
				return
			}
			if !s.closed && s.Mode != "showcase" {
				s.pauseDetailPlayback(entry, w.ctx.Now())
			}
			if b.DetailBuilt && b.detailRetainedCode == entry.Code {
				b.DetailBuilt, b.detailRetained = false, false
			}
		})
	})
}

func documentBreadcrumbButton(label func() string, onClick func()) ui.Element {
	return button.Button(label, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Style(
		style.Height(22), style.Padding(0, 4), style.Margin(0, -4), style.FontWeight(500),
		theme.Style(func(t *theme.Tokens) style.Attr {
			return style.Of(style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Tertiary), style.Hover(style.TextColor(t.Text.Primary)))
		})).OnClick(onClick)
}

func (s *State) documentBreadcrumb(entry CatalogEntry) {
	group, module := navigationGroup(entry), entry.NavigationModule
	ui.Row().Key("document-breadcrumb").Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(6), style.Wrap(true)).Children(func() {
		if group != "" && group != pendingGroup {
			documentBreadcrumbButton(func() string { return navigationText(s.currentLocale(), group) + " /" }, func() { s.browserNavigate("", group) }).Key("crumb-group")
		}
		if module != "" && group != pendingGroup {
			key := browserModuleKey(group, module)
			documentBreadcrumbButton(func() string { return navigationText(s.currentLocale(), module) + " /" }, func() { s.browserNavigateModule(key) }).Key("crumb-module")
		}
		ui.Text(entry.Code).Style(theme.Style(func(t *theme.Tokens) style.Attr {
			return style.Of(style.Font(t.Typography.MonoFont), style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Secondary))
		})).Selectable()
	})
}

func (s *State) documentScroll(d *documentState, key string) ui.Element {
	scroll := ui.ScrollView().Key(key).Ref(&d.viewport).TrackScroll(d.Scroll).TabStop(false).FocusRing(false).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Align(style.Center))
	w := s.window
	readers.WatchAny(func() any { return *w.route.Get() }, func(next, _ any) {
		r := next.(galleryRoute)
		if !s.closed && s.Browser.focusDocumentPending && (r.mode == "" || r.mode == "module") && s.activeContentsState() == d {
			s.Browser.focusDocumentPending = false
			w.ctx.Post(func() {
				if !s.closed && s.window == w && *w.route.Peek() == r && scroll.Valid() {
					scroll.Focus(ui.FocusOptions{PreventScroll: true})
				}
			})
		}
	})
	return scroll
}

func (s *State) browserDocument(width ui.Reader[float32], detail documentDetail, reading []documentReadingSection, isReading bool, outline []documentOutlineItem) {
	d := s.documentState()
	entry := catalogEntry(s.Code)
	b := &s.Browser
	scroll := s.documentScroll(d, "document-scroll")
	_, initial, _ := browserDocumentLayout(width.Peek(), entry.Measure)
	scroll.Children(func() {
		if isReading {
			b.deferringCode = true
			b.deferredCode = b.deferredCode[:0]
			defer func() { b.deferringCode = false; clear(b.deferredCode); b.deferredCode = b.deferredCode[:0] }()
		}
		col := ui.Column().Key("entry:"+entry.Code).Ref(&b.detailBody).Style(style.Gap(36), style.Dynamic(func() style.Attr {
			outer, _, pad := browserDocumentLayout(width.Get(), entry.Measure)
			return style.Of(style.Width(outer), style.Padding(20, pad, 160, pad))
		}))
		if moduleRetainsNativeState(entry) {
			ui.Watch(col.FocusWithin, func(focus, _ bool) {
				if focus && b.detailBody == col {
					b.detailRetained, b.detailRetainedCode = true, entry.Code
				}
			})
		}
		col.Children(func() {
			if !entry.Legacy {
				ui.Column().Style(style.Width(style.Fill), style.Gap(10)).Children(func() {
					s.documentBreadcrumb(entry)
					ui.Text(func() string { return displayName(s.currentLocale(), entry) }).Role(ui.RoleHeading).Style(style.FontSize(func() float32 {
						if width.Get() < 720 {
							return 26
						}
						return 32
					}), style.FontWeight(600))
				})
			}
			ui.Column().Key("document-sections-body").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(36)).Children(func() {
				if isReading {
					for _, sec := range reading {
						s.documentSection(d, nil, sec.ID, sec.Title, sec.HeadingInBody, func() { sec.Body(initial) })
					}
					return
				}
				if entry.key == "tool-call" {
					route := s.toolCall.overviewRoute()
					ui.DynamicOn(route.Get, func(string) {
						next := entry.sections(s)
						for _, st := range next.Stages {
							s.documentSection(d, &entry, st.ID, st.Title, st.HeadingInBody, func() { s.renderDocumentStage(st, initial) })
						}
						s.trackDocumentScroll(d, width, documentOutline(next, nil, false), col.Size())
					})
					return
				}
				for _, st := range detail.Stages {
					s.documentSection(d, &entry, st.ID, st.Title, st.HeadingInBody, func() { s.renderDocumentStage(st, initial) })
				}
			})
			if isReading {
				s.renderReadingFooter(entry)
			} else {
				s.renderDocumentFooter(entry, detail)
			}
		})
		if entry.key != "tool-call" {
			s.trackDocumentScroll(d, width, outline, col.Size())
		}
	})
}

func (s *State) documentSection(d *documentState, page *CatalogEntry, id, title string, inBody bool, body func()) {
	container := ui.Column().Key(id).Style(style.Width(style.Fill), style.Gap(16))
	container.Children(func() {
		// Keep the scroll target mounted when a locale change hides the heading.
		container.Ref(d.heading(id))
		if !inBody {
			label := func() string { return d.headingText(id, title) }
			heading := ui.Text(label).Key("heading").Style(style.FontSize(16), style.FontWeight(600), paintutil.SecondaryText(theme.TokensOf())).Role(ui.RoleHeading)
			if page != nil && !page.Legacy {
				heading.Hidden(func() bool {
					names := componentNames(s.currentLocale(), *page)
					text := label()
					return strings.EqualFold(text, names.title) || strings.EqualFold(text, names.local) || strings.EqualFold(text, names.english)
				})
			}
		}
		if probe := s.Browser.documentStageProbe; probe != nil {
			box := ui.Column().Key("sec-probe").Style(style.Width(style.Fill))
			probe("section:"+id, box)
			box.Children(body)
		} else {
			body()
		}
	})
}

func (s *State) trackDocumentScroll(d *documentState, width ui.Reader[float32], outline []documentOutlineItem, col ui.Reader[ui.Size]) {
	if len(outline) == 0 {
		return
	}
	type position struct {
		y, maxY, width, height float32
		serial                 uint64
	}
	readers.WatchAny(func() any {
		return position{d.Scroll.Y(), d.Scroll.MaxY(), width.Get(), col.Get().Height, d.jumpSerial.Get()}
	}, func(next, rawPrev any) {
		p := next.(position)
		if rawPrev == nil && p == (position{}) {
			return
		}
		prev, _ := rawPrev.(position)
		active := outline[0].ID
		viewport := d.viewport.Bounds()
		for _, item := range outline {
			heading := d.heading(item.ID)
			if r := heading.Bounds(); r.H > 0 && r.Y <= viewport.Y+40 {
				active = item.ID
			}
			if item.ID == d.Pending {
				heading.ScrollIntoView(ui.ScrollIntoViewOptions{Align: style.Start})
				d.Pending = ""
			}
		}
		if p.maxY > 0 && p.y >= p.maxY-1 {
			active = outline[len(outline)-1].ID
		}
		if d.JumpTarget != "" {
			if p.serial == prev.serial {
				if p.width != prev.width || d.JumpScrollY >= 0 && math.Abs(float64(p.y-d.JumpScrollY)) > 2 {
					d.JumpTarget = ""
				} else {
					d.JumpScrollY = p.y
				}
			}
			if d.JumpTarget != "" {
				active = d.JumpTarget
			}
		}
		d.Width, d.LastY = p.width, p.y
		d.selectHeading(active)
	})
}

func (s *State) renderDocumentDetail(detail documentDetail, width float32) {
	for _, st := range detail.Stages {
		ui.Column().Key(st.ID).Style(style.Width(style.Fill), style.Gap(14)).Children(func() {
			if !st.HeadingInBody {
				ui.Text(st.Title).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Section) }), style.FontWeight(600))
			}
			s.renderDocumentStage(st, width)
		})
	}
}

func (s *State) renderDocumentStage(st documentStage, width float32) {
	if s.Browser.ModuleStageOnly {
		if st.DirectStage {
			st.Preview(width)
		} else {
			ui.Column().Key(st.ID).Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(func() { st.Preview(width) })
		}
		return
	}
	ui.Column().Key(st.ID).Style(style.Width(style.Fill), style.Gap(20)).Children(func() {
		if st.OriginalSizeKey != "" && s.ComponentsOnly && s.Mode == "" {
			s.originalSizeAction(st.OriginalSizeKey)
		}
		if st.DirectStage {
			st.Preview(width)
		} else {
			inset := st.Inset
			if inset <= 0 {
				inset = documentExampleInset
			}
			size := ui.Current().Size()
			justify := style.Center
			if st.AlignTop {
				justify = style.Start
			}
			stage := ui.Column().Key("preview").Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(justify), style.Dynamic(func() style.Attr {
				if size.Get().Width >= 600 {
					return style.Of(style.Padding(36, inset), style.MinHeight(180))
				}
				return style.Padding(20, inset)
			}))
			if probe := s.Browser.documentStageProbe; probe != nil {
				probe(st.ID, stage)
			}
			stage.Children(func() {
				ui.Column().Key("preview-body").Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center)).Children(func() { st.Preview(width) })
			})
		}
		s.renderStageControls(st.ID, st.SettingsTitle, st.Settings, st.Feedback)
	})
}

func (s *State) browserContents(d *documentState, outline []documentOutlineItem) {
	c := ui.Current()
	tok := theme.TokensOf()
	for _, section := range outline {
		current := func() bool { return d.selected.Get() == section.ID }
		mark := ui.NewMemo(func() bool { return current() && tok.Get().Mode == theme.AppearanceBlack })
		title := func() string { return d.headingText(section.ID, section.Title) }
		caption := title
		if section.OutlineKey != "" {
			caption = browserLabel(section.OutlineKey)
		}
		btn := button.Button(caption, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Key(section.ID).
			Label(func() string {
				return galleryText(s.currentLocale(), "browserContents01", map[string]any{"section": title()})
			}).AccessSelected(current).Checked(current).
			Style(style.Width(style.Fill), style.MinWidth(0), style.Justify(style.Start), style.Height(36), style.Padding(8, 12), style.Dynamic(func() style.Attr {
				if !current() {
					return style.Attr{}
				}
				t := tok.Get()
				if t.Mode == theme.AppearanceBlack {
					return style.Of(style.Background(t.Surface.Canvas), style.TextColor(t.Text.Primary))
				}
				return style.Of(style.Background(t.Selection.Surface), style.TextColor(t.Action.InlineText))
			}))
		btn.Draw(func(p *ui.Painter, r ui.Rect) {
			if !mark.Peek() {
				return
			}
			x := r.X + 4
			if readers.UntrackValue(c.Direction) == ui.RightToLeft {
				x = r.X + r.W - 6
			}
			p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-16)/2, W: 2, H: 16}, theme.TokensPtrFor(p.Theme()).Text.Tertiary, 0)
		}).OnClick(func() { d.jump(section.ID); s.Browser.info.Set(false) })
	}
}

// Resolve translated headings without replacing the editors, focus and
// undo stacks in the mounted stages. Only plain labels outlive this read.
func (s *State) bindHeadingLabels(d *documentState, route galleryRoute) {
	d.labels = ui.NewSignal(new(map[string]headingLabels))
	language := s.locale
	ui.Watch(s.currentLocale, func(next, _ string) {
		if next == language {
			return
		}
		language = next
		labels := make(map[string]headingLabels)
		if route.mode == "module" {
			for _, sec := range s.moduleSections(route.module) {
				labels[sec.ID] = headingLabels{title: sec.Title}
			}
		} else {
			detail, reading, _ := s.entryContent(catalogEntry(route.code))
			for _, st := range detail.Stages {
				labels[st.ID] = headingLabels{title: st.Title, settings: st.SettingsTitle}
			}
			for _, sec := range reading {
				labels[sec.ID] = headingLabels{title: sec.Title}
			}
		}
		d.labels.Set(new(labels))
	})
}
