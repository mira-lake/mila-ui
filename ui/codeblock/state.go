package codeblock

import (
	"strings"
	"sync/atomic"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/codeblockcore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

var nextCodeBlockID atomic.Uint64

// State belongs to one reading view of an original code object in one window.
// Retain it across updates; its zero value is ready to use inside or outside a
// window, and all methods tolerate a nil receiver. Presentation changes keep
// selection and scrolling. Release the state when that reading object is removed.
type State struct {
	wrap        bool
	lineNumbers bool
	collapsed   bool

	wrapSig        *ui.Signal[bool]
	lineNumbersSig *ui.Signal[bool]
	collapsedSig   *ui.Signal[bool]
	sourceRev      *ui.Signal[uint64]
	selectRev      *ui.Signal[uint64]
	locateRev      *ui.Signal[uint64]
	themeSig       *ui.Signal[*ui.Theme]
	hostWidthSig   *ui.Signal[float32]

	instanceID              uint64
	source                  string
	ready                   bool
	view                    editor.State
	sourceBuffer            weak.Pointer[editor.Buffer]
	bufferVersion           uint64
	pureLF, validUTF8       bool
	breaks                  []int // CRLF newline offsets in the normalized view
	lines                   int
	revision                uint64
	locateSeq               uint64
	selectSeq               uint64
	language                string
	appearance              AppearanceState
	derivedSyntax           *editor.Theme
	derivedBase             *editor.Theme
	derivedDiff             bool
	derivedFocused          bool
	derivedHunkInk          s.Color
	highlights              []CodeLineRange
	highlightLines          int
	highlightCache          codeblockcore.HighlightCache
	highlightNativePalette  highlightPaletteKey
	highlightNativeValid    bool
	highlightNativeWash     s.Color
	highlightNativeBackdrop s.Color
	locateNativeWash        s.Color
	locateNativeBackdrop    s.Color
	locateNativeValid       bool
	locateNativePulse       *wideLocatePulseColors
	highlightColor          s.Color
	highlightMarks          bool
	staticBgCount           int
	highlightPulseLine      int
	highlightPulseColor     s.Color
	readingScroll           float64
	restoreReadingScroll    bool
	pendingScrollLine       int
	pendingFollowEnd        bool
	pulse                   codeblockcore.LocatePulse
	hostWidth               float32
	activeFind              *editor.FindBar
	activeGoToLine          *editor.GoToLineBar
}

func (st *State) stateID() uint64 {
	if st.instanceID == 0 {
		st.instanceID = nextCodeBlockID.Add(1)
	}
	return st.instanceID
}

func (st *State) wrapSignal() *ui.Signal[bool] {
	if st.wrapSig == nil {
		st.wrapSig = ui.NewSignal(st.wrap)
	}
	return st.wrapSig
}

func (st *State) lineNumbersSignal() *ui.Signal[bool] {
	if st.lineNumbersSig == nil {
		st.lineNumbersSig = ui.NewSignal(st.lineNumbers)
	}
	return st.lineNumbersSig
}

func (st *State) collapsedSignal() *ui.Signal[bool] {
	if st.collapsedSig == nil {
		st.collapsedSig = ui.NewSignal(st.collapsed)
	}
	return st.collapsedSig
}

func (st *State) sourceSignal() *ui.Signal[uint64] {
	if st.sourceRev == nil {
		st.sourceRev = ui.NewSignal(st.revision)
	}
	return st.sourceRev
}

func (st *State) selectSignal() *ui.Signal[uint64] {
	if st.selectRev == nil {
		st.selectRev = ui.NewSignal(st.selectSeq)
	}
	return st.selectRev
}

func (st *State) locateSignal() *ui.Signal[uint64] {
	if st.locateRev == nil {
		st.locateRev = ui.NewSignal(st.locateSeq)
	}
	return st.locateRev
}

func (st *State) themeSignal() *ui.Signal[*ui.Theme] {
	if st.themeSig == nil {
		st.themeSig = ui.NewSignal(st.appearance.local.Theme)
	}
	return st.themeSig
}

func (st *State) hostWidthSignal() *ui.Signal[float32] {
	if st.hostWidthSig == nil {
		st.hostWidthSig = ui.NewSignal(st.hostWidth)
	}
	return st.hostWidthSig
}

func (st *State) setHostWidth(w float32) {
	if st == nil || st.hostWidth == w {
		return
	}
	st.hostWidth = w
	if st.hostWidthSig != nil {
		st.hostWidthSig.Set(w)
	}
}

func (st *State) setResolvedTheme(t *ui.Theme) {
	if st == nil {
		return
	}
	if st.themeSig != nil {
		st.themeSig.Set(t)
	}
}

// Wrap reports whether soft line wrapping is enabled.
func (st *State) Wrap() bool {
	if st == nil {
		return false
	}
	return st.wrapSignal().Get()
}

// SetWrap updates soft line wrapping reactively.
func (st *State) SetWrap(on bool) {
	if st == nil || st.wrap == on {
		return
	}
	st.wrap = on
	if st.wrapSig != nil {
		st.wrapSig.Set(on)
	}
}

// LineNumbers reports whether gutter line numbers are visible.
func (st *State) LineNumbers() bool {
	if st == nil {
		return false
	}
	return st.lineNumbersSignal().Get()
}

// SetLineNumbers updates gutter line-number visibility reactively.
func (st *State) SetLineNumbers(on bool) {
	if st == nil || st.lineNumbers == on {
		return
	}
	st.lineNumbers = on
	if st.lineNumbersSig != nil {
		st.lineNumbersSig.Set(on)
	}
}

// Collapsed reports whether the code body is collapsed when Collapsible is enabled.
func (st *State) Collapsed() bool {
	if st == nil {
		return false
	}
	return st.collapsedSignal().Get()
}

// SetCollapsed updates the collapsed presentation state reactively.
func (st *State) SetCollapsed(on bool) {
	if st == nil || st.collapsed == on {
		return
	}
	st.collapsed = on
	if st.collapsedSig != nil {
		st.collapsedSig.Set(on)
	}
}

// SetSource replaces the snapshot for this same reading object. It keeps raw
// byte selection positions (clamped on shortening) and scroll. Read-only
// snapshots do not accumulate an editable document's undo history.
func (st *State) SetSource(source string) {
	if st == nil {
		return
	}
	st.setSource(source, 0, true)
}

func (st *State) setSource(source string, prefixBytes int, notify bool) bool {
	kind := codeblockcore.ClassifySourceUpdate(st.ready, st.source, source, prefixBytes)
	if kind == codeblockcore.SourceUnchanged {
		return false
	}
	var selections []editor.Selection
	scroll := ui.Untrack(func() float64 { return st.view.ScrollY() })
	if kind != codeblockcore.SourceInitial {
		readers.Untrack(func() { selections = st.view.Selections() })
		for i := range selections {
			selections[i].Anchor = prefixBytes + st.rawOffset(selections[i].Anchor)
			selections[i].Head = prefixBytes + st.rawOffset(selections[i].Head)
		}
	}
	prefixLines := 0
	if kind != codeblockcore.SourceAppended || !st.appendLF(source[len(st.source):]) {
		prefixLines = st.resetSource(source, prefixBytes)
		st.sourceBuffer = weak.Make(st.view.Buffer)
	}
	st.source, st.ready = source, true
	st.bufferVersion = st.view.Buffer.Version()
	st.revision++
	switch kind {
	case codeblockcore.SourceUnrelated:
		if st.pendingScrollLine > 0 {
			scroll = 0
		}
		st.pendingScrollLine = 0
		st.pendingFollowEnd = false
		st.pulse.Clear()
	case codeblockcore.SourcePrefixed:
		st.pulse.Shift(prefixLines, st.lines)
		if st.pendingScrollLine > 0 && prefixLines > 0 {
			st.pendingScrollLine = min(st.pendingScrollLine+prefixLines, st.lines)
		}
	default:
		st.pulse.Shift(0, st.lines)
	}
	if len(selections) > 0 {
		for i := range selections {
			selections[i].Anchor = st.viewOffset(selections[i].Anchor)
			selections[i].Head = st.viewOffset(selections[i].Head)
		}
		st.view.SetSelections(selections...)
		if kind == codeblockcore.SourceUnrelated {
			// Clear any stale deferred ScrollTo reveal from the previous document.
			st.view.SetScrollY(scroll)
			st.restoreReadingScroll = false
		} else {
			st.readingScroll, st.restoreReadingScroll = scroll, true
		}
	} else if kind == codeblockcore.SourceUnrelated {
		st.view.SetScrollY(scroll)
		st.restoreReadingScroll = false
	}
	if notify && st.sourceRev != nil {
		st.sourceRev.Set(st.revision)
	}
	return true
}

// The native buffer normalizes CR and inherits the preceding line ending
// on append. Limit tail edits to complete UTF-8 in LF-only snapshots.
func (st *State) appendLF(tail string) bool {
	b := st.view.Buffer
	if b == nil || b != st.sourceBuffer.Value() || b.Version() != st.bufferVersion ||
		b.Modified() || b.CanUndo() || b.CanRedo() || b.LineEnding() != "\n" {
		return false
	}
	addedLines, ok := codeblockcore.AppendLFInfo(st.pureLF, st.validUTF8, tail)
	if !ok {
		return false
	}
	end := len(st.source)
	// The buffer can retain this edit long after the next snapshot arrives.
	b.EditRemote(editor.Edit{Start: end, End: end, Text: strings.Clone(tail)})
	b.MarkSaved()
	st.lines += addedLines
	return true
}

func (st *State) resetSource(source string, prefixBytes int) int {
	var meta codeblockcore.SourceMeta
	st.breaks, meta = codeblockcore.ScanSource(st.breaks, source, prefixBytes)
	st.lines, st.pureLF, st.validUTF8 = meta.Lines, meta.PureLF, meta.ValidUTF8
	if !st.ready || st.view.Buffer == nil {
		st.view = editor.State{
			Buffer:          editor.NewBuffer(source),
			ReadOnly:        true,
			NoFolding:       true,
			NoActiveLine:    true,
			NoIndentGuides:  true,
			NoScrollPastEnd: true,
			KeepScrollbars:  true,
			Whitespace:      editor.WhitespaceNone,
			Font:            editor.Font{Size: 13},
			LineHeight:      1.5,
			RenderFindBar:   st.renderFindBar,
			RenderGoToLine:  st.renderGoToLine,
		}
	} else {
		st.view.Buffer.Reset(source)
	}
	return meta.PrefixLines
}

func (st *State) atEnd() bool {
	if st == nil || !st.ready {
		return true
	}
	return codeblockcore.AtEnd(st.ready, st.view.LineTop(st.lines), st.view.ViewportHeight(), st.view.ScrollY())
}

func (st *State) hasTrailingEmptyLine() bool {
	return st != nil && codeblockcore.HasTrailingEmptyLine(st.source, st.lines)
}

func (st *State) hasSelection() bool {
	if st != nil && st.ready {
		var selections []editor.Selection
		readers.Untrack(func() { selections = st.view.Selections() })
		for _, sel := range selections {
			if sel.Anchor != sel.Head {
				return true
			}
		}
	}
	return false
}

// Source returns the exact supplied bytes, independently of normalized display,
// highlighting, selection, line numbers and collapse.
func (st *State) Source() string {
	if st == nil {
		return ""
	}
	_ = st.sourceSignal().Get()
	return st.source
}

func (st *State) sourceUntracked() string {
	if st == nil {
		return ""
	}
	return st.source
}

// Select uses original UTF-8 byte offsets. A CRLF is one display newline;
// offsets inside it resolve to that newline's start.
func (st *State) Select(start, end int) {
	if st == nil {
		return
	}
	if !st.ready {
		st.SetSource("")
	}
	st.restoreReadingScroll = false
	st.pendingScrollLine = 0
	st.pendingFollowEnd = false
	st.view.Select(st.viewOffset(start), st.viewOffset(end))
	st.selectSeq++
	if st.selectRev != nil {
		st.selectRev.Set(st.selectSeq)
	}
}

// SelectedSource exports original bytes for nonempty native selections, joined
// by LF between disjoint ranges. Native Ctrl+C/menu copy retain the SDK's LF
// selection semantics; use this method for exact original selection export.
func (st *State) SelectedSource() string {
	if st == nil {
		return ""
	}
	_ = st.sourceSignal().Get()
	_ = st.selectSignal().Get()
	if !st.ready {
		return ""
	}
	var parts []string
	for _, sel := range st.view.Selections() {
		start, end := min(sel.Anchor, sel.Head), max(sel.Anchor, sel.Head)
		if start != end {
			parts = append(parts, st.source[st.rawOffset(start):st.rawOffset(end)])
		}
	}
	return strings.Join(parts, "\n")
}

// ScrollTo reveals an original logical line, numbered from one, placing it near
// the upper third of the viewport (clamped at document boundaries) and triggering
// a brief locate highlight without selecting or activating another object.
func (st *State) ScrollTo(line int) {
	if st == nil || !st.ready {
		return
	}
	idx := codeblockcore.ClampLineIndex(line, st.lines)
	st.pulse.Trigger(idx)
	st.pendingScrollLine = idx + 1
	st.pendingFollowEnd = false
	if viewH := st.view.ViewportHeight(); viewH > 0 {
		st.applyUpperThirdScroll(idx, viewH)
	} else {
		st.view.ScrollTo(idx)
		st.readingScroll, st.restoreReadingScroll = st.view.ScrollY(), true
	}
	st.locateSeq++
	if st.locateRev != nil {
		st.locateRev.Set(st.locateSeq)
	}
}

func (st *State) applyUpperThirdScroll(idx int, viewH float64) {
	target := codeblockcore.UpperThirdScrollY(st.view.LineTop(idx), st.view.LineTop(st.lines), viewH)
	st.view.SetScrollY(target)
	st.readingScroll, st.restoreReadingScroll = st.view.ScrollY(), true
}

func (st *State) scrollToEnd() {
	if st == nil || !st.ready {
		return
	}
	st.pendingScrollLine = 0
	st.pendingFollowEnd = false
	st.pulse.Clear()
	if viewH := st.view.ViewportHeight(); viewH > 0 {
		st.view.SetScrollY(codeblockcore.EndScrollY(st.view.LineTop(st.lines), viewH))
	} else {
		st.view.ScrollTo(max(0, st.lines-1))
	}
	st.readingScroll, st.restoreReadingScroll = st.view.ScrollY(), true
	st.locateSeq++
	if st.locateRev != nil {
		st.locateRev.Set(st.locateSeq)
	}
}

func (st *State) rawOffset(offset int) int {
	return codeblockcore.RawOffset(len(st.source), st.breaks, offset)
}

func (st *State) viewOffset(offset int) int {
	return codeblockcore.ViewOffset(len(st.source), st.breaks, offset)
}

// ViewOffset maps a raw source byte offset (including CRLF) to the normalized editor buffer byte offset.
// Offsets outside the source clamp to its beginning or end.
func (st *State) ViewOffset(rawByte int) int {
	if st == nil {
		return 0
	}
	_ = st.sourceSignal().Get()
	return st.viewOffset(rawByte)
}

// RawOffset maps a normalized editor buffer byte offset back to the exact raw source byte offset.
// Offsets outside the normalized buffer clamp to its beginning or end.
func (st *State) RawOffset(viewByte int) int {
	if st == nil {
		return 0
	}
	_ = st.sourceSignal().Get()
	return st.rawOffset(viewByte)
}

// Editor returns the underlying native read-only editor state for selection and match queries.
func (st *State) Editor() *editor.State {
	if st == nil {
		return nil
	}
	if !st.ready {
		// Initialize the read-only view before a native query creates its buffer.
		st.SetSource("")
	}
	return &st.view
}

// ResolvedTheme returns the last resolved element theme applied to the code block chrome.
func (st *State) ResolvedTheme() *ui.Theme {
	if st == nil {
		return nil
	}
	return st.themeSignal().Get()
}

func swallowPanelNavKeys(k ui.KeyEvent) bool {
	// Let Escape and native find-step shortcuts bubble to the editor bar handler,
	// while keeping ordinary navigation keys out of the underlying read-only code.
	if k.Key == ui.KeyEscape && k.Mods == 0 {
		return false
	}
	if k.Key == ui.KeyF3 && (k.Mods == 0 || k.Mods == ui.Shift) {
		return false
	}
	if k.Key == ui.KeyG && (k.Mods == ui.Super || k.Mods == ui.Super|ui.Shift || k.Mods == ui.Ctrl || k.Mods == ui.Ctrl|ui.Shift) {
		return false
	}
	return true
}

func (st *State) renderFindBar(bar ui.Element, f *editor.FindBar) {
	st.activeFind = f
	ui.OnCleanup(func() {
		if st.activeFind == f {
			st.activeFind = nil
		}
	})
	ui.Box().Style(s.Width(s.Fill)).OnKey(swallowPanelNavKeys).Children(func() {
		codechrome.OverlayFindBar(bar, f, st.hostWidthSignal())
	})
}

func (st *State) renderGoToLine(bar ui.Element, g *editor.GoToLineBar) {
	st.activeGoToLine = g
	ui.OnCleanup(func() {
		if st.activeGoToLine == g {
			st.activeGoToLine = nil
		}
	})
	ui.Box().OnKey(swallowPanelNavKeys).Children(func() {
		codechrome.ReaderGoToLine(bar, g)
	})
}
