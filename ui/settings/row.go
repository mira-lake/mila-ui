package settings

import (
	"math"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// RowOptions configures a standard horizontal setting row (label and
// description on the leading side, interactive control on the trailing side).
// Badge and BadgeTone attach concise provenance or status metadata beside Title.
// Notice and NoticeTone display a quiet inline status, restart reminder, or
// validation message beneath Description. When Modified returns true, a quiet
// borderless inline reset action appears beside Title (or a subtle accent dot
// when OnReset is nil) and brightens on hover. Disable a row by chaining
// .Disabled(...) on the returned element or an enclosing container.
type RowOptions struct {
	// Title supplies the primary setting label on the leading side.
	Title prop.Text
	// Description optionally supplies supporting copy beneath Title.
	Description prop.Text
	// Leading optionally renders an icon or custom leading visual beside the text column.
	Leading func()
	// Badge optionally displays concise provenance or status text beside Title.
	Badge prop.Text
	// BadgeTone optionally selects the semantic Tone applied to Badge.
	BadgeTone func() Tone
	// Notice optionally displays an inline status, reminder, or validation message beneath Description.
	Notice prop.Text
	// NoticeTone optionally selects the semantic Tone applied to Notice.
	NoticeTone func() Tone
	// Modified reports whether this setting differs from its default, showing a reset action or accent dot.
	Modified prop.Bool
	// ResetLabel overrides the localized label for the inline reset button.
	ResetLabel prop.Text
	// OnReset handles inline reset activation when Modified is true; nil renders a passive modified dot.
	OnReset func()
	// MinLabelWidth sets the minimum label column width in DIPs; non-positive defaults to 190 (160 inside Nested).
	MinLabelWidth float32
}

// StackedRowOptions configures a vertically stacked setting row with title,
// optional badge, optional inline reset, and optional tabular value readout
// above a full-width control slot (for sliders, card selectors, swatch rows,
// or text areas). Notice and NoticeTone render inline validation or status
// feedback directly beneath the control slot. Disable a row by chaining
// .Disabled(...) on the returned element or an enclosing container.
type StackedRowOptions struct {
	// Title supplies the primary setting label in the stacked row header.
	Title prop.Text
	// Description optionally supplies supporting copy beneath Title.
	Description prop.Text
	// Leading optionally renders an icon or custom leading visual beside the header text.
	Leading func()
	// Badge optionally displays concise provenance or status text beside Title.
	Badge prop.Text
	// BadgeTone optionally selects the semantic Tone applied to Badge.
	BadgeTone func() Tone
	// Value optionally displays a tabular numeric or state readout on the trailing side of the header.
	Value prop.Text
	// HeaderTrailing optionally renders extra trailing controls in the stacked row header.
	HeaderTrailing func()
	// Notice optionally displays inline status or validation feedback beneath the control slot.
	Notice prop.Text
	// NoticeTone optionally selects the semantic Tone applied to Notice.
	NoticeTone func() Tone
	// Modified reports whether this setting differs from its default, showing a reset action or accent dot.
	Modified prop.Bool
	// ResetLabel overrides the localized label for the inline reset button.
	ResetLabel prop.Text
	// OnReset handles inline reset activation when Modified is true; nil renders a passive modified dot.
	OnReset func()
}

// DisclosureRowOptions configures a collapsible progressive-disclosure setting
// row. Folded content stays inert and inaccessible until expanded. When
// expanded is nil, DisclosureRow retains its toggle state in component-local
// state. Disable a row by chaining .Disabled(...) on the returned element or
// an enclosing container.
type DisclosureRowOptions struct {
	// Title supplies the primary disclosure row heading.
	Title prop.Text
	// Description optionally supplies supporting copy beneath Title.
	Description prop.Text
	// Leading optionally renders an icon or custom leading visual beside the header text.
	Leading func()
	// Summary optionally displays a concise summary of collapsed settings on the trailing side.
	Summary prop.Text
	// Modified reports whether any nested setting differs from its default.
	Modified prop.Bool
	// ResetLabel overrides the localized label for the disclosure row reset button.
	ResetLabel prop.Text
	// OnReset handles reset activation for the disclosure group when Modified is true.
	OnReset func()
}

// BlockOptions configures a custom full-width content slot inside a Section.
// Set Flush to omit default row padding for edge-to-edge nested lists or tables.
type BlockOptions struct {
	// Flush omits default horizontal and vertical row padding for edge-to-edge custom content.
	Flush bool
}

// Row renders a standalone horizontal setting row using grouped padding.
func Row(o RowOptions, control func()) ui.Element {
	return renderRow(SurfaceGrouped, false, nil, o, control)
}

// StackedRow renders a standalone header-over-control setting row.
func StackedRow(o StackedRowOptions, control func()) ui.Element {
	return renderStackedRow(SurfaceGrouped, false, nil, o, control)
}

// DisclosureRow renders a standalone collapsible setting row.
func DisclosureRow(expanded *ui.Signal[bool], o DisclosureRowOptions, content func()) ui.Element {
	return renderDisclosureRow(SurfaceGrouped, false, nil, expanded, o, content)
}

// Block renders a standalone full-width custom settings block.
func Block(o BlockOptions, content func()) ui.Element {
	return renderBlock(SurfaceGrouped, false, o, content)
}

func rowPadding(surface SectionSurface, nested bool) (v, start, end float32) {
	if nested {
		// Compact cadence inside progressive-disclosure bodies: aligns trailing
		// controls flush with parent section rows while keeping the indent rail clean.
		return 9, 0, 0
	}
	if surface == SurfaceFlat {
		// Leave a clean 12-DIP leading track for the modified accent bar while
		// aligning trailing controls flush with section reset and page actions.
		return 14, 12, 0
	}
	return 14, 18, 18
}

func groupedRowHover(tok *theme.Tokens, disabled bool, tone Tone) s.Attr {
	if disabled {
		return s.Attr{}
	}
	hover := tok.Surface.Hover
	if tone != ToneNeutral {
		hover = statusTone(tok, tone).SurfaceHover
	}
	return s.Of(s.Hover(s.Background(hover)), s.Disabled(s.Background(s.Color{})))
}

func rowSurfaceStyle(surface SectionSurface, nested bool, tone func() Tone, tokens ui.Reader[*theme.Tokens], hostDisabled *settingsDisabled) s.Attr {
	v, start, end := rowPadding(surface, nested)
	base := s.Of(s.PaddingY(v), s.PaddingStart(start), s.PaddingEnd(end), s.Background(s.Color{}))
	if surface != SurfaceGrouped || nested {
		return base
	}
	return s.Of(base, s.Dynamic(func() s.Attr {
		return groupedRowHover(tokens.Get(), hostDisabled.Get(), readTone(tone))
	}))
}

func attachModifiedGutter(
	el ui.Element,
	tokens ui.Reader[*theme.Tokens],
	dirMemo ui.Reader[ui.Direction],
	surface SectionSurface,
	modified prop.Bool,
) {
	if modified == nil {
		return
	}
	gutter, ok := paintutil.PassiveCanvas(el, paintutil.OverlayStyle)
	if !ok {
		return
	}
	var gutterMod, gutterRTL bool
	readers.WatchInt(func() int {
		v := 0
		if modified() {
			v |= 1
		}
		if dirMemo.Get() == ui.RightToLeft {
			v |= 2
		}
		return v
	}, func(next, _ int) {
		gutterMod = next&1 != 0
		gutterRTL = next&2 != 0
		if gutter.Valid() {
			gutter.Repaint()
		}
	})
	ui.OnCleanup(func() {
		gutter = ui.Element{}
	})

	pv, _, _ := rowPadding(surface, false)
	gutter.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !gutterMod || r.W <= 0 || r.H <= 0 {
			return
		}
		tok := paintutil.PainterTokens(p.Theme(), tokens.Peek())
		ink := tok.Selection.Mark
		if p.Disabled() {
			ink = tok.Disabled.Icon
		}
		var y, h float32
		if r.H > 76 {
			// On tall stacked rows (sliders, radio card grids), anchor a calm
			// header-height capsule beside title+description instead of a tall pole.
			y = r.Y + pv
			h = min(float32(38), max(float32(0), r.H-pv*2))
		} else {
			insetY := min(pv, r.H*0.24)
			y = r.Y + insetY
			h = max(float32(0), r.H-insetY*2)
		}
		if h <= 0 {
			return
		}
		const barW float32 = 2.5
		var x float32
		if gutterRTL {
			x = r.X + r.W - 1.5 - barW
			if surface == SurfaceFlat {
				x = r.X + r.W - barW
			}
		} else {
			x = r.X + 1.5
			if surface == SurfaceFlat {
				x = r.X
			}
		}
		p.Fill(ui.Rect{X: x, Y: y, W: barW, H: h}, paintutil.Color(p.Theme(), ink), 1.25)
	})
}

