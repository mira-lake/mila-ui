package gallery

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/catalogref"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/link"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const forAIMaxMeasure float32 = 960

const forAIMCPCLICommand = "go run ./cmd/mila-ui-mcp --root /path/to/mila-ui"

const forAIMCPConfigJSON = `{
  "mcpServers": {
    "mila-ui-mcp": {
      "command": "go",
      "args": ["-C", "/absolute/path/to/mila-ui", "run", "./cmd/mila-ui-mcp"]
    }
  }
}`

type forAIGuideEntry struct {
	slug      string
	packages  []string
	firstForm *CatalogEntry
	formCount int
	searchHay string
}

var forAIGuideIndex = sync.OnceValue(func() []forAIGuideEntry {
	prepareCatalogNavigation()
	slugs := make([]string, 0, len(catalogref.CanonicalGuidePackages))
	for slug := range catalogref.CanonicalGuidePackages {
		slugs = append(slugs, slug)
	}
	slices.Sort(slugs)

	bySlug := make(map[string][]CatalogEntry, len(slugs))
	for _, e := range catalogSearch.navigation {
		if e.Guide != "" {
			bySlug[e.Guide] = append(bySlug[e.Guide], e)
			for _, slug := range e.relatedGuides {
				bySlug[slug] = append(bySlug[slug], e)
			}
		}
	}

	out := make([]forAIGuideEntry, 0, len(slugs))
	for _, slug := range slugs {
		pkgs := catalogref.CanonicalPackagesFor(slug)
		forms := bySlug[slug]
		var first *CatalogEntry
		var hay strings.Builder
		hay.WriteString(strings.ToLower(slug))
		for _, p := range pkgs {
			hay.WriteByte(' ')
			hay.WriteString(strings.ToLower(p))
		}
		if len(forms) > 0 {
			f := forms[0]
			first = &f
			for _, fe := range forms {
				hay.WriteByte(' ')
				hay.WriteString(strings.ToLower(fe.Code))
				hay.WriteByte(' ')
				hay.WriteString(strings.ToLower(fe.EnglishName))
				hay.WriteByte(' ')
				hay.WriteString(strings.ToLower(fe.Name))
			}
		}
		out = append(out, forAIGuideEntry{
			slug:      slug,
			packages:  pkgs,
			firstForm: first,
			formCount: len(forms),
			searchHay: hay.String(),
		})
	}
	return out
})

func forAILayoutMeasure(available float32) (outer, content, pad float32) {
	pad = 40
	if available < 720 {
		pad = 16
	} else if available < 1040 {
		pad = 24
	}
	return documentMeasure(available, forAIMaxMeasure, pad)
}

func forAIOutline(locale string) []documentOutlineItem {
	return []documentOutlineItem{
		{ID: "overview", Title: galleryText(locale, "forAISecOverview"), OutlineKey: "forAISecOverview"},
		{ID: "skill", Title: galleryText(locale, "forAISecSkill"), OutlineKey: "forAISecSkill"},
		{ID: "mcp", Title: galleryText(locale, "forAISecMCP"), OutlineKey: "forAISecMCP"},
		{ID: "prompts", Title: galleryText(locale, "forAISecPrompts"), OutlineKey: "forAISecPrompts"},
	}
}

