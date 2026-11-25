package composer

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultCompletionMaxVisible = 7
	completionRowEstimateHeight = 36
	completionHeaderHeight      = 36
	completionPopupMaxHeightCap = 372
)

// TriggerKind identifies one of the four symbol-triggered completion families
// supported by Composer ('@', '#', '$', and '/').
type TriggerKind string

const (
	// TriggerMention ('@') targets workspace files, folders, and code symbols.
	TriggerMention TriggerKind = "mention"
	// TriggerEntity ('#') targets live orchestrator entities such as model and
	// channel profiles or recent sessions.
	TriggerEntity TriggerKind = "entity"
	// TriggerSkill ('$') targets reusable skills and workflows.
	TriggerSkill TriggerKind = "skill"
	// TriggerCommand ('/') targets leading slash commands at the start of a draft.
	TriggerCommand TriggerKind = "command"
	// TriggerAttachment marks an inline attachment or pasted-snippet anchor
	// (such as "[截图1]" or "[Image 1]") placed directly in the draft.
	TriggerAttachment TriggerKind = "attachment"
)

// CompletionCategory configures a filter tab for entity or mention completion.
type CompletionCategory struct {
	ID    string
	Label string
	Icon  *ui.SVG
	// Trigger scopes the tab to TriggerMention or TriggerEntity. Empty uses TriggerEntity.
	Trigger TriggerKind
}

// CompletionItem describes one selectable entry shown in a trigger completion
// popup. Applications provide items statically through CompletionOptions.Items
// or dynamically through CompletionOptions.Query.
//
// ID should be stable and unique across items in a completion catalog. When
// duplicate or empty IDs are provided, Composer disambiguates widget keys
// while preserving each item's original metadata and callbacks. Query results
// distinguish equal IDs by trigger, category, label and insertion token.
// Choices sharing all of these values follow their relative source order.
type CompletionItem struct {
	ID              string
	Trigger         TriggerKind
	Category        string
	Label           string
	ShortToken      string
	Subtitle        string
	Badge           string
	Description     string
	Icon            *ui.SVG
	Keywords        []string
	Variants        []string
	DefaultVariant  string
	ArgHint         string
	ReplaceTrigger  rune
	ExecuteOnSelect bool
	RecentRank      int
	Pinned          bool
	Meta            map[string]string
}

// Reference describes one reconciled structured reference present in a composer
// draft, linking a compact human-readable token back to its candidate ID,
// selected variant, metadata, and rune range.
type Reference struct {
	ID        string
	Trigger   TriggerKind
	Category  string
	Token     string
	Label     string
	Subtitle  string
	Variant   string
	Meta      map[string]string
	RuneStart int
	RuneEnd   int
}

// VariantCycleKey configures the keyboard shortcut used to cycle inline
// variants on the highlighted completion row while the popup is open.
//
// A zero value defaults to plain Tab (Key: ui.KeyTab, Mods: 0). ui.KeyLeft and
// ui.KeyRight are reserved for native editor caret movement and are never
// intercepted by the completion popup. Custom bindings are consumed only when
// the highlighted row exposes at least two variants; otherwise the key falls
// through to normal composer handling (for example, Shift+Tab continues to
// toggle Plan Mode on rows without variants). With the default binding, plain
// Tab cycles variants on non-folder rows or accepts the highlighted candidate
// when it has fewer than two variants. Folder rows use the behavior configured
// by CompletionOptions.DisableFolderDrillDown.
type VariantCycleKey struct {
	Key  ui.Key
	Mods ui.Modifiers
}

func (k VariantCycleKey) resolved() (ui.Key, ui.Modifiers) {
	if k.Key == 0 {
		return ui.KeyTab, 0
	}
	return k.Key, k.Mods
}

func (k VariantCycleKey) matches(tk ui.TextKey) bool {
	key, mods := k.resolved()
	return tk.Key == key && tk.Mods == mods
}

// CompletionOptions configures four-symbol trigger completion ('@', '#', '$',
// '/'), inline variant selection, and structured reference tracking.
type CompletionOptions struct {
	Items      []CompletionItem
	Query      func(TriggerKind, string) []CompletionItem
	Categories []CompletionCategory
	// CategoryPrefixes replaces the default '#' category prefixes when non-empty.
	CategoryPrefixes map[string]string
	// MentionCategoryPrefixes replaces the default '@' prefixes f: (file) and d: (folder) when non-empty.
	MentionCategoryPrefixes map[string]string
	// DisableFolderDrillDown makes plain Tab select a folder like Enter and
	// hides the inline open action. By default, Tab and the open action continue
	// browsing at @<folder>/ without a trailing space or a reference. Enter
	// selects the folder, inserts a trailing space, and records its reference.
	DisableFolderDrillDown bool
	Loading                bool
	EmptyText              string
	MaxVisible             int
	VariantCycleKey        VariantCycleKey
	OnCommand              func(item CompletionItem, args string)
	OnSelect               func(ref Reference)
}

type completionMatch struct {
	rowKey          composercore.ItemKey
	item            CompletionItem
	candidate       composercore.Candidate
	selectedVariant string
}

// variant reads the live keyboard choice: Tab and Enter can arrive before
// another build. A refreshed catalog may have removed the cycled variant.
func (m completionMatch) variant(s *State) string {
	if v, ok := s.activeVariants[m.rowKey]; ok && slices.Contains(m.item.Variants, v) {
		return v
	}
	return m.selectedVariant
}

type completionSession struct {
	popupAvailable    func() bool // Checked by window-overlay actions after the host finishes its build.
	open              bool
	buildText         string
	trigger           composercore.ActiveTrigger
	sig               triggerSignature
	effectiveCategory string
	categories        []CompletionCategory
	matches           []completionMatch
	groupHeaders      int
}

func toCoreTriggerKind(kind TriggerKind) composercore.TriggerKind {
	switch kind {
	case TriggerMention:
		return composercore.TriggerMention
	case TriggerEntity:
		return composercore.TriggerEntity
	case TriggerSkill:
		return composercore.TriggerSkill
	case TriggerCommand:
		return composercore.TriggerCommand
	case TriggerAttachment:
		return composercore.TriggerAttachment
	default:
		return composercore.TriggerNone
	}
}

