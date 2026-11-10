// The gallery command presents interactive Mila UI components.
package main

import (
	"flag"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"github.com/mira-lake/mila-ui/internal/gallery"
	"log"
)

func main() {
	width := flag.Int("width", 1280, "window width")
	height := flag.Int("height", 900, "window height")
	light := flag.Bool("light", false, "light theme")
	buttons := flag.Bool("buttons", true, "open buttons page")
	vt := flag.Bool("terminal-vt", false, "enable synthetic VT with an explicit verified MYGO_GHOSTTY_VT resource")
	page := flag.Int("page", -1, "gallery page index; overrides buttons")
	flag.Parse()
	s := gallery.New()
	mode := mila.AppearanceDark
	if *light {
		mode = mila.AppearanceLight
	}
	s.AdoptAppearance(mila.NewAppearance(mila.AppearanceOptions{Mode: mode}))
	if *buttons {
		s.Page = 1
	}
	if *page >= 0 && *page < gallery.PageCount() {
		s.Page = *page
	}
	mygo.App.SetName("Mila UI Gallery")
	mygo.App.WhenReady(func() {
		window := mygo.NewWindow(mygo.WindowOptions{Title: "Mila UI · 组件展厅", Width: *width, Height: *height, MinWidth: 360, MinHeight: 540, Content: ui.View(s.View)})
		s.ConfigureTerminals(terminalFactory(*vt), func(fn func()) { window.Update(fn) })
		window.OnClosed(func() { s.CommandOutput.Close(); s.Terminal.Close() })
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
