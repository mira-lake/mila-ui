package gallery

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"sort"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
	Cursor         *ui.Signal[string]
	Sort           *ui.Signal[ui.SortOrder]
	sorted         ui.SortOrder
	Reduced, Empty *ui.Signal[bool]
	Layout         *ui.Signal[ui.TableLayout]
	Scroll         *ui.ScrollState
	Managed        bool
	ColumnsOpen    *ui.Signal[bool]
	Hidden         *ui.Set[string]
	ColumnLayout   table.ColumnLayout
}

type tableFamily struct {
	Details                                          [3]*tableDetailsDemo
	Form, Preview, Module                            *tableDemo
	ColumnsForm, ColumnsPreview, ColumnsModule       *tableDemo
	ValueBarsForm, ValueBarsPreview, ValueBarsModule *valueBarTableDemo
}

func newTableDemo() *tableDemo {
	rows := []tableProject{
		{"aurora", "Aurora redesign", "Emma Collins", "Review", 92, 16, tag.Processing},
		{"billing", "Billing migration", "Noah Williams", "Active", 86, 24, tag.Success},
		{"mobile", "Mobile onboarding", "Ari Singh", "Active", 78, 21, tag.Success},
		{"cinder", "Cinder analytics", "Inez Park", "Risk", 64, 18, tag.Warning},
		{"docs", "Docs refresh", "Marcus Johnson", "Done", 97, 12, tag.Neutral},
		{"gateway", "API gateway", "Olivia Chen", "Pending", 72, 28, tag.Neutral},
	}
	return &tableDemo{Scroll: ui.NewScrollState(), Rows: rows, source: cloneTableProjects(rows),
		Sort: ui.NewSignal(ui.SortOrder{}), Selected: ui.NewSet[string](), Cursor: ui.NewSignal(""),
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

func tableText(key string) func() string {
	return func() string { return tableCopy(ui.Current().Locale(), key) }
}

func tableCatalogColumns(locale string) []ui.TableColumn {
	return []ui.TableColumn{
		{ID: "selection", Title: "", Width: 48, Fixed: true},
		{ID: "name", Title: tableCopy(locale, "Project"), MinWidth: 168, Sortable: true},
		{ID: "owner", Title: tableCopy(locale, "Owner"), Width: 140, MinWidth: 112, Sortable: true},
		{ID: "status", Title: tableCopy(locale, "Status"), Width: 96, MinWidth: 84},
		{ID: "due", Title: tableCopy(locale, "Due"), Width: 88, MinWidth: 76, Sortable: true},
		{ID: "score", Title: tableCopy(locale, "Score"), Width: 76, MinWidth: 64, Align: style.End, Sortable: true},
	}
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

func (d *tableDemo) clearSelection() {
	d.Cursor.Set("")
	d.Selected.Clear()
}

func (d *tableDemo) selectAll(count int, on bool) {
	for _, row := range d.Rows[:count] {
		d.Selected.Set(row.ID, on)
	}
}

const tableComfortableMaxWidth float32 = 820

func renderTable(d *tableDemo, compact bool) {
	c := ui.Current()
	tok := theme.TokensOf()
	baseCatalog := tableCatalogColumns("en")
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
	frame := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12))
	if !compact {
		frame.Style(style.MaxWidth(tableComfortableMaxWidth))
	}
	frame.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
			ui.Text(tableText("Caption")).Style(paintutil.BodySize(tok), style.FontWeight(600))
			if d.Managed {
				renderColumnMenu(d, tableCatalogColumns)
			}
			ui.Box().Style(style.Grow(1))
			if !compact || d.Managed {
				button.StyleButton(ui.Button(tableText("ResetSort")), button.Style{Size: button.Small}).Disabled(func() bool { return d.Sort.Get().Column == "" }).OnClick(func() { d.Sort.Set(ui.SortOrder{}) })
			}
		})

		if d.Managed {
			ui.Text(func() string {
				locale := c.Locale()
				order := d.Sort.Get()
				if order.Column == "" {
					return " "
				}
				label := order.Column
				for _, col := range tableCatalogColumns(locale) {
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
			}).Style(
				paintutil.CaptionSize(tok),
				style.LineHeight(1.4),
				style.MinHeight(func() float32 { return float32(math.Ceil(float64(tok.Get().Typography.Caption * 1.6))) }),
				style.TextColor(style.Palette.TextMuted),
			).Role(ui.RoleStatus).AccessHidden(func() bool { return d.Sort.Get().Column == "" })
		}
		build := func(locale string, columns []ui.TableColumn) {
			headerCell := func(cell ui.Element, col int) {
				if columns[col].ID != "selection" {
					return
				}
				cell.Style(style.Gap(0))
				all := ui.NewMemo(func() int { return int(d.allState(len(snap.Get().ids))) })
				allSig := ui.NewSignal(ui.CheckState(ui.Untrack(all.Get))).OwnedWrite()
				readers.WatchInt(all.Get, func(v, _ int) { allSig.Set(ui.CheckState(v)) })
				checkbox.TriState(allSig, checkbox.Options{Label: prop.Str(tableCopy(locale, "SelectAll")), HideLabel: true}).
					Disabled(func() bool { return len(snap.Get().ids) == 0 }).Style(style.Height(28)).
					OnClick(func() { d.selectAll(len(snap.Peek().ids), ui.CheckState(all.Peek()) != ui.CheckOn) })
			}
			galleryWithReduced(d.Reduced, func() {
				focus := ui.NewSignal("")
				var tbl *ui.TableElement[string, string]
				tbl = table.Table(func() []string { return snap.Get().ids }, stringKey, columns, func(id string, col int) {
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
						check := checkbox.TriState(rowSig, checkbox.Options{Label: prop.Str(tableCopy(locale, "SelectRow", map[string]any{"name": row.Name})), HideLabel: true}).OnClick(func() { d.Selected.Toggle(id) })
						bindRowCheck(check, id, focus, func() []string { return snap.Peek().ids }, func(i int) { tbl.Rows.ScrollTo(i, 0) })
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
				}, table.Options{HeaderCell: headerCell, Label: prop.Str(tableCopy(locale, "Caption")), Sort: d.Sort, Layout: d.Layout, SubtleSelection: prop.True}).RowLabel(func(id string) string { return snap.Peek().byID[id].Name }).KeepOffset(true).Select(d.Cursor).SelectMany(d.Selected).Style(style.Height(height))
				tbl.Rows.TrackScroll(d.Scroll)
				// The native list gets first use of spaces in a typed row label.
				tbl.OnKey(func(k ui.KeyEvent) bool {
					if k.Key != ui.KeySpace || k.Mods != 0 || !tbl.Rows.Focused() {
						return false
					}
					id := d.Cursor.Peek()
					if _, ok := snap.Peek().byID[id]; ok && !mount.RepeatActivation(k) {
						d.Selected.Toggle(id)
					}
					return true
				})
			}, style.Width(style.Fill))
		}
		if d.Managed {
			readers.WatchFunc(d.Layout.Get, func(layout, _ ui.TableLayout) {
				d.ColumnLayout.Project(&layout, baseCatalog, nil)
				d.Layout.Set(layout)
			}, ui.TableLayout.Equal)
			type managedKey struct {
				mask   uint64
				locale string
			}
			ui.DynamicOn(func() managedKey {
				var mask uint64
				for i, col := range baseCatalog {
					if d.Hidden.Has(col.ID) {
						mask |= 1 << uint(i)
					}
				}
				return managedKey{mask: mask, locale: c.Locale()}
			}, func(k managedKey) {
				catalog := tableCatalogColumns(k.locale)
				hidden := make(map[string]bool)
				for i, col := range catalog {
					if k.mask&(1<<uint(i)) != 0 {
						hidden[col.ID] = true
					}
				}
				layout := d.Layout.Peek()
				build(k.locale, d.ColumnLayout.Project(&layout, catalog, hidden))
			})
		} else {
			ui.DynamicOn(c.Locale, func(locale string) {
				build(locale, tableCatalogColumns(locale))
			})
		}
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(12), style.Align(style.Center)).Children(func() {
			ui.Text(func() string { return tableCopy(c.Locale(), "Selection", map[string]any{"count": d.Selected.Len()}) }).Style(paintutil.CaptionSize(tok), style.TextColor(style.Palette.TextMuted)).Role(ui.RoleStatus)
			ui.Box().Style(style.Grow(1))

			button.StyleButton(ui.Button(tableText("Clear")), button.Style{Size: button.Small}).Disabled(func() bool { return d.Selected.Len() == 0 }).OnClick(d.clearSelection)
		})
	})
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
	usage, formCode := "Usage", "Table-01"
	if d.Managed {
		usage, formCode = "ColumnsUsage", "Table-02"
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
					checkbox.Checkbox(d.Empty, checkbox.Options{Label: func() string { return tableCopy(c.Locale(), "Empty") }}).OnChange(d.clearSelection)
				})
			},
		}},
		Code: compiledExample(formCode),
	}
}

