package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var hoverCardIDs = []string{
	"hover-card-inline",
	"hover-card-handoff",
	"hover-card-placement",
}

const hoverCardBasePage = 620

func hoverCardIndex(id string) int { return slices.Index(hoverCardIDs, id) }

func hoverCardCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "hoverCard"+key, args...)
}

type hoverCardCodeKey struct {
	Locale            string
	Placement         string
	Disabled, Reduced bool
}

type hoverCardDemo struct {
	Seeded      bool
	Scope       hovercard.Scope
	LastOpened  string
	Activations int
	Selected    string
	Placement   string
	Disabled    bool
	Reduced     bool
	code        exampleCodeCache[hoverCardCodeKey]
}

type hoverCardFamily struct {
	Forms    [3]hoverCardDemo
	Modules  [3]hoverCardDemo
	Previews [3]hoverCardDemo
}

func (d *hoverCardDemo) ensureSeeded() {
	if d.Seeded {
		return
	}
	d.Selected = "overlay-timing-audit"
	d.Placement = "bottom"
	d.Seeded = true
}

func (d *hoverCardDemo) placementEnum() (hovercard.Placement, string) {
	switch d.Placement {
	case "top":
		return hovercard.Top, "hovercard.Top"
	case "end":
		return hovercard.EndStart, "hovercard.EndStart"
	case "start":
		return hovercard.StartStart, "hovercard.StartStart"
	default:
		return hovercard.BottomStart, "hovercard.BottomStart"
	}
}

func hoverCardTokens(c *ui.Context, app *theme.Appearance) theme.Tokens {
	if app != nil && app.Theme == c.Theme() {
		return theme.TokensForAppearance(app)
	}
	return theme.TokensFor(c.Theme())
}

// hoverCardTriggerChip styles inline reference triggers to match Composer-07's
// compact rounded-rectangle attachment chips (6 DIP radius, direct small icon,
// subtle light/dark elevation, and single-stroke OLED perimeter feedback).
func hoverCardTriggerChip(c *ui.Context, app *theme.Appearance, label string, icon *ui.SVG, tint ui.Color, active bool) ui.Element {
	tok := hoverCardTokens(c, app)
	black := tok.Mode == theme.AppearanceBlack
	b := ui.ButtonBase(c).
		Height(26).
		Padding(0, 8).
		Gap(6).
		Radius(theme.RadiusControl).
		AlignItems(ui.Center).
		Cursor(ui.CursorPointer).
		Label(label)
	bg := tok.Surface.Raised
	border := tok.Border.Control
	if black {
		bg = tok.Surface.Canvas
	}
	hovered := b.Hovered() && !b.IsDisabled()
	pressed := b.Pressed() && !b.IsDisabled()
	switch {
	case pressed:
		if black {
			border = tok.Action.SecondaryBorderPressed
		} else {
			bg = tok.Surface.Pressed
			border = tok.Border.Strong
		}
	case active:
		border = tok.Selection.Border
		if !black {
			bg = tok.Selection.Surface
		}
	case hovered:
		border = tok.Border.Strong
		if !black {
			bg = tok.Surface.Hover
		}
	}
	b.Background(bg).Border(theme.BorderWidthBase, border)
	tok.Shadow.Subtle.Apply(b)
	if black {
		b.FocusRing(false)
		if b.Focused() {
			b.BorderColor(tok.Focus.Ring)
			if b.FocusVisible() && tok.Focus.Width > theme.BorderWidthStrong {
				b.InsetShadow(0, 0, 0, tok.Focus.Width-1, tok.Focus.Ring)
			}
		}
	} else {
		tok.ConfigureFocusRing(b, false)
	}
	b.Children(func() {
		cTint := tint
		if cTint.A == 0 {
			cTint = tok.Brand.Primary
		}
		ui.Icon(c, icon).Size(13, 13).Shrink(0).TextColor(cTint).AccessHidden(true)
		ui.Text(c, label).FontSize(12).FontWeight(500).TextColor(tok.Text.Primary).SingleLine()
	})
	return b
}

