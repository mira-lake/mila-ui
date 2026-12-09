package markdown

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type tableFitState struct {
	source        string
	doc           *parser.Document
	cols          []int
	committedW    float32
	appliedMaxCol float32
	retriedWidth  float32
	retriedSource string
	shrinkEpoch   uint64
}

var nextMarkdownReaderID atomic.Uint64

// State belongs to one mounted reader/window. Native retains host link,
// image, extension and block callbacks. Do not copy this state after first use.
// The parser, selection and code caches stay in the keyed native view.
type State struct {
	instanceID     uint64
	find           readerFind
	Native         markdown.Options
	Scroll         ui.ScrollState
	key            markdownStyleKey
	local          theme.Appearance
	theme          *markdown.Theme
	effectiveTheme markdown.Theme
	tableFit       tableFitState
	code           codeblock.AppearanceState
	outline        outlineState
	focusRail      focusRailState
	copyCode       bool
	rawSource      string
	displaySource  string
	displayCached  bool
	lastOverflow   bool
}

func (s *State) renderSource(source string) string {
	if s.displayCached && s.rawSource == source {
		return s.displaySource
	}
	s.rawSource = source
	s.displaySource = collapseCJKSoftBreaks(source)
	s.displayCached = true
	return s.displaySource
}

func (s *State) stateID() string {
	if s.instanceID == 0 {
		s.instanceID = nextMarkdownReaderID.Add(1)
	}
	return strconv.FormatUint(s.instanceID, 16)
}

// MarkdownReaderOptions controls presentation, not transport or persistence.
// Streaming means more source may arrive; Revealed never confirms host completion.
// Paused flushes available text without reveal animation, preserving streaming
// syntax. Set it while a retained reader is hidden; it does not cancel host work.
// Theme is an optional native-theme snapshot; its zero fields use native defaults.
// Controls enables the code-wrap toggle. HideHeader suppresses header actions
// while leaving supported Find shortcuts available.
type MarkdownReaderOptions struct {
	Title, Label                                                  string
	Height, BodySize                                              float32
	Style                                                         codeblock.CodeStyle
	ColorMode                                                     codeblock.CodeColorMode
	Theme                                                         *markdown.Theme
	Streaming, Paused, Controls, CopySource, CopyCode, HideHeader bool
	TrackHeadings                                                 bool
	// FocusRail draws a quiet vertical indicator in the leading margin that
	// tracks the active top-level reading block as the document scrolls.
	FocusRail bool
	// ReduceMotion disables animated transitions for this reader, converging
	// with the system ReduceMotion preference.
	ReduceMotion bool
	// Find enables literal visible-text search when FindAvailable reports true.
	Find    bool
	Actions func()
}

type markdownStyleKey struct {
	codeFace  *ui.Theme
	body      float32
	custom    markdown.Theme
	hasCustom bool
}

