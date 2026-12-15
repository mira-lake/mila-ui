// Package linkexamples contains canonical, compilable Mila UI link usage examples.
package linkexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/link"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Link01 demonstrates a standard underlined hyperlink.
//
//mila:example Link-01
func Link01() {
	link.Link("View project repository", "https://github.com/mira-lake/mila-ui", link.Options{
		Underline: true,
	})
}

// Link02 demonstrates an inline hyperlink flowing naturally inside rich text.
//
//mila:example Link-02
func Link02() {
	tokens := theme.TokensOf()
	ui.RichText(func() {
		ui.Text("Before using a component, read the ")
		link.Link("project guide", "https://github.com/mira-lake/mila-ui", link.Options{
			Underline: true,
		})
		ui.Text(" to learn how the components work and choose a form that fits your task.")
	}).Style(
		style.Width(style.Fill),
		style.MinWidth(0),
		style.FontSize(func() float32 { return tokens.Get().Typography.Body }),
		style.LineHeight(1.7),
	)
}

// Link03 demonstrates a hyperlink with a leading icon and external destination marker.
//
//mila:example Link-03
func Link03() {
	link.Link("View project repository", "https://github.com/mira-lake/mila-ui", link.Options{
		Underline: true,
		Icon:      icons.BookOpen,
		External:  true,
	})
}
