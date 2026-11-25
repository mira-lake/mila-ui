package gallery

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type tableProject struct {
	ID, Name, Owner, Status string
	Score, Due              int
	Tone                    tag.Tone
}

type tableDemo struct {
	Rows         []tableProject
	source       []tableProject
	List         ui.ListState
	Selected     ui.Selection[string]
	Sort, sorted ui.SortOrder
	Reduced      bool
	Empty        bool
	code         exampleCodeCache[tableCodeKey]
	Managed      bool
	ColumnsOpen  bool
	Hidden       map[string]bool
	ColumnLayout table.ColumnLayout
}

type tableCodeKey struct{ Reduced, Empty, Managed bool }

type tableFamily struct {
	Form, Preview, Module                            *tableDemo
	ColumnsForm, ColumnsPreview, ColumnsModule       *tableDemo
	ValueBarsForm, ValueBarsPreview, ValueBarsModule *valueBarTableDemo
}

func newTableDemo() *tableDemo {
	rows := []tableProject{
		{"aurora", "Aurora redesign", "Emma Collins", "Review", 92, 16, tag.TagProcessing},
		{"billing", "Billing migration", "Noah Williams", "Active", 86, 24, tag.TagSuccess},
		{"mobile", "Mobile onboarding", "Ari Singh", "Active", 78, 21, tag.TagSuccess},
		{"cinder", "Cinder analytics", "Inez Park", "Risk", 64, 18, tag.TagWarning},
		{"docs", "Docs refresh", "Marcus Johnson", "Done", 97, 12, tag.TagNeutral},
		{"gateway", "API gateway", "Olivia Chen", "Pending", 72, 28, tag.TagNeutral},
	}
	return &tableDemo{Rows: rows, source: slices.Clone(rows)}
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
		// Derive from the supplied snapshot, including restoring its original order.
		d.Rows = slices.Clone(d.source)
		if d.Sort.Column != "" {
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
		}
		d.sorted = d.Sort
	}
	d.List.Key = func(i int) any { return d.Rows[i].ID }
	d.List.Label = func(i int) string { return d.Rows[i].Name }
	d.List.Sort = &d.Sort
	d.List.Selection = &d.Selected
	d.List.KeepOffset = true
}

func (d *tableDemo) allState(count int) ui.CheckState {
	on := 0
	for _, row := range d.Rows[:count] {
		if d.Selected.Has(row.ID) {
			on++
		}
	}
	if on == 0 {
		return ui.CheckOff
	}
	if on == count {
		return ui.CheckOn
	}
	return ui.CheckMixed
}

func (d *tableDemo) selectAll(count int, on bool) {
	for _, row := range d.Rows[:count] {
		if on {
			d.Selected.Add(row.ID)
		} else {
			d.Selected.Remove(row.ID)
		}
	}
}

