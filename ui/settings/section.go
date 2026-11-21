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
	tone     Tone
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
// section's surface style, semantic tone, disabled state, and inter-row dividers.
func Section(c *ui.Context, o SectionOptions, body func(s *Scope)) ui.Element {
	t := c.Theme()
	black := theme.ModeOf(t) == theme.AppearanceBlack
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
							ink := sectionTitleInk(t, o.Tone, o.Disabled)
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
									renderSectionReset(c.Key("reset-section"), label, o.Disabled, o.OnReset)
								}
							})
						}
					})
				}
				if o.Description != "" {
					ui.Text(c, o.Description).FontSize(12.5).TextColor(t.TextMuted).LineHeight(1.48)
				}
			})
		}

		scope := &Scope{surface: o.Surface, disabled: o.Disabled, tone: o.Tone}
		container := ui.Column(c.Key("body")).FillWidth().MinWidth(0).Gap(0).
			Disabled(o.Disabled).DimDisabled(false)
		if o.Surface == SurfaceGrouped {
			fill, edge := groupedSurfaceColors(t, o.Tone)
			container.Radius(theme.RadiusPanel).Clip().Background(fill).Border(1, edge)
			if !black {
				if t.Dark {
					container.DrawOver(func(p *ui.Painter, r ui.Rect) {
						if r.W > theme.RadiusPanel*2 {
							p.Fill(ui.Rect{X: r.X + theme.RadiusPanel, Y: r.Y + 1, W: r.W - theme.RadiusPanel*2, H: 1}, ui.RGBA(255, 255, 255, .045), 0)
						}
					})
				} else {
					container.Shadow(0, 1, 2, 0, ui.RGBA(24, 22, 18, .04)).
						Shadow(0, 2, 6, -1, ui.RGBA(24, 22, 18, .025))
				}
			}
		} else {
			container.BorderWidth(1, 0, 0, 0).BorderColor(flatTopEdgeColor(t, o.Tone))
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
	tone := s.tone
	return ui.Column(c).FillWidth().MinWidth(0).Children(func() {
		if showDivider {
			t := c.Theme()
			edge := scopeDividerColor(t, tone, nested)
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

func renderSectionReset(c *ui.Context, label string, disabled bool, onReset func()) {
	t := c.Theme()
	p := theme.PaletteFor(t)
	black := theme.ModeOf(t) == theme.AppearanceBlack
	accent := modifiedAccent(t)
	btn := ui.ButtonBase(c).Height(22).Padding(0, 7).Gap(4).Radius(6).
		Shrink(0).AlignItems(ui.Center).
		Label(label).Tooltip(label).Disabled(disabled)
	if !disabled {
		btn.Cursor(ui.CursorPointer)
	}
	bg, edge, ink := ui.Transparent, ui.Transparent, accent.Mix(t.TextMuted, .14)
	switch {
	case disabled:
		ink = t.TextMuted.Alpha(.42)
	case black:
		// Keep section reset borderless at rest on OLED black so it harmonizes
		// with quiet page actions and reveals a crisp perimeter on hover/focus.
		ink = p.Secondary
		if btn.Pressed() || btn.Focused() {
			edge = t.Focus
			ink = t.Text
		} else if btn.Hovered() {
			edge = t.Border.Alpha(.72)
			ink = t.Text
		}
	case btn.Pressed():
		bg = accent.Alpha(.22)
		edge = accent.Alpha(.34)
		ink = accent
	case btn.Hovered() || btn.Focused():
		bg = accent.Alpha(.15)
		edge = accent.Alpha(.26)
		ink = accent
	default:
		bg = accent.Alpha(.08)
	}
	btn.Background(bg)
	if edge.A != 0 {
		btn.DrawOver(func(pt *ui.Painter, r ui.Rect) {
			pt.Stroke(r, edge, 6, 1)
		})
	}
	btn.OnClick(onReset).Children(func() {
		ui.Icon(c, icons.RotateCcw()).Size(11.5, 11.5).Shrink(0).TextColor(ink).AccessHidden(true)
		ui.Text(c, label).FontSize(12).FontWeight(500).FontFeatures("tnum").TextColor(ink).SingleLine()
	})
}

func sectionTitleInk(t *ui.Theme, tone Tone, disabled bool) ui.Color {
	if disabled {
		return t.TextMuted
	}
	switch tone {
	case ToneDanger:
		return t.Danger
	case ToneWarning:
		return t.Warning
	case ToneAccent:
		if theme.ModeOf(t) == theme.AppearanceBlack {
			return t.Text
		}
		return modifiedAccent(t)
	default:
		return t.Text
	}
}

func groupedSurfaceColors(t *ui.Theme, tone Tone) (fill, edge ui.Color) {
	black := theme.ModeOf(t) == theme.AppearanceBlack
	switch tone {
	case ToneDanger:
		if black {
			return t.Background, t.Danger.Alpha(.68)
		}
		if t.Dark {
			return t.Background.Mix(t.Surface, .86).Mix(t.Danger, .04), t.Danger.Alpha(.42)
		}
		return ui.Hex("#ffffff").Mix(t.Background, .15).Mix(t.Danger, .03), t.Danger.Alpha(.38)
	case ToneWarning:
		if black {
			return t.Background, t.Warning.Alpha(.64)
		}
		if t.Dark {
			return t.Background.Mix(t.Surface, .86).Mix(t.Warning, .035), t.Warning.Alpha(.40)
		}
		return ui.Hex("#ffffff").Mix(t.Background, .15).Mix(t.Warning, .03), t.Warning.Alpha(.38)
	case ToneAccent:
		accent := modifiedAccent(t)
		if black {
			return t.Background, t.Focus.Alpha(.72)
		}
		if t.Dark {
			return t.Background.Mix(t.Surface, .86).Mix(accent, .035), accent.Alpha(.38)
		}
		return ui.Hex("#ffffff").Mix(t.Background, .15).Mix(accent, .025), accent.Alpha(.34)
	default:
		if black {
			return t.Background, t.Border.Alpha(.62)
		}
		if t.Dark {
			return t.Background.Mix(t.Surface, .86), t.Border.Alpha(.62)
		}
		return ui.Hex("#ffffff").Mix(t.Background, .15), t.Border.Alpha(.62)
	}
}

func flatTopEdgeColor(t *ui.Theme, tone Tone) ui.Color {
	black := theme.ModeOf(t) == theme.AppearanceBlack
	switch tone {
	case ToneDanger:
		if black {
			return t.Danger.Alpha(.58)
		}
		return t.Danger.Alpha(.42)
	case ToneWarning:
		if black {
			return t.Warning.Alpha(.54)
		}
		return t.Warning.Alpha(.40)
	case ToneAccent:
		accent := modifiedAccent(t)
		if black {
			return t.Focus.Alpha(.48)
		}
		return accent.Alpha(.38)
	default:
		if black {
			return t.Border.Alpha(.38)
		}
		return t.Border.Alpha(.48)
	}
}

func scopeDividerColor(t *ui.Theme, tone Tone, nested bool) ui.Color {
	black := theme.ModeOf(t) == theme.AppearanceBlack
	if nested {
		if black {
			return t.Border.Alpha(.32)
		}
		return t.Border.Alpha(.30)
	}
	switch tone {
	case ToneDanger:
		if black {
			return t.Danger.Alpha(.32)
		}
		return t.Danger.Alpha(.24)
	case ToneWarning:
		if black {
			return t.Warning.Alpha(.30)
		}
		return t.Warning.Alpha(.24)
	case ToneAccent:
		accent := modifiedAccent(t)
		if black {
			return t.Focus.Alpha(.28)
		}
		return accent.Alpha(.22)
	default:
		if black {
			return t.Border.Alpha(.38)
		}
		if !t.Dark {
			return t.Border.Alpha(.48)
		}
		return t.Border.Alpha(.42)
	}
}
