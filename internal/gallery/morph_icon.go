package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	morphIconID    = "morph-icon"
	morphIconPage  = 805
	morphIconCount = len(morphIconItems)
)

type morphIconCodeKey struct {
	Size    string
	Reduced bool
}

type morphIconDemo struct {
	Active     [morphIconCount]bool
	BtnSidebar bool
	BtnMenu    bool
	BtnPlay    bool
	BtnCompact bool
	BtnCheck   bool
	BtnPrimary bool
	Size       string
	Reduced    bool
	code       exampleCodeCache[morphIconCodeKey]
}

type morphIconFamily struct {
	Forms, Modules, Previews [1]morphIconDemo
}

func newMorphIconFamily() morphIconFamily {
	live := morphIconDemo{
		Size: "24",
	}
	preview := morphIconDemo{
		Active: [morphIconCount]bool{false, true, false, true, true, false, false, true},
	}
	return morphIconFamily{
		Forms:    [1]morphIconDemo{live},
		Modules:  [1]morphIconDemo{live},
		Previews: [1]morphIconDemo{preview},
	}
}

func morphIconCopy(locale, key string) string {
	return galleryText(locale, "morphIcon"+key)
}

func morphIconSizeDIP(size string) float32 {
	switch size {
	case "14":
		return 14
	case "16":
		return 16
	case "20":
		return 20
	default:
		return 24
	}
}

type morphIconMeta struct {
	variant icons.MorphVariant
	title   string
	offKey  string
	onKey   string
}

var morphIconItems = [...]morphIconMeta{
	{variant: icons.MorphSidebar, title: "Sidebar", offKey: "SidebarOff", onKey: "SidebarOn"},
	{variant: icons.MorphList, title: "List", offKey: "ListOff", onKey: "ListOn"},
	{variant: icons.MorphGrid, title: "Grid", offKey: "GridOff", onKey: "GridOn"},
	{variant: icons.MorphCompact, title: "Compact", offKey: "CompactOff", onKey: "CompactOn"},
	{variant: icons.MorphMenu, title: "Menu", offKey: "MenuOff", onKey: "MenuOn"},
	{variant: icons.MorphSearch, title: "Search", offKey: "SearchOff", onKey: "SearchOn"},
	{variant: icons.MorphPlay, title: "Play", offKey: "PlayOff", onKey: "PlayOn"},
	{variant: icons.MorphCheck, title: "Check", offKey: "CheckOff", onKey: "CheckOn"},
}

func renderMorphIconPreview(c *ui.Context, d *morphIconDemo) {
	tok := theme.TokensFor(c.Theme())
	ui.Grid(c).Columns(4).Gap(8).FillWidth().Children(func() {
		for i, item := range morphIconItems {
			active := d.Active[i]
			cell := ui.Column(c.Key("prev-"+item.variant.String())).Padding(8, 6).Center().Radius(theme.TokensOf(c).Radius.Control)
			if tok.Mode == theme.AppearanceBlack {
				border := tok.Border.Subtle
				if active {
					border = tok.Border.Control
				}
				cell.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, border)
			} else if active {
				cell.Background(tok.Surface.Raised).Border(theme.BorderWidthBase, tok.Border.Control)
			} else {
				cell.Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline)
			}
			cell.Children(func() {
				icons.Morph(c.Key("glyph"), item.variant, active, icons.MorphOptions{
					Size:         18,
					Color:        tok.Text.Primary,
					ReduceMotion: true,
				})
			})
		}
	})
}

