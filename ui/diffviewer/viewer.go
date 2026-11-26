package diffviewer

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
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
	hunkIndex              int
	hunk                   editor.DiffHunk
	hunkActions            *editor.DiffHunkActions
	hunkOldVer, hunkNewVer uint64
	hunkLayout             editor.DiffLayout
	hunkGrace              overlay.LeaveGrace
	hunkPressed, hunkClear bool
}

func (l *diffViewerLocal) clearHunkBar() {
	l.hunkIndex = -1
	l.hunk = editor.DiffHunk{}
	l.hunkActions = nil
	l.hunkPressed = false
	l.hunkClear = false
	l.hunkGrace.Reset()
}

type tintOverridesKey struct{}

type tintOverrides struct {
	active  map[*editor.DiffState]bool
	restore func(*editor.DiffState)
}

func updateLineTint(c *ui.Context, root ui.Element, s *editor.DiffState, untinted bool) {
	// The SDK reads this field during paint. Retain an override only while
	// using automatic black and an explicit change indicator. The window
	// remembers who set it if an owner remounts during a native exit.
	overrides := ui.Local(c.Root(), tintOverridesKey{}, func() tintOverrides {
		active := make(map[*editor.DiffState]bool)
		return tintOverrides{active: active, restore: func(state *editor.DiffState) {
			if active[state] {
				state.NoBackground = false
				delete(active, state)
			}
		}}
	})
	mount.Bind(c, root, "diff-line-tint", s, overrides.restore)
	if !untinted {
		overrides.restore(s)
	} else if !s.NoBackground {
		s.NoBackground = true
		overrides.active[s] = true
	}
}

func (l *diffViewerLocal) update(s *editor.DiffState, stats bool) {
	sameBuffers := l.old == s.Old && l.new == s.New
	sameOwner := l.owner == s
	if sameOwner && !sameBuffers {
		s.SetSelectedLines(editor.DiffLineRange{}, false)
		s.SetScrollY(0)
	}
	if !sameOwner || !sameBuffers {
		l.statsCached = false
		l.hunks = nil
		l.clearHunkBar()
	}
	l.owner, l.old, l.new = s, s.Old, s.New
	if !stats {
		return
	}
	oldVersion, newVersion := s.Old.Version(), s.New.Version()
	if l.statsCached && l.oldVersion == oldVersion && l.newVersion == newVersion {
		return
	}
	l.hunks = s.Hunks()
	l.count = len(l.hunks)
	l.added, l.deleted = s.Stats()
	l.oldVersion, l.newVersion, l.statsCached = oldVersion, newVersion, true
}

// DiffViewer uses MyGo's split/unified diff, editing, folding, alignment and
// virtualization. Keep s and its buffers outside View, with one stable keyed
// native owner per mounted surface. It does not reset buffers, export a patch,
// save files or stage Git changes. Set native options/callbacks on s directly.
// The returned element is the native diff container, not a focusable text field.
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
	root := ui.Column(c).FillWidth().MinWidth(0)
	local := ui.Local(root, "diff-viewer", func() diffViewerLocal { return diffViewerLocal{hunkIndex: -1} })
	face, syntax := local.appearance.Resolve(c.Theme(), o.Style, o.ColorMode, o.Theme)
	tok := theme.TokensFor(face)
	style := codeblock.ResolveStyle(o.Style)
	if o.Theme != nil || style != codeblock.CodeStyleMila {
		tok.Text.Muted = face.TextMuted
	}
	diff := tok.Diff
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
	automaticBlack := o.Theme == nil && style == codeblock.CodeStyleMila &&
		o.ColorMode != codeblock.CodeColorLight && o.ColorMode != codeblock.CodeColorDark &&
		tok.Mode == theme.AppearanceBlack
	updateLineTint(c, root, s, automaticBlack && s.Indicators != editor.DiffNoIndicators)
	local.update(s, o.Controls || !o.HideStatus)
	height := o.Height
	if !(height > 0) || math.IsInf(float64(height), 1) {
		height = 340
	}
	var input ui.Element
	root.Children(func() {
		ui.Themed(c.Key("frame"), face).FillWidth().MinWidth(0).Border(theme.BorderWidthBase, tok.Border.Base).Radius(theme.RadiusCard).Clip().Children(func() {
			if !o.HideHeader {
				diffViewerHeader(c, o, tok.Text.Muted)
			}
			var find, line ui.Element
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
				if o.Controls {
					var panels diffPanelParts
					input, panels, observedHunk = diffViewWithPanels(c.Key("diff"), s)
					panels.bind(c, s, find, line)
				} else {
					input, observedHunk = diffViewWithHunkActions(c.Key("diff"), s)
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
					ui.Text(c, i18n.Text(c, key, nil)).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
					if local.count == 0 {
						ui.Text(c, i18n.Text(c, "diffEqual", nil)).FontSize(theme.FontCaption).TextColor(tok.Text.Muted).Role(ui.RoleStatus)
					} else {
						diffStats(c.Key("statistics"), DiffStatsOptions{Added: uint64(local.added), Deleted: uint64(local.deleted), Status: StatsComplete}, tok, diff)
					}
				})
			}
		})
	})
	return input
}

