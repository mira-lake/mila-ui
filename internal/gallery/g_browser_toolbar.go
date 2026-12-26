package gallery

import (
	_ "embed"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/catalogref"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

//go:embed assets/brand-bird.png
var brandBirdPNG []byte

var brandBirdSource = sync.OnceValue(func() ui.ImageSource {
	src, err := ui.DecodeImage(brandBirdPNG)
	if err != nil {
		return nil
	}
	return src
})

func galleryPackageCount() int {
	seen := make(map[string]struct{}, len(catalogref.CanonicalGuidePackages))
	for _, pkgs := range catalogref.CanonicalGuidePackages {
		for _, pkg := range pkgs {
			seen[pkg] = struct{}{}
		}
	}
	return len(seen)
}

func browserLabel(key string, args ...map[string]any) func() string {
	c := ui.Current()
	return func() string { return galleryText(c.Locale(), key, args...) }
}

func (s *State) browserToolbar() {
	c := ui.Current()
	size := c.Size()
	w := s.window

	narrow := func() bool { return size.Get().Width < browserNarrowWidth }
	compact := func() bool { return size.Get().Width < 1080 }
	centered := func() bool {
		return size.Get().Width >= 1120 && math.Abs(float64(c.Zoom()-1)) <= .001
	}
	tok := theme.TokensOf()

	ui.Column().Key("browser-toolbar").Hidden(s.Browser.original).Style(
		style.Width(style.Fill), style.Height(browserToolbarHeight), style.NoShrink(true),
		style.Justify(style.Center), style.BorderWidth(0, 0, 1, 0), paintutil.BorderHairline(tok),
	).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Height(36), style.Align(style.Center), style.Dynamic(func() style.Attr {
			width := size.Get().Width
			if width < 320 {
				return style.Of(style.Padding(0, 6), style.Gap(3))
			}
			if narrow() {
				return style.Of(style.Padding(0, 10), style.Gap(6))
			}
			if compact() {
				return style.Of(style.Padding(0, 16), style.Gap(8))
			}
			return style.Of(style.Padding(0, 24), style.Gap(12))
		})).Children(func() {
			// Left zone: optional narrow drawer button + clickable brand mark.
			ui.Row().Style(style.Align(style.Center), style.Justify(style.Start), style.Gap(6), style.Dynamic(func() style.Attr {
				if centered() {
					return style.Of(style.Grow(1), style.Basis(0), style.MinWidth(0))
				}
				return style.NoShrink(true)
			})).Children(func() {
				ui.Show(narrow, func() {
					button.IconButton(browserLabel("shellDirectory"), icons.Menu(), button.Style{Variant: button.Quiet, Size: button.Small}).
						Key("browser-home").OnClick(setFlag(s.Browser.navigation, true))
				})
				s.browserBrandButton(size, narrow, c)
			})

			ui.Spacer().Hidden(func() bool { return narrow() || centered() })

			// Center zone: 4-channel segmented capsule (hidden below 900 DIP).
			ui.Show(func() bool { return !narrow() }, func() {
				s.browserNavCapsule(w, size)
			})

			ui.Spacer().Hidden(centered)

			// Right zone: unified ⌘K trigger, zoom badge, appearance settings, language picker, appearance segments.
			ui.Row().Style(style.Align(style.Center), style.Justify(style.End), style.Dynamic(func() style.Attr {
				width := size.Get().Width
				gap := float32(8)
				if width < 320 {
					gap = 3
				} else if narrow() {
					gap = 4
				} else if compact() {
					gap = 6
				}
				if centered() {
					return style.Of(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(gap))
				}
				return style.Of(style.NoShrink(true), style.Gap(gap))
			})).Children(func() {
				s.browserPaletteTrigger(size, narrow)
				s.zoomIndicatorBadge()
				s.appearanceSettingsButton()
				s.browserLanguagePicker(func() bool {
					width := size.Get().Width
					return width >= browserNarrowWidth && width < 1080
				}).Hidden(func() bool { return size.Get().Width < 350 })
				s.appearanceSegments(size.Peek().Width)
			})
		})
	})
}

