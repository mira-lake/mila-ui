package metercore

import (
	"math"
	"time"
)

// Amount preserves caller formatting and precision alongside a numeric value.
type Amount struct {
	Known         bool
	Amount        float64
	Text, Quality string
}

// AmountValid reports whether v is known, finite, and non-negative.
func AmountValid(v Amount) bool {
	return v.Known && IsFinite(v.Amount) && v.Amount >= 0
}

// ContextRatio returns used/window when both amounts are valid and window is
// strictly positive, returning (0, false) otherwise. Valid ratios may exceed 1.
func ContextRatio(used, window Amount) (float64, bool) {
	if !used.Known || !window.Known || !IsFinite(used.Amount) || !IsFinite(window.Amount) || used.Amount < 0 || window.Amount <= 0 {
		return 0, false
	}
	ratio := used.Amount / window.Amount
	if !IsFinite(ratio) {
		return 0, false
	}
	return ratio, true
}

// ContextPercentRatio returns ContextRatio(used, window) and verifies that its
// percentage representation (ratio*100) is finite.
func ContextPercentRatio(used, window Amount) (float64, bool) {
	ratio, known := ContextRatio(used, window)
	if !known || !IsFinite(ratio*100) {
		return 0, false
	}
	return ratio, true
}

// BudgetStatus verifies whether reserve and remaining reconcile with used and
// window. Callers must ensure used and window are already valid and used <= window.
func BudgetStatus(used, window, remaining Amount, reserve *Amount) (reserveValid, complete bool) {
	if !AmountValid(used) || !window.Known || !FinitePositive(window.Amount) || used.Amount > window.Amount {
		return false, false
	}
	total := used.Amount
	if reserve != nil {
		if !AmountValid(*reserve) {
			return false, false
		}
		total += reserve.Amount
		if !IsFinite(total) || total-window.Amount > RelativeTolerance*window.Amount {
			return false, false
		}
	}
	return true, AmountValid(remaining) && UsageMatches(total+remaining.Amount, window.Amount)
}

// ContextRef identifies the original program, session, window incarnation, and
// confirmed snapshot or request.
type ContextRef struct {
	Program, Session, Window, Snapshot, Request, Source string
}

// ContextRead identifies a full-context or single-category read intent.
type ContextRead struct {
	Ref      ContextRef
	Category string
}

// ContextStateCore owns the pure, UI-independent presentation state and ref
// generation tracking for a mounted context capacity indicator and popover.
type ContextStateCore struct {
	Ref      ContextRef
	Open     bool
	Expanded bool
	RefGen   uint64
}

// Update validates expected against the current Ref and ensures program,
// session, and window identity do not change. It advances RefGen when any
// field of Ref changes.
func (s *ContextStateCore) Update(expected, next ContextRef) bool {
	old := s.Ref
	if expected != old || next.Program != old.Program || next.Session != old.Session || next.Window != old.Window {
		return false
	}
	if next != old {
		s.RefGen++
	}
	s.Ref = next
	return true
}

// Dismiss closes local popover presentation while preserving category disclosure.
func (s *ContextStateCore) Dismiss() {
	s.Open = false
}

// CanRead reports whether target is currently actionable given open/expanded
// state, exact ref identity, snapshot readability, and unique category
// addressability queried through categoryAt.
func (s *ContextStateCore) CanRead(target ContextRead, snapshotReadable bool, categoryCount int, categoryAt func(i int) (id string, readable bool)) bool {
	if !s.Open || s.Ref != target.Ref {
		return false
	}
	if target.Category == "" {
		return snapshotReadable
	}
	if !s.Expanded || categoryAt == nil {
		return false
	}
	found := false
	for i := range categoryCount {
		id, readable := categoryAt(i)
		if id == target.Category {
			if found || !readable {
				return false
			}
			found = true
		}
	}
	return found
}

// CompactionPhase mirrors host-reported context compaction lifecycle states.
type CompactionPhase uint8

const (
	// CompactionIdle indicates no active compaction operation.
	CompactionIdle CompactionPhase = iota
	// CompactionRunning indicates compaction is actively running.
	CompactionRunning
	// CompactionDone indicates compaction completed.
	CompactionDone
	// CompactionFailed indicates compaction failed.
	CompactionFailed
	// CompactionCancelled indicates compaction was cancelled.
	CompactionCancelled
)