func renderHoverCardPreview(c *ui.Context, index int, d *hoverCardDemo, app *theme.Appearance) {
	d.ensureSeeded()
	t := c.Theme()
	pal := theme.Colors(t.Dark)
	activeID := d.Scope.ActiveID()

	ui.Row(c).FillWidth().MinWidth(0).MinHeight(124).Padding(10, 0).Center().Children(func() {
		surface.Card(c, surface.CardInfo).MaxWidth(480).MinWidth(0).Padding(18, 22).Children(func() {
			ui.Row(c).Wrap().Gap(10).Center().Children(func() {
				switch index {
				case 0:
					c.Key("preview-inline")
					chip := hoverCardTriggerChip(c, app, "internal/http/router.go", icons.Must("file-code"), pal.Brand, activeID == "preview-router")
					hovercard.HoverCard(c, chip, hovercard.Options{
						ID:         "preview-router",
						Scope:      &d.Scope,
						Appearance: app,
					}, func() {
						hovercard.Summary(c, hovercard.SummaryOptions{
							Icon:       icons.Must("file-code"),
							IconColor:  pal.Brand,
							Title:      hoverCardCopy(c.Locale(), "RefFileTitle"),
							Subtitle:   "internal/http/router.go",
							Monospace:  true,
							Body:       hoverCardCopy(c.Locale(), "RefFileBody"),
							FooterIcon: icons.Must("clock"),
							Footer:     hoverCardCopy(c.Locale(), "RefFileFooter"),
						})
					})
				case 1:
					for i, item := range []struct {
						id, label, icon string
						tint            ui.Color
					}{
						{"preview-s0", "feat/hover-corridor", "terminal", t.Accent},
						{"preview-s1", "router.go", "file-code", pal.Brand},
					} {
						c.Key(i)
						chip := hoverCardTriggerChip(c, app, item.label, icons.Must(item.icon), item.tint, activeID == item.id)
						titleKey := fmt.Sprintf("Row%dTitle", i*2)
						bodyKey := fmt.Sprintf("Row%dBody", i*2)
						hovercard.HoverCard(c, chip, hovercard.Options{
							ID:         item.id,
							Scope:      &d.Scope,
							Appearance: app,
						}, func() {
							hovercard.Summary(c, hovercard.SummaryOptions{
								Icon:      icons.Must(item.icon),
								IconColor: item.tint,
								Title:     hoverCardCopy(c.Locale(), titleKey),
								Subtitle:  item.label,
								Monospace: true,
								Body:      hoverCardCopy(c.Locale(), bodyKey),
							})
						})
					}
				default:
					c.Key("preview-top")
					chip := hoverCardTriggerChip(c, app, hoverCardCopy(c.Locale(), "ManifestTrigger"), icons.Must("sliders-horizontal"), t.Accent, activeID == "preview-manifest")
					hovercard.HoverCard(c, chip, hovercard.Options{
						ID:         "preview-manifest",
						Scope:      &d.Scope,
						Placement:  hovercard.Top,
						Appearance: app,
					}, func() {
						hovercard.Summary(c, hovercard.SummaryOptions{
							Icon:      icons.Must("sliders-horizontal"),
							IconColor: t.Accent,
							Title:     hoverCardCopy(c.Locale(), "ManifestTitle"),
							Subtitle:  "mygo.json",
							Monospace: true,
							Body:      hoverCardCopy(c.Locale(), "ManifestBody"),
						})
					})
				}
			})
		})
	})
}

