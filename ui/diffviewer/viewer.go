package diffviewer

import (
	"fmt"
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options configures the frame around a retained native DiffState.
// Old and New titles describe the comparison, not fixed-width split headers.
// CopyNew exports the current native buffer (normalized LF), not disk bytes or
// a generated patch. Actions is a current-build slot for host-owned commands.
type Options struct {
	Title, OldTitle, NewTitle                 string
	Height                                    float32
	Style                                     codeblock.CodeStyle
	ColorMode                                 codeblock.CodeColorMode
	Theme                                     *editor.Theme
	Controls, CopyNew, HideHeader, HideStatus bool
	// Frameless omits the outer card border and corner radius so DiffViewer
	// embeds edge-to-edge inside continuous multi-file streams.
	Frameless bool
	// ShowScopeContext displays a muted monospace scope hint on the trailing
	// side of unmodified-lines separator pills when Header is present or an
	// unexpanded gap uniquely matches a hunk in New. Ambiguous or partially
	// expanded gaps omit the hint.
	ShowScopeContext bool
	// ReduceMotion disables optional control transitions in addition to window preferences.
	ReduceMotion bool
	Actions      func()
}

type diffViewerLocal struct {
	appearance               codeblock.AppearanceState
	diffBase                 *editor.Theme
	diffSyntax               *editor.Theme
	diffEditable             bool
	diffLayout               editor.DiffLayout
	diffIndicators           editor.DiffIndicators
	diffWordTint             ui.Color
	owner                    *editor.DiffState
	old, new                 *editor.Buffer
	newCopyGen               uint64
	oldVersion, newVersion   uint64
	hunks                    []editor.DiffHunk
	count, added, deleted    int
	statsCached              bool
	statsEditable            bool
	attached                 bool
	comparing                bool
	hunkIndex                int
	hunk                     editor.DiffHunk
	hunkActions              *editor.DiffHunkActions
	hunkOldVer, hunkNewVer   uint64
	hunkLayout               editor.DiffLayout
	hunkEditable             bool
	hunkGrace                overlay.LeaveGrace
	hunkClear                bool
	annHeights               map[diffAnnotationKey]float64
	scopeOldVer, scopeNewVer uint64
	scopeCtx                 int
	scopeCached              bool
	anyGapExpanded           bool
	scopeAllGaps             []scopeGapSpan
	scopeHints               map[int]scopeGapHint
	sepInitialized           bool
	sepLayout                editor.DiffLayout
	sepExpandAll             bool
	sepContextLines          int
	sepTransition            bool
	sepExpandedThisBuild     bool
	sepSyncRequested         bool
	splitWordValid           bool
	splitWordKey             splitWordCacheKey
	splitWordPairs           map[splitWordPairKey]splitWordLineCache
}

type scopeGapSpan struct {
	firstHidden int
	lastHidden  int
}

type scopeGapHint struct {
	hint        string
	firstHidden int
	lastHidden  int
}

type diffSepGapLocal struct {
	oldVer, newVer uint64
	ctx            int
	initialLines   int
	initialized    bool
}

func (l *diffViewerLocal) clearHunkBar() {
	l.hunkIndex = -1
	l.hunk = editor.DiffHunk{}
	l.hunkActions = nil
	l.hunkClear = false
	l.hunkGrace.Reset()
}

func (l *diffViewerLocal) syncOwner(s *editor.DiffState) {
	sameBuffers := l.old == s.Old && l.new == s.New
	sameOwner := l.owner == s
	if sameOwner && !sameBuffers {
		s.SetSelectedLines(editor.DiffLineRange{}, false)
		s.SetScrollY(0)
	}
	if !sameOwner || !sameBuffers {
		l.statsCached = false
		l.attached = false
		l.comparing = false
		l.hunks = nil
		l.count, l.added, l.deleted = 0, 0, 0
		clear(l.annHeights)
		l.scopeCached = false
		l.anyGapExpanded = false
		l.scopeAllGaps = nil
		clear(l.scopeHints)
		l.sepInitialized = false
		l.sepTransition = false
		l.sepExpandedThisBuild = false
		l.sepSyncRequested = false
		l.splitWordValid = false
		clear(l.splitWordPairs)
		l.clearHunkBar()
	}
	if l.new != s.New {
		l.newCopyGen++
	}
	l.owner, l.old, l.new = s, s.Old, s.New
}

func (l *diffViewerLocal) updateStats(s *editor.DiffState, stats bool) {
	if !stats {
		return
	}
	if s.Comparing() {
		l.comparing = true
		l.statsCached = false
		l.hunks = nil
		l.count, l.added, l.deleted = 0, 0, 0
		return
	}
	oldVersion, newVersion := s.Old.Version(), s.New.Version()
	if l.statsCached && !l.comparing && l.oldVersion == oldVersion && l.newVersion == newVersion && l.statsEditable == s.Editable {
		return
	}
	l.hunks = s.Hunks()
	l.count = len(l.hunks)
	l.added, l.deleted = s.Stats()
	l.oldVersion, l.newVersion = oldVersion, newVersion
	l.statsEditable = s.Editable
	l.statsCached = true
	l.comparing = false
}

// DiffViewer uses MyGo's split/unified diff, editing, folding, alignment and
// virtualization. Keep s and its buffers outside View, with one stable keyed
// native owner per mounted surface. It does not reset buffers, export a patch,
// save files or stage Git changes. Set native options/callbacks on s directly.
// The returned element is the native diff container, not a focusable text field.
// A buffer replacement followed by LineTop or SetScrollY outside a build can
// use the native default family until the next build applies the window font.
func DiffViewer(c *ui.Context, s *editor.DiffState, o Options) ui.Element {
	if s == nil {
		panic("diffviewer: DiffViewer requires a non-nil *editor.DiffState")
	}
	if s.Old == nil {
		s.Old = editor.NewBuffer("")
	}
	if s.New == nil {
		s.New = editor.NewBuffer("")
	}
	root := ui.Column(c).FillWidth().MinWidth(0)
	local := ui.Local(root, "diff-viewer", func() diffViewerLocal { return diffViewerLocal{hunkIndex: -1} })
	app, syntax := local.appearance.Resolve(c, o.Style, o.ColorMode, o.Theme)
	face := app.Theme
	previousFont := s.Font
	if s.Font.Family == "" {
		s.Font.Family = theme.TokensOf(c).Typography.MonoFont
	}
	defer func() { s.Font = previousFont }()
	tok := app.Tokens()
	style := codeblock.ResolveStyleFor(o.Style, tok.Preset)
	if o.Theme != nil || style != codeblock.CodeStyleMila {
		tok.Text.Muted = face.TextMuted
	}
	diff := tok.Diff
	if o.Theme == nil && !app.Options.HighContrastDiff {
		diff = theme.DiffTokensFor(syntax.Background, tok.Mode, nil)
	} else if o.Theme == nil {
		if outer := theme.AppearanceOf(c); outer != nil && outer.Theme.Dark == face.Dark {
			diff = theme.DiffTokensFor(tok.Surface.Canvas, tok.Mode, outer.Editor)
		}
	}
	if o.Theme != nil {
		// The explicit editor palette carries appearance-specific diff
		// colors, including High Contrast Diff. Keep it caller-owned.
		s.Theme = syntax
		diff = theme.DiffTokensFor(tok.Surface.Canvas, tok.Mode, syntax)
	} else {
		var wordTint ui.Color
		if s.Layout == editor.DiffUnified && s.Indicators != editor.DiffBars {
			wordTint = diffWordTone(tok.Status.Success, tok)
		}
		if local.diffBase != syntax || local.diffEditable != s.Editable || local.diffLayout != s.Layout || local.diffIndicators != s.Indicators || local.diffWordTint != wordTint {
			resolved := *syntax
			// MyGo uses these inks for the indicators and derives its
			// own line, gutter and intraline fills from them.
			resolved.Added, resolved.Deleted, resolved.Modified = diff.AddedText, diff.DeletedText, diff.ModifiedText
			if !s.Editable {
				// Suppress bracket-match frames in read-only comparisons.
				// Non-zero color with zero alpha avoids editor.Theme's zero fallback.
				resolved.MatchingBracket = theme.WithAlpha8(tok.Text.Primary, 0)
			}
			if wordTint.A > 0 {
				// Classic unified diffs fall back to Occurrence for added intraline words;
				// tint them with a harmonious same-hue success wash instead of flat gray.
				resolved.Occurrence = wordTint
			}
			local.diffBase, local.diffSyntax = syntax, &resolved
			local.diffEditable, local.diffLayout, local.diffIndicators, local.diffWordTint = s.Editable, s.Layout, s.Indicators, wordTint
		}
		s.Theme = local.diffSyntax
	}
	local.syncOwner(s)
	local.sepExpandedThisBuild = false
	local.sepTransition = local.sepInitialized && (local.sepLayout != s.Layout || local.sepExpandAll != s.ExpandUnchanged || local.sepContextLines != s.ContextLines)
	if local.sepTransition {
		local.sepSyncRequested = false
		motion.RequestLayoutFrame(c)
	} else if !s.ExpandUnchanged {
		local.sepSyncRequested = false
	}
	local.sepInitialized = true
	local.sepLayout, local.sepExpandAll, local.sepContextLines = s.Layout, s.ExpandUnchanged, s.ContextLines
	emptyOldSplit := !s.NoBackground && s.Layout == editor.DiffSplit && s.Old != nil && s.Old.Len() == 0 && s.New != nil && s.New.Len() > 0
	classicSplitWords := !s.NoBackground && !s.Wrap && s.Layout == editor.DiffSplit && s.Indicators != editor.DiffBars && s.Inline != editor.DiffInlineNone
	needStats := o.Controls || !o.HideStatus || (!s.NoBackground && !s.NoLineNumbers) || emptyOldSplit || classicSplitWords
	height := o.Height
	if !(height > 0) || math.IsInf(float64(height), 1) {
		height = 340
	}
	reduced := motion.Reduced(c, o.ReduceMotion)
	var input ui.Element
	root.Children(func() {
		frame := theme.WithAppearance(c.Key("frame"), &app, nil).FillWidth().MinWidth(0).Clip()
		if o.Frameless {
			frame.Radius(0)
		} else {
			frame.Border(theme.BorderWidthBase, tok.Border.Base).Radius(tok.Radius.Card)
		}
		frame.Children(func() {
			if !o.HideHeader {
				diffViewerHeader(c, o, tok.Text.Muted)
			}
			var find, line ui.Element
			wasAttached, prevCount, prevComparing := local.attached, local.count, local.comparing
			if o.Controls {
				find, line = diffViewerToolbar(c, s, local, o.CopyNew, tok.Text.Muted)
			}
			var diffStage ui.Element
			func() {
				if s.RenderFindBar == nil {
					s.RenderFindBar = diffFindBar
					defer func() { s.RenderFindBar = nil }()
				}
				if s.RenderGoToLine == nil {
					s.RenderGoToLine = diffGoToLine
					defer func() { s.RenderGoToLine = nil }()
				}
				if s.RenderHunkActions == nil {
					s.RenderHunkActions = func(c *ui.Context, bar ui.Element, a *editor.DiffHunkActions) {
						diffHunkActions(c, bar, a, reduced)
					}
					defer func() { s.RenderHunkActions = nil }()
				}
				if s.RenderSeparator == nil {
					if o.ShowScopeContext {
						s.RenderSeparator = func(c *ui.Context, sep ui.Element, ds *editor.DiffSeparator) {
							diffSeparatorWithScope(c, sep, ds, s, local, reduced)
						}
					} else {
						s.RenderSeparator = func(c *ui.Context, sep ui.Element, ds *editor.DiffSeparator) {
							diffSeparator(c, sep, ds, s, local, reduced)
						}
					}
					defer func() { s.RenderSeparator = nil }()
				}
				renderHunkActions := s.RenderHunkActions
				diffStage = ui.Box(c.Key("diff-stage")).FillWidth().MinWidth(0).Clip()
				if !s.FitContent {
					diffStage.Height(height)
				}
				diffStage.Children(func() {
					var observedHunk *editor.DiffHunkActions
					input, observedHunk = interceptHunkActions(s, func() ui.Element {
						if o.Controls {
							e, panels := diffViewWithPanels(c.Key("diff"), s)
							panels.bind(c, s, find, line)
							return e
						}
						return editor.DiffView(c.Key("diff"), s)
					})
					local.attached = true
					local.updateStats(s, needStats)
					if o.Controls && (!wasAttached && (local.count > 0 || local.comparing) || local.count != prevCount || local.comparing != prevComparing) {
						c.Invalidate()
					}
					input.FillWidth().MinWidth(0)
					if !s.FitContent {
						input.FillHeight()
					}
					input.ObserveInput(func(ev ui.InputEvent) {
						if ev.Kind == ui.InputPointerDown {
							local.hunkClear = true
						}
					})
					paintDiffGutterContinuity(input, s, local, face, tok)
					if (s.Old == nil || s.Old.Len() == 0) && (s.New == nil || s.New.Len() == 0) && !local.comparing && !s.Comparing() {
						diffEmptyOverlay(c, face, tok, s.NoBackground)
					}
					diffStickyHunkBar(c, s, local, renderHunkActions, observedHunk, height, c.WindowHidden() || root.IsDisabled())
				})
			}()
			if o.Controls {
				paintActiveHunkHighlight(c, diffStage, s, local, tok)
			}
			if !o.HideStatus {
				ui.Row(c.Key("status")).FillWidth().MinWidth(0).MinHeight(26).Padding(3, 8).Gap(8).AlignItems(ui.Center).Children(func() {
					key := "diffReadOnly"
					if s.Editable {
						key = "diffEditable"
					}
					ui.Text(c, i18n.Text(c, key, nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
					if local.comparing {
						diffStats(c.Key("statistics"), DiffStatsOptions{Status: StatsPending}, tok, diff)
					} else if local.count == 0 {
						ui.Text(c, i18n.Text(c, "diffEqual", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Role(ui.RoleStatus)
					} else {
						diffStats(c.Key("statistics"), DiffStatsOptions{Added: uint64(local.added), Deleted: uint64(local.deleted), Status: StatsComplete}, tok, diff)
					}
				})
			}
		})
	})
	return input
}

func diffEmptyOverlay(c *ui.Context, face *ui.Theme, tok theme.Tokens, noBackground bool) {
	title := i18n.Text(c, "diffEmptyTitle", nil)
	detail := i18n.Text(c, "diffEmptyDetail", nil)
	overlayBg := face.Background
	if noBackground {
		overlayBg = ui.Transparent
	}
	ui.Column(c.Key("empty-state")).Absolute().Fill().Center().Padding(12).Background(overlayBg).PassThrough().Children(func() {
		ui.Column(c).AlignItems(ui.Center).Gap(4).Padding(10, 16).Background(overlayBg).Radius(tok.Radius.Panel).Border(theme.BorderWidthBase, tok.Border.Hairline).PassThrough().Children(func() {
			ui.Icon(c, icons.FileText()).Size(16, 16).TextColor(tok.Text.Muted).AccessHidden(true)
			ui.Text(c, title).FontSize(tok.Typography.Label).FontWeight(500).TextColor(tok.Text.Secondary).SingleLine().Role(ui.RoleStatus)
			ui.Text(c, detail).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).TextAlign(ui.Center)
		})
	})
}

func diffViewerHeader(c *ui.Context, o Options, muted ui.Color) {
	title := o.Title
	if title == "" {
		title = i18n.Text(c, "diffTitle", nil)
	}
	ui.Row(c.Key("header")).FillWidth().MinWidth(0).MinHeight(36).Padding(4, 8).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, icons.FileDiff()).Size(14, 14).TextColor(muted).Shrink(0).AccessHidden(true)
		ui.Text(c, title).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(title)
		if o.Actions != nil {
			ui.Row(c.Key("host")).Gap(2).Children(func() { o.Actions() })
		}
	})
	if o.OldTitle != "" || o.NewTitle != "" {
		caption := o.OldTitle + " → " + o.NewTitle
		ui.Text(c.Key("versions"), caption).FillWidth().MinWidth(0).Padding(2, 8).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(muted).SingleLine().Ellipsis("…").Tooltip(caption)
	}
}

func diffViewerToolbar(c *ui.Context, s *editor.DiffState, l *diffViewerLocal, copyNew bool, muted ui.Color) (find, line ui.Element) {
	ui.Row(c.Key("tools")).FillWidth().MinWidth(0).MinHeight(32).Padding(3, 8).Gap(4).Wrap().AlignItems(ui.Center).Children(func() {
		button := func(key, label string, glyph *ui.SVG, on, disabled bool, run func()) ui.Element {
			b := codechrome.QuietTool(c.Key(key), i18n.Text(c, label, nil), glyph).Disabled(disabled).Checked(on)
			if on {
				codechrome.StyleActiveTool(c, b, .1)
			}
			return diffToolbarAction(b, run)
		}
		ui.Row(c.Key("navigation")).Gap(2).AlignItems(ui.Center).Children(func() {
			current, inside := -1, false
			if l.attached && !l.comparing && l.count > 0 {
				current, inside = s.CurrentHunk()
			}
			previous, next := current, current+1
			if inside {
				previous--
			}
			button("previous", "diffPrevious", icons.ArrowUp(), false, l.comparing || previous < 0, func() { s.GoToHunk(previous) })
			button("next", "diffNext", icons.ArrowDown(), false, l.comparing || next >= l.count, func() { s.GoToHunk(next) })
			ui.Text(c, fmt.Sprintf("%d / %d", min(max(current+1, 0), l.count), l.count)).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(muted).MinWidth(42).SingleLine()
		})
		ui.Row(c.Key("view-options")).Gap(2).Children(func() {
			button("layout", "diffUnified", icons.Rows2(), s.Layout == editor.DiffUnified, false, func() {
				if s.Layout == editor.DiffUnified {
					s.Layout = editor.DiffSplit
				} else {
					s.Layout = editor.DiffUnified
				}
				l.sepTransition = true
				motion.RequestLayoutFrame(c)
			})
			button("wrap", "codeBlockWrap", icons.WrapText(), s.Wrap, false, func() { s.Wrap = !s.Wrap })
			button("numbers", "codeBlockNumbers", icons.ListOrdered(), !s.NoLineNumbers, false, func() { s.NoLineNumbers = !s.NoLineNumbers })
			button("context", "diffExpand", icons.UnfoldVertical(), s.ExpandUnchanged, false, func() {
				if s.ExpandUnchanged {
					s.CollapseAll()
				} else {
					s.ExpandAll()
				}
				l.sepTransition = true
				motion.RequestLayoutFrame(c)
			})
			find = button("find", "codeBlockFind", icons.Search(), false, false, nil)
			line = button("line", "codeEditorGoToLine", icons.ListStart(), false, false, nil)
			if copyNew {
				b, status := codechrome.CopyBufferTool(c.Key("dv-copy-"+strconv.FormatUint(l.newCopyGen, 16)), s.New, "diffCopyNew", "diffCopied")
				b.Checked(status == clipboard.Succeeded)
			}
		})
	})
	return
}

// Claim Enter when focused, including inside a native list that submits rows.
func diffToolbarAction(b ui.Element, run func()) ui.Element {
	return b.OnClick(run).OnShortcut(0, ui.KeyEnter, run)
}

// Parts belong to the current build only. A diff has two native editors; close
// all observed panels rather than retaining or targeting the wrong side.
type diffPanelParts struct {
	find []*editor.FindBar
	line []*editor.GoToLineBar
}

func diffViewWithPanels(c *ui.Context, s *editor.DiffState) (ui.Element, diffPanelParts) {
	find, line := s.RenderFindBar, s.RenderGoToLine
	var p diffPanelParts
	defer func() { s.RenderFindBar, s.RenderGoToLine = find, line }()
	s.RenderFindBar = func(c *ui.Context, bar ui.Element, f *editor.FindBar) {
		p.find = append(p.find, f)
		if find != nil {
			find(c, bar, f)
		} else {
			diffFindBar(c, bar, f)
		}
	}
	s.RenderGoToLine = func(c *ui.Context, bar ui.Element, g *editor.GoToLineBar) {
		p.line = append(p.line, g)
		if line != nil {
			line(c, bar, g)
		} else {
			diffGoToLine(c, bar, g)
		}
	}
	e := editor.DiffView(c, s)
	return e, p
}
func (p diffPanelParts) bind(c *ui.Context, s *editor.DiffState, find, line ui.Element) {
	active := func(b ui.Element, on bool) {
		b.Checked(on).Expanded(on)
		if on {
			codechrome.StyleActiveTool(c, b, .1)
		}
	}
	active(find, len(p.find) > 0)
	active(line, len(p.line) > 0)
	closeFind := func() {
		for _, f := range p.find {
			f.Close()
		}
	}
	closeLine := func() {
		for _, g := range p.line {
			g.Close()
		}
	}
	diffToolbarAction(find, func() {
		if len(p.find) > 0 {
			closeFind()
			return
		}
		closeLine()
		s.Run(editor.Find)
	})
	diffToolbarAction(line, func() {
		if len(p.line) > 0 {
			closeLine()
			return
		}
		closeFind()
		s.Run(editor.GoToLine)
	})
}

type diffToolInput struct{ pending, suspended bool }

// Native diff separators paint after the two editor roots. Mount the default
// native tool face in an anchored Overlay so a separator cannot cover its query
// or intercept its clicks. Parts and anchors remain current-build values.
func diffToolPanel(c *ui.Context, anchor ui.Element, label string, build func(ui.Element)) {
	// The native slot has no face. Give its visibility watch an area and
	// let pointer input through to the editor beneath it.
	anchor.Left(6).Right(6).MinWidth(1).Height(1).PassThrough().AccessHidden(true)
	// The document retains the native query during suspension. Observe the
	// completed tree even while the panel is absent, to resume on enable.
	if c.WindowHidden() || !overlay.WatchAnchorLayout(c, anchor, anchor, nil) {
		return
	}
	available := overlay.WatchAnchor(c, anchor, nil, nil)
	if available == nil || !available() {
		return
	}
	width, _ := c.Size()
	layer := overlay.Owner(c, "dv-tool-"+strconv.FormatUint(anchor.ID(), 16))
	input := ui.Local(layer, "input", func() diffToolInput { return diffToolInput{} })
	// A blocked release belongs to this input frame. Resume after paint so
	// rebuilding the controls cannot replay it against the enabled document.
	services := c.Services()
	layer.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if input.suspended {
			input.suspended = false
			services.Invalidate()
		}
	})
	if input.suspended {
		return
	}
	layer.ObserveInput(func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerUp, ui.InputKeyDown, ui.InputText, ui.InputCompose, ui.InputCommand:
			input.pending = true
		}
	})
	present := func() {
		layer.Children(func() {
			panel := ui.Box(c).Role(ui.RoleToolbar).Label(label).Cursor(ui.CursorDefault).HandleInput(func(ui.InputEvent) bool { return false })
			build(panel)
			panel.Width(min(float32(360), max(float32(0), width-24))).Left(0).Right(0).Top(0).AttachTo(anchor, ui.AnchorTopRight, ui.AnchorTopRight)
		})
	}
	if input.pending {
		input.pending = false
		// Native controls consume bound input as they are built. For an
		// input event, resolve the document's final enabled state first.
		layer.SetChanged().OnChange(func() {
			if !available() {
				input.suspended = true
				return
			}
			present()
		})
		return
	}
	present()
}
func diffFindBar(c *ui.Context, bar ui.Element, f *editor.FindBar) {
	diffToolPanel(c, bar, i18n.Text(c, "codeBlockFind", nil), func(panel ui.Element) { codechrome.FindBar(c, panel, f) })
}
func diffGoToLine(c *ui.Context, bar ui.Element, g *editor.GoToLineBar) {
	diffToolPanel(c, bar, i18n.Text(c, "codeEditorGoToLine", nil), func(panel ui.Element) { codechrome.GoToLine(c, panel, g) })
}

