package markdown_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
)

func TestMarkdownReaderWarmFramesKeepNativeCaches(t *testing.T) {
	var state markdownui.MarkdownState
	var document *parser.Document
	var nativeID uint64
	mathCalls, iconCalls := 0, 0
	state.Native.InlineMath = func(string, float32) (nativemd.InlineObject, bool) {
		mathCalls++
		return nativemd.InlineObject{}, false
	}
	state.Native.LinkIcon = func(string, float32) (nativemd.InlineObject, bool) {
		iconCalls++
		return nativemd.InlineObject{}, false
	}
	state.Native.Block = func(_ *ui.Context, d *parser.Document, _ int) bool {
		if document != nil && document != d {
			t.Fatal("unchanged reader replaced its native document")
		}
		document = d
		return false
	}
	tt := ui.NewTester(func(c *ui.Context) {
		view := markdownui.MarkdownReader(c, &state, "A [reference](https://example.test/guide) and \\(x+y\\).\n\n```go\nvalue := 42\n```\n", markdownui.MarkdownReaderOptions{})
		if nativeID != 0 && nativeID != view.ID() {
			t.Fatal("unchanged reader replaced its native view")
		}
		nativeID = view.ID()
	}, 620, 400)
	if document == nil || mathCalls == 0 || iconCalls == 0 {
		t.Fatalf("cache probe did not exercise native paragraphs: document=%p math=%d icons=%d", document, mathCalls, iconCalls)
	}
	firstTheme, firstMath, firstIcons := state.Native.Theme, mathCalls, iconCalls
	for range 5 {
		tt.Frame()
	}
	if state.Native.Theme != firstTheme || mathCalls != firstMath || iconCalls != firstIcons {
		t.Fatalf("warm frames rebuilt appearance or inline objects: theme changed=%t math=%d/%d icons=%d/%d", state.Native.Theme != firstTheme, mathCalls, firstMath, iconCalls, firstIcons)
	}
}

func TestMarkdownReaderRendererOwnershipAndCurrentSource(t *testing.T) {
	var state markdownui.MarkdownState
	var destination string
	state.Native.OnLink = func(dest string) { destination = "initial:" + dest }
	source := "[Reference](https://example.test/first)\n\n```go\nfirst := 1\n```\n"
	options := markdownui.MarkdownReaderOptions{CopySource: true, CopyCode: true}
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, &state, source, options)
	}, 620, 500)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy code"); !ok {
		t.Fatal("default fence renderer did not install its requested copy action")
	}

	customCalls := 0
	state.Native.CodeBlock = func(c *ui.Context, b *nativemd.CodeBlockView) {
		customCalls++
		ui.Text(c, "Host fence")
		b.Body(c)
	}
	state.Native.OnLink = func(dest string) { destination = "current:" + dest }
	source = "[Reference](https://example.test/current)\r\n\r\n```go\r\n\tcurrent := 2  \r\n```\r\n"
	tt.Frame()
	if customCalls == 0 || !tt.HasText("Host fence") {
		t.Fatal("reader replaced the host's current native renderer")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy code"); ok {
		t.Fatal("reader injected default chrome into a host renderer")
	}
	link, ok := tt.Find("Reference")
	if !ok {
		t.Fatal("current link missing")
	}
	tt.ClickAt(link.X+4, link.Y+link.H/2)
	if destination != "current:https://example.test/current" {
		t.Fatalf("link used stale callback or source: %q", destination)
	}
	if err := tt.Click("复制原始Markdown"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != source {
		t.Fatalf("copy used stale or normalized source: %q", tt.Clipboard())
	}

	state.Native.CodeBlock = nil
	options.CopyCode = false
	tt.Frame()
	callsBefore := customCalls
	tt.Frame()
	if tt.HasText("Host fence") || customCalls != callsBefore {
		t.Fatal("cleared host renderer remained active")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy code"); ok {
		t.Fatal("default renderer retained an obsolete copy option")
	}
	options.CopyCode = true
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Copy code"); !ok {
		t.Fatal("clearing the host hook did not restore the default renderer")
	}
}

func TestMarkdownReaderWindowHiddenFlushKeepsStreamingSyntax(t *testing.T) {
	var state markdownui.MarkdownState
	reveal := &nativemd.Reveal{Unit: nativemd.ByWord, CatchUp: time.Second, Fade: time.Second}
	state.Native.Reveal = reveal
	source := strings.Repeat("Words arriving in the original reply. ", 20) + "\n\n```go\nvalue := 42\n"
	streaming, revealed, codeOpen := true, false, false
	builds := 0
	state.Native.CodeBlock = func(c *ui.Context, b *nativemd.CodeBlockView) {
		codeOpen = b.Open
		b.Body(c)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		revealed = nativemd.Revealed(markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{Streaming: streaming}))
	}, 620, 400)
	if revealed {
		t.Fatal("fixture did not start with pending reveal work")
	}
	tt.SetWindowHidden(true)
	tt.Frame()
	if !revealed || !codeOpen || state.Native.Reveal != reveal {
		t.Fatalf("hidden flush changed streaming syntax or caller configuration: revealed=%t open=%t reveal retained=%t", revealed, codeOpen, state.Native.Reveal == reveal)
	}
	before := builds
	tt.Advance(3 * time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("hidden reader kept scheduling reveal builds")
	}
	source += "```\n"
	streaming = false
	tt.SetWindowHidden(false)
	tt.Advance(3 * time.Second)
	if !revealed || codeOpen || state.Native.Reveal != reveal {
		t.Fatal("return/completion lost the original stream or reveal configuration")
	}
	before = builds
	tt.Advance(3 * time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("completed reader did not settle")
	}
}

func TestMarkdownReaderReducedMotionSkipsFadeAndSettles(t *testing.T) {
	var state markdownui.MarkdownState
	reveal := &nativemd.Reveal{Unit: nativemd.ByWord, CatchUp: time.Second, Fade: time.Hour}
	state.Native.Reveal = reveal
	builds, revealed := 0, false
	tt := ui.NewTesterWith(func(c *ui.Context) {
		builds++
		revealed = nativemd.Revealed(markdownui.MarkdownReader(c, &state, "First second.", markdownui.MarkdownReaderOptions{Streaming: true}))
	}, 620, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Advance(time.Second)
	if !revealed || state.Native.Reveal != reveal {
		t.Fatal("reduced motion retained native fade work or replaced caller pacing")
	}
	before := builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("reduced-motion stream kept rebuilding after available text was revealed")
	}
}
