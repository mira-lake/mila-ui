package gallery

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/treetable"
)

var treeTableIDs = []string{"tree-table-basic", "tree-table-selection", "tree-table-lazy"}

func treeTableIndex(id string) int { return slices.Index(treeTableIDs, id) }
func treeTableCopy(locale, key string, args ...map[string]any) string {
	return galleryText(locale, "treeTable"+key, args...)
}

type treeResource struct {
	ID, Name, Owner    string
	Resources, Monthly int
}
type treeTableCodeKey struct {
	Index   int
	Reduced bool
	Empty   bool
}
type treeTableDemo struct {
	Model                          *treetable.State
	Records                        map[string]treeResource
	Reduced, FailFirst, FailedOnce bool
	Empty                          bool
	Pending                        treetable.TreeTableRequest
	Due                            time.Time
	SelectedMonthly                int
	code                           exampleCodeCache[treeTableCodeKey]
}
type treeTableFamily struct{ Forms, Previews, Modules [3]*treeTableDemo }

func resourceRecords() map[string]treeResource {
	rows := []treeResource{
		{"platform", "Platform", "Nathan", 48, 4450}, {"api", "API gateway", "Daniel", 16, 2150},
		{"prod", "api-prod", "Daniel", 12, 1840}, {"staging", "api-staging", "Daniel", 4, 310},
		{"auth", "Auth service", "Olivia", 8, 1180}, {"runners", "Build runners", "Marcus", 24, 1120},
		{"data", "Data", "Chloe", 21, 4150}, {"warehouse", "Warehouse", "Chloe", 11, 2700}, {"pipelines", "Pipelines", "Emma", 10, 1450},
		{"growth", "Growth", "Ava", 7, 600}, {"analytics", "Analytics", "Ava", 4, 350}, {"experiments", "Experiments", "Inez", 3, 250},
		{"legacy", "Legacy services", "Nathan", 4, 635}, {"legacy-api", "Legacy API", "Nathan", 2, 410}, {"legacy-jobs", "Legacy jobs", "Marcus", 2, 225},
	}
	out := make(map[string]treeResource, len(rows))
	for _, row := range rows {
		out[row.ID] = row
	}
	return out
}
func resourceTree(lazy bool) []treetable.TreeTableRow {
	recs := resourceRecords()
	row := func(id string, kids ...treetable.TreeTableRow) treetable.TreeTableRow {
		return treetable.TreeTableRow{ID: id, Label: recs[id].Name, Children: kids}
	}
	legacy := row("legacy", row("legacy-api"), row("legacy-jobs"))
	if lazy {
		legacy.Children = nil
		legacy.HasChildren = true
	}
	return []treetable.TreeTableRow{
		row("platform", row("api", row("prod"), row("staging")), row("auth"), row("runners")),
		row("data", row("warehouse"), row("pipelines")), row("growth", row("analytics"), row("experiments")), legacy,
	}
}
func newTreeTableDemo(index int) *treeTableDemo {
	model, err := treetable.NewTreeTableState(resourceTree(index == 2))
	if err != nil {
		panic(err)
	}
	model.SetExpanded("platform", true)
	model.SetExpanded("api", true)
	d := &treeTableDemo{Model: model, Records: resourceRecords(), FailFirst: true}
	if index == 1 {
		model.SetChecked("prod", true)
		d.summarize()
	}
	return d
}
func (f *treeTableFamily) demo(index int, preview, module bool) *treeTableDemo {
	target := &f.Forms[index]
	if preview {
		target = &f.Previews[index]
	}
	if module {
		target = &f.Modules[index]
	}
	if *target == nil {
		*target = newTreeTableDemo(index)
	}
	return *target
}
func (f *treeTableFamily) close() {
	for _, group := range [][3]*treeTableDemo{f.Forms, f.Previews, f.Modules} {
		for _, d := range group {
			if d != nil {
				d.Model.Close()
				d.Pending = treetable.TreeTableRequest{}
			}
		}
	}
}
func (d *treeTableDemo) summarize() {
	d.SelectedMonthly = 0
	for _, id := range d.Model.CheckedLeafIDs() {
		d.SelectedMonthly += d.Records[id].Monthly
	}
}

func (d *treeTableDemo) setEmpty(index int) {
	d.Pending, d.Due = treetable.TreeTableRequest{}, time.Time{}
	d.FailedOnce = false
	rows := resourceTree(index == 2)
	if d.Empty {
		rows = nil
	}
	if err := d.Model.ReplaceRows(rows); err != nil {
		panic(err)
	}
	if !d.Empty {
		d.Model.SetExpanded("platform", true)
		d.Model.SetExpanded("api", true)
	}
	d.summarize()
}

