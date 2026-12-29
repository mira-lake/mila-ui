package codechrome

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCancelNativeMark(t *testing.T) {
	for _, tc := range []struct {
		action, original string
		start, end       int
	}{
		{"crlf", "abc", 1, 2}, {"cr", "abc", 1, 2}, {"commit", "abc", 3, 3},
		{"observer-no-op", "abc", 1, 2}, {"observer", "abc", 1, 2}, {"eof", "ab", 1, 2}, {"start", "abc", 1, 2}, {"end", "abc", 1, 2},
		{"multi", "x_y", 0, 1}, {"multi-host", "x_y", 0, 1}, {"overlap", "abc def", 0, 3},
		{"detach", "abc", 1, 2}, {"history", "hello", 2, 2}, {"mixed", "a\r\nb\nc\n", 0, 3},
		{"endings", "a\r\nb\nc\n", 0, 3}, {"endings-only", "a\r\nb\nc\n", 2, 3},
		{"partial", "hello world", 5, 5}, {"redo", "abc", 1, 2}, {"no-op", "abc", 1, 2}, {"split", "abc", 1, 2},
	} {
		t.Run(tc.action, func(t *testing.T) {
			buf := editor.NewBuffer(tc.original)
			if tc.action == "history" {
				buf = editor.NewBuffer("")
				buf.Set(tc.original)
				buf.EndGroup()
			}
			if tc.action == "redo" {
				buf.Set("later")
				buf.Undo()
			}
			raw := func() string {
				var b strings.Builder
				buf.WriteTo(&b)
				return b.String()
			}
			st := editor.State{Buffer: buf}
			var g CompositionGuard
			g.Reset(buf)
			show, ro := ui.NewSignal(true), ui.NewSignal(false)
			var el ui.Element
			var changes []string
			tt := newChromeTester(t, 480, 200, theme.AppearanceLight, func() {
				ui.Show(show, func() {
					el = editor.View(&st).Style(s.Size(s.Fill))
					g.WatchReadOnly(&st, ro.Get)
					g.WatchCode(&st, el, nil, func(_ *editor.Buffer, edited bool) {
						if edited {
							if st.Composing() {
								t.Error("notified during composition")
							}
							changes = append(changes, raw())
						}
					})
					if strings.HasPrefix(tc.action, "observer") {
						mount.ObserveInput(el, func(ev ui.InputEvent) {
							if ev.Kind == ui.InputCompose {
								buf.Edit(editor.Edit{Text: "H"})
								buf.NameStep("Host edit")
							}
						})
					}
				})
			})
			tt.Frame()
			el.Focus()
			st.Select(tc.start, tc.end)
			if strings.HasPrefix(tc.action, "multi") || tc.action == "overlap" {
				st.SetSelections(editor.Selection{Head: tc.end}, editor.Selection{Anchor: tc.end + 1, Head: buf.Len()})
			}
			tt.Frame()
			client := tt.TextInputState().Client
			mark := func(text string) {
				client.SetMarkedText(nil, text, ui.TextInputRange{Start: len(text), End: len(text)})
			}
			appendText := func() {
				n := buf.Len()
				buf.Edit(editor.Edit{Start: n, End: n, Text: "!"})
			}
			switch tc.action {
			case "crlf":
				mark("a\r\nb")
			case "cr":
				mark("a\rb")
			case "commit", "partial":
				mark("ni")
			case "redo", "no-op", "observer-no-op", "endings-only":
				mark("b")
			default:
				mark("x")
			}
			switch tc.action {
			case "commit":
				client.ReplaceText(nil, "你")
				mark("hao")
			case "partial":
				client.SetMarkedText(&ui.TextInputRange{Start: 5, End: 6}, "N", ui.TextInputRange{Start: 1, End: 1})
				appendText()
			case "endings", "endings-only":
				buf.SetLineEnding("\n")
			case "split":
				buf.EndGroup()
				mark("xy")
			case "start":
				buf.Edit(editor.Edit{Start: 1, End: 1, Text: "!"})
				mark("xy")
			case "end":
				buf.Edit(editor.Edit{Start: 2, End: 3, Text: "C"})
				mark("xy")
			case "eof":
				appendText()
				mark("xy")
			case "multi", "multi-host":
				mark("z")
				if tc.action == "multi-host" {
					appendText()
				}
			case "overlap":
				buf.Edit(editor.Edit{End: 1, Text: "H"})
				mark("xy")
			case "detach":
				show.Set(false)
				tt.Frame()
				appendText()
			case "no-op", "history", "mixed":
				appendText()
			}
			want := raw()
			switch tc.action {
			case "crlf", "cr", "multi", "redo":
				want = tc.original
			case "endings":
				// Conversion also applies to text restored from undo history.
				want = "a\nb\nc\n"
			case "commit":
				want = tc.original + "你"
			}
			if !g.Active() {
				t.Fatal("inactive mark")
			}
			if tc.action == "detach" {
				g.DiscardComposition(nil)
				if len(changes) != 0 {
					t.Fatalf("detached notifications %q", changes)
				}
				show.Set(true)
			} else {
				ro.Set(true)
			}
			tt.Frame()
			tt.Frame()
			if g.Active() || st.Composing() || raw() != want {
				t.Errorf("text %q, want %q, active=%v composing=%v", raw(), want, g.Active(), st.Composing())
			}
			if want == tc.original {
				if len(changes) != 0 {
					t.Errorf("unexpected notifications %q", changes)
				}
			} else if len(changes) != 1 || changes[0] != want {
				t.Errorf("notifications %q, want %q once", changes, want)
			}
			if tc.action == "commit" && (!buf.CanUndo() || !buf.CanRedo()) {
				t.Error("commit history lost")
			}
			if tc.action == "redo" && (!buf.Redo() || raw() != "later") {
				t.Error("redo history lost")
			}
			if tc.action == "history" || tc.action == "mixed" {
				for buf.Undo() {
				}
				if tc.action == "history" && raw() != "" || tc.action == "mixed" && raw() != tc.original {
					t.Errorf("history restored %q", raw())
				}
				for buf.Redo() {
				}
				if raw() != want {
					t.Errorf("redo restored %q", raw())
				}
			}
		})
	}
}
