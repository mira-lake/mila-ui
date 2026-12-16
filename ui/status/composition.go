package status

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Kbd draws a static key hint. It registers no command; derive its text from
// the same binding used by OnShortcut. Supply caller-localized unassigned text.
func Kbd[S ui.StringValue](hint S) ui.Element {
	return shortcut.Kbd(hint, shortcut.KbdOptions{Size: shortcut.CapSmall})
}

// ValueOptions contains caller-formatted provenance and layout options for
// [StableValue]. Known keeps an actual zero distinct from missing data. Detail
// should include exact value, unit, precision, time zone, sample time and
// source as appropriate. Quality is caller-localized (for example observed,
// estimated or stale). MinWidth reserves a value slot; long content still wraps
// and remains selectable.
type ValueOptions struct {
	// Label supplies the optional caption heading above the value.
	Label prop.Text
	// Missing supplies the placeholder text shown when Known is nil or false.
	Missing prop.Text
	// Detail supplies optional provenance text such as unit, precision, time zone, or source.
	Detail prop.Text
	// Quality supplies an optional caller-localized data quality note (such as observed or stale).
	Quality prop.Text
	// Known reports whether the value is present, keeping an actual zero distinct from missing data.
	Known prop.Bool
	// MinWidth reserves a minimum slot width in DIPs to reduce layout shift on value updates.
	MinWidth float32
}

// StableValue presents a value without clocks, measurement or entrance motion.
// Use stable keys and the same slot width for ordinary updates.
func StableValue[S ui.StringValue](value S, o ValueOptions) ui.Element {
	readValue, valueDyn, initValue := readers.MemoString(value)
	return mountStableValue(readValue, valueDyn, initValue, o)
}

func mountStableValue(readValue func() string, valueDyn bool, initValue string, o ValueOptions) ui.Element {
	col := ui.Column().Style(s.MinWidth(0), s.Gap(theme.SpaceMicro))
	tokens := paintutil.ObserveTheme(col)

	col.Children(func() {
		mount.Text(o.Label, paintutil.Caption(tokens))
		valStyle := s.Of(
			s.MinWidth(o.MinWidth),
			s.FontSize(func() float32 { return tokens.Get().Typography.Section }),
			s.FontWeight(s.Semibold),
			s.FontFeatures("tnum"),
		)
		if o.Known == nil {
			mount.Text(o.Missing, valStyle).Selectable()
		} else if !valueDyn {
			ui.Text(func() string {
				if prop.ReadBool(o.Known) {
					return initValue
				}
				return prop.ReadText(o.Missing)
			}).Style(valStyle).Selectable()
		} else {
			ui.Text(func() string {
				if prop.ReadBool(o.Known) {
					return readValue()
				}
				return prop.ReadText(o.Missing)
			}).Style(valStyle).Selectable()
		}

		mount.OptionalText(o.Quality, paintutil.Caption(tokens))
		optionalSelectableText(o.Detail, s.LineHeight(1.55), paintutil.CaptionSize(tokens))
	})
	return col
}

// CompositionPart is an explicitly supplied nonnegative amount and its legend.
// Text must identify the amount/unit; Color alone must not identify a part.
type CompositionPart struct {
	// Text names the part and its explicit amount or unit in the legend.
	Text string
	// Amount is the caller-supplied nonnegative quantity plotted against the total capacity.
	Amount float64
	// Color sets the segment and legend swatch fill color.
	Color s.Color
}

// CompositionOptions configures fallback display for [CompositionBar] and
// [CompositionTrack] when total or parts are invalid or exceed total.
type CompositionOptions struct {
	// Fallback supplies the message shown when total or part amounts are invalid or exceed total.
	Fallback prop.Text
}

// CompositionBar draws parts against an explicit positive total, including
// unused space. Invalid, unknown or over-total input renders only fallback and
// legends, never a fabricated ratio. It is a composition, not task progress.
func CompositionBar[F ui.FloatValue, V ui.ListValue[CompositionPart]](total F, parts V, o CompositionOptions) ui.Element {
	return mountComposition(total, readers.SplitList[CompositionPart](parts), o.Fallback, true)
}

// CompositionTrack draws only the capacity track, using the same validation and
// geometry as [CompositionBar]. Caller supplies adjacent values and text legends.
// Invalid values render fallback; parts are never normalized to fit the total.
func CompositionTrack[F ui.FloatValue, V ui.ListValue[CompositionPart]](total F, parts V, o CompositionOptions) ui.Element {
	return mountComposition(total, readers.SplitList[CompositionPart](parts), o.Fallback, false)
}

