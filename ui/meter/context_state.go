package meter

import (
	"slices"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
)

// ContextRef identifies the original program, session, window incarnation and
// confirmed snapshot (or request). Source changes require a new snapshot ID.
type ContextRef struct{ Program, Session, Window, Snapshot, Request, Source string }

// ContextAmount preserves caller formatting and precision. Amount is used for
// capacity geometry and occupancy tone, in the same unit as Window.
// Unknown is not zero.
type ContextAmount struct {
	Known         bool
	Amount        float64
	Text, Quality string
}

// ContextCategory is a non-overlapping estimate from the snapshot's scope.
// ID must be nonempty, unique within the snapshot, and stable across updates.
// Unaddressable categories are displayed without category actions.
// Percent is caller formatted against the maximum window, never category sum.
// Color may be transparent to use the shared theme sequence.
// Readable alone is insufficient: the host must also provide a Read callback.
type ContextCategory struct {
	ID, Name, Percent string
	Value             ContextAmount
	Color             s.Color
	Readable          bool
}

// ContextSnapshot contains host-owned observations, not collected live data.
// Scope names the program/session; Basis describes the observation basis
// (for example, the latest confirmed snapshot or most recent request).
// At includes time/zone; Detail explains partial/stale coverage. Body describes
// availability independently of totals/categories. CategoriesComparable asserts
// common source, snapshot, unit and non-overlap for charting categories together.
// Readable controls full reading independently of each category.
// Percent optionally supplies host formatting for the same Used/Window reading.
// Remaining is supplied by the host, never inferred from category estimates.
// CategoriesEstimated makes ContextUsage and ContextWindow chart the independent
// readable-content estimate against Window, without reconciling it to Used or
// labelling unfilled space as available. CategoriesComparable is still required.
type ContextSnapshot struct {
	Readable                                             bool
	Ref                                                  ContextRef
	Scope, Basis, At, Detail, Body, Percent, SourceLabel string
	Used, Window, Remaining                              ContextAmount
	Categories                                           []ContextCategory
	CategoriesComparable                                 bool
	CategoriesEstimated                                  bool
}

// ContextRead is an immutable reading intent for the original snapshot. Empty
// Category requests full context; it does not execute a model or compression.
type ContextRead struct {
	Ref      ContextRef
	Category string
}

// ContextCapacityState belongs to one original object/window. Retain it while
// hidden. Updates preserve category disclosure; disposal belongs to the host.
// No Context or Element is retained. A zero ContextCapacityState is safe to use
// outside a window and initializes its reactive signals lazily.
type ContextCapacityState struct {
	mu             sync.Mutex
	snapshot       ContextSnapshot
	core           metercore.ContextStateCore
	snapSig        *ui.Signal[ContextSnapshot]
	openSig        *ui.Signal[bool]
	expandedSig    *ui.Signal[bool]
	refGenSig      *ui.Signal[uint64]
	anchorFocusSig *ui.Signal[bool]
}

// NewContextCapacityState initializes once outside rendering. Safe to call
// outside an active window.
func NewContextCapacityState(snapshot ContextSnapshot) *ContextCapacityState {
	snap := cloneContextSnapshot(snapshot)
	return &ContextCapacityState{
		snapshot:       snap,
		core:           metercore.ContextStateCore{Ref: toCoreRef(snap.Ref)},
		snapSig:        ui.NewSignalFunc(snap, nil),
		openSig:        ui.NewSignal(false),
		expandedSig:    ui.NewSignal(false),
		refGenSig:      ui.NewSignal[uint64](0),
		anchorFocusSig: ui.NewSignal(false),
	}
}

func (st *ContextCapacityState) ensureSnapSigLocked() *ui.Signal[ContextSnapshot] {
	if st.snapSig == nil {
		st.snapSig = ui.NewSignalFunc(cloneContextSnapshot(st.snapshot), nil)
	}
	return st.snapSig
}

func (st *ContextCapacityState) ensureOpenSigLocked() *ui.Signal[bool] {
	if st.openSig == nil {
		st.openSig = ui.NewSignal(st.core.Open)
	}
	return st.openSig
}

