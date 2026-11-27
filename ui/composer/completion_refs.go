package composer

import (
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
	spans := composercore.ComputeHighlights(text, refs, commandHighlightLookup(items, selectedCmd))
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
		state.dismissDraftPreview()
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
