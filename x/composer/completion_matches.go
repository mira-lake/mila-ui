package composer

import (
	"cmp"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/ui/icons"
)

type completionRankCacheKey struct {
	triggerKind       composercore.TriggerKind
	pubKind           TriggerKind
	query             string
	variantHint       string
	effectiveCategory string
	showHidden        bool
	loading           bool
}

type dirSortKey struct {
	prefix            uint64
	index, recentRank int
	folder            bool
	label             string
	selectedVariant   string
}

type completionRankCache struct {
	sourceValid          bool
	sourceItems          []CompletionItem
	valid                bool
	key                  completionRankCacheKey
	configuredCategories []CompletionCategory
	lastVariants         map[composercore.ItemKey]string
	categories           []CompletionCategory
	matches              []completionMatch
	groupHeaders         int
	hasVariantRows       bool
	slotsValid           bool
	slotsLocale          string
	slots                []completionVirtualSlot
	slotsMatchToIdx      []int
	slotsTotalH          float32
	scratchSeen          composercore.ItemOccurrences
	scratchKeys          []composercore.ItemKey
	scratchSort          []dirSortKey
}

func (c *completionRankCache) clear() {
	*c = completionRankCache{}
}

func (c *completionRankCache) invalidateSlots() {
	c.slotsValid = false
	c.slotsLocale = ""
	clear(c.slots)
	c.slots = c.slots[:0]
	c.slotsMatchToIdx = c.slotsMatchToIdx[:0]
	c.slotsTotalH = 0
}

func matchesHaveVariantRows(kind composercore.TriggerKind, matches []completionMatch) bool {
	for i := range matches {
		item := &matches[i].item
		if len(item.Variants) > 0 && !isFolderMention(kind, *item) {
			return true
		}
	}
	return false
}

func cloneCompletionItemsInto(dst, items []CompletionItem) []CompletionItem {
	if len(items) == 0 {
		return nil
	}
	if cap(dst) < len(items) {
		dst = make([]CompletionItem, len(items))
	} else {
		if len(dst) > len(items) {
			clear(dst[len(items):])
		}
		dst = dst[:len(items)]
	}
	copy(dst, items)
	for i := range dst {
		item := &dst[i]
		if len(item.Keywords) > 0 {
			item.Keywords = slices.Clone(item.Keywords)
		} else {
			item.Keywords = nil
		}
		if len(item.Variants) > 0 {
			item.Variants = slices.Clone(item.Variants)
		} else {
			item.Variants = nil
		}
		if len(item.Meta) > 0 {
			item.Meta = maps.Clone(item.Meta)
		} else {
			item.Meta = nil
		}
	}
	return dst
}

func completionItemsEqual(a, b []CompletionItem) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		x, y := &a[i], &b[i]
		if x.ID != y.ID ||
			x.Trigger != y.Trigger ||
			x.Category != y.Category ||
			x.Label != y.Label ||
			x.ShortToken != y.ShortToken ||
			x.Subtitle != y.Subtitle ||
			x.Badge != y.Badge ||
			x.Description != y.Description ||
			x.Icon != y.Icon ||
			x.DefaultVariant != y.DefaultVariant ||
			x.ArgHint != y.ArgHint ||
			x.ReplaceTrigger != y.ReplaceTrigger ||
			x.ExecuteOnSelect != y.ExecuteOnSelect ||
			x.RecentRank != y.RecentRank ||
			x.Pinned != y.Pinned ||
			!slices.Equal(x.Keywords, y.Keywords) ||
			!slices.Equal(x.Variants, y.Variants) ||
			!maps.Equal(x.Meta, y.Meta) {
			return false
		}
	}
	return true
}

type completionMatch struct {
	rowKey          composercore.ItemKey
	item            CompletionItem
	selectedVariant string
}

