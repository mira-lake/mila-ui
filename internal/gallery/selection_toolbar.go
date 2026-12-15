package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/selectionbar"
	"github.com/mira-lake/mila-ui/ui/table"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// selectionToolbarRow is one host-owned record. Status is a stable internal
// value; its visible text follows the current window language.
type selectionToolbarRow struct {
	ID, Name, Owner, Status string
}

type selectionToolbarResult struct {
	Kind  string
	Count int
}

type selectionToolbarDemo struct {
	Reduced  *ui.Signal[bool]
	Rows     *ui.Signal[*[]selectionToolbarRow]
	Source   []selectionToolbarRow
	Layout   *ui.Signal[ui.TableLayout]
	Scroll   *ui.ScrollState
	Selected *ui.Set[string]
	Focus    ui.Element
	Result   *ui.Signal[*selectionToolbarResult]
	code     exampleCodeCache
}

type selectionToolbarCodeKey struct {
	Floating, Reduced bool
	Language          string
}

type selectionToolbarFamily struct {
	Forms, Previews, Modules [2]*selectionToolbarDemo
}

func selectionToolbarRows() []selectionToolbarRow {
	return []selectionToolbarRow{
		{ID: "aurora", Name: "Aurora redesign", Owner: "Emma Collins", Status: "review"},
		{ID: "billing", Name: "Billing migration", Owner: "Noah Williams", Status: "active"},
		{ID: "mobile", Name: "Mobile onboarding", Owner: "Ari Singh", Status: "active"},
		{ID: "cinder", Name: "Cinder analytics", Owner: "Inez Park", Status: "risk"},
		{ID: "docs", Name: "Docs refresh", Owner: "Marcus Johnson", Status: "done"},
	}
}

func newSelectionToolbarDemo(selected int) *selectionToolbarDemo {
	rows := selectionToolbarRows()
	var ids []string
	for i := 0; i < selected && i < len(rows); i++ {
		ids = append(ids, rows[i].ID)
	}
	return &selectionToolbarDemo{
		Layout: ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal),
		Scroll: ui.NewScrollState(), Rows: ui.NewSignalFunc(new(rows), func(a, b *[]selectionToolbarRow) bool { return selectionToolbarRowsEqual(*a, *b) }),
		Source: cloneSelectionToolbarRows(rows), Reduced: ui.NewSignal(false),
		Selected: ui.NewSet(ids...), Result: ui.NewSignalFunc(&selectionToolbarResult{}, func(a, b *selectionToolbarResult) bool { return *a == *b }),
	}
}

func cloneSelectionToolbarRows(rows []selectionToolbarRow) []selectionToolbarRow {
	if rows == nil {
		return nil
	}
	out := make([]selectionToolbarRow, len(rows))
	copy(out, rows)
	return out
}

func selectionToolbarRowsEqual(a, b []selectionToolbarRow) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (f *selectionToolbarFamily) demo(index int, preview, module bool) *selectionToolbarDemo {
	target := &f.Forms[index]
	switch {
	case preview:
		target = &f.Previews[index]
	case module:
		target = &f.Modules[index]
	}
	if *target == nil {
		selected := 0
		if preview {
			selected = 2
		}
		*target = newSelectionToolbarDemo(selected)
	}
	return *target
}

func selectionToolbarCopy(locale, key string, args ...map[string]any) string {
	return galleryText(locale, "selectionToolbar"+key, args...)
}

func selectionToolbarStatusText(locale, status string) string {
	switch status {
	case "review":
		return selectionToolbarCopy(locale, "Review")
	case "active":
		return selectionToolbarCopy(locale, "Active")
	case "risk":
		return selectionToolbarCopy(locale, "Risk")
	default:
		return selectionToolbarCopy(locale, "Done")
	}
}

func selectionToolbarTone(status string) tag.Tone {
	switch status {
	case "review":
		return tag.TagProcessing
	case "risk":
		return tag.TagWarning
	case "done":
		return tag.TagNeutral
	default:
		return tag.TagSuccess
	}
}

