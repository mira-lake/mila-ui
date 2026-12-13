package input

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
)

// CodeInputState retains one reactive set of verification-code slots.
// Keep one per original field/window. All methods are nil-receiver and
// zero-value safe. No previous drafts or timers are created.
type CodeInputState struct {
	cells   []*ui.Signal[string]
	cellVer []uint64
	count   *ui.Signal[int]
	rev     *ui.Signal[uint64]
}

// NewCodeInput returns an empty code with length slots. Length must be positive.
func NewCodeInput(length int) *CodeInputState {
	if length < 1 {
		panic("mila: code input length must be positive")
	}
	cells := make([]*ui.Signal[string], length)
	for i := range cells {
		cells[i] = ui.NewSignal("")
	}
	return &CodeInputState{
		cells:   cells,
		cellVer: make([]uint64, length),
		count:   ui.NewSignal(length),
		rev:     ui.NewSignal(uint64(1)),
	}
}

func (st *CodeInputState) ensureInit() bool {
	if st == nil {
		return false
	}
	if st.count == nil {
		st.count = ui.NewSignal(len(st.cells))
	}
	if st.rev == nil {
		st.rev = ui.NewSignal(uint64(1))
	}
	for len(st.cellVer) < len(st.cells) {
		st.cellVer = append(st.cellVer, 0)
	}
	return true
}

func (st *CodeInputState) bumpCellVer(i int) uint64 {
	if !st.ensureInit() || i < 0 || i >= len(st.cells) {
		return 0
	}
	st.cellVer[i]++
	return st.cellVer[i]
}

func (st *CodeInputState) bumpAllCellVers() {
	if !st.ensureInit() {
		return
	}
	for i := range st.cellVer {
		st.cellVer[i]++
	}
}

func (st *CodeInputState) getCellVer(i int) uint64 {
	if st == nil || i < 0 || i >= len(st.cellVer) {
		return 0
	}
	return st.cellVer[i]
}

func (st *CodeInputState) peekLen() int {
	if st == nil || st.count == nil {
		return 0
	}
	n := st.count.Peek()
	if n < 0 {
		return 0
	}
	if n > len(st.cells) {
		return len(st.cells)
	}
	return n
}

func (st *CodeInputState) cellSignal(i int) *ui.Signal[string] {
	if st == nil || i < 0 || i >= len(st.cells) {
		return nil
	}
	return st.cells[i]
}

// Len returns the active slot count (tracked). Returns 0 for nil or zero-value state.
func (st *CodeInputState) Len() int {
	if !st.ensureInit() {
		return 0
	}
	n := st.count.Get()
	if n < 0 {
		return 0
	}
	if n > len(st.cells) {
		return len(st.cells)
	}
	return n
}

// Cell returns the value in slot i (tracked), or "" if nil or out of bounds.
func (st *CodeInputState) Cell(i int) string {
	if !st.ensureInit() {
		return ""
	}
	n := st.count.Get()
	if i < 0 || i >= n || i >= len(st.cells) {
		return ""
	}
	return st.cells[i].Get()
}

// Cells returns a snapshot copy of all active slots (tracked).
func (st *CodeInputState) Cells() []string {
	if !st.ensureInit() {
		return nil
	}
	n := st.Len()
	if n == 0 {
		return nil
	}
	out := make([]string, n)
	for i := range n {
		out[i] = st.cells[i].Get()
	}
	return out
}

func (st *CodeInputState) peekCells() []string {
	n := st.peekLen()
	if n == 0 {
		return nil
	}
	out := make([]string, n)
	for i := range n {
		out[i] = st.cells[i].Peek()
	}
	return out
}

// SetCell sets slot i to v when i is within the active slot range.
func (st *CodeInputState) SetCell(i int, v string) {
	if st == nil || st.count == nil {
		return
	}
	n := st.peekLen()
	if i < 0 || i >= n || i >= len(st.cells) {
		return
	}
	st.cells[i].Set(v)
	st.bumpCellVer(i)
	if st.rev != nil {
		st.rev.Set(st.rev.Peek() + 1)
	}
}

// SetCells replaces the active slots and contents.
func (st *CodeInputState) SetCells(cells []string) {
	if !st.ensureInit() {
		return
	}
	oldLen := st.peekLen()
	n := len(cells)
	for len(st.cells) < n {
		st.cells = append(st.cells, ui.NewSignal(""))
		st.cellVer = append(st.cellVer, 0)
	}
	for i := range n {
		st.cells[i].Set(cells[i])
	}
	for i := n; i < oldLen && i < len(st.cells); i++ {
		st.cells[i].Set("")
	}
	st.bumpAllCellVers()
	st.count.Set(n)
	st.rev.Set(st.rev.Peek() + 1)
}

// Resize changes the active slot count while preserving existing prefix values.
func (st *CodeInputState) Resize(length int) {
	if !st.ensureInit() {
		return
	}
	if length < 0 {
		length = 0
	}
	oldLen := st.peekLen()
	for len(st.cells) < length {
		st.cells = append(st.cells, ui.NewSignal(""))
		st.cellVer = append(st.cellVer, 0)
	}
	for i := length; i < oldLen && i < len(st.cells); i++ {
		st.cells[i].Set("")
	}
	st.bumpAllCellVers()
	st.count.Set(length)
	st.rev.Set(st.rev.Peek() + 1)
}

// Clear empties all active slots without changing the slot count.
func (st *CodeInputState) Clear() {
	if st == nil || st.count == nil {
		return
	}
	n := st.peekLen()
	for i := range n {
		st.cells[i].Set("")
	}
	st.bumpAllCellVers()
	if st.rev != nil {
		st.rev.Set(st.rev.Peek() + 1)
	}
}

func (st *CodeInputState) writeCells(cells []string) {
	n := min(len(cells), st.peekLen())
	for i := range n {
		if st.cells[i].Peek() != cells[i] {
			st.cells[i].Set(cells[i])
			st.bumpCellVer(i)
		}
	}
	if st.rev != nil {
		st.rev.Set(st.rev.Peek() + 1)
	}
}

// Value joins the current active slots (tracked); Complete distinguishes a full
// code from holes.
func (st *CodeInputState) Value() string {
	cells := st.Cells()
	if len(cells) == 0 {
		return ""
	}
	return strings.Join(cells, "")
}

// Complete reports whether there is at least one active slot and every slot
// contains exactly one byte (tracked). CodeInput normalizes interactive input
// to ASCII; directly assigned cells remain caller-owned and are not validated
// as digits here.
func (st *CodeInputState) Complete() bool {
	return inputcore.CodeComplete(st.Cells())
}
