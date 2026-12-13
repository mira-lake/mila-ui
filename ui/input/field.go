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

	label := fieldTextFor(o.Label, o.LabelFunc)
	help := fieldTextFor(o.Help, o.HelpFunc)
	message := fieldTextFor(o.Error, o.ErrorFunc)
	stacked := readers.Live(o.Stacked, o.StackedFunc)
	fullWidth := readers.Live(o.FullWidth, o.FullWidthFunc)
	layout := func(vertical, horizontal s.Attr) s.Attr {
		resolve := func() s.Attr {
			if stacked() || fullWidth() {
				return vertical
			}
			return horizontal
		}
		if o.StackedFunc == nil && o.FullWidthFunc == nil {
			return resolve()
		}
		return s.Dynamic(resolve)
	}

	row := ui.Box().Style(layout(
		s.Of(s.Direction(s.Vertical), s.Align(s.Stretch), s.Gap(theme.SpaceInline), s.Wrap(false)),
		s.Of(s.Direction(s.Horizontal), s.Align(s.Start), s.MinWidth(0), s.Wrap(true),
			s.GapX(theme.SpaceControl), s.GapY(theme.SpaceInline)),
	))
	tokens := paintutil.ObserveTheme(row)
	row.Children(func() {
		caption := label.element().Style(s.FontWeight(s.Medium), s.LineHeight(1.5),
			layout(s.Attr{}, s.Of(s.Width(labelWidth), s.MaxWidth(s.Percent(100)), s.NoShrink(true), s.Padding(8, 0))))
		// Reserve a usable width before wrapping, then grow across the row.
		field := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(theme.SpaceMicro),
			layout(s.Attr{}, s.Of(s.Basis(controlBasis), s.MaxWidth(s.Percent(100)))))

		field.Children(func() {
			var control ui.Element
			if build != nil {
				control = build()
			}
			if control.Valid() {
				control.LabelledBy(caption)
			}

			if message.dynamic || message.present() {
				errText := message.optional().Style(paintutil.DangerCaption(tokens), s.LineHeight(1.55))
				if control.Valid() {
					control.ErrorMessage(errText)
					if message.dynamic {
						control.Invalid(message.present)
					} else {
						control.Invalid(true)
					}
					control.Style(s.Dynamic(func() s.Attr {
						if !message.present() {
							return s.Attr{}
						}
						return s.BorderColor(tokens.Get().Status.Danger.Mark)
					}))
					readers.WatchSnapshot(func() s.Color {
						tok := tokens.Get()
						if message.present() {
							return tok.Focus.InvalidRing
						}
						return tok.Focus.Ring
					}, func(color, _ s.Color) {
						if control.Valid() {
							control.FocusRingColor(color)
						}
					})
				}
			}
			if help.dynamic || help.present() {
				text := help.optional().Style(paintutil.CaptionSize(tokens), s.LineHeight(1.55), paintutil.MutedText(tokens))
				if control.Valid() {
					control.DescribedBy(text)
				}
			}
		})
	})

	return row
}

// SettingsGroup supplies the common surface and four-sided padding for a local
// group of settings. It has no navigation, persistence or page ownership.
func SettingsGroup[S1, S2 ui.StringValue](title S1, description S2, build func()) ui.Element {
	return mountSettingsGroup(groupText(title), groupText(description), build)
}

func mountSettingsGroup(title, description fieldText, build func()) ui.Element {
	root := ui.Column().Style(s.Gap(theme.SpaceControl))
	tokens := paintutil.ObserveTheme(root)
	root.Children(func() {
		title.element().Style(s.FontSize(func() float32 { return tokens.Get().Typography.Section }), s.FontWeight(s.Semibold))
		if description.dynamic || description.present() {
			description.optional().Style(s.LineHeight(1.55), paintutil.MutedText(tokens))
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

func unwrapFieldElement(el any) ui.Element {
	switch x := el.(type) {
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
	mountStyleFace(unwrapFieldElement(el), true)
	return el
}

// StyleFace applies shared field width, padding, surface, border and typography
// without imposing height or changing native editing, focus or read-only policy.
func StyleFace[E FieldElement](el E) E {
	mountStyleFace(unwrapFieldElement(el), false)
	return el
}

func mountStyleFace(raw ui.Element, standardHeight bool) {
	if !raw.Valid() {
		return
	}
	tokens := paintutil.ObserveTheme(raw)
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
	readers.WatchSnapshot(tokens.Get, func(tok, _ *theme.Tokens) {
		if raw.Valid() && tok != nil {
			raw.FocusRingColor(tok.Focus.Ring).FocusRingOffset(tok.Focus.Offset)
		}
	})
	if standardHeight {
		raw.Style(s.Height(button.Medium.Height()))
	}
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