func (s *State) browserBrandButton(size ui.Reader[ui.Size], narrow func() bool, c *ui.Context) {
	tok := theme.TokensOf()
	hideBrand := func() bool {
		width := size.Get().Width
		return width < 330 || (width < 410 && math.Abs(float64(c.Zoom()-1)) > .001)
	}
	compactBrand := func() bool { return size.Get().Width < 440 }
	button.Button(browserLabel("shellBrandHome"), button.Options{
		Style: button.Style{Variant: button.Quiet, Size: button.Small},
		Content: func() {
			if src := brandBirdSource(); src != nil {
				ui.Image(func() ui.ImageSource { return src }).
					Style(style.Size(20, 20), style.Radius(func() float32 { return tok.Get().Radius.Small }), style.NoShrink(true)).
					AccessHidden(true)
			}
			ui.Text("mila-ui").Hidden(compactBrand).Style(
				theme.Style(func(t *theme.Tokens) style.Attr {
					sz := t.Typography.Section
					if narrow() {
						sz = t.Typography.Subheading
					}
					return style.Of(
						style.FontSize(sz),
						style.FontWeight(600),
						style.TextColor(t.Brand.Primary),
					)
				}),
				style.SingleLine(true),
				style.NoShrink(true),
			).AccessHidden(true)
		},
	}).Key("browser-brand").Hidden(hideBrand).Style(style.Height(32), style.Dynamic(func() style.Attr {
		if compactBrand() {
			return style.Of(style.Width(32), style.Padding(0), style.Justify(style.Center))
		}
		return style.Of(style.Padding(0, 8), style.Gap(6))
	}), style.NoShrink(true)).OnClick(s.navigateHome)
}

func (s *State) browserNavCapsule(w *galleryWindow, size ui.Reader[ui.Size]) {
	c := ui.Current()
	b := &s.Browser
	active := ui.NewSignal("")
	ui.Watch(func() string {
		r := *w.route.Get()
		if r.mode == "home" || r.mode == "ai" {
			return r.mode
		}
		if browserIsDesignFoundations(r) {
			return "design"
		}
		return "catalog"
	}, func(next, _ string) {
		active.Set(next)
		b.componentsMenu.Set(false)
	})

	options := func() []segmented.SegmentOption {
		l := c.Locale()
		return []segmented.SegmentOption{
			{ID: "home", Label: galleryText(l, "shellNavOverview")},
			{
				ID:         "catalog",
				Label:      galleryText(l, "shellComponents"),
				MenuOpen:   b.componentsMenu,
				MenuLabel:  galleryText(l, "shellBrowseGroups"),
				RenderMenu: func(parts *ui.MenuParts) { s.renderComponentsMenu(parts, size) },
			},
			{ID: "design", Label: galleryText(l, "shellNavFoundations")},
			{ID: "ai", Label: galleryText(l, "shellNavForAI")},
		}
	}

	segmented.Segmented(active, options, segmented.Options{
		Label:    browserLabel("shellPrimaryNav"),
		Size:     button.Small,
		OnChange: s.openChannel,
	}).Key("browser-nav-capsule").Style(style.NoShrink(true), style.AlignSelf(style.Center))
}

