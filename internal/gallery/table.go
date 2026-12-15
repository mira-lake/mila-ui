package gallery

import (
	"cmp"
	"fmt"
	"sort"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	Rows           []tableProject
	source         []tableProject
	Selected       *ui.Set[string]
	Sort           *ui.Signal[ui.SortOrder]
	sorted         ui.SortOrder
	Reduced, Empty *ui.Signal[bool]
	Layout         *ui.Signal[ui.TableLayout]
	Scroll         *ui.ScrollState
	code           exampleCodeCache
	Managed        bool
	ColumnsOpen    *ui.Signal[bool]
	Hidden         *ui.Set[string]
	ColumnLayout   table.ColumnLayout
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
	return &tableDemo{Scroll: ui.NewScrollState(), Rows: rows, source: cloneTableProjects(rows),
		Sort: ui.NewSignal(ui.SortOrder{}), Selected: ui.NewSet[string](),
		Layout: ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal),
		Hidden: ui.NewSet[string](), ColumnsOpen: ui.NewSignal(false),
		Reduced: ui.NewSignal(false), Empty: ui.NewSignal(false)}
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

func cloneTableProjects(rows []tableProject) []tableProject {
	if rows == nil {
		return nil
	}
	out := make([]tableProject, len(rows))
	copy(out, rows)
	return out
}

func (d *tableDemo) prepare() {
	order := d.Sort.Get()
	if order != d.sorted {
		// Derive from the supplied snapshot, including restoring its original order.
		d.Rows = cloneTableProjects(d.source)
		if order.Column != "" {
			sort.SliceStable(d.Rows, func(i, j int) bool {
				a, b := d.Rows[i], d.Rows[j]
				n := cmp.Compare(a.Name, b.Name)
				switch order.Column {
				case "owner":
					n = cmp.Compare(a.Owner, b.Owner)
				case "score":
					n = cmp.Compare(a.Score, b.Score)
				case "due":
					n = cmp.Compare(a.Due, b.Due)
				}
				if order.Descending {
					n = -n
				}
				return n < 0
			})
		}
		d.sorted = order
	}
}