// variant reads the live keyboard choice: Tab and Enter can arrive before
// another build. A refreshed catalog may have removed the cycled variant.
func (m *completionMatch) variant(s *State) string {
	if v, ok := s.comp.activeVariants[m.rowKey]; ok && slices.Contains(m.item.Variants, v) {
		return v
	}
	return m.selectedVariant
}

func toCoreCandidate(item CompletionItem) composercore.Candidate {
	return composercore.Candidate{
		ID:             item.ID,
		Trigger:        toCoreTriggerKind(item.Trigger),
		Category:       item.Category,
		Label:          item.Label,
		ShortToken:     item.ShortToken,
		Subtitle:       item.Subtitle,
		Badge:          item.Badge,
		Description:    item.Description,
		Keywords:       item.Keywords,
		Variants:       item.Variants,
		DefaultVariant: item.DefaultVariant,
		ArgHint:        item.ArgHint,
		ReplaceTrigger: item.ReplaceTrigger,
		RecentRank:     item.RecentRank,
		Pinned:         item.Pinned,
		Meta:           item.Meta,
	}
}

func (s *completionSession) matchItems(state *State, o resolvedOptions, kind TriggerKind) {
	opts := o.Completion
	s.effectiveCategory = s.trigger.CategoryFilter
	if s.effectiveCategory == "" {
		s.effectiveCategory = state.comp.activeCategory
	}

	if opts.Query == nil {
		key := completionRankCacheKey{
			triggerKind:       s.trigger.Kind,
			pubKind:           kind,
			query:             s.trigger.Query,
			variantHint:       s.trigger.VariantHint,
			effectiveCategory: s.effectiveCategory,
			showHidden:        opts.ShowHidden,
			loading:           o.compLoading,
		}
		cache := &state.comp.rankCache
		if !cache.sourceValid || !completionItemsEqual(cache.sourceItems, o.compItems) {
			if len(o.compItems) == 0 {
				cache.clear()
				cache.sourceValid = true
			} else {
				if len(o.compItems) < len(cache.sourceItems)/2 {
					cache.clear()
				} else {
					clear(cache.scratchSeen)
					clear(cache.scratchKeys)
				}
				cache.sourceItems = cloneCompletionItemsInto(cache.sourceItems, o.compItems)
				cache.sourceValid = true
				cache.valid = false
				cache.invalidateSlots()
			}
		}
		if cache.valid &&
			cache.key == key &&
			slices.Equal(cache.configuredCategories, o.compCategories) &&
			maps.Equal(cache.lastVariants, state.comp.lastVariants) {
			s.categories = cache.categories
			s.matches = cache.matches
			s.groupHeaders = cache.groupHeaders
			s.hasVariantRows = cache.hasVariantRows
			s.fromRankCache = true
			return
		}

		// Rank from the owned deep snapshot so cached matches never alias
		// caller-owned Variants slices or Meta maps across catalog swaps.
		s.rankItems(state, o, kind, cache, cache.sourceItems)
		s.fromRankCache = true

		cache.valid = true
		key.effectiveCategory = s.effectiveCategory
		cache.key = key
		cache.configuredCategories = slices.Clone(o.compCategories)
		cache.lastVariants = maps.Clone(state.comp.lastVariants)
		cache.categories = s.categories
		cache.matches = s.matches
		cache.groupHeaders = s.groupHeaders
		cache.hasVariantRows = s.hasVariantRows
		cache.invalidateSlots()
		return
	}

	state.comp.rankCache.clear()
	s.rankItems(state, o, kind, nil, opts.Query(kind, s.trigger.Query))
}

