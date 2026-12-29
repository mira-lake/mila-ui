package composer

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
)

func (session completionSession) moveRow(k ui.TextKey, state *State) bool {
	if k.Mods != 0 || k.Key != ui.KeyDown && k.Key != ui.KeyUp || !session.open || !state.comp.completionOpen ||
		state.Text != session.buildText || state.ed.draftRevision != session.revision ||
		session.trigger.CategoryFilter == "" && state.comp.activeCategory != session.effectiveCategory {
		return false
	}
	if len(session.matches) == 0 {
		return true
	}
	delta := 1
	if k.Key == ui.KeyUp {
		delta = -1
	}
	i := pathcore.StepSelectableIndex(len(session.matches), state.comp.activeIndex, delta, nil)
	state.comp.activeIndex = i
	state.comp.activeItemKey = session.matches[i].rowKey
	state.comp.activeRowManual = true
	state.comp.lastHoveredKey = composercore.ItemKey{}
	cursor := session.cursor
	cursor.active.Set(i)
	if cursor.reveal != nil {
		cursor.reveal(i)
	} else if row := cursor.row(i); row.Valid() {
		row.ScrollIntoView(ui.ScrollIntoViewOptions{})
	} else {
		state.comp.scrollToActive = true
	}
	return true
}

func (session completionSession) caretAtTrigger(state *State) bool {
	if session.trigger.Explicit {
		return true
	}
	start, end := state.TextSelection()
	return start == end && end == session.trigger.RuneEnd
}

func handleCompletionKey(k ui.TextKey, state *State, o resolvedOptions, session completionSession, pending *folderEdit) bool {
	if o.disabled || o.readOnly || state.closed || session.revision != state.ed.draftRevision || k.Key == ui.KeyLeft || k.Key == ui.KeyRight || !session.open {
		return false
	}

	liveText := liveCanonicalKeyText(k, state)
	if !state.comp.completionOpen {
		return pendingMentionEnter(k, state, o, liveText)
	}
	categoryChanged := session.trigger.CategoryFilter == "" && session.effectiveCategory != state.comp.activeCategory
	prefixRemoved := session.trigger.CategoryFilter != "" && state.ed.keyTextPending && liveText != session.buildText
	if state.Text == liveText && (categoryChanged || prefixRemoved) {
		revision := session.revision
		o.compCategories = readCompletionCategories(o.Completion)
		start, end := state.TextSelection()
		session = resolveCompletionSession(state, o, start, end, false, true)
		if state.closed || state.ed.draftRevision != revision || state.Text != liveText {
			return true
		}
		if !session.open {
			return false
		}
	}
	if liveText != session.buildText || state.Text != session.buildText || !composercore.ValidateTrigger(liveText, session.trigger) {
		state.comp.completionOpen = false
		state.comp.completionWasOpen = false
		return pendingMentionEnter(k, state, o, liveText)
	}
	if !session.caretAtTrigger(state) {
		state.comp.completionOpen = false
		state.comp.completionWasOpen = false
		return false
	}

	trig := session.trigger
	if trig.Kind == composercore.TriggerMention && !trig.Explicit && !o.Completion.DisableFolderDrillDown && k.Mods == 0 {
		switch k.Key {
		case ui.KeyBackspace:
			if trig.ByteEnd == trig.ReplaceByteEnd {
				style := pathcore.DetectStyle(trig.Query)
				if parent, exited, ok := pathcore.StepUpSegment(trig.Query, style, true); ok {
					categoryPrefix := trig.RawQuery[:len(trig.RawQuery)-len(trig.Query)]
					replaceMentionPath(state, trig, liveText, categoryPrefix+parent, func(string) {
						commitCanonicalKeyText(k, state, o)
					}, o.OnTextChange)
					state.comp.returnFolder = exited
					return true
				}
			}
		case ui.KeyTab:
			if m, ok := session.activeFolder(state); ok {
				*pending = folderEdit{owner: state, revision: session.revision, before: session.buildText, trigger: trig, match: m}
				return true
			}
		}
	}

	return navigateCompletion(k, state, o, session, liveText, func(_ string) {
		commitCanonicalKeyText(k, state, o)
	})
}

// Navigation can retire the rendered list before the next query is published.
func pendingMentionEnter(k ui.TextKey, state *State, o resolvedOptions, text string) bool {
	if k.Key != ui.KeyEnter || k.Mods != 0 || !o.compLoading || state.comp.activeMention == nil {
		return false
	}
	start, end := state.TextSelection()
	trig, ok := completionParser(o.Completion).ParseTriggerWithRefs(text, end, state.ed.refs)
	return start == end && ok && trig.Kind == composercore.TriggerMention
}

