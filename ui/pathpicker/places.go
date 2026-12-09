package pathpicker

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func formatPlaceKey(section string, index int, path string) string {
	return keyutil.HashKey("place-"+section+"-"+strconv.Itoa(index)+"-", path)
}

func hasPlaces(o Options) bool {
	return len(o.Shortcuts) > 0 || len(o.Favorites) > 0 || len(o.Recent) > 0 || o.HomePath != ""
}

func resolvedShortcuts(o Options) []Place {
	if len(o.Shortcuts) > 0 {
		return o.Shortcuts
	}
	if o.HomePath != "" {
		return []Place{{Label: "Home", Path: o.HomePath, Icon: icons.Home()}}
	}
	return nil
}

func renderPlacesRail(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	sess *pickerSession,
	highContrast bool,
) {
	shortcuts := resolvedShortcuts(o)
	c.Key("places-rail")
	ui.Scroll(c).Width(placesRailWidth).Shrink(0).FillHeight().MinHeight(0).
		TrackScroll(&state.placesScroll).
		BorderWidth(0, 1, 0, 0).BorderColor(dividerColor(tok, highContrast)).
		Padding(8, 8).Gap(8).Children(func() {
		if len(shortcuts) > 0 {
			renderPlacesSection(c, state, o, tok, sess, "quick", i18n.Text(c, "pathPickerSectionQuick", nil), shortcuts, icons.Home())
		}
		if len(o.Favorites) > 0 {
			renderPlacesSection(c, state, o, tok, sess, "favorites", i18n.Text(c, "pathPickerSectionFavorites", nil), o.Favorites, icons.Star())
		}
		if len(o.Recent) > 0 {
			renderPlacesSection(c, state, o, tok, sess, "recent", i18n.Text(c, "pathPickerSectionRecent", nil), o.Recent, icons.Clock())
		}
	})
}

func renderPlacesSection(
	c *ui.Context,
	state *State,
	o Options,
	tok theme.Tokens,
	sess *pickerSession,
	sectionID string,
	title string,
	places []Place,
	defaultIcon *ui.SVG,
) {
	c.Key("places-sec-" + sectionID)
	ui.Column(c).FillWidth().MinWidth(0).Gap(2).Children(func() {
		ui.Text(c, title).FontSize(tok.Typography.Micro).FontWeight(600).
			TextColor(tok.Text.Muted).Padding(2, 8, 2, 8).SingleLine()
		for i, p := range places {
			place := p
			label := place.Label
			if label == "" {
				label = pathcore.BaseName(place.Path, sess.style)
			}
			active := pathcore.EqualPath(sess.parts.Dir, place.Path, sess.style) && sess.parts.Query == ""
			c.Key(formatPlaceKey(sectionID, i, place.Path))
			glyph := place.Icon
			if glyph == nil {
				glyph = defaultIcon
			}
			btn := button.Button(c, label, button.Options{Icon: glyph, Style: button.Style{
				Variant: button.Quiet, Size: button.Small, Selected: active, Disabled: o.Disabled, ReduceMotion: o.ReduceMotion,
			}}).AccessSelected(active).Tooltip(place.Path).KeepFocus().TabStop(false).FillWidth().MinWidth(0).Justify(ui.Start).FontSize(tok.Typography.Caption)
			onVisibleClick(btn, func() {
				state.navigateTo(place.Path, sess.style, true, false, o.OnLoadDirectory)
				state.omnibarHandle.Focus(c)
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
	shortcuts := resolvedShortcuts(o)
	type chipItem struct {
		section string
		place   Place
		icon    *ui.SVG
	}
	var all []chipItem
	for _, p := range shortcuts {
		all = append(all, chipItem{"q", p, icons.Home()})
	}
	for _, p := range o.Favorites {
		all = append(all, chipItem{"f", p, icons.Star()})
	}
	for _, p := range o.Recent {
		all = append(all, chipItem{"r", p, icons.Clock()})
	}
	if len(all) == 0 {
		return
	}
	c.Key("places-strip")
	ui.ScrollHorizontal(c).FillWidth().MinWidth(0).Scrollbars(false).
		BorderWidth(0, 0, 1, 0).BorderColor(dividerColor(tok, highContrast)).
		Padding(6, 12).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			for i, item := range all {
				place := item.place
				label := place.Label
				if label == "" {
					label = pathcore.BaseName(place.Path, sess.style)
				}
				active := pathcore.EqualPath(sess.parts.Dir, place.Path, sess.style) && sess.parts.Query == ""
				c.Key(formatPlaceKey(item.section, i, place.Path))
				glyph := place.Icon
				if glyph == nil {
					glyph = item.icon
				}
				chip := button.Button(c, label, button.Options{Icon: glyph, Style: button.Style{
					Variant: button.Quiet, Size: button.Compact, Selected: active, Disabled: o.Disabled, ReduceMotion: o.ReduceMotion,
				}}).AccessSelected(active).Tooltip(place.Path).KeepFocus().TabStop(false)
				onVisibleClick(chip, func() {
					state.navigateTo(place.Path, sess.style, true, false, o.OnLoadDirectory)
					state.omnibarHandle.Focus(c)
				})
			}
		})
	})
}
