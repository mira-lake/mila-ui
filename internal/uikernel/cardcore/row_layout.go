package cardcore

import (
	"math"
	"strconv"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	narrowCardWidth      float32 = 380
	narrowGroupWidth     float32 = 460
	minReadableNameWidth float32 = 40
	comfortSummaryWidth  float32 = 44
	tightSummaryWidth    float32 = 28
	// MinElapsedReserve is the default minimum column reserve for sub-minute
	// elapsed clocks ("12.8 s") on wide rows.
	MinElapsedReserve float32 = 42
	// DefaultNameWidth is the fallback tool-name column width in DIP when the
	// caller does not supply a positive finite NameWidth.
	DefaultNameWidth float32 = 92
)

// ResolveAvailableWidth resolves the effective horizontal width in DIP from the
// element's committed layout width, falling back to the window width when
// unavailable. Non-finite or non-positive widths resolve to 0.
func ResolveAvailableWidth(boxW, windowW float32) float32 {
	if kernelbase.PosFinite32(boxW) {
		return boxW
	}
	if kernelbase.PosFinite32(windowW) {
		return windowW
	}
	return 0
}

// IsNarrowGroup reports whether a toolcall.Group should use compact header padding
// and tightened child indentation at availW.
func IsNarrowGroup(availW float32) bool {
	return kernelbase.PosFinite32(availW) && availW < narrowGroupWidth
}

// HasDiffStats reports whether at least one diff count is positive.
func HasDiffStats(added, deleted int) bool {
	return added > 0 || deleted > 0
}

func formatDiffAdded(added int) string {
	if added <= 0 {
		return ""
	}
	var buf [24]byte
	buf[0] = '+'
	return string(strconv.AppendInt(buf[:1], int64(added), 10))
}

func formatDiffDeleted(deleted int) string {
	if deleted <= 0 {
		return ""
	}
	// Preserve U+2212 MINUS SIGN ("−") for inline deletion counts.
	var buf [28]byte
	n := copy(buf[:], "−")
	return string(strconv.AppendInt(buf[:n], int64(deleted), 10))
}

// TextSpan describes one single-line styled text measurement request.
type TextSpan struct {
	Text     string
	Font     string
	Size     float32
	Weight   int
	Features string
}

// RowPlanKey uniquely captures all inputs affecting a single-line ToolCall
// header layout plan. Non-finite floats and inactive fields are canonicalized
// internally so cache lookup stays stable under NaN/Inf and avoids retaining
// unused strings.
type RowPlanKey struct {
	AvailW            float32
	Font              string
	MonoFont          string
	LabelSize         float32
	CaptionSize       float32
	MicroSize         float32
	Locale            string
	Name              string
	NameWidth         float32
	HasIcon           bool
	HasSummary        bool
	Status            string
	CompactStatus     string
	Elapsed           string
	ShowStatusPill    bool
	HasHeaderMetadata bool
	MetadataWidth     float32
	HasDiffStats      bool
	DiffAdded         int
	DiffDeleted       int
	ShowFailure       bool
	FailureText       string
}

func normalizeRowPlanKey(k RowPlanKey) RowPlanKey {
	if !kernelbase.PosFinite32(k.AvailW) {
		k.AvailW = 0
	}
	if !kernelbase.PosFinite32(k.NameWidth) {
		k.NameWidth = 0
	}
	if !kernelbase.PosFinite32(k.LabelSize) {
		k.LabelSize = 0
	}
	if !kernelbase.PosFinite32(k.CaptionSize) {
		k.CaptionSize = 0
	}
	if !kernelbase.PosFinite32(k.MicroSize) {
		k.MicroSize = 0
	}
	if !k.HasHeaderMetadata || !kernelbase.PosFinite32(k.MetadataWidth) {
		k.MetadataWidth = 0
	}
	if !k.ShowStatusPill {
		k.Status = ""
		k.CompactStatus = ""
	}
	if !k.HasDiffStats || !HasDiffStats(k.DiffAdded, k.DiffDeleted) {
		k.HasDiffStats = false
		k.DiffAdded = 0
		k.DiffDeleted = 0
	} else {
		if k.DiffAdded < 0 {
			k.DiffAdded = 0
		}
		if k.DiffDeleted < 0 {
			k.DiffDeleted = 0
		}
	}
	if !k.ShowFailure || k.FailureText == "" {
		k.ShowFailure = false
		k.FailureText = ""
	}
	return k
}

