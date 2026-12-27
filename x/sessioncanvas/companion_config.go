package sessioncanvas

import (
	"cmp"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func (s *CompanionState) switchValue(read func() bool) *ui.Signal[bool] {
	value := ui.NewSignal(read())
	readers.WatchUint64(func() uint64 { return s.updates.Changes() + s.content.Changes() }, func(_, _ uint64) { value.Set(read()) })
	return value
}

func renderCompanionConfigPopover(
	anchor ui.Element,
	state *CompanionState,
	prefs *CompanionPrefs,
	getOrdered func() []CompanionCard,
	labels CompanionLabels,
	overlayW float32,
	available func() bool,
	onPrefsChange func(CompanionPrefs),
) {
	settingsTitle := panelchrome.PropTextOr(labels.SettingsTitle, "Companion panel settings")
	cardsHeading := panelchrome.PropTextOr(labels.CardsHeading, "Companion cards")
	dragHint := panelchrome.PropTextOr(labels.DragHint, "Drag to reorder")
	orderListLabel := panelchrome.PropTextOr(labels.OrderListLabel, "Companion card order")
	globalDisable := panelchrome.PropTextOr(labels.GlobalDisable, "Disable docked panel globally")

	surface.PopoverWith(anchor, state.config, surface.PopoverOptions{
		Placement: surface.PlacementBelowEnd,
		Width:     overlayW,
		NoPadding: true,
		Label:     settingsTitle,
		Configure: func(p ui.Element) { p.TabStop(true).FocusRing(false).AutoFocus() },
		OnDismiss: func() {
			if state.configOpenedBySettings {
				if state.settingsHandle.Valid() {
					state.settingsHandle.Focus()
				}
			} else if state.anchorHandle.Valid() {
				state.anchorHandle.Focus()
			}
			state.configOpenedBySettings = false
			state.reorder.Cancel()
		},
	}, func() {
		tokens := theme.TokensOf()
		faintInk := theme.Color(func(t *theme.Tokens) style.Color { return t.Text.Faint })

		ui.Column().Key("companion-cfg-body").Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
			ui.Row().Key("companion-cfg-header").
				Style(
					style.Width(style.Fill),
					style.MinWidth(0),
					style.Align(style.Center),
					style.Padding(theme.SpaceControl, theme.SpaceControl, theme.SpaceMicro, theme.SpaceControl),
					style.Gap(theme.SpaceTight),
				).Children(func() {
				ui.Text(cardsHeading).
					Style(paintutil.MutedCaption(tokens), style.FontWeight(600), style.SingleLine(true), style.Grow(1), style.MinWidth(0))
				ui.Text(dragHint).
					Style(paintutil.CaptionSize(tokens), style.TextColor(faintInk), style.SingleLine(true), style.NoShrink(true))
			})

			ui.Box().Key("companion-cfg-list-wrap").Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(0, theme.SpaceMicro)).Children(func() {
				// The actions slot survives reorders. Keep its label bound to the
				// same card snapshot as the row, even when the title changes.
				var ordered []CompanionCard
				titles := make(map[string]string)
				snapshot := readers.VersionMemo(func() bool {
					state.updates.Changes()
					ordered = getOrdered()
					clear(titles)
					for _, card := range ordered {
						titles[card.ID] = cmp.Or(card.Title, card.ID)
					}
					return true
				})
				readItems := func() []reorderlist.Item {
					snapshot.Get()
					items := make([]reorderlist.Item, 0, len(ordered))
					for _, cardItem := range ordered {
						cardID := cardItem.ID
						cardIcon := cardItem.Icon
						if cardIcon == nil {
							cardIcon = icons.Layers()
						}
						items = append(items, reorderlist.Item{
							ID:       cardID,
							Revision: 1,
							Title:    titles[cardID],
							Icon:     cardIcon,
							Actions: func() {
								value := state.switchValue(func() bool { return prefs.IsVisible(cardID) })
								toggle.Switch(value, toggle.SwitchOptions{
									Label: func() string {
										snapshot.Get()
										return titles[cardID]
									},
								}).Key(keyutil.SafeKey("companion-cfg-sw-", cardID)).OnChange(func() {
									if !available() {
										value.Set(prefs.IsVisible(cardID))
										return
									}
									defer state.content.Refresh()
									if value.Peek() != prefs.IsVisible(cardID) {
										prefs.SetVisible(cardID, value.Peek())
										if onPrefsChange != nil {
											onPrefsChange(prefs.Clone())
										}
									}
								})
							},
						})
					}
					return items
				}
				reorderlist.List(&state.reorder, readItems, reorderlist.Options{
					Surface:     reorderlist.SurfaceFlush,
					DragHandle:  reorderlist.HandleRow,
					Compact:     true,
					HideNumbers: true,
					Label:       orderListLabel,
					OnReorder: func(move reorderlist.Move) {
						defer state.Refresh()
						if !available() {
							return
						}
						ordered := getOrdered()
						if move.From < 0 || move.From >= len(ordered) || ordered[move.From].ID != move.ID || move.To < 0 || move.To >= len(ordered) {
							return
						}
						prefs.applySubsetMove(ordered, move.From, move.To)
						if onPrefsChange != nil {
							onPrefsChange(prefs.Clone())
						}
					},
				}).Key("companion-cfg-reorder")
			})

			ui.Row().Key("companion-cfg-global-row").
				Style(
					style.Width(style.Fill),
					style.MinWidth(0),
					style.Align(style.Center),
					style.Padding(theme.SpaceTight, theme.SpaceControl, theme.SpaceTight, theme.SpaceControl),
					style.Gap(theme.SpaceTight),
					paintutil.BorderHairline(tokens),
					style.BorderWidth(1, 0, 0, 0),
				).
				Children(func() {
					ui.Icon(icons.EyeOff()).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), paintutil.MutedText(tokens), style.NoShrink(true)).AccessHidden(true)
					ui.Text(globalDisable).Style(paintutil.PrimaryLabel(tokens), style.SingleLine(true), style.Ellipsis("…"), style.Grow(1), style.MinWidth(0))
					value := state.switchValue(func() bool { return prefs.GlobalDisabled })
					toggle.Switch(value, toggle.SwitchOptions{
						Label: globalDisable,
					}).Key("companion-cfg-sw-global").OnChange(func() {
						if !available() {
							value.Set(prefs.GlobalDisabled)
							return
						}
						defer state.content.Refresh()
						if value.Peek() != prefs.GlobalDisabled {
							prefs.GlobalDisabled = value.Peek()
							if prefs.GlobalDisabled {
								state.OverlayOpen = false
								if state.overlay != nil {
									state.overlay.Set(false)
								}
							}
							if onPrefsChange != nil {
								onPrefsChange(prefs.Clone())
							}
						}
					})
				})
		})
	})
}
