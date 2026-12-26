package gallery

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/catalogref"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/backdrop"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/compare"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	homeMaxMeasure        float32 = 1200
	homePinnedMyGoVersion         = "v1.0.0-beta.14"
	homeInstallCommand            = "go get github.com/mira-lake/mila-ui@main"
	homeMCPCommand                = "go run ./cmd/mila-ui-mcp"
)

var homeFeaturedCodes = [...]string{
	"Button-13",
	"Compare-01",
	"ActivityTerrain-01",
	"CodeEditor-01",
	"Composer-07",
	"QuotaPool-01",
}

func homeLayoutMeasure(available float32) (outer, content, pad float32) {
	pad = 40
	if available < 720 {
		pad = 16
	} else if available < 1040 {
		pad = 24
	}
	return documentMeasure(available, homeMaxMeasure, pad)
}

func (s *State) homeSurface() {
	b, w := &s.Browser, s.window
	b.init()
	size := w.ctx.Size()
	narrow := func() bool { return size.Get().Width < browserNarrowWidth }
	tok := theme.TokensOf()

	ui.ScrollView().Key("browser-home-page").TrackScroll(b.homeScroll).Style(
		style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Align(style.Center),
	).Children(func() {
		s.homeHeroSection(size, tok)
		ui.Column().Style(
			style.Dynamic(func() style.Attr {
				outer, _, pad := homeLayoutMeasure(size.Get().Width)
				return style.Of(style.Width(outer), style.Padding(20, pad, 64, pad))
			}),
			style.Gap(theme.SpacePage),
		).Children(func() {
			s.homeCompareSection(narrow, tok)
			s.homePartitionsSection()
			s.homeFeaturedSection(size)
			s.homeForAIBanner(size)
			s.shellMetaFooter(tok)
		})
	})
}

func (s *State) homeHeroSection(size ui.Reader[ui.Size], tok ui.Reader[*theme.Tokens]) {
	backdrop.Hexagon(backdrop.HexagonOptions{
		CellSize: 56,
		CellGap:  2,
	}, func() {
		ui.Column().Key("home-hero").Style(
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Dynamic(func() style.Attr {
				_, _, pad := homeLayoutMeasure(size.Get().Width)
				return style.Padding(30, pad, 22, pad)
			}),
			style.Gap(12),
		).Children(func() {
			ui.Text("Mila UI").Role(ui.RoleHeading).Style(
				theme.TextRoleStyle(theme.TextDisplay),
				style.FontSize(func() float32 { return tok.Get().Typography.Display * 1.65 }),
				style.FontWeight(style.Bold),
				paintutil.PrimaryText(tok),
			)
			ui.Text(browserLabel("homePitch")).Style(
				theme.TextRoleStyle(theme.TextSection),
				paintutil.SecondaryText(tok),
				style.TextAlign(style.Center),
			)
			ui.Row().Style(style.Gap(12), style.Wrap(true), style.Justify(style.Center), style.Margin(6, 0, 2, 0)).Children(func() {
				button.Button(browserLabel("homeActionBrowse"), button.Options{
					Icon:  icons.LayoutGrid,
					Style: button.Style{Variant: button.Primary},
				}).Key("home-cta-components").OnClick(func() { s.navigateBrowser(-1, "", true) })
				button.Button(browserLabel("shellNavForAI"), button.Options{
					Icon:  icons.Sparkles,
					Style: button.Style{Variant: button.Neutral},
				}).Key("home-cta-ai").OnClick(s.navigateForAI)
			})
			// One-click copyable install command folded cleanly below the Hero actions.
			ui.Row().Key("home-install-pill").Style(
				style.Align(style.Center), style.Gap(8), style.MaxWidth(style.Percent(100)),
				style.Padding(4, 6, 4, 12),
				theme.Style(func(t *theme.Tokens) style.Attr {
					return style.Of(
						t.InsetStyle(),
						style.Radius(t.Radius.Control),
						style.BorderWidth(theme.BorderWidthBase),
						style.BorderColor(t.Border.Subtle),
					)
				}),
			).Children(func() {
				ui.Icon(icons.Terminal()).Style(style.Size(14, 14), paintutil.TertiaryText(tok), style.NoShrink(true)).AccessHidden(true)
				ui.Text(homeInstallCommand).Style(
					style.MinWidth(0), style.Shrink(1), style.SingleLine(true), style.Ellipsis("…"),
					theme.TextRoleStyle(theme.TextCode), paintutil.PrimaryText(tok),
				).Selectable()
				button.CopyButton(browserLabel("homeCopyInstall"), homeInstallCommand, button.CopyButtonOptions{
					Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true},
				}).Key("home-copy-install")
			})
		})
	}).Style(style.Width(style.Fill))
}

