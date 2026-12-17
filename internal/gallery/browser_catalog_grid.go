package gallery

import (
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

const catalogScrollTopPad float32 = 12

var browserCategoryIdentities = append([]string{""}, browserGroups...)

type browserCategoryLocaleSlot struct {
	once    sync.Once
	options []string
}

var browserCategoryLocaleSlots = sync.OnceValue(func() map[string]*browserCategoryLocaleSlot {
	slots := make(map[string]*browserCategoryLocaleSlot)
	for _, language := range galleryCatalog.Languages() {
		slots[language] = &browserCategoryLocaleSlot{}
	}
	return slots
})

func buildBrowserCategoryOptions(locale string) []string {
	options := make([]string, len(browserCategoryIdentities))
	for i, group := range browserCategoryIdentities {
		if group == "" {
			options[i] = galleryText(locale, "shellAll")
		} else {
			options[i] = navigationText(locale, group)
		}
	}
	return options[:len(options):len(options)]
}

func browserCategoryOptions(locale string) []string {
	if locale == "" {
		locale = galleryCatalog.Source()
	}
	if slot := browserCategoryLocaleSlots()[locale]; slot != nil {
		slot.once.Do(func() {
			slot.options = buildBrowserCategoryOptions(locale)
		})
		return slot.options
	}
	return buildBrowserCategoryOptions(locale)
}

func (s *State) catalogSurface() {
	b, w := &s.Browser, s.window
	size := w.ctx.Size()
	available := func() float32 {
		width := size.Get().Width
		if width >= browserNarrowWidth {
			width -= navigationWidth
		}
		return width
	}
	var curLayout catalogMeasure
	var hasLayout bool
	layoutVer := memoVersion(func() bool {
		outer, content, pad := browserCatalogLayout(available())
		next := catalogMeasure{outer, content, pad}
		if !hasLayout || next != curLayout {
			curLayout, hasLayout = next, true
			return true
		}
		return false
	})
	layout := func() catalogMeasure { layoutVer.Get(); return curLayout }
	hidden := func() bool { return w.route.Get().mode != "catalog" }
	ui.Column().Hidden(hidden).Style(style.Width(available), style.MinWidth(0), style.MinHeight(0)).Children(func() {
		s.browserCatalogToolbar(layout)
		viewport := ui.ScrollView().Key("browser-catalog").Ref(&b.catalogViewport).TrackScroll(b.CatalogScroll).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Align(style.Center))
		ui.OnCleanup(func() {
			if b.catalogViewport == viewport {
				b.catalogViewport = ui.Element{}
			}
		})
		viewport.Children(func() {
			ui.Column().Style(style.Dynamic(func() style.Attr {
				l := layout()
				return style.Of(style.Width(l.outer), style.Padding(catalogScrollTopPad, l.pad, 48, l.pad))
			}), style.Gap(24)).Children(func() {
				s.browserCatalog(layout, viewport.Size())
			})
		})
	})
}

type catalogMeasure struct{ outer, content, pad float32 }

