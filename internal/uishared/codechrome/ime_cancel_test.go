package codechrome

import (
	"slices"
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
				g.DiscardComposition(nil, nil)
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

func TestAmbiguousPreeditPreservesHistory(t *testing.T) {
	for _, mode := range []string{"split", "selection", "line-ending", "repeat", "range-ending", "multi-insert"} {
		t.Run(mode, func(t *testing.T) {
			b := editor.NewBuffer("abc\r\ndef")
			if mode == "multi-insert" {
				b = editor.NewBuffer("x_x")
			}
			st := editor.State{Buffer: b}
			var g CompositionGuard
			g.Reset(b)
			var el ui.Element
			ro := ui.NewSignal(false)
			tt := newChromeTester(t, 480, 200, theme.AppearanceLight, func() {
				el = editor.View(&st).Style(s.Size(s.Fill))
				g.WatchReadOnly(&st, ro.Get)
				g.WatchCode(&st, el, nil, nil)
				if mode == "multi-insert" {
					mount.ObserveInput(el, func(ev ui.InputEvent) {
						if ev.Kind == ui.InputCompose {
							b.Edit(editor.Edit{Start: 3, End: 3, Text: "x"})
						}
					})
				}
				if strings.HasSuffix(mode, "ending") || mode == "repeat" {
					mount.ObserveInput(el, func(ev ui.InputEvent) {
						if ev.Kind == ui.InputCompose && (mode != "repeat" || b.Version() == 1) {
							b.EditWithLineEndings(editor.Edit{Start: 3, End: 4, Text: "\n"})
						}
					})
				}
			})
			tt.Frame()
			el.Focus()
			st.Select(1, 2)
			tt.Frame()
			switch mode {
			case "multi-insert":
				st.SetSelections(editor.Selection{Head: 1}, editor.Selection{Anchor: 2, Head: 3})
				tt.Compose("x", 1)
			case "range-ending":
				tt.TextInputState().Client.SetMarkedText(&ui.TextInputRange{Start: 2, End: 3}, "c", ui.TextInputRange{Start: 1, End: 1})
			case "repeat":
				tt.Compose("x", 1)
				tt.Compose("x", 1)
			case "selection":
				st.SetSelections(editor.Selection{Anchor: 1, Head: 2}, editor.Selection{Anchor: 5, Head: 6})
				tt.Compose("x", 1)
				b.EndGroup()
				tt.TextInputState().Client.SetMarkedText(nil, "xy", ui.TextInputRange{End: 1})
			case "split":
				tt.Compose("x", 1)
				b.EndGroup()
				tt.Compose("xy", 0)
			default:
				tt.Compose("b", 1)
			}
			tt.Frame()
			raw := func() string {
				var out strings.Builder
				b.WriteTo(&out)
				return out.String()
			}
			want := raw()
			if strings.HasSuffix(mode, "ending") && want != "abc\ndef" || mode == "repeat" && want != "axc\ndef" || mode == "multi-insert" && want != "x_xx" {
				t.Fatalf("host edit failed: %q", want)
			}
			if !g.Active() {
				t.Fatal("missing preedit")
			}
			sel, ver := st.Selections(), b.Version()
			if mode == "selection" && (len(sel) != 2 || sel[0].Start() == sel[0].End()) {
				t.Fatalf("missing marked selections: %v", sel)
			}
			var edits []string
			defer b.OnEdit(func(_, after editor.Snapshot, _ []editor.Change) { edits = append(edits, after.String()) })()
			ro.Set(true)
			tt.Frame()
			if mode != "split" && mode != "selection" && (len(edits) != 0 || b.Version() != ver) {
				t.Errorf("unexpected edits %q version %d -> %d", edits, ver, b.Version())
			}
			if !slices.Equal(st.Selections(), sel) {
				t.Errorf("selection %v -> %v", sel, st.Selections())
			}
			if raw() != want {
				t.Errorf("text %q want %q", raw(), want)
			}
		})
	}
}

func BenchmarkDiscardPreedit200KB(b *testing.B) {
	text := strings.Repeat("abcdefghi\n", 20480)
	b.SetBytes(int64(len(text)))
	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		buf := editor.NewBuffer(text)
		st := editor.State{Buffer: buf}
		g := CompositionGuard{}
		g.Reset(buf)
		m := &editorComposition{state: &st, buffer: buf, before: buf.Snapshot()}
		buf.Edit(editor.Edit{Text: "ni"})
		m.version = buf.Version()
		g.marked = m
		b.StartTimer()
		g.DiscardComposition(nil, nil)
	}
}