// homeCompareSection presents the drag-to-compare live appearance stage
// followed by a single row of runtime-computed catalog metrics.
func (s *State) homeCompareSection(narrow func() bool, tok ui.Reader[*theme.Tokens]) {
	pair := ui.NewSignal("light")
	pos := ui.NewSignal(.5)
	title := ui.NewSignal("Mila UI")
	packages := []string{"ui/button", "ui/input", "ui/table", "x/composer"}
	tags := []struct {
		label string
		tone  tag.Tone
	}{
		{"Button", tag.Brand},
		{"Input", tag.Success},
		{"Table", tag.Warning},
		{"Composer", tag.Processing},
	}
	selected := []*ui.Signal[bool]{ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true)}
	manifest := func() string {
		var lines []string
		for i, p := range packages {
			if selected[i].Get() {
				lines = append(lines, "github.com/mira-lake/mila-ui/"+p)
			}
		}
		return strings.Join(lines, "\n")
	}

	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	black := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})

	pane := func(leading bool) func() {
		return func() {
			theme.WithAppearance(func() *theme.Appearance {
				if pair.Get() == "light" {
					if leading {
						return light
					}
					return dark
				}
				if leading {
					return dark
				}
				return black
			}, func() {
				t := theme.TokensOf()
				ui.Column().Style(
					style.Width(style.Fill), style.Height(style.Fill),
					style.Background(func() style.Color { return t.Get().Surface.Canvas }),
					style.Align(style.Center), style.Justify(style.Center),
					style.Dynamic(func() style.Attr {
						if narrow() {
							return style.Padding(44, 0, 12, 0)
						}
						return style.Attr{}
					}),
				).Children(func() {
					surface.Card(surface.CardMedia).Style(
						style.Dynamic(func() style.Attr {
							if narrow() {
								return style.Of(style.Width(style.Percent(88)), style.Gap(4))
							}
							return style.Of(style.Width(style.Percent(78)), style.Gap(8))
						}),
						style.MaxWidth(880),
					).Children(func() {
						ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(12)).Children(func() {
							input.Input(title, input.Options{
								Label: browserLabel("homeProject"),
								Icon:  icons.Boxes,
							}).Style(style.Width(style.Percent(42)))
							ui.Spacer()
							button.CopyButton(browserLabel("homeCopy"), manifest, button.CopyButtonOptions{
								Style: button.Style{Variant: button.Primary, Size: button.Small},
							}).Style(style.MinWidth(148), style.NoShrink(true)).Disabled(func() bool { return manifest() == "" })
						})
						for i, p := range packages {
							idx, pkg := i, p
							modKey, _ := lookupBrowserModule(strings.Split(pkg, "/")[1])
							rowTag := tags[idx]
							ui.Row().Key(pkg).Style(
								style.Gap(10),
								style.Height(func() float32 {
									if narrow() {
										return 32
									}
									return 44
								}),
								style.Align(style.Center),
								style.BorderWidth(1, 0, 0, 0),
								paintutil.BorderHairline(t),
							).Children(func() {
								checkbox.Checkbox(selected[idx], checkbox.Options{Label: prop.Str(pkg)}).Style(style.Width(148))
								ui.Text(browserLabel("exampleCount", map[string]any{"count": len(browserModuleEntries(modKey))})).Style(paintutil.SecondaryCaption(t))
								ui.Spacer()
								tag.Tag(rowTag.label, tag.Options{
									Variant: tag.Subtle,
									Tone:    func() tag.Tone { return rowTag.tone },
								}).Style(style.NoShrink(true))
								button.IconButton(browserLabel("shellOpen"), icons.ArrowUpRight(), button.Style{
									Variant: button.Quiet, Size: button.Small,
								}).OnClick(func() { s.showAllVariants(modKey) })
							})
						}
					})
				})
			}).Style(style.Width(style.Fill), style.Height(style.Fill))
		}
	}

	sideLabel := func(leading bool) func() string {
		return func() string {
			key := "shellDark"
			if pair.Get() == "light" && leading {
				key = "shellLight"
			}
			if pair.Get() == "black" && !leading {
				key = "shellBlack"
			}
			return galleryText(s.currentLocale(), key)
		}
	}

	ui.Column().Key("home-compare-section").Style(style.Width(style.Fill), style.Gap(14)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Wrap(true), style.Gap(8)).Children(func() {
			ui.Text(browserLabel("homeDrag")).Style(theme.TextRoleStyle(theme.TextSubheading), paintutil.PrimaryText(tok))
			segmented.Segmented(pair, func() []segmented.SegmentOption {
				loc := s.currentLocale()
				return []segmented.SegmentOption{
					{ID: "light", Label: galleryText(loc, "homePairLight"), Icon: icons.Sun()},
					{ID: "black", Label: galleryText(loc, "homePairBlack"), Icon: icons.Eclipse()},
				}
			}, segmented.Options{Label: browserLabel("homePair"), Size: button.Small}).Key("home-compare-pairs")
		})

		ui.Column().Style(
			style.Width(style.Fill),
			style.Height(func() float32 {
				if narrow() {
					return 312
				}
				return 380
			}),
			style.BorderWidth(theme.BorderWidthBase),
			paintutil.BorderHairline(tok),
			style.Radius(func() float32 { return tok.Get().Radius.Panel }),
			style.Overflow(style.Clip),
		).Children(func() {
			compare.Compare(pos, compare.Options{
				Interaction: compare.HandleOnly,
				Label:       browserLabel("homePair"),
				BeforeLabel: sideLabel(true),
				AfterLabel:  sideLabel(false),
			}, pane(true), pane(false)).Key("theme-compare").Style(style.Width(style.Fill), style.Height(style.Fill))
		})

		// Runtime-computed catalog statistics directly beneath the comparison stage.
		ui.Row().Key("home-stats-row").Style(
			style.Width(style.Fill), style.Justify(style.SpaceAround), style.Align(style.Center),
			style.Wrap(true), style.Gap(20), style.Padding(8, 0),
		).Children(func() {
			for _, stat := range []struct {
				key string
				n   int
			}{
				{"homeStatPackages", galleryPackageCount()},
				{"homeStatModules", len(catalogModules)},
				{"homeStatForms", PageCount()},
				{"homeStatGuides", len(catalogref.CanonicalGuidePackages)},
			} {
				descriptions.Statistic(strconv.Itoa(stat.n), descriptions.StatisticOptions{
					Label:       browserLabel(stat.key),
					InlineLabel: true,
				}).Key(stat.key)
			}
		})
	})
}

