package status

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Kbd draws a static key hint. It registers no command; derive its text from
// the same binding used by OnShortcut. Supply caller-localized unassigned text.
func Kbd[S ui.StringValue](hint S) ui.Element {
	return shortcut.Kbd(hint, shortcut.KbdOptions{Size: shortcut.CapSmall})
}

// ValueOptions contains caller-formatted values and provenance. Known keeps
// an actual zero distinct from missing data. Detail should include exact value,
// unit, precision, time zone, sample time and source as appropriate. Quality is
// caller-localized (for example observed, estimated or stale). MinWidth reserves
// a value slot; long content still wraps and remains selectable.
// Reactive *Func overrides take precedence over their static counterparts.
type ValueOptions struct {
	Label, Value, Missing, Detail, Quality string
	LabelFunc, ValueFunc, MissingFunc      func() string
	DetailFunc, QualityFunc                func() string
	Known                                  bool
	KnownFunc                              func() bool
	MinWidth                               float32
	MinWidthFunc                           func() float32
}

// StableValue presents a value without clocks, measurement or entrance motion.
// Use stable keys and the same slot width for ordinary updates.
func StableValue(o ValueOptions) ui.Element {
	readLabel, labelDyn, initLabel := readers.InitialString(o.Label, o.LabelFunc)
	readValue, valueDyn, initValue := readers.InitialString(o.Value, o.ValueFunc)
	readMissing, missingDyn, initMissing := readers.InitialString(o.Missing, o.MissingFunc)
	readDetail, detailDyn, initDetail := readers.InitialString(o.Detail, o.DetailFunc)
	readQuality, qualityDyn, initQuality := readers.InitialString(o.Quality, o.QualityFunc)
	readKnown, knownDyn, initKnown := readers.InitialBool(o.Known, o.KnownFunc)
	readMinW, _, _ := readers.Initial(o.MinWidth, o.MinWidthFunc)

	col := ui.Column().Style(s.MinWidth(0), s.Gap(theme.SpaceMicro))
	tokens := paintutil.ObserveTheme(col)

	displayDyn := knownDyn || valueDyn || missingDyn
	col.Children(func() {
		statusText(readLabel, labelDyn, initLabel).Style(paintutil.Caption(tokens))
		valStyle := s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			minW := readMinW()
			return s.Of(
				s.MinWidth(minW),
				s.FontSize(tok.Typography.Section),
				s.FontWeight(s.Semibold),
				s.FontFeatures("tnum"),
			)
		})
		if displayDyn {
			ui.Text(func() string {
				if readKnown() {
					return readValue()
				}
				return readMissing()
			}).Style(valStyle).Selectable()
		} else {
			val := initMissing
			if initKnown {
				val = initValue
			}
			ui.Text(val).Style(valStyle).Selectable()
		}

		optionalText(readQuality, qualityDyn, initQuality, paintutil.Caption(tokens), false)
		optionalText(readDetail, detailDyn, initDetail, detailStyle(tokens, false), true)
	})
	return col
}

// CompositionPart is an explicitly supplied nonnegative amount and its legend.
// Text must identify the amount/unit; Color alone must not identify a part.
type CompositionPart struct {
	Text   string
	Amount float64
	Color  s.Color
}

// CompositionBar draws parts against an explicit positive total, including
// unused space. Invalid, unknown or over-total input renders only fallback and
// legends, never a fabricated ratio. It is a composition, not task progress.
func CompositionBar[F ui.FloatValue, V ui.ListValue[CompositionPart], S ui.StringValue](total F, parts V, fallback S) ui.Element {
	read, dynamic, initial := readers.MemoString(fallback)
	return mountComposition(total, readers.SplitList[CompositionPart](parts), read, dynamic, initial, true)
}