func renderRow(surface SectionSurface, nested bool, tone func() Tone, o RowOptions, control func()) ui.Element {
	c := ui.Current()
	cWeak := weak.Make(c)

	labelW := o.MinLabelWidth
	if !(labelW > 0 && labelW <= math.MaxFloat32) {
		if nested {
			labelW = 160
		} else {
			labelW = 190
		}
	}

	root := ui.Row().
		DimDisabled(false).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Wrap(true),
			s.Gap(16),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
		)
	tokens := paintutil.ObserveTheme(root)
	hostDisabled := observeHostDisabled(root)
	if surface == SurfaceGrouped && !nested {
		root.Group()
	}
	root.Style(rowSurfaceStyle(surface, nested, tone, tokens, hostDisabled))

	if !nested {
		attachModifiedGutter(root, tokens, mount.WatchDirection(c, root), surface, o.Modified)
	}

	if o.Notice != nil {
		// Native Tab scrolling reveals only the control. Keep the warning
		// visible too, without moving a button under a pointer press.
		var pointerDown bool
		mount.ObserveInput(root, func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputPointerDown:
				pointerDown = true
			case ui.InputPointerUp, ui.InputKeyDown:
				pointerDown = false
			}
		})
		ui.Watch(root.FocusWithin, func(in, was bool) {
			if in && !was && !pointerDown && prop.ReadText(o.Notice) != "" {
				root.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		})
	}

	var handoff *mount.HandoffOnRemoval
	var rowActive func() bool
	if o.Modified != nil && o.OnReset != nil {
		rowActive = rowActivity(root, hostDisabled)
		handoff = &mount.HandoffOnRemoval{PreventScroll: true}
	}

	return root.Children(func() {
		// Use the preferred label width to decide where the row wraps, then let
		// the label fill whatever actually fits, including widths below that basis.
		ui.Row().Style(
			s.Basis(s.Px(labelW)),
			s.Grow(1),
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.Gap(12),
			s.Align(s.Center),
		).Children(func() {
			if o.Leading != nil {
				ui.Row().
					AccessHidden(true).
					Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
					Children(o.Leading)
			}
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				renderTitleLine(titleLineConfig{
					cWeak:        cWeak,
					tokens:       tokens,
					hostDisabled: hostDisabled,
					title:        o.Title,
					badge:        o.Badge,
					badgeTone:    o.BadgeTone,
					modified:     o.Modified,
					resetLabel:   o.ResetLabel,
					onReset:      o.OnReset,
					handoff:      handoff,
					rowActive:    rowActive,
					nested:       nested,
				})
				renderRowDescription(tokens, hostDisabled, o.Description, nested)
				renderRowNotice(tokens, hostDisabled, o.Notice, o.NoticeTone)
			})
		})
		if control != nil {
			controls := ui.Row()
			if handoff != nil {
				handoff.Target = resetFocusTarget(controls)
			}
			controls.Style(
				s.NoShrink(true),
				s.MinWidth(0),
				s.MaxWidth(s.Percent(100)),
				s.Wrap(true),
				s.Align(s.Center),
				s.Gap(8),
			).Children(control)
		}
	})
}

