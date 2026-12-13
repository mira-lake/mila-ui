package diffviewercore

import (
	"math"
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// StatsStatus mirrors the completeness and countability status of diff
// statistics without UI dependencies.
type StatsStatus uint8

const (
	// StatsUnknown means no observation is available; it is the zero value.
	StatsUnknown StatsStatus = iota
	// StatsComplete means both supplied counts cover the complete comparison.
	StatsComplete
	// StatsPartial means counts cover only the observed part of a comparison.
	StatsPartial
	// StatsPending means counting has not finished; supplied counts are ignored.
	StatsPending
	// StatsBinary means the comparison is binary, with no line counts.
	StatsBinary
	// StatsUncountable means line counts do not apply for another reason.
	StatsUncountable
)

// StatsVariant selects the presentation of standalone change statistics.
type StatsVariant uint8

const (
	// StatsNumbers shows exact addition and deletion counts.
	StatsNumbers StatsVariant = iota
	// StatsBar shows a five-cell overview bar.
	StatsBar
	// StatsCompact shows abbreviated figures.
	StatsCompact
)

// BarCellKind classifies each of the five cells in a StatsBar overview.
type BarCellKind uint8

const (
	// BarCellEmpty renders a neutral unfilled cell.
	BarCellEmpty BarCellKind = iota
	// BarCellAdded renders an added-lines cell.
	BarCellAdded
	// BarCellDeleted renders a deleted-lines cell.
	BarCellDeleted
	// BarCellPendingBright renders an active alternating cell while pending.
	BarCellPendingBright
)

var statsStatusKeys = [...]string{
	"inlineStatsUnknown",
	"inlineStatsComplete",
	"inlineStatsPartial",
	"inlineStatsPending",
	"inlineStatsBinary",
	"inlineStatsUncountable",
}

// NormalizeStatsStatus clamps out-of-range status values to StatsUnknown.
func NormalizeStatsStatus(s StatsStatus) StatsStatus {
	if int(s) >= len(statsStatusKeys) {
		return StatsUnknown
	}
	return s
}

// StatsStatusKey returns the localization key for the normalized status.
func StatsStatusKey(s StatsStatus) string {
	return statsStatusKeys[NormalizeStatsStatus(s)]
}

// IsCountedStatus reports whether s carries numeric line counts.
func IsCountedStatus(s StatsStatus) bool {
	s = NormalizeStatsStatus(s)
	return s == StatsComplete || s == StatsPartial
}

// CompactStatusShort returns the short localization key or literal glyph used
// when a non-counted status is rendered in compact or bar form.
func CompactStatusShort(status StatsStatus, fallback string) (i18nKey, literal string) {
	switch NormalizeStatsStatus(status) {
	case StatsBinary:
		return "inlineStatsBinaryShort", ""
	case StatsUncountable:
		return "inlineStatsUncountableShort", ""
	case StatsUnknown:
		return "", "—"
	default:
		return "", fallback
	}
}

var compactCountUnits = [6]struct {
	div    uint64
	suffix string
}{
	{1_000_000_000_000_000_000, "E"},
	{1_000_000_000_000_000, "P"},
	{1_000_000_000_000, "T"},
	{1_000_000_000, "G"},
	{1_000_000, "M"},
	{1_000, "k"},
}

// CompactCount abbreviates large line counts with decimal SI suffixes
// (k, M, G, T, P, E) using integer floor division.
func CompactCount(n uint64) string {
	for _, unit := range compactCountUnits {
		if n >= unit.div {
			return strconv.FormatUint(n/unit.div, 10) + unit.suffix
		}
	}
	return strconv.FormatUint(n, 10)
}

// StatsCells distributes added and deleted line counts across the five cells
// of a statistics bar using logarithmic total magnitude while preserving both
// signs whenever both counts are non-zero.
func StatsCells(added, deleted uint64) (green, red int) {
	// Convert before addition: the caller's two uint64 counts may overflow a sum.
	total := float64(added) + float64(deleted)
	if total == 0 {
		return 0, 0
	}
	filled := min(5, max(1, int(math.Ceil(math.Log10(total+1)*2))))
	if added > 0 && deleted > 0 {
		filled = max(2, filled)
	}
	green = int(math.Round(float64(added) / total * float64(filled)))
	// Preserve both signs even when a minority is too small to round to a cell.
	if added > 0 && deleted > 0 && filled >= 2 {
		green = min(filled-1, max(1, green))
	}
	return green, filled - green
}

// ClassifyBarCells assigns each of the five bar slots its semantic cell kind
// for the given counts and normalized status.
func ClassifyBarCells(added, deleted uint64, status StatsStatus) [5]BarCellKind {
	var cells [5]BarCellKind
	status = NormalizeStatsStatus(status)
	if status == StatsPending {
		for i := range cells {
			if i%2 == 0 {
				cells[i] = BarCellPendingBright
			}
		}
		return cells
	}
	green, red := StatsCells(added, deleted)
	for i := range cells {
		if i < green {
			cells[i] = BarCellAdded
		} else if i < green+red {
			cells[i] = BarCellDeleted
		}
	}
	return cells
}

// GroupedCount inserts ASCII comma thousands separators into a decimal digit
// string.
func GroupedCount(digits string) string {
	var b strings.Builder
	b.Grow(len(digits) + (len(digits)-1)/3)
	for i := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(digits[i])
	}
	return b.String()
}