func fromCoreTriggerKind(kind composercore.TriggerKind) TriggerKind {
	switch kind {
	case composercore.TriggerMention:
		return TriggerMention
	case composercore.TriggerEntity:
		return TriggerEntity
	case composercore.TriggerSkill:
		return TriggerSkill
	case composercore.TriggerCommand:
		return TriggerCommand
	case composercore.TriggerAttachment:
		return TriggerAttachment
	default:
		return ""
	}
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

func toPublicReference(ref composercore.TrackedRef) Reference {
	return Reference{
		ID:        ref.ID,
		Trigger:   fromCoreTriggerKind(ref.Trigger),
		Category:  ref.Category,
		Token:     ref.Token,
		Label:     ref.Label,
		Subtitle:  ref.Subtitle,
		Variant:   ref.Variant,
		Meta:      cloneStringMap(ref.Meta),
		RuneStart: ref.RuneStart,
		RuneEnd:   ref.RuneEnd,
	}
}

func toPublicReferences(refs []composercore.TrackedRef) []Reference {
	if len(refs) == 0 {
		return nil
	}
	out := make([]Reference, len(refs))
	for i, r := range refs {
		out[i] = toPublicReference(r)
	}
	return out
}

func restoreTrackedReferences(text string, refs []Reference) []composercore.TrackedRef {
	if text == "" || len(refs) == 0 {
		return nil
	}
	tracked := make([]composercore.TrackedRef, 0, len(refs))
	for _, r := range refs {
		tracked = append(tracked, composercore.TrackedRef{
			ID:        r.ID,
			Trigger:   toCoreTriggerKind(r.Trigger),
			Category:  r.Category,
			Token:     r.Token,
			Label:     r.Label,
			Subtitle:  r.Subtitle,
			Variant:   strings.TrimSpace(r.Variant),
			Meta:      cloneStringMap(r.Meta),
			RuneStart: r.RuneStart,
			RuneEnd:   r.RuneEnd,
		})
	}
	return composercore.ValidateRefs(text, tracked)
}

func cloneStringMap(src map[string]string) map[string]string {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func completionConfigured(opts CompletionOptions) bool {
	return len(opts.Items) > 0 || opts.Query != nil || opts.Loading
}

func hasItemsForTrigger(opts CompletionOptions, kind TriggerKind) bool {
	if opts.Query != nil || opts.Loading {
		return true
	}
	for _, item := range opts.Items {
		if item.Trigger == "" || item.Trigger == kind {
			return true
		}
	}
	return false
}

func commandItemName(item CompletionItem) string {
	name := strings.TrimPrefix(strings.TrimSpace(item.ShortToken), "/")
	if name == "" {
		name = strings.TrimPrefix(strings.TrimSpace(item.Label), "/")
	}
	if name == "" {
		name = strings.TrimPrefix(strings.TrimSpace(item.ID), "/")
	}
	return name
}

func knownCommandNames(items []CompletionItem, selectedCmd *CompletionItem) []string {
	var names []string
	for _, item := range items {
		if item.Trigger != TriggerCommand {
			continue
		}
		if name := commandItemName(item); name != "" {
			names = append(names, name)
		}
	}
	if selectedCmd != nil {
		if name := commandItemName(*selectedCmd); name != "" {
			names = append(names, name)
		}
	}
	return names
}

func buildHighlightRanges(
	text string,
	refs []composercore.TrackedRef,
	items []CompletionItem,
	selectedCmd *CompletionItem,
	palette composerPalette,
) []ui.TextRange {
	if text == "" {
		return nil
	}
	spans := composercore.ComputeHighlights(text, refs, knownCommandNames(items, selectedCmd))
	if len(spans) == 0 {
		return nil
	}
	ranges := make([]ui.TextRange, 0, len(spans))
	for _, sp := range spans {
		if sp.RuneEnd <= sp.RuneStart {
			continue
		}
		col, weight := semanticSpanStyle(sp.Kind, sp.Category, palette)
		ranges = append(ranges, ui.TextRange{
			Start:  sp.RuneStart,
			End:    sp.RuneEnd,
			Color:  col,
			Weight: weight,
		})
	}
	return ranges
}

func semanticSpanStyle(kind composercore.TriggerKind, category string, palette composerPalette) (ui.Color, int) {
	weight := 500
	if kind == composercore.TriggerCommand {
		weight = 600
	}
	return referenceTone(kind, category, palette).Text, weight
}

func referenceTone(kind composercore.TriggerKind, category string, palette composerPalette) theme.Tone {
	switch kind {
	case composercore.TriggerEntity:
		if strings.EqualFold(category, "session") {
			return palette.session
		}
		return palette.model
	case composercore.TriggerSkill:
		return palette.skill
	case composercore.TriggerCommand:
		return palette.command
	case composercore.TriggerAttachment:
		if strings.EqualFold(category, "paste") {
			return theme.Tone{
				Text:    palette.pasteAccent,
				Surface: palette.chipBg,
				Border:  palette.chipBorder,
			}
		}
		return palette.mention
	default:
		return palette.mention
	}
}

func resolveCompletionSession(state *State, o Options, selStart, selEnd int, composing, editorFocused bool) completionSession {
	if state == nil || o.Disabled || o.ReadOnly || composing || !editorFocused || !completionConfigured(o.Completion) {
		if state != nil {
			if state.chooserKind != "" && (state.completionWasOpen || o.Disabled || o.ReadOnly || composing) {
				state.resetCompletionPopup()
			}
			state.completionOpen = false
			state.completionWasOpen = false
		}
		return completionSession{}
	}
	if state.chooserKind != "" && (state.Text != state.chooserDraft || (state.completionWasOpen && !state.completionOpen)) {
		state.resetCompletionPopup()
		return completionSession{}
	}
	if selStart != selEnd && state.chooserKind == "" {
		state.completionOpen = false
		state.completionWasOpen = false
		return completionSession{}
	}

	parser := composercore.NewParser(composercore.ParserConfig{
		CategoryPrefixes:        o.Completion.CategoryPrefixes,
		MentionCategoryPrefixes: o.Completion.MentionCategoryPrefixes,
	})
	var trig composercore.ActiveTrigger
	var ok bool
	if state.chooserKind != "" {
		kind := toCoreTriggerKind(state.chooserKind)
		byteOffset, runeOffset := len(state.Text), utf8.RuneCountInString(state.Text)
		replaceEnd, replaceRuneEnd := byteOffset, runeOffset
		if kind == composercore.TriggerCommand {
			byteOffset, runeOffset, replaceEnd, replaceRuneEnd = 0, 0, 0, 0
			if cmd, found := composercore.DetectLeadingCommand(state.Text); found {
				byteOffset, runeOffset = cmd.ByteStart, cmd.RuneStart
				replaceEnd, replaceRuneEnd = cmd.ByteEnd, cmd.RuneEnd
			}
		}
		trig = composercore.ActiveTrigger{
			Kind: kind, Rune: parser.RuneForKind(kind), Explicit: true,
			RawQuery: state.chooserQuery, Query: state.chooserQuery,
			ByteStart: byteOffset, ByteEnd: byteOffset, ReplaceByteEnd: replaceEnd,
			RuneStart: runeOffset, RuneEnd: runeOffset, ReplaceRuneEnd: replaceRuneEnd,
		}
		ok = trig.Rune != 0
	} else {
		trig, ok = parser.ParseTriggerWithRefs(state.Text, selEnd, state.refs)
	}
	if !ok {
		state.completionOpen = false
		state.completionWasOpen = false
		state.completionDismissed = false
		state.dismissedTrigger = triggerSignature{}
		state.lastTrigger = triggerSignature{}
		state.activeVariants = nil
		state.activeCategory = ""
		state.activeIndex = 0
		state.activeItemKey = composercore.ItemKey{}
		state.lastHoveredKey = composercore.ItemKey{}
		state.scrollToActive = false
		return completionSession{}
	}

	pubKind := fromCoreTriggerKind(trig.Kind)
	if !hasItemsForTrigger(o.Completion, pubKind) {
		if trig.Explicit {
			state.resetCompletionPopup()
		}
		state.completionOpen = false
		state.completionWasOpen = false
		return completionSession{}
	}

	sig := triggerSignature{
		kind:      trig.Kind,
		runeStart: trig.RuneStart,
		rawQuery:  trig.RawQuery,
	}

	// Detect external dismissal from PopoverBase (e.g. clicking outside).
	if state.completionWasOpen && !state.completionOpen && sig == state.lastTrigger {
		state.completionDismissed = true
		state.dismissedTrigger = sig
	}

	if state.completionDismissed && state.dismissedTrigger == sig {
		state.completionOpen = false
		state.completionWasOpen = false
		return completionSession{}
	}

	if sig != state.lastTrigger {
		prevKind := state.lastTrigger.kind
		state.lastTrigger = sig
		state.completionDismissed = false
		state.dismissedTrigger = triggerSignature{}
		state.activeVariants = nil
		state.lastHoveredKey = composercore.ItemKey{}
		state.scrollToActive = true
		if prevKind != trig.Kind {
			if !trig.Explicit {
				state.activeCategory = ""
			}
			state.activeIndex = 0
			state.activeItemKey = composercore.ItemKey{}
		}
	}

	items := o.Completion.Items
	if o.Completion.Query != nil {
		items = o.Completion.Query(pubKind, trig.Query)
	}
	categories := completionCategories(pubKind, o.Completion.Categories, items)
	effectiveCategory := trig.CategoryFilter
	if effectiveCategory == "" {
		effectiveCategory = state.activeCategory
	}

	matches := evaluateCompletionMatches(state, items, o.Completion.Query != nil, trig, pubKind, effectiveCategory)

	// Group the All view while browsing, and retain relevance order while searching.
	groupHeaders := 0
	if (pubKind == TriggerEntity || len(categories) > 0) &&
		effectiveCategory == "" &&
		strings.TrimSpace(trig.Query) == "" &&
		strings.TrimSpace(trig.VariantHint) == "" &&
		len(matches) > 1 {
		matches, groupHeaders = groupMatchesByCategory(matches, categories)
	}

	// Keep activeIndex valid and anchored to activeItemKey when still present.
	if len(matches) == 0 {
		state.activeIndex = 0
		state.activeItemKey = composercore.ItemKey{}
	} else {
		found := -1
		if state.activeItemKey != (composercore.ItemKey{}) {
			for i, m := range matches {
				if m.rowKey == state.activeItemKey {
					found = i
					break
				}
			}
		}
		if found >= 0 {
			state.activeIndex = found
		} else {
			if state.activeIndex < 0 || state.activeIndex >= len(matches) {
				state.activeIndex = 0
			}
			state.activeItemKey = matches[state.activeIndex].rowKey
		}
	}

	state.completionOpen = true
	state.completionWasOpen = true
	return completionSession{
		open:              true,
		buildText:         state.Text,
		trigger:           trig,
		sig:               sig,
		effectiveCategory: effectiveCategory,
		categories:        categories,
		matches:           matches,
		groupHeaders:      groupHeaders,
	}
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
) []completionMatch {
	dirPrefix := ""
	if !fromQuery && pubKind == TriggerMention && strings.HasSuffix(trig.Query, "/") {
		dirPrefix = strings.ToLower(strings.TrimSpace(trig.Query))
	}
	if fromQuery || dirPrefix != "" {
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
			direct := false
			if dirPrefix != "" {
				underDirectory, directChild := directoryChild(item, dirPrefix)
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
				candidate:       cand,
				selectedVariant: selectedVariant,
			})
		}
		if dirPrefix != "" {
			sort.SliceStable(out, func(i, j int) bool {
				a, b := out[i].item, out[j].item
				if aFolder, bFolder := isFolderMention(a), isFolderMention(b); aFolder != bFolder {
					return aFolder
				}
				if byLabel := strings.Compare(strings.ToLower(a.Label), strings.ToLower(b.Label)); byLabel != 0 {
					return byLabel < 0
				}
				return a.RecentRank > b.RecentRank
			})
		}
		return out
	}

	if len(items) == 0 {
		return nil
	}
	cands := make([]composercore.Candidate, len(items))
	for i, item := range items {
		cands[i] = toCoreCandidate(item)
	}
	results := composercore.FilterCandidates(cands, trig.Query, composercore.MatchOptions{
		Trigger:        trig.Kind,
		CategoryFilter: effectiveCategory,
		VariantHint:    trig.VariantHint,
		LastVariants:   state.lastVariants,
	})
	out := make([]completionMatch, 0, len(results))
	for _, res := range results {
		out = append(out, completionMatch{
			rowKey:          res.Key,
			item:            items[res.SourceIndex],
			candidate:       res.Candidate,
			selectedVariant: res.SelectedVariant,
		})
	}
	return out
}

