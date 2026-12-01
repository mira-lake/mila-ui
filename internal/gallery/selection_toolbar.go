package gallery

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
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
	Reduced  bool
	Rows     []selectionToolbarRow
	Source   []selectionToolbarRow
	List     ui.ListState
	Scroll   ui.ScrollState
	Selected ui.Selection[string]
	Focus    ui.Handle
	Bar      ui.Handle
	Result   selectionToolbarResult
	code     exampleCodeCache[selectionToolbarCodeKey]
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
	d := &selectionToolbarDemo{Rows: rows, Source: slices.Clone(rows)}
	for i := 0; i < selected && i < len(rows); i++ {
		d.Selected.Add(rows[i].ID)
	}
	return d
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

func (d *selectionToolbarDemo) prepare() {
	d.List.Key = func(i int) any { return d.Rows[i].ID }
	d.List.Label = func(i int) string { return d.Rows[i].Name }
	d.List.Selection = &d.Selected
	d.List.KeepOffset = true
}

func (d *selectionToolbarDemo) selectedRows() []selectionToolbarRow {
	out := make([]selectionToolbarRow, 0, len(d.Rows))
	for _, row := range d.Rows {
		if d.Selected.Has(row.ID) {
			out = append(out, row)
		}
	}
	return out
}

func (d *selectionToolbarDemo) allReviewed() bool {
	rows := d.selectedRows()
	if len(rows) == 0 {
		return false
	}
	for _, row := range rows {
		if row.Status != "done" {
			return false
		}
	}
	return true
}

func (d *selectionToolbarDemo) removeSelected(kind string) {
	count := d.Selected.Len()
	kept := make([]selectionToolbarRow, 0, len(d.Rows))
	for _, row := range d.Rows {
		if !d.Selected.Has(row.ID) {
			kept = append(kept, row)
		}
	}
	d.Rows = kept
	d.Selected.Clear()
	d.Result = selectionToolbarResult{Kind: kind, Count: count}
}

func (d *selectionToolbarDemo) archive() { d.removeSelected("archived") }
func (d *selectionToolbarDemo) delete()  { d.removeSelected("deleted") }

func (d *selectionToolbarDemo) review() {
	count := d.Selected.Len()
	for i := range d.Rows {
		if d.Selected.Has(d.Rows[i].ID) {
			d.Rows[i].Status = "done"
		}
	}
	d.Result = selectionToolbarResult{Kind: "reviewed", Count: count}
}

func (d *selectionToolbarDemo) clear() {
	count := d.Selected.Len()
	d.Selected.Clear()
	d.Result = selectionToolbarResult{Kind: "cleared", Count: count}
}

func (d *selectionToolbarDemo) reset() {
	d.Rows = slices.Clone(d.Source)
	d.Selected.Clear()
	d.Result = selectionToolbarResult{}
}

func (d *selectionToolbarDemo) selectAll(on bool) {
	for _, row := range d.Rows {
		if on {
			d.Selected.Add(row.ID)
		} else {
			d.Selected.Remove(row.ID)
		}
	}
}

func (d *selectionToolbarDemo) allState() ui.CheckState {
	on := 0
	for _, row := range d.Rows {
		if d.Selected.Has(row.ID) {
			on++
		}
	}
	switch {
	case on == 0:
		return ui.CheckOff
	case on == len(d.Rows):
		return ui.CheckOn
	default:
		return ui.CheckMixed
	}
}

func (d *selectionToolbarDemo) options(c *ui.Context, floating, reduced bool) selectionbar.Options {
	locale := c.Locale()
	return selectionbar.Options{
		Count:      d.Selected.Len(),
		Total:      len(d.Rows),
		Noun:       selectionToolbarCopy(locale, "Project"),
		NounPlural: selectionToolbarCopy(locale, "Projects"),
		Actions: []selectionbar.Action{
			{ID: "archive", Label: selectionToolbarCopy(locale, "Archive"), Icon: icons.Archive(), OnClick: d.archive},
			{ID: "review", Label: selectionToolbarCopy(locale, "MarkReviewed"), Icon: icons.CheckCheck(), Disabled: d.allReviewed(), OnClick: d.review},
			{ID: "delete", Label: selectionToolbarCopy(locale, "Delete"), Icon: icons.Trash2(), Destructive: true, OnClick: d.delete},
		},
		OnClear:      d.clear,
		Floating:     floating,
		ReturnFocus:  &d.Focus,
		ReduceMotion: reduced,
	}
}