func diffViewerHeader(c *ui.Context, o Options, muted ui.Color) {
	title := o.Title
	if title == "" {
		title = i18n.Text(c, "diffTitle", nil)
	}
	ui.Row(c.Key("header")).FillWidth().MinWidth(0).MinHeight(36).Padding(4, 8).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, icons.FileDiff()).Size(14, 14).TextColor(muted).Shrink(0).AccessHidden(true)
		ui.Text(c, title).FontSize(theme.FontBody).FontWeight(500).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(title)
		if o.Actions != nil {
			ui.Row(c.Key("host")).Gap(2).Children(func() { o.Actions(c) })
		}
	})
	if o.OldTitle != "" || o.NewTitle != "" {
		caption := o.OldTitle + " → " + o.NewTitle
		ui.Text(c.Key("versions"), caption).FillWidth().MinWidth(0).Padding(2, 8).FontSize(theme.FontCaption).TextColor(muted).SingleLine().Ellipsis("…").Tooltip(caption)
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
			current, inside := s.CurrentHunk()
			previous, next := current, current+1
			if inside {
				previous--
			}
			button("previous", "diffPrevious", icons.ArrowUp(), false, previous < 0, func() { s.GoToHunk(previous) })
			button("next", "diffNext", icons.ArrowDown(), false, next >= l.count, func() { s.GoToHunk(next) })
			ui.Text(c, fmt.Sprintf("%d / %d", min(max(current+1, 0), l.count), l.count)).FontSize(theme.FontCaption).TextColor(muted).MinWidth(42).SingleLine()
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

func diffHunkActions(c *ui.Context, bar ui.Element, a *editor.DiffHunkActions) {
	bar.Row().Gap(4)
	bar.Children(func() {
		for _, action := range []struct {
			key, text, hint string
			run             func()
		}{{"revert", "diffRevert", "diffRevertHint", a.Revert}, {"keep", "diffKeep", "diffKeepHint", a.Keep}} {
			buttonpkg.Button(c.Key(action.key), i18n.Text(c, action.text, nil), buttonpkg.Options{Style: buttonpkg.Style{Variant: buttonpkg.Neutral, Size: buttonpkg.Small}}).Height(20).Padding(0, 6).FontSize(theme.FontMicro).KeepFocus().Tooltip(i18n.Text(c, action.hint, nil)).OnClick(action.run)
		}
	})
}

// Parts belong to the current build only. A diff has two native editors; close
// all observed panels rather than retaining or targeting the wrong side.
type diffPanelParts struct {
	find []*editor.FindBar
	line []*editor.GoToLineBar
}

func diffViewWithPanels(c *ui.Context, s *editor.DiffState) (ui.Element, diffPanelParts, *editor.DiffHunkActions) {
	find, line, hunk := s.RenderFindBar, s.RenderGoToLine, s.RenderHunkActions
	var p diffPanelParts
	var observedHunk *editor.DiffHunkActions
	defer func() {
		s.RenderFindBar, s.RenderGoToLine, s.RenderHunkActions = find, line, hunk
		p = diffPanelParts{}
	}()
	s.RenderFindBar = func(c *ui.Context, bar ui.Element, f *editor.FindBar) {
		p.find = append(p.find, f)
		if find != nil {
			find(c, bar, f)
		} else {
			editor.DefaultFindBar(c, bar, f)
		}
	}
	s.RenderGoToLine = func(c *ui.Context, bar ui.Element, g *editor.GoToLineBar) {
		p.line = append(p.line, g)
		if line != nil {
			line(c, bar, g)
		} else {
			editor.DefaultGoToLine(c, bar, g)
		}
	}
	s.RenderHunkActions = func(_ *ui.Context, bar ui.Element, a *editor.DiffHunkActions) {
		observedHunk = a
		bar.Size(0, 0).PassThrough().AccessHidden(true)
	}
	e := editor.DiffView(c, s)
	return e, p, observedHunk
}

func diffViewWithHunkActions(c *ui.Context, s *editor.DiffState) (ui.Element, *editor.DiffHunkActions) {
	hunk := s.RenderHunkActions
	var observedHunk *editor.DiffHunkActions
	defer func() { s.RenderHunkActions = hunk }()
	s.RenderHunkActions = func(_ *ui.Context, bar ui.Element, a *editor.DiffHunkActions) {
		observedHunk = a
		bar.Size(0, 0).PassThrough().AccessHidden(true)
	}
	return editor.DiffView(c, s), observedHunk
}

// diffHunkVerticalBand returns the vertical extent of h in content DIPs across
// split and unified layouts, covering deletions, insertions and modifications.
func diffHunkVerticalBand(s *editor.DiffState, h editor.DiffHunk) (top, bottom float64, ok bool) {
	if s.Layout == editor.DiffUnified {
		hasOld, hasNew := h.OldEnd > h.OldStart, h.NewEnd > h.NewStart
		if !hasOld && !hasNew {
			return 0, 0, false
		}
		if hasOld {
			top = s.LineTop(editor.DiffOld, h.OldStart)
		} else {
			top = s.LineTop(editor.DiffNew, h.NewStart)
		}
		if hasNew {
			bottom = s.LineTop(editor.DiffNew, h.NewEnd)
		} else {
			bottom = s.LineTop(editor.DiffNew, h.NewStart)
		}
		if bottom < top {
			bottom = top
		}
		return top, bottom, true
	}
	top, bottom = math.Inf(1), math.Inf(-1)
	if h.OldEnd > h.OldStart {
		top = min(top, s.LineTop(editor.DiffOld, h.OldStart))
		bottom = max(bottom, s.LineTop(editor.DiffOld, h.OldEnd))
	}
	if h.NewEnd > h.NewStart {
		top = min(top, s.LineTop(editor.DiffNew, h.NewStart))
		bottom = max(bottom, s.LineTop(editor.DiffNew, h.NewEnd))
	}
	if math.IsInf(top, 1) || math.IsInf(bottom, -1) {
		return 0, 0, false
	}
	if bottom < top {
		bottom = top
	}
	return top, bottom, true
}

type diffHunkActionsKey int

// diffStickyHunkBar mounts floating hunk actions as a sibling above the native
// diff editors so moving from either pane onto the action bar preserves hover,
// press and click handling without leaking pointer events to the editable pane.
func diffStickyHunkBar(c *ui.Context, s *editor.DiffState, local *diffViewerLocal, render func(*ui.Context, ui.Element, *editor.DiffHunkActions), observed *editor.DiffHunkActions, height float32, suppressed bool) {
	if !s.HunkActions || suppressed || render == nil {
		local.clearHunkBar()
		return
	}
	oldVer, newVer := s.Old.Version(), s.New.Version()
	if local.hunkActions != nil && (local.hunkOldVer != oldVer || local.hunkNewVer != newVer || local.hunkLayout != s.Layout) {
		local.clearHunkBar()
	}
	if observed != nil {
		local.hunkIndex = observed.Index
		local.hunk = observed.Hunk
		local.hunkActions = observed
		local.hunkOldVer = oldVer
		local.hunkNewVer = newVer
		local.hunkLayout = s.Layout
		local.hunkClear = false
		local.hunkGrace.Reset()
	}
	if local.hunkActions == nil {
		return
	}
	if observed == nil && local.hunkClear {
		local.clearHunkBar()
		return
	}
	top, bottom, ok := diffHunkVerticalBand(s, local.hunk)
	if !ok {
		local.clearHunkBar()
		return
	}
	y := float32(top - s.ScrollY())
	if bottom-top >= 24 {
		y += 2
	}
	viewH := float32(s.ViewportHeight())
	if viewH <= 0 && !s.FitContent {
		viewH = height
	}
	if y+20 <= 0 || (viewH > 0 && y >= viewH) {
		local.clearHunkBar()
		return
	}
	bar := ui.Row(c.Key(diffHunkActionsKey(local.hunkIndex)))
	barActive := bar.Hovered() || bar.FocusWithin() || local.hunkPressed
	if observed != nil || barActive {
		local.hunkGrace.Reset()
	} else if !local.hunkGrace.Hold(c, c.Now(), overlay.HoverPanelCloseDelay) {
		local.clearHunkBar()
		bar.Absolute().Size(0, 0).Hidden(true).PassThrough().AccessHidden(true)
		c.Invalidate()
		return
	}
	rightInset := float32(6)
	if !s.FitContent && !s.NoScrollbars {
		rightInset = 20
	}
	bar.Absolute().Right(rightInset).Top(y).Cursor(ui.CursorDefault).KeepFocus().
		ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputPointerDown:
				local.hunkPressed = true
			case ui.InputPointerUp:
				local.hunkPressed = false
			}
		}).
		HandleInput(func(ui.InputEvent) bool { return false })
	render(c, bar, local.hunkActions)
}

