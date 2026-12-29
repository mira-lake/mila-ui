package composer

import (
	"math"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/go-text/typesetting/segmenter"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
)

// VerbatimSpan describes one protected literal segment extracted from a
// composer draft wrapped in "[[...]]" (or fullwidth "【【...】】"). PlainStart
// and PlainEnd are UTF-8 byte offsets into the stripped text returned by
// ExtractVerbatimSpans, ready to forward to speechbubble.InlineTag or a host
// translation pipeline.
type VerbatimSpan struct {
	// RawStart is the inclusive UTF-8 byte offset of the delimited block in the raw draft.
	RawStart int
	// RawEnd is the exclusive UTF-8 byte offset of the delimited block in the raw draft.
	RawEnd int
	// PlainStart is the inclusive UTF-8 byte offset of Content inside the stripped plain text.
	PlainStart int
	// PlainEnd is the exclusive UTF-8 byte offset of Content inside the stripped plain text.
	PlainEnd int
	// Content is the literal text inside the delimiters.
	Content string
}

// ExtractVerbatimSpans strips the outer "[[...]]" (and fullwidth "【【...】】")
// delimiters from text and returns the clean plain text alongside the UTF-8
// byte ranges of every non-empty protected literal segment inside that plain text.
func ExtractVerbatimSpans(text string) (string, []VerbatimSpan) {
	plain, coreSpans := composercore.ExtractVerbatimSpans(text)
	if len(coreSpans) == 0 {
		return plain, nil
	}
	out := make([]VerbatimSpan, len(coreSpans))
	for i, sp := range coreSpans {
		out[i] = VerbatimSpan{
			RawStart:   sp.RawByteStart,
			RawEnd:     sp.RawByteEnd,
			PlainStart: sp.PlainByteStart,
			PlainEnd:   sp.PlainByteEnd,
			Content:    sp.Content,
		}
	}
	return plain, out
}

// KeepVerbatimAction constructs a localized "+" menu ToolbarAction for wrapping
// selected text or inserting an empty "[[]]" verbatim protection block. Hosts
// can include it in ToolbarOptions.Actions whenever input translation is active.
func KeepVerbatimAction(group string) ToolbarAction {
	c := mount.CurrentOrNil()
	locale := i18n.ResolveLocaleIn(c)
	return ToolbarAction{
		ID:           "keep-verbatim",
		Label:        i18n.TextFor(locale, "composerKeepVerbatimLabel", nil),
		Description:  i18n.TextFor(locale, "composerKeepVerbatimDesc", nil),
		Shortcut:     "[[",
		Icon:         icons.Lock(),
		Group:        group,
		Pinnable:     true,
		WrapVerbatim: true,
	}
}

// WrapSelectionVerbatim wraps the current editor selection in "[[...]]" and
// advances the caret past the closing delimiter, or inserts an empty "[[]]"
// block at the caret and places the caret inside so the user can type verbatim
// text immediately. Selections spanning multiple lines, containing paired
// verbatim delimiters, intersecting a verbatim block, invalidating any
// tracked reference, or forming an ambiguous delimiter boundary are left
// unchanged. Call on the window thread.
func (s *State) WrapSelectionVerbatim() {
	if !s.acceptsInsertion() {
		return
	}
	s.clearDraftPreviewImmediate()
	lo, hi := s.TextSelection()
	lo, hi = clampRuneSelection(utf8.RuneCountInString(s.Text), lo, hi)
	candidate, ok := wrapVerbatimCandidate(s.Text, lo, hi)
	refs := s.ed.refs
	if ok && len(refs) > 0 {
		// Even a delimiter just outside a token can break its boundary.
		if s.ed.lastText != s.Text {
			s.reconcileRefsWithCaret(-1)
		}
		refs = s.refsAfterReplacement(candidate, runeByteOffset(s.Text, lo), runeByteOffset(s.Text, hi), nil)
		ok = len(refs) == len(s.ed.refs)
	}
	if !ok {
		s.ed.pendingFocusEditor = true
		s.restoreSelection(s.nativeSelection(lo, hi))
		s.Refresh()
		return
	}

	s.Text = candidate
	s.ed.lastText = candidate
	s.ed.refs = refs
	s.ed.cachedMetaValid = false
	s.ed.pillProjValid = false
	s.ed.pendingFocusEditor = true
	if lo == hi {
		s.setPendingCaret(lo + 2)
	} else {
		s.setPendingCaret(hi + 4)
	}
	s.Refresh()
}

func containsVerbatimDelimiter(text string) bool {
	return strings.Contains(text, "[[") ||
		strings.Contains(text, "]]") ||
		strings.Contains(text, "【【") ||
		strings.Contains(text, "】】")
}