// MarkdownReader composes the original native Markdown view and its code Body,
// keeping selection continuous across prose, lists, tables and code. Source is
// never formatted or rewritten. Host callbacks remain on Native; this component
// owns Native.Theme and installs a fence face only when CodeBlock is nil.
// Return is the current-build native Markdown element, for markdown.Revealed,
// source mapping and selection queries, not the surrounding frame. Keep a stable
// key, and independent state for catalog/module/detail owners. Passing a nil
// state returns an empty element.
func MarkdownReader(c *ui.Context, s *State, source string, o MarkdownReaderOptions) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	if !(o.Height > 0 && o.Height <= math.MaxFloat32) {
		o.Height = 0
	}
	windowHidden := c.WindowHidden()
	reduced := motion.Reduced(c, o.ReduceMotion)
	s.presentation(c, o)
	root := theme.WithAppearance(c, &s.local, nil).FillWidth().MinWidth(0).Background(ui.Transparent).Bind(&s.find.scope)
	mount.Bind(c, root, "reader", s, (*State).retire)
	active := !windowHidden && !root.IsDisabled()
	visible := root.Bounds().H > 0
	enabledFind := o.Find && FindAvailable() && !o.Streaming && !o.Paused && active
	s.findCommands(c, enabledFind, active && visible)
	indexedQuery := s.find.query
	s.configureFind(enabledFind)
	if o.TrackHeadings {
		s.outline.tracking = !windowHidden
		s.outline.reduceMotion = reduced
		if !active || !visible || o.Paused || o.Height <= 0 || s.outline.source != source {
			s.stopHeadingJump()
		} else if s.outline.pinned != "" && s.Scroll.Scrolling() && (reduced || c.Instant()) {
			s.setScrollPosition(0, s.outline.target)
		}
		s.outline.sourceChanged = s.outline.source != source
		if s.outline.sourceChanged {
			s.outline = outlineState{
				reduceMotion: reduced, source: source, revision: outlineRevision(source), sourceChanged: true,
				root: s.outline.root, markers: s.outline.markers, tracking: s.outline.tracking,
			}
			motion.RequestLayoutFrame(c)
		}
		s.outline.cursor = 0
	} else {
		s.releaseOutline()
	}
	if o.FocusRail {
		s.focusRail.beginSource(c, source, !windowHidden)
	} else {
		s.focusRail.disable()
	}
	if o.TrackHeadings || o.FocusRail {
		original := s.Native.Block
		s.Native.Block = func(c *ui.Context, d *parser.Document, i int) bool {
			handled := false
			if original != nil {
				handled = original(c, d, i)
			}
			if o.FocusRail {
				s.focusRail.trackBlock(c, d, i)
			}
			if !handled && o.TrackHeadings {
				s.outline.trackHeading(c, d, i)
			}
			return handled
		}
		defer func() { s.Native.Block = original }()
	}
	customMaxCol := s.key.hasCustom && s.key.custom.TableMaxColumn > 0
	if bounds := root.Bounds(); bounds.W > 0 && bounds.H > 0 {
		s.tableFit.committedW = bounds.W
	}
	displaySource := s.renderSource(source)
	overflows := o.Height > 0 && (s.Scroll.MaxY > 0.5 || s.Scroll.MaxX > 0.5)
	if overflows != s.lastOverflow {
		s.lastOverflow = overflows
		c.Invalidate()
	}
	if customMaxCol {
		s.tableFit.source = ""
		s.tableFit.doc = nil
		s.tableFit.cols = s.tableFit.cols[:0]
	} else {
		s.syncTableColumns(displaySource)
	}
	s.effectiveTheme = *s.theme
	var gutterW float32
	if o.FocusRail {
		gutterW += focusRailGutter
	}
	if o.Height > 0 && s.Scroll.MaxY > 0.5 {
		gutterW += s.scrollbarGutter()
	}
	if !customMaxCol && len(s.tableFit.cols) > 0 {
		availW := s.tableFit.committedW
		if availW <= 0 && active {
			availW, _ = c.Size()
		}
		availW = max(0, availW-gutterW)
		if availW > 0 {
			nextMaxCol := computeTableMaxColumn(availW, s.theme, s.tableFit.cols)
			// MyGo retains monotonic column widths on an open trailing table across
			// frames; bump the view epoch only when TableMaxColumn shrinks so the
			// table re-measures cleanly to the narrower column cap.
			if !o.Streaming && s.tableFit.appliedMaxCol > 0 && nextMaxCol < s.tableFit.appliedMaxCol {
				s.tableFit.shrinkEpoch++
			}
			s.effectiveTheme.TableMaxColumn = nextMaxCol
		}
		s.tableFit.appliedMaxCol = s.effectiveTheme.TableMaxColumn
		if active {
			services := c.Services()
			baseTheme := s.theme
			root.DrawOver(func(_ *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 || len(s.tableFit.cols) == 0 {
					return
				}
				if math.Abs(float64(r.W-s.tableFit.committedW)) <= 0.5 {
					return
				}
				s.tableFit.committedW = r.W
				nextAvail := max(0, r.W-gutterW)
				nextMaxCol := computeTableMaxColumn(nextAvail, baseTheme, s.tableFit.cols)
				if nextMaxCol == s.tableFit.appliedMaxCol {
					return
				}
				if s.tableFit.retriedWidth == r.W && s.tableFit.retriedSource == source {
					return
				}
				s.tableFit.retriedWidth = r.W
				s.tableFit.retriedSource = source
				services.Invalidate()
			})
		}
	} else {
		if customMaxCol {
			s.tableFit.appliedMaxCol = s.effectiveTheme.TableMaxColumn
		} else {
			s.tableFit.appliedMaxCol = 0
		}
		s.tableFit.retriedWidth = 0
		s.tableFit.retriedSource = ""
	}
	s.Native.Theme = &s.effectiveTheme
	s.copyCode = o.CopyCode
	if s.Native.CodeBlock == nil {
		s.Native.CodeBlock = s.fence
	}
	// Reveal is a caller-owned configuration, never copied with the Options map.
	reveal := s.Native.Reveal
	soft := readerReveal(reveal, s.local.Theme.Dark)
	s.Native.Reveal = &soft
	if o.Paused || windowHidden || reduced {
		s.Native.Reveal = &markdownStillReveal
	}
	defer func() { s.Native.Reveal = reveal }()
	if o.ColorMode == codeblock.CodeColorLight || o.ColorMode == codeblock.CodeColorDark {
		root.Background(s.local.Tokens().Surface.Canvas).Radius(theme.TokensOf(c).Radius.Card)
	}
	var view ui.Element
	root.Children(func() {
		if !o.HideHeader && (o.Title != "" || o.Controls || o.CopySource || enabledFind || o.Actions != nil) {
			markdownReaderHeader(c, s, source, o, enabledFind)
		}
		var findSlot ui.Element
		if enabledFind && s.find.session != nil {
			findSlot = ui.Column(c.Key("md-find-"+strconv.FormatUint(s.find.sessionGen, 16))).FillWidth().MinWidth(0).Padding(0, 0, 8)
		}
		body := func() {
			viewKey := "md-view-" + s.stateID() + "-" + strconv.FormatUint(s.tableFit.shrinkEpoch, 16)
			if o.Streaming {
				view = markdown.Stream(c.Key(viewKey), displaySource, &s.Native)
			} else {
				view = markdown.View(c.Key(viewKey), displaySource, &s.Native)
			}
			view.FillWidth().MinWidth(0)
			if o.FocusRail {
				view.PaddingStart(focusRailGutter)
			}
			if o.Height > 0 && s.Scroll.MaxY > 0.5 {
				view.PaddingEnd(s.scrollbarGutter())
			}
			if o.TrackHeadings || o.FocusRail {
				view.Bind(&s.outline.root)
				r := view.Bounds()
				if o.TrackHeadings && r != s.outline.signature {
					s.outline.signature = r
					motion.RequestLayoutFrame(c)
				}
				if o.FocusRail && (r.W != s.focusRail.signature.W || r.H != s.focusRail.signature.H) {
					s.focusRail.signature = r
					motion.RequestLayoutFrame(c)
				}
			}
			if s.find.returnFocus && !o.Paused && active && visible {
				s.find.native.focusReading(view)
				s.find.returnFocus = false
			}

			if o.Label != "" {
				view.Label(o.Label)
			}
		}
		ui.Column(c.Key("viewport-frame")).FillWidth().MinWidth(0).Children(func() {
			if o.Height > 0 {
				scroll := ui.Scroll(c.Key("viewport")).TrackScroll(&s.Scroll).FillWidth().MinWidth(0).Height(o.Height).ObserveInput(s.outlineInput).HandleInput(func(ev ui.InputEvent) bool { s.outlineInput(ev); return false })
				if overflows {
					scroll.KeepScrollbars(true)
				}
				scroll.Children(func() {
					body()
					if o.TrackHeadings && overflows {
						// Keep trailing lookahead space so jumping to the final section
						// brings its heading cleanly into the upper reading area.
						ui.Box(c.Key("lookahead")).Height(max(float32(0), o.Height*0.55)).AccessHidden(true)
					}
				})
			} else {
				ui.Column(c.Key("viewport")).FillWidth().MinWidth(0).Children(body)
			}
			if o.FocusRail {
				s.focusRail.renderOverlay(c, &s.outline.root, &s.Scroll, o.Height, active, visible, windowHidden, reduced, o.Paused)
			}
		})
		if findSlot.Valid() {
			findSlot.Children(func() { s.findBar(c, source, indexedQuery) })
		}
	})
	if o.TrackHeadings {
		s.finishHeadingMarkers()
	}
	if o.TrackHeadings || o.FocusRail {
		afterReaderLayout(c, s)
	}
	return view
}

