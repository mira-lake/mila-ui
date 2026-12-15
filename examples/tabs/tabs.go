// Package tabsexamples contains canonical, compilable Mila UI tabs usage examples.
package tabsexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

// Page represents one host-owned tab page with a retained draft signal.
type Page struct {
	ID          string
	Label       string
	Description string
	Draft       *ui.Signal[string]
	Icon        *ui.SVG
}

// Model holds host-owned tab pages, active selection, and structural mutation handlers.
type Model struct {
	Pages        *ui.Signal[[]Page]
	SelectedID   *ui.Signal[string]
	RequestClose func(string)
	AddPage      func()
	MovePage     func(id string, toIndex int)
}

// Tabs01 demonstrates basic line tabs preserving per-page editor state across updates.
//
//mila:example Tabs-01
func Tabs01(model *Model) {
	// model.Pages holds pages with stable IDs and a Draft signal per editor.
	// Bind the body to the latest page without replacing an existing editor.
	type pageView struct {
		description string
		draft       *ui.Signal[string]
	}
	pageByID := ui.NewMemoFunc(func() map[string]pageView {
		pages := model.Pages.Get()
		byID := make(map[string]pageView, len(pages))
		for _, page := range pages {
			byID[page.ID] = pageView{page.Description, page.Draft}
		}
		return byID
	}, nil)
	items := func() []tabs.Item {
		pages := model.Pages.Get()
		items := make([]tabs.Item, len(pages))
		for i, page := range pages {
			id := page.ID
			build := func() {
				ui.Text(func() string { return pageByID.Get()[id].description })
				ui.DynamicOn(func() *ui.Signal[string] { return pageByID.Get()[id].draft }, func(draft *ui.Signal[string]) {
					if draft != nil {
						input.Input(draft, input.Options{
							Label:       prop.Str("Page notes"),
							Placeholder: prop.Str("Type, switch pages, then return"),
						}).Style(style.Width(style.Fill))
					}
				})
			}
			items[i] = tabs.Item{ID: page.ID, Label: page.Label, Content: build}
		}
		return items
	}
	tabs.Tabs(model.SelectedID, items, tabs.Options{
		Label: prop.Str("Local content pages"),
	})
}

// Tabs02 demonstrates closable card tabs with host-controlled add and close handlers.
//
//mila:example Tabs-02
func Tabs02(model *Model) {
	// model.Pages holds pages with stable IDs and a Draft signal per editor.
	// Bind the body to the latest page without replacing an existing editor.
	type pageView struct {
		description string
		draft       *ui.Signal[string]
	}
	pageByID := ui.NewMemoFunc(func() map[string]pageView {
		pages := model.Pages.Get()
		byID := make(map[string]pageView, len(pages))
		for _, page := range pages {
			byID[page.ID] = pageView{page.Description, page.Draft}
		}
		return byID
	}, nil)
	items := func() []tabs.Item {
		pages := model.Pages.Get()
		items := make([]tabs.Item, len(pages))
		for i, page := range pages {
			id := page.ID
			build := func() {
				ui.Text(func() string { return pageByID.Get()[id].description })
				ui.DynamicOn(func() *ui.Signal[string] { return pageByID.Get()[id].draft }, func(draft *ui.Signal[string]) {
					if draft != nil {
						input.Input(draft, input.Options{
							Label:       prop.Str("Page notes"),
							Placeholder: prop.Str("Type, switch pages, then return"),
						}).Style(style.Width(style.Fill))
					}
				})
			}
			items[i] = tabs.Item{ID: page.ID, Label: page.Label, Content: build, Closable: true}
		}
		return items
	}
	tabs.Tabs(model.SelectedID, items, tabs.Options{
		Label:   prop.Str("Local content pages"),
		Variant: tabs.Card,
		OnClose: model.RequestClose, // Host removes an approved page by original ID.
		OnAdd:   model.AddPage,      // Host appends a fresh ID and selects it.
	})
}

// Tabs03 demonstrates draggable deck tabs with icons, close, add, and reorder handlers.
//
//mila:example Tabs-03
func Tabs03(model *Model) {
	// model.Pages holds pages with stable IDs and a Draft signal per editor.
	// Bind the body to the latest page without replacing an existing editor.
	type pageView struct {
		description string
		draft       *ui.Signal[string]
	}
	pageByID := ui.NewMemoFunc(func() map[string]pageView {
		pages := model.Pages.Get()
		byID := make(map[string]pageView, len(pages))
		for _, page := range pages {
			byID[page.ID] = pageView{page.Description, page.Draft}
		}
		return byID
	}, nil)
	items := func() []tabs.Item {
		pages := model.Pages.Get()
		items := make([]tabs.Item, len(pages))
		for i, page := range pages {
			id := page.ID
			build := func() {
				ui.Text(func() string { return pageByID.Get()[id].description })
				ui.DynamicOn(func() *ui.Signal[string] { return pageByID.Get()[id].draft }, func(draft *ui.Signal[string]) {
					if draft != nil {
						input.Input(draft, input.Options{
							Label:       prop.Str("Page notes"),
							Placeholder: prop.Str("Type, switch pages, then return"),
						}).Style(style.Width(style.Fill))
					}
				})
			}
			items[i] = tabs.Item{ID: page.ID, Label: page.Label, Icon: page.Icon, Content: build, Closable: true}
		}
		return items
	}
	tabs.Tabs(model.SelectedID, items, tabs.Options{
		Label:     prop.Str("Local content pages"),
		Variant:   tabs.Deck,
		OnClose:   model.RequestClose, // Host removes an approved page by original ID.
		OnAdd:     model.AddPage,      // Host appends a fresh ID and selects it.
		OnReorder: model.MovePage,     // Host moves page ID to toIndex, keeping drafts and undo.
	})
}

// Tabs04 demonstrates plucked-underline tabs bound to host pages.
//
//mila:example Tabs-04
func Tabs04(model *Model) {
	// model.Pages holds pages with stable IDs and a Draft signal per editor.
	// Bind the body to the latest page without replacing an existing editor.
	type pageView struct {
		description string
		draft       *ui.Signal[string]
	}
	pageByID := ui.NewMemoFunc(func() map[string]pageView {
		pages := model.Pages.Get()
		byID := make(map[string]pageView, len(pages))
		for _, page := range pages {
			byID[page.ID] = pageView{page.Description, page.Draft}
		}
		return byID
	}, nil)
	items := func() []tabs.Item {
		pages := model.Pages.Get()
		items := make([]tabs.Item, len(pages))
		for i, page := range pages {
			id := page.ID
			build := func() {
				ui.Text(func() string { return pageByID.Get()[id].description })
				ui.DynamicOn(func() *ui.Signal[string] { return pageByID.Get()[id].draft }, func(draft *ui.Signal[string]) {
					if draft != nil {
						input.Input(draft, input.Options{
							Label:       prop.Str("Page notes"),
							Placeholder: prop.Str("Type, switch pages, then return"),
						}).Style(style.Width(style.Fill))
					}
				})
			}
			items[i] = tabs.Item{ID: page.ID, Label: page.Label, Content: build}
		}
		return items
	}
	tabs.Tabs(model.SelectedID, items, tabs.Options{
		Label:   prop.Str("Local content pages"),
		Variant: tabs.Plucked,
	})
}
