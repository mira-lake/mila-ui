package gallery

import (
	"math"
	"slices"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Cards share one keyed parent across regrouping, filtering and scrolling.
// Only the overscan window and interacted native controls have a live view.
type tileKey struct {
	kind string
	page int
	id   string
}

func (k tileKey) String() string {
	if k.kind == "" {
		return "example-" + strconv.Itoa(k.page)
	}
	if k.kind == "space" {
		return "space-" + strconv.Itoa(k.page)
	}
	return k.kind + "-" + k.id
}

type catalogTile struct {
	key           tileKey
	revision      uint64
	row           catalogRowKey
	label         string
	count         int
	width, height float32
	hidden, tag   bool
}
type catalogSnap struct {
	tiles []catalogTile
	keys  []string
	byKey map[string]int
}

func catalogSnapshot(tiles []catalogTile) *catalogSnap {
	cloned := slices.Clone(tiles)
	snap := &catalogSnap{tiles: cloned, keys: make([]string, len(cloned)), byKey: make(map[string]int, len(cloned))}
	for i, t := range cloned {
		key := t.key.String()
		snap.keys[i], snap.byKey[key] = key, i
	}
	return snap
}

type catalogWindow struct {
	filter                            galleryFilter
	locale, font                      string
	width, height, scrollY, maxY, bar float32
	visible                           bool
	measurements                      uint64
}

func (s *State) browserCatalog(layout func() catalogMeasure, viewport ui.Reader[ui.Size]) {
	b, w := &s.Browser, s.window
	tok := theme.TokensOf()
	showFilter := func() bool { return s.currentFilter() != (galleryFilter{}) }
	bar := ui.Row().Key("catalog-filter-bar").Hidden(func() bool { return !showFilter() }).Style(style.Width(style.Fill), style.Gap(8), style.Wrap(true), style.Align(style.Center))
	bar.Children(func() {
		ui.Text(func() string {
			return galleryText(s.currentLocale(), "searchQuery", map[string]any{"query": w.query.Get()})
		}).Hidden(textEquals(w.query, "")).Style(style.FontSize(14), paintutil.SecondaryText(tok))
		button.Button(browserLabel("shellClear"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Key("browser-reset").OnClick(func() { s.navigateBrowser(-1, "", true) })
	})
	ui.Show(func() bool {
		s.currentFilter()
		return s.cachedCatalogProjection().total == 0
	}, func() {
		ui.Text(browserLabel("shellNoResults")).Style(style.FontSize(18))
		ui.Text(browserLabel("shellNoResultsHelp")).Style(style.FontSize(14), paintutil.TertiaryText(tok))
	})
	items := ui.NewSignal(catalogSnapshot(nil))
	measurements := ui.NewSignal(uint64(0))
	barSize := bar.Size()
	size := w.ctx.Size()
	readers.WatchAny(func() any {
		if w.route.Get().mode != "catalog" {
			return nil
		}
		h := viewport.Get().Height
		if h <= 0 {
			h = max(360, size.Get().Height-browserToolbarHeight)
		}
		win := catalogWindow{visible: true, filter: s.currentFilter(), locale: s.currentLocale(), font: w.ctx.Theme().Font, width: layout().content, height: h, scrollY: b.CatalogScroll.Y(), maxY: b.CatalogScroll.MaxY(), measurements: measurements.Get()}
		if showFilter() {
			win.bar = barSize.Get().Height
			if win.bar <= 0 {
				win.bar = 28
			}
		}
		return win
	}, func(next, _ any) {
		if s.closed {
			return
		}
		win, _ := next.(catalogWindow)
		previous := items.Peek().tiles
		if tiles := s.catalogTiles(win, previous); !catalogTilesEqual(tiles, previous) {
			items.Set(catalogSnapshot(tiles))
		}
	})
	ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.GapX(16), style.Align(style.Stretch)).Children(func() {
		ui.For(func() []string { return items.Get().keys }, stringKey, func(key string) {
			// Preserve the row and wake its bindings only when this tile changes.
			var curTile catalogTile
			var hasTile bool
			tileVer := memoVersion(func() bool {
				snap := items.Get()
				next := catalogTile{hidden: true}
				if i, ok := snap.byKey[key]; ok {
					next = snap.tiles[i]
				}
				if !hasTile || next != curTile {
					curTile, hasTile = next, true
					return true
				}
				return false
			})
			getTile := func() catalogTile { tileVer.Get(); return curTile }
			tileVer.Peek()
			tile := curTile
			switch tile.key.kind {
			case "space":
				ui.Box().Style(style.Width(style.Fill), style.Height(func() float32 { return getTile().height }))
			case "group", "module":
				s.catalogHeading(tile, getTile)
			default:
				entry := catalogEntry(tile.key.page)
				card := s.catalogCard(entry, getTile)
				size := card.Size()
				readers.WatchAny(func() any {
					t := getTile()
					return catalogRowMeasurement{revision: t.revision, row: t.row, hidden: t.hidden, width: t.width, size: size.Get()}
				}, func(next, _ any) {
					m := next.(catalogRowMeasurement)
					if s.closed || m.revision != b.catalogLayoutRevision || m.hidden || m.size.Height <= 0 || math.Abs(float64(m.width-m.size.Width)) > 1 || b.CatalogRowHeights[m.row] == m.size.Height {
						return
					}
					b.CatalogRowHeights[m.row] = m.size.Height
					measurements.Update(func(n uint64) uint64 { return n + 1 })
				})
				if index := reorderListIndex(entry.ID); index >= 0 {
					ui.Watch(func() bool { return getTile().hidden }, func(hidden, _ bool) {
						if hidden {
							s.ReorderLists.Previews[index].State.Cancel()
						}
					})
				}
			}
		})
	})
}

type catalogRowMeasurement struct {
	revision uint64
	row      catalogRowKey
	width    float32
	hidden   bool
	size     ui.Size
}

func (s *State) catalogTiles(win catalogWindow, previous []catalogTile) []catalogTile {
	b := &s.Browser
	clear(b.CatalogMountedRows)
	b.CatalogMountedRows = b.CatalogMountedRows[:0]
	clear(b.catalogTileScratch)
	tiles := b.catalogTileScratch[:0]
	visible := 0
	if win.visible {
		columns := max(1, int((win.width+16)/316))
		if b.CatalogRowHeights == nil {
			b.CatalogRowHeights = make(map[catalogRowKey]float32, 180)
		}
		if b.CatalogLayoutWidth != win.width || b.CatalogLayoutLocale != win.locale || b.CatalogLayoutQuery != win.filter.query || b.CatalogLayoutCategory != win.filter.category || b.CatalogLayoutFont != win.font {
			clear(b.CatalogRowHeights)
			b.catalogLayoutRevision++
			b.CatalogLayoutWidth = win.width
			b.CatalogLayoutLocale, b.CatalogLayoutFont = win.locale, win.font
			b.CatalogLayoutQuery, b.CatalogLayoutCategory = win.filter.query, win.filter.category
		}
		b.catalogLastViewportH = win.height
		base := catalogScrollTopPad
		if win.bar > 0 {
			base += win.bar + 24
		}
		planKey := catalogPlanCacheKey{
			valid:        true,
			layoutRev:    b.catalogLayoutRevision,
			measurements: win.measurements,
			columns:      columns,
			base:         base,
		}
		plan := &b.catalogPlan
		if b.catalogPlanKey != planKey {
			plan = b.planCatalog(s.cachedCatalogProjection(), columns, base)
			b.catalogPlanKey = planKey
		}
		y := min(max(0, win.scrollY), max(0, plan.height-win.height))
		const overscan = 480
		top, bottom := y-overscan, y+win.height+overscan
		target := s.catalogScrollTarget(plan, win.height)
		if b.CatalogActiveTarget != target {
			b.CatalogActiveTarget = target
			b.catalogTarget.Set(target)
		}
		cursor := base
		gap := func(to float32) {
			// The plan can span hundreds of thousands of DIPs. Subtracting
			// two float32 positions then shifts an unchanged spacer by a
			// fraction of a pixel as each row reports its measured height.
			if h := float32(math.Round(float64(to - cursor))); h > 0 {
				tiles = append(tiles, catalogTile{key: tileKey{kind: "space", page: len(tiles)}, height: h})
			}
			cursor = to
		}
		for _, g := range plan.groups {
			if g.entryCount == 0 || g.bottom < top || g.top > bottom {
				continue
			}
			if g.top+44 >= top {
				gap(g.top)
				tiles = append(tiles, catalogTile{key: tileKey{kind: "group", id: g.name}, label: g.name, count: g.entryCount})
				cursor += 44
			}
			for _, sub := range plan.subsections[g.firstSub:g.endSub] {
				if sub.bottom < top || sub.top > bottom {
					continue
				}
				if sub.module != "" && sub.top+40 >= top {
					gap(sub.top)
					tiles = append(tiles, catalogTile{key: tileKey{kind: "module", id: sub.key}, label: sub.module, count: len(sub.entries)})
					cursor += 40
				}
				width := (win.width - float32(sub.columns-1)*16) / float32(sub.columns)
				for i, row := range plan.rows[sub.firstRow:sub.endRow] {
					if row.top+row.height < top || row.top > bottom {
						continue
					}
					gap(row.top)
					key := catalogRowKey{subKey: sub.key, row: i}
					b.CatalogMountedRows = append(b.CatalogMountedRows, catalogMountedRow{key: key, entries: row.entries})
					for _, e := range row.entries {
						tiles = append(tiles, catalogTile{key: tileKey{page: e.Index}, revision: b.catalogLayoutRevision, row: key, width: width, height: row.previewHeight, tag: sub.mergedSingles})
						visible++
					}
					cursor += row.height
				}
			}
		}
		gap(max(base, plan.height-24))
	} else if b.catalogPlan.height > 0 {
		tiles = append(tiles, catalogTile{key: tileKey{kind: "space"}, height: b.catalogPlan.height})
	}
	b.LastFrameVisiblePreviews, b.LastFrameHiddenPreviews = visible, 0
	var present map[int]struct{}
	for _, t := range previous {
		if t.key.kind != "" || !s.retainsHiddenCatalogPreview(catalogEntry(t.key.page)) {
			continue
		}
		if present == nil {
			present = make(map[int]struct{}, len(tiles))
			for _, cur := range tiles {
				if cur.key.kind == "" {
					present[cur.key.page] = struct{}{}
				}
			}
		}
		if _, ok := present[t.key.page]; ok {
			continue
		}
		present[t.key.page] = struct{}{}
		t.hidden = true
		tiles = append(tiles, t)
		b.LastFrameHiddenPreviews++
	}
	b.catalogTileScratch = tiles
	return tiles
}

func catalogTilesEqual(a, b []catalogTile) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (s *State) catalogHeading(tile catalogTile, read func() catalogTile) {
	tok := theme.TokensOf()
	label := func() string { return navigationText(s.currentLocale(), tile.label) }
	if tile.key.kind == "group" {
		ui.Row().Style(style.Width(style.Fill), style.Height(44), style.Padding(0, 0, 20, 0), style.Gap(10), style.Align(style.Center)).Children(func() {
			ui.Text(label).Style(style.FontSize(18), style.FontWeight(600))
			ui.Text(func() string { return strconv.Itoa(read().count) }).Style(style.FontSize(12), paintutil.TertiaryText(tok))
		})
		return
	}
	key := tile.key.id
	ui.Row().Style(style.Width(style.Fill), style.Height(40), style.Padding(0, 0, 12, 0), style.Gap(8), style.Align(style.Center)).Children(func() {
		ui.Text(func() string { return label() + " · " + strconv.Itoa(read().count) }).Style(style.FontSize(14), style.FontWeight(600), paintutil.SecondaryText(tok))
		ui.Spacer()
		if n := len(browserModuleEntries(key)); n > 1 {
			button.Button(browserLabel("moduleViewAll", map[string]any{"count": n}), button.Options{EndIcon: icons.ArrowRight, Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Key("open-module").OnClick(func() { s.showAllVariants(key) })
		}
	})
}