func (s *State) renderComponentsMenu(parts *ui.MenuParts, size ui.Reader[ui.Size]) {
	prepareCatalogNavigation()
	tok := theme.TokensOf()
	b := &s.Browser
	w := s.window

	parts.Popup(func(panel ui.Element) {
		menu.StyleMenuPanel(panel).Key("components-groups-menu").Label(browserLabel("shellBrowseGroups")).Style(
			style.MaxWidth(func() float32 { return min(760, max(280, size.Get().Width-24)) }),
			style.Width(func() float32 { return min(760, max(280, size.Get().Width-24)) }),
			style.Direction(style.Vertical),
			style.Padding(16),
			style.Gap(12),
		)

		ui.Row().Style(style.Width(style.Fill), style.Gap(16), style.Align(style.Start)).Children(func() {
			for _, part := range catalogPartitions {
				p := part
				partForms := 0
				for _, group := range p.groups {
					partForms += len(catalogSearch.byGroup[group])
				}
				ui.Column().Key(p.id).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(4)).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Padding(0, 8, 4, 8), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
						ui.Text(func() string { return navigationText(s.currentLocale(), p.name) }).Style(
							theme.TextRoleStyle(theme.TextCaption), style.FontWeight(600), paintutil.SecondaryText(tok), style.SingleLine(true),
						)
						ui.Text(strconv.Itoa(partForms)).Style(
							theme.TextRoleStyle(theme.TextMono), paintutil.TertiaryText(tok), style.SingleLine(true),
						)
					})
					ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Margin(0, 0, 4, 0), style.Background(func() style.Color { return tok.Get().Border.Hairline })).AccessHidden(true)
					for _, g := range p.groups {
						group := g
						count := len(catalogSearch.byGroup[group])
						name := func() string { return navigationText(s.currentLocale(), group) }
						selected := func() bool {
							return w.route.Get().mode == "catalog" && w.category.Get() == group
						}
						menu.StyleMenuItem(parts.Item()).Key("pop-group-"+group).Label(name).
							Style(style.Width(style.Fill), style.MinHeight(30), style.Padding(5, 8), style.Gap(8), style.Align(style.Center)).
							OnClick(func() {
								b.componentsMenu.Set(false)
								s.navigateBrowser(-1, group, group != "" && !s.browserQueryIncludesTarget(group))
							}).
							Children(func() {
								ui.Text(name).Style(
									style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"),
									theme.TextRoleStyle(theme.TextLabel),
									style.Dynamic(func() style.Attr {
										if selected() {
											return style.Of(style.FontWeight(600), style.TextColor(tok.Get().Brand.Primary))
										}
										return style.Attr{}
									}),
								).AccessHidden(true)
								ui.Text(strconv.Itoa(count)).Style(
									theme.TextRoleStyle(theme.TextMono), paintutil.TertiaryText(tok), style.NoShrink(true),
								).AccessHidden(true)
							})
					}
				})
			}
		})

		ui.Row().Style(
			style.Width(style.Fill), style.Padding(10, 4, 0, 4), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(12),
			style.BorderWidth(1, 0, 0, 0), paintutil.BorderHairline(tok),
		).Children(func() {
			ui.Text(func() string {
				return galleryText(s.currentLocale(), "shellPopoverStats", map[string]any{
					"packages": galleryPackageCount(),
					"modules":  len(catalogModules),
					"forms":    PageCount(),
				})
			}).Style(paintutil.Caption(tok), style.SingleLine(true))
			browseAll := func() string {
				return galleryText(s.currentLocale(), "shellBrowseAllForms", map[string]any{"count": PageCount()})
			}
			menu.StyleMenuItem(parts.Item()).Key("pop-all-components").Label(browseAll).
				Style(style.NoShrink(true), style.Padding(5, 8), style.Gap(6), style.Align(style.Center)).
				OnClick(func() {
					b.componentsMenu.Set(false)
					s.navigateBrowser(-1, "", true)
				}).
				Children(func() {
					ui.Text(browseAll).Style(theme.TextRoleStyle(theme.TextLabel), style.FontWeight(500), style.SingleLine(true)).AccessHidden(true)
					ui.Icon(icons.ArrowRight()).Style(style.Size(14, 14), style.NoShrink(true)).AccessHidden(true)
				})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: style.Center, Offset: 6, EdgeMargin: 12})
}