func (d *selectionToolbarDemo) previewOptions(c *ui.Context) selectionbar.Options {
	locale := c.Locale()
	return selectionbar.Options{
		Count:      d.Selected.Len(),
		Total:      len(d.Rows),
		Noun:       selectionToolbarCopy(locale, "Project"),
		NounPlural: selectionToolbarCopy(locale, "Projects"),
		Actions: []selectionbar.Action{
			{ID: "review", Label: selectionToolbarCopy(locale, "MarkReviewed"), Icon: icons.CheckCheck(), Disabled: d.allReviewed(), OnClick: d.review},
		},
		OnClear:      d.clear,
		ReduceMotion: true,
	}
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

func renderSelectionToolbar(c *ui.Context, d *selectionToolbarDemo, floating, reduced bool) {
	d.prepare()
	locale := c.Locale()
	columns := []ui.TableColumn{
		{ID: "selection", Width: 48, Fixed: true},
		{ID: "name", Title: selectionToolbarCopy(locale, "ColumnProject"), MinWidth: 190},
		{ID: "owner", Title: selectionToolbarCopy(locale, "Owner"), Width: 140, MinWidth: 110},
		{ID: "status", Title: selectionToolbarCopy(locale, "Status"), Width: 110, MinWidth: 90},
	}
	renderTable := func(height float32) {
		ui.Column(c).FillWidth().MinWidth(0).Gap(8).Children(func() {
			ui.Text(c, selectionToolbarCopy(locale, "Caption")).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600)
			all := d.allState()
			headerCell := func(_ ui.Element, col int) {
				if col != 0 {
					return
				}
				checkbox.CheckboxState(c, &all, checkbox.Options{
					Label: selectionToolbarCopy(locale, "SelectAll"), HideLabel: true,
					Disabled: len(d.Rows) == 0,
				}).Height(28).OnClick(func() { d.selectAll(all == ui.CheckOn) })
			}
			table.Table(c, &d.List, columns, len(d.Rows), func(i, col int) {
				row := d.Rows[i]
				if col == 0 {
					value := ui.CheckOff
					if d.Selected.Has(row.ID) {
						value = ui.CheckOn
					}
					checkbox.CheckboxState(c, &value, checkbox.Options{
						Label:     selectionToolbarCopy(locale, "SelectRow", map[string]any{"name": row.Name}),
						HideLabel: true,
					}).OnClick(func() {
						if value == ui.CheckOn {
							d.Selected.Add(row.ID)
						} else {
							d.Selected.Remove(row.ID)
						}
					})
					return
				}
				ui.Row(c).MinHeight(32).MinWidth(0).AlignItems(ui.Center).Children(func() {
					switch col - 1 {
					case 0:
						ui.Text(c, row.Name).FontWeight(500).SingleLine().Ellipsis("…")
					case 1:
						ui.Text(c, row.Owner).SingleLine().Ellipsis("…")
					case 2:
						tag.Tag(c, selectionToolbarStatusText(locale, row.Status), tag.Options{Tone: selectionToolbarTone(row.Status), Borderless: true})
					}
				})
			}, table.Options{HeaderCell: headerCell,
				Label:           selectionToolbarCopy(locale, "Caption"),
				ReduceMotion:    reduced,
				SubtleSelection: true,
			}).Height(height).Bind(&d.Focus)
		})
	}
	renderBar := func(floating bool) ui.Element {
		c.Key("selection-bar")
		return selectionbar.Bar(c, d.options(c, floating, reduced))
	}
	if !floating {
		ui.Column(c).FillWidth().MinWidth(0).Gap(10).Children(func() {
			// Leave the fifth row half-visible at rest so scrollability is immediately apparent.
			renderTable(260)
			renderBar(false)
		})
		return
	}
	t := c.Theme()
	tableHeight := float32(140)
	if len(d.Rows) > 0 {
		tableHeight = 46 + float32(len(d.Rows))*48
	}
	barH := d.Bar.Bounds(c).H
	bottomInset := float32(12) + selectionToolbarFloatingClearance(d.Selected.Len() > 0 || barH > 0, barH)
	services := c.Services()
	ui.Box(c).FillWidth().Height(304).Clip().MinWidth(0).Background(t.Background).
		Border(1, t.Border).Radius(theme.TokensOf(c).Radius.Panel).Children(func() {
		ui.Scroll(c).Fill().MinWidth(0).TrackScroll(&d.Scroll).Children(func() {
			ui.Column(c).FillWidth().MinWidth(0).Padding(12, 12, bottomInset, 12).Children(func() {
				renderTable(tableHeight)
			})
		})
		ui.Box(c).Absolute().Left(12).Right(12).Bottom(12).AlignItems(ui.Center).
			DrawOver(func(_ *ui.Painter, r ui.Rect) {
				if r.H != barH {
					services.Invalidate()
				}
			}).
			Children(func() {
				renderBar(true).Bind(&d.Bar)
			})
	})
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

func renderSelectionToolbarPreview(c *ui.Context, d *selectionToolbarDemo) {
	d.prepare()
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		for i := range d.Rows[:min(3, len(d.Rows))] {
			row := d.Rows[i]
			value := ui.CheckOff
			if d.Selected.Has(row.ID) {
				value = ui.CheckOn
			}
			checkbox.CheckboxState(c, &value, checkbox.Options{Label: row.Name}).Height(24).OnClick(func() {
				if value == ui.CheckOn {
					d.Selected.Add(row.ID)
				} else {
					d.Selected.Remove(row.ID)
				}
			})
		}
		c.Key("selection-bar-preview")
		selectionbar.Bar(c, d.previewOptions(c))
	})
}