func (s *State) forAISurface() {
	b, w := &s.Browser, s.window
	b.init()
	d := b.forAIDoc
	if d == nil {
		d = newDocumentState()
		b.forAIDoc = d
	}
	size := w.ctx.Size()
	tok := theme.TokensOf()
	wide := func() bool { return size.Get().Width >= 1200 }
	available := ui.NewMemo(func() float32 {
		width := size.Get().Width
		if wide() {
			width -= contentsWidth
		}
		return max(0, width)
	})
	outline := forAIOutline(s.locale)
	d.labels = ui.NewSignal(new(map[string]headingLabels))
	ui.Watch(s.currentLocale, func(next, _ string) {
		labels := make(map[string]headingLabels, len(outline))
		for _, item := range forAIOutline(next) {
			labels[item.ID] = headingLabels{title: item.Title}
		}
		d.labels.Set(new(labels))
	})

	ui.Row().Key("browser-for-ai").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Align(style.Stretch)).Children(func() {
		ui.Column().Style(style.Width(available.Get), style.MinWidth(0), style.MinHeight(0)).Children(func() {
			// Compact header strip on narrow (<1200) to open On-this-page drawer.
			ui.Show(func() bool { return !wide() }, func() {
				ui.Row().Style(style.Height(44), style.NoShrink(true), style.AlignSelf(style.Center), style.Align(style.Center), style.Dynamic(func() style.Attr {
					outer, _, pad := forAILayoutMeasure(available.Get())
					return style.Of(style.Width(outer), style.Padding(0, pad))
				})).Children(func() {
					button.Button(browserLabel("homeNavBack"), button.Options{
						Icon:  icons.ArrowLeft,
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Key("for-ai-back").Style(style.Margin(0, 0, 0, -8), style.Padding(0, 8)).OnClick(s.navigateHome)
					ui.Spacer()
					s.contentsButton()
				})
			})

			scroll := ui.ScrollView().Key("for-ai-scroll").Ref(&d.viewport).TrackScroll(d.Scroll).Style(
				style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Align(style.Center),
			)
			scroll.Children(func() {
				col := ui.Column().Key("for-ai-body").Style(
					style.Dynamic(func() style.Attr {
						outer, _, pad := forAILayoutMeasure(available.Get())
						return style.Of(style.Width(outer), style.Padding(28, pad, 120, pad))
					}),
					style.Gap(theme.SpacePage),
				)
				col.Children(func() {
					s.forAIOverviewSection(d, tok)
					s.forAISkillSection(d, tok)
					s.forAIMCPSection(d, tok)
					s.forAIPromptsSection(d, tok)
					s.shellMetaFooter(tok)
				})
				s.trackDocumentScroll(d, available, outline, col.Size())
			})
		})

		// Right-side 216 DIP On-this-page TOC (>=1200 persistent, <1200 drawer).
		contents := func() { s.browserContents(d, outline) }
		ui.Show(wide, func() {
			ui.ScrollView().Key("browser-for-ai-info").TrackScroll(b.InfoScroll).Style(
				style.Width(contentsWidth), style.Height(style.Fill), style.Padding(32, 16), style.Gap(2),
			).Children(func() {
				ui.Text(browserLabel("shellContents")).Style(paintutil.Caption(tok), style.FontWeight(600), style.Margin(0, 0, 10, 12))
				contents()
			})
		}, func() {
			surface.Surface(b.info, surface.Options{Label: browserLabel("shellContents"), Drawer: true}, func() {
				ui.DynamicOn(func() bool { return size.Get().Width < browserNarrowWidth }, func(narrow bool) {
					surface.PanelHeader(surface.PanelHeaderOptions{Title: browserLabel("shellContents"), Narrow: narrow, OnClose: setFlag(b.info, false)})
				})
			}, contents, nil, b.InfoScroll)
		})
	})
}

func forAISectionHeader(d *documentState, id, titleKey, descKey string, tok ui.Reader[*theme.Tokens]) {
	ui.Column().Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
		ui.Text(browserLabel(titleKey)).Ref(d.heading(id)).Role(ui.RoleHeading).Style(
			theme.TextRoleStyle(theme.TextHeading), paintutil.PrimaryText(tok),
		)
		if descKey != "" {
			ui.Text(browserLabel(descKey)).Style(theme.TextRoleStyle(theme.TextBody), paintutil.SecondaryText(tok))
		}
	})
}

