package settings

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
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
// Title and Description are caller-localized. Tone adjusts the section's
// restrained semantic emphasis (for example ToneDanger for destructive zones).
// When ModifiedCount > 0 and OnReset is non-nil, a quiet group-level reset
// action appears in the section header. Actions renders optional custom header
// controls beside reset. Disabled propagates muted presentation to rows
// created through Scope. Optional *Func fields override their static
// counterparts reactively when non-nil.
type SectionOptions struct {
	Title             string
	TitleFunc         func() string
	Description       string
	DescriptionFunc   func() string
	Surface           SectionSurface
	SurfaceFunc       func() SectionSurface
	Tone              Tone
	ToneFunc          func() Tone
	ModifiedCount     int
	ModifiedCountFunc func() int
	ResetLabel        string
	ResetLabelFunc    func() string
	OnReset           func()
	Actions           func()
	Disabled          bool
	DisabledFunc      func() bool
	ReduceMotion      bool
	ReduceMotionFunc  func() bool
}

// Scope tracks row cadence inside a Section or Nested block so consecutive
// rows receive consistent hairlines and surface padding without manual
// bookkeeping.
type Scope struct {
	surface  func() SectionSurface
	nested   bool
	disabled func() bool
	count    int
}

// Nested renders a compact, borderless list of setting rows suited for
// progressive-disclosure bodies (DisclosureRow) or custom Block slots.
// Rows built through the provided *Scope omit outer card chrome and top rules,
// keep trailing controls flush with enclosing section rows, and separate
// consecutive items with quiet horizontal hairlines.
func Nested(body func(s *Scope)) ui.Element {
	scope := &Scope{
		surface:  func() SectionSurface { return SurfaceFlat },
		nested:   true,
		disabled: func() bool { return false },
	}
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(0)).Children(func() {
		if body != nil {
			body(scope)
		}
	})
}