func (s *State) homePartitionsSection() {
	prepareCatalogNavigation()
	tok := theme.TokensOf()

	partMeta := map[string]struct {
		icon    func() *ui.SVG
		descKey string
	}{
		"partition-core":        {icons.Layers, "homePartitionDescCore"},
		"partition-engineering": {icons.Code, "homePartitionDescEng"},
		"partition-ai":          {icons.Bot, "homePartitionDescAI"},
	}

	ui.Column().Key("home-partitions").Style(style.Width(style.Fill), style.Gap(theme.SpaceGroup)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
			ui.Text(browserLabel("homePartitionsTitle")).Role(ui.RoleHeading).Style(theme.TextRoleStyle(theme.TextHeading), paintutil.PrimaryText(tok))
			ui.Text(browserLabel("homePartitionsSubtitle")).Style(theme.TextRoleStyle(theme.TextBody), paintutil.SecondaryText(tok))
		})

		ui.Row().Style(style.Width(style.Fill), style.Gap(theme.SpaceGroup), style.Align(style.Stretch), style.Wrap(true)).Children(func() {
			for _, part := range catalogPartitions {
				p := part
				formCount := 0
				for _, g := range p.groups {
					formCount += len(catalogSearch.byGroup[g])
				}
				meta := partMeta[p.id]

				surface.Card(surface.CardMedia).Key("home-card-"+p.id).Style(
					style.Grow(1), style.Basis(0), style.MinWidth(280), style.Gap(theme.SpaceControl),
				).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
						ui.Row().Style(style.Align(style.Center), style.Gap(8), style.MinWidth(0)).Children(func() {
							if meta.icon != nil {
								ui.Icon(meta.icon()).Style(style.Size(16, 16), style.TextColor(func() style.Color { return tok.Get().Brand.Primary }), style.NoShrink(true)).AccessHidden(true)
							}
							ui.Text(func() string { return navigationText(s.currentLocale(), p.name) }).Style(
								theme.TextRoleStyle(theme.TextSubheading), paintutil.PrimaryText(tok), style.SingleLine(true),
							)
						})
						tag.Tag(func() string {
							return galleryText(s.currentLocale(), "homePartitionCount", map[string]any{
								"forms": formCount,
							})
						}, tag.Options{
							Tone:    func() tag.Tone { return tag.Neutral },
							Variant: tag.Subtle,
							Size:    tag.Micro,
						}).Style(style.NoShrink(true))
					})

					if meta.descKey != "" {
						ui.Text(browserLabel(meta.descKey)).Style(theme.TextRoleStyle(theme.TextCaption), paintutil.SecondaryText(tok), style.LineHeight(1.5))
					}

					ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(6)).Children(func() {
						for _, g := range p.groups {
							group := g
							groupForms := len(catalogSearch.byGroup[group])
							button.Button(func() string {
								return fmt.Sprintf("%s (%d)", navigationText(s.currentLocale(), group), groupForms)
							}, button.Options{
								Style: button.Style{Variant: button.Neutral, Size: button.Compact},
							}).Key("home-group-" + group).OnClick(func() {
								s.navigateBrowser(-1, group, true)
							})
						}
					})

					ui.Spacer()
					button.Button(browserLabel("homePartitionOpen"), button.Options{
						EndIcon: icons.ArrowRight,
						Style:   button.Style{Variant: button.Quiet, Size: button.Small},
					}).Key("home-open-"+p.id).Style(style.AlignSelf(style.Start), style.Padding(0, 4), style.Margin(0, 0, 0, -4)).OnClick(func() {
						s.navigateBrowser(-1, p.name, true)
					})
				})
			}
		})
	})
}

