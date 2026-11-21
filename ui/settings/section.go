package settings

import (
	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
	// SurfaceGrouped wraps rows inside a quiet rounded card with 1px inset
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
// created through Scope.
type SectionOptions struct {
	Title         string
	Description   string
	Surface       SectionSurface
	Tone          Tone
	ModifiedCount int
	ResetLabel    string
	OnReset       func()
	Actions       func()
	Disabled      bool
}

// Scope tracks row cadence inside a Section or Nested block so consecutive
// rows receive consistent hairlines and surface padding without manual
// bookkeeping.
type Scope struct {
	surface  SectionSurface
	nested   bool
	disabled bool
	count    int
}

// Nested renders a compact, borderless list of setting rows suited for
// progressive-disclosure bodies (DisclosureRow) or custom Block slots.
// Rows built through the provided *Scope omit outer card chrome and top rules,
// keep trailing controls flush with enclosing section rows, and separate
// consecutive items with quiet horizontal hairlines.
func Nested(c *ui.Context, body func(s *Scope)) ui.Element {
	scope := &Scope{surface: SurfaceFlat, nested: true}
	return ui.Column(c).FillWidth().MinWidth(0).Gap(0).Children(func() {
		if body != nil {
			body(scope)
		}
	})
}

// Section renders a settings group header and its framed or flat body.
// Rows constructed through the provided *Scope automatically inherit the
// section's surface style and disabled state and get consistent inter-row
// dividers.
func Section(c *ui.Context, o SectionOptions, body func(s *Scope)) ui.Element {
	tok := theme.TokensFor(c.Theme())
	if o.Tone > ToneDanger {
		o.Tone = ToneNeutral
	}
	tone := statusTone(&tok, o.Tone)
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(10).Role(ui.RoleGroup)
	if o.Title != "" {
		root.Label(o.Title)
	}
	return root.Children(func() {
		showReset := o.ModifiedCount > 0 && o.OnReset != nil
		// Reserve the header bar whenever OnReset is wired, even without Title,
		// so toggling ModifiedCount from 0 to >0 never shifts content downward.
		hasHeader := o.Title != "" || o.Description != "" || o.Actions != nil || o.OnReset != nil
		if hasHeader {
			ui.Column(c.Key("header")).FillWidth().MinWidth(0).Gap(4).Children(func() {
				// MinHeight(22) aligns the section title and trailing reset
				// micro-action on the same baseline with zero vertical jump
				// when ModifiedCount toggles between 0 and > 0.
				if o.Title != "" || o.Actions != nil || o.OnReset != nil {
					ui.Row(c.Key("header-top")).FillWidth().MinWidth(0).MinHeight(22).Gap(10).
						AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
						if o.Title != "" {
							ink := tok.Text.Primary
							if o.Disabled {
								ink = tok.Disabled.Text
							} else if o.Tone != ToneNeutral {
								ink = tone.Text
							}
							ui.Text(c, o.Title).FontSize(15).FontWeight(600).LineHeight(theme.LineHeightHeading).
								TextColor(ink).Grow(1).MinWidth(0)
						} else {
							ui.Box(c).Grow(1)
						}
						if showReset || o.Actions != nil {
							ui.Row(c.Key("actions")).Shrink(0).Gap(6).AlignItems(ui.Center).
								Disabled(o.Disabled).Children(func() {
								if o.Actions != nil {
									o.Actions()
								}
								if showReset {
									label := o.ResetLabel
									if label == "" {
										label = i18nui.Text(c, "settingsResetCount", map[string]any{"count": o.ModifiedCount})
									}
									renderSectionReset(c.Key("reset-section"), &tok, label, o.Disabled, o.OnReset)
								}
							})
						}
					})
				}
				if o.Description != "" {
					ink := tok.Text.Tertiary
					if o.Disabled {
						ink = tok.Disabled.Text
					}
					ui.Text(c, o.Description).FontSize(12.5).TextColor(ink).LineHeight(1.48)
				}
			})
		}

		scope := &Scope{surface: o.Surface, disabled: o.Disabled}
		container := ui.Column(c.Key("body")).FillWidth().MinWidth(0).Gap(0).
			Disabled(o.Disabled).DimDisabled(false)
		if o.Surface == SurfaceGrouped {
			tok.ApplyPanel(container)
			if o.Tone != ToneNeutral {
				container.Background(theme.Composite(tone.Surface, tok.Surface.Base)).Border(theme.BorderWidthBase, tone.Border)
			}
			container.Radius(theme.RadiusPanel).Clip()
			if tok.Mode == theme.AppearanceLight {
				tok.Shadow.Subtle.Apply(container)
			}
		} else {
			edge := tok.Border.Subtle
			if o.Tone != ToneNeutral {
				edge = tone.Border
			}
			container.BorderWidth(1, 0, 0, 0).BorderColor(edge)
		}
		container.Children(func() {
			if body != nil {
				body(scope)
			}
		})
	})
}

