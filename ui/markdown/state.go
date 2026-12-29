package markdown

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type tableFitState struct {
	ext        parser.Extensions
	source     string
	cols       []int
	committedW float32
}

type focusBlockSnap struct {
	block FocusBlock
	ok    bool
}

type focusRangeSnap struct {
	top    float32
	height float32
	ok     bool
}

type findColorPair struct {
	match   s.Color
	current s.Color
}

// State owns retained reader presentation, scroll, find, heading outline, and
// focus-rail state for one mounted Reader. Its zero value is ready to
// use and safe to inspect outside a window. Do not copy State after first use.
//
// Host callbacks (OnLink, LinkMenu, Preview, OnTask, Resolve, CodeLink,
// Anchor, AnchorBlock, LoadImage, CodeBlock, Code, Math, InlineMath, HTML,
// Block, Reveal, Extensions, ShareSelection) remain on Native. Reader
// manages Native.Theme and synchronizes Native.WrapCode with WrapCode.
// Custom blocks inherit the reading surface's decoration color on OLED.
// Set style.DecorationColor on embedded text to use a different line color.
type State struct {
	// Native retains host Markdown callbacks and parser/reveal configuration.
	Native nativemd.Options

	scroll  *ui.ScrollState
	wrapSig *ui.Signal[bool]

	styleSig         *ui.Signal[codeblock.CodeStyle]
	styleSet         bool
	colorModeSig     *ui.Signal[codeblock.CodeColorMode]
	colorModeSet     bool
	focusRailSig     *ui.Signal[bool]
	focusRailSet     bool
	viewSig          *ui.Signal[*nativemd.ViewElement]
	resolvedThemeSig *ui.Signal[*ui.Theme]
	nativeRevSig     *ui.Signal[uint64]
	copyRetireSig    *ui.Signal[uint64]

	headingsSig   *ui.Signal[*[]Heading]
	navHeadingSig *ui.Signal[string]
	focusBlockSig *ui.Signal[*focusBlockSnap]
	focusRangeSig *ui.Signal[*focusRangeSnap]

	findOpenSig    *ui.Signal[bool]
	findSessionSig *ui.Signal[uint64]
	findQuerySig   *ui.Signal[string]
	findCountSig   *ui.Signal[int]
	findCurrentSig *ui.Signal[int]
	findColorsSig  *ui.Signal[*findColorPair]

	code           codeblock.AppearanceState
	local          theme.Appearance
	key            markdownStyleKey
	theme          *nativemd.Theme
	effectiveTheme nativemd.Theme
	tableFit       tableFitState

	rawSource            string
	parsed, beforeBreaks *parser.Document
	joinProbe            *parser.Document
	displayExt           parser.Extensions
	preserveBreaks       bool
	displaySource        string
	joinedLines          []int
	displayCached        bool
	revealWhole          bool

	streamingActive bool
	anchorRev       uint64
	pendingAnchor   string

	outline   outlineState
	focusRail focusRailState
	find      readerFind

	activeCleanup func(*readerHandoff)
	keyDispatches int
}

func (st *State) renderSource(source string) string {
	ext := st.extensions()
	if st.displayExt != ext || st.preserveBreaks != st.Native.PreserveLineBreaks {
		st.displayCached = false
		st.displayExt, st.preserveBreaks = ext, st.Native.PreserveLineBreaks
	}
	if st.displayCached && st.rawSource == source {
		return st.displaySource
	}
	if !strings.HasPrefix(source, st.rawSource) {
		st.parsed, st.beforeBreaks, st.joinProbe = nil, nil, nil
		st.joinedLines = nil
	}
	st.rawSource = source
	st.revealWhole = false
	guarded := st.guardDepth(source)
	st.joinedLines = st.joinedLines[:0]
	st.displaySource = guarded
	if !st.preserveBreaks {
		if joined := st.collapseCJKSoftBreaks(guarded, guarded == source); joined != guarded {
			st.displaySource = joined
		}
	}
	st.displayCached = true
	return st.displaySource
}

func (st *State) extensions() parser.Extensions {
	if st.Native.Extensions == 0 {
		return parser.Default
	}
	return st.Native.Extensions
}

// Keep the guarded and displayed prefixes separate once a break was removed.
func (st *State) document(source string) *parser.Document {
	if d := st.beforeBreaks; d != nil && d.Extensions() == st.extensions() && d.Source() == source {
		return d
	}
	return st.parsePrefix(&st.parsed, source)
}

func (st *State) parsePrefix(slot **parser.Document, source string) *parser.Document {
	ext := st.extensions()
	if *slot == nil || (*slot).Extensions() != ext {
		*slot = parser.New(ext)
	}
	(*slot).Set(source)
	return *slot
}