func (d *selectionToolbarDemo) allReviewed() bool {
	if d.Selected.Len() == 0 {
		return false
	}
	for _, row := range *d.Rows.Get() {
		if d.Selected.Has(row.ID) && row.Status != "done" {
			return false
		}
	}
	return true
}

func (d *selectionToolbarDemo) removeSelected(kind string) {
	count := d.Selected.Len()
	kept := make([]selectionToolbarRow, 0, len(*d.Rows.Get()))
	for _, row := range *d.Rows.Get() {
		if !d.Selected.Has(row.ID) {
			kept = append(kept, row)
		}
	}
	d.Rows.Set(new(kept))
	d.Selected.Clear()
	d.Result.Set(&selectionToolbarResult{Kind: kind, Count: count})
}

func (d *selectionToolbarDemo) archive() { d.removeSelected("archived") }
func (d *selectionToolbarDemo) delete()  { d.removeSelected("deleted") }

func (d *selectionToolbarDemo) review() {
	count := d.Selected.Len()
	rows := cloneSelectionToolbarRows(*d.Rows.Peek())
	for i := range rows {
		if d.Selected.Has(rows[i].ID) {
			rows[i].Status = "done"
		}
	}
	d.Rows.Set(new(rows))
	d.Result.Set(&selectionToolbarResult{Kind: "reviewed", Count: count})
}

func (d *selectionToolbarDemo) clear() {
	count := d.Selected.Len()
	d.Selected.Clear()
	d.Result.Set(&selectionToolbarResult{Kind: "cleared", Count: count})
}

func (d *selectionToolbarDemo) reset() {
	d.Rows.Set(new(cloneSelectionToolbarRows(d.Source)))
	d.Selected.Clear()
	d.Result.Set(&selectionToolbarResult{})
}

func (d *selectionToolbarDemo) selectAll(on bool) {
	for _, row := range *d.Rows.Get() {
		d.Selected.Set(row.ID, on)
	}
}

func (d *selectionToolbarDemo) allState() ui.CheckState {
	on := 0
	for _, row := range *d.Rows.Get() {
		if d.Selected.Has(row.ID) {
			on++
		}
	}
	switch {
	case on == 0:
		return ui.CheckOff
	case on == len(*d.Rows.Get()):
		return ui.CheckOn
	default:
		return ui.CheckMixed
	}
}

func (d *selectionToolbarDemo) barArgs(floating, preview bool) (func() []selectionbar.Action, selectionbar.Options) {
	locale := ui.Current().Locale()
	review := selectionbar.Action{ID: "review", Label: selectionToolbarCopy(locale, "MarkReviewed"), Icon: icons.CheckCheck(), OnClick: d.review}
	archive := selectionbar.Action{ID: "archive", Label: selectionToolbarCopy(locale, "Archive"), Icon: icons.Archive(), OnClick: d.archive}
	remove := selectionbar.Action{ID: "delete", Label: selectionToolbarCopy(locale, "Delete"), Icon: icons.Trash2(), Destructive: true, OnClick: d.delete}
	actions := func() []selectionbar.Action {
		action := review
		action.Disabled = d.allReviewed()
		if preview {
			return []selectionbar.Action{action}
		}
		return []selectionbar.Action{archive, action, remove}
	}
	o := selectionbar.Options{
		Total:      func() int { return len(*d.Rows.Get()) },
		Noun:       prop.Str(selectionToolbarCopy(locale, "Project")),
		NounPlural: prop.Str(selectionToolbarCopy(locale, "Projects")),
		OnClear:    d.clear,
		Floating:   floating,
	}
	if !preview {
		o.ReturnFocus = &d.Focus
	}
	return actions, o
}

func (d *selectionToolbarDemo) mountCount() *ui.Signal[int] {
	count := ui.NewSignal(ui.Untrack(d.Selected.Len))
	ui.Watch(d.Selected.Len, func(n, _ int) { count.Set(n) })
	return count
}

func selectionToolbarResultText(locale string, r selectionToolbarResult) string {
	base := map[string]string{
		"archived": "Archived",
		"deleted":  "Deleted",
		"reviewed": "Reviewed",
		"cleared":  "Cleared",
	}[r.Kind]
	if base == "" {
		return selectionToolbarCopy(locale, "NoResult")
	}
	suffix := "Many"
	if r.Count == 1 {
		suffix = "One"
	}
	return selectionToolbarCopy(locale, base+suffix, map[string]any{"count": r.Count})
}

