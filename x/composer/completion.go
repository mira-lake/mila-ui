package composer

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// A replacement can start with the same symbol. Check the old selection
// before tracking the trigger through the unchanged prefix or suffix.
func (pos *triggerPosition) trackEdit(old, text string, start, end int) {
	if pos.symbol == 0 {
		return
	}
	at := pos.byteStart
	covered := false
	if at < len(old) && start >= 0 && start < end {
		r := utf8.RuneCountInString(old[:at])
		covered = start <= r && r < end
	}
	switch {
	case covered || at >= len(old):
		*pos = triggerPosition{}
	case strings.HasPrefix(text, old[:at+1]):
		// All trigger symbols are ASCII.
	case strings.HasSuffix(text, old[at:]):
		pos.byteStart += len(text) - len(old)
	default:
		*pos = triggerPosition{}
	}
}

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
	// TriggerVerbatim marks a protected literal span delimited by "[[...]]"
	// (or fullwidth "【【...】】") that bypasses input translation.
	TriggerVerbatim TriggerKind = "verbatim"
)

// CompletionCategory configures a filter tab for entity or mention completion.
type CompletionCategory struct {
	// ID uniquely identifies the category tab and matches CompletionItem.Category.
	ID string
	// Label is the display text shown on the category filter tab.
	Label string
	// Icon optionally renders a leading SVG glyph inside the category tab.
	Icon *ui.SVG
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
// ArgHint describes command arguments. ReplaceTrigger inserts a new trigger rune.
// With no replacement trigger, ExecuteOnSelect invokes OnCommand for a non-folder
// item without submitting. Higher RecentRank breaks static ranking ties after pin
// priority. Zero means unranked.
type CompletionItem struct {
	// ID identifies the completion candidate across selection, ranking, and Reference reconciliation.
	ID string
	// Trigger specifies which trigger symbol ('@', '#', '$', '/') activates this candidate.
	Trigger TriggerKind
	// Category assigns the candidate to a CompletionCategory filter tab.
	Category string
	// Label is the primary display text rendered in the completion popup row.
	Label string
	// ShortToken supplies the compact token inserted inline when short references are enabled.
	ShortToken string
	// Subtitle supplies secondary trailing context such as a file directory or owner label.
	Subtitle string
	// Badge supplies an optional compact pill badge shown beside the row label.
	Badge string
	// Description supplies optional explanatory helper text for commands or entities.
	Description string
	// Icon optionally renders a leading SVG glyph on the completion row.
	Icon *ui.SVG
	// Keywords lists extra search terms matched by local fuzzy filtering.
	Keywords []string
	// Variants lists optional selectable sub-variants cycled inline with VariantCycleKey.
	Variants []string
	// DefaultVariant selects the initial variant from Variants when non-empty.
	DefaultVariant string
	// ArgHint supplies optional argument placeholder text for command candidates.
	ArgHint string
	// ReplaceTrigger replaces the active trigger rune with this rune upon selection instead of inserting a reference.
	ReplaceTrigger rune
	// ExecuteOnSelect invokes OnCommand immediately upon selecting a non-folder item when ReplaceTrigger is zero.
	ExecuteOnSelect bool
	// RecentRank breaks static ranking ties after Pinned priority (higher ranks earlier; zero means unranked).
	RecentRank int
	// Pinned promotes the item ahead of unpinned candidates during local ranking.
	Pinned bool
	// Meta attaches arbitrary host metadata copied onto the resulting Reference.
	Meta map[string]string
}

// Reference describes one reconciled structured reference present in a composer
// draft, linking a compact human-readable token back to its candidate ID,
// canonical unshortened FullToken, selected variant, metadata, and rune range.
type Reference struct {
	// ID matches the originating CompletionItem.ID.
	ID string
	// Trigger identifies the trigger kind ('@', '#', '$', '/', or attachment) that created this reference.
	Trigger TriggerKind
	// Category records the originating item's category ID.
	Category string
	// Token is the inline display token currently present in the draft text.
	Token string
	// FullToken is the canonical unshortened target token (such as a full workspace path).
	FullToken string
	// Label is the human-readable display label associated with this reference.
	Label string
	// Subtitle carries the originating item's subtitle for tooltips and dock display.
	Subtitle string
	// Variant records the selected inline variant, if any.
	Variant string
	// Meta carries host metadata copied from the originating CompletionItem.
	Meta map[string]string
	// RuneStart is the inclusive starting rune offset of Token in State.Text.
	RuneStart int
	// RuneEnd is the exclusive ending rune offset of Token in State.Text.
	RuneEnd int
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
	// Key sets the keyboard key used to cycle inline variants; zero defaults to ui.KeyTab.
	Key ui.Key
	// Mods sets required modifier keys accompanying Key.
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
// For popup matches Query replaces Items and supplies ranked candidates without
// local fuzzy scoring. Its query excludes the trigger symbol, recognized category
// prefix and entity variant suffix. Trigger, category and variant filters still apply.
// Instant selection with nil OnCommand does not fall back to OnSubmit.
type CompletionOptions struct {
	// Items supplies the static completion candidate slice filtered locally when Query is nil.
	Items func() []CompletionItem
	// Query dynamically supplies pre-ranked completion candidates for a trigger and parsed query string, replacing Items.
	Query func(TriggerKind, string) []CompletionItem
	// Categories supplies optional filter tabs for mention and entity completion popups.
	Categories func() []CompletionCategory
	// CategoryPrefixes replaces the default '#' category prefixes when non-empty.
	CategoryPrefixes map[string]string
	// MentionCategoryPrefixes replaces the default '@' prefixes f: (file) and d: (folder) when non-empty.
	MentionCategoryPrefixes map[string]string
	// ShowHidden includes dotfiles in static mention matches without a leading-dot query.
	// Provider results are displayed as supplied.
	ShowHidden bool
	// DisableFolderDrillDown makes plain Tab select a folder like Enter and
	// hides the inline open action. By default, Tab and the open action continue
	// browsing at @<folder>/ without a trailing space or a reference. Enter
	// selects the folder, inserts a trailing space, and records its reference.
	DisableFolderDrillDown bool
	// DisableShortRefs inserts full reference tokens (such as full workspace
	// paths) in editor text instead of compact leaf names. By default (false),
	// path-like '@' mentions and '$' skills show their shortest unambiguous name
	// inline while Reference.FullToken and Reference.Meta keep the full target.
	DisableShortRefs prop.Bool
	// Loading shows a loading indicator inside the completion popup while async results arrive.
	Loading prop.Bool
	// EmptyText overrides the default localized empty-state message when no completion candidates match.
	EmptyText prop.Text
	// MaxVisible caps the number of visible rows in the completion popup before scrolling; <= 0 uses the default.
	MaxVisible int
	// VariantCycleKey customizes the key chord that cycles inline variants on the highlighted row.
	VariantCycleKey VariantCycleKey
	// OnMentionQuery runs on the UI thread when an @ query opens or changes,
	// even without Items or Loading. It receives the parsed query (empty at
	// the root) or the explicit chooser's literal filter, and active=true.
	// Closing or disabling the query calls it with ("", false). The host may
	// update signals here and must discard obsolete asynchronous results.
	OnMentionQuery func(query string, active bool)
	// DisableMentionQuery disables OnMentionQuery and its extra activation
	// path. Items, Query and Loading retain their usual behavior.
	DisableMentionQuery prop.Bool
	// OnCommand is invoked when an ExecuteOnSelect item is chosen or a command executes without submitting.
	OnCommand func(item CompletionItem, args string)
	// OnSelect is invoked with the reconciled Reference whenever a completion candidate is inserted.
	OnSelect func(ref Reference)
}

// A cursor belongs to one result set. Arrow keys move the highlight
// without re-reading the provider or rebuilding the surrounding composer.
type completionCursor struct {
	active *ui.Signal[int]
	first  int
	rows   []ui.Element
	reveal func(int)
}

// Mounted matches are contiguous even with intervening group headings.
func (c *completionCursor) row(index int) ui.Element {
	i := index - c.first
	if i < 0 || i >= len(c.rows) {
		return ui.Element{}
	}
	return c.rows[i]
}

type completionSession struct {
	popupAvailable    func() bool // Checked by window-overlay actions after the host finishes its build.
	open              bool
	revision          uint64
	cursor            *completionCursor
	buildText         string
	trigger           composercore.ActiveTrigger
	effectiveCategory string
	categories        []CompletionCategory
	matches           []completionMatch
	groupHeaders      int
	hasVariantRows    bool
	fromRankCache     bool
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
	case TriggerVerbatim:
		return composercore.TriggerVerbatim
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
	case composercore.TriggerVerbatim:
		return TriggerVerbatim
	default:
		return ""
	}
}

// Publish only reconciled sessions from the frame watcher's apply step.
// Record the transition first because the callback may change host signals
// or retire the composer synchronously.
func (c *completionState) syncMentionQuery(session completionSession, notify func(string, bool)) {
	if notify == nil || !session.open || session.trigger.Kind != composercore.TriggerMention {
		if closeQuery := c.activeMention; closeQuery != nil {
			c.activeMention, c.mentionQuery = nil, ""
			closeQuery("", false)
		}
		return
	}
	query := session.trigger.Query
	if c.activeMention != nil && c.mentionQuery == query {
		return
	}
	c.activeMention, c.mentionQuery = notify, strings.Clone(query)
	notify(c.mentionQuery, true)
}

func completionConfigured(o resolvedOptions) bool {
	return len(o.compItems) > 0 || o.Completion.Query != nil || o.compLoading
}

func hasItemsForTrigger(o resolvedOptions, kind TriggerKind) bool {
	if o.Completion.Query != nil || o.compLoading || (kind == TriggerMention && o.Completion.OnMentionQuery != nil) {
		return true
	}
	for _, item := range o.compItems {
		if item.Trigger == "" || item.Trigger == kind {
			return true
		}
	}
	return false
}

func completionParser(o CompletionOptions) *composercore.Parser {
	var parser *composercore.Parser
	if len(o.CategoryPrefixes) != 0 || len(o.MentionCategoryPrefixes) != 0 {
		parser = composercore.NewParser(composercore.ParserConfig{
			CategoryPrefixes:        o.CategoryPrefixes,
			MentionCategoryPrefixes: o.MentionCategoryPrefixes,
		})
	}
	return parser
}

func resolveCompletionSession(state *State, o resolvedOptions, selStart, selEnd int, composing, editorFocused bool) completionSession {
	configured := completionConfigured(o) || o.Completion.OnMentionQuery != nil
	if state == nil || o.disabled || o.readOnly || (composing && !state.comp.completionOpen) || !editorFocused || !configured {
		if state != nil {
			// Do not replay a toolbar request made while mention queries were disabled.
			blockedMention := !configured && state.comp.chooserKind == TriggerMention && o.Completion.DisableMentionQuery != nil
			if state.comp.chooserKind != "" && (state.comp.completionWasOpen || o.disabled || o.readOnly || blockedMention) {
				state.resetCompletionPopup()
			}
			state.comp.completionOpen = false
			state.comp.completionWasOpen = false
		}
		return completionSession{}
	}
	if state.comp.chooserKind != "" && (state.Text != state.comp.chooserDraft || (state.comp.completionWasOpen && !state.comp.completionOpen)) {
		state.resetCompletionPopup()
		return completionSession{}
	}
	if selStart != selEnd && state.comp.chooserKind == "" {
		state.comp.completionOpen = false
		state.comp.completionWasOpen = false
		return completionSession{}
	}

	parser := completionParser(o.Completion)
	var trig composercore.ActiveTrigger
	var ok bool
	if state.comp.chooserKind != "" {
		kind := toCoreTriggerKind(state.comp.chooserKind)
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
			ByteStart: byteOffset, ByteEnd: byteOffset, ReplaceByteEnd: replaceEnd,
			RuneStart: runeOffset, RuneEnd: runeOffset, ReplaceRuneEnd: replaceRuneEnd,
		}
		ok = trig.Rune != 0
	} else {
		trig, ok = parser.ParseTriggerWithRefs(state.Text, selEnd, state.ed.refs)
	}
	if !ok {
		state.comp.completionOpen = false
		state.comp.completionWasOpen = false
		state.comp.completionDismissed = false
		state.comp.lastTrigger = triggerSignature{}
		state.comp.activeVariants = nil
		state.comp.activeCategory = ""
		state.comp.activeIndex = 0
		state.comp.activeItemKey = composercore.ItemKey{}
		state.comp.lastHoveredKey = composercore.ItemKey{}
		state.comp.scrollToActive = false
		return completionSession{}
	}

	return resolveTriggerSession(state, o, trig)
}