// CompactionTarget identifies an older prefix targeted for compaction within a category.
type CompactionTarget struct {
	CategoryID string
	Amount     float64
}

// CompactionFact is the UI-independent view of a host compaction report.
type CompactionFact struct {
	ID                string
	Phase             CompactionPhase
	Targets           []CompactionTarget
	SummaryCategoryID string
	Released          Amount
	Detail            string
}

// NormalizeCompactionPhase promotes Idle to Running when the legacy compacting
// shorthand flag is set.
func NormalizeCompactionPhase(phase CompactionPhase, compacting bool) CompactionPhase {
	if phase == CompactionIdle && compacting {
		return CompactionRunning
	}
	return phase
}

// CompactionStatus tracks compaction phase transitions and retains the most
// recent terminal receipt across updates.
type CompactionStatus struct {
	OperationID string
	Phase       CompactionPhase
	PhaseAt     time.Time
	LastReceipt CompactionFact
}

// Observe records the latest compaction report at now and reports whether the
// operation identity or phase changed.
func (s *CompactionStatus) Observe(now time.Time, fact CompactionFact) bool {
	changed := s.OperationID != fact.ID || s.Phase != fact.Phase
	if changed {
		s.OperationID = fact.ID
		s.Phase = fact.Phase
		s.PhaseAt = now
	}
	switch fact.Phase {
	case CompactionDone, CompactionFailed, CompactionCancelled:
		s.LastReceipt = CompactionFact{
			Phase:    fact.Phase,
			Detail:   fact.Detail,
			Released: fact.Released,
		}
	}
	return changed
}

// DoneGlyphRemaining returns the remaining duration to hold the completion
// check glyph after CompactionDone, or 0 when expired or in another phase.
func (s *CompactionStatus) DoneGlyphRemaining(now time.Time, hold time.Duration) time.Duration {
	if s.Phase != CompactionDone || hold <= 0 {
		return 0
	}
	rem := s.PhaseAt.Add(hold).Sub(now)
	if rem <= 0 {
		return 0
	}
	return rem
}

// ContextCategoryInput is the UI-independent representation of a context category.
type ContextCategoryInput struct {
	ID, Name, Percent string
	Value             Amount
	Readable          bool
}

// ContextSnapshotInput is the UI-independent subset of a context snapshot
// needed for planning tracks, grids, and breakdown tables.
type ContextSnapshotInput struct {
	Used, Window, Remaining Amount
	Detail                  string
	Categories              []ContextCategoryInput
	CategoriesComparable    bool
	CategoriesEstimated     bool
}

// CountCategoryIDs tallies occurrences of each category ID into dst (reusing it
// when non-nil) so callers can test uniqueness without repeated map allocations.
func CountCategoryIDs(dst map[string]int, categories []ContextCategoryInput) map[string]int {
	if dst == nil {
		dst = make(map[string]int, len(categories))
	} else {
		clear(dst)
	}
	for i := range categories {
		dst[categories[i].ID]++
	}
	return dst
}

// CategoryKey builds an ItemKey for category index and reports whether it is
// uniquely addressable by its host ID.
func CategoryKey(index int, id string, counts map[string]int) (ItemKey, bool) {
	if id == "" || counts[id] != 1 {
		return ItemKey{Kind: ItemCategory, Fallback: index + 1}, false
	}
	return ItemKey{ID: id, Kind: ItemCategory}, true
}

// NoticeKind classifies semantic status notices emitted during context planning.
type NoticeKind uint8

const (
	// NoticeNone indicates no notice is needed.
	NoticeNone NoticeKind = iota
	// NoticeObservedOver indicates observed usage exceeds the window while plotting readable estimates.
	NoticeObservedOver
	// NoticeOver indicates observed usage exceeds the window.
	NoticeOver
	// NoticeReadableUnavailable indicates readable category estimates cannot be charted.
	NoticeReadableUnavailable
	// NoticeContextUnknown indicates observed usage or window is unknown or invalid.
	NoticeContextUnknown
	// NoticeMismatch indicates category totals do not match observed usage.
	NoticeMismatch
	// NoticeBudgetUnknown indicates remaining/reserve budget does not reconcile with the window.
	NoticeBudgetUnknown
)

// ContextUsageNotices records the semantic notice flags produced by PlanContextUsage.
type ContextUsageNotices struct {
	Overflow      NoticeKind
	Detail        NoticeKind
	BudgetUnknown bool
}

