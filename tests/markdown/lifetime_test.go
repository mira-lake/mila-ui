package markdown_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMarkdownReaderWarmFramesKeepNativeCaches(t *testing.T) {
	var state markdownui.State
	var document *parser.Document
	mathCalls, iconCalls := 0, 0
	state.Native.InlineMath = func(string, float32) (nativemd.InlineObject, bool) {
		mathCalls++
		return nativemd.InlineObject{}, false
	}
	state.Native.LinkIcon = func(string, float32) (nativemd.InlineObject, bool) {
		iconCalls++
		return nativemd.InlineObject{}, false
	}
	state.Native.Block = func(d *parser.Document, _ int) bool {
		if document != nil && document != d {
			t.Fatal("unchanged reader replaced its native document")
		}
		document = d
		return false
	}
	h := testkit.New(t, func() {
		markdownui.Reader(&state, "A [reference](https://example.test/guide) and \\(x+y\\).\n\n```go\nvalue := 42\n```\n", markdownui.MarkdownReaderOptions{})
	}, testkit.WithSize(620, 400))
	h.Frame()

	if document == nil || mathCalls == 0 || iconCalls == 0 {
		t.Fatalf("cache probe did not exercise native paragraphs: document=%p math=%d icons=%d", document, mathCalls, iconCalls)
	}
	firstView := ui.Untrack(state.View)
	firstTheme, firstMath, firstIcons := state.Native.Theme, mathCalls, iconCalls
	h.AssertBudget("warm-frames", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		for range 5 {
			h.Frame()
		}
	})
	if ui.Untrack(state.View) != firstView || state.Native.Theme != firstTheme || mathCalls != firstMath || iconCalls != firstIcons {
		t.Fatalf("warm frames rebuilt view or inline objects: math=%d/%d icons=%d/%d", mathCalls, firstMath, iconCalls, firstIcons)
	}
}

func TestMarkdownReaderRendererOwnershipAndCurrentSource(t *testing.T) {
	var state markdownui.State
	var destination string
	state.Native.OnLink = func(dest string) bool { destination = "initial:" + dest; return true }
	sourceSig := ui.NewSignal("[Reference](https://example.test/first)\n\n```go\nfirst := 1\n```\n")
	copyCodeSig := ui.NewSignal(true)

	h := testkit.New(t, func() {
		ui.DynamicOn(copyCodeSig.Get, func(copyCode bool) {
			markdownui.Reader(&state, sourceSig, markdownui.MarkdownReaderOptions{
				CopySource: true,
				CopyCode:   copyCode,
			})
		})
	}, testkit.WithSize(620, 500))
	h.SetLocale("en")
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Copy code"); !ok {
		t.Fatal("default fence renderer did not install its requested copy action")
	}

	customCalls := 0
	state.Native.CodeBlock = func(b *nativemd.CodeBlockView) {
		customCalls++
		ui.Text("Host fence")
		b.Body()
	}
	state.Native.OnLink = func(dest string) bool { destination = "current:" + dest; return true }
	updatedSource := "[Reference](https://example.test/current)\r\n\r\n```go\r\n\tcurrent := 2  \r\n```\r\n"
	sourceSig.Set(updatedSource)
	state.Refresh()
	h.Frame()
	if customCalls == 0 || !h.HasText("Host fence") {
		t.Fatal("reader replaced the host's current native renderer")
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Copy code"); ok {
		t.Fatal("reader injected default chrome into a host renderer")
	}
	link := h.MustFind("Reference")
	h.ClickAt(ui.Point{X: link.X + 4, Y: link.Y + link.H/2})
	if destination != "current:https://example.test/current" {
		t.Fatalf("link used stale callback or source: %q", destination)
	}
	h.MustClick("Copy original Markdown")
	if h.Clipboard() != updatedSource {
		t.Fatalf("copy used stale or normalized source: %q", h.Clipboard())
	}

	state.Native.CodeBlock = nil
	copyCodeSig.Set(false)
	state.Refresh()
	h.Frame()
	callsBefore := customCalls
	h.Frame()
	if h.HasText("Host fence") || customCalls != callsBefore {
		t.Fatal("cleared host renderer remained active")
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Copy code"); ok {
		t.Fatal("default renderer retained an obsolete copy option")
	}
	copyCodeSig.Set(true)
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleButton, "Copy code"); !ok {
		t.Fatal("clearing the host hook did not restore the default renderer")
	}
}

func TestMarkdownReaderWindowHiddenFlushKeepsStreamingSyntax(t *testing.T) {
	var state markdownui.State
	reveal := &nativemd.Reveal{Unit: nativemd.ByWord, CatchUp: time.Second, Fade: time.Second}
	state.Native.Reveal = reveal
	sourceSig := ui.NewSignal(strings.Repeat("Words arriving in the original reply. ", 20) + "\n\n```go\nvalue := 42\n")
	streamingSig := ui.NewSignal(true)
	codeOpen := false
	state.Native.CodeBlock = func(b *nativemd.CodeBlockView) {
		ui.Watch(b.Open, func(open, _ bool) { codeOpen = open })
		b.Body()
	}

	h := testkit.New(t, func() {
		markdownui.Reader(&state, sourceSig, markdownui.MarkdownReaderOptions{
			Streaming: streamingSig.Get,
		})
	}, testkit.WithSize(620, 400))
	h.Frame()

	if ui.Untrack(state.Revealed) {
		t.Fatal("fixture did not start with pending reveal work")
	}
	h.SetWindowHidden(true)
	h.Frame()
	if !ui.Untrack(state.Revealed) || !codeOpen || state.Native.Reveal != reveal {
		t.Fatalf("hidden flush changed streaming syntax or caller configuration: revealed=%t open=%t reveal retained=%t",
			ui.Untrack(state.Revealed), codeOpen, state.Native.Reveal == reveal)
	}
	h.Advance(3 * time.Second)
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("hidden reader kept scheduling reveal work: frameReq=%v timers=%d", h.FrameRequested(), h.Timers())
	}

	sourceSig.Set(sourceSig.Peek() + "```\n")
	streamingSig.Set(false)
	h.SetWindowHidden(false)
	h.Advance(3 * time.Second)
	if !ui.Untrack(state.Revealed) || codeOpen || state.Native.Reveal != reveal {
		t.Fatalf("return/completion lost original stream or reveal config: revealed=%t open=%t", ui.Untrack(state.Revealed), codeOpen)
	}
	h.Advance(3 * time.Second)
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatal("completed reader did not settle")
	}
}

func TestMarkdownReaderReducedMotionSkipsFadeAndSettles(t *testing.T) {
	var state markdownui.State
	reveal := &nativemd.Reveal{Unit: nativemd.ByWord, CatchUp: time.Second, Fade: time.Hour}
	state.Native.Reveal = reveal

	h := testkit.New(t, func() {
		markdownui.Reader(&state, "First second.", markdownui.MarkdownReaderOptions{Streaming: prop.True})
	}, testkit.WithSize(620, 400), testkit.WithReduceMotion(true))
	h.Advance(time.Second)

	if !ui.Untrack(state.Revealed) || state.Native.Reveal != reveal {
		t.Fatal("reduced motion retained native fade work or replaced caller pacing")
	}
	h.Advance(time.Second)
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatal("reduced-motion stream kept rebuilding after available text was revealed")
	}
}