func (s *State) homeFeaturedSection(size ui.Reader[ui.Size]) {
	tok := theme.TokensOf()

	ui.Column().Key("home-featured").Style(style.Width(style.Fill), style.Gap(theme.SpaceGroup)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.End), style.Justify(style.SpaceBetween), style.Gap(12)).Children(func() {
			ui.Column().Style(style.Gap(4)).Children(func() {
				ui.Text(browserLabel("homeFeaturedTitle")).Role(ui.RoleHeading).Style(theme.TextRoleStyle(theme.TextHeading), paintutil.PrimaryText(tok))
				ui.Text(browserLabel("homeFeaturedSubtitle")).Style(theme.TextRoleStyle(theme.TextBody), paintutil.SecondaryText(tok))
			})
			button.Button(func() string {
				return galleryText(s.currentLocale(), "shellBrowseAllForms", map[string]any{"count": PageCount()})
			}, button.Options{
				EndIcon: icons.ArrowRight,
				Style:   button.Style{Variant: button.Quiet, Size: button.Small},
			}).Key("home-featured-all-top").OnClick(func() { s.navigateBrowser(-1, "", true) })
		})

		cardWidth := func() float32 {
			_, content, _ := homeLayoutMeasure(size.Get().Width)
			cols := 3
			if content < 660 {
				cols = 1
			} else if content < 1000 {
				cols = 2
			}
			return max(240, (content-float32(cols-1)*16)/float32(cols))
		}

		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(16), style.Align(style.Stretch)).Children(func() {
			for _, code := range homeFeaturedCodes {
				entry, ok := LookupCatalogCode(code)
				if !ok {
					continue
				}
				s.homeFeaturedCard(entry, cardWidth)
			}
		})

		ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center), style.Padding(4, 0, 0, 0)).Children(func() {
			button.Button(func() string {
				return galleryText(s.currentLocale(), "shellBrowseAllForms", map[string]any{"count": PageCount()})
			}, button.Options{
				EndIcon: icons.ArrowRight,
				Style:   button.Style{Variant: button.Neutral, Size: button.Medium},
			}).Key("home-featured-all-bottom").OnClick(func() { s.navigateBrowser(-1, "", true) })
		})
	})
}