func renderSelectionToolbar(d *selectionToolbarDemo, floating bool) {
	c := ui.Current()
	tok := theme.TokensOf()
	locale := c.Locale()
	columns := []ui.TableColumn{
		{ID: "selection", Width: 48, Fixed: true},
		{ID: "name", Title: selectionToolbarCopy(locale, "ColumnProject"), MinWidth: 190},
		{ID: "owner", Title: selectionToolbarCopy(locale, "Owner"), Width: 140, MinWidth: 110},
		{ID: "status", Title: selectionToolbarCopy(locale, "Status"), Width: 110, MinWidth: 90},
	}
	renderTable := func(height func() float32) {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8)).Children(func() {
			ui.Text(selectionToolbarCopy(locale, "Caption")).Style(paintutil.BodySize(tok), style.FontWeight(600))
			all := ui.NewSignal(ui.Untrack(d.allState)).OwnedWrite()
			ui.Watch(d.allState, func(st, _ ui.CheckState) { all.Set(st) })
			headerCell := func(_ ui.Element, col int) {
				if col != 0 {
					return
				}
				checkbox.CheckboxState(all, checkbox.Options{
					Label: prop.Str(selectionToolbarCopy(locale, "SelectAll")), HideLabel: true,
				}).Disabled(func() bool { return len(*d.Rows.Get()) == 0 }).Style(style.Height(28)).OnClick(func() { d.selectAll(ui.Untrack(d.allState) != ui.CheckOn) })
			}
			type selSnap struct {
				ids  []string
				byID map[string]selectionToolbarRow
			}
			snap := ui.NewMemoFunc(func() *selSnap {
				list := *d.Rows.Get()
				out := &selSnap{
					ids:  make([]string, len(list)),
					byID: make(map[string]selectionToolbarRow, len(list)),
				}
				for i, r := range list {
					out.ids[i] = r.ID
					out.byID[r.ID] = r
				}
				return out
			}, nil)
			table.Table(func() []string { return snap.Get().ids }, stringKey, columns, func(id string, col int) {
				row := snap.Peek().byID[id]
				if col == 0 {
					d.rowCheck(id, selectionToolbarCopy(locale, "SelectRow", map[string]any{"name": row.Name}), true)
					return
				}
				ui.Row().Style(style.MinHeight(32), style.MinWidth(0), style.Align(style.Center)).Children(func() {
					switch col - 1 {
					case 0:
						ui.Text(row.Name).Style(style.FontWeight(500), style.SingleLine(true), style.Ellipsis("…"))
					case 1:
						ui.Text(row.Owner).Style(style.SingleLine(true), style.Ellipsis("…"))
					case 2:
						tag.Tag(selectionToolbarStatusText(locale, row.Status), tag.Options{Tone: func() tag.Tone { return selectionToolbarTone(row.Status) }, Borderless: true})
					}
				})
			}, table.Options{HeaderCell: headerCell,
				Layout:          d.Layout,
				Label:           prop.Str(selectionToolbarCopy(locale, "Caption")),
				SubtleSelection: prop.True,
			}).SelectMany(d.Selected).RowLabel(func(id string) string { return snap.Peek().byID[id].Name }).KeepOffset(true).Style(style.Height(height)).Rows.Element.Ref(&d.Focus)
		})
	}
	ui.OnCleanup(func() { d.Focus = ui.Element{} })
	count := d.mountCount()
	galleryWithReduced(d.Reduced.Get, func() {
		if !floating {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(10)).Children(func() {
				// Fit all five rows with comfortable bottom clearance so the last row badge is never clipped.
				renderTable(func() float32 { return 296 })
				actions, opts := d.barArgs(false, false)
				selectionbar.Bar(count, actions, opts)
			})
			return
		}

		tableHeight := func() float32 {
			if n := len(*d.Rows.Get()); n > 0 {
				return 46 + float32(n)*48
			}
			return 140
		}
		barHeight := ui.NewSignal(float32(0))
		bottomInset := func() float32 {
			h := barHeight.Get()
			return 12 + selectionToolbarFloatingClearance(d.Selected.Len() > 0 || h > 0, h)
		}
		ui.Box().Style(style.Width(style.Fill), style.Height(386), style.Overflow(style.Clip), style.MinWidth(0), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Radius(func() float32 { return tok.Get().Radius.Panel })).Children(func() {
			ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0)).TrackScroll(d.Scroll).Children(func() {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(12), style.PaddingBottom(bottomInset)).Children(func() { renderTable(tableHeight) })
			})
			ui.Box().Style(style.Position(style.Absolute), style.Left(12), style.Right(12), style.Bottom(12), style.Align(style.Center)).Children(func() {
				actions, opts := d.barArgs(true, false)
				size := selectionbar.Bar(count, actions, opts).Key("floating-selection-bar").Size()
				readers.WatchFloat32(func() float32 { return size.Get().Height }, func(h, _ float32) { barHeight.Set(h) })
			})
		})
	})
}