// ContextUsageRow describes one planned row in a context usage breakdown table.
type ContextUsageRow struct {
	Key         ItemKey
	Label       string
	Value       Amount
	Percent     string
	TrackIndex  int
	ColorSlot   int
	SourceIndex int
}

// ContextUsageLabels supplies caller-localized labels for synthetic rows/items.
type ContextUsageLabels struct {
	Used    string
	Free    string
	Reserve string
}

// ContextUsageScratch holds reusable buffers for PlanContextUsage to avoid
// steady-state heap allocations across frames.
type ContextUsageScratch struct {
	IDCounts map[string]int
	Rows     []ContextUsageRow
	Items    []TrackItem
}

// ContextUsagePlan holds the headless rows, track items, notices, and meter reading.
type ContextUsagePlan struct {
	Rows    []ContextUsageRow
	Items   []TrackItem
	Notices ContextUsageNotices
	Used    float64
	Limit   float64
	Known   bool
}

// PlanContextUsage builds breakdown rows, track items, notices, and the
// aggregate track reading for ContextUsage and ContextWindow, reusing scratch
// slices and maps when provided.
func PlanContextUsage(scratch *ContextUsageScratch, v ContextSnapshotInput, buffer *Amount, labels ContextUsageLabels) ContextUsagePlan {
	var counts map[string]int
	var rows []ContextUsageRow
	var parts []TrackItem
	if scratch != nil {
		counts = scratch.IDCounts
		rows = scratch.Rows[:0]
		parts = scratch.Items[:0]
	}
	counts = CountCategoryIDs(counts, v.Categories)
	if cap(rows) < len(v.Categories)+2 {
		rows = make([]ContextUsageRow, 0, len(v.Categories)+2)
	}
	if cap(parts) < len(v.Categories)+2 {
		parts = make([]TrackItem, 0, len(v.Categories)+2)
	}

	sum := 0.0
	comparable := v.CategoriesComparable && len(v.Categories) > 0
	for i := range v.Categories {
		cat := v.Categories[i]
		val := cat.Value
		if v.CategoriesEstimated && val.Quality == "" {
			val.Quality = "≈"
		}
		percent := "—"
		if v.CategoriesComparable {
			if cat.Percent != "" && val.Known && v.Window.Known && UsageValid(val.Amount, v.Window.Amount) {
				percent = cat.Percent
			} else {
				percent = FormatContextPercent(val, v.Window)
			}
		}
		key, addressable := CategoryKey(i, cat.ID, counts)
		rows = append(rows, ContextUsageRow{
			Key:         key,
			Label:       cat.Name,
			Value:       val,
			Percent:     percent,
			TrackIndex:  -1,
			ColorSlot:   i,
			SourceIndex: i,
		})
		if !addressable || !AmountValid(val) {
			comparable = false
		}
		sum += val.Amount
		parts = append(parts, TrackItem{
			Key:         key,
			Label:       cat.Name,
			Value:       val.Amount,
			AmountLabel: FormatContextUsageAmount(val),
			ColorSlot:   i,
			SourceIndex: i,
		})
	}

	var notices ContextUsageNotices
	finalize := func(finalRows []ContextUsageRow, finalItems []TrackItem) ContextUsagePlan {
		used, limit, known := ContextUsageTrackReading(v, finalItems)
		if scratch != nil {
			scratch.IDCounts = counts
			scratch.Rows = finalRows
			scratch.Items = finalItems
		}
		return ContextUsagePlan{
			Rows:    finalRows,
			Items:   finalItems,
			Notices: notices,
			Used:    used,
			Limit:   limit,
			Known:   known,
		}
	}

	if v.CategoriesEstimated {
		ratio, known := ContextRatio(v.Used, v.Window)
		if known && ratio > 1 {
			notices.Overflow = NoticeObservedOver
		}
		if !comparable || !v.Window.Known || !UsageValid(sum, v.Window.Amount) || sum-v.Window.Amount > RelativeTolerance*v.Window.Amount {
			notices.Detail = NoticeReadableUnavailable
			return finalize(rows, parts[:0])
		}
		if !known {
			notices.Detail = NoticeContextUnknown
		}
		for i := range rows {
			rows[i].TrackIndex = i
		}
		return finalize(rows, parts)
	}

	rows = AppendContextBudgetRows(rows, v.Remaining, v.Window, buffer, labels)
	if !v.Used.Known || !v.Window.Known || !UsageValid(v.Used.Amount, v.Window.Amount) {
		notices.Detail = NoticeContextUnknown
		return finalize(rows, parts[:0])
	}
	if v.Used.Amount > v.Window.Amount {
		notices.Overflow = NoticeOver
		parts = append(parts[:0], TrackItem{
			Key:         ItemKey{Kind: ItemUsed},
			Label:       labels.Used,
			Value:       v.Used.Amount,
			AmountLabel: FormatContextUsageAmount(v.Used),
			ColorSlot:   -1,
			SourceIndex: -1,
		})
		return finalize(rows, parts)
	}

	aligned := comparable && UsageMatches(sum, v.Used.Amount)
	if aligned {
		for i := range len(v.Categories) {
			rows[i].TrackIndex = i
		}
	} else {
		parts = append(parts[:0], TrackItem{
			Key:         ItemKey{Kind: ItemUsed},
			Label:       labels.Used,
			Value:       v.Used.Amount,
			AmountLabel: FormatContextUsageAmount(v.Used),
			ColorSlot:   -1,
			SourceIndex: -1,
		})
		if len(v.Categories) > 0 {
			notices.Detail = NoticeMismatch
		}
	}

	reserveValid, complete := BudgetStatus(v.Used, v.Window, v.Remaining, buffer)
	if complete {
		rows[len(v.Categories)].TrackIndex = len(parts)
		parts = append(parts, TrackItem{
			Key:         ItemKey{Kind: ItemFree},
			Label:       labels.Free,
			Value:       v.Remaining.Amount,
			AmountLabel: FormatContextUsageAmount(v.Remaining),
			ColorSlot:   -1,
			SourceIndex: -1,
		})
	}
	if reserveValid && buffer != nil {
		rows[len(rows)-1].TrackIndex = len(parts)
		parts = append(parts, TrackItem{
			Key:         ItemKey{Kind: ItemReserve},
			Label:       labels.Reserve,
			Value:       buffer.Amount,
			AmountLabel: FormatContextUsageAmount(*buffer),
			ColorSlot:   -1,
			SourceIndex: -1,
		})
	}
	if !complete {
		notices.BudgetUnknown = true
	}
	return finalize(rows, parts)
}