func TestReadOnlyCompletesUnchangedMark(t *testing.T) {
	for _, action := range []string{"read-only", "discard"} {
		t.Run(action, func(t *testing.T) {
			st := editor.State{Buffer: editor.NewBuffer("abc")}
			ro := ui.NewSignal(false)
			var guard CompositionGuard
			guard.Reset(st.Buffer)
			var el ui.Element
			var edits []bool
			w := newChromeTester(t, 480, 200, theme.AppearanceLight, func() {
				el = editor.View(&st).Style(s.Size(s.Fill))
				guard.WatchReadOnly(&st, ro.Get)
				guard.WatchCode(&st, el, nil, func(_ *editor.Buffer, edited bool) { edits = append(edits, edited) })
			})
			w.Frame()
			el.Focus()
			w.Compose("wen", 3)
			w.Frame()
			if !guard.Active() {
				t.Fatal("missing mark")
			}
			var want []bool
			if action == "read-only" {
				ro.Set(true)
				want = []bool{false}
			} else {
				guard.DiscardComposition(nil, nil)
			}
			w.Frame()
			if guard.Active() || st.Composing() || st.Buffer.String() != "abc" || !slices.Equal(edits, want) {
				t.Fatalf("buffer %q, callbacks %v, want %v", st.Buffer.String(), edits, want)
			}
		})
	}
}

func TestDiscardWithOwnerHistory(t *testing.T) {
	b := editor.NewBuffer("abc")
	st := editor.State{Buffer: b}
	m := &editorComposition{buffer: b, state: &st}
	b.Transact(func() {
		b.Edit(editor.Edit{Start: 3, End: 3, Text: "!"})
		m.before = b.Snapshot()
		b.Edit(editor.Edit{Text: "ni"})
	})
	m.version = b.Version()
	g := CompositionGuard{marked: m}
	var version uint64
	g.DiscardComposition(func(b *editor.Buffer) {
		b.Undo()
		version = b.Version()
	}, func(b *editor.Buffer) {
		b.Redo()
		version = b.Version()
	})
	if version != b.Version() || b.String() != "niabc!" {
		t.Fatalf("owner at %d, buffer at %d: %q", version, b.Version(), b.String())
	}
}

func TestCancelPreeditWithConcurrentHostChange(t *testing.T) {
	for _, mode := range []string{"rejected", "queued", "multi", "multi-equal"} {
		t.Run(mode, func(t *testing.T) {
			b := editor.NewBuffer("aaaa")
			if mode == "multi-equal" {
				b = editor.NewBuffer("baaa")
			}
			st := editor.State{Buffer: b}
			var g CompositionGuard
			var el ui.Element
			ro := ui.NewSignal(false)
			tt := newChromeTester(t, 480, 200, theme.AppearanceLight, func() {
				el = editor.View(&st).Style(s.Size(s.Fill))
				g.WatchReadOnly(&st, ro.Get)
				g.WatchCode(&st, el, nil, nil)
				mount.ObserveInput(el, func(ev ui.InputEvent) {
					if ev.Kind != ui.InputCompose {
						return
					}
					switch mode {
					case "rejected":
						b.Edit(editor.Edit{Start: 3, End: 4, Text: "aa"})
					case "queued":
						b.Edit(editor.Edit{Start: 4, End: 4, Text: "a"})
					}
				})
			})
			tt.Frame()
			el.Focus()
			if mode != "rejected" {
				busy, resume, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
				first := b.Version() + 1
				defer b.OnEdit(func(_, snap editor.Snapshot, _ []editor.Change) {
					if snap.Version() == first {
						close(busy)
						<-resume
					}
				})()
				go func() { b.Edit(editor.Edit{Start: 4, End: 4, Text: "!"}); close(done) }()
				<-busy
				defer func() { close(resume); <-done }()
				st.Refresh()
			}
			st.Select(0, 1)
			input, want := "a", "aaaaa"
			if mode == "queued" {
				want = "aaaaa!"
			}
			if mode == "multi" {
				st.SetSelections(editor.Selection{Head: 1}, editor.Selection{Anchor: 2, Head: 3})
				input, want = "ni", "aaaa!"
			} else if mode == "multi-equal" {
				st.SetSelections(editor.Selection{Head: 1}, editor.Selection{Anchor: 2, Head: 3})
				want = "baaa!"
			}
			tt.Frame()
			tt.Compose(input, len(input))
			tt.Frame()
			if !st.Composing() {
				t.Fatal("missing mark")
			}
			ro.Set(true)
			tt.Frame()
			if got := b.String(); got != want {
				t.Fatalf("got %q want %q", got, want)
			}
		})
	}
}