func paintActiveHunkHighlight(c *ui.Context, stage ui.Element, s *editor.DiffState, local *diffViewerLocal, tok theme.Tokens) {
	current, inside := s.CurrentHunk()
	if !inside || current < 0 || current >= len(local.hunks) {
		return
	}
	hunk := local.hunks[current]
	rtl := c.Direction() == ui.RightToLeft
	mark := tok.Selection.Mark
	edge := tok.Selection.Border
	wash := tok.Selection.TextSurface
	noWash := s.NoBackground
	stage.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		// Resolve hunk vertical bounds at paint time so GoToHunk and wheel
		// scrolling reflect the post-layout scroll offset on the same frame.
		top, bottom, ok := diffHunkVerticalBand(s, hunk)
		if !ok {
			return
		}
		y0 := float32(top - s.ScrollY())
		y1 := float32(bottom - s.ScrollY())
		if y1 <= y0 {
			y1 = y0 + 2
		}
		if y1 <= 0 || y0 >= r.H {
			return
		}
		cy0 := max(float32(0), y0)
		cy1 := min(r.H, y1)
		if cy1 <= cy0 {
			return
		}
		if !noWash {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + cy0, W: r.W, H: cy1 - cy0}, wash, 0)
		}
		if y0 >= 0 && y0 < r.H {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + y0, W: r.W, H: 1}, edge, 0)
		}
		if y1 > 0 && y1 <= r.H {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + y1 - 1, W: r.W, H: 1}, edge, 0)
		}
		railX := r.X
		if rtl {
			railX = r.X + r.W - 3
		}
		p.Fill(ui.Rect{X: railX, Y: r.Y + cy0, W: 3, H: cy1 - cy0}, mark, 0)
	})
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