func resolveTriggerSession(state *State, o resolvedOptions, trig composercore.ActiveTrigger) completionSession {
	if trig.Explicit {
		// The chooser searches literal filter text independently of the draft.
		trig.RawQuery, trig.Query = state.comp.chooserQuery, state.comp.chooserQuery
	}
	pubKind := fromCoreTriggerKind(trig.Kind)
	if !hasItemsForTrigger(o, pubKind) {
		if trig.Explicit {
			state.resetCompletionPopup()
		}
		state.comp.completionOpen = false
		state.comp.completionWasOpen = false
		return completionSession{}
	}

	sig := triggerSignature{
		kind:      trig.Kind,
		runeStart: trig.RuneStart,
		rawQuery:  trig.RawQuery,
	}

	// Detect external dismissal from PopoverBase (e.g. clicking outside).
	if state.comp.completionWasOpen && !state.comp.completionOpen && sig == state.comp.lastTrigger {
		state.comp.completionDismissed = true
	}

	escaped := !trig.Explicit && state.comp.escapedTrigger == (triggerPosition{trig.ByteStart, trig.Rune})
	if escaped || (state.comp.completionDismissed && state.comp.lastTrigger == sig) {
		state.comp.completionOpen = false
		state.comp.completionWasOpen = false
		return completionSession{}
	}

	if sig != state.comp.lastTrigger {
		state.comp.activeRowManual = false
		prevKind := state.comp.lastTrigger.kind
		state.comp.lastTrigger = sig
		state.comp.completionDismissed = false
		state.comp.activeVariants = nil
		state.comp.lastHoveredKey = composercore.ItemKey{}
		state.comp.scrollToActive = true
		state.comp.completionScroll = ui.NewScrollState()
		if prevKind != trig.Kind {
			if !trig.Explicit {
				state.comp.activeCategory = ""
			}
			state.comp.activeIndex = 0
			state.comp.activeItemKey = composercore.ItemKey{}
		}
	}

	session := completionSession{open: true, revision: state.ed.draftRevision, buildText: state.Text, trigger: trig}
	session.matchItems(state, o, pubKind)
	if state.closed || state.ed.draftRevision != session.revision || state.Text != session.buildText || (trig.Explicit && state.comp.chooserKind != pubKind) {
		if state.comp.chooserKind == pubKind && state.comp.chooserDraft == session.buildText {
			state.resetCompletionPopup()
		}
		return completionSession{}
	}
	matches := session.matches
	oldIndex, oldKey := state.comp.activeIndex, state.comp.activeItemKey

	// Keep activeIndex valid and anchored to activeItemKey when still present.
	if len(matches) == 0 {
		state.comp.activeRowManual = false
		state.comp.activeIndex = 0
		state.comp.activeItemKey = composercore.ItemKey{}
	} else {
		found := -1
		if state.comp.returnFolder != "" && pubKind == TriggerMention {
			for i := range matches {
				item := matches[i].item
				if isFolderMention(trig.Kind, item) && pathcore.EqualPath(completionPath(item), state.comp.returnFolder, pathcore.StyleAuto) {
					found = i
					state.comp.activeRowManual = true
					break
				}
			}
		}
		if found < 0 && state.comp.activeItemKey != (composercore.ItemKey{}) {
			for i := range matches {
				if matches[i].rowKey == state.comp.activeItemKey {
					found = i
					break
				}
			}
		}
		if found >= 0 {
			state.comp.activeIndex = found
			state.comp.activeItemKey = matches[found].rowKey
		} else {
			state.comp.activeRowManual = false
			if state.comp.activeIndex < 0 || state.comp.activeIndex >= len(matches) {
				state.comp.activeIndex = 0
			}
			state.comp.activeItemKey = matches[state.comp.activeIndex].rowKey
		}
	}
	if oldIndex != state.comp.activeIndex || oldKey != state.comp.activeItemKey {
		state.comp.scrollToActive = true
	}
	session.cursor = &completionCursor{active: ui.NewSignal(state.comp.activeIndex)}
	state.comp.returnFolder = ""

	state.comp.completionOpen = true
	state.comp.completionWasOpen = true
	return session
}

