package diffviewer

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func diffHunkActions(c *ui.Context, bar ui.Element, a *editor.DiffHunkActions, reduced bool) {
	bar.Row().Gap(4)
	bar.Children(func() {
		for _, action := range []struct {
			key, text, hint string
			run             func()
		}{{"revert", "diffRevert", "diffRevertHint", a.Revert}, {"keep", "diffKeep", "diffKeepHint", a.Keep}} {
			buttonpkg.Button(c.Key(action.key), i18n.Text(c, action.text, nil), buttonpkg.Options{Style: buttonpkg.Style{Variant: buttonpkg.Neutral, Size: buttonpkg.Small, ReduceMotion: reduced}}).Height(20).Padding(0, 6).FontSize(theme.TokensOf(c).Typography.Micro).KeepFocus().Tooltip(i18n.Text(c, action.hint, nil)).OnClick(action.run)
		}
	})
}

// interceptHunkActions temporarily redirects s.RenderHunkActions while build
// runs so the native inner action slot collapses and the observed hunk action
// can be mounted in the sibling stage overlay above both diff panes.
func interceptHunkActions(s *editor.DiffState, build func() ui.Element) (ui.Element, *editor.DiffHunkActions) {
	hunk := s.RenderHunkActions
	var observed *editor.DiffHunkActions
	defer func() { s.RenderHunkActions = hunk }()
	s.RenderHunkActions = func(_ *ui.Context, bar ui.Element, a *editor.DiffHunkActions) {
		observed = a
		bar.Size(0, 0).PassThrough().AccessHidden(true)
	}
	return build(), observed
}

func stateLineTop(s *editor.DiffState) func(diffviewercore.Side, int) float64 {
	return func(side diffviewercore.Side, line int) float64 {
		return s.LineTop(fromCoreSide(side), line)
	}
}

// diffStickyHunkBar mounts floating hunk actions as a sibling above the native
// diff editors so moving from either pane onto the action bar preserves hover,
// press and click handling without leaking pointer events to the editable pane.
func diffStickyHunkBar(c *ui.Context, s *editor.DiffState, local *diffViewerLocal, render func(*ui.Context, ui.Element, *editor.DiffHunkActions), observed *editor.DiffHunkActions, height float32, suppressed bool) {
	oldVer, newVer := s.Old.Version(), s.New.Version()
	var obsIdx int
	var obsHunk diffviewercore.Hunk
	if observed != nil {
		obsIdx = observed.Index
		obsHunk = toCoreHunk(observed.Hunk)
	}
	res := local.hunkBar.Sync(
		s.HunkActions,
		suppressed,
		render != nil,
		oldVer,
		newVer,
		toCoreLayout(s.Layout),
		s.Editable,
		observed != nil,
		obsIdx,
		obsHunk,
	)
	if res.Cleared {
		local.hunkActions = nil
		local.hunkGrace.Reset()
	}
	if observed != nil && res.Keep {
		local.hunkActions = observed
	}
	if res.ResetGrace {
		local.hunkGrace.Reset()
	}
	if !res.Keep || local.hunkActions == nil {
		return
	}
	top, bottom, ok := diffviewercore.HunkVerticalBand(toCoreLayout(s.Layout), local.hunkBar.Hunk, stateLineTop(s))
	if !ok {
		local.clearHunkBar()
		return
	}
	geom := diffviewercore.ComputeHunkBarGeometry(
		top,
		bottom,
		s.ScrollY(),
		float32(s.ViewportHeight()),
		height,
		s.FitContent,
		s.NoScrollbars,
	)
	if !geom.Visible {
		local.clearHunkBar()
		return
	}
	bar := ui.Row(c.Key("dv-hunk-" + strconv.Itoa(local.hunkBar.Index)))
	barActive := bar.Hovered() || bar.FocusWithin()
	if observed != nil || barActive {
		local.hunkGrace.Reset()
	} else if !local.hunkGrace.Hold(c, c.Now(), overlay.HoverPanelCloseDelay) {
		local.clearHunkBar()
		bar.Absolute().Size(0, 0).Hidden(true).PassThrough().AccessHidden(true)
		c.Invalidate()
		return
	}
	bar.Absolute().Right(geom.RightInset).Top(geom.Y).Cursor(ui.CursorDefault).KeepFocus().
		HandleInput(func(ui.InputEvent) bool { return false })
	render(c, bar, local.hunkActions)
}

func paintActiveHunkHighlight(c *ui.Context, stage ui.Element, s *editor.DiffState, local *diffViewerLocal, tok theme.Tokens) {
	current, inside := s.CurrentHunk()
	if !inside || current < 0 || current >= len(local.stats.Hunks) {
		return
	}
	hunk := local.stats.Hunks[current]
	rtl := c.Direction() == ui.RightToLeft
	mark := tok.Selection.Mark
	edge := tok.Selection.Border
	stage.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		// Resolve hunk vertical bounds at paint time so GoToHunk and wheel
		// scrolling reflect the post-layout scroll offset on the same frame.
		top, bottom, ok := diffviewercore.HunkVerticalBand(toCoreLayout(s.Layout), hunk, stateLineTop(s))
		if !ok {
			return
		}
		hl, ok := diffviewercore.ComputeActiveHunkHighlight(top, bottom, s.ScrollY(), toCoreRect(r), rtl)
		if !ok {
			return
		}
		if hl.ShowTopEdge {
			p.Fill(ui.Rect{X: r.X, Y: hl.TopEdgeY, W: r.W, H: 1}, edge, 0)
		}
		if hl.ShowBottomEdge {
			p.Fill(ui.Rect{X: r.X, Y: hl.BottomEdgeY, W: r.W, H: 1}, edge, 0)
		}
		p.Fill(fromCoreRect(hl.Rail), mark, 0)
	})
}