func mountComposition(total any, source readers.List[CompositionPart], fallback prop.Text, legend bool) ui.Element {
	readTotal, totalDyn := floatSource(total)
	readParts, partsDyn, initialParts := readers.InitialSlice(source.Static, source.Live)
	track := func() ui.Element {
		if !partsDyn && !totalDyn {
			return compositionTrack(readTotal(), initialParts, fallback)
		}
		return ui.Box().Style(s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() { compositionTrack(readTotal(), readParts(), fallback) })
		})
	}
	if !legend {
		return track()
	}
	return ui.Column().Style(s.Gap(theme.SpaceInline)).Children(func() {
		track()
		rows := func() {
			for _, p := range readParts() {
				renderCompositionLegendRow(p)
			}
		}
		if partsDyn {
			ui.Dynamic(rows)
		} else {
			rows()
		}
	})
}

func renderCompositionLegendRow(p CompositionPart) {
	ui.Row().Style(s.Gap(theme.SpaceInline), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Size(8, 8), s.Background(p.Color), s.NoShrink(true))
		ui.Text(p.Text).Style(s.MinWidth(0), s.FontFeatures("tnum")).Selectable()
	})
}

func compositionTrack(total float64, parts []CompositionPart, fallback prop.Text) ui.Element {
	if !statuscore.ValidComposition(total, len(parts), func(i int) float64 { return parts[i].Amount }) {
		return mount.Text(fallback).Role(ui.RoleStatus)
	}
	row := ui.Row().Style(s.Width(s.Fill), s.Height(8), s.Overflow(s.Clip))
	tokens := paintutil.ObserveTheme(row)
	row.Style(
		s.Radius(func() float32 { return min(tokens.Get().Radius.Control, 4) }),
		s.Background(func() s.Color { return tokens.Get().Border.Subtle }),
	)
	row.Children(func() {
		for _, p := range parts {
			if p.Amount > 0 {
				ui.Box().Style(
					s.Width(s.Percent(statuscore.Percent(p.Amount, total))),
					s.Height(8),
					s.Background(p.Color),
				)
			}
		}
	})
	return row
}

// LocalFeedbackOptions supplies optional supporting detail and recovery intent
// for [LocalFeedback]. This is not a receipt state: use [SaveFeedback] for
// persistence receipts. Only a non-nil OnAction enables the recovery button,
// and invoking it confirms no result.
type LocalFeedbackOptions struct {
	// Detail supplies optional supporting copy below the feedback message.
	Detail prop.Text
	// ActionLabel sets the label of an optional inline recovery button.
	ActionLabel prop.Text
	// OnAction handles recovery button clicks (the button is enabled only when OnAction is non-nil).
	OnAction func()
}

// LocalFeedback adds inline feedback without owning or replacing adjacent UI.
// Caller owns visibility and terminal state; hiding it cannot change a receipt.
func LocalFeedback[S ui.StringValue](message S, o LocalFeedbackOptions) ui.Element {
	readMessage, msgDyn, initMessage := readers.MemoString(message)
	return mountLocalFeedback(readMessage, msgDyn, initMessage, o)
}

func mountLocalFeedback(readMessage func() string, msgDyn bool, initMessage string, o LocalFeedbackOptions) ui.Element {
	col := ui.Column().Style(s.Gap(theme.SpaceInline)).Role(ui.RoleStatus)
	tokens := paintutil.ObserveTheme(col)
	effDis := paintutil.EffectiveDisabled(col)

	col.Children(func() {
		if msgDyn {
			ui.Text(readMessage)
		} else {
			ui.Text(initMessage)
		}
		mount.OptionalText(o.Detail, s.LineHeight(1.55), paintutil.MutedCaption(tokens))
		if o.ActionLabel != nil {
			hasAction := ui.NewMemo(func() bool { return o.ActionLabel() != "" })
			ui.Show(hasAction, func() {
				btn := button.Button(o.ActionLabel, button.Options{}).Key("recovery")
				if o.OnAction == nil {
					btn.Disabled(true)
					return
				}
				mount.BindGuardedClick(btn, func() bool { return !effDis.Peek() }, o.OnAction)
			})
		}
	})
	return col
}
