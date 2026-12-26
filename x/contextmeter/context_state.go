package contextmeter

import (
	"math"
	"slices"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
)

// ContextRef identifies the original program, session, window incarnation and
// confirmed snapshot (or request). Source changes require a new snapshot ID.
type ContextRef struct {
	// Program identifies the host program or agent owning the context window.
	Program string
	// Session identifies the host session within Program.
	Session string
	// Window identifies the context window incarnation within Session.
	Window string
	// Snapshot identifies the confirmed snapshot revision for this observation.
	Snapshot string
	// Request identifies the request associated with this observation when applicable.
	Request string
	// Source identifies the observation source; source changes require a new Snapshot ID.
	Source string
}

// ContextAmount preserves caller formatting and precision. Amount is used for
// capacity geometry and occupancy tone, in the same unit as Window.
// Unknown is not zero.
type ContextAmount struct {
	// Known reports whether Amount represents a known observation rather than a missing value.
	Known bool
	// Amount is the numeric quantity used for geometry and occupancy tone in the same unit as Window.
	Amount float64
	// Text is the caller-formatted display text for this quantity.
	Text string
	// Quality is an optional caller-supplied qualifier describing observation precision or basis.
	Quality string
}

// ContextCategory is a non-overlapping estimate from the snapshot's scope.
// ID must be nonempty, unique within the snapshot, and stable across updates.
// Unaddressable categories are displayed without category actions.
// Percent is caller formatted against the maximum window, never category sum.
// Color may be transparent to use the shared theme sequence.
// Readable alone is insufficient: the host must also provide a Read callback.
type ContextCategory struct {
	// ID uniquely identifies the category within the snapshot and remains stable across updates.
	ID string
	// Name is the display label for the category.
	Name string
	// Percent is the caller-formatted share of the maximum window.
	Percent string
	// Value holds the category's observed amount and formatting.
	Value ContextAmount
	// Color overrides the swatch color; a transparent color uses the shared theme palette sequence.
	Color s.Color
	// Readable reports whether this category supports host read inspection when a Read callback is also supplied.
	Readable bool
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
// Model and Reasoning supply short host-localized identity labels and ModelIcon
// supplies an optional read-only brand mark for ContextWindow headers. Threshold
// is an optional fraction in (0, 1] marking the host's compaction threshold; it
// never executes automatic compaction. Buffer reserves capacity without adding
// to observed Used; nil omits it and a non-nil unknown amount remains unknown.
// Compaction records the host-reported compaction lifecycle for this snapshot.
type ContextSnapshot struct {
	// Readable reports whether full-context read inspection is available independently of category readability.
	Readable bool
	// Ref identifies the snapshot's program, session, window, and revision.
	Ref ContextRef
	// Scope names the program or session described by the snapshot.
	Scope string
	// Basis describes how the observation was captured (for example, latest confirmed snapshot or recent request).
	Basis string
	// At is the caller-formatted observation timestamp including timezone.
	At string
	// Detail explains partial, delayed, or stale coverage.
	Detail string
	// Body describes context availability independently of totals and categories.
	Body string
	// Percent optionally supplies caller-formatted percentage text for the Used/Window reading.
	Percent string
	// SourceLabel names the human-readable observation source.
	SourceLabel string
	// Used is the observed consumed context amount.
	Used ContextAmount
	// Window is the total maximum context window capacity.
	Window ContextAmount
	// Remaining is the host-supplied remaining capacity, never inferred from category estimates.
	Remaining ContextAmount
	// Categories lists non-overlapping category breakdowns within the snapshot scope.
	Categories []ContextCategory
	// CategoriesComparable asserts shared source, snapshot, unit, and non-overlap so categories can be charted together.
	CategoriesComparable bool
	// CategoriesEstimated marks category totals as independent readable-content estimates charted without reconciling to Used.
	CategoriesEstimated bool
	// Model supplies a short host-localized model identity label for ContextWindow headers.
	Model string
	// Reasoning supplies a short host-localized reasoning effort or mode label.
	Reasoning string
	// ModelIcon supplies an optional read-only brand icon for ContextWindow headers.
	ModelIcon *ui.SVG
	// Threshold is an optional fraction in (0, 1] marking the host's compaction threshold line.
	Threshold float64
	// Buffer optionally reserves capacity without adding to Used; nil omits the reserved segment.
	Buffer *ContextAmount
	// Compaction records the host-reported compaction lifecycle state for this snapshot.
	Compaction ContextCompaction
}

// ContextRead is an immutable reading intent for the original snapshot. Empty
// Category requests full context; it does not execute a model or compression.
type ContextRead struct {
	// Ref identifies the exact displayed snapshot for which reading was requested.
	Ref ContextRef
	// Category identifies the selected category ID, or is empty to request reading the full context.
	Category string
}

// publishedSnapshot is an immutable snapshot publication shared across mounted
// views without cloning on every tracked read.
type publishedSnapshot struct {
	snap       ContextSnapshot
	refGen     uint64
	compactGen uint64
}

var zeroPublishedSnapshot = &publishedSnapshot{}

func cloneContextSnapshot(v ContextSnapshot) ContextSnapshot {
	v.Categories = slices.Clone(v.Categories)
	v.Compaction.Phase = ContextCompactionPhase(metercore.NormalizeCompactionPhase(metercore.CompactionPhase(v.Compaction.Phase), false))
	v.Compaction.Targets = slices.Clone(v.Compaction.Targets)
	if v.Buffer != nil {
		b := *v.Buffer
		v.Buffer = &b
	}
	return v
}

// ContextCapacityState belongs to one original object/window. Retain it while
// hidden. Updates preserve disclosure preferences; disposal belongs to the host.
// No Context or Element is retained. A zero ContextCapacityState is safe to use
// outside a window and initializes its reactive signals lazily. Never copy a
// ContextCapacityState after first use.
type ContextCapacityState struct {
	mu                  sync.Mutex
	pub                 *publishedSnapshot
	core                metercore.ContextStateCore
	compactGen          uint64
	windowCollapsed     bool
	categoriesCollapsed bool
	pubSig              *ui.Signal[*publishedSnapshot]
	openSig             *ui.Signal[bool]
	expandedSig         *ui.Signal[bool]
	windowExpSig        *ui.Signal[bool]
	categoriesExpSig    *ui.Signal[bool]
	anchorFocusSig      *ui.Signal[bool]
}

// NewContextCapacityState initializes once outside rendering. Safe to call
// outside an active window.
func NewContextCapacityState(snapshot ContextSnapshot) *ContextCapacityState {
	snap := cloneContextSnapshot(snapshot)
	pub := &publishedSnapshot{snap: snap}
	return &ContextCapacityState{
		pub:  pub,
		core: metercore.ContextStateCore{Ref: toCoreRef(snap.Ref)},
	}
}

func (st *ContextCapacityState) ensurePubSigLocked() *ui.Signal[*publishedSnapshot] {
	if st.pubSig == nil {
		if st.pub == nil {
			st.pub = &publishedSnapshot{}
		}
		st.pubSig = ui.NewSignal(st.pub)
	}
	return st.pubSig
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

func (st *ContextCapacityState) ensureWindowExpSigLocked() *ui.Signal[bool] {
	if st.windowExpSig == nil {
		st.windowExpSig = ui.NewSignal(!st.windowCollapsed)
	}
	return st.windowExpSig
}

func (st *ContextCapacityState) ensureCategoriesExpSigLocked() *ui.Signal[bool] {
	if st.categoriesExpSig == nil {
		st.categoriesExpSig = ui.NewSignal(!st.categoriesCollapsed)
	}
	return st.categoriesExpSig
}

func (st *ContextCapacityState) ensureAnchorFocusSigLocked() *ui.Signal[bool] {
	if st.anchorFocusSig == nil {
		st.anchorFocusSig = ui.NewSignal(false)
	}
	return st.anchorFocusSig
}

func (st *ContextCapacityState) ensurePubSig() *ui.Signal[*publishedSnapshot] {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.ensurePubSigLocked()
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

func (st *ContextCapacityState) ensureWindowExpSig() *ui.Signal[bool] {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.ensureWindowExpSigLocked()
}

func (st *ContextCapacityState) ensureCategoriesExpSig() *ui.Signal[bool] {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.ensureCategoriesExpSigLocked()
}

func (st *ContextCapacityState) ensureAnchorFocusSig() *ui.Signal[bool] {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.ensureAnchorFocusSigLocked()
}

func (st *ContextCapacityState) published() *publishedSnapshot {
	if st == nil {
		return zeroPublishedSnapshot
	}
	if pub := st.ensurePubSig().Get(); pub != nil {
		return pub
	}
	return zeroPublishedSnapshot
}

func (st *ContextCapacityState) publishedPeek() *publishedSnapshot {
	if st == nil {
		return zeroPublishedSnapshot
	}
	if pub := st.ensurePubSig().Peek(); pub != nil {
		return pub
	}
	return zeroPublishedSnapshot
}

// Snapshot returns a detached value, including detached categories, compaction
// targets, and buffer, and registers a reactive dependency on the first tracked
// read. Safe on nil or outside a window.
func (st *ContextCapacityState) Snapshot() ContextSnapshot {
	if st == nil {
		return ContextSnapshot{}
	}
	return cloneContextSnapshot(st.published().snap)
}

func sameContextFloat(a, b float64) bool {
	return a == b || math.IsNaN(a) && math.IsNaN(b)
}

func sameContextAmount(a, b ContextAmount) bool {
	return a.Known == b.Known && sameContextFloat(a.Amount, b.Amount) && a.Text == b.Text && a.Quality == b.Quality
}

func sameContextSVG(a, b *ui.SVG) bool {
	return a == b || a != nil && b != nil && *a == *b
}

func sameContextSnapshot(a, b ContextSnapshot) bool {
	if a.Readable != b.Readable || a.Ref != b.Ref || a.Scope != b.Scope || a.Basis != b.Basis ||
		a.At != b.At || a.Detail != b.Detail || a.Body != b.Body || a.Percent != b.Percent ||
		a.SourceLabel != b.SourceLabel ||
		a.Model != b.Model || a.Reasoning != b.Reasoning || !sameContextSVG(a.ModelIcon, b.ModelIcon) ||
		!sameContextFloat(a.Threshold, b.Threshold) {
		return false
	}
	if a.Compaction.ID != b.Compaction.ID || a.Compaction.Phase != b.Compaction.Phase ||
		a.Compaction.SummaryCategoryID != b.Compaction.SummaryCategoryID ||
		!sameContextAmount(a.Compaction.Released, b.Compaction.Released) ||
		a.Compaction.Detail != b.Compaction.Detail ||
		!slices.EqualFunc(a.Compaction.Targets, b.Compaction.Targets, func(x, y ContextCompactionTarget) bool {
			return x.CategoryID == y.CategoryID && sameContextFloat(x.Amount, y.Amount)
		}) {
		return false
	}
	return samePlanInputs(&a, &b)
}

// The plan and its detail rows share these immutable inputs. Changes to
// operation status or source metadata leave both projections intact.
func samePlanInputs(a, b *ContextSnapshot) bool {
	if !sameContextAmount(a.Used, b.Used) || !sameContextAmount(a.Window, b.Window) || !sameContextAmount(a.Remaining, b.Remaining) ||
		a.CategoriesComparable != b.CategoriesComparable || a.CategoriesEstimated != b.CategoriesEstimated || (a.Detail == "") != (b.Detail == "") ||
		(a.Buffer == nil) != (b.Buffer == nil) || a.Buffer != nil && !sameContextAmount(*a.Buffer, *b.Buffer) {
		return false
	}
	return slices.EqualFunc(a.Categories, b.Categories, func(x, y ContextCategory) bool {
		return x.ID == y.ID && x.Name == y.Name && x.Percent == y.Percent &&
			sameContextAmount(x.Value, y.Value) && x.Color == y.Color && x.Readable == y.Readable
	})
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
	oldRef := st.core.Ref
	var oldCompID string
	var oldCompPhase ContextCompactionPhase
	if st.pub != nil {
		oldCompID = st.pub.snap.Compaction.ID
		oldCompPhase = st.pub.snap.Compaction.Phase
	}
	if !st.core.Update(toCoreRef(expected), toCoreRef(next.Ref)) {
		st.mu.Unlock()
		return false
	}
	if st.pub != nil && st.core.Ref == oldRef && sameContextSnapshot(st.pub.snap, next) {
		st.mu.Unlock()
		return true
	}
	cloned := cloneContextSnapshot(next)
	if st.core.Ref != oldRef || cloned.Compaction.ID != oldCompID || cloned.Compaction.Phase != oldCompPhase {
		st.compactGen++
	}
	pub := &publishedSnapshot{
		snap:       cloned,
		refGen:     st.core.RefGen,
		compactGen: st.compactGen,
	}
	st.pub = pub
	pubSig := st.pubSig
	st.mu.Unlock()

	if pubSig != nil {
		pubSig.Set(pub)
	}
	return true
}

// Dismiss closes the local capacity popover presentation while preserving
// disclosure preferences so the state stays reusable. Safe on a nil receiver,
// outside a window, and idempotent.
func (st *ContextCapacityState) Dismiss() {
	if st == nil {
		return
	}
	st.mu.Lock()
	st.core.Dismiss()
	openSig := st.openSig
	st.mu.Unlock()
	if openSig != nil && openSig.Peek() {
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
	openSig := st.openSig
	st.mu.Unlock()
	if openSig != nil && openSig.Peek() != open {
		openSig.Set(open)
	}
}

// Expanded reports whether category details are currently expanded inside the
// capacity popover and registers a reactive dependency on the first tracked
// read. It is independent of ContextWindow disclosures. Safe on nil or outside
// a window.
func (st *ContextCapacityState) Expanded() bool {
	if st == nil {
		return false
	}
	return st.ensureExpandedSig().Get()
}

// SetExpanded updates whether category details are expanded inside the capacity
// popover. Safe on nil or outside a window.
func (st *ContextCapacityState) SetExpanded(expanded bool) {
	if st == nil {
		return
	}
	st.mu.Lock()
	st.core.Expanded = expanded
	expSig := st.expandedSig
	st.mu.Unlock()
	if expSig != nil && expSig.Peek() != expanded {
		expSig.Set(expanded)
	}
}

// WindowExpanded reports whether the ContextWindow card body is expanded and
// registers a reactive dependency on the first tracked read. Defaults to true
// for new and zero-value states. Independent of popover Open and Expanded.
// Safe on nil or outside a window.
func (st *ContextCapacityState) WindowExpanded() bool {
	if st == nil {
		return false
	}
	return st.ensureWindowExpSig().Get()
}

// SetWindowExpanded updates whether the ContextWindow card body is expanded.
// Safe on nil or outside a window.
func (st *ContextCapacityState) SetWindowExpanded(expanded bool) {
	if st == nil {
		return
	}
	st.mu.Lock()
	st.windowCollapsed = !expanded
	sig := st.windowExpSig
	st.mu.Unlock()
	if sig != nil && sig.Peek() != expanded {
		sig.Set(expanded)
	}
}

// CategoriesExpanded reports whether the ContextWindow category list disclosure
// is expanded and registers a reactive dependency on the first tracked read.
// Defaults to true for new and zero-value states. Independent of popover
// Expanded and ContextWindow card expansion. Safe on nil or outside a window.
func (st *ContextCapacityState) CategoriesExpanded() bool {
	if st == nil {
		return false
	}
	return st.ensureCategoriesExpSig().Get()
}

// SetCategoriesExpanded updates whether the ContextWindow category list
// disclosure is expanded. Safe on nil or outside a window.
func (st *ContextCapacityState) SetCategoriesExpanded(expanded bool) {
	if st == nil {
		return
	}
	st.mu.Lock()
	st.categoriesCollapsed = !expanded
	sig := st.categoriesExpSig
	st.mu.Unlock()
	if sig != nil && sig.Peek() != expanded {
		sig.Set(expanded)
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
	return st.published().refGen
}

func (st *ContextCapacityState) currentRefGen() uint64 {
	return st.publishedPeek().refGen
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

func toCoreSnapshot(v ContextSnapshot) metercore.ContextSnapshotInput {
	catBuf := make([]metercore.ContextCategoryInput, len(v.Categories))
	for i := range v.Categories {
		cat := v.Categories[i]
		catBuf[i] = metercore.ContextCategoryInput{
			ID:       cat.ID,
			Name:     cat.Name,
			Percent:  cat.Percent,
			Value:    toCoreAmount(cat.Value),
			Readable: cat.Readable,
		}
	}
	return metercore.ContextSnapshotInput{
		Used:                 toCoreAmount(v.Used),
		Window:               toCoreAmount(v.Window),
		Remaining:            toCoreAmount(v.Remaining),
		Detail:               v.Detail,
		Categories:           catBuf,
		CategoriesComparable: v.CategoriesComparable,
		CategoriesEstimated:  v.CategoriesEstimated,
	}
}
