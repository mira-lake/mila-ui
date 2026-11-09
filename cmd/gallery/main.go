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
		mygo.NewWindow(mygo.WindowOptions{Title: "Mila UI · 组件展厅", Width: *width, Height: *height, MinWidth: 360, MinHeight: 540, Content: ui.View(s.View)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