func (d *tableDemo) allState(count int) ui.CheckState {
	// The full table owns every selectable ID. The compact card can also
	// retain selections outside the visible prefix after a sort.
	on := d.Selected.Len()
	if count < len(d.Rows) {
		on = 0
		for _, row := range d.Rows[:count] {
			if d.Selected.Has(row.ID) {
				on++
			}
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
		d.Selected.Set(row.ID, on)
	}
}

func renderTable(d *tableDemo, compact bool) {
	c := ui.Current()
	tok := theme.TokensOf()
	locale := c.Locale()
	columns := [...]ui.TableColumn{
		{ID: "selection", Title: "", Width: 48, Fixed: true},
		{ID: "name", Title: tableCopy(locale, "Project"), MinWidth: 168, Sortable: true},
		{ID: "owner", Title: tableCopy(locale, "Owner"), Width: 140, MinWidth: 112, Sortable: true},
		{ID: "status", Title: tableCopy(locale, "Status"), Width: 96, MinWidth: 84},
		{ID: "due", Title: tableCopy(locale, "Due"), Width: 88, MinWidth: 76, Sortable: true},
		{ID: "score", Title: tableCopy(locale, "Score"), Width: 76, MinWidth: 64, Align: style.End, Sortable: true},
	}
	catalog := columns[:]
	height := float32(336)
	if compact {
		height = 180
	}
	type tableRowSnap struct {
		ids  []string
		byID map[string]tableProject
	}
	snap := ui.NewMemoFunc(func() *tableRowSnap {
		d.prepare()
		var list []tableProject
		if !d.Empty.Get() {
			list = d.Rows
			if compact {
				list = list[:min(3, len(list))]
			}
		}
		out := &tableRowSnap{
			ids:  make([]string, len(list)),
			byID: make(map[string]tableProject, len(list)),
		}
		for i, r := range list {
			out.ids[i] = r.ID
			out.byID[r.ID] = r
		}
		return out
	}, nil)
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Text(tableCopy(locale, "Caption")).Style(paintutil.BodySize(tok), style.FontWeight(600))
			ui.Box().Style(style.Grow(1))
			if d.Managed {
				renderColumnMenu(d, catalog)
			}

			if !compact || d.Managed {
				button.StyleButton(ui.Button(tableCopy(locale, "ResetSort")), button.Style{Size: button.Small}).Disabled(func() bool { return d.Sort.Get().Column == "" }).OnClick(func() { d.Sort.Set(ui.SortOrder{}) })
			}
		})

		if d.Managed {
			ui.Show(func() bool { return d.Sort.Get().Column != "" }, func() {
				ui.Text(func() string {
					order := d.Sort.Get()
					label := order.Column
					for _, col := range catalog {
						if col.ID == order.Column {
							label = col.Title
						}
					}
					direction := "Ascending"
					if order.Descending {
						direction = "Descending"
					}
					if d.Hidden.Has(order.Column) {
						label += tableCopy(locale, "Hidden")
					}

					return tableCopy(locale, "SortedBy", map[string]any{"column": label, "direction": tableCopy(locale, direction)})
				}).Style(paintutil.CaptionSize(tok), style.TextColor(style.Palette.TextMuted)).Role(ui.RoleStatus)
			})
		}
		build := func(columns []ui.TableColumn) {
			headerCell := func(_ ui.Element, col int) {
				if columns[col].ID != "selection" {
					return
				}
				all := ui.NewMemo(func() int { return int(d.allState(len(snap.Get().ids))) })
				allSig := ui.NewSignal(ui.CheckState(ui.Untrack(all.Get))).OwnedWrite()
				readers.WatchInt(all.Get, func(v, _ int) { allSig.Set(ui.CheckState(v)) })
				checkbox.CheckboxState(allSig, checkbox.Options{Label: prop.Str(tableCopy(locale, "SelectAll")), HideLabel: true}).
					Disabled(func() bool { return len(snap.Get().ids) == 0 }).Style(style.Height(28)).
					OnClick(func() { d.selectAll(len(snap.Peek().ids), ui.CheckState(all.Peek()) != ui.CheckOn) })
			}
			galleryWithReduced(d.Reduced, func() {
				tbl := table.Table(func() []string { return snap.Get().ids }, stringKey, columns, func(id string, col int) {
					row := snap.Peek().byID[id]
					if columns[col].ID == "selection" {
						selected := ui.NewMemo(func() bool { return d.Selected.Has(id) })
						initState := ui.CheckOff
						if ui.Untrack(selected.Get) {
							initState = ui.CheckOn
						}
						rowSig := ui.NewSignal(initState).OwnedWrite()
						readers.WatchBool(selected.Get, func(on, _ bool) {
							if on {
								rowSig.Set(ui.CheckOn)
							} else {
								rowSig.Set(ui.CheckOff)
							}
						})
						checkbox.CheckboxState(rowSig, checkbox.Options{Label: prop.Str(tableCopy(locale, "SelectRow", map[string]any{"name": row.Name})), HideLabel: true}).OnClick(func() { d.Selected.Toggle(id) })
						return
					}
					ui.Row().Style(style.MinHeight(32), style.MinWidth(0), style.Align(style.Center)).Children(func() {
						switch columns[col].ID {
						case "name":
							ui.Text(row.Name).Style(style.FontWeight(500), style.SingleLine(true), style.Ellipsis("…"))
						case "owner":
							ui.Text(row.Owner).Style(style.SingleLine(true), style.Ellipsis("…"))
						case "status":
							tag.Tag(tableCopy(locale, row.Status), tag.Options{Tone: func() tag.Tone { return row.Tone }, Borderless: true})
						case "due":
							ui.Textf("11 / %02d", row.Due).Style(style.FontFeatures("tnum"), style.SingleLine(true))
						case "score":
							ui.Text(fmt.Sprint(row.Score)).Style(style.FontFeatures("tnum"), style.FontWeight(600), style.SingleLine(true))
						}
					})
				}, table.Options{HeaderCell: headerCell, Label: prop.Str(tableCopy(locale, "Caption")), Sort: d.Sort, Layout: d.Layout, SubtleSelection: prop.True}).RowLabel(func(id string) string { return snap.Peek().byID[id].Name }).KeepOffset(true).SelectMany(d.Selected).Style(style.Height(height))
				tbl.Rows.TrackScroll(d.Scroll)
			}, style.Width(style.Fill))
		}
		if d.Managed {
			readers.WatchFunc(d.Layout.Get, func(layout, _ ui.TableLayout) {
				d.ColumnLayout.Project(&layout, catalog, nil)
				d.Layout.Set(layout)
			}, ui.TableLayout.Equal)
			ui.DynamicOn(func() uint64 {
				var mask uint64
				for i, col := range catalog {
					if d.Hidden.Has(col.ID) {
						mask |= 1 << uint(i)
					}
				}
				return mask
			}, func(mask uint64) {
				hidden := make(map[string]bool)
				for i, col := range catalog {
					if mask&(1<<uint(i)) != 0 {
						hidden[col.ID] = true
					}
				}
				layout := d.Layout.Peek()
				build(d.ColumnLayout.Project(&layout, catalog, hidden))
			})
		} else {
			build(catalog)
		}
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
			ui.Text(func() string { return tableCopy(locale, "Selection", map[string]any{"count": d.Selected.Len()}) }).Style(paintutil.CaptionSize(tok), style.TextColor(style.Palette.TextMuted)).Role(ui.RoleStatus)
			ui.Box().Style(style.Grow(1))

			button.StyleButton(ui.Button(tableCopy(locale, "Clear")), button.Style{Size: button.Small}).Disabled(func() bool { return d.Selected.Len() == 0 }).OnClick(func() { d.Selected.Clear() })
		})
	})
}