// Section renders a settings group header and its framed or flat body.
// Rows constructed through the provided *Scope automatically inherit the
// section's surface style and disabled state and get consistent inter-row
// dividers.
func Section(o SectionOptions, body func(s *Scope)) ui.Element {
	c := ui.Current()
	readTitle := readers.Value(o.Title, o.TitleFunc)
	readDesc := readers.Value(o.Description, o.DescriptionFunc)
	readSurface := readers.Value(o.Surface, o.SurfaceFunc)
	readTone := readers.Value(o.Tone, o.ToneFunc)
	readModCount := readers.Value(o.ModifiedCount, o.ModifiedCountFunc)
	readResetLabel := readers.Value(o.ResetLabel, o.ResetLabelFunc)
	readOwnDis := readers.Value(o.Disabled, o.DisabledFunc)
	readReduce := readers.Value(o.ReduceMotion, o.ReduceMotionFunc)

	ownDisabled := ui.NewMemo(readOwnDis)
	reduced := combineReduce(readReduce)
	surfaceMemo := ui.NewMemo(readSurface)
	toneMemo := ui.NewMemo(func() Tone {
		t := readTone()
		if t > ToneDanger {
			return ToneNeutral
		}
		return t
	})

	root := ui.Column().
		Role(ui.RoleGroup).
		DimDisabled(false).
		Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(10))

	if o.Title != "" || o.TitleFunc != nil {
		root.Label(readTitle)
	}

	probe := paintutil.ObserveHost(root)
	tokens := probe.Tokens()
	hostDisabled := ui.NewMemo(func() bool {
		return ownDisabled.Get() || probe.Get()
	})
	root.AccessDisabled(hostDisabled)

	showResetMemo := ui.NewMemo(func() bool {
		return o.OnReset != nil && readModCount() > 0
	})
	hasHeaderMemo := ui.NewMemo(func() bool {
		return readTitle() != "" || readDesc() != "" || o.Actions != nil || o.OnReset != nil
	})
	hasHeaderTopMemo := ui.NewMemo(func() bool {
		return readTitle() != "" || o.Actions != nil || o.OnReset != nil
	})
	hasTitleMemo := ui.NewMemo(func() bool {
		return readTitle() != ""
	})
	hasDescMemo := ui.NewMemo(func() bool {
		return readDesc() != ""
	})
	hasTrailingMemo := ui.NewMemo(func() bool {
		return showResetMemo.Get() || o.Actions != nil
	})

	return root.Children(func() {
		ui.Show(hasHeaderMemo, func() {
			ui.Column().
				Disabled(ownDisabled).
				DimDisabled(false).
				Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4)).
				Children(func() {
					ui.Show(hasHeaderTopMemo, func() {
						// MinHeight(22) aligns the section title and trailing reset
						// micro-action on the same baseline with zero vertical jump
						// when ModifiedCount toggles between 0 and > 0.
						ui.Row().Style(
							s.Width(s.Fill),
							s.MinWidth(0),
							s.MinHeight(22),
							s.Gap(10),
							s.Align(s.Center),
							s.Justify(s.SpaceBetween),
						).Children(func() {
							ui.Show(hasTitleMemo, func() {
								ui.Text(readTitle).Style(
									s.Grow(1),
									s.MinWidth(0),
									s.FontWeight(600),
									s.LineHeight(theme.LineHeightHeading),
									s.Dynamic(func() s.Attr {
										tok := tokens.Get()
										t := toneMemo.Get()
										ink := tok.Text.Primary
										if t != ToneNeutral {
											ink = statusTone(tok, t).Text
										}
										return s.Of(
											s.FontSize(tok.Typography.Subheading-1),
											s.TextColor(ink),
											s.Disabled(s.TextColor(tok.Disabled.Text)),
										)
									}),
								)
							}, func() {
								ui.Box().Style(s.Grow(1))
							})

							ui.Show(hasTrailingMemo, func() {
								ui.Row().
									Disabled(ownDisabled).
									Style(s.NoShrink(true), s.Gap(6), s.Align(s.Center)).
									Children(func() {
										if o.Actions != nil {
											o.Actions()
										}
										ui.Show(showResetMemo, func() {
											labelFn := func() string {
												if l := readResetLabel(); l != "" {
													return l
												}
												return i18nui.TextFor(i18nui.ResolveLocaleIn(c), "settingsResetCount", map[string]any{
													"count": readModCount(),
												})
											}
											renderSectionReset(probe, tokens, labelFn, ownDisabled, hostDisabled, reduced, o.OnReset)
										})
									})
							})
						})
					})

					ui.Show(hasDescMemo, func() {
						ui.Text(readDesc).Style(
							s.LineHeight(1.48),
							s.Dynamic(func() s.Attr {
								tok := tokens.Get()
								return s.Of(
									s.FontSize(tok.Typography.Caption+0.5),
									s.TextColor(tok.Text.Tertiary),
									s.Disabled(s.TextColor(tok.Disabled.Text)),
								)
							}),
						)
					})
				})
		})

		scope := &Scope{
			surface:  surfaceMemo.Get,
			disabled: ownDisabled.Get,
		}
		container := ui.Column().
			Disabled(ownDisabled).
			DimDisabled(false).
			Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.Gap(0),
				s.Dynamic(func() s.Attr {
					tok := tokens.Get()
					surf := surfaceMemo.Get()
					t := toneMemo.Get()
					tone := statusTone(tok, t)
					if surf == SurfaceGrouped {
						attrs := []s.Attr{
							tok.PanelStyle(),
							s.Overflow(s.Clip),
						}
						if t != ToneNeutral {
							attrs = append(attrs,
								s.Background(theme.Composite(tone.Surface, tok.Surface.Base)),
								s.BorderWidth(theme.BorderWidthBase),
								s.BorderColor(tone.Border),
							)
						}
						if tok.Mode == theme.AppearanceLight {
							attrs = append(attrs, tok.Shadow.Subtle.Attr())
						}
						return s.Of(attrs...)
					}
					edge := tok.Border.Hairline
					if tok.HighContrast {
						edge = tok.Border.Subtle
					}
					if t != ToneNeutral {
						edge = tone.Border
					}
					return s.Of(
						s.Background(s.Color{}),
						s.Radius(0),
						s.Overflow(s.Visible),
						s.BorderWidth(1, 0, 0, 0),
						s.BorderColor(edge),
					)
				}),
			)
		container.Children(func() {
			if body != nil {
				body(scope)
			}
		})
	})
}

func (sc *Scope) wrapItem(render func()) ui.Element {
	if sc == nil {
		return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(render)
	}
	showDivider := sc.count > 0
	sc.count++
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		if showDivider {
			divider.Divider(divider.Options{Hairline: true, Decorative: true})
		}
		render()
	})
}

func (sc *Scope) resolve(optDis bool, optDisFn func() bool) (surface func() SectionSurface, nested bool, disabled func() bool) {
	readLocal := readers.Value(optDis, optDisFn)
	if sc == nil {
		return func() SectionSurface { return SurfaceGrouped }, false, readLocal
	}
	surf := sc.surface
	if surf == nil {
		surf = func() SectionSurface { return SurfaceGrouped }
	}
	scDis := sc.disabled
	if scDis == nil {
		return surf, sc.nested, readLocal
	}
	comb := ui.NewMemo(func() bool {
		return readLocal() || scDis()
	})
	return surf, sc.nested, comb.Get
}