func (s *State) homeFeaturedCard(e CatalogEntry, cardWidth func() float32) {
	tok := theme.TokensOf()
	c := ui.Current()
	locale := c.Locale
	open := func() { s.browserNavigate(e.Index, "~") }

	card := ui.Column().Key("home-feat-"+e.Code).Style(
		style.Width(cardWidth), style.Overflow(style.Clip), style.BorderWidth(theme.BorderWidthBase),
		theme.Style(func(t *theme.Tokens) style.Attr {
			bg := browserCatalogSurface(*t)
			hover := browserCatalogHoverSurface(*t)
			if t.Traits.StrokeElevation {
				hover = bg
			}
			return style.Of(
				style.Radius(t.Radius.Panel),
				style.Background(bg),
				style.BorderColor(browserCatalogBorder(*t)),
				style.Hover(style.BorderColor(browserCatalogHoverBorder(*t)), style.Background(hover)),
			)
		}),
	)

	card.Children(func() {
		ui.Column().Key("preview").Style(
			style.Width(style.Fill), style.Height(184), style.Overflow(style.Clip),
			style.Padding(catalogPreviewInset), style.Align(style.Center), style.Justify(style.Center),
			style.BorderWidth(0, 0, 1, 0), paintutil.BorderHairline(tok),
		).Children(func() {
			s.homeRenderPreview(e)
		})

		ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.Padding(12, 16, 14, 16), style.Gap(4)).Children(func() {
			if part, ok := catalogPartitionForGroup(navigationGroup(e)); ok {
				tag.Tag(func() string { return navigationText(locale(), part.name) }, tag.Options{
					Tone:    func() tag.Tone { return tag.Neutral },
					Variant: tag.Subtle,
					Size:    tag.Micro,
				}).Style(style.AlignSelf(style.Start))
			}
			name := func() string {
				language := locale()
				if language == "en" || strings.HasPrefix(language, "en-") {
					return displayName(language, e)
				}
				return sidebarLabel(language, e)
			}
			button.Button(name, button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small},
			}).Key("home-feat-open-"+e.Code).Style(
				style.Width(style.Fill), style.MinWidth(0), style.Justify(style.Start),
				style.Padding(0), style.Height(26),
				theme.TextRoleStyle(theme.TextSubheading), paintutil.PrimaryText(tok),
			).OnClick(open)

			ui.Text(e.EnglishName).Hidden(func() bool { return strings.HasPrefix(locale(), "en") }).Style(
				theme.TextRoleStyle(theme.TextCaption), paintutil.SecondaryText(tok),
			).Selectable()
			ui.Text(func() string { return catalogSummary(locale(), e) }).Style(
				theme.TextRoleStyle(theme.TextLabel), style.LineHeight(1.4), paintutil.SecondaryText(tok),
			)
			ui.Spacer()
			ui.Row().Style(style.Width(style.Fill), style.Margin(6, 0, 0, 0), style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.Text(e.Code).Style(theme.TextRoleStyle(theme.TextMono), paintutil.SecondaryText(tok)).Selectable()
				ui.Spacer()
				button.Button(browserLabel("shellOpen"), button.Options{
					EndIcon: icons.ArrowRight,
					Style:   button.Style{Variant: button.Quiet, Size: button.Small},
				}).Key("home-feat-btn-"+e.Code).Style(style.Height(26), style.Padding(0, 6)).OnClick(open)
			})
		})
	})
}

func (s *State) homeRenderPreview(e CatalogEntry) {
	if e.Code == "CodeEditor-01" {
		if s.Browser.homeCodeEditor == nil {
			s.Browser.homeCodeEditor = newCodeEditorDemo(0)
		}
		d := s.Browser.homeCodeEditor
		s.mountedCodeStyle(d.Style, true)
		ui.DynamicOn(d.Style.Get, func(st string) {
			o := d.options(0, codeblock.CodeStyle(st), codeblock.CodeColorAuto)
			o.Height = 148
			o.Controls = false
			codeeditor.CodeEditor(d.Views[0], o).Ref(&d.Handles[0])
		})
		return
	}
	s.browserPreview(e)
}

