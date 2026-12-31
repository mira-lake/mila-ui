package settings

import (
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Tone conveys restrained semantic emphasis for sections, row badges, and
// inline row notices (such as scope overrides, restart reminders, validation
// errors, or destructive zones).
type Tone uint8

const (
	// ToneNeutral uses standard neutral surface and ink styling (the default).
	ToneNeutral Tone = iota
	// ToneAccent marks informational or scope-override emphasis.
	ToneAccent
	// ToneWarning signals caution or deferred effect (such as restart required).
	ToneWarning
	// ToneDanger highlights destructive operations or validation errors.
	ToneDanger
)

// SectionSurface chooses how a settings Section frames its rows.
type SectionSurface uint8

const (
	// SurfaceGrouped wraps rows inside a quiet rounded card with full-width
	// hairlines between rows (the default presentation).
	SurfaceGrouped SectionSurface = iota
	// SurfaceFlat places rows directly on the parent surface separated by
	// crisp horizontal rules, avoiding nested boxes for dense or embedded blocks.
	SurfaceFlat
)

// SectionOptions configures a titled group of related setting rows.
// Title, Description, and ResetLabel are caller-localized. Tone adjusts the
// section's restrained semantic emphasis (for example ToneDanger for
// destructive zones). When ModifiedCount returns a positive count and OnReset
// is non-nil, a quiet group-level reset action appears in the section header.
// Actions renders optional custom header controls beside reset. Disable a
// section by chaining .Disabled(...) on the returned element.
type SectionOptions struct {
	// Title supplies the caller-localized heading displayed above the section body.
	Title prop.Text
	// Description optionally supplies supporting copy beneath Title.
	Description prop.Text
	// Surface selects SurfaceGrouped (default card frame) or SurfaceFlat (top-rule borderless list).
	Surface SectionSurface
	// Tone optionally selects semantic emphasis for the section heading and framed surface.
	Tone func() Tone
	// ModifiedCount reports how many settings in this section differ from defaults; positive counts show the reset button when OnReset is set.
	ModifiedCount prop.Int
	// ResetLabel overrides the localized default section reset label.
	ResetLabel prop.Text
	// OnReset handles section-level reset activation when ModifiedCount is positive.
	OnReset func()
	// Actions renders optional custom header controls beside the section reset button.
	Actions func()
}

// Scope tracks row cadence inside a Section or Nested block so consecutive
// rows receive consistent hairlines and surface padding without manual
// bookkeeping.
type Scope struct {
	surface SectionSurface
	tone    *ui.Memo[Tone]
	nested  bool
	count   int
}

// Nested renders a compact, borderless list of setting rows suited for
// progressive-disclosure bodies (DisclosureRow) or custom Block slots.
// Rows built through the provided *Scope omit outer card chrome and top rules,
// keep trailing controls flush with enclosing section rows, and separate
// consecutive items with quiet horizontal hairlines.
func Nested(body func(s *Scope)) ui.Element {
	scope := &Scope{
		surface: SurfaceFlat,
		nested:  true,
	}
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0)).Children(func() {
		if body != nil {
			body(scope)
		}
	})
}

// Section renders a settings group header and its framed or flat body.
// Rows constructed through the provided *Scope automatically inherit the
// section's surface style and receive consistent inter-row dividers.
func Section(o SectionOptions, body func(s *Scope)) ui.Element {
	cWeak := weak.Make(ui.Current())

	root := ui.Column().
		Role(ui.RoleGroup).
		DimDisabled(false).
		Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(10))

	mount.BindLabel(root, o.Title)

	tokens := paintutil.ObserveTheme(root)
	hostDisabled := observeHostDisabled(root)

	return root.Children(func() {
		renderSectionHeader(cWeak, tokens, hostDisabled, o)
		renderSectionFrame(tokens, o, body)
	})
}