func (st *State) copyRetireSignal() *ui.Signal[uint64] {
	if st.copyRetireSig == nil {
		st.copyRetireSig = ui.NewSignal(uint64(0))
	}
	return st.copyRetireSig
}

func (st *State) retireAllCopyTools() {
	if st == nil || st.copyRetireSig == nil {
		return
	}
	st.copyRetireSig.Set(st.copyRetireSig.Peek() + 1)
}

// Scroll returns the reader's lazily allocated native scroll state.
// Safe to call before mount or outside a window; returns nil on a nil receiver.
func (st *State) Scroll() *ui.ScrollState {
	if st == nil {
		return nil
	}
	if st.scroll == nil {
		st.scroll = ui.NewScrollState()
	}
	return st.scroll
}

func (st *State) wrapSignal() *ui.Signal[bool] {
	if st.wrapSig == nil {
		st.wrapSig = ui.NewSignal(st.Native.WrapCode)

	}
	return st.wrapSig
}

// WrapCode reports whether code fences soft-wrap instead of scrolling sideways.
// Reading WrapCode inside a reactive binding subscribes to changes.
func (st *State) WrapCode() bool {
	if st == nil {
		return false
	}
	return st.wrapSignal().Get()
}

// SetWrapCode toggles soft wrapping for code fences and synchronizes Native.WrapCode.
func (st *State) SetWrapCode(wrap bool) {
	if st == nil {
		return
	}
	st.Native.WrapCode = wrap
	sig := st.wrapSignal()
	if sig.Peek() != wrap {
		sig.Set(wrap)
	}
}

// The first override replaces the mount option even when the signal
// already holds the requested zero value.
func setOptionOverride[T comparable](sig *ui.Signal[T], set *bool, v T) {
	first := !*set
	*set = true
	if sig.Peek() != v {
		sig.Set(v)
	} else if first {
		sig.Notify()
	}
}

func (st *State) styleSignal() *ui.Signal[codeblock.CodeStyle] {
	if st.styleSig == nil {
		st.styleSig = ui.NewSignal(codeblock.CodeStyleAuto)
	}
	return st.styleSig
}

func (st *State) effectiveStyle(fallback codeblock.CodeStyle) codeblock.CodeStyle {
	v := st.styleSignal().Get()
	if st.styleSet {
		return v
	}
	return fallback
}

// Style returns the syntax style currently configured on State.
// Reading Style inside a reactive binding subscribes to changes.
func (st *State) Style() codeblock.CodeStyle {
	if st == nil {
		return codeblock.CodeStyleAuto
	}
	return st.styleSignal().Get()
}

// SetStyle updates the code fence syntax style for the mounted reader.
func (st *State) SetStyle(style codeblock.CodeStyle) {
	if st == nil {
		return
	}
	setOptionOverride(st.styleSignal(), &st.styleSet, style)
}

func (st *State) colorModeSignal() *ui.Signal[codeblock.CodeColorMode] {
	if st.colorModeSig == nil {
		st.colorModeSig = ui.NewSignal(codeblock.CodeColorAuto)
	}
	return st.colorModeSig
}

func (st *State) effectiveColorMode(fallback codeblock.CodeColorMode) codeblock.CodeColorMode {
	v := st.colorModeSignal().Get()
	if st.colorModeSet {
		return v
	}
	return fallback
}

// ColorMode returns the color mode override currently configured on State.
// Reading ColorMode inside a reactive binding subscribes to changes.
func (st *State) ColorMode() codeblock.CodeColorMode {
	if st == nil {
		return codeblock.CodeColorAuto
	}
	return st.colorModeSignal().Get()
}

// SetColorMode updates the color mode override for the mounted reader.
func (st *State) SetColorMode(mode codeblock.CodeColorMode) {
	if st == nil {
		return
	}
	setOptionOverride(st.colorModeSignal(), &st.colorModeSet, mode)
}

func (st *State) focusRailSignal() *ui.Signal[bool] {
	if st.focusRailSig == nil {
		st.focusRailSig = ui.NewSignal(false)
	}
	return st.focusRailSig
}

func (st *State) effectiveFocusRail(fallback bool) bool {
	v := st.focusRailSignal().Get()
	if st.focusRailSet {
		return v
	}
	return fallback
}

// FocusRail reports whether the leading focus-rail reading indicator is enabled.
// Reading FocusRail inside a reactive binding subscribes to changes.
func (st *State) FocusRail() bool {
	if st == nil {
		return false
	}
	return st.focusRailSignal().Get()
}

// SetFocusRail enables or disables the leading focus-rail indicator without
// remounting the reader or losing scroll position.
func (st *State) SetFocusRail(enabled bool) {
	if st == nil {
		return
	}
	setOptionOverride(st.focusRailSignal(), &st.focusRailSet, enabled)
}

func (st *State) viewSignal() *ui.Signal[*nativemd.ViewElement] {
	if st.viewSig == nil {
		st.viewSig = ui.NewSignal[*nativemd.ViewElement](nil)
	}
	return st.viewSig
}

