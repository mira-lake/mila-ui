package status

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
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
	readMinW, minWDyn, initMinW := readers.Initial(o.MinWidth, o.MinWidthFunc)

	col := ui.Column().Style(s.MinWidth(0), s.Gap(theme.SpaceMicro))
	probe := attachHostProbe(col, false, nil, nil)
	tokens := probe.Tokens()

	displayDyn := knownDyn || valueDyn || missingDyn
	col.Children(func() {
		labelStyle := s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
		})
		if labelDyn {
			ui.Text(readLabel).Style(labelStyle)
		} else {
			ui.Text(initLabel).Style(labelStyle)
		}

		valStyle := s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			minW := initMinW
			if minWDyn {
				minW = readMinW()
			}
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

		if qualityDyn {
			hasQuality := ui.NewMemo(func() bool { return readQuality() != "" })
			ui.Show(hasQuality, func() {
				ui.Text(readQuality).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
				}))
			})
		} else if initQuality != "" {
			ui.Text(initQuality).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted))
			}))
		}

		if detailDyn {
			hasDetail := ui.NewMemo(func() bool { return readDetail() != "" })
			ui.Show(hasDetail, func() {
				ui.Text(readDetail).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.LineHeight(1.55))
				})).Selectable()
			})
		} else if initDetail != "" {
			ui.Text(initDetail).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.LineHeight(1.55))
			})).Selectable()
		}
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
	readTotal, totalDyn, initTotal := floatSource(total)
	readParts, partsDyn, initParts := readPartsSource(parts)
	readFallback, fallbackDyn, initFallback := readers.MemoString(fallback)

	col := ui.Column().Style(s.Gap(theme.SpaceInline))
	col.Children(func() {
		if totalDyn || partsDyn || fallbackDyn {
			CompositionTrack(readTotal, readParts, readFallback)
		} else {
			CompositionTrack(initTotal, initParts, initFallback)
		}
		if partsDyn {
			ui.Dynamic(func() {
				for _, p := range readParts() {
					renderCompositionLegendRow(p)
				}
			})
		} else {
			for _, p := range initParts {
				renderCompositionLegendRow(p)
			}
		}
	})
	return col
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
	readTotal, totalDyn, initTotal := floatSource(total)
	readParts, partsDyn, initParts := readPartsSource(parts)
	readFallback, fallbackDyn, initFallback := readers.MemoString(fallback)

	if !totalDyn && !partsDyn && !fallbackDyn {
		return renderStaticCompositionTrack(initTotal, initParts, initFallback)
	}

	host := ui.Box().Style(s.Width(s.Fill))
	probe := attachHostProbe(host, false, nil, nil)
	tokens := probe.Tokens()

	host.Children(func() {
		ui.Dynamic(func() {
			t := readTotal()
			ps := readParts()
			if !statuscore.ValidComposition(t, ps, func(p CompositionPart) float64 { return p.Amount }) {
				if fallbackDyn {
					ui.Text(readFallback).Role(ui.RoleStatus)
				} else {
					ui.Text(initFallback).Role(ui.RoleStatus)
				}
				return
			}
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(8),
				s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.Radius(min(tok.Radius.Control, 8.0/2)),
						s.Background(tok.Border.Subtle),
					)
				}),
			).Children(func() {
				for _, p := range ps {
					if p.Amount > 0 {
						ui.Box().Style(
							s.Width(s.Percent(statuscore.Percent(p.Amount, t))),
							s.Height(8),
							s.Background(p.Color),
						)
					}
				}
			})
		})
	})
	return host
}

func renderStaticCompositionTrack(total float64, parts []CompositionPart, fallback string) ui.Element {
	if !statuscore.ValidComposition(total, parts, func(p CompositionPart) float64 { return p.Amount }) {
		return ui.Text(fallback).Role(ui.RoleStatus)
	}
	row := ui.Row().Style(s.Width(s.Fill), s.Height(8), s.Overflow(s.Clip))
	probe := attachHostProbe(row, false, nil, nil)
	tokens := probe.Tokens()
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

	var readAction func() func()
	actionDyn := o.OnActionFunc != nil
	if actionDyn {
		m := ui.NewMemoFunc(o.OnActionFunc, nil)
		readAction = m.Get
	} else {
		fn := o.OnAction
		readAction = func() func() { return fn }
	}

	col := ui.Column().Style(s.Gap(theme.SpaceInline)).Role(ui.RoleStatus)
	probe := attachHostProbe(col, false, nil, nil)
	tokens := probe.Tokens()

	col.Children(func() {
		if msgDyn {
			ui.Text(readMessage)
		} else {
			ui.Text(initMessage)
		}
		if detailDyn {
			hasDetail := ui.NewMemo(func() bool { return readDetail() != "" })
			ui.Show(hasDetail, func() {
				ui.Text(readDetail).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(s.FontSize(tok.Typography.Caption), s.LineHeight(1.55), s.TextColor(tok.Text.Muted))
				}))
			})
		} else if initDetail != "" {
			ui.Text(initDetail).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.FontSize(tok.Typography.Caption), s.LineHeight(1.55), s.TextColor(tok.Text.Muted))
			}))
		}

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
			btnProbe := attachHostProbe(btn, false, nil, nil)
			var (
				activePrimaryPress bool
				releaseBlocked     bool
			)
			ui.Watch(btn.Focused, func(foc, _ bool) {
				if !foc {
					activePrimaryPress = false
				}
			})
			btn.ObserveInput(func(ev ui.InputEvent) {
				switch ev.Kind {
				case ui.InputPointerDown:
					releaseBlocked = false
					if ev.Button == 0 {
						activePrimaryPress = !btnProbe.SyncDisabled() && ui.Untrack(readAction) != nil
					} else {
						activePrimaryPress = false
					}
				case ui.InputPointerUp:
					if ev.Canceled || ev.Button != 0 {
						if ev.Canceled && ev.Button == 0 {
							releaseBlocked = true
						}
						activePrimaryPress = false
						return
					}
					valid := activePrimaryPress && !btnProbe.SyncDisabled() && ui.Untrack(readAction) != nil
					activePrimaryPress = false
					releaseBlocked = !valid
				case ui.InputKeyDown:
					releaseBlocked = false
				}
			})
			btn.Key("recovery").OnClick(func() {
				blocked := releaseBlocked
				releaseBlocked = false
				if blocked || btnProbe.SyncDisabled() {
					return
				}
				if fn := ui.Untrack(readAction); fn != nil {
					fn()
				}
			})
		}

		if labelDyn {
			hasAction := ui.NewMemo(func() bool { return readActionLabel() != "" })
			ui.Show(hasAction, renderRecovery)
		} else if initActionLabel != "" {
			renderRecovery()
		}
	})
	return col
}