// Use the control slot as the Tab origin after reset. Making the entire
// row focusable would turn its label into a separate press target.
func resetFocusTarget(slot ui.Element) ui.Element {
	return slot.TabStop(false).HitTest(paintutil.NoHit)
}

func renderRowDescription(tokens ui.Reader[*theme.Tokens], hostDisabled *settingsDisabled, desc prop.Text, nested bool) {
	mount.OptionalText(desc,
		s.LineHeight(1.45),
		s.FontSize(func() float32 {
			tok := tokens.Get()
			if nested {
				return max(tok.Typography.Micro, tok.Typography.Caption-0.5)
			}
			return tok.Typography.Caption
		}),
		s.TextColor(func() s.Color {
			tok := tokens.Get()
			if hostDisabled.Get() {
				return tok.Disabled.Text
			}
			return tok.Text.Tertiary
		}),
	)
}

func renderStackedRow(surface SectionSurface, nested bool, tone func() Tone, o StackedRowOptions, control func()) ui.Element {
	return renderStackedRowWithControl(surface, nested, tone, o, nil, func(ui.Reader[*theme.Tokens], *settingsDisabled) {
		if control != nil {
			control()
		}
	})
}

func renderStackedRowWithControl(
	surface SectionSurface,
	nested bool,
	tone func() Tone,
	o StackedRowOptions,
	handoff *mount.HandoffOnRemoval,
	control func(tokens ui.Reader[*theme.Tokens], disabled *settingsDisabled),
) ui.Element {
	c := ui.Current()
	cWeak := weak.Make(c)

	root := ui.Column().
		DimDisabled(false).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(10),
		)
	tokens := paintutil.ObserveTheme(root)
	hostDisabled := observeHostDisabled(root)
	if surface == SurfaceGrouped && !nested {
		root.Group()
	}
	root.Style(rowSurfaceStyle(surface, nested, tone, tokens, hostDisabled))

	if !nested {
		attachModifiedGutter(root, tokens, mount.WatchDirection(c, root), surface, o.Modified)
	}

	var rowActive func() bool
	var fallback mount.HandoffOnRemoval
	if o.Modified != nil && o.OnReset != nil {
		rowActive = rowActivity(root, hostDisabled)
		if handoff == nil {
			fallback.PreventScroll = true
			handoff = &fallback
		}
	}

	var hasValue *ui.Memo[bool]
	if o.Value != nil {
		hasValue = ui.NewMemo(func() bool { return prop.ReadText(o.Value) != "" })
	}
	return root.Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(12),
			s.Align(s.Center),
		).Children(func() {
			if o.Leading != nil {
				ui.Row().
					AccessHidden(true).
					Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).
					Children(o.Leading)
			}
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Row().Style(
					s.Width(s.Fill),
					s.MinWidth(0),
					s.Wrap(true),
					s.Gap(12),
					s.Align(s.Center),
					s.Justify(s.SpaceBetween),
				).Children(func() {
					ui.Box().Style(
						s.Basis(160),
						s.Grow(1),
						s.MinWidth(0),
						s.MaxWidth(s.Percent(100)),
					).Children(func() {
						renderTitleLine(titleLineConfig{
							cWeak:        cWeak,
							tokens:       tokens,
							hostDisabled: hostDisabled,
							title:        o.Title,
							badge:        o.Badge,
							badgeTone:    o.BadgeTone,
							modified:     o.Modified,
							resetLabel:   o.ResetLabel,
							onReset:      o.OnReset,
							handoff:      handoff,
							rowActive:    rowActive,
							nested:       nested,
						})
					})

					if o.Value != nil || o.HeaderTrailing != nil {
						ui.Show(func() bool { return o.HeaderTrailing != nil || hasValue.Get() }, func() {
							ui.Row().
								Style(
									s.NoShrink(true),
									s.MinWidth(0),
									s.MaxWidth(s.Percent(100)),
									s.Wrap(true),
									s.Gap(8),
									s.Align(s.Center),
								).Children(func() {
								if o.Value != nil {
									ui.Show(hasValue, func() {
										renderStackedValuePill(tokens, hostDisabled, o.Value, o.Modified)
									})
								}
								if o.HeaderTrailing != nil {
									o.HeaderTrailing()
								}
							})
						})
					}
				})
				renderRowDescription(tokens, hostDisabled, o.Description, nested)
			})
		})
		if control != nil {
			controls := ui.Column()
			if handoff == &fallback {
				fallback.Target = resetFocusTarget(controls)
			}
			controls.Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8)).
				Children(func() {
					control(tokens, hostDisabled)
				})
		}
		renderRowNotice(tokens, hostDisabled, o.Notice, o.NoticeTone)
	})
}

