package markdown_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestReaderExitRead(t *testing.T) {
	for _, phase := range []string{"noExit", "after", "signals", "during", "same", "reopen", "reopen streaming"} {
		t.Run(phase, func(t *testing.T) {
			var st markdown.State
			docs := ui.NewSignalFunc([]string{"first document"}, slices.Equal[[]string])
			show := ui.NewSignal(true)
			exit := &ui.Transition{Animation: ui.Animation{Duration: 250 * time.Millisecond}, Opacity: true}
			opt := markdown.ReaderOptions{Height: 170}
			stream := ui.NewSignal(false)
			if phase == "reopen streaming" {
				opt.Streaming = stream.Get
			}
			var reads [4]int
			if phase == "signals" {
				opt.CopySource = true
				opt.Title = func() string { reads[1]++; return docs.Get()[0] }
				st.Native.Anchor = func() string { reads[2]++; return docs.Get()[0] }
				st.Native.AnchorBlock = func(*parser.Document, string) int {
					reads[3]++
					return -1
				}
			}
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					ui.Button("Close").OnClick(func() {
						st.Reset()
						if phase == "same" || phase == "noExit" {
							docs.Set([]string{})
						} else {
							show.Set(false)
						}
					})
					ui.For(func() []int {
						if show.Get() && len(docs.Get()) > 0 {
							return []int{0}
						}
						return nil
					}, func(i int) int { return i }, func(i int) {
						el := markdown.Reader(&st, func() string {
							reads[0]++
							return docs.Get()[i]
						}, opt)
						if phase != "noExit" {
							el.Style(ui.Animate(exit), s.Exit(s.Opacity(0)))
						}
					})
				})
			}, testkit.WithSize(480, 320), testkit.WithReduceMotion(false))
			h.SettleFrames(3)
			v := st.View()
			if v == nil || !h.HasText("first document") {
				t.Fatal("missing document")
			}
			if phase == "reopen streaming" {
				stream.Set(true)
				h.Frame()
				docs.Set([]string{"first document" + strings.Repeat(" word", 400)})
				h.Frame()
				if st.Revealed() {
					t.Fatal("expected active reveal")
				}
			}
			h.MustClick("Close")
			h.SettleFrames(2)
			if st.View() != nil || v.Element.Valid() != (phase != "noExit" && phase != "reopen streaming") {
				t.Fatal("unexpected detach or exit state")
			}
			if phase == "after" {
				h.Advance(time.Second)
				h.SettleFrames(2)
				if v.Element.Valid() {
					t.Fatal("exit still running")
				}
			}
			reads = [4]int{}
			switch phase {
			case "reopen", "reopen streaming":
				stream.Set(false)
				docs.Set([]string{"second document"})
				show.Set(true)
				h.Advance(time.Second)
				h.SettleFrames(4)
				if st.View() == nil || !h.HasText("second document") {
					t.Fatalf("reopened reader: %v", h.Texts())
				}
				return
			case "during", "after":
				docs.Set([]string{})
			case "signals":
				docs.Set([]string{"second document"})
			}
			h.SettleFrames(2)
			if reads != [4]int{} {
				t.Errorf("detached reads [source title anchor block]=%v", reads)
			}
		})
	}
}

func TestReaderExitResolvers(t *testing.T) {
	for _, name := range []string{"color", "resolve", "code", "file", "icon", "math"} {
		t.Run(name, func(t *testing.T) {
			var st markdown.State
			docs := ui.NewSignalFunc([]string{"first"}, slices.Equal)
			show, stream := ui.NewSignal(true), ui.NewSignal(true)
			calls := 0
			read := func() string { calls++; return docs.Get()[0] }
			obj := func(string, float32) (native.InlineObject, bool) { read(); return native.InlineObject{}, false }
			opt := markdown.ReaderOptions{Streaming: stream.Get}
			switch name {
			case "color":
				st.Native.LinkColor = func(string) (native.Color, bool) { read(); return s.Palette.Text, true }
			case "resolve":
				st.Native.Resolve = func(parser.Inline) (string, bool) { return read(), true }
			case "code":
				st.Native.CodeLink = func(string) (string, bool) { return read(), true }
			case "file":
				opt.FileLinks = &markdown.FileLinks{
					FileLabel:  func(string) string { return read() },
					CodeTarget: func(string) string { return read() },
					OnOpen:     func(string) {},
				}
			case "icon":
				st.Native.LinkIcon = obj
			case "math":
				st.Native.InlineMath = obj
			}
			h := testkit.New(t, func() {
				ui.For(func() []int {
					if show.Get() {
						return []int{0}
					}
					return nil
				}, func(i int) int { return i }, func(int) {
					el := markdown.Reader(&st, "[target](/a) @user `code` \\(x+y\\).", opt)
					el.Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 250 * time.Millisecond}, Opacity: true}), s.Exit(s.Opacity(0)))
				})
			}, testkit.WithSize(480, 320), testkit.WithReduceMotion(false))
			h.Advance(time.Second)
			h.SettleFrames(4)
			if calls == 0 || !st.Revealed() {
				t.Fatal("callback not exercised or reveal unfinished")
			}
			v := st.View()
			st.Reset()
			show.Set(false)
			h.SettleFrames(2)
			h.AssertBudget("frozen exit", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
				docs.Set(nil)
				stream.Set(false)
				h.SettleFrames(3)
			})
			if !v.Valid() {
				t.Fatal("not exiting")
			}
		})
	}
}