func (s *Scope) wrapItem(c *ui.Context, render func()) ui.Element {
	if s == nil {
		return ui.Column(c).FillWidth().MinWidth(0).Children(render)
	}
	showDivider := s.count > 0
	s.count++
	surface := s.surface
	nested := s.nested
	return ui.Column(c).FillWidth().MinWidth(0).Children(func() {
		if showDivider {
			edge := theme.TokensFor(c.Theme()).Border.Hairline
			rule := ui.Box(c.Key("sep")).FillWidth().Height(1).AccessHidden(true)
			if surface == SurfaceGrouped && !nested {
				// Paint symmetric 18-DIP horizontal insets directly so LTR and RTL
				// both leave equal breathing room on both card edges.
				rule.Draw(func(p *ui.Painter, r ui.Rect) {
					w := max(float32(0), r.W-36)
					if w > 0 {
						p.Fill(ui.Rect{X: r.X + 18, Y: r.Y, W: w, H: r.H}, edge, 0)
					}
				})
			} else {
				rule.Background(edge)
			}
		}
		render()
	})
}

// Row adds a standard label-and-control setting row inside the section.
func (s *Scope) Row(c *ui.Context, o RowOptions, control func()) ui.Element {
	surface := SurfaceGrouped
	nested := false
	if s != nil {
		surface = s.surface
		nested = s.nested
		if s.disabled {
			o.Disabled = true
		}
	}
	return s.wrapItem(c, func() {
		renderRow(c.Key("inner"), surface, nested, o, control)
	})
}

// StackedRow adds a header-over-control setting row inside the section, suited
// for sliders, radio card grids, multi-line fields, or swatch matrices.
func (s *Scope) StackedRow(c *ui.Context, o StackedRowOptions, control func()) ui.Element {
	surface := SurfaceGrouped
	nested := false
	if s != nil {
		surface = s.surface
		nested = s.nested
		if s.disabled {
			o.Disabled = true
		}
	}
	return s.wrapItem(c, func() {
		renderStackedRow(c.Key("inner"), surface, nested, o, control)
	})
}

// DisclosureRow adds a progressive-disclosure row inside the section.
func (s *Scope) DisclosureRow(c *ui.Context, expanded *bool, o DisclosureRowOptions, content func()) ui.Element {
	surface := SurfaceGrouped
	nested := false
	if s != nil {
		surface = s.surface
		nested = s.nested
		if s.disabled {
			o.Disabled = true
		}
	}
	return s.wrapItem(c, func() {
		renderDisclosureRow(c.Key("inner"), surface, nested, expanded, o, content)
	})
}

// Block adds a custom full-width content slot inside the section.
func (s *Scope) Block(c *ui.Context, o BlockOptions, content func()) ui.Element {
	surface := SurfaceGrouped
	nested := false
	if s != nil {
		surface = s.surface
		nested = s.nested
		if s.disabled {
			o.Disabled = true
		}
	}
	return s.wrapItem(c, func() {
		renderBlock(c.Key("inner"), surface, nested, o, content)
	})
}

func renderSectionReset(c *ui.Context, tok *theme.Tokens, label string, disabled bool, onReset func()) {
	btn := ui.ButtonBase(c).Height(22).Padding(0, 7).Gap(4).Radius(theme.RadiusControl).
		Shrink(0).AlignItems(ui.Center).
		Label(label).Tooltip(label).Disabled(disabled).DimDisabled(false)
	tok.ConfigureFocusRing(btn, false)
	if !disabled {
		btn.Cursor(ui.CursorPointer)
	}
	bg, edge, ink := ui.Transparent, ui.Transparent, tok.Status.Info.Text
	switch {
	case disabled:
		ink = tok.Disabled.Text
	case tok.Mode == theme.AppearanceBlack:
		ink = tok.Text.Secondary
		if btn.Pressed() {
			edge = tok.Action.GhostBorderPressed
			ink = tok.Action.OnGhost
		} else if btn.Hovered() {
			edge = tok.Action.GhostBorderHover
			ink = tok.Action.OnGhost
		}
	case btn.Pressed():
		bg, edge, ink = tok.Selection.SurfacePressed, tok.Selection.Border, tok.Selection.Text
	case btn.Hovered():
		bg, edge, ink = tok.Selection.SurfaceHover, tok.Selection.Border, tok.Selection.Text
	default:
		bg = tok.Status.Info.Surface
	}
	btn.Background(bg)
	if edge.A != 0 {
		btn.DrawOver(func(pt *ui.Painter, r ui.Rect) {
			pt.Stroke(r, edge, theme.RadiusControl, theme.BorderWidthBase)
		})
	}
	btn.OnClick(onReset).Children(func() {
		ui.Icon(c, icons.RotateCcw()).Size(11.5, 11.5).Shrink(0).TextColor(ink).AccessHidden(true)
		ui.Text(c, label).FontSize(12).FontWeight(500).FontFeatures("tnum").TextColor(ink).SingleLine()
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
