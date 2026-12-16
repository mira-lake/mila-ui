package markdown_test

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
)

func TestMarkdownReaderCopySourceFeedbackExpiresAtTwoSeconds(t *testing.T) {
	source := "# Original\n"
	state := &markdownui.State{}
	h := testkit.New(t, func() {
		markdownui.Reader(state, source, markdownui.MarkdownReaderOptions{CopySource: true})
	}, testkit.WithSize(620, 420))
	h.SetLocale("zh-Hans")
	h.Frame()

	h.MustClick("复制原始Markdown")
	if h.Clipboard() != source || !h.HasText("已复制原始Markdown") {
		t.Fatalf("copy did not preserve exact source and immediate feedback: clip=%q texts=%v", h.Clipboard(), h.Texts())
	}
	// Click already ends with one 16 ms frame, and Advance appends one trailing
	// 16 ms frame, so 1967 ms advances the simulated clock to 1999 ms total.
	h.Advance(1967 * time.Millisecond)
	if !h.HasText("已复制原始Markdown") {
		t.Fatal("copy confirmation expired before two seconds")
	}
	h.Advance(time.Millisecond)
	if h.HasText("已复制原始Markdown") {
		t.Fatal("copy confirmation remained at two seconds")
	}
}

func TestMarkdownReaderCopySourceFeedbackInvalidates(t *testing.T) {
	for _, scenario := range []string{"source-updated", "reader-replaced", "copy-disabled"} {
		t.Run(scenario, func(t *testing.T) {
			sourceSig := ui.NewSignal("# Original\n")
			stateSig := ui.NewSignal(&markdownui.State{})
			copySourceSig := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.DynamicOn(func() struct {
					st   *markdownui.State
					copy bool
				} {
					return struct {
						st   *markdownui.State
						copy bool
					}{stateSig.Get(), copySourceSig.Get()}
				}, func(cfg struct {
					st   *markdownui.State
					copy bool
				}) {
					markdownui.Reader(cfg.st, sourceSig, markdownui.MarkdownReaderOptions{
						CopySource: cfg.copy,
					})
				})
			}, testkit.WithSize(620, 420))
			h.SetLocale("zh-Hans")
			h.Frame()

			h.MustClick("复制原始Markdown")
			if !h.HasText("已复制原始Markdown") {
				t.Fatal("missing initial copied feedback")
			}
			switch scenario {
			case "source-updated":
				sourceSig.Set("# Replacement\n")
			case "reader-replaced":
				stateSig.Set(&markdownui.State{})
			case "copy-disabled":
				copySourceSig.Set(false)
			}
			h.Frame()
			if h.HasText("已复制原始Markdown") {
				t.Fatal("invalidated copy feedback remained visible")
			}
			if scenario == "copy-disabled" {
				if h.HasText("复制原始Markdown") {
					t.Fatal("disabled source copy retained its action")
				}
				copySourceSig.Set(true)
				h.Frame()
				if h.HasText("已复制原始Markdown") {
					t.Fatal("re-enabling source copy restored stale feedback")
				}
			}
			h.MustClick("复制原始Markdown")
			if h.Clipboard() != sourceSig.Peek() || !h.HasText("已复制原始Markdown") {
				t.Fatal("a real recopy did not use current source and fresh feedback")
			}
		})
	}
}

func TestMarkdownSourceCopyRefusalAndImmediateRetry(t *testing.T) {
	const source = "**Before**\r\n\r\n```go\r\n\tvalue := 42  \r\n```\r\n"
	var state markdownui.State
	h := testkit.New(t, func() {
		markdownui.Reader(&state, source, markdownui.MarkdownReaderOptions{CopySource: true})
	}, testkit.WithSize(620, 420))
	h.SetLocale("en")
	h.Frame()

	h.SetClipboard("previous")
	h.FailClipboard(errors.New("write refused"))
	h.MustClick("Copy original Markdown")
	if h.Clipboard() != "previous" || h.HasText("Original Markdown copied") || !h.HasText("Copy failed") {
		t.Fatalf("refused copy: clipboard %q, feedback %q", h.Clipboard(), h.Texts())
	}
	h.FailClipboard(nil)
	h.MustClick("Copy failed")
	if h.Clipboard() != source || !h.HasText("Original Markdown copied") || h.HasText("Copy failed") {
		t.Fatalf("retry: clipboard %q, feedback %q", h.Clipboard(), h.Texts())
	}
}

func TestMarkdownFenceReceiptDoesNotFollowReplacedReader(t *testing.T) {
	const source = "```go\npackage document\n```\n"
	var first, second markdownui.State
	shownSig := ui.NewSignal(&first)
	h := testkit.New(t, func() {
		ui.DynamicOn(shownSig.Get, func(st *markdownui.State) {
			markdownui.Reader(st, source, markdownui.MarkdownReaderOptions{
				CopyCode: true,
			})
		})
	}, testkit.WithSize(450, 300))
	h.SetLocale("en")
	h.Frame()

	h.MustClick("Copy code")
	if !h.HasText("Copied") {
		t.Fatal("missing original copy feedback")
	}
	shownSig.Set(&second)
	h.Frame()
	if h.HasText("Copied") || !h.HasText("Copy") {
		t.Fatal("new reader inherited the previous reader's fence receipt")
	}
}

func TestMarkdownAppendSeparatesSourceAndDocumentStamps(t *testing.T) {
	const initial = "# Doc\n\n```go\nval := 1\n```\n"
	srcSig := ui.NewSignal(initial)
	var st markdownui.State
	h := testkit.New(t, func() {
		markdownui.Reader(&st, srcSig, markdownui.MarkdownReaderOptions{
			CopySource: true,
			CopyCode:   true,
		})
	}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// Appending to the same document advances sourceRev and blocks a held CopySource press.
	h.SetClipboard("keep")
	srcBtn := h.MustAccessByRole(ui.RoleButton, "Copy original Markdown").Bounds.Center()
	h.Press(srcBtn, 0)
	appended := initial + "\nAppended paragraph.\n"
	srcSig.Set(appended)
	h.Release(srcBtn)
	if h.Clipboard() != "keep" {
		t.Fatalf("same-document append did not block held CopySource: got %q", h.Clipboard())
	}

	// Same-document prose append leaves docRev unchanged so a held closed-fence CopyCode press still succeeds.
	h.SetClipboard("keep")
	fenceBtn := h.MustAccessByRole(ui.RoleButton, "Copy code").Bounds.Center()
	h.Press(fenceBtn, 0)
	srcSig.Set(appended + "\nMore appended prose.\n")
	h.Release(fenceBtn)
	if h.Clipboard() != "val := 1\n" {
		t.Fatalf("same-document prose append unexpectedly blocked held closed-fence CopyCode: got %q", h.Clipboard())
	}

	// Full replacement advances docRev and blocks a held CopyCode press.
	h.Advance(3 * time.Second)
	h.SetClipboard("keep")
	fenceBtn = h.MustAccessByRole(ui.RoleButton, "Copy code").Bounds.Center()
	h.Press(fenceBtn, 0)
	srcSig.Set("# Replaced\n\n```go\nval := 2\n```\n")
	h.Release(fenceBtn)
	if h.Clipboard() != "keep" {
		t.Fatalf("full document replacement did not block held CopyCode: got %q", h.Clipboard())
	}
}