func (s *State) browserCatalogToolbar(layout func() catalogMeasure) {
	tok := uitheme.TokensOf()
	category := s.window.category
	ui.Column().Key("browser-catalog-toolbar").Style(style.Width(style.Fill), style.Align(style.Center), style.BorderWidth(0, 0, 1, 0), style.BorderColor(func() style.Color {
		if s.Browser.CatalogScroll.Y() > .5 {
			return browserCatalogBorder(*tok.Get())
		}
		return style.Transparent
	})).Children(func() {
		ui.Row().Style(style.Dynamic(func() style.Attr {
			l := layout()
			return style.Of(style.Width(l.outer), style.Padding(16, l.pad, 14, l.pad))
		}), style.Gap(12), style.Wrap(true), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
			ui.Row().Style(style.NoShrink(true), style.MaxWidth(style.Percent(100)), style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
				ui.Text(func() string {
					group := category.Get()
					locale := s.currentLocale()
					title := navigationText(locale, group)
					if title == "" && group != "" {
						title = catalogCategoryLabel(locale, group)
					}
					if title == "" {
						title = galleryText(locale, "shellComponents")
					}
					return title
				}).Style(style.FontSize(28), style.FontWeight(600))
				ui.Text(func() string {
					s.currentFilter()
					return galleryText(s.currentLocale(), "exampleCount", map[string]any{"count": s.cachedCatalogProjection().total})
				}).Style(style.FontSize(12), paintutil.TertiaryText(tok))
			})
			ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
				size := ui.Current().Size()
				ui.Show(func() bool { return size.Get().Width < browserNarrowWidth }, func() { s.browserPaletteButton() })
				title := browserLabel("shellCategory")
				ui.Text(title).Style(paintutil.Caption(tok))
				options := func() []string { return browserCategoryOptions(s.currentLocale()) }
				label := ui.NewSignal("")
				ui.Watch(func() string {
					if i := stringIndex(browserCategoryIdentities, category.Get()); i >= 0 {
						return options()[i]
					}
					return ""
				}, func(v, _ string) { label.Set(v) })
				ui.Select(label, options).Key("browser-category").Label(title).Style(style.Width(196)).OnChange(func() {
					if i := stringIndex(options(), label.Peek()); i >= 0 {
						group := browserCategoryIdentities[i]
						s.navigateBrowser(-1, group, group != "" && !s.browserQueryIncludesTarget(group))
					}
				})
			})
		})
	})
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
	top, bottom      float32
}

type catalogLayoutSubsection struct {
	catalogSection
	columns          int
	top, bottom      float32
	firstRow, endRow int
}

func catalogSectionColumns(baseColumns, count int) int {
	if baseColumns <= 2 || count <= 2 {
		return baseColumns
	}
	// Avoid a single orphan card alone on the last row when a balanced column
	// count distributes the section cleanly across the same content measure.
	if count == 4 && baseColumns == 3 {
		return 2
	}
	if baseColumns >= 4 && count%baseColumns == 1 && count%(baseColumns-1) != 1 {
		return baseColumns - 1
	}
	return baseColumns
}

type catalogLayoutRow struct {
	entries                    []CatalogEntry
	top, height, previewHeight float32
}

func (b *browserState) planCatalog(projection catalogProjection, columns int, top float32) *catalogLayoutPlan {
	plan := &b.catalogPlan
	clear(plan.subsections)
	clear(plan.rows)
	plan.groups, plan.subsections, plan.rows = plan.groups[:0], plan.subsections[:0], plan.rows[:0]
	y := top
	for _, name := range projection.groups {
		entries, sections := projection.groupCatalogSections(name)
		group := catalogLayoutGroup{name: name, entryCount: len(entries), firstSub: len(plan.subsections), top: y}
		if len(entries) > 0 {
			y += 44 // Group heading and its gap.
			for i, sec := range sections {
				if i > 0 {
					y += 20
				}
				secCols := catalogSectionColumns(columns, len(sec.entries))
				section := catalogLayoutSubsection{
					catalogSection: sec,
					columns:        secCols,
					top:            y,
					firstRow:       len(plan.rows),
				}
				if sec.module != "" {
					y += 40 // Module heading and its gap.
				}
				for start, row := 0, 0; start < len(sec.entries); start, row = start+secCols, row+1 {
					if row > 0 {
						y += 16
					}
					rowEntries := sec.entries[start:min(start+secCols, len(sec.entries))]
					preview := catalogRowPreviewHeight(rowEntries)
					height := b.CatalogRowHeights[catalogRowKey{subKey: sec.key, row: row}]
					if height <= 0 {
						height = preview + 144
						// English cards omit the second title line and its gap.
						if strings.HasPrefix(b.CatalogLayoutLocale, "en") {
							height -= 22
						}
						if sec.mergedSingles {
							height += 24
						}
					}
					plan.rows = append(plan.rows, catalogLayoutRow{rowEntries, y, height, preview})
					y += height
				}
				section.bottom, section.endRow = y, len(plan.rows)
				plan.subsections = append(plan.subsections, section)
			}
			y += 24 // The next group's gap, or the last group's bottom padding.
		}
		group.bottom = y
		group.endSub = len(plan.subsections)
		plan.groups = append(plan.groups, group)
	}
	plan.height = y
	return plan
}