func diffWordTone(tone theme.Tone, tok theme.Tokens) ui.Color {
	if tok.Mode == theme.AppearanceBlack {
		return tok.Surface.Canvas.Mix(tone.Mark, 0.30)
	}
	return tone.SurfacePressed
}

func diffSeparator(c *ui.Context, sep ui.Element, ds *editor.DiffSeparator, s *editor.DiffState, local *diffViewerLocal, reduced bool) bool {
	if local != nil && (local.sepTransition || local.sepExpandedThisBuild || (s != nil && s.ExpandUnchanged && ds.Lines > 0)) {
		sep.Hidden(true).PassThrough().AccessHidden(true)
		if local.sepTransition || local.sepExpandedThisBuild {
			motion.RequestLayoutFrame(c)
		} else if !local.sepSyncRequested {
			local.sepSyncRequested = true
			motion.RequestLayoutFrame(c)
		}
		return false
	}
	tok := theme.TokensOf(c)
	if ds.Lines == 0 {
		editor.DefaultSeparator(c, sep, ds)
		paintOLEDSeparatorBorder(sep, tok)
		return true
	}
	t := c.Theme()
	ct := ds.Theme()
	const pad = float32(4)
	sep.Padding(pad)
	expanded := false
	sep.Children(func() {
		barBg := ct.Background.Mix(ct.Text, 0.06)
		bar := ui.Row(c).Grow(1).AlignSelf(ui.Stretch).AlignItems(ui.Center).Gap(t.Space(0.5)).Padding(0, t.Space(1.5)).
			Radius(tok.Radius.Control).Background(barBg)
		bar.Children(func() {
			triggerExpand := func(fn func()) {
				if c.Modifiers()&ui.Shift != 0 {
					fn = ds.ExpandAll
				}
				fn()
				expanded = true
				if local != nil {
					local.sepExpandedThisBuild = true
				}
				motion.RequestLayoutFrame(c)
				c.Invalidate()
			}
			chevron := func(glyph *ui.SVG, key, label string, fn func()) {
				button.IconButton(c.Key(key), label, glyph, button.Style{Variant: button.Quiet, Size: button.Compact, ReduceMotion: reduced}).
					Size(20, 20).Radius(tok.Radius.Small).TextColor(tok.Text.Muted).Tooltip(label).
					OnClick(func() { triggerExpand(fn) })
			}
			switch {
			case ds.First:
				chevron(icons.ChevronUp(), "up", i18n.Text(c, "diffExpandUp", nil), ds.ExpandUp)
			case ds.Last:
				chevron(icons.ChevronDown(), "down", i18n.Text(c, "diffExpandDown", nil), ds.ExpandDown)
			case ds.Lines <= ds.Step:
				chevron(icons.UnfoldVertical(), "all-dir", i18n.Text(c, "diffExpandAll", nil), ds.ExpandAll)
			default:
				chevron(icons.ChevronDown(), "down", i18n.Text(c, "diffExpandDown", nil), ds.ExpandDown)
				chevron(icons.ChevronUp(), "up", i18n.Text(c, "diffExpandUp", nil), ds.ExpandUp)
			}
			label := i18n.Text(c, "diffUnmodifiedLines", map[string]any{"count": ds.Lines})
			expandLabel := i18n.Text(c, "diffExpandLines", map[string]any{"lines": label})
			button.Button(c.Key("all"), label, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Compact, ReduceMotion: reduced}}).
				Padding(t.Space(0.5), t.Space(1)).Radius(tok.Radius.Small).FontSize(max(t.FontSize-1, 11)).
				TextColor(tok.Text.Muted).Label(expandLabel).
				OnClick(func() { triggerExpand(ds.ExpandAll) })
		})
	})
	if expanded {
		// Hide the clicked separator on this transition frame so it cannot
		// overpaint newly revealed lines or keep stale accessibility nodes
		// before the next frame rebuilds the updated block geometry.
		sep.Hidden(true).PassThrough().AccessHidden(true)
		return false
	}
	paintOLEDSeparatorBorder(sep, tok)
	return true
}