func renderStackedValuePill(
	tokens ui.Reader[*theme.Tokens],
	hostDisabled *settingsDisabled,
	value prop.Text,
	modified prop.Bool,
) {
	ui.Row().Style(
		s.NoShrink(true),
		s.MinWidth(0),
		s.MaxWidth(s.Percent(100)),
		s.Align(s.Center),
		s.Dynamic(func() s.Attr {
			return themerecipe.StackedValuePillAttr(tokens.Get(), prop.ReadBool(modified), hostDisabled.Get())
		}),
	).Children(func() {
		mount.Text(value,
			s.MinWidth(0),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.FontWeight(600),
			s.FontFeatures("tnum"),
			paintutil.CaptionSize(tokens),
			s.TextColor(func() s.Color {
				tok := tokens.Get()
				if hostDisabled.Get() {
					return tok.Disabled.Text
				}
				if prop.ReadBool(modified) {
					return tok.Selection.Text
				}
				return tok.Text.Secondary
			}),
		)
	})
}

func renderBlock(surface SectionSurface, nested bool, o BlockOptions, content func()) ui.Element {
	pad := s.Padding(0)
	if !o.Flush {
		pv, phStart, phEnd := rowPadding(surface, nested)
		pad = s.Of(s.PaddingY(pv), s.PaddingStart(phStart), s.PaddingEnd(phEnd))
	}
	return ui.Column().
		DimDisabled(false).
		Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(8),
			pad,
		).Children(func() {
		if content != nil {
			content()
		}
	})
}