func renderHoverCardInline(c *ui.Context, d *hoverCardDemo, app *theme.Appearance) {
	d.ensureSeeded()
	t := c.Theme()
	pal := theme.Colors(t.Dark)
	locale := c.Locale()
	activeID := d.Scope.ActiveID()

	activate := func(target string) {
		d.LastOpened = target
		d.Activations++
	}

	ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Padding(4, 0, 20, 0).Children(func() {
		surface.Card(c, surface.CardInfo).FillWidth().MaxWidth(580).MinWidth(0).Padding(18, 20).Gap(14).Children(func() {
			ui.Column(c).FillWidth().MinWidth(0).Gap(4).Children(func() {
				ui.Text(c, hoverCardCopy(locale, "NoteHeading")).FontSize(15).FontWeight(600)
				ui.Text(c, hoverCardCopy(locale, "NoteLead")).FontSize(13).LineHeight(1.55).TextColor(pal.Secondary)
			})

			tok := hoverCardTokens(c, app)
			ui.Row(c).FillWidth().MinWidth(0).Wrap().GapX(8).GapY(8).AlignItems(ui.Center).Children(func() {
				c.Key("ref-file")
				fileChip := hoverCardTriggerChip(c, app, "internal/http/router.go", icons.Must("file-code"), tok.Brand.Primary, activeID == "ref-file")
				fileChip.OnClick(func() { activate("internal/http/router.go") })
				hovercard.HoverCard(c, fileChip, hovercard.Options{
					ID:           "ref-file",
					Scope:        &d.Scope,
					Disabled:     d.Disabled,
					ReduceMotion: d.Reduced,
					Appearance:   app,
				}, func() {
					hovercard.Summary(c, hovercard.SummaryOptions{
						Icon:      icons.Must("file-code"),
						IconColor: pal.Brand,
						Title:     hoverCardCopy(locale, "RefFileTitle"),
						Subtitle:  "internal/http/router.go",
						Monospace: true,
						Status: func() {
							diffviewer.DiffStats(c, diffviewer.DiffStatsOptions{
								Added:   48,
								Deleted: 11,
								Status:  diffviewer.StatsComplete,
							})
						},
						Body: hoverCardCopy(locale, "RefFileBody"),
						Metrics: []hovercard.Metric{
							{Value: hoverCardCopy(locale, "RefFileMetric0Val"), Label: hoverCardCopy(locale, "RefFileMetric0Label")},
							{Value: hoverCardCopy(locale, "RefFileMetric1Val"), Label: hoverCardCopy(locale, "RefFileMetric1Label")},
						},
						FooterIcon: icons.Must("clock"),
						Footer:     hoverCardCopy(locale, "RefFileFooter"),
					})
				})

				c.Key("ref-session")
				sessChip := hoverCardTriggerChip(c, app, "overlay-focus-audit", icons.Must("terminal"), t.Accent, activeID == "ref-session")
				sessChip.OnClick(func() { activate("overlay-focus-audit") })
				hovercard.HoverCard(c, sessChip, hovercard.Options{
					ID:           "ref-session",
					Scope:        &d.Scope,
					Disabled:     d.Disabled,
					ReduceMotion: d.Reduced,
					Appearance:   app,
				}, func() {
					hovercard.Summary(c, hovercard.SummaryOptions{
						Icon:      icons.Must("terminal"),
						IconColor: t.Accent,
						Title:     hoverCardCopy(locale, "RefSessionTitle"),
						Subtitle:  "feat/overlay-focus",
						Monospace: true,
						Status: func() {
							tag.Tag(c, hoverCardCopy(locale, "RefSessionTag"), tag.Options{Tone: tag.TagSuccess})
						},
						Body: hoverCardCopy(locale, "RefSessionBody"),
						Metrics: []hovercard.Metric{
							{Value: hoverCardCopy(locale, "RefSessionMetric0Val"), Label: hoverCardCopy(locale, "RefSessionMetric0Label")},
							{Value: hoverCardCopy(locale, "RefSessionMetric1Val"), Label: hoverCardCopy(locale, "RefSessionMetric1Label")},
						},
						FooterIcon: icons.Must("git-branch"),
						Footer:     hoverCardCopy(locale, "RefSessionFooter"),
					})
				})

				c.Key("ref-spec")
				specChip := hoverCardTriggerChip(c, app, "surface.md#popover", icons.Must("link-2"), tok.Text.Secondary, activeID == "ref-spec")
				specChip.OnClick(func() { activate("docs/components/surface.md#popover") })
				hovercard.HoverCard(c, specChip, hovercard.Options{
					ID:           "ref-spec",
					Scope:        &d.Scope,
					Disabled:     d.Disabled,
					ReduceMotion: d.Reduced,
					Appearance:   app,
				}, func() {
					hovercard.Summary(c, hovercard.SummaryOptions{
						Icon:      icons.Must("link-2"),
						IconColor: tok.Text.Secondary,
						Title:     hoverCardCopy(locale, "RefSpecTitle"),
						Subtitle:  "docs/components/surface.md#popover",
						Monospace: true,
						Body:      hoverCardCopy(locale, "RefSpecBody"),
						Metrics: []hovercard.Metric{
							{Value: hoverCardCopy(locale, "RefSpecMetric0Val"), Label: hoverCardCopy(locale, "RefSpecMetric0Label")},
							{Value: hoverCardCopy(locale, "RefSpecMetric1Val"), Label: hoverCardCopy(locale, "RefSpecMetric1Label")},
						},
						FooterIcon: icons.Must("book-open"),
						Footer:     hoverCardCopy(locale, "RefSpecFooter"),
					})
				})
			})

			ui.Text(c, hoverCardCopy(locale, "InlineHint")).FontSize(theme.FontCaption).TextColor(t.TextMuted)
		})
	})
}

