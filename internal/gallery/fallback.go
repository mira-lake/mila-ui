package gallery

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type galleryFilter struct{ query, category string }

func (s *State) currentFilter() galleryFilter {
	return galleryFilter{query: s.window.query.Get(), category: s.window.category.Get()}
}

func (s *State) fallbackSearch(placeholder string) {
	query := s.window.query
	field := input.Input(query, input.Options{Label: func() string { return galleryText(s.locale, "shellSearchLabel") }, Placeholder: prop.Str(placeholder)})
	field.OnChange(func() { s.Query = query.Peek() })
}

func (s *State) fallbackCategorySelect() {
	options := make([]picker.SelectOption, 0, len(catalogCategories)+1)
	for _, cat := range append([]string{"全部分类"}, catalogCategories...) {
		options = append(options, picker.SelectOption{ID: cat, Label: catalogCategoryLabel(s.locale, cat)})
	}
	category := s.window.category
	selected := func() string {
		if id := category.Get(); id != "" {
			return id
		}
		return "全部分类"
	}
	choice := ui.NewSignal(ui.Untrack(selected))
	ui.Watch(selected, func(id, _ string) { choice.Set(id) })
	picker.Select(choice, options, picker.SelectOptions{
		Label: prop.Str(galleryText(s.locale, "shellCategoryFilter")),
		OnChange: func() {
			s.Category = choice.Peek()
			s.routeChanged()
		},
	}).Style(style.Width(style.Fill))
}

func (s *State) fallbackDirectory(narrow bool) {
	nav := ui.ScrollView().TrackScroll(s.NavScroll).Style(style.Gap(12))
	if narrow {
		nav.Style(style.Direction(style.Horizontal), style.Wrap(true), style.Padding(12, 20))
	} else {
		nav.Style(style.Width(208), style.Height(style.Fill), style.Padding(24, 20), style.BorderWidth(0, 1, 0, 0), style.BorderColor(style.Palette.Border.Alpha(.5)))
	}
	nav.Children(func() {
		label := galleryText(s.locale, "shellDirectory")
		if narrow {
			entries := Catalog()
			choices := make([]picker.SelectOption, len(entries))
			for i, e := range entries {
				choices[i] = picker.SelectOption{ID: strconv.Itoa(e.Index), Label: catalogLabel(e, e.Name)}
			}
			route := s.window.route
			page := ui.NewSignal(strconv.Itoa(route.Peek().page))
			ui.Watch(func() int { return route.Get().page }, func(index, _ int) { page.Set(strconv.Itoa(index)) })
			picker.Select(page, choices, picker.SelectOptions{Label: prop.Str(label), OnChange: func() {
				if i, err := strconv.Atoi(page.Peek()); err == nil {
					s.fallbackPage(i)
				}
			}}).Style(style.Width(style.Fill))
			return
		}
		ui.Text(label).Style(style.FontSize(12), paintutil.TertiaryText(theme.TokensOf()))
		s.fallbackSearch("")
		s.fallbackCategorySelect()
		route := s.window.route
		mount.KeyedAny(func() any { return s.currentFilter() }, func(raw any) {
			filter, _ := raw.(galleryFilter)
			for _, entry := range searchCatalogView(filter.query, filter.category) {
				entry := entry
				i := entry.Index
				ui.DynamicOn(func() button.Variant {
					if route.Get().page == i {
						return button.Neutral
					}
					return button.Quiet
				}, func(v button.Variant) {
					button.Button(catalogLabel(entry, entry.Name), button.Options{Style: button.Style{Variant: v}}).Key(fmt.Sprint("nav", i)).Style(style.Width(style.Fill), style.Justify(style.Start)).OnClick(func() { s.fallbackPage(i) })
				})
			}
		})
	})
}

// componentView builds the non-browser shell. Only a change in navigation
// layout replaces the sidebar. The document owns the page scroll position.
func (s *State) componentView() {
	w := s.window
	size := w.ctx.Size()
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background)).Children(func() {
		ui.DynamicOn(func() bool { return size.Get().Width < 720 }, func(narrow bool) {
			layout := ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Align(style.Stretch))
			pad, navWidth := float32(32), float32(208)
			if narrow {
				layout.Style(style.Direction(style.Vertical))
				pad, navWidth = 20, 0
			}
			layout.Children(func() {
				s.fallbackDirectory(narrow)
				type pageSize struct {
					page  int
					width float32
				}
				mount.KeyedAny(func() any {
					page := w.route.Get().page
					width := componentViewportWidth(page, size.Get().Width-navWidth, pad)
					return pageSize{page, width}
				}, func(raw any) {
					p, _ := raw.(pageSize)
					s.componentBody(p.width, pad, narrow)
				})
			})
		})
	})
}

func (s *State) componentBody(viewportWidth, pad float32, narrow bool) {
	entry := catalogEntry(s.Page)
	size := demoSize{max(float32(0), viewportWidth-2*pad), pad, narrow}
	var container ui.Element
	if entry.frame == scrollFrame {
		if entry.Index >= len(s.Scroll) {
			next := make([]*ui.ScrollState, entry.Index+1)
			copy(next, s.Scroll)
			s.Scroll = next
		}
		if s.Scroll[entry.Index] == nil {
			s.Scroll[entry.Index] = ui.NewScrollState()
		}
		container = ui.ScrollView().TrackScroll(s.Scroll[entry.Index]).Style(style.Padding(pad), style.Gap(28))
	} else {
		container = ui.Column().Style(style.MinHeight(0))
	}
	container.Key(fmt.Sprint("page", entry.Index)).Style(style.Grow(1), style.MinWidth(0), style.MaxWidth(viewportWidth)).Children(func() {
		if entry.frame == insetFrame {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(pad)).Children(func() { entry.render(s, size) })
			return
		}
		entry.render(s, size)
		if entry.frame == scrollFrame {
			ui.Text(galleryText(s.locale, "shellFallbackFooter")).Style(style.FontSize(12), paintutil.TertiaryText(theme.TokensOf()))
		}
	})
}

func (s *State) foundation() {
	width := ui.Current().Size().Peek().Width
	for _, section := range s.designFoundationSections() {
		ui.Column().Key(section.ID).Style(style.Width(style.Fill), style.Gap(theme.SpaceControl)).Children(func() {
			ui.Text(section.Title).Style(theme.Style(func(t *theme.Tokens) style.Attr { return style.FontSize(t.Typography.Section) }), style.FontWeight(600))
			section.Body(width)
		})
	}
}
