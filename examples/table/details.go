package tableexamples

import (
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Table04 keeps expanded panels keyed to their parent across host-side sorting.
//
//mila:example Table-04
func Table04(rows *ui.Signal[[]Project], expanded *ui.Set[string], order *ui.Signal[ui.SortOrder]) {
	columns := []ui.TableColumn{{ID: "name", Title: "Project", Sortable: true}, {ID: "owner", Title: "Owner", Sortable: true}}
	table.DetailTable(rows, func(p Project) string { return p.ID }, columns, func(p Project, col int) {
		if col == 0 {
			open := func() bool { return expanded.Has(p.ID) }
			button.Button(p.Name, button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}, Icon: icons.ChevronRight,
				IconAngle: func() float32 {
					if open() {
						return 90
					}
					return 0
				}}).Expanded(open).OnClick(func() { expanded.Toggle(p.ID) })
		} else {
			ui.Text(p.Owner)
		}
	}, table.DetailOptions[Project]{
		Table: table.Options{Sort: order}, Expanded: expanded,
		Detail: func(p Project) {
			descriptions.Descriptions([]descriptions.DescriptionItem{
				{Label: prop.Str("Status"), Value: prop.Str(p.Status)},
				{Label: prop.Str("Score"), Value: prop.Str(strconv.Itoa(p.Score))},
			}, descriptions.Options{Label: prop.Str(p.Name), Inline: true, Compact: true}).
				Style(style.PaddingStart(theme.SpaceSection+theme.SpaceMicro), style.PaddingY(theme.SpaceMicro))
		},
	}).Style(style.Height(320))
}