func isFolderMention(item CompletionItem) bool {
	return item.Trigger == TriggerMention &&
		(strings.EqualFold(item.Category, "folder") || strings.EqualFold(item.Category, "dir") ||
			strings.HasSuffix(strings.TrimSpace(item.ShortToken), "/") ||
			strings.HasSuffix(strings.TrimSpace(item.Label), "/"))
}

func folderDrillPath(item CompletionItem) string {
	path := strings.TrimSpace(item.ShortToken)
	if path == "" {
		path = strings.TrimSpace(item.Label)
	}
	path = strings.TrimPrefix(path, "@")
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	return path
}

func directoryChild(item CompletionItem, dirPrefix string) (underDirectory, directChild bool) {
	if isFolderMention(item) && strings.EqualFold(folderDrillPath(item), dirPrefix) {
		return false, false
	}
	for _, field := range [...]string{item.ShortToken, item.Label} {
		path := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(field), "@"))
		if path == dirPrefix {
			return false, false
		}
		if rest, ok := strings.CutPrefix(path, dirPrefix); ok {
			underDirectory = true
			directChild = directChild || !strings.Contains(strings.TrimSuffix(rest, "/"), "/")
		}
	}
	return underDirectory, directChild
}

func groupMatchesByCategory(matches []completionMatch, categories []CompletionCategory) ([]completionMatch, int) {
	catOrder := make([]string, 0, len(categories)+2)
	seenCat := make(map[string]bool, len(categories)+2)
	for _, cat := range categories {
		key := strings.ToLower(strings.TrimSpace(cat.ID))
		if key != "" && !seenCat[key] {
			seenCat[key] = true
			catOrder = append(catOrder, key)
		}
	}
	for _, m := range matches {
		key := strings.ToLower(strings.TrimSpace(m.item.Category))
		if !seenCat[key] {
			seenCat[key] = true
			catOrder = append(catOrder, key)
		}
	}

	buckets := make(map[string][]completionMatch, len(catOrder))
	nonEmpty := 0
	for _, m := range matches {
		key := strings.ToLower(strings.TrimSpace(m.item.Category))
		if len(buckets[key]) == 0 {
			nonEmpty++
		}
		buckets[key] = append(buckets[key], m)
	}
	if nonEmpty <= 1 {
		return matches, 0
	}

	out := make([]completionMatch, 0, len(matches))
	for _, key := range catOrder {
		out = append(out, buckets[key]...)
	}
	return out, nonEmpty
}

func handleCompletionKey(k ui.TextKey, state *State, o Options, session completionSession) bool {
	if !session.open {
		return false
	}

	liveText := k.Text()
	if liveText != session.buildText || state.Text != session.buildText || !composercore.ValidateTrigger(liveText, session.trigger) {
		state.completionOpen = false
		state.completionWasOpen = false
		return false
	}

	return navigateCompletion(k, state, o, session, liveText, k.SetText)
}

// navigateCompletion shares category, row and variant navigation between the
// draft editor and the explicit chooser. Only the editor can replace draft text
// through the live text key.
func navigateCompletion(k ui.TextKey, state *State, o Options, session completionSession, liveText string, setDraft func(string)) bool {
	// Never intercept Left/Right caret movement so native editing stays smooth.
	if k.Key == ui.KeyLeft || k.Key == ui.KeyRight {
		return false
	}

	if k.Key == ui.KeyEscape && k.Mods == 0 {
		if session.trigger.Explicit {
			state.resetCompletionPopup()
			return true
		}
		state.completionDismissed = true
		state.dismissedTrigger = session.sig
		state.completionOpen = false
		state.completionWasOpen = false
		return true
	}

	if k.Mods == 0 && (k.Key == ui.KeyDown || k.Key == ui.KeyUp) {
		if len(session.matches) == 0 {
			return true
		}
		if k.Key == ui.KeyDown {
			state.activeIndex = (state.activeIndex + 1) % len(session.matches)
		} else {
			state.activeIndex = (state.activeIndex - 1 + len(session.matches)) % len(session.matches)
		}
		state.activeItemKey = session.matches[state.activeIndex].rowKey
		state.scrollToActive = true
		return true
	}

	var m completionMatch
	if len(session.matches) > 0 {
		idx := min(max(0, state.activeIndex), len(session.matches)-1)
		m = session.matches[idx]
	}
	folder := isFolderMention(m.item)
	plainTab := k.Key == ui.KeyTab && k.Mods == 0
	cycleKey := o.Completion.VariantCycleKey.matches(k)
	if !folder && len(m.item.Variants) > 1 && cycleKey {
		next := nextVariant(m.item.Variants, m.variant(state))
		if state.activeVariants == nil {
			state.activeVariants = make(map[composercore.ItemKey]string)
		}
		state.activeVariants[m.rowKey] = next
		return true
	}

	if k.Key == ui.KeyTab && len(session.categories) > 0 && (k.Mods == ui.Ctrl || k.Mods == ui.Ctrl|ui.Shift) {
		delta := 1
		if k.Mods&ui.Shift != 0 {
			delta = -1
		}
		cycleCompletionCategory(state, session, delta, setDraft)
		return true
	}

	if len(session.matches) == 0 {
		return session.trigger.Explicit && k.Key == ui.KeyEnter && k.Mods == 0
	}
	if plainTab && folder && !o.Completion.DisableFolderDrillDown {
		applyFolderDrillDown(state, session.trigger, m, liveText, setDraft)
		return true
	}
	if (k.Key == ui.KeyEnter && k.Mods == 0) || (plainTab && (folder || cycleKey)) {
		applyCompletionSelection(state, o, session.trigger, m, m.variant(state), liveText, setDraft)
		return true
	}

	return false
}