func renderMorphIcon(c *ui.Context, d *morphIconDemo, contentWidth float32) {
	tok := theme.TokensFor(c.Theme())
	locale := c.Locale()
	size := morphIconSizeDIP(d.Size)

	activeCount := 0
	for _, on := range d.Active {
		if on {
			activeCount++
		}
	}
	allActive := activeCount == len(d.Active)

	cols := 4
	if contentWidth > 0 && contentWidth < 520 {
		cols = 2
	}

	ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
		// 1. All 8 two-state geometric morph recipes
		tok.ApplyPanel(ui.Column(c.Key("matrix-panel")).FillWidth().MinWidth(0).Padding(16, 18).Gap(12)).Children(func() {
			ui.Row(c).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Column(c).Gap(2).MinWidth(0).Children(func() {
					theme.TokensOf(c).Typography.Apply(ui.Text(c, morphIconCopy(locale, "MatrixTitle")), theme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary)
					theme.TokensOf(c).Typography.Apply(ui.Text(c, morphIconCopy(locale, "MatrixHint")), theme.TextCaption).TextColor(tok.Text.Muted)
				})
				ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf("%d / %d", activeCount, len(d.Active))).
						Font(theme.TokensOf(c).Typography.MonoFont).FontSize(theme.TokensOf(c).Typography.Caption).FontFeatures("tnum").
						TextColor(tok.Text.Muted).Shrink(0)
					c.Key("morph-toggle-all")
					button.Button(c, morphIconCopy(locale, "ToggleAll"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: d.Reduced},
					}).OnClick(func() {
						next := !allActive
						for i := range d.Active {
							d.Active[i] = next
						}
					})
					c.Key("morph-reset")
					button.Button(c, morphIconCopy(locale, "Reset"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: activeCount == 0, ReduceMotion: d.Reduced},
					}).OnClick(func() {
						d.Active = [morphIconCount]bool{}
					})
				})
			})

			ui.Grid(c.Key("morph-grid")).Columns(cols).Gap(10).FillWidth().Children(func() {
				for i, item := range morphIconItems {
					idx := i
					active := d.Active[idx]
					stateText := morphIconCopy(locale, item.offKey)
					if active {
						stateText = morphIconCopy(locale, item.onKey)
					}
					tile := ui.ButtonBase(c.Key("tile-"+item.variant.String())).
						Column().Center().Gap(8).Padding(14, 10).Radius(theme.TokensOf(c).Radius.Card).
						Role(ui.RoleToggleButton).Checked(active).
						Label(fmt.Sprintf("%s: %s", item.title, stateText)).
						OnClick(func() {
							d.Active[idx] = !d.Active[idx]
						})

					if tok.Mode == theme.AppearanceBlack {
						border := tok.Border.Subtle
						if active || tile.Hovered() || tile.Pressed() {
							border = tok.Border.Strong
						}
						tile.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, border)
					} else {
						bg := tok.Surface.Inset
						border := tok.Border.Hairline
						if active {
							bg = tok.Surface.Raised
							border = tok.Border.Control
						}
						if tile.Pressed() {
							bg = tok.Surface.Pressed
						} else if tile.Hovered() {
							bg = tok.Surface.Hover
						}
						tile.Background(bg).Border(theme.BorderWidthBase, border)
					}

					tile.Children(func() {
						ui.Box(c).Size(44, 44).Center().Children(func() {
							icons.Morph(c.Key("glyph"), item.variant, active, icons.MorphOptions{
								Size:         size,
								Color:        tok.Text.Primary,
								ReduceMotion: d.Reduced,
							})
						})
						ui.Column(c).Center().Gap(2).Children(func() {
							theme.TokensOf(c).Typography.Apply(ui.Text(c, item.title), theme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary).SingleLine()
							captionInk := tok.Text.Muted
							if active {
								captionInk = tok.Text.Secondary
							}
							theme.TokensOf(c).Typography.Apply(ui.Text(c, stateText), theme.TextCaption).TextColor(captionInk).SingleLine()
						})
					})
				}
			})
		})

		// 2. Host button composition
		tok.ApplyPanel(ui.Column(c.Key("buttons-panel")).FillWidth().MinWidth(0).Padding(16, 18).Gap(12)).Children(func() {
			ui.Column(c).Gap(2).MinWidth(0).Children(func() {
				theme.TokensOf(c).Typography.Apply(ui.Text(c, morphIconCopy(locale, "ButtonsTitle")), theme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary)
				theme.TokensOf(c).Typography.Apply(ui.Text(c, morphIconCopy(locale, "ButtonsHint")), theme.TextCaption).TextColor(tok.Text.Muted)
			})

			stage := ui.Row(c).FillWidth().Wrap().Gap(10).AlignItems(ui.Center).Padding(14, 16).Radius(theme.TokensOf(c).Radius.Control).
				Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline)
			if tok.Mode == theme.AppearanceBlack {
				stage.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, tok.Border.Subtle)
			}
			stage.Children(func() {
				// Icon-only neutral toggle button (Sidebar)
				sidebarTip := morphIconCopy(locale, "BtnSidebarLabel")
				button.StyleButton(c, ui.ButtonBase(c.Key("btn-sidebar")).Row().Center().
					Role(ui.RoleToggleButton).Checked(d.BtnSidebar).
					Label(sidebarTip).Tooltip(sidebarTip).
					OnClick(func() { d.BtnSidebar = !d.BtnSidebar }).
					Children(func() {
						icons.Morph(c.Key("ic"), icons.MorphSidebar, d.BtnSidebar, icons.MorphOptions{
							Size:         theme.IconDefault,
							Color:        tok.Action.OnSecondary,
							ReduceMotion: d.Reduced,
						})
					}), button.Style{Variant: button.Neutral, Size: button.Medium, IconOnly: true, ReduceMotion: d.Reduced})

				// Neutral button with icon + label (Menu)
				menuText := morphIconCopy(locale, "MenuOff")
				if d.BtnMenu {
					menuText = morphIconCopy(locale, "MenuOn")
				}
				button.StyleButton(c, ui.ButtonBase(c.Key("btn-menu")).Row().Center().
					Role(ui.RoleToggleButton).Checked(d.BtnMenu).
					OnClick(func() { d.BtnMenu = !d.BtnMenu }).
					Children(func() {
						icons.Morph(c.Key("ic"), icons.MorphMenu, d.BtnMenu, icons.MorphOptions{
							Size:         theme.IconDefault,
							Color:        tok.Action.OnSecondary,
							ReduceMotion: d.Reduced,
						})
						ui.Text(c, menuText).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500).SingleLine()
					}), button.Style{Variant: button.Neutral, Size: button.Medium, ReduceMotion: d.Reduced})

				// Primary button with filled morph icon (Play/Stop)
				playText := morphIconCopy(locale, "PlayOff")
				if d.BtnPlay {
					playText = morphIconCopy(locale, "PlayOn")
				}
				button.StyleButton(c, ui.ButtonBase(c.Key("btn-play")).Row().Center().
					Role(ui.RoleToggleButton).Checked(d.BtnPlay).
					OnClick(func() { d.BtnPlay = !d.BtnPlay }).
					Children(func() {
						icons.Morph(c.Key("ic"), icons.MorphPlay, d.BtnPlay, icons.MorphOptions{
							Size:         theme.IconDefault,
							Color:        tok.Action.OnPrimary,
							ReduceMotion: d.Reduced,
						})
						ui.Text(c, playText).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500).SingleLine()
					}), button.Style{Variant: button.Primary, Size: button.Medium, ReduceMotion: d.Reduced})

				// Quiet small button (Compact 14 DIP)
				compactText := morphIconCopy(locale, "CompactOff")
				if d.BtnCompact {
					compactText = morphIconCopy(locale, "CompactOn")
				}
				button.StyleButton(c, ui.ButtonBase(c.Key("btn-compact")).Row().Center().
					Role(ui.RoleToggleButton).Checked(d.BtnCompact).
					OnClick(func() { d.BtnCompact = !d.BtnCompact }).
					Children(func() {
						icons.Morph(c.Key("ic"), icons.MorphCompact, d.BtnCompact, icons.MorphOptions{
							Size:         theme.IconSmall,
							Color:        tok.Action.OnGhost,
							ReduceMotion: d.Reduced,
						})
						ui.Text(c, compactText).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).SingleLine()
					}), button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: d.Reduced})

				// Neutral check button (auto-contrast cutout on surface)
				checkText := morphIconCopy(locale, "BtnCheckOff")
				if d.BtnCheck {
					checkText = morphIconCopy(locale, "BtnCheckOn")
				}
				button.StyleButton(c, ui.ButtonBase(c.Key("btn-check")).Row().Center().
					Role(ui.RoleToggleButton).Checked(d.BtnCheck).
					OnClick(func() { d.BtnCheck = !d.BtnCheck }).
					Children(func() {
						icons.Morph(c.Key("ic"), icons.MorphCheck, d.BtnCheck, icons.MorphOptions{
							Size:         theme.IconDefault,
							Color:        tok.Action.OnSecondary,
							ReduceMotion: d.Reduced,
						})
						ui.Text(c, checkText).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500).SingleLine()
					}), button.Style{Variant: button.Neutral, Size: button.Medium, ReduceMotion: d.Reduced})

				// Primary check button (verifies contrasting checkmark cutout on primary fill)
				approveText := morphIconCopy(locale, "BtnApproveOff")
				if d.BtnPrimary {
					approveText = morphIconCopy(locale, "BtnApproveOn")
				}
				button.StyleButton(c, ui.ButtonBase(c.Key("btn-approve")).Row().Center().
					Role(ui.RoleToggleButton).Checked(d.BtnPrimary).
					OnClick(func() { d.BtnPrimary = !d.BtnPrimary }).
					Children(func() {
						icons.Morph(c.Key("ic"), icons.MorphCheck, d.BtnPrimary, icons.MorphOptions{
							Size:         theme.IconDefault,
							Color:        tok.Action.OnPrimary,
							CheckColor:   tok.Action.Primary,
							ReduceMotion: d.Reduced,
						})
						ui.Text(c, approveText).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500).SingleLine()
					}), button.Style{Variant: button.Primary, Size: button.Medium, ReduceMotion: d.Reduced})
			})
		})
	})
}

