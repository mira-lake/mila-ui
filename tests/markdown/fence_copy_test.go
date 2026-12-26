package markdown_test

import (
	"errors"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

var registerGermanFenceCatalogOnce sync.Once

func ensureGermanFenceCatalog(t *testing.T) {
	t.Helper()
	registerGermanFenceCatalogOnce.Do(func() {
		catalog, err := i18n.NewCatalog(fstest.MapFS{
			"en.json": {Data: []byte(`{}`)},
			"de.json": {Data: []byte(`{"mygo.copyCode":"Block exportieren","mygo.copy":"Exportieren","mygo.copied":"Exportiert"}`)},
		}, "en")
		if err != nil {
			panic(err)
		}
		i18n.Register(catalog)
	})
}

func TestMarkdownFenceUsesNativeCopyLabels(t *testing.T) {
	ensureGermanFenceCatalog(t)
	for _, tc := range []struct{ locale, action, idle, copied string }{
		{"ja", "コードをコピー", "コピー", "コピーしました"},
		{"de", "Block exportieren", "Exportieren", "Exportiert"},
		{"zh-Hant", "Copy code", "Copy", "Copied"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			var state markdown.State
			h := testkit.New(t, func() {
				ui.Button("Keep focus")
				markdown.Reader(&state, "```go\nrun()\n```\n", markdown.MarkdownReaderOptions{CopyCode: true})
			}, testkit.WithSize(540, 320))
			h.SetLocale(tc.locale)
			h.Frame()

			if _, ok := h.Find(tc.idle); !ok {
				t.Fatalf("missing fence caption %q in %q", tc.idle, h.Texts())
			}
			h.MustClick("Keep focus")
			h.MustClick(tc.action)
			if !h.Focused("Keep focus") {
				t.Fatal("pointer copy moved focus from the preceding control")
			}
			if _, ok := h.Find(tc.copied); !ok || h.Clipboard() != "run()\n" {
				t.Fatalf("fence copy: clipboard %q, feedback %q", h.Clipboard(), h.Texts())
			}
		})
	}
}

func TestMarkdownFenceKeyboardCopy(t *testing.T) {
	var state markdown.State
	h := testkit.New(t, func() {
		markdown.Reader(&state, "```go\nrun()\n```\n", markdown.MarkdownReaderOptions{CopyCode: true})
	}, testkit.WithSize(540, 320))
	h.SetLocale("en")
	h.Frame()

	for i := 0; i < 6 && !h.Focused("Copy code"); i++ {
		h.Key(0, ui.KeyTab)
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		if !h.Focused("Copy code") {
			t.Fatal("keyboard focus did not stay on the fence button")
		}
		h.SetClipboard("previous")
		h.Key(0, key)
		if h.Clipboard() != "run()\n" || !h.HasText("Copied") {
			t.Fatalf("key %v: clipboard %q, feedback %q", key, h.Clipboard(), h.Texts())
		}
	}
}

func TestMarkdownFenceAccessibleLabelFollowsLocale(t *testing.T) {
	var state markdown.State
	const source = "```go\nrun()\n```\n\n```\nplain\n```\n"
	h := testkit.New(t, func() {
		markdown.Reader(&state, source, markdown.MarkdownReaderOptions{})
	}, testkit.WithSize(540, 320))
	for _, tc := range []struct{ locale, tagged, untagged string }{
		{"zh-Hans", "代码，go", "代码"},
		{"en", "Code, go", "Code"},
	} {
		h.SetLocale(tc.locale)
		h.Frame()
		for _, label := range []string{tc.tagged, tc.untagged} {
			if _, ok := h.AccessByRole(ui.RoleGroup, label); !ok {
				t.Errorf("%s: missing code group %q", tc.locale, label)
			}
		}
	}
}

func TestReaderFenceCopyReceiptAcrossStreamAndRemount(t *testing.T) {
	var state markdown.State
	state.Native.Reveal = &nativemd.Reveal{Unit: nativemd.AtOnce, Fade: -1}
	sourceSig := ui.NewSignal("```go\r\n\twork()  \r\n")
	streamingSig := ui.NewSignal(true)
	copyCodeSig := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.DynamicOn(copyCodeSig.Get, func(copyCode bool) {
			markdown.Reader(&state, sourceSig, markdown.MarkdownReaderOptions{
				CopyCode:  copyCode,
				Streaming: streamingSig.Get,
			})
		})
	}, testkit.WithSize(540, 320))
	h.SetLocale("ja")
	h.Frame()
	h.SetClipboard("previous")

	const action, failed, copied = "コードをコピー", "コピーに失敗しました", "コピーしました"
	a := h.MustAccessByRole(ui.RoleButton, action)
	if !a.Disabled {
		t.Fatal("unfinished fence allowed copying")
	}
	h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	if h.Clipboard() != "previous" {
		t.Fatal("unfinished fence changed the clipboard")
	}

	sourceSig.Set(sourceSig.Peek() + "```\r\n")
	h.Frame()
	h.FailClipboard(errors.New("write refused"))
	h.MustClick(action)
	if h.Clipboard() != "previous" || !h.HasText(failed) || h.HasText(copied) {
		t.Fatalf("refusal: clipboard %q, feedback %q", h.Clipboard(), h.Texts())
	}
	h.FailClipboard(nil)
	h.MustClick(action)
	if h.Clipboard() != "\twork()  \n" || !h.HasText(copied) || h.HasText(failed) {
		t.Fatalf("retry: clipboard %q, feedback %q", h.Clipboard(), h.Texts())
	}

	sourceSig.Set(sourceSig.Peek() + "\r\nnext paragraph\r\n")
	h.Frame()
	streamingSig.Set(false)
	h.Frame()
	if !h.HasText(copied) {
		t.Fatal("appending prose and finishing the stream lost the closed fence's receipt")
	}

	copyCodeSig.Set(false)
	h.Frame()
	if _, ok := h.Find(action); ok || !h.HasText("work()") {
		t.Fatal("disabling CopyCode should remove the action and keep the body")
	}
	copyCodeSig.Set(true)
	h.Frame()
	if _, ok := h.Find(action); !ok || h.HasText(copied) || h.HasText(failed) {
		t.Fatal("remounted action inherited a receipt")
	}

	h.FailClipboard(errors.New("write refused"))
	h.MustClick(action)
	h.Advance(2 * time.Second)
	if _, ok := h.Find("コピー"); !ok || h.HasText(failed) {
		t.Fatal("refusal did not return to the idle caption after two seconds")
	}
}

func TestFenceFeedbackDocumentLifetime(t *testing.T) {
	for _, next := range []string{"# B\n\n~~~go\nrun()\n~~~\n", "# A\n\n~~~go\nrun()\n"} {
		var st markdown.State
		src := ui.NewSignal("# A\n\n~~~go\nrun()\n~~~\n")
		h := testkit.New(t, func() { markdown.Reader(&st, src, markdown.MarkdownReaderOptions{CopyCode: true}) }, testkit.WithSize(500, 300))
		h.SetLocale("en")
		h.SettleFrames(2)
		h.MustClick("Copy code")
		src.Set(src.Peek() + "\nmore")
		h.Frame()
		if !h.HasText("Copied") {
			t.Fatal("append retired feedback")
		}
		src.Set(next)
		h.SettleFrames(2)
		if h.HasText("Copied") || h.Timers() != 0 {
			t.Errorf("retained copy feedback %q timers=%d", h.Texts(), h.Timers())
		}
	}
}