func cycleCompletionCategory(state *State, session completionSession, delta int, setText func(string)) {
	if state == nil || len(session.categories) == 0 {
		return
	}
	// The All tab is position zero, followed by the supplied categories.
	cur := 0
	for i, cat := range session.categories {
		if strings.EqualFold(session.effectiveCategory, cat.ID) {
			cur = i + 1
			break
		}
	}
	count := len(session.categories) + 1
	next := (cur + delta + count) % count
	nextID := ""
	if next > 0 {
		nextID = session.categories[next-1].ID
	}
	selectCompletionCategory(state, session, nextID, setText)
}

func selectCompletionCategory(state *State, session completionSession, catID string, setText func(string)) {
	// If a shorthand prefix like "#s:" or "@d:" is present in the text and the user
	// switches to a different category tab, strip the shorthand prefix cleanly.
	if session.trigger.CategoryFilter != "" && !strings.EqualFold(session.trigger.CategoryFilter, catID) {
		if colon := strings.IndexByte(session.trigger.RawQuery, ':'); colon >= 0 {
			prefixStart := session.trigger.ByteStart + utf8.RuneLen(session.trigger.Rune)
			prefixEnd := prefixStart + colon + 1
			if prefixStart >= 0 && prefixEnd <= len(state.Text) {
				oldText := state.Text
				state.Text = state.Text[:prefixStart] + state.Text[prefixEnd:]
				newCaret := utf8.RuneCountInString(state.Text[:prefixStart]) + utf8.RuneCountInString(session.trigger.RawQuery[colon+1:])
				state.refs = composercore.ReconcileRefsAfterEdit(oldText, state.Text, newCaret, state.refs)
				state.lastText = state.Text
				state.setPendingCaret(newCaret)
				if setText != nil {
					setText(state.Text)
				}
			}
		}
	}
	state.activeCategory = catID
	state.activeIndex = 0
	state.activeItemKey = composercore.ItemKey{}
	state.scrollToActive = true
}

func nextVariant(variants []string, current string) string {
	if len(variants) == 0 {
		return ""
	}
	for i, v := range variants {
		if strings.EqualFold(v, current) {
			return variants[(i+1)%len(variants)]
		}
	}
	return variants[0]
}

func applyFolderDrillDown(
	state *State,
	trig composercore.ActiveTrigger,
	m completionMatch,
	currentText string,
	setText func(string),
) {
	if !composercore.ValidateTrigger(currentText, trig) {
		return
	}
	if trig.Explicit {
		if state.chooserKind == TriggerMention && currentText == state.chooserDraft {
			state.chooserQuery = folderDrillPath(m.item)
			state.activeCategory = ""
		}
		return
	}
	replaceEnd := max(trig.ByteEnd, trig.ReplaceByteEnd)
	prefix := string(trig.Rune) + folderDrillPath(m.item)
	nextText := currentText[:trig.ByteStart] + prefix + currentText[replaceEnd:]
	newCaret := trig.RuneStart + utf8.RuneCountInString(prefix)

	state.Text = nextText
	state.lastText = nextText
	state.refs = composercore.ValidateRefs(nextText,
		shiftRefsForCompletion(state.refs, trig.ByteStart, replaceEnd, len(nextText)-len(currentText)))
	state.ResetHistoryNavigation()
	if setText != nil {
		setText(nextText)
	}
	state.setPendingSelection(newCaret, newCaret)
	state.completionOpen = true
	state.completionWasOpen = true
	state.completionDismissed = false
	state.activeCategory = ""
	state.activeIndex = 0
	state.activeItemKey = composercore.ItemKey{}
	state.scrollToActive = true
}

func applyCompletionSelection(
	state *State,
	o Options,
	trig composercore.ActiveTrigger,
	m completionMatch,
	chosenVariant string,
	currentText string,
	setText func(string),
) {
	if state == nil || !composercore.ValidateTrigger(currentText, trig) {
		if state != nil {
			state.completionOpen = false
			state.completionWasOpen = false
		}
		return
	}
	if trig.Explicit && (state.chooserKind == "" || currentText != state.chooserDraft) {
		return
	}

	candidate := m.candidate
	folder := isFolderMention(m.item)
	chosenVariant = strings.TrimSpace(chosenVariant)
	if folder {
		candidate.ShortToken = folderDrillPath(m.item)
		candidate.ReplaceTrigger = 0
		chosenVariant = ""
	}
	if chosenVariant != "" && len(m.item.Variants) > 0 {
		if state.lastVariants == nil {
			state.lastVariants = make(map[composercore.ItemKey]string)
		}
		state.lastVariants[m.rowKey] = chosenVariant
	}

	replaceEnd := trig.ReplaceByteEnd
	if replaceEnd < trig.ByteEnd {
		replaceEnd = trig.ByteEnd
	}
	replaceEnd = max(trig.ByteEnd, min(replaceEnd, len(currentText)))

	// Instant slash commands execute directly instead of inserting a ref token.
	if !folder && m.item.ExecuteOnSelect && m.item.ReplaceTrigger == 0 {
		if trig.Explicit {
			state.resetCompletionPopup()
			if o.Completion.OnCommand != nil {
				o.Completion.OnCommand(m.item, "")
			}
			return
		}
		byteStart := max(0, min(trig.ByteStart, len(currentText)))
		rawAfter := currentText[replaceEnd:]
		args := strings.TrimSpace(rawAfter)
		trimmedAfter := strings.TrimLeft(rawAfter, " \t")
		newText := currentText[:byteStart] + trimmedAfter
		if strings.TrimSpace(newText) == "" {
			newText = ""
		}
		newCaret := utf8.RuneCountInString(currentText[:byteStart])
		state.Text = newText
		state.lastText = newText
		state.refs = composercore.ReconcileRefsAfterEdit(currentText, newText, newCaret, state.refs)
		state.selectedCommand = nil
		state.resetCompletionPopup()
		state.ResetHistoryNavigation()
		state.setPendingCaret(newCaret)
		if setText != nil {
			setText(newText)
		}
		if o.Completion.OnCommand != nil {
			o.Completion.OnCommand(m.item, args)
		}
		if setText != nil && state.Text != newText {
			setText(state.Text)
		}
		return
	}

	newText, newCaret, ref := composercore.ApplyCompletion(currentText, trig, candidate, chosenVariant)
	nextRefs := shiftRefsForCompletion(state.refs, trig.ByteStart, replaceEnd, len(newText)-len(currentText))
	if ref.Token != "" {
		nextRefs = append(nextRefs, ref)
	}

	state.Text = newText
	state.lastText = newText
	state.refs = composercore.ValidateRefs(newText, nextRefs)
	if (m.item.Trigger == TriggerCommand || trig.Kind == composercore.TriggerCommand) && m.item.ReplaceTrigger == 0 {
		itemCopy := m.item
		itemCopy.Meta = cloneStringMap(m.item.Meta)
		state.selectedCommand = &itemCopy
	}
	state.resetCompletionPopup()
	state.ResetHistoryNavigation()
	state.setPendingCaret(newCaret)
	if setText != nil {
		setText(newText)
	}

	if ref.Token != "" && o.Completion.OnSelect != nil {
		o.Completion.OnSelect(toPublicReference(ref))
	}
}

// Shift references by the known replacement range so duplicate tokens retain
// their original identities.
func shiftRefsForCompletion(refs []composercore.TrackedRef, start, end, delta int) []composercore.TrackedRef {
	if len(refs) == 0 {
		return nil
	}
	shifted := make([]composercore.TrackedRef, 0, len(refs)+1)
	for _, ref := range refs {
		switch {
		case ref.ByteEnd <= start:
			shifted = append(shifted, ref)
		case ref.ByteStart >= end:
			ref.ByteStart += delta
			ref.ByteEnd += delta
			shifted = append(shifted, ref)
		}
	}
	return shifted
}

