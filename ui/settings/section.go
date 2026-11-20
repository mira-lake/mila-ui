package settings

import (
	"time"

	"github.com/egoist/mygo/ui"
	i18nui "github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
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
// Title and Description are caller-localized. When ModifiedCount > 0 and
// OnReset is non-nil, a quiet group-level reset action appears in the section
// header. Actions renders optional custom header controls beside reset.
// Disabled propagates muted presentation to rows created through Scope.
type SectionOptions struct {
	Title         string
	Description   string
	Surface       SectionSurface
	ModifiedCount int
	ResetLabel    string
	OnReset       func()
	Actions       func()
	Disabled      bool
}

// Scope tracks row cadence inside a Section so consecutive rows receive
// consistent hairlines and surface padding without manual bookkeeping.
type Scope struct {
	surface  SectionSurface
	disabled bool
	count    int
}

// Section renders a settings group header and its framed or flat body.
// Rows constructed through the provided *Scope automatically inherit the
// section's surface style, disabled state, and inter-row dividers.
func Section(c *ui.Context, o SectionOptions, body func(s *Scope)) ui.Element {
	t := c.Theme()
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
			ui.Column(c.Key("header")).FillWidth().MinWidth(0).Padding(0, 4).Gap(3).Children(func() {
				// MinHeight(22) aligns the section title and trailing reset
				// micro-action on the same baseline with zero vertical jump
				// when ModifiedCount toggles between 0 and > 0.
				if o.Title != "" || o.Actions != nil || o.OnReset != nil {
					ui.Row(c.Key("header-top")).FillWidth().MinWidth(0).MinHeight(22).Gap(10).
						AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
						if o.Title != "" {
							ink := t.Text
							if o.Disabled {
								ink = t.TextMuted
							}
							ui.Text(c, o.Title).FontSize(13.5).FontWeight(600).TextColor(ink).Grow(1).MinWidth(0)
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
					ui.Text(c, o.Description).FontSize(theme.FontCaption).TextColor(t.TextMuted).LineHeight(1.45)
				}
			})
		}

		scope := &Scope{surface: o.Surface, disabled: o.Disabled}
		container := ui.Column(c.Key("body")).FillWidth().MinWidth(0).Gap(0)
		if o.Surface == SurfaceGrouped {
			fill, edge := groupedSurfaceColors(t)
			container.Radius(10).Clip().Background(fill).Border(1, edge)
			if !t.Dark {
				container.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, .03))
			}
		} else {
			container.BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.42))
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
	return ui.Column(c).FillWidth().MinWidth(0).Children(func() {
		if showDivider {
			t := c.Theme()
			edge := t.Border.Alpha(.38)
			if !t.Dark {
				edge = t.Border.Alpha(.44)
			}
			rule := ui.Box(c.Key("sep")).FillWidth().Height(1).AccessHidden(true)
			if surface == SurfaceGrouped {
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
	if s != nil {
		surface = s.surface
		if s.disabled {
			o.Disabled = true
		}
	}
	return s.wrapItem(c, func() {
		renderRow(c.Key("inner"), surface, o, control)
	})
}

// StackedRow adds a header-over-control setting row inside the section, suited
// for sliders, radio card grids, multi-line fields, or swatch matrices.
func (s *Scope) StackedRow(c *ui.Context, o StackedRowOptions, control func()) ui.Element {
	surface := SurfaceGrouped
	if s != nil {
		surface = s.surface
		if s.disabled {
			o.Disabled = true
		}
	}
	return s.wrapItem(c, func() {
		renderStackedRow(c.Key("inner"), surface, o, control)
	})
}

// DisclosureRow adds a progressive-disclosure row inside the section.
func (s *Scope) DisclosureRow(c *ui.Context, expanded *bool, o DisclosureRowOptions, content func()) ui.Element {
	surface := SurfaceGrouped
	if s != nil {
		surface = s.surface
		if s.disabled {
			o.Disabled = true
		}
	}
	return s.wrapItem(c, func() {
		renderDisclosureRow(c.Key("inner"), surface, expanded, o, content)
	})
}

// Block adds a custom full-width content slot inside the section.
func (s *Scope) Block(c *ui.Context, o BlockOptions, content func()) ui.Element {
	surface := SurfaceGrouped
	if s != nil {
		surface = s.surface
		if s.disabled {
			o.Disabled = true
		}
	}
	return s.wrapItem(c, func() {
		renderBlock(c.Key("inner"), surface, o, content)
	})
}

func renderSectionReset(c *ui.Context, label string, disabled bool, onReset func()) {
	t := c.Theme()
	accent := modifiedAccent(t)
	btn := ui.ButtonBase(c).Height(22).Padding(0, 6).Gap(4).Radius(6).
		Shrink(0).AlignItems(ui.Center).
		Label(label).Tooltip(label).Disabled(disabled)
	if !disabled {
		btn.Cursor(ui.CursorPointer)
	}
	ink := accent.Mix(t.TextMuted, .26)
	if disabled {
		ink = t.TextMuted.Alpha(.42)
	} else if btn.Pressed() {
		btn.Background(accent.Alpha(.20))
		ink = accent
	} else if btn.Hovered() || btn.Focused() {
		btn.Background(accent.Alpha(.12))
		ink = accent
	}
	btn.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: 110 * time.Millisecond}})
	btn.OnClick(onReset).Children(func() {
		ui.Icon(c, icons.RotateCcw()).Size(11.5, 11.5).Shrink(0).TextColor(ink).AccessHidden(true)
		ui.Text(c, label).FontSize(12).FontWeight(500).FontFeatures("tnum").TextColor(ink).SingleLine()
	})
}

func groupedSurfaceColors(t *ui.Theme) (fill, edge ui.Color) {
	if t.Dark {
		return t.Surface.Alpha(.62), t.Border.Alpha(.50)
	}
	return t.Background.Mix(ui.Hex("#ffffff"), .72), t.Border.Alpha(.54)
}
