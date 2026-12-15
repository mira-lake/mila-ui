// Package searchresultsexamples contains canonical, compilable Mila UI search results usage examples.
package searchresultsexamples

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/searchresults"
)

// Workspace holds host-owned search state, source document, and preview reader.
type Workspace struct {
	Results  searchresults.State
	Document *searchresults.Document
	Reader   editor.State
	Open     func(searchresults.Result)
}

// NewWorkspace constructs a sample searchable workspace for SearchResults01.
func NewWorkspace(onOpen func(searchresults.Result)) *Workspace {
	doc := searchresults.NewDocument(
		"motion",
		"v1",
		"copy.go",
		"ui/motion/copy.go",
		"package motion\n// AnimateTo follows its target.\n",
	)
	return &Workspace{
		Document: doc,
		Reader: editor.State{
			Buffer:   editor.NewBuffer(doc.Text()),
			ReadOnly: true,
		},
		Open: onOpen,
	}
}

// SearchResults01 demonstrates a search results panel wired to a host query handler and read-only preview editor.
//
//mila:example SearchResults-01
func SearchResults01(model *Workspace, parentWidth float32) {
	// Retain model.Results (searchresults.State; call Close on teardown), model.Document, and read-only model.Reader.
	searchresults.Panel(&model.Results, searchresults.Options{
		Width:  parentWidth,
		OnOpen: model.Open,
		OnSearch: func(request searchresults.Request) {
			var hits []searchresults.Result
			for i, at := range searchresults.Find(model.Document.Text(), request.Query()) {
				hit, err := searchresults.NewResult(fmt.Sprintf("motion:%d", i), model.Document, at)
				if err == nil {
					hits = append(hits, hit)
				}
			}
			model.Results.Apply(request, searchresults.Batch{Results: hits, Complete: true})
		},
		Preview: func(p searchresults.Preview) ui.Element {
			p.OnReveal(func(hit searchresults.Result) {
				at := hit.Match()
				model.Reader.Select(at.Start, at.End)
				model.Reader.Refresh()
			})
			return codeeditor.CodeEditor(&model.Reader, codeeditor.Options{
				Title: prop.Str(model.Document.Title()),
			}).Style(style.Height(func() style.Length { return style.Px(p.Height() - 62) }))
		},
	})
}
