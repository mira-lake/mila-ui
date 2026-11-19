package gallery

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

const toolIconGroupNone = "none"

type toolSemanticCategory struct {
	id          string
	nameKey     string
	examplesKey string
	icon        func() *ui.SVG
	defaultGrp  string
}

var toolSemanticCategories = [...]toolSemanticCategory{
	{"read", "callIconCatRead", "callIconCatReadEx", icons.FileText, "inspect"},
	{"search", "callIconCatSearch", "callIconCatSearchEx", icons.Search, "inspect"},
	{"web", "callIconCatWeb", "callIconCatWebEx", icons.Globe, "inspect"},
	{"edit", "callIconCatEdit", "callIconCatEditEx", icons.FilePenLine, "mutate"},
	{"dispatch", "callIconCatDispatch", "callIconCatDispatchEx", icons.Send, "mutate"},
	{"command", "callIconCatCommand", "callIconCatCommandEx", icons.Terminal, "execute"},
	{"mcp", "callIconCatMCP", "callIconCatMCPEx", icons.Plug, "execute"},
	{"think", "callIconCatThink", "callIconCatThinkEx", icons.Sparkles, "think"},
	{"system", "callIconCatSystem", "callIconCatSystemEx", icons.Shield, toolIconGroupNone},
}

func toolSemanticCategoryIndex(id string) int {
	for i, cat := range toolSemanticCategories {
		if cat.id == id {
			return i
		}
	}
	return -1
}

type toolColorGroup struct {
	id         string
	builtInKey string
	customName string
	tone       card.ToolIconTone
	enabled    bool
}

func (g *toolColorGroup) label(locale string) string {
	if g.customName != "" {
		return g.customName
	}
	return galleryText(locale, g.builtInKey)
}

type toolCallIconSettings struct {
	initialized   bool
	globalEnabled bool
	tab           string
	newGroupName  string
	nextCustomID  int
	groups        []*toolColorGroup
	assignments   [len(toolSemanticCategories)]string
}

func (s *toolCallIconSettings) ensureInit() {
	if s.initialized {
		return
	}
	s.reset()
}

func (s *toolCallIconSettings) reset() {
	s.initialized = true
	s.globalEnabled = true
	if s.tab == "" {
		s.tab = "colors"
	}
	s.newGroupName = ""
	s.nextCustomID = 1
	s.groups = []*toolColorGroup{
		{id: "inspect", builtInKey: "callIconGroupInspect", tone: card.ToolIconInspect, enabled: true},
		{id: "mutate", builtInKey: "callIconGroupMutate", tone: card.ToolIconMutate, enabled: true},
		{id: "execute", builtInKey: "callIconGroupExecute", tone: card.ToolIconExecute, enabled: true},
		{id: "think", builtInKey: "callIconGroupThink", tone: card.ToolIconThink, enabled: true},
	}
	for i, cat := range toolSemanticCategories {
		s.assignments[i] = cat.defaultGrp
	}
}

func (s *toolCallIconSettings) isDefault() bool {
	if !s.initialized {
		return true
	}
	if !s.globalEnabled || len(s.groups) != 4 {
		return false
	}
	defaults := [4]struct {
		id   string
		tone card.ToolIconTone
	}{
		{"inspect", card.ToolIconInspect},
		{"mutate", card.ToolIconMutate},
		{"execute", card.ToolIconExecute},
		{"think", card.ToolIconThink},
	}
	for i, want := range defaults {
		g := s.groups[i]
		if g.id != want.id || g.customName != "" || g.tone != want.tone || !g.enabled {
			return false
		}
	}
	for i, cat := range toolSemanticCategories {
		if s.assignments[i] != cat.defaultGrp {
			return false
		}
	}
	return true
}

func (s *toolCallIconSettings) findGroup(id string) *toolColorGroup {
	if id == "" || id == toolIconGroupNone {
		return nil
	}
	for _, g := range s.groups {
		if g.id == id {
			return g
		}
	}
	return nil
}

func (s *toolCallIconSettings) colorForCategory(t *ui.Theme, catID string) ui.Color {
	s.ensureInit()
	if !s.globalEnabled {
		return ui.Color{}
	}
	idx := toolSemanticCategoryIndex(catID)
	if idx < 0 {
		return ui.Color{}
	}
	g := s.findGroup(s.assignments[idx])
	if g == nil || !g.enabled || g.tone == card.ToolIconNeutral {
		return ui.Color{}
	}
	return card.ToolIconColor(t, g.tone)
}