func (s *completionSession) rankItems(state *State, o resolvedOptions, kind TriggerKind, cache *completionRankCache, items []CompletionItem) {
	s.categories = completionCategories(kind, o.compCategories, items)
	// A tab selected by the user must remain clearable. An explicit
	// trigger prefix and a chooser preset may intentionally narrow the source.
	if s.effectiveCategory != "" && s.trigger.CategoryFilter == "" && s.effectiveCategory != o.chooserPreset && !o.compLoading &&
		!slices.ContainsFunc(s.categories, func(cat CompletionCategory) bool { return strings.EqualFold(cat.ID, s.effectiveCategory) }) {
		state.comp.activeCategory = ""
		state.comp.activeIndex = 0
		state.comp.activeItemKey = composercore.ItemKey{}
		state.comp.scrollToActive = true
		s.effectiveCategory = ""
	}
	s.matches = evaluateCompletionMatches(state, cache, items, cache == nil, s.trigger, kind, s.effectiveCategory, o.Completion.ShowHidden)

	// Only the unfiltered All view groups rows. Search keeps the matcher's order.
	if (kind == TriggerEntity || len(s.categories) > 0) && s.effectiveCategory == "" &&
		strings.TrimSpace(s.trigger.Query) == "" && strings.TrimSpace(s.trigger.VariantHint) == "" && len(s.matches) > 1 {
		s.matches, s.groupHeaders = groupMatchesByCategory(s.matches, s.categories)
	}
	s.hasVariantRows = matchesHaveVariantRows(s.trigger.Kind, s.matches)
}

func completionCategories(kind TriggerKind, configured []CompletionCategory, items []CompletionItem) []CompletionCategory {
	if kind != TriggerEntity && kind != TriggerMention {
		return nil
	}
	var categories []CompletionCategory
	seen := make(map[string]bool)
	for _, cat := range configured {
		if cat.Trigger == kind || (cat.Trigger == "" && kind == TriggerEntity) {
			cat.ID = strings.TrimSpace(cat.ID)
			if id := completionGroupKey(cat.ID); id != "" && !seen[id] {
				seen[id] = true
				categories = append(categories, cat)
			}
		}
	}
	if kind == TriggerEntity || len(categories) >= 2 {
		return categories
	}
	if len(categories) == 1 {
		return nil
	}

	// Inspect the source before applying the selected tab, so filtering never
	// hides the other tabs. Empty categories do not define a tab.
	lastRawCat := ""
	for i := range items {
		item := &items[i]
		if (item.Trigger == "" || item.Trigger == kind) && item.Category != "" {
			if item.Category == lastRawCat {
				continue
			}
			lastRawCat = item.Category
			if id := completionGroupKey(item.Category); id != "" {
				seen[id] = true
			}
		}
	}
	if len(seen) < 2 {
		return nil
	}
	for _, id := range []string{"folder", "file"} {
		if seen[id] {
			cat := CompletionCategory{ID: id}
			switch id {
			case "folder":
				cat.Icon = icons.FolderClosed()
			case "file":
				cat.Icon = icons.File()
			}
			categories = append(categories, cat)
			delete(seen, id)
		}
	}
	custom := make([]string, 0, len(seen))
	for id := range seen {
		custom = append(custom, id)
	}
	sort.Strings(custom)
	for _, id := range custom {
		categories = append(categories, CompletionCategory{ID: id})
	}
	return categories
}

func (state *State) matchVariant(item *CompletionItem, hint string, key composercore.ItemKey) (string, bool) {
	if len(item.Variants) == 0 {
		return item.DefaultVariant, hint == ""
	}
	return composercore.ResolveVariantMatch(toCoreCandidate(*item), hint, state.comp.lastVariants[key])
}

