package editabletext_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/editabletext"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func BenchmarkEditableTextOpenEditConfirm(b *testing.B) {
	var st editabletext.State
	src := ui.NewSignal(editabletext.Source{ID: "bench/title", Revision: 1, Value: "Initial title"})
	reads := 0
	confirms := 0
	h := testkit.New(b, func() {
		ui.Column().Style(s.Width(280)).Children(func() {
			editabletext.Text(&st, func() editabletext.Source {
				reads++
				return src.Get()
			}, editabletext.Options{
				Label: prop.Str("Title"),
				OnConfirm: func(q editabletext.Change) error {
					confirms++
					cur := src.Peek()
					cur.Value = q.Value
					cur.Revision++
					src.Set(cur)
					return nil
				},
			})
		})
	}, testkit.WithSize(340, 200))
	h.SetLocale("en")
	h.Frame()

	values := [2]string{"Updated A", "Updated B"}
	reads, confirms = 0, 0
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		h.MustClick("Title")
		h.Type(values[i&1])
		h.Key(0, ui.KeyEnter)
	}
	b.StopTimer()
	if confirms != b.N {
		b.Fatalf("OnConfirm called %d times, want %d", confirms, b.N)
	}
	b.ReportMetric(float64(reads)/float64(b.N), "reads/op")
}
