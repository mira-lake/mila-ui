package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func main() {
	mygo.App.SetLanguages("en")
	mygo.App.WhenReady(func() {
		w := newWorkbench()
		window := mygo.NewWindow(mygo.WindowOptions{
			Title:     "Mila Workbench",
			Width:     1200,
			Height:    800,
			MinWidth:  900,
			MinHeight: 540,
			Content:   ui.View(w.view),
		})
		window.OnClosed(w.close)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (w *workbench) view() {
	light := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	dark := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	theme.AdoptAppearance(func() *theme.Appearance {
		if w.dark.Get() {
			return dark
		}
		return light
	})
	const sidebarWidth float32 = 248
	ui.Split(ui.NewSignal(sidebarWidth), w.navigation, func() {
		ui.DynamicOn(w.current.Get, (*session).view)
	}).Reset(sidebarWidth).Limits(ui.SplitLimits{
		FirstMin: 228, FirstMax: 360, SecondMin: 560,
	}).Style(style.Size(style.Fill, style.Fill))
}
