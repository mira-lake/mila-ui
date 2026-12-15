// Package listexamples contains canonical, compilable Mila UI information list and timeline usage examples.
package listexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Model holds host-owned state for information list and timeline examples.
type Model struct {
	List      list.State
	Selected  *ui.Signal[string]
	Activated *ui.Signal[string]
	Pinned    *ui.Signal[string]
	Expanded  *ui.Signal[bool]
}

// List01 demonstrates a compact bordered information list with selection and activation callbacks.
//
//mila:example List-01
func List01(model *Model) {
	// Retain model.List (list.State) and initialize model.Selected, model.Activated,
	// and model.Expanded on the owning model.
	items := []list.Item{
		{ID: "item-0", Title: "Design notes", Context: "docs/design", Icon: icons.FileText()},
		{ID: "item-1", Title: "Localized panel layout guide", Context: "guides/i18n", Icon: icons.Globe()},
		{ID: "item-2", Title: "Data import", Context: "services/import", Icon: icons.Database()},
		{ID: "item-3", Title: "Review history", Context: "reviews/layout", Icon: icons.GitCompare()},
	}
	list.List(&model.List, items, list.Options{
		Label:            prop.Str("Compact information list"),
		SelectedID:       model.Selected.Get,
		Bordered:         true,
		EmptyMessage:     prop.Str("No items yet"),
		Expanded:         model.Expanded.Get,
		OnExpandedChange: model.Expanded.Set,
		OnSelect:         model.Selected.Set,
		OnActivate:       model.Activated.Set,
	}).Style(style.MaxWidth(380))
}

// List02 demonstrates an information list with trailing metadata captions and independent per-row pin actions.
//
//mila:example List-02
func List02(model *Model) {
	// Retain model.List (list.State) and initialize model.Selected, model.Activated,
	// model.Pinned, and model.Expanded on the owning model.
	revisions := []string{"v2.4", "v1.8", "v3.1", "v1.5"}
	items := []list.Item{
		{ID: "item-0", Title: "Design notes", Context: "docs/design", Icon: icons.FileText()},
		{ID: "item-1", Title: "Localized panel layout guide", Context: "guides/i18n", Icon: icons.Globe()},
		{ID: "item-2", Title: "Data import", Context: "services/import", Icon: icons.Database()},
		{ID: "item-3", Title: "Review history", Context: "reviews/layout", Icon: icons.GitCompare()},
	}
	for i := range items {
		id, title, rev := items[i].ID, items[i].Title, revisions[i]
		items[i].Trailing = func() {
			tok := theme.TokensOf()
			ui.Text(rev).Style(
				style.FontSize(func() float32 { return tok.Get().Typography.Caption }),
				style.FontFeatures("tnum"),
				style.TextColor(style.Palette.TextMuted),
			)
		}
		items[i].Actions = func() {
			label := func() string {
				if model.Pinned.Get() == id {
					return "Unpin item · " + title
				}
				return "Pin item · " + title
			}
			palette := theme.TokensOf()
			toggle := func() {
				if model.Pinned.Peek() == id {
					model.Pinned.Set("")
				} else {
					model.Pinned.Set(id)
				}
			}
			button.IconButton(label, icons.Pin(), button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			}).Style(style.Dynamic(func() style.Attr {
				if model.Pinned.Get() == id {
					return style.TextColor(palette.Get().Brand.Primary)
				}
				return style.Of(
					style.TextColor(palette.Get().Text.Muted.Alpha(0.55)),
					style.Hover(style.TextColor(style.Palette.Text)),
					style.FocusVisible(style.TextColor(style.Palette.Text)),
				)
			})).OnClick(toggle).OnShortcut(0, ui.KeyEnter, toggle)
		}
	}
	list.List(&model.List, items, list.Options{
		Label:            prop.Str("Information list actions"),
		SelectedID:       model.Selected.Get,
		Bordered:         true,
		EmptyMessage:     prop.Str("No items yet"),
		Expanded:         model.Expanded.Get,
		OnExpandedChange: model.Expanded.Set,
		OnSelect:         model.Selected.Set,
		OnActivate:       model.Activated.Set,
	}).Style(style.MaxWidth(380))
}