func (s *toolCallIconSettings) members(groupID string) []toolSemanticCategory {
	var out []toolSemanticCategory
	for i, cat := range toolSemanticCategories {
		if s.assignments[i] == groupID {
			out = append(out, cat)
		}
	}
	return out
}

func (s *toolCallIconSettings) nextUnusedTone() card.ToolIconTone {
	used := make(map[card.ToolIconTone]bool, len(s.groups))
	for _, g := range s.groups {
		used[g.tone] = true
	}
	for _, tone := range card.ToolIconTones() {
		if !used[tone] {
			return tone
		}
	}
	tones := card.ToolIconTones()
	return tones[len(s.groups)%len(tones)]
}

func (s *toolCallIconSettings) addGroup(name string) bool {
	s.ensureInit()
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	id := fmt.Sprintf("custom-%d", s.nextCustomID)
	s.nextCustomID++
	s.groups = append(s.groups, &toolColorGroup{
		id:         id,
		customName: name,
		tone:       s.nextUnusedTone(),
		enabled:    true,
	})
	s.newGroupName = ""
	return true
}

func (s *toolCallIconSettings) deleteGroup(id string) {
	s.ensureInit()
	for i, g := range s.groups {
		if g.id == id {
			s.groups = append(s.groups[:i], s.groups[i+1:]...)
			break
		}
	}
	for i, assigned := range s.assignments {
		if assigned == id {
			s.assignments[i] = toolIconGroupNone
		}
	}
}

func toolIconSwatchNameKey(tone card.ToolIconTone) string {
	switch tone {
	case card.ToolIconInspect:
		return "callIconSwatchSlate"
	case card.ToolIconMutate:
		return "callIconSwatchClay"
	case card.ToolIconExecute:
		return "callIconSwatchSage"
	case card.ToolIconThink:
		return "callIconSwatchPlum"
	case card.ToolIconTeal:
		return "callIconSwatchTeal"
	case card.ToolIconSand:
		return "callIconSwatchSand"
	case card.ToolIconIndigo:
		return "callIconSwatchIndigo"
	case card.ToolIconMoss:
		return "callIconSwatchMoss"
	default:
		return "callIconSwatchNone"
	}
}

func (s *toolCallIconSettings) render(c *ui.Context) {
	s.ensureInit()
	t := c.Theme()
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	ui.Column(c).FillWidth().MaxWidth(780).MinWidth(0).Gap(16).Children(func() {
		// Global master control + reset row.
		ui.Row(c.Key("master")).FillWidth().MinWidth(0).Wrap().Gap(12).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Column(c).Grow(1).MinWidth(200).Gap(2).Children(func() {
				ui.Text(c, text("callIconSettingsMaster")).FontSize(14).FontWeight(600)
				ui.Text(c, text("callIconSettingsHint")).FontSize(12).TextColor(t.TextMuted).LineHeight(1.4)
			})
			ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(func() {
				button.Button(c.Key("reset"), text("callIconSettingsReset"), button.ButtonOptions{
					Icon: icons.RotateCcw(),
					Style: button.ButtonStyle{
						Variant:  button.Quiet,
						Size:     button.Small,
						Disabled: s.isDefault(),
					},
				}).OnClick(func() { s.reset() })
				toggle.Switch(c.Key("global-switch"), &s.globalEnabled, toggle.SwitchOptions{
					Label: text("callIconSettingsMaster"),
				})
			})
		})

		// Live real ToolCall preview strip.
		s.renderLivePreview(c)

		// 2-Tab switcher: Group colors (default) vs Semantic groups.
		tabs := []segmented.SegmentOption{
			{ID: "colors", Label: text("callIconTabColors"), Icon: icons.Palette()},
			{ID: "groups", Label: text("callIconTabGroups"), Icon: icons.Layers()},
		}
		segmented.Segmented(c.Key("settings-tabs"), &s.tab, tabs, segmented.SegmentedOptions{
			Label: text("callIconSettingsTitle"),
			Size:  button.Small,
		})

		if s.tab == "groups" {
			s.renderGroupsTab(c)
		} else {
			s.renderColorsTab(c)
		}
	})
}