func (st *ContextCapacityState) ensureExpandedSigLocked() *ui.Signal[bool] {
	if st.expandedSig == nil {
		st.expandedSig = ui.NewSignal(st.core.Expanded)
	}
	return st.expandedSig
}

func (st *ContextCapacityState) ensureRefGenSigLocked() *ui.Signal[uint64] {
	if st.refGenSig == nil {
		st.refGenSig = ui.NewSignal(st.core.RefGen)
	}
	return st.refGenSig
}

func (st *ContextCapacityState) ensureAnchorFocusSigLocked() *ui.Signal[bool] {
	if st.anchorFocusSig == nil {
		st.anchorFocusSig = ui.NewSignal(false)
	}
	return st.anchorFocusSig
}

func (st *ContextCapacityState) ensureSnapSig() *ui.Signal[ContextSnapshot] {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.ensureSnapSigLocked()
}

func (st *ContextCapacityState) ensureOpenSig() *ui.Signal[bool] {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.ensureOpenSigLocked()
}

func (st *ContextCapacityState) ensureExpandedSig() *ui.Signal[bool] {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.ensureExpandedSigLocked()
}

func (st *ContextCapacityState) ensureRefGenSig() *ui.Signal[uint64] {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.ensureRefGenSigLocked()
}

func (st *ContextCapacityState) ensureAnchorFocusSig() *ui.Signal[bool] {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.ensureAnchorFocusSigLocked()
}

// Snapshot returns a detached value, including detached categories, and
// registers a reactive dependency on the first tracked read. Safe on nil or
// outside a window.
func (st *ContextCapacityState) Snapshot() ContextSnapshot {
	if st == nil {
		return ContextSnapshot{}
	}
	return cloneContextSnapshot(st.ensureSnapSig().Get())
}

// Update replaces observations on the owning UI thread. expected must still be
// current, and the original program/session/window cannot change. The host
// additionally rejects obsolete source revisions and requests before publishing.
// No selection is consulted. Safe on nil or outside a window.
func (st *ContextCapacityState) Update(expected ContextRef, next ContextSnapshot) bool {
	if st == nil {
		return false
	}
	st.mu.Lock()
	if !st.core.Update(toCoreRef(expected), toCoreRef(next.Ref)) {
		st.mu.Unlock()
		return false
	}
	cloned := cloneContextSnapshot(next)
	st.snapshot = cloned
	refGen := st.core.RefGen
	snapSig := st.ensureSnapSigLocked()
	refGenSig := st.ensureRefGenSigLocked()
	st.mu.Unlock()

	snapSig.Set(cloned)
	if refGenSig.Peek() != refGen {
		refGenSig.Set(refGen)
	}
	return true
}

// Close dismisses only local presentation, preserving disclosure preference.
// Safe on nil or outside a window.
func (st *ContextCapacityState) Close() {
	if st == nil {
		return
	}
	st.mu.Lock()
	st.core.Close()
	openSig := st.ensureOpenSigLocked()
	st.mu.Unlock()
	if openSig.Peek() {
		openSig.Set(false)
	}
}

// ContextRatio returns used capacity divided by the window capacity.
// The boolean is false for unknown, non-finite or invalid amounts. Valid ratios
// may exceed one; this function does not clamp over-capacity observations.
func ContextRatio(v ContextSnapshot) (float64, bool) {
	return metercore.ContextRatio(toCoreAmount(v.Used), toCoreAmount(v.Window))
}

// Open reports whether the capacity popover is currently open and registers a
// reactive dependency on the first tracked read. Safe on nil or outside a window.
func (st *ContextCapacityState) Open() bool {
	if st == nil {
		return false
	}
	return st.ensureOpenSig().Get()
}

// SetOpen updates whether the capacity popover is open. Safe on nil or outside
// a window.
func (st *ContextCapacityState) SetOpen(open bool) {
	if st == nil {
		return
	}
	st.mu.Lock()
	st.core.Open = open
	openSig := st.ensureOpenSigLocked()
	st.mu.Unlock()
	if openSig.Peek() != open {
		openSig.Set(open)
	}
}

