package markdown

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
	"time"
)

func TestReviewTailEvents(t *testing.T) {
	for _, chunks := range [][]string{{"e", "\u0301", "中"}, {"👩", "\u200d", "👩", "\u200d👧\u200d👦", "!"}, {"🇨", "🇳", "🇺", "🇸"}} {
		var s tailState
		now := time.Unix(100, 0)
		src := "old "
		s.step(now, src, AcceptedTail{Historical: true, Event: "h"}, false)
		for i, x := range chunks {
			src += x
			e := AcceptedTail{Append: true, Event: fmt.Sprint(i)}
			s.step(now, src, e, false)
			before := append([]tailMark{}, s.marks...)
			s.step(now.Add(time.Millisecond), src, e, false)
			if fmt.Sprint(before) != fmt.Sprint(s.marks) {
				t.Fatal("same-event replay")
			}
		}
		if s.step(now.Add(3*time.Second), src, AcceptedTail{Append: true, Event: "last"}, false) != nil {
			t.Fatal("unsettled")
		}
	}
}
func TestReviewTailSyntaxSource(t *testing.T) {
	for _, suffix := range []string{" **粗体** [link](https://example.com)", " `inline` é", "\n\n```go\nsecret\n```", "\n\n| a | b |\n|---|---|\n| x | y |"} {
		src := "original"
		o := Options{Tail: &AcceptedTail{Event: "h", Historical: true}}
		tt, get := rvView(&src, &o)
		src += suffix
		o.Tail = &AcceptedTail{Event: "a", Append: true}
		tt.Frame()
		if get().doc.Source() != src {
			t.Fatal("source changed")
		}
		tt.Advance(3 * time.Second)
		if len(get().tail.marks) != 0 {
			t.Fatal("unsettled")
		}
	}
}
func BenchmarkReviewTailBuildFrame(b *testing.B) {
	for _, n := range []int{20, 200, 2000} {
		for _, live := range []bool{false, true} {
			b.Run(fmt.Sprintf("paras=%d/live=%v", n, live), func(b *testing.B) {
				src := strings.Repeat("历史中文 **bold** 与 `code`。\n\n", n)
				o := Options{Tail: &AcceptedTail{Historical: true, Event: "h"}}
				builds := 0
				tt := ui.NewTester(func(c *ui.Context) { builds++; View(c, src, &o) }, 700, 900)
				if live {
					src += "新尾"
					o.Tail = &AcceptedTail{Append: true, Event: "a"}
					tt.Frame()
				}
				builds = 0
				b.ReportAllocs()
				b.ResetTimer()
				for b.Loop() {
					tt.Frame()
				}
				b.StopTimer()
				b.ReportMetric(float64(builds)/float64(b.N), "builds/op")
			})
		}
	}
}
func TestReviewInactiveFlushNoReplay(t *testing.T) {
	src := "old"
	o := Options{Tail: &AcceptedTail{Historical: true, Event: "h"}}
	tt, get := rvView(&src, &o)
	src += " new tail"
	o.Tail = &AcceptedTail{Append: true, Event: "a"}
	tt.Frame()
	if len(get().tail.marks) == 0 {
		t.Fatal("no marks")
	}
	tt.SetWindowActive(false)
	tt.Frame()
	if len(get().tail.marks) > 0 || tt.FramePending() {
		t.Fatal("inactive animates")
	}
	tt.SetWindowActive(true)
	tt.Frame()
	if len(get().tail.marks) > 0 {
		t.Fatal("replayed on activation")
	}
	src += " next"
	o.Tail = &AcceptedTail{Append: true, Event: "b"}
	tt.Frame()
	o.Tail = &AcceptedTail{Flush: true, Event: "c"}
	tt.Frame()
	if len(get().tail.marks) > 0 || tt.FramePending() {
		t.Fatal("flush animates")
	}
}