func (d *morphIconDemo) source() string {
	key := morphIconCodeKey{Size: d.Size, Reduced: d.Reduced}
	return d.code.get(key, func() string {
		size := morphIconSizeDIP(d.Size)
		return fmt.Sprintf(`// Standalone decorative morphing icon driven by caller-owned state.
icons.Morph(c.Key("menu-glyph"), icons.MorphMenu, open, icons.MorphOptions{
    Size:         %g,
    ReduceMotion: %t,
})

// Composed inside a host button that owns focus, actions, and accessible labels.
button.StyleButton(c, ui.ButtonBase(c.Key("play-toggle")).Row().Center().
    Role(ui.RoleToggleButton).Checked(playing).
    Label("Toggle playback").
    OnClick(func() { playing = !playing }).
    Children(func() {
        icons.Morph(c.Key("play-icon"), icons.MorphPlay, playing, icons.MorphOptions{
            Size:         theme.IconDefault,
            Color:        tok.Action.OnPrimary,
            ReduceMotion: %t,
        })
        ui.Text(c, label).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(500)
    }), button.Style{Variant: button.Primary, Size: button.Medium, ReduceMotion: %t})`, size, d.Reduced, d.Reduced, d.Reduced)
	})
}

func (s *State) morphIconSections() []documentSection {
	d := &s.MorphIcons.Forms[0]
	if s.Browser.ModuleStageOnly {
		d = &s.MorphIcons.Modules[0]
	}
	return []documentSection{
		{ID: "usage", Title: morphIconCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.source()
				ui.Text(c, morphIconCopy(c.Locale(), "Description")).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted).LineHeight(1.6)
			}
			s.documentExample(c, documentExampleOptions{
				ID:      morphIconID,
				Label:   morphIconCopy(c.Locale(), "Usage"),
				Code:    code,
				Preview: func() { renderMorphIcon(c, d, width) },
				Settings: func() {
					ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
						c.Key("morph-size")
						segmented.Segmented(c, &d.Size, []segmented.SegmentOption{
							{ID: "14", Label: "14 DIP"},
							{ID: "16", Label: "16 DIP"},
							{ID: "20", Label: "20 DIP"},
							{ID: "24", Label: "24 DIP"},
						}, segmented.Options{Label: morphIconCopy(c.Locale(), "SizeLabel"), Size: button.Small, ReduceMotion: d.Reduced})
						c.Key("morph-reduce")
						checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: morphIconCopy(c.Locale(), "ReduceMotion")})
					})
				},
			})
		}},
		{ID: "contract", Title: morphIconCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, morphIconCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func morphIconCatalogEntry() CatalogEntry {
	name := galleryText("zh-Hans", "catalog_morph_icon_name")
	return CatalogEntry{
		Index:            morphIconPage,
		ID:               morphIconID,
		Name:             name,
		ShortName:        name,
		Purpose:          galleryText("zh-Hans", "catalog_morph_icon_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "双态变形图标",
		Category:         "基础与动作",
		Topic:            "morph-icon",
		sourceFile:       "morph_icon.go",
		Measure:          MeasureWide,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.morphIconSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.morphIconSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
