package markdown

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestImageAltAttributeProgress(t *testing.T) {
	for _, tc := range []struct{ tag, want string }{
		{`<img hidden alt="目标">`, "目标"},
		{`<img hidden inert alt = 'a&amp;b'>`, "a&b"},
		{`<img alt alt="duplicate">`, "image"},
		{`<img hidden>`, "image"},
	} {
		result := make(chan string, 1)
		go func() { result <- imageAlt(tc.tag) }()
		select {
		case got := <-result:
			if got != tc.want {
				t.Errorf("imageAlt(%q) = %q, want %q", tc.tag, got, tc.want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("attribute scan stalled for %q", tc.tag)
		}
	}
}

func BenchmarkFindClosed(b *testing.B) {
	src := strings.Repeat("some **bold** *italic* and more text with a [link](https://example.org) and another word.\n\n", 200)
	for _, mode := range []string{"local", "retained"} {
		b.Run(mode, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var st *State
				if mode == "retained" {
					st = &State{}
				}
				tt := ui.NewTester(func() { Reader(st, src, MarkdownReaderOptions{Find: true, Height: 200}) }, 400, 350)
				tt.Frame()
				tt.Frame()
				tt.Close()
			}
		})
	}
}
