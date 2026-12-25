package composer

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
	c := ui.Current()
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
// verbatim delimiters, intersecting an existing verbatim block, or forming an
// ambiguous delimiter boundary are left unchanged. Call on the window thread.
func (s *State) WrapSelectionVerbatim() {
	if s == nil || s.closed {
		return
	}
	s.clearDraftPreviewImmediate()
	lo, hi := s.TextSelection()
	lo, hi = clampRuneSelection(s.Text, lo, hi)
	candidate, ok := wrapVerbatimCandidate(s.Text, lo, hi)
	if !ok {
		s.ed.pendingFocusEditor = true
		s.setPendingSelection(lo, hi)
		s.Refresh()
		return
	}

	prev := s.Text
	s.Text = candidate
	s.ed.lastText = s.Text
	s.ed.refs = composercore.ReconcileRefsAfterEdit(prev, s.Text, lo, s.ed.refs)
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

func clampRuneSelection(text string, lo, hi int) (int, int) {
	n := len([]rune(text))
	if lo < 0 {
		lo = 0
	}
	if hi < 0 {
		hi = 0
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	if lo > n {
		lo = n
	}
	if hi > n {
		hi = n
	}
	return lo, hi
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
	state *State,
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
	spans := composercore.ScanVerbatimSpans(liveText)
	if len(spans) == 0 {
		return false
	}

	effStart, effEnd := effectiveEditorSelection(state, selStart, selEnd)
	if effStart < effEnd {
		for _, sp := range spans {
			if effStart == sp.RawRuneStart && effEnd == sp.RawRuneEnd {
				prev := state.Text
				state.Text = prev[:sp.RawByteStart] + prev[sp.RawByteEnd:]
				state.ed.lastText = state.Text
				state.ed.refs = composercore.ReconcileRefsAfterEdit(prev, state.Text, sp.RawRuneStart, state.ed.refs)
				state.ed.cachedMetaValid = false
				state.ed.pillProjValid = false
				state.setPendingCaret(sp.RawRuneStart)
				state.dismissDraftPreview()
				commitCanonicalKeyText(k, state, o)
				return true
			}
		}
		return false
	}

	for _, sp := range spans {
		switch k.Key {
		case ui.KeyBackspace:
			if effStart == sp.RawRuneEnd {
				state.setPendingSelection(sp.RawRuneStart, sp.RawRuneEnd)
				return true
			}
		case ui.KeyDelete:
			if effStart == sp.RawRuneStart {
				state.setPendingSelection(sp.RawRuneStart, sp.RawRuneEnd)
				return true
			}
		}
	}
	return false
}

// handleSyntheticOuterPadDeleteKey ensures Backspace immediately before a
// padded pill (or Delete immediately after one) deletes the adjacent canonical
// character rather than being absorbed by a synthetic outer separator space.
func handleSyntheticOuterPadDeleteKey(
	k ui.TextKey,
	state *State,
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
	var delCanon int
	switch k.Key {
	case ui.KeyBackspace:
		if dispStart <= 0 || !proj.IsPadAt(dispStart-1) || effStart <= 0 {
			return false
		}
		delCanon = effStart - 1
	case ui.KeyDelete:
		if !proj.IsPadAt(dispEnd) {
			return false
		}
		delCanon = effStart
	default:
		return false
	}
	liveText := liveCanonicalKeyText(k, state)
	if liveText != state.Text {
		return false
	}
	runes := []rune(liveText)
	if delCanon < 0 || delCanon >= len(runes) {
		return false
	}
	prev := state.Text
	state.Text = string(runes[:delCanon]) + string(runes[delCanon+1:])
	state.ed.lastText = state.Text
	state.ed.refs = composercore.ReconcileRefsAfterEdit(prev, state.Text, delCanon, state.ed.refs)
	state.ed.cachedMetaValid = false
	state.ed.pillProjValid = false
	state.setPendingCaret(delCanon)
	state.dismissDraftPreview()
	commitCanonicalKeyText(k, state, o)
	return true
}