func renderHoverCardHandoff(c *ui.Context, d *hoverCardDemo, app *theme.Appearance) {
	d.ensureSeeded()
	t := c.Theme()
	pal := theme.Colors(t.Dark)
	locale := c.Locale()
	activeID := d.Scope.ActiveID()

	type rowSpec struct {
		id, icon string
		tint     ui.Color
		mono     bool
		idx      int
	}
	rows := []rowSpec{
		{"overlay-timing-audit", "terminal", t.Accent, false, 0},
		{"wasm-bundle-trim", "cpu", t.Success, false, 1},
		{"internal/http/router.go", "file-code", pal.Brand, true, 2},
		{"cmd/gallery/main.go", "file-code", pal.Secondary, true, 3},
	}

	winW, _ := c.Size()
	justify := ui.Center
	if winW > 0 && winW < 960 {
		justify = ui.Start
	}
	ui.Row(c).FillWidth().MinWidth(0).MinHeight(228).AlignItems(ui.Start).Justify(justify).Children(func() {
		surface.Card(c, surface.CardInfo).FillWidth().MaxWidth(396).MinWidth(0).Padding(12).Gap(8).Children(func() {
			ui.Text(c, hoverCardCopy(locale, "ListHeading")).
				FontSize(theme.FontCaption).
				FontWeight(600).
				TextColor(t.TextMuted).
				Margin(2, 4, 2, 4)

			ui.Column(c).FillWidth().MinWidth(0).Gap(4).Children(func() {
				for _, r := range rows {
					c.Key(r.id)
					title := hoverCardCopy(locale, fmt.Sprintf("Row%dTitle", r.idx))
					meta := hoverCardCopy(locale, fmt.Sprintf("Row%dMeta", r.idx))
					sub := hoverCardCopy(locale, fmt.Sprintf("Row%dSub", r.idx))
					body := hoverCardCopy(locale, fmt.Sprintf("Row%dBody", r.idx))
					selected := d.Selected == r.id
					active := activeID == r.id

					tok := hoverCardTokens(c, app)
					black := tok.Mode == theme.AppearanceBlack
					rowBtn := ui.ButtonBase(c).
						FillWidth().
						MinWidth(0).
						MinHeight(40).
						Padding(8, 6, 8, 10).
						Gap(10).
						Radius(theme.RadiusCard).
						AlignItems(ui.Center).
						Justify(ui.Start).
						Cursor(ui.CursorPointer).
						Label(title)
					bg := ui.Transparent
					border := ui.Transparent
					if active {
						border = tok.Selection.Border
						if black {
							bg = tok.Surface.Canvas
						} else {
							bg = tok.Selection.Surface
						}
					} else if selected {
						if black {
							bg = tok.Surface.Canvas
							border = tok.Border.Base
						} else {
							bg = tok.Surface.Subtle
							border = tok.Border.Subtle
						}
					}
					if black {
						rowBtn.FocusRing(false)
					}
					if rowBtn.Pressed() {
						if black {
							bg = tok.Surface.Canvas
							border = tok.Action.SecondaryBorderPressed
						} else {
							bg = tok.Surface.Pressed
							border = tok.Border.Strong
						}
					} else if black && rowBtn.FocusVisible() {
						bg = tok.Surface.Canvas
						border = tok.Focus.Ring
					} else if rowBtn.Hovered() && !active {
						if black {
							bg = tok.Surface.Canvas
							border = tok.Border.Strong
						} else {
							bg = tok.Surface.Hover
							border = tok.Border.Subtle
						}
					}
					rowBtn.Background(bg).Border(theme.BorderWidthBase, border)
					rowBtn.Children(func() {
						ui.Icon(c, icons.Must(r.icon)).Size(16, 16).Shrink(0).TextColor(r.tint)
						txt := ui.Text(c, title).Grow(1).MinWidth(0).FontSize(13).FontWeight(500).SingleLine().Ellipsis("…")
						if r.mono {
							txt.Font("monospace")
						}
						// Reserve a permanent trailing indicator slot so activating a
						// preview never shifts the timestamp or shrinks title width.
						ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(6).Children(func() {
							ui.Text(c, meta).Shrink(0).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(tok.Text.Muted)
							indicator := ui.Transparent
							if active {
								indicator = tok.Selection.Mark
							}
							ui.Box(c).Size(2.5, 16).Shrink(0).Radius(theme.RadiusMicro).Background(indicator)
						})
					})
					rowBtn.OnClick(func() {
						d.Selected = r.id
					})

					hovercard.HoverCard(c, rowBtn, hovercard.Options{
						ID:           r.id,
						Scope:        &d.Scope,
						Placement:    hovercard.EndStart,
						ReduceMotion: d.Reduced,
						Appearance:   app,
					}, func() {
						hovercard.Summary(c, hovercard.SummaryOptions{
							Icon:       icons.Must(r.icon),
							IconColor:  r.tint,
							Title:      title,
							Subtitle:   sub,
							Monospace:  true,
							Body:       body,
							FooterIcon: icons.Must("clock"),
							Footer:     meta,
						})
					})
				}
			})
		})
	})
}