func tableCatalogEntry() CatalogEntry {
	return CatalogEntry{key: "table-sortable", Name: tableCopy("zh-Hans", "Name"), ShortName: tableCopy("zh-Hans", "Name"), Purpose: tableCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "表格", Category: "数据展示", Topic: "table", Guide: "table", sourceFile: "table.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.tableSections() }}
}

// Keep checkbox navigation local. Letting arrows bubble to the list moves
// its separate range cursor while Space still activates the old checkbox.
func bindRowCheck(check ui.Element, id string, focus *ui.Signal[string], ids func() []string, reveal func(int)) {
	check.FocusBind(focus, id).OnKey(func(k ui.KeyEvent) bool {
		if k.Mods&^ui.Shift != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyUp, ui.KeyDown:
			if k.Mods == ui.Shift {
				return true
			}
		case ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown:
			return true
		default:
			// The list also selects rows by typing a label prefix.
			return k.Key >= ui.KeyA && k.Key <= ui.KeyZ || k.Key >= ui.Key0 && k.Key <= ui.Key9
		}
		rows := ids()
		i := slices.Index(rows, id)
		if i < 0 {
			return true
		}
		if k.Key == ui.KeyUp {
			i--
		} else {
			i++
		}
		if i >= 0 && i < len(rows) {
			// FocusBind carries the current focus visibility to the next row.
			check.Focus(ui.FocusOptions{FocusVisible: true, PreventScroll: true})
			reveal(i)
			focus.Set(rows[i])
		}
		return true
	})
}
