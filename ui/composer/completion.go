package composer

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	defaultCompletionMaxVisible = 7
	completionRowEstimateHeight = 36
	completionHeaderHeight      = 36
	completionPopupMaxHeightCap = 312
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
)

// CompletionCategory configures one filter tab shown in the '#' entity
// completion popup header (for example, Models or Sessions).
type CompletionCategory struct {
	ID    string
	Label string
	Icon  *ui.SVG
}

// CompletionItem describes one selectable entry shown in a trigger completion
// popup. Applications provide items statically through CompletionOptions.Items
// or dynamically through CompletionOptions.Query.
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
// A zero value defaults to plain Tab (Key: ui.KeyTab, Mods: 0).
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
	Items            []CompletionItem
	Query            func(TriggerKind, string) []CompletionItem
	Categories       []CompletionCategory
	CategoryPrefixes map[string]string
	Loading          bool
	EmptyText        string
	MaxVisible       int
	VariantCycleKey  VariantCycleKey
	OnCommand        func(item CompletionItem, args string)
	OnSelect         func(ref Reference)
}

type completionMatch struct {
	item            CompletionItem
	candidate       composercore.Candidate
	selectedVariant string
}

type completionSession struct {
	open              bool
	trigger           composercore.ActiveTrigger
	sig               triggerSignature
	effectiveCategory string
	matches           []completionMatch
	grouped           bool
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

func knownCommandNames(items []CompletionItem) []string {
	var names []string
	for _, item := range items {
		if item.Trigger != TriggerCommand {
			continue
		}
		name := strings.TrimPrefix(strings.TrimSpace(item.ShortToken), "/")
		if name == "" {
			name = strings.TrimPrefix(strings.TrimSpace(item.Label), "/")
		}
		if name == "" {
			name = strings.TrimPrefix(strings.TrimSpace(item.ID), "/")
		}
		if name != "" {
			names = append(names, name)
		}
	}
	return names
}

func buildHighlightRanges(text string, refs []composercore.TrackedRef, items []CompletionItem, palette composerPalette) []ui.TextRange {
	if text == "" {
		return nil
	}
	spans := composercore.ComputeHighlights(text, refs, knownCommandNames(items))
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
	switch kind {
	case composercore.TriggerMention:
		return palette.mentionColor, 500
	case composercore.TriggerEntity:
		if strings.EqualFold(category, "session") {
			return palette.sessionColor, 500
		}
		return palette.modelColor, 500
	case composercore.TriggerSkill:
		return palette.skillColor, 500
	case composercore.TriggerCommand:
		return palette.commandColor, 600
	default:
		return palette.mentionColor, 500
	}
}

func resolveCompletionSession(state *State, o Options, selStart, selEnd int, composing bool) completionSession {
	if state == nil || o.Disabled || o.ReadOnly || composing || !completionConfigured(o.Completion) {
		if state != nil {
			state.completionOpen = false
			state.completionWasOpen = false
		}
		return completionSession{}
	}
	if selStart != selEnd {
		state.completionOpen = false
		state.completionWasOpen = false
		return completionSession{}
	}

	parser := composercore.NewParser(composercore.ParserConfig{
		CategoryPrefixes: o.Completion.CategoryPrefixes,
	})
	trig, ok := parser.ParseTrigger(state.Text, selEnd)
	if !ok {
		state.completionOpen = false
		state.completionWasOpen = false
		state.completionDismissed = false
		state.dismissedTrigger = triggerSignature{}
		state.lastTrigger = triggerSignature{}
		state.activeVariants = nil
		state.activeCategory = ""
		state.activeIndex = 0
		state.activeItemID = ""
		state.lastHoveredID = ""
		return completionSession{}
	}

	pubKind := fromCoreTriggerKind(trig.Kind)
	if !hasItemsForTrigger(o.Completion, pubKind) {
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
		state.lastHoveredID = ""
		if prevKind != trig.Kind {
			state.activeCategory = ""
			state.activeIndex = 0
			state.activeItemID = ""
		}
	}

	effectiveCategory := ""
	if trig.Kind == composercore.TriggerEntity {
		if trig.CategoryFilter != "" {
			effectiveCategory = trig.CategoryFilter
		} else {
			effectiveCategory = state.activeCategory
		}
	}

	matches := evaluateCompletionMatches(state, o.Completion, trig, pubKind, effectiveCategory)

	// Group entity results by category only when browsing '#' All with an empty
	// query so relevance ordering always stays top-first while searching.
	grouped := false
	if trig.Kind == composercore.TriggerEntity &&
		effectiveCategory == "" &&
		strings.TrimSpace(trig.Query) == "" &&
		strings.TrimSpace(trig.VariantHint) == "" &&
		len(matches) > 1 {
		matches, grouped = groupMatchesByCategory(matches, o.Completion.Categories)
	}

	// Apply live Tab-cycled variant overrides for this trigger session.
	if len(state.activeVariants) > 0 {
		for i := range matches {
			if override, exists := state.activeVariants[matches[i].item.ID]; exists && override != "" {
				matches[i].selectedVariant = override
			}
		}
	}

	// Keep activeIndex valid and anchored to activeItemID when still present.
	if len(matches) == 0 {
		state.activeIndex = 0
		state.activeItemID = ""
	} else {
		found := -1
		if state.activeItemID != "" {
			for i, m := range matches {
				if m.item.ID == state.activeItemID {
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
			state.activeItemID = matches[state.activeIndex].item.ID
		}
	}

	state.completionOpen = true
	state.completionWasOpen = true
	return completionSession{
		open:              true,
		trigger:           trig,
		sig:               sig,
		effectiveCategory: effectiveCategory,
		matches:           matches,
		grouped:           grouped,
	}
}

func evaluateCompletionMatches(
	state *State,
	opts CompletionOptions,
	trig composercore.ActiveTrigger,
	pubKind TriggerKind,
	effectiveCategory string,
) []completionMatch {
	if opts.Query != nil {
		items := opts.Query(pubKind, trig.Query)
		out := make([]completionMatch, 0, len(items))
		catFilter := strings.ToLower(strings.TrimSpace(effectiveCategory))
		variantHint := strings.TrimSpace(trig.VariantHint)
		for _, item := range items {
			if item.Trigger != "" && item.Trigger != pubKind {
				continue
			}
			if catFilter != "" && !strings.EqualFold(item.Category, catFilter) {
				continue
			}
			cand := toCoreCandidate(item)
			lastUsed := ""
			if state.lastVariants != nil {
				lastUsed = state.lastVariants[item.ID]
			}
			selectedVariant := composercore.ResolveVariant(cand, variantHint, lastUsed)
			if variantHint != "" && len(item.Variants) > 0 && !variantMatchesHint(selectedVariant, variantHint) {
				continue
			}
			out = append(out, completionMatch{
				item:            item,
				candidate:       cand,
				selectedVariant: selectedVariant,
			})
		}
		return out
	}

	if len(opts.Items) == 0 {
		return nil
	}
	cands := make([]composercore.Candidate, len(opts.Items))
	byID := make(map[string]CompletionItem, len(opts.Items))
	for i, item := range opts.Items {
		cands[i] = toCoreCandidate(item)
		byID[item.ID] = item
	}
	results := composercore.FilterCandidates(cands, trig.Query, composercore.MatchOptions{
		Trigger:        trig.Kind,
		CategoryFilter: effectiveCategory,
		VariantHint:    trig.VariantHint,
		LastVariants:   state.lastVariants,
	})
	out := make([]completionMatch, 0, len(results))
	for _, res := range results {
		item, ok := byID[res.Candidate.ID]
		if !ok {
			item = CompletionItem{
				ID:             res.Candidate.ID,
				Trigger:        fromCoreTriggerKind(res.Candidate.Trigger),
				Category:       res.Candidate.Category,
				Label:          res.Candidate.Label,
				ShortToken:     res.Candidate.ShortToken,
				Subtitle:       res.Candidate.Subtitle,
				Badge:          res.Candidate.Badge,
				Description:    res.Candidate.Description,
				Variants:       res.Candidate.Variants,
				DefaultVariant: res.Candidate.DefaultVariant,
				ArgHint:        res.Candidate.ArgHint,
				ReplaceTrigger: res.Candidate.ReplaceTrigger,
				Meta:           res.Candidate.Meta,
			}
		}
		out = append(out, completionMatch{
			item:            item,
			candidate:       res.Candidate,
			selectedVariant: res.SelectedVariant,
		})
	}
	return out
}

func variantMatchesHint(variant, hint string) bool {
	if variant == "" || hint == "" {
		return false
	}
	lowV := strings.ToLower(variant)
	lowH := strings.ToLower(hint)
	if strings.Contains(lowV, lowH) {
		return true
	}
	hi := 0
	for _, r := range lowV {
		if r == rune(lowH[hi]) {
			hi++
			if hi == len(lowH) {
				return true
			}
		}
	}
	return false
}

func groupMatchesByCategory(matches []completionMatch, categories []CompletionCategory) ([]completionMatch, bool) {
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
		return matches, false
	}

	out := make([]completionMatch, 0, len(matches))
	for _, key := range catOrder {
		out = append(out, buckets[key]...)
	}
	return out, true
}

func handleCompletionKey(k ui.TextKey, state *State, o Options, session completionSession) bool {
	if !session.open {
		return false
	}

	// Never intercept Left/Right caret movement so native editing stays smooth.
	if k.Key == ui.KeyLeft || k.Key == ui.KeyRight {
		return false
	}

	if k.Key == ui.KeyEscape && k.Mods == 0 {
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
		state.activeItemID = session.matches[state.activeIndex].item.ID
		return true
	}

	if o.Completion.VariantCycleKey.matches(k) {
		if len(session.matches) == 0 {
			return true
		}
		idx := min(max(0, state.activeIndex), len(session.matches)-1)
		m := session.matches[idx]
		if len(m.item.Variants) > 1 {
			next := nextVariant(m.item.Variants, m.selectedVariant)
			if state.activeVariants == nil {
				state.activeVariants = make(map[string]string)
			}
			state.activeVariants[m.item.ID] = next
			return true
		}
		// Plain Tab on a non-variant item accepts the highlighted candidate.
		if k.Key == ui.KeyTab && k.Mods == 0 {
			applyCompletionSelection(state, o, session.trigger, m, m.selectedVariant, k.Text(), k.SetText)
			return true
		}
		return true
	}

	if k.Key == ui.KeyEnter && k.Mods == 0 {
		if len(session.matches) == 0 {
			return false
		}
		idx := min(max(0, state.activeIndex), len(session.matches)-1)
		m := session.matches[idx]
		applyCompletionSelection(state, o, session.trigger, m, m.selectedVariant, k.Text(), k.SetText)
		return true
	}

	return false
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

func applyCompletionSelection(
	state *State,
	o Options,
	trig composercore.ActiveTrigger,
	m completionMatch,
	chosenVariant string,
	currentText string,
	setText func(string),
) {
	chosenVariant = strings.TrimSpace(chosenVariant)
	if chosenVariant != "" && len(m.item.Variants) > 0 {
		if state.lastVariants == nil {
			state.lastVariants = make(map[string]string)
		}
		state.lastVariants[m.item.ID] = chosenVariant
	}

	// Instant slash commands execute directly instead of inserting a ref token.
	if m.item.ExecuteOnSelect && m.item.ReplaceTrigger == 0 {
		byteStart := max(0, min(trig.ByteStart, len(currentText)))
		byteEnd := max(byteStart, min(trig.ByteEnd, len(currentText)))
		rawAfter := currentText[byteEnd:]
		args := strings.TrimSpace(rawAfter)
		trimmedAfter := strings.TrimLeft(rawAfter, " \t")
		newText := currentText[:byteStart] + trimmedAfter
		if strings.TrimSpace(newText) == "" {
			newText = ""
		}
		state.Text = newText
		state.refs = composercore.ReconcileRefs(newText, state.refs)
		state.resetCompletionPopup()
		state.ResetHistoryNavigation()
		state.pendingCaret = utf8.RuneCountInString(currentText[:byteStart])
		state.hasPendingCaret = true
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

	newText, newCaret, ref := composercore.ApplyCompletion(currentText, trig, m.candidate, chosenVariant)
	delta := len(newText) - len(currentText)

	// Shift existing tracked refs that came after the replaced trigger span so
	// duplicate tokens remain bound to their exact positions.
	nextRefs := make([]composercore.TrackedRef, 0, len(state.refs)+1)
	for _, existing := range state.refs {
		if existing.ByteEnd <= trig.ByteStart {
			nextRefs = append(nextRefs, existing)
			continue
		}
		if existing.ByteStart >= trig.ByteEnd {
			shifted := existing
			shifted.ByteStart += delta
			shifted.ByteEnd += delta
			nextRefs = append(nextRefs, shifted)
		}
	}
	if ref.Token != "" {
		nextRefs = append(nextRefs, ref)
	}

	state.Text = newText
	state.refs = composercore.ReconcileRefs(newText, nextRefs)
	state.resetCompletionPopup()
	state.ResetHistoryNavigation()
	state.pendingCaret = newCaret
	state.hasPendingCaret = true
	if setText != nil {
		setText(newText)
	}

	if ref.Token != "" && o.Completion.OnSelect != nil {
		o.Completion.OnSelect(toPublicReference(ref))
	}
}

func renderCompletionPopup(
	c *ui.Context,
	card ui.Element,
	state *State,
	o Options,
	session completionSession,
	palette composerPalette,
) {
	if !session.open {
		return
	}

	maxVisible := o.Completion.MaxVisible
	if maxVisible <= 0 {
		maxVisible = defaultCompletionMaxVisible
	}
	maxH := float32(completionHeaderHeight + maxVisible*completionRowEstimateHeight + 12)
	if maxH > completionPopupMaxHeightCap {
		maxH = completionPopupMaxHeightCap
	}

	t := c.Theme()
	c.Key("completion-popover")
	panel := surface.PopoverWith(c, card, &state.completionOpen, surface.PopoverOptions{
		Placement:        surface.PopoverAboveStart,
		MatchAnchorWidth: true,
		NoPadding:        true,
		MaxHeight:        maxH,
		Appearance:       o.Appearance,
	}, func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(0).Children(func() {
			renderCompletionHeader(c, state, o, session, t)
			renderCompletionList(c, state, o, session, palette, t)
		})
	})
	if panel != (ui.Element{}) {
		panel.Role(ui.RolePopup).Label(i18n.Text(c, "composerCompletionPopupLabel", nil)).KeepFocus()
	}
}

func renderCompletionHeader(
	c *ui.Context,
	state *State,
	o Options,
	session completionSession,
	t *ui.Theme,
) {
	c.Key("completion-header")
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).
		Padding(7, 10, 6, 10).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(.55)).
		Children(func() {
			if session.trigger.Kind == composercore.TriggerEntity && len(o.Completion.Categories) > 0 {
				renderCategoryTab(c, state, session, "", i18n.Text(c, "composerCompletionAll", nil), nil, t)
				for _, cat := range o.Completion.Categories {
					renderCategoryTab(c, state, session, cat.ID, cat.Label, cat.Icon, t)
				}
			} else {
				ui.Text(c, triggerSectionTitle(c, session.trigger.Kind)).
					FontSize(theme.FontCaption).FontWeight(600).TextColor(t.TextMuted).SingleLine()
			}

			ui.Spacer(c).MinWidth(4)

			if session.trigger.RawQuery != "" {
				queryText := string(session.trigger.Rune) + session.trigger.RawQuery
				ui.Text(c, queryText).
					FontSize(11).TextColor(t.TextMuted).SingleLine().Shrink(1)
			} else if activeMatchHasVariants(state, session) {
				ui.Text(c, i18n.Text(c, "composerCompletionVariantHint", nil)).
					FontSize(11).TextColor(t.TextMuted.Alpha(.78)).SingleLine().Shrink(0)
			}
		})
}

func activeMatchHasVariants(state *State, session completionSession) bool {
	if len(session.matches) == 0 {
		return false
	}
	idx := min(max(0, state.activeIndex), len(session.matches)-1)
	return len(session.matches[idx].item.Variants) > 1
}

func renderCategoryTab(
	c *ui.Context,
	state *State,
	session completionSession,
	catID string,
	label string,
	icon *ui.SVG,
	t *ui.Theme,
) {
	selected := strings.EqualFold(session.effectiveCategory, catID)
	c.Key("cat-" + catID)
	tab := ui.ButtonBase(c).Height(22).Padding(0, 8).Radius(6).Shrink(0).
		AlignItems(ui.Center).Gap(4).
		Label(label).AccessSelected(selected).KeepFocus().TabStop(false)
	if selected {
		tab.Background(t.SurfaceHover).TextColor(t.Text)
	} else if tab.Hovered() {
		tab.Background(t.SurfaceHover.Alpha(.55)).TextColor(t.Text)
	} else {
		tab.TextColor(t.TextMuted)
	}
	tab.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).Size(12, 12).Shrink(0).AccessHidden(true)
		}
		weight := 400
		if selected {
			weight = 600
		}
		ui.Text(c, label).FontSize(11).FontWeight(weight).SingleLine()
	})
	tab.OnClick(func() {
		// If a shorthand prefix like "#s:" is present in the text and the user
		// clicks a different category tab, strip the shorthand prefix cleanly.
		if session.trigger.CategoryFilter != "" && !strings.EqualFold(session.trigger.CategoryFilter, catID) {
			if colon := strings.IndexByte(session.trigger.RawQuery, ':'); colon >= 0 {
				prefixStart := session.trigger.ByteStart + utf8.RuneLen(session.trigger.Rune)
				prefixEnd := prefixStart + colon + 1
				if prefixStart >= 0 && prefixEnd <= len(state.Text) {
					state.Text = state.Text[:prefixStart] + state.Text[prefixEnd:]
					newCaret := utf8.RuneCountInString(state.Text[:prefixStart]) + utf8.RuneCountInString(session.trigger.RawQuery[colon+1:])
					state.pendingCaret = newCaret
					state.hasPendingCaret = true
				}
			}
		}
		state.activeCategory = catID
		state.activeIndex = 0
		state.activeItemID = ""
		state.editorHandle.Focus(c)
	})
}

