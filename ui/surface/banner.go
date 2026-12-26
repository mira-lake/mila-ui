package surface

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	// Tone returns the semantic severity tone; nil or zero defaults to BannerNeutral.
	Tone func() BannerTone
	// Icon optionally overrides the default tone SVG glyph when non-nil and HideIcon is false.
	Icon func() *ui.SVG
	// HideIcon omits both default and custom icons without reserving an empty gap.
	HideIcon bool
	// Title optionally renders bold heading copy at the start of the banner.
	Title prop.Text
	// Message renders the primary body copy of the banner.
	Message prop.Text
	// Borderless renders a quiet icon-and-caption strip without an outer card frame.
	Borderless bool
	// Wrap allows Borderless copy to wrap across multiple lines instead of truncating with an ellipsis.
	Wrap bool
	// Flush removes outer rounding and side borders for an edge-to-edge bar with a 1-DIP bottom hairline.
	Flush bool
	// Actions optionally renders trailing inline buttons or pickers that wrap on narrow widths.
	Actions func()
	// Role overrides the default accessibility role inferred from Tone when non-zero.
	Role ui.AccessRole
}

func resolveBannerPalette(tok theme.Tokens, tone BannerTone) (bg, border, iconInk, textInk s.Color, defaultIcon func() *ui.SVG) {
	switch tone {
	case BannerInfo:
		t := tok.Status.Info
		return t.Surface, t.Border, t.Text, t.Text, icons.Info
	case BannerWarning:
		t := tok.Status.Warning
		return t.Surface, t.Border, t.Text, tok.Text.Primary, icons.TriangleAlert
	case BannerDanger:
		t := tok.Status.Danger
		return t.Surface, t.Border, t.Text, t.Text, icons.AlertCircle
	case BannerSuccess:
		t := tok.Status.Success
		return t.Surface, t.Border, t.Text, t.Text, icons.CheckCircle2
	default:
		return tok.Surface.Raised, tok.Border.ControlInset, tok.Text.Muted, tok.Text.Secondary, icons.Info
	}
}

func resolveBannerRole(explicit ui.AccessRole, tone BannerTone) ui.AccessRole {
	if explicit != 0 {
		return explicit
	}
	if tone == BannerDanger {
		return ui.RoleAlert
	}
	return ui.RoleStatus
}

