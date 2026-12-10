package threadpanel

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	c *ui.Context,
	anchor ui.Element,
	state *CompanionState,
	prefs *CompanionPrefs,
	getOrdered func() []CompanionCard,
	labels CompanionLabels,
	overlayW float32,
	reduced bool,
	available func() bool,
	onPrefsChange func(CompanionPrefs),
) {
	if !state.ConfigOpen || available == nil {
		if state.wasConfigOpen {
			state.wasConfigOpen = false
			state.reorder.Cancel()
			state.resetSwitchSlots()
		}
		return
	}
	state.wasConfigOpen = true
	ordered := getOrdered()

	c.Key(fmt.Sprintf("companion-cfg-%d", anchor.ID()))
	popup := surface.PopoverWith(c, anchor, &state.ConfigOpen, surface.PopoverOptions{
		Placement: surface.PlacementBelowEnd,
		Width:     overlayW,
		NoPadding: true,
	}, func() {
		ui.Column(c.Key("companion-cfg-body")).FillWidth().MinWidth(0).Children(func() {
			ptok := theme.TokensOf(c)
			captionSize := ptok.Typography.Caption
			labelSize := ptok.Typography.Label
			primaryInk := ptok.Text.Primary
			mutedInk := ptok.Text.Muted
			faintInk := ptok.Text.Faint
			hairline := ptok.Border.Hairline

			ui.Row(c.Key("companion-cfg-header")).
				FillWidth().MinWidth(0).AlignItems(ui.Center).
				Padding(theme.SpaceControl, theme.SpaceControl, theme.SpaceMicro, theme.SpaceControl).
				Gap(theme.SpaceTight).Children(func() {
				ui.Text(c, labels.CardsHeading).
					FontSize(captionSize).FontWeight(600).TextColor(mutedInk).
					SingleLine().Grow(1).MinWidth(0)
				ui.Text(c, labels.DragHint).
					FontSize(captionSize).TextColor(faintInk).SingleLine().Shrink(0)
			})

			items := make([]reorderlist.Item, 0, len(ordered))
			for _, card := range ordered {
				cardID := card.ID
				cardTitle := card.Title
				if cardTitle == "" {
					cardTitle = cardID
				}
				cardIcon := card.Icon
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
						c.Key(threadPanelSafeKey("companion-cfg-sw-", cardID))
						toggle.Switch(c, &slot.val, toggle.SwitchOptions{
							Label:        cardTitle,
							ReduceMotion: reduced,
						}).OnChange(func() {
							if !available() {
								slot.reset()
								return
							}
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

			ui.Box(c.Key("companion-cfg-list-wrap")).FillWidth().MinWidth(0).Padding(0, theme.SpaceMicro).Children(func() {
				c.Key("companion-cfg-reorder")
				reorderlist.List(c, &state.reorder, items, reorderlist.Options{
					Surface:      reorderlist.SurfaceFlush,
					DragHandle:   reorderlist.HandleRow,
					Compact:      true,
					HideNumbers:  true,
					Label:        labels.OrderListLabel,
					ReduceMotion: reduced,
					OnReorder: func(move reorderlist.Move) {
						if !available() {
							return
						}
						prefs.applySubsetMove(ordered, move.From, move.To)
						if onPrefsChange != nil {
							onPrefsChange(prefs.Clone())
						}
					},
				})
			})

			state.globalSwitch.syncHost(prefs.GlobalDisabled)
			ui.Row(c.Key("companion-cfg-global-row")).
				FillWidth().MinWidth(0).AlignItems(ui.Center).
				Padding(theme.SpaceTight, theme.SpaceControl, theme.SpaceTight, theme.SpaceControl).
				Gap(theme.SpaceTight).
				BorderWidth(1, 0, 0, 0).BorderColor(hairline).
				Children(func() {
					ui.Icon(c, icons.EyeOff()).Size(theme.IconSmall, theme.IconSmall).TextColor(mutedInk).Shrink(0).AccessHidden(true)
					ui.Text(c, labels.GlobalDisable).FontSize(labelSize).TextColor(primaryInk).
						SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
					c.Key("companion-cfg-sw-global")
					toggle.Switch(c, &state.globalSwitch.val, toggle.SwitchOptions{
						Label:        labels.GlobalDisable,
						ReduceMotion: reduced,
					}).OnChange(func() {
						if !available() {
							state.globalSwitch.reset()
							return
						}
						if state.globalSwitch.val != prefs.GlobalDisabled {
							prefs.GlobalDisabled = state.globalSwitch.val
							state.globalSwitch.lastHost = state.globalSwitch.val
							if prefs.GlobalDisabled {
								state.OverlayOpen = false
							}
							if onPrefsChange != nil {
								onPrefsChange(prefs.Clone())
							}
						}
					})
				})
		})
	})
	if popup.Valid() {
		ptok := theme.TokensOf(c)
		popup.Gap(4).MaxWidthPercent(90).Radius(ptok.Radius.Card).
			Label(labels.SettingsTitle).TabStop(true).FocusRing(false)
	}
	if popup.Dismissed() {
		fromSettings := state.configOpenedBySettings
		state.configOpenedBySettings = false
		state.wasConfigOpen = false
		state.reorder.Cancel()
		state.resetSwitchSlots()
		if !popup.PressedOutside() && available() {
			if fromSettings {
				state.settingsHandle.Focus(c)
			} else {
				state.anchorHandle.Focus(c)
			}
		}
	}
}