// RowPlan holds the computed padding, gap, compression, status label, and
// cached diff-stat labels for a single-line ToolCall header.
type RowPlan struct {
	PadTop, PadEnd  float32
	PadStart        float32
	Gap             float32
	PillPadX        float32
	HideName        bool
	HideSummary     bool
	NameWidth       float32
	NameMaxWidth    float32
	NameShrink      bool
	DisplayStatus   string
	StatusMaxWidth  float32
	ElapsedMinWidth float32
	DiffAddedText   string
	DiffDeletedText string
}

// RowPlanCache memoizes the most recent RowPlan for a mounted ToolCall header.
type RowPlanCache struct {
	valid bool
	key   RowPlanKey
	plan  RowPlan
}

// Lookup returns the cached RowPlan when key matches the previous canonicalized
// key stored in c.
func (c *RowPlanCache) Lookup(key RowPlanKey) (RowPlan, bool) {
	if c == nil || !c.valid {
		return RowPlan{}, false
	}
	if c.key == normalizeRowPlanKey(key) {
		return c.plan, true
	}
	return RowPlan{}, false
}

// Store records a computed RowPlan under the canonicalized form of key.
func (c *RowPlanCache) Store(key RowPlanKey, plan RowPlan) {
	if c == nil {
		return
	}
	c.valid = true
	c.key = normalizeRowPlanKey(key)
	c.plan = plan
}

func measureSpan(measure func(TextSpan) float32, text, font string, size float32, weight int, features string) float32 {
	if text == "" || measure == nil {
		return 0
	}
	return CeilNonNegWidth(measure(TextSpan{
		Text:     text,
		Font:     font,
		Size:     size,
		Weight:   weight,
		Features: features,
	}))
}

func measureDiffStatsWidth(measure func(TextSpan) float32, addedText, deletedText, font string, captionSize float32) float32 {
	var w float32
	if addedText != "" {
		w += measureSpan(measure, addedText, font, captionSize, 500, "tnum")
	}
	if deletedText != "" {
		if w > 0 {
			w += 4
		}
		w += measureSpan(measure, deletedText, font, captionSize, 500, "tnum")
	}
	return w
}

// PlanRowLayout computes header compression in strict priority order:
// summary/detail compresses first, tool type title compresses second (degrading
// cleanly to icon-only before breaking into single-letter fragments), and the
// status badge and elapsed readout stay unclipped last. If the title reaches
// its minimum and the rigid slots still exceed the row, the enclosing card
// clips the overflow. Diff counts and failure text stay mounted, and the
// status width limit never falls below 40 DIP.
func PlanRowLayout(key RowPlanKey, measure func(TextSpan) float32) RowPlan {
	return planNormalizedRowLayout(normalizeRowPlanKey(key), measure)
}

