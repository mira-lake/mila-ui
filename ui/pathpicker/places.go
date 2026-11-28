package pathpicker

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func hasPlaces(o Options) bool {
	return len(o.Shortcuts) > 0 || len(o.Favorites) > 0 || len(o.Recent) > 0 || o.HomePath != ""
}

func resolvedShortcuts(o Options, style pathcore.Style) []Place {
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
	shortcuts := resolvedShortcuts(o, sess.style)
	c.Key("places-rail")
	ui.Scroll(c).Width(placesRailWidth).Shrink(0).FillHeight().MinHeight(0).
		TrackScroll(&state.placesScroll).
		BorderWidth(0, 1, 0, 0).BorderColor(dividerColor(tok, highContrast)).
		Padding(8, 8).Gap(8).Children(func() {
		if len(shortcuts) > 0 {
			renderPlacesSection(c, state, o, tok, sess, "quick", i18n.Text(c, "pathPickerSectionQuick", nil), shortcuts, icons.Home(), tok.Text.Secondary)
		}
		if len(o.Favorites) > 0 {
			renderPlacesSection(c, state, o, tok, sess, "favorites", i18n.Text(c, "pathPickerSectionFavorites", nil), o.Favorites, icons.Star(), tok.Accent.Amber.Mark)
		}
		if len(o.Recent) > 0 {
			renderPlacesSection(c, state, o, tok, sess, "recent", i18n.Text(c, "pathPickerSectionRecent", nil), o.Recent, icons.Clock(), tok.Text.Muted)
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
	defaultIconColor ui.Color,
) {
	c.Key("places-sec-" + sectionID)
	ui.Column(c).FillWidth().MinWidth(0).Gap(2).Children(func() {
		ui.Text(c, title).FontSize(theme.FontMicro).FontWeight(600).
			TextColor(tok.Text.Muted).Padding(2, 8, 2, 8).SingleLine()
		for i, p := range places {
			place := p
			label := place.Label
			if label == "" {
				label = pathcore.BaseName(place.Path, sess.style)
			}
			active := pathcore.EqualPath(sess.parts.Dir, place.Path, sess.style) && sess.parts.Query == ""
			c.Key(fmt.Sprintf("%s-%d-%s", sectionID, i, place.Path))
			btn := ui.ButtonBase(c).FillWidth().MinWidth(0).Height(28).Padding(0, 8).
				AlignItems(ui.Center).Justify(ui.Start).Gap(7).
				Label(label).Tooltip(place.Path).AccessSelected(active).
				Disabled(o.Disabled).KeepFocus().TabStop(false)
			if !o.Disabled {
				btn.Cursor(ui.CursorPointer)
			}
			stylePlacesRow(tok, btn, active, btn.Hovered(), btn.Pressed(), o.Disabled)
			btn.Children(func() {
				glyph := place.Icon
				if glyph == nil {
					glyph = defaultIcon
				}
				iconInk := defaultIconColor
				if active {
					iconInk = tok.Selection.Mark
				}
				ui.Icon(c, glyph).Size(13.5, 13.5).TextColor(iconInk).Shrink(0).AccessHidden(true)

				textInk := tok.Text.Secondary
				weight := 400
				if active {
					textInk = tok.Text.Primary
					weight = 600
				} else if btn.Hovered() {
					textInk = tok.Text.Primary
				}
				ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(weight).
					TextColor(textInk).SingleLine().MinWidth(0).Shrink(1).Ellipsis("…").AccessHidden(true)
			})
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
	shortcuts := resolvedShortcuts(o, sess.style)
	type chipItem struct {
		section string
		place   Place
		icon    *ui.SVG
		ink     ui.Color
	}
	var all []chipItem
	for _, p := range shortcuts {
		all = append(all, chipItem{"q", p, icons.Home(), tok.Text.Secondary})
	}
	for _, p := range o.Favorites {
		all = append(all, chipItem{"f", p, icons.Star(), tok.Accent.Amber.Mark})
	}
	for _, p := range o.Recent {
		all = append(all, chipItem{"r", p, icons.Clock(), tok.Text.Muted})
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
				c.Key(fmt.Sprintf("strip-%s-%d-%s", item.section, i, place.Path))
				chip := ui.ButtonBase(c).Height(24).Padding(0, 8).Radius(theme.RadiusControl).Shrink(0).
					AlignItems(ui.Center).Gap(5).Label(label).Tooltip(place.Path).
					AccessSelected(active).Disabled(o.Disabled).KeepFocus().TabStop(false).Cursor(ui.CursorPointer)
				if active {
					chip.Background(neutralFace(tok, tok.Selection.Surface)).
						Border(theme.BorderWidthBase, tok.Selection.Border)
				} else if chip.Hovered() {
					chip.Background(neutralFace(tok, tok.Surface.Hover)).
						Border(theme.BorderWidthBase, quietBorderColor(tok, highContrast))
				} else {
					chip.Border(theme.BorderWidthBase, quietBorderColor(tok, highContrast))
				}
				oledControl(tok, chip, true, active, theme.RadiusControl)
				chip.Children(func() {
					glyph := place.Icon
					if glyph == nil {
						glyph = item.icon
					}
					ui.Icon(c, glyph).Size(12, 12).TextColor(item.ink).Shrink(0).AccessHidden(true)
					txtInk := tok.Text.Secondary
					if active {
						txtInk = tok.Selection.Text
					}
					ui.Text(c, label).FontSize(theme.FontCaption).FontWeight(500).
						TextColor(txtInk).SingleLine().AccessHidden(true)
				})
				onVisibleClick(chip, func() {
					state.navigateTo(place.Path, sess.style, true, false, o.OnLoadDirectory)
					state.omnibarHandle.Focus(c)
				})
			}
		})
	})
}