func renderCompletionList(
	c *ui.Context,
	state *State,
	o Options,
	session completionSession,
	palette composerPalette,
	t *ui.Theme,
) {
	c.Key("completion-list")
	ui.Column(c).FillWidth().MinWidth(0).Padding(4, 6).Gap(2).Children(func() {
		if o.Completion.Loading && len(session.matches) == 0 {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Padding(10, 8).Children(func() {
				spinner.Spinner(c, spinner.Options{Size: spinner.Small, ReduceMotion: o.ReduceMotion}).AccessHidden(true)
				ui.Text(c, i18n.Text(c, "composerCompletionLoading", nil)).
					FontSize(theme.FontCaption).TextColor(t.TextMuted)
			})
			return
		}
		if len(session.matches) == 0 {
			empty := o.Completion.EmptyText
			if empty == "" {
				empty = i18n.Text(c, "composerCompletionEmpty", nil)
			}
			ui.Row(c).FillWidth().AlignItems(ui.Center).Padding(10, 8).Children(func() {
				ui.Text(c, empty).FontSize(theme.FontCaption).TextColor(t.TextMuted)
			})
			return
		}

		hoveredID := ""
		lastGroup := ""
		for i, m := range session.matches {
			if session.grouped {
				catKey := strings.ToLower(strings.TrimSpace(m.item.Category))
				if catKey != lastGroup {
					lastGroup = catKey
					renderGroupCaption(c, catKey, o.Completion.Categories, i > 0, t)
				}
			}
			if renderCompletionRow(c, state, o, session, i, m, palette, t) {
				hoveredID = m.item.ID
			}
		}
		state.lastHoveredID = hoveredID
	})
}