func (s *State) browserPaletteTrigger(size ui.Reader[ui.Size], narrow func() bool) {
	tok := theme.TokensOf()
	triggerLabel := func() string {
		loc := s.currentLocale()
		return galleryText(loc, "shellSearchTrigger", map[string]any{"shortcut": browserPaletteShortcutLabel(loc)})
	}
	ui.Show(narrow, func() {
		button.IconButton(triggerLabel, icons.Search(), button.Style{
			Variant: button.Neutral, Size: button.Small,
		}).Key("browser-palette-trigger").Style(style.NoShrink(true)).Tooltip(browserLabel("shellPaletteHint")).OnClick(s.openBrowserPalette)
	}, func() {
		showLong := func() bool { return size.Get().Width >= 1280 }
		showText := func() bool { return size.Get().Width >= 1080 }
		button.Button(triggerLabel, button.Options{
			Style: button.Style{Variant: button.Neutral, Size: button.Small},
			Content: func() {
				ui.Icon(icons.Search()).Style(style.Size(14, 14), paintutil.TertiaryText(tok), style.NoShrink(true)).AccessHidden(true)
				ui.Show(showText, func() {
					ui.Text(func() string {
						if showLong() {
							return galleryText(s.currentLocale(), "shellSearchCapsuleLong")
						}
						return galleryText(s.currentLocale(), "shellSearchCapsuleShort")
					}).Style(style.Grow(1), style.MinWidth(0), theme.TextRoleStyle(theme.TextCaption), paintutil.TertiaryText(tok), style.SingleLine(true)).AccessHidden(true)
				})
				shortcut.Kbd(func() string { return browserPaletteShortcutLabel(s.currentLocale()) }, shortcut.KbdOptions{
					Size: shortcut.CapSmall, Muted: prop.True,
				}).AccessHidden(true)
			},
		}).Key("browser-palette-trigger").Tooltip(browserLabel("shellPaletteHint")).Style(
			style.Height(32), style.Padding(0, 8, 0, 10), style.Gap(6), style.NoShrink(true),
			style.Dynamic(func() style.Attr {
				w := size.Get().Width
				if w >= 1280 {
					return style.Width(180)
				}
				if w >= 1080 {
					return style.Width(132)
				}
				return style.Attr{}
			}),
		).OnClick(s.openBrowserPalette)
	})
}

func (s *State) browserLanguagePicker(compact func() bool) ui.Element {
	c := ui.Current()
	langID := ui.NewSignal("zh-Hans")
	ui.Watch(c.Locale, func(locale, _ string) {
		if strings.HasPrefix(locale, "en") {
			langID.Set("en")
		} else {
			langID.Set("zh-Hans")
		}
	})
	options := func() []picker.SelectOption {
		if compact != nil && compact() {
			return []picker.SelectOption{
				{ID: "zh-Hans", Label: "中文"},
				{ID: "en", Label: "EN"},
			}
		}
		return []picker.SelectOption{
			{ID: "zh-Hans", Label: "简体中文"},
			{ID: "en", Label: "English"},
		}
	}
	return picker.Select(langID, options, picker.SelectOptions{
		Variant:    picker.SelectMinimal,
		Placement:  picker.SelectBelowEnd,
		PopupWidth: 132,
		Label:      browserLabel("shellLanguage"),
		OnChange: func() {
			if s.setLocale != nil {
				s.setLocale(langID.Peek())
			}
		},
	}).Key("gallery-language").Disabled(s.setLocale == nil).Style(style.Height(button.Small.Height()), style.NoShrink(true))
}

func (s *State) browserDrawerChannels() {
	w, b := s.window, &s.Browser
	size := ui.Current().Size()
	tok := theme.TokensOf()
	isHome := func() bool { return w.route.Get().mode == "home" }
	isFoundations := func() bool { return browserIsDesignFoundations(*w.route.Get()) }
	isComponents := func() bool {
		r := *w.route.Get()
		return browserRouteIsComponents(r.mode) && !browserIsDesignFoundations(r)
	}
	isAI := func() bool { return w.route.Get().mode == "ai" }

	ui.Column().Key("drawer-channels").Style(
		style.Width(style.Fill), style.Gap(8), style.Padding(0, 0, 12, 0),
		style.BorderWidth(0, 0, 1, 0), paintutil.BorderHairline(tok),
	).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(6), style.Align(style.Center)).Children(func() {
			button.Button(browserLabel("shellNavOverview"), button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small, Selected: isHome},
			}).Key("drawer-nav-overview").OnClick(func() { b.navigation.Set(false); s.navigateHome() })
			button.Button(browserLabel("shellComponents"), button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small, Selected: isComponents},
			}).Key("drawer-nav-components").OnClick(func() { b.navigation.Set(false); s.browserNavigate(-1, "~") })
			button.Button(browserLabel("shellNavFoundations"), button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small, Selected: isFoundations},
			}).Key("drawer-nav-foundations").OnClick(func() {
				b.navigation.Set(false)
				s.browserNavigateModule(browserModuleKey("视觉与动效", "设计基础"))
			})
			button.Button(browserLabel("shellNavForAI"), button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Small, Selected: isAI},
			}).Key("drawer-nav-for-ai").OnClick(func() { b.navigation.Set(false); s.navigateForAI() })
		})
		ui.Show(func() bool { return size.Get().Width < 350 }, func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
				ui.Text(browserLabel("shellLanguage")).Style(paintutil.Caption(tok))
				s.browserLanguagePicker(nil)
			})
		})
	})
}

