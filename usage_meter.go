package mila

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

// UsageSegment is a non-overlapping part in the same unit as Used and Limit.
// Keep ID stable when reordering. A transparent Color uses the shared sequence.
type UsageSegment struct {
	ID, Label string
	Value     float64
	Color     ui.Color
}

// UsageMeterOptions describes capacity, not task completion. Unknown preserves
// missing observations separately from an actual zero. Segments must sum to Used;
// independent estimates belong in ContextUsage instead. Compact hides legends.
type UsageMeterOptions struct {
	Label, Unit      string
	Used, Limit      float64
	Unknown, Compact bool
	Segments         []UsageSegment
	// WarnAt defaults to 0.9; it is a fraction of Limit.
	WarnAt float64
}

var usageColors = [...]ui.Color{ui.Hex("#d99072"), ui.Hex("#c6ac67"), ui.Hex("#6b9ed8"), ui.Hex("#67aa91"), ui.Hex("#b09acb"), ui.Hex("#86a5ac"), ui.Hex("#92928b")}

// UsageColor returns the categorical palette shared by tracks and legends.
// These colors identify categories, not success, warning or error states.
func UsageColor(index int) ui.Color {
	if index < 0 {
		index = 0
	}
	return usageColors[index%len(usageColors)]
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

func usageParts(o UsageMeterOptions) ([]CompositionPart, float64, bool) {
	parts := make([]CompositionPart, 0, len(o.Segments))
	sum := 0.0
	for i, segment := range o.Segments {
		if !contextFinite(segment.Value) || segment.Value < 0 {
			return nil, 0, false
		}
		sum += segment.Value
		color := segment.Color
		if color == ui.Transparent {
			color = UsageColor(i)
		}
		parts = append(parts, CompositionPart{Amount: segment.Value, Color: color})
	}
	return parts, sum, contextFinite(sum) && math.Abs(sum-o.Used) <= 1e-9*o.Used
}

// UsageMeter shows the actual used/limit pair with optional colored categories.
// Overage uses a total-sized track and a visible limit marker, preserving amounts
// above 100%. Invalid breakdowns fall back to the total with an explicit notice.
func UsageMeter(c *ui.Context, o UsageMeterOptions) ui.Element {
	valid := !o.Unknown && usageValid(o.Used, o.Limit)
	return ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceControl).Children(func() {
		if o.Label != "" {
			ui.Text(c, o.Label).FontWeight(500).MinWidth(0)
		}
		if !valid {
			ui.Text(c, componentText(c, "usageUnknown", nil)).TextColor(c.Theme().TextMuted)
			ui.Box(c).FillWidth().Height(8).Radius(4).Background(c.Theme().Border)
			return
		}
		ratio := o.Used / o.Limit
		status := componentText(c, "usageRemaining", map[string]any{"amount": usageQuantity(math.Max(0, o.Limit-o.Used), o.Unit)})
		tone := c.Theme().TextMuted
		warnAt := o.WarnAt
		if !contextFinite(warnAt) || warnAt <= 0 || warnAt > 1 {
			warnAt = .9
		}
		if ratio > 1 {
			status = componentText(c, "usageOver", map[string]any{"amount": usageQuantity(o.Used-o.Limit, o.Unit)})
			tone = c.Theme().Danger
		} else if ratio >= warnAt {
			status = componentText(c, "usageNear", nil)
			tone = c.Theme().Warning
		}
		ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(SpaceInline).Children(func() {
			ui.Text(c, fmt.Sprintf("%.1f%%", ratio*100)).FontSize(FontSection).FontWeight(600).FontFeatures("tnum")
			ui.Text(c, componentText(c, "usageUsed", nil)).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
			ui.Text(c, usageNumber(o.Used)+" / "+usageQuantity(o.Limit, o.Unit)).FontSize(FontCaption).FontFeatures("tnum").TextColor(c.Theme().TextMuted)
		})
		parts, sum, comparable := usageParts(o)
		if len(o.Segments) == 0 || !comparable {
			parts = []CompositionPart{{Amount: o.Used, Color: c.Theme().Accent}}
		}
		denominator := math.Max(o.Limit, o.Used)
		if comparable {
			// Absorb only the accepted floating-point sum tolerance.
			denominator = math.Max(denominator, sum)
		}
		track := CompositionTrack(c, denominator, parts, componentText(c, "usageUnknown", nil))
		track.Role(ui.RoleMeter).Range(0, denominator, o.Used).Label(o.Label + " · " + fmt.Sprintf("%.1f%%", ratio*100) + " · " + status)
		if ratio > 1 {
			// Draw on the track itself; the marker does not participate in flex layout.
			ink := c.Theme().Text
			share := float32(o.Limit / denominator)
			track.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Fill(ui.Rect{X: r.X + r.W*share - 1, Y: r.Y, W: 2, H: r.H}, ink, 0) })
		}
		ui.Text(c, status).FontSize(FontCaption).TextColor(tone).Role(ui.RoleStatus)
		if len(o.Segments) > 0 && !comparable {
			ui.Text(c, componentText(c, "usageMismatch", nil)).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
		}
		if !o.Compact {
			for i, segment := range o.Segments {
				c.Key(segment.ID)
				color := segment.Color
				if color == ui.Transparent {
					color = UsageColor(i)
				}
				value := componentText(c, "usageUnknown", nil)
				if contextFinite(segment.Value) && segment.Value >= 0 {
					value = usageQuantity(segment.Value, o.Unit)
				}
				usageLegend(c, segment.Label, value, color)
			}
		}
	})
}

func usageLegend(c *ui.Context, label, value string, color ui.Color) {
	ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(SpaceInline).Children(func() {
		ui.Box(c).Size(7, 7).Radius(2).Background(color).Shrink(0)
		ui.Text(c, label).MinWidth(0).Grow(1).FontSize(FontCaption).TextColor(c.Theme().TextMuted)
		ui.Text(c, value).MinWidth(0).MaxWidth(140).FontSize(FontCaption).FontFeatures("tnum").TextColor(c.Theme().TextMuted)
	})
}
