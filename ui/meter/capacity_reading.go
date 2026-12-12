package meter

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// CapacityReadingOptions supplies a heading, host-formatted reading and track.
// ValueLabel is an optional short qualifier such as "Left". Detail and Meta
// optionally supply leading and trailing single-line captions below the track,
// such as elapsed cycle progress and reset timing. Bar defaults to regular
// size; explicit compact size remains available. Values and reference meaning
// stay host-owned, including consumed versus remaining terminology. Reactive
// *Func overrides take precedence over their static counterparts.
type CapacityReadingOptions struct {
	Label          string
	LabelFunc      func() string
	ValueText      string
	ValueTextFunc  func() string
	ValueLabel     string
	ValueLabelFunc func() string
	Detail         string
	DetailFunc     func() string
	Meta           string
	MetaFunc       func() string
	Bar            CapacityBarOptions
	Disabled       bool
	DisabledFunc   func() bool
}

// CapacityReading places aligned label/value text above a full-width track,
// with optional single-line Detail and Meta captions below. Text remains
// single-line with native full-text tooltips. Unknown or invalid observations
// replace the value with a dash while preserving any qualifier.
func CapacityReading(o CapacityReadingOptions) ui.Element {
	alive := true
	ui.OnCleanup(func() { alive = false })

	readLabel, _ := readers.Option(o.Label, o.LabelFunc)
	readValueText, _ := readers.Option(o.ValueText, o.ValueTextFunc)
	readValueLabel, _ := readers.Option(o.ValueLabel, o.ValueLabelFunc)
	readDetail, _ := readers.Option(o.Detail, o.DetailFunc)
	readMeta, _ := readers.Option(o.Meta, o.MetaFunc)
	readReadDis, readDisDyn := readers.Option(o.Disabled, o.DisabledFunc)
	readBarDis, barDisDyn := readers.Option(o.Bar.Disabled, o.Bar.DisabledFunc)
	readBarSize, _ := readers.Option(o.Bar.Size, o.Bar.SizeFunc)
	readBarVal, _ := readers.Option(o.Bar.Value, o.Bar.ValueFunc)
	readBarCap, _ := readers.Option(o.Bar.Capacity, o.Bar.CapacityFunc)
	readBarUnk, _ := readers.Option(o.Bar.Unknown, o.Bar.UnknownFunc)
	readBarText, _ := readers.Option(o.Bar.Text, o.Bar.TextFunc)

	disOptDyn := readDisDyn || barDisDyn
	staticDisabled := o.Disabled || o.Bar.Disabled
	readOwnDisabled := func() bool { return readReadDis() || readBarDis() }

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
	)
	if disOptDyn {
		root.AccessDisabled(readOwnDisabled)
	} else if staticDisabled {
		root.AccessDisabled(true)
	}

	probe := attachHostProbe(root, nil)
	tokens := probe.Tokens()
	effectiveDisabled := readers.Pair[bool]{
		Read:   func() bool { return readOwnDisabled() || probe.Disabled().Get() },
		Sample: func() bool { return ui.Untrack(readOwnDisabled) || probe.SyncDisabled() },
	}

	hoveredSig := ui.NewSignal(false).OwnedWrite()
	root.OnHover(func(in bool) {
		if alive && hoveredSig.Peek() != in {
			hoveredSig.Set(in)
		}
	})
	activeHover := ui.NewMemo(func() bool {
		return !effectiveDisabled.Get() && hoveredSig.Get()
	})

	compactMemo := ui.NewMemo(func() bool { return readBarSize() == CapacityBarCompact })
	fontSizeMemo := ui.NewMemo(func() float32 {
		tok := tokens.Get()
		if compactMemo.Get() {
			return tok.Typography.Caption
		}
		return tok.Typography.Body
	})
	formattedMemo := ui.NewMemo(func() [2]string {
		_, known := metercore.CapacityRatio(readBarVal(), readBarCap(), readBarUnk())
		val, reading := metercore.FormatReadingValue(readValueText(), readValueLabel(), known)
		return [2]string{val, reading}
	})

	barOpts := o.Bar
	barOpts.LabelFunc = readLabel
	barOpts.TextFunc = func() string {
		if t := readBarText(); t != "" {
			return t
		}
		return formattedMemo.Get()[1]
	}
	barOpts.Disabled = false
	barOpts.DisabledFunc = nil

	root.Children(func() {
		inner := ui.Column().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(func() float32 {
				if compactMemo.Get() {
					return theme.SpaceMicro
				}
				return theme.SpaceMicro * 2
			}),
		)
		if disOptDyn {
			inner.Disabled(readOwnDisabled)
		} else if staticDisabled {
			inner.Disabled(true)
		}

		inner.Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Align(s.Baseline),
				s.Gap(theme.SpaceControl),
			).Children(func() {
				ui.Text(readLabel).Style(
					s.Grow(1),
					s.Basis(0),
					s.MinWidth(0),
					s.SingleLine(true),
					s.FontWeight(s.Medium),
					s.LineHeight(theme.LineHeightCaption),
					s.FontSize(fontSizeMemo.Get),
				).Tooltip(readLabel)

				ui.Row().Style(
					s.MinWidth(0),
					s.MaxWidth(s.Percent(65)),
					s.Shrink(1),
					s.Align(s.Baseline),
					s.Gap(theme.SpaceInline),
				).Children(func() {
					ui.Text(readValueLabel).Style(
						s.MinWidth(0),
						s.Shrink(1),
						s.SingleLine(true),
						s.Dynamic(func() s.Attr {
							tok := tokens.Get()
							return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
						}),
					).Tooltip(func() string { return formattedMemo.Get()[1] }).Hidden(func() bool { return readValueLabel() == "" })

					ui.Text(func() string { return formattedMemo.Get()[0] }).Style(
						s.MinWidth(0),
						s.Shrink(1),
						s.SingleLine(true),
						s.TextAlign(s.End),
						s.FontWeight(s.Semibold),
						s.FontFeatures("tnum"),
						s.FontSize(fontSizeMemo.Get),
					).Tooltip(func() string { return formattedMemo.Get()[1] })
				})
			})

			buildCapacityBar(barOpts, activeHover, effectiveDisabled)

			ui.Row().Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Align(s.Center),
				s.Justify(s.End),
				s.Gap(theme.SpaceControl),
			).Hidden(func() bool { return readDetail() == "" && readMeta() == "" }).Children(func() {
				ui.Text(readDetail).Style(
					s.Grow(1),
					s.Basis(0),
					s.MinWidth(0),
					s.SingleLine(true),
					s.FontFeatures("tnum"),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary))
					}),
				).Tooltip(readDetail).Hidden(func() bool { return readDetail() == "" })

				ui.Text(readMeta).Style(
					s.MinWidth(0),
					s.Shrink(1),
					s.SingleLine(true),
					s.TextAlign(s.End),
					s.FontFeatures("tnum"),
					s.Dynamic(func() s.Attr {
						tok := tokens.Get()
						attrs := []s.Attr{s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Tertiary)}
						if readDetail() != "" {
							attrs = append(attrs, s.MaxWidth(s.Percent(65)))
						} else {
							attrs = append(attrs, s.MaxWidth(s.Auto))
						}
						return s.Of(attrs...)
					}),
				).Tooltip(readMeta).Hidden(func() bool { return readMeta() == "" })
			})
		})
	})

	return root
}
