package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/inputcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// FieldOptions describes one labelled control. Stacked and FullWidth always
// place the label above the control. Otherwise the label and control share a
// line when 220 DIP for the label, 160 DIP for the control and the gap fit.
// Help and Error are read with the control.
// Optional *Func fields override their static counterparts reactively when non-nil.
type FieldOptions struct {
	Label         string
	LabelFunc     func() string
	Help          string
	HelpFunc      func() string
	Error         string
	ErrorFunc     func() string
	Stacked       bool
	StackedFunc   func() bool
	FullWidth     bool
	FullWidthFunc func() bool
}

// SettingRow builds a labelled control with shared spacing and associated help
// and error text. build must return the actual focusable control or choice
// group; it is called once on mount.
func SettingRow(o FieldOptions, build func() ui.Element) ui.Element {
	const labelWidth, controlBasis = 220, 160

	readLabel, labelDyn := readers.Option(o.Label, o.LabelFunc)
	readHelp, helpDyn := readers.Option(o.Help, o.HelpFunc)
	readError, errorDyn := readers.Option(o.Error, o.ErrorFunc)
	readStacked, stackedDyn := readers.Option(o.Stacked, o.StackedFunc)
	readFullWidth, fullWidthDyn := readers.Option(o.FullWidth, o.FullWidthFunc)

	stackDyn := stackedDyn || fullWidthDyn
	stackStatic := o.Stacked || o.FullWidth
	stackMemo := ui.NewMemo(func() bool {
		return readStacked() || readFullWidth()
	})

	row := ui.Box()
	probe := attachDisabledProbe(row, false, nil, nil)
	tokens := probe.Tokens()

	if stackDyn {
		row.Style(s.Dynamic(func() s.Attr {
			if stackMemo.Get() {
				return s.Of(
					s.Direction(s.Vertical),
					s.Align(s.Stretch),
					s.Gap(theme.SpaceInline),
					s.Wrap(false),
				)
			}
			return s.Of(
				s.Direction(s.Horizontal),
				s.Align(s.Start),
				s.MinWidth(0),
				s.Wrap(true),
				s.GapX(theme.SpaceControl),
				s.GapY(theme.SpaceInline),
			)
		}))
	} else if stackStatic {
		row.Style(
			s.Direction(s.Vertical),
			s.Align(s.Stretch),
			s.Gap(theme.SpaceInline),
		)
	} else {
		row.Style(
			s.Direction(s.Horizontal),
			s.Align(s.Start),
			s.MinWidth(0),
			s.Wrap(true),
			s.GapX(theme.SpaceControl),
			s.GapY(theme.SpaceInline),
		)
	}

	row.Children(func() {
		var caption ui.Element
		if labelDyn {
			caption = ui.Text(readLabel)
		} else {
			caption = ui.Text(o.Label)
		}
		caption.Style(s.FontWeight(s.Medium), s.LineHeight(1.5))
		if stackDyn {
			caption.Style(s.Dynamic(func() s.Attr {
				if stackMemo.Get() {
					return s.Attr{}
				}
				return s.Of(
					s.Width(labelWidth),
					s.MaxWidth(s.Percent(100)),
					s.NoShrink(true),
					s.Padding(8, 0),
				)
			}))
		} else if !stackStatic {
			caption.Style(
				s.Width(labelWidth),
				s.MaxWidth(s.Percent(100)),
				s.NoShrink(true),
				s.Padding(8, 0),
			)
		}

		field := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceMicro))
		if stackDyn {
			field.Style(s.Dynamic(func() s.Attr {
				if stackMemo.Get() {
					return s.Attr{}
				}
				// Reserve usable space in the flex line. After wrapping, this
				// column grows across the row and still fits below its basis.
				return s.Of(s.Basis(controlBasis), s.MaxWidth(s.Percent(100)))
			}))
		} else if !stackStatic {
			field.Style(s.Basis(controlBasis), s.MaxWidth(s.Percent(100)))
		}

		field.Children(func() {
			var control ui.Element
			if build != nil {
				control = build()
			}
			if control.Valid() {
				control.LabelledBy(caption)
			}

			if errorDyn {
				hasErr := ui.NewMemo(func() bool { return readError() != "" })
				errText := ui.Text(readError).Hidden(func() bool { return !hasErr.Get() }).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Caption),
						s.LineHeight(1.55),
						s.TextColor(tok.Status.Danger.Text),
					)
				}))
				if control.Valid() {
					control.Invalid(hasErr).ErrorMessage(errText)
					control.Style(s.Dynamic(func() s.Attr {
						if !hasErr.Get() {
							return s.Attr{}
						}
						return s.BorderColor(tokens.Get().Status.Danger.Mark)
					}))
					type errRingSnap struct {
						err bool
						tok *theme.Tokens
					}
					readers.WatchSnapshot(func() errRingSnap {
						return errRingSnap{err: hasErr.Get(), tok: tokens.Get()}
					}, func(next, _ errRingSnap) {
						if !control.Valid() || next.tok == nil {
							return
						}
						if next.err {
							control.FocusRingColor(next.tok.Focus.InvalidRing)
						} else {
							control.FocusRingColor(next.tok.Focus.Ring)
						}
					})
				}
			} else if o.Error != "" {
				errText := ui.Text(o.Error).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Caption),
						s.LineHeight(1.55),
						s.TextColor(tok.Status.Danger.Text),
					)
				}))
				if control.Valid() {
					control.Invalid(true).ErrorMessage(errText)
					control.Style(s.Dynamic(func() s.Attr {
						return s.BorderColor(tokens.Get().Status.Danger.Mark)
					}))
					ui.Watch(tokens.Get, func(tok, _ *theme.Tokens) {
						if control.Valid() && tok != nil {
							control.FocusRingColor(tok.Focus.InvalidRing)
						}
					})
				}
			}

			if helpDyn {
				helpText := ui.Text(readHelp).Hidden(func() bool { return readHelp() == "" }).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Caption),
						s.LineHeight(1.55),
						s.TextColor(tok.Text.Muted),
					)
				}))
				if control.Valid() {
					control.DescribedBy(helpText)
				}
			} else if o.Help != "" {
				helpText := ui.Text(o.Help).Style(s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					return s.Of(
						s.FontSize(tok.Typography.Caption),
						s.LineHeight(1.55),
						s.TextColor(tok.Text.Muted),
					)
				}))
				if control.Valid() {
					control.DescribedBy(helpText)
				}
			}
		})
	})

	return row
}