func (s *toolCallIconSettings) renderLivePreview(c *ui.Context) {
	t := c.Theme()
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	samples := [...]struct {
		catID   string
		nameKey string
		summary string
		elapsed string
		icon    func() *ui.SVG
	}{
		{"read", "callTraceRead", "ui/card/tool_call.go", "0.1 s", icons.FileText},
		{"edit", "callHeadEditName", "ui/card/tool_call.go", "0.2 s", icons.FilePenLine},
		{"command", "callCommand", "go test ./tests/card", "1.4 s", icons.Terminal},
		{"mcp", "callHeadMcpName", "memory.search", "0.3 s", icons.Plug},
		{"think", "callHeadApproachName", text("callIconPreviewThinkSummary"), "0.8 s", icons.Sparkles},
	}
	var nameWidth float32
	for _, sample := range samples {
		w, _ := c.MeasureText(0, ui.Span{Text: text(sample.nameKey), Font: t.Font, Size: 13, Weight: 600})
		nameWidth = max(nameWidth, float32(math.Ceil(float64(w))))
	}

	surface := t.Surface.Alpha(.34)
	if !t.Dark {
		surface = t.Surface.Alpha(.46)
	}
	ui.Column(c.Key("preview")).FillWidth().MinWidth(0).Padding(10, 12, 12).Gap(6).Radius(10).
		Background(surface).Border(1, t.Border.Alpha(.52)).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Text(c, text("callIconPreviewLabel")).FontSize(11).FontWeight(600).TextColor(t.TextMuted)
			statusKey := "callIconPreviewStateOn"
			if !s.globalEnabled {
				statusKey = "callIconPreviewStateOff"
			}
			ui.Text(c, text(statusKey)).FontSize(11).TextColor(t.TextMuted.Alpha(.84))
		})
		ui.Column(c).FillWidth().MinWidth(0).Gap(5).Children(func() {
			for _, sample := range samples {
				card.ToolCall(c.Key("prev-"+sample.catID), nil, card.ToolCallOptions{
					NameWidth: nameWidth,
					Name:      text(sample.nameKey),
					Icon:      sample.icon(),
					IconColor: s.colorForCategory(t, sample.catID),
					Summary:   sample.summary,
					Status:    text("callDone"),
					Elapsed:   sample.elapsed,
					Succeeded: true,
				})
			}
		})
	})
}

