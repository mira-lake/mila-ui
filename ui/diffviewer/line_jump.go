package diffviewer

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// A diff folds unchanged runs separately from the editor's own folds.
// A separator only exists while in view. Keep the destination, never a
// panel or separator from a previous layout, across the scroll to it.
type lineJump struct {
	target                          editor.Pos
	side                            editor.DiffSide
	paneGen, oldVersion, newVersion uint64
	scroll                          float64
	fit, ignoreWS                   bool
	expanded, retried               bool
}

func (v *viewer) revealLine(target editor.Pos) {
	d := v.d
	v.panels.jump = nil
	if !v.canJump() {
		return
	}
	side := d.ActiveSide()
	y := d.LineTop(side, target.Line)
	if !v.foldedLine(side, target.Line, y) {
		return
	}
	if !v.expandAt(side, y) {
		v.showLine(y)
		v.panels.jump = &lineJump{
			target:     target,
			side:       side,
			paneGen:    v.config.Peek().paneGen,
			scroll:     d.ScrollY(),
			oldVersion: d.Old.Version(),
			newVersion: d.New.Version(),
			fit:        d.FitContent,
			ignoreWS:   d.IgnoreWhitespace,
		}
	}
}

// Collapsed lines share a separator top with their preceding or
// following neighbor. Single remaining lines are always displayed.
func (v *viewer) foldedLine(side editor.DiffSide, line int, y float64) bool {
	return v.d.LineTop(side, line+1) == y || line > 0 && v.d.LineTop(side, line-1) == y
}

func (v *viewer) canJump() bool {
	d := v.d
	return v.live() && !v.panels.blocked.Peek() && !d.ExpandUnchanged &&
		!d.DraggingLines() && !d.Comparing() && !v.stage.Shown().Empty()
}

func (v *viewer) expandAt(side editor.DiffSide, y float64) bool {
	d := v.d
	top := v.panels.placedOrigin + y
	for ds, sep := range v.panels.separators {
		if d.Connectors && d.Layout == editor.DiffSplit && ds.Blank != (side == editor.DiffNew) {
			continue
		}
		// Native separators snap to device pixels.
		if sep.Valid() && math.Abs(float64(sep.LayoutBounds().Y)-top) < 1 {
			v.noteExpansion(ds)
			ds.ExpandAll()
			return true
		}
	}
	return false
}

func (v *viewer) showLine(y float64) {
	d := v.d
	h := v.panelLineHeight()
	if d.FitContent {
		v.stage.Reveal(ui.Rect{Y: float32(y), W: 1, H: h})
	} else {
		d.SetScrollY(y - (d.ViewportHeight()-float64(h))/2)
	}
}

func (v *viewer) finishJump() {
	d, j := v.d, v.panels.jump
	v.panels.jump = nil
	if !v.canJump() || v.panels.open() || d.ScrollY() != j.scroll ||
		v.config.Peek().paneGen != j.paneGen || d.FitContent != j.fit || d.IgnoreWhitespace != j.ignoreWS ||
		d.Old.Version() != j.oldVersion || d.New.Version() != j.newVersion ||
		d.ActiveSide() != j.side || d.CursorPos() != j.target {
		return
	}
	y := d.LineTop(j.side, j.target.Line)
	if j.expanded {
		v.showLine(y)
	} else if v.expandAt(j.side, y) {
		// Expansion of the first gap normally pins its next line. The
		// pending destination owns the scroll until the next layout.
		if !d.FitContent {
			d.SetScrollY(j.scroll)
		}
		j.expanded = true
		v.panels.jump = j
	} else if !j.retried {
		// An unrelated layout revision (such as an annotation above the gap)
		// may have shifted the separator off-screen; recenter once.
		j.retried = true
		v.showLine(y)
		j.scroll = d.ScrollY()
		v.panels.jump = j
	}
}
