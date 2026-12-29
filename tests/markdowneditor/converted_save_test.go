package markdowneditor_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdowneditor"
)

func TestRichSaveAfterConvertingBareCR(t *testing.T) {
	const header = "---\ntitle: Demo\n---\n"

	for _, tc := range []struct {
		raw, front, body string
	}{
		{"---\ntitle: Demo\r---\nBody\n", header, "Body\n"},
		{"abc\r", "", "abc\n"},
	} {
		var s markdowneditor.State
		var saved []string
		s.SetMarkdown(tc.raw)

		h := testkit.New(t, func() {
			markdowneditor.MarkdownEditor(&s, markdowneditor.Options{
				OnSave: func(md string) {
					saved = append(saved, md)
				},
			})
		}, testkit.WithSize(980, 500))
		h.SetLocale("en")

		h.MustClick("Source")
		s.SourceState().Buffer.SetLineEnding("\n")
		h.Frame()

		if s.Markdown() != tc.front+tc.body ||
			s.Frontmatter() != tc.front {
			t.Fatalf("source=%q header=%q",
				s.Markdown(), s.Frontmatter())
		}

		h.MustClick("Rich")
		h.MustFocus("Markdown editor")
		h.Key(ui.Cmd, ui.KeyHome)
		h.Type("X")
		h.Key(ui.Cmd, ui.KeyS)

		if len(saved) != 1 ||
			saved[0] != tc.front+"X"+tc.body {
			t.Errorf("raw=%q rich header=%q saved=%q",
				tc.raw, s.Frontmatter(), saved)
		}
	}
}