// Row adds a standard label-and-control setting row inside the section.
func (sc *Scope) Row(o RowOptions, control func()) ui.Element {
	surface, nested, disabled := sc.resolve(o.Disabled, o.DisabledFunc)
	o.Disabled = false
	o.DisabledFunc = disabled
	return sc.wrapItem(func() {
		renderRow(surface, nested, o, control)
	})
}

// StackedRow adds a header-over-control setting row inside the section, suited
// for sliders, radio card grids, multi-line fields, or swatch matrices.
func (sc *Scope) StackedRow(o StackedRowOptions, control func()) ui.Element {
	surface, nested, disabled := sc.resolve(o.Disabled, o.DisabledFunc)
	o.Disabled = false
	o.DisabledFunc = disabled
	return sc.wrapItem(func() {
		renderStackedRow(surface, nested, o, control)
	})
}

// DisclosureRow adds a progressive-disclosure row inside the section.
func (sc *Scope) DisclosureRow(expanded *ui.Signal[bool], o DisclosureRowOptions, content func()) ui.Element {
	surface, nested, disabled := sc.resolve(o.Disabled, o.DisabledFunc)
	o.Disabled = false
	o.DisabledFunc = disabled
	return sc.wrapItem(func() {
		renderDisclosureRow(surface, nested, expanded, o, content)
	})
}

// Block adds a custom full-width content slot inside the section.
func (sc *Scope) Block(o BlockOptions, content func()) ui.Element {
	surface, nested, disabled := sc.resolve(o.Disabled, o.DisabledFunc)
	o.Disabled = false
	o.DisabledFunc = disabled
	return sc.wrapItem(func() {
		renderBlock(surface, nested, o, content)
	})
}

func renderSectionReset(
	probe *paintutil.HostProbe,
	tokens ui.Reader[*theme.Tokens],
	labelFn func() string,
	ownDisabled *ui.Memo[bool],
	hostDisabled *ui.Memo[bool],
	reduced *ui.Memo[bool],
	onReset func(),
) {
	btn := button.Button(labelFn, button.Options{
		Style: button.Style{
			Size:             button.Mini,
			Variant:          button.Quiet,
			DisabledFunc:     ownDisabled.Get,
			ReduceMotionFunc: reduced.Get,
		},
		Icon: icons.RotateCcw(),
	}).Tooltip(labelFn).Style(
		s.Height(22),
		s.Padding(0, 7),
		s.Gap(4),
		s.FontFeatures("tnum"),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			if tok.Traits.StrokeElevation {
				return s.Of(
					s.Radius(tok.Radius.Control),
					s.Cursor(s.CursorPointer),
					s.Background(s.Transparent),
					s.BorderColor(s.Transparent),
					s.TextColor(tok.Text.Secondary),
					s.Hover(s.BorderColor(tok.Action.GhostBorderHover), s.TextColor(tok.Action.OnGhost)),
					s.Pressed(s.BorderColor(tok.Action.GhostBorderPressed), s.TextColor(tok.Action.OnGhost)),
					s.Disabled(
						s.Background(s.Transparent),
						s.BorderColor(s.Transparent),
						s.TextColor(tok.Disabled.Text),
						s.Cursor(s.CursorDefault),
					),
				)
			}
			return s.Of(
				s.Radius(tok.Radius.Control),
				s.Cursor(s.CursorPointer),
				s.Background(tok.Status.Info.Surface),
				s.BorderColor(s.Transparent),
				s.TextColor(tok.Status.Info.Text),
				s.Hover(
					s.Background(tok.Selection.SurfaceHover),
					s.BorderColor(tok.Selection.Border),
					s.TextColor(tok.Selection.Text),
				),
				s.Pressed(
					s.Background(tok.Selection.SurfacePressed),
					s.BorderColor(tok.Selection.Border),
					s.TextColor(tok.Selection.Text),
				),
				s.Disabled(
					s.Background(s.Transparent),
					s.BorderColor(s.Transparent),
					s.TextColor(tok.Disabled.Text),
					s.Cursor(s.CursorDefault),
				),
			)
		}),
	)
	guard := mount.GuardPress(btn, probe, nil, hostDisabled.Peek)
	btn.OnClick(func() {
		if !guard.AllowClick() || onReset == nil {
			return
		}
		onReset()
	})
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
