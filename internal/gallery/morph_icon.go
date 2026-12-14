package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	Active     [morphIconCount]*ui.Signal[bool]
	BtnSidebar *ui.Signal[bool]
	BtnMenu    *ui.Signal[bool]
	BtnPlay    *ui.Signal[bool]
	BtnCompact *ui.Signal[bool]
	BtnCheck   *ui.Signal[bool]
	BtnPrimary *ui.Signal[bool]
	Size       *ui.Signal[string]
	Reduced    *ui.Signal[bool]
	code       exampleCodeCache
}

type morphIconFamily struct {
	Forms, Modules, Previews [1]morphIconDemo
}

func newMorphIconFamily() morphIconFamily {
	makeDemo := func(preview bool) morphIconDemo {
		d := morphIconDemo{
			Size:    ui.NewSignal("24"),
			Reduced: ui.NewSignal(false),

			BtnSidebar: ui.NewSignal(false),
			BtnMenu:    ui.NewSignal(false),
			BtnPlay:    ui.NewSignal(false),
			BtnCompact: ui.NewSignal(false),
			BtnCheck:   ui.NewSignal(false),
			BtnPrimary: ui.NewSignal(false),
		}
		for i, on := range [morphIconCount]bool{false, true, false, true, true, false, false, true} {
			d.Active[i] = ui.NewSignal(preview && on)
		}
		return d
	}
	return morphIconFamily{
		Forms:    [1]morphIconDemo{makeDemo(false)},
		Modules:  [1]morphIconDemo{makeDemo(false)},
		Previews: [1]morphIconDemo{makeDemo(true)},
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

func renderMorphIconPreview(d *morphIconDemo) {
	ui.Box().Style(style.Columns(style.Repeat(4, style.Fr(1))), style.Gap(8), style.Width(style.Fill)).Children(func() {
		for i, item := range morphIconItems {
			active := d.Active[i]
			ui.Column().Style(style.Padding(8, 6), style.Align(style.Center), style.Justify(style.Center), theme.Style(func(tok *theme.Tokens) style.Attr {
				bg, border := tok.Surface.Inset, tok.Border.Hairline
				if active.Get() {
					bg, border = tok.Surface.Raised, tok.Border.Control
				}
				if tok.Mode == theme.AppearanceBlack {
					bg = tok.Surface.Canvas
					if !active.Get() {
						border = tok.Border.Subtle
					}
				}
				return style.Of(style.Radius(tok.Radius.Control), style.Background(bg), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(border))
			})).Children(func() {
				galleryReduced(true, func() {
					icons.Morph(item.variant, active, icons.MorphOptions{Size: 18, Color: func() style.Color { return style.Palette.Text }})
				})
			})
		}
	})
}

func renderMorphIcon(d *morphIconDemo, contentWidth func() float32) {
	locale := ui.Current().Locale()
	activeCount := ui.NewMemo(func() int {
		n := 0
		for _, on := range d.Active {
			if on.Get() {
				n++
			}
		}
		return n
	})
	columns := func() style.TrackList {
		if w := contentWidth(); w > 0 && w < 520 {
			return style.Repeat(2, style.Fr(1))
		}
		return style.Repeat(4, style.Fr(1))
	}

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
		// 1. All 8 two-state geometric morph recipes
		ui.Column().Key("matrix-panel").Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(16, 18), style.Gap(12), theme.Style((*theme.Tokens).PanelStyle)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
				ui.Column().Style(style.Gap(2), style.MinWidth(0)).Children(func() {
					ui.Text(morphIconCopy(locale, "MatrixTitle")).Style(theme.TextRoleStyle(theme.TextLabel), style.FontWeight(600), style.TextColor(style.Palette.Text))
					ui.Text(morphIconCopy(locale, "MatrixHint")).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
				})
				ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
					ui.Textf("%d / %d", activeCount, len(d.Active)).
						Style(theme.Style(func(tok *theme.Tokens) style.Attr {
							return style.Of(style.Font(tok.Typography.MonoFont), style.FontSize(tok.Typography.Caption), style.FontFeatures("tnum"), style.TextColor(tok.Text.Muted), style.NoShrink(true))
						}))

					button.Button(morphIconCopy(locale, "ToggleAll"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					}).OnClick(func() {
						next := activeCount.Peek() != len(d.Active)
						for i := range d.Active {
							d.Active[i].Set(next)
						}
					})

					button.Button(morphIconCopy(locale, "Reset"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Disabled(func() bool { return activeCount.Get() == 0 }).OnClick(func() {
						for _, on := range d.Active {
							on.Set(false)
						}
					})
				})
			})

			ui.Box().Key("morph-grid").Style(style.Columns(columns), style.Gap(10), style.Width(style.Fill)).Children(func() {
				for i, item := range morphIconItems {
					renderMorphTile(d, item, d.Active[i], locale)
				}
			})
		})

		// 2. Host button composition
		ui.Column().Key("buttons-panel").Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(16, 18), style.Gap(12), theme.Style((*theme.Tokens).PanelStyle)).Children(func() {
			ui.Column().Style(style.Gap(2), style.MinWidth(0)).Children(func() {
				ui.Text(morphIconCopy(locale, "ButtonsTitle")).Style(theme.TextRoleStyle(theme.TextLabel), style.FontWeight(600), style.TextColor(style.Palette.Text))
				ui.Text(morphIconCopy(locale, "ButtonsHint")).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
			})

			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(10), style.Align(style.Center), style.Padding(14, 16), theme.Style(motionStageStyle)).Children(func() {
				for _, item := range []struct {
					on            *ui.Signal[bool]
					icon          icons.MorphVariant
					variant       button.Variant
					offKey, onKey string
				}{
					{d.BtnSidebar, icons.MorphSidebar, button.Neutral, "BtnSidebarLabel", "BtnSidebarLabel"},
					{d.BtnMenu, icons.MorphMenu, button.Neutral, "MenuOff", "MenuOn"},
					{d.BtnPlay, icons.MorphPlay, button.Primary, "PlayOff", "PlayOn"},
					{d.BtnCompact, icons.MorphCompact, button.Quiet, "CompactOff", "CompactOn"},
					{d.BtnCheck, icons.MorphCheck, button.Neutral, "BtnCheckOff", "BtnCheckOn"},
					{d.BtnPrimary, icons.MorphCheck, button.Primary, "BtnApproveOff", "BtnApproveOn"},
				} {
					label := func() string {
						if item.on.Get() {
							return morphIconCopy(locale, item.onKey)
						}
						return morphIconCopy(locale, item.offKey)
					}
					iconOnly := item.icon == icons.MorphSidebar
					small := item.icon == icons.MorphCompact
					size := button.Medium
					if small {
						size = button.Small
					}
					button.Button(label, button.Options{
						Style: button.Style{Variant: item.variant, Size: size, IconOnly: iconOnly},
						Content: func() {
							opt := icons.MorphOptions{Size: theme.IconDefault}
							if small {
								opt.Size = theme.IconSmall
							}
							opt.Color = theme.Color(func(tok *theme.Tokens) style.Color {
								switch item.variant {
								case button.Primary:
									return tok.Action.OnPrimary
								case button.Quiet:
									return tok.Action.OnGhost
								default:
									return tok.Action.OnSecondary
								}
							})
							if item.icon == icons.MorphCheck && item.variant == button.Primary {
								opt.CheckColor = theme.Color(func(tok *theme.Tokens) style.Color { return tok.Action.Primary })
							}
							galleryWithReduced(d.Reduced.Get, func() {
								icons.Morph(item.icon, item.on, opt)
							})
							if !iconOnly {
								ui.Text(label).Style(style.FontWeight(500), style.SingleLine(true), theme.Style(func(tok *theme.Tokens) style.Attr {
									if small {
										return style.FontSize(tok.Typography.Caption)
									}
									return style.FontSize(tok.Typography.Body)
								}))
							}
						},
					}).Role(ui.RoleToggleButton).Checked(item.on).OnClick(toggleFlag(item.on))
				}
			})
		})
	})
}

