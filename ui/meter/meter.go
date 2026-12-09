package meter

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// UsageSegment is a non-overlapping part in the same unit as Used and Limit.
// Give each segment a unique, nonempty ID and keep it stable when reordering.
// A transparent Color uses the shared sequence.
type UsageSegment struct {
	ID, Label string
	Value     float64
	Color     ui.Color
}

// UsageMeterOptions describes capacity, not task completion. Unknown preserves
// missing observations separately from an actual zero. Segments must sum to Used;
// independent estimates belong in ContextUsage instead. Compact hides legends.
type UsageMeterOptions struct {
	Label, Unit                    string
	Used, Limit                    float64
	Unknown, Compact, ReduceMotion bool
	Segments                       []UsageSegment
	// WarnAt defaults to 0.9; it is a fraction of Limit.
	WarnAt float64
	// Layout optionally places the overview and breakdown in separate regions.
	// Build overview once and breakdown at most once, synchronously in this call;
	// retain neither function. Both share hover, focus and pinned inspection.
	// Compact still omits breakdown content. A custom layout also keeps track
	// inspection keyboard-reachable when its breakdown is folded or omitted.
	// Nil preserves the default layout and keyboard order.
	Layout func(overview, breakdown func())
}

var defaultUsageAccent = theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}).Tokens().Accent

// UsageColor returns a categorical slot from the Light appearance.
// Use UsageColorFor to resolve the same slot for the current theme.
func UsageColor(index int) ui.Color {
	return usageColor(defaultUsageAccent, index)
}

// UsageColorFor returns the categorical slot shared by usage tracks and legends
// for t. Resolve a stable index with c.Theme() while building the view so the
// slot follows appearance changes. Like UsageColor, negative indices use the
// first slot and indices beyond the palette wrap. A nil theme uses Light.
func UsageColorFor(t *ui.Theme, index int) ui.Color {
	if t == nil {
		return UsageColor(index)
	}
	return usageColor(theme.TokensFor(t).Accent, index)
}

func usageColor(accent theme.AccentTokens, index int) ui.Color {
	colors := usageColors(accent)
	return colors[max(0, index)%len(colors)]
}

func usageColors(accent theme.AccentTokens) [7]ui.Color {
	return [...]ui.Color{accent.Brand.Mark, accent.Amber.Mark, accent.Blue.Mark, accent.Green.Mark, accent.Purple.Mark, accent.Teal.Mark, accent.Indigo.Mark}
}

func usageNumber(value float64) string {
	if value >= 1000 {
		return fmt.Sprintf("%.1fk", value/1000)
	}
	return fmt.Sprintf("%.1f", value)
}

func usageQuantity(value float64, unit string) string {
	s := usageNumber(value)
	if unit != "" {
		s += " " + unit
	}
	return s
}

func usageValid(used, limit float64) bool {
	return contextFinite(used) && contextFinite(limit) && used >= 0 && limit > 0 && contextFinite(used/limit*100)
}

const usageRelativeTolerance = 1e-9

func usageSegmentIDsValid(segments []UsageSegment) bool {
	seen := make(map[string]struct{}, len(segments))
	for _, segment := range segments {
		if _, exists := seen[segment.ID]; segment.ID == "" || exists {
			return false
		}
		seen[segment.ID] = struct{}{}
	}
	return true
}

func usageSegmentTotal(o UsageMeterOptions) (float64, bool) {
	sum := 0.0
	for _, segment := range o.Segments {
		if !contextFinite(segment.Value) || segment.Value < 0 {
			return 0, false
		}
		sum += segment.Value
	}
	return sum, contextFinite(sum) && math.Abs(sum-o.Used) <= usageRelativeTolerance*o.Used
}