func wrapVerbatimCandidate(text string, lo, hi int) (string, bool) {
	runes := []rune(text)
	selected := string(runes[lo:hi])
	if strings.ContainsAny(selected, "\r\n") || containsVerbatimDelimiter(selected) {
		return "", false
	}

	existing := composercore.ScanVerbatimSpans(text)
	for _, sp := range existing {
		if lo < sp.RawRuneEnd && hi > sp.RawRuneStart {
			return "", false
		}
	}

	var b strings.Builder
	b.Grow(len(text) + 4)
	b.WriteString(string(runes[:lo]))
	b.WriteString("[[")
	b.WriteString(selected)
	b.WriteString("]]")
	b.WriteString(string(runes[hi:]))
	candidate := b.String()

	// Verify the candidate preserves every existing span intact and parses the
	// newly wrapped range as the exact expected verbatim span without merging
	// with adjacent bracket characters.
	after := composercore.ScanVerbatimSpans(candidate)
	if len(after) != len(existing)+1 {
		return "", false
	}
	expIdx := 0
	matchedNew := false
	for _, sp := range after {
		if !matchedNew && sp.RawRuneStart == lo && sp.RawRuneEnd == hi+4 && sp.Content == selected {
			matchedNew = true
			continue
		}
		if expIdx >= len(existing) {
			return "", false
		}
		want := existing[expIdx]
		if want.RawRuneStart >= hi {
			want.RawRuneStart += 4
			want.RawRuneEnd += 4
		}
		if sp.RawRuneStart != want.RawRuneStart || sp.RawRuneEnd != want.RawRuneEnd || sp.Content != want.Content {
			return "", false
		}
		expIdx++
	}
	if !matchedNew || expIdx != len(existing) {
		return "", false
	}
	return candidate, true
}

func selectedVerbatimSpanIndex(spans []composercore.ProjectedSpan, selStart, selEnd int) int {
	if selStart >= selEnd || len(spans) == 0 {
		return -1
	}
	for i, sp := range spans {
		if sp.Kind != composercore.TriggerVerbatim || sp.RuneEnd <= sp.RuneStart {
			continue
		}
		if selStart == sp.RuneStart && selEnd == sp.RuneEnd {
			return i
		}
	}
	return -1
}

func handleAtomicVerbatimDeleteKey(
	k ui.TextKey,
	editor *ui.TextAreaElement,
	state *State,
	files *dropzone.State,
	o resolvedOptions,
	selStart, selEnd int,
) bool {
	if state == nil || !o.verbatimWrap || o.disabled || o.readOnly || k.Mods != 0 {
		return false
	}
	if k.Key != ui.KeyBackspace && k.Key != ui.KeyDelete {
		return false
	}
	liveText := liveCanonicalKeyText(k, state)
	if liveText != state.Text {
		return false
	}
	if state.ed.pillProj.Canonical != liveText {
		return false
	}
	spans := state.ed.pillProj.Spans
	if len(spans) == 0 {
		return false
	}

	effStart, effEnd := effectiveEditorSelection(state, selStart, selEnd)
	if effStart < effEnd {
		idx := selectedVerbatimSpanIndex(spans, effStart, effEnd)
		if idx < 0 {
			return false
		}
		sp := spans[idx]
		deleteCanonicalRange(editor, state, files, o, sp.ByteStart, sp.ByteEnd, sp.RuneStart)
		return true
	}
	for _, sp := range spans {
		if sp.Kind != composercore.TriggerVerbatim {
			continue
		}
		if k.Key == ui.KeyBackspace && effStart == sp.RuneEnd || k.Key == ui.KeyDelete && effStart == sp.RuneStart {
			state.setPendingSelection(sp.RuneStart, sp.RuneEnd)
			return true
		}
	}
	return false
}

