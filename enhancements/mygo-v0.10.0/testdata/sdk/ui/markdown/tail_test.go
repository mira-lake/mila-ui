package markdown

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
	"time"
)

func TestTailAcceptedGraphemesAndEvents(t *testing.T) {
	now := time.Unix(100, 0)
	var s tailState
	s.step(now, "old", AcceptedTail{Event: "history", Historical: true}, false)
	src := "old👩‍👩‍👧‍👦中é"
	f := s.step(now, src, AcceptedTail{Event: "a", Append: true}, false)
	if len(s.marks) != 3 || f(0) != 1 {
		t.Fatalf("marks=%+v", s.marks)
	}
	for _, m := range s.marks {
		for i := m.start; i < m.end; i++ {
			if f(i) != f(m.start) {
				t.Fatal("split glyph")
			}
		}
	}
	at := s.marks[0].at
	s.step(now.Add(20*time.Millisecond), src, AcceptedTail{Event: "a", Append: true}, false)
	if s.marks[0].at != at {
		t.Fatal("same event replayed")
	}
	src += "新"
	s.step(now.Add(25*time.Millisecond), src, AcceptedTail{Event: "b", Append: true}, false)
	if s.marks[0].at != at {
		t.Fatal("append restarted old tail")
	}
	if s.step(now.Add(time.Second), src, AcceptedTail{Event: "b", Append: true}, false) != nil {
		t.Fatal("not settled")
	}
	for _, e := range []AcceptedTail{{Event: "history2", Historical: true}, {Event: "flush", Flush: true}, {Event: "revision"}} {
		if s.step(now, src+"x", e, false) != nil {
			t.Fatal("replayed direct event")
		}
	}
}
func TestTailCrossChunkCombiningAndZWJ(t *testing.T) {
	for _, chunks := range [][]string{{"e", "́", "中"}, {"👩", "‍", "👩", "‍👧‍👦", "中"}, {"🇨", "🇳", "文"}} {
		var s tailState
		src := "old"
		now := time.Unix(1, 0)
		s.step(now, src, AcceptedTail{Historical: true, Event: "h"}, false)
		for i, v := range chunks {
			old := len(src)
			src += v
			f := s.step(now, src, AcceptedTail{Append: true, Event: string(rune('a' + i))}, false)
			for _, m := range s.marks {
				if m.start < old && m.end > old {
					t.Fatal("partial extended cluster animated")
				}
			}
			_ = f
		}
	}
}
func TestTailBoundedLongSourceAndReduced(t *testing.T) {
	var s tailState
	now := time.Unix(1, 0)
	src := strings.Repeat("long 中文\n\n", 100000)
	s.step(now, src, AcceptedTail{Event: "h", Historical: true}, false)
	src += "新尾"
	s.step(now, src, AcceptedTail{Event: "a", Append: true}, false)
	if len(s.marks) != 2 {
		t.Fatalf("long-source marks %d", len(s.marks))
	}
	src += strings.Repeat("x", 2000)
	s.step(now, src, AcceptedTail{Event: "b", Append: true}, false)
	if len(s.marks) > 64 {
		t.Fatal("unbounded")
	}
	if s.step(now, src, AcceptedTail{Event: "b", Append: true}, true) != nil {
		t.Fatal("reduce motion")
	}
}
func TestTailNativeSpansSourceAndSelection(t *testing.T) {
	src := "old **中文**"
	o := Options{Tail: &AcceptedTail{Event: "h", Historical: true}}
	tt, get := rvView(&src, &o)
	src += "👩‍👩‍👧‍👦é中"
	o.Tail = &AcceptedTail{Event: "a", Append: true}
	tt.Frame()
	st := get()
	if st.doc.Source() != src {
		t.Fatal("semantic source withheld")
	}
	if len(st.tail.marks) != 3 {
		t.Fatal("bad graphemes")
	}
	found := false
	for _, pc := range st.paras {
		for _, piece := range pc.p.pieces {
			for _, sp := range piece.spans {
				found = found || sp.RevealBlur > 0
			}
		}
	}
	if !found {
		t.Fatal("no real glyph blur")
	}
	tt.Advance(time.Second)
	if len(get().tail.marks) != 0 {
		t.Fatal("unsettled")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	src += "末"
	o.Tail = &AcceptedTail{Event: "b", Append: true}
	tt.Frame()
	if get().fade != nil {
		t.Fatal("reduced animated")
	}
}
func BenchmarkTailLongStableFrame(b *testing.B) {
	s := tailState{}
	now := time.Unix(1, 0)
	src := strings.Repeat("正文", 500000)
	e := AcceptedTail{Event: "h", Historical: true}
	s.step(now, src, e, false)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		s.step(now, src, e, false)
	}
}

func TestTailReadReceiptAndSourceMap(t *testing.T) {
	src := "old"
	o := Options{Tail: &AcceptedTail{Event: "h", Historical: true}}
	revealed := false
	tt := ui.NewTester(func(c *ui.Context) {
		e := View(c, src, &o)
		revealed = Revealed(e)
		if _, err := SourceRangeRects(e, src, ByteRange{Start: 0, End: 3}); err != nil && !strings.Contains(err.Error(), "layout not ready") {
			t.Fatal(err)
		}
	}, 700, 400)
	if !revealed {
		t.Fatal("history not direct")
	}
	src += "新尾"
	o.Tail = &AcceptedTail{Event: "a", Append: true}
	tt.Frame()
	if revealed {
		t.Fatal("unsettled tail marked read")
	}
	tt.Advance(300 * time.Millisecond)
	if !revealed {
		t.Fatal("settled tail not revealed")
	}
}
func BenchmarkTailMarkdownFrame(b *testing.B) {
	for _, live := range []bool{false, true} {
		b.Run(fmt.Sprint("live=", live), func(b *testing.B) {
			src := strings.Repeat("历史中文 **bold** 与 `code`。\n\n", 2000)
			o := Options{Tail: &AcceptedTail{Historical: true, Event: "h"}}
			tt := ui.NewTester(func(c *ui.Context) { View(c, src, &o) }, 700, 900)
			if live {
				src += "新尾"
				o.Tail = &AcceptedTail{Append: true, Event: "a"}
				tt.Frame()
			}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}