// SettingsGroup supplies the common surface and four-sided padding for a local
// group of settings. It has no navigation, persistence or page ownership.
func SettingsGroup[S1, S2 ui.StringValue](title S1, description S2, build func()) ui.Element {
	readTitle, titleDyn, initTitle := readers.MemoString(title)
	readDesc, descDyn, initDesc := readers.MemoString(description)

	root := ui.Column().Style(s.Gap(theme.SpaceControl))
	probe := attachDisabledProbe(root, false, nil, nil)
	tokens := probe.Tokens()

	root.Children(func() {
		var heading ui.Element
		if titleDyn {
			heading = ui.Text(readTitle)
		} else {
			heading = ui.Text(initTitle)
		}
		heading.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(s.FontSize(tok.Typography.Section), s.FontWeight(s.Semibold))
		}))

		if descDyn {
			ui.Text(readDesc).Hidden(func() bool { return readDesc() == "" }).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.LineHeight(1.55), s.TextColor(tok.Text.Muted))
			}))
		} else if initDesc != "" {
			ui.Text(initDesc).Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.LineHeight(1.55), s.TextColor(tok.Text.Muted))
			}))
		}

		panel := ui.Column().Style(
			s.Padding(20),
			s.Gap(theme.SpaceSection),
			s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				return s.Of(s.Radius(tok.Radius.Card), s.Background(tok.Surface.Base))
			}),
		)
		borderCanvas, _ := paintutil.PassiveCanvas(panel, paintutil.CanvasStyle)
		borderTokens := paintutil.Bind(tokens.Get, borderCanvas)
		if borderCanvas.Valid() {
			borderCanvas.DrawOver(func(p *ui.Painter, r ui.Rect) {
				tok := paintutil.PaintTokens(borderTokens(), p.Theme())
				if tok.Traits.StrongBorders {
					p.Border(r, tok.Border.Base, theme.BorderWidthBase, tok.Radius.Card)
				}
			})
		}
		if build != nil {
			panel.Children(build)
		}
	})

	return root
}