// AppendContextBudgetRows appends free and optional reserve rows onto dst.
func AppendContextBudgetRows(dst []ContextUsageRow, remaining, window Amount, buffer *Amount, labels ContextUsageLabels) []ContextUsageRow {
	dst = append(dst, ContextUsageRow{
		Key:         ItemKey{Kind: ItemFree},
		Label:       labels.Free,
		Value:       remaining,
		Percent:     FormatContextPercent(remaining, window),
		TrackIndex:  -1,
		ColorSlot:   -1,
		SourceIndex: -1,
	})
	if buffer != nil {
		dst = append(dst, ContextUsageRow{
			Key:         ItemKey{Kind: ItemReserve},
			Label:       labels.Reserve,
			Value:       *buffer,
			Percent:     FormatContextPercent(*buffer, window),
			TrackIndex:  -1,
			ColorSlot:   -1,
			SourceIndex: -1,
		})
	}
	return dst
}

// ContextUsageTrackReading computes the aggregate used, limit, and known flags
// for the public meter accessibility reading of ContextUsage and ContextWindow.
func ContextUsageTrackReading(v ContextSnapshotInput, items []TrackItem) (used, limit float64, known bool) {
	if v.CategoriesEstimated {
		for i := range items {
			used += items[i].Value
		}
		return min(used, v.Window.Amount), v.Window.Amount, len(items) > 0 && v.Window.Known && FinitePositive(v.Window.Amount)
	}
	return v.Used.Amount, math.Max(v.Window.Amount, v.Used.Amount), v.Used.Known && v.Window.Known && UsageValid(v.Used.Amount, v.Window.Amount)
}

// CapacityCategoryRow describes one planned category row in the ContextCapacity popover.
type CapacityCategoryRow struct {
	Key         ItemKey
	TrackIndex  int
	SourceIndex int
	Addressable bool
	Amount      string
	Share       string
}

// CapacityBudgetRow describes a reserve or remaining budget row in the ContextCapacity popover.
type CapacityBudgetRow struct {
	Key        ItemKey
	TrackIndex int
	Label      string
	Amount     string
	Share      string
	IsReserve  bool
	Present    bool
}

