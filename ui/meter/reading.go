package meter

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CapacityBarSize selects a compact rail or a full-height capacity track.
type CapacityBarSize uint8

const (
	// CapacityBarDefault uses the regular capacity rail.
	CapacityBarDefault CapacityBarSize = iota
	// CapacityBarCompact is a six-DIP rail with a protruding reference mark.
	CapacityBarCompact
	// CapacityBarRegular is a sixteen-DIP track with a protruding reference mark.
	CapacityBarRegular
)

// CapacityBarOptions describes one observed value against a positive capacity.
// Reference is optional and uses the same units and coordinate as Value.
// Unknown and invalid values have no fill; invalid references are omitted.
// Text is the host-formatted accessible reading, including reference meaning.
// Color defaults to the theme accent. No warning threshold is inferred.
// ReduceMotion skips fill and hover transitions for this bar even when OS
// preferences allow motion.
type CapacityBarOptions struct {
	Value, Capacity float64
	Unknown         bool
	Reference       *float64
	Label, Text     string
	Color           ui.Color
	Size            CapacityBarSize
	ReduceMotion    bool
}

func capacityRatio(o CapacityBarOptions) (float64, bool) {
	return metercore.CapacityRatio(o.Value, o.Capacity, o.Unknown)
}

// CapacityBar draws a standalone track, regular by default. Regular size uses
// a sixteen-DIP track inside a twenty-eight-DIP marker lane. Compact size has
// a fourteen-DIP lane. Reference marks extend above and below both track sizes.
// Geometry clamps to capacity while the native value and text retain overage.
// Fill changes use finite paint-only translation; no timer or View loop is added.
func CapacityBar(c *ui.Context, o CapacityBarOptions) ui.Element {
	root := ui.Box(c)
	disabled, observe := watchDisabled(c, root)
	defer observe()
	o.ReduceMotion = o.ReduceMotion || disabled
	return capacityBar(c, root, o, false)
}

func capacityBar(c *ui.Context, root ui.Element, o CapacityBarOptions, highlighted bool) ui.Element {
	tok := theme.TokensOf(c)
	geometry := capacityGeometry(o.Size)
	trackTop := (geometry.Lane - geometry.Track) / 2
	radius := metercore.TrackRadius(geometry.Track, tok.Radius.Control)
	ratio, known := capacityRatio(o)
	label := metercore.FormatCapacityBarLabel(o.Label, ratio, known, o.Text)
	root.FillWidth().MinWidth(0).Height(geometry.Lane).Role(ui.RoleGroup).Label(label)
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
		ink = tok.Accent.Blue.Mark
	}
	share := float32(0)
	if known {
		share = float32(metercore.Clamp01(ratio))
	}
	reduced := motion.Reduced(c, o.ReduceMotion) || motionPaused(c, root)
	root.Children(func() {
		track := capacityTrack(c, geometry.Track).Absolute().Left(0).Top(trackTop).WidthPercent(100).AccessHidden(true)
		if known {
			track.Background(meterEmptyTrackColor(tok, false)).Children(func() {
				fill := ui.Box(c).FillWidth().Height(geometry.Track).Radius(radius).Background(ink)
				if reduced {
					fill.TranslatePercent((share-1)*100, 0)
				} else {
					fill.AnimatePose(ui.Pose{XPercent: (share - 1) * 100}, ui.Animation{Duration: 220 * time.Millisecond})
				}
				fill.Children(func() {
					hl := ui.Box(c).FillWidth().Height(geometry.Track).Radius(radius).Background(ink.Mix(tok.Text.Primary, .12)).IgnoreInput(true)
					if reduced {
						hl.Opacity(1 - fade)
					} else {
						hl.AnimatePose(ui.Pose{Fade: fade}, ui.Animation{Duration: theme.DurationFast})
					}
				})
			})
		} else {
			dashed, controlRadius := tok.Border.Control, tok.Radius.Control
			track.Draw(func(p *ui.Painter, r ui.Rect) {
				paintUnknownTrack(p, r, dashed, controlRadius)
			})
		}
	})
	if ref, ok := metercore.ReferenceRatio(o.Reference, o.Capacity); ok {
		border, text := tok.Surface.Canvas, tok.Text.Primary
		root.DrawOver(func(p *ui.Painter, r ui.Rect) {
			capacityReference(p, ui.Rect{X: r.X, Y: r.Y + trackTop, W: r.W, H: geometry.Track}, ref, geometry.Mark, border, text)
		})
	}
	root.Tooltip(label)
	return root
}