func (s *State) homeForAIBanner(size ui.Reader[ui.Size]) {
	tok := theme.TokensOf()
	stacked := func() bool { return size.Get().Width < 860 }

	surface.Card(surface.CardRequest).Key("home-for-ai-banner").Style(style.Width(style.Fill), style.Gap(16)).Children(func() {
		ui.Row().Style(
			style.Width(style.Fill),
			style.Gap(20),
			style.Dynamic(func() style.Attr {
				if stacked() {
					return style.Of(style.Direction(style.Vertical), style.Align(style.Stretch))
				}
				return style.Of(style.Direction(style.Horizontal), style.Align(style.Center), style.Justify(style.SpaceBetween))
			}),
		).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(10)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
					ui.Icon(icons.Sparkles()).Style(style.Size(16, 16), style.TextColor(func() style.Color { return tok.Get().Brand.Primary }), style.NoShrink(true)).AccessHidden(true)
					ui.Text(browserLabel("homeForAITitle")).Style(theme.TextRoleStyle(theme.TextSection), style.FontWeight(600), paintutil.PrimaryText(tok))
				})
				ui.Text(browserLabel("homeForAIDesc")).Style(theme.TextRoleStyle(theme.TextBody), paintutil.SecondaryText(tok))

				ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
					tag.Tag(browserLabel("homeForAIPillSkill"), tag.Options{
						Icon:    icons.BookOpen,
						Tone:    func() tag.Tone { return tag.Neutral },
						Variant: tag.Outline,
					})
					ui.Row().Style(
						style.Align(style.Center), style.Gap(6), style.Padding(2, 4, 2, 10),
						theme.Style(func(t *theme.Tokens) style.Attr {
							return style.Of(
								t.InsetStyle(),
								style.Radius(t.Radius.Control),
								style.BorderWidth(theme.BorderWidthBase),
								style.BorderColor(t.Border.Subtle),
							)
						}),
					).Children(func() {
						ui.Text(homeMCPCommand).Style(theme.TextRoleStyle(theme.TextCode), paintutil.PrimaryText(tok)).Selectable()
						button.CopyButton(browserLabel("homeCopyMCP"), homeMCPCommand, button.CopyButtonOptions{
							Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true},
						}).Key("home-copy-mcp")
					})
					tag.Tag(func() string {
						return galleryText(s.currentLocale(), "homeForAIPillGuides", map[string]any{
							"count": len(catalogref.CanonicalGuidePackages),
						})
					}, tag.Options{
						Icon:    icons.FileText,
						Tone:    func() tag.Tone { return tag.Neutral },
						Variant: tag.Outline,
					})
				})
			})

			button.Button(browserLabel("homeForAIButton"), button.Options{
				EndIcon: icons.ArrowRight,
				Style:   button.Style{Variant: button.Primary, Size: button.Medium},
			}).Key("home-banner-ai-cta").Style(style.NoShrink(true)).OnClick(s.navigateForAI)
		})
	})
}

func (s *State) shellMetaFooter(tok ui.Reader[*theme.Tokens]) {
	ui.Row().Key("shell-meta-footer").Style(
		style.Width(style.Fill), style.Padding(16, 0, 0, 0), style.Wrap(true),
		style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12),
		style.BorderWidth(1, 0, 0, 0), paintutil.BorderHairline(tok),
	).Children(func() {
		ui.Text(func() string {
			base := galleryText(s.currentLocale(), "homeFooterMeta", map[string]any{
				"mygo":  homePinnedMyGoVersion,
				"forms": PageCount(),
			})
			if s.PreviewVersion != "" {
				return base + " · " + strings.Replace(s.PreviewVersion, "build-", "build ", 1)
			}
			return base
		}).Style(paintutil.Caption(tok), paintutil.TertiaryText(tok))
		button.Button(browserLabel("shellNavForAI"), button.Options{
			Style: button.Style{Variant: button.Quiet, Size: button.Small},
		}).OnClick(s.navigateForAI)
	})
}