func (s *State) forAIOverviewSection(d *documentState, tok ui.Reader[*theme.Tokens]) {
	ui.Column().Key("for-ai-overview").Style(style.Width(style.Fill), style.Gap(theme.SpacePanel)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(10)).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
				tag.Tag("For AI", tag.Options{
					Icon:    icons.Bot,
					Tone:    func() tag.Tone { return tag.Brand },
					Variant: tag.Subtle,
				})
				tag.Tag("MyGo "+homePinnedMyGoVersion, tag.Options{
					Tone:      func() tag.Tone { return tag.Neutral },
					Variant:   tag.Outline,
					Monospace: true,
				})
			})
			ui.Text(browserLabel("forAITitle")).Ref(d.heading("overview")).Role(ui.RoleHeading).Style(
				theme.TextRoleStyle(theme.TextDisplay), style.FontWeight(600), paintutil.PrimaryText(tok),
			)
			ui.Text(browserLabel("forAISubtitle")).Style(
				theme.TextRoleStyle(theme.TextReading), paintutil.SecondaryText(tok),
			)
		})

		ui.Row().Key("for-ai-stats").Style(style.Width(style.Fill), style.Wrap(true), style.Gap(24)).Children(func() {
			descriptions.Statistic(strconv.Itoa(galleryPackageCount()), descriptions.StatisticOptions{
				Label:   browserLabel("homeStatPackages"),
				Compact: true,
			})
			descriptions.Statistic(strconv.Itoa(len(catalogref.CanonicalGuidePackages)), descriptions.StatisticOptions{
				Label:   browserLabel("forAIStatGuides"),
				Compact: true,
			})
			descriptions.Statistic(strconv.Itoa(PageCount()), descriptions.StatisticOptions{
				Label:   browserLabel("homeStatForms"),
				Compact: true,
			})
			descriptions.Statistic("5", descriptions.StatisticOptions{
				Label:   browserLabel("forAIStatMCPTools"),
				Compact: true,
			})
		})

		paths := []struct {
			key, badgeKey, titleKey, descKey, targetID string
			icon                                       func() *ui.SVG
		}{
			{"mcp", "forAIPathMCPBadge", "forAIPathMCPTitle", "forAIPathMCPDesc", "mcp", icons.Terminal},
			{"skill", "forAIPathSkillBadge", "forAIPathSkillTitle", "forAIPathSkillDesc", "skill", icons.BookOpen},
			{"prompts", "forAIPathPromptsBadge", "forAIPathPromptsTitle", "forAIPathPromptsDesc", "prompts", icons.Sparkles},
		}
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(theme.SpaceGroup), style.Align(style.Stretch)).Children(func() {
			for _, p := range paths {
				item := p
				surface.Card(surface.CardMedia).Key("for-ai-path-"+item.key).Style(
					style.Grow(1), style.Basis(0), style.MinWidth(240), style.Gap(10),
				).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
						ui.Icon(item.icon()).Style(style.Size(16, 16), style.TextColor(func() style.Color { return tok.Get().Brand.Primary })).AccessHidden(true)
						tag.Tag(browserLabel(item.badgeKey), tag.Options{
							Tone:    func() tag.Tone { return tag.Neutral },
							Variant: tag.Subtle,
							Size:    tag.Micro,
						})
					})
					ui.Text(browserLabel(item.titleKey)).Style(theme.TextRoleStyle(theme.TextSubheading), paintutil.PrimaryText(tok))
					ui.Text(browserLabel(item.descKey)).Style(theme.TextRoleStyle(theme.TextCaption), paintutil.SecondaryText(tok), style.LineHeight(1.5))
					ui.Spacer()
					button.Button(browserLabel("forAIJumpSection"), button.Options{
						EndIcon: icons.ArrowRight,
						Style:   button.Style{Variant: button.Quiet, Size: button.Small},
					}).Style(style.AlignSelf(style.Start), style.Padding(0, 4), style.Margin(0, 0, 0, -4)).OnClick(func() {
						d.jump(item.targetID)
					})
				})
			}
		})
	})
}

