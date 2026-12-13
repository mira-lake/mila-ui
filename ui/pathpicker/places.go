package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func hasPlaces(o Options) bool {
	return len(o.Shortcuts) > 0 || len(o.Favorites) > 0 || len(o.Recent) > 0 || o.HomePath != ""
}

func resolvedShortcuts(c *ui.Context, o Options) []Place {
	if len(o.Shortcuts) > 0 {
		return o.Shortcuts
	}
	if o.HomePath != "" {
		return []Place{{Label: i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerHome", nil), Path: o.HomePath, Icon: icons.Home()}}
	}
	return nil
}

func renderPlacesRail(h *binding, v *view, kind listingKind) {
	c, o, tok := h.c, v.Options, *v.tok
	shortcuts := resolvedShortcuts(c, o)

	rail := ui.ScrollView().Style(s.Width(placesRailWidth), s.Shrink(0), s.Height(s.Fill), s.MinHeight(0)).
		TrackScroll(o.host.places).Style(s.BorderWidth(s.Pad(0, theme.BorderWidthBase, 0, 0).Logical()), s.BorderColor(dividerColor(tok, v.high)), s.Padding(8, 8), s.Gap(8))
	if kind == browserList {
		rail.Style(s.Width(s.Percent(24)), s.MaxWidth(182), s.MinWidth(0), s.Padding(4, 6), s.Gap(3))
	}
	rail.Children(func() {
		if len(shortcuts) > 0 {
			renderPlacesSection(v, kind, i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerSectionQuick", nil), shortcuts, icons.Home(), tok.Text.Primary)
		}
		if len(o.Favorites) > 0 {
			renderPlacesSection(v, kind, i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerSectionFavorites", nil), o.Favorites, icons.Star(), tok.Accent.Amber.Text)
		}
		if len(o.Recent) > 0 {
			renderPlacesSection(v, kind, i18n.TextFor(i18n.ResolveLocaleIn(c), "pathPickerSectionRecent", nil), o.Recent, icons.Clock(), tok.Text.Secondary)
		}
	})
}

func renderPlacesSection(v *view, kind listingKind, title string, places []Place, defaultIcon *ui.SVG, ink s.Color) {
	o, tok, sess := v.Options, v.tok, &v.sess
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2)).Children(func() {
		heading := ui.Text(title).Style(s.FontSize(tok.Typography.Micro), s.FontWeight(600), s.TextColor(tok.Text.Muted), s.Padding(2, 8, 2, 8), s.SingleLine(true))
		if kind == browserList {
			heading.Style(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.Padding(2, 8))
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
				Variant: button.Quiet, Size: button.Small, Selected: prop.Flag(active),
			}}).Disabled(o.Disabled).AccessSelected(active).Tooltip(place.Path).KeepFocus().TabStop(false).Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.Start), s.FontSize(tok.Typography.Caption))
			if kind == browserList {
				color := ink
				if active {
					color = tok.Accent.Blue.Text
				}
				btn.Style(s.Gap(8), s.FontSize(tok.Typography.Label), s.TextColor(color), s.Overflow(s.Clip))
			}
			o.host.click(btn, func() {
				o.host.state.navigateTo(place.Path, sess.style, true, false, o.OnLoadDirectory)
				o.host.focus()
			})
		}
	})
}

func renderPlacesStrip(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	sess *pickerSession,
	highContrast bool,
) {
	shortcuts := resolvedShortcuts(c, o)
	type chipItem struct {
		place Place
		icon  *ui.SVG
	}
	var all []chipItem
	for _, p := range shortcuts {
		all = append(all, chipItem{p, icons.Home()})
	}
	for _, p := range o.Favorites {
		all = append(all, chipItem{p, icons.Star()})
	}
	for _, p := range o.Recent {
		all = append(all, chipItem{p, icons.Clock()})
	}
	if len(all) == 0 {
		return
	}

	ui.ScrollView().Style(s.Overflow(s.ScrollX), s.Width(s.Fill), s.MinWidth(0)).Scrollbars(false).Style(s.BorderWidth(0, 0, 1, 0), s.BorderColor(dividerColor(tok, highContrast)), s.Padding(6, 12)).Children(func() {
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
					Variant: button.Quiet, Size: button.Compact, Selected: prop.Flag(active),
				}}).Disabled(o.Disabled).AccessSelected(active).Tooltip(place.Path).KeepFocus().TabStop(false)
				o.host.click(chip, func() {
					state.navigateTo(place.Path, sess.style, true, false, o.OnLoadDirectory)
					o.host.focus()
				})
			}
		})
	})
}