// FieldElement constrains native controls accepted by StyleInput and StyleFace.
type FieldElement interface {
	ui.Element | *ui.TextInputElement | *ui.TextAreaElement
}

func unwrapFieldElement[E FieldElement](el E) ui.Element {
	switch x := any(el).(type) {
	case ui.Element:
		return x
	case *ui.TextInputElement:
		if x == nil {
			return ui.Element{}
		}
		return x.Element
	case *ui.TextAreaElement:
		if x == nil {
			return ui.Element{}
		}
		return x.Element
	default:
		return ui.Element{}
	}
}

// StyleInput gives a native TextInput, TextArea or Select the shared field face
// at standard Medium control height. It does not change editing, submission,
// focus, disabled or read-only policy. Call before attaching overrides.
func StyleInput[E FieldElement](el E) E {
	StyleFace(el)
	if raw := unwrapFieldElement(el); raw.Valid() {
		raw.Style(s.Height(button.Medium.Height()))
	}
	return el
}

// StyleFace applies shared field width, padding, surface, border and typography
// without imposing height or changing native editing, focus or read-only policy.
func StyleFace[E FieldElement](el E) E {
	raw := unwrapFieldElement(el)
	if !raw.Valid() {
		return el
	}
	probe := attachDisabledProbe(raw, false, nil, nil)
	tokens := probe.Tokens()
	raw.DimDisabled(false).Style(
		s.MinWidth(0),
		s.Width(s.Fill),
		s.Padding(8, 12),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(
				tok.ControlStyle(),
				s.Radius(tok.Radius.Control),
				s.FontSize(tok.Typography.Body),
				s.TextColor(tok.Text.Primary),
				s.PlaceholderColor(tok.Text.Muted),
				s.CaretColor(tok.Text.Primary),
				s.SelectionColor(tok.Selection.TextSurface),
				s.Disabled(
					s.Background(tok.Disabled.Surface),
					s.BorderColor(tok.Disabled.Border),
					s.TextColor(tok.Disabled.Text),
					s.PlaceholderColor(tok.Disabled.Text),
				),
			)
		}),
	)
	ui.Watch(tokens.Get, func(tok, _ *theme.Tokens) {
		if raw.Valid() && tok != nil {
			raw.FocusRingColor(tok.Focus.Ring).FocusRingOffset(tok.Focus.Offset)
		}
	})
	return el
}

// SecretIntent distinguishes leaving a saved secret alone, replacing it with
// a local new value, and explicitly removing it. Never load the saved value.
type SecretIntent int

const (
	KeepSecret SecretIntent = iota // Empty input is unchanged, not removal.
	ReplaceSecret
	RemoveSecret
)

// SecretEdit holds only a local new secret and explicit removal intent.
// Failed/unknown results must leave this model alone. Clear takes precedence;
// the draft stays available if removal is unchecked. On confirmed completion
// the caller clears NewValue and replaces the input instance to discard undo
// history. Never log this struct, its field or a replacement payload.
type SecretEdit struct {
	NewValue string
	Clear    bool
}

// Intent returns the edit's meaning without reading any saved credential.
func (s SecretEdit) Intent() SecretIntent {
	switch inputcore.ClassifySecretEdit(s.NewValue, s.Clear) {
	case inputcore.SecretRemove:
		return RemoveSecret
	case inputcore.SecretReplace:
		return ReplaceSecret
	default:
		return KeepSecret
	}
}
