package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Route and filter changes have separate readers. Typing a query should
// never replace the text input or the document currently being edited.
type galleryRoute struct {
	mode, module string
	page         int
}

type galleryWindow struct {
	ctx             *ui.Context
	route           *ui.Signal[*galleryRoute]
	query, category *ui.Signal[string]
	appearance      *ui.Signal[*theme.Appearance]
	settings        *ui.Signal[*appearance.SettingsValue]
	drawer          *ui.Signal[bool]
}

// currentLocale follows the window in reactive bindings. Code generation
// also runs before the gallery is attached to a window.
func (s *State) currentLocale() string {
	if s.window != nil {
		return s.window.ctx.Locale()
	}
	return s.locale
}

func (s *State) destination() galleryRoute {
	return galleryRoute{mode: s.Mode, module: s.Browser.Module, page: s.Page}
}

// bindWindow runs after startup navigation and before any child is mounted.
// Navigation and example export are also usable without a window.
func (s *State) bindWindow() *galleryWindow {
	c := ui.Current()
	if s.zoomPending {
		c.SetZoom(s.effectiveZoom())
		s.zoomPending = false
	}
	s.zoom = ui.Untrack(c.Zoom)
	w := &galleryWindow{
		ctx:        c,
		route:      ui.NewSignalFunc(new(s.destination()), func(a, b *galleryRoute) bool { return *a == *b }),
		query:      ui.NewSignal(s.Query),
		category:   ui.NewSignal(s.Category),
		appearance: ui.NewSignal(s.Appearance),
		settings:   ui.NewSignalFunc(new(s.appearanceSettingsValue()), func(a, b *appearance.SettingsValue) bool { return *a == *b }),
		drawer:     ui.NewSignal(s.Browser.AppearanceDrawerOpen),
	}
	s.window = w
	ui.OnCleanup(func() {
		if s.window == w {
			s.window = nil
		}
	})
	theme.AdoptAppearance(w.appearance)
	motion.Adopt(func() motion.Policy { return w.settings.Get().Motion })
	// Keep sampling scoped to the active route, independent of card virtualization.
	mount.Keyed(func() galleryRoute { return *w.route.Get() }, func(galleryRoute) { s.advanceLineSimulation() })
	ui.Watch(c.Zoom, func(z, _ float32) {
		if s.window == w && !s.closed && s.zoom != z {
			s.zoom = z
			w.settings.Set(new(s.appearanceSettingsValue()))
		}
	})
	return w
}

func (s *State) routeChanged() {
	if w := s.window; w != nil && !s.closed {
		if s.Mode == "showcase" && w.route.Peek().mode != "showcase" {
			s.suspendBrowser(w)
		}
		w.query.Set(s.Query)
		w.category.Set(s.Category)
		w.route.Set(new(s.destination()))
	}
}

// Entering the workbench removes the browser's mounted surfaces. Pause the
// outgoing route while its readers, native editors and viewport still exist.
func (s *State) suspendBrowser(w *galleryWindow) {
	b := &s.Browser
	now := w.ctx.Now()
	if b.DetailBuilt {
		s.pauseDetailPlayback(catalogEntry(w.route.Peek().page), now)
		b.DetailBuilt = false
		b.detailRetained = false
	}
	if b.lastRenderedModule != "" {
		for _, entry := range browserModuleEntries(b.lastRenderedModule) {
			s.pauseModulePlayback(entry, now)
		}
		b.lastRenderedModule = ""
	}
	b.CatalogBuilt = false
	b.paletteMounted = false
	s.NoticeFamily.Stack.DismissAll()
}

func (s *State) settingsChanged() {
	if w := s.window; w != nil && !s.closed {
		if s.zoomPending {
			s.zoomPending = false
			w.ctx.SetZoom(s.effectiveZoom())
		}
		w.appearance.Set(s.Appearance)
		w.settings.Set(new(s.appearanceSettingsValue()))
	}
}

func (s *State) liveSettings() appearance.SettingsValue {
	if w := s.window; w != nil {
		return *w.settings.Get()
	}
	return s.appearanceSettingsValue()
}

func (s *State) drawerChanged() {
	if w := s.window; w != nil && !s.closed {
		w.drawer.Set(s.Browser.AppearanceDrawerOpen)
	}
}

func (s *State) drawerOpen() bool {
	if w := s.window; w != nil {
		return w.drawer.Get()
	}
	return s.Browser.AppearanceDrawerOpen
}