// CapacityScratch holds reusable buffers for PlanContextCapacity.
type CapacityScratch struct {
	IDCounts map[string]int
	CatRows  []CapacityCategoryRow
	CatItems []TrackItem
	Items    []TrackItem
}

// CapacityPlan holds the complete headless layout projection for ContextCapacityWith.
type CapacityPlan struct {
	Items       []TrackItem
	Denominator float64
	CatRows     []CapacityCategoryRow
	BufRow      CapacityBudgetRow
	RemRow      CapacityBudgetRow
	HasDetails  bool
}

// CapacityLabels supplies caller-localized labels for synthetic ContextCapacity items.
type CapacityLabels struct {
	Used      string
	Available string
	Reserve   string
}

// PlanContextCapacity projects the track items and detail rows for the context
// capacity popover, reusing scratch slices and maps when provided.
func PlanContextCapacity(scratch *CapacityScratch, v ContextSnapshotInput, buffer *Amount, ratio float64, known bool, labels CapacityLabels) CapacityPlan {
	var counts map[string]int
	var catRows []CapacityCategoryRow
	var catItems []TrackItem
	var items []TrackItem
	if scratch != nil {
		counts = scratch.IDCounts
		catRows = scratch.CatRows[:0]
		catItems = scratch.CatItems[:0]
		items = scratch.Items[:0]
	}
	counts = CountCategoryIDs(counts, v.Categories)
	if cap(catRows) < len(v.Categories) {
		catRows = make([]CapacityCategoryRow, 0, len(v.Categories))
	}
	if cap(catItems) < len(v.Categories) {
		catItems = make([]TrackItem, 0, len(v.Categories))
	}
	if cap(items) < len(v.Categories)+2 {
		items = make([]TrackItem, 0, len(v.Categories)+2)
	}

	catsValid := len(v.Categories) > 0 && v.CategoriesComparable
	catSum := 0.0
	for i := range v.Categories {
		cat := v.Categories[i]
		key, addressable := CategoryKey(i, cat.ID, counts)
		amt := FormatContextCapacityAmount(cat.Value)
		share := "—"
		if cat.Percent != "" && v.Window.Known && IsFinite(v.Window.Amount) && v.Window.Amount > 0 && cat.Value.Known && IsFinite(cat.Value.Amount) && cat.Value.Amount >= 0 {
			share = cat.Percent
		} else if v.CategoriesComparable {
			share = FormatContextPercent(cat.Value, v.Window)
		}
		catRows = append(catRows, CapacityCategoryRow{
			Key:         key,
			TrackIndex:  -1,
			SourceIndex: i,
			Addressable: addressable,
			Amount:      amt,
			Share:       share,
		})
		if !AmountValid(cat.Value) {
			catsValid = false
		} else {
			catSum += cat.Value.Amount
			catItems = append(catItems, TrackItem{
				Key:         key,
				Label:       cat.Name,
				Value:       cat.Value.Amount,
				AmountLabel: amt,
				ColorSlot:   i,
				SourceIndex: i,
			})
		}
	}

	denominator := 0.0
	if known {
		denominator = v.Window.Amount
		if ratio > 1 {
			items = append(items, TrackItem{
				Key:         ItemKey{Kind: ItemUsed},
				Label:       labels.Used,
				Value:       v.Window.Amount,
				AmountLabel: FormatContextCapacityAmount(v.Used),
				ColorSlot:   -1,
				SourceIndex: -1,
			})
		} else {
			useCatTrack := false
			if catsValid && IsFinite(catSum) && catSum <= v.Window.Amount*(1+RelativeTolerance) {
				if v.CategoriesEstimated {
					useCatTrack = true
				} else if UsageMatches(catSum, v.Used.Amount) {
					useCatTrack = true
				}
			}
			if useCatTrack {
				for i := range catItems {
					catRows[i].TrackIndex = len(items)
					items = append(items, catItems[i])
				}
			} else if v.Used.Amount > 0 {
				items = append(items, TrackItem{
					Key:         ItemKey{Kind: ItemUsed},
					Label:       labels.Used,
					Value:       v.Used.Amount,
					AmountLabel: FormatContextCapacityAmount(v.Used),
					ColorSlot:   -1,
					SourceIndex: -1,
				})
			}
		}
	}

	var reserveValid, budgetComplete bool
	if known && ratio <= 1 {
		reserveValid, budgetComplete = BudgetStatus(v.Used, v.Window, v.Remaining, buffer)
	}

	bufKey := ItemKey{Kind: ItemReserve}
	var bufRow CapacityBudgetRow
	bufTrackValid := false
	if buffer != nil {
		bufAmt := FormatContextCapacityAmount(*buffer)
		bufTrackValid = reserveValid && buffer.Amount > 0
		if bufTrackValid && v.CategoriesEstimated {
			total := buffer.Amount
			for i := range items {
				total += items[i].Value
			}
			bufTrackValid = IsFinite(total) && total-v.Window.Amount <= RelativeTolerance*v.Window.Amount
		}
		bufRow = CapacityBudgetRow{
			Key:        bufKey,
			TrackIndex: -1,
			Label:      labels.Reserve,
			Amount:     bufAmt,
			Share:      FormatContextPercent(*buffer, v.Window),
			IsReserve:  true,
			Present:    true,
		}
	}

	remKey := ItemKey{Kind: ItemFree}
	var remRow CapacityBudgetRow
	if AmountValid(v.Remaining) {
		remAmt := FormatContextCapacityAmount(v.Remaining)
		remRow = CapacityBudgetRow{
			Key:        remKey,
			TrackIndex: -1,
			Label:      labels.Available,
			Amount:     remAmt,
			Share:      FormatContextPercent(v.Remaining, v.Window),
			Present:    true,
		}
		if budgetComplete && !v.CategoriesEstimated {
			remRow.TrackIndex = len(items)
			items = append(items, TrackItem{
				Key:         remKey,
				Label:       labels.Available,
				Value:       v.Remaining.Amount,
				AmountLabel: remAmt,
				ColorSlot:   -1,
				SourceIndex: -1,
			})
		}
	}

	if bufRow.Present && bufTrackValid {
		bufRow.TrackIndex = len(items)
		items = append(items, TrackItem{
			Key:         bufKey,
			Label:       bufRow.Label,
			Value:       buffer.Amount,
			AmountLabel: bufRow.Amount,
			ColorSlot:   -1,
			SourceIndex: -1,
		})
	}

	if scratch != nil {
		scratch.IDCounts = counts
		scratch.CatRows = catRows
		scratch.CatItems = catItems
		scratch.Items = items
	}

	hasDetails := len(catRows) > 0 || bufRow.Present || remRow.Present || v.Detail != ""
	return CapacityPlan{
		Items:       items,
		Denominator: denominator,
		CatRows:     catRows,
		BufRow:      bufRow,
		RemRow:      remRow,
		HasDetails:  hasDetails,
	}
}