func (s *State) browserSearch() ui.Element {
	b, q := &s.Browser, s.window.query
	b.init()
	changed := func() {
		b.dismissHelp.Set(false)
		if query := q.Peek(); s.Query != query || s.Mode != "catalog" {
			s.searchCatalog(query)
		}
	}
	help := browserLabel("shellSearchHelp")
	frame := input.StyleInput(ui.Row()).Key("catalog-search").Style(
		style.Width(style.Fill), style.MinWidth(0), style.Height(button.Small.Height()),
		style.Padding(0, 4, 0, 8), style.Gap(6), style.Align(style.Center),
	)
	tok := theme.TokensOf()
	frame.Style(style.Dynamic(func() style.Attr {
		if frame.FocusWithin() {
			return style.BorderColor(tok.Get().Focus.Ring)
		}
		return style.Attr{}
	}))
	frame.Children(func() {
		var editor ui.Element
		ui.Icon(icons.Search()).Style(style.Size(14, 14), paintutil.TertiaryText(tok), style.NoShrink(true)).AccessHidden(true)
		ui.Box().Key("editor-slot").Style(style.Grow(1), style.MinWidth(0), style.Height(button.Small.Height()-2), style.Align(style.Center)).Children(func() {
			editor = input.Input(q, input.Options{
				Appearance:  input.Borderless,
				Size:        button.Small,
				Label:       browserLabel("shellSearchLabel"),
				Placeholder: browserLabel("shellSidebarFilterPlaceholder"),
			}).OnChange(changed).OnSubmit(func() {
				if entry, ok := submittedCatalogEntry(q.Peek()); ok {
					s.Category = ""
					b.focusDocumentPending = true
					s.browserNavigate(entry.Index, "~")
				} else if key, ok := lookupBrowserModule(q.Peek()); ok {
					s.Category = ""
					b.focusDocumentPending = true
					s.browserNavigateModule(key)
				}
			}).Key("editor").Style(style.Height(button.Small.Height() - 2))
			// Tooltip also supplies the accessible description while the field is empty.
			editor.Tooltip(func() string {
				if q.Get() != "" || b.dismissHelp.Get() {
					return ""
				}
				return help()
			}).OnHover(func(in bool) {
				if !in && !editor.Focused() {
					b.dismissHelp.Set(false)
				}
			})
		})
		ui.Show(textDiffers(q, ""), func() {
			button.IconButton(browserLabel("shellClearSearch"), icons.X(), button.Style{Variant: button.Quiet, Size: button.Mini}).Key("clear").Style(style.Size(20), style.Padding(0), style.BorderWidth(0)).KeepFocus().OnClick(func() {
				q.Set("")
				editor.Focus()
				changed()
			})
		})
	})
	return frame
}

func (s *State) searchCatalog(query string) {
	s.leaveCurrentView()
	s.Query = query
	s.Mode = "catalog"
	b := &s.Browser
	b.CatalogScroll.ScrollTo(0, 0)
	b.CatalogActiveTarget = ""
	b.catalogTarget.Set("")
	b.original.Set(false)
	b.info.Set(false)
	s.routeChanged()
	s.browserRemember(true)
}