func (s *State) syncTableColumns(source string) {
	if s.tableFit.source == source {
		return
	}
	prevSource := s.tableFit.source
	s.tableFit.source = source
	s.tableFit.cols = s.tableFit.cols[:0]
	if !strings.Contains(source, "|") {
		s.tableFit.doc = nil
		return
	}
	if s.tableFit.doc == nil || prevSource == "" || !strings.HasPrefix(source, prevSource) {
		s.tableFit.doc = parser.New(parser.Default)
	}
	s.tableFit.doc.Set(source)
	doc := s.tableFit.doc
	for i := 0; i < doc.Len(); i++ {
		b := doc.Block(i)
		if b.Kind == parser.Table {
			if n := len(b.Align); n > 0 && !slices.Contains(s.tableFit.cols, n) {
				s.tableFit.cols = append(s.tableFit.cols, n)
			}
			if b.Next > i {
				i = b.Next - 1
			}
		}
	}
}

func computeTableMaxColumn(availW float32, th *markdown.Theme, colCounts []int) float32 {
	base := float32(24)
	if th != nil && th.TableMaxColumn > 0 {
		base = th.TableMaxColumn
	}
	if !(availW > 0) || len(colCounts) == 0 {
		return base
	}
	fontSize := float32(14)
	padEm := float32(0.6)
	if th != nil {
		if th.FontSize > 0 {
			fontSize = th.FontSize
		}
		if th.TableCellPadding[0] > 0 {
			padEm = th.TableCellPadding[0]
		}
	}
	padX := padEm * fontSize
	const minReadableColEm = float32(7)
	targetCols := 0
	for _, cols := range colCounts {
		if cols <= 0 {
			continue
		}
		perColEm := ((availW-2)/float32(cols) - 2*padX - 1) / fontSize
		if perColEm >= minReadableColEm && cols > targetCols {
			targetCols = cols
		}
	}
	if targetCols == 0 {
		return min(base, minReadableColEm)
	}
	fitEm := ((availW-2)/float32(targetCols) - 2*padX - 1) / fontSize
	fitEm = float32(math.Floor(float64(fitEm*4))) / 4
	return max(minReadableColEm, min(base, fitEm))
}

