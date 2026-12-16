package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type model struct {
	selectedID *ui.Signal[string]
	query      *ui.Signal[string]
}

func newModel() *model {
	return &model{
		selectedID: ui.NewSignal("ams"),
		query:      ui.NewSignal(""),
	}
}

func (m *model) view() {
	ui.Column().
		Style(s.Size(s.Fill, s.Fill), s.Padding(theme.SpaceGroup), s.Gap(theme.SpaceControl)).
		Children(func() {
			cities := []picker.SelectOption{
				{ID: "ams", Label: "Amsterdam"},
				{ID: "kyo", Label: "Kyoto"},
				{ID: "osl", Label: "Oslo"},
				{ID: "tor", Label: "Toronto"},
			}
			picker.Select(m.selectedID, cities, picker.SelectOptions{
				Label:       prop.Str("City"),
				Placeholder: prop.Str("Search cities"),
				Query:       m.query,
				Clearable:   true,
			})
			ui.Text(func() string {
				id := m.selectedID.Get()
				selected := "None"
				for _, city := range cities {
					if city.ID == id {
						selected = city.Label
						break
					}
				}
				return "Selected city: " + selected
			}).Role(ui.RoleStatus)
		})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Searchable select",
			Width:   420,
			Height:  300,
			Content: ui.View(newModel().view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
