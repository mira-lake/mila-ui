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
	compactChrome  bool
	padTop, padEnd float32
	padStart       float32
	gap            float32

	hideName        bool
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
	if stats == nil || (stats.Added <= 0 && stats.Deleted <= 0) {
		return 0
	}
	font := c.Theme().Font
	var w float32
	if stats.Added > 0 {
		w += measureToolCallSpanWidth(c, "+"+strconv.Itoa(stats.Added), font, theme.FontCaption, 500, "tnum")
	}
	if stats.Deleted > 0 {
		if w > 0 {
			w += 4
		}
		w += measureToolCallSpanWidth(c, "−"+strconv.Itoa(stats.Deleted), font, theme.FontCaption, 500, "tnum")
	}
	return w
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
	hasTrailing bool,
	disclose bool,
) toolCallRowPlan {
	compact := availW > 0 && availW < toolCallNarrowCardWidth
	plan := toolCallRowPlan{
		compactChrome:   compact,
		padTop:          4,
		padEnd:          8,
		padStart:        10,
		gap:             6,
		displayStatus:   o.Status,
		elapsedMinWidth: toolCallMinElapsedReserve,
	}
	if compact {
		plan.padEnd = 6
		plan.padStart = 8
		plan.gap = 5
		plan.elapsedMinWidth = 0
	}

	requestedNameW := o.NameWidth
	if !expandableCardWidth(requestedNameW) {
		requestedNameW = 92
	}
	font := c.Theme().Font
	measuredNameW := measureToolCallSpanWidth(c, o.Name, font, theme.FontLabel, 600, "") + 2
	plan.nameWidth = requestedNameW
	if availW <= 0 {
		return plan
	}

	innerW := availW - plan.padStart - plan.padEnd
	if hasTrailing && !fromBoxBounds {
		innerW -= 33 // 1px divider + 6px wrapper padding + 26px action button
	}

	// Leading icon (14), trailing status slot (16), and chevron/spacer (13) are
	// always mounted; count gaps for every visible flex sibling.
	fixedW := float32(14 + 16 + 13)
	siblings := 3 // icon, status-slot, chevron
	if o.Name != "" {
		siblings++
	}
	hasSummarySlot := true // summary roll/row always occupies the flexible middle slot
	if hasSummarySlot {
		siblings++
	}
	var fullPillW, compactPillW float32
	if showStatusPill {
		siblings++
		fullPillW = measureToolCallSpanWidth(c, o.Status, font, theme.FontMicro, 500, "") + 14
		if o.CompactStatus != "" && o.CompactStatus != o.Status {
			compactPillW = measureToolCallSpanWidth(c, o.CompactStatus, font, theme.FontMicro, 500, "") + 14
		}
	}
	var elapsedW float32
	if o.Elapsed != "" {
		siblings++
		elapsedW = max(plan.elapsedMinWidth, measureToolCallSpanWidth(c, o.Elapsed, "monospace", theme.FontMicro, 400, "tnum")+2)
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
		inlineMetaW += measureToolCallSpanWidth(c, failureText, font, theme.FontCaption, 500, "")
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

	// Stage 1: Release unused alignment whitespace in NameWidth before shrinking
	// either the tool title itself or the status badge.
	naturalNameW := min(requestedNameW, measuredNameW)
	if showStatusPill && measuredNameW > 0 {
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
	if o.Name != "" && o.Icon != nil && remForName < toolCallMinReadableNameW {
		plan.hideName = true
		plan.nameWidth = 0
		// Removing the visible name also frees one inter-item gap.
		budget += plan.gap
	} else if o.Name != "" && remForName < naturalNameW {
		plan.nameWidth = 0
		plan.nameMaxWidth = max(toolCallMinReadableNameW, remForName)
		plan.nameShrink = true
	} else {
		plan.nameWidth = naturalNameW
	}

	// Stage 3: Last-resort safety bound for extremely narrow containers so the
	// status badge never paints outside the card.
	if showStatusPill && pillW > budget {
		plan.statusMaxWidth = max(40, budget)
	}
	return plan
}