// A bounded in-memory fixture uses the owning UI clock. No network or worker
// is launched by rendering; the actual request originates in a native action.
func (d *treeTableDemo) advance(c *ui.Context) {
	if d.Pending.Token == 0 {
		return
	}
	if d.Due.IsZero() {
		d.Due = c.Now().Add(650 * time.Millisecond)
	}
	if c.Now().Before(d.Due) {
		c.After(d.Due.Sub(c.Now()))
		return
	}
	req := d.Pending
	d.Pending = treetable.TreeTableRequest{}
	d.Due = time.Time{}
	if d.FailFirst && !d.FailedOnce {
		d.FailedOnce = true
		_ = d.Model.ReceiveChildren(req, nil, errors.New(treeTableCopy(c.Locale(), "MockFailure")))
	} else {
		rows := []treetable.TreeTableRow{{ID: "legacy-api", Label: d.Records["legacy-api"].Name}, {ID: "legacy-jobs", Label: d.Records["legacy-jobs"].Name}}
		_ = d.Model.ReceiveChildren(req, rows, nil)
	}
	d.summarize()
}
func (d *treeTableDemo) compare(column, a, b string) int {
	left, right := d.Records[a], d.Records[b]
	switch column {
	case "owner":
		return cmp.Compare(left.Owner, right.Owner)
	case "resources":
		return cmp.Compare(left.Resources, right.Resources)
	case "monthly":
		return cmp.Compare(left.Monthly, right.Monthly)
	}
	return cmp.Compare(left.Name, right.Name)
}
func renderTreeTable(c *ui.Context, index int, d *treeTableDemo, compact bool) {
	d.advance(c)
	locale := c.Locale()
	ui.Column(c).FillWidth().MinWidth(0).Gap(12).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, treeTableCopy(locale, "Caption")).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600)
			ui.Box(c).Grow(1)
			if !compact {
				c.Key("reset-sort")
				button.StyleButton(c, ui.Button(c, treeTableCopy(locale, "ResetSort")), button.Style{Size: button.Small}).Disabled(d.Model.Sort.Column == "").OnClick(func() { d.Model.Sort = ui.SortOrder{} })
				c.Key("expand-loaded")
				button.StyleButton(c, ui.Button(c, treeTableCopy(locale, "ExpandLoaded")), button.Style{Size: button.Small}).OnClick(d.Model.ExpandLoaded)
				c.Key("collapse-all")
				button.StyleButton(c, ui.Button(c, treeTableCopy(locale, "CollapseAll")), button.Style{Size: button.Small}).OnClick(d.Model.CollapseAll)
			}
		})
		columns := []ui.TableColumn{
			{ID: "name", Title: treeTableCopy(locale, "Name"), MinWidth: 300, Sortable: true},
			{ID: "owner", Title: treeTableCopy(locale, "Owner"), Width: 140, MinWidth: 110, Sortable: true},
			{ID: "resources", Title: treeTableCopy(locale, "Resources"), Width: 110, MinWidth: 90, Align: ui.End, Sortable: true},
			{ID: "monthly", Title: treeTableCopy(locale, "Monthly"), Width: 130, MinWidth: 110, Align: ui.End, Sortable: true},
		}
		height := float32(480)
		if compact {
			height = 220
		}
		options := treetable.Options{Label: treeTableCopy(locale, "Caption"), Selectable: index > 0, ReduceMotion: d.Reduced, Compare: d.compare, OnSelectionChange: d.summarize}
		if index == 2 {
			options.OnLoad = func(req treetable.TreeTableRequest) { d.Pending = req; d.Due = time.Time{} }
		}
		c.Key("resource-tree")
		treetable.TreeTable(c, d.Model, columns, func(id string, col int) {
			row := d.Records[id]
			switch col {
			case 0:
				icon := icons.File()
				weight := 400
				if d.Model.HasChildren(id) {
					icon = icons.Folder()
					weight = 500
				}
				glyph := ui.Icon(c, icon).Size(16, 16).Shrink(0).AccessHidden(true)
				if d.Model.CurrentID() != id {
					glyph.TextColor(c.Theme().TextMuted)
				}
				ui.Text(c, row.Name).FontWeight(weight).MinWidth(0).SingleLine().Ellipsis("…")
			case 1:
				label := ui.Text(c, row.Owner).SingleLine().Ellipsis("…")
				if d.Model.CurrentID() != id {
					label.TextColor(theme.TokensOf(c).Text.Secondary)
				}
			case 2:
				ui.Text(c, fmt.Sprint(row.Resources)).FontFeatures("tnum").SingleLine()
			case 3:
				ui.Text(c, fmt.Sprintf("$%s", formatTreeMoney(row.Monthly))).FontFeatures("tnum").FontWeight(500).SingleLine()
			}
		}, options).Height(height)
		if index > 0 {
			all := d.Model.AllCheckState()
			ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
				c.Key("all")
				checkbox.CheckboxState(c, &all, checkbox.Options{Label: treeTableCopy(locale, "SelectAll"), Disabled: !d.Model.HasSelectableRows()}).OnClick(func() { d.Model.SetAllChecked(all == ui.CheckOn); d.summarize() })
				ui.Text(c, treeTableCopy(locale, "SelectedSummary", map[string]any{"count": d.Model.CheckedLeafCount(), "monthly": formatTreeMoney(d.SelectedMonthly)})).FontFeatures("tnum").FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus)
				if d.Model.PendingBranchCount() > 0 {
					ui.Text(c, treeTableCopy(locale, "PendingSelection")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
				}
			})
		}
	})
}
func formatTreeMoney(amount int) string {
	text := fmt.Sprint(amount)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "," + text[i:]
	}
	return text
}
func treeTableCode(index int, d *treeTableDemo) string {
	return d.code.get(treeTableCodeKey{index, d.Reduced, d.Empty}, func() string {
		selection := ""
		if index > 0 {
			selection = "\n    Selectable: true, // CheckState / SetChecked / SetAllChecked use original IDs"
		}
		lazy := ""
		if index == 2 {
			lazy = "\n    OnLoad: host.LoadChildren, // receives TreeTableRequest; publish reply on Window.Update"
		}
		empty := ""
		if d.Empty {
			empty = "\nrows := []treetable.TreeTableRow{} // Empty authoritative snapshot."
		}
		return fmt.Sprintf(`// Initialize once per original window; rows describe hierarchy and accessible labels.%s
model, err := treetable.NewTreeTableState(rows)
if err != nil { return err }
model.SetExpanded("platform", true)
model.SetExpanded("api", true)
// Inside the view; records owns business values by original ID.
columns := []ui.TableColumn{
    {ID: "name", Title: "Name", MinWidth: 300, Sortable: true},
    {ID: "owner", Title: "Owner", Width: 140, Sortable: true},
    {ID: "resources", Title: "Resources", Width: 110, Align: ui.End, Sortable: true},
    {ID: "monthly", Title: "Monthly", Width: 130, Align: ui.End, Sortable: true},
}
treetable.TreeTable(c, model, columns, renderResourceCell, treetable.Options{
    Label: "Resources", ReduceMotion: %t,%s%s
    Compare: compareResourceValues, // column ID, left row ID, right row ID; ascending
}).Height(480)
// When data used by Compare changes: model.ReplaceRows(currentKnownHierarchy).
// Child reply on the original window: model.ReceiveChildren(request, childRows, loadError).
// Use CheckedLeafIDs for totals; PendingBranchIDs disclose unknown descendants.
// Restore supplied sibling order: model.Sort = ui.SortOrder{}.
// Close the original model on permanent disposal: model.Close().`, empty, d.Reduced, selection, lazy)
	})
}
func (s *State) treeTableSections(index int) []documentSection {
	d := s.TreeTables.demo(index, false, s.Browser.ModuleStageOnly)
	return []documentSection{
		{ID: "usage", Title: treeTableCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
			s.documentExample(c, documentExampleOptions{
				ID: "usage", Label: treeTableCopy(c.Locale(), "Usage"), Code: treeTableCode(index, d), Preview: func() { renderTreeTable(c, index, d, false) }, Settings: func() {
					ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
						checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: treeTableCopy(c.Locale(), "ReduceMotion")})
						checkbox.Checkbox(c, &d.Empty, checkbox.Options{Label: treeTableCopy(c.Locale(), "Empty")}).OnClick(func() { d.setEmpty(index) })
						if index == 2 {
							checkbox.Checkbox(c, &d.FailFirst, checkbox.Options{Label: treeTableCopy(c.Locale(), "FailFirst")})
						}
					})
				},
			})
		}},
		{ID: "contract", Title: treeTableCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, treeTableCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}
func treeTableCatalogEntry(index int) CatalogEntry {
	names := []string{"Basic", "Selection", "Lazy"}
	return CatalogEntry{Index: 389 + index, ID: treeTableIDs[index], Name: treeTableCopy("zh-Hans", names[index]+"Name"), ShortName: treeTableCopy("zh-Hans", names[index]+"Name"), Purpose: treeTableCopy("zh-Hans", names[index]+"Purpose"), NavigationGroup: "基础控件", NavigationModule: "表格", Category: "数据展示", Topic: "tree-table", sourceFile: "tree_table.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.treeTableSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.treeTableSections(index) },
	}
}
