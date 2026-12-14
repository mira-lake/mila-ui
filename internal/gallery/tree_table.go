package gallery

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	Index       int
	Reduced     bool
	Empty       bool
	ChevronOnly bool
}
type treeTableDemo struct {
	Model                                  *treetable.State
	Records                                map[string]treeResource
	Reduced, FailFirst, Empty, ChevronOnly *ui.Signal[bool]
	FailedOnce                             bool
	Pending                                treetable.TreeTableRequest
	Due                                    *ui.Signal[time.Time]
	code                                   exampleCodeCache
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
	d := &treeTableDemo{Model: model, Records: resourceRecords(), FailFirst: ui.NewSignal(true), Reduced: ui.NewSignal(false), Empty: ui.NewSignal(false), ChevronOnly: ui.NewSignal(false), Due: ui.NewSignal(time.Time{})}
	if index == 1 {
		model.SetChecked("prod", true)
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
				d.Due.Set(time.Time{})
				d.Model.Close()
				d.Pending = treetable.TreeTableRequest{}
			}
		}
	}
}

func (d *treeTableDemo) selectedMonthly() int {
	total := 0
	for _, id := range d.Model.CheckedLeafIDs() {
		total += d.Records[id].Monthly
	}
	return total
}

func (d *treeTableDemo) setEmpty(index int) {
	d.Pending = treetable.TreeTableRequest{}
	d.Due.Set(time.Time{})
	d.FailedOnce = false
	rows := resourceTree(index == 2)
	if d.Empty.Get() {
		rows = nil
	}
	if err := d.Model.ReplaceRows(rows); err != nil {
		panic(err)
	}
	if !d.Empty.Get() {
		d.Model.SetExpanded("platform", true)
		d.Model.SetExpanded("api", true)
	}
}

