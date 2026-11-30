package composer

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
)

func handleCompletionKey(k ui.TextKey, state *State, o Options, session completionSession) bool {
	if !session.open {
		return false
	}

	liveText := liveCanonicalKeyText(k, state)
	if liveText != session.buildText || state.Text != session.buildText || !composercore.ValidateTrigger(liveText, session.trigger) {
		state.completionOpen = false
		state.completionWasOpen = false
		return false
	}

	return navigateCompletion(k, state, o, session, liveText, func(_ string) {
		commitCanonicalKeyText(k, state, o)
	})
}

func (session *completionSession) navigateChooser(k ui.TextKey, state *State, o Options) bool {
	if !state.completionOpen || state.chooserKind != fromCoreTriggerKind(session.trigger.Kind) || state.Text != session.buildText {
		return false
	}
	switch k.Key {
	case ui.KeyLeft, ui.KeyRight:
		return false
	case ui.KeyDown, ui.KeyUp, ui.KeyTab, ui.KeyEnter:
	default:
		if !o.Completion.VariantCycleKey.matches(k) {
			return false
		}
	}
	query := k.Text()
	if query != session.trigger.RawQuery || state.activeCategory != session.effectiveCategory {
		// TextKey includes edits the filter binding and the rendered rows
		// have not seen yet. Reuse these results for later keys in the batch.
		state.chooserQuery = query
		*session = resolveTriggerSession(state, o.Completion, session.trigger)
	}
	if !session.open {
		return false
	}
	handled := navigateCompletion(k, state, o, *session, state.Text, nil)
	if handled && state.chooserKind != "" && state.chooserQuery != query {
		// Folder navigation changes the filter itself.
		k.SetText(state.chooserQuery)
	}
	return handled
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
		stripCategoryPrefix(state, session, setText)
	}
	state.activeCategory = catID
	state.activeIndex = 0
	state.activeItemKey = composercore.ItemKey{}
	state.scrollToActive = true
}

func stripCategoryPrefix(state *State, session completionSession, setText func(string)) {
	text, trig := state.Text, session.trigger
	prefix, query, ok := strings.Cut(trig.RawQuery, ":")
	if trig.Explicit || !ok || text != session.buildText || !utf8.ValidString(text) || !composercore.ValidateTrigger(text, trig) {
		return
	}
	// ValidateTrigger matched the complete rune and raw query at ByteStart.
	// The shorthand ends just after its ASCII colon.
	start := trig.ByteStart + utf8.RuneLen(trig.Rune)
	end := start + len(prefix) + 1
	state.Text = text[:start] + text[end:]
	caret := trig.RuneStart + 1 + utf8.RuneCountInString(query)
	state.refs = composercore.ReconcileRefsAfterEdit(text, state.Text, caret, state.refs)
	state.lastText = state.Text
	state.setPendingCaret(caret)
	if setText != nil {
		setText(state.Text)
	}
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

	candidate := toCoreCandidate(m.item)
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
	insertedIdx := -1
	if ref.Token != "" {
		nextRefs = append(nextRefs, ref)
	}

	validated := composercore.ValidateRefs(newText, nextRefs)
	if !o.Completion.DisableShortRefs && len(validated) > 0 {
		if rewritten, rewrittenRefs, cStart, _, changed := composercore.RewriteRefTokens(
			newText, validated, true, newCaret, newCaret,
		); changed {
			newText = rewritten
			validated = rewrittenRefs
			newCaret = cStart
		}
	}
	if ref.Token != "" {
		for i, candidateRef := range validated {
			if candidateRef.ID == ref.ID && candidateRef.Trigger == ref.Trigger &&
				composercore.CanonicalFullToken(candidateRef) == composercore.CanonicalFullToken(ref) &&
				candidateRef.RuneEnd <= newCaret {
				insertedIdx = i
			}
		}
	}

	state.Text = newText
	state.lastText = newText
	state.refs = validated
	if (m.item.Trigger == TriggerCommand || trig.Kind == composercore.TriggerCommand) && m.item.ReplaceTrigger == 0 {
		itemCopy := m.item
		itemCopy.Meta = composercore.CloneMeta(m.item.Meta)
		state.selectedCommand = &itemCopy
	}
	state.resetCompletionPopup()
	state.setPendingCaret(newCaret)
	if setText != nil {
		setText(newText)
	}

	if ref.Token != "" && o.Completion.OnSelect != nil {
		selectedRef := ref
		if insertedIdx >= 0 && insertedIdx < len(validated) {
			selectedRef = validated[insertedIdx]
		}
		o.Completion.OnSelect(toPublicReference(selectedRef))
	}
}