func (s *toolCallIconSettings) renderColorsTab(c *ui.Context) {
	t := c.Theme()
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	ui.Column(c.Key("colors-tab")).FillWidth().MinWidth(0).Gap(10).Children(func() {
		if len(s.groups) == 0 {
			ui.Row(c).FillWidth().MinWidth(0).Padding(14, 14).Radius(8).Border(1, t.Border.Alpha(.54)).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, text("callIconNoGroups")).FontSize(13).TextColor(t.TextMuted)
				button.Button(c.Key("go-groups"), text("callIconTabGroups"), button.ButtonOptions{
					Style: button.ButtonStyle{Variant: button.Neutral, Size: button.Small},
				}).OnClick(func() { s.tab = "groups" })
			})
		} else {
			ui.Column(c.Key("group-list")).FillWidth().MinWidth(0).Radius(8).Border(1, t.Border.Alpha(.62)).Children(func() {
				for i, g := range s.groups {
					group := g
					row := ui.Column(c.Key(group.id)).FillWidth().MinWidth(0).Padding(10, 12).Gap(8)
					if i > 0 {
						row.BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.42))
					}
					row.Children(func() {
						members := s.members(group.id)
						memberNames := make([]string, 0, len(members))
						for _, m := range members {
							memberNames = append(memberNames, text(m.nameKey))
						}
						memberSummary := text("callIconGroupEmpty")
						if len(memberNames) > 0 {
							memberSummary = strings.Join(memberNames, " · ")
						}
						activeTint := card.ToolIconColor(t, group.tone)
						effectiveActive := s.globalEnabled && group.enabled && activeTint.A != 0
						dotColor := t.TextMuted.Alpha(.42)
						if effectiveActive {
							if t.Dark {
								dotColor = activeTint.Mix(t.TextMuted, .34)
							} else {
								dotColor = activeTint.Mix(t.TextMuted, .28)
							}
						}
						groupName := group.label(locale)

						// Row header: dot + title + members + edit members shortcut + per-group switch.
						ui.Row(c).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
							ui.Box(c).Size(9, 9).Radius(4.5).Background(dotColor).Shrink(0).AccessHidden(true)
							ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
								ui.Text(c, groupName).FontSize(13).FontWeight(600).SingleLine().Ellipsis("…")
								ui.Text(c, memberSummary).FontSize(11).TextColor(t.TextMuted).SingleLine().Ellipsis("…").Tooltip(memberSummary)
							})
							manageLabel := galleryText(locale, "callIconManageMembers", map[string]any{"count": len(members)})
							button.Button(c.Key("manage"), manageLabel, button.ButtonOptions{
								Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
							}).OnClick(func() { s.tab = "groups" })
							toggle.Switch(c.Key("enabled"), &group.enabled, toggle.SwitchOptions{
								Label:    galleryText(locale, "callIconGroupToggleLabel", map[string]any{"group": groupName}),
								Disabled: !s.globalEnabled,
							})
						})

						// Swatch picker row: Neutral ("none") + 8 curated dual-theme tones.
						ui.Row(c.Key("swatches")).FillWidth().MinWidth(0).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
							swatch := func(tone card.ToolIconTone) {
								swatchName := text(toolIconSwatchNameKey(tone))
								selected := group.tone == tone
								label := groupName + " · " + swatchName
								btn := ui.ButtonBase(c.Key(int(tone))).Role(ui.RoleRadio).Checked(selected).Label(label).Tooltip(swatchName).
									Size(24, 24).Radius(12).Center().Cursor(ui.CursorPointer).Disabled(!s.globalEnabled)
								base := card.ToolIconColor(t, tone)
								dim := !s.globalEnabled || !group.enabled
								if selected {
									ring := t.TextMuted.Alpha(.65)
									bg := t.Text.Alpha(.07)
									if base.A != 0 && !dim {
										ring = base.Alpha(.82)
										bg = base.Alpha(.14)
									}
									btn.Border(1.5, ring).Background(bg)
								} else if btn.Hovered() {
									btn.Background(t.Text.Alpha(.06))
								}
								btn.OnClick(func() {
									group.tone = tone
									if tone != card.ToolIconNeutral {
										group.enabled = true
									}
								})
								btn.Children(func() {
									if tone == card.ToolIconNeutral {
										ink := t.TextMuted.Alpha(.72)
										if dim {
											ink = t.TextMuted.Alpha(.38)
										}
										ui.Icon(c, icons.Ban()).Size(12, 12).TextColor(ink).AccessHidden(true)
									} else {
										fill := base.Mix(t.TextMuted, .22)
										if dim {
											fill = fill.Alpha(.42)
										}
										ui.Box(c).Size(12, 12).Radius(6).Background(fill).AccessHidden(true)
									}
								})
							}
							swatch(card.ToolIconNeutral)
							for _, tone := range card.ToolIconTones() {
								swatch(tone)
							}
							caption := text(toolIconSwatchNameKey(group.tone))
							if !s.globalEnabled || !group.enabled {
								caption = text("callIconSwatchPaused")
							}
							ui.Text(c, caption).FontSize(11).TextColor(t.TextMuted).PaddingStart(4)
						})
					})
				}
			})
		}

		// Quiet summary for unassigned categories that stay neutral.
		unassigned := s.members(toolIconGroupNone)
		if len(unassigned) > 0 {
			names := make([]string, 0, len(unassigned))
			for _, cat := range unassigned {
				names = append(names, text(cat.nameKey))
			}
			summary := strings.Join(names, " · ")
			ui.Row(c.Key("unassigned")).FillWidth().MinWidth(0).Padding(8, 12).Gap(8).Radius(8).
				Background(t.Surface.Alpha(.28)).Border(1, t.Border.Alpha(.42)).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Text(c, galleryText(locale, "callIconUnassignedSummary", map[string]any{"items": summary})).
					FontSize(12).TextColor(t.TextMuted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(summary)
				button.Button(c.Key("assign-btn"), text("callIconAssignAction"), button.ButtonOptions{
					Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small},
				}).OnClick(func() { s.tab = "groups" })
			})
		}
	})
}

