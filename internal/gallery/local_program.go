package gallery

import (
	_ "embed"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

//go:embed examples/searchable-select/main.go
var searchableSelectProgram string

//go:embed examples/code-completions/main.go
var codeCompletionsProgram string

func (s *State) localProgramSection(source string) documentSection {
	const id = "local-program"
	return documentSection{
		ID: id, Title: galleryText(s.locale, "localProgramTitle"),
		Body: func(c *ui.Context, _ float32) {
			ui.Text(c, galleryText(c.Locale(), "localProgramHelp")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6)
			s.documentCode(c, id, galleryText(c.Locale(), "localProgramTitle"), source)
		},
	}
}
