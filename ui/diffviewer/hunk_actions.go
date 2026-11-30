package diffviewer

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func diffHunkActions(c *ui.Context, bar ui.Element, a *editor.DiffHunkActions) {
	bar.Row().Gap(4)
	bar.Children(func() {
		for _, action := range []struct {
			key, text, hint string
			run             func()
		}{{"revert", "diffRevert", "diffRevertHint", a.Revert}, {"keep", "diffKeep", "diffKeepHint", a.Keep}} {
			buttonpkg.Button(c.Key(action.key), i18n.Text(c, action.text, nil), buttonpkg.Options{Style: buttonpkg.Style{Variant: buttonpkg.Neutral, Size: buttonpkg.Small}}).Height(20).Padding(0, 6).FontSize(theme.TokensOf(c).Typography.Micro).KeepFocus().Tooltip(i18n.Text(c, action.hint, nil)).OnClick(action.run)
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
	if local.hunkActions != nil && (local.hunkOldVer != oldVer || local.hunkNewVer != newVer || local.hunkLayout != s.Layout || local.hunkEditable != s.Editable) {
		local.clearHunkBar()
	}
	if observed != nil {
		local.hunkIndex = observed.Index
		local.hunk = observed.Hunk
		local.hunkActions = observed
		local.hunkOldVer = oldVer
		local.hunkNewVer = newVer
		local.hunkLayout = s.Layout
		local.hunkEditable = s.Editable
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
	barActive := bar.Hovered() || bar.FocusWithin()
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
	noWash := s.NoBackground || tok.Mode == theme.AppearanceBlack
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