func (s *State) forAISkillSection(d *documentState, tok ui.Reader[*theme.Tokens]) {
	b := &s.Browser
	ref := s.sourceRef()
	showAll := ui.NewSignal(false)

	ui.Column().Key("for-ai-skill").Style(style.Width(style.Fill), style.Gap(theme.SpaceGroup)).Children(func() {
		forAISectionHeader(d, "skill", "forAISecSkill", "forAISkillDesc", tok)

		// Three-tier progressive Skill file map.
		tiers := []struct {
			tierKey, path, descKey string
			blobURL                string
		}{
			{"forAISkillTier1", ".agents/skills/mila-ui/SKILL.md", "forAISkillTier1Desc", repositoryURL + "/blob/" + ref + "/.agents/skills/mila-ui/SKILL.md"},
			{"forAISkillTier2", ".agents/skills/mila-ui/references/catalog-index.md", "forAISkillTier2Desc", repositoryURL + "/blob/" + ref + "/.agents/skills/mila-ui/references/catalog-index.md"},
			{"forAISkillTier3", ".agents/skills/mila-ui/references/components/<slug>.md", "forAISkillTier3Desc", repositoryURL + "/tree/" + ref + "/.agents/skills/mila-ui/references/components"},
		}
		surface.Card(surface.CardMedia).Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
			for i, t := range tiers {
				tier := t
				if i > 0 {
					ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(func() style.Color { return tok.Get().Border.Hairline })).AccessHidden(true)
				}
				ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(10)).Children(func() {
					ui.Column().Style(style.Grow(1), style.MinWidth(220), style.Gap(4)).Children(func() {
						ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Wrap(true)).Children(func() {
							tag.Tag(browserLabel(tier.tierKey), tag.Options{
								Tone:    func() tag.Tone { return tag.Brand },
								Variant: tag.Subtle,
								Size:    tag.Micro,
							})
							descriptions.PathValue(tier.path, descriptions.PathValueOptions{Compact: true, Mono: true}).Style(style.MinWidth(0), style.Shrink(1))
						})
						ui.Text(browserLabel(tier.descKey)).Style(theme.TextRoleStyle(theme.TextCaption), paintutil.SecondaryText(tok))
					})
					ui.Row().Style(style.Align(style.Center), style.Gap(6), style.NoShrink(true)).Children(func() {
						button.CopyButton(browserLabel("forAICopyPath"), tier.path, button.CopyButtonOptions{
							Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
						}).Key("for-ai-copy-tier-" + strconv.Itoa(i))
						link.Link(browserLabel("forAIOpenGitHub"), tier.blobURL, link.Options{External: true})
					})
				})
			}
		})

		// Searchable real L2 component guide directory.
		surface.Card(surface.CardMedia).Key("for-ai-guides-card").Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(10)).Children(func() {
				ui.Column().Style(style.Gap(2)).Children(func() {
					ui.Text(func() string {
						return galleryText(s.currentLocale(), "forAIGuidesHeading", map[string]any{"count": len(forAIGuideIndex())})
					}).Style(theme.TextRoleStyle(theme.TextSubheading), paintutil.PrimaryText(tok))
					ui.Text(browserLabel("forAIGuidesHint")).Style(theme.TextRoleStyle(theme.TextCaption), paintutil.SecondaryText(tok))
				})
				filterFrame := input.StyleInput(ui.Row()).Key("for-ai-guide-filter").Style(
					style.Width(240), style.MaxWidth(style.Percent(100)), style.Height(button.Small.Height()),
					style.Padding(0, 6, 0, 8), style.Gap(6), style.Align(style.Center),
				)
				filterFrame.Children(func() {
					ui.Icon(icons.Search()).Style(style.Size(14, 14), paintutil.TertiaryText(tok), style.NoShrink(true)).AccessHidden(true)
					input.Input(b.forAIGuideQuery, input.Options{
						Appearance:  input.Borderless,
						Size:        button.Small,
						Label:       browserLabel("forAIGuidesFilterLabel"),
						Placeholder: browserLabel("forAIGuidesFilterPlaceholder"),
					}).Key("for-ai-guide-filter-input").Style(style.Grow(1), style.MinWidth(0), style.Height(button.Small.Height()-2))
					ui.Show(textDiffers(b.forAIGuideQuery, ""), func() {
						button.IconButton(browserLabel("shellClearSearch"), icons.X(), button.Style{Variant: button.Quiet, Size: button.Mini}).
							Style(style.Size(20), style.Padding(0), style.BorderWidth(0)).KeepFocus().OnClick(func() { b.forAIGuideQuery.Set("") })
					})
				})
			})

			filtered := ui.NewMemoFunc(func() []forAIGuideEntry {
				q := strings.ToLower(strings.TrimSpace(b.forAIGuideQuery.Get()))
				all := forAIGuideIndex()
				if q == "" {
					return all
				}
				words := strings.Fields(q)
				var matched []forAIGuideEntry
				for _, entry := range all {
					ok := true
					for _, w := range words {
						if !strings.Contains(entry.searchHay, w) {
							ok = false
							break
						}
					}
					if ok {
						matched = append(matched, entry)
					}
				}
				return matched
			}, nil)

			ui.DynamicOn(func() string {
				return fmt.Sprintf("%s:%t:%d", strings.TrimSpace(b.forAIGuideQuery.Get()), showAll.Get(), len(filtered.Get()))
			}, func(string) {
				list := filtered.Peek()
				if len(list) == 0 {
					ui.Text(browserLabel("forAIGuidesEmpty")).Style(paintutil.SecondaryCaption(tok), style.Padding(8, 0))
					return
				}
				limit := len(list)
				truncated := false
				if strings.TrimSpace(b.forAIGuideQuery.Peek()) == "" && !showAll.Peek() && limit > 12 {
					limit = 12
					truncated = true
				}
				ui.Column().Style(style.Width(style.Fill), style.Gap(2)).Children(func() {
					for _, g := range list[:limit] {
						item := g
						guidePath := ".agents/skills/mila-ui/references/components/" + item.slug + ".md"
						ui.Row().Key("guide-row-"+item.slug).Style(
							style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween),
							style.Padding(6, 4), style.Gap(8),
							style.BorderWidth(1, 0, 0, 0), paintutil.BorderHairline(tok),
						).Children(func() {
							ui.Row().Style(style.Align(style.Center), style.Gap(8), style.Wrap(true), style.Grow(1), style.MinWidth(200)).Children(func() {
								ui.Icon(icons.FileText()).Style(style.Size(14, 14), paintutil.TertiaryText(tok), style.NoShrink(true)).AccessHidden(true)
								ui.Text(item.slug+".md").Style(theme.TextRoleStyle(theme.TextCode), style.FontWeight(500), paintutil.PrimaryText(tok)).Selectable()
								for _, pkg := range item.packages {
									tag.Tag(pkg, tag.Options{
										Tone:      func() tag.Tone { return tag.Neutral },
										Variant:   tag.Subtle,
										Size:      tag.Micro,
										Monospace: true,
									})
								}
							})
							ui.Row().Style(style.Align(style.Center), style.Gap(6), style.NoShrink(true)).Children(func() {
								button.CopyButton(browserLabel("forAICopyPath"), guidePath, button.CopyButtonOptions{
									Style: button.Style{Variant: button.Quiet, Size: button.Compact, IconOnly: true},
								})
								if item.firstForm != nil {
									target := *item.firstForm
									button.Button(target.Code, button.Options{
										EndIcon: icons.ArrowRight,
										Style:   button.Style{Variant: button.Quiet, Size: button.Compact},
									}).Key("guide-open-" + item.slug).OnClick(func() {
										s.browserNavigateReference(target)
									})
								}
							})
						})
					}
				})
				if truncated {
					button.Button(func() string {
						return galleryText(s.currentLocale(), "forAIGuidesShowAll", map[string]any{"count": len(list)})
					}, button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					}).Key("for-ai-guides-expand").Style(style.AlignSelf(style.Start)).OnClick(func() { showAll.Set(true) })
				} else if strings.TrimSpace(b.forAIGuideQuery.Peek()) == "" && showAll.Peek() && len(list) > 12 {
					button.Button(browserLabel("forAIGuidesCollapse"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Key("for-ai-guides-collapse").Style(style.AlignSelf(style.Start)).OnClick(func() { showAll.Set(false) })
				}
			})
		})
	})
}

