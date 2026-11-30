package composer

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
)

// editAttachmentAnchors removes matching attachment occurrences, writing replacement
// at the first match. A nil match selects every attachment.
func editAttachmentAnchors(s *State, match func(string) bool, replacement string) bool {
	s.pendingTextAnchors = slices.DeleteFunc(s.pendingTextAnchors, func(req pendingTextAnchor) bool {
		return match == nil || match(req.id)
	})
	if s.Text != s.lastText {
		s.reconcileRefsWithCaret(-1)
	}
	selected := func(ref *composercore.TrackedRef) bool {
		return ref.Trigger == composercore.TriggerAttachment && (match == nil || match(ref.ID))
	}
	first, count, tokenBytes := -1, 0, 0
	for i := range s.refs {
		if selected(&s.refs[i]) {
			if first < 0 {
				first = i
			}
			count++
			tokenBytes += len(s.refs[i].Token)
		}
	}
	if first < 0 {
		return false
	}

	text := s.Text
	var draft strings.Builder
	draft.Grow(len(text) - tokenBytes + len(replacement))
	kept := make([]composercore.TrackedRef, 0, len(s.refs)-count)
	kept = append(kept, s.refs[:first]...)
	pos := s.refs[first].ByteStart
	draft.WriteString(text[:pos])
	caret := s.refs[first].RuneStart + utf8.RuneCountInString(replacement)

	// Removing an anchor between two ASCII spaces keeps the left space.
	// Adjacent removals can expose a space farther right. Carry each pending
	// trim across deleted tokens until it meets surviving text.
	trimSpaces := 0
	writeKept := func(part string) {
		for trimSpaces > 0 && len(part) > 0 && part[0] == ' ' {
			part = part[1:]
			trimSpaces--
		}
		if len(part) > 0 {
			trimSpaces = 0
			draft.WriteString(part)
		}
	}
	for i := first; i < len(s.refs); i++ {
		ref := s.refs[i]
		writeKept(text[pos:ref.ByteStart])
		pos = ref.ByteEnd
		if selected(&ref) {
			if i == first && replacement != "" {
				draft.WriteString(replacement)
			} else if ref.ByteStart > 0 && text[ref.ByteStart-1] == ' ' {
				trimSpaces++
			}
			continue
		}
		ref.ByteStart = draft.Len()
		writeKept(ref.Token)
		ref.ByteEnd = draft.Len()
		if ref.ByteEnd-ref.ByteStart == len(ref.Token) {
			kept = append(kept, ref)
		}
	}
	writeKept(text[pos:])

	s.Text = draft.String()
	s.lastText = s.Text
	s.refs = composercore.ValidateRefs(s.Text, kept)
	s.invalidateDisplaySync()
	s.setPendingCaret(caret)
	return true
}
