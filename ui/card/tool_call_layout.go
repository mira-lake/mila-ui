package card

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	toolCallNarrowCardWidth   float32 = 380
	toolGroupNarrowWidth      float32 = 460
	toolCallMinReadableNameW  float32 = 40
	toolCallComfortSummaryW   float32 = 44
	toolCallTightSummaryW     float32 = 28
	toolCallMinElapsedReserve float32 = 42
)

type toolCallRowPlan struct {
	padTop, padEnd float32
	padStart       float32
	gap            float32
	pillPadX       float32

	hideName        bool
	hideSummary     bool
	nameWidth       float32
	nameMaxWidth    float32
	nameShrink      bool
	displayStatus   string
	statusMaxWidth  float32
	elapsedMinWidth float32
}

func resolveAvailableWidth(c *ui.Context, el ui.Element) (float32, bool) {
	if w := el.LayoutBounds().W; w > 0 {
		return w, true
	}
	winW, _ := c.Size()
	return winW, false
}

func measureToolCallSpanWidth(c *ui.Context, text string, font string, size float32, weight int, features string) float32 {
	if text == "" {
		return 0
	}
	w, _ := c.MeasureText(0, ui.Span{Text: text, Font: font, Size: size, Weight: weight, Features: features})
	return float32(math.Ceil(float64(w)))
}

func measureToolCallDiffStatsWidth(c *ui.Context, stats *ToolCallDiffStats) float32 {
	tok := theme.TokensOf(c)
	if stats == nil || (stats.Added <= 0 && stats.Deleted <= 0) {
		return 0
	}
	font := tok.Typography.UIFont
	var w float32
	if stats.Added > 0 {
		w += measureToolCallSpanWidth(c, "+"+strconv.Itoa(stats.Added), font, tok.Typography.Caption, 500, "tnum")
	}
	if stats.Deleted > 0 {
		if w > 0 {
			w += 4
		}
		w += measureToolCallSpanWidth(c, "−"+strconv.Itoa(stats.Deleted), font, tok.Typography.Caption, 500, "tnum")
	}
	return w
}

type toolCallRowPlanKey struct {
	availW            float32
	fromBoxBounds     bool
	font              string
	monoFont          string
	labelSize         float32
	captionSize       float32
	microSize         float32
	locale            string
	name              string
	nameWidth         float32
	hasIcon           bool
	hasSummary        bool
	status            string
	compactStatus     string
	elapsed           string
	showStatusPill    bool
	hasHeaderMetadata bool
	metadataWidth     float32
	hasDiffStats      bool
	diffAdded         int
	diffDeleted       int
	showFailure       bool
	failureText       string
}

type toolCallRowPlanCache struct {
	valid bool
	key   toolCallRowPlanKey
	plan  toolCallRowPlan
}

func cachedToolCallRowPlan(
	c *ui.Context,
	owner ui.Element,
	tok theme.Tokens,
	availW float32,
	fromBoxBounds bool,
	o ToolCallOptions,
	summary string,
	showStatusPill bool,
	hasDiffStats bool,
	showFailure bool,
	failureText string,
	metadataWidth float32,
) toolCallRowPlan {
	key := toolCallRowPlanKey{
		availW:            availW,
		fromBoxBounds:     fromBoxBounds,
		font:              tok.Typography.UIFont,
		monoFont:          tok.Typography.MonoFont,
		labelSize:         tok.Typography.Label,
		captionSize:       tok.Typography.Caption,
		microSize:         tok.Typography.Micro,
		locale:            c.Locale(),
		name:              o.Name,
		nameWidth:         o.NameWidth,
		hasIcon:           o.Icon != nil,
		hasSummary:        summary != "",
		status:            o.Status,
		compactStatus:     o.CompactStatus,
		elapsed:           o.Elapsed,
		showStatusPill:    showStatusPill,
		hasHeaderMetadata: o.HeaderMetadata != nil,
		metadataWidth:     metadataWidth,
		hasDiffStats:      hasDiffStats,
		showFailure:       showFailure,
	}
	if hasDiffStats && o.DiffStats != nil {
		key.diffAdded = o.DiffStats.Added
		key.diffDeleted = o.DiffStats.Deleted
	}
	if showFailure {
		key.failureText = failureText
	}
	cache := ui.Local(owner, "tool-call-row-plan", func() toolCallRowPlanCache { return toolCallRowPlanCache{} })
	if cache != nil && cache.valid && cache.key == key {
		return cache.plan
	}
	plan := planToolCallRowLayout(c, availW, fromBoxBounds, o, summary, showStatusPill, hasDiffStats, showFailure, failureText, metadataWidth)
	if cache != nil {
		cache.valid = true
		cache.key = key
		cache.plan = plan
	}
	return plan
}

