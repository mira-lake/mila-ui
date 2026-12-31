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
	// With wrapping, LineTop cannot identify the caret's visual row.
	if !d.Editable || d.FitContent || d.Wrap || !v.stage.FocusWithin() || v.panels.blocked.Peek() ||
		v.panels.jump != nil || v.panels.open() || d.DraggingLines() ||
		d.ActiveSide() != editor.DiffNew {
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
	if !compensate && a.valid && a.old == d.Old && a.new == d.New && a.cfgGen == v.cfgGen &&
		a.oldVer == oldVer && a.newVer == newVer && a.line == line &&
		a.scrollY == scrollY && a.viewH == viewH {
		return
	}
	if !v.live() {
		*a = editAnchor{}
		return
	}
	h := float64(v.panelLineHeight())
	lineTop := d.LineTop(editor.DiffNew, line)
	// Hidden rows share the separator's top with at least one neighbor.
	// The last hidden row shares it only with the preceding row.
	if h <= 0 || viewH < h || d.LineTop(editor.DiffNew, line+1) <= lineTop ||
		(line > 0 && d.LineTop(editor.DiffNew, line-1) >= lineTop) {
		// A partial edit may temporarily equal the original line. Keep
		// the active insertion point visible as its hunk disappears.
		if a.valid && a.new == d.New && a.old == d.Old && a.newVer != newVer && a.oldVer == oldVer && a.line == line {
			if compensate {
				return
			}
			v.revealLine(d.CursorPos())
		}
		*a = editAnchor{}
		return
	}
	sameSource := a.valid && a.old == d.Old && a.new == d.New && a.cfgGen == v.cfgGen && a.oldVer == oldVer
	if compensate && sameSource && newVer != a.newVer && line == a.line &&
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
		line:         line,
		lineTop:      lineTop,
		scrollY:      scrollY,
		viewH:        viewH,
		screenOffset: lineTop - scrollY,
		valid:        true,
	}
}
