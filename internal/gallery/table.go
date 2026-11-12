package gallery

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

type tableProject struct {
	ID, Name, Owner, Status string
	Score, Due              int
	Tone                    mila.TagTone
}

type tableDemo struct {
	Rows         []tableProject
	List         ui.ListState
	Selected     ui.Selection[string]
	Sort, sorted ui.SortOrder
	Reduced      bool
	code         exampleCodeCache[bool]
}

type tableFamily struct{ Form, Preview, Module *tableDemo }

func newTableDemo() *tableDemo {
	return &tableDemo{Rows: []tableProject{
		{"aurora", "Aurora redesign", "Emma Collins", "Review", 92, 16, mila.TagProcessing},
		{"billing", "Billing migration", "Noah Williams", "Active", 86, 24, mila.TagSuccess},
		{"mobile", "Mobile onboarding", "Ari Singh", "Active", 78, 21, mila.TagSuccess},
		{"cinder", "Cinder analytics", "Inez Park", "Risk", 64, 18, mila.TagWarning},
		{"docs", "Docs refresh", "Marcus Johnson", "Done", 97, 12, mila.TagNeutral},
		{"gateway", "API gateway", "Olivia Chen", "Pending", 72, 28, mila.TagNeutral},
	}}
}

func (f *tableFamily) demo(preview bool) *tableDemo {
	target := &f.Form
	if preview {
		target = &f.Preview
	}
	if *target == nil {
		*target = newTableDemo()
	}
	return *target
}

func tableCopy(language, key string, args ...map[string]any) string {
	return galleryText(language, "table"+key, args...)
}

func (d *tableDemo) prepare() {
	if d.Sort != d.sorted {
		// Only the current order is retained; sorting never runs per animation frame.
		slices.SortStableFunc(d.Rows, func(a, b tableProject) int {
			n := cmp.Compare(a.Name, b.Name)
			switch d.Sort.Column {
			case "owner":
				n = cmp.Compare(a.Owner, b.Owner)
			case "score":
				n = cmp.Compare(a.Score, b.Score)
			case "due":
				n = cmp.Compare(a.Due, b.Due)
			}
			if d.Sort.Descending {
				n = -n
			}
			return n
		})
		d.sorted = d.Sort
	}
	d.List.Key = func(i int) any { return d.Rows[i].ID }
	d.List.Label = func(i int) string { return d.Rows[i].Name }
	d.List.Sort = &d.Sort
	d.List.Selection = &d.Selected
	d.List.KeepOffset = true
}

func renderTable(c *ui.Context, d *tableDemo, compact bool) {
	d.prepare()
	locale := c.Locale()
	columns := []ui.TableColumn{
		{ID: "name", Title: tableCopy(locale, "Project"), MinWidth: 220, Sortable: true},
		{ID: "owner", Title: tableCopy(locale, "Owner"), Width: 170, MinWidth: 120, Sortable: true},
		{ID: "status", Title: tableCopy(locale, "Status"), Width: 120, MinWidth: 100},
		{ID: "due", Title: tableCopy(locale, "Due"), Width: 110, MinWidth: 90, Sortable: true},
		{ID: "score", Title: tableCopy(locale, "Score"), Width: 90, MinWidth: 70, Align: ui.End, Sortable: true},
	}
	height := float32(318)
	count := len(d.Rows)
	if compact {
		height = 180
		count = min(count, 3)
	}
	ui.Column(c).FillWidth().MinWidth(0).Gap(12).Children(func() {
		ui.Text(c, tableCopy(locale, "Caption")).FontSize(mila.FontBody).FontWeight(600)
		c.Key("projects")
		mila.Table(c, &d.List, columns, count, func(i, col int) {
			row := d.Rows[i]
			ui.Row(c).MinHeight(32).MinWidth(0).AlignItems(ui.Center).Children(func() {
				switch col {
				case 0:
					ui.Text(c, row.Name).FontWeight(500).SingleLine().Ellipsis("…")
				case 1:
					ui.Text(c, row.Owner).SingleLine().Ellipsis("…")
				case 2:
					mila.Tag(c, tableCopy(locale, row.Status), mila.TagOptions{Tone: row.Tone, Borderless: true})
				case 3:
					ui.Text(c, fmt.Sprintf("11 / %02d", row.Due)).SingleLine()
				case 4:
					ui.Text(c, fmt.Sprint(row.Score)).FontWeight(600).SingleLine()
				}
			})
		}, mila.TableOptions{Label: tableCopy(locale, "Caption"), ReduceMotion: d.Reduced}).Height(height)
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Text(c, tableCopy(locale, "Selection", map[string]any{"count": d.Selected.Len()})).FontSize(mila.FontCaption).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
			ui.Box(c).Grow(1)
			c.Key("clear-selection")
			mila.StyleButton(c, ui.Button(c, tableCopy(locale, "Clear")), mila.ButtonStyle{Size: mila.Small}).Disabled(d.Selected.Len() == 0).OnClick(func() { d.Selected.Clear() })
		})
	})
}

