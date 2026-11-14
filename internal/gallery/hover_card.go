package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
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

func hoverCardTriggerChip(c *ui.Context, label string, icon *ui.SVG, tint ui.Color, reduced bool) ui.Element {
	t := c.Theme()
	b := button.StyleFace(c, ui.ButtonBase(c), button.ButtonStyle{Variant: button.Neutral, Size: button.Small, ReduceMotion: reduced}).
		Height(30).
		Padding(0, 10).
		Gap(6).
		Radius(15).
		AlignItems(ui.Center).
		Label(label)
	b.Children(func() {
		cTint := tint
		if cTint.A == 0 {
			cTint = theme.Colors(t.Dark).Brand
		}
		ui.Row(c).Size(18, 18).Shrink(0).Radius(9).
			AlignItems(ui.Center).Justify(ui.Center).
			Background(cTint.Alpha(0.14)).
			Children(func() {
				ui.Icon(c, icon).Size(12, 12).TextColor(cTint)
			})
		ui.Text(c, label).FontSize(13).FontWeight(500).SingleLine()
	})
	return b
}

func renderHoverCardPreview(c *ui.Context, index int, d *hoverCardDemo, app *theme.Appearance) {
	d.ensureSeeded()
	t := c.Theme()
	pal := theme.Colors(t.Dark)

	ui.Row(c).FillWidth().MinWidth(0).MinHeight(84).Wrap().Gap(8).Center().Children(func() {
		switch index {
		case 0:
			c.Key("preview-inline")
			chip := hoverCardTriggerChip(c, "internal/http/router.go", icons.Must("file-code"), pal.Brand, true)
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
				chip := hoverCardTriggerChip(c, item.label, icons.Must(item.icon), item.tint, true)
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
			chip := hoverCardTriggerChip(c, hoverCardCopy(c.Locale(), "ManifestTrigger"), icons.Must("sliders-horizontal"), t.Accent, true)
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
}

func renderHoverCardInline(c *ui.Context, d *hoverCardDemo, app *theme.Appearance) {
	d.ensureSeeded()
	t := c.Theme()
	pal := theme.Colors(t.Dark)
	locale := c.Locale()

	activate := func(target string) {
		d.LastOpened = target
		d.Activations++
	}

	surface.Card(c, surface.CardInfo).FillWidth().MaxWidth(580).MinWidth(0).Gap(14).Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(4).Children(func() {
			ui.Text(c, hoverCardCopy(locale, "NoteHeading")).FontSize(15).FontWeight(600)
			ui.Text(c, hoverCardCopy(locale, "NoteLead")).FontSize(13).LineHeight(1.55).TextColor(pal.Secondary)
		})

		ui.Row(c).FillWidth().MinWidth(0).Wrap().GapX(10).GapY(10).AlignItems(ui.Center).Children(func() {
			c.Key("ref-file")
			fileChip := hoverCardTriggerChip(c, "internal/http/router.go", icons.Must("file-code"), pal.Brand, d.Reduced)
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
					Body:      hoverCardCopy(locale, "RefFileBody"),
					Extra: func() {
						diffviewer.DiffStats(c, diffviewer.DiffStatsOptions{
							Added:   48,
							Deleted: 11,
							Status:  diffviewer.StatsComplete,
						})
					},
					Metrics: []hovercard.Metric{
						{Value: hoverCardCopy(locale, "RefFileMetric0Val"), Label: hoverCardCopy(locale, "RefFileMetric0Label")},
						{Value: hoverCardCopy(locale, "RefFileMetric1Val"), Label: hoverCardCopy(locale, "RefFileMetric1Label")},
					},
					FooterIcon: icons.Must("clock"),
					Footer:     hoverCardCopy(locale, "RefFileFooter"),
				})
			})

			c.Key("ref-session")
			sessChip := hoverCardTriggerChip(c, "overlay-focus-audit", icons.Must("terminal"), t.Accent, d.Reduced)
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
					Subtitle:  "branch · feat/overlay-focus",
					Monospace: true,
					Status: func() {
						tag.Tag(c, hoverCardCopy(locale, "RefSessionTag"), tag.TagOptions{Tone: tag.TagSuccess})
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
			specChip := hoverCardTriggerChip(c, "surface.md#popover", icons.Must("link-2"), pal.Secondary, d.Reduced)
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
					IconColor: pal.Secondary,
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
}

func renderHoverCardHandoff(c *ui.Context, d *hoverCardDemo, app *theme.Appearance) {
	d.ensureSeeded()
	t := c.Theme()
	pal := theme.Colors(t.Dark)
	locale := c.Locale()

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

	surface.Card(c, surface.CardInfo).FillWidth().MaxWidth(440).MinWidth(0).Padding(12).Gap(8).Children(func() {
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

				rowBtn := ui.ButtonBase(c).
					FillWidth().
					MinWidth(0).
					MinHeight(40).
					Padding(8, 10).
					Gap(10).
					Radius(8).
					AlignItems(ui.Center).
					Justify(ui.Start).
					Label(title)
				bg := ui.Transparent
				border := ui.Transparent
				if selected {
					bg = t.Accent.Alpha(0.10)
					border = t.Accent.Alpha(0.28)
				}
				if rowBtn.Pressed() {
					bg = t.SurfacePressed
				} else if rowBtn.Hovered() && !selected {
					bg = t.SurfaceHover
				}
				rowBtn.Background(bg).Border(1, border)
				rowBtn.Children(func() {
					ui.Icon(c, icons.Must(r.icon)).Size(16, 16).Shrink(0).TextColor(r.tint)
					txt := ui.Text(c, title).Grow(1).MinWidth(0).FontSize(13).FontWeight(500).SingleLine().Ellipsis("…")
					if r.mono {
						txt.Font("monospace")
					}
					ui.Text(c, meta).Shrink(0).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(t.TextMuted)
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
}

func renderHoverCardPlacement(c *ui.Context, d *hoverCardDemo, app *theme.Appearance) {
	d.ensureSeeded()
	t := c.Theme()
	pal := theme.Colors(t.Dark)
	locale := c.Locale()
	placement, _ := d.placementEnum()

	surface.Card(c, surface.CardInfo).FillWidth().MaxWidth(580).MinWidth(0).Padding(24, 20).Gap(16).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(16).AlignItems(ui.Center).Justify(ui.Center).MinHeight(84).Children(func() {
			c.Key("manifest-trigger")
			mBtn := hoverCardTriggerChip(c, hoverCardCopy(locale, "ManifestTrigger"), icons.Must("sliders-horizontal"), t.Accent, d.Reduced)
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
			lBtn := hoverCardTriggerChip(c, hoverCardCopy(locale, "LogTrigger"), icons.Must("scroll-text"), pal.Brand, d.Reduced)
			hovercard.HoverCard(c, lBtn, hovercard.Options{
				ID:           "verification-log",
				Scope:        &d.Scope,
				Placement:    placement,
				MaxHeight:    196,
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
						ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(0.75)).Margin(2, 0)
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
}

func hoverCardSource(index int, language string, key hoverCardCodeKey) string {
	switch index {
	case 1:
		return fmt.Sprintf(`var scope hovercard.Scope
for _, item := range items {
    c.Key(item.ID)
    row := button.Button(c, item.Title, button.ButtonOptions{})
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
trigger := button.Button(c, %q, button.ButtonOptions{})
hovercard.HoverCard(c, trigger, hovercard.Options{
    ID:           "verification-log",
    Placement:    %s,
    MaxHeight:    196,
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
chip := button.Button(c, "internal/http/router.go", button.ButtonOptions{})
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
					if index == 2 {
						c.Key("placement-setting")
						ui.Column(c).FillWidth().Gap(6).Children(func() {
							ui.Text(c, hoverCardCopy(locale, "PlaceLabel")).
								FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
							segmented.Segmented(c, &d.Placement, []segmented.SegmentOption{
								{ID: "bottom", Label: hoverCardCopy(locale, "PlaceBottom")},
								{ID: "top", Label: hoverCardCopy(locale, "PlaceTop")},
								{ID: "end", Label: hoverCardCopy(locale, "PlaceEnd")},
								{ID: "start", Label: hoverCardCopy(locale, "PlaceStart")},
							}, segmented.SegmentedOptions{
								Label:        hoverCardCopy(locale, "PlaceLabel"),
								Size:         button.Small,
								ReduceMotion: d.Reduced,
							})
						})
					}
					ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
						checkbox.Checkbox(c, &d.Reduced, checkbox.CheckboxOptions{Label: hoverCardCopy(locale, "Reduced")})
						if index == 0 {
							checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: hoverCardCopy(locale, "Disabled")})
						}
					})
				},
			}
			if index == 0 {
				opts.Feedback = func() {
					msg := hoverCardCopy(locale, "FeedbackIdle")
					if d.LastOpened != "" {
						msg = hoverCardCopy(locale, "FeedbackOpened", map[string]any{
							"target": d.LastOpened,
							"count":  d.Activations,
						})
					}
					ui.Text(c, msg).Role(ui.RoleStatus).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(c.Theme().TextMuted)
				}
			} else if index == 1 {
				opts.Feedback = func() {
					active := d.Scope.ActiveID()
					if active == "" {
						active = hoverCardCopy(locale, "ListNone")
					}
					msg := hoverCardCopy(locale, "ListFeedback", map[string]any{
						"selected": d.Selected,
						"active":   active,
					})
					ui.Text(c, msg).Role(ui.RoleStatus).FontSize(theme.FontCaption).FontFeatures("tnum").TextColor(c.Theme().TextMuted)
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
		NavigationModule: "弹层",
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
