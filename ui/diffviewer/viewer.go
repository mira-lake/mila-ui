package diffviewer

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	Actions                                   func(*ui.Context)
}

type diffViewerLocal struct {
	appearance             codeblock.AppearanceState
	diffBase               *editor.Theme
	diffSyntax             *editor.Theme
	owner                  *editor.DiffState
	old, new               *editor.Buffer
	oldVersion, newVersion uint64
	hunks                  []editor.DiffHunk
	count, added, deleted  int
	statsCached            bool
	statsEditable          bool
	attached               bool
	comparing              bool
	hunkIndex              int
	hunk                   editor.DiffHunk
	hunkActions            *editor.DiffHunkActions
	hunkOldVer, hunkNewVer uint64
	hunkLayout             editor.DiffLayout
	hunkEditable           bool
	hunkGrace              overlay.LeaveGrace
	hunkClear              bool
	annHeights             map[diffAnnotationKey]float64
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
		l.clearHunkBar()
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
	if s.Old == nil {
		s.Old = editor.NewBuffer("")
	}
	if s.New == nil {
		s.New = editor.NewBuffer("")
	}
	if s.RenderFindBar == nil {
		s.RenderFindBar = diffFindBar
	}
	if s.RenderGoToLine == nil {
		s.RenderGoToLine = diffGoToLine
	}
	if s.RenderHunkActions == nil {
		s.RenderHunkActions = diffHunkActions
	}
	if s.RenderSeparator == nil {
		s.RenderSeparator = diffSeparator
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
		if local.diffBase != syntax {
			resolved := *syntax
			// MyGo uses these inks for the indicators and derives its
			// own line, gutter and intraline fills from them.
			resolved.Added, resolved.Deleted, resolved.Modified = diff.AddedText, diff.DeletedText, diff.ModifiedText
			local.diffBase, local.diffSyntax = syntax, &resolved
		}
		s.Theme = local.diffSyntax
	}
	local.syncOwner(s)
	emptyOldSplit := !s.NoBackground && s.Layout == editor.DiffSplit && s.Old != nil && s.Old.Len() == 0 && s.New != nil && s.New.Len() > 0
	needStats := o.Controls || !o.HideStatus || (!s.NoBackground && !s.NoLineNumbers) || emptyOldSplit
	height := o.Height
	if !(height > 0) || math.IsInf(float64(height), 1) {
		height = 340
	}
	var input ui.Element
	root.Children(func() {
		theme.WithAppearance(c.Key("frame"), &app, nil).FillWidth().MinWidth(0).Border(theme.BorderWidthBase, tok.Border.Base).Radius(tok.Radius.Card).Clip().Children(func() {
			if !o.HideHeader {
				diffViewerHeader(c, o, tok.Text.Muted)
			}
			var find, line ui.Element
			wasAttached, prevCount, prevComparing := local.attached, local.count, local.comparing
			if o.Controls {
				find, line = diffViewerToolbar(c, s, local, o.CopyNew, tok.Text.Muted)
			}
			renderHunkActions := s.RenderHunkActions
			diffStage := ui.Box(c.Key("diff-stage")).FillWidth().MinWidth(0).Clip()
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
				paintDiffGutterContinuity(input, s, local, face)
				if (s.Old == nil || s.Old.Len() == 0) && (s.New == nil || s.New.Len() == 0) && !local.comparing && !s.Comparing() {
					diffEmptyOverlay(c, face, tok, s.NoBackground)
				}
				diffStickyHunkBar(c, s, local, renderHunkActions, observedHunk, height, c.WindowHidden() || root.IsDisabled())
			})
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
			ui.Row(c.Key("host")).Gap(2).Children(func() { o.Actions(c) })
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
			button("layout", "diffUnified", icons.Columns2(), s.Layout == editor.DiffUnified, false, func() {
				if s.Layout == editor.DiffUnified {
					s.Layout = editor.DiffSplit
				} else {
					s.Layout = editor.DiffUnified
				}
			})
			button("wrap", "codeBlockWrap", icons.WrapText(), s.Wrap, false, func() { s.Wrap = !s.Wrap })
			button("numbers", "codeBlockNumbers", icons.ListOrdered(), !s.NoLineNumbers, false, func() { s.NoLineNumbers = !s.NoLineNumbers })
			button("context", "diffExpand", icons.UnfoldVertical(), s.ExpandUnchanged, false, func() {
				if s.ExpandUnchanged {
					s.CollapseAll()
				} else {
					s.ExpandAll()
				}
			})
			find = button("find", "codeBlockFind", icons.Search(), false, false, nil)
			line = button("line", "codeEditorGoToLine", icons.ListStart(), false, false, nil)
			if copyNew {
				b, status := codechrome.CopyBufferTool(c.Key(s.New), s.New, "diffCopyNew", "diffCopied")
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

type diffToolOverlayKey uint64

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
	layer := overlay.Owner(c, diffToolOverlayKey(anchor.ID()))
	input := ui.Local(layer, "input", func() diffToolInput { return diffToolInput{} })
	// A blocked release belongs to this input frame. Resume after paint so
	// rebuilding the controls cannot replay it against the enabled document.
	layer.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if input.suspended {
			input.suspended = false
			c.Services().Invalidate()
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

func diffSeparator(c *ui.Context, sep ui.Element, s *editor.DiffSeparator) {
	editor.DefaultSeparator(c, sep, s)
	tok := theme.TokensOf(c)
	if tok.Mode == theme.AppearanceBlack {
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
}