func renderCompletionPopup(
	c *ui.Context,
	card ui.Element,
	state *State,
	o Options,
	session completionSession,
	tok theme.Tokens,
	palette composerPalette,
) {
	if !session.open || o.Completion.Query == nil {
		state.queryCatalog.keys(nil, state.lastVariants, state.activeVariants)
	}
	if !session.open {
		return
	}

	session.popupAvailable = overlay.WatchAnchor(c, card, &state.completionOpen, nil)
	if session.popupAvailable == nil {
		return
	}

	maxVisible := o.Completion.MaxVisible
	if maxVisible <= 0 {
		maxVisible = defaultCompletionMaxVisible
	}
	groupExtra := float32(session.groupHeaders) * 24
	maxH := float32(completionHeaderHeight) + float32(maxVisible*completionRowEstimateHeight) + groupExtra + 16
	if maxH > completionPopupMaxHeightCap {
		maxH = completionPopupMaxHeightCap
	}

	popupWidth := card.Bounds().W
	if popupWidth <= 0 {
		w, _ := c.Size()
		if o.MaxWidth > 0 && o.MaxWidth < w {
			popupWidth = o.MaxWidth
		} else {
			popupWidth = max(0, w-24)
		}
	}

	c.Key(&state.completionOpen)
	panel := surface.PopoverWith(c, card, &state.completionOpen, surface.PopoverOptions{
		Placement:        surface.PopoverAboveStart,
		MatchAnchorWidth: true,
		NoPadding:        true,
		MaxHeight:        maxH,
		Appearance:       o.Appearance,
	}, func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(0).Children(func() {
			renderCompletionHeader(c, state, o, session, tok)
			renderCompletionList(c, state, o, session, palette, popupWidth, tok)
		})
	})
	if panel != (ui.Element{}) {
		panel.Role(ui.RolePopup).Label(i18n.Text(c, "composerCompletionPopupLabel", nil))
		if !session.trigger.Explicit {
			panel.KeepFocus()
		}
	}
}

func renderCompletionHeader(
	c *ui.Context,
	state *State,
	o Options,
	session completionSession,
	tok theme.Tokens,
) {
	c.Key("completion-header")
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).
		Padding(6, 10, 6, 10).
		BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Subtle).
		Children(func() {
			if len(session.categories) > 0 {
				renderCategoryTab(c, state, session, 0, "", i18n.Text(c, "composerCompletionAll", nil), nil, tok)
				for ci, cat := range session.categories {
					label := cat.Label
					if label == "" && session.trigger.Kind == composercore.TriggerMention {
						label = categoryGroupLabel(c, strings.ToLower(cat.ID), nil)
					}
					renderCategoryTab(c, state, session, ci+1, cat.ID, label, cat.Icon, tok)
				}
			} else {
				ui.Text(c, triggerSectionTitle(c, session.trigger.Kind)).
					FontSize(theme.FontCaption).FontWeight(600).TextColor(tok.Text.Muted).SingleLine()
			}

			ui.Spacer(c).MinWidth(4)

			if session.trigger.Explicit {
				renderChooserFilterInput(c, state, o, session, tok)
			} else if session.trigger.RawQuery != "" {
				queryText := string(session.trigger.Rune) + session.trigger.RawQuery
				ui.Row(c).Shrink(1).MinWidth(0).Padding(2, 6).Radius(theme.RadiusSmall).
					Background(neutralFace(tok, tok.Surface.Hover)).Border(1, tok.Border.Subtle).
					Children(func() {
						ui.Text(c, queryText).
							Font("monospace").FontSize(theme.FontMicro).FontWeight(500).
							TextColor(tok.Text.Muted).SingleLine().MinWidth(0).Ellipsis("…")
					})
			} else if len(session.matches) > 0 {
				item := session.matches[state.activeIndex].item
				hint := ""
				if isFolderMention(item) {
					if !o.Completion.DisableFolderDrillDown {
						hint = "composerCompletionFolderDrillHint"
					}
				} else if len(item.Variants) > 1 {
					hint = "composerCompletionVariantHint"
				}
				if hint != "" {
					ui.Text(c, i18n.Text(c, hint, nil)).
						FontSize(theme.FontCaption).TextColor(tok.Text.Muted).SingleLine().MinWidth(0).Ellipsis("…")
				}
			}
		})
}

func renderChooserFilterInput(
	c *ui.Context,
	state *State,
	o Options,
	session completionSession,
	tok theme.Tokens,
) {
	placeholder := i18n.Text(c, "composerCompletionFilterPlaceholder", nil)
	c.Key("chooser-filter-wrap")
	box := ui.Row(c).Width(136).MinWidth(76).Shrink(1).Height(24).Padding(0, 6).Gap(4).
		AlignItems(ui.Center)
	tok.ApplyControl(box)
	box.Children(func() {
		ui.Icon(c, icons.Search()).Size(11.5, 11.5).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
		c.Key("chooser-filter-input")
		inp := ui.TextInputBase(c, &state.chooserQuery).
			Bind(&state.chooserFilterInput).
			Grow(1).MinWidth(0).Height(22).
			Placeholder(placeholder).PlaceholderColor(tok.Text.Muted).SelectionColor(tok.Selection.TextSurface).
			FontSize(theme.FontCaption).
			TextColor(tok.Text.Primary).
			Padding(0).
			FocusRing(false).
			Label(placeholder)
		oledControl(tok, inp, false, false)
		if !state.chooserAutoFocused {
			inp.AutoFocus()
			state.chooserAutoFocused = true
		}
		composing := inp.Composing()
		inp.OnTextKey(func(k ui.TextKey) bool {
			if overlay.TextKeyComposing(k, composing) {
				if k.Key == ui.KeyTab && (k.Mods == 0 || k.Mods == ui.Shift) {
					return true
				}
				return false
			}
			if k.Text() != session.trigger.RawQuery {
				// Results still describe the previous filter in this input batch.
				return k.Key == ui.KeyEnter && k.Mods == 0
			}
			handled := navigateCompletion(k, state, o, session, state.Text, nil)
			if handled && state.chooserKind == "" {
				state.editorHandle.Focus(c)
			}
			return handled
		})
	})
}

func renderCategoryTab(
	c *ui.Context,
	state *State,
	session completionSession,
	tabIdx int,
	catID string,
	label string,
	icon *ui.SVG,
	tok theme.Tokens,
) {
	selected := strings.EqualFold(session.effectiveCategory, catID)
	c.Key(fmt.Sprintf("cat-%d-%s", tabIdx, catID))
	tab := ui.ButtonBase(c).Height(24).Radius(theme.RadiusControl).Shrink(0).
		AlignItems(ui.Center).
		Label(label).AccessSelected(selected).KeepFocus().TabStop(false)
	if icon != nil {
		tab.Padding(0, 8, 0, 6).Gap(5)
	} else {
		tab.Padding(0, 9)
	}
	if selected {
		tab.Background(tok.Selection.Surface).Border(1, tok.Selection.Border).TextColor(tok.Selection.Text)
	} else if tab.Hovered() {
		tab.Background(neutralFace(tok, tok.Surface.Hover)).TextColor(tok.Text.Primary)
	} else {
		tab.TextColor(tok.Text.Muted)
	}
	oledControl(tok, tab, selected, false)
	tab.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(12, 12).Shrink(0).AccessHidden(true)
		}
		weight := 500
		if selected {
			weight = 600
		}
		ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(weight).SingleLine()
	})
	tab.OnClick(func() {
		if !session.popupAvailable() {
			return
		}
		selectCompletionCategory(state, session, catID, nil)
		if session.trigger.Explicit {
			state.chooserFilterInput.Focus(c)
		} else {
			state.editorHandle.Focus(c)
		}
	})
}

