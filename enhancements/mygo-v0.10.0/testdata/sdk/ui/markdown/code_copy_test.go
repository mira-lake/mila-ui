package markdown_test

import (
	"errors"
	"testing"
	"testing/fstest"
	"time"

	"github.com/egoist/mygo/i18n"
	_ "github.com/egoist/mygo/locales/ja"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

func TestFenceCopyReceipt(t *testing.T) {
	host, err := i18n.NewCatalog(fstest.MapFS{
		"en.json": {Data: []byte(`{}`)},
		"de.json": {Data: []byte(`{"mygo.copyCode":"Code exportieren","mygo.copy":"Exportieren","mygo.copied":"Exportiert","mygo.copyFailed":"Export fehlgeschlagen"}`)},
	}, "en")
	if err != nil {
		t.Fatal(err)
	}
	i18n.Register(host)

	for _, tc := range []struct{ locale, action, idle, failed, copied string }{
		{"ja", "コードをコピー", "コピー", "コピーに失敗しました", "コピーしました"},
		{"de", "Code exportieren", "Exportieren", "Export fehlgeschlagen", "Exportiert"},
		{"zh-Hant", "Copy code", "Copy", "Copy failed", "Copied"}, // pack not linked
	} {
		t.Run(tc.locale, func(t *testing.T) {
			const source = "```go\r\n\twork()  \r\n```\r\n"
			tt := ui.NewTester(func(c *ui.Context) { markdown.View(c, source, nil) }, 420, 280)
			tt.SetLocale(tc.locale)
			tt.SetClipboard("previous")
			tt.FailClipboard(errors.New("write refused"))
			if _, ok := tt.Find(tc.idle); !ok {
				t.Fatalf("missing %q in %q", tc.idle, tt.Texts())
			}
			if err := tt.Click(tc.action); err != nil {
				t.Fatal(err)
			}
			if tt.Clipboard() != "previous" || !tt.HasText(tc.failed) || tt.HasText(tc.copied) {
				t.Fatalf("refusal: clipboard %q, feedback %q", tt.Clipboard(), tt.Texts())
			}
			tt.FailClipboard(nil)
			if err := tt.Click(tc.action); err != nil {
				t.Fatal(err)
			}
			if tt.Clipboard() != "\twork()  \n" || !tt.HasText(tc.copied) || tt.HasText(tc.failed) {
				t.Fatalf("retry: clipboard %q, feedback %q", tt.Clipboard(), tt.Texts())
			}
			tt.Advance(1999 * time.Millisecond)
			if !tt.HasText(tc.copied) {
				t.Fatal("success expired early")
			}
			tt.Advance(time.Millisecond)
			if _, ok := tt.Find(tc.idle); !ok || tt.HasText(tc.copied) {
				t.Fatal("feedback did not expire")
			}
		})
	}
}
