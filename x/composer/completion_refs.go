package composer

import (
	"sort"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func toPublicReference(ref composercore.TrackedRef) Reference {
	return Reference{
		ID:        ref.ID,
		Trigger:   fromCoreTriggerKind(ref.Trigger),
		Category:  ref.Category,
		Token:     ref.Token,
		FullToken: ref.FullToken,
		Label:     ref.Label,
		Subtitle:  ref.Subtitle,
		Variant:   ref.Variant,
		Meta:      composercore.CloneMeta(ref.Meta),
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
			FullToken: r.FullToken,
			Label:     r.Label,
			Subtitle:  r.Subtitle,
			Variant:   strings.TrimSpace(r.Variant),
			Meta:      r.Meta,
			RuneStart: r.RuneStart,
			RuneEnd:   r.RuneEnd,
		})
	}
	return composercore.ValidateRefs(text, tracked)
}

func buildHighlightRangesFromProjection(
	proj composercore.PillProjection,
	palette composerPalette,
) []ui.TextRange {
	if len(proj.Spans) == 0 {
		return nil
	}
	ranges := make([]ui.TextRange, 0, len(proj.Spans))
	for _, sp := range proj.Spans {
		if sp.TokenDisplayRuneEnd <= sp.TokenDisplayRuneStart {
			continue
		}
		col, weight := semanticSpanStyle(sp.Kind, sp.Category, palette)
		ranges = append(ranges, ui.TextRange{
			Start:  sp.TokenDisplayRuneStart,
			End:    sp.TokenDisplayRuneEnd,
			Color:  col,
			Weight: s.Weight(weight),
		})
	}
	return ranges
}

func semanticSpanStyle(kind composercore.TriggerKind, category string, palette composerPalette) (s.Color, int) {
	return referenceTone(kind, category, palette).Text, semanticSpanWeight(kind)
}

func semanticSpanWeight(kind composercore.TriggerKind) int {
	weight := 500
	if kind == composercore.TriggerCommand {
		weight = 600
	}
	return weight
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
				Text:           palette.pasteAccent,
				Mark:           palette.model.Mark,
				Surface:        palette.model.Surface,
				SurfaceHover:   palette.model.SurfaceHover,
				SurfacePressed: palette.model.SurfacePressed,
				Border:         palette.model.Border,
			}
		}
		return palette.attachment
	case composercore.TriggerVerbatim:
		return palette.verbatim
	default:
		return palette.mention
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

func effectiveEditorSelection(state *State, selStart, selEnd int) (int, int) {
	if state != nil && state.ed.hasPendingSel {
		return min(state.ed.pendingSelStart, state.ed.pendingSelEnd), max(state.ed.pendingSelStart, state.ed.pendingSelEnd)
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
	o resolvedOptions,
	selStart, selEnd int,
) bool {
	if state == nil || o.disabled || o.readOnly || k.Mods != 0 {
		return false
	}
	if k.Key != ui.KeyBackspace && k.Key != ui.KeyDelete {
		return false
	}
	if len(state.ed.refs) == 0 {
		return false
	}
	liveText := liveCanonicalKeyText(k, state)
	if liveText != state.Text {
		return false
	}
	refs := state.ed.refs
	if state.ed.lastText != liveText {
		refs = composercore.ValidateRefs(liveText, refs)
		state.ed.refs = refs
	}

	effStart, effEnd := effectiveEditorSelection(state, selStart, selEnd)
	if effStart < effEnd {
		idx := selectedTrackedRefIndex(refs, effStart, effEnd)
		if idx < 0 {
			return false
		}
		prevText := state.Text
		before := refs
		removeTrackedReferenceAt(state, idx)
		shrinkShortRefsIfNeeded(state, o.Options, state.ed.pendingSelStart, state.ed.pendingSelEnd)
		if dropped := collectDroppedAttachmentRefs(before, state.ed.refs); len(dropped) > 0 {
			revision, text, changes := state.ed.draftRevision, state.Text, state.changes
			removeBackingAttachmentsForDroppedAnchors(state, files, o.Attachments.OnAttachmentsChange, dropped)
			if state.closed || changes != state.changes || state.ed.draftRevision != revision || state.Text != text {
				return true
			}
		}
		state.dismissDraftPreview()
		commitCanonicalKeyText(k, state, o)
		notifyTextChange(prevText, state, o.OnTextChange)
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
	if state == nil || idx < 0 || idx >= len(state.ed.refs) {
		return
	}
	target := state.ed.refs[idx]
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

	remaining := make([]composercore.TrackedRef, 0, len(state.ed.refs)-1)
	for i, existing := range state.ed.refs {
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
		state.ed.selectedCommand = nil
	}
	state.archiveRefsSnapshot(state.Text, state.ed.pillProj.Display, state.ed.refs)
	state.Text = newText
	state.ed.lastText = newText
	state.ed.refs = composercore.ValidateRefs(newText, remaining)
	state.invalidateDisplaySync()
	state.setPendingCaret(utf8.RuneCountInString(newText[:start]))
}

func hasCanonicalFullTokens(refs []composercore.TrackedRef) bool {
	for _, r := range refs {
		if r.FullToken != "" {
			return true
		}
	}
	return false
}

func shouldShrinkShortRefs(refs []composercore.TrackedRef) bool {
	for _, r := range refs {
		if r.FullToken != "" && r.Token != composercore.ShortenToken(r.Trigger, composercore.CanonicalFullToken(r), r.Variant) {
			return true
		}
	}
	return false
}

func shrinkShortRefsIfNeeded(state *State, o Options, selStart, selEnd int) bool {
	if state == nil || readers.PeekBool(o.Completion.DisableShortRefs) || !shouldShrinkShortRefs(state.ed.refs) {
		return false
	}
	return applyShortRefMode(state, true, selStart, selEnd)
}

func applyShortRefMode(state *State, shortMode bool, selStart, selEnd int) bool {
	if state == nil || len(state.ed.refs) == 0 || state.Text == "" {
		return false
	}
	newText, newRefs, newSelStart, newSelEnd, changed := composercore.RewriteRefTokens(
		state.Text, state.ed.refs, shortMode, selStart, selEnd,
	)
	if !changed {
		return false
	}
	state.Text = newText
	state.ed.lastText = newText
	state.ed.refs = newRefs
	state.invalidateDisplaySync()
	state.setPendingSelection(newSelStart, newSelEnd)
	return true
}

func formatReferenceTooltip(ref composercore.TrackedRef) string {
	full := composercore.CanonicalFullToken(ref)
	shortened := full != "" && full != ref.Token
	if shortened {
		displayFull := full
		if ref.Trigger == composercore.TriggerMention {
			displayFull = strings.TrimPrefix(displayFull, "@")
		}
		parts := make([]string, 0, 2+len(ref.Meta))
		parts = append(parts, displayFull)
		if ref.Variant != "" && !strings.HasSuffix(displayFull, "("+ref.Variant+")") {
			parts = append(parts, ref.Variant)
		}
		if len(ref.Meta) > 0 {
			keys := make([]string, 0, len(ref.Meta))
			for k := range ref.Meta {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				v := strings.TrimSpace(ref.Meta[k])
				if v == "" {
					continue
				}
				if k == "path" && (v == displayFull || strings.TrimRight(v, "/\\") == strings.TrimRight(displayFull, "/\\")) {
					continue
				}
				parts = append(parts, k+": "+v)
			}
		}
		return strings.Join(parts, " · ")
	}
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
