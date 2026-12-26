package sessioncanvas

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/keyutil"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/panelchrome"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

type companionSwitchSlot struct {
	val      bool
	lastHost bool
	synced   bool
}

func (s *companionSwitchSlot) syncHost(hostVal bool) {
	if !s.synced || hostVal != s.lastHost {
		s.val = hostVal
		s.lastHost = hostVal
		s.synced = true
	}
}

func (s *companionSwitchSlot) reset() {
	*s = companionSwitchSlot{}
}

func (s *CompanionState) switchSlot(id string) *companionSwitchSlot {
	if s.switchSlots == nil {
		s.switchSlots = make(map[string]*companionSwitchSlot)
	}
	slot, ok := s.switchSlots[id]
	if !ok {
		slot = &companionSwitchSlot{}
		s.switchSlots[id] = slot
	}
	return slot
}

func (s *CompanionState) resetSwitchSlots() {
	s.switchSlots = nil
	s.globalSwitch.reset()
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
			state.resetSwitchSlots()
		},
	}, func() {
		state.wasConfigOpen = true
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
				ui.DynamicOn(func() uint64 { return state.updates.Changes() }, func(_ uint64) {
					ordered := getOrdered()
					items := make([]reorderlist.Item, 0, len(ordered))
					for _, cardItem := range ordered {
						cardID := cardItem.ID
						cardTitle := cardItem.Title
						if cardTitle == "" {
							cardTitle = cardID
						}
						cardIcon := cardItem.Icon
						if cardIcon == nil {
							cardIcon = icons.Layers()
						}
						slot := state.switchSlot(cardID)
						slot.syncHost(prefs.IsVisible(cardID))
						items = append(items, reorderlist.Item{
							ID:    cardID,
							Title: cardTitle,
							Icon:  cardIcon,
							Actions: func() {
								value := ui.NewSignal(slot.val)
								toggle.Switch(value, toggle.SwitchOptions{
									Label: prop.Str(cardTitle),
								}).Key(keyutil.SafeKey("companion-cfg-sw-", cardID)).OnChange(func() {
									if !available() {
										slot.reset()
										return
									}
									defer state.content.Refresh()
									slot.val = value.Peek()
									if slot.val != prefs.IsVisible(cardID) {
										prefs.SetVisible(cardID, slot.val)
										slot.lastHost = slot.val
										if onPrefsChange != nil {
											onPrefsChange(prefs.Clone())
										}
									}
								})
							},
						})
					}
					reorderlist.List(&state.reorder, items, reorderlist.Options{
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
							prefs.applySubsetMove(ordered, move.From, move.To)
							if onPrefsChange != nil {
								onPrefsChange(prefs.Clone())
							}
						},
					}).Key("companion-cfg-reorder")
				})
			})

			state.globalSwitch.syncHost(prefs.GlobalDisabled)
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
					value := ui.NewSignal(state.globalSwitch.val)
					readers.WatchUint64(func() uint64 { return state.updates.Changes() + state.content.Changes() }, func(_, _ uint64) {
						state.globalSwitch.syncHost(prefs.GlobalDisabled)
						if value.Peek() != state.globalSwitch.val {
							value.Set(state.globalSwitch.val)
						}
					})
					toggle.Switch(value, toggle.SwitchOptions{
						Label: globalDisable,
					}).Key("companion-cfg-sw-global").OnChange(func() {
						if !available() {
							state.globalSwitch.reset()
							return
						}
						defer state.content.Refresh()
						state.globalSwitch.val = value.Peek()
						if state.globalSwitch.val != prefs.GlobalDisabled {
							prefs.GlobalDisabled = state.globalSwitch.val
							state.globalSwitch.lastHost = state.globalSwitch.val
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