func (d *selectionToolbarDemo) rowCheck(id, label string, hide bool) ui.Element {
	read := func() ui.CheckState {
		if d.Selected.Has(id) {
			return ui.CheckOn
		}
		return ui.CheckOff
	}
	state := ui.NewSignal(ui.Untrack(read)).OwnedWrite()
	ui.Watch(read, func(v, _ ui.CheckState) { state.Set(v) })
	return checkbox.CheckboxState(state, checkbox.Options{Label: prop.Str(label), HideLabel: hide}).OnClick(func() { d.Selected.Toggle(id) })
}

func selectionToolbarFloatingClearance(active bool, barHeight float32) float32 {
	if !active {
		return 0
	}
	const minBarHeight, safeGap float32 = 40, 16
	if barHeight < minBarHeight {
		barHeight = minBarHeight
	}
	return barHeight + safeGap
}

func renderSelectionToolbarPreview(d *selectionToolbarDemo) {
	count := d.mountCount()
	galleryReduced(true, func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(6)).Children(func() {
			ui.For(func() []string {
				rows := *d.Rows.Get()
				ids := make([]string, min(3, len(rows)))
				for i := range ids {
					ids[i] = rows[i].ID
				}
				return ids
			}, stringKey, func(id string) {
				for _, row := range d.Source {
					if row.ID == id {
						d.rowCheck(id, row.Name, false).Style(style.Height(24))
						return
					}
				}
			})
			actions, opts := d.barArgs(false, true)
			selectionbar.Bar(count, actions, opts)
		})
	})
}

func selectionToolbarFeedback(d *selectionToolbarDemo) {
	c := ui.Current()

	tok := theme.TokensOf()
	ui.Text(func() string { return selectionToolbarResultText(c.Locale(), *d.Result.Get()) }).
		Role(ui.RoleStatus).Style(paintutil.BodySize(tok), style.TextColor(style.Palette.TextMuted))
}

func (s *State) selectionToolbarDetail() documentDetail {
	f := &s.SelectionToolbars
	module := s.Browser.ModuleStageOnly
	embedded := f.demo(0, false, module)
	floating := f.demo(1, false, module)
	stageFor := func(id, title string, isFloating bool, d *selectionToolbarDemo) documentStage {
		return documentStage{
			ID:      id,
			Title:   title,
			Preview: func(_ float32) { renderSelectionToolbar(d, isFloating) },
			Settings: func() {
				c := ui.Current()
				checkbox.Checkbox(d.Reduced, checkbox.Options{Label: func() string { return selectionToolbarCopy(c.Locale(), "ReduceMotion") }})
				button.Button(selectionToolbarCopy(c.Locale(), "Restore"), button.Options{
					Style: button.Style{Size: button.Small, Variant: button.Quiet},
				}).Style(style.AlignSelf(style.Start)).OnClick(d.reset)
			},
			Feedback: func() { selectionToolbarFeedback(d) },
		}
	}
	var code func() string
	if !module {
		code = func() string {
			return "// Embedded selection bar\n" + embedded.usage(false, s.locale) + "\n\n// Floating selection bar inside a bounded container\n" + floating.usage(true, s.locale)
		}
	}
	return documentDetail{
		Stages: []documentStage{
			stageFor("embedded", selectionToolbarCopy(s.locale, "Embedded"), false, embedded),
			stageFor("floating", selectionToolbarCopy(s.locale, "Floating"), true, floating),
		},
		BuildCode: code,
	}
}