// CapacityTrackMode identifies how ContextCapacityTrack renders a snapshot.
type CapacityTrackMode uint8

const (
	// CapacityTrackUnknown indicates an unknown or invalid window/usage rail.
	CapacityTrackUnknown CapacityTrackMode = iota
	// CapacityTrackOver indicates known over-capacity saturation.
	CapacityTrackOver
	// CapacityTrackCategories indicates comparable category segments.
	CapacityTrackCategories
	// CapacityTrackUsed indicates a single aggregate used bar.
	CapacityTrackUsed
)

// CapacityTrackPlan summarizes the rendering mode and notice for ContextCapacityTrack.
type CapacityTrackPlan struct {
	Mode   CapacityTrackMode
	Ratio  float64
	Known  bool
	Total  float64
	Notice NoticeKind
}

// PlanContextCapacityTrack determines the composition mode and notice for ContextCapacityTrack.
func PlanContextCapacityTrack(used, window Amount, hasComparableCategories bool) CapacityTrackPlan {
	ratio, known := ContextPercentRatio(used, window)
	total := window.Amount
	unknown := !window.Known || !IsFinite(total) || total <= 0
	if !known && !hasComparableCategories {
		unknown = true
	}
	var mode CapacityTrackMode
	switch {
	case unknown:
		mode = CapacityTrackUnknown
	case known && ratio > 1:
		mode = CapacityTrackOver
	case hasComparableCategories:
		mode = CapacityTrackCategories
	default:
		mode = CapacityTrackUsed
	}
	var notice NoticeKind
	if !known {
		notice = NoticeContextUnknown
	} else if ratio > 1 {
		notice = NoticeOver
	}
	return CapacityTrackPlan{
		Mode:   mode,
		Ratio:  ratio,
		Known:  known,
		Total:  total,
		Notice: notice,
	}
}
