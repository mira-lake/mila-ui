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

type resolvedPlace struct {
	place       Place
	defaultHome bool
}

func hasPlaces(v *view) bool {
	return len(v.shortcuts) > 0 || len(v.favorites) > 0 || len(v.recent) > 0 || v.homePath != ""
}

func resolvedShortcuts(v *view) []resolvedPlace {
	if len(v.shortcuts) > 0 {
		out := make([]resolvedPlace, len(v.shortcuts))
		for i, p := range v.shortcuts {
			out[i] = resolvedPlace{place: p}
		}
		return out
	}
	if v.homePath != "" {
		return []resolvedPlace{{place: Place{Path: v.homePath, Icon: icons.Home()}, defaultHome: true}}
	}
	return nil
}

func wrapPlaces(places []Place) []resolvedPlace {
	out := make([]resolvedPlace, len(places))
	for i, p := range places {
		out[i] = resolvedPlace{place: p}
	}
	return out
}

func renderPlacesRail(h *binding, v *view, kind listingKind) {
	tokens := h.gate.tokens
	shortcuts := resolvedShortcuts(v)

	rail := ui.ScrollView().Style(s.Width(placesRailWidth), s.Shrink(0), s.Height(s.Fill), s.MinHeight(0)).
		TrackScroll(h.places).Style(
		s.BorderWidth(s.Pad(0, theme.BorderWidthBase, 0, 0).Logical()),
		s.BorderColor(func() s.Color { return tokens.Get().Border.Separator }),
		s.Padding(8, 8), s.Gap(8),
	)
	if kind == browserList {
		rail.Style(s.Width(s.Percent(24)), s.MaxWidth(182), s.MinWidth(0), s.Padding(4, 6), s.Gap(3))
	}
	rail.Children(func() {
		if len(shortcuts) > 0 {
			renderPlacesSection(h, v, kind, "pathPickerSectionQuick", shortcuts, icons.Home(), 0)
		}
		if len(v.favorites) > 0 {
			renderPlacesSection(h, v, kind, "pathPickerSectionFavorites", wrapPlaces(v.favorites), icons.Star(), 1)
		}
		if len(v.recent) > 0 {
			renderPlacesSection(h, v, kind, "pathPickerSectionRecent", wrapPlaces(v.recent), icons.Clock(), 2)
		}
	})
}

func renderPlacesSection(h *binding, v *view, kind listingKind, titleKey string, places []resolvedPlace, defaultIcon *ui.SVG, tone uint8) {
	tokens := h.gate.tokens
	sess := &v.sess
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2)).Children(func() {
		heading := ui.Text(i18n.Live(h.c, titleKey)).Style(paintutil.MicroSize(tokens), s.FontWeight(600), paintutil.MutedText(tokens), s.Padding(2, 8, 2, 8), s.SingleLine(true))
		if kind == browserList {
			heading.Style(paintutil.CaptionSize(tokens), s.FontWeight(500), s.Padding(2, 8))
		}
		for _, item := range places {
			place := item.place
			active := pathcore.EqualPath(sess.parts.Dir, place.Path, sess.style) && sess.parts.Query == ""

			glyph := place.Icon
			if glyph == nil {
				glyph = defaultIcon
			}
			opts := button.Options{Icon: func() *ui.SVG { return glyph }, Style: button.Style{
				Variant: button.Quiet, Size: button.Small, Selected: prop.Flag(active), NoTabStop: true,
			}}
			var btn ui.Element
			if item.defaultHome {
				btn = button.Button(i18n.Live(h.c, "pathPickerHome"), opts)
			} else {
				label := place.Label
				if label == "" {
					label = pathcore.BaseName(place.Path, sess.style)
				}
				btn = button.Button(label, opts)
			}
			btn.Disabled(v.disabled).AccessSelected(active).Tooltip(place.Path).KeepFocus().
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
	state := h.state
	tokens := h.gate.tokens
	sess := &v.sess
	shortcuts := resolvedShortcuts(v)

	type chipItem struct {
		item resolvedPlace
		icon *ui.SVG
	}
	var all []chipItem
	for _, p := range shortcuts {
		all = append(all, chipItem{p, icons.Home()})
	}
	for _, p := range v.favorites {
		all = append(all, chipItem{resolvedPlace{place: p}, icons.Star()})
	}
	for _, p := range v.recent {
		all = append(all, chipItem{resolvedPlace{place: p}, icons.Clock()})
	}
	if len(all) == 0 {
		return
	}

	ui.ScrollView().Style(
		s.Overflow(s.ScrollX), s.Width(s.Fill), s.MinWidth(0),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
		s.BorderColor(func() s.Color { return tokens.Get().Border.Separator }),
		s.Padding(6, 12),
	).Scrollbars(false).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			for _, entry := range all {
				place := entry.item.place
				active := pathcore.EqualPath(sess.parts.Dir, place.Path, sess.style) && sess.parts.Query == ""

				glyph := place.Icon
				if glyph == nil {
					glyph = entry.icon
				}
				opts := button.Options{Icon: func() *ui.SVG { return glyph }, Style: button.Style{
					Variant: button.Quiet, Size: button.Compact, Selected: prop.Flag(active), NoTabStop: true,
				}}
				var chip ui.Element
				if entry.item.defaultHome {
					chip = button.Button(i18n.Live(h.c, "pathPickerHome"), opts)
				} else {
					label := place.Label
					if label == "" {
						label = pathcore.BaseName(place.Path, sess.style)
					}
					chip = button.Button(label, opts)
				}
				chip.Disabled(v.disabled).AccessSelected(active).Tooltip(place.Path).KeepFocus()
				h.click(chip, func() {
					state.navigateTo(place.Path, sess.style, true, false, h.opts.OnLoadDirectory)
					h.focus()
				})
			}
		})
	})
}