// catalogScrollTarget resolves the sidebar target from the active layout plan
// using the committed CatalogScroll.MaxY for bottom-reach detection when available.
func (s *State) catalogScrollTarget(plan *catalogLayoutPlan, viewportH float32) string {
	if plan == nil {
		return ""
	}
	scrollMax := s.Browser.CatalogScroll.MaxY()
	if scrollMax <= 0 {
		scrollMax = max(float32(0), plan.height-viewportH)
	}
	effectiveY := min(max(float32(0), s.Browser.CatalogScroll.Y()), scrollMax)
	return catalogScrollTargetForPlan(plan, effectiveY, viewportH, scrollMax)
}

// catalogScrollTargetForPlan resolves the sidebar group or module matching the
// current catalog scroll position. Returning "" falls back to the route target
// at the top of the list.
func catalogScrollTargetForPlan(plan *catalogLayoutPlan, effectiveY, viewportH, maxScroll float32) string {
	if plan == nil || len(plan.groups) == 0 || effectiveY <= 8 {
		return ""
	}
	lead := min(float32(72), max(float32(16), viewportH/4))
	anchorY := effectiveY + lead
	var chosen *catalogLayoutGroup
	for i := range plan.groups {
		g := &plan.groups[i]
		if g.entryCount == 0 {
			continue
		}
		if g.top <= anchorY {
			chosen = g
		} else {
			break
		}
	}
	var activeSub *catalogLayoutSubsection
	normalTarget := ""
	if chosen != nil {
		if chosen.name == pendingGroup {
			normalTarget = pendingGroup
		} else {
			subs := plan.subsections[chosen.firstSub:chosen.endSub]
			for i := range subs {
				if subs[i].top <= anchorY {
					activeSub = &subs[i]
				} else {
					break
				}
			}
			switch {
			case activeSub == nil:
				normalTarget = chosen.name
			case !activeSub.mergedSingles && activeSub.module != "":
				normalTarget = activeSub.key
			default:
				rows := plan.rows[activeSub.firstRow:activeSub.endRow]
				if len(rows) == 0 {
					normalTarget = chosen.name
				} else {
					activeRow := rows[0]
					for _, row := range rows {
						if row.top <= anchorY {
							activeRow = row
						} else {
							break
						}
					}
					if len(activeRow.entries) > 0 && activeRow.entries[0].NavigationModule != "" {
						normalTarget = browserModuleKey(chosen.name, activeRow.entries[0].NavigationModule)
					} else {
						normalTarget = chosen.name
					}
				}
			}
		}
	}
	if maxScroll > 8 && effectiveY >= maxScroll-2 {
		for i := len(plan.groups) - 1; i >= 0; i-- {
			g := plan.groups[i]
			if g.entryCount == 0 {
				continue
			}
			// If the reading anchor is already inside a trailing merged-singles grid
			// where multiple rows fit in the viewport, keep the viewport's top-row
			// module rather than jumping abruptly to the last row on the final pixels.
			if g.endSub > g.firstSub {
				lastSub := plan.subsections[g.endSub-1]
				if lastSub.mergedSingles && activeSub != nil && activeSub.key == lastSub.key && normalTarget != "" {
					return normalTarget
				}
			}
			return catalogGroupLastTarget(plan, g)
		}
	}
	return normalTarget
}