// Native diff separators paint after the two editor roots. Mount the default
// native tool face in an anchored Overlay so a separator cannot cover its query
// or intercept its clicks. Parts and anchors remain current-build values.
func diffToolPanel(c *ui.Context, anchor ui.Element, label string, build func(ui.Element)) {
	anchor.Left(6).Right(6).Height(0).AccessHidden(true)
	if anchor.IsDisabled() || c.WindowHidden() {
		return
	}
	width, _ := c.Size()
	ui.Overlay(c, func() {
		panel := ui.Box(c.Key(diffToolOverlayKey(anchor.ID()))).Role(ui.RoleToolbar).Label(label).Cursor(ui.CursorDefault).HandleInput(func(ui.InputEvent) bool { return false })
		build(panel)
		panel.Width(min(float32(360), max(float32(0), width-24))).Left(0).Right(0).Top(0).AttachTo(anchor, ui.AnchorTopRight, ui.AnchorTopRight)
	})
}
func diffFindBar(c *ui.Context, bar ui.Element, f *editor.FindBar) {
	diffToolPanel(c, bar, i18n.Text(c, "codeBlockFind", nil), func(panel ui.Element) { codechrome.FindBar(c, panel, f) })
}
func diffGoToLine(c *ui.Context, bar ui.Element, g *editor.GoToLineBar) {
	diffToolPanel(c, bar, i18n.Text(c, "codeEditorGoToLine", nil), func(panel ui.Element) { codechrome.GoToLine(c, panel, g) })
}