func renderHoverCardPlacement(c *ui.Context, d *hoverCardDemo, app *theme.Appearance) {
	d.ensureSeeded()
	t := c.Theme()
	pal := theme.Colors(t.Dark)
	locale := c.Locale()
	placement, _ := d.placementEnum()
	activeID := d.Scope.ActiveID()
	winW, _ := c.Size()
	narrow := winW > 0 && winW < 620

	surface.Card(c, surface.CardInfo).FillWidth().MaxWidth(680).MinWidth(0).Padding(0).Gap(0).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(0).AlignItems(ui.Stretch).Children(func() {
			if !c.WindowHidden() {
				c.Key("placement-rail")
				rail := ui.Column(c).MinWidth(0).Padding(14).Gap(8)
				if narrow {
					rail.FillWidth().BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(0.55))
				} else {
					rail.Width(148).Shrink(0).BorderWidth(0, 1, 0, 0).BorderColor(t.Border.Alpha(0.55))
				}
				rail.Children(func() {
					ui.Text(c, hoverCardCopy(locale, "PlaceLabel")).
						FontSize(11.5).FontWeight(600).TextColor(t.TextMuted).Margin(0, 4, 2, 4)

					opts := []struct{ id, key string }{
						{"bottom", "PlaceBottom"},
						{"top", "PlaceTop"},
						{"end", "PlaceEnd"},
						{"start", "PlaceStart"},
					}
					list := ui.Column(c).FillWidth().Gap(3)
					if narrow {
						list = ui.Row(c).FillWidth().Wrap().Gap(6)
					}
					list.Children(func() {
						for _, opt := range opts {
							c.Key(opt.id)
							lbl := hoverCardCopy(locale, opt.key)
							sel := d.Placement == opt.id
							b := ui.ButtonBase(c).
								MinHeight(28).
								Padding(5, 9).
								Radius(6).
								AlignItems(ui.Center).
								Justify(ui.Start).
								Role(ui.RoleRadio).
								Checked(sel).
								Label(lbl)
							if !narrow {
								b.FillWidth()
							}
							bg := ui.Transparent
							fg := pal.Secondary
							border := ui.Transparent
							if sel {
								bg = t.Surface
								fg = t.Text
								border = t.Border.Alpha(0.85)
							} else if b.Hovered() {
								bg = t.SurfaceHover
								fg = t.Text
							}
							b.Background(bg).Border(1, border)
							b.Children(func() {
								w := 400
								if sel {
									w = 600
								}
								ui.Text(c, lbl).FontSize(12).FontWeight(w).TextColor(fg).SingleLine()
							})
							b.OnClick(func() {
								d.Placement = opt.id
							})
						}
					})
				})
			}

			ui.Row(c).Grow(1).MinWidth(220).Wrap().Gap(14).Padding(36, 20, 40, 20).
				AlignItems(ui.Center).Justify(ui.Center).MinHeight(156).Children(func() {
				c.Key("manifest-trigger")
				mBtn := hoverCardTriggerChip(c, app, hoverCardCopy(locale, "ManifestTrigger"), icons.Must("sliders-horizontal"), t.Accent, activeID == "manifest")
				hovercard.HoverCard(c, mBtn, hovercard.Options{
					ID:           "manifest",
					Scope:        &d.Scope,
					Placement:    placement,
					ReduceMotion: d.Reduced,
					Appearance:   app,
				}, func() {
					hovercard.Summary(c, hovercard.SummaryOptions{
						Icon:      icons.Must("sliders-horizontal"),
						IconColor: t.Accent,
						Title:     hoverCardCopy(locale, "ManifestTitle"),
						Subtitle:  "mygo.json",
						Monospace: true,
						Body:      hoverCardCopy(locale, "ManifestBody"),
						Metrics: []hovercard.Metric{
							{Value: hoverCardCopy(locale, "ManifestMetric0Val"), Label: hoverCardCopy(locale, "ManifestMetric0Label")},
							{Value: hoverCardCopy(locale, "ManifestMetric1Val"), Label: hoverCardCopy(locale, "ManifestMetric1Label")},
						},
						FooterIcon: icons.Must("compass"),
						Footer:     hoverCardCopy(locale, "ManifestFooter"),
					})
				})

				c.Key("log-trigger")
				lBtn := hoverCardTriggerChip(c, app, hoverCardCopy(locale, "LogTrigger"), icons.Must("scroll-text"), pal.Brand, activeID == "verification-log")
				hovercard.HoverCard(c, lBtn, hovercard.Options{
					ID:           "verification-log",
					Scope:        &d.Scope,
					Placement:    placement,
					MaxHeight:    208,
					ReduceMotion: d.Reduced,
					Appearance:   app,
				}, func() {
					hovercard.Summary(c, hovercard.SummaryOptions{
						Icon:      icons.Must("scroll-text"),
						IconColor: pal.Brand,
						Title:     hoverCardCopy(locale, "LogTitle"),
						Subtitle:  hoverCardCopy(locale, "LogSub"),
						Monospace: true,
						Extra: func() {
							ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(0.60)).Margin(0, 0, 2, 0)
							for i := range 8 {
								c.Key(i)
								ui.Text(c, hoverCardCopy(locale, fmt.Sprintf("LogLine%d", i))).
									FontSize(12).
									LineHeight(1.5).
									Font("monospace").
									TextColor(pal.Secondary).
									Selectable()
							}
						},
					})
				})
			})
		})
	})
}

