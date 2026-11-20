package codeblock

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"sort"
	"strings"
	"time"
)

// CodeBlockState belongs to one reading view of an original code object
// in one window. Retain it
// across builds; its zero value is ready. Presentation changes keep selection
// and scrolling. Release the state when that reading object is removed.
type CodeBlockState struct {
	Wrap, LineNumbers, Collapsed bool
	source                       string
	ready                        bool
	view                         editor.State
	breaks                       []int // CRLF newline offsets in the normalized view
	lines                        int
	revision, copiedRevision     uint64
	copiedAt                     time.Time
	language                     string
	appearance                   AppearanceState
	derivedSyntax                *editor.Theme
	derivedBase                  *editor.Theme
	derivedDiff                  bool
	derivedFocused               bool
	derivedFocusColor            ui.Color
	highlights                   []CodeLineRange
	highlightLines               int
	highlightColor               ui.Color
	highlightMarks               bool
	readingScroll                float64
	restoreReadingScroll         bool
}

// SetSource replaces the snapshot for this same reading object. It keeps raw
// byte selection positions (clamped on shortening) and scroll. Read-only
// snapshots do not accumulate an editable document's undo history.
func (s *CodeBlockState) SetSource(source string) {
	s.setSource(source, 0)
}

func (s *CodeBlockState) setSource(source string, prefixBytes int) {
	if s.ready && s.source == source {
		return
	}
	var selections []editor.Selection
	scroll := s.view.ScrollY()
	if s.ready {
		selections = s.view.Selections()
		for i := range selections {
			selections[i].Anchor = prefixBytes + s.rawOffset(selections[i].Anchor)
			selections[i].Head = prefixBytes + s.rawOffset(selections[i].Head)
		}
	}
	s.source, s.ready = source, true
	s.revision++
	s.copiedRevision = 0
	s.breaks = s.breaks[:0]
	for i := 0; i+1 < len(source); i++ {
		if source[i] == '\r' && source[i+1] == '\n' {
			s.breaks = append(s.breaks, i-len(s.breaks))
			i++
		}
	}
	s.lines = strings.Count(source, "\n") + 1
	if s.view.Buffer == nil {
		s.view = editor.State{Buffer: editor.NewBuffer(source), ReadOnly: true,
			NoFolding: true, NoActiveLine: true, NoIndentGuides: true,
			NoScrollPastEnd: true, KeepScrollbars: true, Whitespace: editor.WhitespaceNone,
			Font: ui.Font{Family: "monospace", Size: 13}, LineHeight: 1.5,
			RenderFindBar: codechrome.FindBar}
	} else {
		s.view.Buffer.Reset(source)
	}
	if len(selections) > 0 {
		for i := range selections {
			selections[i].Anchor = s.viewOffset(selections[i].Anchor)
			selections[i].Head = s.viewOffset(selections[i].Head)
		}
		s.view.SetSelections(selections...)
		s.readingScroll, s.restoreReadingScroll = scroll, true
	}
}

func (s *CodeBlockState) atEnd() bool {
	return !s.ready || s.view.ViewportHeight() <= 0 || s.view.LineTop(s.lines)-s.view.ViewportHeight()-s.view.ScrollY() <= 1
}

func (s *CodeBlockState) hasSelection() bool {
	if s.ready {
		for _, sel := range s.view.Selections() {
			if sel.Anchor != sel.Head {
				return true
			}
		}
	}
	return false
}

// Source returns the exact supplied bytes, independently of normalized display,
// highlighting, selection, line numbers and collapse.
func (s *CodeBlockState) Source() string { return s.source }

// Select uses original UTF-8 byte offsets. A CRLF is one display newline;
// offsets inside it resolve to that newline's start.
func (s *CodeBlockState) Select(start, end int) {
	if !s.ready {
		s.SetSource("")
	}
	s.restoreReadingScroll = false
	s.view.Select(s.viewOffset(start), s.viewOffset(end))
}

// SelectedSource exports original bytes for nonempty native selections, joined
// by LF between disjoint ranges. Native Ctrl+C/menu copy retain the SDK's LF
// selection semantics; use this method for exact original selection export.
func (s *CodeBlockState) SelectedSource() string {
	if !s.ready {
		return ""
	}
	var parts []string
	for _, sel := range s.view.Selections() {
		start, end := min(sel.Anchor, sel.Head), max(sel.Anchor, sel.Head)
		if start != end {
			parts = append(parts, s.source[s.rawOffset(start):s.rawOffset(end)])
		}
	}
	return strings.Join(parts, "\n")
}

// ScrollTo reveals an original logical line, numbered from one, without
// selecting or activating another object.
func (s *CodeBlockState) ScrollTo(line int) {
	if s.ready {
		s.view.ScrollTo(min(max(line, 1)-1, s.lines-1))
		s.readingScroll, s.restoreReadingScroll = s.view.ScrollY(), true
	}
}

func (s *CodeBlockState) rawOffset(offset int) int {
	offset = max(0, min(offset, len(s.source)-len(s.breaks)))
	return offset + sort.SearchInts(s.breaks, offset)
}

func (s *CodeBlockState) viewOffset(offset int) int {
	offset = max(0, min(offset, len(s.source)))
	removed := sort.Search(len(s.breaks), func(i int) bool { return s.breaks[i]+i >= offset })
	return offset - removed
}

// ViewOffset maps a raw source byte offset (including CRLF) to the normalized editor buffer byte offset.
// Offsets outside the source clamp to its beginning or end.
func (s *CodeBlockState) ViewOffset(rawByte int) int { return s.viewOffset(rawByte) }

// RawOffset maps a normalized editor buffer byte offset back to the exact raw source byte offset.
// Offsets outside the normalized buffer clamp to its beginning or end.
func (s *CodeBlockState) RawOffset(viewByte int) int { return s.rawOffset(viewByte) }

// Editor returns the underlying native read-only editor state for selection and match queries.
func (s *CodeBlockState) Editor() *editor.State {
	if !s.ready {
		// Initialize the read-only view before a native query creates its buffer.
		s.SetSource("")
	}
	return &s.view
}

// ResolvedTheme returns the last resolved element theme applied to the code block chrome.
func (s *CodeBlockState) ResolvedTheme() *ui.Theme { return s.appearance.face }
