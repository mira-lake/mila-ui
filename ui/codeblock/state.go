package codeblock

import (
	"sort"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
)

var nextCodeBlockID atomic.Uint64

// State belongs to one reading view of an original code object
// in one window. Retain it
// across builds; its zero value is ready. Presentation changes keep selection
// and scrolling. Release the state when that reading object is removed.
type State struct {
	Wrap, LineNumbers, Collapsed bool
	instanceID                   uint64
	source                       string
	ready                        bool
	view                         editor.State
	sourceBuffer                 weak.Pointer[editor.Buffer]
	bufferVersion                uint64
	pureLF, validUTF8            bool
	breaks                       []int // CRLF newline offsets in the normalized view
	lines                        int
	revision                     uint64
	language                     string
	appearance                   AppearanceState
	derivedSyntax                *editor.Theme
	derivedBase                  *editor.Theme
	derivedDiff                  bool
	derivedFocused               bool
	derivedHunkInk               ui.Color
	highlights                   []CodeLineRange
	highlightLines               int
	highlightPalette             editor.Theme
	highlightWash                ui.Color
	highlightBackdrop            ui.Color
	locateWash, locateBackdrop   ui.Color
	locatePulse                  *locatePulseColors
	highlightColor               ui.Color
	highlightMarks               bool
	staticBgCount                int
	highlightPulseLine           int
	highlightPulseColor          ui.Color
	readingScroll                float64
	restoreReadingScroll         bool
	pendingScrollLine            int
	pulseLine                    int
	pulseActive                  bool
	pulsePending                 bool
	pulseStarted                 time.Time
	hostWidth                    float32
}

func (s *State) stateID() uint64 {
	if s.instanceID == 0 {
		s.instanceID = nextCodeBlockID.Add(1)
	}
	return s.instanceID
}

// SetSource replaces the snapshot for this same reading object. It keeps raw
// byte selection positions (clamped on shortening) and scroll. Read-only
// snapshots do not accumulate an editable document's undo history.
func (s *State) SetSource(source string) {
	s.setSource(source, 0)
}