func (s *toolCallIconSettings) renderGroupsTab(c *ui.Context) {
	t := c.Theme()
	locale := c.Locale()
	text := func(key string) string { return galleryText(locale, key) }

	ui.Column(c.Key("groups-tab")).FillWidth().MinWidth(0).Gap(12).Children(func() {
		// Create new custom semantic group.
		ui.Row(c.Key("create-group")).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
			field := input.Input(c.Key("new-name"), &s.newGroupName, input.InputOptions{
				Label:       text("callIconNewGroupLabel"),
				Placeholder: text("callIconNewGroupPlaceholder"),
				Size:        button.Small,
				MaxLength:   24,
			})
			field.Grow(1).MinWidth(0).OnSubmit(func() { s.addGroup(s.newGroupName) })
			button.Button(c.Key("add-group"), text("callIconNewGroupAdd"), button.ButtonOptions{
				Icon: icons.Plus(),
				Style: button.ButtonStyle{
					Variant:  button.Neutral,
					Size:     button.Small,
					Disabled: strings.TrimSpace(s.newGroupName) == "",
				},
			}).OnClick(func() { s.addGroup(s.newGroupName) })
		})

		// Existing group chips with member counts and delete action.
		if len(s.groups) > 0 {
			ui.Row(c.Key("group-chips")).FillWidth().MinWidth(0).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
				for _, g := range s.groups {
					groupID := g.id
					groupName := g.label(locale)
					count := len(s.members(groupID))
					dot := t.TextMuted.Alpha(.48)
					if col := card.ToolIconColor(t, g.tone); col.A != 0 && g.enabled && s.globalEnabled {
						dot = col.Mix(t.TextMuted, .28)
					}
					ui.Row(c.Key("chip-"+groupID)).Padding(3, 6, 3, 9).Gap(6).Radius(6).
						Background(t.Surface.Alpha(.56)).Border(1, t.Border.Alpha(.54)).AlignItems(ui.Center).Children(func() {
						ui.Box(c).Size(7, 7).Radius(3.5).Background(dot).Shrink(0).AccessHidden(true)
						ui.Text(c, fmt.Sprintf("%s · %d", groupName, count)).FontSize(12).FontWeight(500).FontFeatures("tnum")
						delLabel := galleryText(locale, "callIconDeleteGroup", map[string]any{"group": groupName})
						button.IconButton(c.Key("del"), delLabel, icons.X(), button.ButtonStyle{
							Variant: button.Quiet,
							Size:    button.Small,
						}).Size(20, 20).Tooltip(delLabel).OnClick(func() { s.deleteGroup(groupID) })
					})
				}
			})
		}

		// Semantic category -> group assignment table (pure click/select, zero fragile dragging).
		choices := make([]picker.SelectOption, 0, len(s.groups)+1)
		for _, g := range s.groups {
			choices = append(choices, picker.SelectOption{ID: g.id, Label: g.label(locale)})
		}
		choices = append(choices, picker.SelectOption{ID: toolIconGroupNone, Label: text("callIconGroupNone")})

		ui.Column(c.Key("cat-list")).FillWidth().MinWidth(0).Radius(8).Border(1, t.Border.Alpha(.62)).Children(func() {
			for i, cat := range toolSemanticCategories {
				idx := i
				catID := cat.id
				catName := text(cat.nameKey)
				examples := text(cat.examplesKey)
				row := ui.Row(c.Key(catID)).FillWidth().MinWidth(0).Wrap().Padding(8, 12).Gap(10).AlignItems(ui.Center).Justify(ui.SpaceBetween)
				if i > 0 {
					row.BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.42))
				}
				row.Children(func() {
					iconInk := t.TextMuted.Alpha(.88)
					if col := s.colorForCategory(t, catID); col.A != 0 {
						if t.Dark {
							iconInk = col.Mix(t.TextMuted, .52)
						} else {
							iconInk = col.Mix(t.TextMuted, .48)
						}
					}
					ui.Row(c).Grow(1).MinWidth(180).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Icon(c, cat.icon()).Size(14, 14).Shrink(0).TextColor(iconInk).AccessHidden(true)
						ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
							ui.Text(c, catName).FontSize(13).FontWeight(600).SingleLine().Ellipsis("…")
							ui.Text(c, examples).FontSize(11).TextColor(t.TextMuted).SingleLine().Ellipsis("…").Tooltip(examples)
						})
					})
					ui.Box(c).Width(164).Shrink(0).Children(func() {
						picker.Select(c.Key("assign"), &s.assignments[idx], choices, picker.SelectOptions{
							Label: galleryText(locale, "callIconAssignLabel", map[string]any{"category": catName}),
						})
					})
				})
			}
		})
	})
}
