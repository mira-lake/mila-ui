package main

import (
	"flag"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/internal/gallery"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var (
	previewVersion string
	previewCommit  string
)

func applyLaunchPage(s *gallery.State, buttons bool, page int, code string) {
	if buttons || page >= 0 || code != "" {
		s.Mode = ""
	}
	if buttons {
		if entry, ok := gallery.LookupCatalogCode("Button-01"); ok {
			s.Page = entry.Index
		}
	}
	if page >= 0 {
		if entry, ok := gallery.LookupCatalogPage(page); ok {
			s.Page = entry.Index
		}
	}
	if code != "" {
		if entry, ok := gallery.LookupCatalogCode(code); ok {
			s.Page = entry.Index
		}
	}
}

func main() {
	componentsOnly := flag.Bool("components-only", true, "show component browser shell")
	width := flag.Int("width", 1280, "window width")
	height := flag.Int("height", 900, "window height")
	light := flag.Bool("light", false, "light theme")
	reduceMotion := flag.Bool("reduce-motion", false, "enable reduced motion")
	buttons := flag.Bool("buttons", false, "open buttons page")
	page := flag.Int("page", -1, "gallery page index; overrides buttons")
	code := flag.String("code", "", "open gallery form code; overrides page and buttons")
	font := flag.String("font", "geist", "interface font: system or geist")
	flag.Parse()
	family, err := configureTypeface(*font)
	if err != nil {
		log.Printf("Interface font unavailable; using system font: %v", err)
	}

	s := gallery.New()
	s.ConfigureTypeface(family)
	s.ConfigureLanguage(mygo.App.SetLocale)
	s.ComponentsOnly = *componentsOnly
	if s.ComponentsOnly {
		s.PreviewVersion, s.PreviewCommit = previewMetadata()
	}
	s.Mode = "catalog"
	mode := theme.AppearanceDark
	if *light {
		mode = theme.AppearanceLight
	}
	s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{
		Mode:         mode,
		ReduceMotion: *reduceMotion,
	}))
	applyLaunchPage(s, *buttons, *page, *code)
	mygo.App.SetName("Mila UI Gallery")
	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{
			Title:     gallery.WindowTitle(mygo.App.Locale()),
			Width:     *width,
			Height:    *height,
			MinWidth:  360,
			MinHeight: 540,
			Content:   ui.View(s.View),
		})
		closeLocale := mygo.App.OnLocaleChanged(func(language string) {
			window.SetTitle(gallery.WindowTitle(language))
		})
		s.ConfigureHost(func(fn func()) { window.Update(fn) })
		maximized := ui.NewSignal(window.IsMaximized())
		s.ConfigureWindowControls(gallery.WindowControls{
			CanMinimize:    window.IsMinimizable,
			Minimize:       window.Minimize,
			CanMaximize:    window.IsMaximizable,
			ToggleMaximize: window.ToggleMaximize,
			IsMaximized:    maximized.Get,
		})
		syncMaximized := func() {
			window.Update(func() { maximized.Set(window.IsMaximized()) })
		}
		offMax := window.OnMaximize(syncMaximized)
		offUnmax := window.OnUnmaximize(syncMaximized)
		configureFilePicker(s, window)
		closeNavigation := configureNavigation(s, func(fn func()) { window.Update(fn) })
		closeMotion := configureReducedMotion(s, *reduceMotion, func(fn func()) { window.Update(fn) })
		window.OnClosed(func() {
			offMax()
			offUnmax()
			closeLocale()
			closeNavigation()
			closeMotion()
			s.Close()
		})
		signalPreviewReady()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