func selectionToolbarFeedback(c *ui.Context, d *selectionToolbarDemo) {
	ui.Text(c, selectionToolbarResultText(c.Locale(), d.Result)).
		Role(ui.RoleStatus).FontSize(theme.TokensOf(c).Typography.Body).TextColor(c.Theme().TextMuted)
}

func (s *State) selectionToolbarSections() []documentSection {
	f := &s.SelectionToolbars
	module := s.Browser.ModuleStageOnly
	embedded := f.demo(0, false, module)
	floating := f.demo(1, false, module)
	usage := func(c *ui.Context, id, label string, floating bool, d *selectionToolbarDemo) {
		s.documentExample(c, documentExampleOptions{
			ID: id, Label: label, Code: d.usage(floating, c.Locale()),
			Preview: func() { renderSelectionToolbar(c, d, floating, d.Reduced) },
			Settings: func() {
				checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: selectionToolbarCopy(c.Locale(), "ReduceMotion")})
				button.Button(c, selectionToolbarCopy(c.Locale(), "Restore"), button.Options{
					Style: button.Style{Size: button.Small, Variant: button.Quiet},
				}).AlignSelf(ui.Start).OnClick(d.reset)
			},
			Feedback: func() { selectionToolbarFeedback(c, d) },
		})
	}
	return []documentSection{
		{ID: "embedded", Title: selectionToolbarCopy(s.locale, "Embedded"), Body: func(c *ui.Context, _ float32) {
			usage(c, "embedded", selectionToolbarCopy(c.Locale(), "Embedded"), false, embedded)
		}},
		{ID: "floating", Title: selectionToolbarCopy(s.locale, "Floating"), Body: func(c *ui.Context, _ float32) {
			usage(c, "floating", selectionToolbarCopy(c.Locale(), "Floating"), true, floating)
		}},
		{ID: "contract", Title: selectionToolbarCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, selectionToolbarCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func (d *selectionToolbarDemo) usage(floating bool, language string) string {
	return d.code.get(selectionToolbarCodeKey{floating, d.Reduced, language}, func() string {
		return selectionToolbarCode(floating, d.Reduced, language)
	})
}

func selectionToolbarCode(floating, reduced bool, language string) string {
	options := fmt.Sprintf(`options := selectionbar.Options{
    Count: selection.Len(), Total: len(rows),
    Noun: %q, NounPlural: %q,
    Actions: []selectionbar.Action{
        {ID: "archive", Label: %q, Icon: icons.Archive(), OnClick: archiveSelected},
        {ID: "review", Label: %q, Icon: icons.CheckCheck(), Disabled: allReviewed(), OnClick: markReviewed},
        {ID: "delete", Label: %q, Icon: icons.Trash2(), Destructive: true, OnClick: deleteSelected},
    },
    OnClear: func() { selection.Clear() },
    ReturnFocus: &tableFocus,
    ReduceMotion: %t,
}`, selectionToolbarCopy(language, "Project"), selectionToolbarCopy(language, "Projects"),
		selectionToolbarCopy(language, "Archive"), selectionToolbarCopy(language, "MarkReviewed"),
		selectionToolbarCopy(language, "Delete"), reduced)
	if !floating {
		return options + `

// Place the slot after the table; it takes no space while nothing is selected.
c.Key("selection-bar")
selectionbar.Bar(c, options)`
	}
	return options + `
options.Floating = true
// Keep barHandle as a persistent ui.Handle field on the host state.
barH := barHandle.Bounds(c).H
bottomInset := float32(12)
if options.Count > 0 || barH > 0 {
    bottomInset += max(barH, 40) + 16
}
services := c.Services()

// Position the bar inside the host's bounded container and retain trailing
// scroll clearance while the bar is visible or fading out.
ui.Box(c).FillWidth().Height(304).Clip().Children(func() {
    ui.Scroll(c).Fill().Children(func() {
        ui.Column(c).FillWidth().Padding(12, 12, bottomInset, 12).Children(func() { renderTable(c) })
    })
    ui.Box(c).Absolute().Left(12).Right(12).Bottom(12).AlignItems(ui.Center).
        DrawOver(func(_ *ui.Painter, r ui.Rect) {
            if r.H != barH {
                services.Invalidate()
            }
        }).
        Children(func() {
            c.Key("selection-bar")
            selectionbar.Bar(c, options).Bind(&barHandle)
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
		sourceFile: "selection_toolbar.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.selectionToolbarSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.selectionToolbarSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		},
	}
}