type folderEdit struct {
	owner    *State
	revision uint64
	before   string
	trigger  composercore.ActiveTrigger
	match    completionMatch
}

func (session completionSession) activeFolder(state *State) (completionMatch, bool) {
	if i := state.comp.activeIndex; i >= 0 && i < len(session.matches) && isFolderMention(session.trigger.Kind, session.matches[i].item) {
		return session.matches[i], true
	}
	return completionMatch{}, false
}

// Capture the rendered trigger before native text input moves the caret.
func (session completionSession) folderEditForTyping(state *State, disabled bool) folderEdit {
	trig := session.trigger
	if !session.open || !state.comp.completionOpen || state.Text != session.buildText ||
		trig.Kind != composercore.TriggerMention || trig.Explicit || disabled ||
		trig.ByteEnd != trig.ReplaceByteEnd || !session.caretAtTrigger(state) ||
		(trig.Query == "" && !state.comp.activeRowManual) {
		return folderEdit{}
	}
	if m, ok := session.activeFolder(state); ok {
		return folderEdit{owner: state, revision: session.revision, before: session.buildText, trigger: trig, match: m}
	}
	return folderEdit{}
}

func (edit folderEdit) drillOnChange(editor *ui.TextAreaElement, state *State, o resolvedOptions) {
	trig := edit.trigger
	if edit.owner != state || edit.revision != state.ed.draftRevision || state.Text != edit.before || o.Completion.DisableFolderDrillDown || !composercore.ValidateTrigger(state.Text, trig) {
		return
	}
	start, end := editor.TextSelection()
	if start != end {
		return
	}
	next, _, caret := state.ed.pillProj.DecodeDisplayEdit(state.ed.editorText, start, end)
	insertAt := trig.ReplaceByteEnd
	if caret != utf8.RuneCountInString(state.Text[:insertAt])+1 {
		return
	}
	style := pathcore.DetectStyle(trig.Query)
	if pathcore.DetectStyle(completionPath(edit.match.item)) == pathcore.StyleWindows {
		style = pathcore.StyleWindows
	}
	ch, ok := pathcore.DetectInsertedDrillChar(state.Text, next, insertAt+1, style, true)
	if !ok || (ch != '>' && composercore.IsDrivePrefix(trig.RawQuery)) {
		return
	}
	if insertAt < len(state.Text) {
		suffix, _ := utf8.DecodeRuneInString(state.Text[insertAt:])
		if !unicode.IsSpace(suffix) {
			return
		}
	}
	applyFolderDrillDown(state, trig, edit.match, state.Text, nil, o.OnTextChange)
	syncDisplayProjection(state, o)
}

func (edit folderEdit) applyTab(editor *ui.TextAreaElement, state *State, o resolvedOptions) {
	if edit.owner != state || edit.revision != state.ed.draftRevision || edit.before != state.Text || o.Completion.DisableFolderDrillDown ||
		o.disabled || o.readOnly || !editor.Focused() || editor.Composing() || !composercore.ValidateTrigger(state.Text, edit.trigger) {
		return
	}
	if !edit.trigger.Explicit {
		start, end := state.TextSelection()
		if start != end || end != edit.trigger.RuneEnd {
			return
		}
	}
	// Drain edits that arrived after Tab before replacing the trigger.

	if state.ed.editorText != state.ed.lastEditorText {
		return
	}
	beforeRunes := utf8.RuneCountInString(state.ed.editorText)
	applyFolderDrillDown(state, edit.trigger, edit.match, edit.before, nil, o.OnTextChange)
	next := syncDisplayProjection(state, o).Display
	// Tab is an explicit edit with its own undo step.
	editor.ReplaceText(0, beforeRunes, next)
}