func renderMorphTile(d *morphIconDemo, item morphIconMeta, on *ui.Signal[bool], locale string) {
	caption := func() string {
		if on.Get() {
			return morphIconCopy(locale, item.onKey)
		}
		return morphIconCopy(locale, item.offKey)
	}
	label := func() string { return fmt.Sprintf("%s: %s", item.title, caption()) }
	button.ToggleButton(on, label, button.Options{
		Style: button.Style{},
		Content: func() {
			ui.Box().Style(style.Width(44), style.Height(44), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				size := func() float32 { return morphIconSizeDIP(d.Size.Get()) }
				galleryWithReduced(d.Reduced.Get, func() {
					icons.Morph(item.variant, on, icons.MorphOptions{Color: func() style.Color { return style.Palette.Text }}).Style(style.Width(size), style.Height(size))
				})
			})
			ui.Column().Style(style.Align(style.Center), style.Justify(style.Center), style.Gap(2)).Children(func() {
				ui.Text(item.title).Style(theme.TextRoleStyle(theme.TextLabel), style.FontWeight(600), style.TextColor(style.Palette.Text), style.SingleLine(true))
				ui.Text(caption).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(theme.Color(func(tok *theme.Tokens) style.Color {
					if on.Get() {
						return tok.Text.Secondary
					}
					return tok.Text.Muted
				})), style.SingleLine(true))
			})
		},
	}).Style(style.Direction(style.Vertical), style.Height(style.Auto), style.Align(style.Center), style.Justify(style.Center), style.Gap(8), style.Padding(14, 10), theme.Style(func(tok *theme.Tokens) style.Attr {
		bg, border := tok.Surface.Inset, tok.Border.Hairline
		hover, press := tok.Surface.Hover, tok.Surface.Pressed
		if on.Get() {
			bg, border = tok.Surface.Raised, tok.Border.Control
		}
		edge := border
		if tok.Mode == theme.AppearanceBlack {
			bg, hover, press = tok.Surface.Canvas, tok.Surface.Canvas, tok.Surface.Canvas
			edge, border = tok.Border.Strong, tok.Border.Subtle
			if on.Get() {
				border = edge
			}
		}
		return style.Of(style.Radius(tok.Radius.Card), style.Background(bg), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(border),
			style.Hover(style.Background(hover), style.BorderColor(edge)), style.Pressed(style.Background(press), style.BorderColor(edge)))
	}))
}