func renderSectionHeader(
	cWeak weak.Pointer[ui.Context],
	tokens ui.Reader[*theme.Tokens],
	hostDisabled *settingsDisabled,
	o SectionOptions,
) {
	// Reserve the reset slot only when a count can make it visible.
	hasReset := o.OnReset != nil && o.ModifiedCount != nil
	if o.Title == nil && o.Description == nil && o.Actions == nil && !hasReset {
		return
	}
	showReset := ui.NewMemo(func() bool {
		return o.OnReset != nil && readCount(o.ModifiedCount) > 0
	})
	hasHeader := ui.NewMemo(func() bool {
		return prop.ReadText(o.Title) != "" || prop.ReadText(o.Description) != "" || o.Actions != nil || hasReset
	})
	hasHeaderTop := ui.NewMemo(func() bool {
		return prop.ReadText(o.Title) != "" || o.Actions != nil || hasReset
	})
	hasTitle := ui.NewMemo(func() bool { return prop.ReadText(o.Title) != "" })
	hasTrailing := ui.NewMemo(func() bool { return showReset.Get() || o.Actions != nil })

	ui.Show(hasHeader, func() {
		ui.Column().
			DimDisabled(false).
			Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4)).
			Children(func() {
				ui.Show(hasHeaderTop, func() {
					// MinHeight(22) aligns the section title and trailing reset
					// micro-action on the same baseline with zero vertical jump
					// when ModifiedCount toggles between 0 and > 0.
					header := ui.Row()
					header.Style(
						s.Width(s.Fill),
						s.MinWidth(0),
						s.MinHeight(22),
						s.Gap(10),
						s.Align(s.Center),
						s.Justify(s.SpaceBetween),
					).Children(func() {
						ui.Show(hasTitle, func() {
							mount.Text(o.Title,
								s.Grow(1),
								s.MinWidth(0),
								s.FontWeight(600),
								s.LineHeight(theme.LineHeightHeading),
								s.FontSize(func() float32 { return tokens.Get().Typography.Subheading - 1 }),
								s.TextColor(func() s.Color {
									tok := tokens.Get()
									if hostDisabled.Get() {
										return tok.Disabled.Text
									}
									if t := readTone(o.Tone); t != ToneNeutral {
										return statusTone(tok, t).Text
									}
									return tok.Text.Primary
								}),
							)
						}, func() {
							ui.Box().Style(s.Grow(1))
						})

						ui.Show(hasTrailing, func() {
							ui.Row().
								Style(s.NoShrink(true), s.Gap(6), s.Align(s.Center)).
								Children(func() {
									if o.Actions != nil {
										o.Actions()
									}
									if hasReset {
										ui.Show(showReset, func() {
											btn := renderSectionReset(cWeak, tokens, o)
											(&mount.HandoffOnRemoval{Target: mount.FocusAnchor(header), PreventScroll: true}).Watch(btn)
										})
									}
								})
						})
					})
				})

				mount.OptionalText(o.Description,
					s.LineHeight(1.48),
					s.FontSize(func() float32 { return tokens.Get().Typography.Caption + 0.5 }),
					s.TextColor(func() s.Color {
						tok := tokens.Get()
						if hostDisabled.Get() {
							return tok.Disabled.Text
						}
						return tok.Text.Tertiary
					}),
				)
			})
	})
}

func renderSectionFrame(tokens ui.Reader[*theme.Tokens], o SectionOptions, body func(s *Scope)) {
	if o.Surface != SurfaceGrouped {
		o.Surface = SurfaceFlat
	}
	scope := &Scope{surface: o.Surface}
	if o.Tone != nil {
		scope.tone = ui.NewMemo(o.Tone)
	}
	var surfaceStyle s.Attr
	if o.Surface == SurfaceGrouped {
		surfaceStyle = s.Dynamic(func() s.Attr {
			return sectionGroupedStyle(tokens.Get(), readTone(o.Tone))
		})
	} else {
		surfaceStyle = s.Of(
			s.Background(s.Color{}),
			s.Radius(0),
			s.Overflow(s.Visible),
			s.BorderWidth(1, 0, 0, 0),
			s.BorderColor(func() s.Color {
				tok := tokens.Get()
				if t := readTone(o.Tone); t != ToneNeutral {
					return statusTone(tok, t).Border
				}
				return tok.Border.Separator
			}),
		)
	}

	ui.Column().
		DimDisabled(false).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(0),
			surfaceStyle,
		).
		Children(func() {
			if body != nil {
				body(scope)
			}
		})
}