func renderTable(c *ui.Context, d *tableDemo, compact bool) {
	d.prepare()
	locale := c.Locale()
	columns := []ui.TableColumn{
		{ID: "selection", Title: "", Width: 52, Fixed: true},
		{ID: "name", Title: tableCopy(locale, "Project"), MinWidth: 220, Sortable: true},
		{ID: "owner", Title: tableCopy(locale, "Owner"), Width: 170, MinWidth: 120, Sortable: true},
		{ID: "status", Title: tableCopy(locale, "Status"), Width: 120, MinWidth: 100},
		{ID: "due", Title: tableCopy(locale, "Due"), Width: 110, MinWidth: 90, Sortable: true},
		{ID: "score", Title: tableCopy(locale, "Score"), Width: 90, MinWidth: 70, Align: ui.End, Sortable: true},
	}
	catalog := columns
	if d.Managed {
		columns = d.ColumnLayout.Project(&d.List.Columns, catalog, d.Hidden)
	}
	height := float32(336)
	count := len(d.Rows)
	if compact {
		height = 180
		count = min(count, 3)
	}
	if d.Empty {
		count = 0
	}
	d.List.HeaderCell = func(_ ui.Element, col int) {
		if columns[col].ID != "selection" {
			return
		}
		all := d.allState(count)
		checkbox.CheckboxState(c, &all, checkbox.Options{Label: tableCopy(locale, "SelectAll"), HideLabel: true, Disabled: count == 0}).Height(28).
			OnClick(func() { d.selectAll(count, all == ui.CheckOn) })
	}
	defer func() { d.List.HeaderCell = nil }()
	ui.Column(c).FillWidth().MinWidth(0).Gap(12).Children(func() {
		ui.Row(c).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, tableCopy(locale, "Caption")).FontSize(theme.FontBody).FontWeight(600)
			ui.Box(c).Grow(1)
			if d.Managed {
				renderColumnMenu(c, d, catalog)
			}
			if !compact || d.Managed {
				button.StyleButton(c, ui.Button(c, tableCopy(locale, "ResetSort")), button.Style{Size: button.Small}).Disabled(d.Sort.Column == "").OnClick(func() { d.Sort = ui.SortOrder{} })
			}
		})
		if d.Managed && d.Sort.Column != "" {
			label := d.Sort.Column
			for _, col := range catalog {
				if col.ID == d.Sort.Column {
					label = col.Title
				}
			}
			direction := "Ascending"
			if d.Sort.Descending {
				direction = "Descending"
			}
			if d.Hidden[d.Sort.Column] {
				label += tableCopy(locale, "Hidden")
			}
			ui.Text(c, tableCopy(locale, "SortedBy", map[string]any{"column": label, "direction": tableCopy(locale, direction)})).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
		}
		c.Key("projects")
		table.Table(c, &d.List, columns, count, func(i, col int) {
			row := d.Rows[i]
			if columns[col].ID == "selection" {
				value := ui.CheckOff
				if d.Selected.Has(row.ID) {
					value = ui.CheckOn
				}
				checkbox.CheckboxState(c, &value, checkbox.Options{Label: tableCopy(locale, "SelectRow", map[string]any{"name": row.Name}), HideLabel: true}).OnClick(func() {
					if value == ui.CheckOn {
						d.Selected.Add(row.ID)
					} else {
						d.Selected.Remove(row.ID)
					}
				})
				return
			}
			ui.Row(c).MinHeight(32).MinWidth(0).AlignItems(ui.Center).Children(func() {
				switch columns[col].ID {
				case "name":
					ui.Text(c, row.Name).FontWeight(500).SingleLine().Ellipsis("…")
				case "owner":
					ui.Text(c, row.Owner).SingleLine().Ellipsis("…")
				case "status":
					tag.Tag(c, tableCopy(locale, row.Status), tag.Options{Tone: row.Tone, Borderless: true})
				case "due":
					ui.Text(c, fmt.Sprintf("11 / %02d", row.Due)).FontFeatures("tnum").SingleLine()
				case "score":
					ui.Text(c, fmt.Sprint(row.Score)).FontFeatures("tnum").FontWeight(600).SingleLine()
				}
			})
		}, table.Options{Label: tableCopy(locale, "Caption"), ReduceMotion: d.Reduced, SubtleSelection: true}).Height(height)
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Text(c, tableCopy(locale, "Selection", map[string]any{"count": d.Selected.Len()})).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
			ui.Box(c).Grow(1)
			c.Key("clear-selection")
			button.StyleButton(c, ui.Button(c, tableCopy(locale, "Clear")), button.Style{Size: button.Small}).Disabled(d.Selected.Len() == 0).OnClick(func() { d.Selected.Clear() })
		})
	})
}

