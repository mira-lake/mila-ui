package choiceface

import "github.com/egoist/mygo/ui"

// CellPulse routes one spring to the active face of a grid. Only that
// face repaints as it moves, even in a list with many mounted rows.
type CellPulse struct {
	grid     ui.Element
	gridOff  *ui.Memo[bool]
	winSize  ui.Reader[ui.Size]
	target   *ui.Signal[ui.Element]
	selected *ui.Selector[ui.Element]
	amount   *ui.Memo[float32]
	fire     func()
}

// NewCellPulse mounts the grid's feedback under its own lifetime.
func NewCellPulse(grid ui.Element) *CellPulse {
	c := ui.Current()
	target := ui.NewSignal(ui.Element{})
	gridOff := feedbackBlocked(grid, nil)
	combinedOff := ui.NewMemo(func() bool {
		return gridOff.Get() || !target.Get().Valid()
	})
	p := &CellPulse{
		grid:     grid,
		gridOff:  gridOff,
		winSize:  c.Size(),
		target:   target,
		selected: ui.NewSelector(target),
	}
	p.amount, p.fire = microPulse(combinedOff)

	// Track whether the active cell has been laid out inside the grid viewport
	// during this pulse so newly mounted cells survive the pre-layout frame
	// while scrolled-out or hidden cells stop without registering per-cell
	// InView observers.
	seenInView := false
	ui.Watch(target.Get, func(cell, prev ui.Element) {
		if prev.Valid() {
			prev.Repaint()
		}
		seenInView = false
		if !cell.Valid() {
			return
		}
		if _, inView := cellInViewport(cell, grid, p.winSize.Peek()); inView {
			seenInView = true
		}
	})
	ui.Watch(p.amount.Get, func(v, _ float32) {
		cell := target.Peek()
		if !cell.Valid() || v == 0 {
			if cell != (ui.Element{}) {
				target.Set(ui.Element{})
			}
			return
		}
		laid, inView := cellInViewport(cell, grid, p.winSize.Peek())
		if inView {
			seenInView = true
			cell.Repaint()
		} else if laid || seenInView {
			target.Set(ui.Element{})
		} else {
			cell.Repaint()
		}
	})
	return p
}

func cellInViewport(cell, grid ui.Element, win ui.Size) (laid, inView bool) {
	if !cell.Valid() {
		return true, false
	}
	cb := cell.Bounds()
	if cb.Empty() {
		return false, false
	}
	vis := cb
	if gb := grid.Bounds(); !gb.Empty() {
		vis = vis.Intersect(gb)
	}
	if win.Width > 0 && win.Height > 0 {
		vis = vis.Intersect(ui.Rect{W: win.Width, H: win.Height})
	}
	return true, !vis.Empty()
}

// Play sends the next impulse to cell.
func (p *CellPulse) Play(cell ui.Element) {
	if !cell.Valid() || p.gridOff.Peek() {
		if p.target.Peek() != (ui.Element{}) {
			p.target.Set(ui.Element{})
		}
		return
	}
	if laid, inView := cellInViewport(cell, p.grid, p.winSize.Peek()); laid && !inView {
		if p.target.Peek() != (ui.Element{}) {
			p.target.Set(ui.Element{})
		}
		return
	}
	p.target.Set(cell)
	p.fire()
}

// Get follows the spring only while cell is its current target.
func (p *CellPulse) Get(cell ui.Element) float32 {
	if p.selected.Is(cell) {
		return p.amount.Get()
	}
	return 0
}

// Peek samples the current displacement for a drawing callback.
func (p *CellPulse) Peek(cell ui.Element) float32 {
	if p.target.Peek() == cell {
		return p.amount.Peek()
	}
	return 0
}
