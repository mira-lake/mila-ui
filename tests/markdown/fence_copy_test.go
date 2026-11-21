package markdown_test

import (
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/i18n"
	_ "github.com/egoist/mygo/locales/ja"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestMarkdownFenceUsesNativeCopyLabels(t *testing.T) {
	catalog, err := i18n.NewCatalog(fstest.MapFS{
		"en.json": {Data: []byte(`{}`)},
		"de.json": {Data: []byte(`{"mygo.copyCode":"Block exportieren","mygo.copy":"Exportieren","mygo.copied":"Exportiert"}`)},
	}, "en")
	if err != nil {
		t.Fatal(err)
	}
	i18n.Register(catalog)
	for _, tc := range []struct{ locale, action, idle, copied string }{
		{"ja", "コードをコピー", "コピー", "コピーしました"},
		{"de", "Block exportieren", "Exportieren", "Exportiert"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			var state markdown.MarkdownState
			tt := ui.NewTester(func(c *ui.Context) {
				markdown.MarkdownReader(c, &state, "```go\nrun()\n```\n", markdown.MarkdownReaderOptions{CopyCode: true})
			}, 540, 320)
			tt.SetLocale(tc.locale)
			if _, ok := tt.Find(tc.idle); !ok {
				t.Fatalf("missing fence caption %q in %q", tc.idle, tt.Texts())
			}
			if err := tt.Click(tc.action); err != nil {
				t.Fatal(err)
			}
			if _, ok := tt.Find(tc.copied); !ok || tt.Clipboard() != "run()\n" {
				t.Fatalf("fence copy: clipboard %q, feedback %q", tt.Clipboard(), tt.Texts())
			}
		})
	}
}