func evaluateCompletionMatches(
	state *State,
	cache *completionRankCache,
	items []CompletionItem,
	fromQuery bool,
	trig composercore.ActiveTrigger,
	pubKind TriggerKind,
	effectiveCategory string,
	showHidden bool,
) []completionMatch {
	query := strings.TrimSpace(trig.Query)
	style := pathcore.DetectStyle(query)
	pathMention := !fromQuery && pubKind == TriggerMention
	revealHidden := !pathMention || pathcore.ShouldRevealHidden(showHidden, pathcore.SplitInput(query, "", style).Query)
	browsingDir := pathMention && pathcore.HasTrailingSeparator(query, style)
	dirPrefix := ""
	if browsingDir {
		dirPrefix = strings.ToLower(pathcore.NormalizeDrillPrefix(query, style))
		if dirPrefix == "."+pathcore.Separator(style) {
			dirPrefix = ""
		}
	}
	if fromQuery || browsingDir {
		var out []completionMatch
		if cache != nil && cap(cache.matches) >= len(items) {
			clear(cache.matches)
			out = cache.matches[:0]
		} else {
			out = make([]completionMatch, 0, len(items))
		}
		catFilter := strings.ToLower(strings.TrimSpace(effectiveCategory))
		variantHint := strings.TrimSpace(trig.VariantHint)
		hasDirectChildren := false
		var keys []composercore.ItemKey
		if fromQuery {
			keys = state.comp.queryCatalog.keys(items, state.comp.lastVariants, state.comp.activeVariants)
		} else {
			var seen composercore.ItemOccurrences
			if cache != nil && cache.scratchSeen != nil {
				clear(cache.scratchSeen)
				seen = cache.scratchSeen
			} else {
				seen = make(composercore.ItemOccurrences, len(items))
				if cache != nil {
					cache.scratchSeen = seen
				}
			}
			if cache != nil && cap(cache.scratchKeys) >= len(items) {
				keys = cache.scratchKeys[:len(items)]
				cache.scratchKeys = keys
			} else {
				keys = make([]composercore.ItemKey, len(items))
				if cache != nil {
					cache.scratchKeys = keys
				}
			}
			for i := range items {
				keys[i] = seen.Next(items[i].ID)
			}
		}
		if browsingDir {
			var sortKeys []dirSortKey
			if cache != nil && cap(cache.scratchSort) >= len(items) {
				sortKeys = cache.scratchSort[:0]
			} else {
				sortKeys = make([]dirSortKey, 0, len(items))
			}
			for i := range items {
				item := &items[i]
				if item.Trigger != "" && item.Trigger != pubKind {
					continue
				}
				if catFilter != "" && !strings.EqualFold(strings.TrimSpace(item.Category), catFilter) {
					continue
				}
				cpath := completionPath(*item)
				if !revealHidden && pathcore.IsHiddenLeaf(cpath, pathcore.StyleAuto) {
					continue
				}
				underDirectory, directChild := directoryChild(item, cpath, dirPrefix, style)
				if !underDirectory || (hasDirectChildren && !directChild) {
					continue
				}
				selectedVariant, ok := state.matchVariant(item, variantHint, keys[i])
				if !ok {
					continue
				}
				if directChild && !hasDirectChildren {
					clear(sortKeys)
					sortKeys = sortKeys[:0]
					hasDirectChildren = true
				}
				label := item.Label
				if !isASCII(label) {
					label = strings.ToLower(label)
				}
				sortKeys = append(sortKeys, dirSortKey{
					prefix:          foldPrefix8(label),
					index:           i,
					recentRank:      item.RecentRank,
					folder:          isFolderMention(trig.Kind, *item),
					label:           label,
					selectedVariant: selectedVariant,
				})
			}
			if len(sortKeys) > 1 {
				sortDirectoryKeys(sortKeys)
			}
			for _, sk := range sortKeys {
				out = append(out, completionMatch{
					rowKey:          keys[sk.index],
					item:            items[sk.index],
					selectedVariant: sk.selectedVariant,
				})
			}
			clear(sortKeys)
			if cache != nil {
				cache.scratchSort = sortKeys[:0]
			}
			return out
		}
		for i := range items {
			item := &items[i]
			key := keys[i]
			if item.Trigger != "" && item.Trigger != pubKind {
				continue
			}
			if catFilter != "" && !strings.EqualFold(strings.TrimSpace(item.Category), catFilter) {
				continue
			}
			selectedVariant, ok := state.matchVariant(item, variantHint, key)
			if !ok {
				continue
			}
			out = append(out, completionMatch{
				rowKey:          key,
				item:            *item,
				selectedVariant: selectedVariant,
			})
		}
		return out
	}

	if len(items) == 0 {
		return nil
	}
	candidate := toCoreCandidate
	if pathMention && style == pathcore.StyleWindows {
		query = strings.ReplaceAll(query, "/", `\`)
		candidate = func(item CompletionItem) composercore.Candidate {
			cand := toCoreCandidate(item)
			cand.Label = strings.ReplaceAll(cand.Label, "/", `\`)
			cand.ShortToken = strings.ReplaceAll(cand.ShortToken, "/", `\`)
			return cand
		}
	}
	results := composercore.RankCandidates(len(items), func(i int) composercore.Candidate {
		cand := candidate(items[i])
		cand.Category = strings.TrimSpace(cand.Category)
		return cand
	}, query, composercore.MatchOptions{
		Trigger:        trig.Kind,
		CategoryFilter: effectiveCategory,
		VariantHint:    trig.VariantHint,
		LastVariants:   state.comp.lastVariants,
	})
	out := make([]completionMatch, 0, len(results))
	for _, res := range results {
		item := items[res.SourceIndex]
		if !revealHidden && pathcore.IsHiddenLeaf(completionPath(item), pathcore.StyleAuto) {
			continue
		}
		out = append(out, completionMatch{
			rowKey:          res.Key,
			item:            item,
			selectedVariant: res.SelectedVariant,
		})
	}
	return out
}

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

func foldASCIIByte(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

// compareFoldASCII compares a and b by ASCII case-folding. Callers pass
// strings that are either pure ASCII or already processed by strings.ToLower
// (which contains no ASCII uppercase bytes), matching strings.Compare on
// strings.ToLower outputs identically while avoiding ASCII allocations.
func compareFoldASCII(a, b string) int {
	n := min(len(a), len(b))
	for i := range n {
		ca, cb := foldASCIIByte(a[i]), foldASCIIByte(b[i])
		if ca != cb {
			if ca < cb {
				return -1
			}
			return 1
		}
	}
	return cmp.Compare(len(a), len(b))
}

func cutFoldPrefix(s, lowerPrefix string) (string, bool) {
	if isASCII(s) && isASCII(lowerPrefix) {
		if len(s) < len(lowerPrefix) {
			return "", false
		}
		for i := range len(lowerPrefix) {
			if foldASCIIByte(s[i]) != lowerPrefix[i] {
				return "", false
			}
		}
		return s[len(lowerPrefix):], true
	}
	return strings.CutPrefix(strings.ToLower(s), lowerPrefix)
}

func foldPrefix8(s string) uint64 {
	var p uint64
	n := min(len(s), 8)
	for i := range n {
		p |= uint64(foldASCIIByte(s[i])) << (56 - 8*uint(i))
	}
	return p
}

type dirSortKeys []dirSortKey

// Len returns the number of directory sort keys.
func (d dirSortKeys) Len() int { return len(d) }

// Swap exchanges two directory sort keys.
func (d dirSortKeys) Swap(i, j int) { d[i], d[j] = d[j], d[i] }

// Less orders directory entries before files, then by folded label, recency, and original index.
func (d dirSortKeys) Less(i, j int) bool {
	a, b := d[i], d[j]
	if a.folder != b.folder {
		return a.folder
	}
	if a.prefix != b.prefix {
		return a.prefix < b.prefix
	}
	var labelCmp int
	if len(a.label) >= 8 && len(b.label) >= 8 {
		labelCmp = compareFoldASCII(a.label[8:], b.label[8:])
	} else {
		labelCmp = compareFoldASCII(a.label, b.label)
	}
	if labelCmp != 0 {
		return labelCmp < 0
	}
	if a.recentRank != b.recentRank {
		return a.recentRank > b.recentRank
	}
	return a.index < b.index
}

func sortDirectoryKeys(keys []dirSortKey) {
	sort.Sort(dirSortKeys(keys))
}

func isFolderMention(kind composercore.TriggerKind, item CompletionItem) bool {
	return kind == composercore.TriggerMention &&
		(strings.EqualFold(strings.TrimSpace(item.Category), "folder") || strings.EqualFold(strings.TrimSpace(item.Category), "dir") ||
			pathcore.HasTrailingSeparator(strings.TrimSpace(item.ShortToken), pathcore.StyleAuto) ||
			pathcore.HasTrailingSeparator(strings.TrimSpace(item.Label), pathcore.StyleAuto))
}

func completionPath(item CompletionItem) string {
	path := strings.TrimSpace(item.ShortToken)
	if path == "" {
		path = strings.TrimSpace(item.Label)
	}
	return strings.TrimPrefix(path, "@")
}

func folderDrillPath(item CompletionItem) string {
	path := completionPath(item)
	style := pathcore.DetectStyle(path)
	if style == pathcore.StyleWindows {
		path = strings.ReplaceAll(path, "/", `\`)
	}
	if !pathcore.HasTrailingSeparator(path, style) {
		path += pathcore.Separator(style)
	}
	return path
}

func directoryChild(item *CompletionItem, cpath, dirPrefix string, style pathcore.Style) (underDirectory, directChild bool) {
	if style == pathcore.StylePOSIX && pathcore.DetectStyle(cpath) == pathcore.StyleWindows {
		style = pathcore.StyleWindows
		dirPrefix = pathcore.NormalizeDrillPrefix(dirPrefix, style)
	}
	sep := pathcore.Separator(style)
	if dirPrefix == "" {
		// A display label can omit ancestors, so use the candidate's path
		// to decide whether it belongs directly to the current directory.
		path := pathcore.NormalizeDrillPrefix(cpath, style)
		path = strings.TrimSuffix(path, sep)
		if path == "" || path == "." || path == ".." || strings.HasPrefix(path, ".."+sep) || pathcore.IsAbsolute(path, style) {
			return false, false
		}
		return true, !strings.Contains(path, sep)
	}
	for _, field := range [...]string{cpath, strings.TrimSpace(item.Label)} {
		path := pathcore.NormalizeDrillPrefix(strings.TrimPrefix(field, "@"), style)
		if rest, ok := cutFoldPrefix(path, dirPrefix); ok && rest != "" {
			underDirectory = true
			if !strings.Contains(strings.TrimSuffix(rest, sep), sep) {
				return true, true
			}
		}
	}
	return underDirectory, directChild
}

func completionGroupKey(category string) string {
	return strings.ToLower(strings.TrimSpace(category))
}

// Configured groups come first. Unlisted groups, including the empty group,
// follow in order of first appearance among the ranked matches.
func groupMatchesByCategory(matches []completionMatch, categories []CompletionCategory) ([]completionMatch, int) {
	ranks := make(map[string]int, len(categories))
	for _, cat := range categories {
		key := completionGroupKey(cat.ID)
		if _, seen := ranks[key]; key != "" && !seen {
			ranks[key] = len(ranks)
		}
	}

	counts := make([]int, len(ranks))
	headers, previous := 0, -1
	ordered := true
	for i := range matches {
		key := completionGroupKey(matches[i].item.Category)
		rank, seen := ranks[key]
		if !seen {
			rank = len(counts)
			ranks[key] = rank
			counts = append(counts, 0)
		}
		if counts[rank] == 0 {
			headers++
		}
		counts[rank]++
		if rank < previous {
			ordered = false
		}
		previous = rank
	}
	if headers <= 1 {
		return matches, 0
	}
	if ordered {
		return matches, headers
	}

	// Turn each count into its group's next output position. Walking the
	// ranked matches forward preserves the order within each group.
	next := counts
	offset := 0
	for rank, count := range counts {
		next[rank] = offset
		offset += count
	}
	grouped := make([]completionMatch, len(matches))
	for i := range matches {
		rank := ranks[completionGroupKey(matches[i].item.Category)]
		grouped[next[rank]] = matches[i]
		next[rank]++
	}
	return grouped, headers
}
