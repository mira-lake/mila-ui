package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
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

func (m *model) view() {
	ui.Column().
		Style(s.Size(s.Fill, s.Fill), s.Padding(theme.SpaceGroup), s.Gap(theme.SpaceControl)).
		Children(func() {
			input := codeeditor.CodeEditor(&m.editor, codeeditor.Options{
				Title:    prop.Str("main.go"),
				Height:   240,
				Controls: true,
			})
			button.Button("Request completions", button.Options{}).
				Style(s.AlignSelf(s.Start)).
				OnClick(func() {
					input.Focus()
					m.editor.Run(editor.ShowCompletions)
				})
		})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Custom code completions",
			Width:   600,
			Height:  420,
			Content: ui.View(newModel().view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