func catalogGroupLastTarget(plan *catalogLayoutPlan, g catalogLayoutGroup) string {
	if g.name == pendingGroup || g.endSub <= g.firstSub {
		return g.name
	}
	sub := plan.subsections[g.endSub-1]
	if !sub.mergedSingles && sub.module != "" {
		return sub.key
	}
	if sub.endRow > sub.firstRow {
		lastRow := plan.rows[sub.endRow-1]
		if len(lastRow.entries) > 0 && lastRow.entries[0].NavigationModule != "" {
			return browserModuleKey(g.name, lastRow.entries[0].NavigationModule)
		}
	}
	return g.name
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
	textWidth := c.ShapeText(name, style.Of(style.Font(layout.font), style.FontSize(16), style.FontWeight(600)), 0).Width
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

func (s *State) renderCatalogCard(e CatalogEntry, cardWidth, previewHeight float32) {
	s.Browser.LastFrameVisiblePreviews++
	s.catalogCard(e, func() catalogTile { return catalogTile{width: cardWidth, height: previewHeight} })
}

func (s *State) catalogCard(e CatalogEntry, tile func() catalogTile) ui.Element {
	b := &s.Browser
	if b.VisitedCatalogCards == nil {
		b.VisitedCatalogCards = make(map[int]bool, 64)
	}
	b.VisitedCatalogCards[e.Index] = true
	if b.catalogMountProbe != nil {
		b.catalogMountProbe(e.Index)
	}
	hdl := b.cardHandles(e.Index)
	tok := uitheme.TokensOf()
	c := ui.Current()
	locale := c.Locale
	card := ui.Column().Key(e.Index).Ref(&hdl.card).Hidden(func() bool { return tile().hidden }).Style(
		style.Width(func() float32 { return tile().width }), style.Overflow(style.Clip), style.BorderWidth(uitheme.BorderWidthBase),
		uitheme.Style(func(t *uitheme.Tokens) style.Attr {
			bg := browserCatalogSurface(*t)
			hover := browserCatalogHoverSurface(*t)
			if t.Mode == uitheme.AppearanceBlack {
				hover = bg
			}
			return style.Of(style.Radius(t.Radius.Panel), style.Background(bg), style.BorderColor(browserCatalogBorder(*t)), style.Hover(style.BorderColor(browserCatalogHoverBorder(*t)), style.Background(hover)))
		}),
	)
	card.Children(func() {
		preview := ui.Column().Key("preview").Ref(&hdl.preview).Style(style.Width(style.Fill), style.Height(func() float32 { return tile().height }), style.Overflow(style.Clip), style.Padding(catalogPreviewInset), style.Align(style.Center), style.Justify(style.Center))
		preview.Children(func() { s.browserPreview(e) })
		ui.Watch(preview.FocusWithin, func(focused, _ bool) {
			if focused {
				if b.InteractedCatalogCards == nil {
					b.InteractedCatalogCards = make(map[int]bool, 16)
				}
				b.InteractedCatalogCards[e.Index] = true
			}
		})
		ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.Padding(0, 16, 12, 16), style.Gap(4)).Children(func() {
			if e.NavigationModule != "" {
				ui.Show(func() bool { return tile().tag }, func() {
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
						ui.Row().Style(style.Padding(2, 7), style.Align(style.Center), uitheme.Style(func(t *uitheme.Tokens) style.Attr {
							bg := t.Surface.Inset
							if t.Mode == uitheme.AppearanceBlack {
								bg = t.Surface.Canvas
							}
							return style.Of(style.Radius(t.Radius.Small), style.Background(bg), style.BorderWidth(uitheme.BorderWidthBase), style.BorderColor(t.Border.Subtle))
						})).Children(func() {
							ui.Text(func() string { return navigationText(locale(), e.NavigationModule) }).Style(style.FontSize(11), style.FontWeight(500), paintutil.SecondaryText(tok), style.SingleLine(true))
						})
					})
				})
			}
			name := func() string {
				language := locale()
				if language == "en" || strings.HasPrefix(language, "en-") {
					return displayName(language, e)
				}
				return sidebarLabel(language, e)
			}
			open := func() { s.browserNavigate(e.Index, "~") }
			button.Button(name, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Key("open").Style(style.Width(style.Fill), style.MinWidth(0), style.Justify(style.Start), style.Padding(0), style.Height(26), style.FontSize(16), style.FontWeight(600), paintutil.PrimaryText(tok)).OnClick(open).Tooltip(func() string {
				if text := name(); s.catalogTitleOverflows(c, e.Index, text, tile().width) {
					return text
				}
				return ""
			})
			textWidth := func() float32 { return max(0, tile().width-34) }
			ui.Text(e.EnglishName).Hidden(func() bool { return strings.HasPrefix(locale(), "en") }).Style(style.Width(textWidth), style.FontSize(12), paintutil.SecondaryText(tok)).Selectable()
			ui.Text(func() string { return catalogSummary(locale(), e) }).Style(style.Width(textWidth), style.FontSize(13), style.LineHeight(1.4), paintutil.SecondaryText(tok))
			ui.Spacer()
			ui.Row().Style(style.Width(style.Fill), style.Margin(4, 0, 0, 0), style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.Text(e.Code).Style(style.Font(func() string { return tok.Get().Typography.MonoFont }), style.FontSize(11), paintutil.SecondaryText(tok)).Selectable()
				ui.Spacer()
				button.Button(browserLabel("shellOpen"), button.Options{EndIcon: icons.ArrowRight, Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Key("example").Style(style.FontSize(12), style.Height(26), style.Padding(0, 6)).OnClick(open)
			})
		})
	})
	return card
}

