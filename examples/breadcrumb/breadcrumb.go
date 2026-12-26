// Package breadcrumbexamples contains canonical, compilable Mila UI breadcrumb usage examples.
package breadcrumbexamples

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/breadcrumb"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Breadcrumb01 demonstrates a basic three-level breadcrumb trail backed by a local router.
//
//mila:example Breadcrumb-01
func Breadcrumb01() {
	router := ui.NewRouter("/components/breadcrumb")
	router.Transition = ui.PageNone

	items := func() []breadcrumb.Item {
		switch router.Path() {
		case "/":
			return []breadcrumb.Item{
				{ID: "home", Label: "Home"},
			}
		case "/components":
			return []breadcrumb.Item{
				{ID: "home", Label: "Home", URL: "/"},
				{ID: "components", Label: "Components"},
			}
		default:
			return []breadcrumb.Item{
				{ID: "home", Label: "Home", URL: "/"},
				{ID: "components", Label: "Components", URL: "/components"},
				{ID: "current", Label: "Breadcrumb"},
			}
		}
	}

	breadcrumb.Breadcrumb(items, breadcrumb.Options{
		Label:  prop.Str("Page path"),
		Router: router,
	})
	ui.Text(func() string { return "Current path: " + router.Path() }).Role(ui.RoleStatus)
}

// Breadcrumb02 demonstrates a breadcrumb trail with a custom separator string.
//
//mila:example Breadcrumb-02
func Breadcrumb02() {
	items := []breadcrumb.Item{
		{ID: "home", Label: "Home", URL: "https://github.com/mira-lake/mila-ui"},
		{ID: "components", Label: "Components", URL: "https://github.com/mira-lake/mila-ui/tree/main/ui"},
		{ID: "current", Label: "Breadcrumb"},
	}
	breadcrumb.Breadcrumb(items, breadcrumb.Options{
		Label:     prop.Str("Page path"),
		Separator: "·",
	})
}

// Breadcrumb03 demonstrates breadcrumb items paired with leading icons.
//
//mila:example Breadcrumb-03
func Breadcrumb03() {
	items := []breadcrumb.Item{
		{ID: "home", Label: "Home", URL: "https://github.com/mira-lake/mila-ui", Icon: icons.House()},
		{ID: "components", Label: "Components", URL: "https://github.com/mira-lake/mila-ui/tree/main/ui", Icon: icons.Boxes()},
		{ID: "current", Label: "Breadcrumb", Icon: icons.FileText()},
	}
	breadcrumb.Breadcrumb(items, breadcrumb.Options{
		Label: prop.Str("Page path"),
	})
}

// Breadcrumb04 demonstrates a breadcrumb segment with a sibling dropdown menu.
//
//mila:example Breadcrumb-04
func Breadcrumb04() {
	items := []breadcrumb.Item{
		{ID: "home", Label: "Home", URL: "https://github.com/mira-lake/mila-ui"},
		{
			ID:    "components",
			Label: "Components",
			URL:   "https://github.com/mira-lake/mila-ui/tree/main/ui",
			Children: []breadcrumb.Item{
				{ID: "source", Label: "Component source", URL: "https://github.com/mira-lake/mila-ui/tree/main/ui", Icon: icons.BookOpen()},
				{ID: "themes", Label: "Themes", URL: "https://github.com/mira-lake/mila-ui/blob/main/ui/theme/theme.go", Icon: icons.Palette()},
				{ID: "repository", Label: "Code repository", URL: "https://github.com/mira-lake/mila-ui", Icon: icons.GitBranch()},
			},
		},
		{ID: "current", Label: "Breadcrumb"},
	}
	breadcrumb.Breadcrumb(items, breadcrumb.Options{
		Label: prop.Str("Page path"),
	})
}

// Breadcrumb05 demonstrates collapsing a deep path to a bounded MaxItems count.
//
//mila:example Breadcrumb-05
func Breadcrumb05() {
	items := []breadcrumb.Item{
		{ID: "home", Label: "Home", URL: "https://github.com/mira-lake/mila-ui"},
		{ID: "workspace", Label: "Repository root", URL: "https://github.com/mira-lake/mila-ui/tree/main"},
		{ID: "design", Label: "Theme source (theme.go)", URL: "https://github.com/mira-lake/mila-ui/blob/main/ui/theme/theme.go"},
		{ID: "components", Label: "Component source", URL: "https://github.com/mira-lake/mila-ui/tree/main/ui"},
		{ID: "current", Label: "Breadcrumb"},
	}
	breadcrumb.Breadcrumb(items, breadcrumb.Options{
		Label:    prop.Str("Page path"),
		MaxItems: 3,
	})
}