func (st *State) setMountedView(v *nativemd.ViewElement) {
	sig := st.viewSignal()
	if sig.Peek() != v {
		sig.Set(v)
	}
}

// View returns the currently mounted native Markdown ViewElement, or nil when
// unmounted. Reading View inside a reactive binding subscribes to mount changes.
func (st *State) View() *nativemd.ViewElement {
	if st == nil {
		return nil
	}
	return st.viewSignal().Get()
}

// Revealed reports whether the mounted reader shows all of its currently
// supplied source and has finished any streaming reveal fade.
// Reading Revealed inside a reactive binding subscribes to reveal progress.
func (st *State) Revealed() bool {
	if st == nil {
		return false
	}
	v := st.viewSignal().Get()
	if v == nil {
		return false
	}
	if r := v.Revealed(); r != nil {
		return r.Get()
	}
	return false
}

func revealing(v *nativemd.ViewElement) bool {
	return v.Revealed() != nil && !v.Revealed().Peek()
}

// ScrollToAnchor scrolls the mounted reader to the heading or AnchorBlock
// identified by name (with or without leading "#"). Returns false if unmounted
// or if no matching anchor exists in the current document.
//
// While streaming or revealing text, an unmatched anchor is retried only
// within the same document; replacing the document, finishing the final reveal,
// pausing, hiding, or scrolling manually cancels any pending retry so an old
// anchor cannot jump a later document.
func (st *State) ScrollToAnchor(name string) bool {
	if st == nil {
		return false
	}
	v := st.viewSignal().Peek()
	if v == nil {
		return false
	}
	st.stopHeadingJump()
	st.clearPendingAnchor()
	if name == "" || name == "#" {
		v.ScrollToAnchor("")
		return false
	}
	rev := st.anchorRev
	found := st.tryAnchor(v, name)
	if !found && rev == st.anchorRev && st.viewSignal().Peek() == v && (st.streamingActive || revealing(v)) {
		st.pendingAnchor = name
	}
	return found
}

// The reader owns retries. A native miss otherwise survives source replacement.
// AnchorBlock may synchronously unmount this view or issue a newer request.
func (st *State) tryAnchor(v *nativemd.ViewElement, name string) bool {
	if v.ScrollToAnchor(name) {
		return true
	}
	if st.viewSignal().Peek() == v && v.Valid() {
		v.ScrollToAnchor("")
	}
	return false
}

func (st *State) clearPendingAnchor() {
	if st == nil {
		return
	}
	st.anchorRev++
	st.pendingAnchor = ""
}

func (st *State) resolvedThemeSignal() *ui.Signal[*ui.Theme] {
	if st.resolvedThemeSig == nil {
		st.resolvedThemeSig = ui.NewSignalFunc[*ui.Theme](nil, paintutil.SameTheme)
	}
	return st.resolvedThemeSig
}

func (st *State) setResolvedTheme(t *ui.Theme) {
	sig := st.resolvedThemeSignal()
	if !paintutil.SameTheme(sig.Peek(), t) {
		sig.Set(t)
	}
}

// ResolvedTheme returns the resolved appearance theme currently applied to the
// reader, or nil before first mount or while unmounted. Reading ResolvedTheme
// inside a reactive binding subscribes to theme changes.
func (st *State) ResolvedTheme() *ui.Theme {
	if st == nil {
		return nil
	}
	return st.resolvedThemeSignal().Get()
}

func (st *State) headingsSignal() *ui.Signal[*[]Heading] {
	if st.headingsSig == nil {
		st.headingsSig = ui.NewSignal[*[]Heading](nil)
	}
	return st.headingsSig
}

func (st *State) navHeadingSignal() *ui.Signal[string] {
	if st.navHeadingSig == nil {
		st.navHeadingSig = ui.NewSignal("")
	}
	return st.navHeadingSig
}

func (st *State) focusBlockSignal() *ui.Signal[*focusBlockSnap] {
	if st.focusBlockSig == nil {
		st.focusBlockSig = ui.NewSignal(&focusBlockSnap{})
	}
	return st.focusBlockSig
}

func (st *State) focusRangeSignal() *ui.Signal[*focusRangeSnap] {
	if st.focusRangeSig == nil {
		st.focusRangeSig = ui.NewSignal(&focusRangeSnap{})
	}
	return st.focusRangeSig
}

func (st *State) findOpenSignal() *ui.Signal[bool] {
	if st.findOpenSig == nil {
		st.findOpenSig = ui.NewSignal(false)
	}
	return st.findOpenSig
}

func (st *State) findSessionSignal() *ui.Signal[uint64] {
	if st.findSessionSig == nil {
		st.findSessionSig = ui.NewSignal(st.find.sessionGen)
	}
	return st.findSessionSig
}

