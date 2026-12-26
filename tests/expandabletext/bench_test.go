package expandabletext_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
)

func BenchmarkExpandableTextPermanentOpenResize(b *testing.B) {
	val := ui.NewSignal(strings.Repeat("log entry line with detail text\n", 40))
	colW := ui.NewSignal[float32](320)
	reads := 0
	h := testkit.New(b, func() {
		ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(colW.Get()) })).Children(func() {
			expandabletext.Text(nil, func() string {
				reads++
				return val.Get()
			}, expandabletext.Options{
				Lines:          3,
				FadeBackground: func() s.Color { return s.RGB(255, 255, 255) },
			})
		})
	}, testkit.WithSize(600, 900), testkit.WithReduceMotion(true))
	h.Frame()

	reads = 0
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		colW.Set(300 + float32((i%10)*10))
		h.Frame()
	}
	b.StopTimer()
	b.ReportMetric(float64(reads)/float64(b.N), "reads/op")
}

func BenchmarkExpandableTextFadeAnimation(b *testing.B) {
	open := ui.NewSignal(false)
	body := strings.Repeat("abc\n", 20)
	fadeReads := 0
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(300)).Children(func() {
			expandabletext.Text(open, body, expandabletext.Options{
				Lines:    2,
				Duration: time.Second,
				Ease:     ui.Linear,
				FadeBackground: func() s.Color {
					fadeReads++
					return s.RGB(255, 255, 255)
				},
			})
		})
	}, testkit.WithSize(400, 800))
	h.Frame()

	fadeReads = 0
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		open.Set(i%2 == 0)
		for range 10 {
			h.Frame()
		}
	}
	b.StopTimer()
	b.ReportMetric(float64(fadeReads)/float64(b.N), "fadeReads/op")
}
