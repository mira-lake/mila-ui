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
}

func (c *completionRankCache) clear() {
	*c = completionRankCache{}
}

func (c *completionRankCache) invalidateSlots() {
	c.slotsValid = false
	c.slotsLocale = ""
	c.slots = nil
	c.slotsMatchToIdx = nil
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

func cloneCompletionItems(items []CompletionItem) []CompletionItem {
	if len(items) == 0 {
		return nil
	}
	out := make([]CompletionItem, len(items))
	for i, item := range items {
		item.Keywords = slices.Clone(item.Keywords)
		item.Variants = slices.Clone(item.Variants)
		item.Meta = maps.Clone(item.Meta)
		out[i] = item
	}
	return out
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
	if v, ok := s.activeVariants[m.rowKey]; ok && slices.Contains(m.item.Variants, v) {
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

func (s *completionSession) matchItems(state *State, opts CompletionOptions, kind TriggerKind) {
	s.effectiveCategory = s.trigger.CategoryFilter
	if s.effectiveCategory == "" {
		s.effectiveCategory = state.activeCategory
	}

	if opts.Query == nil {
		key := completionRankCacheKey{
			triggerKind:       s.trigger.Kind,
			pubKind:           kind,
			query:             s.trigger.Query,
			variantHint:       s.trigger.VariantHint,
			effectiveCategory: s.effectiveCategory,
			showHidden:        opts.ShowHidden,
		}
		cache := &state.rankCache
		if !cache.sourceValid || !completionItemsEqual(cache.sourceItems, opts.Items) {
			cache.sourceItems = cloneCompletionItems(opts.Items)
			cache.sourceValid = true
			cache.valid = false
			cache.invalidateSlots()
		}
		if cache.valid &&
			cache.key == key &&
			slices.Equal(cache.configuredCategories, opts.Categories) &&
			maps.Equal(cache.lastVariants, state.lastVariants) {
			s.categories = cache.categories
			s.matches = cache.matches
			s.groupHeaders = cache.groupHeaders
			s.hasVariantRows = cache.hasVariantRows
			s.fromRankCache = true
			return
		}

		// Rank from the owned deep snapshot so cached matches never alias
		// caller-owned Variants slices or Meta maps across catalog swaps.
		s.categories = completionCategories(kind, opts.Categories, cache.sourceItems)
		s.matches = evaluateCompletionMatches(state, cache.sourceItems, false, s.trigger, kind, s.effectiveCategory, opts.ShowHidden)

		// Only the unfiltered All view groups rows. Search keeps the matcher's order.
		if (kind == TriggerEntity || len(s.categories) > 0) && s.effectiveCategory == "" &&
			strings.TrimSpace(s.trigger.Query) == "" && strings.TrimSpace(s.trigger.VariantHint) == "" && len(s.matches) > 1 {
			s.matches, s.groupHeaders = groupMatchesByCategory(s.matches, s.categories)
		}
		s.hasVariantRows = matchesHaveVariantRows(s.trigger.Kind, s.matches)
		s.fromRankCache = true

		cache.valid = true
		cache.key = key
		cache.configuredCategories = slices.Clone(opts.Categories)
		cache.lastVariants = maps.Clone(state.lastVariants)
		cache.categories = s.categories
		cache.matches = s.matches
		cache.groupHeaders = s.groupHeaders
		cache.hasVariantRows = s.hasVariantRows
		cache.invalidateSlots()
		return
	}

	state.rankCache.clear()
	items := opts.Query(kind, s.trigger.Query)
	s.categories = completionCategories(kind, opts.Categories, items)
	s.matches = evaluateCompletionMatches(state, items, true, s.trigger, kind, s.effectiveCategory, opts.ShowHidden)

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
	for _, cat := range configured {
		if cat.Trigger == kind || (cat.Trigger == "" && kind == TriggerEntity) {
			categories = append(categories, cat)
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
	seen := make(map[string]bool)
	for _, item := range items {
		if (item.Trigger == "" || item.Trigger == kind) && item.Category != "" {
			seen[strings.ToLower(item.Category)] = true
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

func evaluateCompletionMatches(
	state *State,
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
		out := make([]completionMatch, 0, len(items))
		catFilter := strings.ToLower(strings.TrimSpace(effectiveCategory))
		variantHint := strings.TrimSpace(trig.VariantHint)
		hasDirectChildren := false
		var keys []composercore.ItemKey
		if fromQuery {
			keys = state.queryCatalog.keys(items, state.lastVariants, state.activeVariants)
		} else {
			seen := make(composercore.ItemOccurrences, len(items))
			keys = make([]composercore.ItemKey, len(items))
			for i, item := range items {
				keys[i] = seen.Next(item.ID)
			}
		}
		for i, item := range items {
			key := keys[i]
			if item.Trigger != "" && item.Trigger != pubKind {
				continue
			}
			if catFilter != "" && !strings.EqualFold(item.Category, catFilter) {
				continue
			}
			if !revealHidden && pathcore.IsHiddenLeaf(completionPath(item), pathcore.StyleAuto) {
				continue
			}
			direct := false
			if browsingDir {
				underDirectory, directChild := directoryChild(item, dirPrefix, style)
				if !underDirectory || (hasDirectChildren && !directChild) {
					continue
				}
				direct = directChild
			}
			cand := toCoreCandidate(item)
			selectedVariant, ok := composercore.ResolveVariantMatch(cand, variantHint, state.lastVariants[key])
			if !ok {
				continue
			}
			if direct && !hasDirectChildren {
				clear(out)
				out = out[:0]
				hasDirectChildren = true
			}
			out = append(out, completionMatch{
				rowKey:          key,
				item:            item,
				selectedVariant: selectedVariant,
			})
		}
		if browsingDir && len(out) > 1 {
			sortDirectoryMatches(out, trig.Kind)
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
	results := composercore.RankCandidates(items, candidate, query, composercore.MatchOptions{
		Trigger:        trig.Kind,
		CategoryFilter: effectiveCategory,
		VariantHint:    trig.VariantHint,
		LastVariants:   state.lastVariants,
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

func sortDirectoryMatches(matches []completionMatch, kind composercore.TriggerKind) {
	type sortKey struct {
		index, recentRank int
		folder            bool
		label             string
	}
	keys := make([]sortKey, len(matches))
	for i := range matches {
		item := &matches[i].item
		keys[i] = sortKey{index: i, recentRank: item.RecentRank, folder: isFolderMention(kind, *item), label: strings.ToLower(item.Label)}
	}
	slices.SortFunc(keys, func(a, b sortKey) int {
		if a.folder != b.folder {
			if a.folder {
				return -1
			}
			return 1
		}
		return cmp.Or(strings.Compare(a.label, b.label), cmp.Compare(b.recentRank, a.recentRank), cmp.Compare(a.index, b.index))
	})
	// Each index names the source for its destination. Move each cycle once,
	// marking filled positions in the key slice to avoid a second match buffer.
	for i := range keys {
		if keys[i].index == i {
			continue
		}
		saved := matches[i]
		j := i
		for keys[j].index != i {
			source := keys[j].index
			matches[j] = matches[source]
			keys[j].index = j
			j = source
		}
		matches[j] = saved
		keys[j].index = j
	}
}

func isFolderMention(kind composercore.TriggerKind, item CompletionItem) bool {
	return kind == composercore.TriggerMention &&
		(strings.EqualFold(item.Category, "folder") || strings.EqualFold(item.Category, "dir") ||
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

func directoryChild(item CompletionItem, dirPrefix string, style pathcore.Style) (underDirectory, directChild bool) {
	if style == pathcore.StylePOSIX && pathcore.DetectStyle(completionPath(item)) == pathcore.StyleWindows {
		style = pathcore.StyleWindows
		dirPrefix = pathcore.NormalizeDrillPrefix(dirPrefix, style)
	}
	sep := pathcore.Separator(style)
	if dirPrefix == "" {
		// A display label can omit ancestors, so use the candidate's path
		// to decide whether it belongs directly to the current directory.
		path := pathcore.NormalizeDrillPrefix(completionPath(item), style)
		path = strings.TrimSuffix(path, sep)
		if path == "" || path == "." || path == ".." || strings.HasPrefix(path, ".."+sep) || pathcore.IsAbsolute(path, style) {
			return false, false
		}
		return true, !strings.Contains(path, sep)
	}
	for _, field := range [...]string{completionPath(item), strings.TrimSpace(item.Label)} {
		path := strings.ToLower(pathcore.NormalizeDrillPrefix(strings.TrimPrefix(field, "@"), style))
		if rest, ok := strings.CutPrefix(path, dirPrefix); ok && rest != "" {
			underDirectory = true
			directChild = directChild || !strings.Contains(strings.TrimSuffix(rest, sep), sep)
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