// Expanded reports whether category details are currently expanded inside the
// popover and registers a reactive dependency on the first tracked read. Safe
// on nil or outside a window.
func (st *ContextCapacityState) Expanded() bool {
	if st == nil {
		return false
	}
	return st.ensureExpandedSig().Get()
}

// SetExpanded updates whether category details are expanded inside the popover.
// Safe on nil or outside a window.
func (st *ContextCapacityState) SetExpanded(expanded bool) {
	if st == nil {
		return
	}
	st.mu.Lock()
	st.core.Expanded = expanded
	expSig := st.ensureExpandedSigLocked()
	st.mu.Unlock()
	if expSig.Peek() != expanded {
		expSig.Set(expanded)
	}
}

// AnchorFocused reports whether focus currently resides on the capacity trigger
// button and registers a reactive dependency on the first tracked read. Safe on
// nil or outside a window.
func (st *ContextCapacityState) AnchorFocused() bool {
	if st == nil {
		return false
	}
	return st.ensureAnchorFocusSig().Get()
}

func (st *ContextCapacityState) setAnchorFocused(focused bool) {
	if st == nil {
		return
	}
	sig := st.ensureAnchorFocusSig()
	if sig.Peek() != focused {
		sig.Set(focused)
	}
}

func (st *ContextCapacityState) refGen() uint64 {
	if st == nil {
		return 0
	}
	return st.ensureRefGenSig().Get()
}

func toCoreRef(r ContextRef) metercore.ContextRef {
	return metercore.ContextRef{
		Program:  r.Program,
		Session:  r.Session,
		Window:   r.Window,
		Snapshot: r.Snapshot,
		Request:  r.Request,
		Source:   r.Source,
	}
}

func toCoreAmount(v ContextAmount) metercore.Amount {
	return metercore.Amount{Known: v.Known, Amount: v.Amount, Text: v.Text, Quality: v.Quality}
}

func toCoreAmountPtr(v *ContextAmount) *metercore.Amount {
	if v == nil {
		return nil
	}
	amt := toCoreAmount(*v)
	return &amt
}

func fromCoreAmount(v metercore.Amount) ContextAmount {
	return ContextAmount{Known: v.Known, Amount: v.Amount, Text: v.Text, Quality: v.Quality}
}

func toCoreRect(r ui.Rect) metercore.Rect {
	return metercore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func fromCoreRect(r metercore.Rect) ui.Rect {
	return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func toCoreSnapshot(v ContextSnapshot, catBuf []metercore.ContextCategoryInput) (metercore.ContextSnapshotInput, []metercore.ContextCategoryInput) {
	catBuf = catBuf[:0]
	if cap(catBuf) < len(v.Categories) {
		catBuf = make([]metercore.ContextCategoryInput, 0, len(v.Categories))
	}
	for i := range v.Categories {
		cat := v.Categories[i]
		catBuf = append(catBuf, metercore.ContextCategoryInput{
			ID:       cat.ID,
			Name:     cat.Name,
			Percent:  cat.Percent,
			Value:    toCoreAmount(cat.Value),
			Readable: cat.Readable,
		})
	}
	return metercore.ContextSnapshotInput{
		Used:                 toCoreAmount(v.Used),
		Window:               toCoreAmount(v.Window),
		Remaining:            toCoreAmount(v.Remaining),
		Detail:               v.Detail,
		Categories:           catBuf,
		CategoriesComparable: v.CategoriesComparable,
		CategoriesEstimated:  v.CategoriesEstimated,
	}, catBuf
}

func toCoreCompactionTargets(targets []ContextCompactionTarget, dst []metercore.CompactionTarget) []metercore.CompactionTarget {
	dst = dst[:0]
	if cap(dst) < len(targets) {
		dst = make([]metercore.CompactionTarget, 0, len(targets))
	}
	for i := range targets {
		dst = append(dst, metercore.CompactionTarget{
			CategoryID: targets[i].CategoryID,
			Amount:     targets[i].Amount,
		})
	}
	return dst
}

// Keep unused slices import satisfied when future helpers need it.
var _ = slices.Clone[[]ContextCategory]
