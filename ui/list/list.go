package list

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Options separates inspection selection, activation and local expansion.
// SelectedID is caller-controlled. Native row clicks and keyboard navigation
// request OnSelect; title clicks, Enter and native double-click submission
// request OnActivate. Merely focusing a list never activates an object.
// An absent SelectedID renders no selection without rewriting caller data.
// Limit <= 0 shows all supplied items; a positive Limit shows a finite window
// while Expanded is false. MoreLabel and LessLabel are caller-localized labels
// for the independent native expansion button. Counts refer only to items
// supplied here. The window is not a loading, pagination or virtualization API.
type Options struct {
	Label, SelectedID, EmptyMessage string
	Disabled, Timeline              bool
	Limit                           int
	Expanded                        bool
	MoreLabel, LessLabel            string
	TrailingWidth, ActionsWidth     float32
	OnSelect, OnActivate            func(string)
	OnExpandedChange                func(bool)
}

// List composes compact rows in a native MyGo List with stable original keys.
// Supply a retained State for each instance and a stable c.Key before mounting.
// The default height fits the visible rows; set Height on the returned column
// for a bounded scrolling viewport. All slots finish within the current build.
func List(c *ui.Context, state *State, items []Item, o Options) ui.Element {
	if state == nil {
		panic("list: a retained State is required")
	}
	count := len(items)
	if o.Limit > 0 && !o.Expanded {
		count = min(count, o.Limit)
	}
	state.cursor = -1
	for i := range count {
		if items[i].ID == o.SelectedID {
			state.cursor = i
			break
		}
	}
	if state.reveal != "" {
		found := false
		for i, item := range items {
			if item.ID == state.reveal {
				found = true
				if i < count {
					state.native.ScrollIntoView(i)
					state.reveal = ""
				}
				break
			}
		}
		if !found {
			state.reveal = ""
		}
	}
	state.native.Selected = &state.cursor
	state.native.Label = func(i int) string { return items[i].Title }
	root := ui.Column(c).FillWidth().MinWidth(0).Disabled(o.Disabled)
	root.Children(func() {
		if count == 0 {
			ui.Text(c, o.EmptyMessage).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).Role(ui.RoleStatus).Padding(6)
		} else {
			c.Key("items")
			native := ui.List(c, &state.native, count).Label(o.Label).FillWidth().MinWidth(0).
				Height(float32(count) * 32).MinHeight(0).Grow(1).
				ItemKey(func(i int) any { return items[i].ID })
			native.Rows(func(r ui.ListRow) {
				item := items[r.Index]
				var activate func()
				if o.OnActivate != nil {
					activate = func() {
						if !o.Disabled && !item.Disabled {
							o.OnActivate(item.ID)
						}
					}
				}
				Row(r.Context, item, RowOptions{Disabled: o.Disabled, Timeline: o.Timeline, First: r.Index == 0, Last: r.Index == count-1,
					TrailingWidth: o.TrailingWidth, ActionsWidth: o.ActionsWidth, OnActivate: activate})
			})
			native.OnChange(func() {
				if state.cursor >= 0 && state.cursor < count && o.OnSelect != nil {
					o.OnSelect(items[state.cursor].ID)
				}
			}).OnSubmit(func() {
				if state.cursor >= 0 && state.cursor < count && !items[state.cursor].Disabled && o.OnActivate != nil {
					o.OnActivate(items[state.cursor].ID)
				}
			})
		}
		if o.Limit > 0 && len(items) > o.Limit {
			label := o.MoreLabel
			if o.Expanded {
				label = o.LessLabel
			}
			c.Key("expansion")
			button.Button(c, label, button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small, Disabled: o.OnExpandedChange == nil}}).
				FillWidth().Shrink(0).Expanded(o.Expanded).OnClick(func() {
				if o.OnExpandedChange != nil {
					o.OnExpandedChange(!o.Expanded)
				}
			})
		}
	})
	return root
}
