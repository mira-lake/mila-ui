package choiceface

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// CellPulse routes one spring to the active face of a grid. Only that
// face repaints as it moves, even in a list with many mounted rows.
type CellPulse struct {
	gridOff  *ui.Memo[bool]
	target   *ui.Signal[ui.Element]
	selected *ui.Selector[ui.Element]
	amount   *ui.Memo[float32]
	fire     func()
}

// NewCellPulse mounts the grid's feedback under its own lifetime.
func NewCellPulse(grid ui.Element) *CellPulse {
	target := ui.NewSignal(ui.Element{})
	gridOff := feedbackBlocked(grid, nil)
	combinedOff := ui.NewMemo(func() bool {
		return gridOff.Get() || !target.Get().Valid()
	})
	p := &CellPulse{
		gridOff:  gridOff,
		target:   target,
		selected: ui.NewSelector(target),
	}
	p.amount, p.fire = microPulse(combinedOff)

	ui.Watch(target.Get, func(_, prev ui.Element) {
		if prev.Valid() {
			prev.Repaint()
		}
	})
	// Combine gridOff with amount so blocking before the first spring tick
	// (while amount is still 0 at x=1) immediately clears target.
	readers.WatchUint64(func() uint64 {
		if gridOff.Get() {
			return 1
		}
		return uint64(math.Float32bits(p.amount.Get())) << 1
	}, func(next, _ uint64) {
		cell := target.Peek()
		// The grid gate covers the window. Sample nested clipping on the
		// spring tick so switching cells never mounts a probe in a recycled row.
		if next&1 != 0 || math.Float32frombits(uint32(next>>1)) == 0 || !cell.Valid() || cell.Shown().Empty() {
			if cell != (ui.Element{}) {
				target.Set(ui.Element{})
			}
			return
		}
		cell.Repaint()
	})
	return p
}

// Play sends the next impulse to cell.
func (p *CellPulse) Play(cell ui.Element) {
	if !cell.Valid() || p.gridOff.Peek() || (!cell.Bounds().Empty() && cell.Shown().Empty()) {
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