// A bounded in-memory fixture uses the owning UI clock. No network or worker
// is launched by rendering; the actual request originates in a native action.
func (d *treeTableDemo) advance() {
	c := ui.Current()
	if d.Pending.Token == 0 {
		return
	}
	req := d.Pending
	d.Pending = treetable.TreeTableRequest{}
	d.Due.Set(time.Time{})
	if d.FailFirst.Peek() && !d.FailedOnce {
		d.FailedOnce = true
		_ = d.Model.ReceiveChildren(req, nil, errors.New(treeTableCopy(c.Locale(), "MockFailure")))
	} else {
		rows := []treetable.TreeTableRow{{ID: "legacy-api", Label: d.Records["legacy-api"].Name}, {ID: "legacy-jobs", Label: d.Records["legacy-jobs"].Name}}
		_ = d.Model.ReceiveChildren(req, rows, nil)
	}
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

func renderTreeTable(index int, d *treeTableDemo, compact bool) {
	c := ui.Current()
	tok := theme.TokensOf()
	locale := c.Locale()
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Text(treeTableCopy(locale, "Caption")).Style(paintutil.BodySize(tok), style.FontWeight(600))
			ui.Box().Style(style.Grow(1))
			if !compact {
				button.StyleButton(ui.Button(treeTableCopy(locale, "ResetSort")), button.Style{Size: button.Small}).Disabled(func() bool { return d.Model.Sort().Column == "" }).OnClick(func() { d.Model.SetSort(ui.SortOrder{}) })

				button.StyleButton(ui.Button(treeTableCopy(locale, "ExpandLoaded")), button.Style{Size: button.Small}).OnClick(d.Model.ExpandLoaded)

				button.StyleButton(ui.Button(treeTableCopy(locale, "CollapseAll")), button.Style{Size: button.Small}).OnClick(d.Model.CollapseAll)
			}
		})
		columns := []ui.TableColumn{
			{ID: "name", Title: treeTableCopy(locale, "Name"), MinWidth: 300, Sortable: true},
			{ID: "owner", Title: treeTableCopy(locale, "Owner"), Width: 140, MinWidth: 110, Sortable: true},
			{ID: "resources", Title: treeTableCopy(locale, "Resources"), Width: 110, MinWidth: 90, Align: style.End, Sortable: true},
			{ID: "monthly", Title: treeTableCopy(locale, "Monthly"), Width: 130, MinWidth: 110, Align: style.End, Sortable: true},
		}
		height := float32(480)
		if compact {
			height = 220
		}
		galleryWithReduced(d.Reduced, func() {
			ui.DynamicOn(d.ChevronOnly.Get, func(chevronOnly bool) {
				expandMode := treetable.ExpandOnRowClick
				if chevronOnly {
					expandMode = treetable.ExpandOnChevronOrDoubleClick
				}
				options := treetable.Options{Label: prop.Str(treeTableCopy(locale, "Caption")), Selectable: prop.Flag(index > 0), Compare: d.compare, RetainCells: true, ExpandMode: expandMode}
				if index == 2 {
					options.OnLoad = func(req treetable.TreeTableRequest) {
						d.Pending = req
						d.Due.Set(ui.Current().Now().Add(650 * time.Millisecond))
					}
				}
				root := treetable.TreeTable(d.Model, columns, func(id string, col int) {
					row := d.Records[id]
					switch col {
					case 0:
						ui.DynamicOn(func() bool { return d.Model.HasChildren(id) }, func(branch bool) {
							icon, weight := icons.File(), style.Weight(400)
							if branch {
								icon, weight = icons.Folder(), 500
							}
							ui.Icon(icon).Style(style.Width(16), style.Height(16), style.NoShrink(true), style.Dynamic(func() style.Attr {
								if d.Model.CurrentID() == id {
									return style.Of()
								}
								return style.TextColor(style.Palette.TextMuted)
							})).AccessHidden(true)
							ui.Text(row.Name).Style(style.FontWeight(weight), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"))
						})
					case 1:
						ui.Text(row.Owner).Style(style.SingleLine(true), style.Ellipsis("…"), style.Dynamic(func() style.Attr {
							if d.Model.CurrentID() == id {
								return style.Of()
							}
							return style.TextColor(tok.Get().Text.Secondary)
						}))
					case 2:
						ui.Text(fmt.Sprint(row.Resources)).Style(style.FontFeatures("tnum"), style.SingleLine(true))
					case 3:
						ui.Textf("$%s", formatTreeMoney(row.Monthly)).Style(style.FontFeatures("tnum"), style.FontWeight(500), style.SingleLine(true))
					}
				}, options).Style(style.Height(height))
				if index == 2 {
					treeDemoDeadline(root, d.Due, d.advance)
				}
			})
		}, style.Width(style.Fill), style.MinWidth(0))
		if index > 0 {
			all := readers.Memo(d.Model.AllCheckState)
			allSig := ui.NewSignal(ui.Untrack(all.Get)).OwnedWrite()
			ui.Watch(all.Get, func(v, _ ui.CheckState) { allSig.Set(v) })
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
				checkbox.CheckboxState(allSig, checkbox.Options{Label: prop.Str(treeTableCopy(locale, "SelectAll"))}).
					Disabled(func() bool { return !d.Model.HasSelectableRows() }).
					OnClick(func() { d.Model.SetAllChecked(all.Peek() != ui.CheckOn) })

				ui.Text(func() string {
					return treeTableCopy(locale, "SelectedSummary", map[string]any{"count": d.Model.CheckedLeafCount(), "monthly": formatTreeMoney(d.selectedMonthly())})
				}).Style(style.FontFeatures("tnum"), paintutil.CaptionSize(tok), style.TextColor(style.Palette.TextMuted)).Role(ui.RoleStatus)

				ui.Show(func() bool { return d.Model.PendingBranchCount() > 0 }, func() {
					ui.Text(treeTableCopy(locale, "PendingSelection")).Style(paintutil.CaptionSize(tok), style.TextColor(style.Palette.TextMuted))
				})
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
	cacheKey := treeTableCodeKey{index, d.Reduced.Get(), d.Empty.Get(), d.ChevronOnly.Get()}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.build(cacheKey, func() string {
		selection := ""
		if index > 0 {
			selection = "\n    Selectable: prop.True, // CheckState / SetChecked / SetAllChecked use original IDs"
		}
		expand := ""
		if d.ChevronOnly.Get() {
			expand = "\n    ExpandMode: treetable.ExpandOnChevronOrDoubleClick,"
		}
		lazy := ""
		if index == 2 {
			lazy = "\n    OnLoad: host.LoadChildren, // receives TreeTableRequest; publish reply on Window.Update"
		}
		empty := ""
		if d.Empty.Get() {
			empty = "\nrows := []treetable.TreeTableRow{} // Empty authoritative snapshot."
		}
		tableCall := fmt.Sprintf(`treetable.TreeTable(model, columns, renderResourceCell, treetable.Options{
    Label: prop.Str("Resources"),%s%s%s
    Compare: compareResourceValues, // column ID, left row ID, right row ID; ascending
}).Style(style.Height(480))`, selection, expand, lazy)
		if d.Reduced.Get() {
			tableCall = "theme.WithReducedMotion(ui.NewSignal(true), func() {\n    " + tableCall + "\n})"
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
    {ID: "resources", Title: "Resources", Width: 110, Align: style.End, Sortable: true},
    {ID: "monthly", Title: "Monthly", Width: 130, Align: style.End, Sortable: true},
}
%s
// When data used by Compare changes: model.ReplaceRows(currentKnownHierarchy).
// Child reply on the original window: model.ReceiveChildren(request, childRows, loadError).
// Use CheckedLeafIDs for totals; PendingBranchIDs disclose unknown descendants.
// Restore supplied sibling order: model.SetSort(ui.SortOrder{}).
// Close the original model on permanent disposal: model.Close().`, empty, tableCall)
	})
}

func (s *State) treeTableSections(index int) documentDetail {
	d := s.TreeTables.demo(index, false, s.Browser.ModuleStageOnly)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: treeTableCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderTreeTable(index, d, false)
			},
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					checkbox.Checkbox(d.ChevronOnly, checkbox.Options{Label: func() string { return treeTableCopy(c.Locale(), "ChevronOnly") }})
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: func() string { return treeTableCopy(c.Locale(), "ReduceMotion") }})
					checkbox.Checkbox(d.Empty, checkbox.Options{Label: func() string { return treeTableCopy(c.Locale(), "Empty") }}).OnChange(func() { d.setEmpty(index) })
					if index == 2 {
						checkbox.Checkbox(d.FailFirst, checkbox.Options{Label: func() string { return treeTableCopy(c.Locale(), "FailFirst") }})
					}
				})
			},
		}},
		BuildCode: func() string { return treeTableCode(index, d) },
	}
}

func treeTableCatalogEntry(index int) CatalogEntry {
	names := []string{"Basic", "Selection", "Lazy"}
	return CatalogEntry{Index: 389 + index, ID: treeTableIDs[index], Name: treeTableCopy("zh-Hans", names[index]+"Name"), ShortName: treeTableCopy("zh-Hans", names[index]+"Name"), Purpose: treeTableCopy("zh-Hans", names[index]+"Purpose"), NavigationGroup: "基础控件", NavigationModule: "表格", Category: "数据展示", Topic: "tree-table", Guide: "tree-table", sourceFile: "tree_table.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.treeTableSections(index), size.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.treeTableSections(index) },
	}
}
