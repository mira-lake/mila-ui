package codechrome_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
)

func TestBufferTextEquals(t *testing.T) {
	// String is the reference for normalized text, including a nil buffer.
	check := func(buf *editor.Buffer, candidates ...string) {
		t.Helper()
		text := buf.String()
		for _, candidate := range candidates {
			if got := codechrome.BufferTextEquals(buf, candidate); got != (text == candidate) {
				t.Fatalf("comparison of %d and %d bytes returned %t", len(text), len(candidate), got)
			}
		}
	}
	check(nil, "", "x")
	for _, raw := range []string{"", "a\rb", "a\r\nb", "a\r\nb\nc\r"} {
		buf := editor.NewBuffer(raw)
		check(buf, raw, buf.String(), "", raw+"x")
	}

	prefix := strings.Repeat("a", 4094)
	text := prefix + "界🙂e\u0301" + strings.Repeat("b", 8192)
	buf := editor.NewBuffer(text)
	check(buf, text, text[1:], "x"+text[1:], text[:len(text)-1]+"x")
	for _, edit := range []editor.Edit{
		{Start: len(prefix), End: len(prefix) + len("界"), Text: "畍"},
		{Start: 4080, End: 4120, Text: strings.Repeat("x", 40)},
	} {
		changed := text[:edit.Start] + edit.Text + text[edit.End:]
		buf.Edit(edit)
		check(buf, text, changed)
		if !buf.Undo() {
			t.Fatal("missing undo step")
		}
		check(buf, text, changed)
	}
}