func (d *morphIconDemo) source() string {
	key := morphIconCodeKey{Size: d.Size.Get(), Reduced: d.Reduced.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		size := morphIconSizeDIP(key.Size)
		return fmt.Sprintf(`// open and playing are *ui.Signal[bool] values retained by the host.
theme.WithReducedMotion(ui.NewSignal(%t), func() {
    icons.Morph(icons.MorphMenu, open, icons.MorphOptions{
        Size: %g,
    })

    // Composed inside a host button that owns focus, actions, and accessible labels.
    button.StyleButton(ui.ButtonBase().Style(style.Direction(style.Horizontal), style.Align(style.Center), style.Justify(style.Center)).
        Role(ui.RoleToggleButton).Checked(playing).
        Label("Toggle playback").
        OnClick(func() { playing.Set(!playing.Peek()) }).
        Children(func() {
            icons.Morph(icons.MorphPlay, playing, icons.MorphOptions{
                Size:  theme.IconDefault,
                Color: theme.Color(func(tok *theme.Tokens) style.Color { return tok.Action.OnPrimary }),
            })
            ui.Text(func() string {
                if playing.Get() {
                    return "Stop"
                }
                return "Play"
            }).Style(theme.TextRoleStyle(theme.TextBody), style.FontWeight(500))
        }), button.Style{Variant: button.Primary, Size: button.Medium})
})`, key.Reduced, size)
	})
}

func (s *State) morphIconSections() documentDetail {
	d := &s.MorphIcons.Forms[0]
	if s.Browser.ModuleStageOnly {
		d = &s.MorphIcons.Modules[0]
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: morphIconCopy(s.locale, "Usage"),
			Preview: func(width float32) {
				renderMorphIcon(d, s.previewWidth(width))
			},
			Settings: func() {
				locale := ui.Current().Locale()
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					galleryWithReduced(d.Reduced.Get, func() {
						segmented.Segmented(d.Size, []segmented.SegmentOption{
							{ID: "14", Label: "14 DIP"},
							{ID: "16", Label: "16 DIP"},
							{ID: "20", Label: "20 DIP"},
							{ID: "24", Label: "24 DIP"},
						}, segmented.Options{Label: prop.Str(morphIconCopy(locale, "SizeLabel")), Size: button.Small})
					})

					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: prop.Str(morphIconCopy(locale, "ReduceMotion"))})
				})
			},
		}},
		BuildCode: d.source,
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
		Topic:            "morph-icon", Guide: "icons",
		sourceFile:  "morph_icon.go",
		Measure:     MeasureWide,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.morphIconSections() },
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.morphIconSections(), d.ContentWidth)
		},
	}
}