func tableCode(d *tableDemo) string {
	return d.code.get(d.Reduced, func() string {
		return fmt.Sprintf(`// Keep rows, list, selected and sort in the owning window's model.
// Apply a stable sort to rows only when sort changes.
list.Key = func(i int) any { return rows[i].ID }
list.Label = func(i int) string { return rows[i].Name }
list.Selection, list.Sort = &selected, &sort
list.KeepOffset = true
columns := []ui.TableColumn{
    {ID: "name", Title: "Project", MinWidth: 220, Sortable: true},
    {ID: "owner", Title: "Owner", Width: 170, Sortable: true},
    {ID: "status", Title: "Status", Width: 120},
    {ID: "due", Title: "Due", Width: 110, Sortable: true},
    {ID: "score", Title: "Score", Width: 90, Align: ui.End, Sortable: true},
}
mila.Table(c, &list, columns, len(rows), func(i, col int) {
    row := rows[i]
    ui.Row(c).MinHeight(32).AlignItems(ui.Center).Children(func() {
        switch col {
        case 0: ui.Text(c, row.Name).SingleLine()
        case 1: ui.Text(c, row.Owner).SingleLine()
        case 2: mila.Tag(c, row.Status, mila.TagOptions{Tone: row.Tone, Borderless: true})
        case 3: ui.Text(c, fmt.Sprintf("11 / %%02d", row.Due))
        case 4: ui.Text(c, fmt.Sprint(row.Score)).FontWeight(600)
        }
    })
}, mila.TableOptions{Label: "Project health", ReduceMotion: %t}).Height(318)`, d.Reduced)
	})
}

func (s *State) tableSections() []documentSection {
	d := s.Tables.demo(false)
	if s.Browser.ModuleStageOnly {
		if s.Tables.Module == nil {
			s.Tables.Module = newTableDemo()
		}
		d = s.Tables.Module
	}
	return []documentSection{
		{ID: "usage", Title: tableCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{ID: "usage", Label: tableCopy(c.Locale(), "Usage"), Code: tableCode(d), Preview: func() { renderTable(c, d, false) }, Settings: func() {
				mila.Checkbox(c, &d.Reduced, mila.CheckboxOptions{Label: tableCopy(c.Locale(), "ReduceMotion")})
			}})
		}},
		{ID: "contract", Title: tableCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, tableCopy(c.Locale(), "Contract")).FontSize(mila.FontBody).LineHeight(1.7)
		}},
	}
}

func tableCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 202, ID: "table-sortable", Name: tableCopy("zh-Hans", "Name"), ShortName: tableCopy("zh-Hans", "Name"), Purpose: tableCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "表格", Category: "数据展示", Doc: "docs/table.md", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.tableSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(mila.FontSection).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.tableSections() }}
}
