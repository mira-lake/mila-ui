package choiceface

import "github.com/egoist/mygo/ui"

// CellPulse routes one spring to the active face of a grid. Only that
// face repaints as it moves, even in a list with many mounted rows.
type CellPulse struct {
	target   *ui.Signal[ui.Element]
	selected *ui.Selector[ui.Element]
	amount   *ui.Memo[float32]
	fire     func()
}

// NewCellPulse mounts the grid's feedback under its own lifetime.
func NewCellPulse(grid ui.Element) *CellPulse {
	target := ui.NewSignal(ui.Element{})
	p := &CellPulse{target: target, selected: ui.NewSelector(target)}
	p.amount, p.fire = MicroPulse(grid, func() bool { return !target.Get().Valid() })
	ui.Watch(target.Get, func(cell, prev ui.Element) {
		if prev.Valid() {
			prev.Repaint()
		}
		if !cell.Valid() {
			return
		}
		// InView first samples after layout. Its observer belongs only to the
		// current target and is released on the next activation.
		visible := cell.InView(ui.InViewOptions{})
		ui.Watch(visible.Get, func(in, was bool) {
			if was && !in {
				target.Set(ui.Element{})
			}
		})
	})
	ui.Watch(p.amount.Get, func(v, _ float32) {
		if cell := target.Peek(); cell.Valid() && v != 0 {
			cell.Repaint()
		} else {
			target.Set(ui.Element{})
		}
	})
	return p
}

// Play sends the next impulse to cell.
func (p *CellPulse) Play(cell ui.Element) {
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