func planNormalizedRowLayout(key RowPlanKey, measure func(TextSpan) float32) RowPlan {
	availW := key.AvailW
	compact := availW > 0 && availW < narrowCardWidth
	plan := RowPlan{
		PadTop:          4,
		PadEnd:          8,
		PadStart:        10,
		Gap:             6,
		PillPadX:        6,
		DisplayStatus:   key.Status,
		ElapsedMinWidth: MinElapsedReserve,
	}
	if key.HasDiffStats {
		plan.DiffAddedText = formatDiffAdded(key.DiffAdded)
		plan.DiffDeletedText = formatDiffDeleted(key.DiffDeleted)
	}
	if compact {
		plan.PadEnd = 6
		plan.PadStart = 8
		plan.Gap = 5
		plan.PillPadX = 5
		plan.ElapsedMinWidth = 0
	}

	// Mount the name slot when a title is present or when the caller explicitly
	// supplied a positive NameWidth to keep sibling summaries column-aligned.
	// Omit the empty slot consistently across planner and renderer otherwise.
	hasExplicitNameWidth := kernelbase.PosFinite32(key.NameWidth)
	mountName := key.Name != "" || hasExplicitNameWidth
	requestedNameW := key.NameWidth
	if !hasExplicitNameWidth {
		requestedNameW = DefaultNameWidth
	}
	if !mountName {
		plan.HideName = true
	} else {
		plan.NameWidth = requestedNameW
	}
	if availW <= 0 {
		return plan
	}

	font := key.Font
	innerW := availW - plan.PadStart - plan.PadEnd

	// Leading icon (14), flexible summary slot, trailing status slot (16), and
	// chevron/spacer (13) are always mounted; count gaps for visible siblings.
	fixedW := float32(14 + 16 + 13)
	siblings := 4 // icon, summary, status-slot, chevron
	if key.HasHeaderMetadata {
		fixedW += key.MetadataWidth
		siblings++
	}
	if mountName {
		siblings++
	}
	var fullPillW, compactPillW float32
	pillChromeW := 2*plan.PillPadX + 2 // horizontal padding + 1px border on each side
	if key.ShowStatusPill {
		siblings++
		fullPillW = measureSpan(measure, key.Status, font, key.MicroSize, 500, "") + pillChromeW
		if key.CompactStatus != "" && key.CompactStatus != key.Status {
			compactPillW = measureSpan(measure, key.CompactStatus, font, key.MicroSize, 500, "") + pillChromeW
		}
	}
	var elapsedW float32
	if key.Elapsed != "" {
		siblings++
		// The elapsed label is capped against the padded content box.
		natural := measureSpan(measure, key.Elapsed, key.MonoFont, key.MicroSize, 400, "tnum") + 2
		elapsedW = max(plan.ElapsedMinWidth, min(natural, innerW*.35))
	}
	gapsW := float32(max(0, siblings-1)) * plan.Gap

	var inlineMetaW float32
	if key.HasDiffStats {
		inlineMetaW += measureDiffStatsWidth(measure, plan.DiffAddedText, plan.DiffDeletedText, font, key.CaptionSize)
		if key.HasSummary {
			inlineMetaW += 6
		}
	}
	if key.ShowFailure {
		inlineMetaW += measureSpan(measure, key.FailureText, font, key.CaptionSize, 500, "")
		if key.HasSummary || key.HasDiffStats {
			inlineMetaW += 6 + measureSpan(measure, "·", font, key.CaptionSize, 400, "") + 6
		}
	}

	minComfortSummary := float32(0)
	minTightSummary := float32(0)
	if key.HasSummary {
		minComfortSummary = comfortSummaryWidth
		minTightSummary = tightSummaryWidth
	}

	// Only the flexible summary, title and status can spend this budget.
	// Diff counts and the failure suffix stay mounted through every stage.
	budget := innerW - fixedW - gapsW - elapsedW - inlineMetaW

	if !mountName {
		return finishRowWithoutName(plan, key, budget, fullPillW, compactPillW)
	}

	// Settled/pill-free rows preserve a shared NameWidth column across adjacent
	// siblings (capped at 30% of the header width) so summaries stay aligned
	// even when individual rows carry wider elapsed clocks.
	if !key.ShowStatusPill {
		cappedNameW := min(requestedNameW, float32(math.Floor(float64(availW)*0.30)))
		if cappedNameW <= 0 {
			cappedNameW = requestedNameW
		}
		if cappedNameW <= budget {
			plan.NameWidth = cappedNameW
			return plan
		}
	}

	// On roomy rows, preserve the caller's aligned NameWidth column and full Status.
	if !compact && requestedNameW+minComfortSummary+fullPillW <= budget {
		plan.NameWidth = requestedNameW
		return plan
	}

	// Measure Name text lazily only when the row enters narrow compression.
	var measuredNameW float32
	if key.Name != "" {
		measuredNameW = measureSpan(measure, key.Name, font, key.LabelSize, 600, "") + 2
	}

	// An empty Name with an explicit NameWidth spacer yields completely once the
	// narrow row needs space for status/elapsed readouts.
	if key.Name == "" {
		plan.HideName = true
		plan.NameWidth = 0
		budget += plan.Gap
		return finishRowWithoutName(plan, key, budget, fullPillW, compactPillW)
	}

	// Stage 1: Release unused alignment whitespace in NameWidth before shrinking
	// either the tool title itself or the status badge.
	naturalNameW := min(requestedNameW, measuredNameW)
	if key.ShowStatusPill {
		// When a status pill is present on a narrow row, let the tool title take
		// only its measured text width (never blank padding from a wider peer).
		naturalNameW = measuredNameW
	}
	if naturalNameW+minTightSummary+fullPillW <= budget {
		slack := budget - (minComfortSummary + fullPillW)
		if !compact && slack >= naturalNameW {
			plan.NameWidth = min(requestedNameW, slack)
		} else {
			plan.NameWidth = naturalNameW
		}
		return plan
	}

	// Stage 1b: Compress summary down toward zero while keeping Name and full Status intact.
	if naturalNameW+fullPillW <= budget {
		plan.NameWidth = naturalNameW
		return plan
	}

	// Stage 2a: If a complete CompactStatus is supplied and saves horizontal space,
	// switch cleanly to it before crushing the tool title or dropping it.
	pillW := fullPillW
	if key.ShowStatusPill && compactPillW > 0 && compactPillW < fullPillW {
		plan.DisplayStatus = key.CompactStatus
		pillW = compactPillW
		if naturalNameW+pillW <= budget {
			plan.NameWidth = naturalNameW
			return plan
		}
	}

	// Stage 2b: Compress type title second; degrade cleanly to icon-only when
	// remaining width would clip the title into an unreadable stub.
	remForName := budget - pillW
	if key.HasIcon && remForName < minReadableNameWidth {
		plan.HideName = true
		plan.NameWidth = 0
		// Removing the visible name also frees one inter-item gap.
		budget += plan.Gap
	} else if remForName < naturalNameW {
		plan.NameWidth = 0
		plan.NameMaxWidth = max(minReadableNameWidth, remForName)
		plan.NameShrink = true
	} else {
		plan.NameWidth = naturalNameW
	}

	// Stage 3: When even icon-only mode leaves no room for summary alongside the
	// status badge, omit the zero-width summary slot to reclaim its inter-item gap
	// before applying a last-resort safety bound.
	if key.ShowStatusPill {
		plan = applyStatusOverflow(plan, key, budget, pillW)
	}
	return plan
}

func finishRowWithoutName(plan RowPlan, key RowPlanKey, budget, fullPillW, compactPillW float32) RowPlan {
	if !key.ShowStatusPill {
		return plan
	}
	pillW := fullPillW
	if compactPillW > 0 && compactPillW < fullPillW && fullPillW > budget {
		plan.DisplayStatus = key.CompactStatus
		pillW = compactPillW
	}
	return applyStatusOverflow(plan, key, budget, pillW)
}

func applyStatusOverflow(plan RowPlan, key RowPlanKey, budget, pillW float32) RowPlan {
	if pillW > budget {
		if !key.HasDiffStats && !key.ShowFailure {
			plan.HideSummary = true
			budget += plan.Gap
		}
		if pillW > budget {
			plan.StatusMaxWidth = max(40, budget)
		}
	}
	return plan
}