// A provider may drop or reorder equal IDs before Composer sees its results.
// The displayed choice and insertion token distinguish those rows. Identical
// choices use their relative order within the returned slice.
type queryChoice struct {
	id, label, token, category string
	trigger                    TriggerKind
	occurrence                 int
}

type queryCatalog struct {
	rows    map[queryChoice]composercore.ItemKey
	last    composercore.ItemOccurrences
	showing bool
}

// keys reconciles the current provider results with the previous snapshot.
// A unique host ID keeps its key across edits. Once it has peers, its slots
// are distinct until their rows and remembered variants both leave the catalog.
func (q *queryCatalog) keys(items []CompletionItem, variants, cycled map[composercore.ItemKey]string) []composercore.ItemKey {
	if len(items) == 0 && !q.showing {
		return nil
	}
	q.showing = len(items) > 0
	counts := make(map[string]int, len(items))
	for _, item := range items {
		counts[item.ID]++
	}
	if q.last == nil {
		q.last = make(composercore.ItemOccurrences)
	}
	next := make(map[queryChoice]composercore.ItemKey, len(items))
	seen := make(map[queryChoice]int)
	usedVariants := make(map[composercore.ItemKey]bool)
	keys := make([]composercore.ItemKey, len(items))
	for i, item := range items {
		row := queryChoice{id: item.ID, label: item.Label, token: item.ShortToken, category: item.Category, trigger: item.Trigger}
		if counts[item.ID] > 1 {
			n := seen[row]
			seen[row] = n + 1
			row.occurrence = n
		}
		key, found := q.rows[row]
		if !found {
			if item.ID != "" && counts[item.ID] == 1 && q.last[item.ID] == 1 {
				key = composercore.ItemKey{ID: item.ID, Occurrence: 1}
			} else {
				key = q.last.Next(item.ID)
			}
		}
		next[row], keys[i] = key, key
		if variants[key] != "" || cycled[key] != "" {
			usedVariants[key] = true
		}
	}
	for key := range cycled {
		if !usedVariants[key] {
			delete(cycled, key)
		}
	}
	for row, key := range q.rows {
		if variants[key] != "" && !usedVariants[key] {
			next[row] = key
			counts[key.ID]++
		}
	}
	for id := range q.last {
		if counts[id] == 0 {
			delete(q.last, id)
		}
	}
	if len(next) == 0 {
		*q = queryCatalog{}
	} else {
		q.rows = next
	}
	return keys
}