func rowTitleSize(tok *theme.Tokens, nested bool) float32 {
	if nested {
		return tok.Typography.Label
	}
	return tok.Typography.Label + 0.5
}

type titleLineConfig struct {
	cWeak            weak.Pointer[ui.Context]
	tokens           ui.Reader[*theme.Tokens]
	hostDisabled     *settingsDisabled
	title            prop.Text
	badge            prop.Text
	badgeTone        func() Tone
	modified         prop.Bool
	resetLabel       prop.Text
	onReset          func()
	rowActive        func() bool
	reserveResetOnly bool
	handoff          *mount.HandoffOnRemoval
	nested           bool
}

func renderTitleLine(cfg titleLineConfig) {
	// Single-line title row with locked MinHeight(20) ensures toggling Modified
	// or narrow container widths never wrap Reset onto a new line or shift row height.
	ui.Row().Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(20),
		s.Gap(6),
		s.Align(s.Center),
	).Children(func() {
		if cfg.title != nil {
			hasTitle := ui.NewMemo(func() bool { return cfg.title() != "" })
			ui.Show(hasTitle, func() {
				el := ui.Text(cfg.title).Style(
					s.MinWidth(0),
					s.SingleLine(true),
					s.Ellipsis("…"),
					s.FontWeight(500),
					s.FontSize(func() float32 { return rowTitleSize(cfg.tokens.Get(), cfg.nested) }),
					s.TextColor(func() s.Color {
						tok := cfg.tokens.Get()
						if cfg.hostDisabled.Get() {
							return tok.Disabled.Text
						}
						return tok.Text.Primary
					}),
				)
				if !cfg.reserveResetOnly {
					mount.BindTooltip(el, cfg.title)
				}
			})
		}
		if cfg.badge != nil {
			hasBadge := ui.NewMemo(func() bool { return cfg.badge() != "" })
			ui.Show(hasBadge, func() {
				renderBadge(cfg.tokens, cfg.hostDisabled, cfg.badge, cfg.badgeTone)
			})
		}
		if cfg.modified != nil {
			ui.Show(cfg.modified, func() {
				if cfg.reserveResetOnly {
					renderInlineResetSpacer(cfg.cWeak, cfg.tokens, cfg.onReset)
				} else {
					renderInlineReset(cfg.cWeak, cfg.tokens, cfg.hostDisabled, cfg.title, cfg.resetLabel, cfg.onReset, cfg.rowActive, cfg.handoff)
				}
			})
		}
	})
}