func (s *State) setSource(source string, prefixBytes int) {
	if s.ready && s.source == source {
		return
	}
	appended := s.ready && prefixBytes == 0 && s.source != "" && strings.HasPrefix(source, s.source)
	unrelated := s.ready && prefixBytes == 0 && !appended
	var selections []editor.Selection
	scroll := s.view.ScrollY()
	if s.ready {
		selections = s.view.Selections()
		for i := range selections {
			selections[i].Anchor = prefixBytes + s.rawOffset(selections[i].Anchor)
			selections[i].Head = prefixBytes + s.rawOffset(selections[i].Head)
		}
	}
	prefixLines := 0
	if !appended || !s.appendLF(source[len(s.source):]) {
		prefixLines = s.resetSource(source, prefixBytes)
		s.sourceBuffer = weak.Make(s.view.Buffer)
	}
	s.source, s.ready = source, true
	s.bufferVersion = s.view.Buffer.Version()
	s.revision++
	if unrelated {
		s.pendingScrollLine = 0
		s.clearPulse()
	} else {
		if prefixLines > 0 {
			if s.pulseActive && s.pulseLine >= 0 {
				s.pulseLine += prefixLines
			}
			if s.pendingScrollLine > 0 {
				s.pendingScrollLine = min(s.pendingScrollLine+prefixLines, s.lines)
			}
		}
		if s.pulseActive && (s.pulseLine < 0 || s.pulseLine >= s.lines) {
			s.clearPulse()
		}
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

// The native buffer normalizes CR and inherits the preceding line ending
// on append. Limit tail edits to complete UTF-8 in LF-only snapshots.
func (s *State) appendLF(tail string) bool {
	b := s.view.Buffer
	if !s.pureLF || !s.validUTF8 || b == nil || b != s.sourceBuffer.Value() || b.Version() != s.bufferVersion ||
		b.Modified() || b.CanUndo() || b.CanRedo() || b.LineEnding() != "\n" ||
		strings.IndexByte(tail, '\r') >= 0 || !utf8.ValidString(tail) {
		return false
	}
	end := len(s.source)
	// The buffer can retain this edit long after the next snapshot arrives.
	b.EditRemote(editor.Edit{Start: end, End: end, Text: strings.Clone(tail)})
	b.MarkSaved()
	s.lines += strings.Count(tail, "\n")
	return true
}

func (s *State) resetSource(source string, prefixBytes int) int {
	s.breaks = s.breaks[:0]
	s.lines = 1
	s.pureLF, s.validUTF8 = true, utf8.ValidString(source)
	prefixLines := 0
	for i := 0; i < len(source); i++ {
		switch source[i] {
		case '\r':
			s.pureLF = false
			s.lines++
			if i < prefixBytes {
				prefixLines++
			}
			if i+1 < len(source) && source[i+1] == '\n' {
				s.breaks = append(s.breaks, i-len(s.breaks))
				i++
			}
		case '\n':
			s.lines++
			if i < prefixBytes {
				prefixLines++
			}
		}
	}
	if cap(s.breaks) > 1024 && cap(s.breaks) > 4*len(s.breaks) {
		s.breaks = append([]int(nil), s.breaks...)
	}
	if s.view.Buffer == nil {
		s.view = editor.State{Buffer: editor.NewBuffer(source), ReadOnly: true,
			NoFolding: true, NoActiveLine: true, NoIndentGuides: true,
			NoScrollPastEnd: true, KeepScrollbars: true, Whitespace: editor.WhitespaceNone,
			Font: ui.Font{Size: 13}, LineHeight: 1.5,
			RenderFindBar: s.renderFindBar, RenderGoToLine: codechrome.ReaderGoToLine}
	} else {
		s.view.Buffer.Reset(source)
	}
	return prefixLines
}

func (s *State) atEnd() bool {
	return !s.ready || s.view.ViewportHeight() <= 0 || s.view.LineTop(s.lines)-s.view.ViewportHeight()-s.view.ScrollY() <= 1
}

func (s *State) hasTrailingEmptyLine() bool {
	return s.lines > 1 && len(s.source) > 0 && (s.source[len(s.source)-1] == '\n' || s.source[len(s.source)-1] == '\r')
}

func (s *State) hasGutterMark(line int) bool {
	for _, m := range s.view.GutterMarks {
		if m.Line == line {
			return true
		}
	}
	return false
}

func (s *State) hasSelection() bool {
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
func (s *State) Source() string { return s.source }

// Select uses original UTF-8 byte offsets. A CRLF is one display newline;
// offsets inside it resolve to that newline's start.
func (s *State) Select(start, end int) {
	if !s.ready {
		s.SetSource("")
	}
	s.restoreReadingScroll = false
	s.pendingScrollLine = 0
	s.view.Select(s.viewOffset(start), s.viewOffset(end))
}

// SelectedSource exports original bytes for nonempty native selections, joined
// by LF between disjoint ranges. Native Ctrl+C/menu copy retain the SDK's LF
// selection semantics; use this method for exact original selection export.
func (s *State) SelectedSource() string {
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

// ScrollTo reveals an original logical line, numbered from one, placing it near
// the upper third of the viewport (clamped at document boundaries) and triggering
// a brief locate highlight without selecting or activating another object.
func (s *State) ScrollTo(line int) {
	if !s.ready {
		return
	}
	idx := min(max(line, 1)-1, s.lines-1)
	s.pulseLine = idx
	s.pulseActive = true
	s.pulsePending = true
	s.pulseStarted = time.Time{}
	s.pendingScrollLine = idx + 1
	if viewH := s.view.ViewportHeight(); viewH > 0 {
		s.applyUpperThirdScroll(idx, viewH)
		return
	}
	s.view.ScrollTo(idx)
	s.readingScroll, s.restoreReadingScroll = s.view.ScrollY(), true
}

func (s *State) applyUpperThirdScroll(idx int, viewH float64) {
	total := s.view.LineTop(s.lines)
	maxScroll := max(0.0, total-viewH)
	target := max(0.0, min(s.view.LineTop(idx)-viewH/3.0, maxScroll))
	s.view.SetScrollY(target)
	s.readingScroll, s.restoreReadingScroll = s.view.ScrollY(), true
}

func (s *State) scrollToEnd() {
	if !s.ready {
		return
	}
	s.pendingScrollLine = 0
	s.clearPulse()
	if viewH := s.view.ViewportHeight(); viewH > 0 {
		s.view.SetScrollY(max(0.0, s.view.LineTop(s.lines)-viewH))
	} else {
		s.view.ScrollTo(max(0, s.lines-1))
	}
	s.readingScroll, s.restoreReadingScroll = s.view.ScrollY(), true
}

func (s *State) clearPulse() {
	s.pulseActive = false
	s.pulsePending = false
	s.pulseStarted = time.Time{}
}

func (s *State) rawOffset(offset int) int {
	offset = max(0, min(offset, len(s.source)-len(s.breaks)))
	return offset + sort.SearchInts(s.breaks, offset)
}

func (s *State) viewOffset(offset int) int {
	offset = max(0, min(offset, len(s.source)))
	removed := sort.Search(len(s.breaks), func(i int) bool { return s.breaks[i]+i >= offset })
	return offset - removed
}

// ViewOffset maps a raw source byte offset (including CRLF) to the normalized editor buffer byte offset.
// Offsets outside the source clamp to its beginning or end.
func (s *State) ViewOffset(rawByte int) int { return s.viewOffset(rawByte) }

// RawOffset maps a normalized editor buffer byte offset back to the exact raw source byte offset.
// Offsets outside the normalized buffer clamp to its beginning or end.
func (s *State) RawOffset(viewByte int) int { return s.rawOffset(viewByte) }

// Editor returns the underlying native read-only editor state for selection and match queries.
func (s *State) Editor() *editor.State {
	if !s.ready {
		// Initialize the read-only view before a native query creates its buffer.
		s.SetSource("")
	}
	return &s.view
}

// ResolvedTheme returns the last resolved element theme applied to the code block chrome.
func (s *State) ResolvedTheme() *ui.Theme { return s.appearance.local.Theme }

func (s *State) renderFindBar(c *ui.Context, bar ui.Element, f *editor.FindBar) {
	codechrome.OverlayFindBar(c, bar, f, s.hostWidth)
}
