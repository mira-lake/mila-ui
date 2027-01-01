package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	case "", "home", "catalog", "module", "ai", "showcase":
	default:
		if s.ComponentsOnly {
			s.Mode = "home"
		} else {
			s.Mode = "catalog"
		}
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
	s.projectNavigation.watchArchives()
	s.NavWorkbench.watchArchives()
	registerGalleryModShortcut(0, ui.KeyEqual, func() { s.stepZoom(1) })
	registerGalleryModShortcut(ui.Shift, ui.KeyEqual, func() { s.stepZoom(1) })
	registerGalleryModShortcut(0, ui.KeyMinus, func() { s.stepZoom(-1) })
	registerGalleryModShortcut(0, ui.Key0, func() { s.setZoom(1) })
	ui.Watch(w.ctx.Locale, func(locale, _ string) { s.locale = locale })
	s.noticeViewport()
	if s.ComponentsOnly {
		s.browserView()
	} else {
		ui.DynamicOn(w.ctx.Locale, func(string) { s.standalone() })
	}
}

// Keep the window's notifications mounted across page and size changes.
func (s *State) noticeViewport() {
	size := ui.Current().Size()
	// Native toasts sit above popovers. Yield that layer to the inbox
	// without dismissing notices or recreating the stack.
	for i := range s.NotificationCenter {
		center := &s.NotificationCenter[i].center
		if center.Open == nil {
			center.Open = ui.NewSignal(false)
		}
	}
	inboxOpen := func() bool {
		for i := range s.NotificationCenter {
			if s.NotificationCenter[i].center.Open.Get() {
				return true
			}
		}
		return false
	}
	top := showcaseToolbarHeight
	if s.ComponentsOnly {
		top = browserToolbarHeight
	}
	mount.KeyedAny(func() any {
		d := size.Get()
		o := s.NoticeFamily.viewportOptions(top, d.Width, d.Height)
		return noticeGeometry{o.Stack, o.Placement, o.Margin}
	}, func(v any) {
		g := v.(noticeGeometry)
		viewport := notification.Viewport(&s.NoticeFamily.Stack, notification.ViewportOptions{
			Stack:     g.stack,
			Placement: g.placement,
			Margin:    g.margin,
		})
		viewport.Hidden(inboxOpen)
		if s.ComponentsOnly && g.placement == notification.TopEnd {
			s.NoticeFamily.avoidBrowserControls(viewport)
		}
	})
}

type noticeGeometry struct {
	stack     notification.StackMode
	placement notification.Placement
	margin    notification.Insets
}

func (s *State) standalone() {
	w := s.window
	size := w.ctx.Size()
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(theme.Color(func(t *theme.Tokens) style.Color { return t.Surface.Canvas }))).Children(func() {
		ui.Row().Style(style.Height(showcaseToolbarHeight), style.Width(style.Fill), style.Padding(theme.SpaceControl), style.Gap(theme.SpaceInline), style.Align(style.Center)).Children(func() {
			action("showcase-home", "mila / ui", button.Style{Variant: button.Quiet}, func() { s.fallbackPage("") })
			if s.PreviewVersion != "" {
				ui.Text(s.PreviewVersion).Style(paintutil.Caption(theme.TokensOf()))
			}
			s.appearanceSegments(size.Peek().Width)
		})
		ui.Show(func() bool { return w.route.Get().mode == "catalog" }, func() {
			ui.ScrollView().Key("showcase-catalog").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Padding(theme.SpaceSection), style.Gap(theme.SpaceSection)).Children(s.catalogView)
		}, func() {
			ui.Column().Key("showcase-components").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Children(s.componentView)
		})
	})
}

func (s *State) fallbackPage(code string) {
	s.Recorders.stopMicrophones()
	s.closeImageViewers()
	if code == "" {
		s.Mode = "catalog"
	} else {
		s.Mode, s.Code = "", catalogEntry(code).Code
	}
	s.routeChanged()
}

func (s *State) catalogView() {
	locale := s.locale
	tok := theme.TokensOf()
	ui.Text(galleryText(locale, "shellShowcaseTagline")).Style(style.FontSize(func() float32 { return tok.Get().Typography.Title }), style.FontWeight(600))
	ui.Text(galleryText(locale, "shellShowcaseCount", map[string]any{"count": PageCount()})).Style(style.FontSize(func() float32 { return tok.Get().Typography.Section }), paintutil.SecondaryText(tok))
	ui.Text(galleryText(locale, "shellShowcaseSubtitle")).Style(paintutil.BodySize(tok), paintutil.TertiaryText(tok))
	s.fallbackSearch(galleryText(locale, "shellShowcaseSearchPlaceholder"))
	s.fallbackCategorySelect()
	size := ui.Current().Size()
	cardWidth := func() float32 {
		if width := size.Get().Width; width < 720 {
			return max(0, width-2*theme.SpaceSection)
		}
		return 280
	}
	mount.KeyedAny(func() any { return s.currentFilter() }, func(raw any) {
		filter, _ := raw.(galleryFilter)
		matches := searchCatalogView(filter.query, filter.category)
		ui.Text(galleryText(locale, "shellShowcaseMatchCount", map[string]any{"matches": len(matches), "total": PageCount()})).Style(paintutil.Caption(tok))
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
						surface.InfoCard().Key(e.Code).Style(style.Width(cardWidth), style.Padding(theme.SpaceControl), style.Gap(theme.SpaceInline)).Children(func() {
							action("catalog-"+e.Code, catalogLabel(e, e.Name), button.Style{Variant: button.Quiet}, func() { s.fallbackPage(e.Code) })
							ui.Text(e.Purpose).Style(paintutil.SecondaryCaption(tok))
							ui.Text(fmt.Sprintf("%s · %s", e.Code, e.Topic)).Style(paintutil.Caption(tok))
						})
					}
				})
			})
		}
	})
}
