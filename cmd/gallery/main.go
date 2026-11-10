// The gallery command presents interactive Mila UI components.
package main

import (
	"flag"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/gallery"
	"log"
)

func main() {
	width := flag.Int("width", 1280, "window width")
	height := flag.Int("height", 900, "window height")
	light := flag.Bool("light", false, "light theme")
	buttons := flag.Bool("buttons", true, "open buttons page")
	page := flag.Int("page", -1, "gallery page index; overrides buttons")
	flag.Parse()
	s := gallery.New()
	s.Dark = !*light
	if *buttons {
		s.Page = 1
	}
	if *page >= 0 && *page < gallery.PageCount() {
		s.Page = *page
	}
	mygo.App.SetName("Mila UI Gallery")
	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{Title: "Mila UI · 组件展厅", Width: *width, Height: *height, MinWidth: 360, MinHeight: 540, Content: ui.View(s.View)})
		s.SettingsPrograms.Host.Update = func(fn func()) { window.Update(fn) }
		s.SettingsAccounts.Host.Update = func(fn func()) { window.Update(fn) }
		s.SettingsNativeConfig.Host.Update = func(fn func()) { window.Update(fn) }
		s.SettingsNativeResources.Host.Update = func(fn func()) { window.Update(fn) }
		s.SettingsPluginsSync.Host.Update = func(fn func()) { window.Update(fn) }
		s.Usage.Publish = func(fn func()) { window.Update(fn) }
		s.ManagedAgents.Update = func(fn func()) { window.Update(fn) }
		s.ManagedResources.Update = func(fn func()) { window.Update(fn) }
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