func renderBadge(tokens ui.Reader[*theme.Tokens], hostDisabled *settingsDisabled, badge prop.Text, badgeTone func() Tone) {
	ui.Row().Style(
		s.NoShrink(true),
		s.MaxWidth(104),
		s.Padding(1, 6),
		s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			if hostDisabled.Get() {
				return s.Of(tok.DisabledStyle(), s.Radius(tok.Radius.Small))
			}
			colors := statusTone(tok, readTone(badgeTone))
			return tok.ToneSurfaceStyle(colors, false)
		}),
	).Children(func() {
		mount.Text(badge,
			s.MinWidth(0),
			s.SingleLine(true),
			s.Ellipsis("…"),
			s.FontWeight(500),
			paintutil.MicroSize(tokens),
			s.TextColor(func() s.Color {
				tok := tokens.Get()
				if hostDisabled.Get() {
					return tok.Disabled.Text
				}
				return statusTone(tok, readTone(badgeTone)).Text
			}),
		)
	})
}

func renderRowNotice(tokens ui.Reader[*theme.Tokens], hostDisabled *settingsDisabled, notice prop.Text, noticeTone func() Tone) {
	if notice == nil {
		return
	}
	hasNotice := ui.NewMemo(func() bool { return notice() != "" })
	icon := func() *ui.SVG {
		switch readTone(noticeTone) {
		case ToneDanger:
			return icons.CircleAlert()
		case ToneWarning:
			return icons.TriangleAlert()
		default:
			return icons.Info()
		}
	}
	ui.Show(hasNotice, func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(5),
			s.Padding(2, 0, 0),
			s.Align(s.Start),
		).Children(func() {
			ui.Icon(icon).AccessHidden(true).Style(
				s.Width(12),
				s.Height(12),
				s.Margin(2.5, 0, 0, 0),
				s.NoShrink(true),
				s.TextColor(func() s.Color {
					tok := tokens.Get()
					if hostDisabled.Get() {
						return tok.Disabled.Icon
					}
					return statusTone(tok, readTone(noticeTone)).Mark
				}),
			)
			ui.Text(notice).Style(
				s.Grow(1),
				s.MinWidth(0),
				s.FontWeight(500),
				s.LineHeight(1.45),
				s.FontSize(func() float32 { return tokens.Get().Typography.Caption - 0.5 }),
				s.TextColor(func() s.Color {
					tok := tokens.Get()
					if hostDisabled.Get() {
						return tok.Disabled.Text
					}
					return statusTone(tok, readTone(noticeTone)).Text
				}),
			)
		})
	})
}

func renderOverlayResetLine(
	cWeak weak.Pointer[ui.Context],
	tokens ui.Reader[*theme.Tokens],
	hostDisabled *settingsDisabled,
	title prop.Text,
	resetLabel prop.Text,
	onReset func(),
	rowActive func() bool,
	nested bool,
	handoff *mount.HandoffOnRemoval,
) {
	ui.Row().PassThrough(true).Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(20),
		s.Gap(6),
		s.Align(s.Center),
	).Children(func() {
		if title != nil {
			hasTitle := ui.NewMemo(func() bool { return title() != "" })
			ui.Show(hasTitle, func() {
				ui.Text(title).
					AccessHidden(true).
					PassThrough(true).
					IgnoreInput(true).
					Style(
						s.MinWidth(0),
						s.SingleLine(true),
						s.Ellipsis("…"),
						s.FontWeight(500),
						s.Opacity(0),
						s.FontSize(func() float32 { return rowTitleSize(tokens.Get(), nested) }),
					)
			})
		}
		renderInlineReset(cWeak, tokens, hostDisabled, title, resetLabel, onReset, rowActive, handoff)
	})
}

