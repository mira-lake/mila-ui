package surface

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BannerTone selects the semantic surface, border, and ink tokens for Banner.
type BannerTone uint8

const (
	// BannerNeutral renders a quiet informational surface using neutral tokens.
	BannerNeutral BannerTone = iota
	// BannerInfo renders an informational banner using Status.Info tokens.
	BannerInfo
	// BannerWarning renders a cautionary banner using Status.Warning tokens.
	BannerWarning
	// BannerDanger renders an error or blocking banner using Status.Danger tokens.
	BannerDanger
	// BannerSuccess renders a confirmation banner using Status.Success tokens.
	BannerSuccess
)

// BannerOptions configures an inline semantic callout or status banner.
// Borderless renders a quiet icon-and-caption strip without an outer card frame
// (useful for subtle inline hints below inputs or composers). Wrap allows
// Borderless text to wrap across multiple lines instead of truncating with an
// ellipsis. Flush removes the rounded four-sided border in favor of a square
// edge-to-edge bar with a 1-DIP bottom hairline while keeping the semantic fill,
// padding, and actions. HideIcon omits both the default and custom icon without
// reserving an empty gap, preserving alert/status semantics.
// Actions optionally renders trailing inline buttons or pickers that wrap
// cleanly on narrow widths.
type BannerOptions struct {
	Tone       BannerTone
	Icon       *ui.SVG
	HideIcon   bool
	Title      string
	Message    string
	Borderless bool
	Wrap       bool
	Flush      bool
	Actions    func()
	Role       ui.Role
}

func resolveBannerPalette(tok theme.Tokens, tone BannerTone) (bg, border, iconInk, textInk ui.Color, defaultIcon *ui.SVG) {
	switch tone {
	case BannerInfo:
		t := tok.Status.Info
		return t.Surface, t.Border, t.Text, t.Text, icons.Info()
	case BannerWarning:
		t := tok.Status.Warning
		return t.Surface, t.Border, t.Text, tok.Text.Primary, icons.TriangleAlert()
	case BannerDanger:
		t := tok.Status.Danger
		return t.Surface, t.Border, t.Text, t.Text, icons.AlertCircle()
	case BannerSuccess:
		t := tok.Status.Success
		return t.Surface, t.Border, t.Text, t.Text, icons.CheckCircle2()
	default:
		return tok.Surface.Raised, tok.Border.Subtle, tok.Text.Muted, tok.Text.Secondary, icons.Info()
	}
}

// Banner renders an inline semantic notice, warning, or error banner with an
// icon, wrapping message text, optional title, and optional trailing actions.
// Key dynamic banners with c.Key before calling; returned elements expire after
// this build pass.
func Banner(c *ui.Context, o BannerOptions) ui.Element {
	tok := theme.TokensOf(c)
	bg, border, iconInk, textInk, defaultIcon := resolveBannerPalette(tok, o.Tone)
	var glyph *ui.SVG
	if !o.HideIcon {
		glyph = o.Icon
		if glyph == nil {
			glyph = defaultIcon
		}
	}

	role := o.Role
	if role == 0 {
		if o.Tone == BannerDanger {
			role = ui.RoleAlert
		} else {
			role = ui.RoleStatus
		}
	}

	if o.Borderless {
		iconColor := iconInk
		captionColor := textInk
		if o.Tone == BannerNeutral {
			iconColor = tok.Text.Muted
			captionColor = tok.Text.Muted
		}
		return ui.Row(c).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Role(role).Children(func() {
			if glyph != nil {
				ui.Icon(c, glyph).Size(theme.IconMicro, theme.IconMicro).
					TextColor(iconColor).Shrink(0).AccessHidden(true)
			}
			text := o.Message
			if o.Title != "" && text != "" {
				text = o.Title + " · " + text
			} else if o.Title != "" {
				text = o.Title
			}
			if text != "" {
				txt := tok.Typography.Apply(ui.Text(c, text), theme.TextCaption).
					TextColor(captionColor).MinWidth(0).Shrink(1)
				if !o.Wrap {
					txt.SingleLine().Ellipsis("…").Tooltip(text)
				}
			}
			if o.Actions != nil {
				o.Actions()
			}
		})
	}

	row := ui.Row(c).FillWidth().MinWidth(0).
		AlignItems(ui.Center).Gap(theme.SpaceTight).Wrap().
		Padding(theme.SpaceTight, theme.SpaceControl).
		Background(bg).Role(role)
	if o.Flush {
		row.Radius(0).BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(tok.Border.Subtle)
		if tok.Traits.FlatRestingSurfaces && o.Tone == BannerNeutral {
			row.Background(tok.Surface.Canvas)
		}
	} else {
		row.Radius(tok.Radius.Control).Border(theme.BorderWidthBase, border)
		if o.Tone == BannerNeutral {
			if tok.Traits.FlatRestingSurfaces {
				row.Background(tok.Surface.Canvas)
			}
			if tok.Traits.StrokeElevation {
				row.BorderColor(tok.Border.Control)
			}
		}
	}

	return row.Children(func() {
		if glyph != nil {
			ui.Icon(c, glyph).Size(theme.IconSmall, theme.IconSmall).
				TextColor(iconInk).Shrink(0).AccessHidden(true)
		}
		if o.Title != "" || o.Message != "" {
			minW := float32(0)
			if o.Actions != nil {
				minW = 180
			}
			textCol := ui.Column(c).Grow(1).MinWidth(minW).Gap(2)
			textCol.Children(func() {
				if o.Title != "" {
					tok.Typography.Apply(ui.Text(c, o.Title), theme.TextCaption).
						FontWeight(600).TextColor(textInk)
				}
				if o.Message != "" {
					tok.Typography.Apply(ui.Text(c, o.Message), theme.TextCaption).
						TextColor(textInk)
				}
			})
		}
		if o.Actions != nil {
			o.Actions()
		}
	})
}