func (s *State) forAIMCPSection(d *documentState, tok ui.Reader[*theme.Tokens]) {
	ui.Column().Key("for-ai-mcp").Style(style.Width(style.Fill), style.Gap(theme.SpaceGroup)).Children(func() {
		forAISectionHeader(d, "mcp", "forAISecMCP", "forAIMCPDesc", tok)

		codeblock.CodeBlock(nil, forAIMCPConfigJSON, codeblock.Options{
			Title:    prop.Str("mcpServers"),
			Language: prop.Str("json"),
			Label:    browserLabel("forAIMCPConfigLabel"),
			Copy:     true,
			Compact:  true,
		}).Key("for-ai-mcp-config")

		ui.Row().Style(
			style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(10),
			style.Padding(10, 12),
			theme.Style(func(t *theme.Tokens) style.Attr {
				return style.Of(
					t.InsetStyle(),
					style.Radius(t.Radius.Control),
					style.BorderWidth(theme.BorderWidthBase),
					style.BorderColor(t.Border.Subtle),
				)
			}),
		).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(200), style.Gap(2)).Children(func() {
				ui.Text(browserLabel("forAIMCPCLILabel")).Style(paintutil.Caption(tok))
				ui.Text(forAIMCPCLICommand).Style(theme.TextRoleStyle(theme.TextCode), paintutil.PrimaryText(tok)).Selectable()
			})
			button.CopyButton(browserLabel("homeCopyMCP"), forAIMCPCLICommand, button.CopyButtonOptions{
				Style: button.Style{Variant: button.Neutral, Size: button.Small},
			}).Key("for-ai-copy-mcp-cmd")
		})

		tools := []descriptions.DescriptionItem{
			{
				ID:     "search_components",
				Label:  prop.Str("search_components"),
				Value:  browserLabel("forAIToolSearch"),
				Detail: prop.Str("args: query (required), group, limit"),
			},
			{
				ID:     "get_component_guide",
				Label:  prop.Str("get_component_guide"),
				Value:  browserLabel("forAIToolGuide"),
				Detail: prop.Str("args: target (form code | guide slug | package)"),
			},
			{
				ID:     "get_component_api",
				Label:  prop.Str("get_component_api"),
				Value:  browserLabel("forAIToolAPI"),
				Detail: prop.Str("args: pkg (ui/<pkg> | x/<pkg>)"),
			},
			{
				ID:     "get_component_example",
				Label:  prop.Str("get_component_example"),
				Value:  browserLabel("forAIToolExample"),
				Detail: prop.Str("args: target (form code | topic | package)"),
			},
			{
				ID:     "list_theme_tokens",
				Label:  prop.Str("list_theme_tokens"),
				Value:  browserLabel("forAIToolTokens"),
				Detail: prop.Str("args: section (all | tokens | appearances | syntax)"),
			},
		}
		descriptions.Descriptions(tools, descriptions.Options{
			Label:      browserLabel("forAIMCPToolsLabel"),
			Bordered:   true,
			Compact:    true,
			LabelWidth: 184,
		}).Key("for-ai-mcp-tools")
	})
}