func tableCode(d *tableDemo) string {
	cacheKey := tableCodeKey{d.Reduced.Get(), d.Empty.Get(), d.Managed}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	empty := ""
	if d.Empty.Get() {
		empty = "\n    rows = nil // An empty supplied snapshot."
	}
	columnSettings := "build(columns[:])"
	if d.Managed {
		columnSettings = columnSettingsUsage
	}
	tableCall := `    table.Table(items.Get, func(row Project) string { return row.ID }, columns, func(row Project, col int) {
        if columns[col].ID == "selection" {
            checked := ui.NewMemo(func() ui.CheckState {
                if selected.Has(row.ID) { return ui.CheckOn }
                return ui.CheckOff
            })
            rowState := ui.NewSignal(ui.Untrack(checked.Get)).OwnedWrite()
            ui.Watch(checked.Get, func(v, _ ui.CheckState) { rowState.Set(v) })
            checkbox.CheckboxState(rowState, checkbox.Options{
                Label: prop.Str("Select " + row.Name), HideLabel: true,
            }).OnClick(func() { selected.Toggle(row.ID) })
            return
        }
        renderProjectCellByID(row, columns[col].ID) // Switch on name/owner/status/due/score.
    }, table.Options{
        HeaderCell: headerCell, Sort: sort, Layout: layout,
        Label: prop.Str("Project health"), SubtleSelection: prop.True,
    }).RowLabel(func(row Project) string { return row.Name }).SelectMany(selected).KeepOffset(true).Style(style.Height(336))`
	if d.Reduced.Get() {
		tableCall = "    theme.WithReducedMotion(ui.NewSignal(true), func() {\n" + tableCall + "\n    })"
	}
	return d.code.store(cacheKey, fmt.Sprintf(`// Supply sourceRows and compareProjects for the sortable fields.
selected := ui.NewSet[string]()
sort := ui.NewSignal(ui.SortOrder{})
layout := ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal)
items := ui.NewMemoFunc(func() []Project {
    order := sort.Get()
    rows := slices.Clone(sourceRows)
    if order.Column != "" {
        slices.SortStableFunc(rows, func(a, b Project) int {
            return compareProjects(a, b, order)
        })
    }%s
    return rows
}, nil)
columns := [...]ui.TableColumn{
    {ID: "selection", Width: 48, Fixed: true},
    {ID: "name", Title: "Project", MinWidth: 168, Sortable: true},
    {ID: "owner", Title: "Owner", Width: 140, Sortable: true},
    {ID: "status", Title: "Status", Width: 96},
    {ID: "due", Title: "Due", Width: 88, Sortable: true},
    {ID: "score", Title: "Score", Width: 76, Align: style.End, Sortable: true},
}
build := func(columns []ui.TableColumn) {
    headerCell := func(_ ui.Element, col int) {
        if columns[col].ID != "selection" { return }
        all := ui.NewMemo(func() ui.CheckState {
            rows := items.Get()
            checked := 0
            for _, row := range rows { if selected.Has(row.ID) { checked++ } }
            if checked == 0 { return ui.CheckOff }
            if checked == len(rows) { return ui.CheckOn }
            return ui.CheckMixed
        })
        allState := ui.NewSignal(ui.Untrack(all.Get)).OwnedWrite()
        ui.Watch(all.Get, func(v, _ ui.CheckState) { allState.Set(v) })
        checkbox.CheckboxState(allState, checkbox.Options{
            Label: prop.Str("Select all projects"), HideLabel: true,
        }).Disabled(func() bool { return len(items.Get()) == 0 }).Style(style.Height(28)).OnClick(func() {
            on := all.Peek() != ui.CheckOn
            for _, row := range items.Peek() { selected.Set(row.ID, on) }
        })
    }
%s
}
%s
// To restore the supplied order, call sort.Set(ui.SortOrder{}).`, empty, tableCall, columnSettings))

}

func (s *State) tableSections() documentDetail {
	if s.Browser.ModuleStageOnly {
		if s.Tables.Module == nil {
			s.Tables.Module = newTableDemo()
		}
		return s.tableSectionsFor(s.Tables.Module)
	}
	return s.tableSectionsFor(s.Tables.demo(false))
}

func (s *State) tableSectionsFor(d *tableDemo) documentDetail {
	usage := "Usage"
	if d.Managed {
		usage = "ColumnsUsage"
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:      "usage",
			Title:   tableCopy(s.locale, usage),
			Preview: func(_ float32) { renderTable(d, false) },
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: func() string { return tableCopy(c.Locale(), "ReduceMotion") }})
					checkbox.Checkbox(d.Empty, checkbox.Options{Label: func() string { return tableCopy(c.Locale(), "Empty") }}).OnChange(func() { d.Selected.Clear() })
				})
			},
		}},
		BuildCode: func() string { return tableCode(d) },
	}
}

func tableCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 388, ID: "table-sortable", Name: tableCopy("zh-Hans", "Name"), ShortName: tableCopy("zh-Hans", "Name"), Purpose: tableCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "表格", Category: "数据展示", Topic: "table", Guide: "table", sourceFile: "table.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.tableSections() }}
}