func hoverCardSource(index int, language string, key hoverCardCodeKey) string {
	switch index {
	case 1:
		return fmt.Sprintf(`var scope hovercard.Scope
for _, item := range items {
    c.Key(item.ID)
    row := button.Button(c, item.Title, button.Options{})
    row.OnClick(func() { selected = item.ID })
    hovercard.HoverCard(c, row, hovercard.Options{
        ID:           item.ID,
        Scope:        &scope,
        Placement:    hovercard.EndStart,
        ReduceMotion: %t,
        Appearance:   app,
    }, func() {
        hovercard.Summary(c, hovercard.SummaryOptions{
            Icon:      item.Icon,
            Title:     item.Title,
            Subtitle:  item.Subtitle,
            Monospace: true,
            Body:      item.Summary,
            Footer:    item.Updated,
        })
    })
}`, key.Reduced)
	case 2:
		placeSym := "hovercard.BottomStart"
		switch key.Placement {
		case "top":
			placeSym = "hovercard.Top"
		case "end":
			placeSym = "hovercard.EndStart"
		case "start":
			placeSym = "hovercard.StartStart"
		}
		return fmt.Sprintf(`c.Key("verification-log")
trigger := button.Button(c, %q, button.Options{})
hovercard.HoverCard(c, trigger, hovercard.Options{
    ID:           "verification-log",
    Placement:    %s,
    MaxHeight:    208,
    ReduceMotion: %t,
    Appearance:   app,
}, func() {
    hovercard.Summary(c, hovercard.SummaryOptions{
        Icon:      icons.Must("scroll-text"),
        Title:     %q,
        Subtitle:  %q,
        Monospace: true,
        Extra: func() {
            for i, line := range logLines {
                c.Key(i)
                ui.Text(c, line).FontSize(12).Font("monospace").Selectable()
            }
        },
    })
})`, hoverCardCopy(language, "LogTrigger"), placeSym, key.Reduced, hoverCardCopy(language, "LogTitle"), hoverCardCopy(language, "LogSub"))
	default:
		return fmt.Sprintf(`c.Key("ref-file")
chip := button.Button(c, "internal/http/router.go", button.Options{})
chip.OnClick(func() { openFile("internal/http/router.go") })
hovercard.HoverCard(c, chip, hovercard.Options{
    ID:           "ref-file",
    Scope:        &scope,
    Disabled:     %t,
    ReduceMotion: %t,
    Appearance:   app,
}, func() {
    hovercard.Summary(c, hovercard.SummaryOptions{
        Icon:       icons.Must("file-code"),
        Title:      %q,
        Subtitle:   "internal/http/router.go",
        Monospace:  true,
        Body:       %q,
        Metrics:    []hovercard.Metric{{Value: %q, Label: %q}},
        FooterIcon: icons.Must("clock"),
        Footer:     %q,
    })
})`, key.Disabled, key.Reduced,
			hoverCardCopy(language, "RefFileTitle"),
			hoverCardCopy(language, "RefFileBody"),
			hoverCardCopy(language, "RefFileMetric0Val"),
			hoverCardCopy(language, "RefFileMetric0Label"),
			hoverCardCopy(language, "RefFileFooter"))
	}
}

