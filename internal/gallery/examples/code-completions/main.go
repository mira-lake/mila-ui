package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const beforeCaret = `package main

import "fmt"

func main() {
	fmt.Pr`

const afterCaret = `("你好，世界")
}
`

type model struct {
	editor editor.State
	handle ui.Handle
}

func newModel() *model {
	buffer := editor.NewBuffer(beforeCaret + afterCaret)
	buffer.SetLanguage(editor.LanguageNamed("go"))
	m := &model{editor: editor.State{Buffer: buffer}}
	m.editor.Select(len(beforeCaret), len(beforeCaret))

	candidates := []editor.Completion{
		{Label: "Println", Kind: editor.CompletionFunction},
		{Label: "Printf", Kind: editor.CompletionFunction},
		{Label: "Print", Kind: editor.CompletionFunction},
	}
	// This host answers synchronously for the current caret and buffer.
	m.editor.OnCompletion = func(request editor.CompletionRequest) {
		m.editor.ShowCompletions(request.Offset-len(request.Prefix), candidates)
	}
	return m
}

func (m *model) view(c *ui.Context) {
	ui.Column(c).Fill().Padding(theme.SpaceGroup).Gap(theme.SpaceControl).Children(func() {
		codeeditor.CodeEditor(c.Key("source"), &m.editor, codeeditor.Options{
			Title:    "main.go",
			Height:   240,
			Controls: true,
		}).Bind(&m.handle)
		button.Button(c.Key("complete"), "Request completions", button.Options{}).AlignSelf(ui.Start).
			OnClick(func() {
				m.handle.Focus(c)
				m.editor.Run(editor.ShowCompletions)
			})
	})
}

func main() {
	m := newModel()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Custom code completions",
			Width:   600,
			Height:  420,
			Content: ui.View(m.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
