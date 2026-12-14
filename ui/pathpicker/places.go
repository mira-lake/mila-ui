package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func hasPlaces(v *view) bool {
	return len(v.shortcuts) > 0 || len(v.favorites) > 0 || len(v.recent) > 0 || v.homePath != ""
}

func resolvedShortcuts(c *ui.Context, v *view) []Place {
	if len(v.shortcuts) > 0 {
		return v.shortcuts
	}
	if v.homePath != "" {
		return []Place{{Label: i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerHome", nil), Path: v.homePath, Icon: icons.Home()}}
	}
	return nil
}

func renderPlacesRail(h *binding, v *view, kind listingKind) {
	c := h.c
	tokens := h.gate.tokens
	highContrast := v.high
	shortcuts := resolvedShortcuts(c, v)

	rail := ui.ScrollView().Style(s.Width(placesRailWidth), s.Shrink(0), s.Height(s.Fill), s.MinHeight(0)).
		TrackScroll(h.places).Style(
		s.BorderWidth(s.Pad(0, theme.BorderWidthBase, 0, 0).Logical()),
		s.BorderColor(func() s.Color { return tokens.Get().SeparatorInk(highContrast) }),
		s.Padding(8, 8), s.Gap(8),
	)
	if kind == browserList {
		rail.Style(s.Width(s.Percent(24)), s.MaxWidth(182), s.MinWidth(0), s.Padding(4, 6), s.Gap(3))
	}
	rail.Children(func() {
		if len(shortcuts) > 0 {
			renderPlacesSection(h, v, kind, i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerSectionQuick", nil), shortcuts, icons.Home(), 0)
		}
		if len(v.favorites) > 0 {
			renderPlacesSection(h, v, kind, i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerSectionFavorites", nil), v.favorites, icons.Star(), 1)
		}
		if len(v.recent) > 0 {
			renderPlacesSection(h, v, kind, i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerSectionRecent", nil), v.recent, icons.Clock(), 2)
		}
	})
}

func renderPlacesSection(h *binding, v *view, kind listingKind, title string, places []Place, defaultIcon *ui.SVG, tone uint8) {
	tokens := h.gate.tokens
	sess := &v.sess
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2)).Children(func() {
		heading := ui.Text(title).Style(paintutil.MicroSize(tokens), s.FontWeight(600), paintutil.MutedText(tokens), s.Padding(2, 8, 2, 8), s.SingleLine(true))
		if kind == browserList {
			heading.Style(paintutil.CaptionSize(tokens), s.FontWeight(500), s.Padding(2, 8))
		}
		for _, p := range places {
			place := p
			label := place.Label
			if label == "" {
				label = pathcore.BaseName(place.Path, sess.style)
			}
			active := pathcore.EqualPath(sess.parts.Dir, place.Path, sess.style) && sess.parts.Query == ""

			glyph := place.Icon
			if glyph == nil {
				glyph = defaultIcon
			}
			btn := button.Button(label, button.Options{Icon: func() *ui.SVG { return glyph }, Style: button.Style{
				Variant: button.Quiet, Size: button.Small, Selected: prop.Flag(active), NoTabStop: true,
			}}).Disabled(v.disabled).AccessSelected(active).Tooltip(place.Path).KeepFocus().
				Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.Start), paintutil.CaptionSize(tokens))
			if kind == browserList {
				btn.Style(s.Gap(8), paintutil.LabelSize(tokens), s.TextColor(func() s.Color {
					tok := tokens.Get()
					if active {
						return tok.Accent.Blue.Text
					}
					switch tone {
					case 1:
						return tok.Accent.Amber.Text
					case 2:
						return tok.Text.Secondary
					default:
						return tok.Text.Primary
					}
				}), s.Overflow(s.Clip))
			}
			h.click(btn, func() {
				h.state.navigateTo(place.Path, sess.style, true, false, h.opts.OnLoadDirectory)
				h.focus()
			})
		}
	})
}

func renderPlacesStrip(h *binding, v *view) {
	c, state := h.c, h.state
	tokens := h.gate.tokens
	sess := &v.sess
	highContrast := v.high
	shortcuts := resolvedShortcuts(c, v)

	type chipItem struct {
		place Place
		icon  *ui.SVG
	}
	var all []chipItem
	for _, p := range shortcuts {
		all = append(all, chipItem{p, icons.Home()})
	}
	for _, p := range v.favorites {
		all = append(all, chipItem{p, icons.Star()})
	}
	for _, p := range v.recent {
		all = append(all, chipItem{p, icons.Clock()})
	}
	if len(all) == 0 {
		return
	}

	ui.ScrollView().Style(
		s.Overflow(s.ScrollX), s.Width(s.Fill), s.MinWidth(0),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
		s.BorderColor(func() s.Color { return tokens.Get().SeparatorInk(highContrast) }),
		s.Padding(6, 12),
	).Scrollbars(false).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			for _, item := range all {
				place := item.place
				label := place.Label
				if label == "" {
					label = pathcore.BaseName(place.Path, sess.style)
				}
				active := pathcore.EqualPath(sess.parts.Dir, place.Path, sess.style) && sess.parts.Query == ""

				glyph := place.Icon
				if glyph == nil {
					glyph = item.icon
				}
				chip := button.Button(label, button.Options{Icon: func() *ui.SVG { return glyph }, Style: button.Style{
					Variant: button.Quiet, Size: button.Compact, Selected: prop.Flag(active), NoTabStop: true,
				}}).Disabled(v.disabled).AccessSelected(active).Tooltip(place.Path).KeepFocus()
				h.click(chip, func() {
					state.navigateTo(place.Path, sess.style, true, false, h.opts.OnLoadDirectory)
					h.focus()
				})
			}
		})
	})
}
