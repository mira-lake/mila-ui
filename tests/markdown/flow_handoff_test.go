package markdown_test

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestReaderFlowSelectionAcrossReferences(t *testing.T) {
	for _, tc := range []struct{ name, tail string }{
		{"anchor", "[jump](#section-001)"},
		{"footnote", "[^note]\n\n[^note]: text"},
		{"definition", "[key]: /example"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := ui.NewSignal(flowSample(60))
			tt, _ := flowReader(t, src, markdown.MarkdownReaderOptions{HideHeader: true, Flow: &markdown.FlowLayout{}, Streaming: func() bool { return true }})
			heading, ok := tt.Find("Section 001")
			if !ok || tt.HasText("Section 030") {
				t.Fatal("expected a windowed document")
			}
			start := ui.Point{X: heading.X + 1, Y: heading.Center().Y}
			tt.Drag(start, ui.Point{X: heading.X + 70, Y: start.Y})
			copySelection := func() (string, string, string) {
				t.Helper()
				tt.SetClipboard("")
				tt.Key(ui.Cmd, ui.KeyC)
				plain := tt.Clipboard()
				html, err := tt.ClipboardData().Read(transfer.HTML)
				if err != nil {
					t.Fatal(err)
				}
				tt.SetClipboard("")
				tt.Key(ui.Cmd|ui.Shift, ui.KeyC)
				return plain, string(html), tt.Clipboard()
			}
			text, html, md := copySelection()
			if text == "" || md == "" || len(md) >= len(src.Peek()) {
				t.Fatal("missing selection")
			}
			for _, suffix := range []string{tc.tail, "\n\nMore text.\n"} {
				src.Set(src.Peek() + suffix)
				tt.Frame()
				if p, h, m := copySelection(); p != text || h != html || m != md {
					t.Fatalf("selection changed on append: %q, %.40q, %.40q", p, h, m)
				}
			}
			tt.ClickAt(start)
			tt.Frame()
			tt.SetClipboard("")
			tt.Key(ui.Cmd|ui.Shift, ui.KeyC)
			if !tt.HasText("Section 030") || tt.Clipboard() != src.Peek() {
				t.Fatal("clearing the selection did not restore the full document")
			}
		})
	}
}

// Vary the height of sections before the one on screen. An estimated
// scroll offset cannot identify the same text in the two layouts.
func handoffSample(count int) string {
	var b strings.Builder
	for i := 1; i <= count; i++ {
		fmt.Fprintf(&b, "### Section %03d\n\n- Run %d\n- Log\n\n", i, i)
		fmt.Fprintf(&b, "```go\n%s\n```\n\n", strings.Repeat("line()\n", 2+i%8))
		if i%2 == 0 {
			b.WriteString("| Key | Result |\n| --- | --- |\n| example | ready |\n\n")
		} else {
			b.WriteString("Test paragraph\n\n")
		}
	}
	return b.String()
}

func TestReaderFlowReadingPositionDuringAppend(t *testing.T) {
	for _, tc := range []struct {
		name, prefix string
		count        int
		at           float32
	}{
		{"grow", "", 25, .53},
		{"anchor", "", 90, .53},
		{"near-end", "Beginning\n\n> Quote.\n\n---\n\n", 90, .98},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := ui.NewSignal(tc.prefix + handoffSample(tc.count))
			live := ui.NewSignal(false)
			tt, scroll := flowReader(t, src, markdown.MarkdownReaderOptions{HideHeader: true, Flow: &markdown.FlowLayout{}, Streaming: live.Get})
			tt.SetReduceMotion(false)
			scroll.ScrollTo(0, scroll.MaxY()*tc.at)
			for range 4 {
				tt.Frame()
			}
			var name string
			var bounds ui.Rect
			for _, n := range tt.AccessAll() {
				if n.Role == ui.RoleHeading && n.Bounds.Y > 0 && n.Bounds.Y+n.Bounds.H < 620 {
					name, bounds = n.Name, n.Bounds
					break
				}
			}
			if name == "" {
				t.Fatal("missing visible heading")
			}
			at := ui.Point{X: bounds.X + 2, Y: bounds.Center().Y}
			selecting := tc.name != "near-end"
			if selecting {
				tt.Drag(at, ui.Point{X: at.X + 70, Y: at.Y})
			}
			live.Set(true)
			if tc.name == "grow" {
				src.Set(handoffSample(90))
			} else {
				src.Set(src.Peek() + "[jump](#section-001)\n")
			}
			if selecting {
				tt.Frame()
				tt.ClickAt(at)
			}
			for frame := range 4 {
				if frame == 1 {
					src.Set(src.Peek() + "\nAnother paragraph follows the link.\n")
				}
				if frame > 0 {
					tt.Advance(32 * time.Millisecond)
				}
				tt.Frame()
				b, ok := tt.Find(name)
				if !ok || math.Abs(float64(b.Y-bounds.Y)) > 1 {
					t.Fatalf("frame %d: %s moved from %.1f to %v", frame, name, bounds.Y, b)
				}
				if selecting && frame == 0 {
					tt.SetClipboard("")
					tt.Key(ui.Cmd|ui.Shift, ui.KeyC)
					if tt.Clipboard() != src.Peek() {
						t.Fatal("layout change lost keyboard focus")
					}
				}
			}
			if tt.HasText("Section 070") == (tc.name == "grow") {
				t.Fatal("reader did not change layout")
			}
			if tt.Timers() == 0 {
				t.Fatal("subsequent streaming text lost its reveal")
			}
		})
	}
}