// ReadingRowOptions composes a label, CapacityBar and host-formatted trailing text.
// Use identical LabelWidth and ValueWidth for aligned independent rows. Defaults
// are 96 and 104 DIPs (88 for explicit compact size). Text stays on one line,
// ellipsizing within its column;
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
	tok := theme.TokensOf(c)
	compact := o.Bar.Size == CapacityBarCompact
	lw, vw := metercore.ResolveReadingWidths(o.LabelWidth, o.ValueWidth, compact)
	fontSize := tok.Typography.Body
	if compact {
		fontSize = tok.Typography.Caption
	}
	_, known := capacityRatio(o.Bar)
	text, reading := metercore.FormatReadingValue(o.ValueText, o.ValueLabel, known)
	root := ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).PaddingY(theme.SpaceMicro)
	hovered := root.Hovered()
	fade := float32(1)
	if hovered {
		fade = 0
	}
	disabled, observe := watchDisabled(c, root)
	defer observe()
	reduced := motion.Reduced(c, o.Bar.ReduceMotion) || disabled || motionPaused(c, root)
	return root.Children(func() {
		bg := ui.Box(c).Absolute().Left(0).Right(0).Top(0).Bottom(0).ZIndex(-1).Radius(tok.Radius.Control).Background(tok.Surface.Hover).IgnoreInput(true).AccessHidden(true)
		if reduced {
			bg.Opacity(1 - fade)
		} else {
			bg.AnimatePose(ui.Pose{Fade: fade}, ui.Animation{Duration: theme.DurationFast})
		}
		ui.Text(c, o.Label).Width(lw).MinWidth(0).Shrink(1).SingleLine().Tooltip(o.Label).FontSize(fontSize).LineHeight(theme.LineHeightCaption).TextColor(tok.Text.Tertiary)
		// Keep the track visible when the text columns need to truncate.
		ui.Box(c).Grow(1).Basis(0).MinWidthPercent(8).Children(func() {
			bar := o.Bar
			bar.ReduceMotion = reduced
			bar.Label = o.Label
			if bar.Text == "" {
				bar.Text = reading
			}
			capacityBar(c, ui.Box(c), bar, hovered)
		})
		if o.ValueLabel == "" {
			ui.Text(c, text).Width(vw).MinWidth(0).Shrink(1).SingleLine().Tooltip(text).TextAlign(ui.End).FontSize(fontSize).LineHeight(theme.LineHeightCaption).FontWeight(500).FontFeatures("tnum")
		} else {
			ui.Row(c).Width(vw).MinWidth(0).Shrink(1).Margin(0, 0, 0, theme.SpaceInline).AlignItems(ui.Baseline).Gap(theme.SpaceInline).Children(func() {
				ui.Text(c, o.ValueLabel).MaxWidth(vw / 2).MinWidth(0).Shrink(1).SingleLine().Tooltip(o.ValueLabel).FontSize(tok.Typography.Caption).LineHeight(theme.LineHeightCaption).TextColor(tok.Text.Tertiary)
				ui.Text(c, text).Grow(1).Basis(0).MinWidth(0).SingleLine().Tooltip(reading).TextAlign(ui.End).FontSize(tok.Typography.Body).FixedLineHeight(fontSize * theme.LineHeightCaption).FontWeight(500).FontFeatures("tnum")
			})
		}
	})
}