func mountComposition(total any, source readers.List[CompositionPart], fallback func() string, fallbackDyn bool, initial string, legend bool) ui.Element {
	readTotal, totalDyn := floatSource(total)
	readParts, partsDyn, initialParts := readers.InitialSlice(source.Static, source.Live)
	track := func() ui.Element {
		if !partsDyn && !totalDyn && !fallbackDyn {
			return compositionTrack(readTotal(), initialParts, fallback, false, initial)
		}
		return ui.Box().Style(s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() { compositionTrack(readTotal(), readParts(), fallback, fallbackDyn, initial) })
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

// CompositionTrack draws only the capacity track, using the same validation and
// geometry as CompositionBar. Caller supplies adjacent values and text legends.
// Invalid values render fallback; parts are never normalized to fit the total.
func CompositionTrack[F ui.FloatValue, V ui.ListValue[CompositionPart], S ui.StringValue](total F, parts V, fallback S) ui.Element {
	read, dynamic, initial := readers.MemoString(fallback)
	return mountComposition(total, readers.SplitList[CompositionPart](parts), read, dynamic, initial, false)
}

func compositionTrack(total float64, parts []CompositionPart, fallback func() string, dynamic bool, initial string) ui.Element {
	if !statuscore.ValidComposition(total, len(parts), func(i int) float64 { return parts[i].Amount }) {
		return statusText(fallback, dynamic, initial).Role(ui.RoleStatus)
	}
	row := ui.Row().Style(s.Width(s.Fill), s.Height(8), s.Overflow(s.Clip))
	tokens := paintutil.ObserveTheme(row)
	row.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		return s.Of(
			s.Radius(min(tok.Radius.Control, 8.0/2)),
			s.Background(tok.Border.Subtle),
		)
	}))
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

// LocalFeedbackOptions supplies a local message and optional recovery intent.
// This is not a receipt state: use SaveFeedback or CollectionNotice for those.
// Only a non-nil OnAction enables a button, and invoking it confirms no result.
// Reactive *Func overrides take precedence over their static counterparts.
type LocalFeedbackOptions struct {
	Message, Detail, ActionLabel string
	MessageFunc, DetailFunc      func() string
	ActionLabelFunc              func() string
	OnAction                     func()
	OnActionFunc                 func() func()
}

// LocalFeedback adds inline feedback without owning or replacing adjacent UI.
// Caller owns visibility and terminal state; hiding it cannot change a receipt.
func LocalFeedback(o LocalFeedbackOptions) ui.Element {
	readMessage, msgDyn, initMessage := readers.InitialString(o.Message, o.MessageFunc)
	readDetail, detailDyn, initDetail := readers.InitialString(o.Detail, o.DetailFunc)
	readActionLabel, labelDyn, initActionLabel := readers.InitialString(o.ActionLabel, o.ActionLabelFunc)

	readAction, actionDyn := readers.Replace(o.OnAction, o.OnActionFunc)
	col := ui.Column().Style(s.Gap(theme.SpaceInline)).Role(ui.RoleStatus)
	tokens := paintutil.ObserveTheme(col)

	col.Children(func() {
		statusText(readMessage, msgDyn, initMessage)
		optionalText(readDetail, detailDyn, initDetail, detailStyle(tokens, true), false)
		renderRecovery := func() {
			btnOpts := button.Options{}
			if actionDyn {
				btnOpts.Style.DisabledFunc = func() bool { return readAction() == nil }
			} else {
				btnOpts.Style.Disabled = o.OnAction == nil
			}
			var btn ui.Element
			if labelDyn {
				btn = button.Button(readActionLabel, btnOpts)
			} else {
				btn = button.Button(initActionLabel, btnOpts)
			}
			probe := paintutil.NewHostProbe(false, nil, nil)
			probe.Attach(btn)
			guard := mount.GuardPress(btn, probe, nil, nil)
			btn.Key("recovery").OnClick(func() {
				if !guard.AllowClick() {
					return
				}
				if fn := readers.UntrackValue(readAction); fn != nil {
					fn()
				}
			})
		}

		if labelDyn {
			ui.Show(func() bool { return readActionLabel() != "" }, renderRecovery)
		} else if initActionLabel != "" {
			renderRecovery()
		}
	})
	return col
}