func (s *State) detailToolbar(width ui.Reader[float32], entry CatalogEntry, contents bool) {
	const minHeight float32 = 44
	siblings, idx := siblingModuleEntries(entry)
	tok := theme.TokensOf()
	toolbar := ui.Row().Style(style.MinHeight(minHeight), style.NoShrink(true), style.AlignSelf(style.Center), style.Gap(8), style.Wrap(true), style.Align(style.Center), style.Dynamic(func() style.Attr {
		outer, _, pad := browserDocumentLayout(width.Get(), entry.Measure)
		return style.Of(style.Width(outer), style.Padding(8, pad, 2, pad))
	})).Children(func() {
		s.returnButton("browser-return")
		if len(siblings) > 1 {
			key := browserModuleKey(navigationGroup(entry), entry.NavigationModule)
			button.Button(browserLabel("moduleViewAll", map[string]any{"count": len(siblings)}), button.Options{Icon: icons.LayoutGrid, Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Key("browser-module-all").OnClick(func() { s.showAllVariants(key) })
		} else if entry.Legacy {
			ui.Text(entry.Code).Style(theme.Style(func(t *theme.Tokens) style.Attr {
				return style.Of(style.Font(t.Typography.MonoFont), style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Tertiary))
			})).Selectable()
			ui.Text(browserLabel("legacyMark")).Style(paintutil.Caption(tok))
		}
		ui.Spacer()
		if len(siblings) > 1 && idx >= 0 {
			ui.Row().Key("sibling-pager").Style(style.NoShrink(true), style.Gap(8), style.Align(style.Center)).Children(func() {
				prev := button.IconButton(browserLabel("siblingPrev"), icons.ChevronLeft(), button.Style{Variant: button.Quiet, Size: button.Small}).Key("sibling-prev").Disabled(idx == 0)
				if idx > 0 {
					e := siblings[idx-1]
					prev.Tooltip(func() string { return sidebarName(s.currentLocale(), e) }).OnClick(func() { s.browserNavigateReference(e) })
				}
				ui.Text(strconv.Itoa(idx+1)+" / "+strconv.Itoa(len(siblings))).Style(theme.TextRoleStyle(theme.TextMono), paintutil.TertiaryText(tok))
				next := button.IconButton(browserLabel("siblingNext"), icons.ChevronRight(), button.Style{Variant: button.Quiet, Size: button.Small}).Key("sibling-next").Disabled(idx >= len(siblings)-1)
				if idx+1 < len(siblings) {
					e := siblings[idx+1]
					next.Tooltip(func() string { return sidebarName(s.currentLocale(), e) }).OnClick(func() { s.browserNavigateReference(e) })
				}
			})
		}
		if contents {
			s.contentsButton()
		}
	})
	if len(siblings) > 1 && idx >= 0 {
		f := &s.NoticeFamily
		f.pager = toolbar
		size := toolbar.Size()
		// The replacement toolbar mounts before the outgoing one is disposed.
		// Keep its clearance until the new measurement arrives after layout.
		initial := max(minHeight, f.pagerHeight.Peek())
		ui.Watch(func() float32 {
			if s.window.route.Get().mode != "" {
				return 0
			}
			if h := size.Get().Height; h > 0 {
				return h
			}
			return initial
		}, func(h, _ float32) { f.pagerHeight.Set(h) })
		ui.OnCleanup(func() {
			if f.pager == toolbar {
				f.pager = ui.Element{}
				f.pagerHeight.Set(0)
			}
		})
	}
}

func (s *State) moduleToolbar(width ui.Reader[float32], contents bool) {
	ui.Row().Style(style.Height(44), style.NoShrink(true), style.AlignSelf(style.Center), style.Gap(12), style.Align(style.Center), style.Dynamic(func() style.Attr {
		outer, _, pad := browserModuleLayout(width.Get())
		return style.Of(style.Width(outer), style.Padding(0, pad))
	})).Children(func() {
		s.returnButton("browser-module-return")
		ui.Spacer()
		if contents {
			s.contentsButton()
		}
	})
}

func (s *State) returnButton(key string) {
	button.Button(browserLabel("shellBack"), button.Options{Icon: icons.ArrowLeft, Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Key(key).Style(style.Margin(0, 0, 0, -8), style.Padding(0, 8)).OnClick(func() { s.browserNavigate(-1, "~") })
}

func (s *State) contentsButton() {
	size := ui.Current().Size()
	ui.Show(func() bool { return size.Get().Width < 1200 }, func() {
		button.Button(browserLabel("shellContents"), button.Options{Style: button.Style{Size: button.Small}}).Key("browser-info-open").OnClick(setFlag(s.Browser.info, true))
	})
}
