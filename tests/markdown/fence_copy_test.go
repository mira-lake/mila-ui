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
		{"zh-Hant", "Copy code", "Copy", "Copied"}, // language pack not linked
	} {
		t.Run(tc.locale, func(t *testing.T) {
			var state markdown.State
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Button(c, "Keep focus")
				markdown.MarkdownReader(c, &state, "```go\nrun()\n```\n", markdown.MarkdownReaderOptions{CopyCode: true})
			}, 540, 320)
			tt.SetLocale(tc.locale)
			if _, ok := tt.Find(tc.idle); !ok {
				t.Fatalf("missing fence caption %q in %q", tc.idle, tt.Texts())
			}
			if err := tt.Click("Keep focus"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click(tc.action); err != nil {
				t.Fatal(err)
			}
			if !tt.Focused("Keep focus") {
				t.Fatal("pointer copy moved focus from the preceding control")
			}
			if _, ok := tt.Find(tc.copied); !ok || tt.Clipboard() != "run()\n" {
				t.Fatalf("fence copy: clipboard %q, feedback %q", tt.Clipboard(), tt.Texts())
			}
		})
	}
}

func TestMarkdownFenceKeyboardCopy(t *testing.T) {
	var state markdown.State
	tt := ui.NewTester(func(c *ui.Context) {
		markdown.MarkdownReader(c, &state, "```go\nrun()\n```\n", markdown.MarkdownReaderOptions{CopyCode: true})
	}, 540, 320)
	tt.SetLocale("en")
	for i := 0; i < 4 && !tt.Focused("Copy code"); i++ {
		tt.Key(0, ui.KeyTab)
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		if !tt.Focused("Copy code") {
			t.Fatal("keyboard focus did not stay on the fence button")
		}
		tt.SetClipboard("previous")
		tt.Key(0, key)
		if tt.Clipboard() != "run()\n" || !tt.HasText("Copied") {
			t.Fatalf("key %v: clipboard %q, feedback %q", key, tt.Clipboard(), tt.Texts())
		}
	}
}

func TestMarkdownFenceAccessibleLabelFollowsLocale(t *testing.T) {
	var state markdown.State
	const source = "```go\nrun()\n```\n\n```\nplain\n```\n"
	tt := ui.NewTester(func(c *ui.Context) {
		markdown.MarkdownReader(c, &state, source, markdown.MarkdownReaderOptions{})
	}, 540, 320)
	for _, tc := range []struct{ locale, tagged, untagged string }{
		{"zh-Hans", "代码，go", "代码"},
		{"en", "Code, go", "Code"},
	} {
		tt.SetLocale(tc.locale)
		for _, label := range []string{tc.tagged, tc.untagged} {
			if _, ok := tt.AccessByRole(ui.RoleGroup, label); !ok {
				t.Errorf("%s: missing code group %q", tc.locale, label)
			}
		}
	}
}