func normalizeCommandName(s string) string {
	return strings.TrimPrefix(strings.TrimSpace(s), "/")
}

func commandItemName(item *CompletionItem) string {
	if name := normalizeCommandName(item.ShortToken); name != "" {
		return name
	}
	if name := normalizeCommandName(item.Label); name != "" {
		return name
	}
	return normalizeCommandName(item.ID)
}

// matchCommandItem returns the selection or the first matching catalog item.
// A command-scoped query may leave its items' trigger unspecified.
func matchCommandItem(selected *CompletionItem, items []CompletionItem, allowUnscoped bool, matches func(string) bool) *CompletionItem {
	if selected != nil && matches(commandItemName(selected)) {
		return selected
	}
	for i := range items {
		item := &items[i]
		if item.Trigger != TriggerCommand && !(allowUnscoped && item.Trigger == "") {
			continue
		}
		if matches(commandItemName(item)) {
			return item
		}
	}
	return nil
}

func commandHighlightLookup(items []CompletionItem, selected *CompletionItem) func(string) bool {
	if len(items) == 0 && selected == nil {
		return nil
	}
	return func(command string) bool {
		return matchCommandItem(selected, items, false, func(name string) bool {
			// A catalog name can itself be slash-prefixed for highlighting.
			return strings.EqualFold(normalizeCommandName(name), command)
		}) != nil
	}
}

func renderLeadingCommandHint(hint commandHintSnap, tok theme.Tokens) {
	ui.Row().
		Key("command-hint").
		Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(6), style.Padding(3, 8),
			style.Radius(tok.Radius.Control), style.Background(neutralFace(tok, tok.Surface.Hover))).
		Children(func() {
			ui.Icon(icons.Terminal()).Style(style.Width(12), style.Height(12), style.TextColor(hint.cmdInk), style.NoShrink(true)).AccessHidden(true)
			ui.Text(hint.token).Style(style.FontSize(tok.Typography.Caption), style.FontWeight(600), style.TextColor(hint.cmdInk), style.SingleLine(true), style.NoShrink(true))
			if hint.argHint != "" {
				ui.Text(hint.argHint).Style(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Primary), style.SingleLine(true), style.NoShrink(true))
			}
			if hint.description != "" {
				ui.Text("· "+hint.description).Style(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted), style.SingleLine(true), style.Shrink(1))
			}
		})
}
