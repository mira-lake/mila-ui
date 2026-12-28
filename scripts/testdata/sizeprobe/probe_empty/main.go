// Command probe_empty measures the baseline Wasm and desktop binary footprint
// of a minimal MyGo application with no Mila UI imports.
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	mygo.App.SetName("Mila UI Empty Probe")
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Empty Probe",
			Width:   640,
			Height:  480,
			Content: ui.View(func() { ui.Text("Empty") }),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
