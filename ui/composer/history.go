package composer

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
)

const maxHistoryEntries = 200

type historyEntry struct {
	text string
	refs []composercore.TrackedRef
}

type promptHistory struct {
	active   bool
	index    int
	recalled string
	scratch  historyEntry

	entries   map[int]historyEntry
	start     *string
	submitted historyEntry
}

// ResetHistoryNavigation exits prompt-history traversal and discards the
// temporary scratch copy without modifying Text.
func (s *State) ResetHistoryNavigation() {
	if s == nil {
		return
	}
	s.history.active = false
	s.history.index = 0
	s.history.recalled = ""
	s.history.scratch = historyEntry{}
}

func (s *State) reconcileHistory(text string) {
	h := &s.history
	if h.active && (text != h.recalled || h.index >= len(s.History)) {
		s.ResetHistoryNavigation()
	}
}

func (s *State) rememberSubmittedReferences() {
	s.history.submitted = historyEntry{}
	if len(s.refs) > 0 {
		s.history.submitted = historyEntry{text: s.Text, refs: composercore.CloneTrackedRefs(s.refs)}
	}
}

// PushHistory appends a non-empty submitted prompt to History, deduplicating
// consecutive identical entries and resetting any active history traversal.
func (s *State) PushHistory(text string) {
	if s == nil || strings.TrimSpace(text) == "" {
		return
	}
	n := len(s.History)
	if n == 0 || s.history.start != &s.History[0] {
		// The host replaced the public plain-text history.
		s.history.entries = nil
	}
	duplicate := n > 0 && s.History[n-1] == text
	if !duplicate {
		s.History = append(s.History, text)
		if overflow := len(s.History) - maxHistoryEntries; overflow > 0 {
			s.History = slices.Delete(s.History, 0, overflow)
			if len(s.history.entries) > 0 {
				retained := make(map[int]historyEntry)
				for idx, entry := range s.history.entries {
					if idx >= overflow && idx < n {
						retained[idx-overflow] = entry
					}
				}
				s.history.entries = retained
			}
		}
	}
	idx := len(s.History) - 1
	// Synchronous callers usually push the live draft. Also accept the last
	// submitted snapshot when the host cleared the draft before recording it.
	var entry historyEntry
	switch {
	case s.Text == text:
		if s.Text != s.lastText {
			s.reconcileRefsWithCaret(-1)
		}
		entry = historyEntry{text: text, refs: composercore.CloneTrackedRefs(s.refs)}
	case s.history.submitted.text == text:
		entry = s.history.submitted
	case duplicate:
		entry = s.history.entries[idx]
	}
	s.history.submitted = historyEntry{}
	if len(entry.refs) > 0 {
		if s.history.entries == nil {
			s.history.entries = make(map[int]historyEntry)
		}
		s.history.entries[idx] = entry
	} else {
		delete(s.history.entries, idx)
	}
	s.history.start = nil
	if len(s.history.entries) != 0 {
		s.history.start = &s.History[0]
	}
	s.ResetHistoryNavigation()
}

func (s *State) recalledHistoryRefs(idx int) []composercore.TrackedRef {
	entry := s.history.entries[idx]
	if len(entry.refs) == 0 || s.history.start != &s.History[0] || entry.text != s.History[idx] {
		return nil
	}
	return composercore.CloneTrackedRefs(entry.refs)
}

func handleHistoryKey(k ui.TextKey, s *State, o Options, buildText string, selStart, selEnd int) bool {
	if o.Disabled || o.ReadOnly || len(s.History) == 0 {
		return false
	}
	current := k.Text()
	if current != buildText {
		return false
	}
	s.reconcileHistory(current)
	start, end := effectiveEditorSelection(s, selStart, selEnd)
	if start != end {
		return false
	}

	h := &s.history
	if k.Key == ui.KeyUp {
		firstLine := isOnFirstVisualLine(current, start, &s.editorLines)
		if !h.active {
			if current != "" && !firstLine {
				return false
			}
			s.Text = current
			s.reconcileRefsWithCaret(start)
			h.scratch = historyEntry{text: current, refs: composercore.CloneTrackedRefs(s.refs)}
			h.active = true
			h.index = len(s.History) - 1
		} else {
			if h.index == 0 {
				return firstLine
			}
			if !firstLine && start != utf8.RuneCountInString(current) {
				return false
			}
			h.index--
		}
	} else {
		if !h.active || !isOnLastVisualLine(current, start, &s.editorLines) {
			return false
		}
		if h.index+1 == len(s.History) {
			scratch := h.scratch
			s.ResetHistoryNavigation()
			s.setEditorDraft(scratch.text, composercore.ValidateRefs(scratch.text, scratch.refs))
			k.SetText(scratch.text)
			return true
		}
		h.index++
	}

	h.recalled = s.History[h.index]
	s.setEditorDraft(h.recalled, s.recalledHistoryRefs(h.index))
	k.SetText(h.recalled)
	return true
}

func isOnFirstVisualLine(s string, runeIdx int, lines *ui.TextLines) bool {
	if strings.Contains(s[:runeByteOffset(s, runeIdx)], "\n") {
		return false
	}
	if runeIdx <= 0 {
		return true
	}
	if lines != nil && lines.Count() > 0 {
		if rows := lines.Rows(0); len(rows) > 1 {
			return runeIdx < rows[1]
		}
	}
	return true
}

func isOnLastVisualLine(s string, runeIdx int, lines *ui.TextLines) bool {
	if strings.Contains(s[runeByteOffset(s, runeIdx):], "\n") {
		return false
	}
	if lines != nil && lines.Count() > 0 {
		lastPara := lines.Count() - 1
		if rows := lines.Rows(lastPara); len(rows) > 1 {
			lastNL := strings.LastIndexByte(s, '\n')
			paraStartRune := 0
			if lastNL >= 0 {
				paraStartRune = utf8.RuneCountInString(s[:lastNL+1])
			}
			return runeIdx-paraStartRune >= rows[len(rows)-1]
		}
	}
	return true
}