func (d *selectionToolbarDemo) usage(floating bool, language string) string {
	cacheKey := selectionToolbarCodeKey{floating, d.Reduced.Get(), language}
	if d.code.matches(cacheKey) {
		return d.code.text
	}
	return d.code.store(cacheKey, selectionToolbarCode(floating, d.Reduced.Get(), language))
}

func selectionToolbarOptionsCode(language string) string {
	return fmt.Sprintf(`actions := func() []selectionbar.Action {
    return []selectionbar.Action{
        {ID: "archive", Label: %q, Icon: icons.Archive(), OnClick: archiveSelected},
        {ID: "review", Label: %q, Icon: icons.CheckCheck(), Disabled: allReviewed(), OnClick: markReviewed},
        {ID: "delete", Label: %q, Icon: icons.Trash2(), Destructive: true, OnClick: deleteSelected},
    }
}
options := selectionbar.Options{
    Total:       func() int { return len(rows.Get()) },
    Noun:        prop.Str(%q),
    NounPlural:  prop.Str(%q),
    OnClear:     func() { selection.Clear() },
    ReturnFocus: &tableFocus,
}`, selectionToolbarCopy(language, "Archive"), selectionToolbarCopy(language, "MarkReviewed"),
		selectionToolbarCopy(language, "Delete"),
		selectionToolbarCopy(language, "Project"), selectionToolbarCopy(language, "Projects"))
}

func selectionToolbarCode(floating, reduced bool, language string) string {
	options := selectionToolbarOptionsCode(language)
	renderCall := "selectionbar.Bar(selectedCount, actions, options)"
	if reduced {
		renderCall = "theme.WithReducedMotion(ui.NewSignal(true), func() {\n    selectionbar.Bar(selectedCount, actions, options)\n})"
	}
	if !floating {
		return options + "\n\n// Place the slot after the table; it takes no space while nothing is selected.\n" + renderCall
	}
	floatingBar := "size := selectionbar.Bar(selectedCount, actions, options).Key(\"floating-selection-bar\").Size()\n            ui.Watch(size.Get, func(next, _ ui.Size) { barHeight.Set(next.Height) })"
	if reduced {
		floatingBar = "theme.WithReducedMotion(ui.NewSignal(true), func() {\n                size := selectionbar.Bar(selectedCount, actions, options).Key(\"floating-selection-bar\").Size()\n                ui.Watch(size.Get, func(next, _ ui.Size) { barHeight.Set(next.Height) })\n            })"
	}
	return options + `
options.Floating = true
barHeight := ui.NewSignal(float32(0))
bottomInset := func() float32 {
    h := barHeight.Get()
    if selection.Len() > 0 || h > 0 { return 12 + max(h, 40) + 16 }
    return 12
}
ui.Box().Style(style.Width(style.Fill), style.Height(386), style.Overflow(style.Clip)).Children(func() {
    ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
        ui.Column().Style(style.Width(style.Fill), style.Padding(12), style.PaddingBottom(bottomInset)).Children(renderTable)
    })
    ui.Box().Style(style.Position(style.Absolute), style.Left(12), style.Right(12), style.Bottom(12), style.Align(style.Center)).
        Children(func() {
            ` + floatingBar + `
        })
})`
}

func selectionToolbarCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index: 707, ID: "selection-toolbar",
		Name:            galleryText("zh-Hans", "catalog_selection_toolbar_name"),
		ShortName:       galleryText("zh-Hans", "catalog_selection_toolbar_name"),
		Purpose:         galleryText("zh-Hans", "catalog_selection_toolbar_purpose"),
		NavigationGroup: "基础控件", NavigationModule: "多选操作条", Category: "数据展示",
		Topic:      "selection-toolbar",
		Guide:      "selection-bar",
		sourceFile: "selection_toolbar.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.selectionToolbarDetail() },
	}
}