func (s *State) forAIPromptsSection(d *documentState, tok ui.Reader[*theme.Tokens]) {
	b := &s.Browser
	ui.Column().Key("for-ai-prompts").Style(style.Width(style.Fill), style.Gap(theme.SpaceGroup)).Children(func() {
		forAISectionHeader(d, "prompts", "forAISecPrompts", "forAIPromptsDesc", tok)

		tabs.Tabs(b.forAIPromptTab, func() []tabs.Item {
			loc := s.currentLocale()
			return []tabs.Item{
				{
					ID:    "new-ui",
					Label: galleryText(loc, "forAIPromptTabNew"),
					Content: func() {
						codeblock.CodeBlock(nil, func() string {
							return galleryText(s.currentLocale(), "forAIPromptBodyNew")
						}, codeblock.Options{
							Title:    browserLabel("forAIPromptTabNew"),
							Language: prop.Str("markdown"),
							Copy:     true,
							Compact:  true,
						})
					},
				},
				{
					ID:    "reuse-form",
					Label: galleryText(loc, "forAIPromptTabReuse"),
					Content: func() {
						codeblock.CodeBlock(nil, func() string {
							return galleryText(s.currentLocale(), "forAIPromptBodyReuse")
						}, codeblock.Options{
							Title:    browserLabel("forAIPromptTabReuse"),
							Language: prop.Str("markdown"),
							Copy:     true,
							Compact:  true,
						})
					},
				},
				{
					ID:    "review",
					Label: galleryText(loc, "forAIPromptTabReview"),
					Content: func() {
						codeblock.CodeBlock(nil, func() string {
							return galleryText(s.currentLocale(), "forAIPromptBodyReview")
						}, codeblock.Options{
							Title:    browserLabel("forAIPromptTabReview"),
							Language: prop.Str("markdown"),
							Copy:     true,
							Compact:  true,
						})
					},
				},
			}
		}, tabs.Options{
			Label:   browserLabel("forAISecPrompts"),
			Variant: tabs.Line,
		}).Key("for-ai-prompt-tabs")
	})
}