func renderCompletionList(
	c *ui.Context,
	state *State,
	o Options,
	session completionSession,
	palette composerPalette,
	popupWidth float32,
	tok theme.Tokens,
) {
	c.Key("completion-list")
	list := ui.Column(c).FillWidth().MinWidth(0).Padding(4, 6, 8, 6).Gap(2)
	measureCache := ui.Local(list, "measure-cache", func() completionMeasureCache { return completionMeasureCache{} })
	baseFont := ""
	if o.Appearance != nil && o.Appearance.Theme != nil {
		baseFont = o.Appearance.Theme.Font
	}
	list.Children(func() {
		if o.Completion.Loading && len(session.matches) == 0 {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Padding(10, 8).Children(func() {
				spinner.Spinner(c, spinner.Options{Size: spinner.Small, ReduceMotion: o.ReduceMotion}).AccessHidden(true)
				ui.Text(c, i18n.Text(c, "composerCompletionLoading", nil)).
					FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
			})
			return
		}
		if len(session.matches) == 0 {
			empty := o.Completion.EmptyText
			if empty == "" {
				empty = i18n.Text(c, "composerCompletionEmpty", nil)
			}
			ui.Row(c).FillWidth().AlignItems(ui.Center).Padding(10, 8).Children(func() {
				ui.Text(c, empty).FontSize(theme.FontCaption).TextColor(tok.Text.Muted)
			})
			return
		}

		var hoveredKey composercore.ItemKey
		lastGroup := ""
		for i, m := range session.matches {
			if session.groupHeaders > 0 {
				catKey := strings.ToLower(strings.TrimSpace(m.item.Category))
				if catKey != lastGroup {
					lastGroup = catKey
					renderGroupCaption(c, catKey, session.categories, i > 0, tok)
				}
			}
			if renderCompletionRow(c, state, o, session, i, m, palette, popupWidth, tok, measureCache, baseFont) {
				hoveredKey = m.rowKey
			}
		}
		state.lastHoveredKey = hoveredKey
	})
	state.scrollToActive = false
}

func renderGroupCaption(c *ui.Context, catKey string, categories []CompletionCategory, topSpace bool, tok theme.Tokens) {
	title := categoryGroupLabel(c, catKey, categories)
	if title == "" {
		return
	}
	padTop := float32(4)
	if topSpace {
		padTop = 7
	}
	c.Key("group-" + catKey)
	ui.Row(c).FillWidth().Padding(padTop, 8, 2, 8).Children(func() {
		ui.Text(c, title).FontSize(theme.FontCaption).FontWeight(600).TextColor(tok.Text.Muted).SingleLine()
	})
}

const completionMeasureCacheCap = 256

type completionMeasureKey struct {
	text     string
	font     string
	size     float32
	weight   int
	features string
	locale   string
}

type completionMeasureCache struct {
	widths map[completionMeasureKey]float32
}

func (cache *completionMeasureCache) measure(c *ui.Context, key completionMeasureKey, spanFont string) float32 {
	if cache != nil {
		if cache.widths == nil {
			cache.widths = make(map[completionMeasureKey]float32, 32)
		} else if w, ok := cache.widths[key]; ok {
			return w
		}
		if len(cache.widths) >= completionMeasureCacheCap {
			clear(cache.widths)
		}
	}
	w, _ := c.MeasureText(0, ui.Span{
		Text:     key.text,
		Font:     spanFont,
		Size:     key.size,
		Weight:   key.weight,
		Features: key.features,
	})
	if cache != nil {
		cache.widths[key] = w
	}
	return w
}

func shouldStackVariants(c *ui.Context, cache *completionMeasureCache, baseFont string, popupWidth float32, item CompletionItem) bool {
	variants := item.Variants
	if len(variants) == 0 {
		return false
	}
	// Check narrow forced stacking before shaping text so narrow popups skip
	// unnecessary MeasureText calls.
	if popupWidth > 0 && popupWidth <= composerNarrowThreshold && len(variants) >= 2 {
		return true
	}
	locale := c.Locale()
	var capW float32
	for i, v := range variants {
		if i > 0 {
			capW += 3
		}
		// Measure with the selected weight (600) matching renderVariantCapsules
		// so proportional Latin and CJK variants pack accurately without
		// shifting rows when moving variant selection.
		w := cache.measure(c, completionMeasureKey{
			text:   v,
			font:   baseFont,
			size:   theme.FontMicro,
			weight: 600,
			locale: locale,
		}, "")
		capW += w + 16
	}
	badgeW := float32(0)
	if item.Badge != "" {
		// Padding(1,5) (10) + Border(1)*2 (2) + mainBtn Gap(8) = 20 DIP.
		w := cache.measure(c, completionMeasureKey{
			text:     item.Badge,
			font:     baseFont,
			size:     theme.FontMicro,
			weight:   500,
			features: "tnum",
			locale:   locale,
		}, "")
		badgeW = w + 20
	}
	argHintW := float32(0)
	if item.ArgHint != "" {
		// Monospace ArgHint + Padding(1,5) (10) + Border(1)*2 (2) + mainBtn Gap(8) = 20 DIP.
		w := cache.measure(c, completionMeasureKey{
			text:   item.ArgHint,
			font:   "monospace",
			size:   theme.FontMicro,
			locale: locale,
		}, "monospace")
		argHintW = w + 20
	}
	const minMainWidth float32 = 160
	if popupWidth > 0 {
		avail := popupWidth - 36 - badgeW - argHintW
		if avail-capW < minMainWidth {
			return true
		}
	}
	return len(variants) >= 5 && capW > 260
}