func paintOLEDSeparatorBorder(sep ui.Element, tok theme.Tokens) {
	if tok.Mode != theme.AppearanceBlack {
		return
	}
	border := tok.Border.Hairline
	radius := tok.Radius.Control
	sep.DrawOver(func(p *ui.Painter, r ui.Rect) {
		const pad = 4
		if r.W <= 2*pad || r.H <= 2*pad {
			return
		}
		box := ui.Rect{X: r.X + pad, Y: r.Y + pad, W: r.W - 2*pad, H: r.H - 2*pad}
		rad := min(radius, min(box.W, box.H)/2)
		p.Stroke(box, border, rad, theme.BorderWidthBase)
	})
}

func diffSeparatorWithScope(c *ui.Context, sep ui.Element, ds *editor.DiffSeparator, s *editor.DiffState, local *diffViewerLocal, reduced bool) {
	if !diffSeparator(c, sep, ds, s, local, reduced) {
		return
	}
	if ds.Lines <= 0 {
		return
	}
	hint := ds.Header
	if hint == "" && !ds.First && !ds.Last && s != nil && s.Old != nil && s.New != nil && !s.Comparing() {
		oldVer, newVer := s.Old.Version(), s.New.Version()
		ctx := diffContextLines(s.ContextLines)
		local.ensureScopeHints(s, oldVer, newVer, ctx)
		gapLocal := ui.Local(sep, "scope-gap-init", func() diffSepGapLocal { return diffSepGapLocal{} })
		if !gapLocal.initialized || gapLocal.oldVer != oldVer || gapLocal.newVer != newVer || gapLocal.ctx != ctx {
			gapLocal.oldVer, gapLocal.newVer, gapLocal.ctx = oldVer, newVer, ctx
			gapLocal.initialLines = ds.Lines
			gapLocal.initialized = true
		} else if ds.Lines != gapLocal.initialLines {
			local.anyGapExpanded = true
			return
		}
		hint = local.scopeHintForGap(s, ds.Lines)
	}
	if hint == "" {
		return
	}
	t := c.Theme()
	tok := theme.TokensOf(c)
	const pad = float32(4)
	chevrons := float32(20)
	if !ds.First && !ds.Last && ds.Lines > ds.Step {
		chevrons = 40 + t.Space(0.5)
	}
	labelW, _ := c.MeasureText(0, ui.Span{
		Text: fmt.Sprintf("%d unmodified lines", ds.Lines),
		Font: t.Font,
		Size: tok.Typography.Caption,
	})
	leftReserve := pad + t.Space(1.5) + chevrons + t.Space(0.5) + labelW + 2*t.Space(1) + 12
	rightInset := pad + t.Space(1.5)
	mono := ds.Font().Family
	if mono == "" {
		mono = tok.Typography.MonoFont
	}
	sep.Children(func() {
		row := ui.Row(c.Key("scope-context")).Absolute().Top(pad).Bottom(pad).
			MinWidth(0).Justify(ui.End).AlignItems(ui.Center).Clip().PassThrough()
		if c.Direction() == ui.RightToLeft {
			row.Left(rightInset).Right(leftReserve)
		} else {
			row.Left(leftReserve).Right(rightInset)
		}
		row.Children(func() {
			ui.Text(c, hint).Font(mono).FontSize(tok.Typography.Micro).TextColor(tok.Text.Tertiary).
				SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
		})
	})
}