func (s *State) cachedCatalogProjection() catalogProjection {
	return s.catalogProjectionFor(s.Category)
}

func (s *State) catalogProjectionFor(category string) catalogProjection {
	if category == "全部组件" || category == "全部分类" {
		category = ""
	}
	b := &s.Browser
	if !b.CatalogFilterReady || b.CatalogFilterQuery != s.Query || b.catalogFilterLocale != s.locale {
		b.CatalogFilter = catalogProjection{}
		b.CatalogFilterCategory = ""
		b.unscopedFilter = nil
		b.CatalogFilterReady = true
		b.CatalogFilterQuery = s.Query
		b.catalogFilterLocale = s.locale
	}
	if strings.TrimSpace(s.Query) == "" && (category == "" || stringContains(browserGroups, category)) {
		return browserCatalogProjection("", category)
	}
	if category == "" {
		if b.unscopedFilter == nil {
			projection := browserCatalogProjection(s.Query, "")
			b.unscopedFilter = &projection
		}
		return *b.unscopedFilter
	}
	if b.CatalogFilterCategory != category {
		b.CatalogFilter = browserCatalogProjection(s.Query, category)
		b.CatalogFilterCategory = category
	}
	return b.CatalogFilter
}

// browserCatalogSurface resolves the semantic directory card backing across
// light, dark, and OLED black appearances.
func browserCatalogSurface(tok uitheme.Tokens) style.Color {
	switch tok.Mode {
	case uitheme.AppearanceBlack:
		return tok.Surface.Canvas
	case uitheme.AppearanceDark:
		return tok.Surface.Subtle
	default:
		return tok.Surface.Raised
	}
}

func browserCatalogBorder(tok uitheme.Tokens) style.Color {
	if tok.Mode == uitheme.AppearanceBlack {
		return tok.Border.Subtle
	}
	return tok.Border.Hairline
}

func browserCatalogHoverBorder(tok uitheme.Tokens) style.Color {
	if tok.Mode == uitheme.AppearanceBlack {
		return tok.Border.Strong
	}
	return tok.Border.Control
}

func browserCatalogHoverSurface(tok uitheme.Tokens) style.Color {
	switch tok.Mode {
	case uitheme.AppearanceDark:
		return tok.Surface.Base
	default:
		return tok.Surface.Overlay
	}
}
