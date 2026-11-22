package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var cities = []picker.SelectOption{
	{ID: "ams", Label: "Amsterdam"},
	{ID: "kyo", Label: "Kyoto"},
	{ID: "osl", Label: "Oslo"},
	{ID: "tor", Label: "Toronto"},
}

type model struct {
	selectedID string
	query      string
}

func (m *model) view(c *ui.Context) {
	ui.Column(c).Fill().Padding(theme.SpaceGroup).Gap(theme.SpaceControl).Children(func() {
		picker.Select(c.Key("city"), &m.selectedID, cities, picker.SelectOptions{
			Label:       "City",
			Placeholder: "Search cities",
			Query:       &m.query,
		})
		selected := "None"
		for _, city := range cities {
			if city.ID == m.selectedID {
				selected = city.Label
				break
			}
		}
		ui.Text(c, "Selected city: "+selected).Role(ui.RoleStatus)
	})
}

func main() {
	m := &model{selectedID: "ams"}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Searchable select",
			Width:   420,
			Height:  300,
			Content: ui.View(m.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