func diffContextLines(configured int) int {
	switch {
	case configured < 0:
		return 0
	case configured == 0:
		return 3
	default:
		return configured
	}
}

func (l *diffViewerLocal) ensureScopeHints(s *editor.DiffState, oldVer, newVer uint64, ctx int) {
	if !l.scopeCached || l.scopeOldVer != oldVer || l.scopeNewVer != newVer || l.scopeCtx != ctx {
		l.rebuildScopeHints(s, oldVer, newVer, ctx)
	}
}

func (l *diffViewerLocal) scopeHintForGap(s *editor.DiffState, lines int) string {
	if s == nil || s.Old == nil || s.New == nil || s.Comparing() || lines <= 1 || l.anyGapExpanded {
		return ""
	}
	gap, ok := l.scopeHints[lines]
	if !ok {
		return ""
	}
	if !l.gapSpanUnexpanded(s, gap.firstHidden, gap.lastHidden) {
		l.anyGapExpanded = true
		return ""
	}
	for _, span := range l.scopeAllGaps {
		if !l.gapSpanUnexpanded(s, span.firstHidden, span.lastHidden) {
			l.anyGapExpanded = true
			return ""
		}
	}
	return gap.hint
}

func (l *diffViewerLocal) gapSpanUnexpanded(s *editor.DiffState, firstHidden, lastHidden int) bool {
	if firstHidden < 0 || lastHidden <= firstHidden || s.New == nil || lastHidden >= s.New.LineCount() {
		return false
	}
	t0 := s.LineTop(editor.DiffNew, firstHidden)
	t1 := s.LineTop(editor.DiffNew, lastHidden)
	if t0 < 0 || t1 < 0 {
		return false
	}
	return t0 == t1
}

