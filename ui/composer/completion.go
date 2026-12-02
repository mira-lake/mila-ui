package composer

import (
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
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
// ArgHint describes command arguments. ReplaceTrigger inserts a new trigger rune.
// With no replacement trigger, ExecuteOnSelect invokes OnCommand for a non-folder
// item without submitting. Higher RecentRank breaks static ranking ties after pin
// priority. Zero means unranked.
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
// canonical unshortened FullToken, selected variant, metadata, and rune range.
type Reference struct {
	ID        string
	Trigger   TriggerKind
	Category  string
	Token     string
	FullToken string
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
// For popup matches Query replaces Items and supplies ranked candidates without
// local fuzzy scoring. Its query excludes the trigger symbol, recognized category
// prefix and entity variant suffix. Trigger, category and variant filters still apply.
// Instant selection with nil OnCommand does not fall back to OnSubmit.
type CompletionOptions struct {
	Items      []CompletionItem
	Query      func(TriggerKind, string) []CompletionItem
	Categories []CompletionCategory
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
	DisableShortRefs bool
	Loading          bool
	EmptyText        string
	MaxVisible       int
	VariantCycleKey  VariantCycleKey
	OnCommand        func(item CompletionItem, args string)
	OnSelect         func(ref Reference)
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

func resolveCompletionSession(state *State, o Options, selStart, selEnd int, composing, editorFocused bool) completionSession {
	configured := completionConfigured(o.Completion)
	if state != nil && state.rankCache.sourceValid &&
		(!configured || o.Completion.Query != nil || (len(o.Completion.Items) == 0 && len(state.rankCache.sourceItems) > 0)) {
		state.rankCache.clear()
	}
	if state == nil || o.Disabled || o.ReadOnly || (composing && !state.completionOpen) || !editorFocused || !configured {
		if state != nil {
			if state.chooserKind != "" && (state.completionWasOpen || o.Disabled || o.ReadOnly) {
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

	var parser *composercore.Parser
	if len(o.Completion.CategoryPrefixes) != 0 || len(o.Completion.MentionCategoryPrefixes) != 0 {
		parser = composercore.NewParser(composercore.ParserConfig{
			CategoryPrefixes:        o.Completion.CategoryPrefixes,
			MentionCategoryPrefixes: o.Completion.MentionCategoryPrefixes,
		})
	}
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

	return resolveTriggerSession(state, o.Completion, trig)
}

func resolveTriggerSession(state *State, opts CompletionOptions, trig composercore.ActiveTrigger) completionSession {
	if trig.Explicit {
		// The chooser searches literal filter text independently of the draft.
		trig.RawQuery, trig.Query = state.chooserQuery, state.chooserQuery
	}
	pubKind := fromCoreTriggerKind(trig.Kind)
	if !hasItemsForTrigger(opts, pubKind) {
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
		state.activeRowManual = false
		prevKind := state.lastTrigger.kind
		state.lastTrigger = sig
		state.completionDismissed = false
		state.dismissedTrigger = triggerSignature{}
		state.activeVariants = nil
		state.lastHoveredKey = composercore.ItemKey{}
		state.scrollToActive = true
		state.completionScroll = ui.ScrollState{}
		if prevKind != trig.Kind {
			if !trig.Explicit {
				state.activeCategory = ""
			}
			state.activeIndex = 0
			state.activeItemKey = composercore.ItemKey{}
		}
	}

	session := completionSession{open: true, buildText: state.Text, trigger: trig, sig: sig}
	session.matchItems(state, opts, pubKind)
	if trig.Explicit && (state.chooserKind != pubKind || state.Text != session.buildText) {
		if state.chooserKind == pubKind && state.chooserDraft == session.buildText {
			state.resetCompletionPopup()
		}
		return completionSession{}
	}
	matches := session.matches

	// Keep activeIndex valid and anchored to activeItemKey when still present.
	if len(matches) == 0 {
		state.activeRowManual = false
		state.activeIndex = 0
		state.activeItemKey = composercore.ItemKey{}
	} else {
		found := -1
		if state.returnFolder != "" && pubKind == TriggerMention {
			for i := range matches {
				item := matches[i].item
				if isFolderMention(trig.Kind, item) && pathcore.EqualPath(completionPath(item), state.returnFolder, pathcore.StyleAuto) {
					found = i
					state.activeRowManual = true
					break
				}
			}
		}
		if found < 0 && state.activeItemKey != (composercore.ItemKey{}) {
			for i := range matches {
				if matches[i].rowKey == state.activeItemKey {
					found = i
					break
				}
			}
		}
		if found >= 0 {
			state.activeIndex = found
			state.activeItemKey = matches[found].rowKey
		} else {
			state.activeRowManual = false
			if state.activeIndex < 0 || state.activeIndex >= len(matches) {
				state.activeIndex = 0
			}
			state.activeItemKey = matches[state.activeIndex].rowKey
		}
	}
	state.returnFolder = ""

	state.completionOpen = true
	state.completionWasOpen = true
	return session
}