func renderInlineResetSpacer(cWeak weak.Pointer[ui.Context], tokens ui.Reader[*theme.Tokens], onReset func()) {
	if onReset == nil {
		ui.Box().AccessHidden(true).Style(s.Width(6), s.Height(6), s.NoShrink(true), s.Opacity(0))
		return
	}
	shortText := settingsText(cWeak, "settingsResetShort")
	iconSize := button.Mini.IconSize()
	ui.Row().AccessHidden(true).Style(
		s.MinHeight(20),
		s.Padding(0, 6),
		s.Gap(3.5),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Opacity(0),
	).Children(func() {
		ui.Box().Style(s.Width(iconSize), s.Height(iconSize), s.NoShrink(true))
		ui.Text(shortText).Style(
			s.SingleLine(true),
			s.FontWeight(500),
			s.FontSize(func() float32 { return tokens.Get().Typography.Caption - 0.5 }),
		)
	})
}

func renderInlineReset(
	cWeak weak.Pointer[ui.Context],
	tokens ui.Reader[*theme.Tokens],
	hostDisabled *settingsDisabled,
	title prop.Text,
	resetLabel prop.Text,
	onReset func(),
	rowActive func() bool,
	handoff *mount.HandoffOnRemoval,
) {
	if onReset == nil {
		renderModifiedDot(cWeak, tokens, hostDisabled, title)
		return
	}
	btn := renderInlineResetButton(cWeak, tokens, title, resetLabel, onReset, rowActive)
	if handoff != nil {
		handoff.Watch(btn)
	}
}

func renderModifiedDot(
	cWeak weak.Pointer[ui.Context],
	tokens ui.Reader[*theme.Tokens],
	hostDisabled *settingsDisabled,
	title prop.Text,
) {
	tipFn := settingsText(cWeak, "settingsModified")
	ariaFn := func() string {
		modText := tipFn()
		if t := prop.ReadText(title); t != "" {
			return t + " · " + modText
		}
		return ""
	}
	ui.Box().Tooltip(tipFn).Label(ariaFn).Style(
		s.Width(6),
		s.Height(6),
		s.Radius(theme.RadiusPill),
		s.NoShrink(true),
		s.Background(func() s.Color {
			tok := tokens.Get()
			if hostDisabled.Get() {
				return tok.Disabled.Icon
			}
			return tok.Selection.Mark
		}),
	)
}

func renderInlineResetButton(
	cWeak weak.Pointer[ui.Context],
	tokens ui.Reader[*theme.Tokens],
	title prop.Text,
	resetLabel prop.Text,
	onReset func(),
	rowActive func() bool,
) ui.Element {
	tipFn := func() string {
		if l := prop.ReadText(resetLabel); l != "" {
			return l
		}
		return i18nui.TextFor(i18nui.ResolveLocaleIn(cWeak.Value()), "settingsReset", nil)
	}
	shortTextFn := settingsText(cWeak, "settingsResetShort")
	ariaLabelFn := func() string {
		tip := tipFn()
		if t := prop.ReadText(title); t != "" {
			return t + " · " + tip
		}
		return tip
	}

	btn := button.Button(shortTextFn, button.Options{
		Style: button.Style{
			Size:    button.Mini,
			Variant: button.Quiet,
		},
		Icon: icons.RotateCcw,
	}).Label(ariaLabelFn).Tooltip(tipFn).Style(
		s.Padding(0, 6),
		s.Gap(3.5),
		s.FontSize(func() float32 { return tokens.Get().Typography.Caption - 0.5 }),
		s.Dynamic(func() s.Attr {
			return resetActionStyle(tokens.Get(), rowActive(), false)
		}),
	)

	blocked := mount.GuardSelfRelease(btn)
	btn.OnClick(func() {
		if blocked() {
			return
		}
		onReset()
	})
	return btn
}