func renderCompletionRow(
	c *ui.Context,
	state *State,
	o Options,
	session completionSession,
	index int,
	m completionMatch,
	palette composerPalette,
	popupWidth float32,
	tok theme.Tokens,
	measureCache *completionMeasureCache,
	baseFont string,
) bool {
	isActive := index == state.activeIndex
	item := m.item
	folder := isFolderMention(item)
	selectedVariant := m.variant(state)
	hasVariants := !folder && len(item.Variants) > 0
	stackVariants := hasVariants && shouldStackVariants(c, measureCache, baseFont, popupWidth, item)

	c.Key(m.rowKey)
	var row ui.Element
	if stackVariants {
		row = ui.Column(c).FillWidth().MinWidth(0).MinHeight(34).
			Padding(5, 8).Gap(4).KeepFocus()
	} else {
		row = ui.Row(c).FillWidth().MinWidth(0).MinHeight(34).
			Padding(4, 8).AlignItems(ui.Center).Gap(6).KeepFocus()
	}

	rowHovered := row.Hovered()
	if rowHovered && m.rowKey != state.lastHoveredKey && !isActive {
		state.activeIndex = index
		state.activeItemKey = m.rowKey
		isActive = true
	}

	if tok.Mode == theme.AppearanceBlack {
		row.Radius(theme.RadiusControl)
		oledControl(tok, row, false, isActive)
	} else {
		tok.ApplyInteractiveIn(c, row, isActive, rowHovered, row.Pressed())
	}
	if isActive && state.scrollToActive {
		row.ScrollIntoView()
	}
	secondary, _ := popupRowInk(tok, isActive || rowHovered)
	accentColor, _ := semanticSpanStyle(session.trigger.Kind, item.Category, palette)
	renderMainButton := func() {
		c.Key("main")
		mainBtn := ui.ButtonBase(c).MinWidth(0).MinHeight(26).
			AlignItems(ui.Center).Justify(ui.Start).Gap(8).
			Label(item.Label).AccessSelected(isActive).KeepFocus().TabStop(false)
		if stackVariants {
			mainBtn.FillWidth()
		} else {
			mainBtn.Grow(1)
		}
		if item.Description != "" {
			mainBtn.Tooltip(item.Description)
		}
		mainBtn.Children(func() {
			iconColor := tok.Text.Muted
			if isActive {
				iconColor = accentColor
			}
			renderCompletionIcon(c, session.trigger.Kind, item.Category, item.ShortToken, item.Label, item.Icon, 15, iconColor)

			ui.Text(c, item.Label).
				FontSize(theme.FontLabel).FontWeight(500).TextColor(tok.Text.Primary).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")

			if item.ArgHint != "" {
				argBg := tok.Surface.Hover
				if isActive {
					argBg = tok.Surface.Base
				}
				ui.Row(c).MinWidth(0).Shrink(1).Padding(1, 5).Radius(theme.RadiusSmall).Background(neutralFace(tok, argBg)).Border(1, tok.Border.Subtle).Children(func() {
					ui.Text(c, item.ArgHint).
						Font("monospace").FontSize(theme.FontMicro).TextColor(tok.Text.Muted).
						MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")
				})
			}

			if item.Subtitle != "" {
				ui.Text(c, "· "+item.Subtitle).
					FontSize(theme.FontCaption).TextColor(secondary).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
			} else if item.Description != "" {
				ui.Text(c, item.Description).
					FontSize(theme.FontCaption).TextColor(secondary).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…")
			}

			if item.Badge != "" {
				badgeBg := tok.Surface.Hover
				if isActive {
					badgeBg = tok.Surface.Base
				}
				ui.Row(c).Shrink(0).Padding(1, 5).Radius(theme.RadiusSmall).Background(neutralFace(tok, badgeBg)).Border(1, tok.Border.Subtle).Children(func() {
					ui.Text(c, item.Badge).FontSize(theme.FontMicro).FontWeight(500).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
				})
			}
		})
		mainBtn.OnClick(func() {
			if !session.popupAvailable() {
				return
			}
			applyCompletionSelection(state, o, session.trigger, m, m.variant(state), state.Text, nil)
			state.editorHandle.Focus(c)
		})
	}

	renderVariantCapsules := func() {
		c.Key("variants")
		var capRow ui.Element
		if stackVariants {
			capRow = ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Padding(0, 0, 1, 23).Gap(4)
		} else {
			capRow = ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(3)
		}
		capRow.Children(func() {
			for vi, v := range item.Variants {
				variant := v
				selected := strings.EqualFold(variant, selectedVariant)
				c.Key(fmt.Sprintf("var-%d-%s", vi, variant))
				capBtn := ui.ButtonBase(c).Height(22).Padding(0, 7).Radius(theme.RadiusPill).Shrink(0).
					AlignItems(ui.Center).Justify(ui.Center).BorderWidth(1)
				if stackVariants {
					capBtn.MinWidth(0).MaxWidthPercent(100)
				}
				if !isActive {
					// Keep wrapped slots measured, with only the current
					// variant visible and no actions on the inactive row.
					capBtn.Role(ui.RoleNone).IgnoreInput(true).TextColor(tok.Text.Muted)
					if !selected {
						capBtn.Invisible()
					}
				} else {
					capBtn.Label(variant).AccessSelected(selected).KeepFocus().TabStop(false)
					if stackVariants {
						capBtn.Tooltip(variant)
					}
					if selected {
						capBtn.Background(tok.Selection.Surface).
							Border(1, tok.Selection.Border).
							TextColor(tok.Selection.Text)
					} else {
						bg := palette.chipBg
						if capBtn.Hovered() {
							bg = tok.Surface.Hover
						}
						capBtn.Background(bg).
							Border(1, tok.Border.Subtle).
							TextColor(tok.Text.Muted)
					}
					oledControl(tok, capBtn, true, selected)
					capBtn.OnClick(func() {
						if !session.popupAvailable() {
							return
						}
						applyCompletionSelection(state, o, session.trigger, m, variant, state.Text, nil)
						state.editorHandle.Focus(c)
					})
				}
				capBtn.Children(func() {
					weight := 400
					if selected {
						weight = 600
					}
					label := ui.Text(c, variant).FontSize(theme.FontMicro).FontWeight(weight).SingleLine()
					if stackVariants {
						label.MinWidth(0).Shrink(1).Ellipsis("…")
					}
				})
			}
		})
	}

	row.Children(func() {
		renderMainButton()
		if folder && !o.Completion.DisableFolderDrillDown {
			c.Key("open-folder")
			label := i18n.Text(c, "composerCompletionOpenFolder", nil)
			drill := ui.ButtonBase(c).MinWidth(24).Height(24).Radius(theme.RadiusSmall).
				AlignItems(ui.Center).Justify(ui.Center).Gap(3).Shrink(0).
				Label(label).KeepFocus().TabStop(false)
			if isActive {
				drill.Padding(0, 4, 0, 6)
			} else {
				drill.Padding(0, 5)
			}
			color := tok.Text.Muted
			if drill.Hovered() {
				drill.Background(tok.Surface.Base).Border(1, tok.Border.Subtle)
				color = tok.Text.Primary
			} else if isActive {
				drill.Background(tok.Surface.Base).Border(1, tok.Border.Control)
				color = tok.Text.Secondary
			} else if rowHovered {
				drill.Background(tok.Surface.Hover)
				color = tok.Text.Muted
			}
			oledControl(tok, drill, isActive, false)
			drill.Children(func() {
				if isActive {
					ui.Text(c, "Tab").FontSize(theme.FontMicro).FontWeight(500).TextColor(color).SingleLine().AccessHidden(true)
				}
				ui.Icon(c, forwardChevron(c.Direction())).Size(13, 13).TextColor(color).AccessHidden(true)
			})
			drill.OnClick(func() {
				if session.popupAvailable() && state.Text == session.buildText {
					applyFolderDrillDown(state, session.trigger, m, state.Text, nil)
					if session.trigger.Explicit {
						state.chooserFilterInput.Focus(c)
					} else {
						state.editorHandle.Focus(c)
					}
				}
			})
		}
		if hasVariants {
			if isActive || stackVariants {
				renderVariantCapsules()
			} else if selectedVariant != "" {
				ui.Row(c).Shrink(0).Padding(0, 4).Children(func() {
					ui.Text(c, selectedVariant).
						FontSize(theme.FontMicro).TextColor(tok.Text.Muted).SingleLine()
				})
			}
		}
	})

	return rowHovered
}

func renderLeadingCommandHint(
	c *ui.Context,
	state *State,
	o Options,
	session completionSession,
	tok theme.Tokens,
	palette composerPalette,
) {
	if session.open || state.Text == "" || !completionConfigured(o.Completion) {
		return
	}
	cmd, ok := composercore.DetectLeadingCommand(state.Text)
	if !ok {
		state.selectedCommand = nil
		return
	}
	if !cmd.HasSpaceAfterCommand {
		return
	}

	var matched composercore.Candidate
	found := false
	if state.selectedCommand != nil && strings.EqualFold(commandItemName(*state.selectedCommand), cmd.Command) {
		matched = toCoreCandidate(*state.selectedCommand)
		found = true
	}
	if !found && len(o.Completion.Items) > 0 {
		cands := make([]composercore.Candidate, 0, 8)
		for _, item := range o.Completion.Items {
			if item.Trigger == TriggerCommand {
				cands = append(cands, toCoreCandidate(item))
			}
		}
		if _, cand, ok := composercore.MatchLeadingCommand(state.Text, cands); ok {
			matched = cand
			found = true
		}
	}
	if !found && o.Completion.Query != nil {
		items := o.Completion.Query(TriggerCommand, cmd.Command)
		cands := make([]composercore.Candidate, 0, len(items))
		for _, item := range items {
			if item.Trigger == "" || item.Trigger == TriggerCommand {
				cands = append(cands, toCoreCandidate(item))
			}
		}
		if _, cand, ok := composercore.MatchLeadingCommand(state.Text, cands); ok {
			matched = cand
			found = true
		}
	}
	if !found || (matched.ArgHint == "" && matched.Description == "") {
		return
	}

	c.Key("command-hint")
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).
		Padding(3, 8).Radius(theme.RadiusControl).Background(neutralFace(tok, tok.Surface.Hover)).
		Children(func() {
			ui.Icon(c, icons.Terminal()).Size(12, 12).TextColor(palette.command.Text).Shrink(0).AccessHidden(true)
			ui.Text(c, cmd.Token).FontSize(theme.FontCaption).FontWeight(600).
				TextColor(palette.command.Text).SingleLine().Shrink(0)
			if matched.ArgHint != "" {
				ui.Text(c, matched.ArgHint).FontSize(theme.FontCaption).
					TextColor(tok.Text.Primary).SingleLine().Shrink(0)
			}
			if matched.Description != "" {
				ui.Text(c, "· "+matched.Description).FontSize(theme.FontCaption).
					TextColor(tok.Text.Muted).SingleLine().Shrink(1)
			}
		})
}

func effectiveEditorSelection(state *State, selStart, selEnd int) (int, int) {
	if state != nil && state.hasPendingSel {
		return min(state.pendingSelStart, state.pendingSelEnd), max(state.pendingSelStart, state.pendingSelEnd)
	}
	if selStart > selEnd {
		return selEnd, selStart
	}
	return selStart, selEnd
}

