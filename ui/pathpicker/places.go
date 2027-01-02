package pathpicker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type placeSectionKind uint8

const (
	placeShortcuts placeSectionKind = iota
	placeFavorites
	placeRecent
)

type placeDirKey struct {
	dir   string
	style pathcore.Style
}

type placeSlot struct {
	path        string
	icon        *ui.SVG
	defaultHome bool
}

type placesSnapshot struct {
	reserveFavorites bool
	style            pathcore.Style
	shortcuts        []placeSlot
	favorites        []placeSlot
	recent           []placeSlot
}

func (p *placesSnapshot) hasPlaces() bool {
	return p != nil && (p.reserveFavorites || len(p.shortcuts) > 0 || len(p.favorites) > 0 || len(p.recent) > 0)
}

func placeSlotsOf(places []Place) []placeSlot {
	if len(places) == 0 {
		return nil
	}
	out := make([]placeSlot, len(places))
	for i, p := range places {
		out[i] = placeSlot{path: p.Path, icon: p.Icon}
	}
	return out
}

func shortcutSlotsOf(shortcuts []Place, homePath string) []placeSlot {
	if len(shortcuts) > 0 {
		return placeSlotsOf(shortcuts)
	}
	if homePath != "" {
		return []placeSlot{{path: homePath, icon: icons.Home(), defaultHome: true}}
	}
	return nil
}

func samePlaceSlots(slots []placeSlot, places []Place) bool {
	if len(slots) != len(places) {
		return false
	}
	for i, p := range places {
		if slots[i].defaultHome || slots[i].path != p.Path || slots[i].icon != p.Icon {
			return false
		}
	}
	return true
}

func sameShortcutSlots(slots []placeSlot, shortcuts []Place, homePath string) bool {
	if len(shortcuts) > 0 {
		return samePlaceSlots(slots, shortcuts)
	}
	if homePath != "" {
		return len(slots) == 1 && slots[0].defaultHome && slots[0].path == homePath
	}
	return len(slots) == 0
}

// Track only structural place slots (path and icon) so localized Label updates
// refresh button text in place without remounting the rail or outer controls.
func browserPlaces(h *binding) ui.Reader[*placesSnapshot] {
	var previous *placesSnapshot
	return ui.NewMemo(func() *placesSnapshot {
		style := h.style.Get()
		home := h.homePath.Get()
		shortcuts := h.shortcuts.Get()
		favorites := h.favorites.Get()
		recent := h.recent.Get()
		if previous != nil && previous.style == style &&
			sameShortcutSlots(previous.shortcuts, shortcuts, home) &&
			samePlaceSlots(previous.favorites, favorites) &&
			samePlaceSlots(previous.recent, recent) {
			return previous
		}
		previous = &placesSnapshot{
			reserveFavorites: h.opts.OnToggleFavorite != nil && h.opts.Favorites != nil,
			style:            style,
			shortcuts:        shortcutSlotsOf(shortcuts, home),
			favorites:        placeSlotsOf(favorites),
			recent:           placeSlotsOf(recent),
		}
		return previous
	})
}

func placeTip(path, branch string) string {
	if branch == "" {
		return path
	}
	return path + " · " + branch
}

func (h *binding) placesOf(section placeSectionKind) ui.Reader[[]Place] {
	switch section {
	case placeFavorites:
		return h.favorites
	case placeRecent:
		return h.recent
	default:
		return h.shortcuts
	}
}

func placeAt(list []Place, idx int) Place {
	if idx >= 0 && idx < len(list) {
		return list[idx]
	}
	return Place{}
}

func placeLabelGetter(h *binding, section placeSectionKind, idx int, slot placeSlot, style pathcore.Style) func() string {
	if slot.defaultHome {
		return i18n.Live(h.c, "pathPickerHome")
	}
	src := h.placesOf(section)
	fallback := pathcore.BaseName(slot.path, style)
	return func() string {
		if label := placeAt(src.Get(), idx).Label; label != "" {
			return label
		}
		return fallback
	}
}

func renderPlacesRail(h *binding, p *placesSnapshot, kind listingKind) {
	tokens := h.gate.tokens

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
		if len(p.shortcuts) > 0 {
			renderPlacesSection(h, p.style, kind, "pathPickerSectionQuick", placeShortcuts, p.shortcuts, icons.Home(), 0)
		}
		if len(p.favorites) > 0 || p.reserveFavorites && len(p.shortcuts)+len(p.recent) == 0 {
			renderPlacesSection(h, p.style, kind, "pathPickerSectionFavorites", placeFavorites, p.favorites, icons.StarFilled(), 1)
		}
		if len(p.recent) > 0 {
			renderPlacesSection(h, p.style, kind, "pathPickerSectionRecent", placeRecent, p.recent, icons.Clock(), 2)
		}
	})
}