func (s *State) hoverCardSections(index int) []documentSection {
	d := &s.HoverCards.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.HoverCards.Modules[index]
	}
	d.ensureSeeded()
	id := hoverCardIDs[index]

	return []documentSection{
		{ID: "usage", Title: hoverCardCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
			locale := c.Locale()
			key := hoverCardCodeKey{Locale: locale, Placement: d.Placement, Disabled: d.Disabled, Reduced: d.Reduced}
			code := ""
			if !s.Browser.ModuleStageOnly {
				code = d.code.get(key, func() string {
					return hoverCardSource(index, locale, key)
				})
				ui.Text(c, hoverCardCopy(locale, fmt.Sprintf("Desc%d", index))).
					FontSize(theme.FontBody).LineHeight(1.6).TextColor(c.Theme().TextMuted)
			}
			app := s.Appearance
			opts := documentExampleOptions{
				ID:    id,
				Label: hoverCardCopy(locale, "Usage"),
				Code:  code,
				Preview: func() {
					// The browser retains the detail under a hidden parent.
					// Unmount its triggers so their preview scope can release.
					if s.Mode != "" && !s.Browser.ModuleStageOnly {
						return
					}
					switch index {
					case 1:
						renderHoverCardHandoff(c, d, app)
					case 2:
						renderHoverCardPlacement(c, d, app)
					default:
						renderHoverCardInline(c, d, app)
					}
				},
				Settings: func() {
					ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
						checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: hoverCardCopy(locale, "Reduced")})
						if index == 0 {
							checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: hoverCardCopy(locale, "Disabled")})
						}
					})
				},
			}
			if index == 0 {
				opts.Feedback = func() {
					t := c.Theme()
					pal := theme.Colors(t.Dark)
					msg := hoverCardCopy(locale, "FeedbackIdle")
					active := d.LastOpened != ""
					if active {
						msg = hoverCardCopy(locale, "FeedbackOpened", map[string]any{
							"target": d.LastOpened,
							"count":  d.Activations,
						})
					}
					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						if active {
							ui.Icon(c, icons.Must("circle-check")).Size(13, 13).TextColor(t.Success)
						}
						col := t.TextMuted
						if active {
							col = pal.Secondary
						}
						ui.Text(c, msg).Role(ui.RoleStatus).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(col)
					})
				}
			} else if index == 1 {
				opts.Feedback = func() {
					t := c.Theme()
					pal := theme.Colors(t.Dark)
					activeID := d.Scope.ActiveID()
					activeLabel := activeID
					if activeLabel == "" {
						activeLabel = hoverCardCopy(locale, "ListNone")
					}
					msg := hoverCardCopy(locale, "ListFeedback", map[string]any{
						"selected": d.Selected,
						"active":   activeLabel,
					})
					col := t.TextMuted
					if activeID != "" {
						col = pal.Secondary
					}
					ui.Text(c, msg).Role(ui.RoleStatus).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(col)
				}
			}
			s.documentExample(c, opts)
		}},
		{ID: "contract", Title: hoverCardCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, hoverCardCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func hoverCardCatalogEntry(index int) CatalogEntry {
	id := hoverCardIDs[index]
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	return CatalogEntry{
		Index:            hoverCardBasePage + index,
		ID:               id,
		Name:             galleryText("zh-Hans", key+"_name"),
		ShortName:        galleryText("zh-Hans", key+"_short"),
		Purpose:          galleryText("zh-Hans", key+"_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "悬浮卡片",
		Category:         "反馈与状态",
		Doc:              "docs/components/hover-card.md",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.hoverCardSections(index) },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.hoverCardSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