func sectionGroupedStyle(tok *theme.Tokens, t Tone) s.Attr {
	attrs := []s.Attr{
		tok.PanelStyle(),
		s.Overflow(s.Clip),
	}
	if t != ToneNeutral {
		tone := statusTone(tok, t)
		attrs = append(attrs,
			s.Background(theme.Composite(tone.Surface, tok.Surface.Base)),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(tone.Border),
		)
	}
	attrs = append(attrs, tok.Shadow.LightSubtle.Attr())
	return s.Of(attrs...)
}

func (sc *Scope) wrapItem(render func()) ui.Element {
	if sc == nil {
		return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(render)
	}
	showDivider := sc.count > 0
	sc.count++
	ui.OnCleanup(func() { sc.count-- })
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		if showDivider {
			divider.Divider(divider.Options{Hairline: true, Decorative: true})
		}
		render()
	})
}

func (sc *Scope) resolve() (SectionSurface, bool, func() Tone) {
	if sc == nil {
		return SurfaceGrouped, false, nil
	}
	if sc.tone == nil {
		return sc.surface, sc.nested, nil
	}
	return sc.surface, sc.nested, sc.tone.Get
}

// Row adds a standard label-and-control setting row inside the section.
func (sc *Scope) Row(o RowOptions, control func()) ui.Element {
	surface, nested, tone := sc.resolve()
	return sc.wrapItem(func() {
		renderRow(surface, nested, tone, o, control)
	})
}

// StackedRow adds a header-over-control setting row inside the section, suited
// for sliders, radio card grids, multi-line fields, or swatch matrices.
func (sc *Scope) StackedRow(o StackedRowOptions, control func()) ui.Element {
	surface, nested, tone := sc.resolve()
	return sc.wrapItem(func() {
		renderStackedRow(surface, nested, tone, o, control)
	})
}

// DisclosureRow adds a progressive-disclosure row inside the section.
func (sc *Scope) DisclosureRow(expanded *ui.Signal[bool], o DisclosureRowOptions, content func()) ui.Element {
	surface, nested, tone := sc.resolve()
	return sc.wrapItem(func() {
		renderDisclosureRow(surface, nested, tone, expanded, o, content)
	})
}

// Block adds a custom full-width content slot inside the section.
func (sc *Scope) Block(o BlockOptions, content func()) ui.Element {
	surface, nested, _ := sc.resolve()
	return sc.wrapItem(func() {
		renderBlock(surface, nested, o, content)
	})
}

func renderSectionReset(
	cWeak weak.Pointer[ui.Context],
	tokens ui.Reader[*theme.Tokens],
	o SectionOptions,
) ui.Element {
	labelFn := func() string {
		if l := prop.ReadText(o.ResetLabel); l != "" {
			return l
		}
		return i18nui.TextFor(i18nui.ResolveLocaleIn(cWeak.Value()), "settingsResetCount", map[string]any{
			"count": readCount(o.ModifiedCount),
		})
	}
	btn := button.Button(labelFn, button.Options{
		Style: button.Style{
			Size:    button.Mini,
			Variant: button.Quiet,
		},
		Icon: icons.RotateCcw,
	}).Tooltip(labelFn).Style(
		s.Height(22),
		s.Padding(0, 7),
		s.Gap(4),
		s.FontFeatures("tnum"),
		s.Dynamic(func() s.Attr {
			return resetActionStyle(tokens.Get(), false, true)
		}),
	)
	blocked := mount.GuardSelfRelease(btn)
	btn.OnClick(func() {
		if blocked() || o.OnReset == nil {
			return
		}
		o.OnReset()
	})
	return btn
}

func statusTone(tok *theme.Tokens, tone Tone) theme.Tone {
	switch tone {
	case ToneAccent:
		return tok.Status.Info
	case ToneWarning:
		return tok.Status.Warning
	case ToneDanger:
		return tok.Status.Danger
	default:
		return tok.Status.Neutral
	}
}
