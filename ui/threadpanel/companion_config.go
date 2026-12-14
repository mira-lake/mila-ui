package threadpanel

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
	reduced bool,
	available func() bool,
	onPrefsChange func(CompanionPrefs),
) {
	surface.PopoverWith(anchor, state.config, surface.PopoverOptions{
		Placement: surface.PlacementBelowEnd,
		Width:     overlayW,
		NoPadding: true, Label: prop.Str(labels.SettingsTitle), Configure: func(p ui.Element) { p.TabStop(true).FocusRing(false).AutoFocus() }, OnDismiss: func() {
			if state.configOpenedBySettings {
				state.settingsHandle.Focus()
			} else {
				state.anchorHandle.Focus()
			}
			state.configOpenedBySettings = false
			state.reorder.Cancel()
			state.resetSwitchSlots()
		},
	}, func() {
		state.wasConfigOpen = true
		ordered := getOrdered()
		ui.Column().Key("companion-cfg-body").Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
			ptok := *theme.TokensOf().Peek()
			captionSize := ptok.Typography.Caption
			labelSize := ptok.Typography.Label
			primaryInk := ptok.Text.Primary
			mutedInk := ptok.Text.Muted
			faintInk := ptok.Text.Faint
			hairline := ptok.Border.Hairline

			ui.Row().Key("companion-cfg-header").
				Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Padding(theme.SpaceControl, theme.SpaceControl, theme.SpaceMicro, theme.SpaceControl), style.Gap(theme.SpaceTight)).Children(func() {
				ui.Text(labels.CardsHeading).
					Style(style.FontSize(captionSize), style.FontWeight(600), style.TextColor(mutedInk), style.SingleLine(true), style.Grow(1), style.MinWidth(0))
				ui.Text(labels.DragHint).
					Style(style.FontSize(captionSize), style.TextColor(faintInk), style.SingleLine(true), style.NoShrink(true))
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
						value := ui.NewSignal(slot.val)
						withPanelReduced(reduced, func() {
							toggle.Switch(value, toggle.SwitchOptions{
								Label: prop.Str(cardTitle),
							}).Key(threadPanelSafeKey("companion-cfg-sw-", cardID)).OnChange(func() {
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
						})
					},
				})
			}

			ui.Box().Key("companion-cfg-list-wrap").Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(0, theme.SpaceMicro)).Children(func() {
				mountList := func() {
					reorderlist.List(&state.reorder, items, reorderlist.Options{
						Surface:     reorderlist.SurfaceFlush,
						DragHandle:  reorderlist.HandleRow,
						Compact:     true,
						HideNumbers: true,
						Label:       prop.Str(labels.OrderListLabel),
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
				}
				if reduced {
					theme.WithReducedMotion(readers.FlagOf(prop.True), mountList).Style(style.Width(style.Fill), style.MinWidth(0))
				} else {
					mountList()
				}
			})

			state.globalSwitch.syncHost(prefs.GlobalDisabled)
			ui.Row().Key("companion-cfg-global-row").
				Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Padding(theme.SpaceTight, theme.SpaceControl, theme.SpaceTight, theme.SpaceControl), style.Gap(theme.SpaceTight), style.BorderColor(hairline), style.BorderWidth(1, 0, 0, 0)).
				Children(func() {
					ui.Icon(icons.EyeOff()).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), style.TextColor(mutedInk), style.NoShrink(true)).AccessHidden(true)
					ui.Text(labels.GlobalDisable).Style(style.FontSize(labelSize), style.TextColor(primaryInk), style.SingleLine(true), style.Ellipsis("…"), style.Grow(1), style.MinWidth(0))
					value := ui.NewSignal(state.globalSwitch.val)
					withPanelReduced(reduced, func() {
						toggle.Switch(value, toggle.SwitchOptions{
							Label: prop.Str(labels.GlobalDisable),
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
								}
								if onPrefsChange != nil {
									onPrefsChange(prefs.Clone())
								}
							}
						})
					})
				})
		})
	})
}
