package tag_test

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/tag"
)

func BenchmarkOutlineTagsFrame(b *testing.B) {
	b.Run("32", func(b *testing.B) {
		const n = 32
		labels := make([]string, n)
		tones := []tag.Tone{
			tag.TagNeutral,
			tag.TagBrand,
			tag.TagProcessing,
			tag.TagSuccess,
			tag.TagWarning,
			tag.TagDanger,
		}
		for i := range n {
			labels[i] = fmt.Sprintf("Label %02d", i+1)
		}
		tt := testkit.New(b, func() {
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Padding(12), s.Gap(6)).Children(func() {
				for i := range n {
					tag.Tag(labels[i], tag.Options{
						Tone:    tagTone(tones[i%len(tones)]),
						Variant: tag.Outline,
					})
				}
			})
		}, testkit.WithSize(720, 260), testkit.WithReduceMotion(true))
		tt.Frame()
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			tt.Frame()
		}
	})
}
