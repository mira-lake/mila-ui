package meter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/metertrack"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CapacityReadingOptions supplies a heading, host-formatted reading and track.
// ValueLabel is an optional short qualifier such as "Left". Detail and Meta
// optionally supply leading and trailing single-line captions below the track,
// such as elapsed cycle progress and reset timing. Bar defaults to regular
// size; explicit compact size remains available. Values and reference meaning
// stay host-owned, including consumed versus remaining terminology.
type CapacityReadingOptions struct {
	// Label is the leading single-line heading shown above the capacity track.
	Label prop.Text
	// ValueText is the host-formatted primary reading value displayed trailing above the track.
	ValueText prop.Text
	// ValueLabel is an optional short muted qualifier shown alongside ValueText.
	ValueLabel prop.Text
	// Detail is an optional leading single-line caption displayed below the track.
	Detail prop.Text
	// Meta is an optional trailing single-line caption displayed below the track.
	Meta prop.Text
	// Bar configures the embedded CapacityBar track and reference marker.
	Bar CapacityBarOptions
}

// CapacityReading places aligned label/value text above a full-width track,
// with optional single-line Detail and Meta captions below. Text remains
// single-line with native full-text tooltips. Unknown or invalid observations
// replace the value with a dash while preserving any qualifier.
func CapacityReading[V, C ui.FloatValue](value V, capacity C, o CapacityReadingOptions) ui.Element {
	readValue, _ := floatSource(value)
	readCapacity, _ := floatSource(capacity)
	return mountCapacityReading(readValue, readCapacity, o)
}

func mountCapacityReading(readValue, readCapacity func() float64, o CapacityReadingOptions) ui.Element {
	alive := true
	ui.OnCleanup(func() { alive = false })

	compact := o.Bar.Size == CapacityBarCompact
	gap := theme.SpaceMicro * 2
	if compact {
		gap = theme.SpaceMicro
	}

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Gap(gap),
	)
	tokens := paintutil.ObserveTheme(root)
	avail := metertrack.ObserveAvailability(root)

	hoveredSig := ui.NewSignal(false).OwnedWrite()
	root.OnHover(func(in bool) {
		if alive && hoveredSig.Peek() != in {
			hoveredSig.Set(in)
		}
	})
	activeHover := ui.NewMemo(func() bool {
		return !avail.Disabled.Get() && hoveredSig.Get()
	})

	fontSizeAttr := paintutil.BodySize(tokens)
	if compact {
		fontSizeAttr = paintutil.CaptionSize(tokens)
	}
	var curReading resolvedReading
	var hasReading bool
	readingVer := readers.VersionMemo(func() bool {
		next := resolveReading(
			readValue(), readCapacity(), prop.ReadBool(o.Bar.Unknown),
			prop.ReadText(o.ValueText), prop.ReadText(o.ValueLabel), nil,
		)
		if !hasReading || next != curReading {
			curReading = next
			hasReading = true
			return true
		}
		return false
	})
	readReading := func() resolvedReading { readingVer.Get(); return curReading }

	barOpts := readingBarOptions(o.Bar, o.Label, readReading)

	root.Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Align(s.Baseline),
			s.Gap(theme.SpaceControl),
		).Children(func() {
			lbl := mount.Text(o.Label,
				s.Grow(1),
				s.Basis(0),
				s.MinWidth(0),
				s.SingleLine(true),
				s.FontWeight(s.Medium),
				s.LineHeight(theme.LineHeightCaption),
				fontSizeAttr,
			)
			mount.BindTooltip(lbl, o.Label)

			ui.Row().Style(
				s.MinWidth(0),
				s.MaxWidth(s.Percent(65)),
				s.Shrink(1),
				s.Align(s.Baseline),
				s.Gap(theme.SpaceInline),
			).Children(func() {
				if o.ValueLabel != nil {
					ui.Text(o.ValueLabel).Style(
						s.MinWidth(0),
						s.Shrink(1),
						s.SingleLine(true),
						paintutil.Caption(tokens),
					).Tooltip(func() string { return readReading().spoken }).
						Hidden(func() bool { return o.ValueLabel() == "" })
				}

				ui.Text(func() string { return readReading().text }).Style(
					s.MinWidth(0),
					s.Shrink(1),
					s.SingleLine(true),
					s.TextAlign(s.End),
					s.FontWeight(s.Semibold),
					s.FontFeatures("tnum"),
					fontSizeAttr,
				).Tooltip(func() string { return readReading().spoken })
			})
		})

		mountCapacityBar(readValue, readCapacity, barOpts, activeHover, &avail)

		if o.Detail != nil || o.Meta != nil {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Align(s.Center),
				s.Justify(s.End),
				s.Gap(theme.SpaceControl),
			).Hidden(func() bool {
				return prop.ReadText(o.Detail) == "" && prop.ReadText(o.Meta) == ""
			}).Children(func() {
				if o.Detail != nil {
					ui.Text(o.Detail).Style(
						s.Grow(1),
						s.Basis(0),
						s.MinWidth(0),
						s.SingleLine(true),
						s.FontFeatures("tnum"),
						paintutil.Caption(tokens),
					).Tooltip(o.Detail).Hidden(func() bool { return o.Detail() == "" })
				}

				if o.Meta != nil {
					metaEl := ui.Text(o.Meta).Style(
						s.MinWidth(0),
						s.Shrink(1),
						s.SingleLine(true),
						s.TextAlign(s.End),
						s.FontFeatures("tnum"),
						paintutil.Caption(tokens),
					).Tooltip(o.Meta).Hidden(func() bool { return o.Meta() == "" })
					if o.Detail != nil {
						metaEl.Style(s.MaxWidth(func() s.Length {
							if o.Detail() != "" {
								return s.Percent(65)
							}
							return s.Auto
						}))
					}
				}
			})
		}
	})

	return root
}