func (st *State) findQuerySignal() *ui.Signal[string] {
	if st.findQuerySig == nil {
		st.findQuerySig = ui.NewSignal("")
	}
	return st.findQuerySig
}

func (st *State) findCountSignal() *ui.Signal[int] {
	if st.findCountSig == nil {
		st.findCountSig = ui.NewSignal(0)
	}
	return st.findCountSig
}

func (st *State) findCurrentSignal() *ui.Signal[int] {
	if st.findCurrentSig == nil {
		st.findCurrentSig = ui.NewSignal(0)
	}
	return st.findCurrentSig
}

func (st *State) findColorsSignal() *ui.Signal[*findColorPair] {
	if st.findColorsSig == nil {
		st.findColorsSig = ui.NewSignal(&findColorPair{})
	}
	return st.findColorsSig
}

// FindOpen reports whether the in-document find bar is currently open.
func (st *State) FindOpen() bool {
	if st == nil {
		return false
	}
	return st.findOpenSignal().Get()
}

// SetFindOpen opens or closes the in-document find bar. Opening only takes
// visible effect while the reader has Find enabled and is not streaming,
// paused, disabled, or hidden.
func (st *State) SetFindOpen(open bool) {
	if st == nil {
		return
	}
	sig := st.findOpenSignal()
	if open {
		if !sig.Peek() || st.find.sessionGen == 0 {
			st.find.sessionGen++
			st.findSessionSignal().Set(st.find.sessionGen)
		}
		if !sig.Peek() {
			sig.Set(true)
		}
		return
	}
	if sig.Peek() {
		sig.Set(false)
	}

}

// FindQuery returns the current literal search query.
func (st *State) FindQuery() string {
	if st == nil {
		return ""
	}
	return st.findQuerySignal().Get()
}

// SetFindQuery updates the literal search query.
func (st *State) SetFindQuery(query string) {
	if st == nil {
		return
	}
	sig := st.findQuerySignal()
	if sig.Peek() != query {
		sig.Set(query)
	}
}

// FindCount returns the total number of visible literal matches for the active
// find query, or 0 when find is closed or has no hits.
func (st *State) FindCount() int {
	if st == nil {
		return 0
	}
	return st.findCountSignal().Get()
}

// FindCurrent returns the 1-based ordinal of the active find match, or 0 when
// find is closed or has no hits.
func (st *State) FindCurrent() int {
	if st == nil {
		return 0
	}
	return st.findCurrentSignal().Get()
}

// FindColors returns the resolved background fills used to highlight
// non-current and current find matches in the reader's active appearance.
// Over text already painted, opaque fills are replaced by outlines.
func (st *State) FindColors() (matchColor, currentColor s.Color) {
	if st == nil {
		return s.Color{}, s.Color{}
	}
	pair := st.findColorsSignal().Get()
	return pair.match, pair.current
}

func (st *State) nativeRevSignal() *ui.Signal[uint64] {
	if st.nativeRevSig == nil {
		st.nativeRevSig = ui.NewSignal[uint64](0)
	}
	return st.nativeRevSig
}

// Refresh applies post-mount changes made directly to Native fields (such as
// Extensions, Block, CodeBlock, OnLink, or Reveal) to the mounted reader.
// Safe to call when nil or outside a window.
func (st *State) Refresh() {
	if st == nil {
		return
	}
	st.stopHeadingJump()
	st.SetWrapCode(st.Native.WrapCode)
	sig := st.nativeRevSignal()
	sig.Set(sig.Peek() + 1)
}

// Reset detaches mounted reader runtime references, stops active timers and
// animation loops, and resets transient find, outline, table-fit, and
// focus-rail state while keeping the state reusable on subsequent mounts. Safe
// on a nil receiver and idempotent.
func (st *State) Reset() {
	if st == nil {
		return
	}
	if fn := st.activeCleanup; fn != nil {
		st.activeCleanup = nil
		fn(nil)
	}
	st.retire()
}

func (st *State) retire() {
	if st == nil {
		return
	}
	st.retireAllCopyTools()
	st.setMountedView(nil)
	st.setResolvedTheme(nil)
	st.releaseOutline()
	st.focusRail.retire(st.focusBlockSig, st.focusRangeSig)
	st.find.retire(st)
	st.tableFit = tableFitState{}
	st.parsed, st.beforeBreaks, st.joinProbe = nil, nil, nil
	st.rawSource = ""
	st.displaySource = ""
	st.joinedLines = nil
	st.displayCached = false
	st.revealWhole = false
	st.streamingActive = false
	st.clearPendingAnchor()
	st.local = theme.Appearance{}
	st.key = markdownStyleKey{}
	st.theme = nil
	st.effectiveTheme = nativemd.Theme{}
	st.code = codeblock.AppearanceState{}
}
