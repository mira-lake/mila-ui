package gallery

import (
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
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

func (s *State) browserCatalogToolbar(c *ui.Context, available float32) {
	total := s.cachedCatalogProjection().total
	title := navigationText(c.Locale(), s.Category)
	if title == "" && s.Category != "" {
		title = catalogCategoryLabel(c.Locale(), s.Category)
	}
	if title == "" {
		title = galleryText(c.Locale(), "shellComponents")
	}
	catOuter, _, catPad := browserCatalogLayout(available)
	tok := uitheme.TokensOf(c)
	divider := ui.Transparent
	if s.Browser.CatalogScroll.Y > 0.5 {
		divider = browserCatalogBorder(tok)
	}
	c.Key("browser-catalog-toolbar")
	ui.Column(c).FillWidth().AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(divider).Children(func() {
		ui.Row(c).Width(catOuter).Padding(16, catPad, 14, catPad).Gap(12).Wrap().Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Shrink(0).MaxWidthPercent(100).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, title).FontSize(28).FontWeight(600)
				ui.Text(c, galleryText(c.Locale(), "exampleCount", map[string]any{"count": total})).FontSize(12).TextColor(tok.Text.Tertiary)
			})
			ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
				s.browserPaletteButton(c)
				ui.Text(c, galleryText(c.Locale(), "shellCategory")).FontSize(uitheme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Tertiary)
				identities := browserCategoryIdentities
				options := browserCategoryOptions(c.Locale())
				label := ""
				for i, group := range identities {
					if s.Category == group {
						label = options[i]
						break
					}
				}
				c.Key("browser-category")
				ui.Select(c, &label, options).Label(galleryText(c.Locale(), "shellCategory")).Width(196).OnChange(func() {
					for i, option := range options {
						if label == option {
							group := identities[i]
							if group != "" && !s.browserQueryIncludesTarget(group) {
								s.navigateBrowser(-1, group, true)
							} else {
								s.browserNavigate(-1, group)
							}
							return
						}
					}
				})
			})
		})
	})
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
	scrollMax := s.Browser.CatalogScroll.MaxY
	if scrollMax <= 0 {
		scrollMax = max(float32(0), plan.height-viewportH)
	}
	effectiveY := min(max(float32(0), s.Browser.CatalogScroll.Y), scrollMax)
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
	tok := uitheme.TokensOf(c)
	c.Key(e.Index)
	card := ui.Column(c).Bind(&hdl.card).Width(cardWidth).Radius(tok.Radius.Panel).Border(uitheme.BorderWidthBase, browserCatalogBorder(tok)).Background(browserCatalogSurface(tok)).Clip()
	if card.Hovered() {
		card.BorderColor(browserCatalogHoverBorder(tok))
		if tok.Mode != uitheme.AppearanceBlack {
			card.Background(browserCatalogHoverSurface(tok))
		}
	}
	card.Children(func() {
		c.Key("preview")
		ui.Column(c).Bind(&hdl.preview).FillWidth().Height(previewHeight).Clip().Padding(catalogPreviewInset).Center().Children(func() { s.browserPreview(c, e) })
		ui.Column(c).FillWidth().Grow(1).Padding(0, 16, 12, 16).Gap(4).Children(func() {
			if showFamilyTag && e.NavigationModule != "" {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					pill := ui.Row(c).Padding(2, 7).Radius(tok.Radius.Small).AlignItems(ui.Center).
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
			title := button.Button(c, name, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).FillWidth().MinWidth(0).Justify(ui.Start).Padding(0).Height(26).FontSize(16).FontWeight(600).TextColor(tok.Text.Primary).OnClick(func() { s.browserNavigate(e.Index, "~") })
			if s.catalogTitleOverflows(c, e.Index, name, cardWidth) {
				title.Tooltip(name)
			}
			if !strings.HasPrefix(c.Locale(), "en") {
				ui.Text(c, e.EnglishName).Width(cardWidth - 34).FontSize(12).TextColor(tok.Text.Secondary).Selectable()
			}
			ui.Text(c, catalogSummary(c.Locale(), e)).Width(cardWidth - 34).FontSize(13).LineHeight(1.4).TextColor(tok.Text.Secondary)
			ui.Box(c).Grow(1)
			ui.Row(c).FillWidth().Margin(4, 0, 0, 0).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, e.Code).Font(uitheme.TokensOf(c).Typography.MonoFont).FontSize(11).TextColor(tok.Text.Secondary).Selectable()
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
	if strings.TrimSpace(s.Query) == "" && (category == "" || slices.Contains(browserGroups, category)) {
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
	tok := uitheme.TokensOf(c)
	projection := s.cachedCatalogProjection()
	total := projection.total
	hasFilterBar := s.Query != "" || s.Category != ""
	if hasFilterBar {
		ui.Row(c.Key("catalog-filter-bar")).Bind(&b.catalogFilterBar).FillWidth().Gap(8).Wrap().AlignItems(ui.Center).Children(func() {
			if s.Query != "" {
				ui.Text(c, galleryText(c.Locale(), "searchQuery", map[string]any{"query": s.Query})).FontSize(14).TextColor(tok.Text.Secondary)
			}
			action(c, "browser-reset", galleryText(c.Locale(), "shellClear"), button.Style{Variant: button.Quiet, Size: button.Small}, func() { s.Query = ""; s.browserNavigate(-1, "") })
		})
	}
	if total == 0 {
		ui.Text(c, galleryText(c.Locale(), "shellNoResults")).FontSize(18)
		ui.Text(c, galleryText(c.Locale(), "shellNoResultsHelp")).FontSize(14).TextColor(tok.Text.Tertiary)
	}
	columns := max(1, int((width+16)/316))
	locale := c.Locale()
	// A row number identifies members only within one filter projection. Discard
	// its pending committed measurements before a new projection can consume them.
	layoutChanged := b.CatalogRowHeights == nil || b.CatalogLayoutColumns != columns || b.CatalogLayoutWidth != width || b.CatalogLayoutLocale != locale || b.CatalogLayoutQuery != s.Query || b.CatalogLayoutCategory != s.Category || b.CatalogLayoutFont != c.Theme().Font
	if layoutChanged {
		if b.CatalogRowHeights == nil {
			b.CatalogRowHeights = make(map[catalogRowKey]float32, 180)
		} else {
			clear(b.CatalogRowHeights)
		}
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

	baseY := catalogScrollTopPad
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
	b.catalogLastViewportH = viewportH
	maxScroll := max(float32(0), plan.height-viewportH)
	effectiveY := b.CatalogScroll.Y
	if effectiveY < 0 {
		effectiveY = 0
	} else if effectiveY > maxScroll {
		effectiveY = maxScroll
	}
	if s.Mode == "catalog" {
		activeTarget := ""
		if total > 0 {
			activeTarget = s.catalogScrollTarget(plan, viewportH)
		}
		if b.CatalogActiveTarget != activeTarget {
			b.CatalogActiveTarget = activeTarget
			c.Invalidate()
		}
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
				ui.Text(c, strconv.Itoa(layoutGroup.entryCount)).FontSize(12).TextColor(tok.Text.Tertiary)
			})
			for _, sub := range subsections {
				modKey := sub.key
				retentionEntries := sub.entries
				if len(b.InteractedCatalogCards) > 0 {
					if canonical := catalogSearch.byCatalogSection[modKey]; canonical != nil {
						retentionEntries = canonical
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
							ui.Text(c, navigationText(c.Locale(), sub.module)+" · "+strconv.Itoa(len(sub.entries))).FontSize(14).FontWeight(600).TextColor(tok.Text.Secondary)
							ui.Box(c).Grow(1)
							if totalInMod > 1 {
								c.Key("open-module")
								button.Button(c, galleryText(c.Locale(), "moduleViewAll", map[string]any{"count": totalInMod}), button.Options{
									EndIcon: icons.ArrowRight(),
									Style:   button.Style{Variant: button.Quiet, Size: button.Small},
								}).OnClick(func() { s.Query = ""; s.browserNavigateModule(modKey) })
							}
						})
					}
					secCols := sub.columns
					if secCols <= 0 {
						secCols = columns
					}
					secCardWidth := (width - float32(secCols-1)*16) / float32(secCols)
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
									s.renderCatalogCardWithTag(c, e, secCardWidth, row.previewHeight, sub.mergedSingles)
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
			if len(b.InteractedCatalogCards) > 0 && projection.visibleSectionKeys != nil {
				for _, canon := range catalogSearch.byGroupCatalogSections[group] {
					if !projection.visibleSectionKeys[canon.key] {
						s.renderHiddenCatalogSection(c, canon)
					}
				}
			}
		})
	}
}

// browserCatalogSurface resolves the semantic directory card backing across
// light, dark, and OLED black appearances.
func browserCatalogSurface(tok uitheme.Tokens) ui.Color {
	switch tok.Mode {
	case uitheme.AppearanceBlack:
		return tok.Surface.Canvas
	case uitheme.AppearanceDark:
		return tok.Surface.Subtle
	default:
		return tok.Surface.Raised
	}
}

func browserCatalogBorder(tok uitheme.Tokens) ui.Color {
	if tok.Mode == uitheme.AppearanceBlack {
		return tok.Border.Subtle
	}
	return tok.Border.Hairline
}

func browserCatalogHoverBorder(tok uitheme.Tokens) ui.Color {
	if tok.Mode == uitheme.AppearanceBlack {
		return tok.Border.Strong
	}
	return tok.Border.Control
}

func browserCatalogHoverSurface(tok uitheme.Tokens) ui.Color {
	switch tok.Mode {
	case uitheme.AppearanceDark:
		return tok.Surface.Base
	default:
		return tok.Surface.Overlay
	}
}