func (l *diffViewerLocal) rebuildScopeHints(s *editor.DiffState, oldVer, newVer uint64, ctx int) {
	l.scopeOldVer, l.scopeNewVer, l.scopeCtx = oldVer, newVer, ctx
	l.scopeCached = true
	l.anyGapExpanded = false
	l.scopeAllGaps = l.scopeAllGaps[:0]
	clear(l.scopeHints)
	hunks := s.Hunks()
	if len(hunks) < 2 {
		return
	}
	type gapMatch struct {
		firstHidden int
		lastHidden  int
		beforeLine  int
		count       int
	}
	matches := make(map[int]gapMatch, len(hunks)-1)
	for i := 1; i < len(hunks); i++ {
		prev, cur := hunks[i-1], hunks[i]
		n := min(cur.OldStart-prev.OldEnd, cur.NewStart-prev.NewEnd)
		hidden := n - 2*ctx
		if hidden <= 1 {
			continue
		}
		firstHidden := max(0, prev.NewEnd+ctx)
		beforeLine := max(0, prev.NewEnd+n-ctx)
		lastHidden := beforeLine - 1
		l.scopeAllGaps = append(l.scopeAllGaps, scopeGapSpan{
			firstHidden: firstHidden,
			lastHidden:  lastHidden,
		})
		m := matches[hidden]
		m.count++
		if m.count == 1 {
			m.firstHidden = firstHidden
			m.lastHidden = lastHidden
			m.beforeLine = beforeLine
		}
		matches[hidden] = m
	}
	lineCount := s.New.LineCount()
	maxLine := 0
	for hidden, m := range matches {
		if m.count != 1 {
			delete(matches, hidden)
			continue
		}
		if bl := min(m.beforeLine, lineCount); bl > maxLine {
			maxLine = bl
		}
	}
	if len(matches) == 0 || maxLine == 0 {
		return
	}
	lines := make([]string, maxLine)
	for i := range maxLine {
		lines[i] = s.New.Line(i)
	}
	if l.scopeHints == nil {
		l.scopeHints = make(map[int]scopeGapHint, len(matches))
	}
	for hidden, m := range matches {
		if scope := textdiffcore.FindEnclosingScope(lines, m.beforeLine); scope != "" {
			l.scopeHints[hidden] = scopeGapHint{
				hint:        scope,
				firstHidden: m.firstHidden,
				lastHidden:  m.lastHidden,
			}
		}
	}
}
