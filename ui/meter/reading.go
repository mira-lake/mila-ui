package meter

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CapacityBarOptions describes one observed value against a positive capacity.
// Reference is optional and uses the same units and coordinate as Value.
// Unknown and invalid values have no fill; invalid references are omitted.
// Text is the host-formatted accessible reading, including reference meaning.
// Color defaults to the theme accent. No warning threshold is inferred.
type CapacityBarOptions struct {
	Value, Capacity float64
	Unknown         bool
	Reference       *float64
	Label, Text     string
	Color           ui.Color
}

func capacityRatio(o CapacityBarOptions) (float64, bool) {
	return o.Value / o.Capacity, !o.Unknown && usageValid(o.Value, o.Capacity)
}

// CapacityBar draws a standalone six-DIP track in a fourteen-DIP marker lane.
// Geometry clamps to capacity while the native value and text retain overage.
// Fill changes use finite paint-only translation; no timer or View loop is added.
func CapacityBar(c *ui.Context, o CapacityBarOptions) ui.Element {
	return capacityBar(c, o, false)
}

func capacityBar(c *ui.Context, o CapacityBarOptions, highlighted bool) ui.Element {
	ratio, known := capacityRatio(o)
	label := o.Label
	if known {
		label += fmt.Sprintf(" · %.1f%%", ratio*100)
	} else {
		label += " · —"
	}
	if o.Text != "" {
		label += " · " + o.Text
	}
	root := ui.Box(c).FillWidth().MinWidth(0).Height(14).Role(ui.RoleGroup).Label(label)
	if known {
		root.Role(ui.RoleMeter).Range(0, math.Max(o.Capacity, o.Value), o.Value)
	}
	highlighted = root.Hovered() || highlighted
	fade := float32(1)
	if highlighted {
		fade = 0
	}
	ink := o.Color
	if ink == ui.Transparent {
		ink = c.Theme().Accent
	}
	share := float32(0)
	if known {
		share = float32(math.Min(1, ratio))
	}
	root.Children(func() {
		ui.Box(c).Absolute().Left(0).Top(4).WidthPercent(100).Height(6).Radius(3).Clip().Background(c.Theme().Border).AccessHidden(true).Children(func() {
			fill := ui.Box(c).FillWidth().Height(6).Radius(3).Background(ink)
			if known {
				fill.AnimatePose(ui.Pose{XPercent: (share - 1) * 100}, ui.Animation{Duration: 220 * time.Millisecond})
			} else {
				fill.TranslatePercent(-100, 0)
			}
			fill.Children(func() {
				ui.Box(c).FillWidth().Height(6).Radius(3).Background(c.Theme().Text.Alpha(.12)).IgnoreInput(true).AnimatePose(ui.Pose{Fade: fade}, ui.Animation{Duration: 120 * time.Millisecond})
			})
		})
	})
	if o.Reference != nil && contextFinite(*o.Reference) && contextFinite(o.Capacity) && o.Capacity > 0 && *o.Reference >= 0 && *o.Reference <= o.Capacity {
		ref := *o.Reference / o.Capacity
		border, text := c.Theme().Background, c.Theme().Text
		root.DrawOver(func(p *ui.Painter, r ui.Rect) {
			scale := p.Scale()
			if r.W <= 0 {
				return
			}
			// Center on the shared coordinate, snapping both stroke edges to pixels.
			// Boundary strokes stay inside; side gaps annotate rather than rescale fill.
			width := min(r.W, max(1, float32(math.Round(float64(2*scale))))/scale)
			gap := max(1, float32(math.Round(float64(scale)))) / scale
			x := float32(math.Round(float64((r.X+r.W*float32(ref)-width/2)*scale))) / scale
			x = max(r.X, min(r.X+r.W-width, x))
			left, right := max(r.X, x-gap), min(r.X+r.W, x+width+gap)
			p.Fill(ui.Rect{X: left, Y: r.Y + 4, W: right - left, H: 6}, border, 0)
			p.Fill(ui.Rect{X: x, Y: r.Y + 1, W: width, H: 12}, text, 0)
		})
	}
	root.Tooltip(label)
	return root
}

// ReadingRowOptions composes a label, CapacityBar and host-formatted trailing text.
// Use identical LabelWidth and ValueWidth for aligned independent rows. Defaults
// are 80 and 88 DIPs. Text stays on one line, ellipsizing within its column;
// native tooltips preserve full text. The bar takes the remaining width.
// ValueLabel optionally separates a muted qualifier from the larger ValueText.
// Both are host-formatted; together they must identify the reading's meaning.
type ReadingRowOptions struct {
	Label, ValueText       string
	ValueLabel             string
	Bar                    CapacityBarOptions
	LabelWidth, ValueWidth float32
}

// ReadingRow presents one reading without owning data, formatting or updates.
// Unknown or invalid observations replace ValueText with a dash, preserving zero.
func ReadingRow(c *ui.Context, o ReadingRowOptions) ui.Element {
	lw, vw := o.LabelWidth, o.ValueWidth
	if lw <= 0 {
		lw = 80
	}
	if vw <= 0 {
		vw = 88
	}
	text := o.ValueText
	if _, known := capacityRatio(o.Bar); !known {
		text = "—"
	}
	root := ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).PaddingY(theme.SpaceMicro)
	hovered := root.Hovered()
	fade := float32(1)
	if hovered {
		fade = 0
	}
	return root.Children(func() {
		ui.Box(c).Absolute().Left(0).Right(0).Top(0).Bottom(0).ZIndex(-1).Radius(theme.SpaceMicro).Background(c.Theme().SurfaceHover.Alpha(.5)).IgnoreInput(true).AccessHidden(true).AnimatePose(ui.Pose{Fade: fade}, ui.Animation{Duration: 120 * time.Millisecond})
		ui.Text(c, o.Label).Width(lw).MinWidth(0).Shrink(1).SingleLine().Tooltip(o.Label).FontSize(theme.FontCaption).LineHeight(theme.LineHeightCaption).TextColor(c.Theme().TextMuted)
		ui.Box(c).Grow(1).Basis(0).MinWidth(0).Children(func() {
			bar := o.Bar
			bar.Label = o.Label
			if bar.Text == "" {
				bar.Text = text
				if o.ValueLabel != "" {
					bar.Text = o.ValueLabel + " " + text
				}
			}
			capacityBar(c, bar, hovered)
		})
		if o.ValueLabel == "" {
			ui.Text(c, text).Width(vw).MinWidth(0).Shrink(1).SingleLine().Tooltip(text).TextAlign(ui.End).FontSize(theme.FontCaption).LineHeight(theme.LineHeightCaption).FontFeatures("tnum")
		} else {
			ui.Row(c).Width(vw).MinWidth(0).Shrink(1).Margin(0, 0, 0, theme.SpaceInline).AlignItems(ui.Baseline).Gap(theme.SpaceInline).Children(func() {
				ui.Text(c, o.ValueLabel).MaxWidth(vw / 2).MinWidth(0).Shrink(1).SingleLine().Tooltip(o.ValueLabel).FontSize(theme.FontCaption).LineHeight(theme.LineHeightCaption).TextColor(c.Theme().TextMuted)
				ui.Text(c, text).Grow(1).Basis(0).MinWidth(0).SingleLine().Tooltip(o.ValueLabel + " " + text).TextAlign(ui.End).FontSize(theme.FontBody).FixedLineHeight(theme.FontCaption * theme.LineHeightCaption).FontWeight(500).FontFeatures("tnum")
			})
		}
	})
}
