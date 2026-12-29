// Package tableofcontentsexamples contains canonical, compilable Mila UI table of contents usage examples.
package tableofcontentsexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
)

// Model holds host-owned Markdown reader and directory navigation states.
type Model struct {
	Reader    markdown.State
	Directory tableofcontents.State
}

// Close releases retained reader and table of contents resources on permanent retirement.
func (m *Model) Close() {
	m.Reader.Reset()
	m.Directory.Reset()
}

// TableOfContents01 demonstrates a live table of contents synchronized with a scrolling Markdown reader.
//
//mila:example TableOfContents-01
func TableOfContents01(model *Model, source string) {
	// Retain model.Reader (markdown.State) and model.Directory (tableofcontents.State)
	// on the window model, and call Reset() on both when clearing the view.
	root := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	narrow := ui.NewMemo(func() bool {
		w := root.Size().Get().Width
		return w > 0 && w < 480
	})
	items := ui.NewMemoFunc(func() []tableofcontents.Item {
		var list []tableofcontents.Item
		for _, h := range model.Reader.Headings() {
			if h.Level >= 2 {
				list = append(list, tableofcontents.Item{
					ID: h.ID, Label: h.Label, Level: h.Level - 1, Position: h.Position,
				})
			}
		}
		return list
	}, nil)
	scroll := model.Reader.Scroll()
	reading := ui.NewMemo(func() tableofcontents.Reading {
		return tableofcontents.Reading{
			Y: scroll.Y(), Max: scroll.MaxY(), Height: 460, Offset: 20,
			ActiveID: model.Reader.NavigationHeading(),
		}
	})
	drawNav := func(h float32, w style.Length) {
		ui.Column().Style(style.Width(w), style.NoShrink(true)).Children(func() {
			tableofcontents.Navigation(&model.Directory, items.Get, reading.Get, tableofcontents.Options{
				Label:      prop.Str("Table of contents"),
				Height:     h,
				OnNavigate: func(id string) { model.Reader.ScrollToHeading(id, 20) },
			})
		})
	}
	drawReader := func() {
		markdown.Reader(&model.Reader, source, markdown.ReaderOptions{
			Height:        460,
			TrackHeadings: true,
		})
	}
	root.Children(func() {
		ui.DynamicOn(narrow.Get, func(stacked bool) {
			if stacked {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(16)).Children(func() {
					drawNav(160, style.Fill)
					drawReader()
				})
				return
			}
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(24)).Children(func() {
				ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0)).Children(drawReader)
				drawNav(370, style.Px(180))
			})
		})
	})
}