func (s *State) scrollbarGutter() float32 {
	trackW := float32(0)
	if s.local.Theme != nil {
		trackW = s.local.Theme.ScrollbarStyle.TrackWidth
	}
	if trackW <= 0 {
		trackW = 10
	}
	return max(float32(12), trackW+4)
}

func (s *State) retire() {
	s.releaseOutline()
	s.focusRail.retire()
	s.find.close(false)
	s.find.native = nativeFind{}
	s.configureFind(false)
	s.tableFit = tableFitState{}
}

var markdownStillReveal = markdown.Reveal{Unit: markdown.AtOnce, Fade: -1}

func markdownReaderHeader(c *ui.Context, s *State, source string, o MarkdownReaderOptions, enabledFind bool) {
	tok := theme.TokensOf(c)
	ui.Row(c.Key("header")).FillWidth().MinWidth(0).MinHeight(32).Padding(0, 0, 16).Gap(6).AlignItems(ui.Center).Children(func() {
		if o.Title != "" {
			ui.Icon(c, icons.FileText()).Size(14, 14).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
			ui.Text(c, o.Title).FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(o.Title)
		} else {
			ui.Spacer(c)
		}
		if o.Actions != nil {
			ui.Row(c.Key("host")).Gap(4).Children(func() { o.Actions() })
		}
		if enabledFind {
			codechrome.QuietTool(c.Key("md-find-btn-"+s.stateID()), i18n.Text(c, "markdownFind", nil), icons.Search()).Checked(s.find.session != nil).OnClick(func() {
				if s.find.session != nil {
					s.find.close(true)
				} else {
					s.find.show(c)
				}
			})
		}
		if o.Controls {
			b := codechrome.QuietTool(c.Key("wrap"), i18n.Text(c, "markdownWrapCode", nil), icons.WrapText()).Checked(s.Native.WrapCode)
			if s.Native.WrapCode && !b.IsDisabled() {
				b.Background(tok.Selection.Surface).TextColor(tok.Action.InlineText)
				if tok.Mode == theme.AppearanceBlack || tok.HighContrast {
					b.BorderColor(tok.Selection.Border)
				}
			}
			b.OnClick(func() { s.Native.WrapCode = !s.Native.WrapCode })
		}
		if o.CopySource {
			// The same header can receive another reader with identical text.
			codechrome.CopyTool(c.Key("md-copy-"+s.stateID()), source, func() string { return source }, "markdownCopySource", "markdownCopiedSource", "")
		}
	})
}

