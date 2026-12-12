package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/notification"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const showcaseToolbarHeight float32 = 64

func registerGalleryModShortcut(extra ui.Modifiers, key ui.Key, fn func()) {
	ui.Shortcut(ui.Cmd|extra, key, fn)
	if ui.Ctrl != ui.Cmd {
		ui.Shortcut(ui.Ctrl|extra, key, fn)
	}
}

// View mounts the gallery component browser or standalone shell.
func (s *State) View() {
	if s.closed {
		return
	}
	switch s.Mode {
	case "", "catalog", "module", "showcase":
	default:
		s.Mode = "catalog"
	}
	if s.Appearance == nil || s.Appearance.Theme.Dark != s.Dark {
		mode := theme.AppearanceLight
		if s.Dark {
			mode = theme.AppearanceDark
		}
		opts := s.currentAppearanceOptions()
		opts.Mode = mode
		s.applyAppearance(theme.NewAppearance(opts))
	}
	w := s.bindWindow()
	s.CodeEditors.watchSaveVisibility()
	registerGalleryModShortcut(0, ui.KeyEqual, func() { s.stepZoom(1) })
	registerGalleryModShortcut(ui.Shift, ui.KeyEqual, func() { s.stepZoom(1) })
	registerGalleryModShortcut(0, ui.KeyMinus, func() { s.stepZoom(-1) })
	registerGalleryModShortcut(0, ui.Key0, func() { s.setZoom(1) })
	ui.Watch(w.ctx.Locale, func(locale, _ string) { s.locale = locale })
	ui.Show(func() bool { return w.route.Get().mode == "showcase" }, s.renderWorkbenchShowcase, func() {
		s.noticeViewport()
		if s.ComponentsOnly {
			s.browserView()
		} else {
			ui.DynamicOn(w.ctx.Locale, func(string) { s.standalone() })
		}
	})
}

// Mount the toast layer below the shell's interactive popups. Its constraints
// follow the viewport without dropping notices when the window is resized.
func (s *State) noticeViewport() {
	size := ui.Current().Size()
	top := showcaseToolbarHeight
	if s.ComponentsOnly {
		top = browserToolbarHeight
	}
	options := ui.NewMemo(func() noticeGeometry {
		d := size.Get()
		o := s.NoticeFamily.viewportOptions(top, d.Width, d.Height)
		return noticeGeometry{o.Stack, o.Placement, o.Margin}
	})
	notification.NotificationViewportWithOptions(&s.NoticeFamily.Stack, notification.NotificationViewportOptions{
		StackFunc:     func() notification.NotificationStackMode { return options.Get().stack },
		PlacementFunc: func() notification.Placement { return options.Get().placement },
		MarginFunc:    func() notification.NotificationInsets { return options.Get().margin },
	})
}

type noticeGeometry struct {
	stack     notification.NotificationStackMode
	placement notification.Placement
	margin    notification.NotificationInsets
}

func (s *State) standalone() {
	w := s.window
	size := w.ctx.Size()
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(theme.Color(func(t *theme.Tokens) style.Color { return t.Surface.Canvas }))).Children(func() {
		ui.Row().Style(style.Height(showcaseToolbarHeight), style.Width(style.Fill), style.Padding(theme.SpaceControl), style.Gap(theme.SpaceInline), style.Align(style.Center)).Children(func() {
			action("showcase-home", "mila / ui", button.Style{Variant: button.Quiet}, func() { s.fallbackPage(-1) })
			if s.PreviewVersion != "" {
				ui.Text(s.PreviewVersion).Style(theme.Style(func(t *theme.Tokens) style.Attr {
					return style.Of(style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Tertiary))
				}))
			}
			ui.DynamicOn(func() bool { return size.Get().Width < appearanceTextWidth }, func(bool) { s.appearanceSegments(size.Peek().Width) })
		})
		ui.Show(func() bool { return w.route.Get().mode == "catalog" }, func() {
			ui.ScrollView().Key("showcase-catalog").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Padding(theme.SpaceSection), style.Gap(theme.SpaceSection)).Children(s.catalogView)
		}, func() {
			ui.Column().Key("showcase-components").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(s.componentView)
		})
	})
}

func (s *State) fallbackPage(page int) {
	s.Recorders.stopMicrophones()
	if page < 0 {
		s.Mode = "catalog"
	} else {
		s.Mode, s.Page = "", page
	}
	s.routeChanged()
}

func (s *State) catalogView() {
	locale := s.locale
	tok := theme.TokensOf()
	ui.Text(galleryText(locale, "shellShowcaseTagline")).Style(style.FontSize(func() float32 { return tok.Get().Typography.Title }), style.FontWeight(600))
	ui.Text(galleryText(locale, "shellShowcaseCount", map[string]any{"count": PageCount()})).Style(style.FontSize(func() float32 { return tok.Get().Typography.Section }), style.TextColor(func() style.Color { return tok.Get().Text.Secondary }))
	ui.Text(galleryText(locale, "shellShowcaseSubtitle")).Style(style.FontSize(func() float32 { return tok.Get().Typography.Body }), style.TextColor(func() style.Color { return tok.Get().Text.Tertiary }))
	s.fallbackSearch(galleryText(locale, "shellShowcaseSearchPlaceholder"))
	s.fallbackCategorySelect()
	size := ui.Current().Size()
	cardWidth := func() float32 {
		if width := size.Get().Width; width < 720 {
			return max(0, width-2*theme.SpaceSection)
		}
		return 280
	}
	mount.Keyed(s.currentFilter, func(filter galleryFilter) {
		matches := searchCatalogView(filter.query, filter.category)
		ui.Text(galleryText(locale, "shellShowcaseMatchCount", map[string]any{"matches": len(matches), "total": PageCount()})).Style(style.FontSize(func() float32 { return tok.Get().Typography.Caption }), style.TextColor(func() style.Color { return tok.Get().Text.Tertiary }))
		if len(matches) == 0 {
			ui.Text(galleryText(locale, "shellShowcaseNoMatches"))
			return
		}
		for _, category := range catalogCategories {
			var entries []CatalogEntry
			for _, e := range matches {
				if e.Category == category {
					entries = append(entries, e)
				}
			}
			if len(entries) == 0 {
				continue
			}
			ui.Column().Key(category).Style(style.Width(style.Fill), style.Gap(theme.SpaceControl)).Children(func() {
				ui.Text(catalogCategoryLabel(locale, category)).Style(style.FontSize(func() float32 { return tok.Get().Typography.Section }), style.FontWeight(600))
				ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.Stretch)).Children(func() {
					for _, e := range entries {
						surface.InfoCard().Key(e.Index).Style(style.Width(cardWidth), style.Padding(theme.SpaceControl), style.Gap(theme.SpaceInline)).Children(func() {
							action(fmt.Sprintf("catalog-%d", e.Index), catalogLabel(e, e.Name), button.Style{Variant: button.Quiet}, func() { s.fallbackPage(e.Index) })
							ui.Text(e.Purpose).Style(style.FontSize(func() float32 { return tok.Get().Typography.Caption }), style.TextColor(func() style.Color { return tok.Get().Text.Secondary }))
							ui.Text(fmt.Sprintf("-page %d · %s", e.Index, e.Topic)).Style(style.FontSize(func() float32 { return tok.Get().Typography.Caption }), style.TextColor(func() style.Color { return tok.Get().Text.Tertiary }))
						})
					}
				})
			})
		}
	})
}