func (session *completionSession) navigateChooser(k ui.TextKey, state *State, o resolvedOptions) bool {
	if !state.comp.completionOpen || state.comp.chooserKind != fromCoreTriggerKind(session.trigger.Kind) || state.Text != session.buildText {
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
	if query != session.trigger.RawQuery || state.comp.activeCategory != session.effectiveCategory {
		// TextKey includes edits the filter binding and the rendered rows
		// have not seen yet. Reuse these results for later keys in the batch.
		state.comp.chooserQuery = query
		*session = resolveTriggerSession(state, o, session.trigger)
	}
	if !session.open {
		return false
	}
	handled := navigateCompletion(k, state, o, *session, state.Text, nil)
	if handled && state.comp.chooserKind != "" && state.comp.chooserQuery != query {
		// Folder navigation changes the filter itself.
		k.SetText(state.comp.chooserQuery)
	}
	return handled
}

// navigateCompletion shares category, row and variant navigation between the
// draft editor and the explicit chooser. Only the editor can replace draft text
// through the live text key.
func navigateCompletion(k ui.TextKey, state *State, o resolvedOptions, session completionSession, liveText string, setDraft func(string)) bool {
	// Never intercept Left/Right caret movement so native editing stays smooth.
	if k.Key == ui.KeyLeft || k.Key == ui.KeyRight {
		return false
	}

	if k.Key == ui.KeyEscape && k.Mods == 0 {
		if session.trigger.Explicit {
			state.resetCompletionPopup()
			return true
		}
		state.comp.completionDismissed = true
		state.comp.dismissedTrigger = session.sig
		state.comp.completionOpen = false
		state.comp.completionWasOpen = false
		return true
	}

	if session.moveRow(k, state) {
		return true
	}

	var m completionMatch
	if len(session.matches) > 0 {
		idx := min(max(0, state.comp.activeIndex), len(session.matches)-1)
		m = session.matches[idx]
	}
	folder := isFolderMention(session.trigger.Kind, m.item)
	plainTab := k.Key == ui.KeyTab && k.Mods == 0
	cycleKey := o.Completion.VariantCycleKey.matches(k)
	if !folder && len(m.item.Variants) > 1 && cycleKey {
		next := nextVariant(m.item.Variants, m.variant(state))
		if state.comp.activeVariants == nil {
			state.comp.activeVariants = make(map[composercore.ItemKey]string)
		}
		state.comp.activeVariants[m.rowKey] = next
		return true
	}

	if k.Key == ui.KeyTab && len(session.categories) > 0 && (k.Mods == ui.Ctrl || k.Mods == ui.Ctrl|ui.Shift) {
		delta := 1
		if k.Mods&ui.Shift != 0 {
			delta = -1
		}
		cycleCompletionCategory(state, session, delta, setDraft, o.OnTextChange)
		return true
	}

	if len(session.matches) == 0 {
		// Enter selects a suggestion. While an on-demand lookup is pending,
		// it must not submit the unfinished mention as a message.
		pendingMention := o.compLoading && state.comp.activeMention != nil && session.trigger.Kind == composercore.TriggerMention
		return (session.trigger.Explicit || pendingMention) && k.Key == ui.KeyEnter && k.Mods == 0
	}
	if plainTab && folder && !o.Completion.DisableFolderDrillDown {
		applyFolderDrillDown(state, session.trigger, m, liveText, setDraft, o.OnTextChange)
		return true
	}
	if (k.Key == ui.KeyEnter && k.Mods == 0) || (plainTab && (folder || cycleKey)) {
		if session.cursor.rows != nil && session.cursor.row(state.comp.activeIndex).Shown().Empty() {
			return true
		}
		applyCompletionSelection(state, o, session.trigger, m, m.variant(state), liveText, setDraft)
		return true
	}

	return false
}

func cycleCompletionCategory(state *State, session completionSession, delta int, setText func(string), onTextChange func(string)) {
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
	selectCompletionCategory(state, session, nextID, setText, onTextChange)
}

func selectCompletionCategory(state *State, session completionSession, catID string, setText func(string), onTextChange func(string)) {
	// If a shorthand prefix like "#s:" or "@d:" is present in the text and the user
	// switches to a different category tab, strip the shorthand prefix cleanly.
	if session.trigger.CategoryFilter != "" && !strings.EqualFold(session.trigger.CategoryFilter, catID) {
		stripCategoryPrefix(state, session, setText, onTextChange)
	}
	state.comp.activeCategory = catID
	state.comp.activeIndex = 0
	state.comp.activeItemKey = composercore.ItemKey{}
	state.comp.scrollToActive = true
}

func stripCategoryPrefix(state *State, session completionSession, setText func(string), onTextChange func(string)) {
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
	state.ed.refs = composercore.ReconcileRefsAfterEdit(text, state.Text, caret, state.ed.refs)
	state.ed.lastText = state.Text
	state.setPendingCaret(caret)
	if setText != nil {
		setText(state.Text)
	}
	notifyTextChange(text, state, onTextChange)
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
	onTextChange func(string),
) {
	if !composercore.ValidateTrigger(currentText, trig) {
		return
	}
	if trig.Explicit {
		if state.comp.chooserKind == TriggerMention && currentText == state.comp.chooserDraft {
			state.comp.chooserQuery = folderDrillPath(m.item)
			state.comp.activeCategory = ""
		}
		return
	}
	replaceMentionPath(state, trig, currentText, folderDrillPath(m.item), setText, onTextChange)
	state.comp.activeCategory = ""
}

func replaceMentionPath(state *State, trig composercore.ActiveTrigger, currentText, path string, setText func(string), onTextChange func(string)) {
	replaceEnd := max(trig.ByteEnd, trig.ReplaceByteEnd)
	prefix := string(trig.Rune) + path
	nextText := currentText[:trig.ByteStart] + prefix + currentText[replaceEnd:]
	newCaret := trig.RuneStart + utf8.RuneCountInString(prefix)

	prevText := state.Text
	state.Text = nextText
	state.ed.lastText = nextText
	state.ed.refs = composercore.ValidateRefs(nextText,
		shiftRefsForCompletion(state.ed.refs, trig.ByteStart, replaceEnd, len(nextText)-len(currentText)))
	if setText != nil {
		setText(nextText)
	}
	state.setPendingSelection(newCaret, newCaret)
	state.comp.completionOpen = true
	state.comp.completionWasOpen = true
	state.comp.completionDismissed = false
	state.comp.activeIndex = 0
	state.comp.activeItemKey = composercore.ItemKey{}
	state.comp.activeRowManual = false
	state.comp.scrollToActive = true
	notifyTextChange(prevText, state, onTextChange)
}

func notifyCompletionEdit(prev string, state *State, o resolvedOptions) bool {
	text, rev, changes := state.Text, state.ed.draftRevision, state.changes
	notifyTextChange(prev, state, o.OnTextChange)
	return !state.closed && state.ed.draftRevision == rev && state.changes == changes && state.Text == text
}

func applyCompletionSelection(
	state *State,
	o resolvedOptions,
	trig composercore.ActiveTrigger,
	m completionMatch,
	chosenVariant string,
	currentText string,
	setText func(string),
) {
	if state == nil || state.closed || o.readOnly || o.disabled || currentText != state.Text || !composercore.ValidateTrigger(currentText, trig) {
		if state != nil {
			state.comp.completionOpen = false
			state.comp.completionWasOpen = false
		}
		return
	}
	if trig.Explicit && (state.comp.chooserKind == "" || currentText != state.comp.chooserDraft) {
		return
	}

	candidate := toCoreCandidate(m.item)
	folder := isFolderMention(trig.Kind, m.item)
	chosenVariant = strings.TrimSpace(chosenVariant)
	if folder {
		candidate.ShortToken = folderDrillPath(m.item)
		candidate.ReplaceTrigger = 0
		chosenVariant = ""
	}
	if chosenVariant != "" && len(m.item.Variants) > 0 {
		if state.comp.lastVariants == nil {
			state.comp.lastVariants = make(map[composercore.ItemKey]string)
		}
		state.comp.lastVariants[m.rowKey] = chosenVariant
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
		prevText := state.Text
		newCaret := utf8.RuneCountInString(currentText[:byteStart])
		state.Text = newText
		state.ed.lastText = newText
		state.ed.refs = composercore.ReconcileRefsAfterEdit(currentText, newText, newCaret, state.ed.refs)
		state.ed.selectedCommand = nil
		state.resetCompletionPopup()
		state.setPendingCaret(newCaret)
		if setText != nil {
			setText(newText)
		}
		if !notifyCompletionEdit(prevText, state, o) {
			return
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
	nextRefs := shiftRefsForCompletion(state.ed.refs, trig.ByteStart, replaceEnd, len(newText)-len(currentText))
	insertedIdx := -1
	if ref.Token != "" {
		nextRefs = append(nextRefs, ref)
	}

	validated := composercore.ValidateRefs(newText, nextRefs)
	if !o.disableShortRefs && len(validated) > 0 {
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

	prevText, prevRefs := state.Text, state.ed.refs
	state.Text = newText
	state.ed.lastText = newText
	state.ed.refs = validated
	if setText == nil && insertedIdx >= 0 {
		state.recordMaterialEdit(prevText, state.ed.pillProj.Display, prevRefs)
	}
	if (m.item.Trigger == TriggerCommand || trig.Kind == composercore.TriggerCommand) && m.item.ReplaceTrigger == 0 {
		itemCopy := m.item
		itemCopy.Meta = composercore.CloneMeta(m.item.Meta)
		state.ed.selectedCommand = &itemCopy
	}
	state.resetCompletionPopup()
	state.setPendingCaret(newCaret)
	if setText != nil {
		setText(newText)
	}
	if !notifyCompletionEdit(prevText, state, o) {
		return
	}

	if ref.Token != "" && o.Completion.OnSelect != nil {
		selectedRef := ref
		if insertedIdx >= 0 && insertedIdx < len(validated) {
			selectedRef = validated[insertedIdx]
		}
		o.Completion.OnSelect(toPublicReference(selectedRef))
	}
}