// List03 demonstrates an expandable information list capped by a host-supplied Limit policy.
//
//mila:example List-03
func List03(model *Model) {
	// Retain model.List (list.State) and initialize model.Selected, model.Activated,
	// and model.Expanded on the owning model.
	// To locate a hidden item from an event handler, call:
	//   model.Expanded.Set(true)
	//   model.List.Reveal("item-7")
	items := []list.Item{
		{ID: "item-0", Title: "Design notes", Context: "docs/design", Time: "3m", Icon: icons.FileText()},
		{ID: "item-1", Title: "Localized panel layout guide", Context: "guides/i18n", Time: "6m", Icon: icons.Globe()},
		{ID: "item-2", Title: "Data import", Context: "services/import", Time: "9m", Icon: icons.Database()},
		{ID: "item-3", Title: "Review history", Context: "reviews/layout", Time: "12m", Icon: icons.GitCompare()},
		{ID: "item-4", Title: "Export assets", Context: "assets/export", Time: "15m", Icon: icons.Package()},
		{ID: "item-5", Title: "Verify layout", Context: "tests/layout", Time: "18m", Icon: icons.Layers()},
		{ID: "item-6", Title: "Organize icons", Context: "assets/icons", Time: "21m", Icon: icons.Images(), Disabled: true},
		{ID: "item-7", Title: "Release notes", Context: "releases/notes", Time: "24m", Icon: icons.BookOpen()},
	}
	list.List(&model.List, items, list.Options{
		Label:            prop.Str("Expandable information list"),
		SelectedID:       model.Selected.Get,
		Bordered:         true,
		Limit:            func() int { return 5 },
		EmptyMessage:     prop.Str("No items yet"),
		Expanded:         model.Expanded.Get,
		OnExpandedChange: model.Expanded.Set,
		OnSelect:         model.Selected.Set,
		OnActivate:       model.Activated.Set,
	}).Style(style.MaxWidth(380))
}

// Timeline01 demonstrates a compact timeline rail with timestamps and per-row pin actions.
//
//mila:example Timeline-01
func Timeline01(model *Model) {
	// Retain model.List (list.State) and initialize model.Selected, model.Activated,
	// model.Pinned, and model.Expanded on the owning model.
	items := []list.Item{
		{ID: "item-0", Title: "Design notes", Context: "docs/design", Time: "3m", Icon: icons.FileText()},
		{ID: "item-1", Title: "Localized panel layout guide", Context: "guides/i18n", Time: "6m", Icon: icons.Globe()},
		{ID: "item-2", Title: "Data import", Context: "services/import", Time: "9m", Icon: icons.Database()},
		{ID: "item-3", Title: "Review history", Context: "reviews/layout", Time: "12m", Icon: icons.GitCompare()},
	}
	for i := range items {
		id, title := items[i].ID, items[i].Title
		items[i].Actions = func() {
			label := func() string {
				if model.Pinned.Get() == id {
					return "Unpin item · " + title
				}
				return "Pin item · " + title
			}
			palette := theme.TokensOf()
			toggle := func() {
				if model.Pinned.Peek() == id {
					model.Pinned.Set("")
				} else {
					model.Pinned.Set(id)
				}
			}
			button.IconButton(label, icons.Pin(), button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			}).Style(style.Dynamic(func() style.Attr {
				if model.Pinned.Get() == id {
					return style.TextColor(palette.Get().Brand.Primary)
				}
				return style.Of(
					style.TextColor(palette.Get().Text.Muted.Alpha(0.55)),
					style.Hover(style.TextColor(style.Palette.Text)),
					style.FocusVisible(style.TextColor(style.Palette.Text)),
				)
			})).OnClick(toggle).OnShortcut(0, ui.KeyEnter, toggle)
		}
	}
	list.List(&model.List, items, list.Options{
		Label:            prop.Str("Compact timeline"),
		SelectedID:       model.Selected.Get,
		Timeline:         true,
		EmptyMessage:     prop.Str("No items yet"),
		Expanded:         model.Expanded.Get,
		OnExpandedChange: model.Expanded.Set,
		OnSelect:         model.Selected.Set,
		OnActivate:       model.Activated.Set,
	}).Style(style.MaxWidth(380))
}
