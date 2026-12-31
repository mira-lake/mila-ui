package diffviewer

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
)

// editAnchor remembers the focused editing line's viewport offset so an edit
// that expands or collapses unchanged context above it keeps the caret line in
// place within the same frame's layout pass, while respecting native reveal
// margins and deferring scroll clamping to the native diff state.
type editAnchor struct {
	old, new       *editor.Buffer
	oldVer, newVer uint64
	cfgGen         uint64
	side           editor.DiffSide
	line           int
	lineTop        float64
	scrollY        float64
	viewH          float64
	screenOffset   float64
	valid          bool
}

type editAnchorPlacer struct {
	v *viewer
}

// ContentSize reports zero intrinsic size for the passive layout-phase anchor.
func (editAnchorPlacer) ContentSize() (float32, float32) { return 0, 0 }

// Place runs same-frame edit-line scroll compensation after the diff view lays out.
func (p editAnchorPlacer) Place(float32, float32) {
	p.v.keepEditLine(true)
}

func (v *viewer) mountEditAnchor() {
	anchor, ok := paintutil.PassiveCanvas(v.stage, paintutil.AnchorStyle)
	if !ok {
		return
	}
	anchor.Placer(editAnchorPlacer{v})
	ui.Watch(v.observed.Get, func(_, prev *observation) {
		if prev != nil && anchor.Valid() {
			anchor.Relayout()
		}
	})
}

func (v *viewer) keepEditLine(compensate bool) {
	d := v.d
	a := &v.panels.editAnchor
	side := d.ActiveSide()
	if side == editor.DiffNew && !d.Editable || side == editor.DiffOld && !d.EditableOriginal ||
		!v.stage.FocusWithin() || v.panels.blocked.Peek() || v.panels.jump != nil || d.DraggingLines() {
		*a = editAnchor{}
		return
	}
	if d.Comparing() {
		return
	}
	oldVer, newVer := d.Old.Version(), d.New.Version()
	line := d.CursorPos().Line
	scrollY := d.ScrollY()
	viewH := d.ViewportHeight()
	samePane := a.valid && a.old == d.Old && a.new == d.New && a.side == side
	if !compensate && samePane && a.cfgGen == v.cfgGen &&
		a.oldVer == oldVer && a.newVer == newVer && a.line == line &&
		a.scrollY == scrollY && a.viewH == viewH {
		return
	}
	if !v.live() {
		*a = editAnchor{}
		return
	}
	lineTop := d.LineTop(side, line)
	edited := a.newVer != newVer && a.oldVer == oldVer
	if side == editor.DiffOld {
		edited = a.oldVer != oldVer && a.newVer == newVer
	}
	// A partial edit, deletion or undo can erase the hunk and fold
	// the insertion point, even when its line number changed. Wait
	// for the separator to mount before requesting expansion.
	if v.foldedLine(side, line, lineTop) {
		if samePane && edited {
			if compensate {
				return
			}
			// A query seeded from a hidden word may still be waiting
			// for its first match. Revealing it must not select that word
			// instead of the active edit.
			if len(v.panels.find.Peek()) != 0 {
				d.SetFindQuery(d.FindQuery())
			}
			v.revealLine(d.CursorPos(), true)
		}
		*a = editAnchor{}
		return
	}
	// Pixel compensation needs a single visual row and a fixed viewport.
	h := float64(v.panelLineHeight())
	if compensate && samePane && edited && a.cfgGen == v.cfgGen && line == a.line &&
		!d.Wrap && !d.FitContent && !v.panels.open() && h > 0 && viewH >= h &&
		math.Abs(lineTop-a.lineTop) >= 0.5 && a.screenOffset >= 0 && a.screenOffset+h <= viewH+0.5 {
		// Match the native diff editor's three-row reveal margin, even
		// when the layout change alone put the caret inside that margin.
		room := viewH - h
		margin := min(3*h, room/2)
		target := max(0, lineTop-min(max(a.screenOffset, margin), room-margin))
		if math.Abs(target-scrollY) >= 0.5 {
			d.SetScrollY(target)
			scrollY = d.ScrollY()
		}
	}
	*a = editAnchor{
		old:          d.Old,
		new:          d.New,
		oldVer:       oldVer,
		newVer:       newVer,
		cfgGen:       v.cfgGen,
		side:         side,
		line:         line,
		lineTop:      lineTop,
		scrollY:      scrollY,
		viewH:        viewH,
		screenOffset: lineTop - scrollY,
		valid:        true,
	}
}