func (h *binding) placeValid(btn ui.Element, section placeSectionKind, idx int, slot placeSlot) func() bool {
	src := h.placesOf(section)
	return func() bool {
		if !btn.Valid() {
			return false
		}
		if slot.defaultHome {
			return len(ui.Untrack(src.Get)) == 0 && ui.Untrack(h.homePath.Get) == slot.path
		}
		return placeAt(ui.Untrack(src.Get), idx).Path == slot.path
	}
}

func renderPlacesSection(h *binding, style pathcore.Style, kind listingKind, titleKey string, section placeSectionKind, places []placeSlot, defaultIcon *ui.SVG, tone uint8) {
	tokens := h.gate.tokens
	disabled := h.navDisabled.Get
	src := h.placesOf(section)
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(2)).Children(func() {
		heading := ui.Text(i18n.Live(h.c, titleKey)).Style(paintutil.MicroSize(tokens), s.FontWeight(600), paintutil.MutedText(tokens), s.Padding(2, 8, 2, 8), s.SingleLine(true))
		if kind == browserList {
			heading.Style(paintutil.CaptionSize(tokens), s.FontWeight(500), s.Padding(2, 8))
		}
		for i, item := range places {
			slot := item
			active := ui.NewMemo(func() bool {
				cur := h.activePlaceDir.Get()
				return cur.dir != "" && pathcore.EqualPath(cur.dir, slot.path, cur.style)
			})

			glyph := slot.icon
			if glyph == nil {
				glyph = defaultIcon
			}
			opts := button.Options{Icon: func() *ui.SVG { return glyph }, Style: button.Style{
				Variant: button.Quiet, Size: button.Small, Selected: active.Get, NoTabStop: true,
			}}
			btn := button.Button(placeLabelGetter(h, section, i, slot, style), opts)
			btn.Disabled(disabled).AccessSelected(active).Tooltip(func() string { return placeTip(slot.path, placeAt(src.Get(), i).GitBranch) }).KeepFocus().
				Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.Start), paintutil.CaptionSize(tokens))
			if kind == browserList {
				btn.Style(s.Gap(8), paintutil.LabelSize(tokens), s.TextColor(func() s.Color {
					tok := tokens.Get()
					if active.Get() {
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
			idx := i
			h.click(btn, func() {
				v := h.view.Peek()
				h.focusAndJump(slot.path, v.sess.style, h.placeValid(btn, section, idx, slot))
			})
		}
	})
}

func renderPlacesStrip(h *binding, p *placesSnapshot) {
	tokens := h.gate.tokens
	disabled := h.navDisabled.Get

	type chipItem struct {
		section placeSectionKind
		idx     int
		slot    placeSlot
		icon    *ui.SVG
	}
	all := make([]chipItem, 0, len(p.shortcuts)+len(p.favorites)+len(p.recent))
	for i, s := range p.shortcuts {
		all = append(all, chipItem{placeShortcuts, i, s, icons.Home()})
	}
	for i, f := range p.favorites {
		all = append(all, chipItem{placeFavorites, i, f, icons.StarFilled()})
	}
	for i, r := range p.recent {
		all = append(all, chipItem{placeRecent, i, r, icons.Clock()})
	}

	ui.ScrollView().Style(
		s.Overflow(s.ScrollX), s.Width(s.Fill), s.MinWidth(0),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
		s.BorderColor(func() s.Color { return tokens.Get().Border.Separator }),
		s.Padding(6, 12),
	).Scrollbars(false).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			if len(all) == 0 {
				renderEmptyFavorites(h)
			}
			for _, entry := range all {
				slot := entry.slot
				src := h.placesOf(entry.section)
				active := ui.NewMemo(func() bool {
					cur := h.activePlaceDir.Get()
					return cur.dir != "" && pathcore.EqualPath(cur.dir, slot.path, cur.style)
				})

				glyph := slot.icon
				if glyph == nil {
					glyph = entry.icon
				}
				opts := button.Options{Icon: func() *ui.SVG { return glyph }, Style: button.Style{
					Variant: button.Quiet, Size: button.Compact, Selected: active.Get, NoTabStop: true,
				}}
				chip := button.Button(placeLabelGetter(h, entry.section, entry.idx, slot, p.style), opts)
				chip.Disabled(disabled).AccessSelected(active).Tooltip(func() string { return placeTip(slot.path, placeAt(src.Get(), entry.idx).GitBranch) }).KeepFocus()
				h.click(chip, func() {
					v := h.view.Peek()
					h.focusAndJump(slot.path, v.sess.style, h.placeValid(chip, entry.section, entry.idx, slot))
				})
			}
		})
	})
}

// Reserve a chip's height so adding the first favorite cannot move the list.
func renderEmptyFavorites(h *binding) {
	ui.Text(i18n.Live(h.c, "pathPickerSectionFavorites")).Style(s.Height(button.Compact.Height()), paintutil.MicroSize(h.gate.tokens), paintutil.MutedText(h.gate.tokens))
}