// Banner renders an inline semantic notice, warning, or error banner with an
// icon, wrapping message text, optional title, and optional trailing actions.
func Banner(o BannerOptions) ui.Element {
	var toneMemo ui.Reader[BannerTone]
	initTone := BannerNeutral
	readTone := func() BannerTone { return BannerNeutral }
	if o.Tone != nil {
		toneMemo = readers.MemoFunc(o.Tone, func(a, b BannerTone) bool { return a == b })
		initTone = toneMemo.Peek()
		readTone = toneMemo.Get
	}

	initRole := resolveBannerRole(o.Role, initTone)

	resolveGlyph := func() *ui.SVG {
		if o.HideIcon {
			return nil
		}
		if o.Icon != nil {
			if g := o.Icon(); g != nil {
				return g
			}
		}
		_, _, _, _, def := resolveBannerPalette(theme.Tokens{}, readTone())
		return def()
	}

	row := ui.Row().Style(s.MinWidth(0), s.Align(s.Center)).Role(initRole)
	if toneMemo != nil && o.Role == 0 {
		readers.WatchInt(func() int {
			return int(toneMemo.Get())
		}, func(next, _ int) {
			if row.Valid() {
				row.Role(resolveBannerRole(0, BannerTone(next)))
			}
		})
	}
	tokens := paintutil.ObserveTheme(row)
	iconSize := theme.IconSmall
	if o.Borderless {
		iconSize = theme.IconMicro
	}
	renderIcon := func() {
		if o.HideIcon {
			return
		}
		ink := s.TextColor(func() s.Color {
			tok := tokens.Get()
			tone := readTone()
			_, _, color, _, _ := resolveBannerPalette(*tok, tone)
			if o.Borderless && tone == BannerNeutral {
				return tok.Text.Muted
			}
			return color
		})
		style := s.Of(s.Size(s.Px(iconSize)), s.NoShrink(true), ink)
		if o.Tone != nil || o.Icon != nil {
			ui.Icon(resolveGlyph).Style(style).AccessHidden(true)
		} else if glyph := resolveGlyph(); glyph != nil {
			ui.Icon(glyph).Style(style).AccessHidden(true)
		}
	}

	if o.Borderless {
		row.Style(s.Gap(theme.SpaceMicro), s.Wrap(o.Actions != nil))
		renderCopy := func() {
			renderIcon()
			combineText := func(title, msg string) string {
				if title != "" && msg != "" {
					return title + " · " + msg
				}
				if title != "" {
					return title
				}
				return msg
			}
			captionStyle := s.Of(
				paintutil.CaptionSize(tokens),
				s.LineHeight(theme.LineHeightCaption),
				s.FontWeight(s.Regular),
				s.TextColor(func() s.Color {
					tok := tokens.Get()
					tone := readTone()
					if tone == BannerNeutral {
						return tok.Text.Muted
					}
					_, _, _, textInk, _ := resolveBannerPalette(*tok, tone)
					return textInk
				}),
				s.MinWidth(0),
				s.Shrink(1),
			)
			if o.Title != nil || o.Message != nil {
				combined := ui.NewMemo(func() string {
					return combineText(prop.ReadText(o.Title), prop.ReadText(o.Message))
				})
				ui.Show(func() bool { return combined.Get() != "" }, func() {
					txt := ui.Text(combined).Style(captionStyle)
					if !o.Wrap {
						txt.Style(s.SingleLine(true), s.Ellipsis("…")).Tooltip(combined)
					}
				})
			}
		}
		row.Children(func() {
			if o.Actions == nil {
				renderCopy()
				return
			}
			// Wrap actions as siblings of the whole caption, never the icon alone.
			ui.Row().Style(s.Width(180), s.MinWidth(0), s.MaxWidth(s.Fill), s.Grow(1), s.Gap(theme.SpaceMicro), s.Align(s.Center)).Children(renderCopy)
			o.Actions()
		})
		return row
	}

	row.Style(s.Width(s.Fill), s.Gap(theme.SpaceTight), s.Wrap(true), s.Padding(theme.SpaceTight, theme.SpaceControl))
	background := s.Background(func() s.Color {
		tok := tokens.Get()
		tone := readTone()
		bg, _, _, _, _ := resolveBannerPalette(*tok, tone)
		if tone == BannerNeutral {
			return tok.RestingSurface(bg)
		}
		return bg
	})
	if o.Flush {
		row.Style(
			s.Radius(0),
			s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
			paintutil.BorderSubtle(tokens),
			background,
		)
	} else {
		row.Style(
			paintutil.ControlRadius(tokens),
			s.BorderWidth(theme.BorderWidthBase),
			background,
			s.BorderColor(func() s.Color {
				tok := tokens.Get()
				_, border, _, _, _ := resolveBannerPalette(*tok, readTone())
				return border
			}),
		)
	}

	row.Children(func() {
		renderIcon()
		textInk := s.TextColor(func() s.Color {
			tok := tokens.Get()
			_, _, _, ink, _ := resolveBannerPalette(*tok, readTone())
			return ink
		})
		titleStyle := s.Of(paintutil.CaptionSize(tokens), s.LineHeight(theme.LineHeightCaption), s.FontWeight(s.Semibold), textInk)
		msgStyle := s.Of(paintutil.CaptionSize(tokens), s.LineHeight(theme.LineHeightCaption), s.FontWeight(s.Regular), textInk)

		if o.Title != nil || o.Message != nil {
			ui.Show(func() bool {
				return prop.ReadText(o.Title) != "" || prop.ReadText(o.Message) != ""
			}, func() {
				copyColumn := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2))
				if o.Actions != nil {
					copyColumn.Style(s.Width(180), s.MaxWidth(s.Fill))
				}
				copyColumn.Children(func() {
					mount.OptionalText(o.Title, titleStyle)
					mount.OptionalText(o.Message, msgStyle)
				})
			})
		}

		if o.Actions != nil {
			o.Actions()
		}
	})
	return row
}