func renderGroupCaption(c *ui.Context, catKey string, categories []CompletionCategory, topSpace bool, t *ui.Theme) {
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
		ui.Text(c, title).FontSize(11).FontWeight(600).TextColor(t.TextMuted.Alpha(.82)).SingleLine()
	})
}

func renderCompletionRow(
	c *ui.Context,
	state *State,
	o Options,
	session completionSession,
	index int,
	m completionMatch,
	palette composerPalette,
	t *ui.Theme,
) bool {
	isActive := index == state.activeIndex
	item := m.item

	c.Key("item-" + item.ID)
	row := ui.Row(c).FillWidth().MinWidth(0).MinHeight(34).
		Padding(4, 8).Radius(8).AlignItems(ui.Center).Gap(6).KeepFocus()

	rowHovered := row.Hovered()
	if rowHovered && item.ID != state.lastHoveredID && !isActive {
		state.activeIndex = index
		state.activeItemID = item.ID
		isActive = true
	}

	if isActive {
		row.Background(palette.rowActiveBg)
	} else if rowHovered {
		row.Background(palette.rowHoverBg)
	}

	accentColor, _ := semanticSpanStyle(session.trigger.Kind, item.Category, palette)
	iconSVG := item.Icon
	if iconSVG == nil {
		iconSVG = defaultCompletionIcon(session.trigger.Kind, item.Category)
	}

	row.Children(func() {
		c.Key("main")
		mainBtn := ui.ButtonBase(c).Grow(1).MinWidth(0).MinHeight(26).
			AlignItems(ui.Center).Justify(ui.Start).Gap(8).
			Label(item.Label).AccessSelected(isActive).KeepFocus().TabStop(false)
		if item.Description != "" {
			mainBtn.Tooltip(item.Description)
		}
		mainBtn.Children(func() {
			iconColor := t.TextMuted
			if isActive {
				iconColor = accentColor
			}
			ui.Icon(c, iconSVG).Size(15, 15).TextColor(iconColor).Shrink(0).AccessHidden(true)

			ui.Text(c, item.Label).
				FontSize(13).FontWeight(500).TextColor(t.Text).SingleLine().Shrink(0)

			if item.ArgHint != "" {
				ui.Text(c, item.ArgHint).
					FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine().Shrink(0)
			}

			if item.Subtitle != "" {
				ui.Text(c, "· "+item.Subtitle).
					FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine().Shrink(1)
			} else if item.Description != "" {
				ui.Text(c, item.Description).
					FontSize(theme.FontCaption).TextColor(t.TextMuted).SingleLine().Shrink(1)
			}

			if item.Badge != "" {
				ui.Row(c).Shrink(0).Padding(1, 5).Radius(4).Background(t.SurfaceHover).Children(func() {
					ui.Text(c, item.Badge).FontSize(11).TextColor(t.TextMuted).SingleLine()
				})
			}
		})
		mainBtn.OnClick(func() {
			applyCompletionSelection(state, o, session.trigger, m, m.selectedVariant, state.Text, nil)
			state.editorHandle.Focus(c)
		})

		if len(item.Variants) > 0 {
			if isActive {
				c.Key("variants")
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(3).Children(func() {
					for _, v := range item.Variants {
						variant := v
						selected := strings.EqualFold(variant, m.selectedVariant)
						c.Key("var-" + variant)
						capBtn := ui.ButtonBase(c).Height(22).Padding(0, 7).Radius(11).Shrink(0).
							AlignItems(ui.Center).Justify(ui.Center).
							Label(variant).AccessSelected(selected).KeepFocus().TabStop(false)
						if selected {
							capBtn.Background(palette.capsuleActiveBg).
								Border(1, palette.capsuleActiveBorder).
								TextColor(palette.capsuleActiveText)
						} else {
							bg := palette.capsuleBg
							if capBtn.Hovered() {
								bg = t.SurfaceHover
							}
							capBtn.Background(bg).
								Border(1, t.Border.Alpha(.55)).
								TextColor(t.TextMuted)
						}
						capBtn.Children(func() {
							weight := 400
							if selected {
								weight = 600
							}
							ui.Text(c, variant).FontSize(11).FontWeight(weight).SingleLine()
						})
						capBtn.OnClick(func() {
							applyCompletionSelection(state, o, session.trigger, m, variant, state.Text, nil)
							state.editorHandle.Focus(c)
						})
					}
				})
			} else if m.selectedVariant != "" {
				ui.Text(c, m.selectedVariant).
					FontSize(11).TextColor(t.TextMuted.Alpha(.82)).SingleLine().Shrink(0)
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
	palette composerPalette,
) {
	if session.open || len(o.Completion.Items) == 0 || state.Text == "" {
		return
	}
	cands := make([]composercore.Candidate, 0, 8)
	for _, item := range o.Completion.Items {
		if item.Trigger == TriggerCommand {
			cands = append(cands, toCoreCandidate(item))
		}
	}
	if len(cands) == 0 {
		return
	}
	cmd, matched, ok := composercore.MatchLeadingCommand(state.Text, cands)
	if !ok || !cmd.HasSpaceAfterCommand || (matched.ArgHint == "" && matched.Description == "") {
		return
	}

	t := c.Theme()
	c.Key("command-hint")
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).
		Padding(3, 8).Radius(6).Background(t.SurfaceHover.Alpha(.55)).
		Children(func() {
			ui.Icon(c, icons.Terminal()).Size(12, 12).TextColor(palette.commandColor).Shrink(0).AccessHidden(true)
			ui.Text(c, cmd.Token).FontSize(theme.FontCaption).FontWeight(600).
				TextColor(palette.commandColor).SingleLine().Shrink(0)
			if matched.ArgHint != "" {
				ui.Text(c, matched.ArgHint).FontSize(theme.FontCaption).
					TextColor(t.Text).SingleLine().Shrink(0)
			}
			if matched.Description != "" {
				ui.Text(c, "· "+matched.Description).FontSize(theme.FontCaption).
					TextColor(t.TextMuted).SingleLine().Shrink(1)
			}
		})
}

func renderActiveReferencesStrip(
	c *ui.Context,
	state *State,
	o Options,
	palette composerPalette,
) {
	if len(state.refs) == 0 {
		return
	}
	c.Key("active-refs")
	ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Gap(4).Children(func() {
		for idx, ref := range state.refs {
			r := ref
			accent, _ := semanticSpanStyle(r.Trigger, r.Category, palette)
			chipLabel := strings.TrimPrefix(r.Token, string(composercore.TriggerRune(r.Trigger)))
			if chipLabel == "" {
				chipLabel = r.Label
			}
			tip := formatReferenceTooltip(r)

			c.Key(fmt.Sprintf("ref-%d-%s", idx, r.ID))
			pill := ui.Row(c).Height(22).Padding(0, 4, 0, 7).Radius(11).
				AlignItems(ui.Center).Gap(4).Shrink(0).
				Background(accent.Alpha(.09)).
				Border(1, accent.Alpha(.20)).
				Tooltip(tip)
			pill.Children(func() {
				ui.Icon(c, defaultCompletionIcon(r.Trigger, r.Category)).
					Size(11, 11).TextColor(accent).Shrink(0).AccessHidden(true)
				ui.Text(c, chipLabel).
					FontSize(11).FontWeight(500).TextColor(accent).SingleLine()

				if !o.Disabled && !o.ReadOnly {
					removeLabel := i18n.Text(c, "composerCompletionRemoveRef", map[string]any{"label": chipLabel})
					c.Key("remove")
					rm := ui.ButtonBase(c).Size(16, 16).Radius(8).
						AlignItems(ui.Center).Justify(ui.Center).
						Label(removeLabel).KeepFocus().TabStop(false)
					if rm.Hovered() {
						rm.Background(accent.Alpha(.16))
					}
					rm.Children(func() {
						ui.Icon(c, icons.X()).Size(10, 10).TextColor(accent.Alpha(.85)).AccessHidden(true)
					})
					rm.OnClick(func() {
						removeTrackedReference(state, r)
						state.editorHandle.Focus(c)
					})
				}
			})
		}
	})
}

func removeTrackedReference(state *State, target composercore.TrackedRef) {
	if state == nil || target.ByteStart < 0 || target.ByteEnd > len(state.Text) || target.ByteStart >= target.ByteEnd {
		return
	}
	if state.Text[target.ByteStart:target.ByteEnd] != target.Token {
		state.refs = composercore.ReconcileRefs(state.Text, state.refs)
		return
	}
	start := target.ByteStart
	end := target.ByteEnd
	if end < len(state.Text) && state.Text[end] == ' ' {
		end++
	} else if start > 0 && state.Text[start-1] == ' ' {
		start--
	}
	state.Text = state.Text[:start] + state.Text[end:]
	state.refs = composercore.ReconcileRefs(state.Text, state.refs)
	state.pendingCaret = utf8.RuneCountInString(state.Text[:start])
	state.hasPendingCaret = true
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
	case "model":
		return i18n.Text(c, "composerCompletionModels", nil)
	case "session":
		return i18n.Text(c, "composerCompletionSessions", nil)
	default:
		return catKey
	}
}

func defaultCompletionIcon(kind composercore.TriggerKind, category string) *ui.SVG {
	switch kind {
	case composercore.TriggerMention:
		if strings.EqualFold(category, "folder") {
			return icons.FolderClosed()
		}
		return icons.FileCode2()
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