func tableCode(d *tableDemo) string {
	return d.code.get(tableCodeKey{d.Reduced, d.Empty, d.Managed}, func() string {
		empty := ""
		if d.Empty {
			empty = "\nrows = nil // An empty supplied snapshot."
		}
		columnSettings := ""
		if d.Managed {
			columnSettings = columnSettingsUsage
		}
		return fmt.Sprintf(`// Retain the source snapshot, rows, list, selection and sort per window.
// When sort or source changes, derive rows from sourceRows once:
// rows = slices.Clone(sourceRows); if sort.Column != "" { applyStableSort(rows, sort) }
// Empty sort preserves the supplied order.%s
list.Key = func(i int) any { return rows[i].ID }
list.Label = func(i int) string { return rows[i].Name }
list.Selection, list.Sort = &selected, &sort
list.KeepOffset = true
columns := []ui.TableColumn{
    {ID: "selection", Width: 52, Fixed: true},
    {ID: "name", Title: "Project", MinWidth: 220, Sortable: true},
    {ID: "owner", Title: "Owner", Width: 170, Sortable: true},
    {ID: "status", Title: "Status", Width: 120},
    {ID: "due", Title: "Due", Width: 110, Sortable: true},
    {ID: "score", Title: "Score", Width: 90, Align: ui.End, Sortable: true},
}%s
// Build the header checkbox during this Table call; clear the callback after it.
list.HeaderCell = func(_ ui.Element, col int) {
    if columns[col].ID != "selection" { return }
    checked := 0
    for _, row := range rows { if selected.Has(row.ID) { checked++ } }
    all := ui.CheckOff
    if checked > 0 { all = ui.CheckMixed }
    if len(rows) > 0 && checked == len(rows) { all = ui.CheckOn }
    checkbox.CheckboxState(c, &all, checkbox.Options{
        Label: "Select all projects", HideLabel: true, Disabled: len(rows) == 0,
    }).Height(28).OnClick(func() {
        for _, row := range rows {
            if all == ui.CheckOn { selected.Add(row.ID) } else { selected.Remove(row.ID) }
        }
    })
}
table.Table(c, &list, columns, len(rows), func(i, col int) {
    row := rows[i]
    if columns[col].ID == "selection" {
        checked := ui.CheckOff
        if selected.Has(row.ID) { checked = ui.CheckOn }
        checkbox.CheckboxState(c, &checked, checkbox.Options{
            Label: "Select " + row.Name, HideLabel: true,
        }).OnClick(func() {
            if checked == ui.CheckOn { selected.Add(row.ID) } else { selected.Remove(row.ID) }
        })
        return
    }
    renderProjectCellByID(row, columns[col].ID) // Switch on name/owner/status/due/score.
}, table.Options{
    Label: "Project health", ReduceMotion: %t, SubtleSelection: true,
}).Height(336)
list.HeaderCell = nil
// Restore supplied order without changing selected IDs:
// sort = ui.SortOrder{}; rows = slices.Clone(sourceRows).`, empty, columnSettings, d.Reduced)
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
	return s.tableSectionsFor(d)
}

func (s *State) tableSectionsFor(d *tableDemo) []documentSection {
	usage, contract := "Usage", "Contract"
	if d.Managed {
		usage, contract = "ColumnsUsage", "ColumnsContract"
	}
	return []documentSection{
		{ID: "usage", Title: tableCopy(s.locale, usage), Body: func(c *ui.Context, width float32) {
			s.documentExample(c, documentExampleOptions{ID: "usage", Label: tableCopy(c.Locale(), usage), Code: tableCode(d), Preview: func() { renderTable(c, d, false) }, Settings: func() {
				ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
					checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: tableCopy(c.Locale(), "ReduceMotion")})
					checkbox.Checkbox(c, &d.Empty, checkbox.Options{Label: tableCopy(c.Locale(), "Empty")}).OnClick(func() { d.Selected.Clear() })
				})
			}})
		}},
		{ID: "contract", Title: tableCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, tableCopy(c.Locale(), contract)).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func tableCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 388, ID: "table-sortable", Name: tableCopy("zh-Hans", "Name"), ShortName: tableCopy("zh-Hans", "Name"), Purpose: tableCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "表格", Category: "数据展示", Topic: "table", sourceFile: "table.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.tableSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.tableSections() }}
}
