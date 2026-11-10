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

var previewVersion string
var previewCommit string

func main() {
	componentsOnly := flag.Bool("components-only", true, "show components without archived page assemblies")
	width := flag.Int("width", 1280, "window width")
	height := flag.Int("height", 900, "window height")
	light := flag.Bool("light", false, "light theme")
	buttons := flag.Bool("buttons", false, "open buttons page")
	vt := flag.Bool("terminal-vt", false, "enable synthetic VT with an explicit verified MYGO_GHOSTTY_VT resource")
	page := flag.Int("page", -1, "gallery page index; overrides buttons")
	workbench := flag.Bool("workbench", false, "open the retained ABC / W1–W8 workbench")
	settings := flag.Bool("settings", false, "open complete N01–N20 settings")
	flag.Parse()
	s := gallery.New()
	s.ComponentsOnly = *componentsOnly
	if s.ComponentsOnly {
		s.PreviewVersion = previewVersion
		s.PreviewCommit = previewCommit
	}
	s.Mode = "catalog"
	if s.ComponentsOnly {
		s.Mode = ""
		s.Page = 1
	}
	if *buttons || *page >= 0 {
		s.Mode = ""
	}
	if *workbench {
		s.Mode = "workbench"
	}
	if *settings {
		s.Mode = "settings"
	}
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
		s.ConfigureHost(terminalFactory(*vt), func(fn func()) { window.Update(fn) })
		closeNavigation := configureNavigation(s, func(fn func()) { window.Update(fn) })
		window.OnClosed(func() { closeNavigation(); s.Close() })
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