// UsageMeter shows the actual used/limit pair with optional colored categories.
// Overage uses a total-sized track and a visible limit marker, preserving amounts
// above 100%. Invalid breakdowns fall back to the total with an explicit notice.
func UsageMeter(c *ui.Context, o UsageMeterOptions) ui.Element {
	tok := theme.TokensOf(c)
	muted, caption := tok.Text.Tertiary, tok.Typography.Caption
	ink, radius := tok.Border.Control, tok.Radius.Control
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl)
	state := ui.Local(root, "usage-inspection", func() usageInspection { return usageInspection{} })
	return root.Children(func() {
		label := func() {
			if o.Label != "" {
				ui.Text(c, o.Label).FontWeight(500).MinWidth(0)
			}
		}
		if o.Unknown || !usageValid(o.Used, o.Limit) {
			overview := func() {
				label()
				ui.Text(c, i18n.Text(c, "usageUnknown", nil)).TextColor(muted)
				capacityTrack(c, usageTrackHeight).Draw(func(p *ui.Painter, r ui.Rect) {
					paintUnknownTrack(p, r, ink, radius)
				})
			}
			if o.Layout == nil {
				overview()
			} else {
				o.Layout(overview, func() {})
			}
			return
		}
		ratio := o.Used / o.Limit
		status := i18n.Text(c, "usageRemaining", map[string]any{"amount": usageQuantity(math.Max(0, o.Limit-o.Used), o.Unit)})
		tone := tok.Text.Tertiary
		warnAt := o.WarnAt
		if !contextFinite(warnAt) || warnAt <= 0 || warnAt > 1 {
			warnAt = .9
		}
		if ratio > 1 {
			status = i18n.Text(c, "usageOver", map[string]any{"amount": usageQuantity(o.Used-o.Limit, o.Unit)})
			tone = tok.Status.Danger.Text
		} else if ratio >= warnAt {
			status = i18n.Text(c, "usageNear", nil)
			tone = tok.Status.Warning.Text
		}
		sum, aligned := usageSegmentTotal(o)
		comparable := aligned && usageSegmentIDsValid(o.Segments)
		denominator := math.Max(o.Limit, o.Used)
		if comparable {
			denominator = math.Max(denominator, sum)
		}
		items := usageTrackItems(c, o, comparable)
		state.reconcile(items)
		disabled, observe := watchDisabled(c, root)
		defer observe()
		reduced := motion.Reduced(c, o.ReduceMotion) || disabled || motionPaused(c, root)
		clearInspection := func() {
			if o.Layout != nil && !state.hasPinned {
				return
			}
			c.OnShortcut(0, ui.KeyEscape, func() { state.hasPinned = false; state.suppressFocus = true })
		}
		hovered, focused := -1, -1
		// Both regions build in this pass; apply inspection after both queried input.
		// No element or slot function enters retained state.
		var headline ui.Element
		var cells, legends, backgrounds []ui.Element
		overview := func() {
			clearInspection()
			if o.Label != "" {
				ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
					label()
					headline = ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Baseline).Gap(theme.SpaceInline)
				})
			} else {
				headline = ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Baseline).Gap(theme.SpaceInline)
			}
			ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Children(func() {
				_, cells = usageTrack(c, items, denominator, state, &hovered, &focused, usageTrackOptions{
					Height: usageTrackHeight, Gap: usageTrackGap, Used: o.Used, Limit: o.Limit,
					Label: o.Label + " · " + fmt.Sprintf("%.1f%%", ratio*100) + " · " + status,
					Unit:  o.Unit, Keyboard: o.Compact || o.Layout != nil || len(o.Segments) == 0 || !comparable,
					WatchWidth: true, ReduceMotion: reduced,
				})
				ui.Text(c, status).FontSize(caption).TextColor(tone).Role(ui.RoleStatus)
				if len(o.Segments) > 0 && !comparable {
					key := "usageMismatch"
					if aligned {
						key = "usageUnidentifiedSegments"
					}
					ui.Text(c, i18n.Text(c, key, nil)).FontSize(caption).TextColor(muted)
				}
			})
		}
		colors := usageColors(tok.Accent)
		breakdown := func() {
			if o.Compact || len(o.Segments) == 0 {
				return
			}
			if o.Layout != nil {
				clearInspection()
			}
			if comparable {
				legends, backgrounds = usageInteractiveLegend(c, items, o, state, &hovered, &focused)
			} else {
				// Invalid estimates stay readable; they cannot select fabricated geometry.
				for i, segment := range o.Segments {
					c.Key(usageItemKey{fallback: i + 1}.String())
					value := i18n.Text(c, "usageUnknown", nil)
					if contextFinite(segment.Value) && segment.Value >= 0 {
						value = usageQuantity(segment.Value, o.Unit)
					}
					color := segment.Color
					if color == ui.Transparent {
						color = colors[i%len(colors)]
					}
					usageLegend(c, segment.Label, value, color)
				}
			}
		}
		if o.Layout == nil {
			overview()
			breakdown()
		} else {
			o.Layout(overview, breakdown)
		}
		active := state.active(items, hovered, focused)
		usageInspectionHeadline(c, headline, o, items, active, reduced)
		for i, cell := range cells {
			usageHighlight(cell, active >= 0 && i != active, reduced)
		}
		for i, legend := range legends {
			usageHighlight(legend, active >= 0 && i != active, reduced)
			fade := float32(1)
			if i == active {
				fade = 0
			}
			usageFade(backgrounds[i], fade, reduced)
		}
	})
}

func usageLegend(c *ui.Context, label, value string, color ui.Color) {
	tok := theme.TokensOf(c)
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
		ui.Box(c).Size(7, 7).Radius(tok.Radius.Micro).Background(color).Shrink(0)
		ui.Text(c, label).MinWidth(0).Grow(1).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
		ui.Text(c, value).MinWidth(0).MaxWidth(140).FontSize(tok.Typography.Caption).FontFeatures("tnum").TextColor(tok.Text.Tertiary)
	})
}