// StatsCountVisibility determines whether the added and deleted numeric columns
// should be visually rendered under omitZero. When both counts are zero, both
// columns stay visible.
func StatsCountVisibility(added, deleted uint64, omitZero bool) (showAdded, showDeleted bool) {
	return !omitZero || added > 0 || deleted == 0, !omitZero || deleted > 0 || added == 0
}

// ValidCountWidth reports whether w is a positive finite numeric column width.
func ValidCountWidth(w float32) bool {
	return w > 0 && w <= math.MaxFloat32
}

// FormatCountLabels formats the visible added and deleted count labels (without
// leading sign prefixes) for StatsNumbers or StatsCompact variants.
func FormatCountLabels(added, deleted uint64, addedDec, deletedDec string, variant StatsVariant) (addText, delText string) {
	if variant == StatsCompact {
		return CompactCount(added), CompactCount(deleted)
	}
	return addedDec, deletedDec
}

// StatsValue holds the normalized status and formatted semantic value strings
// for one DiffStats observation.
type StatsValue struct {
	Status        StatsStatus
	Added         string
	Deleted       string
	Value         string
	PrefixedValue string
	Counted       bool
}

// FormatStatsValue formats the semantic value and optional partial-count prefix
// from caller counts, status, and localized statusText.
func FormatStatsValue(added, deleted uint64, status StatsStatus, statusText string) StatsValue {
	status = NormalizeStatsStatus(status)
	out := StatsValue{
		Status:        status,
		Value:         statusText,
		PrefixedValue: statusText,
		Counted:       status == StatsComplete || status == StatsPartial,
	}
	if out.Counted {
		// Share decimal strings within this build, never across caller updates.
		out.Added = strconv.FormatUint(added, 10)
		out.Deleted = strconv.FormatUint(deleted, 10)
		out.Value = "+" + out.Added + " −" + out.Deleted
		out.PrefixedValue = out.Value
		if status == StatsPartial {
			out.PrefixedValue = "≥ " + out.Value
		}
	}
	return out
}

// SaturatingAddUint64 adds a and b, saturating at math.MaxUint64 and reporting
// whether unsigned overflow occurred.
func SaturatingAddUint64(a, b uint64) (sum uint64, overflow bool) {
	return kernelbase.SaturatingAddUint64(a, b)
}

// StatsAggregator accumulates per-file change statistics into one turn-level
// summary without intermediate slice allocations.
type StatsAggregator struct {
	count          int
	added          uint64
	deleted        uint64
	hasComplete    bool
	hasPartial     bool
	hasPending     bool
	hasBinary      bool
	hasUncountable bool
	hasUnknown     bool
}

// Add incorporates one file's counts and status into the aggregate.
func (a *StatsAggregator) Add(added, deleted uint64, status StatsStatus) {
	a.count++
	switch NormalizeStatsStatus(status) {
	case StatsComplete:
		a.hasComplete = true
		var ovAdd, ovDel bool
		a.added, ovAdd = SaturatingAddUint64(a.added, added)
		a.deleted, ovDel = SaturatingAddUint64(a.deleted, deleted)
		if ovAdd || ovDel {
			a.hasPartial = true
		}
	case StatsPartial:
		a.hasPartial = true
		a.added, _ = SaturatingAddUint64(a.added, added)
		a.deleted, _ = SaturatingAddUint64(a.deleted, deleted)
	case StatsPending:
		a.hasPending = true
	case StatsBinary:
		a.hasBinary = true
	case StatsUncountable:
		a.hasUncountable = true
	default:
		a.hasUnknown = true
	}
}

// Result finalizes the aggregated totals and status, returning ok=false when
// no files were added.
func (a *StatsAggregator) Result() (added, deleted uint64, status StatsStatus, ok bool) {
	if a.count == 0 {
		return 0, 0, StatsUnknown, false
	}
	if a.hasComplete || a.hasPartial {
		st := StatsComplete
		if a.hasPartial || a.hasPending || a.hasUncountable || a.hasUnknown {
			st = StatsPartial
		}
		return a.added, a.deleted, st, true
	}
	switch {
	case a.hasPending:
		return 0, 0, StatsPending, true
	case a.hasBinary && !a.hasUncountable && !a.hasUnknown:
		return 0, 0, StatsBinary, true
	case a.hasUncountable && !a.hasUnknown:
		return 0, 0, StatsUncountable, true
	default:
		return 0, 0, StatsUnknown, true
	}
}
