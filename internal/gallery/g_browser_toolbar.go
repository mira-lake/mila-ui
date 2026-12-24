package gallery

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func browserLabel(key string, args ...map[string]any) func() string {
	c := ui.Current()
	return func() string { return galleryText(c.Locale(), key, args...) }
}

func (s *State) browserToolbar() {
	c := ui.Current()
	size := c.Size()

	narrow := func() bool { return size.Get().Width < browserNarrowWidth }
	compact := func() bool { return size.Get().Width < 1080 }
	// Leave the search field and appearance switch intact when the catalog
	// shortcut shares the bar with a build number and zoom control.
	tight := func() bool { return size.Get().Width < 1440 && s.window.route.Get().mode == "catalog" }
	tok := theme.TokensOf()
	ui.Column().Hidden(s.Browser.original).Style(style.Width(style.Fill), style.Height(browserToolbarHeight), style.NoShrink(true), style.Justify(style.Center), style.BorderWidth(0, 0, 1, 0), paintutil.BorderHairline(tok)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Height(36), style.Align(style.Center), style.Dynamic(func() style.Attr {
			if narrow() {
				return style.Of(style.Padding(0, 8), style.Gap(3))
			}
			if compact() || tight() {
				return style.Of(style.Padding(0, 16), style.Gap(8))
			}
			return style.Of(style.Padding(0, 24), style.Gap(12))
		})).Children(func() {
			ui.Text("mila-ui").Hidden(func() bool {
				width := size.Get().Width
				return width < 350 || width < 380 && math.Abs(float64(c.Zoom()-1)) > .001
			}).Style(style.FontSize(func() float32 {
				if narrow() {
					return 16
				}
				return 18
			}), style.FontWeight(600), style.TextColor(func() style.Color { return tok.Get().Brand.Primary }), style.SingleLine(true), style.NoShrink(true))
			ui.Show(narrow, func() {
				button.IconButton(browserLabel("shellDirectory"), icons.Menu(), button.Style{Variant: button.Quiet, Size: button.Small}).Key("browser-home").OnClick(setFlag(s.Browser.navigation, true))
			}, func() {
				button.Button(browserLabel("shellLibrary"), button.Options{Style: button.Style{Variant: button.Quiet}}).Key("browser-home").OnClick(func() { s.browserNavigate(-1, "~") })
			})
			s.browserSearch().Hidden(narrow).Style(style.MinWidth(func() float32 {
				if compact() {
					return 240
				}
				return 328
			}), style.Shrink(1))
			ui.Show(func() bool { return !narrow() && s.window.route.Get().mode == "catalog" }, func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(theme.SpaceInline), style.NoShrink(true)).Children(func() {
					s.browserPaletteButton()
					ui.Text(browserLabel("shellGlobalCommands")).Hidden(tight).Style(paintutil.SecondaryCaption(tok), style.SingleLine(true))
				})
			})
			ui.Spacer()
			if s.PreviewVersion != "" {
				ui.Text(strings.Replace(s.PreviewVersion, "build-", "build ", 1)).Hidden(func() bool { return size.Get().Width < 1020 }).Style(style.FontSize(12), paintutil.TertiaryText(tok), style.SingleLine(true), style.NoShrink(true))
			}
			s.zoomIndicatorBadge()
			s.appearanceSettingsButton()
			language := ui.NewSignal("简体中文")
			ui.Watch(c.Locale, func(locale, _ string) {
				if strings.HasPrefix(locale, "en") {
					language.Set("English")
				} else {
					language.Set("简体中文")
				}
			})
			ui.Select(language, browserLanguageOptions).Key("gallery-language").Hidden(func() bool { return size.Get().Width < 296 }).Style(style.MinWidth(0), style.Height(28), style.NoShrink(true), style.Dynamic(func() style.Attr {
				if !narrow() {
					return style.Of(style.Width(96), style.Padding(0, 10), style.Gap(4))
				}
				width := float32(80)
				if language.Get() == "English" {
					width = 73
				}
				return style.Of(style.Width(width), style.Padding(0, 3), style.Gap(2))
			})).Label(browserLabel("shellLanguage")).Disabled(s.setLocale == nil).OnChange(func() {
				tag := "zh-Hans"
				if language.Peek() == "English" {
					tag = "en"
				}
				if s.setLocale != nil {
					s.setLocale(tag)
				}
			})
			s.appearanceSegments(size.Peek().Width)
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
	frame := input.StyleInput(ui.Row()).Key("catalog-search").Style(style.Grow(1), style.MaxWidth(420), style.Padding(0, 8, 0, 12), style.Align(style.Center))
	tok := theme.TokensOf()
	frame.Style(style.Dynamic(func() style.Attr {
		if frame.FocusWithin() {
			return style.BorderColor(tok.Get().Focus.Ring)
		}
		return style.Attr{}
	}))
	frame.Children(func() {
		var editor ui.Element
		ui.Box().Key("editor-slot").Style(style.Grow(1), style.MinWidth(0), style.Height(button.Medium.Height()-2), style.Align(style.Center)).Children(func() {
			editor = input.Input(q, input.Options{
				Appearance: input.Borderless, Size: button.Medium, Label: browserLabel("shellSearchLabel"), Placeholder: browserLabel("shellSearchPlaceholder"),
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
			}).Key("editor").Style(style.Height(button.Medium.Height() - 2))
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
			button.IconButton(browserLabel("shellClearSearch"), icons.X(), button.Style{Variant: button.Quiet, Size: button.Small}).Key("clear").Style(style.Size(28), style.Padding(0), style.BorderWidth(0)).KeepFocus().OnClick(func() {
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
				ui.Text(strconv.Itoa(idx+1)+" / "+strconv.Itoa(len(siblings))).Style(style.Font(func() string { return tok.Get().Typography.MonoFont }), style.FontSize(11), paintutil.TertiaryText(tok))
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
