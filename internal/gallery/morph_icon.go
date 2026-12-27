package gallery

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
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
}

type morphIconFamily struct {
	initialized              bool
	Forms, Modules, Previews [1]morphIconDemo
}

func (f *morphIconFamily) ensure() *morphIconFamily {
	if f.initialized {
		return f
	}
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
	*f = morphIconFamily{
		Forms:    [1]morphIconDemo{makeDemo(false)},
		Modules:  [1]morphIconDemo{makeDemo(false)},
		Previews: [1]morphIconDemo{makeDemo(true)},
	}
	f.initialized = true
	return f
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
					bg, border = tok.Selection.Surface, tok.Selection.Border
				}
				if tok.Traits.StrokeElevation {
					bg, border = tok.Surface.Canvas, tok.Border.Subtle
					if active.Get() {
						border = tok.Text.Primary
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
	c := ui.Current()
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
					ui.Text(liveText(morphIconCopy, "MatrixTitle")).Style(theme.TextRoleStyle(theme.TextLabel), style.FontWeight(600), style.TextColor(style.Palette.Text))
					ui.Text(liveText(morphIconCopy, "MatrixHint")).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
				})
				ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
					ui.Textf("%d / %d", activeCount, len(d.Active)).
						Style(theme.Style(func(tok *theme.Tokens) style.Attr {
							return style.Of(style.Font(tok.Typography.MonoFont), style.FontSize(tok.Typography.Caption), style.FontFeatures("tnum"), style.TextColor(tok.Text.Muted), style.NoShrink(true))
						}))

					button.Button(liveText(morphIconCopy, "ToggleAll"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					}).OnClick(func() {
						next := activeCount.Peek() != len(d.Active)
						for i := range d.Active {
							d.Active[i].Set(next)
						}
					})

					button.Button(liveText(morphIconCopy, "Reset"), button.Options{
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
					renderMorphTile(d, item, d.Active[i])
				}
			})
		})

		// 2. Host button composition
		ui.Column().Key("buttons-panel").Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(16, 18), style.Gap(12), theme.Style((*theme.Tokens).PanelStyle)).Children(func() {
			ui.Column().Style(style.Gap(2), style.MinWidth(0)).Children(func() {
				ui.Text(liveText(morphIconCopy, "ButtonsTitle")).Style(theme.TextRoleStyle(theme.TextLabel), style.FontWeight(600), style.TextColor(style.Palette.Text))
				ui.Text(liveText(morphIconCopy, "ButtonsHint")).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted))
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
					item := item
					off, on := liveText(morphIconCopy, item.offKey), liveText(morphIconCopy, item.onKey)
					label := func() string {
						if item.on.Get() {
							return on()
						}
						return off()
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
								role := theme.TextBody
								if small {
									role = theme.TextCaption
								}
								ui.Text(label).Style(theme.Style(func(tok *theme.Tokens) style.Attr {
									ts := tok.Typography.Style(role)
									ts.Weight = style.Medium
									attrs := style.Of(ts.Attr(), style.SingleLine(true), style.LetterSpacing(0))
									w := max(c.ShapeText(off(), attrs, 0).Width, c.ShapeText(on(), attrs, 0).Width)
									return style.Of(attrs, style.MinWidth(float32(math.Ceil(float64(w)))), style.TextAlign(style.Center))
								}))
							}
						},
					}).Role(ui.RoleToggleButton).Checked(item.on).OnClick(toggleFlag(item.on))
				}
			})
		})
	})
}

func renderMorphTile(d *morphIconDemo, item morphIconMeta, on *ui.Signal[bool]) {
	c := ui.Current()
	caption := func() string {
		if on.Get() {
			return morphIconCopy(c.Locale(), item.onKey)
		}
		return morphIconCopy(c.Locale(), item.offKey)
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
		// Keep the shared toggle face, including its checked, hover and pressed states.
		return style.Radius(tok.Radius.Card)
	}))
}

func (s *State) morphIconSections() documentDetail {
	s.MorphIcons.ensure()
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
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					galleryWithReduced(d.Reduced.Get, func() {
						segmented.Segmented(d.Size, []segmented.SegmentOption{
							{ID: "14", Label: "14 DIP"},
							{ID: "16", Label: "16 DIP"},
							{ID: "20", Label: "20 DIP"},
							{ID: "24", Label: "24 DIP"},
						}, segmented.Options{Label: liveText(morphIconCopy, "SizeLabel"), Size: button.Small})
					})

					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: liveText(morphIconCopy, "ReduceMotion")})
				})
			},
		}},
		Code: compiledExample("MorphIcon-01"),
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
	}
}