func (s *State) presentation(c *ui.Context, o MarkdownReaderOptions) {
	parent := c.Theme()
	app, syntax := s.code.Resolve(c, o.Style, o.ColorMode, nil)
	codeFace := app.Theme
	s.local.Overlay = app.Overlay
	typ := app.Tokens().Typography
	body := o.BodySize
	if !(body > 0 && body <= math.MaxFloat32) {
		body = typ.ReadingSize
	}
	key := markdownStyleKey{codeFace: codeFace, body: body}
	if o.Theme != nil {
		key.custom, key.hasCustom = finiteMarkdownTheme(*o.Theme), true
	}
	if s.theme != nil && key == s.key {
		return
	}

	canvas := parent
	if parent.Dark != codeFace.Dark {
		canvas = theme.NewAppearance(app.Options).Theme
	}
	face := codeblock.ApplyFace(canvas, codeblock.CodeStyleMila, codeFace.Dark)
	face.Background = canvas.Background
	face.Font, face.FontSize, face.Radius, face.Spacing = codeFace.Font, codeFace.FontSize, codeFace.Radius, codeFace.Spacing
	face.TooltipDelay, face.ScrollbarWidth, face.ScrollbarStyle = codeFace.TooltipDelay, codeFace.ScrollbarWidth, codeFace.ScrollbarStyle
	s.local = app
	s.local.Theme = face
	tok := s.local.Tokens()
	th := markdown.DefaultTheme(face)
	th.Font, th.CodeFont = typ.ReadingFont, typ.MonoFont
	applyReadingTypography(th, body)
	codeEdge := app.Tokens().Border.Base
	th.CodeBlockBackground, th.CodeBlockBorder, th.CodeBlockRadius, th.CodeBlockPadding = syntax.Background, codeEdge, tok.Radius.Card, 12.0/14
	th.CodeColors = syntax
	th.CodeBackground = tok.Surface.Inset
	th.TableHeader = tok.Surface.Base
	if key.hasCustom {
		*th = key.custom
		if th.FontSize <= 0 {
			th.FontSize = body
		}
		if th.CodeColors == nil {
			th.CodeColors = syntax
		}
		// The native view fills other zero theme values. Fence chrome uses
		// these same explicit defaults, not transparent zero colors.
		if th.CodeBlockBackground == (ui.Color{}) {
			th.CodeBlockBackground = syntax.Background
		}
		if th.CodeBlockBorder == (ui.Color{}) {
			th.CodeBlockBorder = codeEdge
		}
		if th.CodeBlockRadius <= 0 {
			th.CodeBlockRadius = tok.Radius.Card
		}
	}
	s.key, s.theme = key, th
}

// finiteMarkdownTheme keeps invalid overrides out of both native typography
// and the comparable appearance key. Zero lets the native theme fill defaults.
func finiteMarkdownTheme(th markdown.Theme) markdown.Theme {
	normalize := func(values ...*float32) {
		for _, value := range values {
			if !(*value >= -math.MaxFloat32 && *value <= math.MaxFloat32) {
				*value = 0
			}
		}
	}
	normalize(
		&th.FontSize, &th.LineHeight, &th.CodeLineHeight, &th.CodeSize,
		&th.BlockSpacing, &th.ItemSpacing, &th.ListIndent, &th.QuoteBarWidth,
		&th.CodeBlockRadius, &th.CodeBlockPadding, &th.TableCellPadding[0],
		&th.TableCellPadding[1], &th.TableMaxColumn,
	)
	for i := range th.Headings {
		heading := &th.Headings[i]
		normalize(&heading.Size, &heading.Top, &heading.Bottom)
	}
	return th
}

func (s *State) fence(c *ui.Context, b *markdown.CodeBlockView) {
	th := s.theme
	var label string
	if b.Language == "" {
		label = i18n.Text(c, "markdownFenceLabel", nil)
	} else {
		label = i18n.Text(c, "markdownFenceLanguage", map[string]any{"language": b.Language})
	}
	ui.Column(c).Role(ui.RoleGroup).Label(label).FillWidth().MinWidth(0).Background(th.CodeBlockBackground).Border(1, th.CodeBlockBorder).Radius(th.CodeBlockRadius).Clip().Children(func() {
		if b.Language != "" || s.copyCode {
			ui.Row(c).FillWidth().MinWidth(0).MinHeight(28).Padding(2, 12, 0).Gap(6).AlignItems(ui.Center).Children(func() {
				label := b.Language
				if label == "" {
					label = i18n.Text(c, "codeBlockPlain", nil)
				}
				ui.Text(c, label).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(theme.TokensOf(c).Text.Muted).Unselectable().Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
				if s.copyCode {
					b.CopyButton(c).KeepFocus()
				}
			})
		}
		b.Body(c)
	})
}