// handleSyntheticOuterPadDeleteKey ensures Backspace immediately before a
// padded pill (or Delete immediately after one) deletes the adjacent canonical
// character rather than being absorbed by a synthetic outer separator space.
func handleSyntheticOuterPadDeleteKey(
	k ui.TextKey,
	editor *ui.TextAreaElement,
	state *State,
	files *dropzone.State,
	o resolvedOptions,
	dispStart, dispEnd, selStart, selEnd int,
) bool {
	if state == nil || o.disabled || o.readOnly || k.Mods != 0 || !state.ed.pillProj.HasPads {
		return false
	}
	if k.Key != ui.KeyBackspace && k.Key != ui.KeyDelete {
		return false
	}
	if dispStart != dispEnd || selStart != selEnd {
		return false
	}
	effStart, effEnd := effectiveEditorSelection(state, selStart, selEnd)
	if effStart != effEnd {
		return false
	}
	proj := state.ed.pillProj
	switch k.Key {
	case ui.KeyBackspace:
		if dispStart <= 0 || !proj.IsPadAt(dispStart-1) || effStart <= 0 {
			return false
		}
	case ui.KeyDelete:
		if !proj.IsPadAt(dispEnd) {
			return false
		}
	default:
		return false
	}
	liveText := liveCanonicalKeyText(k, state)
	if liveText != state.Text || proj.Canonical != liveText {
		return false
	}
	effByte := runeByteOffset(liveText, effStart)
	// Slice strictly on the deleted side of pill boundaries so combining marks
	// adjacent to a pill never coalesce across a pill delimiter.
	var seg segmenter.Segmenter
	switch k.Key {
	case ui.KeyDelete:
		maxByte := len(liveText)
		for _, sp := range proj.Spans {
			if sp.Padded && sp.RuneStart >= effStart && sp.ByteStart < maxByte {
				maxByte = sp.ByteStart
			}
		}
		tail := liveText[effByte:maxByte]
		if tail == "" {
			return false
		}
		if strings.HasPrefix(tail, "\r\n") {
			tail = tail[:2]
		} else if nl := strings.IndexAny(tail, "\r\n"); nl == 0 {
			tail = tail[:1]
		} else if nl > 0 {
			tail = tail[:nl]
		}
		if seg.InitWithString(tail) != nil {
			return false
		}
		it := seg.GraphemeIterator()
		if !it.Next() {
			return false
		}
		cluster := it.Grapheme()
		deleteCanonicalRange(editor, state, files, o, effByte, effByte+cluster.LengthInBytes, effStart)
		return true
	case ui.KeyBackspace:
		minByte := 0
		for _, sp := range proj.Spans {
			if sp.Padded && sp.RuneEnd <= effStart && sp.ByteEnd > minByte {
				minByte = sp.ByteEnd
			}
		}
		head := liveText[minByte:effByte]
		if head == "" {
			return false
		}
		if strings.HasSuffix(head, "\r\n") {
			minByte = effByte - 2
			head = head[len(head)-2:]
		} else if last := head[len(head)-1]; last == '\n' || last == '\r' {
			minByte = effByte - 1
			head = head[len(head)-1:]
		} else if nl := strings.LastIndexAny(head, "\r\n"); nl >= 0 {
			minByte += nl + 1
			head = head[nl+1:]
		}
		if seg.InitWithString(head) != nil {
			return false
		}
		it := seg.GraphemeIterator()
		var last segmenter.Grapheme
		found := false
		for it.Next() {
			last = it.Grapheme()
			found = true
		}
		if !found {
			return false
		}
		delStart := minByte + last.OffsetInBytes
		deleteCanonicalRange(editor, state, files, o, delStart, delStart+last.LengthInBytes, effStart-len(last.Text))
		return true
	}
	return false
}

func (state *State) deleteRange(start, end, caret int) {
	if start == 0 {
		state.ed.selectedCommand = nil
	}
	prev := state.Text
	next := prev[:start] + prev[end:]
	state.ed.refs = state.refsAfterReplacement(next, start, end, nil)
	state.Text = next
	state.ed.lastText = state.Text
	state.ed.cachedMetaValid = false
	state.ed.pillProjValid = false
	state.setPendingCaret(caret)
}

func deleteCanonicalRange(editor *ui.TextAreaElement, state *State, files *dropzone.State, o resolvedOptions, start, end, caret int) {
	prev, rev := state.Text, state.ed.draftRevision
	applyCanonicalDeletion(editor, state, files, o, start, end, caret)
	if state.ed.draftRevision == rev {
		state.notifyCurrentTextChange(prev)
	}
}

func applyCanonicalDeletion(editor *ui.TextAreaElement, state *State, files *dropzone.State, o resolvedOptions, start, end, caret int) {
	before := state.ed.refs
	prevProj := state.ed.pillProj
	state.deleteRange(start, end, caret)
	shrinkShortRefsIfNeeded(state, o.Options, caret, caret)
	state.archiveChangedPills(prevProj, displayProjection(state, o), before, false)
	if dropped := collectDroppedAttachmentRefs(before, state.ed.refs); len(dropped) > 0 {
		revision, text, changes := state.ed.draftRevision, state.Text, state.changes
		removeBackingAttachmentsForDroppedAnchors(state, files, o.Attachments.OnAttachmentsChange, dropped)
		if state.closed || changes != state.changes || state.ed.draftRevision != revision || state.Text != text {
			return
		}
	}
	state.dismissDraftPreview()
	state.clearRedoRefArchive()
	proj := syncDisplayProjection(state, o)
	editor.ReplaceText(0, math.MaxInt, proj.Display)
}