func selectedTrackedRefIndex(refs []composercore.TrackedRef, selStart, selEnd int) int {
	if selStart >= selEnd || len(refs) == 0 {
		return -1
	}
	for i, r := range refs {
		if r.RuneEnd <= r.RuneStart {
			continue
		}
		if selStart == r.RuneStart && selEnd == r.RuneEnd {
			return i
		}
	}
	return -1
}

func refEscapeCaret(text string, ref composercore.TrackedRef) int {
	if ref.ByteEnd < len(text) && text[ref.ByteEnd] == ' ' {
		return ref.RuneEnd + 1
	}
	return ref.RuneEnd
}

func atomicRefDeleteTarget(text string, refs []composercore.TrackedRef, key ui.Key, caret int) int {
	for i, r := range refs {
		if r.RuneEnd <= r.RuneStart {
			continue
		}
		switch key {
		case ui.KeyBackspace:
			if caret == r.RuneEnd {
				return i
			}
			if caret == r.RuneEnd+1 && r.ByteEnd < len(text) && text[r.ByteEnd] == ' ' {
				return i
			}
		case ui.KeyDelete:
			if caret == r.RuneStart {
				return i
			}
		}
	}
	return -1
}

func handleAtomicRefDeleteKey(
	k ui.TextKey,
	state *State,
	files *dropzone.State,
	o Options,
	selStart, selEnd int,
) bool {
	if state == nil || o.Disabled || o.ReadOnly || k.Mods != 0 {
		return false
	}
	if k.Key != ui.KeyBackspace && k.Key != ui.KeyDelete {
		return false
	}
	if len(state.refs) == 0 {
		return false
	}
	liveText := k.Text()
	if liveText != state.Text {
		return false
	}
	refs := composercore.ValidateRefs(liveText, state.refs)
	if len(refs) == 0 {
		return false
	}
	state.refs = refs

	effStart, effEnd := effectiveEditorSelection(state, selStart, selEnd)
	if effStart < effEnd {
		idx := selectedTrackedRefIndex(refs, effStart, effEnd)
		if idx < 0 {
			return false
		}
		before := composercore.CloneTrackedRefs(state.refs)
		removeTrackedReferenceAt(state, idx)
		if dropped := collectDroppedAttachmentRefs(before, state.refs); len(dropped) > 0 {
			removeBackingAttachmentsForDroppedAnchors(state, files, o, dropped)
		}
		if state.historyActive && state.Text != state.historyRecalled {
			state.ResetHistoryNavigation()
		}
		k.SetText(state.Text)
		return true
	}

	idx := atomicRefDeleteTarget(liveText, refs, k.Key, effStart)
	if idx < 0 {
		return false
	}
	state.setPendingSelection(refs[idx].RuneStart, refs[idx].RuneEnd)
	return true
}

func removeTrackedReferenceAt(state *State, idx int) {
	if state == nil || idx < 0 || idx >= len(state.refs) {
		return
	}
	target := state.refs[idx]
	if target.ByteStart < 0 || target.ByteEnd > len(state.Text) || target.ByteStart >= target.ByteEnd {
		state.reconcileRefsWithCaret(-1)
		return
	}
	if state.Text[target.ByteStart:target.ByteEnd] != target.Token {
		state.reconcileRefsWithCaret(-1)
		return
	}
	start := target.ByteStart
	end := target.ByteEnd
	if target.Trigger == composercore.TriggerAttachment {
		if start > 0 && state.Text[start-1] == ' ' && end < len(state.Text) && state.Text[end] == ' ' {
			end++
		}
	} else if end < len(state.Text) && state.Text[end] == ' ' {
		end++
	} else if start > 0 && state.Text[start-1] == ' ' {
		start--
	}
	newText := state.Text[:start] + state.Text[end:]
	removed := end - start

	remaining := make([]composercore.TrackedRef, 0, len(state.refs)-1)
	for i, existing := range state.refs {
		if i == idx {
			continue
		}
		if existing.ByteEnd <= start {
			remaining = append(remaining, existing)
			continue
		}
		if existing.ByteStart >= end {
			shifted := existing
			shifted.ByteStart -= removed
			shifted.ByteEnd -= removed
			remaining = append(remaining, shifted)
		}
	}

	if target.Trigger == composercore.TriggerCommand && target.ByteStart == 0 {
		state.selectedCommand = nil
	}
	state.Text = newText
	state.lastText = newText
	state.refs = composercore.ValidateRefs(newText, remaining)
	state.setPendingCaret(utf8.RuneCountInString(newText[:start]))
}

func formatReferenceTooltip(ref composercore.TrackedRef) string {
	parts := make([]string, 0, 4+len(ref.Meta))
	if ref.Label != "" {
		parts = append(parts, ref.Label)
	}
	if ref.Subtitle != "" {
		parts = append(parts, ref.Subtitle)
	}
	if ref.Variant != "" {
		parts = append(parts, ref.Variant)
	}
	if len(ref.Meta) > 0 {
		keys := make([]string, 0, len(ref.Meta))
		for k := range ref.Meta {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if v := strings.TrimSpace(ref.Meta[k]); v != "" {
				parts = append(parts, k+": "+v)
			}
		}
	}
	if len(parts) == 0 {
		return ref.Token
	}
	return strings.Join(parts, " · ")
}

func triggerSectionTitle(c *ui.Context, kind composercore.TriggerKind) string {
	switch kind {
	case composercore.TriggerMention:
		return i18n.Text(c, "composerCompletionFiles", nil)
	case composercore.TriggerEntity:
		return i18n.Text(c, "composerCompletionEntities", nil)
	case composercore.TriggerSkill:
		return i18n.Text(c, "composerCompletionSkills", nil)
	case composercore.TriggerCommand:
		return i18n.Text(c, "composerCompletionCommands", nil)
	default:
		return i18n.Text(c, "composerCompletionEntities", nil)
	}
}

func categoryGroupLabel(c *ui.Context, catKey string, categories []CompletionCategory) string {
	for _, cat := range categories {
		if strings.EqualFold(strings.TrimSpace(cat.ID), catKey) && cat.Label != "" {
			return cat.Label
		}
	}
	switch catKey {
	case "file":
		return i18n.Text(c, "composerCompletionFileCategory", nil)
	case "folder":
		return i18n.Text(c, "composerCompletionFolderCategory", nil)
	case "model":
		return i18n.Text(c, "composerCompletionModels", nil)
	case "session":
		return i18n.Text(c, "composerCompletionSessions", nil)
	default:
		return catKey
	}
}

func renderCompletionIcon(c *ui.Context, kind composercore.TriggerKind, category, token, label string, glyph *ui.SVG, size float32, color ui.Color) {
	slot := size
	if slot < 16 && size >= 14 {
		slot = 16
	}
	ui.Box(c).Size(slot, slot).Center().Shrink(0).AccessHidden(true).Children(func() {
		if glyph == nil && kind == composercore.TriggerMention {
			name := strings.TrimPrefix(strings.TrimSpace(token), "@")
			if isFolderMention(CompletionItem{Trigger: TriggerMention, Category: category, ShortToken: token, Label: label}) {
				icons.DrawFolder(c, false, size, false)
				return
			}
			if name == "" {
				name = label
			}
			icons.DrawFileType(c, name, size, false)
			return
		}
		if glyph == nil {
			glyph = defaultCompletionIcon(kind, category)
		}
		ui.Icon(c, glyph).Size(size, size).TextColor(color).Shrink(0).AccessHidden(true)
	})
}

func defaultCompletionIcon(kind composercore.TriggerKind, category string) *ui.SVG {
	switch kind {
	case composercore.TriggerEntity:
		if strings.EqualFold(category, "session") {
			return icons.MessageSquare()
		}
		return icons.Sparkles()
	case composercore.TriggerSkill:
		return icons.WandSparkles()
	case composercore.TriggerCommand:
		return icons.Terminal()
	default:
		return icons.Hash()
	}
}

func forwardChevron(direction ui.Direction) *ui.SVG {
	if direction == ui.RightToLeft {
		return icons.ChevronLeft()
	}
	return icons.ChevronRight()
}