// planToolCallRowLayout computes header compression in strict priority order:
// summary/detail compresses first, tool type title compresses second (degrading
// cleanly to icon-only before breaking into single-letter fragments), and the
// status badge and elapsed readout stay unclipped last.
func planToolCallRowLayout(
	c *ui.Context,
	availW float32,
	fromBoxBounds bool,
	o ToolCallOptions,
	summary string,
	showStatusPill bool,
	hasDiffStats bool,
	showFailure bool,
	failureText string,
	metadataWidth float32,
) toolCallRowPlan {
	tok := theme.TokensOf(c)
	compact := availW > 0 && availW < toolCallNarrowCardWidth
	plan := toolCallRowPlan{
		padTop:          4,
		padEnd:          8,
		padStart:        10,
		gap:             6,
		pillPadX:        6,
		displayStatus:   o.Status,
		elapsedMinWidth: toolCallMinElapsedReserve,
	}
	if compact {
		plan.padEnd = 6
		plan.padStart = 8
		plan.gap = 5
		plan.pillPadX = 5
		plan.elapsedMinWidth = 0
	}

	// Mount the name slot when a title is present or when the caller explicitly
	// supplied a positive NameWidth to keep sibling summaries column-aligned.
	// Omit the empty slot consistently across planner and renderer otherwise.
	hasExplicitNameWidth := expandableCardWidth(o.NameWidth)
	mountName := o.Name != "" || hasExplicitNameWidth
	requestedNameW := o.NameWidth
	if !hasExplicitNameWidth {
		requestedNameW = 92
	}
	if !mountName {
		plan.hideName = true
	} else {
		plan.nameWidth = requestedNameW
	}
	if availW <= 0 {
		return plan
	}

	font := tok.Typography.UIFont
	innerW := availW - plan.padStart - plan.padEnd

	// Leading icon (14), flexible summary slot, trailing status slot (16), and
	// chevron/spacer (13) are always mounted; count gaps for visible siblings.
	fixedW := float32(14 + 16 + 13)
	siblings := 4 // icon, summary, status-slot, chevron
	if o.HeaderMetadata != nil {
		fixedW += metadataWidth
		siblings++
	}
	if mountName {
		siblings++
	}
	var fullPillW, compactPillW float32
	pillChromeW := 2*plan.pillPadX + 2 // horizontal padding + 1px border on each side
	if showStatusPill {
		siblings++
		fullPillW = measureToolCallSpanWidth(c, o.Status, font, tok.Typography.Micro, 500, "") + pillChromeW
		if o.CompactStatus != "" && o.CompactStatus != o.Status {
			compactPillW = measureToolCallSpanWidth(c, o.CompactStatus, font, tok.Typography.Micro, 500, "") + pillChromeW
		}
	}
	var elapsedW float32
	if o.Elapsed != "" {
		siblings++
		elapsedW = max(plan.elapsedMinWidth, measureToolCallSpanWidth(c, o.Elapsed, tok.Typography.MonoFont, tok.Typography.Micro, 400, "tnum")+2)
	}
	gapsW := float32(max(0, siblings-1)) * plan.gap

	var inlineMetaW float32
	if hasDiffStats {
		inlineMetaW += measureToolCallDiffStatsWidth(c, o.DiffStats)
		if summary != "" {
			inlineMetaW += 6
		}
	}
	if showFailure {
		inlineMetaW += measureToolCallSpanWidth(c, failureText, font, tok.Typography.Caption, 500, "")
		if summary != "" || hasDiffStats {
			inlineMetaW += 16
		}
	}

	minComfortSummary := float32(0)
	minTightSummary := float32(0)
	if summary != "" {
		minComfortSummary = toolCallComfortSummaryW
		minTightSummary = toolCallTightSummaryW
	}

	budget := innerW - fixedW - gapsW - elapsedW

	finishWithoutName := func() toolCallRowPlan {
		if !showStatusPill {
			return plan
		}
		pillW := fullPillW
		if compactPillW > 0 && compactPillW < fullPillW && fullPillW+inlineMetaW > budget {
			plan.displayStatus = o.CompactStatus
			pillW = compactPillW
		}
		if pillW > budget {
			if !hasDiffStats && !showFailure {
				plan.hideSummary = true
				budget += plan.gap
			}
			if pillW > budget {
				plan.statusMaxWidth = max(40, budget)
			}
		}
		return plan
	}

	if !mountName {
		return finishWithoutName()
	}

	// Settled/pill-free rows preserve a shared NameWidth column across adjacent
	// siblings (capped at 30% of the header width) so summaries stay aligned
	// even when individual rows carry wider elapsed clocks.
	if !showStatusPill {
		cappedNameW := min(requestedNameW, float32(math.Floor(float64(availW)*0.30)))
		if cappedNameW <= 0 {
			cappedNameW = requestedNameW
		}
		if cappedNameW+inlineMetaW <= budget {
			plan.nameWidth = cappedNameW
			return plan
		}
	}

	// On roomy rows, preserve the caller's aligned NameWidth column and full Status.
	if !compact && requestedNameW+minComfortSummary+inlineMetaW+fullPillW <= budget {
		plan.nameWidth = requestedNameW
		return plan
	}

	// Measure Name text lazily only when the row enters narrow compression.
	var measuredNameW float32
	if o.Name != "" {
		measuredNameW = measureToolCallSpanWidth(c, o.Name, font, tok.Typography.Label, 600, "") + 2
	}

	// An empty Name with an explicit NameWidth spacer yields completely once the
	// narrow row needs space for status/elapsed readouts.
	if o.Name == "" {
		plan.hideName = true
		plan.nameWidth = 0
		budget += plan.gap
		return finishWithoutName()
	}

	// Stage 1: Release unused alignment whitespace in NameWidth before shrinking
	// either the tool title itself or the status badge.
	naturalNameW := min(requestedNameW, measuredNameW)
	if showStatusPill {
		// When a status pill is present on a narrow row, let the tool title take
		// only its measured text width (never blank padding from a wider peer).
		naturalNameW = measuredNameW
	}
	if naturalNameW+minTightSummary+inlineMetaW+fullPillW <= budget {
		slack := budget - (minComfortSummary + inlineMetaW + fullPillW)
		if !compact && slack >= naturalNameW {
			plan.nameWidth = min(requestedNameW, slack)
		} else {
			plan.nameWidth = naturalNameW
		}
		return plan
	}

	// Stage 1b: Compress summary down toward zero while keeping Name and full Status intact.
	if naturalNameW+inlineMetaW+fullPillW <= budget {
		plan.nameWidth = naturalNameW
		return plan
	}

	// Stage 2a: If a complete CompactStatus is supplied and saves horizontal space,
	// switch cleanly to it before crushing the tool title or dropping it.
	pillW := fullPillW
	if showStatusPill && compactPillW > 0 && compactPillW < fullPillW {
		plan.displayStatus = o.CompactStatus
		pillW = compactPillW
		if naturalNameW+inlineMetaW+pillW <= budget {
			plan.nameWidth = naturalNameW
			return plan
		}
	}

	// Stage 2b: Compress type title second; degrade cleanly to icon-only when
	// remaining width would clip the title into an unreadable stub.
	remForName := budget - pillW - inlineMetaW
	if o.Icon != nil && remForName < toolCallMinReadableNameW {
		plan.hideName = true
		plan.nameWidth = 0
		// Removing the visible name also frees one inter-item gap.
		budget += plan.gap
	} else if remForName < naturalNameW {
		plan.nameWidth = 0
		plan.nameMaxWidth = max(toolCallMinReadableNameW, remForName)
		plan.nameShrink = true
	} else {
		plan.nameWidth = naturalNameW
	}

	// Stage 3: When even icon-only mode leaves no room for summary alongside the
	// status badge, omit the zero-width summary slot to reclaim its inter-item gap
	// before applying a last-resort safety bound.
	if showStatusPill && pillW > budget {
		if !hasDiffStats && !showFailure {
			plan.hideSummary = true
			budget += plan.gap
		}
		if pillW > budget {
			plan.statusMaxWidth = max(40, budget)
		}
	}
	return plan
}
